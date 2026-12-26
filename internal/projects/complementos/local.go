// Package complementos guarda en la base local del equipo (SQLite, tabla
// complemento_local) el complemento visual de los documentos sin proyecto
// (RF-045 y RF-045a). Está separado de internal/projects para que la lectura
// del manifiesto no arrastre database/sql.
package complementos

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Registro es el estado local de un documento. Huella es la del archivo
// compartible que se vio o escribió por última vez; vacía si no hubo.
type Registro struct {
	Datos  []byte
	Huella string
}

// Almacen usa la base interna de historial.
type Almacen struct{ db *sql.DB }

// Nuevo crea el almacén sobre una base migrada con MigracionesHistorial.
func Nuevo(db *sql.DB) *Almacen { return &Almacen{db: db} }

// Leer busca por la clave (ruta) y, si no está, por el documento: así un
// borrador que se guarda por primera vez conserva lo suyo.
func (a *Almacen) Leer(ctx context.Context, clave, documentoID string) (Registro, bool, error) {
	var r Registro
	err := a.db.QueryRowContext(ctx, `SELECT datos, huella_archivo FROM complemento_local
		WHERE clave = ? OR documento_id = ?
		ORDER BY clave = ? DESC, actualizado DESC LIMIT 1`, clave, documentoID, clave).Scan(&r.Datos, &r.Huella)
	if errors.Is(err, sql.ErrNoRows) {
		return Registro{}, false, nil
	}
	return r, err == nil, err
}

// Guardar sustituye el registro de la clave.
func (a *Almacen) Guardar(ctx context.Context, clave, documentoID string, r Registro) error {
	_, err := a.db.ExecContext(ctx, `INSERT INTO complemento_local(clave, documento_id, datos, huella_archivo, actualizado)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(clave) DO UPDATE SET documento_id = excluded.documento_id, datos = excluded.datos,
			huella_archivo = excluded.huella_archivo, actualizado = excluded.actualizado`,
		clave, documentoID, r.Datos, r.Huella, time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// Borrar quita el registro de la clave.
func (a *Almacen) Borrar(ctx context.Context, clave string) error {
	_, err := a.db.ExecContext(ctx, `DELETE FROM complemento_local WHERE clave = ?`, clave)
	return err
}
