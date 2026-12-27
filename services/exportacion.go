package services

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/export"
	"diagramas/internal/exporting"
	"diagramas/internal/identidad"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/policy"
	"diagramas/internal/preferences"
	"diagramas/internal/profiles"
	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// Nombres y códigos propios de ExportacionService (011 contracts/servicios.md).
const (
	// EventoExportacion informa del avance de una tarea: un evento por
	// entrada y un último con Terminada.
	EventoExportacion  = "exportacion:progreso"
	CodigoPlanCaducado = "EXP-PLAN-CADUCADO"
	// CodigoDestinoExportacion: la carpeta de destino no es una carpeta
	// absoluta existente.
	CodigoDestinoExportacion = "EXP-DESTINO-NO-VALIDO"
)

const (
	vidaPlan            = 30 * time.Minute
	maxPlanes           = 2
	maxDocumentosPlan   = 200
	tiempoEscenaExport  = 30 * time.Second
	esperaEscenaVentana = 1500 * time.Millisecond
	intentosEscena      = 3
	tiempoPrevisualizar = 30 * time.Second
	tiempoMermaid       = 30 * time.Second
)

var (
	formatosIndividuales = []string{"pdf", "svg", "png", "jpeg", "webp", "html", "md"}
	formatosConsolidado  = []string{"pdf", "html", "md"}
)

// OpcionesExportacionDTO son los parámetros de salida compartidos por el
// plan y la previsualización. Vacío toma el valor por omisión (claro, A4,
// modo automático).
type OpcionesExportacionDTO struct {
	Plantilla   string   `json:"plantilla,omitempty"`
	Tema        string   `json:"tema,omitempty"`
	Pagina      string   `json:"pagina,omitempty"`
	Orientacion string   `json:"orientacion,omitempty"`
	Modo        string   `json:"modo,omitempty"`
	Escala      *float64 `json:"escala,omitempty"`
	UmbralTexto *float64 `json:"umbralTexto,omitempty"`
	// EscalaImagen de PNG, JPEG y WebP; vacío es 2x (RF-041).
	EscalaImagen *float64 `json:"escalaImagen,omitempty"`
	// Ancho, Alto (píxeles) y DPI sustituyen a la escala: solo uno de los
	// cuatro. Calidad es la de JPEG. Fondo es «transparente» o #rrggbb; vacío,
	// el del tema y el formato.
	Ancho   *int     `json:"ancho,omitempty"`
	Alto    *int     `json:"alto,omitempty"`
	DPI     *float64 `json:"dpi,omitempty"`
	Calidad *int     `json:"calidad,omitempty"`
	Fondo   string   `json:"fondo,omitempty"`
	// Identidad sobre la plantilla (RF-036). Ausente, la del perfil.
	Identidad *identidad.Identidad `json:"identidad,omitempty"`
	// Nivel de detalle de un diagrama DBML: «titulos», «claves» o «completo»
	// (vacío) (RF-042a).
	Nivel string `json:"nivel,omitempty"`
}

// SolicitudExportacionDTO pide un plan. Perfil aporta Documentos, Formatos y
// opciones cuando van vacíos; los parámetros ordinarios nunca pueden pedir lo
// que el perfil excluye.
type SolicitudExportacionDTO struct {
	ProyectoID  string   `json:"proyectoId"`
	Perfil      string   `json:"perfil,omitempty"`
	Documentos  []string `json:"documentos,omitempty"`
	Formatos    []string `json:"formatos,omitempty"`
	Consolidado bool     `json:"consolidado,omitempty"`
	Titulo      string   `json:"titulo,omitempty"`
	Descripcion string   `json:"descripcion,omitempty"`
	// Destino: carpeta absoluta elegida en el diálogo nativo.
	Destino       string `json:"destino"`
	IncluirFuente bool   `json:"incluirFuente,omitempty"`
	// IncluirDefiniciones escribe en los documentos las definiciones SQL
	// completas conservadas en el proyecto (014 RF-058).
	IncluirDefiniciones bool                   `json:"incluirDefiniciones,omitempty"`
	IncluirSQL          bool                   `json:"incluirSql,omitempty"`
	Opciones            OpcionesExportacionDTO `json:"opciones"`
	// Incompleto: la persona pidió «Exportar de todos modos (incompleto)»
	// (RF-053). Un PDF sin gráfico se planifica con su sección de error.
	Incompleto bool `json:"incompleto,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *SolicitudExportacionDTO) UnmarshalJSON(d []byte) error {
	type alias SolicitudExportacionDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = SolicitudExportacionDTO(a)
	return err
}

// EntradaPlanDTO es una salida del plan.
type EntradaPlanDTO struct {
	Documento string `json:"documento"`
	Nombre    string `json:"nombre"`
	Formato   string `json:"formato"`
	Destino   string `json:"destino"`
	// Paginas de los formatos paginados; 0 en el resto.
	Paginas int `json:"paginas"`
	// Existe: el destino ya existe y no se sustituirá sin confirmar.
	Existe bool `json:"existe"`
	// Error es un código si la salida ya no es posible (documento sin
	// gráfico o imagen por encima del tope).
	Error string `json:"error,omitempty"`
	// AnchoPx y AltoPx de PNG, JPEG y WebP; 0 en el resto (CA-041).
	AnchoPx int `json:"anchoPx"`
	AltoPx  int `json:"altoPx"`
}

// DimensionesDTO pide el tamaño de una imagen antes de exportarla.
type DimensionesDTO struct {
	ProyectoID  string                 `json:"proyectoId"`
	DocumentoID string                 `json:"documentoId"`
	Opciones    OpcionesExportacionDTO `json:"opciones"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *DimensionesDTO) UnmarshalJSON(d []byte) error {
	type alias DimensionesDTO
	a, err := decodificar[alias](d, topeRef)
	*x = DimensionesDTO(a)
	return err
}

// DimensionesImagenDTO son los píxeles, la memoria estimada y sus avisos.
type DimensionesImagenDTO struct {
	Ancho     int                        `json:"ancho"`
	Alto      int                        `json:"alto"`
	MemoriaMB int64                      `json:"memoriaMb"`
	Avisos    []IncidenciaImportacionDTO `json:"avisos"`
}

// PlanExportacionDTO se calcula antes de escribir nada (RF-025, RF-040).
type PlanExportacionDTO struct {
	PlanID   string                     `json:"planId"`
	Entradas []EntradaPlanDTO           `json:"entradas"`
	Avisos   []IncidenciaImportacionDTO `json:"avisos"`
	// Incompletos son los documentos cuyo gráfico no se pudo producir: un
	// consolidado los sustituye por una sección de error y pide confirmación.
	Incompletos []string `json:"incompletos"`
	Caduca      string   `json:"caduca"`
}

// ConfirmacionesDTO son las autorizaciones de la persona.
type ConfirmacionesDTO struct {
	// PermitirParcial autoriza escribir un consolidado con secciones de
	// error y salidas con texto ilegible (RF-033, RF-040).
	PermitirParcial bool `json:"permitirParcial,omitempty"`
	// Estricto: cualquier omisión o aviso de legibilidad es un fallo y el
	// destino anterior se conserva.
	Estricto bool `json:"estricto,omitempty"`
	// Sobrescribir autoriza sustituir los destinos que ya existen.
	Sobrescribir bool `json:"sobrescribir,omitempty"`
}

// ExportarDTO ejecuta un plan.
type ExportarDTO struct {
	PlanID         string            `json:"planId"`
	Confirmaciones ConfirmacionesDTO `json:"confirmaciones"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ExportarDTO) UnmarshalJSON(d []byte) error {
	type alias ExportarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ExportarDTO(a)
	return err
}

// TareaExportacionDTO identifica la tarea en marcha.
type TareaExportacionDTO struct {
	TareaID string `json:"tareaId"`
}

// ResultadoExportacionDTO es un resultado con los estados de RF-118.
type ResultadoExportacionDTO struct {
	Documento string   `json:"documento"`
	Formato   string   `json:"formato"`
	Destino   string   `json:"destino"`
	Estado    string   `json:"estado"`
	Motivo    string   `json:"motivo,omitempty"`
	Omisiones []string `json:"omisiones"`
	Avisos    []string `json:"avisos"`
}

// ProgresoExportacionDTO es la carga de exportacion:progreso.
type ProgresoExportacionDTO struct {
	TareaID    string                    `json:"tareaId"`
	Hechas     int                       `json:"hechas"`
	Total      int                       `json:"total"`
	Terminada  bool                      `json:"terminada"`
	Resultados []ResultadoExportacionDTO `json:"resultados"`
}

// PrevisualizarDTO pide la imagen de una página.
type PrevisualizarDTO struct {
	ProyectoID  string                 `json:"proyectoId"`
	DocumentoID string                 `json:"documentoId"`
	Pagina      int                    `json:"pagina"`
	Ancho       int                    `json:"ancho"`
	Opciones    OpcionesExportacionDTO `json:"opciones"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *PrevisualizarDTO) UnmarshalJSON(d []byte) error {
	type alias PrevisualizarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = PrevisualizarDTO(a)
	return err
}

// PaginaPrevisualizadaDTO lleva el PNG en base64.
type PaginaPrevisualizadaDTO struct {
	PNG     string `json:"png"`
	Paginas int    `json:"paginas"`
}

// DinamicaPerfilDTO es la selección dinámica de un perfil.
type DinamicaPerfilDTO struct {
	Carpetas  []string `json:"carpetas,omitempty"`
	Nombres   []string `json:"nombres,omitempty"`
	Tipos     []string `json:"tipos,omitempty"`
	Etiquetas []string `json:"etiquetas,omitempty"`
}

// PerfilExportacionDTO refleja el perfil del proyecto (data-model.md).
type PerfilExportacionDTO struct {
	Nombre    string             `json:"nombre"`
	Manual    []string           `json:"manual,omitempty"`
	Dinamica  *DinamicaPerfilDTO `json:"dinamica,omitempty"`
	Excluidos []string           `json:"excluidos,omitempty"`
	Fuente    *bool              `json:"fuente,omitempty"`
	SQL       bool               `json:"sql,omitempty"`
	Formatos  []string           `json:"formatos,omitempty"`
	Plantilla string             `json:"plantilla,omitempty"`
	// Identidad sobre la plantilla (RF-036).
	Identidad   *identidad.Identidad `json:"identidad,omitempty"`
	Tema        string               `json:"tema,omitempty"`
	Pagina      string               `json:"pagina,omitempty"`
	Escala      *float64             `json:"escala,omitempty"`
	UmbralTexto *float64             `json:"umbralTexto,omitempty"`
}

// GuardarPerfilDTO guarda un perfil en el proyecto.
type GuardarPerfilDTO struct {
	ProyectoID string               `json:"proyectoId"`
	Perfil     PerfilExportacionDTO `json:"perfil"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *GuardarPerfilDTO) UnmarshalJSON(d []byte) error {
	type alias GuardarPerfilDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = GuardarPerfilDTO(a)
	return err
}

// BorrarPerfilDTO borra un perfil por nombre.
type BorrarPerfilDTO struct {
	ProyectoID string `json:"proyectoId"`
	Nombre     string `json:"nombre"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *BorrarPerfilDTO) UnmarshalJSON(d []byte) error {
	type alias BorrarPerfilDTO
	a, err := decodificar[alias](d, topeRef)
	*x = BorrarPerfilDTO(a)
	return err
}

// SeleccionPerfilDTO pide qué documentos elige un perfil o un borrador sin
// nombre (los filtros del diálogo).
type SeleccionPerfilDTO struct {
	ProyectoID string               `json:"proyectoId"`
	Perfil     PerfilExportacionDTO `json:"perfil"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *SeleccionPerfilDTO) UnmarshalJSON(d []byte) error {
	type alias SeleccionPerfilDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = SeleccionPerfilDTO(a)
	return err
}

// SeleccionPerfilResultadoDTO son identificadores de documentos: los elegidos,
// con las exclusiones ya aplicadas, y los que el perfil excluye.
type SeleccionPerfilResultadoDTO struct {
	Documentos []string `json:"documentos"`
	Excluidos  []string `json:"excluidos"`
}

// PlantillaDTO describe una plantilla incluida.
type PlantillaDTO struct {
	ID       string `json:"id"`
	Nombre   string `json:"nombre"`
	Primario string `json:"primario"`
	Acento   string `json:"acento"`
}

type planGuardado struct {
	creado   time.Time
	destino  string
	entradas []exporting.Entrada
	gen      *export.Generador
	// incompleto: se pidió exportar de todos modos. parciales: documentos con
	// gráfico pero con errores, que no se escriben sin confirmación.
	incompleto bool
	parciales  map[string]bool
}

// ExportacionService calcula planes y escribe las salidas de 011. Usa el
// mismo motor que la CLI (internal/export e internal/exporting).
type ExportacionService struct {
	n       *Nucleo
	mermaid *mermaid.Analizador
	dbml    *dbml.Analizador
	// visuales es el complemento de la sesión, compartido con el lienzo.
	visuales *almacenVisual
	// sistema es la etiqueta de idioma de Windows, para la preferencia «sistema».
	sistema func() string

	mu     sync.Mutex
	planes map[string]*planGuardado
	ahora  func() time.Time
}

// NuevoExportacion crea el servicio.
func NuevoExportacion(d *Dependencias) *ExportacionService {
	s := &ExportacionService{n: nucleo(d), planes: map[string]*planGuardado{}, visuales: d.visualDe(), ahora: time.Now}
	if d != nil {
		s.mermaid, s.dbml, s.sistema = d.Mermaid, d.ModeloDBML, d.IdiomaSistema
	}
	return s
}

func destinoNoValido() error { return validation.Nuevo(CodigoDestinoExportacion, nil) }

func nombreDeRuta(ruta string) string {
	b := path.Base(ruta)
	return strings.TrimSuffix(b, path.Ext(b))
}

// candidatos de las exportaciones: los documentos del manifiesto con ruta.
func candidatos(p *proyectoAbierto) []profiles.Candidato {
	var cs []profiles.Candidato
	for _, d := range p.m.Documentos {
		if d.Vinculado || d.Ruta == "" {
			continue
		}
		cs = append(cs, profiles.Candidato{Ruta: d.Ruta, Tipo: d.Tipo, Etiquetas: d.Etiquetas})
	}
	return cs
}

// opciones son las pedidas más el idioma resuelto de la interfaz, que decide
// la marca de un gráfico parcial (011 RF-053).
func (s *ExportacionService) opciones(o OpcionesExportacionDTO) (export.Opciones, error) {
	op, err := opcionesDe(o)
	op.Idioma = s.idioma()
	return op, err
}

// idioma es el de la interfaz; sin preferencias legibles queda el español.
func (s *ExportacionService) idioma() string {
	if s.n.op.Preferencias == nil {
		return "es"
	}
	p, err := s.n.op.Preferencias.Obtener()
	if err != nil {
		return "es"
	}
	var sistema string
	if s.sistema != nil {
		sistema = s.sistema()
	}
	return preferences.ResolverIdioma(p.Idioma, sistema)
}

func opcionesDe(o OpcionesExportacionDTO) (export.Opciones, error) {
	pag := export.OpcionesPorOmision()
	if o.Pagina != "" {
		pag.Tamano = export.Tamano(o.Pagina)
	}
	pag.Orientacion = export.Orientacion(o.Orientacion)
	pag.Modo = export.Modo(o.Modo)
	pag.Escala = o.Escala
	if o.UmbralTexto != nil {
		pag.UmbralTexto = *o.UmbralTexto
	}
	if err := pag.Validar(); err != nil {
		return export.Opciones{}, err
	}
	tema, err := export.TemaPorNombre(o.Tema)
	if err != nil {
		return export.Opciones{}, err
	}
	op := export.Opciones{Pagina: pag, Tema: &tema}
	if op.Imagen, err = imagenDe(o); err != nil {
		return export.Opciones{}, err
	}
	if o.Calidad != nil {
		if err = export.ValidarCalidad(*o.Calidad); err != nil {
			return export.Opciones{}, err
		}
		op.Calidad = *o.Calidad
	}
	if o.Fondo != "" {
		if op.Fondo, err = export.FondoPorNombre(o.Fondo); err != nil {
			return export.Opciones{}, err
		}
	}
	if o.Plantilla != "" {
		pl, ok := export.PlantillaPorID(o.Plantilla)
		if !ok {
			return export.Opciones{}, validation.Nuevo(export.CodigoPlantillaNoValida, map[string]string{"campo": "id"})
		}
		op.Plantilla = &pl
	}
	if o.Identidad != nil {
		if err = o.Identidad.Validar(); err != nil {
			return export.Opciones{}, err
		}
		op.Plantilla = export.AplicarIdentidad(op.Plantilla, o.Identidad)
	}
	return op, nil
}

// imagenDe valida el tamaño pedido; sin indicar, la escala 2x (RF-041).
func imagenDe(o OpcionesExportacionDTO) (export.OpcionesImagen, error) {
	var im export.OpcionesImagen
	positivo := func(campo string, v float64) error {
		if !(v > 0) {
			return validation.Nuevo(export.CodigoOpcionNoValida, map[string]string{"campo": campo})
		}
		return nil
	}
	var errs []error
	if o.EscalaImagen != nil {
		im.Escala = *o.EscalaImagen
		errs = append(errs, positivo("escala", im.Escala))
	}
	if o.Ancho != nil {
		im.Ancho = *o.Ancho
		errs = append(errs, positivo("width", float64(im.Ancho)))
	}
	if o.Alto != nil {
		im.Alto = *o.Alto
		errs = append(errs, positivo("height", float64(im.Alto)))
	}
	if o.DPI != nil {
		im.DPI = *o.DPI
		errs = append(errs, positivo("dpi", im.DPI))
	}
	for _, err := range errs {
		if err != nil {
			return im, err
		}
	}
	if im == (export.OpcionesImagen{}) {
		im.Escala = export.EscalaImagenInicial
	}
	return im, im.Validar()
}

// ---------------------------------------------------------------- contenido

// proveedorProyecto prepara el contenido de un documento del proyecto: el
// texto vigente (también el de un documento con cambios sin guardar) y su
// escena o su SVG de Mermaid.
type proveedorProyecto struct {
	s      *ExportacionService
	p      *proyectoAbierto
	fuente bool
	// definiciones: la persona pidió las definiciones SQL completas.
	definiciones bool
	// detalle de las escenas DBML; vacío es el completo.
	detalle string
	mu      sync.Mutex
	cache   map[string]export.Contenido
}

func (pv *proveedorProyecto) Contenido(ctx context.Context, d export.Documento) (export.Contenido, error) {
	pv.mu.Lock()
	c, ok := pv.cache[d.ID]
	pv.mu.Unlock()
	if ok {
		return c, nil
	}
	c, err := pv.s.construir(ctx, pv.p, d.ID)
	if err == nil {
		err = pv.s.aplicarDetalle(ctx, d, &c, pv.detalle)
	}
	if err == nil {
		pv.s.anadirLogicas(pv.p, d, &c)
	}
	if err != nil {
		return c, err
	}
	if !pv.fuente {
		c.Fuente = ""
	}
	if pv.definiciones {
		if c.Definiciones, err = definicionesDelProyecto(pv.p.raiz, d.ID); err != nil {
			return c, err
		}
	}
	pv.mu.Lock()
	pv.cache[d.ID] = c
	pv.mu.Unlock()
	return c, nil
}

func (s *ExportacionService) construir(ctx context.Context, p *proyectoAbierto, docID string) (export.Contenido, error) {
	inst, abierto, err := s.instantanea(ctx, p, docID)
	if err != nil {
		return export.Contenido{Codigo: codigoErrorExp(err)}, nil
	}
	if !abierto {
		defer s.n.cerrar(docID)
	}
	c := export.Contenido{Fuente: inst.Texto}
	if inst.Tipo == "mermaid" && s.mermaid != nil && !mermaid.ExportaDesdeEscena(inst.Texto) {
		cx, cancelar := context.WithTimeout(ctx, tiempoMermaid)
		defer cancelar()
		d, ds, err := s.mermaid.Dibujar(cx, inst.Texto)
		switch {
		case err != nil:
			if ctx.Err() != nil {
				return c, err
			}
			c.Codigo = codigoErrorExp(err)
		case d == nil:
			c.Codigo = codigoPrimero(ds)
		default:
			c.SVG = d.SVG
		}
		return c, nil
	}
	e, codigo := s.escena(ctx, inst)
	if e == nil {
		c.Codigo = codigo
		return c, nil
	}
	c.Escena = e
	c.Visual, c.Aviso = s.visual(p, inst) //nolint:contextcheck // lectura local, como el resto del lienzo
	c.ConErrores = s.n.escenas.CodigoError(inst.ID, inst.Revision)
	return c, nil
}

func codigoErrorExp(err error) string {
	if e, ok := errors.AsType[*validation.Error](err); ok {
		return e.Codigo
	}
	return export.CodigoGraficoFallido
}

func codigoPrimero(ds []diagrams.Diagnostico) string {
	if len(ds) > 0 && ds[0].Codigo != "" {
		return ds[0].Codigo
	}
	return CodigoEscenaNoDisponible
}

// instantanea devuelve el documento; si no estaba abierto lo abre y lo
// indica para cerrarlo al terminar.
func (s *ExportacionService) instantanea(ctx context.Context, p *proyectoAbierto, docID string) (documents.Instantanea, bool, error) {
	if i, err := s.n.docs.Instantanea(docID); err == nil {
		return i, true, nil
	}
	i, err := s.n.abrirDocumento(ctx, AbrirDTO{ProyectoID: p.id, DocumentoID: docID})
	return i, false, err
}

// escena devuelve la escena vigente del documento o el código por el que no
// la hay. La ventana pide la suya por su cuenta: si ya la está calculando se
// espera a esa, sin cancelarla. Cada solicitud de la ventana cancela la
// anterior del mismo documento: si cancela la de aquí, se espera un momento a
// la que ha ganado y se reintenta.
func (s *ExportacionService) escena(ctx context.Context, i documents.Instantanea) (*diagrams.Escena, string) {
	if s.n.escenas == nil {
		return nil, CodigoEscenaNoDisponible
	}
	vigente := func() *diagrams.Escena {
		if e := s.n.escenas.Escena(i.ID); e != nil && e.Revision == i.Revision && e.Estado == diagrams.Vigente {
			return e
		}
		return nil
	}
	if e := vigente(); e != nil {
		return e, ""
	}
	codigo := CodigoEscenaNoDisponible
	for range intentosEscena {
		id, propia, err := s.n.escenas.Compartir(diagrams.SolicitudEscena{DocumentoID: i.ID, Revision: i.Revision, Lenguaje: lenguajeDeTipo(i.Tipo), Sintaxis: diagrams.SintaxisDeTipo(i.Tipo), Fuente: i.Texto}) //nolint:contextcheck // el planificador tiene su propio contexto cancelable
		if err != nil {
			return nil, codigoErrorExp(err)
		}
		cancelar := func() {
			if propia {
				s.n.escenas.Cancelar(id)
			}
		}
		var r diagrams.ResultadoEscena
		var terminada bool
		var errR error
		if !espera(ctx, tiempoEscenaExport, func() bool {
			r, terminada, errR = s.n.escenas.Resultado(id)
			return errR != nil || terminada
		}) {
			cancelar()
			return nil, CodigoEscenaNoDisponible
		}
		if errR != nil {
			return nil, codigoErrorExp(errR)
		}
		if !terminada {
			cancelar()
			return nil, CodigoEscenaNoDisponible
		}
		if r.Escena != nil && r.Escena.Estado == diagrams.Vigente {
			return r.Escena, ""
		}
		codigo = codigoPrimero(r.Diagnosticos)
		if codigo != diagrams.CodigoCancelada {
			return nil, codigo
		}
		// Otra solicitud la canceló: si esa llega a buen puerto, se usa.
		if !espera(ctx, esperaEscenaVentana, func() bool { return vigente() != nil }) {
			return nil, CodigoEscenaNoDisponible
		}
		if e := vigente(); e != nil {
			return e, ""
		}
	}
	return nil, codigo
}

// espera consulta cada pocos milisegundos hasta que listo() sea verdadero,
// venza el plazo (devuelve true: se sigue adelante) o se cancele el contexto
// (devuelve false).
func espera(ctx context.Context, plazo time.Duration, listo func() bool) bool {
	if listo() {
		return true
	}
	limite := time.NewTimer(plazo)
	defer limite.Stop()
	tic := time.NewTicker(10 * time.Millisecond)
	defer tic.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-limite.C:
			return true
		case <-tic.C:
			if listo() {
				return true
			}
		}
	}
}

// ---------------------------------------------------------------- plan

// Planificar calcula qué se escribirá, sin escribir nada.
func (s *ExportacionService) Planificar(x SolicitudExportacionDTO) (PlanExportacionDTO, error) {
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return PlanExportacionDTO{}, err
	}
	if !filepath.IsAbs(x.Destino) {
		return PlanExportacionDTO{}, destinoNoValido()
	}
	if st, errS := os.Stat(x.Destino); errS != nil || !st.IsDir() {
		return PlanExportacionDTO{}, destinoNoValido()
	}
	raizP, err := os.OpenRoot(p.raiz)
	if err != nil {
		return PlanExportacionDTO{}, destinoNoValido()
	}
	defer raizP.Close()
	x, excluirFuente, err := aplicarPerfil(raizP, p, x)
	if err != nil {
		return PlanExportacionDTO{}, err
	}
	if err = validarSolicitud(x); err != nil {
		return PlanExportacionDTO{}, err
	}
	op, err := s.opciones(x.Opciones)
	if err != nil {
		return PlanExportacionDTO{}, err
	}
	detalle, err := detalleDe(x.Opciones.Nivel)
	if err != nil {
		return PlanExportacionDTO{}, err
	}
	if op.Plantilla != nil && op.Plantilla.Logotipo != "" {
		if op.Logotipo, err = identidad.LeerLogotipo(raizP, op.Plantilla.Logotipo); err != nil {
			return PlanExportacionDTO{}, err
		}
	}
	op.IncluirFuente = x.IncluirFuente && !excluirFuente
	op.IncluirDefiniciones = x.IncluirDefiniciones

	docs, err := documentosDe(p, x.Documentos)
	if err != nil {
		return PlanExportacionDTO{}, err
	}
	pv := &proveedorProyecto{s: s, p: p, fuente: op.IncluirFuente, definiciones: op.IncluirDefiniciones, detalle: detalle, cache: map[string]export.Contenido{}}
	cons := map[string]export.Consolidado{}
	if x.Consolidado {
		titulo, descripcion := x.Titulo, x.Descripcion
		if id := x.Opciones.Identidad; id != nil {
			titulo, descripcion = cmp.Or(titulo, id.Titulo), cmp.Or(descripcion, id.Descripcion)
		}
		if titulo == "" {
			titulo = p.m.Proyecto.Nombre
		}
		autor := ""
		if op.Plantilla != nil {
			autor = op.Plantilla.Autor
		}
		cons["consolidado"] = export.Consolidado{Titulo: titulo, Descripcion: descripcion, Autor: autor,
			Fecha: s.n.op.Reloj.Ahora().Format("2006-01-02"), Documentos: docs}
	}
	gen := export.NuevoGenerador(pv, docs, cons, op)
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelar()

	plan := &planGuardado{creado: s.ahora(), destino: x.Destino, gen: gen, incompleto: x.Incompleto, parciales: map[string]bool{}}
	usados := map[string]bool{}
	destinoUnico := func(base, ext string) string {
		d := base + "." + ext
		for i := 2; usados[strings.ToLower(d)]; i++ {
			d = base + "-" + strconv.Itoa(i) + "." + ext
		}
		usados[strings.ToLower(d)] = true
		return d
	}
	var entradas []EntradaPlanDTO
	avisos := []IncidenciaImportacionDTO{}
	incompletos := []string{}
	aviso := func(a export.Aviso, doc string) {
		avisos = append(avisos, IncidenciaImportacionDTO{Codigo: a.Codigo, Parametros: mapaAviso(a.Parametros, doc)})
	}
	if slices.ContainsFunc(x.Formatos, func(f string) bool { return f == "pdf" || f == "html" || f == "md" }) {
		for _, a := range export.AvisosContraste(op.Plantilla, op.Tema) {
			aviso(a, "")
		}
	}
	if x.Consolidado {
		c := cons["consolidado"]
		base := nombreSeguro(c.Titulo)
		paginas := 2 + len(docs)
		for _, d := range docs {
			ct, errC := pv.Contenido(ctx, d)
			if errC != nil {
				return PlanExportacionDTO{}, errC
			}
			if ct.Escena == nil && ct.SVG == "" || ct.ConErrores != "" {
				incompletos = append(incompletos, d.ID)
			}
			if ct.Escena == nil {
				continue
			}
			if pl, errP := export.Paginar(*ct.Escena, op.Pagina); errP == nil {
				paginas += len(pl.Paginas)
				for _, a := range pl.Avisos {
					aviso(a, d.ID)
				}
			}
		}
		for _, f := range x.Formatos {
			e := EntradaPlanDTO{Documento: "consolidado", Nombre: c.Titulo, Formato: f, Destino: destinoUnico(base, f)}
			if f == "pdf" {
				e.Paginas = paginas
			}
			entradas = append(entradas, e)
		}
	} else {
		for _, d := range docs {
			ct, errC := pv.Contenido(ctx, d)
			if errC != nil {
				return PlanExportacionDTO{}, errC
			}
			base := strings.TrimSuffix(d.Ruta, path.Ext(d.Ruta))
			for _, f := range x.Formatos {
				e := EntradaPlanDTO{Documento: d.ID, Nombre: d.Nombre, Formato: f, Destino: destinoUnico(base, f)}
				sinGrafico := ct.Escena == nil && ct.SVG == ""
				if sinGrafico || ct.ConErrores != "" {
					incompletos = append(incompletos, d.ID)
				}
				if ct.ConErrores != "" {
					plan.parciales[d.ID] = true
				}
				switch {
				case sinGrafico:
					// Con la sección de error, un PDF sí se puede producir.
					if f != "pdf" || !x.Incompleto {
						e.Error = ct.Codigo
						if e.Error == "" {
							e.Error = CodigoEscenaNoDisponible
						}
					}
				case f == "png" || f == "jpeg" || f == "webp":
					dim, errD := gen.DimensionesDe(ctx, d)
					if errD != nil {
						e.Error = codigoErrorExp(errD)
					}
					e.AnchoPx, e.AltoPx = dim.Ancho, dim.Alto
					for _, a := range dim.Avisos {
						aviso(a, d.ID)
					}
				case f == "pdf" && ct.Escena != nil:
					pl, errP := export.Paginar(*ct.Escena, op.Pagina)
					if errP != nil {
						e.Error = codigoErrorExp(errP)
						break
					}
					e.Paginas = len(pl.Paginas)
					for _, a := range pl.Avisos {
						aviso(a, d.ID)
					}
				}
				entradas = append(entradas, e)
			}
		}
	}
	for i := range entradas {
		_, errL := os.Lstat(filepath.Join(x.Destino, filepath.FromSlash(entradas[i].Destino)))
		entradas[i].Existe = errL == nil
		plan.entradas = append(plan.entradas, exporting.Entrada{Documento: entradas[i].Documento, Formato: entradas[i].Formato, Destino: entradas[i].Destino})
	}
	var idb [16]byte
	if _, err = rand.Read(idb[:]); err != nil {
		return PlanExportacionDTO{}, err
	}
	id := hex.EncodeToString(idb[:])
	s.guardar(id, plan)
	if entradas == nil {
		entradas = []EntradaPlanDTO{}
	}
	return PlanExportacionDTO{PlanID: id, Entradas: entradas, Avisos: avisos, Incompletos: slices.Compact(incompletos), Caduca: plan.creado.Add(vidaPlan).UTC().Format(time.RFC3339)}, nil
}

func validarSolicitud(x SolicitudExportacionDTO) error {
	combinacion := func(campos string) error {
		return validation.Nuevo(export.CodigoCombinacionInvalida, map[string]string{"campos": campos})
	}
	if len(x.Formatos) == 0 {
		return combinacion("formatos")
	}
	validos := formatosIndividuales
	if x.Consolidado {
		validos = formatosConsolidado
	}
	for _, f := range x.Formatos {
		if !slices.Contains(validos, f) {
			return combinacion("formatos,consolidado")
		}
	}
	if len(x.Documentos) == 0 {
		return combinacion("documentos")
	}
	if len(x.Documentos) > maxDocumentosPlan {
		return validation.Nuevo(export.CodigoTopeSuperado, map[string]string{"campo": "documentos", "maximo": strconv.Itoa(maxDocumentosPlan)})
	}
	return nil
}

func documentosDe(p *proyectoAbierto, ids []string) ([]export.Documento, error) {
	porID := map[string]projectDoc{}
	for _, d := range p.m.Documentos {
		porID[d.ID] = projectDoc{d.Ruta, d.Tipo}
	}
	var docs []export.Documento
	vistos := map[string]bool{}
	for _, id := range ids {
		d, ok := porID[id]
		if !ok {
			return nil, validation.Nuevo(documents.CodigoNoEncontrado, nil)
		}
		if vistos[id] {
			continue
		}
		vistos[id] = true
		docs = append(docs, export.Documento{ID: id, Ruta: d.ruta, Nombre: nombreDeRuta(d.ruta), Tipo: d.tipo})
	}
	return docs, nil
}

type projectDoc struct{ ruta, tipo string }

func mapaAviso(m map[string]string, doc string) map[string]string {
	out := map[string]string{"documento": doc}
	maps.Copy(out, m)
	return out
}

// nombreSeguro deja un nombre de archivo portable derivado del título.
func nombreSeguro(t string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(t)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '.':
			b.WriteByte('-')
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 60 {
		s = s[:60]
	}
	if s == "" {
		return "consolidado"
	}
	return s
}

// aplicarPerfil combina el perfil con los parámetros de la solicitud.
func aplicarPerfil(raiz *os.Root, p *proyectoAbierto, x SolicitudExportacionDTO) (SolicitudExportacionDTO, bool, error) {
	if x.Perfil == "" {
		return x, false, nil
	}
	perfil, err := profiles.NuevoAlmacen(raiz).Cargar(x.Perfil)
	if err != nil {
		return x, false, err
	}
	rutas := map[string]string{}
	porRuta := map[string]string{}
	for _, d := range p.m.Documentos {
		rutas[d.ID] = d.Ruta
		porRuta[d.Ruta] = d.ID
	}
	var pedidas []string
	for _, id := range x.Documentos {
		pedidas = append(pedidas, rutas[id])
	}
	ef, err := perfil.Aplicar(profiles.Parametros{Documentos: pedidas, IncluirFuente: x.IncluirFuente, IncluirSQL: x.IncluirSQL, Tema: x.Opciones.Tema})
	if err != nil {
		return x, false, err
	}
	if len(x.Documentos) == 0 {
		for _, c := range perfil.Seleccionar(candidatos(p)) {
			x.Documentos = append(x.Documentos, porRuta[c.Ruta])
		}
	}
	if len(x.Formatos) == 0 {
		x.Formatos = ef.Salida.Formatos
	}
	x.Opciones.Tema = ef.Tema
	if x.Opciones.Plantilla == "" {
		x.Opciones.Plantilla = ef.Salida.Plantilla
	}
	if x.Opciones.Identidad == nil {
		x.Opciones.Identidad = ef.Salida.Identidad
	}
	if x.Opciones.Pagina == "" {
		x.Opciones.Pagina = ef.Salida.Pagina
	}
	if x.Opciones.Escala == nil {
		x.Opciones.Escala = ef.Salida.Escala
	}
	if x.Opciones.UmbralTexto == nil {
		x.Opciones.UmbralTexto = ef.Salida.UmbralTexto
	}
	return x, ef.ExcluirFuente, nil
}

func (s *ExportacionService) guardar(id string, p *planGuardado) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ahora := s.ahora()
	for k, v := range s.planes {
		if ahora.Sub(v.creado) > vidaPlan {
			delete(s.planes, k)
		}
	}
	for len(s.planes) >= maxPlanes {
		var antiguo string
		for k, v := range s.planes {
			if antiguo == "" || v.creado.Before(s.planes[antiguo].creado) {
				antiguo = k
			}
		}
		delete(s.planes, antiguo)
	}
	s.planes[id] = p
}

func (s *ExportacionService) tomar(id string) (*planGuardado, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.planes[id]
	if !ok || s.ahora().Sub(p.creado) > vidaPlan {
		delete(s.planes, id)
		return nil, validation.Nuevo(CodigoPlanCaducado, nil)
	}
	delete(s.planes, id)
	return p, nil
}

// ---------------------------------------------------------------- exportar

func resultadoExportacion(r exporting.Resultado) ResultadoExportacionDTO {
	return ResultadoExportacionDTO{Documento: r.Documento, Formato: r.Formato, Destino: r.Destino, Estado: string(r.Estado), Motivo: r.Motivo,
		Omisiones: nonNil(r.Omisiones), Avisos: nonNil(r.Avisos)}
}

// Exportar ejecuta el plan en segundo plano; el avance llega por
// exportacion:progreso. Un plan solo se ejecuta una vez.
func (s *ExportacionService) Exportar(x ExportarDTO) (TareaExportacionDTO, error) {
	fin, err := s.n.iniciarTrabajo(policy.OpExportarCopia)
	if err != nil {
		return TareaExportacionDTO{}, err
	}
	lanzada := false
	defer func() {
		if !lanzada {
			fin()
		}
	}()
	plan, err := s.tomar(x.PlanID)
	if err != nil {
		return TareaExportacionDTO{}, err
	}
	raiz, err := os.OpenRoot(plan.destino)
	if err != nil {
		return TareaExportacionDTO{}, destinoNoValido()
	}
	var idb [8]byte
	if _, err = rand.Read(idb[:]); err != nil {
		_ = raiz.Close()
		return TareaExportacionDTO{}, err
	}
	tarea := hex.EncodeToString(idb[:])
	lanzada = true
	go func() {
		defer fin()
		s.ejecutar(tarea, raiz, plan, x.Confirmaciones)
	}()
	return TareaExportacionDTO{TareaID: tarea}, nil
}

func (s *ExportacionService) ejecutar(tarea string, raiz *os.Root, plan *planGuardado, c ConfirmacionesDTO) {
	defer raiz.Close()
	ctx := context.Background()
	plan.gen.FijarAuxiliar(func(ruta string, datos []byte) error {
		if err := raiz.MkdirAll(path.Dir(ruta), 0o750); err != nil {
			return err
		}
		return raiz.WriteFile(ruta, datos, 0o600)
	})
	plan.gen.FijarParcial(plan.incompleto && c.PermitirParcial)
	op := exporting.Opciones{Estricto: c.Estricto, PermitirParcial: c.PermitirParcial}
	if !c.Sobrescribir {
		op.Conflicto = func(destino string) bool {
			_, err := raiz.Lstat(destino)
			return err == nil
		}
	}
	rs := []ResultadoExportacionDTO{}
	for i, e := range plan.entradas {
		var r []exporting.Resultado
		var err error
		// Un gráfico con errores no se escribe sin confirmación (RF-053).
		if plan.parciales[e.Documento] && !c.PermitirParcial {
			r = []exporting.Resultado{{Documento: e.Documento, Formato: e.Formato, Destino: e.Destino, Estado: exporting.Fallido, Motivo: exporting.MotivoIncompleto, Omisiones: []string{e.Documento}}}
		} else {
			r, err = exporting.Ejecutar(ctx, raiz, []exporting.Entrada{e}, plan.gen.Generar, op)
		}
		if err != nil || len(r) == 0 {
			rs = append(rs, ResultadoExportacionDTO{Documento: e.Documento, Formato: e.Formato, Destino: e.Destino, Estado: string(exporting.Fallido),
				Motivo: exporting.MotivoEscritura, Omisiones: []string{}, Avisos: []string{}})
		} else {
			rs = append(rs, resultadoExportacion(r[0]))
		}
		s.n.emitir(EventoExportacion, ProgresoExportacionDTO{TareaID: tarea, Hechas: i + 1, Total: len(plan.entradas), Resultados: slices.Clone(rs)})
	}
	s.n.emitir(EventoExportacion, ProgresoExportacionDTO{TareaID: tarea, Hechas: len(plan.entradas), Total: len(plan.entradas), Terminada: true, Resultados: rs})
}

// ---------------------------------------------------------------- previa

// Previsualizar devuelve una página del PDF de un documento como PNG.
func (s *ExportacionService) Previsualizar(x PrevisualizarDTO) (PaginaPrevisualizadaDTO, error) {
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return PaginaPrevisualizadaDTO{}, err
	}
	op, err := s.opciones(x.Opciones)
	if err != nil {
		return PaginaPrevisualizadaDTO{}, err
	}
	detalle, err := detalleDe(x.Opciones.Nivel)
	if err != nil {
		return PaginaPrevisualizadaDTO{}, err
	}
	docs, err := documentosDe(p, []string{x.DocumentoID})
	if err != nil {
		return PaginaPrevisualizadaDTO{}, err
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoPrevisualizar)
	defer cancelar()
	pv := &proveedorProyecto{s: s, p: p, detalle: detalle, cache: map[string]export.Contenido{}}
	png, n, err := export.NuevoGenerador(pv, docs, nil, op).Previsualizar(ctx, docs[0], x.Pagina, x.Ancho)
	if err != nil {
		return PaginaPrevisualizadaDTO{}, err
	}
	return PaginaPrevisualizadaDTO{PNG: base64.StdEncoding.EncodeToString(png), Paginas: n}, nil
}

// Dimensiones calcula el tamaño de la imagen sin escribir nada (CA-041).
func (s *ExportacionService) Dimensiones(x DimensionesDTO) (DimensionesImagenDTO, error) {
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return DimensionesImagenDTO{}, err
	}
	op, err := s.opciones(x.Opciones)
	if err != nil {
		return DimensionesImagenDTO{}, err
	}
	detalle, err := detalleDe(x.Opciones.Nivel)
	if err != nil {
		return DimensionesImagenDTO{}, err
	}
	docs, err := documentosDe(p, []string{x.DocumentoID})
	if err != nil {
		return DimensionesImagenDTO{}, err
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoPrevisualizar)
	defer cancelar()
	pv := &proveedorProyecto{s: s, p: p, detalle: detalle, cache: map[string]export.Contenido{}}
	d, err := export.NuevoGenerador(pv, docs, nil, op).DimensionesDe(ctx, docs[0])
	if err != nil {
		return DimensionesImagenDTO{}, err
	}
	avisos := []IncidenciaImportacionDTO{}
	for _, a := range d.Avisos {
		avisos = append(avisos, IncidenciaImportacionDTO{Codigo: a.Codigo, Parametros: mapaAviso(a.Parametros, x.DocumentoID)})
	}
	return DimensionesImagenDTO{Ancho: d.Ancho, Alto: d.Alto, MemoriaMB: d.MemoriaB >> 20, Avisos: avisos}, nil
}

// ---------------------------------------------------------------- detalle

// detalleDe traduce el nivel pedido al detalle de la escena DBML.
func detalleDe(nivel string) (string, error) {
	switch nivel {
	case "", "completo":
		return "", nil
	case "titulos":
		return diagrams.DetalleResumen, nil
	case "compacto":
		return dbml.DetalleCompacto, nil
	case "claves":
		return dbml.DetalleClaves, nil
	}
	return "", validation.Nuevo(export.CodigoOpcionNoValida, map[string]string{"campo": "nivel"})
}

// aplicarDetalle recompone la escena de un DBML con el detalle pedido. Se
// calcula aparte del planificador de 003 para no sustituir la escena que
// enseña la ventana.
func (s *ExportacionService) aplicarDetalle(ctx context.Context, d export.Documento, c *export.Contenido, detalle string) error {
	if detalle == "" || d.Tipo != "dbml" || c.Escena == nil {
		return nil
	}
	if s.dbml == nil {
		return validation.Nuevo(export.CodigoOpcionNoValida, map[string]string{"campo": "nivel"})
	}
	m, _, err := s.dbml.Analizar(ctx, c.Fuente)
	if err != nil {
		return err
	}
	if m == nil {
		return nil // con errores se conserva el dibujo que ya había
	}
	e := dbml.Escena(m, detalle)
	e.DocumentoID, e.Revision, e.Motor, e.Estado = c.Escena.DocumentoID, c.Escena.Revision, c.Escena.Motor, c.Escena.Estado
	e = export.ConNivel(*c.Escena, e)
	c.Escena = &e
	return nil
}

// ---------------------------------------------------------------- perfiles

func perfilDTO(p profiles.Perfil) PerfilExportacionDTO {
	d := PerfilExportacionDTO{Nombre: p.Nombre, Manual: p.Seleccion.Manual, Excluidos: p.Exclusiones.Documentos, Fuente: p.Exclusiones.Fuente, SQL: p.Exclusiones.SQL,
		Formatos: p.Salida.Formatos, Plantilla: p.Salida.Plantilla, Identidad: p.Salida.Identidad, Tema: p.Salida.Tema, Pagina: p.Salida.Pagina, Escala: p.Salida.Escala, UmbralTexto: p.Salida.UmbralTexto}
	if x := p.Seleccion.Dinamica; x != nil {
		d.Dinamica = &DinamicaPerfilDTO{Carpetas: x.Carpetas, Nombres: x.Nombres, Tipos: x.Tipos, Etiquetas: x.Etiquetas}
	}
	return d
}

func (d PerfilExportacionDTO) perfil() profiles.Perfil {
	p := profiles.Perfil{Formato: "diagramas.perfil", Version: 1, Nombre: d.Nombre,
		Seleccion:   profiles.Seleccion{Manual: d.Manual},
		Exclusiones: profiles.Exclusiones{Documentos: d.Excluidos, Fuente: d.Fuente, SQL: d.SQL},
		Salida:      profiles.Salida{Formatos: d.Formatos, Plantilla: d.Plantilla, Identidad: d.Identidad, Tema: d.Tema, Pagina: d.Pagina, Escala: d.Escala, UmbralTexto: d.UmbralTexto}}
	if x := d.Dinamica; x != nil {
		p.Seleccion.Dinamica = &profiles.Dinamica{Carpetas: x.Carpetas, Nombres: x.Nombres, Tipos: x.Tipos, Etiquetas: x.Etiquetas}
	}
	return p
}

// Perfiles lista los perfiles válidos del proyecto.
func (s *ExportacionService) Perfiles(x ProyectoRefDTO) ([]PerfilExportacionDTO, error) {
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return nil, err
	}
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return nil, err
	}
	defer raiz.Close()
	al := profiles.NuevoAlmacen(raiz)
	nombres, err := al.Listar()
	if err != nil {
		return nil, err
	}
	out := []PerfilExportacionDTO{}
	for _, n := range nombres {
		if pf, errC := al.Cargar(n); errC == nil {
			out = append(out, perfilDTO(pf))
		}
	}
	return out, nil
}

func escribiblePerfiles(p *proyectoAbierto) error {
	if p.soloLectura || p.copia {
		return validation.Nuevo(documents.CodigoSoloLectura, nil)
	}
	return nil
}

// GuardarPerfil valida y guarda el perfil en el proyecto.
func (s *ExportacionService) GuardarPerfil(x GuardarPerfilDTO) error {
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return err
	}
	if err = escribiblePerfiles(p); err != nil {
		return err
	}
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return err
	}
	defer raiz.Close()
	return profiles.NuevoAlmacen(raiz).Guardar(x.Perfil.perfil())
}

// BorrarPerfil borra un perfil del proyecto.
func (s *ExportacionService) BorrarPerfil(x BorrarPerfilDTO) error {
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return err
	}
	if err = escribiblePerfiles(p); err != nil {
		return err
	}
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return err
	}
	defer raiz.Close()
	return profiles.NuevoAlmacen(raiz).Borrar(x.Nombre)
}

// Seleccion calcula, sin escribir nada, qué elige un perfil o un borrador
// (RF-034 y RF-035). La regla es la misma que aplica la CLI.
func (s *ExportacionService) Seleccion(x SeleccionPerfilDTO) (SeleccionPerfilResultadoDTO, error) {
	res := SeleccionPerfilResultadoDTO{Documentos: []string{}, Excluidos: []string{}}
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return res, err
	}
	pf := x.Perfil.perfil()
	if pf.Nombre == "" {
		pf.Nombre = "borrador"
	}
	if err = pf.Validar(); err != nil {
		return res, err
	}
	porRuta := map[string]string{}
	for _, d := range p.m.Documentos {
		porRuta[d.Ruta] = d.ID
	}
	cs := candidatos(p)
	for _, c := range pf.Seleccionar(cs) {
		res.Documentos = append(res.Documentos, porRuta[c.Ruta])
	}
	for _, c := range cs {
		if pf.Excluido(c.Ruta) {
			res.Excluidos = append(res.Excluidos, porRuta[c.Ruta])
		}
	}
	return res, nil
}

// Plantillas devuelve las plantillas incluidas.
func (s *ExportacionService) Plantillas() ([]PlantillaDTO, error) {
	ps, err := export.Plantillas()
	if err != nil {
		return nil, err
	}
	out := make([]PlantillaDTO, 0, len(ps))
	for _, p := range ps {
		out = append(out, PlantillaDTO{ID: p.ID, Nombre: p.Nombre, Primario: p.Colores.Primario, Acento: p.Colores.Acento})
	}
	return out, nil
}

// definicionesDelProyecto lee las definiciones SQL que el proyecto conserva
// para un documento importado (014 RF-058), ordenadas por objeto.
func definicionesDelProyecto(carpeta, docID string) ([]export.Definicion, error) {
	raiz, err := os.OpenRoot(carpeta)
	if err != nil {
		return nil, err
	}
	defer raiz.Close()
	reg, ok, err := reverse.NuevasReferencias(raiz).Cargar(docID)
	if err != nil || !ok || !reg.Importacion.DefinicionesConservadas {
		return nil, err
	}
	var out []export.Definicion
	for _, id := range slices.Sorted(maps.Keys(reg.Importacion.Definiciones)) {
		nombre := id
		for _, o := range reg.Importacion.Objetos {
			if o.ID == id {
				nombre = string(o.Categoria) + " " + o.Esquema + "." + o.Nombre
			}
		}
		out = append(out, export.Definicion{Nombre: nombre, Texto: reg.Importacion.Definiciones[id]})
	}
	return out, nil
}
