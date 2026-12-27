package services

import (
	"context"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/validation"
)

// EventoEscenaLista avisa de que una escena aplicable está lista; la vista
// llama a Resultado (contracts/escena.md de 003).
const EventoEscenaLista = "escena:lista"

// EscenaListaEventoDTO es la carga de escena:lista.
type EscenaListaEventoDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    int64  `json:"revision"`
	OperacionID string `json:"operacionId"`
}

// OpcionesEscenaDTO son las opciones de representación: solo tokens.
type OpcionesEscenaDTO struct {
	Tema            string `json:"tema,omitempty"`
	Detalle         string `json:"detalle,omitempty"`
	VistaGuardadaID string `json:"vistaGuardadaId,omitempty"`
}

// SolicitudEscenaDTO pide una escena sin la fuente: Go toma el texto de la
// revisión indicada en 002. Una revisión ausente se rechaza (CA-099).
type SolicitudEscenaDTO struct {
	DocumentoID string            `json:"documentoId"`
	Revision    *int64            `json:"revision"`
	Lenguaje    string            `json:"lenguaje"`
	Opciones    OpcionesEscenaDTO `json:"opciones"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *SolicitudEscenaDTO) UnmarshalJSON(d []byte) error {
	type alias SolicitudEscenaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = SolicitudEscenaDTO(a)
	return err
}

// OperacionDTO identifica una operación de renderizado.
type OperacionDTO struct {
	OperacionID string `json:"operacionId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *OperacionDTO) UnmarshalJSON(d []byte) error {
	type alias OperacionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = OperacionDTO(a)
	return err
}

// RangoDTO en unidades UTF-16 de la revisión.
type RangoDTO struct {
	Desde int `json:"desde"`
	Hasta int `json:"hasta"`
}

// RectDTO es una geometría de la escena.
type RectDTO struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Ancho float64 `json:"ancho"`
	Alto  float64 `json:"alto"`
}

// PuntoEscenaDTO es un punto de una relación de la escena.
type PuntoEscenaDTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// MotorDTO identifica el motor que produjo la escena.
type MotorDTO struct {
	Nombre  string `json:"nombre"`
	Version string `json:"version"`
}

// ElementoDTO de la escena.
type ElementoDTO struct {
	ID        string    `json:"id"`
	Tipo      string    `json:"tipo"`
	Geometria RectDTO   `json:"geometria"`
	Estilo    string    `json:"estilo,omitempty"`
	Etiqueta  string    `json:"etiqueta,omitempty"`
	Rango     *RangoDTO `json:"rango,omitempty"`
	Padre     string    `json:"padre,omitempty"`
	// 006 RF-054e · Color de tabla o grupo y área deducida.
	Color           string    `json:"color,omitempty"`
	ColorOscuro     string    `json:"colorOscuro,omitempty"`
	Area            string    `json:"area,omitempty"`
	AreaColor       string    `json:"areaColor,omitempty"`
	AreaColorOscuro string    `json:"areaColorOscuro,omitempty"`
	Campo           *CampoDTO `json:"campo,omitempty"`
	// 009 RF-115a a c y 007 RF-112a.
	Forma       string      `json:"forma,omitempty"`
	Icono       string      `json:"icono,omitempty"`
	Estereotipo string      `json:"estereotipo,omitempty"`
	Declarado   *ColoresDTO `json:"declarado,omitempty"`
	// 008 RF-113b a d.
	Marcador string   `json:"marcador,omitempty"`
	Lanza    bool     `json:"lanza,omitempty"`
	Rotulo   *RectDTO `json:"rotulo,omitempty"`
	Vertical bool     `json:"vertical,omitempty"`
}

// ColoresDTO son los colores escritos en la fuente.
type ColoresDTO struct {
	Relleno string `json:"relleno,omitempty"`
	Borde   string `json:"borde,omitempty"`
	Texto   string `json:"texto,omitempty"`
}

// CampoDTO describe una columna de tabla (006 RF-054b).
type CampoDTO struct {
	Tipo    string `json:"tipo,omitempty"`
	Familia string `json:"familia"`
	Nulable bool   `json:"nulable,omitempty"`
	PK      bool   `json:"pk,omitempty"`
	FK      bool   `json:"fk,omitempty"`
	Unico   bool   `json:"unico,omitempty"`
	Indice  bool   `json:"indice,omitempty"`

	Visibilidad string `json:"visibilidad,omitempty"`
	Estatico    bool   `json:"estatico,omitempty"`
	Abstracto   bool   `json:"abstracto,omitempty"`
	Extra       string `json:"extra,omitempty"`
}

// RelacionDTO de la escena.
type RelacionDTO struct {
	ID           string           `json:"id"`
	Tipo         string           `json:"tipo"`
	Origen       string           `json:"origen"`
	Destino      string           `json:"destino"`
	Puntos       []PuntoEscenaDTO `json:"puntos"`
	Estilo       string           `json:"estilo,omitempty"`
	Cardinalidad string           `json:"cardinalidad,omitempty"`
	Rango        *RangoDTO        `json:"rango,omitempty"`
	Etiqueta     string           `json:"etiqueta,omitempty"`
	Trazo        string           `json:"trazo,omitempty"`
	Grueso       bool             `json:"grueso,omitempty"`
	PuntaOrigen  string           `json:"puntaOrigen,omitempty"`
	PuntaDestino string           `json:"puntaDestino,omitempty"`
	Color        string           `json:"color,omitempty"`
	Rotulo       *RectDTO         `json:"rotulo,omitempty"`
}

// EscenaDTO es la escena vigente u obsoleta de una revisión.
type EscenaDTO struct {
	DocumentoID string        `json:"documentoId"`
	Revision    int64         `json:"revision"`
	Estado      string        `json:"estado"`
	Motor       MotorDTO      `json:"motor"`
	Elementos   []ElementoDTO `json:"elementos"`
	Relaciones  []RelacionDTO `json:"relaciones"`
	Limites     RectDTO       `json:"limites"`
}

// DiagnosticoDTO sin texto libre: la interfaz compone el texto (RF-101).
type DiagnosticoDTO struct {
	Codigo      string            `json:"codigo"`
	Gravedad    string            `json:"gravedad"`
	Clase       string            `json:"clase"`
	Rango       *RangoDTO         `json:"rango,omitempty"`
	Parametros  map[string]string `json:"parametros,omitempty"`
	DocumentoID string            `json:"documentoId"`
}

// ResultadoEscenaDTO es el estado de una operación: aceptada no es terminada.
type ResultadoEscenaDTO struct {
	OperacionID  string           `json:"operacionId"`
	Terminada    bool             `json:"terminada"`
	Estado       string           `json:"estado,omitempty"`
	Escena       *EscenaDTO       `json:"escena,omitempty"`
	Diagnosticos []DiagnosticoDTO `json:"diagnosticos"`
}

func rangoDTO(r *diagrams.Rango) *RangoDTO {
	if r == nil {
		return nil
	}
	return &RangoDTO{Desde: r.Desde, Hasta: r.Hasta}
}

func rectDTO(r diagrams.Rect) RectDTO { return RectDTO{X: r.X, Y: r.Y, Ancho: r.Ancho, Alto: r.Alto} }

// cajaDTO es la geometría opcional de un rótulo.
func cajaDTO(r *diagrams.Rect) *RectDTO {
	if r == nil {
		return nil
	}
	x := rectDTO(*r)
	return &x
}

func escenaDTO(e *diagrams.Escena) *EscenaDTO {
	if e == nil {
		return nil
	}
	out := &EscenaDTO{DocumentoID: e.DocumentoID, Revision: e.Revision, Estado: string(e.Estado),
		Motor: MotorDTO{Nombre: e.Motor.Nombre, Version: e.Motor.Version}, Limites: rectDTO(e.Limites),
		Elementos: make([]ElementoDTO, 0, len(e.Elementos)), Relaciones: make([]RelacionDTO, 0, len(e.Relaciones))}
	for _, el := range e.Elementos {
		x := ElementoDTO{ID: string(el.ID), Tipo: el.Tipo, Geometria: rectDTO(el.Geometria),
			Estilo: el.Estilo, Etiqueta: el.Etiqueta, Rango: rangoDTO(el.Rango), Padre: string(el.Padre),
			Color: el.Color, ColorOscuro: el.ColorOscuro, Area: el.Area, AreaColor: el.AreaColor, AreaColorOscuro: el.AreaColorOscuro}
		if el.Campo != nil {
			c := CampoDTO(*el.Campo)
			x.Campo = &c
		}
		x.Forma, x.Icono, x.Estereotipo = el.Forma, el.Icono, el.Estereotipo
		if el.Declarado != nil {
			c := ColoresDTO(*el.Declarado)
			x.Declarado = &c
		}
		x.Marcador, x.Lanza, x.Vertical = el.Marcador, el.Lanza, el.Vertical
		x.Rotulo = cajaDTO(el.Rotulo)
		out.Elementos = append(out.Elementos, x)
	}
	for _, r := range e.Relaciones {
		x := RelacionDTO{ID: string(r.ID), Tipo: r.Tipo, Origen: string(r.Origen), Destino: string(r.Destino),
			Estilo: r.Estilo, Cardinalidad: r.Cardinalidad, Rango: rangoDTO(r.Rango), Puntos: make([]PuntoEscenaDTO, 0, len(r.Puntos)),
			Etiqueta: r.Etiqueta, Trazo: r.Trazo, Grueso: r.Grueso, PuntaOrigen: r.PuntaOrigen, PuntaDestino: r.PuntaDestino, Color: r.Color}
		x.Rotulo = cajaDTO(r.Rotulo)
		for _, p := range r.Puntos {
			x.Puntos = append(x.Puntos, PuntoEscenaDTO{X: p.X, Y: p.Y})
		}
		out.Relaciones = append(out.Relaciones, x)
	}
	return out
}

func diagnosticosDTO(ds []diagrams.Diagnostico) []DiagnosticoDTO {
	out := make([]DiagnosticoDTO, 0, len(ds))
	for _, d := range ds {
		out = append(out, DiagnosticoDTO{Codigo: d.Codigo, Gravedad: string(d.Gravedad), Clase: string(d.Clase),
			Rango: rangoDTO(d.Rango), Parametros: d.Parametros, DocumentoID: d.DocumentoID})
	}
	return out
}

// RenderizadoService pide, consulta y cancela escenas (003 T013).
type RenderizadoService struct{ n *Nucleo }

// NuevoRenderizado crea el servicio.
func NuevoRenderizado(d *Dependencias) *RenderizadoService { return &RenderizadoService{n: nucleo(d)} }

// Solicitar acepta una solicitud de escena para la revisión vigente.
func (s *RenderizadoService) Solicitar(x SolicitudEscenaDTO) (OperacionDTO, error) {
	if x.Revision == nil {
		return OperacionDTO{}, validation.Nuevo(diagrams.CodigoRevisionDesconocida, nil)
	}
	inst, err := s.n.docs.Instantanea(x.DocumentoID)
	if err != nil {
		if validation.Es(err, documents.CodigoNoEncontrado) {
			return OperacionDTO{}, validation.Nuevo(diagrams.CodigoRevisionDesconocida, nil)
		}
		return OperacionDTO{}, err
	}
	texto, vigente := s.n.docs.Texto(x.DocumentoID)
	if *x.Revision != vigente {
		return OperacionDTO{}, validation.Nuevo(diagrams.CodigoRevisionDesconocida, nil)
	}
	s.n.mu.Lock()
	s.n.lenguajes[x.DocumentoID] = diagrams.Lenguaje(x.Lenguaje)
	s.n.mu.Unlock()
	id, err := s.n.escenas.Solicitar(diagrams.SolicitudEscena{
		DocumentoID: x.DocumentoID, Revision: vigente, Lenguaje: diagrams.Lenguaje(x.Lenguaje), Sintaxis: diagrams.SintaxisDeTipo(inst.Tipo), Fuente: texto,
		Opciones: diagrams.Opciones{Tema: x.Opciones.Tema, Detalle: x.Opciones.Detalle, VistaGuardadaID: x.Opciones.VistaGuardadaID},
	})
	return OperacionDTO{OperacionID: id}, err
}

// Resultado devuelve el estado de la operación y, al terminar, su escena.
func (s *RenderizadoService) Resultado(x OperacionDTO) (ResultadoEscenaDTO, error) {
	r, terminada, err := s.n.escenas.Resultado(x.OperacionID)
	if err != nil {
		return ResultadoEscenaDTO{}, err
	}
	out := ResultadoEscenaDTO{OperacionID: x.OperacionID, Terminada: terminada, Diagnosticos: diagnosticosDTO(r.Diagnosticos)}
	if terminada {
		out.Estado = string(r.Estado)
		out.Escena = escenaDTO(r.Escena)
	}
	return out, nil
}

// Cancelar pide cancelar; una operación desconocida o terminada no hace nada.
func (s *RenderizadoService) Cancelar(x OperacionDTO) error {
	s.n.escenas.Cancelar(x.OperacionID)
	return nil
}

var _ = context.Background // el servicio no recibe ctx (convención de services)
