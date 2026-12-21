package policy

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// CA-076: comparar fechas antes y después del aniversario. El fin de soporte
// no bloquea por sí solo el uso; solo rige la mínima firmada.
func TestSoporteNoBloquea(t *testing.T) {
	sucesora := time.Date(2027, 3, 1, 10, 0, 0, 0, time.UTC)
	fin := FinSoporte(sucesora)
	if want := time.Date(2028, 3, 1, 10, 0, 0, 0, time.UTC); !fin.Equal(want) {
		t.Fatalf("fin de soporte %v, quiero %v", fin, want)
	}
	antes, despues := fin.Add(-time.Hour), fin.Add(time.Hour)
	if !EnSoporte(antes, sucesora) || EnSoporte(despues, sucesora) {
		t.Fatal("ventana de 12 meses desde la sucesora (RNF-076)")
	}
	g := NuevaGuarda("1.4.0")
	for _, ahora := range []time.Time{antes, despues} {
		_ = ahora // la guarda no depende de la fecha: no hay reloj que inyectar
		if err := g.Permitir(OpEditar); err != nil {
			t.Fatalf("fuera de soporte y sin mínima superior no se bloquea: %v", err)
		}
	}
	// Bisiesto: del 29-02 se pasa al 01-03 del año siguiente sin error.
	if got := FinSoporte(time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)); got.Month() != time.March {
		t.Fatalf("bisiesto: %v", got)
	}
}

// T021: lo que dice docs/publicacion.md sobre el soporte coincide con el
// código: 12 meses, sin bloqueo por sí solo, y plataformas acreditadas solo
// con T019 en Windows x64.
func TestPublicacionDocumentaElSoporte(t *testing.T) {
	b, err := os.ReadFile("../../docs/publicacion.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, trozo := range []string{
		"RNF-076", fmt.Sprintf("%d meses", MesesSoporte), "no bloquea por sí solo",
		"RNF-084", "RNF-085", "T019", "Windows x64",
	} {
		if !strings.Contains(doc, trozo) {
			t.Errorf("docs/publicacion.md no menciona %q", trozo)
		}
	}
	// En el instante exacto del aniversario la ventana ya se cerró.
	sucesora := time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC)
	if EnSoporte(FinSoporte(sucesora), sucesora) || !EnSoporte(FinSoporte(sucesora).Add(-time.Nanosecond), sucesora) {
		t.Fatal("el límite de la ventana es exclusivo")
	}
}
