package paquetes

import (
	"errors"
	"strings"
	"testing"
)

func TestLeerRechazaNombresNoValidos(t *testing.T) {
	for _, n := range []string{"", "../dbml", "DBML", "dbml.js", ".gitkeep"} {
		if _, err := Leer(n); !errors.Is(err, ErrNoGenerado) {
			t.Errorf("Leer(%q) = %v; se esperaba ErrNoGenerado", n, err)
		}
	}
}

func TestLeerDesconocido(t *testing.T) {
	if _, err := Leer("inexistente"); !errors.Is(err, ErrNoGenerado) {
		t.Fatalf("Leer(inexistente) = %v", err)
	}
}

// El paquete DBML debe estar generado antes de las pruebas (tarea motores:js).
func TestLeerDBML(t *testing.T) {
	codigo, err := Leer("dbml")
	if err != nil {
		t.Fatalf("Leer(dbml): %v", err)
	}
	if !strings.Contains(codigo, "analizarDbml") {
		t.Fatal("el paquete dbml no define analizarDbml")
	}
}
