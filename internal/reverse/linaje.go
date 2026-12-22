package reverse

import (
	"cmp"
	"slices"
	"strings"

	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

// CodigoLinajeNoValido: recorrido con sentido o profundidad no válidos.
const CodigoLinajeNoValido = "RI-LINAJE-NO-VALIDO"

// Transformacion de un enlace de linaje (data-model.md, D-014-1).
type Transformacion string

// Transformaciones. Union es la condición de una unión (JOIN … ON o USING)
// y la combinación de consultas (UNION) cuando la columna pasa sin cambios.
const (
	Proyeccion    Transformacion = "proyeccion"
	Agregacion    Transformacion = "agregacion"
	Conversion    Transformacion = "conversion"
	Filtro        Transformacion = "filtro"
	Union         Transformacion = "union"
	Indeterminado Transformacion = "indeterminado"
)

// prioridad combina transformaciones encadenadas: gana la más fuerte.
func prioridad(t Transformacion) int {
	switch t {
	case Agregacion:
		return 4
	case Conversion:
		return 3
	case Union:
		return 2
	case Indeterminado:
		return 5
	default:
		return 1
	}
}

func combinar(a, b Transformacion) Transformacion {
	if prioridad(b) > prioridad(a) {
		return b
	}
	return a
}

// Linaje es un enlace de Origen (columna u objeto) a Destino. Guarda
// referencias y el tipo de transformación, nunca el texto de expresiones,
// filtros ni condiciones (RF-057, RF-058).
type Linaje struct {
	Origen         string         `json:"origen"`
	Destino        string         `json:"destino"`
	Transformacion Transformacion `json:"transformacion"`
}

// objetoDe devuelve el objeto al que pertenece un ID de columna o de objeto.
func objetoDe(id string) string {
	resto, ok := strings.CutPrefix(id, "columna:")
	if !ok {
		return id
	}
	// columna:<esquema>.<objeto>.<columna> con las partes codificadas: los
	// puntos solo separan.
	objeto, _, ok := strings.CutLast(resto, ".")
	if !ok {
		return id
	}
	return "objeto:" + objeto
}

// claveObjeto identifica el objeto de un ID de objeto o de columna sin su
// categoría, para comparar ambos.
func claveObjeto(id string) string {
	if strings.HasPrefix(id, "columna:") {
		return objetoDe(id)
	}
	_, resto, _ := strings.Cut(id, ":")
	return "objeto:" + resto
}

func ordenarLinaje(ls []Linaje) []Linaje {
	slices.SortFunc(ls, func(a, b Linaje) int {
		return cmp.Compare(a.Origen+"\x00"+a.Destino+"\x00"+string(a.Transformacion), b.Origen+"\x00"+b.Destino+"\x00"+string(b.Transformacion))
	})
	return slices.Compact(ls)
}

// calcularLinaje devuelve el linaje de los objetos importados: columnas de
// vistas y vistas materializadas a partir de su SELECT (D-014-1); el resto
// de dependencias (rutinas, triggers, vistas sin definición legible o no
// analizable) solo a nivel de objeto e inciertas.
func calcularLinaje(f Fuente, objs []Objeto, deps []Dependencia) []Linaje {
	var r []Linaje
	analizadas := map[string]bool{}
	for _, o := range objs {
		if o.Categoria != CategoriaVista && o.Categoria != CategoriaVistaMaterializada {
			continue
		}
		def, ok := f.Definiciones[o.ID]
		if !ok {
			continue
		}
		ls, err := AnalizarVista(f, f.Motor, o, def)
		if err != nil {
			continue
		}
		analizadas[o.ID] = true
		r = append(r, ls...)
	}
	presentes := map[string]bool{}
	for _, o := range objs {
		presentes[o.ID] = true
	}
	for _, d := range deps {
		if analizadas[d.Origen] || !presentes[d.Origen] || !presentes[d.Destino] {
			continue
		}
		r = append(r, Linaje{Origen: d.Destino, Destino: d.Origen, Transformacion: Indeterminado})
	}
	for _, o := range objs {
		if o.Tabla != "" && presentes[o.Tabla] {
			r = append(r, Linaje{Origen: o.Tabla, Destino: o.ID, Transformacion: Indeterminado})
		}
	}
	return ordenarLinaje(r)
}

// NodoLinaje de un recorrido, con su nivel (0 es el origen).
type NodoLinaje struct {
	ID    string
	Nivel int
}

// GrafoLinaje es el resultado de Recorrer.
type GrafoLinaje struct {
	Nodos   []NodoLinaje
	Aristas []Linaje
}

// Recorrer sigue el linaje desde un nodo: ascendente hacia los orígenes,
// descendente hacia lo que deriva de él, o ambos, hasta la profundidad
// indicada (ProfundidadCompleta sin límite). Desde un objeto incluye
// también los enlaces de sus columnas.
func Recorrer(ls []Linaje, origen string, sentido relations.Direccion, profundidad int) (GrafoLinaje, error) {
	if sentido != relations.Ascendente && sentido != relations.Descendente && sentido != relations.Ambas {
		return GrafoLinaje{}, validation.Nuevo(CodigoLinajeNoValido, map[string]string{"campo": "sentido"})
	}
	if profundidad != ProfundidadCompleta && (profundidad < 0 || profundidad > relations.MaxProfundidad) {
		return GrafoLinaje{}, validation.Nuevo(CodigoLinajeNoValido, map[string]string{"campo": "profundidad"})
	}
	nivel := map[string]int{origen: 0}
	frontera := []string{origen}
	if !strings.HasPrefix(origen, "columna:") {
		_, resto, _ := strings.Cut(origen, ":")
		for _, l := range ls {
			for _, id := range []string{l.Origen, l.Destino} {
				if objetoDe(id) == "objeto:"+resto {
					if _, ok := nivel[id]; !ok {
						nivel[id] = 0
						frontera = append(frontera, id)
					}
				}
			}
		}
	}
	var aristas []Linaje
	for n := 1; len(frontera) > 0 && (profundidad == ProfundidadCompleta || n <= profundidad); n++ {
		actual := map[string]bool{}
		for _, id := range frontera {
			actual[id] = true
		}
		var siguiente []string
		for _, l := range ls {
			var otro string
			switch {
			case sentido != relations.Ascendente && actual[l.Origen]:
				otro = l.Destino
			case sentido != relations.Descendente && actual[l.Destino]:
				otro = l.Origen
			default:
				continue
			}
			aristas = append(aristas, l)
			if _, ok := nivel[otro]; !ok {
				nivel[otro] = n
				siguiente = append(siguiente, otro)
			}
		}
		slices.Sort(siguiente)
		frontera = siguiente
	}
	g := GrafoLinaje{Aristas: ordenarLinaje(aristas)}
	for id, n := range nivel {
		g.Nodos = append(g.Nodos, NodoLinaje{ID: id, Nivel: n})
	}
	slices.SortFunc(g.Nodos, func(a, b NodoLinaje) int {
		if c := cmp.Compare(a.Nivel, b.Nivel); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return g, nil
}
