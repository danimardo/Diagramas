// Package history guarda los puntos de restauración y el deshacer persistente
// de cada documento sobre contenidos deduplicados (002, RF-009, RF-010,
// RF-088, D-002-1). La base es `historial.db`, separada de las preferencias
// (R1-05). Los instantes se guardan en UTC con RFC 3339 (VAL-004).
package history

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/validation"
)

// Códigos de error estables del historial.
const (
	CodigoContenidoDanado  = "HIS-CONTENIDO-DANADO"
	CodigoClaseNoValida    = "HIS-CLASE-NO-VALIDA"
	CodigoPuntoDesconocido = "HIS-PUNTO-DESCONOCIDO"
	CodigoNoDisponible     = "HIS-NO-DISPONIBLE"
)

// Clase de un punto de restauración (data-model.md de 002).
type Clase string

// Clases de punto. Borrador, Manual y Emergencia son protegidas: no se
// purgan por antigüedad, número ni espacio (RF-009). Solo los borradores que
// exceden Limites.BorradoresPorDocumento caen por número (T034).
const (
	Automatico Clase = "automatico"
	Borrador   Clase = "borrador"
	Manual     Clase = "manual"
	Emergencia Clase = "emergencia"
)

func (c Clase) valida() bool {
	switch c {
	case Automatico, Borrador, Manual, Emergencia:
		return true
	}
	return false
}

// Limites de retención (RF-009, D-002-1, T034).
type Limites struct {
	Dias                   int   // antigüedad máxima de los puntos automáticos
	VersionesPorDocumento  int   // puntos por documento
	BytesTotales           int64 // bytes almacenados (comprimidos) de los contenidos referenciados
	BorradoresPorDocumento int   // borradores más recientes que se conservan
	GruposDeshacer         int   // grupos de deshacer por documento
	DiasDeshacer           int   // días sin uso del deshacer de un documento
}

// LimitesIniciales son los valores de partida de RF-009 y D-002-1. D-002-2 se
// confirma con la medición de T034.
func LimitesIniciales() Limites {
	return Limites{
		Dias:                   90,
		VersionesPorDocumento:  100,
		BytesTotales:           1 << 30,
		BorradoresPorDocumento: 20,
		GruposDeshacer:         500,
		DiasDeshacer:           90,
	}
}

// Punto es un punto de restauración.
type Punto struct {
	ID           string
	DocumentoID  string
	ContenidoSHA string
	Clase        Clase
	Creado       time.Time
	Etiqueta     string
	Tamano       int64
}

// Informe resume una purga.
type Informe struct {
	Purgados       int
	BytesLiberados int64
	// SoloProtegidos indica que se supera algún límite y lo que queda está
	// protegido: se avisa sin borrar (CA-009).
	SoloProtegidos bool
}

// Consumo es el espacio del historial (RF-088).
type Consumo struct {
	Bytes       int64
	Recuperable int64 // contenidos de puntos automáticos que se podrían purgar
}

// Historial opera sobre la base del historial.
type Historial struct {
	db    *sql.DB
	reloj clock.Reloj
	// mu protege limites, que la persona puede cambiar (RF-088).
	mu      sync.RWMutex
	limites Limites
}

// Nuevo crea el historial sobre una base ya migrada con
// storage.MigracionesHistorial.
func Nuevo(db *sql.DB, reloj clock.Reloj, l Limites) *Historial {
	if reloj == nil {
		reloj = clock.Sistema()
	}
	return &Historial{db: db, reloj: reloj, limites: l}
}

func noDisponible(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	return fmt.Errorf("%w: %w", validation.Nuevo(CodigoNoDisponible, nil), err)
}

// RegistrarDocumento asegura la identidad local de un documento.
func (h *Historial) RegistrarDocumento(ctx context.Context, id string) error {
	_, err := h.db.ExecContext(ctx, `INSERT OR IGNORE INTO documento(id, revision) VALUES (?, 0)`, id)
	return noDisponible(err)
}

func huella(datos []byte) string {
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}

func comprimir(datos []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(datos); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func descomprimir(datos []byte) ([]byte, error) {
	return io.ReadAll(flate.NewReader(bytes.NewReader(datos)))
}

// Ejecutor es una conexión o transacción donde guardar contenidos.
type Ejecutor = ejecutor

type ejecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func guardarContenido(ctx context.Context, ex ejecutor, datos []byte) (string, error) {
	hash := huella(datos)
	comprimido, err := comprimir(datos)
	if err != nil {
		return "", err
	}
	// Inmutable: si el hash ya existe no se reescribe.
	_, err = ex.ExecContext(ctx, `INSERT OR IGNORE INTO contenido(hash, datos, tamano) VALUES (?, ?, ?)`,
		hash, comprimido, len(datos))
	return hash, err
}

// GuardarContenido almacena datos una sola vez y devuelve su SHA-256.
// GuardarContenidoEn guarda un contenido dentro de la transacción de quien
// llama, por ejemplo el diario de recovery, y devuelve su huella.
func GuardarContenidoEn(ctx context.Context, ex Ejecutor, datos []byte) (string, error) {
	return guardarContenido(ctx, ex, datos)
}

// Huella devuelve la huella SHA-256 que usa el historial.
func Huella(datos []byte) string { return huella(datos) }

func (h *Historial) GuardarContenido(ctx context.Context, datos []byte) (string, error) {
	hash, err := guardarContenido(ctx, h.db, datos)
	return hash, noDisponible(err)
}

// LeerContenido devuelve los datos de un hash y comprueba que no se alteraron.
func (h *Historial) LeerContenido(ctx context.Context, hash string) ([]byte, error) {
	var comprimido []byte
	err := h.db.QueryRowContext(ctx, `SELECT datos FROM contenido WHERE hash = ?`, hash).Scan(&comprimido)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, validation.Nuevo(CodigoPuntoDesconocido, nil)
	}
	if err != nil {
		return nil, noDisponible(err)
	}
	datos, err := descomprimir(comprimido)
	if err != nil || huella(datos) != hash {
		return nil, validation.Nuevo(CodigoContenidoDanado, nil)
	}
	return datos, nil
}

func nuevoID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand no falla en las plataformas admitidas
	return hex.EncodeToString(b[:])
}

// CrearPunto guarda un punto de la clase indicada. El contenido se
// deduplica: un punto manual sobre un contenido ya guardado no lo copia.
func (h *Historial) CrearPunto(ctx context.Context, documentoID string, datos []byte, c Clase, etiqueta string) (Punto, error) {
	if !c.valida() {
		return Punto{}, validation.Nuevo(CodigoClaseNoValida, nil)
	}
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return Punto{}, noDisponible(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO documento(id, revision) VALUES (?, 0)`, documentoID); err != nil {
		return Punto{}, noDisponible(err)
	}
	hash, err := guardarContenido(ctx, tx, datos)
	if err != nil {
		return Punto{}, noDisponible(err)
	}
	p := Punto{ID: nuevoID(), DocumentoID: documentoID, ContenidoSHA: hash, Clase: c,
		Creado: h.reloj.Ahora(), Etiqueta: etiqueta, Tamano: int64(len(datos))}
	var etq any
	if etiqueta != "" {
		etq = etiqueta
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO punto(id, documento_id, contenido_hash, clase, creado, etiqueta) VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, documentoID, hash, string(c), clock.FormatoInstante(p.Creado), etq); err != nil {
		return Punto{}, noDisponible(err)
	}
	return p, noDisponible(tx.Commit())
}

// Puntos devuelve los puntos de un documento, del más antiguo al más reciente.
func (h *Historial) Puntos(ctx context.Context, documentoID string) ([]Punto, error) {
	filas, err := h.db.QueryContext(ctx, `SELECT p.id, p.contenido_hash, p.clase, p.creado, COALESCE(p.etiqueta, ''), c.tamano
		FROM punto p JOIN contenido c ON c.hash = p.contenido_hash
		WHERE p.documento_id = ? ORDER BY p.creado, p.rowid`, documentoID)
	if err != nil {
		return nil, noDisponible(err)
	}
	defer func() { _ = filas.Close() }()
	var res []Punto
	for filas.Next() {
		p := Punto{DocumentoID: documentoID}
		var clase, creado string
		if err := filas.Scan(&p.ID, &p.ContenidoSHA, &clase, &creado, &p.Etiqueta, &p.Tamano); err != nil {
			return nil, noDisponible(err)
		}
		p.Clase = Clase(clase)
		p.Creado, _ = time.Parse(time.RFC3339, creado)
		res = append(res, p)
	}
	return res, noDisponible(filas.Err())
}

// Punto devuelve un punto por su identificador.
func (h *Historial) Punto(ctx context.Context, id string) (Punto, error) {
	p := Punto{ID: id}
	var clase, creado string
	err := h.db.QueryRowContext(ctx, `SELECT p.documento_id, p.contenido_hash, p.clase, p.creado, COALESCE(p.etiqueta, ''), c.tamano
		FROM punto p JOIN contenido c ON c.hash = p.contenido_hash WHERE p.id = ?`, id).
		Scan(&p.DocumentoID, &p.ContenidoSHA, &clase, &creado, &p.Etiqueta, &p.Tamano)
	if errors.Is(err, sql.ErrNoRows) {
		return p, validation.Nuevo(CodigoPuntoDesconocido, nil)
	}
	if err != nil {
		return p, noDisponible(err)
	}
	p.Clase = Clase(clase)
	p.Creado, _ = time.Parse(time.RFC3339, creado)
	return p, nil
}

// EliminarPunto borra un punto por petición expresa, aunque esté protegido.
func (h *Historial) EliminarPunto(ctx context.Context, id string) error {
	r, err := h.db.ExecContext(ctx, `DELETE FROM punto WHERE id = ?`, id)
	if err != nil {
		return noDisponible(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return validation.Nuevo(CodigoPuntoDesconocido, nil)
	}
	_, err = liberarContenidos(ctx, h.db)
	return noDisponible(err)
}

// Purgar aplica la retención (RF-009, D-002-1, T034): primero los puntos
// automáticos más antiguos; nunca los protegidos salvo los borradores que
// exceden los más recientes que se conservan.
func (h *Historial) Purgar(ctx context.Context) (Informe, error) {
	return h.purgarCon(ctx, h.db, h.Limites())
}

// purgarCon aplica la retención sobre db, que puede ser una transacción para
// la vista previa.
func (h *Historial) purgarCon(ctx context.Context, db consultor, l Limites) (Informe, error) {
	var inf Informe
	antes, err := bytesTotales(ctx, db)
	if err != nil {
		return inf, noDisponible(err)
	}
	borrar := func(consulta string, args ...any) error {
		r, errExec := db.ExecContext(ctx, consulta, args...)
		if errExec != nil {
			return errExec
		}
		n, _ := r.RowsAffected()
		inf.Purgados += int(n)
		return nil
	}
	if _, err = h.purgarDeshacer(ctx, db, l); err != nil {
		return inf, noDisponible(err)
	}
	limite := clock.FormatoInstante(h.reloj.Ahora().AddDate(0, 0, -l.Dias))
	if err = borrar(`DELETE FROM punto WHERE clase = 'automatico' AND creado < ?`, limite); err != nil {
		return inf, noDisponible(err)
	}
	// Borradores: se conservan los más recientes por documento.
	if err = borrar(`DELETE FROM punto WHERE clase = 'borrador' AND id IN (
		SELECT id FROM (SELECT id, ROW_NUMBER() OVER (PARTITION BY documento_id ORDER BY creado DESC, rowid DESC) AS n
			FROM punto WHERE clase = 'borrador') WHERE n > ?)`, l.BorradoresPorDocumento); err != nil {
		return inf, noDisponible(err)
	}
	// Versiones por documento: sobran los automáticos más antiguos.
	if err = borrar(`DELETE FROM punto WHERE id IN (
		SELECT p.id FROM punto p
		JOIN (SELECT documento_id, count(*) - ? AS exceso FROM punto GROUP BY documento_id HAVING count(*) > ?) e
			ON e.documento_id = p.documento_id
		WHERE p.clase = 'automatico'
			AND (SELECT count(*) FROM punto q WHERE q.documento_id = p.documento_id AND q.clase = 'automatico'
				AND (q.creado < p.creado OR (q.creado = p.creado AND q.rowid < p.rowid))) < e.exceso)`,
		l.VersionesPorDocumento, l.VersionesPorDocumento); err != nil {
		return inf, noDisponible(err)
	}
	if _, err = liberarContenidos(ctx, db); err != nil {
		return inf, noDisponible(err)
	}
	// Espacio total: automáticos más antiguos de cualquier documento.
	for {
		total, errTotal := bytesTotales(ctx, db)
		if errTotal != nil {
			return inf, noDisponible(errTotal)
		}
		if total <= l.BytesTotales {
			break
		}
		var id string
		err = db.QueryRowContext(ctx, `SELECT id FROM punto WHERE clase = 'automatico' ORDER BY creado, rowid LIMIT 1`).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			inf.SoloProtegidos = true
			break
		}
		if err != nil {
			return inf, noDisponible(err)
		}
		if err = borrar(`DELETE FROM punto WHERE id = ?`, id); err != nil {
			return inf, noDisponible(err)
		}
		if _, err = liberarContenidos(ctx, db); err != nil {
			return inf, noDisponible(err)
		}
	}
	var excedidos int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM (SELECT documento_id FROM punto GROUP BY documento_id HAVING count(*) > ?)`,
		l.VersionesPorDocumento).Scan(&excedidos); err != nil {
		return inf, noDisponible(err)
	}
	if excedidos > 0 {
		inf.SoloProtegidos = true
	}
	despues, err := bytesTotales(ctx, db)
	if err != nil {
		return inf, noDisponible(err)
	}
	inf.BytesLiberados = antes - despues
	return inf, nil
}

// enOperacionAbierta excluye respaldos y resultados de operaciones sin cerrar.
const enOperacionAbierta = `
		AND hash NOT IN (SELECT e.respaldo FROM elemento e JOIN operacion o ON o.id = e.operacion_id
			WHERE o.estado <> 'cerrada' AND e.respaldo IS NOT NULL)
		AND hash NOT IN (SELECT e.hash_final FROM elemento e JOIN operacion o ON o.id = e.operacion_id
			WHERE o.estado <> 'cerrada')`

// liberarContenidos borra los contenidos que ningún punto, deshacer ni
// operación abierta usa: los respaldos se liberan solo al cerrar (RF-090).
func liberarContenidos(ctx context.Context, db ejecutor) (int64, error) {
	r, err := db.ExecContext(ctx, `DELETE FROM contenido WHERE hash NOT IN (SELECT contenido_hash FROM punto)
		AND hash NOT IN (SELECT contenido_hash FROM deshacer)`+enOperacionAbierta)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func bytesTotales(ctx context.Context, db consultor) (int64, error) {
	var n int64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(sum(length(datos)), 0) FROM contenido`).Scan(&n)
	return n, err
}

// Consumo devuelve el espacio usado y el recuperable (RF-088).
func (h *Historial) Consumo(ctx context.Context) (Consumo, error) {
	var c Consumo
	var err error
	if c.Bytes, err = bytesTotales(ctx, h.db); err != nil {
		return c, noDisponible(err)
	}
	err = h.db.QueryRowContext(ctx, `SELECT COALESCE(sum(length(datos)), 0) FROM contenido
		WHERE hash IN (SELECT contenido_hash FROM punto WHERE clase = 'automatico')
		AND hash NOT IN (SELECT contenido_hash FROM punto WHERE clase <> 'automatico')
		AND hash NOT IN (SELECT contenido_hash FROM deshacer)`+enOperacionAbierta).Scan(&c.Recuperable)
	return c, noDisponible(err)
}
