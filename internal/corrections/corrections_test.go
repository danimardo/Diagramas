package corrections_test

import (
	"testing"

	"diagramas/internal/corrections"
	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// adaptador devuelve las correcciones que se le programen, sin mirar la fuente.
type adaptador struct{ salida []languages.Correccion }

func (adaptador) Simbolos(languages.Fuente) []languages.Simbolo { return nil }
func (adaptador) Reglas() []languages.ReglaCalidad              { return nil }
func (a adaptador) Correcciones(languages.Fuente, []diagrams.Diagnostico) []languages.Correccion {
	return a.salida
}

const texto = "Table a {\n  id int\n}\nTable b {\n  id int\n"

func fuente() languages.Fuente {
	return languages.Fuente{DocumentoID: "doc-1", Revision: 7, Texto: texto}
}

func diags() []diagrams.Diagnostico {
	return []diagrams.Diagnostico{
		{Codigo: "DBML-DELIMITADOR", Gravedad: diagrams.Error, Clase: diagrams.Sintaxis, DocumentoID: "doc-1"},
		{Codigo: "DBML-SIN-CLAVE", Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica, DocumentoID: "doc-1"},
		{Codigo: "DBML-OTRO", Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica, DocumentoID: "doc-1"},
	}
}

func corr(id, codigo string, cambios ...languages.Cambio) languages.Correccion {
	return languages.Correccion{ID: id, DiagnosticoCodigo: codigo, DocumentoID: "doc-1", RevisionBase: 7, Cambios: cambios}
}

func ids(ps []corrections.Propuesta) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.ID)
	}
	return out
}

func igual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSoloSeOfreceUnaCorreccionConUnicaSolucion(t *testing.T) {
	fin := len(texto)
	unica := corr("c1", "DBML-DELIMITADOR", languages.Cambio{Desde: fin, Hasta: fin, Texto: "}\n"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{unica}}, fuente(), diags())
	if got := ids(ps); !igual(got, []string{"c1"}) {
		t.Fatalf("se esperaba c1: %v", got)
	}
	if d := ps[0].Diferencias; len(d) != 1 || d[0].Antes != "" || d[0].Despues != "}\n" || d[0].Desde != fin {
		t.Fatalf("diferencia inesperada: %+v", d)
	}
}

func TestVariasInterpretacionesNoSeOfrecen(t *testing.T) {
	// Dos columnas candidatas a clave primaria: decide la persona (CA-051).
	a := corr("pk-id", "DBML-SIN-CLAVE", languages.Cambio{Desde: 19, Hasta: 19, Texto: " [pk]"})
	b := corr("pk-otra", "DBML-SIN-CLAVE", languages.Cambio{Desde: 19, Hasta: 19, Texto: " [pk, increment]"})
	otra := corr("c9", "DBML-DELIMITADOR", languages.Cambio{Desde: len(texto), Hasta: len(texto), Texto: "}\n"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{a, b, otra}}, fuente(), diags())
	if got := ids(ps); !igual(got, []string{"c9"}) {
		t.Fatalf("solo c9 es inequívoca: %v", got)
	}
}

func TestCorreccionesIdenticasSeDeduplican(t *testing.T) {
	x := corr("c1", "DBML-DELIMITADOR", languages.Cambio{Desde: 3, Hasta: 3, Texto: "x"})
	y := corr("c2", "DBML-DELIMITADOR", languages.Cambio{Desde: 3, Hasta: 3, Texto: "x"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{x, y}}, fuente(), diags())
	if len(ps) != 1 {
		t.Fatalf("la misma solución dos veces es una: %v", ids(ps))
	}
}

func TestDescartaLoQueIncumpleElContrato(t *testing.T) {
	ok := corr("ok", "DBML-DELIMITADOR", languages.Cambio{Desde: 0, Hasta: 0, Texto: "x"})
	otraRevision := corr("rev", "DBML-DELIMITADOR", languages.Cambio{Desde: 1, Hasta: 1, Texto: "y"})
	otraRevision.RevisionBase = 6
	sinCambios := corr("vacia", "DBML-DELIMITADOR")
	fuera := corr("fuera", "DBML-DELIMITADOR", languages.Cambio{Desde: 0, Hasta: 9999, Texto: ""})
	solapada := corr("solapa", "DBML-DELIMITADOR", languages.Cambio{Desde: 2, Hasta: 6, Texto: ""}, languages.Cambio{Desde: 4, Hasta: 8, Texto: ""})
	sinID := corr("", "DBML-DELIMITADOR", languages.Cambio{Desde: 12, Hasta: 12, Texto: "z"})
	otroDoc := corr("doc", "DBML-DELIMITADOR", languages.Cambio{Desde: 13, Hasta: 13, Texto: "z"})
	otroDoc.DocumentoID = "doc-2"
	sinDiagnostico := corr("sd", "OTRO-CODIGO", languages.Cambio{Desde: 14, Hasta: 14, Texto: "z"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{ok, otraRevision, sinCambios, fuera, solapada, sinID, otroDoc, sinDiagnostico}}, fuente(), diags())
	if got := ids(ps); !igual(got, []string{"ok"}) {
		t.Fatalf("solo ok cumple el contrato: %v", got)
	}
}

func TestNoParteUnParSustituto(t *testing.T) {
	f := languages.Fuente{DocumentoID: "doc-1", Revision: 7, Texto: "a😀b"} // 😀 ocupa dos unidades UTF-16
	c := corr("emoji", "DBML-DELIMITADOR", languages.Cambio{Desde: 2, Hasta: 2, Texto: "x"})
	if ps := corrections.Proponer(adaptador{[]languages.Correccion{c}}, f, diags()); len(ps) != 0 {
		t.Fatalf("un cambio en mitad de un par sustituto no se ofrece: %v", ids(ps))
	}
	c.Cambios[0] = languages.Cambio{Desde: 3, Hasta: 3, Texto: "x"}
	if ps := corrections.Proponer(adaptador{[]languages.Correccion{c}}, f, diags()); len(ps) != 1 {
		t.Fatal("tras el emoji el cambio es válido")
	}
}

func TestComponerColectivaEnUnPaso(t *testing.T) {
	a := corr("a", "DBML-DELIMITADOR", languages.Cambio{Desde: 9, Hasta: 9, Texto: ";"})
	b := corr("b", "DBML-DELIMITADOR", languages.Cambio{Desde: 0, Hasta: 5, Texto: "Tabla"}, languages.Cambio{Desde: 18, Hasta: 18, Texto: "!"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{a, b}}, fuente(), diags())
	cambios, err := corrections.Componer(ps, []string{"a", "b"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	// Los cambios se aplican en orden sin recalcular posiciones: de atrás hacia delante.
	for i := 1; i < len(cambios); i++ {
		if cambios[i].Desde > cambios[i-1].Desde {
			t.Fatalf("los cambios no van de atrás hacia delante: %+v", cambios)
		}
	}
	got := texto
	for _, c := range cambios {
		got = got[:c.Desde] + c.Texto + got[c.Hasta:] // texto ASCII: bytes = unidades UTF-16
	}
	if want := "Tabla a {;\n  id int!\n}\nTable b {\n  id int\n"; got != want {
		t.Fatalf("resultado %q, esperado %q", got, want)
	}
}

func TestComponerRechazaYSeRecupera(t *testing.T) {
	a := corr("a", "DBML-DELIMITADOR", languages.Cambio{Desde: 2, Hasta: 6, Texto: "X"})
	b := corr("b", "DBML-OTRO", languages.Cambio{Desde: 4, Hasta: 8, Texto: "Y"})
	c := corr("c", "DBML-DELIMITADOR", languages.Cambio{Desde: 9, Hasta: 9, Texto: "Z"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{a, b, c}}, fuente(), diags())
	if len(ps) != 3 {
		t.Fatalf("no son alternativas del mismo punto: %v", ids(ps))
	}
	if _, err := corrections.Componer(ps, []string{"a", "b"}, 7); !validation.Es(err, corrections.CodigoSolapadas) {
		t.Fatalf("se esperaba %s: %v", corrections.CodigoSolapadas, err)
	}
	if _, err := corrections.Componer(ps, []string{"a", "desconocida"}, 7); !validation.Es(err, corrections.CodigoYaNoAplicable) {
		t.Fatalf("se esperaba %s: %v", corrections.CodigoYaNoAplicable, err)
	}
	if _, err := corrections.Componer(ps, nil, 7); !validation.Es(err, corrections.CodigoYaNoAplicable) {
		t.Fatalf("sin selección no hay nada que aplicar: %v", err)
	}
	if cs, err := corrections.Componer(ps, []string{"a", "c"}, 7); err != nil || len(cs) != 2 {
		t.Fatalf("la selección compatible sí se compone: %v %v", cs, err)
	}
}

func TestCaducaSiCambiaLaRevisionBase(t *testing.T) {
	a := corr("a", "DBML-DELIMITADOR", languages.Cambio{Desde: 9, Hasta: 9, Texto: ";"})
	ps := corrections.Proponer(adaptador{[]languages.Correccion{a}}, fuente(), diags())
	if _, err := corrections.Componer(ps, []string{"a"}, 8); !validation.Es(err, corrections.CodigoYaNoAplicable) {
		t.Fatalf("una corrección de la revisión 7 caduca en la 8: %v", err)
	}
	// Recuperación: con la fuente nueva se propone de nuevo y se aplica.
	f2 := languages.Fuente{DocumentoID: "doc-1", Revision: 8, Texto: texto}
	a.RevisionBase = 8
	ps = corrections.Proponer(adaptador{[]languages.Correccion{a}}, f2, diags())
	if _, err := corrections.Componer(ps, []string{"a"}, 8); err != nil {
		t.Fatal(err)
	}
}

func TestAdaptadorNuloOSinDiagnosticos(t *testing.T) {
	if ps := corrections.Proponer(nil, fuente(), diags()); len(ps) != 0 {
		t.Fatal("sin adaptador no hay propuestas")
	}
	a := corr("a", "DBML-DELIMITADOR", languages.Cambio{Desde: 9, Hasta: 9, Texto: ";"})
	if ps := corrections.Proponer(adaptador{[]languages.Correccion{a}}, fuente(), nil); len(ps) != 0 {
		t.Fatal("sin diagnósticos no hay propuestas")
	}
}
