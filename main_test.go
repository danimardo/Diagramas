package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"diagramas/services"
)

// TestComposicionRegistraTodoElConjunto evita que la composición registre
// menos o más servicios que los que comprueba la prueba de superficie.
func TestComposicionRegistraTodoElConjunto(t *testing.T) {
	fuente, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	campos := reflect.TypeFor[services.Conjunto]()
	if n := strings.Count(string(fuente), "application.NewService(c."); n != campos.NumField() {
		t.Fatalf("main.go registra %d servicios y Conjunto tiene %d", n, campos.NumField())
	}
	for field := range campos.Fields() {
		if !strings.Contains(string(fuente), "application.NewService(c."+field.Name+")") {
			t.Fatalf("main.go no registra %s", field.Name)
		}
	}
}

// RF-008: si la base del historial no abre, el arranque sigue con una base
// temporal sin protección en lugar de detenerse.
func TestHistorialIlegibleArrancaDegradado(t *testing.T) {
	datos := t.TempDir()
	if err := os.Mkdir(filepath.Join(datos, "historial.db"), 0o700); err != nil {
		t.Fatal(err)
	}
	b, temporal, err := abrirHistorial(t.Context(), datos)
	if err != nil || b == nil || temporal == "" {
		t.Fatalf("degradado: %v %q %v", b, temporal, err)
	}
	t.Cleanup(func() { _ = b.Cerrar(); _ = os.RemoveAll(temporal) })
	if err = b.DB().PingContext(t.Context()); err != nil {
		t.Fatal(err)
	}

	sano := t.TempDir()
	b2, temporal, err := abrirHistorial(t.Context(), sano)
	if err != nil || temporal != "" {
		t.Fatalf("sano: %q %v", temporal, err)
	}
	_ = b2.Cerrar()
}

// 002: la segunda instancia admite los archivos .seq (tipo «diagrams»).
func TestTiposAdmitidosIncluyeSeq(t *testing.T) {
	for _, ext := range []string{".seq", ".puml", ".bpmn", ".diagramas"} {
		if !slices.Contains(tiposAdmitidos, ext) {
			t.Errorf("tiposAdmitidos no incluye %s", ext)
		}
	}
}
