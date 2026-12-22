package migrations

import (
	"diagramas/internal/migrations/emit"
	"errors"
	"fmt"
	"slices"
)

// ErrOperacionNoValida indica una entrada de Ordenar que no se puede procesar:
// identificador vacío o repetido.
var ErrOperacionNoValida = errors.New("operación no válida")

// TipoClaveDiferida es el tipo de la operación que el orden añade para crear
// una clave foránea después de las tablas de un ciclo.
const TipoClaveDiferida = emit.CrearForanea

// Dependencia de una operación respecto de otra del mismo conjunto. Una
// dependencia a un identificador que no está en el conjunto se da por
// satisfecha: el objeto ya existe en el destino. Diferible marca una clave
// foránea que puede crearse después de las tablas (RF-063g).
type Dependencia struct {
	Operacion string
	Diferible bool
}

// Operacion es la parte de data-model.md que necesita el orden. El riesgo, la
// reversibilidad y la inclusión los añaden las tareas posteriores.
type Operacion struct {
	ID           string
	Tipo         string
	Objeto       string
	Dependencias []Dependencia
	// DependenciasDesconocidas indica que no se pudieron determinar todas
	// las dependencias (rutinas, desencadenantes, vistas opacas).
	DependenciasDesconocidas bool

	// Campos de riesgo y emisión (T006 a T010).
	Riesgo         Riesgo
	Reversibilidad Reversibilidad
	Destructiva    bool
	Detalle        Detalle
	// Bloqueo no vacío indica que la operación no se puede aplicar sola
	// (tipo sin verificar o sin correspondencia): va a revisión manual y la
	// persona no puede autorizarla desde la aplicación.
	Bloqueo string
	// Decision no vacía indica que exige una decisión explícita de la
	// persona (pérdida o ambigüedad); sin ella va a revisión manual.
	Decision string
}

// MotivoRevision explica por qué una operación va al archivo de revisión manual.
type MotivoRevision string

// Motivos de revisión manual (RF-063f y RF-063g).
const (
	MotivoCiclo                  MotivoRevision = "ciclo"
	MotivoDependenciaDesconocida MotivoRevision = "dependencia-desconocida"
	MotivoDependeDeRevision      MotivoRevision = "depende-de-revision"
)

// Resolucion de un ciclo.
type Resolucion string

// Resoluciones posibles.
const (
	ResolucionClaveDiferida  Resolucion = "clave-diferida"
	ResolucionRevisionManual Resolucion = "revision-manual"
)

// Pendiente es una operación que no entra en el SQL principal.
type Pendiente struct {
	Operacion Operacion
	Motivo    MotivoRevision
}

// Ciclo detectado: las operaciones que lo forman, en el orden de entrada, y
// las claves diferidas que lo resuelven, si las hay.
type Ciclo struct {
	Operaciones []string
	Resolucion  Resolucion
	Claves      []string
}

// Orden es el resultado de Ordenar.
type Orden struct {
	Principal []Operacion
	Revision  []Pendiente
	Ciclos    []Ciclo
}

// Ordenar ordena las operaciones por dependencias con un orden topológico
// estable: entre las operaciones disponibles gana la que aparece antes en la
// entrada. Los ciclos de claves foráneas se resuelven creando la clave
// después de las tablas. Los ciclos que no son solo de claves, las operaciones
// con dependencias desconocidas y todo lo que depende de ellas van a Revision.
// No modifica la entrada.
func Ordenar(ops []Operacion) (Orden, error) {
	indice := make(map[string]int, len(ops))
	for i, o := range ops {
		if o.ID == "" {
			return Orden{}, fmt.Errorf("%w: identificador vacío en la posición %d", ErrOperacionNoValida, i)
		}
		if _, dup := indice[o.ID]; dup {
			return Orden{}, fmt.Errorf("%w: identificador repetido %q", ErrOperacionNoValida, o.ID)
		}
		indice[o.ID] = i
	}
	g := construir(ops, indice)
	motivo := make(map[int]MotivoRevision)
	for i, o := range ops {
		if o.DependenciasDesconocidas {
			motivo[i] = MotivoDependenciaDesconocida
		}
	}
	componentes := g.componentesCiclicos()
	resueltos := make(map[int]bool) // índice de componente → resuelto con claves
	for c, comp := range componentes {
		if g.resoluble(comp) {
			resueltos[c] = true
			continue
		}
		for _, i := range comp {
			if _, ya := motivo[i]; !ya {
				motivo[i] = MotivoCiclo
			}
		}
	}
	// Propagar a los dependientes hasta que no cambie nada. Un ciclo
	// resoluble con algún miembro en revisión pasa entero a revisión.
	for cambio := true; cambio; {
		cambio = false
		for i := range ops {
			if _, ya := motivo[i]; ya {
				continue
			}
			for _, j := range g.deps[i] {
				if _, rev := motivo[j]; rev && j != i {
					motivo[i] = MotivoDependeDeRevision
					cambio = true
					break
				}
			}
		}
		for c, comp := range componentes {
			if !resueltos[c] {
				continue
			}
			if slices.ContainsFunc(comp, func(i int) bool { _, rev := motivo[i]; return rev }) {
				resueltos[c] = false
				for _, i := range comp {
					if _, ya := motivo[i]; !ya {
						motivo[i] = MotivoDependeDeRevision
					}
				}
				cambio = true
			}
		}
	}
	return g.armar(ops, componentes, resueltos, motivo), nil
}

// grafo de dependencias entre posiciones de la entrada.
type grafo struct {
	ops    []Operacion
	deps   [][]int        // dependencias conocidas de cada operación (sin autorreferencias diferibles)
	dif    []map[int]bool // dependencias diferibles de cada operación
	propia []bool         // autorreferencia no diferible
}

func construir(ops []Operacion, indice map[string]int) *grafo {
	g := &grafo{ops: ops, deps: make([][]int, len(ops)), dif: make([]map[int]bool, len(ops)), propia: make([]bool, len(ops))}
	for i, o := range ops {
		g.dif[i] = map[int]bool{}
		vistas := map[int]bool{}
		for _, d := range o.Dependencias {
			j, ok := indice[d.Operacion]
			if !ok {
				continue
			}
			if j == i {
				if d.Diferible {
					continue
				}
				g.propia[i] = true
				continue
			}
			if d.Diferible && !vistas[j] {
				g.dif[i][j] = true
			}
			if !d.Diferible {
				delete(g.dif[i], j)
			}
			if !vistas[j] {
				vistas[j] = true
				g.deps[i] = append(g.deps[i], j)
			}
		}
	}
	return g
}

// componentesCiclicos devuelve las componentes fuertemente conexas que son
// ciclos (más de una operación o una dependencia propia no diferible), cada
// una ordenada por posición y todas por su primera posición. Tarjan iterativo
// con recorrido en orden de entrada, para ser determinista.
func (g *grafo) componentesCiclicos() [][]int {
	n := len(g.ops)
	indice := make([]int, n)
	bajo := make([]int, n)
	enPila := make([]bool, n)
	visto := make([]bool, n)
	var pila []int
	contador := 0
	var res [][]int
	type marco struct{ v, k int }
	for raiz := range n {
		if visto[raiz] {
			continue
		}
		trabajo := []marco{{raiz, 0}}
		for len(trabajo) > 0 {
			m := &trabajo[len(trabajo)-1]
			v := m.v
			if m.k == 0 && !visto[v] {
				visto[v] = true
				contador++
				indice[v], bajo[v] = contador, contador
				pila = append(pila, v)
				enPila[v] = true
			}
			if m.k < len(g.deps[v]) {
				w := g.deps[v][m.k]
				m.k++
				if !visto[w] {
					trabajo = append(trabajo, marco{w, 0})
				} else if enPila[w] {
					bajo[v] = min(bajo[v], indice[w])
				}
				continue
			}
			if bajo[v] == indice[v] {
				var comp []int
				for {
					w := pila[len(pila)-1]
					pila = pila[:len(pila)-1]
					enPila[w] = false
					comp = append(comp, w)
					if w == v {
						break
					}
				}
				if len(comp) > 1 || g.propia[comp[0]] {
					slices.Sort(comp)
					res = append(res, comp)
				}
			}
			trabajo = trabajo[:len(trabajo)-1]
			if len(trabajo) > 0 {
				p := trabajo[len(trabajo)-1].v
				bajo[p] = min(bajo[p], bajo[v])
			}
		}
	}
	slices.SortFunc(res, func(a, b []int) int { return a[0] - b[0] })
	return res
}

// resoluble indica si, quitando las dependencias diferibles internas, la
// componente deja de tener ciclos.
func (g *grafo) resoluble(comp []int) bool {
	if slices.ContainsFunc(comp, func(i int) bool { return g.propia[i] }) {
		return false
	}
	en := make(map[int]bool, len(comp))
	for _, i := range comp {
		en[i] = true
	}
	grado := make(map[int]int, len(comp))
	inversas := make(map[int][]int)
	for _, i := range comp {
		for _, j := range g.deps[i] {
			if en[j] && !g.dif[i][j] {
				grado[i]++
				inversas[j] = append(inversas[j], i)
			}
		}
	}
	var cola []int
	for _, i := range comp {
		if grado[i] == 0 {
			cola = append(cola, i)
		}
	}
	hechas := 0
	for len(cola) > 0 {
		v := cola[0]
		cola = cola[1:]
		hechas++
		for _, w := range inversas[v] {
			if grado[w]--; grado[w] == 0 {
				cola = append(cola, w)
			}
		}
	}
	return hechas == len(comp)
}

type nodo struct {
	op   Operacion
	pos  int
	deps []int // posiciones de nodo
}

func (g *grafo) armar(ops []Operacion, componentes [][]int, resueltos map[int]bool, motivo map[int]MotivoRevision) Orden {
	var res Orden
	// Nodos: operaciones fuera de revisión, en orden de entrada, y claves diferidas.
	nodos := make([]nodo, 0, len(ops))
	porOp := make(map[int]int)
	for i, o := range ops {
		if _, rev := motivo[i]; rev {
			res.Revision = append(res.Revision, Pendiente{Operacion: o, Motivo: motivo[i]})
			continue
		}
		porOp[i] = len(nodos)
		nodos = append(nodos, nodo{op: o, pos: len(nodos)})
	}
	diferidas := make(map[[2]int]bool) // (operación, dependencia) resueltas por clave
	type pendienteClave struct {
		n    nodo
		comp []int
	}
	var claves []pendienteClave
	for c, comp := range componentes {
		if !resueltos[c] {
			res.Ciclos = append(res.Ciclos, Ciclo{Operaciones: idsDe(ops, comp), Resolucion: ResolucionRevisionManual})
			continue
		}
		ciclo := Ciclo{Operaciones: idsDe(ops, comp), Resolucion: ResolucionClaveDiferida}
		en := make(map[int]bool, len(comp))
		for _, i := range comp {
			en[i] = true
		}
		for _, i := range comp {
			for _, j := range g.deps[i] {
				if !en[j] || !g.dif[i][j] {
					continue
				}
				diferidas[[2]int{i, j}] = true
				id := ops[i].ID + "→" + ops[j].ID + "#clave"
				k := Operacion{ID: id, Tipo: TipoClaveDiferida, Objeto: ops[i].Objeto}
				for _, m := range comp {
					k.Dependencias = append(k.Dependencias, Dependencia{Operacion: ops[m].ID})
				}
				ciclo.Claves = append(ciclo.Claves, id)
				claves = append(claves, pendienteClave{n: nodo{op: k}, comp: comp})
			}
		}
		res.Ciclos = append(res.Ciclos, ciclo)
	}
	entrada := make(map[int]int, len(nodos)) // nodo → posición de entrada
	for i, n := range porOp {
		entrada[n] = i
	}
	for n := range nodos {
		i := entrada[n]
		for _, j := range g.deps[i] {
			if diferidas[[2]int{i, j}] {
				continue
			}
			if nj, ok := porOp[j]; ok {
				nodos[n].deps = append(nodos[n].deps, nj)
			}
		}
	}
	for _, k := range claves {
		k.n.pos = len(nodos)
		for _, m := range k.comp {
			k.n.deps = append(k.n.deps, porOp[m])
		}
		nodos = append(nodos, k.n)
	}
	res.Principal = topologico(nodos)
	return res
}

func idsDe(ops []Operacion, pos []int) []string {
	r := make([]string, 0, len(pos))
	for _, i := range pos {
		r = append(r, ops[i].ID)
	}
	return r
}

// monton es un montículo mínimo de enteros.
type monton []int

func (m *monton) meter(v int) {
	*m = append(*m, v)
	h := *m
	for i := len(h) - 1; i > 0; {
		p := (i - 1) / 2
		if h[p] <= h[i] {
			break
		}
		h[p], h[i] = h[i], h[p]
		i = p
	}
}

func (m *monton) sacar() int {
	h := *m
	v := h[0]
	ult := len(h) - 1
	h[0] = h[ult]
	h = h[:ult]
	for i := 0; ; {
		menor, l, r := i, 2*i+1, 2*i+2
		if l < len(h) && h[l] < h[menor] {
			menor = l
		}
		if r < len(h) && h[r] < h[menor] {
			menor = r
		}
		if menor == i {
			break
		}
		h[i], h[menor] = h[menor], h[i]
		i = menor
	}
	*m = h
	return v
}

// topologico es el algoritmo de Kahn eligiendo siempre la posición menor.
func topologico(nodos []nodo) []Operacion {
	grado := make([]int, len(nodos))
	inversas := make([][]int, len(nodos))
	for n, nd := range nodos {
		for _, d := range nd.deps {
			grado[n]++
			inversas[d] = append(inversas[d], n)
		}
	}
	var listos monton
	for n := range nodos {
		if grado[n] == 0 {
			listos.meter(n)
		}
	}
	res := make([]Operacion, 0, len(nodos))
	for len(listos) > 0 {
		n := listos.sacar()
		res = append(res, nodos[n].op)
		for _, m := range inversas[n] {
			if grado[m]--; grado[m] == 0 {
				listos.meter(m)
			}
		}
	}
	return res
}
