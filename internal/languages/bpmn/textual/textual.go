// Package textual analiza y emite la sintaxis textual de BPMN de Diagrams
// v0.0.4 (PAR-007, T010). Sigue la semántica de `src/lib/bpmn/parse.ts` de la
// versión etiquetada (093a4f9), contrastada en specs/008-bpmn/research.md
// (R-002):
//
//   - una línea `lane <nombre>` abre un carril; los nodos siguientes son suyos;
//   - `<tipo> <id> [etiqueta]` declara un nodo; los tipos son start, end, task,
//     user, service, script, xor, and y event, sin distinguir mayúsculas;
//   - `<origen> -> <destino> [: etiqueta]` es un flujo; un extremo no
//     declarado se crea como tarea sin carril y una declaración posterior le
//     cambia tipo, etiqueta y carril;
//   - las líneas vacías y las que empiezan por `#` o `//` se ignoran.
//
// A diferencia de la referencia, que solo informa de la primera línea no
// reconocida, se informa de todas, cada una con su rango; y una rama sin
// destino (`a -> : etiqueta`) tiene su propio motivo. Los rangos son unidades
// UTF-16 sobre la fuente. No depende de ningún motor.
package textual

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Tipos de nodo de la referencia (src/lib/bpmn/types.ts:4-11,46-53).
var Tipos = []string{"start", "end", "task", "user", "service", "script", "xor", "and", "event"}

// Rango en unidades UTF-16, [Desde, Hasta).
type Rango struct {
	Desde, Hasta int
}

// Nodo de la sintaxis textual.
type Nodo struct {
	ID       string
	Tipo     string
	Etiqueta string
	// Carril al que pertenece si EnCarril.
	Carril   string
	EnCarril bool
	// Declarado indica que tiene línea propia; si no, lo creó un flujo.
	Declarado bool
	// Rango de su última declaración, o del extremo del flujo que lo creó.
	Rango   Rango
	RangoID Rango
}

// Flujo entre dos nodos.
type Flujo struct {
	Origen, Destino string
	Etiqueta        string
	ConEtiqueta     bool
	Rango           Rango
	RangoOrigen     Rango
	RangoDestino    Rango
}

// Carril en orden de declaración.
type Carril struct {
	Nombre string
	Rango  Rango
}

// Motivo de un error.
type Motivo string

// Motivos.
const (
	MotivoLinea      Motivo = "linea"
	MotivoSinDestino Motivo = "sin-destino"
)

// Error de una línea.
type Error struct {
	Motivo Motivo
	Linea  int
	Rango  Rango
}

// Documento analizado.
type Documento struct {
	Nodos    []Nodo
	Flujos   []Flujo
	Carriles []Carril
	Errores  []Error
}

// Nodo busca un nodo por identificador.
func (d *Documento) Nodo(id string) (Nodo, bool) {
	for _, n := range d.Nodos {
		if n.ID == id {
			return n, true
		}
	}
	return Nodo{}, false
}

// espacio es la clase \s de JavaScript, que usa la referencia.
const espacio = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var (
	reCarril     = regexp.MustCompile(`(?i)^lane` + espacio + `+(.+)$`)
	reFlujo      = regexp.MustCompile(`^([A-Za-z_][\w-]*)` + espacio + `*->` + espacio + `*([A-Za-z_][\w-]*)` + espacio + `*(?::` + espacio + `*(.+))?$`)
	reSinDestino = regexp.MustCompile(`^([A-Za-z_][\w-]*)` + espacio + `*->` + espacio + `*(?::` + espacio + `*(.+))?$`)
	reNodo       = regexp.MustCompile(`(?i)^([a-z]+)` + espacio + `+([A-Za-z_][\w-]*)` + espacio + `*(.*)$`)
	reID         = regexp.MustCompile(`^[A-Za-z_][\w-]*$`)
)

func esEspacio(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// recortar es trim() de JavaScript.
func recortar(s string) string { return strings.TrimFunc(s, esEspacio) }

// unquote quita las comillas dobles o simples que rodean el texto.
func unquote(s string) string {
	t := recortar(s)
	if len(t) >= 2 && ((t[0] == '"' && t[len(t)-1] == '"') || (t[0] == '\'' && t[len(t)-1] == '\'')) {
		return t[1 : len(t)-1]
	}
	return t
}

func u16(s string) int {
	n := 0
	for _, r := range s {
		if r == utf8.RuneError {
			n++
		} else {
			n += utf16.RuneLen(r)
		}
	}
	return n
}

// Analizar lee la fuente completa. Nunca falla: lo que no reconoce queda en
// Errores.
func Analizar(fuente string) *Documento {
	d := &Documento{}
	indice := map[string]int{}
	carril, enCarril := "", false
	base := 0 // posición UTF-16 del inicio de la línea
	for n, linea := range strings.Split(fuente, "\n") {
		// Desplazamientos UTF-16 del contenido recortado dentro de la línea.
		izq := strings.TrimLeftFunc(linea, esEspacio)
		l := recortar(linea)
		ini := base + u16(linea[:len(linea)-len(izq)])
		rango := Rango{ini, ini + u16(l)}
		sub := func(i, j int) Rango { return Rango{ini + u16(l[:i]), ini + u16(l[:j])} }
		base += u16(linea) + 1
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "//") {
			continue
		}
		asegurar := func(id string, r Rango) {
			if _, ok := indice[id]; ok {
				return
			}
			indice[id] = len(d.Nodos)
			d.Nodos = append(d.Nodos, Nodo{ID: id, Tipo: "task", Etiqueta: id, Rango: r, RangoID: r})
		}
		if m := reCarril.FindStringSubmatch(l); m != nil {
			carril, enCarril = unquote(m[1]), true
			if !slices.ContainsFunc(d.Carriles, func(c Carril) bool { return c.Nombre == carril }) {
				d.Carriles = append(d.Carriles, Carril{Nombre: carril, Rango: rango})
			}
			continue
		}
		if m := reFlujo.FindStringSubmatchIndex(l); m != nil {
			f := Flujo{Origen: l[m[2]:m[3]], Destino: l[m[4]:m[5]], Rango: rango, RangoOrigen: sub(m[2], m[3]), RangoDestino: sub(m[4], m[5])}
			if m[6] >= 0 {
				f.Etiqueta, f.ConEtiqueta = unquote(l[m[6]:m[7]]), true
			}
			asegurar(f.Origen, f.RangoOrigen)
			asegurar(f.Destino, f.RangoDestino)
			d.Flujos = append(d.Flujos, f)
			continue
		}
		if m := reNodo.FindStringSubmatchIndex(l); m != nil {
			tipo := strings.ToLower(l[m[2]:m[3]])
			if slices.Contains(Tipos, tipo) {
				id := l[m[4]:m[5]]
				etiqueta := id
				if resto := l[m[6]:m[7]]; resto != "" {
					etiqueta = unquote(resto)
				}
				nodo := Nodo{ID: id, Tipo: tipo, Etiqueta: etiqueta, Carril: carril, EnCarril: enCarril, Declarado: true, Rango: rango, RangoID: sub(m[4], m[5])}
				if i, ok := indice[id]; ok {
					d.Nodos[i] = nodo
				} else {
					indice[id] = len(d.Nodos)
					d.Nodos = append(d.Nodos, nodo)
				}
				continue
			}
		}
		motivo := MotivoLinea
		if reSinDestino.MatchString(l) {
			motivo = MotivoSinDestino
		}
		d.Errores = append(d.Errores, Error{Motivo: motivo, Linea: n + 1, Rango: rango})
	}
	return d
}

// ErrNoEmitible indica un documento que la sintaxis no puede representar.
var ErrNoEmitible = errors.New("textual: documento no representable")

func etiquetaValida(s string) bool {
	return !strings.ContainsAny(s, "\n\r")
}

// Emitir escribe el documento en forma canónica: primero los nodos sin
// carril, después cada carril con sus nodos en orden de declaración y al
// final los flujos. Analizar(Emitir(d)) es equivalente a d (Equivalentes).
func Emitir(d *Documento) (string, error) {
	var b strings.Builder
	nodo := func(n Nodo, sangria string) error {
		if !reID.MatchString(n.ID) || !slices.Contains(Tipos, strings.ToLower(n.Tipo)) || !etiquetaValida(n.Etiqueta) {
			return ErrNoEmitible
		}
		b.WriteString(sangria + strings.ToLower(n.Tipo) + " " + n.ID + " \"" + n.Etiqueta + "\"\n")
		return nil
	}
	for _, n := range d.Nodos {
		if n.EnCarril {
			continue
		}
		if err := nodo(n, ""); err != nil {
			return "", err
		}
	}
	carriles := slices.Clone(d.Carriles)
	for _, n := range d.Nodos {
		if n.EnCarril && !slices.ContainsFunc(carriles, func(c Carril) bool { return c.Nombre == n.Carril }) {
			carriles = append(carriles, Carril{Nombre: n.Carril})
		}
	}
	for _, c := range carriles {
		if !etiquetaValida(c.Nombre) {
			return "", ErrNoEmitible
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString("lane \"" + c.Nombre + "\"\n")
		for _, n := range d.Nodos {
			if n.EnCarril && n.Carril == c.Nombre {
				if err := nodo(n, "  "); err != nil {
					return "", err
				}
			}
		}
	}
	if len(d.Flujos) > 0 && b.Len() > 0 {
		b.WriteString("\n")
	}
	for _, f := range d.Flujos {
		if !reID.MatchString(f.Origen) || !reID.MatchString(f.Destino) || !etiquetaValida(f.Etiqueta) {
			return "", ErrNoEmitible
		}
		flecha := " -> "
		if strings.EqualFold(f.Origen, "lane") {
			// «lane -> b» se leería como un carril.
			flecha = "-> "
		}
		b.WriteString(f.Origen + flecha + f.Destino)
		if f.ConEtiqueta {
			b.WriteString(" : \"" + f.Etiqueta + "\"")
		}
		b.WriteString("\n")
	}
	return b.String(), nil
}

// Equivalentes compara dos documentos por su significado: carriles en orden,
// nodos por identificador (tipo, etiqueta y carril) y flujos en orden. No
// compara rangos ni si un nodo se declaró o lo creó un flujo.
func Equivalentes(a, b *Documento) bool {
	if len(a.Nodos) != len(b.Nodos) || len(a.Flujos) != len(b.Flujos) || !slices.EqualFunc(a.Carriles, b.Carriles, func(x, y Carril) bool { return x.Nombre == y.Nombre }) {
		return false
	}
	for _, n := range a.Nodos {
		m, ok := b.Nodo(n.ID)
		if !ok || m.Tipo != n.Tipo || m.Etiqueta != n.Etiqueta || m.EnCarril != n.EnCarril || (n.EnCarril && m.Carril != n.Carril) {
			return false
		}
	}
	return slices.EqualFunc(a.Flujos, b.Flujos, func(x, y Flujo) bool {
		return x.Origen == y.Origen && x.Destino == y.Destino && x.ConEtiqueta == y.ConEtiqueta && x.Etiqueta == y.Etiqueta
	})
}
