package services

import (
	"diagramas/internal/convert/sequence"
	"diagramas/internal/documents"
	modelo "diagramas/internal/languages/sequence"
	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// CodigoOrigenNoSecuencia: el documento no es de una sintaxis de secuencia.
const CodigoOrigenNoSecuencia = "SEQ-ORIGEN-NO-SECUENCIA"

// ConversionDTO pide el informe de conversión de una revisión (007,
// contracts/servicios.md).
type ConversionDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    *int64 `json:"revision"`
	Destino     string `json:"destino"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConversionDTO) UnmarshalJSON(d []byte) error {
	type alias ConversionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ConversionDTO(a)
	return err
}

// CrearConversionDTO añade la huella del informe aceptado (T022, R1-13).
type CrearConversionDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    *int64 `json:"revision"`
	Destino     string `json:"destino"`
	Huella      string `json:"huella,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CrearConversionDTO) UnmarshalJSON(d []byte) error {
	type alias CrearConversionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CrearConversionDTO(a)
	return err
}

// AvisoConversionDTO es una degradación o pérdida con su línea de origen.
type AvisoConversionDTO struct {
	Construccion string `json:"construccion"`
	LineaOrigen  int    `json:"lineaOrigen"`
	Estado       string `json:"estado"`
	Efecto       string `json:"efecto"`
}

// InformeConversionDTO lo comparten la revisión de conversión y la CLI.
type InformeConversionDTO struct {
	Origen         string               `json:"origen"`
	Destino        string               `json:"destino"`
	Avisos         []AvisoConversionDTO `json:"avisos"`
	TextoResultado string               `json:"textoResultado"`
	Huella         string               `json:"huella"`
}

// ConversionService convierte secuencias entre sintaxis creando siempre un
// documento nuevo (RF-108).
type ConversionService struct{ n *Nucleo }

// NuevoConversion crea el servicio.
func NuevoConversion(d *Dependencias) *ConversionService { return &ConversionService{n: nucleo(d)} }

// sintaxisDeTipo: tipo de documento de 002 → sintaxis. «diagrams» es el tipo
// de los archivos .seq (R-007, H-1).
var sintaxisDeTipo = map[string]modelo.Sintaxis{"plantuml": modelo.SintaxisPlantUML, "mermaid": modelo.SintaxisMermaid, "diagrams": modelo.SintaxisDiagrams}

var tipoDeSintaxis = map[modelo.Sintaxis]string{modelo.SintaxisPlantUML: "plantuml", modelo.SintaxisMermaid: "mermaid", modelo.SintaxisDiagrams: "diagrams"}

func (s *ConversionService) informe(id string, revision *int64, destino string) (sequence.InformeConversion, error) {
	i, err := s.n.docs.Instantanea(id)
	if err != nil {
		return sequence.InformeConversion{}, err
	}
	if revision == nil || *revision != i.Revision {
		return sequence.InformeConversion{}, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	origen, ok := sintaxisDeTipo[i.Tipo]
	if !ok {
		return sequence.InformeConversion{}, validation.Nuevo(CodigoOrigenNoSecuencia, nil)
	}
	return sequence.Convertir(i.Texto, origen, modelo.Sintaxis(destino))
}

// Previsualizar devuelve el informe sin crear nada.
func (s *ConversionService) Previsualizar(x ConversionDTO) (InformeConversionDTO, error) {
	inf, err := s.informe(x.DocumentoID, x.Revision, x.Destino)
	if err != nil {
		return InformeConversionDTO{}, err
	}
	out := InformeConversionDTO{Origen: string(inf.Origen), Destino: string(inf.Destino), TextoResultado: inf.Texto, Huella: inf.Huella, Avisos: []AvisoConversionDTO{}}
	for _, a := range inf.Avisos {
		out.Avisos = append(out.Avisos, AvisoConversionDTO{Construccion: a.Construccion, LineaOrigen: a.LineaOrigen, Estado: string(a.Estado), Efecto: a.Efecto})
	}
	return out, nil
}

// Crear recalcula el informe, exige la huella aceptada si hay avisos y crea
// un documento nuevo sin ruta con el resultado. La fuente no se modifica.
func (s *ConversionService) Crear(x CrearConversionDTO) (DocumentoDTO, error) {
	if err := s.n.exigir(policy.OpConvertir); err != nil {
		return DocumentoDTO{}, err
	}
	inf, err := s.informe(x.DocumentoID, x.Revision, x.Destino)
	if err != nil {
		return DocumentoDTO{}, err
	}
	if err = sequence.ComprobarConfirmacion(inf, x.Huella); err != nil {
		return DocumentoDTO{}, err
	}
	tipo, ok := tipoDeSintaxis[inf.Destino]
	if !ok {
		return DocumentoDTO{}, validation.Nuevo(documents.CodigoTipoNoAdmitido, nil)
	}
	docs := &DocumentosService{n: s.n}
	nuevo, err := docs.Nuevo(NuevoDTO{Tipo: tipo})
	if err != nil {
		return DocumentoDTO{}, err
	}
	if _, err = docs.AplicarCambios(CambiosDTO{DocumentoID: nuevo.ID, RevisionBase: nuevo.Revision,
		Cambios: []CambioDTO{{Desde: 0, Hasta: 0, Texto: inf.Texto}}, Grupo: "conversion", Origen: string(documents.OrigenCodigo)}); err != nil {
		s.n.docs.Cerrar(nuevo.ID)
		return DocumentoDTO{}, err
	}
	i, err := s.n.docs.Instantanea(nuevo.ID)
	if err != nil {
		return DocumentoDTO{}, err
	}
	return docs.dto(i), nil
}
