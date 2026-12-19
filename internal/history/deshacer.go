package history

import (
	"context"
	"database/sql"
	"errors"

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
	Datos             []byte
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
			_, err = tx.ExecContext(ctx, `UPDATE deshacer SET contenido_hash = ?, huella_complemento = ?, usado = ? WHERE documento_id = ? AND secuencia = ?`,
				hash, nulo(e.HuellaComplemento), h.ahora(), e.DocumentoID, cur)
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
	_, err = tx.ExecContext(ctx, `INSERT INTO deshacer(documento_id, secuencia, grupo, origen, ambito, huella_complemento, contenido_hash, posicion_actual, usado)
		VALUES (?, (SELECT COALESCE(max(secuencia), 0) + 1 FROM deshacer WHERE documento_id = ?), ?, ?, ?, ?, ?, 1, ?)`,
		e.DocumentoID, e.DocumentoID, e.Grupo, e.Origen, e.Ambito, nulo(e.HuellaComplemento), hash, h.ahora())
	return err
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
func (h *Historial) DeshacerGrupo(ctx context.Context, grupo string) ([]EntradaDeshacer, error) {
	var previos []EntradaDeshacer
	err := h.enTransaccion(ctx, func(tx *sql.Tx) error {
		filas, err := tx.QueryContext(ctx, `SELECT documento_id, ambito, posicion_actual FROM deshacer WHERE grupo = ?`, grupo)
		if err != nil {
			return err
		}
		type par struct{ doc, ambito string }
		var pares []par
		divergente := false
		for filas.Next() {
			var p par
			var actualFila int
			if err = filas.Scan(&p.doc, &p.ambito, &actualFila); err != nil {
				_ = filas.Close()
				return err
			}
			divergente = divergente || actualFila != 1
			pares = append(pares, p)
		}
		if err = filas.Close(); err != nil {
			return err
		}
		if len(pares) == 0 {
			return validation.Nuevo(CodigoSinHistorial, nil)
		}
		if divergente {
			return validation.Nuevo(CodigoGrupoDivergente, nil)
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
func (h *Historial) purgarDeshacer(ctx context.Context) (int64, error) {
	limite := clock.FormatoInstante(h.reloj.Ahora().AddDate(0, 0, -h.limites.DiasDeshacer))
	r1, err := h.db.ExecContext(ctx, `DELETE FROM deshacer WHERE documento_id IN (
		SELECT documento_id FROM deshacer GROUP BY documento_id HAVING max(usado) < ?)`, limite)
	if err != nil {
		return 0, err
	}
	r2, err := h.db.ExecContext(ctx, `DELETE FROM deshacer WHERE rowid IN (
		SELECT d.rowid FROM (SELECT rowid, documento_id, ambito, secuencia,
			ROW_NUMBER() OVER (PARTITION BY documento_id, ambito ORDER BY secuencia DESC) AS n FROM deshacer) d
		WHERE d.n > ? AND d.secuencia < (SELECT secuencia FROM deshacer a
			WHERE a.documento_id = d.documento_id AND a.ambito = d.ambito AND a.posicion_actual = 1))`,
		h.limites.GruposDeshacer+1)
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
