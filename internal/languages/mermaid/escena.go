package mermaid

import (
	"math"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
)

// Forma JSON de la escena que extrae el paquete del SVG (R-006).
type escenaJS struct {
	Limites    []float64    `json:"limites"`
	Elementos  []elementoJS `json:"elementos"`
	Relaciones []relacionJS `json:"relaciones"`
	Estilos    []estiloJS   `json:"estilos"`
}

type elementoJS struct {
	ID       string    `json:"id"`
	AST      string    `json:"ast"`
	Clase    string    `json:"clase"`
	Padre    string    `json:"padre"`
	Etiqueta string    `json:"etiqueta"`
	Caja     []float64 `json:"caja"`
	Rango    []int     `json:"rango"`
	Clases   []string  `json:"clases"`
	Forma    string    `json:"forma"`
	Partes   []parteJS `json:"partes"`
}

type relacionJS struct {
	ID      string      `json:"id"`
	AST     string      `json:"ast"`
	Clase   string      `json:"clase"`
	Origen  string      `json:"origen"`
	Destino string      `json:"destino"`
	Puntos  [][]float64 `json:"puntos"`
	Rango   []int       `json:"rango"`

	Etiqueta        string   `json:"etiqueta"`
	Terminales      []string `json:"terminales"`
	Trazo           string   `json:"trazo"`
	Grueso          bool     `json:"grueso"`
	PuntaOrigen     string   `json:"puntaOrigen"`
	PuntaDestino    string   `json:"puntaDestino"`
	CardinalOrigen  string   `json:"cardinalOrigen"`
	CardinalDestino string   `json:"cardinalDestino"`
	Color           string   `json:"color"`
}

// tipoAST devuelve el tipo del identificador del AST (`n` de `n:A`,
// `service` de `service:api`) si tiene forma de tipo de identificador de
// escena; si no, el tipo por omisión.
func tipoAST(ast, omision string) string {
	t, _, ok := strings.Cut(ast, ":")
	if !ok || t == "" || len(t) > 32 {
		return omision
	}
	for i := range len(t) {
		c := t[i]
		if c >= 'a' && c <= 'z' || i > 0 && (c >= '0' && c <= '9' || c == '-') {
			continue
		}
		return omision
	}
	return t
}

// escaparID sustituye por %XX los bytes que no caben en el resto de un
// identificador de escena (espacios y controles) y el propio `%`, de modo
// que dos identificadores de mermaid distintos nunca colisionan.
func escaparID(s string) string {
	var b strings.Builder
	for i := range len(s) {
		c := s[i]
		if c <= ' ' || c == '%' || c == 0x7f {
			const hex = "0123456789ABCDEF"
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func finito(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// etiqueta acota el texto a diagrams.MaxParametro bytes sin partir un
// carácter y descarta UTF-8 no válido.
func etiqueta(s string) string {
	s = strings.ToValidUTF8(strings.TrimSpace(s), "")
	if len(s) <= diagrams.MaxParametro {
		return s
	}
	n := diagrams.MaxParametro
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// construirEscena convierte la escena del paquete al contrato de 003. Los
// identificadores son `<tipo del AST>:<data-id escapado>`; un elemento o
// una relación con identificador repetido, geometría no finita o
// extremos inexistentes se descarta en lugar de invalidar la escena.
func construirEscena(e escenaJS, pos posiciones) diagrams.Escena {
	out := diagrams.Escena{}
	if len(e.Limites) == 4 && finito(e.Limites...) {
		out.Limites = diagrams.Rect{X: e.Limites[0], Y: e.Limites[1], Ancho: e.Limites[2], Alto: e.Limites[3]}
	}
	ids := map[string]diagrams.ID{}
	usados := map[diagrams.ID]bool{}
	for _, el := range e.Elementos {
		if len(el.Caja) != 4 || !finito(el.Caja...) || el.ID == "" {
			continue
		}
		id := diagrams.NuevoID(tipoAST(el.AST, "elemento"), escaparID(el.ID))
		if !id.Valido() || usados[id] || ids[el.ID] != "" {
			continue
		}
		ids[el.ID], usados[id] = id, true
		out.Elementos = append(out.Elementos, diagrams.Elemento{
			ID: id, Tipo: tipoAST(el.AST, "elemento"), Etiqueta: etiqueta(el.Etiqueta), Rango: pos.rango(el.Rango),
			Geometria: diagrams.Rect{X: el.Caja[0], Y: el.Caja[1], Ancho: el.Caja[2], Alto: el.Caja[3]},
		})
		if len(out.Elementos) >= diagrams.MaxElementos {
			break
		}
	}
	// El padre solo se fija si es otro elemento de la escena.
	padres := make(map[diagrams.ID]string, len(e.Elementos))
	for _, el := range e.Elementos {
		if id := ids[el.ID]; id != "" {
			if _, ya := padres[id]; !ya {
				padres[id] = el.Padre
			}
		}
	}
	for i := range out.Elementos {
		if p := ids[padres[out.Elementos[i].ID]]; p != "" && p != out.Elementos[i].ID {
			out.Elementos[i].Padre = p
		}
	}
	for _, r := range e.Relaciones {
		o, d := ids[r.Origen], ids[r.Destino]
		id := diagrams.NuevoID(tipoAST(r.AST, "relacion"), escaparID(r.ID))
		if o == "" || d == "" || r.ID == "" || !id.Valido() || usados[id] {
			continue
		}
		usados[id] = true
		rel := diagrams.Relacion{ID: id, Tipo: tipoAST(r.AST, "relacion"), Origen: o, Destino: d, Rango: pos.rango(r.Rango)}
		for _, p := range r.Puntos {
			if len(p) == 2 && finito(p...) {
				rel.Puntos = append(rel.Puntos, diagrams.Punto{X: p[0], Y: p[1]})
			}
		}
		out.Relaciones = append(out.Relaciones, rel)
		if len(out.Elementos)+len(out.Relaciones) >= diagrams.MaxElementos {
			break
		}
	}
	return out
}
