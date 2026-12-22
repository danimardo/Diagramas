package reverse

import (
	"cmp"
	"maps"
	"slices"
)

// Agrupación determinista de tablas (RF-061a, RF-061b, D-014-2) y vistas
// generadas del conjunto importado. Solo trabaja con identificadores: ninguna
// vista duplica la definición de una entidad.

// UmbralPropagacion es el tamaño de componente por encima del cual se
// subdivide con propagación de etiquetas (D-014-2).
const UmbralPropagacion = 50

// maxIteraciones acota la propagación de etiquetas.
const maxIteraciones = 30

// Grupo de tablas relacionadas. Nombre es `esquema.tabla` de la tabla con más
// relaciones del grupo. SinRelaciones agrupa las tablas aisladas, sin nombre.
type Grupo struct {
	ID            string
	Nombre        string
	Objetos       []string
	SinRelaciones bool
}

// relaciones devuelve el grafo no dirigido de claves foráneas entre tablas
// importadas, sin bucles ni aristas repetidas.
func relaciones(objs []Objeto) (ids []string, vecinos map[string][]string, nombre map[string]string) {
	presente := map[string]bool{}
	nombre = map[string]string{}
	for _, o := range objs {
		if o.Categoria == CategoriaTabla {
			presente[o.ID] = true
			ids = append(ids, o.ID)
			nombre[o.ID] = o.Esquema + "." + o.Nombre
		}
	}
	slices.Sort(ids)
	conjunto := map[string]map[string]bool{}
	for _, id := range ids {
		conjunto[id] = map[string]bool{}
	}
	for _, o := range objs {
		if o.Categoria != CategoriaTabla {
			continue
		}
		for _, fk := range o.Foraneas {
			d := fk.Destino()
			if d != o.ID && presente[d] {
				conjunto[o.ID][d] = true
				conjunto[d][o.ID] = true
			}
		}
	}
	vecinos = map[string][]string{}
	for id, c := range conjunto {
		vecinos[id] = slices.Sorted(maps.Keys(c))
	}
	return ids, vecinos, nombre
}

// Agrupar agrupa las tablas importadas: primero por componentes conexos del
// grafo de claves foráneas; los de más de UmbralPropagacion tablas se
// subdividen con propagación de etiquetas en orden fijo. El resultado no
// depende del orden de entrada. Las tablas sin relaciones forman un grupo
// aparte.
func Agrupar(imp Importacion) []Grupo {
	ids, vecinos, nombre := relaciones(imp.Objetos)
	visto := map[string]bool{}
	var grupos []Grupo
	var sueltas []string
	for _, id := range ids {
		if visto[id] {
			continue
		}
		comp := componente(id, vecinos, visto)
		if len(comp) == 1 {
			sueltas = append(sueltas, comp[0])
			continue
		}
		if len(comp) <= UmbralPropagacion {
			grupos = append(grupos, nuevoGrupo(comp, vecinos, nombre))
			continue
		}
		for _, sub := range propagar(comp, vecinos) {
			grupos = append(grupos, nuevoGrupo(sub, vecinos, nombre))
		}
	}
	slices.SortFunc(grupos, func(a, b Grupo) int { return cmp.Compare(a.Objetos[0], b.Objetos[0]) })
	if len(sueltas) > 0 {
		grupos = append(grupos, Grupo{ID: "grupo:sin-relaciones", Objetos: sueltas, SinRelaciones: true})
	}
	return grupos
}

func componente(inicio string, vecinos map[string][]string, visto map[string]bool) []string {
	var comp []string
	pila := []string{inicio}
	visto[inicio] = true
	for len(pila) > 0 {
		x := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		comp = append(comp, x)
		for _, v := range vecinos[x] {
			if !visto[v] {
				visto[v] = true
				pila = append(pila, v)
			}
		}
	}
	slices.Sort(comp)
	return comp
}

// propagar subdivide un componente grande con propagación de etiquetas
// asíncrona en orden fijo. Cada voto pesa 1 más el número de vecinas
// comunes de la arista, de modo que los enlaces débiles entre grupos densos
// no arrastran sus etiquetas. Cada tabla toma la etiqueta de más peso entre
// sus vecinas y, en caso de empate, conserva la suya o toma la menor. Las
// etiquetas son identificadores de tabla, así que el resultado es
// reproducible.
func propagar(comp []string, vecinos map[string][]string) [][]string {
	etiqueta := map[string]string{}
	for _, id := range comp {
		etiqueta[id] = id
	}
	peso := func(a, b string) int {
		comunes := 0
		for _, x := range vecinos[a] {
			if x != b && slices.Contains(vecinos[b], x) {
				comunes++
			}
		}
		return 1 + comunes
	}
	for range maxIteraciones {
		cambio := false
		for _, id := range comp {
			cuenta := map[string]int{}
			for _, v := range vecinos[id] {
				cuenta[etiqueta[v]] += peso(id, v)
			}
			mejor, n := "", 0
			for _, l := range slices.Sorted(maps.Keys(cuenta)) {
				if cuenta[l] > n {
					mejor, n = l, cuenta[l]
				}
			}
			if n > 0 && cuenta[etiqueta[id]] == n {
				mejor = etiqueta[id]
			}
			if n > 0 && mejor != etiqueta[id] {
				etiqueta[id], cambio = mejor, true
			}
		}
		if !cambio {
			break
		}
	}
	por := map[string][]string{}
	for _, id := range comp {
		por[etiqueta[id]] = append(por[etiqueta[id]], id)
	}
	var r [][]string
	for _, l := range slices.Sorted(maps.Keys(por)) {
		r = append(r, por[l])
	}
	return r
}

func nuevoGrupo(objs []string, vecinos map[string][]string, nombre map[string]string) Grupo {
	enGrupo := map[string]bool{}
	for _, id := range objs {
		enGrupo[id] = true
	}
	mejor, grado := objs[0], -1
	for _, id := range objs { // objs está ordenado: el empate lo gana el identificador menor
		g := 0
		for _, v := range vecinos[id] {
			if enGrupo[v] {
				g++
			}
		}
		if g > grado {
			mejor, grado = id, g
		}
	}
	return Grupo{ID: "grupo:" + mejor, Nombre: nombre[mejor], Objetos: slices.Clone(objs)}
}

// TipoVistaGenerada de las vistas automáticas.
type TipoVistaGenerada string

// Tipos de vista generada.
const (
	VistaGeneral TipoVistaGenerada = "general"
	VistaEsquema TipoVistaGenerada = "esquema"
	VistaGrupo   TipoVistaGenerada = "grupo"
)

// VistaGenerada es una vista automática del modelo importado: contiene
// referencias a entidades, nunca copias (RF-061a).
type VistaGenerada struct {
	ID      string
	Tipo    TipoVistaGenerada
	Nombre  string
	Objetos []string
}

// Vistas devuelve la vista general, una por esquema y una por grupo.
func Vistas(imp Importacion) []VistaGenerada {
	var general []string
	porEsquema := map[string][]string{}
	for _, o := range imp.Objetos {
		general = append(general, o.ID)
		porEsquema[o.Esquema] = append(porEsquema[o.Esquema], o.ID)
	}
	slices.Sort(general)
	r := []VistaGenerada{{ID: "vista-generada:general", Tipo: VistaGeneral, Objetos: general}}
	for _, e := range slices.Sorted(maps.Keys(porEsquema)) {
		ids := porEsquema[e]
		slices.Sort(ids)
		r = append(r, VistaGenerada{ID: "vista-generada:esquema:" + e, Tipo: VistaEsquema, Nombre: e, Objetos: ids})
	}
	for _, g := range Agrupar(imp) {
		r = append(r, VistaGenerada{ID: "vista-generada:" + g.ID, Tipo: VistaGrupo, Nombre: g.Nombre, Objetos: g.Objetos})
	}
	return r
}
