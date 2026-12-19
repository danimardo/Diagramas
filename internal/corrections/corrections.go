// Package corrections compone las correcciones deterministas que proponen los
// adaptadores de lenguaje (004 T014, RF-051). Solo ofrece una corrección con
// una única solución, comprueba su contrato y la compone con otras en un solo
// juego de cambios. No depende de Wails ni de ningún motor.
package corrections

import (
	"slices"
	"sort"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Códigos de 004 (contracts/servicios.md).
const (
	// CodigoYaNoAplicable: la corrección ya no existe o caducó por un cambio de revisión.
	CodigoYaNoAplicable = "COR-YA-NO-APLICABLE"
	// CodigoSolapadas: dos correcciones elegidas modifican el mismo tramo.
	CodigoSolapadas = "COR-CAMBIOS-SOLAPADOS"
)

// Diferencia muestra un cambio de una corrección: lo que hay y lo que habrá.
// Las posiciones son unidades UTF-16 de la revisión base.
type Diferencia struct {
	Desde   int
	Hasta   int
	Antes   string
	Despues string
}

// Propuesta es una corrección válida y no ambigua, con su diferencia.
type Propuesta struct {
	languages.Correccion
	Diferencias []Diferencia
}

// Proponer pide al adaptador las correcciones de los diagnósticos y conserva
// solo las que cumplen el contrato y no tienen alternativas. Dos correcciones
// del mismo diagnóstico que tocan el mismo tramo con resultados distintos son
// interpretaciones de negocio distintas: no se ofrece ninguna y decide la
// persona. El resultado va ordenado por posición.
func Proponer(l languages.Lenguaje, f languages.Fuente, diagnosticos []diagrams.Diagnostico) []Propuesta {
	if l == nil || len(diagnosticos) == 0 {
		return nil
	}
	var validas []languages.Correccion
	ids := map[string]bool{}
	for _, c := range l.Correcciones(f, diagnosticos) {
		if !cumple(c, f, diagnosticos) || ids[c.ID] {
			continue
		}
		ids[c.ID] = true
		validas = append(validas, c)
	}
	validas = quitarAlternativas(validas)
	out := make([]Propuesta, 0, len(validas))
	for _, c := range validas {
		out = append(out, Propuesta{Correccion: c, Diferencias: diferencias(f, c)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := primero(out[i].Cambios), primero(out[j].Cambios); a != b {
			return a < b
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func primero(cs []languages.Cambio) int {
	m := cs[0].Desde
	for _, c := range cs {
		m = min(m, c.Desde)
	}
	return m
}

func cumple(c languages.Correccion, f languages.Fuente, ds []diagrams.Diagnostico) bool {
	if c.ID == "" || len(c.Cambios) == 0 || c.DocumentoID != f.DocumentoID || c.RevisionBase != f.Revision {
		return false
	}
	if !slices.ContainsFunc(ds, func(d diagrams.Diagnostico) bool { return d.Codigo == c.DiagnosticoCodigo }) {
		return false
	}
	orden := slices.Clone(c.Cambios)
	slices.SortFunc(orden, func(a, b languages.Cambio) int { return a.Desde - b.Desde })
	fin := 0
	for _, x := range orden {
		if x.Desde < 0 || x.Hasta < x.Desde || x.Desde < fin || !posicionValida(f.Texto, x.Desde) || !posicionValida(f.Texto, x.Hasta) {
			return false
		}
		fin = x.Hasta
	}
	return true
}

func posicionValida(texto string, pos int) bool {
	_, err := text.BytesDesdeUTF16(texto, pos)
	return err == nil
}

func mismoResultado(a, b languages.Correccion) bool {
	return slices.EqualFunc(ordenados(a.Cambios), ordenados(b.Cambios), func(x, y languages.Cambio) bool { return x == y })
}

func ordenados(cs []languages.Cambio) []languages.Cambio {
	o := slices.Clone(cs)
	slices.SortFunc(o, func(a, b languages.Cambio) int { return a.Desde - b.Desde })
	return o
}

// rozan indica si dos juegos de cambios tocan el mismo tramo; una inserción
// en el extremo de otro cambio también compite por ese punto.
func rozan(a, b []languages.Cambio) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Desde <= y.Hasta && y.Desde <= x.Hasta {
				return true
			}
		}
	}
	return false
}

func quitarAlternativas(cs []languages.Correccion) []languages.Correccion {
	var unicas []languages.Correccion
	for _, c := range cs {
		if !slices.ContainsFunc(unicas, func(u languages.Correccion) bool {
			return u.DiagnosticoCodigo == c.DiagnosticoCodigo && mismoResultado(u, c)
		}) {
			unicas = append(unicas, c)
		}
	}
	descartar := make([]bool, len(unicas))
	for i := range unicas {
		for j := i + 1; j < len(unicas); j++ {
			if unicas[i].DiagnosticoCodigo == unicas[j].DiagnosticoCodigo && rozan(unicas[i].Cambios, unicas[j].Cambios) {
				descartar[i], descartar[j] = true, true
			}
		}
	}
	var out []languages.Correccion
	for i, c := range unicas {
		if !descartar[i] {
			out = append(out, c)
		}
	}
	return out
}

func diferencias(f languages.Fuente, c languages.Correccion) []Diferencia {
	out := make([]Diferencia, 0, len(c.Cambios))
	for _, x := range ordenados(c.Cambios) {
		d, _ := text.BytesDesdeUTF16(f.Texto, x.Desde)
		h, _ := text.BytesDesdeUTF16(f.Texto, x.Hasta)
		out = append(out, Diferencia{Desde: x.Desde, Hasta: x.Hasta, Antes: f.Texto[d:h], Despues: x.Texto})
	}
	return out
}

// Componer reúne los cambios de las correcciones elegidas en un solo juego,
// ordenado de atrás hacia delante para aplicarlo en secuencia sin recalcular
// posiciones: es un único paso de deshacer. Falla con COR-YA-NO-APLICABLE si
// alguna no existe o si la revisión actual ya no es su base, y con
// COR-CAMBIOS-SOLAPADOS si dos elegidas se pisan. No cambia nada si falla.
func Componer(propuestas []Propuesta, ids []string, revisionActual int64) ([]languages.Cambio, error) {
	if len(ids) == 0 {
		return nil, validation.Nuevo(CodigoYaNoAplicable, nil)
	}
	var cambios []languages.Cambio
	vistos := map[string]bool{}
	for _, id := range ids {
		if vistos[id] {
			continue
		}
		vistos[id] = true
		i := slices.IndexFunc(propuestas, func(p Propuesta) bool { return p.ID == id })
		if i < 0 || propuestas[i].RevisionBase != revisionActual {
			return nil, validation.Nuevo(CodigoYaNoAplicable, nil)
		}
		cambios = append(cambios, propuestas[i].Cambios...)
	}
	slices.SortFunc(cambios, func(a, b languages.Cambio) int { return b.Desde - a.Desde })
	for i := 1; i < len(cambios); i++ {
		if cambios[i].Hasta > cambios[i-1].Desde || (cambios[i].Desde == cambios[i-1].Desde && cambios[i].Hasta == cambios[i-1].Hasta) {
			return nil, validation.Nuevo(CodigoSolapadas, nil)
		}
	}
	return cambios, nil
}
