// Package styles resuelve el estilo efectivo de cada elemento del lienzo y
// valida el contraste de los colores libres (RF-043, RF-044; 005 R-004).
//
// Es lógica pura, sin Wails ni E/S. La precedencia, de mayor a menor, es:
// ajuste manual de la vista, ajuste manual del modelo, regla condicional (la
// de menor Orden que coincide), estilo reutilizable del elemento, valor del
// tipo y tema. Cada propiedad se resuelve por separado y devuelve su origen,
// que el inspector muestra (UI-DEC-010). Los estilos nunca se escriben en la
// fuente.
package styles

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"diagramas/internal/validation"
)

// Origen indica de qué capa procede el valor resuelto de una propiedad.
type Origen string

// Capas de la precedencia, de mayor a menor.
const (
	OrigenVista  Origen = "vista"
	OrigenManual Origen = "manual"
	OrigenRegla  Origen = "regla"
	OrigenEstilo Origen = "estilo"
	OrigenTipo   Origen = "tipo"
	OrigenTema   Origen = "tema"
)

// Campos por los que una regla condicional puede comparar.
const (
	CampoTipo      = "tipo"
	CampoEsquema   = "esquema"
	CampoEtiqueta  = "etiqueta"
	CampoPropiedad = "propiedad"
	// CampoNombre coincide si el nombre del elemento contiene el valor, sin
	// distinguir mayúsculas (RF-044a).
	CampoNombre = "nombre"
)

// Códigos de error estables.
const (
	CodigoColorSinContraste = "CMP-COLOR-SIN-CONTRASTE"
	CodigoColorInvalido     = "CMP-COLOR-INVALIDO"
)

// PrefijoToken marca un valor que es un token de categoría del sistema de
// diseño, que no se valida: sus tonos ya cumplen el contraste (DS-002).
const PrefijoToken = "token:"

// ContrasteMinimo es la relación mínima de un color libre sobre el lienzo en
// ambos temas (RF-043).
const ContrasteMinimo = 3.0

// Ajuste es un valor fijado a mano para una propiedad (AjusteEstilo).
type Ajuste struct {
	Propiedad string
	Valor     string
}

// Condicion es el criterio de una regla. Para CampoPropiedad, Nombre es la
// propiedad del elemento que se compara con Valor.
type Condicion struct {
	Campo  string
	Nombre string
	Valor  string
}

// Regla es una regla condicional. Estilo es el identificador de un Estilo
// reutilizable cuyas propiedades aplica. Gana la de menor Orden que coincida.
type Regla struct {
	Orden     int
	Condicion Condicion
	Estilo    string
}

// Estilo es un estilo reutilizable (EstiloReutilizable).
type Estilo struct {
	ID          string
	Nombre      string
	Propiedades map[string]string
}

// Contexto agrupa las capas compartidas por todos los elementos.
type Contexto struct {
	Reglas  []Regla
	Estilos map[string]Estilo
	PorTipo map[string]map[string]string
	Tema    map[string]string
}

// Elemento es lo que se resuelve. Estilo es el estilo reutilizable asignado;
// Manual y Vista son los ajustes del modelo y de la vista guardada.
type Elemento struct {
	ID          string
	Tipo        string
	Esquema     string
	Etiqueta    string
	Nombre      string
	Propiedades map[string]string
	Estilo      string
	Manual      map[string]string
	Vista       map[string]string
}

// ValorResuelto es el valor efectivo de una propiedad y su origen.
// Referencia es el estilo (regla y estilo), el tipo (tipo) o vacía.
type ValorResuelto struct {
	Propiedad  string
	Valor      string
	Origen     Origen
	Referencia string
}

// Resolver devuelve el valor efectivo de todas las propiedades definidas en
// alguna capa, ordenado por propiedad. No modifica sus argumentos.
func Resolver(ctx Contexto, el Elemento) []ValorResuelto {
	// Capas en orden de precedencia decreciente.
	type capa struct {
		origen Origen
		ref    string
		props  map[string]string
	}
	capas := []capa{
		{OrigenVista, "", el.Vista},
		{OrigenManual, "", el.Manual},
	}
	if id, ok := reglaGanadora(ctx, el); ok {
		capas = append(capas, capa{OrigenRegla, id, ctx.Estilos[id].Propiedades})
	}
	if e, ok := ctx.Estilos[el.Estilo]; ok && el.Estilo != "" {
		capas = append(capas, capa{OrigenEstilo, e.ID, e.Propiedades})
	}
	capas = append(capas,
		capa{OrigenTipo, el.Tipo, ctx.PorTipo[el.Tipo]},
		capa{OrigenTema, "", ctx.Tema},
	)

	resueltos := map[string]ValorResuelto{}
	for _, c := range capas {
		for prop, valor := range c.props {
			if _, hecho := resueltos[prop]; !hecho && ValorSeguro(prop, valor) {
				resueltos[prop] = ValorResuelto{Propiedad: prop, Valor: valor, Origen: c.origen, Referencia: c.ref}
			}
		}
	}
	salida := make([]ValorResuelto, 0, len(resueltos))
	for _, v := range resueltos {
		salida = append(salida, v)
	}
	sort.Slice(salida, func(i, j int) bool { return salida[i].Propiedad < salida[j].Propiedad })
	return salida
}

// reglaGanadora devuelve el estilo de la primera regla, por Orden, que
// coincide con el elemento y cuyo estilo existe.
func reglaGanadora(ctx Contexto, el Elemento) (string, bool) {
	reglas := slices.Clone(ctx.Reglas)
	sort.SliceStable(reglas, func(i, j int) bool { return reglas[i].Orden < reglas[j].Orden })
	for _, r := range reglas {
		if !coincide(r.Condicion, el) {
			continue
		}
		if _, ok := ctx.Estilos[r.Estilo]; ok {
			return r.Estilo, true
		}
	}
	return "", false
}

func coincide(c Condicion, el Elemento) bool {
	switch c.Campo {
	case CampoTipo:
		return el.Tipo == c.Valor
	case CampoEsquema:
		return el.Esquema == c.Valor
	case CampoEtiqueta:
		return el.Etiqueta == c.Valor
	case CampoNombre:
		return c.Valor != "" && strings.Contains(strings.ToLower(el.Nombre), strings.ToLower(c.Valor))
	case CampoPropiedad:
		v, ok := el.Propiedades[c.Nombre]
		return ok && v == c.Valor
	}
	return false
}

// ValidarAjuste comprueba un ajuste. Un token o un valor que no es color se
// aceptan; un color libre (#RGB o #RRGGBB) debe tener al menos 3:1 sobre el
// lienzo de ambos temas.
func ValidarAjuste(a Ajuste) error {
	v := strings.TrimSpace(a.Valor)
	if !strings.HasPrefix(v, "#") {
		return nil
	}
	rgb, ok := parsearColor(v)
	if !ok {
		return validation.Nuevo(CodigoColorInvalido, map[string]string{"propiedad": a.Propiedad})
	}
	tk, err := CargarTokens()
	if err != nil {
		return err
	}
	// Orden estable de los temas para que el primer error sea reproducible.
	for _, tema := range []string{"claro", "oscuro"} {
		l, _ := parsearColor(tk.Temas[tema].Lienzo)
		if r := relacion(rgb, l); r < ContrasteMinimo {
			return validation.Nuevo(CodigoColorSinContraste, map[string]string{
				"propiedad": a.Propiedad,
				"tema":      tema,
				"relacion":  strconv.FormatFloat(math.Floor(r*100)/100, 'f', 2, 64),
				"minimo":    "3",
			})
		}
	}
	return nil
}

// ValidarEstilo valida todas las propiedades de un estilo reutilizable, en
// orden alfabético para que el primer error sea estable.
func ValidarEstilo(e Estilo) error {
	props := make([]string, 0, len(e.Propiedades))
	for p := range e.Propiedades {
		props = append(props, p)
	}
	sort.Strings(props)
	for _, p := range props {
		if err := ValidarAjuste(Ajuste{Propiedad: p, Valor: e.Propiedades[p]}); err != nil {
			return err
		}
	}
	return nil
}

func parsearColor(s string) ([3]uint8, bool) {
	h := strings.TrimPrefix(s, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return [3]uint8{}, false
	}
	var rgb [3]uint8
	for i := range rgb {
		n, err := strconv.ParseUint(h[2*i:2*i+2], 16, 8)
		if err != nil {
			return [3]uint8{}, false
		}
		rgb[i] = uint8(n)
	}
	return rgb, true
}

// luminancia es la luminancia relativa de WCAG 2.x.
func luminancia(c [3]uint8) float64 {
	canal := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(c[0]) + 0.7152*canal(c[1]) + 0.0722*canal(c[2])
}

func relacion(a, b [3]uint8) float64 {
	la, lb := luminancia(a), luminancia(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}
