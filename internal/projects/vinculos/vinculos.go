// Package vinculos guarda en la base local del equipo (SQLite) la ruta de los
// documentos vinculados de un proyecto (RF-098). Está separado de
// internal/projects para que la lectura del manifiesto no arrastre
// database/sql: la CLI (012 T021) no puede depender de él.
package vinculos

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"diagramas/internal/ids"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// CodigoVinculosNoDisponibles indica que la base local no responde.
const CodigoVinculosNoDisponibles = "PRY-VINCULOS-NO-DISPONIBLES"

// Vinculos guarda la ruta de los documentos vinculados solo en la base local
// del equipo (tabla vinculo, RF-098).
type Vinculos struct{ db *sql.DB }

// NuevosVinculos usa la base interna de historial.
func NuevosVinculos(db *sql.DB) *Vinculos { return &Vinculos{db: db} }

func noDisponibles(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	return validation.Nuevo(CodigoVinculosNoDisponibles, nil)
}

// Fijar guarda o relocaliza la ruta absoluta del archivo vinculado.
func (v *Vinculos) Fijar(ctx context.Context, documentoID, rutaLocal string) error {
	if !filepath.IsAbs(rutaLocal) || !ids.Valido(documentoID) {
		return validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "vinculo"})
	}
	tx, err := v.db.BeginTx(ctx, nil)
	if err != nil {
		return noDisponibles(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO documento(id, revision) VALUES (?, 0)`, documentoID); err != nil {
		return noDisponibles(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO vinculo(documento_id, ruta_local) VALUES (?, ?)
		ON CONFLICT(documento_id) DO UPDATE SET ruta_local = excluded.ruta_local`, documentoID, filepath.Clean(rutaLocal)); err != nil {
		return noDisponibles(err)
	}
	return noDisponibles(tx.Commit())
}

// Ruta devuelve la ruta local de un documento vinculado.
func (v *Vinculos) Ruta(ctx context.Context, documentoID string) (string, bool, error) {
	var ruta string
	err := v.db.QueryRowContext(ctx, `SELECT ruta_local FROM vinculo WHERE documento_id = ?`, documentoID).Scan(&ruta)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, noDisponibles(err)
	}
	return ruta, true, nil
}

// Quitar borra el vínculo local.
func (v *Vinculos) Quitar(ctx context.Context, documentoID string) error {
	_, err := v.db.ExecContext(ctx, `DELETE FROM vinculo WHERE documento_id = ?`, documentoID)
	return noDisponibles(err)
}

// Pendientes devuelve los documentos vinculados sin ruta local en este
// equipo o con el destino roto: hay que relocalizarlos (RF-021).
func (v *Vinculos) Pendientes(ctx context.Context, m *projects.Manifiesto) ([]string, error) {
	var pendientes []string
	for _, d := range m.Documentos {
		if !d.Vinculado {
			continue
		}
		ruta, ok, err := v.Ruta(ctx, d.ID)
		if err != nil {
			return nil, err
		}
		if !ok {
			pendientes = append(pendientes, d.ID)
			continue
		}
		if info, err := os.Stat(ruta); err != nil || !info.Mode().IsRegular() {
			pendientes = append(pendientes, d.ID)
		}
	}
	return pendientes, nil
}
