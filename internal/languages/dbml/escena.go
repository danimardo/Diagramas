package dbml

import (
	"math"
	"strings"

	"diagramas/internal/diagrams"
)

// Medidas de la colocación inicial, en unidades de la escena.
const (
	anchoTabla   = 240.0
	altoCabecera = 32.0
	altoFila     = 24.0
	separacion   = 48.0
	rellenoGrupo = 24.0
	altoNota     = 96.0
	maxEtiqueta  = 512
)

// DetalleClaves deja en cada tabla solo las columnas PK y FK (011 RF-042a).
// Es un nivel de la exportación: el planificador de 003 no lo admite.
const DetalleClaves = "claves"

// DetalleCompacto deja todas las columnas sin tipo ni restricciones que no
// sean PK y FK (006 RF-054d). Tampoco lo admite el planificador de 003.
const DetalleCompacto = "compacto"

// colorEnumeracion es el de la familia «enumeración» (006 RF-054g).
const colorEnumeracion = "cat-6"

// Escena convierte el modelo en la escena de 003. La colocación es una
// cuadrícula determinista por estantes: primero cada grupo de tablas, con sus
// tablas dentro, después las tablas sin grupo, las enumeraciones y las notas.
// Es la colocación del modo de rendimiento de RF-104a; la distribución
// automática la aplica el lienzo de 005 dentro del tope de D-003-1. Con
// detalle «resumen» se omiten las columnas y los valores, y las relaciones
// unen tablas.
func Escena(m *Modelo, detalle string) diagrams.Escena {
	resumen := detalle == diagrams.DetalleResumen
	c := &compositor{m: m, resumen: resumen, claves: detalle == DetalleClaves, compacto: detalle == DetalleCompacto, rects: map[diagrams.ID]diagrams.Rect{}}
	c.colocar()
	c.relaciones()
	return diagrams.Escena{Elementos: c.elementos, Relaciones: c.rels, Limites: c.limites}
}

type compositor struct {
	m       *Modelo
	resumen bool
	claves  bool
	// compacto omite el tipo de las filas.
	compacto bool
	// fk son las columnas origen de una relación física.
	fk        map[diagrams.ID]bool
	aspecto   aspecto
	elementos []diagrams.Elemento
	rels      []diagrams.Relacion
	rects     map[diagrams.ID]diagrams.Rect
	limites   diagrams.Rect
}

// unidad es un bloque que se coloca en un estante.
type unidad struct {
	ancho, alto float64
	dibujar     func(x, y float64)
}

func etiqueta(s string) string {
	if len(s) <= maxEtiqueta {
		return s
	}
	n := maxEtiqueta
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n]
}

func (c *compositor) altoTabla(t *Tabla) float64 {
	if c.resumen {
		return altoCabecera
	}
	return altoCabecera + altoFila*float64(len(c.columnas(t, c.fk)))
}

// columnas son las que se dibujan en la tabla según el detalle.
func (c *compositor) columnas(t *Tabla, fk map[diagrams.ID]bool) []Columna {
	if !c.claves {
		return t.Columnas
	}
	var out []Columna
	for _, k := range t.Columnas {
		if k.PK || fk[k.ID] {
			out = append(out, k)
		}
	}
	return out
}

// claveForanea indica las columnas que son origen de una relación física.
func (c *compositor) clavesForaneas() map[diagrams.ID]bool {
	fk := map[diagrams.ID]bool{}
	for _, r := range c.m.Relaciones {
		if r.Tipo != Fisica {
			continue
		}
		t, ok := c.m.Tabla(r.Origen.Tabla)
		if !ok {
			continue
		}
		for _, n := range r.Origen.Columnas {
			fk[IDColumna(t.Esquema, t.Nombre, n)] = true
		}
	}
	return fk
}

func (c *compositor) dibujarTabla(t *Tabla, padre diagrams.ID, fk map[diagrams.ID]bool, x, y float64) {
	nombre := t.Nombre
	if t.Esquema != esquemaPorDefecto {
		nombre = t.Esquema + "." + t.Nombre
	}
	g := diagrams.Rect{X: x, Y: y, Ancho: anchoTabla, Alto: c.altoTabla(t)}
	c.rects[t.ID] = g
	area, color := c.aspecto.area[t.ID], c.aspecto.tablas[t.ID]
	colorArea := c.aspecto.colorArea[area]
	c.elementos = append(c.elementos, diagrams.Elemento{ID: t.ID, Tipo: "tabla", Geometria: g, Estilo: "tabla", Etiqueta: etiqueta(nombre), Rango: new(t.Rango), Padre: padre,
		Color: color.claro, ColorOscuro: color.oscuro, Area: etiqueta(area), AreaColor: colorArea.claro, AreaColorOscuro: colorArea.oscuro})
	if c.resumen {
		return
	}
	unicas, indexadas := marcasDeIndice(t)
	for i, k := range c.columnas(t, fk) {
		estilo := "columna"
		switch {
		case k.PK:
			estilo = "columna-pk"
		case fk[k.ID]:
			estilo = "columna-fk"
		}
		gc := diagrams.Rect{X: x, Y: y + altoCabecera + altoFila*float64(i), Ancho: anchoTabla, Alto: altoFila}
		c.rects[k.ID] = gc
		c.elementos = append(c.elementos, diagrams.Elemento{ID: k.ID, Tipo: "columna", Geometria: gc, Estilo: estilo, Etiqueta: etiqueta(k.Nombre), Rango: new(k.Rango), Padre: t.ID, Campo: c.campo(k, fk, unicas, indexadas)})
	}
}

// marcasDeIndice separa las columnas con valor único propio de las que solo
// participan en un índice (también las de uno compuesto).
func marcasDeIndice(t *Tabla) (unicas, indexadas map[string]bool) {
	unicas, indexadas = map[string]bool{}, map[string]bool{}
	for _, i := range t.Indices {
		if i.PK {
			continue
		}
		for _, n := range i.Columnas {
			if i.Unico && len(i.Columnas) == 1 {
				unicas[n] = true
			} else {
				indexadas[n] = true
			}
		}
	}
	return unicas, indexadas
}

// campo describe la fila; el detalle «claves» no lleva tipo ni índices.
func (c *compositor) campo(k Columna, fk map[diagrams.ID]bool, unicas, indexadas map[string]bool) *diagrams.Campo {
	f := Familia(k.Tipo)
	if k.Enumeracion != "" {
		f = FamiliaEnum
	}
	out := &diagrams.Campo{Familia: f, PK: k.PK, FK: fk[k.ID]}
	if !c.claves && !c.compacto {
		out.Tipo, out.Nulable = etiqueta(k.Tipo), k.Nulable
		out.Unico, out.Indice = k.Unica || unicas[k.Nombre], indexadas[k.Nombre]
	}
	return out
}

// rejilla coloca n bloques de ancho fijo en columnas ⌈√n⌉ y devuelve sus
// posiciones relativas y el tamaño total.
func rejilla(altos []float64) (pos [][2]float64, ancho, alto float64) {
	n := len(altos)
	if n == 0 {
		return nil, 0, 0
	}
	cols := int(math.Ceil(math.Sqrt(float64(n))))
	pos = make([][2]float64, n)
	y := 0.0
	for fila := 0; fila*cols < n; fila++ {
		maxAlto := 0.0
		for j := 0; j < cols && fila*cols+j < n; j++ {
			i := fila*cols + j
			pos[i] = [2]float64{float64(j) * (anchoTabla + separacion), y}
			maxAlto = max(maxAlto, altos[i])
		}
		y += maxAlto + separacion
	}
	return pos, float64(cols)*(anchoTabla+separacion) - separacion, y - separacion
}

func (c *compositor) colocar() {
	fk := c.clavesForaneas()
	c.fk = fk
	enGrupo := map[diagrams.ID]diagrams.ID{}
	for gi := range c.m.Grupos {
		for _, id := range c.m.Grupos[gi].Tablas {
			if _, repetida := enGrupo[id]; !repetida {
				if _, ok := c.m.Tabla(id); ok {
					enGrupo[id] = c.m.Grupos[gi].ID
				}
			}
		}
	}
	c.aspecto = deducirAspecto(c.m, enGrupo)
	colocada := map[diagrams.ID]bool{}
	var unidades []unidad
	for gi := range c.m.Grupos {
		g := &c.m.Grupos[gi]
		var tablas []*Tabla
		var altos []float64
		for _, id := range g.Tablas {
			if colocada[id] {
				continue
			}
			t, ok := c.m.Tabla(id)
			if !ok {
				continue
			}
			colocada[id] = true
			tablas = append(tablas, t)
			altos = append(altos, c.altoTabla(t))
		}
		pos, ancho, alto := rejilla(altos)
		ancho, alto = max(ancho, anchoTabla)+2*rellenoGrupo, alto+altoCabecera+2*rellenoGrupo
		unidades = append(unidades, unidad{ancho: ancho, alto: alto, dibujar: func(x, y float64) {
			r := diagrams.Rect{X: x, Y: y, Ancho: ancho, Alto: alto}
			c.rects[g.ID] = r
			c.elementos = append(c.elementos, diagrams.Elemento{ID: g.ID, Tipo: "grupo", Geometria: r, Estilo: "grupo", Etiqueta: etiqueta(g.Nombre), Rango: new(g.Rango),
				Color: c.aspecto.grupos[g.ID].claro, ColorOscuro: c.aspecto.grupos[g.ID].oscuro})
			for i, t := range tablas {
				c.dibujarTabla(t, g.ID, fk, x+rellenoGrupo+pos[i][0], y+altoCabecera+rellenoGrupo+pos[i][1])
			}
		}})
	}
	for ti := range c.m.Tablas {
		t := &c.m.Tablas[ti]
		if _, ok := enGrupo[t.ID]; ok {
			continue
		}
		unidades = append(unidades, unidad{ancho: anchoTabla, alto: c.altoTabla(t), dibujar: func(x, y float64) { c.dibujarTabla(t, "", fk, x, y) }})
	}
	for ei := range c.m.Enumeraciones {
		e := &c.m.Enumeraciones[ei]
		alto := altoCabecera
		if !c.resumen {
			alto += altoFila * float64(len(e.Valores))
		}
		unidades = append(unidades, unidad{ancho: anchoTabla, alto: alto, dibujar: func(x, y float64) {
			r := diagrams.Rect{X: x, Y: y, Ancho: anchoTabla, Alto: alto}
			c.rects[e.ID] = r
			c.elementos = append(c.elementos, diagrams.Elemento{ID: e.ID, Tipo: "enumeracion", Geometria: r, Estilo: "enumeracion", Etiqueta: etiqueta(e.Nombre), Rango: new(e.Rango), Color: colorEnumeracion})
			if c.resumen {
				return
			}
			for i, v := range e.Valores {
				rv := diagrams.Rect{X: x, Y: y + altoCabecera + altoFila*float64(i), Ancho: anchoTabla, Alto: altoFila}
				c.elementos = append(c.elementos, diagrams.Elemento{ID: v.ID, Tipo: "valor-enumeracion", Geometria: rv, Estilo: "valor-enumeracion", Etiqueta: etiqueta(v.Nombre), Rango: new(v.Rango), Padre: e.ID})
			}
		}})
	}
	for ni := range c.m.Notas {
		n := &c.m.Notas[ni]
		unidades = append(unidades, unidad{ancho: anchoTabla, alto: altoNota, dibujar: func(x, y float64) {
			r := diagrams.Rect{X: x, Y: y, Ancho: anchoTabla, Alto: altoNota}
			c.elementos = append(c.elementos, diagrams.Elemento{ID: n.ID, Tipo: "nota", Geometria: r, Estilo: "nota", Etiqueta: etiqueta(strings.TrimSpace(n.Contenido)), Rango: new(n.Rango)})
		}})
	}
	c.estantes(unidades)
}

// estantes coloca las unidades de izquierda a derecha y salta de estante al
// superar un ancho proporcional al área total, para una escena aproximadamente
// cuadrada.
func (c *compositor) estantes(us []unidad) {
	area := 0.0
	for _, u := range us {
		area += (u.ancho + separacion) * (u.alto + separacion)
	}
	anchoMax := max(4*(anchoTabla+separacion), math.Sqrt(area)*1.2)
	x, y, altoEstante, anchoTotal := 0.0, 0.0, 0.0, 0.0
	for _, u := range us {
		if x > 0 && x+u.ancho > anchoMax {
			x, y, altoEstante = 0, y+altoEstante+separacion, 0
		}
		u.dibujar(x, y)
		x += u.ancho + separacion
		altoEstante = max(altoEstante, u.alto)
		anchoTotal = max(anchoTotal, x-separacion)
	}
	c.limites = diagrams.Rect{Ancho: anchoTotal, Alto: y + altoEstante}
}

// extremoEscena devuelve el elemento de una relación: la columna si es una
// sola y la escena la contiene; si no, la tabla.
func (c *compositor) extremoEscena(e Extremo) diagrams.ID {
	if c.resumen || len(e.Columnas) != 1 {
		return e.Tabla
	}
	t, ok := c.m.Tabla(e.Tabla)
	if !ok {
		return e.Tabla
	}
	// Con «claves» una relación lógica puede salir de una columna que no se
	// dibuja: se une a la tabla.
	id := IDColumna(t.Esquema, t.Nombre, e.Columnas[0])
	if _, ok := c.rects[id]; !ok && c.claves {
		return e.Tabla
	}
	return id
}

// puntos une el borde lateral de a con el borde lateral de b más cercano.
func puntos(a, b diagrams.Rect) []diagrams.Punto {
	ya, yb := a.Y+a.Alto/2, b.Y+b.Alto/2
	if a.X+a.Ancho/2 <= b.X+b.Ancho/2 {
		return []diagrams.Punto{{X: a.X + a.Ancho, Y: ya}, {X: b.X, Y: yb}}
	}
	return []diagrams.Punto{{X: a.X, Y: ya}, {X: b.X + b.Ancho, Y: yb}}
}

func (c *compositor) relaciones() {
	for _, r := range c.m.Relaciones {
		o, d := c.extremoEscena(r.Origen), c.extremoEscena(r.Destino)
		rel := diagrams.Relacion{ID: r.ID, Tipo: string(r.Tipo), Origen: o, Destino: d, Puntos: puntos(c.rects[o], c.rects[d]), Estilo: "relacion-" + string(r.Tipo), Cardinalidad: r.Cardinalidad}
		if r.Rango != nil {
			x := *r.Rango
			rel.Rango = &x
		}
		c.rels = append(c.rels, rel)
	}
	vistos := map[diagrams.ID]bool{}
	for _, t := range c.m.Tablas {
		for _, k := range t.Columnas {
			if k.Enumeracion == "" {
				continue
			}
			o := k.ID
			if _, ok := c.rects[o]; c.resumen || (c.claves && !ok) {
				o = t.ID
			}
			_, resto, _ := strings.Cut(string(o), ":")
			_, destino, _ := strings.Cut(string(k.Enumeracion), ":")
			id := acotar("uso:" + resto + "->" + destino)
			if vistos[id] {
				continue
			}
			vistos[id] = true
			c.rels = append(c.rels, diagrams.Relacion{ID: id, Tipo: "uso-enumeracion", Origen: o, Destino: k.Enumeracion, Puntos: puntos(c.rects[o], c.rects[k.Enumeracion]), Estilo: "relacion-uso"})
		}
	}
}
