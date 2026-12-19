package session

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T017 (RF-006, RF-018, CA-006, CA-018): sesión local de ventanas y
// pestañas, reubicación fuera de pantalla y distribución por monitores.

func nuevaBase(t *testing.T) *Almacen {
	t.Helper()
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return Nuevo(b.DB())
}

var (
	principal = Monitor{ID: `\\.\DISPLAY1`, Area: Rect{X: 0, Y: 0, Ancho: 1920, Alto: 1040}, Principal: true}
	derecha   = Monitor{ID: `\\.\DISPLAY2`, Area: Rect{X: 1920, Y: 0, Ancho: 2560, Alto: 1400}}
	arriba    = Monitor{ID: `\\.\DISPLAY3`, Area: Rect{X: 0, Y: -1080, Ancho: 1920, Alto: 1040}}
)

func estadoTresMonitores() Estado {
	vista := json.RawMessage(`{"cursor":{"linea":12,"columna":4},"zoom":1.25}`)
	return Estado{
		Monitores: []Monitor{principal, derecha, arriba},
		Ventanas: []Ventana{
			{ID: "v1", Marco: Rect{X: 100, Y: 100, Ancho: 1200, Alto: 800}, Pestanas: []Pestana{
				{DocumentoID: "d1", Vista: vista}, {DocumentoID: "d2", Activa: true},
			}},
			{ID: "v2", Marco: Rect{X: 2200, Y: 100, Ancho: 1600, Alto: 1000}, Pestanas: []Pestana{{DocumentoID: "d3", Activa: true}}},
			{ID: "v3", Marco: Rect{X: 200, Y: -900, Ancho: 1000, Alto: 700}, Maximizada: true, Pestanas: []Pestana{{DocumentoID: "d4", Activa: true}}},
		},
	}
}

func TestGuardarYCargarConservaOrdenYVista(t *testing.T) {
	a := nuevaBase(t)
	e := estadoTresMonitores()
	if err := a.Guardar(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	c, err := a.Cargar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Ventanas) != 3 || c.Ventanas[0].ID != "v1" || c.Ventanas[2].ID != "v3" {
		t.Fatalf("ventanas: %+v", c.Ventanas)
	}
	p := c.Ventanas[0].Pestanas
	if len(p) != 2 || p[0].DocumentoID != "d1" || p[1].DocumentoID != "d2" || !p[1].Activa || p[0].Activa {
		t.Fatalf("pestañas en orden con la activa: %+v", p)
	}
	var vista map[string]any
	if err = json.Unmarshal(p[0].Vista, &vista); err != nil || vista["zoom"] != 1.25 {
		t.Fatalf("estado de navegación: %s %v", p[0].Vista, err)
	}
	if !c.Ventanas[2].Maximizada || c.Ventanas[1].Marco != e.Ventanas[1].Marco {
		t.Fatalf("marcos: %+v", c.Ventanas)
	}
	// Reescribir sustituye la sesión anterior.
	e.Ventanas = e.Ventanas[:1]
	if err = a.Guardar(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if c, _ = a.Cargar(t.Context()); len(c.Ventanas) != 1 {
		t.Fatalf("reescritura: %+v", c.Ventanas)
	}
}

func TestValidacionDeLaSesion(t *testing.T) {
	a := nuevaBase(t)
	e := estadoTresMonitores()
	e.Ventanas[0].Pestanas[0].Vista = json.RawMessage(`[1,2]`)
	if err := a.Guardar(t.Context(), e); !validation.Es(err, CodigoSesionNoValida) {
		t.Fatalf("vista que no es un objeto: %v", err)
	}
	e = estadoTresMonitores()
	e.Ventanas[0].Pestanas[0].Activa = true // dos activas
	if err := a.Guardar(t.Context(), e); !validation.Es(err, CodigoSesionNoValida) {
		t.Fatalf("dos pestañas activas: %v", err)
	}
	e = estadoTresMonitores()
	e.Ventanas[0].Pestanas[0].Vista = json.RawMessage(`{"x":"` + string(make([]byte, MaxVista)) + `"}`)
	if err := a.Guardar(t.Context(), e); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("vista demasiado grande: %v", err)
	}
}

// CA-018: desconectar dos monitores y reabrir.
func TestReubicarYRecuperarDistribucion(t *testing.T) {
	a := nuevaBase(t)
	original := estadoTresMonitores()
	if err := a.Guardar(t.Context(), original); err != nil {
		t.Fatal(err)
	}
	cargado, _ := a.Cargar(t.Context())
	ajustado, movidas := Ajustar(cargado, []Monitor{principal})
	if movidas != 2 {
		t.Fatalf("dos ventanas quedaban fuera: %d", movidas)
	}
	for _, v := range ajustado.Ventanas {
		if !Visible(v.Marco, []Monitor{principal}) {
			t.Fatalf("ventana %s inaccesible: %+v", v.ID, v.Marco)
		}
		if v.Marco.Ancho > principal.Area.Ancho || v.Marco.Alto > principal.Area.Alto {
			t.Fatalf("ventana %s mayor que la pantalla: %+v", v.ID, v.Marco)
		}
	}
	if ajustado.Ventanas[0].Marco != original.Ventanas[0].Marco {
		t.Fatal("una ventana visible no se mueve")
	}
	// Se trabaja con un monitor y se guarda; la distribución de tres se conserva.
	if err := a.Guardar(t.Context(), ajustado); err != nil {
		t.Fatal(err)
	}
	marcos, ok, err := a.Distribucion(t.Context(), []Monitor{arriba, principal, derecha})
	if err != nil || !ok {
		t.Fatalf("distribución de tres monitores: %v %v", ok, err)
	}
	for _, v := range original.Ventanas {
		if marcos[v.ID] != v.Marco {
			t.Fatalf("ventana %s: %+v", v.ID, marcos[v.ID])
		}
	}
	if _, ok, _ = a.Distribucion(t.Context(), []Monitor{principal, {ID: "otro", Area: Rect{Ancho: 800, Alto: 600}}}); ok {
		t.Fatal("una configuración desconocida no tiene distribución")
	}
}

func TestVisible(t *testing.T) {
	m := []Monitor{principal}
	casos := map[Rect]bool{
		{X: 100, Y: 100, Ancho: 800, Alto: 600}:  true,
		{X: 1880, Y: 100, Ancho: 800, Alto: 600}: false, // solo 40 px de barra de título
		{X: 1700, Y: 100, Ancho: 800, Alto: 600}: true,
		{X: 100, Y: -500, Ancho: 800, Alto: 600}: false, // barra de título fuera
		{X: 100, Y: 1030, Ancho: 800, Alto: 600}: false,
		{X: -700, Y: 100, Ancho: 800, Alto: 600}: true,
		{X: 100, Y: 100, Ancho: 0, Alto: 0}:      false,
	}
	for r, esperado := range casos {
		if Visible(r, m) != esperado {
			t.Fatalf("%+v: se esperaba %v", r, esperado)
		}
	}
}

// Reescritura al cerrar y cada 30 s con cambios.
func TestProgramador(t *testing.T) {
	t0 := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	p := NuevoProgramador(t0)
	if p.Tic(t0.Add(time.Minute)) {
		t.Fatal("sin cambios no se escribe")
	}
	p.Cambio()
	if p.Tic(t0.Add(29 * time.Second)) {
		t.Fatal("antes de 30 s no se escribe")
	}
	if !p.Tic(t0.Add(30 * time.Second)) {
		t.Fatal("a los 30 s con cambios se escribe")
	}
	p.Hecho(t0.Add(30 * time.Second))
	p.Cambio()
	if p.Tic(t0.Add(45 * time.Second)) {
		t.Fatal("30 s desde la última escritura")
	}
	if !p.Tic(t0.Add(61 * time.Second)) {
		t.Fatal("siguiente escritura")
	}
}
