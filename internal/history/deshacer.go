package history

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// Códigos del deshacer persistente.
const (
	CodigoSinHistorial    = "DOC-SIN-HISTORIAL"
	CodigoEntradaNoValida = "HIS-ENTRADA-NO-VALIDA"
	CodigoGrupoDivergente = "HIS-GRUPO-DIVERGENTE"
)

// EtiquetaPrevia marca el punto que conserva lo que una operación iba a perder:
// el texto previo a restaurar o la rama de rehacer abandonada (RF-012).
const EtiquetaPrevia = "previo-a-operacion"

// EtiquetaGuardado marca la versión creada al guardar a mano (002 RF-010). Es
// un punto automático: la retención lo purga como tal (RF-009).
const EtiquetaGuardado = "guardado"

// Ámbitos del deshacer (T030): el texto del documento o su complemento visual.
const (
	AmbitoDocumento   = "documento"
	AmbitoComplemento = "complemento"
)

var origenes = map[string]bool{"codigo": true, "lienzo": true, "refactor": true}

// EntradaDeshacer es un estado del documento o del complemento tras un grupo
// de cambios. El grupo es global: un renombrado en varios documentos comparte
// grupo y se deshace en todos o en ninguno.
type EntradaDeshacer struct {
	DocumentoID       string
	Secuencia         int64
	Grupo             string
	Origen            string
	Ambito            string
	HuellaComplemento string
	// Descripcion es el código de la operación para el historial (010).
	Descripcion string
	Datos       []byte
}

func (e EntradaDeshacer) valida() bool {
	return e.DocumentoID != "" && e.Grupo != "" && origenes[e.Origen] &&
		(e.Ambito == AmbitoDocumento || e.Ambito == AmbitoComplemento)
}

type consultor interface {
	ejecutor
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (h *Historial) ahora() string { return clock.FormatoInstante(h.reloj.Ahora()) }

// IniciarDeshacer fija el estado de partida de un documento y ámbito, y
// descarta su deshacer anterior.
func (h *Historial) IniciarDeshacer(ctx context.Context, documentoID, ambito string, datos []byte) error {
	e := EntradaDeshacer{DocumentoID: documentoID, Grupo: "inicio", Origen: "codigo", Ambito: ambito, Datos: datos}
	if !e.valida() {
		return validation.Nuevo(CodigoEntradaNoValida, nil)
	}
	return h.enTransaccion(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM deshacer WHERE documento_id = ? AND ambito = ?`, documentoID, ambito); err != nil {
			return err
		}
		return h.registrar(ctx, tx, e)
	})
}

// RegistrarEstado añade el estado posterior a un grupo de cambios. Descarta
// lo que se podía rehacer.
func (h *Historial) RegistrarEstado(ctx context.Context, e EntradaDeshacer) error {
	if !e.valida() {
		return validation.Nuevo(CodigoEntradaNoValida, nil)
	}
	return h.enTransaccion(ctx, func(tx *sql.Tx) error { return h.registrar(ctx, tx, e) })
}

// RegistrarGrupo registra a la vez los estados de un grupo multidocumento.
func (h *Historial) RegistrarGrupo(ctx context.Context, entradas []EntradaDeshacer) error {
	for _, e := range entradas {
		if !e.valida() {
			return validation.Nuevo(CodigoEntradaNoValida, nil)
		}
	}
	return h.enTransaccion(ctx, func(tx *sql.Tx) error {
		for _, e := range entradas {
			if err := h.registrar(ctx, tx, e); err != nil {
				return err
			}
		}
		return nil
	})
}

func (h *Historial) enTransaccion(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return noDisponible(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	if err = f(tx); err != nil {
		return noDisponible(err)
	}
	return noDisponible(tx.Commit())
}

func actual(ctx context.Context, q consultor, documentoID, ambito string) (int64, bool, error) {
	var s int64
	err := q.QueryRowContext(ctx, `SELECT secuencia FROM deshacer WHERE documento_id = ? AND ambito = ? AND posicion_actual = 1`,
		documentoID, ambito).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return s, err == nil, err
}

func (h *Historial) registrar(ctx context.Context, tx *sql.Tx, e EntradaDeshacer) error {
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO documento(id, revision) VALUES (?, 0)`, e.DocumentoID); err != nil {
		return err
	}
	hash, err := guardarContenido(ctx, tx, e.Datos)
	if err != nil {
		return err
	}
	cur, hay, err := actual(ctx, tx, e.DocumentoID, e.Ambito)
	if err != nil {
		return err
	}
	if hay {
		// Cambios consecutivos del mismo grupo son un solo paso de deshacer,
		// salvo sobre el estado de partida.
		var grupo string
		var posteriores, previos int
		if err = tx.QueryRowContext(ctx, `SELECT grupo,
			(SELECT count(*) FROM deshacer WHERE documento_id = ?1 AND ambito = ?2 AND secuencia > ?3),
			(SELECT count(*) FROM deshacer WHERE documento_id = ?1 AND ambito = ?2 AND secuencia < ?3)
			FROM deshacer WHERE documento_id = ?1 AND secuencia = ?3`, e.DocumentoID, e.Ambito, cur).Scan(&grupo, &posteriores, &previos); err != nil {
			return err
		}
		if grupo == e.Grupo && posteriores == 0 && previos > 0 {
			_, err = tx.ExecContext(ctx, `UPDATE deshacer SET contenido_hash = ?, huella_complemento = ?, usado = ?, creado = ? WHERE documento_id = ? AND secuencia = ?`,
				hash, nulo(e.HuellaComplemento), h.ahora(), h.ahora(), e.DocumentoID, cur)
			return err
		}
		if err = h.conservarAbandonado(ctx, tx, e, posteriores); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM deshacer WHERE documento_id = ? AND ambito = ? AND secuencia > ?`,
			e.DocumentoID, e.Ambito, cur); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE deshacer SET posicion_actual = 0 WHERE documento_id = ? AND secuencia = ?`,
			e.DocumentoID, cur); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO deshacer(documento_id, secuencia, grupo, origen, ambito, huella_complemento, contenido_hash, posicion_actual, usado, creado, descripcion)
		VALUES (?, (SELECT COALESCE(max(secuencia), 0) + 1 FROM deshacer WHERE documento_id = ?), ?, ?, ?, ?, ?, 1, ?, ?, ?)`,
		e.DocumentoID, e.DocumentoID, e.Grupo, e.Origen, e.Ambito, nulo(e.HuellaComplemento), hash, h.ahora(), h.ahora(), e.Descripcion)
	return err
}

// conservarAbandonado guarda como punto el último estado que se podía rehacer
// antes de descartarlo (RF-012). El complemento no tiene puntos.
func (h *Historial) conservarAbandonado(ctx context.Context, tx *sql.Tx, e EntradaDeshacer, posteriores int) error {
	if posteriores == 0 || e.Ambito != AmbitoDocumento {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO punto(id, documento_id, contenido_hash, clase, creado, etiqueta)
		SELECT ?, documento_id, contenido_hash, ?, ?, ? FROM deshacer WHERE documento_id = ? AND ambito = ? ORDER BY secuencia DESC LIMIT 1`,
		nuevoID(), string(Manual), h.ahora(), EtiquetaPrevia, e.DocumentoID, e.Ambito)
	return err
}

// Paso es una entrada del historial del documento (010, EntradaHistorial).
type Paso struct {
	Secuencia   int64
	Grupo       string
	Origen      string
	Ambito      string
	Descripcion string
	Creado      time.Time
	// Actual marca la posición vigente de su ámbito y Deshecha, los pasos que
	// se pueden rehacer.
	Actual     bool
	Deshecha   bool
	Disponible bool
}

// Entradas devuelve los pasos de código y lienzo de un documento, del más
// reciente al más antiguo (RF-011).
func (h *Historial) Entradas(ctx context.Context, documentoID string) ([]Paso, error) {
	filas, err := h.db.QueryContext(ctx, `SELECT d.secuencia, d.grupo, d.origen, d.ambito, d.descripcion, d.creado, d.posicion_actual,
		d.secuencia > COALESCE((SELECT a.secuencia FROM deshacer a WHERE a.documento_id = d.documento_id AND a.ambito = d.ambito AND a.posicion_actual = 1), d.secuencia),
		EXISTS (SELECT 1 FROM contenido c WHERE c.hash = d.contenido_hash)
		FROM deshacer d WHERE d.documento_id = ? ORDER BY d.secuencia DESC`, documentoID)
	if err != nil {
		return nil, noDisponible(err)
	}
	defer func() { _ = filas.Close() }()
	var out []Paso
	for filas.Next() {
		var p Paso
		var creado string
		if err = filas.Scan(&p.Secuencia, &p.Grupo, &p.Origen, &p.Ambito, &p.Descripcion, &creado, &p.Actual, &p.Deshecha, &p.Disponible); err != nil {
			return nil, noDisponible(err)
		}
		p.Creado, _ = time.Parse(time.RFC3339, creado) // vacío en filas antiguas
		out = append(out, p)
	}
	return out, noDisponible(filas.Err())
}

// LeerPaso devuelve el estado de un paso sin mover el historial.
func (h *Historial) LeerPaso(ctx context.Context, documentoID string, secuencia int64) (EntradaDeshacer, error) {
	e, err := h.leerEntrada(ctx, h.db, documentoID, secuencia)
	if errors.Is(err, sql.ErrNoRows) {
		return e, validation.Nuevo(CodigoSinHistorial, nil)
	}
	return e, noDisponible(err)
}

func (h *Historial) leerEntrada(ctx context.Context, q consultor, documentoID string, secuencia int64) (EntradaDeshacer, error) {
	e := EntradaDeshacer{DocumentoID: documentoID, Secuencia: secuencia}
	var hash string
	var complemento sql.NullString
	err := q.QueryRowContext(ctx, `SELECT grupo, origen, ambito, huella_complemento, contenido_hash FROM deshacer WHERE documento_id = ? AND secuencia = ?`,
		documentoID, secuencia).Scan(&e.Grupo, &e.Origen, &e.Ambito, &complemento, &hash)
	if err != nil {
		return e, err
	}
	e.HuellaComplemento = complemento.String
	var comprimido []byte
	if err = q.QueryRowContext(ctx, `SELECT datos FROM contenido WHERE hash = ?`, hash).Scan(&comprimido); err != nil {
		return e, err
	}
	datos, err := descomprimir(comprimido)
	if err != nil || huella(datos) != hash {
		return e, validation.Nuevo(CodigoContenidoDanado, nil)
	}
	e.Datos = datos
	return e, nil
}

// mover cambia el estado actual al anterior (paso -1) o al siguiente (+1).
func (h *Historial) mover(ctx context.Context, tx *sql.Tx, documentoID, ambito string, paso int) (EntradaDeshacer, error) {
	cur, hay, err := actual(ctx, tx, documentoID, ambito)
	if err != nil {
		return EntradaDeshacer{}, err
	}
	if !hay {
		return EntradaDeshacer{}, validation.Nuevo(CodigoSinHistorial, nil)
	}
	consulta := `SELECT max(secuencia) FROM deshacer WHERE documento_id = ? AND ambito = ? AND secuencia < ?`
	if paso > 0 {
		consulta = `SELECT min(secuencia) FROM deshacer WHERE documento_id = ? AND ambito = ? AND secuencia > ?`
	}
	var destino sql.NullInt64
	if err = tx.QueryRowContext(ctx, consulta, documentoID, ambito, cur).Scan(&destino); err != nil {
		return EntradaDeshacer{}, err
	}
	if !destino.Valid {
		return EntradaDeshacer{}, validation.Nuevo(CodigoSinHistorial, nil)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE deshacer SET posicion_actual = 0 WHERE documento_id = ? AND secuencia = ?`, documentoID, cur); err != nil {
		return EntradaDeshacer{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE deshacer SET posicion_actual = 1, usado = ? WHERE documento_id = ? AND secuencia = ?`,
		h.ahora(), documentoID, destino.Int64); err != nil {
		return EntradaDeshacer{}, err
	}
	return h.leerEntrada(ctx, tx, documentoID, destino.Int64)
}

func (h *Historial) moverUno(ctx context.Context, documentoID, ambito string, paso int) (EntradaDeshacer, error) {
	var e EntradaDeshacer
	err := h.enTransaccion(ctx, func(tx *sql.Tx) error {
		var err error
		e, err = h.mover(ctx, tx, documentoID, ambito, paso)
		return err
	})
	return e, err
}

// Deshacer vuelve al estado anterior y lo devuelve.
func (h *Historial) Deshacer(ctx context.Context, documentoID, ambito string) (EntradaDeshacer, error) {
	return h.moverUno(ctx, documentoID, ambito, -1)
}

// Rehacer avanza al estado siguiente y lo devuelve.
func (h *Historial) Rehacer(ctx context.Context, documentoID, ambito string) (EntradaDeshacer, error) {
	return h.moverUno(ctx, documentoID, ambito, +1)
}

// Siguiente devuelve el estado posterior al vigente sin mover el historial.
func (h *Historial) Siguiente(ctx context.Context, documentoID, ambito string) (EntradaDeshacer, error) {
	cur, hay, err := actual(ctx, h.db, documentoID, ambito)
	if err != nil {
		return EntradaDeshacer{}, noDisponible(err)
	}
	var s sql.NullInt64
	if hay {
		if err = h.db.QueryRowContext(ctx, `SELECT min(secuencia) FROM deshacer WHERE documento_id = ? AND ambito = ? AND secuencia > ?`,
			documentoID, ambito, cur).Scan(&s); err != nil {
			return EntradaDeshacer{}, noDisponible(err)
		}
	}
	if !s.Valid {
		return EntradaDeshacer{}, validation.Nuevo(CodigoSinHistorial, nil)
	}
	e, err := h.leerEntrada(ctx, h.db, documentoID, s.Int64)
	return e, noDisponible(err)
}

// Actual devuelve el estado vigente de un documento y ámbito.
func (h *Historial) Actual(ctx context.Context, documentoID, ambito string) (EntradaDeshacer, error) {
	cur, hay, err := actual(ctx, h.db, documentoID, ambito)
	if err != nil {
		return EntradaDeshacer{}, noDisponible(err)
	}
	if !hay {
		return EntradaDeshacer{}, validation.Nuevo(CodigoSinHistorial, nil)
	}
	e, err := h.leerEntrada(ctx, h.db, documentoID, cur)
	return e, noDisponible(err)
}

// DeshacerGrupo deshace un grupo multidocumento en todos sus documentos o en
// ninguno: si alguno tiene un estado posterior al grupo, falla sin cambios.
// Devuelve el estado previo de cada documento para que documents lo aplique.
// Una operación aplicada en varios grupos («operación/grupo», RF-089 de 010)
// se deshace entera con el identificador de la operación. El error de grupo
// divergente indica el documento que cambió.
func (h *Historial) DeshacerGrupo(ctx context.Context, grupo string) ([]EntradaDeshacer, error) {
	var previos []EntradaDeshacer
	err := h.enTransaccion(ctx, func(tx *sql.Tx) error {
		filas, err := tx.QueryContext(ctx, `SELECT documento_id, ambito, posicion_actual FROM deshacer
			WHERE grupo = ?1 OR substr(grupo, 1, length(?1) + 1) = ?1 || '/' ORDER BY documento_id, ambito`, grupo)
		if err != nil {
			return err
		}
		type par struct{ doc, ambito string }
		var pares []par
		divergente := ""
		for filas.Next() {
			var p par
			var actualFila int
			if err = filas.Scan(&p.doc, &p.ambito, &actualFila); err != nil {
				_ = filas.Close()
				return err
			}
			if actualFila != 1 && divergente == "" {
				divergente = p.doc
			}
			pares = append(pares, p)
		}
		if err = filas.Close(); err != nil {
			return err
		}
		if len(pares) == 0 {
			return validation.Nuevo(CodigoSinHistorial, nil)
		}
		if divergente != "" {
			return validation.Nuevo(CodigoGrupoDivergente, map[string]string{"documentoId": divergente})
		}
		for _, p := range pares {
			e, err := h.mover(ctx, tx, p.doc, p.ambito, -1)
			if err != nil {
				return err
			}
			previos = append(previos, e)
		}
		return nil
	})
	return previos, err
}

// purgarDeshacer aplica D-002-1: conserva los grupos más recientes y el estado
// de partida de cada documento y ámbito, y vacía el deshacer de los
// documentos sin uso en DiasDeshacer.
func (h *Historial) purgarDeshacer(ctx context.Context, db ejecutor, l Limites) (int64, error) {
	limite := clock.FormatoInstante(h.reloj.Ahora().AddDate(0, 0, -l.DiasDeshacer))
	r1, err := db.ExecContext(ctx, `DELETE FROM deshacer WHERE documento_id IN (
		SELECT documento_id FROM deshacer GROUP BY documento_id HAVING max(usado) < ?)`, limite)
	if err != nil {
		return 0, err
	}
	r2, err := db.ExecContext(ctx, `DELETE FROM deshacer WHERE rowid IN (
		SELECT d.rowid FROM (SELECT rowid, documento_id, ambito, secuencia,
			ROW_NUMBER() OVER (PARTITION BY documento_id, ambito ORDER BY secuencia DESC) AS n FROM deshacer) d
		WHERE d.n > ? AND d.secuencia < (SELECT secuencia FROM deshacer a
			WHERE a.documento_id = d.documento_id AND a.ambito = d.ambito AND a.posicion_actual = 1))`,
		l.GruposDeshacer+1)
	if err != nil {
		return 0, err
	}
	n1, _ := r1.RowsAffected()
	n2, _ := r2.RowsAffected()
	return n1 + n2, nil
}

func nulo(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// DocumentoPorRuta devuelve el identificador estable de un archivo
// independiente, sin distinguir mayúsculas, y lo crea si no existe. Así el
// deshacer y la sesión sobreviven a cerrar y abrir.
func (h *Historial) DocumentoPorRuta(ctx context.Context, ruta string) (string, error) {
	var id string
	err := h.db.QueryRowContext(ctx, `SELECT id FROM documento WHERE ruta_local = ? COLLATE NOCASE`, ruta).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", noDisponible(err)
	}
	id = ids.Nuevo()
	_, err = h.db.ExecContext(ctx, `INSERT INTO documento(id, ruta_local, revision) VALUES (?, ?, 0)`, id, ruta)
	return id, noDisponible(err)
}
