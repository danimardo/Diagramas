package styles

import (
	"hash/fnv"
	"strings"
)

// Categorias es el número de tonos de la paleta (cat-0 a cat-7).
const Categorias = 8

// Repartir da a cada clave, en el orden en que aparece en la fuente, el tono
// que le corresponde por su nombre y, si está cogido, el siguiente libre: lo
// que se añade al final no cambia el tono de lo anterior.
func Repartir(claves []string) []int {
	out := make([]int, len(claves))
	var cogido [Categorias]bool
	for n, clave := range claves {
		h := fnv.New32a()
		_, _ = h.Write([]byte(clave))
		i := int(h.Sum32() % Categorias)
		for d := range Categorias {
			if j := (i + d) % Categorias; !cogido[j] {
				i = j
				break
			}
		}
		cogido[i] = true
		out[n] = i
	}
	return out
}

// Legible devuelve el color del texto, los iconos y las marcas sobre un fondo
// elegido: negro o blanco, el que más contraste dé. Cualquier fondo admite así
// al menos 4,5:1 (005 RF-154a). false si el fondo no es un color.
func Legible(fondo string) (string, bool) {
	c, ok := parsearColor(fondo)
	if !ok {
		return "", false
	}
	if relacion(c, [3]uint8{}) >= relacion(c, [3]uint8{255, 255, 255}) {
		return "#000000", true
	}
	return "#FFFFFF", true
}

// Tinta devuelve, para un elemento cuyo fondo eligió la persona (ajuste, regla
// o estilo) sin fijar el color del texto, el color de texto, iconos y marcas en
// el tema claro y en el oscuro (005 RF-154a). false si no hace falta.
func Tinta(valores []ValorResuelto) (claro, oscuro string, ok bool) {
	fondo := ""
	for _, v := range valores {
		if v.Origen == OrigenTema || v.Origen == OrigenTipo {
			continue
		}
		switch v.Propiedad {
		case "texto":
			return "", "", false
		case "relleno":
			fondo = v.Valor
		}
	}
	token, esToken := strings.CutPrefix(fondo, PrefijoToken)
	if !esToken {
		c, es := Legible(fondo)
		return c, c, es
	}
	// Las categorías cambian de tono con el tema; las superficies ya llevan el
	// texto del tema.
	n, ok := strings.CutPrefix(token, "cat-")
	if !ok || len(n) != 1 || n[0] < '0' || n[0] > '7' {
		return "", "", false
	}
	tk, err := CargarTokens()
	if err != nil {
		return "", "", false
	}
	i := int(n[0] - '0')
	var tonos [2]string
	for k, tema := range []string{"claro", "oscuro"} {
		c := tk.Temas[tema].Categorias
		if i >= len(c) {
			return "", "", false
		}
		tonos[k], _ = Legible(c[i])
	}
	return tonos[0], tonos[1], true
}
