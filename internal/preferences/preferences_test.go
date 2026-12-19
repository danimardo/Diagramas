package preferences

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/validation"
)

func abrir(t *testing.T, ruta string) *Servicio {
	t.Helper()
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	s, err := Abrir(context.Background(), ruta, reloj)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Cerrar() })
	return s
}

func TestValoresIniciales(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	p, err := s.Obtener()
	if err != nil {
		t.Fatal(err)
	}
	if p.Idioma != "sistema" || p.Apariencia != "sistema" || p.Efectos != "automatico" || s.Ilegible() {
		t.Fatalf("iniciales %+v", p)
	}
}

func TestActualizarYPersistir(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	casos := []struct{ clave, valor string }{
		{"idioma", "fr"}, {"apariencia", "oscuro"}, {"efectos", "sin-efectos"},
	}
	for _, c := range casos {
		if _, err := s.Actualizar(c.clave, c.valor); err != nil {
			t.Fatalf("%s=%s: %v", c.clave, c.valor, err)
		}
	}
	s.Cerrar()
	s2 := abrir(t, ruta)
	p, _ := s2.Obtener()
	if p.Idioma != "fr" || p.Apariencia != "oscuro" || p.Efectos != "sin-efectos" {
		t.Fatalf("no persistido: %+v", p)
	}
}

func TestRechazos(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	casos := []struct{ clave, valor, codigo string }{
		{"idioma", "de", CodigoValorNoAdmitido},
		{"apariencia", "azul", CodigoValorNoAdmitido},
		{"efectos", "", CodigoValorNoAdmitido},
		{"zoom", "2", CodigoClaveDesconocida},
		{strings.Repeat("k", 65), "x", validation.CodigoTope},
		{"idioma", strings.Repeat("v", 4097), validation.CodigoTope},
	}
	for _, c := range casos {
		_, err := s.Actualizar(c.clave, c.valor)
		if !validation.Es(err, c.codigo) {
			t.Fatalf("%q=%q: %v, se esperaba %s", c.clave[:min(len(c.clave), 10)], c.valor[:min(len(c.valor), 10)], err, c.codigo)
		}
	}
	p, _ := s.Obtener()
	if p.Idioma != "sistema" || p.Apariencia != "sistema" || p.Efectos != "automatico" {
		t.Fatalf("un rechazo no debe cambiar nada: %+v", p)
	}
}

func TestClavesDesconocidasSeConservan(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	if _, err := s.base.DB().ExecContext(t.Context(), `INSERT INTO preferencias(clave, valor) VALUES ('futura', '42')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Actualizar("idioma", "en"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restablecer(); err != nil {
		t.Fatal(err)
	}
	var v string
	if err := s.base.DB().QueryRowContext(t.Context(), `SELECT valor FROM preferencias WHERE clave='futura'`).Scan(&v); err != nil || v != "42" {
		t.Fatalf("clave desconocida perdida: %v %q", err, v)
	}
}

func TestIlegibleNoEscribeYRestablece(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "preferencias.db")
	basura := []byte("contenido que no es SQLite y no debe tocarse jamás.")
	// T052 (R1-05): el historial de 002 vive en otra base del mismo directorio.
	historial := filepath.Join(dir, "historial.db")
	contenidoHistorial := []byte("historial de 002")
	if err := os.WriteFile(historial, contenidoHistorial, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, basura, 0o600); err != nil {
		t.Fatal(err)
	}
	s := abrir(t, ruta)
	if !s.Ilegible() {
		t.Fatal("debe quedar en estado Ilegible")
	}
	p, err := s.Obtener()
	if err != nil || p.Idioma != "sistema" {
		t.Fatalf("debe usar los valores iniciales: %+v %v", p, err)
	}
	if _, err := s.Actualizar("idioma", "en"); !validation.Es(err, CodigoSoloLectura) {
		t.Fatalf("Actualizar en Ilegible: %v", err)
	}
	datos, _ := os.ReadFile(ruta)
	if string(datos) != string(basura) {
		t.Fatal("el archivo ilegible no debe modificarse antes de restablecer")
	}
	if _, err := s.Restablecer(); err != nil {
		t.Fatalf("restablecer: %v", err)
	}
	if d, err := os.ReadFile(historial); err != nil || string(d) != string(contenidoHistorial) {
		t.Fatalf("restablecer las preferencias no debe tocar historial.db: %v", err)
	}
	if s.Ilegible() {
		t.Fatal("tras restablecer debe volver a Normal")
	}
	renombrado := filepath.Join(dir, "preferencias.db.ilegible-20261219T100000Z")
	if d, err := os.ReadFile(renombrado); err != nil || string(d) != string(basura) {
		t.Fatalf("el original debe conservarse como %s: %v", renombrado, err)
	}
	if _, err := s.Actualizar("idioma", "en"); err != nil {
		t.Fatalf("tras restablecer debe poder escribirse: %v", err)
	}
}

func TestResolucion(t *testing.T) {
	casos := []struct{ pref, sistema, esperado string }{
		{"sistema", "fr-FR", "fr"},
		{"sistema", "pt-BR", "pt"},
		{"sistema", "de-DE", "es"},
		{"sistema", "", "es"},
		{"en", "fr-FR", "en"},
	}
	for _, c := range casos {
		if got := ResolverIdioma(c.pref, c.sistema); got != c.esperado {
			t.Fatalf("ResolverIdioma(%q,%q)=%q", c.pref, c.sistema, got)
		}
	}
	if ResolverApariencia("sistema", true) != "oscuro" || ResolverApariencia("sistema", false) != "claro" || ResolverApariencia("claro", true) != "claro" {
		t.Fatal("ResolverApariencia")
	}
}
