package bpmn

import (
	"errors"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/xmlsafe"
)

// Códigos de diagnóstico de 008 (contracts/adaptador.md).
const (
	// CodigoXMLNoValido: el XML no está bien formado o bpmn-moddle no puede
	// leerlo como BPMN.
	CodigoXMLNoValido = "BPMN-XML-NO-VALIDO"
	// CodigoDTDRechazada: declaración DOCTYPE o ENTITY (R-001).
	CodigoDTDRechazada = "BPMN-DTD-RECHAZADA"
	// CodigoTopeSuperado: 16 MiB, 64 niveles o 25.000 elementos (VAL-003).
	CodigoTopeSuperado = "BPMN-TOPE-SUPERADO"
	// CodigoCodificacionNoAdmitida: codificación distinta de UTF-8 e
	// ISO-8859-1 (T016). Añadido por delegación.
	CodigoCodificacionNoAdmitida = "BPMN-CODIFICACION-NO-ADMITIDA"
)

// campoTope traduce el motivo de un tope al parámetro «campo».
var campoTope = map[xmlsafe.Motivo]string{
	xmlsafe.MotivoTamano:      "fuente",
	xmlsafe.MotivoProfundidad: "profundidad",
	xmlsafe.MotivoElementos:   "elementos",
}

// Revisar pasa la revisión XML por tokens (internal/xmlsafe) con los topes
// de VAL-003 y traduce un rechazo a un diagnóstico de error de sintaxis con
// su rango UTF-16. Devuelve el documento o el diagnóstico, nunca ambos.
func Revisar(fuente string) (*xmlsafe.Documento, *diagrams.Diagnostico) {
	doc, err := xmlsafe.Revisar(fuente, xmlsafe.TopesPorOmision)
	if err == nil {
		return doc, nil
	}
	d := &diagrams.Diagnostico{Codigo: CodigoXMLNoValido, Gravedad: diagrams.Error, Clase: diagrams.Sintaxis}
	var e *xmlsafe.Error
	if !errors.As(err, &e) {
		return nil, d
	}
	d.Rango = &diagrams.Rango{Desde: e.RangoUTF16.Desde, Hasta: e.RangoUTF16.Hasta}
	switch e.Motivo {
	case xmlsafe.MotivoDTD, xmlsafe.MotivoEntidad:
		d.Codigo = CodigoDTDRechazada
		d.Parametros = map[string]string{"declaracion": string(e.Motivo)}
	case xmlsafe.MotivoTamano, xmlsafe.MotivoProfundidad, xmlsafe.MotivoElementos:
		d.Codigo = CodigoTopeSuperado
		d.Parametros = map[string]string{"campo": campoTope[e.Motivo], "maximo": strconv.Itoa(e.Tope)}
	case xmlsafe.MotivoCodificacion:
		d.Codigo = CodigoCodificacionNoAdmitida
		c := e.Codificacion
		if c == "" {
			c = "UTF-8"
		}
		d.Parametros = map[string]string{"codificacion": c}
	}
	return nil, d
}
