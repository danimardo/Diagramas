package adaptador

import (
	"regexp"
	"strings"

	"diagramas/internal/languages"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Códigos de la edición mínima (matriz de D-007-3).
const (
	CodigoFuenteConErrores        = "SEQ-EDICION-FUENTE-CON-ERRORES"
	CodigoParticipanteDesconocido = "SEQ-PARTICIPANTE-DESCONOCIDO"
	CodigoParticipanteImplicito   = "SEQ-PARTICIPANTE-IMPLICITO"
	CodigoEtiquetaNoValida        = "SEQ-ETIQUETA-NO-VALIDA"
)

var (
	reComoInsensible = regexp.MustCompile(`(?i)\s+as\s+`)
	reColorFinal     = regexp.MustCompile(`\s+#\S+\s*$`)
	reAdornos        = regexp.MustCompile(`(?i)\s+order\s+-?\d+|\s*<<[^>]*>>`)
)

// CambiarEtiqueta devuelve la edición mínima que cambia la etiqueta de un
// participante declarado: un único cambio dentro de su línea de
// declaración (OpCambiarEtiqueta). El resto de la fuente no se toca.
func CambiarEtiqueta(fuente string, s sequence.Sintaxis, alias, etiqueta string) ([]languages.Cambio, error) {
	etiqueta = strings.TrimSpace(etiqueta)
	if etiqueta == "" || strings.ContainsAny(etiqueta, "\r\n") || s == sequence.SintaxisPlantUML && strings.Contains(etiqueta, `"`) {
		return nil, validation.Nuevo(CodigoEtiquetaNoValida, nil)
	}
	r := Analizar(fuente, s)
	if r.Secuencia == nil || r.TieneErrores() {
		return nil, validation.Nuevo(CodigoFuenteConErrores, nil)
	}
	p := r.Secuencia.Participante(alias)
	switch {
	case p == nil:
		return nil, validation.Nuevo(CodigoParticipanteDesconocido, nil)
	case !p.Explicito:
		return nil, validation.Nuevo(CodigoParticipanteImplicito, nil)
	}
	ini, err := text.BytesDesdeUTF16(fuente, p.Rango.Desde)
	if err != nil {
		return nil, err
	}
	fin, err := text.BytesDesdeUTF16(fuente, p.Rango.Hasta)
	if err != nil {
		return nil, err
	}
	linea := fuente[ini:fin]
	var nueva string
	if s == sequence.SintaxisPlantUML {
		nueva = lineaPlantUML(linea, p.Alias, etiqueta)
	} else {
		previo := linea
		if loc := reComoInsensible.FindStringIndex(linea); loc != nil {
			previo = linea[:loc[0]]
		}
		nueva = previo + " as " + etiqueta
	}
	return []languages.Cambio{{Desde: p.Rango.Desde, Hasta: p.Rango.Hasta, Texto: nueva}}, nil
}

// lineaPlantUML reescribe «tipo "etiqueta" as alias», conservando el color,
// el orden y los estereotipos de la declaración.
func lineaPlantUML(linea, alias, etiqueta string) string {
	kw, _, _ := strings.Cut(linea, " ")
	color := strings.TrimSpace(reColorFinal.FindString(linea))
	adornos := strings.Join(reAdornos.FindAllString(linea, -1), "")
	nombre := alias
	if strings.IndexFunc(alias, func(r rune) bool { return !sequence.NombreSimple(r) }) >= 0 {
		nombre = `"` + alias + `"`
	}
	out := kw + ` "` + etiqueta + `" as ` + nombre + adornos
	if color != "" {
		out += " " + color
	}
	return out
}
