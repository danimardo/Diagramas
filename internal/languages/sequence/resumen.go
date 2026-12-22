package sequence

import (
	"fmt"
	"strings"
)

// Resumen describe el modelo en texto estable, una construcción por línea.
// Lo usan las pruebas de los analizadores y de la conversión para comparar
// participantes, orden y construcciones sin depender de la sintaxis.
func Resumen(s *Secuencia) string {
	var b strings.Builder
	if s.Titulo != "" {
		fmt.Fprintf(&b, "titulo %q\n", s.Titulo)
	}
	if s.Numeracion {
		b.WriteString("numeracion\n")
	}
	for _, c := range s.Cajas {
		fmt.Fprintf(&b, "caja %q %s\n", c.Etiqueta, strings.Join(c.Participantes, ","))
	}
	for _, p := range s.Participantes {
		fmt.Fprintf(&b, "participante %s %s %q\n", p.Tipo, p.Alias, p.Texto())
	}
	resumenPasos(&b, s.Pasos, "")
	return b.String()
}

func resumenPasos(b *strings.Builder, pasos []Paso, sangria string) {
	for _, x := range pasos {
		b.WriteString(sangria)
		switch v := x.(type) {
		case *Mensaje:
			act := ""
			if v.Activa {
				act += " +"
			}
			if v.Desactiva {
				act += " -"
			}
			fmt.Fprintf(b, "mensaje %s->%s %s %s %s%s %q\n", v.Origen, v.Destino, v.Tipo, v.Trazo, v.Punta, act, v.Texto)
		case *Orden:
			signo := "-"
			if v.Activar {
				signo = "+"
			}
			fmt.Fprintf(b, "orden %s%s\n", signo, v.Participante)
		case *Nota:
			fmt.Fprintf(b, "nota %s %s %q\n", v.Posicion, strings.Join(v.Participantes, ","), v.Texto)
		case *Fragmento:
			fmt.Fprintf(b, "fragmento %s %q", v.Tipo, v.Condicion)
			if len(v.Participantes) > 0 {
				fmt.Fprintf(b, " %s", strings.Join(v.Participantes, ","))
			}
			b.WriteString("\n")
			resumenPasos(b, v.Pasos, sangria+"  ")
			for _, r := range v.Ramas {
				fmt.Fprintf(b, "%srama %q\n", sangria, r.Condicion)
				resumenPasos(b, r.Pasos, sangria+"  ")
			}
			fmt.Fprintf(b, "%sfin\n", sangria)
		case *Divisor:
			fmt.Fprintf(b, "divisor %q\n", v.Texto)
		case *Retardo:
			fmt.Fprintf(b, "retardo %q\n", v.Texto)
		case *Comentario:
			fmt.Fprintf(b, "comentario %q\n", v.Texto)
		default:
			fmt.Fprintf(b, "?%T\n", x)
		}
	}
}
