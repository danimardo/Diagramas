package services

import (
	"errors"
	"math"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/layout"
	"diagramas/internal/performance"
	"diagramas/internal/validation"
)

// EventoRendimientoModo avisa de un cambio del modo de rendimiento de un
// documento, con su motivo (017, contracts/rendimiento.md). El estado
// consultable con Estado prevalece sobre el evento.
const EventoRendimientoModo = "rendimiento:modo"

// Códigos estables de RendimientoService.
const (
	CodigoRendimientoMuestraNoValida   = "REN-MUESTRA-NO-VALIDA"
	CodigoRendimientoDocumentoNoValido = "REN-DOCUMENTO-NO-VALIDO"
)

// Topes de la frontera (VAL-003).
const (
	maxMuestrasRendimiento    = 120
	maxDocumentoIDRendimiento = 128
	maxDocumentosRendimiento  = 256
	topeMuestraJSON           = 1024
)

// MuestraFpsDTO es una muestra de FPS del lienzo: instante RFC 3339 y FPS.
type MuestraFpsDTO struct {
	Instante string  `json:"instante"`
	FPS      float64 `json:"fps"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *MuestraFpsDTO) UnmarshalJSON(d []byte) error {
	type alias MuestraFpsDTO
	a, err := decodificar[alias](d, topeMuestraJSON)
	*x = MuestraFpsDTO(a)
	return err
}

// ModoRendimientoDTO es el estado del modo. Inactivo: motivo y desde vacíos.
type ModoRendimientoDTO struct {
	Activo bool   `json:"activo"`
	Motivo string `json:"motivo,omitempty"`
	Desde  string `json:"desde,omitempty"`
}

// RendimientoModoEventoDTO es la carga de rendimiento:modo.
type RendimientoModoEventoDTO struct {
	DocumentoID string `json:"documentoId"`
	Activo      bool   `json:"activo"`
	Motivo      string `json:"motivo,omitempty"`
	Desde       string `json:"desde,omitempty"`
}

// RendimientoService aplica la regla del modo de rendimiento de
// internal/performance: el frontend solo envía muestras de FPS. No persiste
// nada: el estado vive mientras la aplicación está abierta.
type RendimientoService struct {
	d    *Dependencias
	mu   sync.Mutex
	docs map[string]*performance.Monitor
}

// NuevoRendimiento crea el servicio.
func NuevoRendimiento(d *Dependencias) *RendimientoService {
	s := &RendimientoService{d: d, docs: map[string]*performance.Monitor{}}
	if n := nucleo(d); n != nil {
		n.rendimiento.Store(s)
	}
	return s
}

func validarDocumentoRendimiento(id string) error {
	if id == "" || utf8.RuneCountInString(id) > maxDocumentoIDRendimiento {
		return validation.Nuevo(CodigoRendimientoDocumentoNoValido, nil)
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return validation.Nuevo(CodigoRendimientoDocumentoNoValido, nil)
		}
	}
	return nil
}

func modoDTO(m performance.Modo) ModoRendimientoDTO {
	if !m.Activo {
		return ModoRendimientoDTO{}
	}
	return ModoRendimientoDTO{Activo: true, Motivo: string(m.Motivo), Desde: m.Desde.UTC().Format(time.RFC3339)}
}

// monitor devuelve el del documento; lo crea si hay sitio. Con crear=false
// devuelve nil si no existe. Requiere s.mu.
func (s *RendimientoService) monitor(id string, crear bool) (*performance.Monitor, error) {
	if m, ok := s.docs[id]; ok {
		return m, nil
	}
	if !crear {
		return nil, nil
	}
	if err := validation.CantidadMax("documentos", len(s.docs)+1, maxDocumentosRendimiento); err != nil {
		return nil, err
	}
	m := performance.Nuevo(performance.LimitesPorDefecto())
	s.docs[id] = m
	return m, nil
}

func (s *RendimientoService) emitir(id string, m performance.Modo) {
	if s.d == nil || s.d.Emisor == nil {
		return
	}
	dto := modoDTO(m)
	s.d.Emisor.Emitir(EventoRendimientoModo, RendimientoModoEventoDTO{DocumentoID: id, Activo: dto.Activo, Motivo: dto.Motivo, Desde: dto.Desde})
}

// Estado devuelve el modo del documento; sin muestras ni tamaño, inactivo.
func (s *RendimientoService) Estado(documentoID string) (ModoRendimientoDTO, error) {
	if err := validarDocumentoRendimiento(documentoID); err != nil {
		return ModoRendimientoDTO{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m, _ := s.monitor(documentoID, false)
	if m == nil {
		return ModoRendimientoDTO{}, nil
	}
	return modoDTO(m.Estado()), nil
}

// Muestras incorpora muestras de FPS (como mucho una por segundo, hasta 120
// por llamada) y devuelve el modo resultante. Si cambia, emite
// rendimiento:modo. Una llamada con alguna muestra no válida no cambia nada.
func (s *RendimientoService) Muestras(documentoID string, muestras []MuestraFpsDTO) (ModoRendimientoDTO, error) {
	if err := validarDocumentoRendimiento(documentoID); err != nil {
		return ModoRendimientoDTO{}, err
	}
	if err := validation.CantidadMax("muestras", len(muestras), maxMuestrasRendimiento); err != nil {
		return ModoRendimientoDTO{}, err
	}
	ms := make([]performance.Muestra, len(muestras))
	for i, x := range muestras {
		t, err := time.Parse(time.RFC3339Nano, x.Instante)
		if err != nil || math.IsNaN(x.FPS) {
			return ModoRendimientoDTO{}, validation.Nuevo(CodigoRendimientoMuestraNoValida, map[string]string{"campo": "muestras"})
		}
		ms[i] = performance.Muestra{Instante: t.UTC(), FPS: x.FPS}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	mon, err := s.monitor(documentoID, true)
	if err != nil {
		return ModoRendimientoDTO{}, err
	}
	modo, cambio, err := mon.Muestras(ms)
	if err != nil {
		if errors.Is(err, performance.ErrMuestra) {
			return modoDTO(mon.Estado()), validation.Nuevo(CodigoRendimientoMuestraNoValida, map[string]string{"campo": "muestras"})
		}
		return modoDTO(mon.Estado()), err
	}
	if cambio {
		s.emitir(documentoID, modo)
	}
	return modoDTO(modo), nil
}

// FijarTamanoRendimiento informa del tamaño del documento a su monitor. Es una
// función del paquete y no un método para que Wails no la exponga al
// frontend: la llaman los casos de uso de Go que conocen el modelo (003, 005),
// no la interfaz.
func FijarTamanoRendimiento(s *RendimientoService, documentoID string, t performance.Tamano, ahora time.Time) error {
	if err := validarDocumentoRendimiento(documentoID); err != nil {
		return err
	}
	if err := t.Validar(); err != nil {
		return validation.Nuevo(CodigoRendimientoMuestraNoValida, map[string]string{"campo": "tamano"})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	mon, err := s.monitor(documentoID, true)
	if err != nil {
		return err
	}
	if modo, cambio := mon.Tamano(t, ahora.UTC()); cambio {
		s.emitir(documentoID, modo)
	}
	return nil
}

// informarDistribucion pasa al monitor si una distribución del documento
// supera el tope de RF-104a (RNF-072a). Como el tamaño, lo sabe Go: el método
// no se expone a la interfaz.
func (n *Nucleo) informarDistribucion(doc string, superaTope bool) {
	s := n.rendimiento.Load()
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	mon, err := s.monitor(doc, superaTope)
	if err != nil || mon == nil {
		return
	}
	if modo, cambio := mon.Distribucion(superaTope, n.op.Reloj.Ahora().UTC()); cambio {
		s.emitir(doc, modo)
	}
}

// tamanoDeEscena cuenta las magnitudes de RNF-071 y D-017-1 por el tipo de
// los identificadores de la escena. Notas, grupos y demás adornos no cuentan.
func tamanoDeEscena(e *diagrams.Escena, l diagrams.Lenguaje) performance.Tamano {
	n := map[string]int{}
	for _, x := range e.Elementos {
		n[x.ID.Tipo()]++
	}
	rels := len(e.Relaciones)
	switch l {
	case diagrams.LenguajeDBML:
		return performance.Tamano{Tablas: n["tabla"], Columnas: n["columna"], Relaciones: rels}
	case diagrams.LenguajeSecuencias:
		return performance.Tamano{Participantes: n["participante"], Mensajes: rels, Fragmentos: n["fragmento"]}
	case diagrams.LenguajeBPMN:
		return performance.Tamano{Carriles: n["carril"], Elementos: len(e.Elementos) - n["carril"] - n["proceso"] - n["participante"], Flujos: rels}
	case diagrams.LenguajeMermaid:
		return performance.Tamano{Nodos: len(e.Elementos), Aristas: rels}
	}
	return performance.Tamano{}
}

// informarTamano pasa el tamaño de la escena recién terminada a su monitor.
func (n *Nucleo) informarTamano(doc, operacionID string) {
	s := n.rendimiento.Load()
	if s == nil {
		return
	}
	r, _, err := n.escenas.Resultado(operacionID)
	if err != nil || r.Escena == nil {
		return
	}
	n.mu.Lock()
	l := n.lenguajes[doc]
	n.mu.Unlock()
	// El modo es una ayuda: si no hay sitio para más monitores, la escena se dibuja igual.
	t := tamanoDeEscena(r.Escena, l)
	_ = FijarTamanoRendimiento(s, doc, t, n.op.Reloj.Ahora())
	// Un modelo DBML sobre el tope ya se coloca en cuadrícula (RF-104a). En el
	// resto el tope lo comunica la distribución que se pida; una escena que ya
	// cabe en él retira el aviso.
	switch {
	case l == diagrams.LenguajeDBML:
		n.informarDistribucion(doc, t.Tablas > layout.MaxTablas)
	case len(r.Escena.Elementos) <= layout.MaxTablas:
		n.informarDistribucion(doc, false)
	}
}

// OlvidarRendimiento libera el estado de un documento cerrado.
func OlvidarRendimiento(s *RendimientoService, documentoID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.docs, documentoID)
}
