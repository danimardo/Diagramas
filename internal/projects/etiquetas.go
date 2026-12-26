package projects

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// CodigoEtiquetaNoValida: una etiqueta de documento no cumple su formato
// (011 RF-034). Parámetro motivo.
const CodigoEtiquetaNoValida = "PRY-ETIQUETA-NO-VALIDA"

// Topes de las etiquetas de un documento (contracts/manifiesto.md).
const (
	maxEtiquetas = 20
	maxEtiqueta  = 64
)

func etiquetaNoValida(motivo string) error {
	return validation.Nuevo(CodigoEtiquetaNoValida, map[string]string{"motivo": motivo})
}

// normalizarEtiquetas recorta, descarta las vacías y las repetidas (sin
// distinguir mayúsculas) y rechaza comas, controles y excesos.
func normalizarEtiquetas(es []string) ([]string, error) {
	var out []string
	for _, e := range es {
		e = strings.TrimSpace(e)
		switch {
		case e == "" || slices.ContainsFunc(out, func(x string) bool { return strings.EqualFold(x, e) }):
			continue
		case !utf8.ValidString(e) || strings.ContainsRune(e, ',') || strings.ContainsFunc(e, unicode.IsControl):
			return nil, etiquetaNoValida("caracteres")
		case utf8.RuneCountInString(e) > maxEtiqueta:
			return nil, etiquetaNoValida("longitud")
		}
		out = append(out, e)
		if len(out) > maxEtiquetas {
			return nil, etiquetaNoValida("numero")
		}
	}
	return out, nil
}

// Etiquetar sustituye las etiquetas de un documento. Un rechazo no cambia nada.
func (m *Manifiesto) Etiquetar(id string, etiquetas []string) error {
	es, err := normalizarEtiquetas(etiquetas)
	if err != nil {
		return err
	}
	for i := range m.Documentos {
		if m.Documentos[i].ID == id {
			m.Documentos[i].Etiquetas = es
			return nil
		}
	}
	return ilegible("documento-desconocido")
}
