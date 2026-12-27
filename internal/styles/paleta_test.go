package styles

import (
	"fmt"
	"testing"
)

// 005 RF-154a: sobre cualquier fondo el texto elegido cumple AA.
func TestLegibleCumpleAA(t *testing.T) {
	for r := 0; r < 256; r += 17 {
		for g := 0; g < 256; g += 17 {
			for b := 0; b < 256; b += 17 {
				fondo := fmt.Sprintf("#%02X%02X%02X", r, g, b)
				tinta, ok := Legible(fondo)
				if !ok {
					t.Fatal(fondo)
				}
				if c, _ := Contraste(tinta, fondo); c < ContrasteTexto {
					t.Fatalf("%s sobre %s: %.2f", tinta, fondo, c)
				}
			}
		}
	}
	if x, _ := Legible("#FF00FF"); x != "#000000" {
		t.Errorf("magenta: %s", x)
	}
	if x, _ := Legible("#800000"); x != "#FFFFFF" {
		t.Errorf("granate: %s", x)
	}
	if _, ok := Legible("rojo"); ok {
		t.Error("admite un color no válido")
	}
}

// 007 RF-112a y 009 RF-115c: añadir al final no cambia lo anterior.
func TestRepartirEstable(t *testing.T) {
	a := Repartir([]string{"a", "b", "c"})
	b := Repartir([]string{"a", "b", "c", "d"})
	vistos := map[int]bool{}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("cambia: %v %v", a, b)
		}
		if vistos[a[i]] {
			t.Fatalf("repetido: %v", a)
		}
		vistos[a[i]] = true
	}
	if got := Repartir(make([]string, 20)); len(got) != 20 {
		t.Fatal(got)
	}
}
