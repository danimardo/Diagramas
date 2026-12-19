package sequence

import (
	"diagramas/internal/diagrams"
	"diagramas/internal/text"
)

// ComprobarDiagnosticos verifica la forma de los diagnósticos y que sus
// rangos caben en la fuente sin partir caracteres. Lo usan las pruebas y el
// fuzzing de los tres analizadores; devuelve el primer diagnóstico erróneo.
func ComprobarDiagnosticos(fuente string, ds []diagrams.Diagnostico) (diagrams.Diagnostico, bool) {
	for _, d := range ds {
		if d.Validar() != nil || d.Rango == nil {
			return d, false
		}
		if _, err := text.BytesDesdeUTF16(fuente, d.Rango.Desde); err != nil {
			return d, false
		}
		if _, err := text.BytesDesdeUTF16(fuente, d.Rango.Hasta); err != nil {
			return d, false
		}
	}
	return diagrams.Diagnostico{}, true
}
