package documents

import (
	"errors"

	"diagramas/internal/text"
	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

// BytesDeArchivo convierte el texto de un documento en los bytes que se
// escriben en disco. Un .bpmn que declara ISO-8859-1 conserva esa
// codificación; si un carácter no cabe devuelve DOC-CARACTER-NO-ADMITIDO y no
// se escribe nada. Los demás se escriben en UTF-8.
func BytesDeArchivo(tipo, texto string) ([]byte, error) {
	if tipo != "bpmn" {
		return []byte(texto), nil
	}
	datos, err := xmlsafe.Codificar(texto)
	if e, ok := errors.AsType[*xmlsafe.Error](err); ok {
		return nil, validation.Nuevo(CodigoCaracterNoAdmitido, map[string]string{"caracter": e.Caracter, "codificacion": e.Codificacion})
	}
	return datos, err
}

// CambioAUTF8 devuelve el cambio que pasa la declaración de un .bpmn de
// ISO-8859-1 a UTF-8. ok es falso si no hace falta.
func CambioAUTF8(tipo, texto string) (c Cambio, ok bool) {
	if tipo != "bpmn" {
		return Cambio{}, false
	}
	desde, hasta, ok := xmlsafe.DeclaracionLatin1(texto)
	if !ok {
		return Cambio{}, false
	}
	return Cambio{Desde: text.LongitudUTF16(texto[:desde]), Hasta: text.LongitudUTF16(texto[:hasta]), Texto: "UTF-8"}, true
}
