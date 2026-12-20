package editing

import (
	"errors"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// AplicarCambios devuelve el texto con los cambios aplicados. Los cambios
// están sobre el texto original y no se solapan; se aplican de atrás hacia
// delante para que las posiciones sigan siendo válidas.
func AplicarCambios(texto string, cambios []languages.Cambio) (string, error) {
	orden := slices.Clone(cambios)
	slices.SortStableFunc(orden, func(a, b languages.Cambio) int { return b.Desde - a.Desde })
	for i := range orden {
		if orden[i].Desde > orden[i].Hasta || (i > 0 && orden[i].Hasta > orden[i-1].Desde) {
			return "", noValida("cambios")
		}
	}
	var err error
	for _, c := range orden {
		if texto, err = text.Reemplazar(texto, c.Desde, c.Hasta, c.Texto); err != nil {
			return "", noValida("cambios")
		}
	}
	return texto, nil
}

// enOrdenDescendente devuelve los cambios en el orden en que AplicarCambios
// de 002 (que aplica uno tras otro) produce el mismo texto.
func enOrdenDescendente(cambios []languages.Cambio) []languages.Cambio {
	orden := slices.Clone(cambios)
	slices.SortStableFunc(orden, func(a, b languages.Cambio) int { return b.Desde - a.Desde })
	return orden
}

// desplazar mueve los cambios de un fragmento que empieza en base (UTF-16).
func desplazar(cambios []languages.Cambio, base int) []languages.Cambio {
	out := make([]languages.Cambio, len(cambios))
	for i, c := range cambios {
		out[i] = languages.Cambio{Desde: c.Desde + base, Hasta: c.Hasta + base, Texto: c.Texto}
	}
	return out
}

// traducirError convierte los errores de edición de un lenguaje en los de
// 010: «no admitida» conserva el motivo y «no válida» el campo. El código del
// lenguaje viaja en el parámetro codigo.
func traducirError(err error) error {
	v, ok := errors.AsType[*validation.Error](err)
	if !ok {
		return err
	}
	if strings.HasPrefix(v.Codigo, "EDI-") || strings.HasPrefix(v.Codigo, "DOC-") {
		return err
	}
	switch {
	case strings.HasSuffix(v.Codigo, "-NO-ADMITIDA"), v.Codigo == "SEQ-EDICION-CAMBIA-ESTRUCTURA":
		motivo := v.Parametros["motivo"]
		if motivo == "" {
			motivo = v.Codigo
		}
		return validation.Nuevo(CodigoNoAdmitida, map[string]string{"motivo": motivo, "codigo": v.Codigo})
	case strings.HasSuffix(v.Codigo, "-FUENTE-CON-ERRORES"):
		return validation.Nuevo(CodigoNoAdmitida, map[string]string{"motivo": MotivoFuenteConErrores, "codigo": v.Codigo})
	case strings.HasPrefix(v.Codigo, "REN-"), strings.HasPrefix(v.Codigo, "VAL-"):
		return err
	}
	campo := v.Parametros["campo"]
	if campo == "" {
		campo = "parametros"
	}
	return validation.Nuevo(CodigoNoValida, map[string]string{"campo": campo, "codigo": v.Codigo})
}

// errores cuenta los diagnósticos de gravedad error por código, para
// comprobar que una edición no añade ninguno.
func errores(ds []diagrams.Diagnostico) map[string]int {
	out := map[string]int{}
	for _, d := range ds {
		if d.Gravedad == diagrams.Error {
			out[d.Codigo]++
		}
	}
	return out
}

// sinErroresNuevos indica si despues no tiene más errores de ningún código
// que antes.
func sinErroresNuevos(antes, despues []diagrams.Diagnostico) bool {
	a := errores(antes)
	for c, n := range errores(despues) {
		if n > a[c] {
			return false
		}
	}
	return true
}

func verificacionFallida(motivo string) error {
	return validation.Nuevo(CodigoVerificacionFalla, map[string]string{"motivo": motivo})
}

// solapaError indica si [desde, hasta) se solapa con el rango de algún
// diagnóstico de error. Un error sin rango afecta a toda la fuente.
func solapaError(ds []diagrams.Diagnostico, desde, hasta int) bool {
	for _, d := range ds {
		if d.Gravedad != diagrams.Error {
			continue
		}
		if d.Rango == nil {
			return true
		}
		if d.Rango.Desde < hasta && desde < d.Rango.Hasta || d.Rango.Desde == d.Rango.Hasta && desde <= d.Rango.Desde && d.Rango.Desde < hasta {
			return true
		}
	}
	return false
}

func parametro(op OperacionGrafica, clave string) string { return op.Parametros[clave] }

func ambigua(motivo string) error {
	return validation.Nuevo(CodigoAmbigua, map[string]string{"motivo": motivo})
}

func etiquetaLimpia(s string) string { return strings.TrimSpace(s) }
