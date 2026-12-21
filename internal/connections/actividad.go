package connections

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"diagramas/internal/ids"
	"diagramas/internal/scheduling"
)

// RetencionActividad del registro de lecturas (LOG-004).
const RetencionActividad = 90 * 24 * time.Hour

const (
	maxProyectosPorLectura = 256
	maxPartesPorLectura    = 1024
	formatoInicio          = "2006-01-02T15:04:05.000000000Z"
)

// RegistrarLectura añade una entrada al registro de actividad. La entrada
// solo lleva identificadores, origen, instantes UTC, resultado, clase de
// fallo y partes no leídas: ni credenciales, ni cadenas de conexión, ni
// datos. Aplica la retención de 90 días.
func (b *Biblioteca) RegistrarLectura(l scheduling.LecturaCatalogo) error {
	if err := texto("conexionId", l.ConexionID, true); err != nil {
		return err
	}
	if l.Fin.Before(l.Inicio) {
		return noValida("fin")
	}
	switch l.Resultado {
	case scheduling.ResultadoExito, scheduling.ResultadoFallo, scheduling.ResultadoCancelada:
	default:
		return noValida("resultado")
	}
	if len(l.Proyectos) > maxProyectosPorLectura {
		return noValida("proyectos")
	}
	if len(l.PartesNoLeidas) > maxPartesPorLectura {
		return noValida("partesNoLeidas")
	}
	for _, v := range append(slices.Clone(l.Proyectos), l.PartesNoLeidas...) {
		if err := texto("lectura", v, true); err != nil {
			return err
		}
	}
	if l.ID == "" {
		l.ID = ids.Nuevo()
	} else if err := texto("id", l.ID, true); err != nil {
		return err
	}
	l.Inicio, l.Fin = l.Inicio.UTC(), l.Fin.UTC()
	datos, err := json.Marshal(l)
	if err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.escribir(context.Background(), `INSERT OR REPLACE INTO actividad(id, conexion, inicio, datos) VALUES (?, ?, ?, ?)`,
		l.ID, l.ConexionID, l.Inicio.Format(formatoInicio), string(datos)); err != nil {
		return err
	}
	return b.purgar()
}

func (b *Biblioteca) purgar() error {
	limite := b.reloj.Ahora().UTC().Add(-RetencionActividad).Format(formatoInicio)
	return b.escribir(context.Background(), `DELETE FROM actividad WHERE inicio < ?`, limite)
}

// PurgarActividad elimina las entradas con más de 90 días.
func (b *Biblioteca) PurgarActividad() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.purgar()
}

// Actividad devuelve las lecturas retenidas de una conexión, de la más
// reciente a la más antigua.
func (b *Biblioteca) Actividad(conexionID string) ([]scheduling.LecturaCatalogo, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	limite := b.reloj.Ahora().UTC().Add(-RetencionActividad).Format(formatoInicio)
	var r []scheduling.LecturaCatalogo
	filas, err := b.base.DB().QueryContext(context.Background(),
		`SELECT datos FROM actividad WHERE conexion = ? AND inicio >= ? ORDER BY inicio DESC, id`, conexionID, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	for filas.Next() {
		var datos string
		if err := filas.Scan(&datos); err != nil {
			return nil, err
		}
		var l scheduling.LecturaCatalogo
		if err := json.Unmarshal([]byte(datos), &l); err != nil {
			return nil, err
		}
		r = append(r, l)
	}
	return r, filas.Err()
}
