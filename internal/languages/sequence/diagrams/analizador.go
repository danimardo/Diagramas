// Package diagrams analiza y emite la sintaxis de secuencias de Diagrams
// v0.0.4 (HALL-001, research.md R-007): un subconjunto de Mermaid con
// cabecera opcional y comentarios // y #.
package diagrams

import (
	"regexp"
	"strings"

	dg "diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
)

// flecha de v0.0.4 (parse.ts:10-17), de la más larga a la más corta.
type flecha struct {
	token string
	trazo sequence.Trazo
	punta sequence.Punta
}

var flechas = []flecha{
	{"-->>", sequence.TrazoDiscontinuo, sequence.PuntaLlena},
	{"--x", sequence.TrazoDiscontinuo, sequence.PuntaCruz},
	{"-->", sequence.TrazoDiscontinuo, sequence.PuntaAbierta},
	{"->>", sequence.TrazoContinuo, sequence.PuntaLlena},
	{"-x", sequence.TrazoContinuo, sequence.PuntaCruz},
	{"->", sequence.TrazoContinuo, sequence.PuntaAbierta},
}

var fragmentos = []sequence.TipoFragmento{
	sequence.FragmentoLoop, sequence.FragmentoAlt, sequence.FragmentoOpt,
	sequence.FragmentoPar, sequence.FragmentoCritical, sequence.FragmentoBreak,
}

var (
	reCabecera = regexp.MustCompile(`(?i)^sequenceDiagram\b`)
	reDecl     = regexp.MustCompile(`(?i)^(participant|actor)\s+(.+)$`)
	reAs       = regexp.MustCompile(`(?i)^(.+?)\s+as\s+(.+)$`)
	reNota     = regexp.MustCompile(`(?i)^note\s+(over|left of|right of)\s+(.+)$`)
	reFin      = regexp.MustCompile(`(?i)^end$`)
)

// Analizar interpreta una fuente de Diagrams. Nunca devuelve una secuencia
// nil: las líneas no reconocidas reciben un diagnóstico y el resto se
// interpreta (parse.ts:123).
func Analizar(fuente string) sequence.Resultado {
	c := sequence.NuevoConstructor(sequence.SintaxisDiagrams, fuente)
	for _, l := range sequence.Lineas(fuente) {
		linea(c, l)
	}
	return c.Terminar()
}

func linea(c *sequence.Constructor, l sequence.Linea) {
	t := l.Texto
	switch {
	case t == "":
		return
	case strings.HasPrefix(t, "//"):
		c.Agregar(&sequence.Comentario{Texto: strings.TrimSpace(t[2:]), Pos: l.Pos()})
		return
	case strings.HasPrefix(t, "#"):
		c.Agregar(&sequence.Comentario{Texto: strings.TrimSpace(t[1:]), Pos: l.Pos()})
		return
	case reCabecera.MatchString(t):
		return
	}
	if m := reDecl.FindStringSubmatch(t); m != nil {
		declarar(c, l, m[1], m[2])
		return
	}
	msg := mensaje(t)
	if !msg.ok {
		if resto, ok := sequence.PalabraClave(t, "activate"); ok && resto != "" {
			c.Agregar(&sequence.Orden{Participante: resto, Activar: true, Pos: l.Pos()})
			return
		}
		if resto, ok := sequence.PalabraClave(t, "deactivate"); ok && resto != "" {
			c.Agregar(&sequence.Orden{Participante: resto, Pos: l.Pos()})
			return
		}
	}
	if m := reNota.FindStringSubmatch(t); m != nil {
		nota(c, l, m[1], m[2])
		return
	}
	if !msg.ok {
		for _, kw := range fragmentos {
			if resto, ok := prefijo(t, string(kw)); ok {
				c.Abrir(&sequence.Fragmento{Tipo: kw, Condicion: resto, Pos: l.Pos()})
				return
			}
		}
	}
	if resto, ok := prefijo(t, "else"); ok {
		if !c.Rama(&sequence.Rama{Condicion: resto, Pos: l.Pos()}) {
			c.Diagnostico(sequence.CodigoRamaSinBloque, dg.Advertencia, dg.Semantica, l.Pos(), nil)
		}
		return
	}
	if reFin.MatchString(t) {
		if !c.Cerrar() {
			c.Diagnostico(sequence.CodigoFinSinBloque, dg.Advertencia, dg.Semantica, l.Pos(), nil)
		}
		return
	}
	if msg.ok {
		msg.m.Pos = l.Pos()
		c.Agregar(msg.m)
		return
	}
	c.NoReconocida(l)
}

// prefijo reproduce /^(kw)\b(.*)$/i de parse.ts:92 y :102.
func prefijo(t, kw string) (string, bool) {
	if len(t) < len(kw) || !strings.EqualFold(t[:len(kw)], kw) {
		return "", false
	}
	if len(t) > len(kw) && esPalabra(t[len(kw)]) {
		return "", false
	}
	return strings.TrimSpace(t[len(kw):]), true
}

func esPalabra(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func declarar(c *sequence.Constructor, l sequence.Linea, clase, resto string) {
	alias, etiqueta := strings.TrimSpace(resto), ""
	if m := reAs.FindStringSubmatch(resto); m != nil {
		alias, etiqueta = strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
	}
	p := c.S.Participante(alias)
	if p == nil {
		p = c.S.Asegurar(alias, l.Pos())
		p.Explicito = true
		if strings.EqualFold(clase, "actor") {
			p.Tipo = sequence.ParticipanteActor
		}
	}
	if etiqueta != "" && etiqueta != alias {
		p.Etiqueta = etiqueta
	}
}

func nota(c *sequence.Constructor, l sequence.Linea, pos, resto string) {
	destinos, texto, _ := strings.Cut(resto, ":")
	n := &sequence.Nota{Participantes: sequence.SepararLista(destinos), Texto: strings.ReplaceAll(strings.TrimSpace(texto), `\n`, "\n"), Pos: l.Pos()}
	switch strings.ToLower(pos) {
	case "over":
		n.Posicion = sequence.NotaSobre
	case "left of":
		n.Posicion = sequence.NotaIzquierda
	default:
		n.Posicion = sequence.NotaDerecha
	}
	c.Agregar(n)
}

type resultadoMensaje struct {
	m  *sequence.Mensaje
	ok bool
}

// mensaje reproduce parseMessage (parse.ts:130-160): gana la flecha más a
// la izquierda y, a igualdad, la más larga.
func mensaje(t string) resultadoMensaje {
	mejor, idx := flecha{}, -1
	for _, f := range flechas {
		i := strings.Index(t, f.token)
		if i <= 0 {
			continue
		}
		if idx < 0 || i < idx {
			mejor, idx = f, i
		}
	}
	if idx < 0 {
		return resultadoMensaje{}
	}
	origen := strings.TrimSpace(t[:idx])
	resto := t[idx+len(mejor.token):]
	m := &sequence.Mensaje{Origen: origen, Trazo: mejor.trazo, Punta: mejor.punta, Tipo: sequence.TipoDe(mejor.trazo, mejor.punta)}
	switch {
	case strings.HasPrefix(resto, "+"):
		m.Activa, resto = true, resto[1:]
	case strings.HasPrefix(resto, "-"):
		m.Desactiva, resto = true, resto[1:]
	}
	destino, texto, _ := strings.Cut(resto, ":")
	m.Destino, m.Texto = strings.TrimSpace(destino), strings.TrimSpace(texto)
	if m.Origen == "" || m.Destino == "" {
		return resultadoMensaje{}
	}
	return resultadoMensaje{m: m, ok: true}
}
