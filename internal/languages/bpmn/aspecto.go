package bpmn

// 008 RF-113b a RF-113e · Lo que la pantalla y la exportación necesitan para
// dibujar los símbolos del estándar: marcadores, iconos de tarea, rótulos
// fuera del símbolo, puntas y trazos. Es el único sitio donde se decide.

import (
	"math"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
)

// marcadores de las definiciones de evento.
var marcadores = map[string]string{
	"MessageEventDefinition": "mensaje", "TimerEventDefinition": "temporizador", "ErrorEventDefinition": "error",
	"SignalEventDefinition": "senal", "EscalationEventDefinition": "escalada", "ConditionalEventDefinition": "condicion",
	"LinkEventDefinition": "enlace", "CompensateEventDefinition": "compensacion", "TerminateEventDefinition": "terminar",
	"CancelEventDefinition": "cancelacion",
}

// iconosTarea, por tipo: el catálogo de iconos de la interfaz.
var iconosTarea = map[Tipo]string{
	TipoTareaUsuario: "user-round", TipoTareaServicio: "settings", TipoTareaEnvio: "mail-lleno", TipoTareaRecepcion: "mail",
	TipoTareaManual: "hand", TipoTareaScript: "scroll-text", TipoTareaRegla: "table",
}

// detalles completa el modelo con lo que la pasada de tokens sabe y el paquete
// JS no entrega.
func (c *conversion) detalles() {
	c.m.Rotulos, c.m.Verticales = map[string]diagrams.Rect{}, map[string]bool{}
	for i, n := range c.doc.Nodos {
		if n.Espacio != nsBPMNDI || (n.Local != "BPMNShape" && n.Local != "BPMNEdge") {
			continue
		}
		de := n.Atributo("", "bpmnElement")
		if n.Atributo("", "isHorizontal") == "false" {
			c.m.Verticales[de] = true
		}
		for j := i + 1; j < len(c.doc.Nodos) && c.doc.Nodos[j].Profundidad > n.Profundidad; j++ {
			l := c.doc.Nodos[j]
			if l.Espacio != nsDC || l.Local != "Bounds" || c.doc.Nodos[l.Padre].Local != "BPMNLabel" {
				continue
			}
			if r, ok := limitesDe(l.Atributo("", "x"), l.Atributo("", "y"), l.Atributo("", "width"), l.Atributo("", "height")); ok {
				c.m.Rotulos[de] = r
			}
		}
	}
	for p := range c.m.Procesos {
		pr := &c.m.Procesos[p]
		for i := range pr.Elementos {
			e := &pr.Elementos[i]
			k, ok := c.doc.PorID(e.ID)
			if !ok {
				continue
			}
			e.Invisible = c.doc.Nodos[k].Local == "dataObject"
			e.Lanza = c.doc.Nodos[k].Local == "endEvent" || c.doc.Nodos[k].Local == "intermediateThrowEvent"
			if e.Tipo == TipoAnotacion {
				e.Texto = c.textoHijo(k, "text")
			}
		}
		for i := range pr.Flujos {
			f := &pr.Flujos[i]
			if k, ok := c.doc.PorID(f.Origen); ok {
				f.Defecto = f.ID != "" && c.doc.Nodos[k].Atributo("", "default") == f.ID
			}
			if k, ok := c.doc.PorID(f.ID); ok && f.Tipo == FlujoAsociacion {
				f.Dirigido = c.doc.Nodos[k].Local != "association" || c.doc.Nodos[k].Atributo("", "associationDirection") == "One"
			}
		}
	}
}

// textoHijo es el texto de un hijo directo sin elementos dentro.
func (c *conversion) textoHijo(i int, local string) string {
	for j := i + 1; j < len(c.doc.Nodos) && c.doc.Nodos[j].Profundidad > c.doc.Nodos[i].Profundidad; j++ {
		n := c.doc.Nodos[j]
		if n.Padre != i || n.Local != local {
			continue
		}
		s := c.doc.Fuente[n.Desde:]
		a := strings.IndexByte(s, '>')
		if a < 0 || a == 0 || s[a-1] == '/' {
			return ""
		}
		s = s[a+1:]
		if b := strings.Index(s, "</"); b >= 0 {
			return strings.Join(strings.Fields(entidades.Replace(s[:b])), " ")
		}
	}
	return ""
}

var entidades = strings.NewReplacer("<![CDATA[", "", "]]>", "", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&amp;", "&")

func limitesDe(x, y, ancho, alto string) (diagrams.Rect, bool) {
	var v [4]float64
	for i, s := range []string{x, y, ancho, alto} {
		n, ok := numeroFinito(s)
		if !ok {
			return diagrams.Rect{}, false
		}
		v[i] = n
	}
	return diagrams.Rect{X: v[0], Y: v[1], Ancho: v[2], Alto: v[3]}, v[2] >= 0 && v[3] >= 0
}

// puntas pone en la relación las puntas y el trazo del estándar.
func (c *compositor) puntas(r *diagrams.Relacion, f Flujo) {
	switch f.Tipo {
	case FlujoMensaje:
		r.Trazo, r.PuntaOrigen, r.PuntaDestino = "discontinuo", "circulo", "triangulo"
	case FlujoAsociacion:
		r.Trazo = "punteado"
		if f.Dirigido {
			r.PuntaDestino = "flecha-abierta"
		}
	default:
		r.PuntaDestino = "flecha"
		familia := ""
		for _, p := range c.m.Procesos {
			if e, ok := p.Elemento(f.Origen); ok {
				familia = Familia(e.Tipo)
			}
		}
		switch {
		case f.Defecto:
			r.PuntaOrigen = "defecto"
		// Una compuerta no lleva el rombo condicional.
		case f.Condicion != nil && (familia == "tarea" || familia == "subproceso"):
			r.PuntaOrigen = "rombo-hueco"
		}
	}
	if x, ok := c.m.Rotulos[f.ID]; ok && f.Nombre != "" {
		r.Rotulo = new(x)
	}
}

// conRotuloFuera: el nombre va fuera del símbolo.
func conRotuloFuera(t string) bool {
	switch Familia(Tipo(t)) {
	case "evento", "compuerta":
		return true
	}
	return Tipo(t) == TipoObjetoDatos || Tipo(t) == TipoAlmacenDatos
}

// aspecto completa los elementos de la escena.
func (c *compositor) aspecto() {
	porNodo := map[diagrams.ID]ElementoBPMN{}
	for _, p := range c.m.Procesos {
		for _, e := range p.Elementos {
			porNodo[idNodo(e.ID)] = e
		}
	}
	conHijos := map[diagrams.ID]bool{}
	for _, e := range c.elementos {
		conHijos[e.Padre] = true
	}
	crudos := map[diagrams.ID]string{}
	for bpmnID, id := range c.nodo {
		crudos[id] = bpmnID
	}
	for _, p := range c.m.Procesos {
		for _, ca := range p.Carriles {
			crudos[idCarril(ca.ID)] = ca.ID
		}
	}
	lados := c.ladosOcupados()
	for i := range c.elementos {
		el := &c.elementos[i]
		el.Vertical = c.m.Verticales[crudos[el.ID]]
		e, ok := porNodo[el.ID]
		if !ok {
			continue
		}
		el.Icono = iconosTarea[e.Tipo]
		switch {
		case Familia(e.Tipo) == "evento":
			el.Marcador, el.Lanza = marcadores[e.Definicion], e.Lanza
		case e.Tipo == TipoSubproceso && !conHijos[el.ID]:
			el.Marcador = "plegado"
		case e.Tipo == TipoAnotacion && el.Etiqueta == "":
			el.Etiqueta = etiqueta(e.Texto)
		}
		if el.Etiqueta == "" || !conRotuloFuera(el.Tipo) {
			continue
		}
		if r, ok := c.m.Rotulos[e.ID]; ok {
			el.Rotulo = new(r)
			continue
		}
		el.Rotulo = new(rotuloLibre(c.rects[el.ID], el.Etiqueta, lados[el.ID]))
	}
}

const (
	anchoRotuloMax = 84.0
	altoLinea      = 14.0
	anchoLetra     = 7.0
	huecoRotulo    = 4.0
)

// Lados de un símbolo, como bits.
const (
	ladoAbajo = 1 << iota
	ladoArriba
	ladoDerecha
	ladoIzquierda
)

// ladosOcupados dice por qué lados llegan o salen flujos.
func (c *compositor) ladosOcupados() map[diagrams.ID]int {
	out := map[diagrams.ID]int{}
	lado := func(g diagrams.Rect, x, y float64) int {
		dx, dy := (x-g.X-g.Ancho/2)/max(g.Ancho, 1), (y-g.Y-g.Alto/2)/max(g.Alto, 1)
		switch {
		case math.Abs(dx) >= math.Abs(dy) && dx >= 0:
			return ladoDerecha
		case math.Abs(dx) >= math.Abs(dy):
			return ladoIzquierda
		case dy >= 0:
			return ladoAbajo
		}
		return ladoArriba
	}
	for _, r := range c.rels {
		a, b := c.rects[r.Origen], c.rects[r.Destino]
		if n := len(r.Puntos); n >= 2 {
			out[r.Origen] |= lado(a, r.Puntos[0].X, r.Puntos[0].Y)
			out[r.Destino] |= lado(b, r.Puntos[n-1].X, r.Puntos[n-1].Y)
			continue
		}
		// Sin puntos, los lados con los que se traza (005 `ladosDeRelacion`).
		h := max(b.X-(a.X+a.Ancho), a.X-(b.X+b.Ancho))
		v := max(b.Y-(a.Y+a.Alto), a.Y-(b.Y+b.Alto))
		o, d := ladoDerecha, ladoIzquierda
		switch {
		case h < 0 && v < 0:
		case h >= v && b.X >= a.X:
		case h >= v:
			o, d = ladoIzquierda, ladoDerecha
		case b.Y >= a.Y:
			o, d = ladoAbajo, ladoArriba
		default:
			o, d = ladoArriba, ladoAbajo
		}
		out[r.Origen] |= o
		out[r.Destino] |= d
	}
	return out
}

// rotuloLibre coloca el rótulo debajo del símbolo o, si por ahí pasa un flujo,
// en otro lado libre.
func rotuloLibre(g diagrams.Rect, texto string, ocupados int) diagrams.Rect {
	largo := float64(utf8.RuneCountInString(texto)) * anchoLetra
	ancho := min(max(largo+2*huecoRotulo, 24), anchoRotuloMax)
	alto := math.Ceil(largo/anchoRotuloMax) * altoLinea
	cx, cy := g.X+g.Ancho/2, g.Y+g.Alto/2
	switch {
	case ocupados&ladoAbajo == 0:
	case ocupados&ladoArriba == 0:
		return diagrams.Rect{X: cx - ancho/2, Y: g.Y - huecoRotulo - alto, Ancho: ancho, Alto: alto}
	case ocupados&ladoDerecha == 0:
		return diagrams.Rect{X: g.X + g.Ancho + huecoRotulo, Y: cy - alto/2, Ancho: ancho, Alto: alto}
	case ocupados&ladoIzquierda == 0:
		return diagrams.Rect{X: g.X - huecoRotulo - ancho, Y: cy - alto/2, Ancho: ancho, Alto: alto}
	}
	return diagrams.Rect{X: cx - ancho/2, Y: g.Y + g.Alto + huecoRotulo, Ancho: ancho, Alto: alto}
}
