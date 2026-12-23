package services

import (
	"context"
	"errors"
	"slices"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/history"
	"diagramas/internal/ids"
	"diagramas/internal/layout"
	"diagramas/internal/validation"
)

// Códigos de DistribucionService (contracts/servicios.md de 005). El de
// solicitud no válida se añadió por delegación.
const (
	CodigoDistribucionRevisionObsoleta  = "DIS-REVISION-OBSOLETA"
	CodigoDistribucionYaNoAplicable     = "DIS-YA-NO-APLICABLE"
	CodigoDistribucionSolicitudNoValida = layout.CodigoSolicitudNoValida
)

// EtiquetaAntesDeReorganizar marca la versión (RF-010) que se crea antes de
// aplicar una reorganización completa.
const EtiquetaAntesDeReorganizar = "antes-de-reorganizar"

const (
	maxOperacionesDistribucion = 256
	topeSolicitudDistribucion  = 4 << 20
	anchoPorOmision            = 160.0
	altoPorOmision             = 80.0
)

// SolicitudDistribucionDTO es la entrada de Distribuir (SolicitudDistribucion
// de data-model.md). La revisión es obligatoria (CA-099).
type SolicitudDistribucionDTO struct {
	DocumentoID string   `json:"documentoId"`
	Revision    *int64   `json:"revision"`
	VistaID     string   `json:"vistaId,omitempty"`
	Modo        string   `json:"modo"`
	Alcance     string   `json:"alcance"`
	Seleccion   []string `json:"seleccion,omitempty"`
	Fijados     []string `json:"fijados,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *SolicitudDistribucionDTO) UnmarshalJSON(d []byte) error {
	type alias SolicitudDistribucionDTO
	a, err := decodificar[alias](d, topeSolicitudDistribucion)
	*x = SolicitudDistribucionDTO(a)
	return err
}

// PosicionDTO es una esquina superior izquierda.
type PosicionDTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ResultadoDistribucionDTO es el estado de una operación: aceptada no es
// terminada. Posiciones solo lleva los elementos del alcance que no están
// fijados.
type ResultadoDistribucionDTO struct {
	OperacionID         string                 `json:"operacionId"`
	Terminada           bool                   `json:"terminada"`
	Estado              string                 `json:"estado,omitempty"` // terminada, cancelada o fallida
	Codigo              string                 `json:"codigo,omitempty"` // del error si fallida
	Posiciones          map[string]PosicionDTO `json:"posiciones"`
	DesplazamientoMedio float64                `json:"desplazamientoMedio"`
	Cruces              int                    `json:"cruces"`
	CrucesAntes         int                    `json:"crucesAntes"`
}

type hijoBase struct {
	id   string
	x, y float64
}

type operacionDistribucion struct {
	id        string
	doc       string
	revision  int64
	revVisual int64
	todo      bool
	cancelar  context.CancelFunc
	estado    string // vacío mientras corre
	codigo    string
	res       layout.Resultado
	aplicada  bool
	aplicando bool
	base      map[string]layout.Punto // posición vigente de cada elemento al pedir
	hijos     map[string][]hijoBase   // descendientes de cada elemento movible
}

// DistribucionService calcula la reorganización con el motor de layout y la
// aplica al complemento como un único paso deshacible (RF-107, 005).
type DistribucionService struct {
	d *Dependencias
	n *Nucleo
	a *almacenVisual

	mu    sync.Mutex
	ops   map[string]*operacionDistribucion
	orden []string
	wg    sync.WaitGroup
}

// NuevoDistribucion crea el servicio.
func NuevoDistribucion(d *Dependencias) *DistribucionService {
	return &DistribucionService{d: d, n: nucleo(d), a: d.visualDe(), ops: map[string]*operacionDistribucion{}}
}

// ServiceShutdown cancela las operaciones en curso y espera a que terminen.
func (s *DistribucionService) ServiceShutdown() error {
	s.mu.Lock()
	for _, o := range s.ops {
		if o.estado == "" {
			o.cancelar()
		}
	}
	s.mu.Unlock()
	s.wg.Wait()
	return nil
}

func distribucionNoValida(campo string) error {
	return validation.Nuevo(CodigoDistribucionSolicitudNoValida, map[string]string{"campo": campo})
}

func revisionObsoleta() error { return validation.Nuevo(CodigoDistribucionRevisionObsoleta, nil) }

// escenaLayout convierte la escena vigente en la de layout. Los elementos con
// padre (carriles, contenedores) no se distribuyen: viajan con su ancestro.
type escenaLayout struct {
	e      layout.Escena
	base   map[string]layout.Punto
	hijos  map[string][]hijoBase
	fijos  map[string]bool // fijados del complemento
	existe map[string]bool
}

func construirEscena(esc *diagrams.Escena, est *estadoVisual) escenaLayout {
	out := escenaLayout{base: map[string]layout.Punto{}, hijos: map[string][]hijoBase{}, fijos: map[string]bool{}, existe: map[string]bool{}}
	padre := make(map[diagrams.ID]diagrams.ID, len(esc.Elementos))
	for _, el := range esc.Elementos {
		padre[el.ID] = el.Padre
	}
	raiz := func(id diagrams.ID) diagrams.ID {
		for i := 0; padre[id] != "" && i < len(esc.Elementos); i++ {
			id = padre[id]
		}
		return id
	}
	posicion := func(el diagrams.Elemento) (x, y float64) {
		x, y = el.Geometria.X, el.Geometria.Y
		if v := est.elementos[string(el.ID)]; v != nil && v.x != nil && v.y != nil {
			x, y = *v.x, *v.y
		}
		return x, y
	}
	for _, el := range esc.Elementos {
		x, y := posicion(el)
		id := string(el.ID)
		if el.Padre != "" {
			r := string(raiz(el.ID))
			out.hijos[r] = append(out.hijos[r], hijoBase{id: id, x: x, y: y})
			continue
		}
		ancho, alto := el.Geometria.Ancho, el.Geometria.Alto
		if v := est.elementos[id]; v != nil {
			if v.ancho != nil && v.alto != nil {
				ancho, alto = *v.ancho, *v.alto
			}
			if v.fijado {
				out.fijos[id] = true
			}
		}
		if !(ancho > 0) || !(alto > 0) {
			ancho, alto = anchoPorOmision, altoPorOmision
		}
		out.e.Nodos = append(out.e.Nodos, layout.Nodo{ID: id, X: x, Y: y, Ancho: ancho, Alto: alto})
		out.base[id] = layout.Punto{X: x, Y: y}
		out.existe[id] = true
	}
	for _, r := range esc.Relaciones {
		o, d := string(raiz(r.Origen)), string(raiz(r.Destino))
		if o != d && out.existe[o] && out.existe[d] {
			out.e.Aristas = append(out.e.Aristas, layout.Arista{Origen: o, Destino: d})
		}
	}
	return out
}

func idsValidos(lista []string) bool {
	return !slices.ContainsFunc(lista, func(id string) bool { return !diagrams.ID(id).Valido() })
}

// Distribuir acepta la solicitud y calcula en segundo plano. No cambia nada
// hasta Aplicar.
func (s *DistribucionService) Distribuir(x SolicitudDistribucionDTO) (OperacionDTO, error) {
	if x.Modo != string(layout.Automatica) && x.Modo != string(layout.Inteligente) {
		return OperacionDTO{}, distribucionNoValida("modo")
	}
	if x.Alcance != string(layout.Todo) && x.Alcance != string(layout.Seleccion) {
		return OperacionDTO{}, distribucionNoValida("alcance")
	}
	if len(x.Seleccion) > maxSeleccionVisual || len(x.Fijados) > maxSeleccionVisual ||
		(x.Alcance == string(layout.Seleccion) && len(x.Seleccion) == 0) || !idsValidos(x.Seleccion) || !idsValidos(x.Fijados) {
		return OperacionDTO{}, distribucionNoValida("seleccion")
	}
	if s.n == nil {
		return OperacionDTO{}, validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "sin-nucleo"})
	}
	inst, err := s.n.docs.Instantanea(x.DocumentoID)
	if err != nil {
		return OperacionDTO{}, err
	}
	if x.Revision == nil || *x.Revision != inst.Revision {
		return OperacionDTO{}, revisionObsoleta()
	}
	esc := s.n.escenas.Escena(x.DocumentoID)
	if esc == nil || esc.Revision != inst.Revision || esc.Estado != diagrams.Vigente {
		return OperacionDTO{}, revisionObsoleta()
	}
	var m escenaLayout
	var revVisual int64
	if err = s.a.leer(s.n, x.DocumentoID, func(e *estadoVisual) {
		m = construirEscena(esc, e)
		revVisual = e.revision
	}); err != nil {
		return OperacionDTO{}, err
	}
	for _, id := range slices.Concat(x.Seleccion, x.Fijados) {
		if !m.existe[id] {
			return OperacionDTO{}, distribucionNoValida("elemento")
		}
	}
	alcance := len(m.e.Nodos)
	if x.Alcance == string(layout.Seleccion) {
		alcance = len(slices.Compact(slices.Sorted(slices.Values(x.Seleccion))))
	}
	if alcance > layout.MaxTablas {
		// RNF-072a: además de rechazarla, se activa el modo y se avisa.
		s.n.informarDistribucion(x.DocumentoID, true)
		return OperacionDTO{}, validation.Nuevo(diagrams.CodigoTopeSuperado, map[string]string{"campo": "distribucion", "maximo": itoaMax()})
	}
	if s.d == nil || s.d.Distribuidor == nil {
		return OperacionDTO{}, validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "sin-distribuidor"})
	}
	fijados := slices.Clone(x.Fijados)
	for id := range m.fijos {
		if !slices.Contains(fijados, id) {
			fijados = append(fijados, id)
		}
	}
	slices.Sort(fijados)
	req := layout.SolicitudDistribucion{Modo: layout.Modo(x.Modo), Alcance: layout.Alcance(x.Alcance), Seleccion: x.Seleccion, Fijados: fijados}

	ctx, cancelar := context.WithCancel(context.Background())
	op := &operacionDistribucion{id: ids.Nuevo(), doc: x.DocumentoID, revision: inst.Revision, revVisual: revVisual,
		todo: x.Alcance == string(layout.Todo), cancelar: cancelar, base: m.base, hijos: m.hijos}
	s.mu.Lock()
	s.ops[op.id] = op
	s.orden = append(s.orden, op.id)
	s.podar()
	s.mu.Unlock()
	s.wg.Go(func() {
		defer cancelar()
		res, err := s.d.Distribuidor.Distribuir(ctx, m.e, req)
		s.mu.Lock()
		defer s.mu.Unlock()
		switch {
		case ctx.Err() != nil:
			op.estado = "cancelada"
		case err != nil:
			op.estado, op.codigo = "fallida", diagrams.CodigoMotorFallo
			if v, ok := errors.AsType[*validation.Error](err); ok {
				op.codigo = v.Codigo
			}
		default:
			op.estado, op.res = "terminada", res
		}
	})
	return OperacionDTO{OperacionID: op.id}, nil
}

func itoaMax() string { return "200" }

// podar descarta las operaciones terminadas más antiguas. Con el cerrojo.
func (s *DistribucionService) podar() {
	for len(s.orden) > maxOperacionesDistribucion {
		id := s.orden[0]
		if o := s.ops[id]; o != nil && o.estado == "" {
			break
		}
		delete(s.ops, id)
		s.orden = s.orden[1:]
	}
}

func (s *DistribucionService) operacion(id string) (*operacionDistribucion, error) {
	o := s.ops[id]
	if o == nil {
		return nil, validation.Nuevo(diagrams.CodigoOperacionDesconocida, nil)
	}
	return o, nil
}

// Resultado devuelve el estado de la operación y, al terminar, las posiciones.
func (s *DistribucionService) Resultado(x OperacionDTO) (ResultadoDistribucionDTO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, err := s.operacion(x.OperacionID)
	if err != nil {
		return ResultadoDistribucionDTO{}, err
	}
	out := ResultadoDistribucionDTO{OperacionID: o.id, Terminada: o.estado != "", Estado: o.estado, Codigo: o.codigo, Posiciones: map[string]PosicionDTO{}}
	if o.estado == "terminada" {
		for id, p := range o.res.Posiciones {
			out.Posiciones[id] = PosicionDTO{X: p.X, Y: p.Y}
		}
		out.DesplazamientoMedio, out.Cruces, out.CrucesAntes = o.res.DesplazamientoMedio, o.res.Cruces, o.res.CrucesAntes
	}
	return out, nil
}

// Cancelar pide cancelar; una operación desconocida o terminada no hace nada.
func (s *DistribucionService) Cancelar(x OperacionDTO) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o := s.ops[x.OperacionID]; o != nil && o.estado == "" {
		o.cancelar()
	}
	return nil
}

// Aplicar escribe las posiciones en el complemento como un único grupo de
// deshacer. En la reorganización completa crea antes una versión (RF-010).
// Solo se aplica el resultado vigente, una vez.
func (s *DistribucionService) Aplicar(x OperacionDTO) (RevisionVisualDTO, error) {
	s.mu.Lock()
	o, err := s.operacion(x.OperacionID)
	if err != nil {
		s.mu.Unlock()
		return RevisionVisualDTO{}, err
	}
	if o.estado != "terminada" || o.aplicada || o.aplicando {
		s.mu.Unlock()
		return RevisionVisualDTO{}, validation.Nuevo(CodigoDistribucionYaNoAplicable, nil)
	}
	o.aplicando = true
	s.mu.Unlock()
	rev, err := s.aplicar(o)
	s.mu.Lock()
	o.aplicando = false
	o.aplicada = err == nil
	s.mu.Unlock()
	return RevisionVisualDTO{RevisionVisual: rev}, err
}

func (s *DistribucionService) aplicar(o *operacionDistribucion) (int64, error) {
	ya := validation.Nuevo(CodigoDistribucionYaNoAplicable, nil)
	inst, err := s.n.docs.Instantanea(o.doc)
	if err != nil {
		return 0, err
	}
	var actual int64
	if err = s.a.leer(s.n, o.doc, func(e *estadoVisual) { actual = e.revision }); err != nil {
		return 0, err
	}
	if inst.Revision != o.revision || actual != o.revVisual {
		return 0, ya
	}
	var cambios []CambioVisualDTO
	for _, id := range slices.Sorted(mapKeys(o.res.Posiciones)) {
		p, b := o.res.Posiciones[id], o.base[id]
		if p == b {
			continue
		}
		cambios = append(cambios, cambioPosicion(id, p.X, p.Y))
		for _, h := range o.hijos[id] {
			cambios = append(cambios, cambioPosicion(h.id, h.x+p.X-b.X, h.y+p.Y-b.Y))
		}
	}
	if len(cambios) == 0 {
		return actual, nil
	}
	if err = s.n.editable(o.doc); err != nil {
		return 0, err
	}
	if o.todo {
		texto, _ := s.n.docs.Texto(o.doc)
		if _, err = s.n.hist.CrearPunto(context.Background(), o.doc, []byte(texto), history.Manual, EtiquetaAntesDeReorganizar); err != nil {
			s.n.degradado(err)
			return 0, err
		}
	}
	rev, err := s.a.aplicar(s.n, o.doc, "", o.revVisual, true, "distribuir-"+o.id, cambios)
	if validation.Es(err, CodigoComplementoRevisionObsoleta) {
		return 0, ya
	}
	return rev, err
}

func cambioPosicion(id string, x, y float64) CambioVisualDTO {
	return CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x, Y: &y}
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
