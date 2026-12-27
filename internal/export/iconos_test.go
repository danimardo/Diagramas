package export

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Los trazos que copia la exportación son los del catálogo de la interfaz.
func TestIconosIgualQueElCatalogo(t *testing.T) {
	datos, err := os.ReadFile("../../frontend/src/design-system/icons/catalog.ts")
	if err != nil {
		t.Fatal(err)
	}
	catalogo := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*"?([\w-]+)"?: ("(?:[^"\\]|\\.)*"|'[^']*')`).FindAllStringSubmatch(string(datos), -1) {
		catalogo[m[1]] = strings.ReplaceAll(m[2][1:len(m[2])-1], `\"`, `"`)
	}
	if len(iconos) != 14 {
		t.Fatalf("iconos: %d", len(iconos))
	}
	for nombre, trazo := range iconos {
		if catalogo[nombre] != trazo {
			t.Errorf("%s difiere del catálogo", nombre)
		}
		if figs, err := figurasIcono(nombre); err != nil || len(figs) == 0 {
			t.Errorf("%s no se lee: %v", nombre, err)
		}
	}
}
