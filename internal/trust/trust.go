// Package trust guarda en la base local la confianza por proyecto, los
// recientes y las excepciones locales de preferencias (002, RF-022, RF-095,
// RF-018a). Nada de esto entra en el proyecto portable ni en otro equipo.
// No depende de Wails.
package trust

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"

	"diagramas/internal/clock"
	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoRecursoDesconocido = "PRY-RECURSO-DESCONOCIDO"
	CodigoPermisoNoValido    = "PRY-PERMISO-NO-VALIDO"
	CodigoNoDisponible       = "PRY-CONFIANZA-NO-DISPONIBLE"
)

// RecursoProyecto es el contenido interno del proyecto; el resto de
// recursos son rutas absolutas locales o de red.
const RecursoProyecto = "proyecto"

// Necesidad de acceso.
type Necesidad int

// Necesidades.
const (
	Lectura Necesidad = iota
	Escritura
)

// Permisos sobre un recurso. La escritura exige la lectura.
type Permisos struct {
	Lectura   bool
	Escritura bool
}

// Permiso concedido.
type Permiso struct {
	Recurso   string
	Permisos  Permisos
	Concedida string
}

// Acceso de un proyecto. Ajeno: sin ningún permiso concedido en este equipo,
// se abre restringido.
type Acceso struct {
	Ajeno    bool
	Recursos []Permiso
}

// Confianza local por proyecto.
type Confianza struct {
	db    *sql.DB
	reloj clock.Reloj
}

// NuevaConfianza usa la base interna de historial.
func NuevaConfianza(db *sql.DB, reloj clock.Reloj) *Confianza {
	return &Confianza{db: db, reloj: reloj}
}

func noDisponible(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	return validation.Nuevo(CodigoNoDisponible, nil)
}

// normalizar valida y normaliza un recurso.
func normalizar(recurso string) (string, error) {
	if recurso == RecursoProyecto {
		return recurso, nil
	}
	if !filepath.IsAbs(recurso) || len(recurso) > 1024 {
		return "", validation.Nuevo(CodigoRecursoDesconocido, nil)
	}
	return strings.ToLower(filepath.Clean(recurso)), nil
}

// Conceder guarda o cambia los permisos de un recurso.
func (c *Confianza) Conceder(ctx context.Context, proyectoID, recurso string, p Permisos) error {
	r, err := normalizar(recurso)
	if err != nil {
		return err
	}
	if !ids.Valido(proyectoID) || p.Escritura && !p.Lectura || !p.Lectura {
		return validation.Nuevo(CodigoPermisoNoValido, nil)
	}
	_, err = c.db.ExecContext(ctx, `INSERT INTO confianza(proyecto_id, recurso, lectura, escritura, concedida) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(proyecto_id, recurso) DO UPDATE SET lectura = excluded.lectura, escritura = excluded.escritura, concedida = excluded.concedida`,
		proyectoID, r, p.Lectura, p.Escritura, clock.FormatoInstante(c.reloj.Ahora()))
	return noDisponible(err)
}

// Revocar quita los permisos de un recurso.
func (c *Confianza) Revocar(ctx context.Context, proyectoID, recurso string) error {
	r, err := normalizar(recurso)
	if err != nil {
		return err
	}
	_, err = c.db.ExecContext(ctx, `DELETE FROM confianza WHERE proyecto_id = ? AND recurso = ?`, proyectoID, r)
	return noDisponible(err)
}

// Acceso devuelve los permisos concedidos en este equipo.
func (c *Confianza) Acceso(ctx context.Context, proyectoID string) (Acceso, error) {
	filas, err := c.db.QueryContext(ctx, `SELECT recurso, lectura, escritura, concedida FROM confianza WHERE proyecto_id = ? ORDER BY recurso`, proyectoID)
	if err != nil {
		return Acceso{}, noDisponible(err)
	}
	defer func() { _ = filas.Close() }() // lectura
	var a Acceso
	for filas.Next() {
		var p Permiso
		if err = filas.Scan(&p.Recurso, &p.Permisos.Lectura, &p.Permisos.Escritura, &p.Concedida); err != nil {
			return Acceso{}, noDisponible(err)
		}
		a.Recursos = append(a.Recursos, p)
	}
	a.Ajeno = len(a.Recursos) == 0
	return a, noDisponible(filas.Err())
}

// Permite indica si el recurso, o una carpeta concedida que lo contiene,
// tiene el permiso. Ante cualquier fallo, no.
func (c *Confianza) Permite(ctx context.Context, proyectoID, recurso string, n Necesidad) bool {
	r, err := normalizar(recurso)
	if err != nil {
		return false
	}
	acc, err := c.Acceso(ctx, proyectoID)
	if err != nil {
		return false
	}
	for _, p := range acc.Recursos {
		cubre := p.Recurso == r || p.Recurso != RecursoProyecto && strings.HasPrefix(r, strings.TrimSuffix(p.Recurso, `\`)+`\`)
		if cubre && (n == Lectura && p.Permisos.Lectura || n == Escritura && p.Permisos.Escritura) {
			return true
		}
	}
	return false
}
