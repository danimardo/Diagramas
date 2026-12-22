package plantuml

import (
	"strings"

	"diagramas/internal/languages/sequence"
)

var tipoPlantUML = map[sequence.TipoParticipante]string{
	sequence.ParticipanteNormal: "participant", sequence.ParticipanteActor: "actor",
	sequence.ParticipanteBaseDeDatos: "database", sequence.ParticipanteCola: "queue",
	sequence.ParticipanteEntidad: "entity", sequence.ParticipanteLimite: "boundary",
	sequence.ParticipanteControl: "control", sequence.ParticipanteColecciones: "collections",
}

var flechaPlantUML = map[[2]string]string{
	{"continuo", "llena"}: "->", {"discontinuo", "llena"}: "-->",
	{"continuo", "abierta"}: "->>", {"discontinuo", "abierta"}: "-->>",
	{"continuo", "cruz"}: "->x", {"discontinuo", "cruz"}: "-->x",
	{"continuo", "doble"}: "<->", {"discontinuo", "doble"}: "<-->",
}

// Emitir escribe la secuencia en PlantUML y devuelve las degradaciones y
// pérdidas (RF-108).
func Emitir(s *sequence.Secuencia) (string, []sequence.Aviso) {
	e := sequence.NuevoEmisor(s, sequence.SintaxisPlantUML, sequence.NombreSimple)
	e.AvisarComunes()
	e.AvisarCajasNoContiguas()
	e.Linea(0, "@startuml")
	if s.Titulo != "" {
		e.Linea(0, "title %s", unaLinea(s.Titulo))
	}
	if s.Numeracion {
		e.Linea(0, "autonumber")
	}
	for i := 0; i < len(s.Participantes); i++ {
		p := s.Participantes[i]
		if c := e.CajaDe(p); c != nil {
			linea := "box " + comillas(c.Etiqueta)
			if c.Color != "" && e.MismaSintaxis() {
				linea += " " + c.Color
			}
			e.Linea(0, "%s", linea)
			for j := range c.Participantes {
				declarar(e, s.Participantes[i+j])
			}
			e.Linea(0, "end box")
			i += len(c.Participantes) - 1
			continue
		}
		declarar(e, p)
	}
	pasos(e, s.Pasos, 0)
	e.Linea(0, "@enduml")
	return e.Texto(), e.Avisos
}

func unaLinea(s string) string { return strings.ReplaceAll(s, "\n", " ") }

func comillas(s string) string { return `"` + strings.ReplaceAll(unaLinea(s), `"`, "'") + `"` }

func declarar(e *sequence.Emisor, p *sequence.Participante) {
	kw := tipoPlantUML[p.Tipo]
	if kw == "" {
		kw = "participant"
	}
	linea := kw + " " + e.Nombre(p.Alias)
	if et := e.Etiqueta(p); et != "" {
		linea = kw + " " + comillas(et) + " as " + e.Nombre(p.Alias)
	}
	if p.Color != "" && e.MismaSintaxis() {
		linea += " " + p.Color
	}
	e.Linea(0, "%s", linea)
}

func nombresEmitidos(e *sequence.Emisor, as []string) string {
	out := make([]string, len(as))
	for i, a := range as {
		out[i] = e.Nombre(a)
	}
	return strings.Join(out, ", ")
}

func pasos(e *sequence.Emisor, ps []sequence.Paso, nivel int) {
	for _, x := range ps {
		switch v := x.(type) {
		case *sequence.Mensaje:
			mensaje(e, v, nivel)
		case *sequence.Orden:
			kw := "deactivate"
			if v.Activar {
				kw = "activate"
			}
			e.Linea(nivel, "%s %s", kw, e.Nombre(v.Participante))
		case *sequence.Nota:
			texto := strings.ReplaceAll(v.Texto, "\n", `\n`)
			switch {
			case len(v.Participantes) == 0:
				e.Linea(nivel, "note across : %s", texto)
			case v.Posicion == sequence.NotaSobre:
				e.Linea(nivel, "note over %s : %s", nombresEmitidos(e, v.Participantes), texto)
			default:
				pos := "left of"
				if v.Posicion == sequence.NotaDerecha {
					pos = "right of"
				}
				e.Linea(nivel, "note %s %s : %s", pos, nombresEmitidos(e, v.Participantes), texto)
			}
		case *sequence.Comentario:
			for l := range strings.SplitSeq(v.Texto, "\n") {
				e.Linea(nivel, "' %s", l)
			}
		case *sequence.Divisor:
			e.Linea(nivel, "== %s ==", unaLinea(v.Texto))
		case *sequence.Retardo:
			if v.Texto == "" {
				e.Linea(nivel, "...")
			} else {
				e.Linea(nivel, "...%s...", unaLinea(v.Texto))
			}
		case *sequence.Fragmento:
			fragmento(e, v, nivel)
		}
	}
}

func mensaje(e *sequence.Emisor, m *sequence.Mensaje, nivel int) {
	flecha, ok := flechaPlantUML[[2]string{string(m.Trazo), string(m.Punta)}]
	if !ok {
		e.Avisar(sequence.ConsMensajes, m.Pos, sequence.Degradada, sequence.EfectoPuntaCambiada)
		flecha = "->"
		if m.Trazo == sequence.TrazoDiscontinuo {
			flecha = "-->"
		}
	}
	if m.Color != "" && e.MismaSintaxis() {
		flecha = strings.Replace(flecha, "-", "-["+m.Color+"]", 1)
	}
	linea := e.Nombre(m.Origen) + " " + flecha + " " + e.Nombre(m.Destino)
	switch {
	case m.Activa:
		linea += " ++"
	case m.Desactiva:
		linea += " --"
	}
	if m.Texto != "" {
		linea += " : " + m.Texto
	}
	e.Linea(nivel, "%s", linea)
	if m.Activa && m.Desactiva {
		e.Linea(nivel, "deactivate %s", e.Nombre(m.Origen))
	}
}

func fragmento(e *sequence.Emisor, f *sequence.Fragmento, nivel int) {
	switch f.Tipo {
	case sequence.FragmentoRef:
		if strings.Contains(f.Condicion, "\n") {
			e.Linea(nivel, "ref over %s", nombresEmitidos(e, f.Participantes))
			for l := range strings.SplitSeq(f.Condicion, "\n") {
				e.Linea(nivel+1, "%s", l)
			}
			e.Linea(nivel, "end ref")
			return
		}
		e.Linea(nivel, "ref over %s : %s", nombresEmitidos(e, f.Participantes), f.Condicion)
		return
	case sequence.FragmentoResaltado:
		e.Avisar(sequence.ConsEstilos, f.Pos, sequence.Perdida, sequence.EfectoResaltadoSinFondo)
		pasos(e, f.Pasos, nivel)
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
