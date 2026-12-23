package connections

import (
	"context"

	"diagramas/internal/connectors"
)

// GuardarSuspension conserva entre sesiones que las credenciales de una
// conexión están suspendidas (RF-CRED-02); con clase vacía la levanta. Solo
// guarda el identificador y la clase del fallo.
func (b *Biblioteca) GuardarSuspension(conexionID string, clase connectors.Clase) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if clase == "" {
		return b.escribir(context.Background(), `DELETE FROM suspensiones WHERE conexion = ?`, conexionID)
	}
	if _, ok := b.conex[conexionID]; !ok {
		return &Error{Codigo: CodigoNoEncontrada, Campo: "conexion"}
	}
	return b.escribir(context.Background(), `INSERT INTO suspensiones(conexion, clase) VALUES (?, ?)
		ON CONFLICT(conexion) DO UPDATE SET clase = excluded.clase`, conexionID, string(clase))
}

// Suspensiones devuelve las conexiones suspendidas y su clase de fallo.
func (b *Biblioteca) Suspensiones() (map[string]connectors.Clase, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	filas, err := b.base.DB().QueryContext(context.Background(), `SELECT conexion, clase FROM suspensiones`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	r := map[string]connectors.Clase{}
	for filas.Next() {
		var id, clase string
		if err := filas.Scan(&id, &clase); err != nil {
			return nil, err
		}
		r[id] = connectors.Clase(clase)
	}
	return r, filas.Err()
}
