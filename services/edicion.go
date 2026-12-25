package services

import (
	"context"
	"errors"
	"slices"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/editing"
	"diagramas/internal/history"
	"diagramas/internal/ids"
	"diagramas/internal/policy"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Topes de las entradas de EdicionService (VAL-003).
const (
	maxParametrosEdicion = 16
	maxClaveParametro    = 32
	maxSeleccionEdicion  = 10000
	topeEdicion          = 256 * 1024
)

// Ámbitos de Renombrar (contracts/servicios.md de 010).
const (
	AmbitoRenombrarDocumento = "documento"
	AmbitoRenombrarProyecto  = "proyecto"
)

// OperacionGraficaDTO es la entrada de Proponer (data-model.md de 010).
type OperacionGraficaDTO struct {
	Tipo        string            `json:"tipo"`
	DocumentoID string            `json:"documentoId"`
	Revision    int64             `json:"revision"`
	ElementoID  string            `json:"elementoId,omitempty"`
	Parametros  map[string]string `json:"parametros,omitempty"`
	// Geometrias mueve o redimensiona varios elementos a la vez (010 T023).
	Geometrias []GeometriaElementoDTO `json:"geometrias,omitempty"`
}

// GeometriaElementoDTO es la posición y el tamaño pedidos para un elemento.
type GeometriaElementoDTO struct {
	ElementoID string  `json:"elementoId"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Ancho      float64 `json:"ancho"`
	Alto       float64 `json:"alto"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *OperacionGraficaDTO) UnmarshalJSON(d []byte) error {
	type alias OperacionGraficaDTO
	a, err := decodificar[alias](d, topeEdicion)
	*x = OperacionGraficaDTO(a)
	return err
}

// RenombrarDTO es la entrada de Renombrar.
type RenombrarDTO struct {
	DocumentoID string `json:"documentoId"`
	ElementoID  string `json:"elementoId"`
	Nombre      string `json:"nombre"`
	Ambito      string `json:"ambito"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RenombrarDTO) UnmarshalJSON(d []byte) error {
	type alias RenombrarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RenombrarDTO(a)
	return err
}

// AplicarEdicionDTO elige las ocurrencias (por índice) y los grupos de una
// propuesta. Vacío aplica lo marcado por defecto.
type AplicarEdicionDTO struct {
	PropuestaID string   `json:"propuestaId"`
	Ocurrencias []int    `json:"ocurrencias,omitempty"`
	Grupos      []string `json:"grupos,omitempty"`
	// ConfirmarAfectadas confirma las tablasAfectadas y las
	// expresionesAfectadas de la propuesta.
	ConfirmarAfectadas bool `json:"confirmarAfectadas,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AplicarEdicionDTO) UnmarshalJSON(d []byte) error {
	type alias AplicarEdicionDTO
	a, err := decodificar[alias](d, topeEdicion)
	*x = AplicarEdicionDTO(a)
	return err
}

// PropuestaRefDTO identifica una propuesta.
type PropuestaRefDTO struct {
	PropuestaID string `json:"propuestaId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *PropuestaRefDTO) UnmarshalJSON(d []byte) error {
	type alias PropuestaRefDTO
	a, err := decodificar[alias](d, topeRef)
	*x = PropuestaRefDTO(a)
	return err
}

// CapacidadDTO es una fila del registro de RF-116.
type CapacidadDTO struct {
	Lenguaje  string `json:"lenguaje"`
	Familia   string `json:"familia,omitempty"`
	Operacion string `json:"operacion"`
	Estado    string `json:"estado"`
	Motivo    string `json:"motivo,omitempty"`
}

// CambiosPropuestosDTO son los cambios de un documento de una propuesta.
type CambiosPropuestosDTO struct {
	DocumentoID  string          `json:"documentoId"`
	RevisionBase int64           `json:"revisionBase"`
	Regeneracion bool            `json:"regeneracion"`
	Diferencias  []DiferenciaDTO `json:"diferencias"`
}

// OcurrenciaDTO es una ocurrencia del renombrado.
type OcurrenciaDTO struct {
	DocumentoID  string   `json:"documentoId"`
	Rango        RangoDTO `json:"rango"`
	Clase        string   `json:"clase"`
	Seleccionada bool     `json:"seleccionada"`
	Motivo       string   `json:"motivo,omitempty"`
	Contexto     string   `json:"contexto"`
}

// GrupoCambiosDTO es un grupo de cambios con su estado.
type GrupoCambiosDTO struct {
	ID         string   `json:"id"`
	Documentos []string `json:"documentos"`
	Estado     string   `json:"estado"`
	Motivo     string   `json:"motivo,omitempty"`
}

// NoLeidoDTO es un documento del proyecto que no se pudo revisar.
type NoLeidoDTO struct {
	DocumentoID string `json:"documentoId"`
	Motivo      string `json:"motivo"`
}

// PropuestaEdicionDTO es la salida de Proponer y Renombrar, sin efectos.
type PropuestaEdicionDTO struct {
	ID              string                 `json:"id"`
	Operacion       string                 `json:"operacion"`
	Documentos      []CambiosPropuestosDTO `json:"documentos"`
	Ocurrencias     []OcurrenciaDTO        `json:"ocurrencias"`
	Grupos          []GrupoCambiosDTO      `json:"grupos"`
	NoLeidos        []NoLeidoDTO           `json:"noLeidos"`
	SoloComplemento bool                   `json:"soloComplemento"`
	// SinForma: elementos cuya geometría la fuente no puede guardar.
	SinForma         []string `json:"sinForma"`
	RequiereRevision bool     `json:"requiereRevision"`
	// TablasAfectadas: otras tablas que el cambio modifica (RF-055f de 006).
	TablasAfectadas []string `json:"tablasAfectadas"`
	// ExpresionesAfectadas: expresiones que siguen usando el nombre anterior
	// de una columna y no se reescriben (RF-055i de 006).
	ExpresionesAfectadas []ExpresionAfectadaDTO `json:"expresionesAfectadas"`
}

// ExpresionAfectadaDTO es una expresión y la tabla o parcial donde está.
type ExpresionAfectadaDTO struct {
	Origen    string `json:"origen"`
	Expresion string `json:"expresion"`
}

// ResultadoGrupoDTO informa de un grupo aplicado, omitido, fallido o revertido.
type ResultadoGrupoDTO struct {
	GrupoID string `json:"grupoId"`
	Estado  string `json:"estado"`
	Motivo  string `json:"motivo,omitempty"`
	Codigo  string `json:"codigo,omitempty"`
}

// AplicacionDTO es la salida de Aplicar.
type AplicacionDTO struct {
	Revisiones  map[string]int64    `json:"revisiones"`
	OperacionID string              `json:"operacionId,omitempty"`
	Grupos      []ResultadoGrupoDTO `json:"grupos"`
}

// EdicionService convierte las operaciones del lienzo en cambios mínimos de
// la fuente (010, contracts/servicios.md). Las reglas viven en
// internal/editing; aquí solo se valida la frontera y se convierten tipos.
type EdicionService struct {
	n  *Nucleo
	ed *editing.Servicio
}

// NuevoEdicion crea el servicio. Los editores se registran en
// Dependencias.Edicion; sin él ninguna operación se admite.
func NuevoEdicion(d *Dependencias) *EdicionService {
	reg := editing.NuevoRegistro()
	if d != nil && d.Edicion != nil {
		reg = d.Edicion
	}
	n := nucleo(d)
	return &EdicionService{n: n, ed: editing.NuevoServicio(reg, &almacenEdicion{n: n}, ids.Nuevo)}
}

// Capacidades devuelve la matriz de RF-116 que se aplica al documento.
func (s *EdicionService) Capacidades(r RefDocumentoDTO) ([]CapacidadDTO, error) {
	cs, err := s.ed.Capacidades(r.DocumentoID)
	if err != nil {
		return nil, err
	}
	out := make([]CapacidadDTO, 0, len(cs))
	for _, c := range cs {
		out = append(out, CapacidadDTO{Lenguaje: string(c.Lenguaje), Familia: c.Familia, Operacion: c.Operacion, Estado: string(c.Estado), Motivo: c.Motivo})
	}
	return out, nil
}

func validarParametros(p map[string]string) error {
	if err := validation.CantidadMax("parametros", len(p), maxParametrosEdicion); err != nil {
		return err
	}
	for k, v := range p {
		if err := validation.TextoMax("parametros", k, maxClaveParametro); err != nil {
			return err
		}
		if err := validation.TextoMax("parametros", v, diagrams.MaxParametro); err != nil {
			return err
		}
	}
	return nil
}

// Proponer calcula los cambios de una operación gráfica sin aplicarlos.
func (s *EdicionService) Proponer(op OperacionGraficaDTO) (PropuestaEdicionDTO, error) {
	if err := validarParametros(op.Parametros); err != nil {
		return PropuestaEdicionDTO{}, err
	}
	if err := validation.TextoMax("elementoId", op.ElementoID, diagrams.MaxID); err != nil {
		return PropuestaEdicionDTO{}, err
	}
	if err := validation.CantidadMax("geometrias", len(op.Geometrias), maxSeleccionEdicion); err != nil {
		return PropuestaEdicionDTO{}, err
	}
	var geos []editing.Geometria
	for _, g := range op.Geometrias {
		if err := validation.TextoMax("elementoId", g.ElementoID, diagrams.MaxID); err != nil {
			return PropuestaEdicionDTO{}, err
		}
		geos = append(geos, editing.Geometria{ElementoID: diagrams.ID(g.ElementoID), Rect: diagrams.Rect{X: g.X, Y: g.Y, Ancho: g.Ancho, Alto: g.Alto}})
	}
	p, err := s.ed.Proponer(context.Background(), editing.OperacionGrafica{Tipo: op.Tipo, DocumentoID: op.DocumentoID,
		Revision: op.Revision, ElementoID: diagrams.ID(op.ElementoID), Parametros: op.Parametros, Geometrias: geos})
	if err != nil {
		return PropuestaEdicionDTO{}, err
	}
	return propuestaDTO(p), nil
}

// Renombrar propone un renombrado con sus ocurrencias clasificadas (RF-049).
func (s *EdicionService) Renombrar(r RenombrarDTO) (PropuestaEdicionDTO, error) {
	if r.Ambito != AmbitoRenombrarDocumento && r.Ambito != AmbitoRenombrarProyecto {
		return PropuestaEdicionDTO{}, validation.Nuevo(editing.CodigoNoValida, map[string]string{"campo": "ambito"})
	}
	if err := validation.TextoMax("nombre", r.Nombre, diagrams.MaxParametro); err != nil {
		return PropuestaEdicionDTO{}, err
	}
	p, err := s.ed.Renombrar(context.Background(), r.DocumentoID, diagrams.ID(r.ElementoID), r.Nombre, r.Ambito == AmbitoRenombrarProyecto)
	if err != nil {
		return PropuestaEdicionDTO{}, err
	}
	return propuestaDTO(p), nil
}

// Aplicar aplica una propuesta vigente con la selección dada.
func (s *EdicionService) Aplicar(a AplicarEdicionDTO) (AplicacionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return AplicacionDTO{}, err
	}
	if err := validation.CantidadMax("ocurrencias", len(a.Ocurrencias), maxSeleccionEdicion); err != nil {
		return AplicacionDTO{}, err
	}
	if err := validation.CantidadMax("grupos", len(a.Grupos), maxSeleccionEdicion); err != nil {
		return AplicacionDTO{}, err
	}
	r, err := s.ed.Aplicar(context.Background(), a.PropuestaID, editing.Seleccion{Ocurrencias: a.Ocurrencias, Grupos: a.Grupos, ConfirmaAfectadas: a.ConfirmarAfectadas})
	if err != nil {
		return AplicacionDTO{}, err
	}
	out := AplicacionDTO{Revisiones: r.Revisiones, OperacionID: r.OperacionID, Grupos: make([]ResultadoGrupoDTO, 0, len(r.Grupos))}
	for _, g := range r.Grupos {
		x := ResultadoGrupoDTO{GrupoID: g.GrupoID, Estado: g.Estado, Motivo: g.Motivo}
		if v, ok := errors.AsType[*validation.Error](g.Error); ok {
			x.Codigo = v.Codigo
		}
		out.Grupos = append(out.Grupos, x)
	}
	return out, nil
}

// DeshacerOperacion revierte una operación aplicada en todos sus documentos o
// en ninguno (RF-049, T010). Si alguno cambió después, devuelve
// HIS-GRUPO-DIVERGENTE con su documentoId y no toca nada.
func (s *EdicionService) DeshacerOperacion(o OperacionDTO) (AplicacionDTO, error) {
	if s.n == nil {
		return AplicacionDTO{}, validation.Nuevo(history.CodigoSinHistorial, nil)
	}
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return AplicacionDTO{}, err
	}
	if err := validation.TextoMax("operacionId", o.OperacionID, diagrams.MaxID); err != nil {
		return AplicacionDTO{}, err
	}
	revs, err := s.n.deshacerOperacion(context.Background(), o.OperacionID)
	if err != nil {
		return AplicacionDTO{}, err
	}
	return AplicacionDTO{Revisiones: revs, OperacionID: o.OperacionID, Grupos: []ResultadoGrupoDTO{}}, nil
}

func (n *Nucleo) deshacerOperacion(ctx context.Context, operacion string) (map[string]int64, error) {
	previos, err := n.hist.DeshacerGrupo(ctx, operacion)
	if err != nil {
		return nil, err
	}
	revs, err := n.aplicarPrevios(ctx, operacion, previos)
	if err != nil {
		// La fuente no cambió: el historial vuelve a su sitio.
		for _, e := range previos {
			_, errR := n.hist.Rehacer(ctx, e.DocumentoID, e.Ambito)
			n.degradado(errR)
		}
		return nil, err
	}
	return revs, nil
}

// aplicarPrevios sustituye el texto de los documentos por su estado previo,
// todos o ninguno. Cada sustitución lleva la revisión comprobada: un cambio
// que no pasó por el historial, o que llega a la vez, no se pisa.
func (n *Nucleo) aplicarPrevios(ctx context.Context, operacion string, previos []history.EntradaDeshacer) (map[string]int64, error) {
	divergente := func(id string) error {
		return validation.Nuevo(history.CodigoGrupoDivergente, map[string]string{"documentoId": id})
	}
	sols := make([]documents.Solicitud, 0, len(previos))
	for _, e := range previos {
		inst, err := n.docs.Instantanea(e.DocumentoID)
		if err != nil {
			return nil, err
		}
		aplicado, err := n.hist.Siguiente(ctx, e.DocumentoID, e.Ambito)
		if err != nil {
			return nil, err
		}
		if e.Ambito != history.AmbitoDocumento || string(aplicado.Datos) != inst.Texto {
			return nil, divergente(e.DocumentoID)
		}
		sols = append(sols, documents.Solicitud{DocumentoID: e.DocumentoID, RevisionBase: inst.Revision, Grupo: "deshacer-" + operacion,
			Origen: documents.OrigenLienzo, Cambios: []documents.Cambio{{Desde: 0, Hasta: text.LongitudUTF16(inst.Texto), Texto: string(e.Datos)}}})
	}
	rs, err := n.docs.AplicarGrupo(sols)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rs))
	for i, r := range rs {
		out[sols[i].DocumentoID] = r.Revision
	}
	return out, nil
}

// Descartar olvida una propuesta; la fuente conserva sus bytes.
func (s *EdicionService) Descartar(r PropuestaRefDTO) error {
	s.ed.Descartar(r.PropuestaID)
	return nil
}

func propuestaDTO(p editing.Propuesta) PropuestaEdicionDTO {
	out := PropuestaEdicionDTO{ID: p.ID, Operacion: p.Operacion, SoloComplemento: p.SoloComplemento, RequiereRevision: p.RequiereRevision,
		TablasAfectadas: append([]string{}, p.TablasAfectadas...),
		Documentos:      make([]CambiosPropuestosDTO, 0, len(p.Documentos)), Ocurrencias: make([]OcurrenciaDTO, 0, len(p.Ocurrencias)),
		Grupos: make([]GrupoCambiosDTO, 0, len(p.Grupos)), NoLeidos: make([]NoLeidoDTO, 0, len(p.NoLeidos))}
	out.ExpresionesAfectadas = make([]ExpresionAfectadaDTO, 0, len(p.ExpresionesAfectadas))
	for _, x := range p.ExpresionesAfectadas {
		out.ExpresionesAfectadas = append(out.ExpresionesAfectadas, ExpresionAfectadaDTO{Origen: x.Origen, Expresion: x.Expresion})
	}
	out.SinForma = make([]string, 0, len(p.SinForma))
	for _, id := range p.SinForma {
		out.SinForma = append(out.SinForma, string(id))
	}
	for _, x := range p.NoLeidos {
		out.NoLeidos = append(out.NoLeidos, NoLeidoDTO{DocumentoID: x.DocumentoID, Motivo: x.Motivo})
	}
	for _, d := range p.Documentos {
		x := CambiosPropuestosDTO{DocumentoID: d.DocumentoID, RevisionBase: d.RevisionBase, Regeneracion: d.Regeneracion,
			Diferencias: make([]DiferenciaDTO, 0, len(d.Diferencias))}
		for _, f := range d.Diferencias {
			x.Diferencias = append(x.Diferencias, DiferenciaDTO{Desde: f.Desde, Hasta: f.Hasta, Antes: f.Antes, Despues: f.Despues})
		}
		out.Documentos = append(out.Documentos, x)
	}
	for _, o := range p.Ocurrencias {
		out.Ocurrencias = append(out.Ocurrencias, OcurrenciaDTO{DocumentoID: o.DocumentoID, Rango: RangoDTO{Desde: o.Rango.Desde, Hasta: o.Rango.Hasta},
			Clase: string(o.Clase), Seleccionada: o.Seleccionada, Motivo: o.Motivo, Contexto: o.Contexto})
	}
	for _, g := range p.Grupos {
		out.Grupos = append(out.Grupos, GrupoCambiosDTO{ID: g.ID, Documentos: g.Documentos, Estado: string(g.Estado), Motivo: g.Motivo})
	}
	return out
}

// almacenEdicion implementa el puerto editing.Almacen con la fuente en
// memoria y el deshacer persistente de 002.
type almacenEdicion struct{ n *Nucleo }

func (a *almacenEdicion) Leer(id string) (editing.Documento, error) {
	if a.n == nil {
		return editing.Documento{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	i, err := a.n.docs.Instantanea(id)
	if err != nil {
		return editing.Documento{}, err
	}
	return editing.Documento{ID: i.ID, Lenguaje: lenguajeDeTipo(i.Tipo), Sintaxis: diagrams.SintaxisDeTipo(i.Tipo), Revision: i.Revision, Texto: i.Texto,
		SoloLectura: i.SoloLectura, EnConflicto: i.Estado == documents.EnConflicto}, nil
}

// DocumentosDelProyecto implementa editing.Ambito: carga en memoria los
// documentos del proyecto que aún no lo están, porque un renombrado debe
// revisar todas las referencias. Los que no se pueden leer se informan.
func (a *almacenEdicion) DocumentosDelProyecto(id string) ([]string, []editing.NoLeido, error) {
	p := a.n.proyectoDe(id)
	if p == nil {
		return []string{id}, nil, nil
	}
	var leidos []string
	var fuera []editing.NoLeido
	for _, d := range slices.Clone(p.m.Documentos) {
		if _, err := a.n.docs.Instantanea(d.ID); err != nil {
			if _, err = a.n.abrirDocumento(context.Background(), AbrirDTO{ProyectoID: p.id, DocumentoID: d.ID}); err != nil {
				motivo := documents.CodigoNoEncontrado
				if v, ok := errors.AsType[*validation.Error](err); ok {
					motivo = v.Codigo
				}
				fuera = append(fuera, editing.NoLeido{DocumentoID: d.ID, Motivo: motivo})
				continue
			}
		}
		leidos = append(leidos, d.ID)
	}
	return leidos, fuera, nil
}

func (a *almacenEdicion) Aplicar(grupo, origen string, ss []editing.Solicitud) (map[string]int64, error) {
	sols := make([]documents.Solicitud, 0, len(ss))
	for _, s := range ss {
		cs := make([]documents.Cambio, 0, len(s.Cambios))
		for _, c := range s.Cambios {
			cs = append(cs, documents.Cambio{Desde: c.Desde, Hasta: c.Hasta, Texto: c.Texto})
		}
		sols = append(sols, documents.Solicitud{DocumentoID: s.DocumentoID, RevisionBase: s.RevisionBase, Cambios: cs, Grupo: grupo, Origen: documents.Origen(origen)})
	}
	if origen == editing.OrigenRefactor {
		// RF-049: un renombrado deja un punto recuperable en cada documento.
		for _, s := range ss {
			texto, _ := a.n.docs.Texto(s.DocumentoID)
			if _, err := a.n.hist.CrearPunto(context.Background(), s.DocumentoID, []byte(texto), history.Manual, history.EtiquetaPrevia); err != nil {
				a.n.degradado(err)
				return nil, err
			}
		}
	}
	rs, err := a.n.docs.AplicarGrupo(sols)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rs))
	for i, r := range rs {
		out[ss[i].DocumentoID] = r.Revision
	}
	return out, nil
}

func (a *almacenEdicion) RegistrarDeshacer(grupo, origen, operacion string, docs []string) error {
	entradas := make([]history.EntradaDeshacer, 0, len(docs))
	for _, id := range docs {
		texto, _ := a.n.docs.Texto(id)
		entradas = append(entradas, history.EntradaDeshacer{DocumentoID: id, Grupo: grupo, Origen: origen, Descripcion: operacion, Ambito: history.AmbitoDocumento, Datos: []byte(texto)})
	}
	var err error
	if len(entradas) == 1 {
		err = a.n.hist.RegistrarEstado(context.Background(), entradas[0])
	} else {
		err = a.n.hist.RegistrarGrupo(context.Background(), entradas)
	}
	a.n.degradado(err)
	return err
}

func (a *almacenEdicion) Restaurar(grupo string, textos map[string]string) error {
	return a.n.docs.RestaurarGrupo(textos, "revertir-"+grupo, documents.OrigenLienzo)
}
