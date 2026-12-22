package editing

import (
	"errors"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// RF-055g, CA-055g · Lo que el borrado arrastra (índices y entradas de grupo)
// llega a las diferencias y no se aplica hasta aceptarlas.
func TestBorradoConArrastreMuestraDiferencias(t *testing.T) {
	const fuente = "Table a {\n  id int [pk]\n  x int\n  indexes {\n    (id, x)\n  }\n}\nTable b {\n  id int [pk]\n}\nTableGroup g {\n  a\n  b\n}\n"
	for _, c := range []struct {
		tipo          string
		id            diagrams.ID
		antes, quiere string
	}{
		{"borrar-columna", idCol("a", "x"), "(id, x)", "Table a {\n  id int [pk]\n  indexes {\n  }\n}\nTable b {\n  id int [pk]\n}\nTableGroup g {\n  a\n  b\n}\n"},
		{"borrar-tabla", "tabla:public.a", "  a\n", "Table b {\n  id int [pk]\n}\nTableGroup g {\n  b\n}\n"},
	} {
		s, a, p, err := proponerDBML(t, fuente, c.tipo, c.id, nil)
		if err != nil {
			t.Fatal(c.tipo, err)
		}
		if !p.RequiereRevision || len(p.Documentos) != 1 {
			t.Fatalf("%s sin revisión: %+v", c.tipo, p)
		}
		var quitado strings.Builder
		for _, d := range p.Documentos[0].Diferencias {
			quitado.WriteString(d.Antes)
		}
		if !strings.Contains(quitado.String(), c.antes) {
			t.Fatalf("%s no muestra lo arrastrado: %q", c.tipo, quitado.String())
		}
		if texto, _ := a.texto("d"); texto != fuente {
			t.Fatal("proponer no cambia la fuente")
		}
		if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
			t.Fatal(err)
		}
		if texto, _ := a.texto("d"); texto != c.quiere {
			t.Errorf("%s: %q", c.tipo, texto)
		}
	}
}

func TestBorrarUnicaColumnaExplicaElMotivo(t *testing.T) {
	_, _, _, err := proponerDBML(t, "Table a {\n  x int\n}\n", "borrar-columna", idCol("a", "x"), nil)
	esCodigo(t, err, CodigoNoAdmitida)
	v, ok := errors.AsType[*validation.Error](err)
	if !ok || v.Parametros["motivo"] != "tabla-sin-columnas" {
		t.Fatalf("motivo: %v", err)
	}
}

// Defectos 4, 6 y 7 con la verificación del servicio.
func TestDefectosMenoresSeAceptanEnElServicio(t *testing.T) {
	got := aplicado(t, "Table a {\n  x int[]\n}\n", "cambiar-nulabilidad", idCol("a", "x"), map[string]string{"nulable": "false"})
	if want := "Table a {\n  x int[] [not null]\n}\n"; got != want {
		t.Errorf("lista: %q", got)
	}
	got = aplicado(t, "Table a {\n  x int [\n    pk,\n    ref: > b.id\n  ]\n}\nTable b {\n  id int [pk]\n}\n", "borrar-tabla", "tabla:public.b", nil)
	if want := "Table a {\n  x int [pk]\n}\n"; got != want {
		t.Errorf("varias líneas: %q", got)
	}
	// También en la edición parcial de una fuente que no compila (RF-052),
	// aunque la tabla aislada quepa en una línea.
	const rota = "Table a { x int }\r\nTable b {\r\n  y\r\n"
	got = aplicado(t, rota, "crear-columna", "tabla:public.a", map[string]string{"nombre": "z", "tipo": "int"})
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") || !strings.Contains(got, "z int\r\n") {
		t.Errorf("parcial CRLF: %q", got)
	}
}
