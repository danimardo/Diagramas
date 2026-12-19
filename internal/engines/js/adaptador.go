package js

import (
	"context"
	"encoding/json"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// maxSalidaEscena acota la decodificación de la salida de un paquete.
const maxSalidaEscena = MaxSalidaPorOmision

// Adaptador implementa diagrams.Motor sobre una función de un paquete JS.
// La función recibe la solicitud como objeto JSON (solicitudJS) y devuelve un
// ResultadoEscena con los nombres de campo del contrato en camelCase. Los
// lenguajes de 006 a 009 pueden usarlo tal cual o envolver Anfitrion.Ejecutar
// con su propia conversión.
type Adaptador struct {
	Anfitrion *Anfitrion
	Paquete   string
	Funcion   string
	Caps      diagrams.Capacidades
}

// solicitudJS es la forma JSON de diagrams.SolicitudEscena para el paquete.
type solicitudJS struct {
	DocumentoID string     `json:"documentoId"`
	Revision    int64      `json:"revision"`
	Lenguaje    string     `json:"lenguaje"`
	Fuente      string     `json:"fuente"`
	Opciones    opcionesJS `json:"opciones"`
	OperacionID string     `json:"operacionId"`
}

type opcionesJS struct {
	Tema            string `json:"tema,omitempty"`
	Detalle         string `json:"detalle,omitempty"`
	VistaGuardadaID string `json:"vistaGuardadaId,omitempty"`
}

// Capacidades devuelve las capacidades declaradas.
func (m *Adaptador) Capacidades() diagrams.Capacidades { return m.Caps }

// Renderizar ejecuta la función del paquete y decodifica estrictamente su
// salida. Una salida que no es un ResultadoEscena es REN-MOTOR-FALLO con
// motivo salida-no-valida; la validación de la escena la hace el
// planificador de internal/rendering.
func (m *Adaptador) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	entrada, err := json.Marshal(solicitudJS{
		DocumentoID: s.DocumentoID, Revision: s.Revision, Lenguaje: string(s.Lenguaje), Fuente: s.Fuente,
		Opciones:    opcionesJS{Tema: s.Opciones.Tema, Detalle: s.Opciones.Detalle, VistaGuardadaID: s.Opciones.VistaGuardadaID},
		OperacionID: s.OperacionID,
	})
	if err != nil {
		return diagrams.ResultadoEscena{}, fallo("entrada-no-valida")
	}
	salida, err := m.Anfitrion.Ejecutar(ctx, m.Paquete, m.Funcion, entrada)
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	var r diagrams.ResultadoEscena
	if err := validation.DecodificarEstricto(salida, &r, maxSalidaEscena); err != nil || r.Estado == "" {
		return diagrams.ResultadoEscena{}, fallo("salida-no-valida")
	}
	r.OperacionID = s.OperacionID
	return r, nil
}
