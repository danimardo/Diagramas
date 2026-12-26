package styles

import (
	"regexp"
	"strconv"
)

var reToken = regexp.MustCompile(`^token:[a-z0-9-]{1,40}$`)

// GrosorMaximo es el mayor grosor de borde que se dibuja.
const GrosorMaximo = 16

// ValorSeguro indica si un valor puede llegar al dibujo. Las propiedades de
// color solo admiten un token o un color #RGB/#RRGGBB y el grosor un número
// entre 0 y GrosorMaximo: los archivos del proyecto no son de fiar y estos
// valores acaban en el CSS del lienzo. El resto de propiedades no se dibuja.
func ValorSeguro(propiedad, valor string) bool {
	switch propiedad {
	case "relleno", "borde", "texto":
		if reToken.MatchString(valor) {
			return true
		}
		_, ok := parsearColor(valor)
		return ok && len(valor) > 0 && valor[0] == '#'
	case "grosor":
		n, err := strconv.ParseFloat(valor, 64)
		return err == nil && n > 0 && n <= GrosorMaximo
	}
	return true
}
