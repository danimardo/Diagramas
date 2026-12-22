package languages

import (
	"slices"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

func incumple(motivo string) error {
	return validation.Nuevo(CodigoContratoIncumplido, map[string]string{"motivo": motivo})
}

var gravedades = []diagrams.Gravedad{diagrams.Error, diagrams.Advertencia, diagrams.Recomendacion, diagrams.Informacion}

// rangoValido comprueba que [desde, hasta] está dentro del texto y que no
// parte un par subrogado.
func rangoValido(texto string, desde, hasta int) bool {
	if desde < 0 || hasta < desde {
		return false
	}
	if _, err := text.BytesDesdeUTF16(texto, desde); err != nil {
		return false
	}
	_, err := text.BytesDesdeUTF16(texto, hasta)
	return err == nil
}

// Verificar comprueba el contrato de un adaptador con una fuente y unos
// diagnósticos: es la prueba de contrato que reutilizan 006 a 009. Devuelve
// LEN-CONTRATO-INCUMPLIDO con el motivo del primer incumplimiento.
func Verificar(l Lenguaje, f Fuente, diagnosticos []diagrams.Diagnostico) error {
	for _, s := range l.Simbolos(f) {
		switch {
		case s.DocumentoID != f.DocumentoID:
			return incumple("simbolo-documento")
		case s.Nombre == "":
			return incumple("simbolo-nombre")
		case !rangoValido(f.Texto, s.Rango.Desde, s.Rango.Hasta):
			return incumple("simbolo-rango")
		}
	}
	codigos := map[string]bool{}
	for _, r := range l.Reglas() {
		switch {
		case r.Codigo == "":
			return incumple("regla-codigo")
		case codigos[r.Codigo]:
			return incumple("regla-duplicada")
		case !slices.Contains(gravedades, r.GravedadPorDefecto):
			return incumple("regla-gravedad")
		}
		codigos[r.Codigo] = true
	}
	ids := map[string]bool{}
	for _, c := range l.Correcciones(f, diagnosticos) {
		switch {
		case c.ID == "" || ids[c.ID]:
			return incumple("correccion-id")
		case c.DocumentoID != f.DocumentoID || c.RevisionBase != f.Revision:
			return incumple("correccion-revision")
		case !slices.ContainsFunc(diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == c.DiagnosticoCodigo }):
			return incumple("correccion-diagnostico")
		case len(c.Cambios) == 0:
			return incumple("correccion-cambios")
		}
		ids[c.ID] = true
		if err := verificarCambios(f, c.Cambios); err != nil {
			return err
		}
	}
	return nil
}

func verificarCambios(f Fuente, cambios []Cambio) error {
	orden := slices.Clone(cambios)
	slices.SortFunc(orden, func(a, b Cambio) int { return a.Desde - b.Desde })
	fin := 0
	for _, c := range orden {
		if !rangoValido(f.Texto, c.Desde, c.Hasta) {
			return incumple("correccion-rango")
		}
		if c.Desde < fin {
			return incumple("correccion-solape")
		}
		fin = c.Hasta
	}
	return nil
}
