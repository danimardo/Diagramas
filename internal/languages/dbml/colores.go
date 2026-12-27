package dbml

import (
	"cmp"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/styles"
)

// ColorNeutro es el de las tablas sin grupo, área ni color propio («Otras»).
const ColorNeutro = "neutro"

// colores son los de una tabla o un grupo: «cat-N», «neutro» o el color de la
// fuente adaptado a cada tema (006 RF-054e). oscuro solo lleva valor en este
// último caso: un token ya cambia con el tema.
type colores struct{ claro, oscuro string }

type aspecto struct {
	grupos map[diagrams.ID]colores
	// area es el nombre del área de cada tabla sin grupo; vacío es «Otras».
	area      map[diagrams.ID]string
	colorArea map[string]colores
	tablas    map[diagrams.ID]colores
}

// deducirAspecto es el único sitio donde se deducen áreas y colores: lo usan,
// a través de la escena, la pantalla, la exportación y la vista estructurada.
// enGrupo es el grupo en el que se dibuja cada tabla.
func deducirAspecto(m *Modelo, enGrupo map[diagrams.ID]diagrams.ID) aspecto {
	a := aspecto{grupos: map[diagrams.ID]colores{}, area: map[diagrams.ID]string{}, colorArea: map[string]colores{}, tablas: map[diagrams.ID]colores{}}

	esquemas := map[string]bool{}
	for i := range m.Tablas {
		esquemas[m.Tablas[i].Esquema] = true
	}
	clave := func(t *Tabla) (string, string) {
		if len(esquemas) > 1 {
			return strings.ToLower(t.Esquema), t.Esquema
		}
		p, _, ok := strings.Cut(t.Nombre, "_")
		if !ok || p == "" {
			return "", ""
		}
		return strings.ToLower(p), p
	}
	type area struct {
		nombre string
		n      int
		// aparece es el sitio de la fuente en que se convierte en área.
		aparece int
		sinGrup bool
	}
	tablas := make([]*Tabla, len(m.Tablas))
	for i := range m.Tablas {
		tablas[i] = &m.Tablas[i]
	}
	slices.SortStableFunc(tablas, func(x, y *Tabla) int { return cmp.Compare(x.Rango.Desde, y.Rango.Desde) })
	areas := map[string]*area{}
	for _, t := range tablas {
		k, nombre := clave(t)
		if k == "" {
			continue
		}
		x := areas[k]
		if x == nil {
			x = &area{nombre: nombre}
			areas[k] = x
		}
		x.n++
		if x.n == 2 {
			x.aparece = t.Rango.Desde
		}
		if enGrupo[t.ID] == "" {
			x.sinGrup = true
		}
	}

	// Reparto de la paleta: cada grupo sin color y cada área pide el color que
	// le da su nombre y, si está cogido, el siguiente libre. Se atienden en el
	// orden en que aparecen en la fuente: lo que se añade al final no cambia a
	// lo anterior.
	type pedido struct {
		clave   string
		aparece int
		poner   func(colores)
	}
	var pedidos []pedido
	for i := range m.Grupos {
		g := &m.Grupos[i]
		if c, ok := deLaFuente(g.Color); ok {
			a.grupos[g.ID] = c
			continue
		}
		pedidos = append(pedidos, pedido{"grupo:" + strings.ToLower(g.Nombre), g.Rango.Desde, func(c colores) { a.grupos[g.ID] = c }})
	}
	for k, x := range areas {
		if x.n >= 2 && x.sinGrup {
			pedidos = append(pedidos, pedido{"area:" + k, x.aparece, func(c colores) { a.colorArea[x.nombre] = c }})
		}
	}
	slices.SortFunc(pedidos, func(x, y pedido) int { return cmp.Or(cmp.Compare(x.aparece, y.aparece), cmp.Compare(x.clave, y.clave)) })
	const paleta = 8
	var cogido [paleta]bool
	for _, p := range pedidos {
		h := fnv.New32a()
		_, _ = h.Write([]byte(p.clave))
		i := int(h.Sum32() % paleta)
		for n := range paleta {
			if j := (i + n) % paleta; !cogido[j] {
				i = j
				break
			}
		}
		cogido[i] = true
		p.poner(colores{claro: "cat-" + strconv.Itoa(i)})
	}

	for _, t := range tablas {
		g := enGrupo[t.ID]
		if g == "" {
			if k, _ := clave(t); k != "" && areas[k].n >= 2 {
				a.area[t.ID] = areas[k].nombre
			}
		}
		c, propio := deLaFuente(t.Color)
		switch {
		case propio:
		case g != "":
			c = a.grupos[g]
		case a.area[t.ID] != "":
			c = a.colorArea[a.area[t.ID]]
		default:
			c = colores{claro: ColorNeutro}
		}
		a.tablas[t.ID] = c
	}
	return a
}

// deLaFuente adapta un color escrito en DBML para que el texto de ese color
// cumpla AA en cada tema.
func deLaFuente(s string) (colores, bool) {
	claro, oscuro, err := styles.AdaptarTexto(s)
	if err != nil {
		return colores{}, false
	}
	return colores{claro: claro, oscuro: oscuro}, true
}
