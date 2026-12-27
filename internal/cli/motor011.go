package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/exporting"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/identidad"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/validation"
)

// VersionMotor011 forma parte de la huella incremental: súbala cuando cambie
// la salida de internal/export para que --update regenere lo ya exportado.
const VersionMotor011 = "export-2"

// Códigos del adaptador del motor de 011.
const (
	CodigoConsolidadoSinDocumentos = "CLI-CONSOLIDADO-SIN-DOCUMENTOS"
	CodigoPlantillaDesconocida     = "CLI-PLANTILLA-DESCONOCIDA"
	idConsolidado                  = "consolidado"
)

// MermaidSVG es lo que el motor de 011 necesita además de Motores para los
// documentos Mermaid: su SVG propio. Lo implementa internal/composicion.
type MermaidSVG interface {
	MermaidSVG(ctx context.Context, fuente string) (string, []diagrams.Diagnostico, error)
}

// Motor011 conecta internal/export (pintor y consolidados de 011) con el
// puerto Exportador: es el Siguiente de ExportadorBase. Produce png, svg,
// pdf, jpeg, webp, markdown y html, y los consolidados de --combine.
type Motor011 struct {
	Motores Motores
}

var formatosDe011 = []string{"png", "svg", "pdf", "jpeg", "webp", "markdown", "html"}

// FormatosConsolidado son los formatos que admite --combine (RF-032).
var FormatosConsolidado = []string{"pdf", "html", "markdown"}

// Version identifica el motor.
func (Motor011) Version() string { return VersionMotor011 }

// Formatos que produce.
func (Motor011) Formatos() []string { return slices.Clone(formatosDe011) }

// formatoInterno traduce el nombre de la CLI al del motor.
func formatoInterno(f string) string {
	if f == "markdown" {
		return "md"
	}
	return f
}

// estilosEfectivos son los parámetros de salida que no son recursos: el tema
// y la plantilla con la que se pinta.
type estilosEfectivos struct {
	Tema      export.Tema
	Plantilla *export.Plantilla
	Pagina    export.OpcionesPagina
	Imagen    export.OpcionesImagen
	Calidad   int
	Fondo     *svg.Color
	Fuente    bool
	Identidad *identidad.Identidad `json:",omitempty"`
}

// ajustes convierte las propiedades ya resueltas (RF-047) en opciones del
// motor. Un valor fuera de rango se rechaza con un código estable.
func ajustes(s Solicitud) (export.Opciones, error) {
	p := s.Propiedades
	var op export.Opciones
	boolean := func(k string) bool { v, _ := strconv.ParseBool(p[k]); return v }
	var escala *float64
	if v, ok := p["scale"]; ok {
		x, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return op, validation.Nuevo(export.CodigoOpcionNoValida, map[string]string{"campo": "escala"})
		}
		escala = &x
	}
	pag, err := export.Resolver(export.Banderas{Ajuste: boolean("fit"), Mosaico: boolean("tile"), Escala: escala})
	if err != nil {
		return op, err
	}
	if v := p["page-size"]; v != "" {
		pag.Tamano = tamanoDe(v)
	}
	pag.Orientacion = orientacionDe(p["orientation"])
	if v, ok := p["min-font-size"]; ok {
		x, errN := strconv.ParseFloat(v, 64)
		if errN != nil {
			return op, validation.Nuevo(export.CodigoOpcionNoValida, map[string]string{"campo": "umbralTexto"})
		}
		pag.UmbralTexto = x
	}
	if err = pag.Validar(); err != nil {
		return op, err
	}
	tema, err := export.TemaPorNombre(p["theme"])
	if err != nil {
		return op, err
	}
	op = export.Opciones{Pagina: pag, Tema: &tema, IncluirFuente: boolean("include-source")}
	for _, c := range []struct {
		k string
		f func(float64)
	}{
		{"width", func(x float64) { op.Imagen.Ancho = int(x) }},
		{"height", func(x float64) { op.Imagen.Alto = int(x) }},
		{"dpi", func(x float64) { op.Imagen.DPI = x }},
		{"quality", func(x float64) { op.Calidad = int(x) }},
	} {
		if v, ok := p[c.k]; ok {
			x, errN := strconv.ParseFloat(v, 64)
			if errN != nil || x <= 0 {
				return op, validation.Nuevo(export.CodigoOpcionNoValida, map[string]string{"campo": c.k})
			}
			c.f(x)
		}
	}
	if op.Calidad != 0 {
		if err = export.ValidarCalidad(op.Calidad); err != nil {
			return op, err
		}
	}
	if v := p["background"]; v != "" {
		if op.Fondo, err = export.FondoPorNombre(v); err != nil {
			return op, err
		}
	}
	if id := p["template"]; id != "" {
		pl, ok := export.PlantillaPorID(id)
		if !ok {
			return op, validation.Nuevo(CodigoPlantillaDesconocida, nil)
		}
		op.Plantilla = &pl
	}
	if s.Identidad != nil {
		if err = s.Identidad.Validar(); err != nil {
			return op, err
		}
		op.Plantilla = export.AplicarIdentidad(op.Plantilla, s.Identidad)
	}
	return op, nil
}

func tamanoDe(v string) export.Tamano {
	switch w := strings.ToLower(v); w {
	case "carta", "letter":
		return export.Carta
	case "auto", "automatico", "automático":
		return export.Automatico
	default:
		return export.Tamano(strings.ToUpper(v))
	}
}

func orientacionDe(v string) export.Orientacion {
	switch strings.ToLower(v) {
	case "vertical", "portrait":
		return export.Vertical
	case "horizontal", "landscape":
		return export.Horizontal
	}
	return export.Orientacion(v)
}

// rutaLogotipo es la ruta absoluta del logotipo de la plantilla, o "".
func rutaLogotipo(s Solicitud, op export.Opciones) string {
	if op.Plantilla == nil || op.Plantilla.Logotipo == "" || !export.RutaRelativaValida(op.Plantilla.Logotipo) || s.Documento.RaizProyecto == "" {
		return ""
	}
	return filepath.Join(s.Documento.RaizProyecto, filepath.FromSlash(op.Plantilla.Logotipo))
}

// Dependencias: el logotipo de la plantilla es el único recurso que se lee;
// los estilos son los parámetros efectivos con los que se pinta.
func (Motor011) Dependencias(_ context.Context, s Solicitud) (Dependencias, error) {
	op, err := ajustes(s)
	if err != nil {
		return Dependencias{}, err
	}
	est, err := json.Marshal(estilosEfectivos{Tema: *op.Tema, Plantilla: op.Plantilla, Pagina: op.Pagina, Imagen: op.Imagen, Calidad: op.Calidad, Fondo: op.Fondo, Fuente: op.IncluirFuente, Identidad: s.Identidad})
	if err != nil {
		return Dependencias{}, err
	}
	var rec []string
	if r := rutaLogotipo(s, op); r != "" {
		rec = append(rec, r)
	}
	rec = append(rec, rutasVisuales(s)...)
	return Dependencias{Recursos: rec, Estilos: est}, nil
}

// Generar escribe un documento o, con Solicitud.Documentos, un consolidado.
func (m Motor011) Generar(ctx context.Context, s Solicitud, w io.Writer) (exporting.Informe, error) {
	op, err := ajustes(s)
	if err != nil {
		return exporting.Informe{}, err
	}
	if r := rutaLogotipo(s, op); r != "" && s.Leer != nil {
		b, errL := s.Leer(r, identidad.MaxLogotipo+1)
		if errL != nil {
			return exporting.Informe{}, validation.Nuevo(identidad.CodigoLogotipoNoValido, map[string]string{"motivo": "no-encontrado"})
		}
		if errL = identidad.ValidarLogotipo(op.Plantilla.Logotipo, b); errL != nil {
			return exporting.Informe{}, errL
		}
		op.Logotipo = b
	}
	op.Auxiliar = s.Auxiliar
	prov := &proveedor011{m: m.Motores, leer: s.Leer, docs: map[string]Documento{}, cache: map[string]export.Contenido{}}
	var docs []export.Documento
	cons := map[string]export.Consolidado{}
	var id string
	entrada := exporting.Entrada{Formato: formatoInterno(s.Formato), Destino: s.Destino}
	if s.Documentos != nil {
		if len(s.Documentos) == 0 {
			return exporting.Informe{}, validation.Nuevo(CodigoConsolidadoSinDocumentos, nil)
		}
		for _, d := range s.Documentos {
			docs = append(docs, prov.registrar(d))
		}
		autor := ""
		if op.Plantilla != nil {
			autor = op.Plantilla.Autor
		}
		// Sin fecha: la salida es reproducible (CA-047).
		titulo, descripcion := s.Documento.Nombre, ""
		if s.Identidad != nil {
			titulo, descripcion = cmp.Or(s.Identidad.Titulo, titulo), s.Identidad.Descripcion
		}
		cons[idConsolidado] = export.Consolidado{Titulo: titulo, Descripcion: descripcion, Autor: autor, Documentos: docs}
		id = idConsolidado
	} else {
		docs = []export.Documento{prov.registrar(s.Documento)}
		id = docs[0].ID
	}
	entrada.Documento = id
	return export.NuevoGenerador(prov, docs, cons, op).Generar(ctx, entrada, w)
}

// proveedor011 obtiene el contenido de cada documento de los motores de
// lenguaje: la escena (DBML, secuencias y BPMN) o el SVG (Mermaid).
type proveedor011 struct {
	m    Motores
	leer func(ruta string, max int64) ([]byte, error)
	mu   sync.Mutex
	docs map[string]Documento
	// cache por ID: un documento se calcula una sola vez por solicitud.
	cache map[string]export.Contenido
}

func (p *proveedor011) registrar(d Documento) export.Documento {
	id := d.Relativa
	p.docs[id] = d
	return export.Documento{ID: id, Ruta: d.Relativa, Nombre: d.Nombre, Tipo: d.Tipo}
}

func primerCodigo(ds []diagrams.Diagnostico) string {
	for _, d := range ds {
		if d.Codigo != "" {
			return d.Codigo
		}
	}
	return CodigoEscenaNoDisponible
}

func (p *proveedor011) Contenido(ctx context.Context, d export.Documento) (export.Contenido, error) {
	p.mu.Lock()
	c, ok := p.cache[d.ID]
	doc := p.docs[d.ID]
	p.mu.Unlock()
	if ok {
		return c, nil
	}
	c = export.Contenido{Fuente: textoFuente(doc)}
	if p.m == nil {
		c.Codigo = CodigoMotorNoConectado
		return c, nil
	}
	if doc.Tipo == "mermaid" && !mermaid.ExportaDesdeEscena(c.Fuente) {
		mm, ok := p.m.(MermaidSVG)
		if !ok {
			c.Codigo = CodigoMotorNoConectado
			return c, nil
		}
		svgTexto, ds, err := mm.MermaidSVG(ctx, c.Fuente)
		switch {
		case err != nil && ctx.Err() != nil:
			return c, err
		case err != nil:
			c.Codigo = codigoDe(err)
		case svgTexto == "":
			c.Codigo = primerCodigo(ds)
		default:
			c.SVG = svgTexto
		}
	} else {
		l, ok := lenguajeDe(doc.Tipo)
		if !ok {
			c.Codigo = diagrams.CodigoLenguajeNoAdmitido
		} else if r, err := p.m.Escena(ctx, l, diagrams.SintaxisDeTipo(doc.Tipo), c.Fuente); err != nil {
			if ctx.Err() != nil {
				return c, err
			}
			c.Codigo = codigoDe(err)
		} else if r.Escena == nil || r.Escena.Estado != diagrams.Vigente {
			c.Codigo = primerCodigo(r.Diagnosticos)
		} else {
			c.Escena = r.Escena
			c.Visual, c.Aviso = visualDe(p.leer, doc)
		}
	}
	p.mu.Lock()
	p.cache[d.ID] = c
	p.mu.Unlock()
	return c, nil
}

func codigoDe(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return export.CodigoGraficoFallido
}

// huellaConsolidado es la «fuente» sintética de un consolidado: sirve solo
// para la huella incremental (cambia si cambia cualquier miembro).
func huellaConsolidado(ds []Documento) []byte {
	claves := make([]string, 0, len(ds))
	for _, d := range ds {
		claves = append(claves, d.Relativa+"\x00"+sha(d.Fuente))
	}
	sort.Strings(claves)
	return []byte(strings.Join(claves, "\n"))
}

// nombreConsolidado es el nombre base (sin extensión) de un consolidado.
func nombreConsolidado(titulo string) string {
	t := strings.TrimSpace(path.Base(strings.ReplaceAll(titulo, "\\", "/")))
	if t == "" || t == "." || t == "/" {
		return "consolidado"
	}
	return t
}
