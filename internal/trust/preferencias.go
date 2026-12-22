package trust

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strconv"

	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// CodigoExcepcionNoValida indica una clave o un valor no admitidos.
const CodigoExcepcionNoValida = "PRY-EXCEPCION-NO-VALIDA"

// Claves con excepción local por proyecto (RF-018a). Sus valores generales
// y su efecto los define 015 (RF-063p).
const (
	ClaveModoRecalculo  = "recalculo.modo"
	ClaveUmbralTamano   = "recalculo.umbralTamano"
	ClaveUmbralDuracion = "recalculo.umbralDuracion"
)

var reEntero = regexp.MustCompile(`^[1-9][0-9]{0,9}$`)

// validarExcepcion admite solo las claves de RF-018a con valores acotados
// (umbral de duración en milisegundos, hasta una hora).
func validarExcepcion(clave, valor string) bool {
	switch clave {
	case ClaveModoRecalculo:
		return valor == "automatico" || valor == "manual"
	case ClaveUmbralTamano:
		n, err := strconv.ParseInt(valor, 10, 64)
		return reEntero.MatchString(valor) && err == nil && n <= 1_000_000_000
	case ClaveUmbralDuracion:
		n, err := strconv.ParseInt(valor, 10, 64)
		return reEntero.MatchString(valor) && err == nil && n <= 3_600_000
	}
	return false
}

// Preferencias locales por proyecto: excepciones que prevalecen sobre la
// preferencia general y nunca viajan.
type Preferencias struct{ db *sql.DB }

// NuevasPreferencias usa la base interna.
func NuevasPreferencias(db *sql.DB) *Preferencias { return &Preferencias{db: db} }

// Fijar guarda una excepción.
func (p *Preferencias) Fijar(ctx context.Context, proyectoID, clave, valor string) error {
	if !ids.Valido(proyectoID) || !validarExcepcion(clave, valor) {
		return validation.Nuevo(CodigoExcepcionNoValida, map[string]string{"clave": clave})
	}
	_, err := p.db.ExecContext(ctx, `INSERT INTO preferencia_proyecto(proyecto_id, clave, valor) VALUES (?, ?, ?)
		ON CONFLICT(proyecto_id, clave) DO UPDATE SET valor = excluded.valor`, proyectoID, clave, valor)
	return noDisponible(err)
}

// Quitar elimina una excepción: vuelve a valer la preferencia general.
func (p *Preferencias) Quitar(ctx context.Context, proyectoID, clave string) error {
	_, err := p.db.ExecContext(ctx, `DELETE FROM preferencia_proyecto WHERE proyecto_id = ? AND clave = ?`, proyectoID, clave)
	return noDisponible(err)
}

// Efectiva devuelve la excepción del proyecto o, si no hay, el valor general
// vigente. propia indica que viene de la excepción.
func (p *Preferencias) Efectiva(ctx context.Context, proyectoID, clave, general string) (valor string, propia bool, err error) {
	err = p.db.QueryRowContext(ctx, `SELECT valor FROM preferencia_proyecto WHERE proyecto_id = ? AND clave = ?`, proyectoID, clave).Scan(&valor)
	if errors.Is(err, sql.ErrNoRows) {
		return general, false, nil
	}
	if err != nil {
		return general, false, noDisponible(err)
	}
	return valor, true, nil
}

// Excepciones devuelve las excepciones de un proyecto.
func (p *Preferencias) Excepciones(ctx context.Context, proyectoID string) (map[string]string, error) {
	filas, err := p.db.QueryContext(ctx, `SELECT clave, valor FROM preferencia_proyecto WHERE proyecto_id = ?`, proyectoID)
	if err != nil {
		return nil, noDisponible(err)
	}
	defer func() { _ = filas.Close() }() // lectura
	ex := map[string]string{}
	for filas.Next() {
		var c, v string
		if err = filas.Scan(&c, &v); err != nil {
			return nil, noDisponible(err)
		}
		ex[c] = v
	}
	return ex, noDisponible(filas.Err())
}
