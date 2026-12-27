package styles

import (
	"errors"
	"fmt"
)

// ContrasteTexto es el mínimo de WCAG 2.2 AA para texto normal.
const ContrasteTexto = 4.5

// tinte es la proporción de color con la que se tiñe la cabecera de una tabla
// o el fondo de una zona.
const tinte = 0.15

func mezclar(a, b [3]uint8, p float64) [3]uint8 {
	var out [3]uint8
	for i := range out {
		out[i] = uint8(float64(a[i])*p + float64(b[i])*(1-p) + 0.5)
	}
	return out
}

// AdaptarTexto devuelve, para cada tema, el color más parecido al dado que se
// lee como texto sobre el lienzo y sobre su propio tinte: se acerca al negro
// en el tema claro y al blanco en el oscuro (006 RF-054e).
func AdaptarTexto(color string) (claro, oscuro string, err error) {
	c, ok := parsearColor(color)
	if !ok {
		return "", "", errors.New("styles: color no válido")
	}
	tk, err := CargarTokens()
	if err != nil {
		return "", "", err
	}
	adaptar := func(tema string, hacia [3]uint8) string {
		lienzo, _ := parsearColor(tk.Temas[tema].Lienzo)
		x := c
		for p := 1.0; p >= 0; p -= 0.04 {
			x = mezclar(c, hacia, p)
			// El margen cubre superficies un punto más oscuras o claras que el lienzo.
			if relacion(x, lienzo) >= ContrasteTexto+0.3 && relacion(x, mezclar(x, lienzo, tinte)) >= ContrasteTexto {
				break
			}
		}
		return fmt.Sprintf("#%02X%02X%02X", x[0], x[1], x[2])
	}
	return adaptar("claro", [3]uint8{}), adaptar("oscuro", [3]uint8{255, 255, 255}), nil
}
