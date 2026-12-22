package services

import (
	"slices"
	"sync"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// Eventos de la segunda ventana (005 T012, RF-017). El estado consultable con
// Estado prevalece sobre lienzo:ventana.
const (
	EventoVentanaLienzo     = "lienzo:ventana"
	EventoComplementoCambio = "lienzo:complemento"
)

// Códigos de VentanaLienzoService.
const (
	CodigoVentanaNoDisponible = "VEN-NO-DISPONIBLE"
	CodigoVentanaNoValida     = "VEN-SOLICITUD-NO-VALIDA"
)

const (
	maxTituloVentana  = 200
	topeSeleccionJSON = 4 << 20
	origenPrincipal   = "principal"
	origenLienzo      = "lienzo"
)

// VentanaLienzoDTO es el estado compartido por las dos ventanas: si el lienzo
// está fuera, qué documento muestra y qué hay seleccionado. Origen es la
// ventana que hizo el último cambio de selección.
type VentanaLienzoDTO struct {
	Disponible  bool     `json:"disponible"`
	Abierta     bool     `json:"abierta"`
	DocumentoID string   `json:"documentoId"`
	Lenguaje    string   `json:"lenguaje"`
	SoloLectura bool     `json:"soloLectura"`
	Seleccion   []string `json:"seleccion"`
	Origen      string   `json:"origen"`
}

// ComplementoCambioDTO es la carga de lienzo:complemento.
type ComplementoCambioDTO struct {
	DocumentoID    string `json:"documentoId"`
	RevisionVisual int64  `json:"revisionVisual"`
}

// AbrirVentanaLienzoDTO lleva el título ya traducido por la interfaz.
type AbrirVentanaLienzoDTO struct {
	Titulo string `json:"titulo"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AbrirVentanaLienzoDTO) UnmarshalJSON(d []byte) error {
	type alias AbrirVentanaLienzoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = AbrirVentanaLienzoDTO(a)
	return err
}

// SeleccionLienzoDTO es la selección de una de las dos ventanas.
type SeleccionLienzoDTO struct {
	DocumentoID string   `json:"documentoId"`
	Elementos   []string `json:"elementos"`
	Origen      string   `json:"origen"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *SeleccionLienzoDTO) UnmarshalJSON(d []byte) error {
	type alias SeleccionLienzoDTO
	a, err := decodificar[alias](d, topeSeleccionJSON)
	*x = SeleccionLienzoDTO(a)
	return err
}

// VentanaLienzoService lleva el lienzo a otra ventana. Hay una sola, y sigue
// al documento activo de la principal. No persiste nada.
type VentanaLienzoService struct {
	d         *Dependencias
	mu        sync.Mutex
	abierta   bool
	documento string
	seleccion []string
	origen    string
}

// NuevoVentanaLienzo crea el servicio.
func NuevoVentanaLienzo(d *Dependencias) *VentanaLienzoService {
	s := &VentanaLienzoService{d: d}
	if d != nil {
		d.ventanaLienzo = s
	}
	return s
}

// Estado devuelve el estado compartido.
func (s *VentanaLienzoService) Estado() VentanaLienzoDTO {
	s.mu.Lock()
	out := VentanaLienzoDTO{Disponible: s.d.AbrirVentanaLienzo != nil, Abierta: s.abierta, DocumentoID: s.documento,
		Seleccion: append([]string{}, s.seleccion...), Origen: s.origen}
	s.mu.Unlock()
	if n := nucleo(s.d); n != nil && out.DocumentoID != "" {
		if i, err := n.docs.Instantanea(out.DocumentoID); err == nil {
			out.SoloLectura = i.SoloLectura
		}
		n.mu.Lock()
		out.Lenguaje = string(n.lenguajes[out.DocumentoID])
		n.mu.Unlock()
	}
	return out
}

func (s *VentanaLienzoService) avisar() {
	if s.d.Emisor != nil {
		s.d.Emisor.Emitir(EventoVentanaLienzo, s.Estado())
	}
}

func (s *VentanaLienzoService) fijarAbierta(v bool) {
	s.mu.Lock()
	cambia := s.abierta != v
	s.abierta = v
	s.mu.Unlock()
	if cambia {
		s.avisar()
	}
}

func ventanaNoValida(campo string) error {
	return validation.Nuevo(CodigoVentanaNoValida, map[string]string{"campo": campo})
}

// Abrir crea la ventana del lienzo o, si ya existe, la trae al frente.
func (s *VentanaLienzoService) Abrir(x AbrirVentanaLienzoDTO) error {
	if x.Titulo == "" || utf8.RuneCountInString(x.Titulo) > maxTituloVentana || slices.ContainsFunc([]rune(x.Titulo), unicode.IsControl) {
		return ventanaNoValida("titulo")
	}
	if s.d.AbrirVentanaLienzo == nil || s.d.AbrirVentanaLienzo(x.Titulo) != nil {
		return validation.Nuevo(CodigoVentanaNoDisponible, nil)
	}
	s.fijarAbierta(true)
	return nil
}

// Cerrar cierra la ventana del lienzo; sin ventana abierta no hace nada.
func (s *VentanaLienzoService) Cerrar() error {
	s.mu.Lock()
	abierta := s.abierta
	s.mu.Unlock()
	if !abierta {
		return nil
	}
	s.fijarAbierta(false)
	if s.d.CerrarVentanaLienzo != nil {
		s.d.CerrarVentanaLienzo()
	}
	return nil
}

// NotificarVentanaLienzoCerrada avisa de que la persona cerró la ventana con
// su propio botón: el lienzo vuelve a la principal.
func NotificarVentanaLienzoCerrada(d *Dependencias) {
	if d.ventanaLienzo != nil {
		d.ventanaLienzo.fijarAbierta(false)
	}
}

// FijarDocumento indica el documento activo de la ventana principal; vacío si
// no hay ninguno.
func (s *VentanaLienzoService) FijarDocumento(documentoID string) error {
	if documentoID != "" {
		if _, err := s.d.Nucleo.docs.Instantanea(documentoID); err != nil {
			return err
		}
	}
	s.mu.Lock()
	if s.documento != documentoID {
		s.documento, s.seleccion, s.origen = documentoID, nil, origenPrincipal
	}
	s.mu.Unlock()
	s.avisar()
	return nil
}

// FijarSeleccion comparte la selección del documento activo con la otra ventana.
func (s *VentanaLienzoService) FijarSeleccion(x SeleccionLienzoDTO) error {
	if x.Origen != origenPrincipal && x.Origen != origenLienzo {
		return ventanaNoValida("origen")
	}
	if len(x.Elementos) > maxSeleccionVisual || slices.ContainsFunc(x.Elementos, func(id string) bool { return !diagrams.ID(id).Valido() }) {
		return ventanaNoValida("elementos")
	}
	s.mu.Lock()
	if x.DocumentoID == "" || x.DocumentoID != s.documento {
		s.mu.Unlock()
		return ventanaNoValida("documentoId")
	}
	s.seleccion, s.origen = slices.Clone(x.Elementos), x.Origen
	s.mu.Unlock()
	s.avisar()
	return nil
}

// Escena devuelve la última escena del documento sin pedir otra: una solicitud
// nueva cancelaría la de la ventana principal. Sin escena, el campo falta.
func (s *VentanaLienzoService) Escena(documentoID string) (ResultadoEscenaDTO, error) {
	if _, err := s.d.Nucleo.docs.Instantanea(documentoID); err != nil {
		return ResultadoEscenaDTO{}, err
	}
	return ResultadoEscenaDTO{Terminada: true, Escena: escenaDTO(s.d.Nucleo.escenas.Escena(documentoID)), Diagnosticos: []DiagnosticoDTO{}}, nil
}
