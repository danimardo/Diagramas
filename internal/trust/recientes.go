package trust

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	"diagramas/internal/clock"
	"diagramas/internal/validation"
)

// CodigoRecienteNoValido indica un reciente mal formado.
const CodigoRecienteNoValido = "PRY-RECIENTE-NO-VALIDO"

// Tipos de reciente y tope por tipo (decidido por delegación).
const (
	TipoProyecto  = "proyecto"
	TipoDocumento = "documento"
	MaxRecientes  = 30
	maxNombre     = 255
)

// Reciente es un proyecto o documento abierto. La ruta solo vive en la base
// local; nunca va a registros ni diagnósticos (RF-095, LOG-005).
type Reciente struct {
	Tipo      string
	Ruta      string
	Nombre    string
	UltimoUso string
}

// Motivo de que un reciente no se pueda abrir.
type Motivo string

// Motivos.
const (
	MotivoDisponible Motivo = ""
	MotivoNoExiste   Motivo = "no-existe"
	MotivoSinAcceso  Motivo = "sin-acceso"
)

// Sistema consulta el disco; se sustituye en las pruebas.
type Sistema interface {
	Stat(ruta string) (fs.FileInfo, error)
}

type sistemaOS struct{}

func (sistemaOS) Stat(ruta string) (fs.FileInfo, error) { return os.Stat(ruta) }

// Recientes de este usuario en este equipo.
type Recientes struct {
	db      *sql.DB
	reloj   clock.Reloj
	sistema Sistema
}

// NuevosRecientes usa la base interna; sistema nil usa el disco real.
func NuevosRecientes(db *sql.DB, reloj clock.Reloj, sistema Sistema) *Recientes {
	if sistema == nil {
		sistema = sistemaOS{}
	}
	return &Recientes{db: db, reloj: reloj, sistema: sistema}
}

// Anotar añade o actualiza un reciente sin duplicar rutas que solo difieren
// en mayúsculas, y conserva los MaxRecientes más recientes de su tipo.
func (r *Recientes) Anotar(ctx context.Context, e Reciente) error {
	if e.Tipo != TipoProyecto && e.Tipo != TipoDocumento || !filepath.IsAbs(e.Ruta) ||
		e.Nombre == "" || utf8.RuneCountInString(e.Nombre) > maxNombre || len(e.Ruta) > 1024 {
		return validation.Nuevo(CodigoRecienteNoValido, nil)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return noDisponible(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	if _, err = tx.ExecContext(ctx, `INSERT INTO reciente(clave, tipo, nombre, ultimo_uso) VALUES (?, ?, ?, ?)
		ON CONFLICT(clave) DO UPDATE SET clave = excluded.clave, tipo = excluded.tipo, nombre = excluded.nombre, ultimo_uso = excluded.ultimo_uso`,
		filepath.Clean(e.Ruta), e.Tipo, e.Nombre, clock.FormatoInstante(r.reloj.Ahora())); err != nil {
		return noDisponible(err)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM reciente WHERE tipo = ? AND clave NOT IN (
		SELECT clave FROM reciente WHERE tipo = ? ORDER BY ultimo_uso DESC LIMIT ?)`, e.Tipo, e.Tipo, MaxRecientes); err != nil {
		return noDisponible(err)
	}
	return noDisponible(tx.Commit())
}

// Listar devuelve los recientes, el más reciente primero.
func (r *Recientes) Listar(ctx context.Context) ([]Reciente, error) {
	filas, err := r.db.QueryContext(ctx, `SELECT clave, tipo, nombre, ultimo_uso FROM reciente ORDER BY ultimo_uso DESC, clave`)
	if err != nil {
		return nil, noDisponible(err)
	}
	defer func() { _ = filas.Close() }() // lectura
	var lista []Reciente
	for filas.Next() {
		var e Reciente
		if err = filas.Scan(&e.Ruta, &e.Tipo, &e.Nombre, &e.UltimoUso); err != nil {
			return nil, noDisponible(err)
		}
		lista = append(lista, e)
	}
	return lista, noDisponible(filas.Err())
}

// Quitar elimina un reciente.
func (r *Recientes) Quitar(ctx context.Context, ruta string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM reciente WHERE clave = ?`, filepath.Clean(ruta))
	return noDisponible(err)
}

// Comprobar explica por qué un reciente no se puede abrir (CA-095).
func (r *Recientes) Comprobar(e Reciente) Motivo {
	_, err := r.sistema.Stat(e.Ruta)
	switch {
	case err == nil:
		return MotivoDisponible
	case errors.Is(err, fs.ErrNotExist):
		return MotivoNoExiste
	default:
		return MotivoSinAcceso
	}
}
