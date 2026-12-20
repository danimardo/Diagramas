// Package mermaid es el adaptador del lenguaje Mermaid (009): detección de
// la familia e inventario (D-009-1), configuración segura y conversión de
// los avisos de mermaid 13.0.0 en diagnósticos MMD-, escena por familia,
// delegación de sequenceDiagram en 007 y matriz de edición (D-009-2).
// mermaid se ejecuta en el anfitrión JS de 003 (internal/engines/js); este
// paquete no depende de Wails.
package mermaid

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
)

// Códigos de diagnóstico de 009 (contracts/adaptador.md).
const (
	CodigoFamiliaNoAdmitida  = "MMD-FAMILIA-NO-ADMITIDA"
	CodigoFamiliaDesconocida = "MMD-FAMILIA-DESCONOCIDA"
)

// MotivoRenderizadorExterno: zenuml depende de un renderizador externo que
// mermaid no admite en su implementación de referencia (R-001).
const MotivoRenderizadorExterno = "renderizador-externo"

// Estado de una familia en el inventario de D-009-1.
type Estado string

// Estados del inventario.
const (
	Admitida Estado = "admitida"
	Delegada Estado = "delegada"
	Excluida Estado = "excluida"
)

// Familia de diagrama de mermaid (data-model.md). ID es el identificador
// del complemento de mermaid (flowchart, class, …); PalabrasClave son las
// cabeceras que la detectan. Las capacidades de edición están en la matriz
// (matriz.go, D-009-2).
type Familia struct {
	ID            string
	PalabrasClave []string
	Estado        Estado
	Motivo        string
	// SoloVisualizacion: mermaid no liga los elementos del dibujo con la
	// fuente, así que la escena no tiene elementos (R-006, T009).
	SoloVisualizacion bool
}

// detector reproduce un DETECTORS de @mermaid-js/mermaid-base 13.0.0, en su
// orden de detección: tipo v12, familia y expresión equivalente sin
// aserciones de anticipación (RE2), aplicada desde la cabecera. La prueba
// de coherencia con el paquete JS compara este orden con el real.
type detector struct {
	tipo    string
	familia string
	patron  *regexp.Regexp
}

// fin equivale a la aserción negativa `(?![\w-])` de mermaid.
const fin = `(?:[^\w-]|$)`

func d(tipo, familia, patron string) detector {
	return detector{tipo: tipo, familia: familia, patron: regexp.MustCompile(`^(?:` + patron + `)`)}
}

var detectores = []detector{
	d("flowchart-elk", "flowchart", `flowchart-elk`),
	d("mindmap", "mindmap", `mindmap`),
	d("architecture", "architecture", `architecture`),
	d("agentflow", "agentflow", `agentflow(?:-beta)?(?:\s|;|$)`),
	d("c4beta", "c4", `c4-beta`+fin),
	d("c4", "c4", `C4(?:Context|Container|Component|Dynamic|Deployment)\b`),
	d("kanban", "kanban", `kanban`),
	d("classDiagram", "class", `classDiagram`),
	d("er", "er", `erDiagram`),
	d("gantt", "gantt", `gantt`),
	d("info", "info", `info`),
	d("pie", "pie", `pie`),
	d("requirement", "requirement", `requirement(?:Diagram)?`),
	d("sequence", "sequence", `sequenceDiagram`),
	d("swimlane", "flowchart", `swimlane(?:-beta\b|`+fin+`)`),
	d("flowchart-v2", "flowchart", `graph|flowchart`),
	d("timeline", "timeline", `timeline`),
	d("gitGraph", "gitGraph", `gitGraph`),
	d("stateDiagram", "state", `stateDiagram`),
	d("journey", "journey", `journey`),
	d("quadrantChart", "quadrantChart", `quadrantChart`),
	d("sankey", "sankey", `sankey(?:-beta)?`),
	d("packet", "packet", `packet(?:-beta)?`),
	d("xychart", "xychart", `xychart(?:-beta)?`),
	d("block", "block", `block(?:-beta)?`),
	d("eventmodeling", "eventmodeling", `eventmodeling`),
	d("treeView", "treeView", `treeView(?:-beta|`+fin+`)`),
	d("radar", "radar", `radar(?:-beta|`+fin+`)`),
	d("ishikawa", "ishikawa", `(?i)ishikawa(?:-beta)?\b`),
	d("treemap", "treemap", `treemap`),
	// `railroad(?:-beta|(?![\w-]|%%\{))`, sin anticipación.
	d("railroad", "railroad", `(?i)railroad(?:-beta|$|[^\w%-]|%$|%[^%]|%%$|%%[^{])`),
	d("railroadEbnf", "railroad", `(?i)railroad-ebnf(?:-beta|`+fin+`)`),
	d("railroadAbnf", "railroad", `(?i)railroad-abnf(?:-beta|`+fin+`)`),
	d("railroadPeg", "railroad", `(?i)railroad-peg(?:-beta|`+fin+`)`),
	d("venn", "venn", `venn(?:-beta|`+fin+`)`),
	d("wardley", "wardley", `(?i)wardley(?:-beta|`+fin+`)`),
	d("cynefin", "cynefin", `cynefin(?:-beta)?(?:[\s:]|$)`),
	d("usecase", "usecase", `usecase(?:-beta)?(?:\s|$)`),
	d("json", "json", `json(?:-beta)?`+fin),
	d("yaml", "json", `yaml(?:-beta)?`+fin),
	d("zenuml", "zenuml", `zenuml`+fin),
}

// inventario de D-009-1, en el orden de R-001.
var inventario = []Familia{
	{ID: "flowchart", PalabrasClave: []string{"flowchart", "graph", "flowchart-elk", "swimlane"}, Estado: Admitida},
	{ID: "sequence", PalabrasClave: []string{"sequenceDiagram"}, Estado: Delegada},
	{ID: "class", PalabrasClave: []string{"classDiagram"}, Estado: Admitida},
	{ID: "state", PalabrasClave: []string{"stateDiagram", "stateDiagram-v2"}, Estado: Admitida},
	{ID: "er", PalabrasClave: []string{"erDiagram"}, Estado: Admitida},
	{ID: "gantt", PalabrasClave: []string{"gantt"}, Estado: Admitida},
	{ID: "journey", PalabrasClave: []string{"journey"}, Estado: Admitida},
	{ID: "gitGraph", PalabrasClave: []string{"gitGraph"}, Estado: Admitida},
	{ID: "pie", PalabrasClave: []string{"pie"}, Estado: Admitida},
	{ID: "mindmap", PalabrasClave: []string{"mindmap"}, Estado: Admitida},
	{ID: "timeline", PalabrasClave: []string{"timeline"}, Estado: Admitida},
	{ID: "sankey", PalabrasClave: []string{"sankey", "sankey-beta"}, Estado: Admitida},
	{ID: "quadrantChart", PalabrasClave: []string{"quadrantChart"}, Estado: Admitida},
	{ID: "xychart", PalabrasClave: []string{"xychart", "xychart-beta"}, Estado: Admitida, SoloVisualizacion: true},
	{ID: "radar", PalabrasClave: []string{"radar", "radar-beta"}, Estado: Admitida},
	{ID: "treemap", PalabrasClave: []string{"treemap"}, Estado: Admitida},
	{ID: "requirement", PalabrasClave: []string{"requirementDiagram", "requirement"}, Estado: Admitida},
	{ID: "c4", PalabrasClave: []string{"C4Context", "C4Container", "C4Component", "C4Dynamic", "C4Deployment", "c4-beta"}, Estado: Admitida},
	{ID: "block", PalabrasClave: []string{"block", "block-beta"}, Estado: Admitida},
	{ID: "packet", PalabrasClave: []string{"packet", "packet-beta"}, Estado: Admitida},
	{ID: "kanban", PalabrasClave: []string{"kanban"}, Estado: Admitida},
	{ID: "architecture", PalabrasClave: []string{"architecture"}, Estado: Admitida},
	{ID: "venn", PalabrasClave: []string{"venn", "venn-beta"}, Estado: Admitida},
	{ID: "ishikawa", PalabrasClave: []string{"ishikawa", "ishikawa-beta"}, Estado: Admitida, SoloVisualizacion: true},
	{ID: "wardley", PalabrasClave: []string{"wardley", "wardley-beta"}, Estado: Admitida},
	{ID: "cynefin", PalabrasClave: []string{"cynefin", "cynefin-beta"}, Estado: Admitida},
	{ID: "treeView", PalabrasClave: []string{"treeView", "treeView-beta"}, Estado: Admitida},
	{ID: "eventmodeling", PalabrasClave: []string{"eventmodeling"}, Estado: Admitida},
	{ID: "usecase", PalabrasClave: []string{"usecase", "usecase-beta"}, Estado: Admitida},
	{ID: "railroad", PalabrasClave: []string{"railroad", "railroad-ebnf", "railroad-abnf", "railroad-peg"}, Estado: Admitida},
	{ID: "agentflow", PalabrasClave: []string{"agentflow", "agentflow-beta"}, Estado: Admitida},
	{ID: "json", PalabrasClave: []string{"json", "json-beta", "yaml", "yaml-beta"}, Estado: Admitida},
	{ID: "info", PalabrasClave: []string{"info"}, Estado: Admitida, SoloVisualizacion: true},
	{ID: "zenuml", PalabrasClave: []string{"zenuml"}, Estado: Excluida, Motivo: MotivoRenderizadorExterno},
}

// Inventario devuelve una copia del inventario de familias de D-009-1.
func Inventario() []Familia {
	out := make([]Familia, len(inventario))
	for i, f := range inventario {
		out[i] = f
		out[i].PalabrasClave = append([]string(nil), f.PalabrasClave...)
	}
	return out
}

// FamiliaPorID devuelve la familia con ese identificador de mermaid.
func FamiliaPorID(id string) (Familia, bool) {
	for _, f := range inventario {
		if f.ID == id {
			f.PalabrasClave = append([]string(nil), f.PalabrasClave...)
			return f, true
		}
	}
	return Familia{}, false
}

// DocumentoMermaid es una fuente con su familia detectada (data-model.md).
// Tipo es el tipo v12 de mermaid (flowchart-v2, c4beta, …). Cabecera es el
// rango UTF-16 de la palabra clave; Frontmatter, el del bloque `---` si lo
// hay. La detección nunca modifica Fuente.
type DocumentoMermaid struct {
	Familia     Familia
	Tipo        string
	Fuente      string
	Cabecera    diagrams.Rango
	Frontmatter *diagrams.Rango
}

// Detectar identifica la familia por la palabra clave de cabecera, tras el
// frontmatter, las directivas `%%{…}%%`, los comentarios `%%` y las líneas
// en blanco, como la detección de mermaid 13. Devuelve además el
// diagnóstico de una familia excluida (MMD-FAMILIA-NO-ADMITIDA, con la
// familia y el motivo) o desconocida (MMD-FAMILIA-DESCONOCIDA, sin
// parámetros: el texto de la fuente no entra en el diagnóstico).
func Detectar(fuente string) (DocumentoMermaid, *diagrams.Diagnostico) {
	doc := DocumentoMermaid{Fuente: fuente}
	i := preambulo(fuente, 0)
	if strings.HasPrefix(fuente[i:], "---") {
		fm, ok := finFrontmatter(fuente, i)
		if !ok {
			return doc, desconocida(rangoBytes(fuente, i, i+3))
		}
		doc.Frontmatter = rangoBytes(fuente, i, fm)
		i = preambulo(fuente, fm)
	}
	if i >= len(fuente) {
		return doc, desconocida(nil)
	}
	fin := i + palabra(fuente[i:])
	if r := rangoBytes(fuente, i, fin); r != nil {
		doc.Cabecera = *r
	}
	cuerpo := fuente[i:]
	for _, det := range detectores {
		if !det.patron.MatchString(cuerpo) && !det.patron.MatchString(sinComentario(cuerpo)) {
			continue
		}
		f, _ := FamiliaPorID(det.familia)
		doc.Familia, doc.Tipo = f, det.tipo
		if f.Estado == Excluida {
			r := doc.Cabecera
			return doc, &diagrams.Diagnostico{
				Codigo: CodigoFamiliaNoAdmitida, Gravedad: diagrams.Error, Clase: diagrams.Semantica, Rango: &r,
				Parametros: map[string]string{"familia": f.ID, "motivo": f.Motivo},
			}
		}
		return doc, nil
	}
	r := doc.Cabecera
	return doc, desconocida(&r)
}

func desconocida(r *diagrams.Rango) *diagrams.Diagnostico {
	return &diagrams.Diagnostico{Codigo: CodigoFamiliaDesconocida, Gravedad: diagrams.Error, Clase: diagrams.Semantica, Rango: r}
}

// preambulo salta, desde i, espacios, líneas en blanco, comentarios `%%` y
// directivas `%%{…}%%` (que pueden ocupar varias líneas). Devuelve el
// primer byte de contenido.
func preambulo(s string, i int) int {
	for i < len(s) {
		switch {
		case s[i] == ' ' || s[i] == '\t' || s[i] == '\r' || s[i] == '\n':
			i++
		case strings.HasPrefix(s[i:], "%%{"):
			j := strings.Index(s[i+3:], "}%%")
			if j < 0 {
				return len(s)
			}
			i += 3 + j + 3
		case strings.HasPrefix(s[i:], "%%"):
			j := strings.IndexByte(s[i:], '\n')
			if j < 0 {
				return len(s)
			}
			i += j + 1
		default:
			return i
		}
	}
	return i
}

// finFrontmatter devuelve el byte tras la línea `---` que cierra el bloque
// abierto en i, o false si no se cierra.
func finFrontmatter(s string, i int) (int, bool) {
	nl := strings.IndexByte(s[i:], '\n')
	if nl < 0 || strings.TrimRight(s[i:i+nl], " \t\r") != "---" {
		return 0, false
	}
	j := i + nl + 1
	for j < len(s) {
		k := strings.IndexByte(s[j:], '\n')
		linea := s[j:]
		if k >= 0 {
			linea = s[j : j+k]
		}
		if strings.TrimRight(linea, " \t\r") == "---" {
			if k < 0 {
				return len(s), true
			}
			return j + k + 1, true
		}
		if k < 0 {
			break
		}
		j += k + 1
	}
	return 0, false
}

// palabra devuelve la longitud en bytes de la palabra clave al principio
// de s: letras, dígitos, `_` y `-`; si no hay ninguno, hasta el primer
// espacio.
func palabra(s string) int {
	n := 0
	for n < len(s) {
		c := s[n]
		if c == '_' || c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			n++
			continue
		}
		break
	}
	if n > 0 {
		return n
	}
	for n < len(s) {
		r, t := utf8.DecodeRuneInString(s[n:])
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			break
		}
		n += t
	}
	return n
}

// sinComentario quita el comentario `%%` de la primera línea.
func sinComentario(s string) string {
	linea, _, _ := strings.Cut(s, "\n")
	antes, _, ok := strings.Cut(linea, "%%")
	if !ok {
		return s
	}
	return strings.TrimRight(antes, " \t") + s[len(linea):]
}

// rangoBytes convierte [desde, hasta) en bytes a unidades UTF-16.
func rangoBytes(s string, desde, hasta int) *diagrams.Rango {
	d, err1 := text.UTF16DesdeBytes(s, desde)
	h, err2 := text.UTF16DesdeBytes(s, hasta)
	if err1 != nil || err2 != nil {
		return nil
	}
	return &diagrams.Rango{Desde: d, Hasta: h}
}
