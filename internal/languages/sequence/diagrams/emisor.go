package diagrams

import (
	"strings"
	"unicode"

	"diagramas/internal/languages/sequence"
)

func nombreValido(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == ' '
}

// Emitir escribe la secuencia en la sintaxis de Diagrams v0.0.4 y devuelve
// las degradaciones y pérdidas (RF-108).
func Emitir(s *sequence.Secuencia) (string, []sequence.Aviso) {
	e := sequence.NuevoEmisor(s, sequence.SintaxisDiagrams, nombreValido)
	e.AvisarComunes()
	e.Linea(0, "sequenceDiagram")
	if s.Titulo != "" {
		e.Avisar(sequence.ConsTitulo, sequence.PosDe(s.TituloPos), sequence.Perdida, sequence.EfectoTituloPerdido)
	}
	if s.Numeracion {
		e.Avisar(sequence.ConsNumeracion, sequence.PosDe(s.NumeracionPos), sequence.Perdida, sequence.EfectoNumeracionPerdida)
	}
	for _, c := range s.Cajas {
		e.Avisar(sequence.ConsCajas, c.Pos, sequence.Perdida, sequence.EfectoCajaPerdida)
	}
	for _, p := range s.Participantes {
		kw := "participant"
		switch p.Tipo {
		case sequence.ParticipanteActor:
			kw = "actor"
		case sequence.ParticipanteNormal, "":
		default:
			e.Avisar(sequence.ConsTipos, p.Pos, sequence.Degradada, sequence.EfectoTipoAParticipante)
		}
		if et := e.Etiqueta(p); et != "" {
			e.Linea(0, "%s %s as %s", kw, e.Nombre(p.Alias), unaLinea(et))
		} else {
			e.Linea(0, "%s %s", kw, e.Nombre(p.Alias))
		}
	}
	pasos(e, s.Pasos, 0)
	return e.Texto(), e.Avisos
}

func unaLinea(s string) string { return strings.ReplaceAll(s, "\n", " ") }

func nombres(e *sequence.Emisor, as []string) string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = e.Nombre(a)
	}
	return strings.Join(out, ",")
}

func flechaDe(e *sequence.Emisor, m *sequence.Mensaje) string {
	disc := m.Trazo == sequence.TrazoDiscontinuo
	switch m.Punta {
	case sequence.PuntaCruz:
		if disc {
			return "--x"
		}
		return "-x"
	case sequence.PuntaAbierta:
	case sequence.PuntaNinguna, sequence.PuntaDoble:
		e.Avisar(sequence.ConsMensajes, m.Pos, sequence.Degradada, sequence.EfectoPuntaCambiada)
		if m.Punta == sequence.PuntaNinguna {
			break
		}
		fallthrough
	default:
		if disc {
			return "-->>"
		}
		return "->>"
	}
	if disc {
		return "-->"
	}
	return "->"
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
			texto := ""
			if v.Texto != "" {
				texto = ": " + v.Texto
			}
			e.Linea(nivel, "%s%s%s%s%s", e.Nombre(v.Origen), flechaDe(e, v), act, e.Nombre(v.Destino), texto)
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
			pos := map[sequence.PosicionNota]string{sequence.NotaSobre: "over", sequence.NotaIzquierda: "left of", sequence.NotaDerecha: "right of"}[v.Posicion]
			e.Linea(nivel, "note %s %s: %s", pos, nombres(e, v.Participantes), strings.ReplaceAll(v.Texto, "\n", `\n`))
		case *sequence.Comentario:
			for l := range strings.SplitSeq(v.Texto, "\n") {
				e.Linea(nivel, "// %s", l)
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

func fragmento(e *sequence.Emisor, f *sequence.Fragmento, nivel int) {
	switch f.Tipo {
	case sequence.FragmentoRef:
		e.Avisar(sequence.ConsGrupoRef, f.Pos, sequence.Degradada, sequence.EfectoRefANota)
		e.Linea(nivel, "note over %s: ref: %s", nombres(e, f.Participantes), strings.ReplaceAll(f.Condicion, "\n", `\n`))
		return
	case sequence.FragmentoGroup, sequence.FragmentoResaltado:
		if f.Tipo == sequence.FragmentoGroup {
			e.Avisar(sequence.ConsGrupoRef, f.Pos, sequence.Perdida, sequence.EfectoGrupoSinMarco)
		} else {
			e.Avisar(sequence.ConsEstilos, f.Pos, sequence.Perdida, sequence.EfectoResaltadoSinFondo)
		}
		pasos(e, f.Pasos, nivel)
		for _, r := range f.Ramas {
			pasos(e, r.Pasos, nivel)
		}
		return
	}
	e.Linea(nivel, "%s", strings.TrimSpace(string(f.Tipo)+" "+unaLinea(f.Condicion)))
	pasos(e, f.Pasos, nivel+1)
	for _, r := range f.Ramas {
		e.Linea(nivel, "%s", strings.TrimSpace("else "+unaLinea(r.Condicion)))
		pasos(e, r.Pasos, nivel+1)
	}
	e.Linea(nivel, "end")
}
