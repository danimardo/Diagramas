package bpmn

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/xmlsafe"
)

// GeometriaForma es la geometría nueva de un elemento BPMN.
type GeometriaForma struct {
	Elemento  string
	Geometria diagrams.Rect
}

// EditarGeometria escribe en BPMN DI la posición y el tamaño de varios
// elementos a la vez (010 T023): los Bounds de su forma, la etiqueta de la
// forma, que la sigue, y los extremos de las aristas que la tocan. Cada cambio
// sustituye solo la parte de la etiqueta XML cuyos valores cambian de la
// apertura; el resto de la fuente no se toca. Devuelve además los elementos
// sin forma (sin DI o con sintaxis textual), que van al complemento.
func EditarGeometria(fuente string, m *Modelo, geos []GeometriaForma) (Resultado, []string, error) {
	if m == nil || m.Formato != FormatoDe(fuente) || len(geos) == 0 {
		return Resultado{}, nil, noValida("modelo")
	}
	for _, g := range geos {
		r := g.Geometria
		if s := r.X + r.Y + r.Ancho + r.Alto; math.IsNaN(s) || math.IsInf(s, 0) || r.Ancho < 0 || r.Alto < 0 {
			return Resultado{}, nil, noValida("geometria")
		}
	}
	if m.Formato == FormatoTexto {
		var sin []string
		for _, g := range geos {
			sin = append(sin, g.Elemento)
		}
		return Resultado{SoloComplemento: true}, sin, nil
	}
	doc, err := xmlsafe.Revisar(fuente, xmlsafe.TopesPorOmision)
	if err != nil {
		return Resultado{}, nil, noValida("fuente")
	}
	e := &editorXML{doc: doc, m: m}

	// La última forma de un elemento es la que usa la escena.
	formas := map[string]int{}
	for i, n := range doc.Nodos {
		if n.Espacio == nsBPMNDI && n.Local == "BPMNShape" {
			formas[n.Atributo("", "bpmnElement")] = i
		}
	}

	type paso struct{ antes, despues diagrams.Rect }
	movidos := map[string]paso{}
	var sin []string
	var cs []languages.Cambio
	for _, g := range geos {
		if !e.existe(g.Elemento) {
			return Resultado{}, nil, noValida("elemento")
		}
		i, ok := formas[g.Elemento]
		if !ok {
			sin = append(sin, g.Elemento)
			continue
		}
		b := e.hijo(i, nsDC, "Bounds")
		antes, ok := m.Formas[g.Elemento]
		if b < 0 || !ok {
			return Resultado{}, nil, noValida("di")
		}
		nuevo := redondeado(g.Geometria)
		c, cambia, ok := e.sustituir(b, map[string]float64{"x": nuevo.X, "y": nuevo.Y, "width": nuevo.Ancho, "height": nuevo.Alto})
		if !ok {
			return Resultado{}, nil, noValida("di")
		}
		if !cambia {
			continue
		}
		cs = append(cs, c)
		movidos[g.Elemento] = paso{antes, nuevo}
		// La etiqueta de la forma la acompaña.
		if l := e.hijo(i, nsBPMNDI, "BPMNLabel"); l >= 0 {
			if lb := e.hijo(l, nsDC, "Bounds"); lb >= 0 {
				x, ok1 := e.numeroDe(lb, "x")
				y, ok2 := e.numeroDe(lb, "y")
				if ok1 && ok2 {
					if c, cambia, ok := e.sustituir(lb, map[string]float64{"x": redondear(x + nuevo.X - antes.X), "y": redondear(y + nuevo.Y - antes.Y)}); ok && cambia {
						cs = append(cs, c)
					}
				}
			}
		}
	}

	extremos := map[string][2]string{}
	for _, p := range m.Procesos {
		for _, f := range p.Flujos {
			extremos[f.ID] = [2]string{f.Origen, f.Destino}
		}
	}
	for _, co := range m.Colaboraciones {
		for _, f := range co.Flujos {
			extremos[f.ID] = [2]string{f.Origen, f.Destino}
		}
	}
	for i, n := range doc.Nodos {
		if n.Espacio != nsBPMNDI || n.Local != "BPMNEdge" {
			continue
		}
		f, ok := extremos[n.Atributo("", "bpmnElement")]
		if !ok {
			continue
		}
		var puntos []int
		for j := i + 1; j < len(doc.Nodos) && doc.Nodos[j].Profundidad > n.Profundidad; j++ {
			if doc.Nodos[j].Padre == i && doc.Nodos[j].Local == "waypoint" {
				puntos = append(puntos, j)
			}
		}
		if len(puntos) < 2 {
			continue
		}
		for k, j := range []int{puntos[0], puntos[len(puntos)-1]} {
			p, ok := movidos[f[k]]
			if !ok {
				continue
			}
			x, ok1 := e.numeroDe(j, "x")
			y, ok2 := e.numeroDe(j, "y")
			if !ok1 || !ok2 {
				continue
			}
			// El punto conserva su posición relativa dentro de la forma.
			escala := func(v, desde, antes, hasta, ahora float64) float64 {
				if antes == 0 {
					return redondear(v - desde + hasta)
				}
				return redondear(hasta + (v-desde)*ahora/antes)
			}
			c, cambia, ok := e.sustituir(j, map[string]float64{
				"x": escala(x, p.antes.X, p.antes.Ancho, p.despues.X, p.despues.Ancho),
				"y": escala(y, p.antes.Y, p.antes.Alto, p.despues.Y, p.despues.Alto),
			})
			if ok && cambia {
				cs = append(cs, c)
			}
		}
	}
	if len(cs) == 0 {
		return Resultado{SoloComplemento: true}, sin, nil
	}
	slices.SortFunc(cs, func(a, b languages.Cambio) int { return a.Desde - b.Desde })
	return Resultado{Cambios: cs, RequiereConfirmacion: true}, sin, nil
}

func redondear(v float64) float64 { return math.Round(v*100) / 100 }

func redondeado(r diagrams.Rect) diagrams.Rect {
	return diagrams.Rect{X: redondear(r.X), Y: redondear(r.Y), Ancho: redondear(r.Ancho), Alto: redondear(r.Alto)}
}

// hijo devuelve el primer hijo directo con ese nombre, o -1.
func (e *editorXML) hijo(i int, espacio, local string) int {
	n := e.doc.Nodos[i]
	for j := i + 1; j < len(e.doc.Nodos) && e.doc.Nodos[j].Profundidad > n.Profundidad; j++ {
		if h := e.doc.Nodos[j]; h.Padre == i && h.Espacio == espacio && h.Local == local {
			return j
		}
	}
	return -1
}

func (e *editorXML) numeroDe(i int, nombre string) (float64, bool) {
	for _, a := range atributosFuente(e.doc, i) {
		if a.Nombre == nombre {
			v, err := strconv.ParseFloat(e.doc.Fuente[a.ValorDesde:a.ValorHasta], 64)
			return v, err == nil
		}
	}
	return 0, false
}

// sustituir cambia valores numéricos de una etiqueta de apertura en un solo
// cambio, que empieza en la etiqueta para que las diferencias se lean. Indica
// si algo cambia; ok es false si falta un atributo.
func (e *editorXML) sustituir(i int, valores map[string]float64) (languages.Cambio, bool, bool) {
	s := e.doc.Fuente
	desde := e.doc.Nodos[i].Desde
	var texto strings.Builder
	hasta, hechos := desde, 0
	cambia := false
	for _, a := range atributosFuente(e.doc, i) {
		v, ok := valores[a.Nombre]
		if !ok {
			continue
		}
		hechos++
		previo := s[a.ValorDesde:a.ValorHasta]
		nuevo := previo
		if x, err := strconv.ParseFloat(previo, 64); err != nil || x != v {
			nuevo, cambia = numero(v), true
		}
		texto.WriteString(s[hasta:a.ValorDesde])
		texto.WriteString(nuevo)
		texto.WriteByte(s[a.ValorHasta])
		hasta = a.ValorHasta + 1
	}
	if hechos != len(valores) {
		return languages.Cambio{}, false, false
	}
	return e.cambio(desde, hasta, texto.String()), cambia, true
}
