// Package session guarda en la base local la sesión de ventanas y pestañas
// con su estado de navegación, reubica las ventanas que quedan fuera de
// pantalla y conserva la distribución de cada configuración de monitores
// (002, RF-006, RF-018). Nada de esto viaja con el proyecto. No depende de
// Wails ni lee monitores: se los pasa quien llama.
package session

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"diagramas/internal/validation"
)

// Códigos y topes.
const (
	CodigoSesionNoValida     = "SES-SESION-NO-VALIDA"
	CodigoSesionNoDisponible = "SES-NO-DISPONIBLE"
	MaxVentanas              = 32
	MaxPestanas              = 256
	MaxVista                 = 64 << 10
	maxID                    = 128
	maxDistribuciones        = 10
	// Barra de título que debe quedar en pantalla para mover la ventana.
	altoTitulo      = 32
	anchoMinVisible = 100
	altoMinVisible  = 16
)

// Rect en píxeles de escritorio virtual.
type Rect struct {
	X     int `json:"x"`
	Y     int `json:"y"`
	Ancho int `json:"ancho"`
	Alto  int `json:"alto"`
}

// Monitor con su área de trabajo.
type Monitor struct {
	ID        string `json:"id"`
	Area      Rect   `json:"area"`
	Principal bool   `json:"principal"`
}

// Pestana de una ventana. Vista es el estado de navegación local (cursor,
// selección, zoom, desplazamiento y paneles) como objeto JSON opaco.
type Pestana struct {
	DocumentoID string
	Activa      bool
	Vista       json.RawMessage
}

// Ventana de la sesión.
type Ventana struct {
	ID         string
	Marco      Rect
	Maximizada bool
	Pestanas   []Pestana
}

// Estado completo de la sesión.
type Estado struct {
	Monitores []Monitor
	Ventanas  []Ventana
}

// Almacen de la sesión sobre la base interna.
type Almacen struct{ db *sql.DB }

// Nuevo crea el almacén.
func Nuevo(db *sql.DB) *Almacen { return &Almacen{db: db} }

func noValida(motivo string) error {
	return validation.Nuevo(CodigoSesionNoValida, map[string]string{"motivo": motivo})
}

func noDisponible(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	return validation.Nuevo(CodigoSesionNoDisponible, nil)
}

func validar(e Estado) error {
	if err := validation.CantidadMax("ventanas", len(e.Ventanas), MaxVentanas); err != nil {
		return err
	}
	ids := map[string]bool{}
	for _, v := range e.Ventanas {
		if v.ID == "" || len(v.ID) > maxID || ids[v.ID] {
			return noValida("ventana")
		}
		ids[v.ID] = true
		if err := validation.CantidadMax("pestanas", len(v.Pestanas), MaxPestanas); err != nil {
			return err
		}
		activas := 0
		for _, p := range v.Pestanas {
			if p.DocumentoID == "" || len(p.DocumentoID) > maxID {
				return noValida("pestana")
			}
			if p.Activa {
				activas++
			}
			if len(p.Vista) > MaxVista {
				return validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "vista"})
			}
			if len(p.Vista) > 0 {
				var o map[string]json.RawMessage
				if json.Unmarshal(p.Vista, &o) != nil || o == nil {
					return noValida("vista")
				}
			}
		}
		if activas > 1 {
			return noValida("activa")
		}
	}
	return nil
}

type estadoVentana struct {
	Marco      Rect `json:"marco"`
	Maximizada bool `json:"maximizada"`
}

// Guardar sustituye la sesión y anota la distribución de la configuración
// de monitores actual.
func (a *Almacen) Guardar(ctx context.Context, e Estado) error {
	if err := validar(e); err != nil {
		return err
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return noDisponible(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	for _, q := range []string{`DELETE FROM sesion`, `DELETE FROM ventana`} {
		if _, err = tx.ExecContext(ctx, q); err != nil {
			return noDisponible(err)
		}
	}
	marcos := map[string]Rect{}
	for i, v := range e.Ventanas {
		ev, _ := json.Marshal(estadoVentana{Marco: v.Marco, Maximizada: v.Maximizada}) //nolint:errchkjson // tipos simples
		if _, err = tx.ExecContext(ctx, `INSERT INTO ventana(id, orden, estado) VALUES (?, ?, ?)`, v.ID, i, string(ev)); err != nil {
			return noDisponible(err)
		}
		marcos[v.ID] = v.Marco
		for j, p := range v.Pestanas {
			if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO documento(id, revision) VALUES (?, 0)`, p.DocumentoID); err != nil {
				return noDisponible(err)
			}
			vista := "{}"
			if len(p.Vista) > 0 {
				vista = string(p.Vista)
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO sesion(ventana, orden, documento_id, activo, disposicion) VALUES (?, ?, ?, ?, ?)`,
				v.ID, j, p.DocumentoID, p.Activa, vista); err != nil {
				return noDisponible(err)
			}
		}
	}
	if len(e.Monitores) > 0 {
		dist, _ := json.Marshal(marcos) //nolint:errchkjson // tipos simples
		if _, err = tx.ExecContext(ctx, `INSERT INTO distribucion(configuracion, ventanas, usada)
			VALUES (?, ?, (SELECT COALESCE(max(usada), 0) + 1 FROM distribucion))
			ON CONFLICT(configuracion) DO UPDATE SET ventanas = excluded.ventanas, usada = excluded.usada`,
			Configuracion(e.Monitores), string(dist)); err != nil {
			return noDisponible(err)
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM distribucion WHERE configuracion NOT IN (
			SELECT configuracion FROM distribucion ORDER BY usada DESC LIMIT ?)`, maxDistribuciones); err != nil {
			return noDisponible(err)
		}
	}
	return noDisponible(tx.Commit())
}

// Cargar lee la sesión guardada.
func (a *Almacen) Cargar(ctx context.Context) (Estado, error) {
	var e Estado
	filas, err := a.db.QueryContext(ctx, `SELECT id, estado FROM ventana ORDER BY orden`)
	if err != nil {
		return e, noDisponible(err)
	}
	for filas.Next() {
		var id, estado string
		if err = filas.Scan(&id, &estado); err != nil {
			_ = filas.Close()
			return e, noDisponible(err)
		}
		var ev estadoVentana
		_ = json.Unmarshal([]byte(estado), &ev) // un estado dañado deja el marco vacío, que Ajustar reubica
		e.Ventanas = append(e.Ventanas, Ventana{ID: id, Marco: ev.Marco, Maximizada: ev.Maximizada})
	}
	if err = filas.Close(); err != nil {
		return e, noDisponible(err)
	}
	for i := range e.Ventanas {
		pf, err := a.db.QueryContext(ctx, `SELECT documento_id, activo, disposicion FROM sesion WHERE ventana = ? ORDER BY orden`, e.Ventanas[i].ID)
		if err != nil {
			return e, noDisponible(err)
		}
		for pf.Next() {
			var p Pestana
			var vista string
			if err = pf.Scan(&p.DocumentoID, &p.Activa, &vista); err != nil {
				_ = pf.Close()
				return e, noDisponible(err)
			}
			if vista != "{}" {
				p.Vista = json.RawMessage(vista)
			}
			e.Ventanas[i].Pestanas = append(e.Ventanas[i].Pestanas, p)
		}
		if err = pf.Close(); err != nil {
			return e, noDisponible(err)
		}
	}
	return e, nil
}

// Configuracion identifica un conjunto de monitores sin depender del orden.
func Configuracion(ms []Monitor) string {
	partes := make([]string, 0, len(ms))
	for _, m := range ms {
		partes = append(partes, fmt.Sprintf("%s|%d,%d,%d,%d", m.ID, m.Area.X, m.Area.Y, m.Area.Ancho, m.Area.Alto))
	}
	slices.Sort(partes)
	s := sha256.Sum256([]byte(strings.Join(partes, ";")))
	return hex.EncodeToString(s[:16])
}

// Distribucion devuelve los marcos guardados para esta configuración de
// monitores, para recuperar la distribución al reconectar (CA-018).
func (a *Almacen) Distribucion(ctx context.Context, ms []Monitor) (map[string]Rect, bool, error) {
	var datos string
	err := a.db.QueryRowContext(ctx, `SELECT ventanas FROM distribucion WHERE configuracion = ?`, Configuracion(ms)).Scan(&datos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, noDisponible(err)
	}
	// Una distribución dañada equivale a no tenerla: se reubica sin ella.
	var marcos map[string]Rect
	if errJSON := json.Unmarshal([]byte(datos), &marcos); errJSON != nil {
		return nil, false, nil //nolint:nilerr // dato local reconstruible
	}
	return marcos, true, nil
}

func interseccion(a, b Rect) (int, int) {
	ancho := min(a.X+a.Ancho, b.X+b.Ancho) - max(a.X, b.X)
	alto := min(a.Y+a.Alto, b.Y+b.Alto) - max(a.Y, b.Y)
	return max(ancho, 0), max(alto, 0)
}

// Visible indica si la barra de título queda en algún monitor lo bastante
// para arrastrar la ventana.
func Visible(r Rect, ms []Monitor) bool {
	if r.Ancho <= 0 || r.Alto <= 0 {
		return false
	}
	titulo := Rect{X: r.X, Y: r.Y, Ancho: r.Ancho, Alto: min(altoTitulo, r.Alto)}
	for _, m := range ms {
		if an, al := interseccion(titulo, m.Area); an >= anchoMinVisible && al >= altoMinVisible {
			return true
		}
	}
	return false
}

// Ajustar reubica en el monitor principal las ventanas que no serían
// accesibles con los monitores actuales y devuelve cuántas movió. La
// distribución anterior se conserva en la base para recuperarla.
func Ajustar(e Estado, actuales []Monitor) (Estado, int) {
	salida := Estado{Monitores: actuales, Ventanas: slices.Clone(e.Ventanas)}
	if len(actuales) == 0 {
		return salida, 0
	}
	destino := actuales[0]
	for _, m := range actuales {
		if m.Principal {
			destino = m
		}
	}
	movidas := 0
	for i, v := range salida.Ventanas {
		if Visible(v.Marco, actuales) {
			continue
		}
		area := destino.Area
		ancho := min(max(v.Marco.Ancho, 400), area.Ancho)
		alto := min(max(v.Marco.Alto, 300), area.Alto)
		salida.Ventanas[i].Marco = Rect{X: area.X + (area.Ancho-ancho)/2, Y: area.Y + (area.Alto-alto)/2, Ancho: ancho, Alto: alto}
		movidas++
	}
	return salida, movidas
}

// Programador decide cuándo reescribir la sesión: cada 30 s si hubo cambios
// y siempre al cerrar.
type Programador struct {
	ultimo time.Time
	sucio  bool
}

// Periodo de reescritura de la sesión.
const Periodo = 30 * time.Second

// NuevoProgramador empieza a contar desde ahora.
func NuevoProgramador(ahora time.Time) *Programador { return &Programador{ultimo: ahora} }

// Cambio anota un cambio de sesión.
func (p *Programador) Cambio() { p.sucio = true }

// Tic indica si toca escribir.
func (p *Programador) Tic(ahora time.Time) bool { return p.sucio && ahora.Sub(p.ultimo) >= Periodo }

// Hecho anota la escritura.
func (p *Programador) Hecho(ahora time.Time) { p.ultimo, p.sucio = ahora, false }
