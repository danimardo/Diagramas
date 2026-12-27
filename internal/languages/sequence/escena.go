package sequence

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// Geometría de Diagrams v0.0.4 (src/lib/sequence/layout.ts:3-18), para que
// la escena conserve la disposición de la versión anterior (PAR-003).
const (
	colW        = 170.0
	margenX     = 30.0
	cabeceraY   = 16.0
	cabeceraAlt = 36.0
	cabeceraAn  = 130.0
	huecoSup    = 34.0
	filaAlt     = 46.0
	extraPropio = 18.0
	margenInf   = 30.0
	notaLinea   = 16.0
	notaRelleno = 8.0
	actAn       = 10.0
	fragCab     = 40.0
	fragRama    = 30.0
	fragRelleno = 10.0
	caracterAn  = 7.0
	fragSangria = 8.0
	tituloAlt   = 30.0
	divisorAlt  = 34.0
	retardoAlt  = 30.0
	refAlt      = 40.0
	etiquetaAlt = 16.0
	propioAn    = 40.0
)

type disposicion struct {
	s           *Secuencia
	cx          map[string]float64
	y           float64
	elementos   []diagrams.Elemento
	relaciones  []diagrams.Relacion
	pilas       map[string][]float64
	nAct        map[string]int
	nMsg, nNota int
	nFrag, nDiv int
	nRet        int
	anchoPart   float64
}

func rango(p Pos) *diagrams.Rango {
	r := p.Rango
	return &r
}

func anchoTexto(s string) float64 {
	n := 0
	for l := range strings.SplitSeq(s, "\n") {
		n = max(n, utf8.RuneCountInString(l))
	}
	return float64(n) * caracterAn
}

// EscenaDe calcula la escena de una secuencia con la geometría de v0.0.4.
// Devuelve REN-TOPE-SUPERADO si supera el tope de elementos de 003. El
// llamante completa documento, revisión, estado y motor.
func EscenaDe(s *Secuencia) (diagrams.Escena, error) {
	if n := estimar(s); n > diagrams.MaxElementos {
		return diagrams.Escena{}, validation.Nuevo(diagrams.CodigoTopeSuperado, map[string]string{"campo": "elementos", "maximo": strconv.Itoa(diagrams.MaxElementos)})
	}
	d := &disposicion{s: s, cx: map[string]float64{}, pilas: map[string][]float64{}, nAct: map[string]int{}}
	arriba := cabeceraY
	if s.Titulo != "" {
		d.elementos = append(d.elementos, diagrams.Elemento{ID: "titulo:1", Tipo: "titulo", Etiqueta: s.Titulo,
			Geometria: diagrams.Rect{X: margenX, Y: 4, Ancho: max(anchoTexto(s.Titulo), 60), Alto: tituloAlt - 8}, Rango: posPtr(s.TituloPos)})
		arriba += tituloAlt
	}
	for i, p := range s.Participantes {
		cx := margenX + colW/2 + float64(i)*colW
		d.cx[p.Alias] = cx
		d.elementos = append(d.elementos, diagrams.Elemento{ID: p.ID(), Tipo: "participante-" + string(p.Tipo), Etiqueta: p.Texto(),
			Geometria: diagrams.Rect{X: cx - cabeceraAn/2, Y: arriba, Ancho: cabeceraAn, Alto: cabeceraAlt}, Rango: rango(p.Pos)})
	}
	d.anchoPart = margenX + max(1, float64(len(s.Participantes)))*colW
	superior := arriba + cabeceraAlt
	d.y = superior + huecoSup
	d.pasos(s.Pasos, "", 0)
	// Activaciones abiertas: hasta el final.
	for _, p := range s.Participantes {
		for len(d.pilas[p.Alias]) > 0 {
			d.desactivar(p.Alias)
		}
	}
	alto := d.y + margenInf
	for _, p := range s.Participantes {
		cx := d.cx[p.Alias]
		d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("linea-de-vida", parteID(p.Alias)), Tipo: "linea-de-vida", Padre: p.ID(),
			Geometria: diagrams.Rect{X: cx, Y: superior, Ancho: 0, Alto: alto - margenInf/2 - superior}})
	}
	for i, c := range s.Cajas {
		d.caja(i+1, c, alto)
	}
	e := d.cerrar(alto)
	colorear(s, e.Elementos)
	return e, nil
}

func posPtr(p *Pos) *diagrams.Rango {
	if p == nil {
		return nil
	}
	return rango(*p)
}

// estimar cuenta por exceso los elementos y relaciones.
func estimar(s *Secuencia) int {
	n := 2*len(s.Participantes) + len(s.Cajas) + 1
	Recorrer(s.Pasos, func(x Paso) bool {
		n += 2
		if f, ok := x.(*Fragmento); ok {
			n += len(f.Ramas)
		}
		return true
	})
	return n
}

func (d *disposicion) x(alias string) float64 {
	if v, ok := d.cx[alias]; ok {
		return v
	}
	return margenX
}

func (d *disposicion) activar(alias string) { d.pilas[alias] = append(d.pilas[alias], d.y) }

func (d *disposicion) desactivar(alias string) {
	pila := d.pilas[alias]
	if len(pila) == 0 {
		return
	}
	y1 := pila[len(pila)-1]
	d.pilas[alias] = pila[:len(pila)-1]
	d.nAct[alias]++
	nivel := float64(len(d.pilas[alias]))
	d.elementos = append(d.elementos, diagrams.Elemento{
		ID:   diagrams.NuevoID("activacion", parteID(alias), strconv.Itoa(d.nAct[alias])),
		Tipo: "activacion", Padre: diagrams.NuevoID("linea-de-vida", parteID(alias)),
		Geometria: diagrams.Rect{X: d.x(alias) - actAn/2 + nivel*actAn/2, Y: y1, Ancho: actAn, Alto: max(d.y-y1, 1)},
	})
}

func (d *disposicion) pasos(pasos []Paso, padre diagrams.ID, nivel int) {
	for _, x := range pasos {
		switch v := x.(type) {
		case *Mensaje:
			d.mensaje(v)
		case *Orden:
			if v.Activar {
				d.activar(v.Participante)
			} else {
				d.desactivar(v.Participante)
			}
		case *Nota:
			d.nota(v, padre)
		case *Fragmento:
			d.fragmento(v, padre, nivel)
		case *Divisor:
			d.nDiv++
			d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("divisor", strconv.Itoa(d.nDiv)), Tipo: "divisor", Etiqueta: v.Texto, Padre: padre,
				Geometria: diagrams.Rect{X: margenX, Y: d.y, Ancho: d.anchoPart - margenX, Alto: divisorAlt - 10}, Rango: rango(v.Pos)})
			d.y += divisorAlt
		case *Retardo:
			d.nRet++
			d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("retardo", strconv.Itoa(d.nRet)), Tipo: "retardo", Etiqueta: v.Texto, Padre: padre,
				Geometria: diagrams.Rect{X: margenX, Y: d.y, Ancho: d.anchoPart - margenX, Alto: retardoAlt - 10}, Rango: rango(v.Pos)})
			d.y += retardoAlt
		}
	}
}

func (d *disposicion) mensaje(m *Mensaje) {
	d.nMsg++
	propio := m.Origen == m.Destino
	if m.Activa {
		d.activar(m.Destino)
	}
	x1, x2 := d.x(m.Origen), d.x(m.Destino)
	puntos := []diagrams.Punto{{X: x1, Y: d.y}, {X: x2, Y: d.y}}
	if propio {
		puntos = []diagrams.Punto{{X: x1, Y: d.y}, {X: x1 + propioAn, Y: d.y}, {X: x1 + propioAn, Y: d.y + extraPropio}, {X: x1, Y: d.y + extraPropio}}
	}
	n := strconv.Itoa(d.nMsg)
	trazo, punta, tipo := m.Trazo, m.Punta, m.Tipo
	if trazo == "" {
		trazo = TrazoContinuo
	}
	if punta == "" {
		punta = PuntaLlena
	}
	if tipo == "" {
		tipo = TipoDe(trazo, punta)
	}
	d.relaciones = append(d.relaciones, diagrams.Relacion{
		ID: diagrams.NuevoID("mensaje", n), Tipo: "mensaje-" + string(tipo),
		Origen: diagrams.NuevoID("linea-de-vida", parteID(m.Origen)), Destino: diagrams.NuevoID("linea-de-vida", parteID(m.Destino)),
		Puntos: puntos, Estilo: string(trazo) + "-" + string(punta), Rango: rango(m.Pos),
	})
	texto := m.Texto
	if d.s.Numeracion {
		texto = strings.TrimSpace(n + " " + texto)
	}
	ancho := max(anchoTexto(texto), caracterAn)
	izq := min(x1, x2)
	if propio {
		izq = x1 + 4
	}
	cx := izq + (max(x1, x2)-min(x1, x2))/2
	if !propio {
		izq = cx - ancho/2
	}
	d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("etiqueta-mensaje", n), Tipo: "etiqueta-mensaje", Etiqueta: texto,
		Geometria: diagrams.Rect{X: izq, Y: d.y - etiquetaAlt - 2, Ancho: ancho, Alto: etiquetaAlt}, Rango: rango(m.Pos)})
	if m.Desactiva {
		d.desactivar(m.Origen)
	}
	if propio {
		d.y += filaAlt + extraPropio
	} else {
		d.y += filaAlt
	}
}

func (d *disposicion) nota(n *Nota, padre diagrams.ID) {
	d.nNota++
	lineas := strings.Count(n.Texto, "\n") + 1
	anchoT := max(60, anchoTexto(n.Texto)) + notaRelleno*2
	alto := float64(lineas)*notaLinea + notaRelleno*2
	var x, ancho float64
	switch n.Posicion {
	case NotaSobre:
		ids := n.Participantes
		if len(ids) == 0 {
			for _, p := range d.s.Participantes {
				ids = append(ids, p.Alias)
			}
		}
		if len(ids) == 0 {
			x, ancho = margenX, anchoT
			break
		}
		lo, hi := d.x(ids[0]), d.x(ids[0])
		for _, id := range ids[1:] {
			lo, hi = min(lo, d.x(id)), max(hi, d.x(id))
		}
		ancho = max(anchoT, hi-lo+cabeceraAn)
		x = (lo+hi)/2 - ancho/2
	default:
		c := margenX
		if len(n.Participantes) > 0 {
			c = d.x(n.Participantes[0])
		}
		ancho = anchoT
		x = c + colW/2
		if n.Posicion == NotaIzquierda {
			x = c - colW/2 - ancho
		}
	}
	d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("nota", strconv.Itoa(d.nNota)), Tipo: "nota-" + string(n.Posicion),
		Etiqueta: n.Texto, Padre: padre, Geometria: diagrams.Rect{X: x, Y: d.y, Ancho: ancho, Alto: alto}, Rango: rango(n.Pos)})
	d.y += alto + 12
}

func (d *disposicion) fragmento(f *Fragmento, padre diagrams.ID, nivel int) {
	d.nFrag++
	k := strconv.Itoa(d.nFrag)
	id := diagrams.NuevoID("fragmento", k)
	sangria := float64(nivel) * fragSangria
	inicio := d.y
	i := len(d.elementos)
	d.elementos = append(d.elementos, diagrams.Elemento{ID: id, Tipo: "fragmento-" + string(f.Tipo), Etiqueta: f.Condicion, Padre: padre, Rango: rango(f.Pos)})
	if f.Tipo == FragmentoRef {
		lo, hi := margenX+colW/2, d.anchoPart-colW/2
		if len(f.Participantes) > 0 {
			lo, hi = d.x(f.Participantes[0]), d.x(f.Participantes[0])
			for _, p := range f.Participantes[1:] {
				lo, hi = min(lo, d.x(p)), max(hi, d.x(p))
			}
		}
		d.elementos[i].Geometria = diagrams.Rect{X: lo - cabeceraAn/2, Y: inicio, Ancho: hi - lo + cabeceraAn, Alto: refAlt}
		d.y += refAlt + fragRelleno
		return
	}
	d.y += fragCab
	d.pasos(f.Pasos, id, nivel+1)
	for j, r := range f.Ramas {
		d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("rama", k, strconv.Itoa(j+1)), Tipo: "rama", Etiqueta: r.Condicion, Padre: id,
			Geometria: diagrams.Rect{X: margenX + sangria, Y: d.y, Ancho: d.anchoPart - margenX - 2*sangria, Alto: 0}, Rango: rango(r.Pos)})
		d.y += fragRama
		d.pasos(r.Pasos, id, nivel+1)
	}
	d.elementos[i].Geometria = diagrams.Rect{X: margenX + sangria, Y: inicio, Ancho: d.anchoPart - margenX - 2*sangria, Alto: d.y - inicio + fragRelleno}
	d.y += fragRelleno * 2
}

func (d *disposicion) caja(k int, c *Caja, alto float64) {
	lo, hi := margenX+colW/2, margenX+colW/2
	for i, p := range c.Participantes {
		if i == 0 {
			lo, hi = d.x(p), d.x(p)
		}
		lo, hi = min(lo, d.x(p)), max(hi, d.x(p))
	}
	d.elementos = append(d.elementos, diagrams.Elemento{ID: diagrams.NuevoID("caja", strconv.Itoa(k)), Tipo: "caja", Etiqueta: c.Etiqueta,
		Geometria: diagrams.Rect{X: lo - colW/2 + 5, Y: 2, Ancho: hi - lo + colW - 10, Alto: alto - 4}, Rango: rango(c.Pos)})
}

// cerrar desplaza la escena si una nota quedó a la izquierda del margen y
// calcula los límites (layout.ts:210-236).
func (d *disposicion) cerrar(alto float64) diagrams.Escena {
	minX := margenX
	maxX := d.anchoPart + margenX
	for _, e := range d.elementos {
		minX = min(minX, e.Geometria.X)
		maxX = max(maxX, e.Geometria.X+e.Geometria.Ancho+margenX)
	}
	if desp := margenX - minX; desp > 0 {
		for i := range d.elementos {
			d.elementos[i].Geometria.X += desp
		}
		for i := range d.relaciones {
			for j := range d.relaciones[i].Puntos {
				d.relaciones[i].Puntos[j].X += desp
			}
		}
		maxX += desp
	}
	return diagrams.Escena{Elementos: d.elementos, Relaciones: d.relaciones, Limites: diagrams.Rect{Ancho: maxX, Alto: alto}}
}
