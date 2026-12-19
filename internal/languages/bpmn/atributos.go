package bpmn

import (
	"diagramas/internal/xmlsafe"
)

// atributoFuente es un atributo tal como aparece en la etiqueta de apertura,
// con rangos en bytes de la fuente: el atributo entero (del nombre a la
// comilla de cierre) y su valor sin comillas.
type atributoFuente struct {
	Nombre                 string // nombre cualificado tal como se escribió
	Desde, Hasta           int
	ValorDesde, ValorHasta int
}

func espacioXML(b byte) bool { return b == ' ' || b == '\t' || b == '\r' || b == '\n' }

// atributosFuente lee los atributos de la etiqueta de apertura de un nodo.
// La revisión ya garantizó que la etiqueta está bien formada; ante algo
// inesperado devuelve lo leído hasta ese punto.
func atributosFuente(doc *xmlsafe.Documento, i int) []atributoFuente {
	n := doc.Nodos[i]
	s := doc.Fuente
	p, fin := n.Desde+1, n.FinApertura
	for p < fin && !espacioXML(s[p]) && s[p] != '/' && s[p] != '>' {
		p++
	}
	var out []atributoFuente
	for p < fin {
		for p < fin && espacioXML(s[p]) {
			p++
		}
		if p >= fin || s[p] == '/' || s[p] == '>' {
			break
		}
		a := atributoFuente{Desde: p}
		for p < fin && s[p] != '=' && !espacioXML(s[p]) {
			p++
		}
		a.Nombre = s[a.Desde:p]
		for p < fin && espacioXML(s[p]) {
			p++
		}
		if p >= fin || s[p] != '=' {
			break
		}
		p++
		for p < fin && espacioXML(s[p]) {
			p++
		}
		if p >= fin || (s[p] != '"' && s[p] != '\'') {
			break
		}
		q := s[p]
		p++
		a.ValorDesde = p
		for p < fin && s[p] != q {
			p++
		}
		if p >= fin {
			break
		}
		a.ValorHasta = p
		p++
		a.Hasta = p
		out = append(out, a)
	}
	return out
}

// atributoLocal busca un atributo sin prefijo por nombre.
func atributoLocal(doc *xmlsafe.Documento, i int, nombre string) (atributoFuente, bool) {
	for _, a := range atributosFuente(doc, i) {
		if a.Nombre == nombre {
			return a, true
		}
	}
	return atributoFuente{}, false
}
