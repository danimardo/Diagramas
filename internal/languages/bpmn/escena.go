package bpmn

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/diagrams"
)

// Medidas de la colocación, en unidades de la escena.
const (
	anchoTarea      = 100.0
	altoTarea       = 80.0
	ladoEvento      = 36.0
	ladoCompuerta   = 50.0
	anchoAnotacion  = 100.0
	altoAnotacion   = 40.0
	separacion      = 48.0
	separacionV     = 24.0
	cabecera        = 30.0
	relleno         = 20.0
	cabeceraSub     = 24.0
	altoMinBanda    = 120.0
	anchoCajaNegra  = 600.0
	altoCajaNegra   = 60.0
	maxEtiqueta     = 512
	nombreProcTexto = "principal"
)

// idEscena compone un identificador de la escena con prefijo de tipo. Los
// espacios y «%» se escapan como %XX; un resto demasiado largo se acorta con
// una huella para seguir siendo único y estable.
func idEscena(tipo, s string) diagrams.ID {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) || r == '%' || r == utf8.RuneError {
			var buf [4]byte
			n := utf8.EncodeRune(buf[:], r)
			for _, x := range buf[:n] {
				fmt.Fprintf(&b, "%%%02X", x)
			}
			continue
		}
		b.WriteRune(r)
	}
	resto := b.String()
	if resto == "" {
		resto = "%"
	}
	if limite := diagrams.MaxID - len(tipo) - 1; len(resto) > limite {
		h := sha256.Sum256([]byte(s))
		n := limite - 17
		for n > 0 && !utf8.RuneStart(resto[n]) {
			n--
		}
		resto = resto[:n] + "~" + hex.EncodeToString(h[:8])
	}
	return diagrams.NuevoID(tipo, resto)
}

func etiqueta(s string) string {
	if len(s) <= maxEtiqueta {
		return s
	}
	n := maxEtiqueta
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func tamano(t Tipo) (float64, float64) {
	switch Familia(t) {
	case "evento":
		return ladoEvento, ladoEvento
	case "compuerta":
		return ladoCompuerta, ladoCompuerta
	}
	if t == TipoAnotacion {
		return anchoAnotacion, altoAnotacion
	}
	return anchoTarea, altoTarea
}

// Escena convierte el modelo en la escena de 003. Los participantes, los
// procesos sin participante, los carriles y los subprocesos son contenedores
// (Padre). Con BPMN DI se usan sus coordenadas; sin DI, la colocación es
// determinista: columnas por la ruta más larga de los flujos de secuencia y
// una banda por carril en orden de declaración. La distribución con elkjs
// del Distribuidor de 005 (R-004) se aplicará cuando exista.
func Escena(m *Modelo) diagrams.Escena {
	c := &compositor{m: m, rects: map[diagrams.ID]diagrams.Rect{}, nodo: map[string]diagrams.ID{}}
	c.contenedores()
	if len(m.Formas) > 0 {
		c.colocarDI()
	} else {
		c.colocar()
	}
	c.relaciones()
	for i := range c.elementos {
		c.elementos[i].Geometria = c.rects[c.elementos[i].ID]
	}
	colorear(c.elementos)
	c.aspecto()
	return diagrams.Escena{Elementos: c.elementos, Relaciones: c.rels, Limites: c.limites()}
}

type compositor struct {
	m         *Modelo
	elementos []diagrams.Elemento
	rels      []diagrams.Relacion
	rects     map[diagrams.ID]diagrams.Rect
	// nodo traduce un identificador BPMN (elemento o participante) a la escena.
	nodo map[string]diagrams.ID
	// contenedor de cada proceso, en el orden de m.Procesos.
	procesos []diagrams.ID
	cajas    []diagrams.ID // participantes sin proceso
}

func (c *compositor) agregar(e diagrams.Elemento) {
	e.Estilo = e.Tipo
	c.elementos = append(c.elementos, e)
}

func idCarril(id string) diagrams.ID { return idEscena("carril", id) }
func idNodo(id string) diagrams.ID   { return idEscena("nodo", id) }

// contenedores crea participantes, procesos, carriles y nodos con su padre.
func (c *compositor) contenedores() {
	participanteDe := map[string]Participante{}
	for _, co := range c.m.Colaboraciones {
		for _, p := range co.Participantes {
			id := idEscena("participante", p.ID)
			c.nodo[p.ID] = id
			if p.Proceso != "" && c.m.proceso(p.Proceso) != nil {
				if _, ya := participanteDe[p.Proceso]; !ya {
					participanteDe[p.Proceso] = p
					continue
				}
			}
			c.cajas = append(c.cajas, id)
			c.agregar(diagrams.Elemento{ID: id, Tipo: "participante", Etiqueta: etiqueta(p.Nombre), Rango: new(p.Rango)})
		}
	}
	for _, p := range c.m.Procesos {
		var cont diagrams.ID
		if pa, ok := participanteDe[p.ID]; ok {
			cont = idEscena("participante", pa.ID)
			c.agregar(diagrams.Elemento{ID: cont, Tipo: "participante", Etiqueta: etiqueta(pa.Nombre), Rango: new(pa.Rango)})
		} else {
			nombre := p.ID
			if c.m.Formato == FormatoTexto {
				nombre = nombreProcTexto
			}
			cont = idEscena("proceso", nombre)
			e := diagrams.Elemento{ID: cont, Tipo: "proceso", Etiqueta: etiqueta(p.Nombre)}
			if c.m.Formato == FormatoXML {
				e.Rango = new(p.Rango)
			}
			c.agregar(e)
		}
		c.procesos = append(c.procesos, cont)
		for _, ca := range p.Carriles {
			padre := cont
			if ca.Padre != "" {
				padre = idCarril(ca.Padre)
			}
			c.agregar(diagrams.Elemento{ID: idCarril(ca.ID), Tipo: "carril", Etiqueta: etiqueta(ca.Nombre), Rango: new(ca.Rango), Padre: padre})
		}
		for _, e := range p.Elementos {
			padre := cont
			switch {
			case e.Padre != "":
				padre = idNodo(e.Padre)
			case e.Carril != "":
				padre = idCarril(e.Carril)
			}
			if e.Invisible {
				continue
			}
			id := idNodo(e.ID)
			c.nodo[e.ID] = id
			c.agregar(diagrams.Elemento{ID: id, Tipo: string(e.Tipo), Etiqueta: etiqueta(e.Nombre), Rango: new(e.Rango), Padre: padre})
		}
	}
}

// enBorde indica un evento de borde unido a una actividad: se coloca sobre
// ella, no en la rejilla.
func enBorde(e ElementoBPMN) bool { return e.Tipo == TipoEventoBorde && e.Adjunto != "" }

// caja es un tamaño.
type caja struct{ w, h float64 }

// colocar dispone cada proceso sin DI, uno debajo de otro.
func (c *compositor) colocar() {
	y := 0.0
	for i := range c.m.Procesos {
		h := c.colocarProceso(&c.m.Procesos[i], c.procesos[i], 0, y)
		y += h + separacion
	}
	for _, id := range c.cajas {
		c.rects[id] = diagrams.Rect{X: 0, Y: y, Ancho: anchoCajaNegra, Alto: altoCajaNegra}
		y += altoCajaNegra + separacion
	}
}

// rangosDe asigna columnas por la ruta más larga de los flujos de secuencia
// entre los ids dados (Kahn; un ciclo se rompe por el primero en orden).
func rangosDe(p *Proceso, ids []string) map[string]int {
	en := make(map[string]bool, len(ids))
	for _, id := range ids {
		en[id] = true
	}
	sal := map[string][]string{}
	grado := map[string]int{}
	for _, f := range p.Flujos {
		if f.Tipo == FlujoSecuencia && en[f.Origen] && en[f.Destino] && f.Origen != f.Destino {
			sal[f.Origen] = append(sal[f.Origen], f.Destino)
			grado[f.Destino]++
		}
	}
	rango := make(map[string]int, len(ids))
	hecho := make(map[string]bool, len(ids))
	var cola []string
	for _, id := range ids {
		if grado[id] == 0 {
			cola = append(cola, id)
		}
	}
	siguiente := 0
	for len(hecho) < len(ids) {
		if len(cola) == 0 {
			for hecho[ids[siguiente]] {
				siguiente++
			}
			cola = append(cola, ids[siguiente])
		}
		id := cola[0]
		cola = cola[1:]
		if hecho[id] {
			continue
		}
		hecho[id] = true
		for _, d := range sal[id] {
			if hecho[d] {
				continue
			}
			rango[d] = max(rango[d], rango[id]+1)
			grado[d]--
			if grado[d] == 0 {
				cola = append(cola, d)
			}
		}
	}
	return rango
}

// rejilla coloca ids por columna (rango) y banda; devuelve posiciones
// relativas, el ancho total y la altura de cada banda.
func rejilla(ids []string, rango map[string]int, banda map[string]int, nb int, tam map[string]caja) (map[string][2]float64, float64, []float64) {
	cols := 0
	for _, id := range ids {
		cols = max(cols, rango[id]+1)
	}
	anchoCol := make([]float64, cols)
	for _, id := range ids {
		anchoCol[rango[id]] = max(anchoCol[rango[id]], tam[id].w)
	}
	xCol := make([]float64, cols)
	ancho := 0.0
	for r := range cols {
		xCol[r] = ancho
		ancho += anchoCol[r] + separacion
	}
	ancho = max(0, ancho-separacion)
	// pila[banda][col] = altura acumulada
	pila := make([]map[int]float64, nb)
	for i := range pila {
		pila[i] = map[int]float64{}
	}
	rel := make(map[string][2]float64, len(ids))
	for _, id := range ids {
		b, r := banda[id], rango[id]
		t := tam[id]
		rel[id] = [2]float64{xCol[r] + (anchoCol[r]-t.w)/2, pila[b][r]}
		pila[b][r] += t.h + separacionV
	}
	altos := make([]float64, nb)
	for b := range nb {
		h := 0.0
		for _, v := range pila[b] {
			h = max(h, v-separacionV)
		}
		altos[b] = max(altoMinBanda, h+2*relleno)
	}
	return rel, ancho, altos
}

// interior coloca el contenido de un subproceso (recursivo) y devuelve las
// posiciones relativas a su esquina y su tamaño.
func (c *compositor) interior(p *Proceso, padre string, rel map[string][2]float64, tam map[string]caja) caja {
	var ids []string
	for _, e := range p.Elementos {
		if e.Padre == padre && !enBorde(e) && !e.Invisible {
			ids = append(ids, e.ID)
		}
	}
	for _, id := range ids {
		tam[id] = c.medir(p, id, rel, tam)
	}
	pos, ancho, altos := rejilla(ids, rangosDe(p, ids), map[string]int{}, 1, tam)
	for id, v := range pos {
		rel[id] = [2]float64{relleno + v[0], cabeceraSub + relleno + v[1]}
	}
	return caja{ancho + 2*relleno, cabeceraSub + altos[0]}
}

// medir da el tamaño de un nodo; un subproceso con contenido lo envuelve.
func (c *compositor) medir(p *Proceso, id string, rel map[string][2]float64, tam map[string]caja) caja {
	e, _ := p.Elemento(id)
	if e.Tipo == TipoSubproceso {
		for _, h := range p.Elementos {
			if h.Padre == id {
				return c.interior(p, id, rel, tam)
			}
		}
	}
	w, h := tamano(e.Tipo)
	return caja{w, h}
}

// colocarProceso dispone un proceso en (x0, y0) y devuelve su altura.
func (c *compositor) colocarProceso(p *Proceso, cont diagrams.ID, x0, y0 float64) float64 {
	rel := map[string][2]float64{}
	tam := map[string]caja{}
	var ids []string
	for _, e := range p.Elementos {
		if e.Padre == "" && !enBorde(e) && !e.Invisible {
			ids = append(ids, e.ID)
		}
	}
	for _, id := range ids {
		tam[id] = c.medir(p, id, rel, tam)
	}
	// Bandas: 0 para lo que no está en ningún carril (si lo hay) y una por
	// carril en preorden.
	indice := map[string]int{}
	profundidad := map[string]int{}
	maxProf := -1
	sinCarril := false
	for _, id := range ids {
		if e, _ := p.Elemento(id); e.Carril == "" {
			sinCarril = true
		}
	}
	base := 0
	if sinCarril || len(p.Carriles) == 0 {
		base = 1
	}
	for i, ca := range p.Carriles {
		indice[ca.ID] = base + i
		if ca.Padre != "" {
			profundidad[ca.ID] = profundidad[ca.Padre] + 1
		}
		maxProf = max(maxProf, profundidad[ca.ID])
	}
	nb := base + len(p.Carriles)
	banda := map[string]int{}
	for _, id := range ids {
		if e, _ := p.Elemento(id); e.Carril != "" {
			banda[id] = indice[e.Carril]
		}
	}
	pos, ancho, altos := rejilla(ids, rangosDe(p, ids), banda, nb, tam)
	yBanda := make([]float64, nb+1)
	for b := range nb {
		yBanda[b+1] = yBanda[b] + altos[b]
	}
	xNodos := x0 + cabecera + float64(maxProf+1)*cabecera + relleno
	total := cabecera + float64(maxProf+1)*cabecera + 2*relleno + ancho
	alto := yBanda[nb]
	c.rects[cont] = diagrams.Rect{X: x0, Y: y0, Ancho: total, Alto: alto}
	// Cada carril abarca su banda y las de sus descendientes, que lo siguen
	// en preorden.
	for i, ca := range p.Carriles {
		fin := i + 1
		for fin < len(p.Carriles) && desciende(p, p.Carriles[fin].Padre, ca.ID) {
			fin++
		}
		x := x0 + cabecera + float64(profundidad[ca.ID])*cabecera
		y := y0 + yBanda[base+i]
		c.rects[idCarril(ca.ID)] = diagrams.Rect{X: x, Y: y, Ancho: x0 + total - x, Alto: yBanda[base+fin] - yBanda[base+i]}
	}
	for _, id := range ids {
		v := pos[id]
		x, y := xNodos+v[0], y0+yBanda[banda[id]]+relleno+v[1]
		c.ubicar(p, id, x, y, rel, tam)
	}
	c.bordes(p)
	return alto
}

// desciende indica si el carril id está dentro de ancestro.
func desciende(p *Proceso, id, ancestro string) bool {
	for id != "" {
		if id == ancestro {
			return true
		}
		padre := ""
		for _, ca := range p.Carriles {
			if ca.ID == id {
				padre = ca.Padre
			}
		}
		id = padre
	}
	return false
}

// ubicar fija la posición absoluta de un nodo y de su contenido.
func (c *compositor) ubicar(p *Proceso, id string, x, y float64, rel map[string][2]float64, tam map[string]caja) {
	t := tam[id]
	c.rects[idNodo(id)] = diagrams.Rect{X: x, Y: y, Ancho: t.w, Alto: t.h}
	for _, e := range p.Elementos {
		if e.Padre == id {
			if v, ok := rel[e.ID]; ok {
				c.ubicar(p, e.ID, x+v[0], y+v[1], rel, tam)
			}
		}
	}
}

// bordes coloca cada evento de borde en la esquina inferior derecha de su
// actividad.
func (c *compositor) bordes(p *Proceso) {
	n := map[string]int{}
	for _, e := range p.Elementos {
		if e.Tipo != TipoEventoBorde || e.Adjunto == "" {
			continue
		}
		a, ok := c.rects[idNodo(e.Adjunto)]
		if !ok {
			a = diagrams.Rect{}
		}
		k := n[e.Adjunto]
		n[e.Adjunto]++
		c.rects[idNodo(e.ID)] = diagrams.Rect{X: a.X + a.Ancho - ladoEvento - float64(k)*(ladoEvento+4), Y: a.Y + a.Alto - ladoEvento/2, Ancho: ladoEvento, Alto: ladoEvento}
	}
}

// colocarDI usa BPMN DI. Lo que no tiene forma se coloca en una fila bajo
// el dibujo; los contenedores sin forma envuelven su contenido.
func (c *compositor) colocarDI() {
	minX, maxY := 0.0, 0.0
	primero := true
	for _, r := range c.m.Formas {
		if primero || r.X < minX {
			minX = r.X
		}
		if primero || r.Y+r.Alto > maxY {
			maxY = r.Y + r.Alto
		}
		primero = false
	}
	x := minX
	fila := func(w, h float64) diagrams.Rect {
		r := diagrams.Rect{X: x, Y: maxY + separacion, Ancho: w, Alto: h}
		x += w + separacion
		return r
	}
	for i := range c.m.Procesos {
		p := &c.m.Procesos[i]
		// Nodos con forma.
		for _, e := range p.Elementos {
			if r, ok := c.m.Formas[e.ID]; ok {
				c.rects[idNodo(e.ID)] = r
			}
		}
		// Subprocesos sin forma, de dentro afuera.
		for _, e := range slices.Backward(p.Elementos) {
			if _, ok := c.rects[idNodo(e.ID)]; ok || e.Tipo != TipoSubproceso {
				continue
			}
			if r, ok := c.envolver(func(h ElementoBPMN) bool { return h.Padre == e.ID }, p); ok {
				c.rects[idNodo(e.ID)] = r
			}
		}
		for _, e := range p.Elementos {
			if _, ok := c.rects[idNodo(e.ID)]; !ok && !e.Invisible {
				c.rects[idNodo(e.ID)] = fila(tamano(e.Tipo))
			}
		}
		for _, ca := range slices.Backward(p.Carriles) {
			if r, ok := c.m.Formas[ca.ID]; ok {
				c.rects[idCarril(ca.ID)] = r
				continue
			}
			r, _ := c.envolver(func(h ElementoBPMN) bool { return h.Carril == ca.ID || desciendeCarril(p, h.Carril, ca.ID) }, p)
			c.rects[idCarril(ca.ID)] = r
		}
		cont := c.procesos[i]
		if r, ok := c.m.Formas[strings.TrimPrefix(string(cont), "participante:")]; ok && cont.Tipo() == "participante" {
			c.rects[cont] = r
			continue
		}
		var todo []diagrams.Rect
		for _, e := range p.Elementos {
			if e.Invisible {
				continue
			}
			todo = append(todo, c.rects[idNodo(e.ID)])
		}
		for _, ca := range p.Carriles {
			todo = append(todo, c.rects[idCarril(ca.ID)])
		}
		c.rects[cont] = union(todo, relleno)
	}
	for _, id := range c.cajas {
		if r, ok := c.m.Formas[strings.TrimPrefix(string(id), "participante:")]; ok {
			c.rects[id] = r
		} else {
			c.rects[id] = fila(anchoCajaNegra, altoCajaNegra)
		}
	}
}

func desciendeCarril(p *Proceso, id, ancestro string) bool {
	return id != "" && desciende(p, id, ancestro)
}

func (c *compositor) envolver(f func(ElementoBPMN) bool, p *Proceso) (diagrams.Rect, bool) {
	var rs []diagrams.Rect
	for _, h := range p.Elementos {
		if r, ok := c.rects[idNodo(h.ID)]; ok && f(h) {
			rs = append(rs, r)
		}
	}
	if len(rs) == 0 {
		return diagrams.Rect{}, false
	}
	return union(rs, relleno), true
}

func union(rs []diagrams.Rect, margen float64) diagrams.Rect {
	if len(rs) == 0 {
		return diagrams.Rect{}
	}
	x0, y0, x1, y1 := rs[0].X, rs[0].Y, rs[0].X+rs[0].Ancho, rs[0].Y+rs[0].Alto
	for _, r := range rs[1:] {
		x0, y0 = min(x0, r.X), min(y0, r.Y)
		x1, y1 = max(x1, r.X+r.Ancho), max(y1, r.Y+r.Alto)
	}
	return diagrams.Rect{X: x0 - margen, Y: y0 - margen, Ancho: x1 - x0 + 2*margen, Alto: y1 - y0 + 2*margen}
}

func (c *compositor) limites() diagrams.Rect {
	var rs []diagrams.Rect
	for _, e := range c.elementos {
		rs = append(rs, c.rects[e.ID])
		if e.Rotulo != nil {
			rs = append(rs, *e.Rotulo)
		}
	}
	return union(rs, 0)
}

var tiposRelacion = map[TipoFlujo]string{FlujoSecuencia: "flujo-secuencia", FlujoMensaje: "flujo-mensaje", FlujoAsociacion: "asociacion"}

// relaciones dibuja los flujos con ambos extremos en la escena; una rama sin
// destino solo tiene su diagnóstico.
func (c *compositor) relaciones() {
	agregar := func(f Flujo) {
		o, ok1 := c.nodo[f.Origen]
		d, ok2 := c.nodo[f.Destino]
		if !ok1 || !ok2 || f.Origen == "" || f.Destino == "" {
			return
		}
		// Solo los puntos del archivo: sin ellos, la pantalla y la exportación
		// trazan el recorrido (RF-113e).
		var puntos []diagrams.Punto
		if p := c.m.Aristas[f.ID]; len(p) >= 2 {
			puntos = p
		}
		t := tiposRelacion[f.Tipo]
		r := diagrams.Relacion{ID: idEscena("flujo", f.ID), Tipo: t, Origen: o, Destino: d, Puntos: puntos, Estilo: t, Rango: new(f.Rango), Etiqueta: etiqueta(f.Nombre)}
		c.puntas(&r, f)
		c.rels = append(c.rels, r)
	}
	for _, p := range c.m.Procesos {
		for _, f := range p.Flujos {
			agregar(f)
		}
	}
	for _, co := range c.m.Colaboraciones {
		for _, f := range co.Flujos {
			agregar(f)
		}
	}
}
