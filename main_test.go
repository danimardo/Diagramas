package main

import (
	"os"
	"reflect"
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
	campos := reflect.TypeOf(services.Conjunto{})
	if n := strings.Count(string(fuente), "application.NewService(c."); n != campos.NumField() {
		t.Fatalf("main.go registra %d servicios y Conjunto tiene %d", n, campos.NumField())
	}
	for i := 0; i < campos.NumField(); i++ {
		if !strings.Contains(string(fuente), "application.NewService(c."+campos.Field(i).Name+")") {
			t.Fatalf("main.go no registra %s", campos.Field(i).Name)
		}
	}
}
