package editing

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
)

func idCol(tabla, columna string) diagrams.ID { return dbml.IDColumna("public", tabla, columna) }

// proponerDBML propone una operación sobre una fuente nueva.
func proponerDBML(t *testing.T, fuente, tipo string, id diagrams.ID, parametros map[string]string) (*Servicio, *almacenPrueba, Propuesta, error) {
	t.Helper()
	s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: fuente})
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: tipo, DocumentoID: "d", Revision: 1, ElementoID: id, Parametros: parametros})
	return s, a, p, err
}

func aplicado(t *testing.T, fuente, tipo string, id diagrams.ID, parametros map[string]string) string {
	t.Helper()
	s, a, p, err := proponerDBML(t, fuente, tipo, id, parametros)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
		t.Fatal(err)
	}
	texto, _ := a.texto("d")
	return texto
}

// T019 · Un tipo con espacios entre comillas no recibe el ajuste dentro.
func TestAjusteConTipoEntrecomilladoNoCambiaElTipo(t *testing.T) {
	fuente := "Enum v.\"estado pedido\" {\n  a\n}\nTable a {\n  e v.\"estado pedido\"\n  indexes {\n    e [pk]\n  }\n}\n"
	for _, c := range []struct{ tipo, clave, valor, ajuste string }{
		{"cambiar-nulabilidad", "nulable", "false", " [not null]"},
		{"cambiar-nota", "nota", "estado", " [note: 'estado']"},
	} {
		want := strings.Replace(fuente, "  e v.\"estado pedido\"\n", "  e v.\"estado pedido\""+c.ajuste+"\n", 1)
		if got := aplicado(t, fuente, c.tipo, idCol("a", "e"), map[string]string{c.clave: c.valor}); got != want {
			t.Errorf("%s:\n%s", c.tipo, got)
		}
	}
	// Retipar sustituye el tipo entero.
	want := strings.Replace(fuente, "  e v.\"estado pedido\"\n", "  e text\n", 1)
	if got := aplicado(t, fuente, "cambiar-tipo", idCol("a", "e"), map[string]string{"tipo": "text"}); got != want {
		t.Errorf("cambiar-tipo:\n%s", got)
	}
}

// T020 · Los corchetes de un comentario no son el bloque de ajustes.
func TestAjusteNoSeEscribeDentroDeUnComentario(t *testing.T) {
	for _, c := range []struct{ columna, quiere string }{
		{"x int /* [ */ [pk]", "x int /* [ */ [not null, pk]"},
		{"x int /* [ */", "x int [not null] /* [ */"},
		{"x int [pk /* ] , */]", "x int [not null, pk /* ] , */]"},
		{"x int /* [no] */ [pk] // [", "x int /* [no] */ [not null, pk] // ["},
		{"x int [note: 'a // [b]', pk]", "x int [not null, note: 'a // [b]', pk]"},
	} {
		fuente := "Table a {\n  " + c.columna + "\n}\n"
		got := aplicado(t, fuente, "cambiar-nulabilidad", idCol("a", "x"), map[string]string{"nulable": "false"})
		if want := "Table a {\n  " + c.quiere + "\n}\n"; got != want {
			t.Errorf("%q: %q", c.columna, got)
		}
	}
}

const conParcial = "TablePartial t {\n  x int\n  z int\n}\nTable a {\n  id int [pk]\n  ~t\n}\nTable b {\n  id int [pk]\n  ~t\n}\nTable esq.c {\n  id int [pk]\n  ~t\n}\nTable d {\n  x text\n  ~t\n}\n"

// T021 · RF-055f, CA-055f: se avisa de las otras tablas y no se aplica sin
// confirmar; cancelar no toca la fuente. d define su propia x.
func TestParcialCompartidoPideConfirmacion(t *testing.T) {
	for _, c := range []struct {
		tipo       string
		parametros map[string]string
		quiere     string
		afectadas  []string
	}{
		{"renombrar-columna", map[string]string{"nombre": "y"}, "  y int\n  z int\n", []string{"b", "d", "esq.c"}}, // d gana la columna y
		{"cambiar-tipo", map[string]string{"tipo": "text"}, "  x text\n  z int\n", []string{"b", "esq.c"}},
		{"cambiar-nulabilidad", map[string]string{"nulable": "false"}, "  x int [not null]\n  z int\n", []string{"b", "esq.c"}},
		{"cambiar-nota", map[string]string{"nota": "n"}, "  x int [note: 'n']\n  z int\n", []string{"b", "esq.c"}},
		{"borrar-columna", nil, "TablePartial t {\n  z int\n}", []string{"b", "esq.c"}},
	} {
		t.Run(c.tipo, func(t *testing.T) {
			s, a, p, err := proponerDBML(t, conParcial, c.tipo, idCol("a", "x"), c.parametros)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(p.TablasAfectadas, c.afectadas) || !p.RequiereRevision {
				t.Fatalf("afectadas %q, revisión %v", p.TablasAfectadas, p.RequiereRevision)
			}
			_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
			esCodigo(t, err, CodigoConfirmacionFaltan)
			if texto, _ := a.texto("d"); texto != conParcial {
				t.Fatal("sin confirmar la fuente no cambia")
			}
			// La propuesta sigue viva tras el rechazo y se puede confirmar.
			if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{ConfirmaAfectadas: true}); err != nil {
				t.Fatal(err)
			}
			if texto, _ := a.texto("d"); !strings.Contains(texto, c.quiere) {
				t.Fatalf("%s", texto)
			}
		})
	}
	// Cancelar.
	s, a, p, err := proponerDBML(t, conParcial, "renombrar-columna", idCol("b", "x"), map[string]string{"nombre": "y"})
	if err != nil {
		t.Fatal(err)
	}
	s.Descartar(p.ID)
	_, err = s.Aplicar(t.Context(), p.ID, Seleccion{ConfirmaAfectadas: true})
	esCodigo(t, err, CodigoPropuestaNoExiste)
	if texto, _ := a.texto("d"); texto != conParcial {
		t.Fatal("cancelar no cambia la fuente")
	}
}

// T021 · Sin otras tablas afectadas no se pide confirmación.
func TestParcialSinOtrasTablasNoPideConfirmacion(t *testing.T) {
	fuente := "TablePartial t {\n  x int\n}\nTable a {\n  id int [pk]\n  ~t\n}\nTable b {\n  x text\n  ~t\n}\n"
	for _, id := range []diagrams.ID{idCol("a", "x"), idCol("a", "id"), idCol("b", "x")} {
		_, _, p, err := proponerDBML(t, fuente, "cambiar-tipo", id, map[string]string{"tipo": "bigint"})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.TablasAfectadas) != 0 || p.RequiereRevision {
			t.Fatalf("%s: %q", id, p.TablasAfectadas)
		}
	}
}

// T021 · Borrar la relación declarada en un parcial también la quita a las
// demás tablas que lo usan.
func TestBorrarRelacionDeParcialPideConfirmacion(t *testing.T) {
	fuente := "TablePartial t {\n  x int [ref: > c.id]\n}\nTable c {\n  id int [pk]\n}\nTable a {\n  ~t\n}\nTable b {\n  ~t\n}\n"
	reales(t)
	m, _, err := compartido.dbml.Analizar(t.Context(), fuente)
	if err != nil || m == nil {
		t.Fatal(err)
	}
	_, _, p, err := proponerDBML(t, fuente, "borrar-relacion", m.Relaciones[0].ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.TablasAfectadas, []string{"b"}) {
		t.Fatalf("afectadas %q", p.TablasAfectadas)
	}
}

// T021 · Un parcial no se queda sin columnas.
func TestBorrarUltimaColumnaDeParcialSeRechaza(t *testing.T) {
	fuente := "TablePartial t [headercolor: #ffffff] {\n  x int\n}\nTable a {\n  id int [pk]\n  ~t\n}\nTable b {\n  id int [pk]\n  ~t\n}\n"
	_, _, _, err := proponerDBML(t, fuente, "borrar-columna", idCol("a", "x"), nil)
	esCodigo(t, err, CodigoNoAdmitida)
	v, ok := errors.AsType[*validation.Error](err)
	if !ok || v.Parametros["motivo"] != MotivoParcialSinColumnas {
		t.Fatalf("motivo: %v", err)
	}
}
