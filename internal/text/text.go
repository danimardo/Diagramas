// Package text convierte posiciones entre unidades de código UTF-16, que
// usan los contratos, CodeMirror y los analizadores JS, y bytes UTF-8, que
// usa Go (002 T031, R1-04).
package text

import (
	"unicode/utf16"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// CodigoPosicionNoValida indica una posición fuera del texto, negativa o en
// mitad de un carácter.
const CodigoPosicionNoValida = "TXT-POSICION-NO-VALIDA"

func noValida() error { return validation.Nuevo(CodigoPosicionNoValida, nil) }

func unidades(r rune) int {
	if r == utf8.RuneError {
		return 1
	}
	return utf16.RuneLen(r)
}

// LongitudUTF16 devuelve la longitud de s en unidades de código UTF-16.
func LongitudUTF16(s string) int {
	n := 0
	for _, r := range s {
		n += unidades(r)
	}
	return n
}

// BytesDesdeUTF16 convierte una posición UTF-16 en un desplazamiento en bytes.
// Rechaza posiciones negativas, fuera del texto o entre las dos mitades de un
// par sustituto.
func BytesDesdeUTF16(s string, pos int) (int, error) {
	if pos < 0 {
		return 0, noValida()
	}
	u := 0
	for i, r := range s {
		if u == pos {
			return i, nil
		}
		u += unidades(r)
		if u > pos {
			return 0, noValida()
		}
	}
	if u == pos {
		return len(s), nil
	}
	return 0, noValida()
}

// UTF16DesdeBytes convierte un desplazamiento en bytes en una posición
// UTF-16. Rechaza desplazamientos fuera del texto o en mitad de una runa.
func UTF16DesdeBytes(s string, b int) (int, error) {
	if b < 0 || b > len(s) {
		return 0, noValida()
	}
	if b < len(s) && !utf8.RuneStart(s[b]) {
		return 0, noValida()
	}
	return LongitudUTF16(s[:b]), nil
}

// Reemplazar sustituye el rango UTF-16 [desde, hasta) de s por nuevo.
func Reemplazar(s string, desde, hasta int, nuevo string) (string, error) {
	if desde > hasta {
		return "", noValida()
	}
	i, err := BytesDesdeUTF16(s, desde)
	if err != nil {
		return "", err
	}
	j, err := BytesDesdeUTF16(s, hasta)
	if err != nil {
		return "", err
	}
	return s[:i] + nuevo + s[j:], nil
}
