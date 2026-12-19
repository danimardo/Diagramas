// Package storage abre las bases internas SQLite del producto con un
// esquema versionado (D-001-1). Cada base tiene su archivo: preferencias e
// historial no comparten ciclo de recuperación (R1-05).
package storage

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // controlador SQLite sin CGO
)

// ErrIlegible indica que el archivo no es una base SQLite válida o que su
// esquema no se puede leer. El archivo no se modifica.
var ErrIlegible = errors.New("base interna ilegible")

// Migracion lleva una base de la versión Version-1 a Version.
type Migracion struct {
	Version int
	Aplicar func(ctx context.Context, tx *sql.Tx) error
}

// Base es una base interna abierta.
type Base struct {
	db          *sql.DB
	version     int
	soloLectura bool
}

// DB devuelve la conexión.
func (b *Base) DB() *sql.DB { return b.db }

// Version devuelve la versión del esquema.
func (b *Base) Version() int { return b.version }

// SoloLectura indica que la base tiene una versión mayor que la conocida y
// se abrió sin escritura.
func (b *Base) SoloLectura() bool { return b.soloLectura }

// Cerrar cierra la base.
func (b *Base) Cerrar() error { return b.db.Close() }

var cabeceraSQLite = []byte("SQLite format 3\x00")

func dsn(ruta string, soloLectura bool) string {
	modo := "rwc"
	if soloLectura {
		modo = "ro"
	}
	return "file:" + filepath.ToSlash(ruta) + "?mode=" + modo + "&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
}

func comprobarCabecera(ruta string) (existe bool, err error) {
	f, err := os.Open(ruta) //nolint:gosec // ruta de la base local fijada por la composición
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrIlegible, err)
	}
	defer f.Close()
	buf := make([]byte, len(cabeceraSQLite))
	n, err := io.ReadFull(f, buf)
	if n == 0 && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
		return true, nil
	}
	if err != nil || !bytes.Equal(buf, cabeceraSQLite) {
		return true, ErrIlegible
	}
	return true, nil
}

// Abrir abre o crea la base en ruta y aplica las migraciones pendientes en
// una sola transacción. Antes de migrar una base existente guarda una copia
// `.antes-v<N>` que se borra al terminar bien (R1-17). Una versión mayor que
// la conocida abre en solo lectura.
func Abrir(ctx context.Context, ruta string, migraciones []Migracion) (*Base, error) {
	for i, m := range migraciones {
		if m.Version != i+1 {
			return nil, fmt.Errorf("migraciones no consecutivas: posición %d tiene versión %d", i, m.Version)
		}
	}
	if err := recuperarMigracion(ctx, ruta); err != nil {
		return nil, err
	}
	existe, err := comprobarCabecera(ruta)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn(ruta, false))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	version, err := leerVersion(ctx, db)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%w: %w", ErrIlegible, err)
	}
	conocida := len(migraciones)
	if version > conocida {
		_ = db.Close()
		ro, err := sql.Open("sqlite", dsn(ruta, true))
		if err != nil {
			return nil, err
		}
		ro.SetMaxOpenConns(1)
		return &Base{db: ro, version: version, soloLectura: true}, nil
	}
	if version < conocida {
		copia := ""
		if existe && version > 0 {
			copia = fmt.Sprintf("%s.antes-v%d", ruta, version)
			if err := copiarArchivo(ctx, db, copia); err != nil {
				_ = db.Close()
				return nil, fmt.Errorf("copia previa a la migración: %w", err)
			}
		}
		if err := migrar(ctx, db, version, migraciones); err != nil {
			_ = db.Close()
			return nil, err
		}
		if copia != "" {
			_ = os.Remove(copia) // la copia previa solo sobra si la migración salió bien
		}
		version = conocida
	}
	return &Base{db: db, version: version}, nil
}

func leerVersion(ctx context.Context, db *sql.DB) (int, error) {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS esquema(version INTEGER NOT NULL)`); err != nil {
		return 0, err
	}
	var v int
	err := db.QueryRowContext(ctx, `SELECT version FROM esquema LIMIT 1`).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = db.ExecContext(ctx, `INSERT INTO esquema(version) VALUES (0)`); err != nil {
			return 0, err
		}
		return 0, nil
	}
	return v, err
}

func migrar(ctx context.Context, db *sql.DB, desde int, migraciones []Migracion) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	for _, m := range migraciones[desde:] {
		if err := m.Aplicar(ctx, tx); err != nil {
			return fmt.Errorf("migración a la versión %d: %w", m.Version, err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE esquema SET version = ?`, len(migraciones)); err != nil {
		return err
	}
	return tx.Commit()
}

// copiarArchivo usa VACUUM INTO para obtener una copia coherente.
func copiarArchivo(ctx context.Context, db *sql.DB, destino string) error {
	_ = os.Remove(destino) // VACUUM INTO exige que el destino no exista
	_, err := db.ExecContext(ctx, `VACUUM INTO ?`, destino)
	return err
}

// recuperarMigracion resuelve una copia `.antes-v<N>` que dejó una migración
// interrumpida (R1-17, 002 T037). Si la base no se puede leer o su versión no
// pasa de N, la migración no llegó a confirmarse: se restaura la copia. Si la
// versión es mayor, la migración terminó y la copia sobra.
func recuperarMigracion(ctx context.Context, ruta string) error {
	copias, err := filepath.Glob(ruta + ".antes-v*")
	if err != nil || len(copias) == 0 {
		return err
	}
	for _, copia := range copias {
		var n int
		if _, err := fmt.Sscanf(strings.TrimPrefix(copia, ruta+".antes-v"), "%d", &n); err != nil {
			continue // no es una copia de migración
		}
		version, legible := versionSinEscribir(ctx, ruta)
		if legible && version > n {
			if err := os.Remove(copia); err != nil {
				return fmt.Errorf("borrar la copia sobrante: %w", err)
			}
			continue
		}
		if err := os.Rename(copia, ruta); err != nil {
			return fmt.Errorf("restaurar la copia previa a la migración: %w", err)
		}
	}
	return nil
}

// versionSinEscribir lee la versión del esquema en solo lectura.
func versionSinEscribir(ctx context.Context, ruta string) (int, bool) {
	if _, err := comprobarCabecera(ruta); err != nil {
		return 0, false
	}
	db, err := sql.Open("sqlite", dsn(ruta, true))
	if err != nil {
		return 0, false
	}
	defer func() { _ = db.Close() }()
	var v int
	if err := db.QueryRowContext(ctx, `SELECT version FROM esquema LIMIT 1`).Scan(&v); err != nil {
		return 0, false
	}
	return v, true
}
