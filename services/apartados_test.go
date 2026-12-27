package services

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"diagramas/internal/validation"
)

// 002 T099 (RF-014, CA-014a): las carpetas de cambios apartados se listan y
// solo se abre o se borra algo directamente dentro de <datos>/pendientes.

// apartada crea en pendientes una carpeta como las que deja apartar.
func (e *entorno002) apartada(t *testing.T, nombre string, conProyecto bool) string {
	t.Helper()
	dir := filepath.Join(e.datos, "pendientes", nombre)
	if conProyecto {
		copiarArbol(t, "../tests/fixtures/proyectos/ventas", dir)
		return dir
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	escribir(t, filepath.Join(dir, "suelto.txt"), "12345")
	return dir
}

func nombres(x ApartadosDTO) []string {
	var r []string
	for _, c := range x.Carpetas {
		r = append(r, c.Nombre)
	}
	return r
}

// crearEnlace crea un enlace de carpeta: unión en Windows, simbólico en el resto.
func crearEnlace(t *testing.T, destino, enlace string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		if err := os.Symlink(destino, enlace); err != nil {
			t.Fatal(err)
		}
		return
	}
	crearUnion(t, destino, enlace)
}

func TestApartadosListaProyectoFechaYTamano(t *testing.T) {
	e := nuevo002(t)
	if x, err := e.c.Historial.CambiosApartados(); err != nil || len(x.Carpetas) != 0 || x.PuedeAbrir {
		t.Fatalf("sin carpetas: %+v %v", x, err)
	}
	dir := e.apartada(t, "8a2d-20261201-090000", true)
	e.apartada(t, "otra-20261215-120000-2", false)
	escribir(t, filepath.Join(e.datos, "pendientes", "archivo.txt"), "no es una carpeta")
	crearEnlace(t, t.TempDir(), filepath.Join(e.datos, "pendientes", "enlace-20261220-000000"))
	x, err := e.c.Historial.CambiosApartados()
	if err != nil || !slices.Equal(nombres(x), []string{"otra-20261215-120000-2", "8a2d-20261201-090000"}) {
		t.Fatalf("lista: %+v %v", x, err)
	}
	if c := x.Carpetas[0]; c.Proyecto != "" || c.Bytes != 5 || c.Fecha != "2026-12-15T12:00:00Z" {
		t.Fatalf("sin proyecto: %+v", c)
	}
	if c := x.Carpetas[1]; c.Proyecto != "Ventas" || c.Bytes <= 0 || c.Fecha != "2026-12-01T09:00:00Z" || c.Ruta != dir {
		t.Fatalf("con proyecto: %+v", c)
	}
}

func TestApartadosSoloActuaDentroDePendientes(t *testing.T) {
	e := nuevo002(t)
	var abiertas []string
	e.d.AbrirCarpetaSistema = func(r string) error { abiertas = append(abiertas, r); return nil }
	dir := e.apartada(t, "a-20261201-090000", false)
	fuera := t.TempDir()
	escribir(t, filepath.Join(fuera, "intacto.txt"), "intacto")
	enlace := filepath.Join(e.datos, "pendientes", "enlace")
	crearEnlace(t, fuera, enlace)
	escribir(t, filepath.Join(e.datos, "pendientes", "archivo.txt"), "x")
	for _, n := range []string{"", ".", "..", "../trabajo", `..\trabajo`, "a-20261201-090000/suelto.txt", fuera, "enlace", "archivo.txt", "no-existe"} {
		r := RefApartadoDTO{Nombre: n}
		if err := e.c.Historial.AbrirApartado(r); !validation.Es(err, CodigoApartadoNoValido) {
			t.Errorf("abrir %q: %v", n, err)
		}
		if err := e.c.Historial.EliminarApartado(r); !validation.Es(err, CodigoApartadoNoValido) {
			t.Errorf("eliminar %q: %v", n, err)
		}
	}
	if len(abiertas) != 0 || leer(t, filepath.Join(fuera, "intacto.txt")) != "intacto" || !existe(enlace) || !existe(e.datos) {
		t.Fatalf("se tocó algo: %v", abiertas)
	}
	if err := e.c.Historial.AbrirApartado(RefApartadoDTO{Nombre: filepath.Base(dir)}); err != nil || !slices.Equal(abiertas, []string{dir}) {
		t.Fatalf("abrir: %v %v", abiertas, err)
	}
	// Un enlace dentro de la carpeta se quita sin tocar su destino.
	crearEnlace(t, fuera, filepath.Join(dir, "dentro"))
	if err := e.c.Historial.EliminarApartado(RefApartadoDTO{Nombre: filepath.Base(dir)}); err != nil {
		t.Fatal(err)
	}
	if existe(dir) || leer(t, filepath.Join(fuera, "intacto.txt")) != "intacto" {
		t.Fatal("eliminar")
	}
}

func TestApartadosNoBorraLoAbiertoNiAbreSinSistema(t *testing.T) {
	e := nuevo002(t)
	dir := e.apartada(t, "a-20261201-090000", true)
	r := RefApartadoDTO{Nombre: filepath.Base(dir)}
	if err := e.c.Historial.AbrirApartado(r); !validation.Es(err, CodigoAbrirNoDisponible) {
		t.Fatalf("sin sistema: %v", err)
	}
	if _, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: dir}); err != nil {
		t.Fatal(err)
	}
	if err := e.c.Historial.EliminarApartado(r); !validation.Es(err, CodigoApartadoEnUso) || !existe(dir) {
		t.Fatalf("proyecto abierto: %v", err)
	}
}

func TestApartadosNoBorraConUnDocumentoSueltoAbierto(t *testing.T) {
	e := nuevo002(t)
	dir := e.apartada(t, "a-20261201-090000", true)
	if _, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: filepath.Join(dir, "modelos", "ventas.dbml")}); err != nil {
		t.Fatal(err)
	}
	if err := e.c.Historial.EliminarApartado(RefApartadoDTO{Nombre: filepath.Base(dir)}); !validation.Es(err, CodigoApartadoEnUso) || !existe(dir) {
		t.Fatalf("documento abierto: %v", err)
	}
}
