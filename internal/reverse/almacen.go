package reverse

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"sync"

	"diagramas/internal/storage"
)

// Registro asocia un documento con la importación que lo generó, la
// referencia de su siguiente comparación (data-model.md).
type Registro struct {
	DocumentoID string      `json:"documentoId"`
	ProyectoID  string      `json:"proyectoId"`
	ConexionID  string      `json:"conexionId"`
	Importacion Importacion `json:"importacion"`
}

// Almacen guarda las importaciones en una base local del equipo. No guarda
// credenciales ni cadenas de conexión: solo el identificador de la conexión.
type Almacen struct {
	mu    sync.Mutex
	base  *storage.Base
	datos map[string]Registro
	ajus  map[string]string
}

var migracionesAlmacen = []storage.Migracion{{Version: 1, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
	for _, q := range []string{
		`CREATE TABLE importaciones(documento TEXT PRIMARY KEY, proyecto TEXT NOT NULL, datos TEXT NOT NULL)`,
		`CREATE TABLE ajustes(clave TEXT PRIMARY KEY, valor TEXT NOT NULL)`,
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}}}

// AbrirAlmacen abre el almacén en ruta.
func AbrirAlmacen(ctx context.Context, ruta string) (*Almacen, error) {
	base, err := storage.Abrir(ctx, ruta, migracionesAlmacen)
	if err != nil {
		return nil, err
	}
	a := &Almacen{base: base, datos: map[string]Registro{}, ajus: map[string]string{}}
	filas, err := base.DB().QueryContext(ctx, `SELECT datos FROM importaciones`)
	if err != nil {
		_ = base.Cerrar()
		return nil, err
	}
	defer filas.Close()
	for filas.Next() {
		var d string
		var r Registro
		if err = filas.Scan(&d); err != nil {
			_ = base.Cerrar()
			return nil, err
		}
		if err = json.Unmarshal([]byte(d), &r); err != nil {
			_ = base.Cerrar()
			return nil, err
		}
		a.datos[r.DocumentoID] = r
	}
	if err = filas.Err(); err != nil {
		_ = base.Cerrar()
		return nil, err
	}
	aj, err := base.DB().QueryContext(ctx, `SELECT clave, valor FROM ajustes`)
	if err != nil {
		_ = base.Cerrar()
		return nil, err
	}
	defer aj.Close()
	for aj.Next() {
		var k, v string
		if err = aj.Scan(&k, &v); err != nil {
			_ = base.Cerrar()
			return nil, err
		}
		a.ajus[k] = v
	}
	if err = aj.Err(); err != nil {
		_ = base.Cerrar()
		return nil, err
	}
	return a, nil
}

// Cerrar cierra la base.
func (a *Almacen) Cerrar() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.base.Cerrar()
}

// Guardar crea o sustituye el registro de un documento.
func (a *Almacen) Guardar(ctx context.Context, r Registro) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.base.DB().ExecContext(ctx, `INSERT INTO importaciones(documento, proyecto, datos) VALUES (?, ?, ?)
		ON CONFLICT(documento) DO UPDATE SET proyecto=excluded.proyecto, datos=excluded.datos`, r.DocumentoID, r.ProyectoID, string(b)); err != nil {
		return err
	}
	a.datos[r.DocumentoID] = r
	return nil
}

// Quitar elimina el registro de un documento.
func (a *Almacen) Quitar(ctx context.Context, documento string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.base.DB().ExecContext(ctx, `DELETE FROM importaciones WHERE documento = ?`, documento); err != nil {
		return err
	}
	delete(a.datos, documento)
	return nil
}

// PorDocumento devuelve el registro de un documento.
func (a *Almacen) PorDocumento(documento string) (Registro, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.datos[documento]
	return r, ok
}

// DeProyecto devuelve los registros de un proyecto, por documento.
func (a *Almacen) DeProyecto(proyecto string) []Registro {
	a.mu.Lock()
	defer a.mu.Unlock()
	var r []Registro
	for _, x := range a.datos {
		if x.ProyectoID == proyecto {
			r = append(r, x)
		}
	}
	slices.SortFunc(r, func(x, y Registro) int { return cmp.Compare(x.DocumentoID, y.DocumentoID) })
	return r
}

// GuardarAjuste guarda un valor de texto (programaciones y última
// ejecución). No debe contener credenciales.
func (a *Almacen) GuardarAjuste(ctx context.Context, clave, valor string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.base.DB().ExecContext(ctx, `INSERT INTO ajustes(clave, valor) VALUES (?, ?) ON CONFLICT(clave) DO UPDATE SET valor=excluded.valor`, clave, valor); err != nil {
		return err
	}
	a.ajus[clave] = valor
	return nil
}

// Ajuste devuelve un valor guardado.
func (a *Almacen) Ajuste(clave string) (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.ajus[clave]
	return v, ok
}

// Ajustes devuelve los valores cuya clave empieza por prefijo.
func (a *Almacen) Ajustes(prefijo string) map[string]string {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := map[string]string{}
	for k, v := range a.ajus {
		if strings.HasPrefix(k, prefijo) {
			r[k] = v
		}
	}
	return r
}
