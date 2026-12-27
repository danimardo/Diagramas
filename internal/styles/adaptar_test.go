package styles

import "testing"

// 006 RF-054e: cada color de la paleta se lee como texto sobre el tinte de su
// zona, y cualquier color de la fuente queda legible en los dos temas.
func TestPaletaYColoresAdaptadosCumplenAA(t *testing.T) {
	tk, err := CargarTokens()
	if err != nil {
		t.Fatal(err)
	}
	for tema, x := range tk.Temas {
		lienzo, _ := parsearColor(x.Lienzo)
		for i, hex := range x.Categorias {
			c, _ := parsearColor(hex)
			if r := relacion(c, mezclar(c, lienzo, 0.07)); r < ContrasteTexto {
				t.Errorf("%s cat-%d sobre su tinte: %.2f", tema, i, r)
			}
		}
	}
	for _, color := range []string{"#fff", "#000000", "#FFFF00", "#ff00ff", "#3498db", "#111827"} {
		claro, oscuro, err := AdaptarTexto(color)
		if err != nil {
			t.Fatal(err)
		}
		for tema, v := range map[string]string{"claro": claro, "oscuro": oscuro} {
			if r, _ := Contraste(v, tk.Temas[tema].Lienzo); r < ContrasteTexto {
				t.Errorf("%s en %s → %s: %.2f", color, tema, v, r)
			}
		}
	}
	if _, _, err := AdaptarTexto("rojo"); err == nil {
		t.Error("un valor que no es color se rechaza")
	}
}
