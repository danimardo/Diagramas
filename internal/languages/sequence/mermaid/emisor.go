package mermaid

import (
	"fmt"
	"strings"

	"diagramas/internal/languages/sequence"
)

var tipoMermaid = map[sequence.TipoParticipante]string{
	sequence.ParticipanteBaseDeDatos: "database", sequence.ParticipanteCola: "queue",
	sequence.ParticipanteEntidad: "entity", sequence.ParticipanteLimite: "boundary",
	sequence.ParticipanteControl: "control", sequence.ParticipanteColecciones: "collections",
}

var flechaMermaid = map[[2]string]string{
	{"continuo", "llena"}: "->>", {"discontinuo", "llena"}: "-->>",
	{"continuo", "abierta"}: "-)", {"discontinuo", "abierta"}: "--)",
	{"continuo", "cruz"}: "-x", {"discontinuo", "cruz"}: "--x",
	{"continuo", "ninguna"}: "->", {"discontinuo", "ninguna"}: "-->",
	{"continuo", "doble"}: "<<->>", {"discontinuo", "doble"}: "<<-->>",
}

var ramaMermaid = map[sequence.TipoFragmento]string{
	sequence.FragmentoAlt: "else", sequence.FragmentoPar: "and", sequence.FragmentoCritical: "option",
}

// Emitir escribe la secuencia como sequenceDiagram de mermaid 13.0.0 y
// devuelve las degradaciones y pérdidas (RF-108).
func Emitir(s *sequence.Secuencia) (string, []sequence.Aviso) {
	e := sequence.NuevoEmisor(s, sequence.SintaxisMermaid, sequence.NombreSimple)
	e.AvisarComunes()
	e.AvisarCajasNoContiguas()
	e.Linea(0, "sequenceDiagram")
	if s.Titulo != "" {
		e.Linea(1, "title %s", unaLinea(s.Titulo))
	}
	if s.Numeracion {
		e.Linea(1, "autonumber")
	}
	for i := 0; i < len(s.Participantes); i++ {
		p := s.Participantes[i]
		if c := e.CajaDe(p); c != nil {
			color := ""
			if c.Color != "" && e.MismaSintaxis() {
				color = c.Color + " "
			}
			e.Linea(1, "%s", strings.TrimSpace("box "+color+unaLinea(c.Etiqueta)))
			for j := range c.Participantes {
				declarar(e, s.Participantes[i+j], 2)
			}
			e.Linea(1, "end")
			i += len(c.Participantes) - 1
			continue
		}
		declarar(e, p, 1)
	}
	pasos(e, s.Pasos, 1)
	return e.Texto(), e.Avisos
}

func unaLinea(s string) string { return strings.ReplaceAll(s, "\n", " ") }

func declarar(e *sequence.Emisor, p *sequence.Participante, nivel int) {
	kw, conf := "participant", ""
	if p.Tipo == sequence.ParticipanteActor {
		kw = "actor"
	} else if t, ok := tipoMermaid[p.Tipo]; ok {
		conf = fmt.Sprintf(`@{ "type": %q }`, t)
	}
	linea := kw + " " + e.Nombre(p.Alias) + conf
	if et := e.Etiqueta(p); et != "" {
		linea += " as " + unaLinea(et)
	}
	e.Linea(nivel, "%s", linea)
}

func nombres(e *sequence.Emisor, as []string) string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = e.Nombre(a)
	}
	return strings.Join(out, ",")
}

func pasos(e *sequence.Emisor, ps []sequence.Paso, nivel int) {
	for _, x := range ps {
		switch v := x.(type) {
		case *sequence.Mensaje:
			act := ""
			switch {
			case v.Activa:
				act = "+"
			case v.Desactiva:
				act = "-"
			}
			e.Linea(nivel, "%s%s%s%s: %s", e.Nombre(v.Origen), flechaMermaid[[2]string{string(v.Trazo), string(v.Punta)}], act, e.Nombre(v.Destino), v.Texto)
			if v.Activa && v.Desactiva {
				e.Linea(nivel, "deactivate %s", e.Nombre(v.Origen))
			}
		case *sequence.Orden:
			kw := "deactivate"
			if v.Activar {
				kw = "activate"
			}
			e.Linea(nivel, "%s %s", kw, e.Nombre(v.Participante))
		case *sequence.Nota:
			nota(e, v, nivel)
		case *sequence.Comentario:
			for l := range strings.SplitSeq(v.Texto, "\n") {
				e.Linea(nivel, "%%%% %s", l)
			}
		case *sequence.Divisor:
			e.Avisar(sequence.ConsDivisores, v.Pos, sequence.Perdida, sequence.EfectoDivisorPerdido)
		case *sequence.Retardo:
			e.Avisar(sequence.ConsDivisores, v.Pos, sequence.Perdida, sequence.EfectoRetardoPerdido)
		case *sequence.Fragmento:
			fragmento(e, v, nivel)
		}
	}
}

// nota: mermaid admite uno o dos participantes en over y uno a los lados.
func nota(e *sequence.Emisor, n *sequence.Nota, nivel int) {
	ps := n.Participantes
	if len(ps) == 0 {
		for _, p := range e.S.Participantes {
			ps = append(ps, p.Alias)
		}
	}
	limite := 1
	if n.Posicion == sequence.NotaSobre {
		limite = 2
	}
	if len(ps) > limite || len(n.Participantes) == 0 {
		e.Avisar(sequence.ConsNotas, n.Pos, sequence.Degradada, sequence.EfectoNotaRecortada)
		if len(ps) > limite {
			ps = []string{ps[0], ps[len(ps)-1]}[:limite]
		}
	}
	if len(ps) == 0 {
		return
	}
	pos := map[sequence.PosicionNota]string{sequence.NotaSobre: "over", sequence.NotaIzquierda: "left of", sequence.NotaDerecha: "right of"}[n.Posicion]
	e.Linea(nivel, "Note %s %s: %s", pos, nombres(e, ps), strings.ReplaceAll(n.Texto, "\n", "<br>"))
}

func fragmento(e *sequence.Emisor, f *sequence.Fragmento, nivel int) {
	switch f.Tipo {
	case sequence.FragmentoRef:
		e.Avisar(sequence.ConsGrupoRef, f.Pos, sequence.Degradada, sequence.EfectoRefANota)
		nota(e, &sequence.Nota{Participantes: f.Participantes, Posicion: sequence.NotaSobre, Texto: "ref: " + f.Condicion, Pos: f.Pos}, nivel)
		return
	case sequence.FragmentoGroup:
		e.Avisar(sequence.ConsGrupoRef, f.Pos, sequence.Perdida, sequence.EfectoGrupoSinMarco)
		pasos(e, f.Pasos, nivel)
		for _, r := range f.Ramas {
			pasos(e, r.Pasos, nivel)
		}
		return
	case sequence.FragmentoResaltado:
		if !e.MismaSintaxis() || f.Color == "" {
			e.Avisar(sequence.ConsEstilos, f.Pos, sequence.Perdida, sequence.EfectoResaltadoSinFondo)
			pasos(e, f.Pasos, nivel)
			return
		}
		e.Linea(nivel, "rect %s", f.Color)
		pasos(e, f.Pasos, nivel+1)
		e.Linea(nivel, "end")
		return
	}
	e.Linea(nivel, "%s", strings.TrimSpace(string(f.Tipo)+" "+unaLinea(f.Condicion)))
	pasos(e, f.Pasos, nivel+1)
	sep, ok := ramaMermaid[f.Tipo]
	for _, r := range f.Ramas {
		if !ok {
			e.Avisar(sequence.ConsFragmentos, r.Pos, sequence.Degradada, sequence.EfectoRamaPerdida)
			pasos(e, r.Pasos, nivel+1)
			continue
		}
		e.Linea(nivel, "%s", strings.TrimSpace(sep+" "+unaLinea(r.Condicion)))
		pasos(e, r.Pasos, nivel+1)
	}
	e.Linea(nivel, "end")
}
