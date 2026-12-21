package drawio

import (
	"bytes"
	"encoding/xml"
	"strconv"

	"diagramas/internal/diagrams"
)

// OpcionesExportar de la exportación a Draw.io.
type OpcionesExportar struct {
	// Nombre de la página; texto de la persona, se escapa.
	Nombre string
}

// colores del tema claro por token de estilo; los tokens desconocidos usan
// el gráfico por omisión. Draw.io no conoce los tokens: se escriben colores.
var colores = map[string][3]string{
	"tabla":             {"#e2e8f0", "#64748b", "#1f2937"},
	"grupo":             {"#f1f5f9", "#94a3b8", "#1f2937"},
	"nota":              {"#fef3c7", "#d97706", "#1f2937"},
	"enumeracion":       {"#ede9fe", "#7c3aed", "#1f2937"},
	"valor-enumeracion": {"#f8fafc", "#7c3aed", "#1f2937"},
}

var porOmision = [3]string{"#f8fafc", "#64748b", "#1f2937"}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func f(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// Exportar escribe la escena como .drawio sin comprimir y devuelve las
// pérdidas que declara: la semántica del lenguaje (Draw.io solo guarda
// formas, texto y conexiones) y los tokens de estilo, que pasan a colores del
// tema claro. La salida es determinista.
func Exportar(e diagrams.Escena, op OpcionesExportar) ([]byte, []string, error) {
	if err := e.Validar(); err != nil {
		return nil, nil, err
	}
	geo := map[diagrams.ID]diagrams.Rect{}
	for _, el := range e.Elementos {
		geo[el.ID] = el.Geometria
	}
	// Los padres deben aparecer antes que sus hijos.
	orden := make([]diagrams.Elemento, 0, len(e.Elementos))
	puesto := map[diagrams.ID]bool{}
	var poner func(el diagrams.Elemento, prof int)
	pendientes := map[diagrams.ID]diagrams.Elemento{}
	for _, el := range e.Elementos {
		pendientes[el.ID] = el
	}
	poner = func(el diagrams.Elemento, prof int) {
		if puesto[el.ID] || prof > len(e.Elementos) {
			return
		}
		if el.Padre != "" && !puesto[el.Padre] {
			if pa, ok := pendientes[el.Padre]; ok {
				poner(pa, prof+1)
			}
		}
		puesto[el.ID] = true
		orden = append(orden, el)
	}
	for _, el := range e.Elementos {
		poner(el, 0)
	}
	var b bytes.Buffer
	b.WriteString(`<mxfile host="Diagramas" type="device">` + "\n")
	b.WriteString(`  <diagram id="pagina-1" name="` + esc(op.Nombre) + `">` + "\n")
	b.WriteString(`    <mxGraphModel grid="1" gridSize="10" page="0">` + "\n      <root>\n")
	b.WriteString(`        <mxCell id="0" />` + "\n" + `        <mxCell id="1" parent="0" />` + "\n")
	for _, el := range orden {
		c, ok := colores[el.Estilo]
		if !ok {
			c = porOmision
		}
		padre := "1"
		g := el.Geometria
		if el.Padre != "" {
			padre = string(el.Padre)
			pg := geo[el.Padre]
			g.X -= pg.X
			g.Y -= pg.Y
		}
		estilo := "rounded=0;whiteSpace=wrap;fillColor=" + c[0] + ";strokeColor=" + c[1] + ";fontColor=" + c[2] + ";"
		b.WriteString(`        <mxCell id="` + esc(string(el.ID)) + `" value="` + esc(el.Etiqueta) + `" style="` + estilo + `" vertex="1" parent="` + esc(padre) + `">` + "\n")
		b.WriteString(`          <mxGeometry x="` + f(g.X) + `" y="` + f(g.Y) + `" width="` + f(g.Ancho) + `" height="` + f(g.Alto) + `" as="geometry" />` + "\n")
		b.WriteString("        </mxCell>\n")
	}
	for _, r := range e.Relaciones {
		inicio, fin := "none", "block"
		switch r.Cardinalidad {
		case "N:1":
			inicio, fin = "ERmany", "ERone"
		case "1:1":
			inicio, fin = "ERone", "ERone"
		case "N:M":
			inicio, fin = "ERmany", "ERmany"
		}
		estilo := "edgeStyle=none;startArrow=" + inicio + ";endArrow=" + fin + ";strokeColor=#c25b3f;"
		b.WriteString(`        <mxCell id="` + esc(string(r.ID)) + `" style="` + estilo + `" edge="1" parent="1" source="` + esc(string(r.Origen)) + `" target="` + esc(string(r.Destino)) + `">` + "\n")
		b.WriteString(`          <mxGeometry relative="1" as="geometry">` + "\n")
		if n := len(r.Puntos); n > 0 {
			b.WriteString(`            <mxPoint x="` + f(r.Puntos[0].X) + `" y="` + f(r.Puntos[0].Y) + `" as="sourcePoint" />` + "\n")
			b.WriteString(`            <mxPoint x="` + f(r.Puntos[n-1].X) + `" y="` + f(r.Puntos[n-1].Y) + `" as="targetPoint" />` + "\n")
			if n > 2 {
				b.WriteString("            <Array as=\"points\">\n")
				for _, p := range r.Puntos[1 : n-1] {
					b.WriteString(`              <mxPoint x="` + f(p.X) + `" y="` + f(p.Y) + `" />` + "\n")
				}
				b.WriteString("            </Array>\n")
			}
		}
		b.WriteString("          </mxGeometry>\n        </mxCell>\n")
	}
	b.WriteString("      </root>\n    </mxGraphModel>\n  </diagram>\n</mxfile>\n")
	return b.Bytes(), []string{PerdidaSemantica, PerdidaEstilo}, nil
}
