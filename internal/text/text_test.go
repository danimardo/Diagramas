package text

import (
	"testing"
	"unicode/utf8"
)

// 002 T031 (R1-04): los rangos de los contratos van en unidades de código
// UTF-16, como CodeMirror y los analizadores JS; Go trabaja en bytes UTF-8.

func TestConversionUTF16Bytes(t *testing.T) {
	s := "año ñ 😀 é\U0001F680x" // tilde, eñe, emoji (par sustituto) y otro emoji
	casos := []struct {
		u16   int
		bytes int
	}{
		{0, 0},
		{1, 1},   // a
		{2, 3},   // ñ ocupa 2 bytes y 1 unidad
		{6, 8},   // tras "año ñ "
		{8, 12},  // 😀: 2 unidades, 4 bytes
		{9, 13},  // espacio
		{10, 15}, // é
		{12, 19}, // 🚀
		{13, 20}, // x
	}
	for _, c := range casos {
		b, err := BytesDesdeUTF16(s, c.u16)
		if err != nil || b != c.bytes {
			t.Fatalf("BytesDesdeUTF16(%d) = %d, %v; se esperaba %d", c.u16, b, err, c.bytes)
		}
		u, err := UTF16DesdeBytes(s, c.bytes)
		if err != nil || u != c.u16 {
			t.Fatalf("UTF16DesdeBytes(%d) = %d, %v; se esperaba %d", c.bytes, u, err, c.u16)
		}
	}
	if n := LongitudUTF16(s); n != 13 {
		t.Fatalf("LongitudUTF16 = %d", n)
	}
}

func TestPosicionDentroDeParSustitutoRechazada(t *testing.T) {
	s := "a😀b"
	if _, err := BytesDesdeUTF16(s, 2); err == nil {
		t.Fatal("una posición entre las dos mitades de un par sustituto debe rechazarse")
	}
	if _, err := BytesDesdeUTF16(s, 5); err == nil {
		t.Fatal("una posición fuera del texto debe rechazarse")
	}
	if _, err := BytesDesdeUTF16(s, -1); err == nil {
		t.Fatal("una posición negativa debe rechazarse")
	}
	if _, err := UTF16DesdeBytes(s, 2); err == nil {
		t.Fatal("un byte en mitad de una runa debe rechazarse")
	}
}

func TestReemplazarRango(t *testing.T) {
	s := "Table ñandú {}"
	r, err := Reemplazar(s, 6, 11, "😀")
	if err != nil || r != "Table 😀 {}" {
		t.Fatalf("Reemplazar = %q, %v", r, err)
	}
	if _, err := Reemplazar(s, 8, 7, "x"); err == nil {
		t.Fatal("un rango invertido debe rechazarse")
	}
	if !utf8.ValidString(r) {
		t.Fatal("el resultado debe ser UTF-8 válido")
	}
}

func FuzzIdaYVuelta(f *testing.F) {
	f.Add("año 😀 ñ", 3)
	f.Add("", 0)
	f.Fuzz(func(t *testing.T, s string, u16 int) {
		if !utf8.ValidString(s) {
			return
		}
		b, err := BytesDesdeUTF16(s, u16)
		if err != nil {
			return
		}
		u, err := UTF16DesdeBytes(s, b)
		if err != nil || u != u16 {
			t.Fatalf("ida y vuelta de %d en %q: %d %v", u16, s, u, err)
		}
	})
}
