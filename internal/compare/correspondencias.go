package compare

import (
	"encoding/json"
	"slices"

	"diagramas/internal/validation"
)

// CodigoConjuntoConflicto: la biblioteca y el proyecto modifican de forma
// incompatible la misma correspondencia (RF-062g).
const CodigoConjuntoConflicto = "CMP-CONJUNTO-CONFLICTO"

// Umbrales de confianza (D-015-2).
const (
	UmbralMarcada   = 0.85
	UmbralPropuesta = 0.60
)

// EstadoCorrespondencia de una correspondencia.
type EstadoCorrespondencia string

// Estados.
const (
	EstadoConfirmada EstadoCorrespondencia = "confirmada"
	EstadoPropuesta  EstadoCorrespondencia = "propuesta"
	EstadoPendiente  EstadoCorrespondencia = "pendiente"
)

// Propuesta de una correspondencia según su confianza.
type Propuesta struct {
	// Propuesta indica si se propone. Marcada indica que se propone ya
	// marcada; sin marcar requiere confirmación.
	Propuesta, Marcada bool
	Estado             EstadoCorrespondencia
}

// Proponer aplica los umbrales: desde 0,85 se propone marcada; de 0,60 a
// 0,85 se propone y requiere confirmación; por debajo no se propone.
func Proponer(confianza float64) Propuesta {
	switch {
	case confianza >= UmbralMarcada:
		return Propuesta{true, true, EstadoPropuesta}
	case confianza >= UmbralPropuesta:
		return Propuesta{true, false, EstadoPropuesta}
	}
	return Propuesta{false, false, EstadoPendiente}
}

// Nivel muestra la confianza como texto (UI-DEC-020).
func Nivel(confianza float64) string {
	switch {
	case confianza >= UmbralMarcada:
		return "alta"
	case confianza >= UmbralPropuesta:
		return "media"
	}
	return "baja"
}

// Extremo es un nombre calificado con la huella estructural.
type Extremo struct {
	Nombre string `json:"nombre"`
	Huella string `json:"huella"`
}

// Correspondencia entre dos extremos.
type Correspondencia struct {
	Origen    Extremo               `json:"origen"`
	Destino   Extremo               `json:"destino"`
	Confianza float64               `json:"confianza"`
	Estado    EstadoCorrespondencia `json:"estado"`
}

// Ubicaciones y modos de un conjunto.
const (
	UbicacionProyecto   = "proyecto"
	UbicacionBiblioteca = "biblioteca"
	ModoCopia           = "copia"
	ModoVinculo         = "vinculo"
)

// Conjunto de correspondencias. Nunca guarda credenciales ni datos de conexión.
type Conjunto struct {
	ID               string            `json:"id"`
	Nombre           string            `json:"nombre"`
	Ubicacion        string            `json:"ubicacion"`
	Modo             string            `json:"modo"`
	Version          int               `json:"version"`
	Correspondencias []Correspondencia `json:"correspondencias"`
	Excepciones      []Correspondencia `json:"excepciones,omitempty"`
	// Biblioteca es el conjunto del que procede uno vinculado.
	Biblioteca string `json:"biblioteca,omitempty"`
}

// Efectivas son las correspondencias confirmadas con las excepciones del
// proyecto por encima. Lo pendiente o solo propuesto no se aplica ni cuenta
// como baja.
func (c Conjunto) Efectivas() []Correspondencia {
	var r []Correspondencia
	for _, x := range c.Correspondencias {
		if i := slices.IndexFunc(c.Excepciones, func(e Correspondencia) bool { return e.Origen.Nombre == x.Origen.Nombre }); i >= 0 {
			x = c.Excepciones[i]
		}
		if x.Estado == EstadoConfirmada {
			r = append(r, x)
		}
	}
	for _, e := range c.Excepciones {
		if !slices.ContainsFunc(c.Correspondencias, func(x Correspondencia) bool { return x.Origen.Nombre == e.Origen.Nombre }) && e.Estado == EstadoConfirmada {
			r = append(r, e)
		}
	}
	return r
}

// Excepcionar fija una excepción local sin romper el vínculo (RF-062g).
func (c *Conjunto) Excepcionar(x Correspondencia) {
	if i := slices.IndexFunc(c.Excepciones, func(e Correspondencia) bool { return e.Origen.Nombre == x.Origen.Nombre }); i >= 0 {
		c.Excepciones[i] = x
		return
	}
	c.Excepciones = append(c.Excepciones, x)
}

// Vincular incorpora un conjunto de la biblioteca como vínculo: guarda la
// última combinación aceptada para trabajar sin la biblioteca.
func Vincular(b Conjunto) Conjunto {
	return Conjunto{ID: "v-" + b.ID, Nombre: b.Nombre, Ubicacion: UbicacionProyecto, Modo: ModoVinculo, Version: b.Version,
		Correspondencias: slices.Clone(b.Correspondencias), Biblioteca: b.ID}
}

// Copiar incorpora un conjunto de la biblioteca como copia independiente.
func Copiar(b Conjunto) Conjunto {
	c := Vincular(b)
	c.ID, c.Modo, c.Biblioteca = "c-"+b.ID, ModoCopia, ""
	return c
}

// CambioConjunto es una diferencia entre un vínculo y la biblioteca.
type CambioConjunto struct {
	Origen string
	Actual *Correspondencia
	Nueva  *Correspondencia
	// Conflicto indica que una excepción del proyecto contradice el cambio.
	Conflicto bool
}

// Diferencias muestra lo que cambió en la biblioteca respecto de la última
// combinación aceptada del vínculo.
func Diferencias(p, b Conjunto) []CambioConjunto {
	var r []CambioConjunto
	visto := map[string]bool{}
	for i := range b.Correspondencias {
		n := b.Correspondencias[i]
		visto[n.Origen.Nombre] = true
		j := slices.IndexFunc(p.Correspondencias, func(x Correspondencia) bool { return x.Origen.Nombre == n.Origen.Nombre })
		var act *Correspondencia
		if j >= 0 {
			act = &p.Correspondencias[j]
			if act.Destino == n.Destino && act.Estado == n.Estado {
				continue
			}
		}
		r = append(r, CambioConjunto{Origen: n.Origen.Nombre, Actual: act, Nueva: &n, Conflicto: contradice(p, n)})
	}
	for i := range p.Correspondencias {
		a := p.Correspondencias[i]
		if !visto[a.Origen.Nombre] {
			r = append(r, CambioConjunto{Origen: a.Origen.Nombre, Actual: &a})
		}
	}
	return r
}

func contradice(p Conjunto, n Correspondencia) bool {
	i := slices.IndexFunc(p.Excepciones, func(e Correspondencia) bool { return e.Origen.Nombre == n.Origen.Nombre })
	return i >= 0 && p.Excepciones[i].Destino != n.Destino
}

// Aceptar incorpora cambios de la biblioteca al vínculo. Sin selección
// acepta todos y falla si alguno tiene conflicto con una excepción; con
// selección, elegir un origen en conflicto adopta el valor de la biblioteca
// y descarta la excepción.
func Aceptar(p *Conjunto, b Conjunto, origenes []string) error {
	cs := Diferencias(*p, b)
	sel := cs
	if len(origenes) > 0 {
		sel = nil
		for _, c := range cs {
			if slices.Contains(origenes, c.Origen) {
				sel = append(sel, c)
			}
		}
	} else if slices.ContainsFunc(cs, func(c CambioConjunto) bool { return c.Conflicto }) {
		return validation.Nuevo(CodigoConjuntoConflicto, nil)
	}
	for _, c := range sel {
		i := slices.IndexFunc(p.Correspondencias, func(x Correspondencia) bool { return x.Origen.Nombre == c.Origen })
		switch {
		case c.Nueva == nil && i >= 0:
			p.Correspondencias = slices.Delete(p.Correspondencias, i, i+1)
		case c.Nueva != nil && i >= 0:
			p.Correspondencias[i] = *c.Nueva
		case c.Nueva != nil:
			p.Correspondencias = append(p.Correspondencias, *c.Nueva)
		}
		p.Excepciones = slices.DeleteFunc(p.Excepciones, func(e Correspondencia) bool { return e.Origen.Nombre == c.Origen })
	}
	if len(sel) == len(cs) {
		p.Version = b.Version
	}
	return nil
}

// Publicar lleva una excepción a la biblioteca: acción separada (RF-ACL-068).
func Publicar(b *Conjunto, x Correspondencia) {
	if i := slices.IndexFunc(b.Correspondencias, func(e Correspondencia) bool { return e.Origen.Nombre == x.Origen.Nombre }); i >= 0 {
		b.Correspondencias[i] = x
	} else {
		b.Correspondencias = append(b.Correspondencias, x)
	}
	b.Version++
}

// Exportar serializa un conjunto sin credenciales ni datos de conexión: el
// tipo no los tiene.
func Exportar(c Conjunto) ([]byte, error) { return json.MarshalIndent(c, "", "  ") }

const maxConjunto = 4 << 20

// Importar lee un conjunto y reconoce sus extremos con las huellas actuales
// (nombre → huella). Un extremo con el mismo nombre y otra huella, o ausente,
// deja la correspondencia pendiente y sin aplicar (CA-129).
func Importar(datos []byte, actuales map[string]string) (Conjunto, error) {
	var c Conjunto
	if err := validation.DecodificarEstricto(datos, &c, maxConjunto); err != nil {
		return Conjunto{}, err
	}
	for i, x := range c.Correspondencias {
		ho, oko := actuales[x.Origen.Nombre]
		hd, okd := actuales[x.Destino.Nombre]
		if x.Estado == EstadoConfirmada && (!oko || !okd || ho != x.Origen.Huella || hd != x.Destino.Huella) {
			c.Correspondencias[i].Estado = EstadoPendiente
		}
	}
	c.Ubicacion = UbicacionBiblioteca
	return c, nil
}
