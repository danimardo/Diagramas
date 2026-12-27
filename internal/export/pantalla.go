package export

// Lo que la persona guardó en el complemento (011 RF-042c): posiciones,
// tamaños y estilos, aplicados a la escena como lo hace el lienzo de 005.

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/projects"
	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

// CodigoVisualNoValido: el complemento o los estilos del proyecto no se pueden
// leer; la exportación sigue con la colocación automática.
const CodigoVisualNoValido = "CMP-ILEGIBLE"

const (
	claveVisual = "$visual"
	// Los mismos topes que la interfaz (005 VAL-003).
	maxEstilos          = 256
	ordenReglasProyecto = 1 << 20
)

// ElementoVisual es lo guardado de un elemento.
type ElementoVisual struct {
	X, Y, Ancho, Alto *float64
	Estilo            string
	Manual            map[string]string
}

// Visual es el complemento de un documento con sus estilos y reglas.
type Visual struct {
	Elementos map[string]ElementoVisual
	Estilos   styles.Contexto
}

// EstiloNodo son los valores propios de un nodo («token:…» o «#…»), como los
// traduce la pantalla (features/lienzo/estilo.ts). Vacío: el del tema.
type EstiloNodo struct {
	Relleno, Borde, Texto, Acento, Cabecera string
	// TintaClara y TintaOscura se leen sobre un fondo propio (005 RF-154a).
	TintaClara, TintaOscura string
	Grosor                  float64
}

type estiloArchivo struct {
	ID          string            `json:"id"`
	Nombre      string            `json:"nombre"`
	Propiedades map[string]string `json:"propiedades"`
}

type reglaArchivo struct {
	Orden  int    `json:"orden"`
	Campo  string `json:"campo"`
	Nombre string `json:"nombre"`
	Valor  string `json:"valor"`
	Estilo string `json:"estilo"`
}

func visualNoValido() error { return validation.Nuevo(CodigoVisualNoValido, nil) }

func (v *Visual) anadir(estilos []estiloArchivo, reglas []reglaArchivo) {
	if v.Estilos.Estilos == nil {
		v.Estilos.Estilos = map[string]styles.Estilo{}
	}
	for _, s := range estilos {
		v.Estilos.Estilos[s.ID] = styles.Estilo{ID: s.ID, Nombre: s.Nombre, Propiedades: s.Propiedades}
	}
	for _, r := range reglas {
		v.Estilos.Reglas = append(v.Estilos.Reglas, styles.Regla{Orden: r.Orden, Estilo: r.Estilo,
			Condicion: styles.Condicion{Campo: r.Campo, Nombre: r.Nombre, Valor: r.Valor}})
	}
}

// LeerVisual lee el complemento de un documento (005, contracts).
func LeerVisual(datos []byte) (Visual, error) {
	v := Visual{Elementos: map[string]ElementoVisual{}}
	c, err := projects.LeerComplemento(datos)
	if err != nil {
		return v, visualNoValido()
	}
	for id, p := range c.Posiciones {
		v.Elementos[id] = ElementoVisual{X: new(p.X), Y: new(p.Y)}
	}
	for id, crudo := range c.Estilos {
		if id == claveVisual {
			var x struct {
				Reglas  []reglaArchivo  `json:"reglas"`
				Estilos []estiloArchivo `json:"estilos"`
			}
			if json.Unmarshal(crudo, &x) != nil {
				return v, visualNoValido()
			}
			v.anadir(x.Estilos, x.Reglas)
			continue
		}
		var x struct {
			Ancho  *float64          `json:"ancho"`
			Alto   *float64          `json:"alto"`
			Estilo string            `json:"estilo"`
			Manual map[string]string `json:"manual"`
		}
		if json.Unmarshal(crudo, &x) != nil {
			return v, visualNoValido()
		}
		el := v.Elementos[id]
		el.Ancho, el.Alto, el.Estilo, el.Manual = x.Ancho, x.Alto, x.Estilo, x.Manual
		v.Elementos[id] = el
	}
	return v, nil
}

// AnadirEstilosProyecto suma estilos/estilos.json. Las reglas del documento
// preceden a las del proyecto y un estilo del proyecto sustituye al del mismo
// identificador, como en la interfaz (005 RF-043a).
func (v *Visual) AnadirEstilosProyecto(datos []byte) error {
	var x struct {
		Formato string          `json:"formato"`
		Version int             `json:"version"`
		Estilos []estiloArchivo `json:"estilos"`
		Reglas  []reglaArchivo  `json:"reglas"`
	}
	if json.Unmarshal(datos, &x) != nil || x.Formato != "diagramas.estilos" || x.Version != 1 ||
		len(x.Estilos) > maxEstilos || len(x.Reglas) > maxEstilos {
		return visualNoValido()
	}
	for i := range x.Reglas {
		x.Reglas[i].Orden = ordenReglasProyecto + i
	}
	v.anadir(x.Estilos, x.Reglas)
	return nil
}

func valida(v *float64) bool { return v != nil && !math.IsNaN(*v) && math.Abs(*v) <= 1e7 }

func estiloDe(vs []styles.ValorResuelto) (EstiloNodo, bool) {
	var e EstiloNodo
	propio := map[string]string{}
	for _, x := range vs {
		if x.Origen == styles.OrigenTema || x.Origen == styles.OrigenTipo {
			continue
		}
		propio[x.Propiedad] = x.Valor
	}
	e.Relleno, e.Borde, e.Texto = propio["relleno"], propio["borde"], propio["texto"]
	e.Acento, e.Cabecera = e.Borde, e.Relleno
	if e.Acento == "" {
		e.Acento = e.Relleno
	}
	e.TintaClara, e.TintaOscura, _ = styles.Tinta(vs)
	if n, err := strconv.ParseFloat(propio["grosor"], 64); err == nil && n > 0 && n <= styles.GrosorMaximo {
		e.Grosor = n
	}
	return e, e != EstiloNodo{}
}

// AplicarVisual devuelve una copia de la escena con lo guardado y los estilos
// propios de cada nodo. v puede ser nil. Las relaciones de un elemento movido
// pierden su recorrido para que se calcule de nuevo.
func AplicarVisual(e diagrams.Escena, v *Visual) (diagrams.Escena, map[diagrams.ID]EstiloNodo) {
	if v == nil {
		return e, nil
	}
	e.Elementos, e.Relaciones = slices.Clone(e.Elementos), slices.Clone(e.Relaciones)
	porID := map[diagrams.ID]diagrams.Elemento{}
	for _, el := range e.Elementos {
		porID[el.ID] = el
	}
	estilos := map[diagrams.ID]EstiloNodo{}
	movidos := map[diagrams.ID]bool{}
	for i := range e.Elementos {
		el := &e.Elementos[i]
		if p, ok := porID[el.Padre]; ok && esTarjeta(p) {
			continue
		}
		x := v.Elementos[string(el.ID)]
		g := el.Geometria
		if valida(x.X) && valida(x.Y) {
			g.X, g.Y = *x.X, *x.Y
		}
		if valida(x.Ancho) && *x.Ancho > 0 {
			g.Ancho = *x.Ancho
		}
		if valida(x.Alto) && *x.Alto > 0 {
			g.Alto = *x.Alto
		}
		movidos[el.ID] = g != el.Geometria
		// El rótulo de fuera acompaña a su símbolo (008 RF-113b).
		if a := el.Geometria; el.Rotulo != nil && movidos[el.ID] {
			el.Rotulo = new(diagrams.Rect{X: el.Rotulo.X + g.X + g.Ancho/2 - a.X - a.Ancho/2, Y: el.Rotulo.Y + g.Y + g.Alto/2 - a.Y - a.Alto/2, Ancho: el.Rotulo.Ancho, Alto: el.Rotulo.Alto})
		}
		el.Geometria = g

		_, nombre, _ := strings.Cut(string(el.ID), ":")
		s := styles.Elemento{ID: string(el.ID), Tipo: el.Tipo, Etiqueta: el.Etiqueta, Nombre: nombre, Estilo: x.Estilo, Manual: x.Manual}
		if el.Etiqueta != "" {
			s.Nombre = el.Etiqueta
		}
		if esq, _, ok := strings.Cut(nombre, "."); ok {
			s.Esquema = esq
		}
		if n, ok := estiloDe(styles.Resolver(v.Estilos, s)); ok {
			estilos[el.ID] = n
		}
	}
	// Las filas acompañan a su tarjeta.
	for i := range e.Elementos {
		el := &e.Elementos[i]
		p, ok := porID[el.Padre]
		if !ok || !esTarjeta(p) {
			continue
		}
		k := slices.IndexFunc(e.Elementos, func(x diagrams.Elemento) bool { return x.ID == p.ID })
		n := e.Elementos[k].Geometria
		el.Geometria.X += n.X - p.Geometria.X
		el.Geometria.Y += n.Y - p.Geometria.Y
		el.Geometria.Ancho = n.Ancho
	}
	nodos := nodosDe(e)
	for i := range e.Relaciones {
		r := &e.Relaciones[i]
		if movidos[nodos[r.Origen]] || movidos[nodos[r.Destino]] {
			r.Puntos, r.Rotulo = nil, nil
		}
	}
	e.Limites = LimitesDibujados(e)
	return e, maps.Clone(estilos)
}

// ConNivel toma las filas de la escena recompuesta con otro nivel de detalle y
// las coloca donde está cada nodo en la escena de pantalla (011 RF-042a):
// cambiar el nivel no mueve ni redimensiona las tarjetas.
func ConNivel(pantalla, nivel diagrams.Escena) diagrams.Escena {
	cajas := cajasDe(pantalla)
	antes := cajasDe(nivel)
	nodos := nodosDe(nivel)
	nivel.Elementos = slices.Clone(nivel.Elementos)
	for i := range nivel.Elementos {
		el := &nivel.Elementos[i]
		n := nodos[el.ID]
		g, ok := cajas[n]
		if !ok {
			continue
		}
		if n == el.ID {
			el.Geometria = g
			continue
		}
		el.Geometria.X += g.X - antes[n].X
		el.Geometria.Y += g.Y - antes[n].Y
		el.Geometria.Ancho = g.Ancho
	}
	nivel.Limites = pantalla.Limites
	return nivel
}
