package sequence

import (
	"testing"

	"diagramas/internal/diagrams"
)

// 007 RF-112a · Color estable por participante, en su cabecera, línea de vida
// y activaciones; icono solo si la fuente declara la clase.
func TestEscenaColorEIconoDeParticipantes(t *testing.T) {
	t.Parallel()
	s := modeloPrueba()
	e, err := EscenaDe(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Participantes = append(s.Participantes, &Participante{Alias: "Z", Tipo: ParticipanteBaseDeDatos, Orden: len(s.Participantes)})
	mas, err := EscenaDe(s)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := elemento(e, "participante:U")
	a, _ := elemento(e, "participante:A")
	if u.Color == "" || a.Color == "" || u.Color == a.Color || u.Icono != "user-round" || a.Icono != "" {
		t.Fatalf("participantes: %+v %+v", u, a)
	}
	if x, _ := elemento(mas, "participante:A"); x.Color != a.Color {
		t.Errorf("añadir un participante cambia el color: %s %s", a.Color, x.Color)
	}
	if z, _ := elemento(mas, "participante:Z"); z.Icono != "database" {
		t.Errorf("base de datos: %+v", z)
	}
	vistas := 0
	for _, el := range e.Elementos {
		switch el.Tipo {
		case "linea-de-vida", "activacion":
			p := a
			if el.ID == "linea-de-vida:U" {
				p = u
			}
			if el.Color != p.Color {
				t.Errorf("%s: %q, participante %q", el.ID, el.Color, p.Color)
			}
			vistas++
		}
		if (diagrams.FondoSuave(el.Tipo)) != (el.Color == "cat-2" && el.Tipo != "linea-de-vida" && el.Tipo != "activacion" && el.Tipo[:4] != "part") {
			t.Errorf("fondo suave %s: %q", el.Tipo, el.Color)
		}
	}
	if vistas < 3 {
		t.Fatalf("vistas %d", vistas)
	}
}
