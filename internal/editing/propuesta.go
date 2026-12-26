package editing

import (
	"context"
	"maps"
	"slices"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// MaxPropuestas acota las propuestas pendientes: la más antigua se olvida.
const MaxPropuestas = 32

// Orígenes del deshacer de 002 (EntradaHistorial.origen).
const (
	OrigenLienzo   = "lienzo"
	OrigenRefactor = "refactor"
)

// Documento es lo que 010 necesita de un documento abierto de 002.
type Documento struct {
	ID       string
	Lenguaje diagrams.Lenguaje
	Revision int64
	Texto    string
	// Sintaxis es el dialecto que fija el tipo del documento (secuencias).
	Sintaxis    string
	SoloLectura bool
	EnConflicto bool
}

// Solicitud de cambios sobre una revisión base.
type Solicitud struct {
	DocumentoID  string
	RevisionBase int64
	Cambios      []languages.Cambio
}

// Almacen es el puerto hacia la fuente y el deshacer persistente de 002. La
// composición lo implementa con documents e history.
type Almacen interface {
	// Leer devuelve el documento abierto vigente.
	Leer(id string) (Documento, error)
	// Aplicar aplica todas las solicitudes o ninguna y devuelve las
	// revisiones nuevas. No registra el deshacer.
	Aplicar(grupo, origen string, s []Solicitud) (map[string]int64, error)
	// RegistrarDeshacer registra el estado vigente de los documentos como un
	// único grupo de deshacer, con la operación como descripción.
	RegistrarDeshacer(grupo, origen, operacion string, ids []string) error
	// Restaurar devuelve los documentos a los textos dados (reversión).
	Restaurar(grupo string, textos map[string]string) error
}

// Diferencia muestra lo que hay y lo que habrá en un tramo de la revisión
// base (UI-SCR-008).
type Diferencia struct {
	Desde, Hasta   int
	Antes, Despues string
}

// CambiosPropuestos son los cambios de un documento de una propuesta.
type CambiosPropuestos struct {
	DocumentoID  string
	RevisionBase int64
	Cambios      []languages.Cambio
	Regeneracion bool
	Diferencias  []Diferencia
}

// Propuesta de edición (data-model.md, PropuestaEdicion). No se aplica hasta
// llamar a Aplicar; caduca si cambia la revisión de alguno de sus documentos.
type Propuesta struct {
	ID              string
	Operacion       string
	Origen          string
	Documentos      []CambiosPropuestos
	Ocurrencias     []Ocurrencia
	Grupos          []GrupoCambios
	NoLeidos        []NoLeido
	SoloComplemento bool
	// SinForma: elementos cuya geometría la fuente no puede guardar.
	SinForma []diagrams.ID
	// TablasAfectadas: otras tablas que cambian (RF-055f de 006); Aplicar
	// exige Seleccion.ConfirmaAfectadas.
	TablasAfectadas []string
	// ExpresionesAfectadas: expresiones que no se reescriben (RF-055i de 006);
	// Aplicar exige Seleccion.ConfirmaAfectadas.
	ExpresionesAfectadas []ExpresionAfectada
	// RequiereRevision: regeneración, varios documentos o ambigüedad; la
	// interfaz muestra UI-SCR-008 antes de aplicar.
	RequiereRevision bool

	// masivo: cambios por documento con sus claves de dependencia (RF-089).
	masivo []CambioMasivo
	// verificar vuelve a analizar el texto resultante de un documento antes
	// de aplicar (renombrado).
	verificar func(ctx context.Context, d Documento, nuevo string) error
	// revisiones: la revisión base de cada documento leído al proponer.
	revisiones map[string]int64
}

func (p *Propuesta) revisionDe(id string) int64 {
	if r, ok := p.revisiones[id]; ok {
		return r
	}
	for _, c := range p.Documentos {
		if c.DocumentoID == id {
			return c.RevisionBase
		}
	}
	return -1
}

// bases devuelve la revisión base de cada documento de la propuesta.
func (p *Propuesta) bases() map[string]int64 {
	out := maps.Clone(p.revisiones)
	if out == nil {
		out = map[string]int64{}
	}
	for _, c := range p.Documentos {
		out[c.DocumentoID] = c.RevisionBase
	}
	return out
}

// Seleccion elige ocurrencias (por índice) y grupos (por identificador). Una
// selección vacía aplica lo propuesto por defecto.
type Seleccion struct {
	Ocurrencias []int
	Grupos      []string
	// ConfirmaAfectadas confirma las TablasAfectadas y las
	// ExpresionesAfectadas de la propuesta.
	ConfirmaAfectadas bool
}

// Aplicacion es el resultado de Aplicar. OperacionID identifica el grupo de
// deshacer de 002 (un renombrado multidocumento se deshace junto).
type Aplicacion struct {
	Revisiones  map[string]int64
	OperacionID string
	Grupos      []ResultadoGrupo
}

// Servicio orquesta las propuestas de 010 sobre el registro de editores y
// el almacén de 002. Es seguro para uso concurrente.
type Servicio struct {
	reg     *Registro
	alm     Almacen
	nuevoID func() string

	mu         sync.Mutex
	propuestas map[string]*Propuesta
	orden      []string
}

// NuevoServicio crea el servicio.
func NuevoServicio(reg *Registro, alm Almacen, nuevoID func() string) *Servicio {
	return &Servicio{reg: reg, alm: alm, nuevoID: nuevoID, propuestas: map[string]*Propuesta{}}
}

// Capacidades devuelve la matriz que se aplica al documento.
func (s *Servicio) Capacidades(documentoID string) ([]Capacidad, error) {
	d, err := s.alm.Leer(documentoID)
	if err != nil {
		return nil, err
	}
	return s.reg.Capacidades(d.Lenguaje, d.Texto), nil
}

func fuenteDe(d Documento) languages.Fuente {
	return languages.Fuente{DocumentoID: d.ID, Revision: d.Revision, Texto: d.Texto, Sintaxis: d.Sintaxis}
}

// diferencias calcula lo que cambia en cada tramo.
func diferencias(texto string, cambios []languages.Cambio) []Diferencia {
	orden := slices.Clone(cambios)
	slices.SortStableFunc(orden, func(a, b languages.Cambio) int { return a.Desde - b.Desde })
	out := make([]Diferencia, 0, len(orden))
	for _, c := range orden {
		out = append(out, Diferencia{Desde: c.Desde, Hasta: c.Hasta, Antes: tramo(texto, c.Desde, c.Hasta), Despues: c.Texto})
	}
	return out
}

func tramo(texto string, desde, hasta int) string {
	t, err := AplicarCambios(texto, []languages.Cambio{{Desde: hasta, Hasta: longitud(texto)}, {Desde: 0, Hasta: desde}})
	if err != nil {
		return ""
	}
	return t
}

// Proponer valida la operación contra la matriz y la revisión, pide los
// cambios al adaptador y guarda la propuesta sin aplicarla.
func (s *Servicio) Proponer(ctx context.Context, op OperacionGrafica) (Propuesta, error) {
	d, err := s.alm.Leer(op.DocumentoID)
	if err != nil {
		return Propuesta{}, err
	}
	e, ok := s.reg.Obtener(d.Lenguaje)
	if !ok {
		return Propuesta{}, noAdmitida(MotivoSinEditor)
	}
	fila, err := Validar(capacidadesDe(e, d.Texto), op.Tipo)
	if err != nil {
		return Propuesta{}, err
	}
	if op.Revision > d.Revision || op.Revision < 0 {
		return Propuesta{}, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	f := fuenteDe(d)
	// La geometría de varios elementos solo vale sobre la revisión vista.
	if len(op.Geometrias) > 0 && op.Revision != d.Revision {
		return Propuesta{}, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	if op.Revision < d.Revision {
		if err = s.vinculable(ctx, e, f, op.ElementoID); err != nil {
			return Propuesta{}, err
		}
	}
	cd, err := e.Proponer(ctx, f, nil, op)
	if err != nil {
		return Propuesta{}, err
	}
	p := &Propuesta{Operacion: op.Tipo, Origen: OrigenLienzo, SoloComplemento: cd.SoloComplemento, SinForma: cd.SinForma}
	if !cd.SoloComplemento {
		p.Documentos = []CambiosPropuestos{{DocumentoID: d.ID, RevisionBase: d.Revision, Cambios: cd.Cambios,
			Regeneracion: cd.Regeneracion || fila.Estado == ConDiferencias, Diferencias: diferencias(d.Texto, cd.Cambios)}}
		p.TablasAfectadas = cd.TablasAfectadas
		p.ExpresionesAfectadas = cd.ExpresionesAfectadas
		p.RequiereRevision = p.Documentos[0].Regeneracion || len(cd.TablasAfectadas) > 0 || len(cd.ExpresionesAfectadas) > 0
	}
	return s.guardar(p), nil
}

func (s *Servicio) guardar(p *Propuesta) Propuesta {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.nuevoID()
	s.propuestas[p.ID] = p
	s.orden = append(s.orden, p.ID)
	for len(s.orden) > MaxPropuestas {
		delete(s.propuestas, s.orden[0])
		s.orden = s.orden[1:]
	}
	out := *p
	out.Documentos, out.Ocurrencias, out.Grupos = slices.Clone(p.Documentos), slices.Clone(p.Ocurrencias), slices.Clone(p.Grupos)
	out.TablasAfectadas = slices.Clone(p.TablasAfectadas)
	out.ExpresionesAfectadas = slices.Clone(p.ExpresionesAfectadas)
	return out
}

func (s *Servicio) tomar(id string) (*Propuesta, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.propuestas[id]
	return p, ok
}

// Descartar olvida una propuesta: la fuente conserva sus bytes. Una
// propuesta desconocida no hace nada.
func (s *Servicio) Descartar(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.propuestas, id)
	s.orden = slices.DeleteFunc(s.orden, func(x string) bool { return x == id })
}

// Aplicar aplica una propuesta vigente con la selección dada. Caduca si
// cambió la revisión de alguno de sus documentos.
func (s *Servicio) Aplicar(ctx context.Context, id string, sel Seleccion) (Aplicacion, error) {
	p, ok := s.tomar(id)
	if !ok {
		return Aplicacion{}, validation.Nuevo(CodigoPropuestaNoExiste, nil)
	}
	if err := ctx.Err(); err != nil {
		return Aplicacion{}, err
	}
	if p.SoloComplemento {
		s.Descartar(id)
		return Aplicacion{Revisiones: map[string]int64{}}, nil
	}
	for id, base := range p.bases() {
		d, err := s.alm.Leer(id)
		if err != nil {
			return Aplicacion{}, err
		}
		if d.Revision != base {
			s.Descartar(id)
			return Aplicacion{}, validation.Nuevo(CodigoPropuestaCaducada, nil)
		}
	}
	// RF-055f y RF-055i de 006: la propuesta se conserva para que se pueda confirmar.
	if len(p.TablasAfectadas)+len(p.ExpresionesAfectadas) > 0 && !sel.ConfirmaAfectadas {
		return Aplicacion{}, validation.Nuevo(CodigoConfirmacionFaltan, nil)
	}
	grupos, err := s.gruposDe(p, sel)
	if err != nil {
		return Aplicacion{}, err
	}
	res := s.aplicarGrupos(ctx, p, grupos)
	s.Descartar(id)
	out := Aplicacion{Revisiones: map[string]int64{}, OperacionID: p.ID, Grupos: res}
	for _, r := range res {
		if r.Error != nil && len(res) == 1 {
			return Aplicacion{}, r.Error
		}
		maps.Copy(out.Revisiones, r.Revisiones)
	}
	return out, nil
}

// ProponerTexto guarda como propuesta unos cambios ya calculados y verificados
// sobre un documento (015 RF-060b). Se aplica, caduca, se bloquea y se deshace
// como las demás.
func (s *Servicio) ProponerTexto(operacion, documentoID string, revisionBase int64, cambios []languages.Cambio) (Propuesta, error) {
	d, err := s.alm.Leer(documentoID)
	if err != nil {
		return Propuesta{}, err
	}
	switch {
	case d.SoloLectura:
		return Propuesta{}, errorBloqueo(MotivoSoloLectura)
	case d.EnConflicto:
		return Propuesta{}, errorBloqueo(MotivoConflicto)
	case d.Revision != revisionBase:
		return Propuesta{}, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	if _, err = AplicarCambios(d.Texto, cambios); err != nil {
		return Propuesta{}, err
	}
	return s.guardar(&Propuesta{Operacion: operacion, Origen: OrigenLienzo, RequiereRevision: true,
		Documentos: []CambiosPropuestos{{DocumentoID: documentoID, RevisionBase: revisionBase, Cambios: cambios, Diferencias: diferencias(d.Texto, cambios)}}}), nil
}
