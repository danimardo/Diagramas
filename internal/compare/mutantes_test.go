package compare

// 015 T017 · Pruebas añadidas tras clasificar los mutantes vivos de Gremlins
// (TST-003): cada una cierra un hueco real de las pruebas anteriores.

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/migrations"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

func ext(n string) Extremo { return Extremo{Nombre: n, Huella: "h"} }

func conf(o, d string) Correspondencia {
	return Correspondencia{Origen: ext(o), Destino: ext(d), Estado: EstadoConfirmada, Confianza: 1}
}

func TestNivelEnLosUmbrales(t *testing.T) {
	for c, esperado := range map[float64]string{UmbralMarcada: "alta", UmbralMarcada - 0.0001: "media", UmbralPropuesta: "media", UmbralPropuesta - 0.0001: "baja"} {
		if g := Nivel(c); g != esperado {
			t.Errorf("Nivel(%v) = %q, se esperaba %q", c, g, esperado)
		}
	}
}

func TestDiferenciasIgualesExigenMismoTipoYAspecto(t *testing.T) {
	base := diff.Diferencia{Tipo: diff.Cambio, Aspecto: "tipo", ValorDespues: "bigint"}
	if !iguales(base, base) {
		t.Fatal("la misma diferencia es igual")
	}
	otroTipo := base
	otroTipo.Tipo = diff.Renombrado
	if iguales(base, otroTipo) {
		t.Error("otro tipo de diferencia no es igual")
	}
	otroAspecto := base
	otroAspecto.Aspecto = "nula"
	if iguales(base, otroAspecto) {
		t.Error("otro aspecto no es igual")
	}
}

// El conflicto dice de qué aspecto es: un cambio contra otro cambio es del
// aspecto; una baja contra un cambio, de existencia.
func TestConflictoIndicaElAspectoOLaExistencia(t *testing.T) {
	c := TresBandas(snap("int", "int"), snap("bigint", "int"), snap("smallint", "int"), diff.Cobertura{})
	if len(c.Conflictos) != 1 || c.Conflictos[0].Aspecto != "tipo" || c.Conflictos[0].ID != "t1.a|tipo" {
		t.Fatalf("cambio contra cambio: %+v", c.Conflictos)
	}
	sinA := diff.Instantanea{Elementos: slices.Clone(snap("int", "int").Elementos[:1])}
	sinA.Elementos = append(sinA.Elementos, snap("int", "int").Elementos[2])
	c = TresBandas(snap("int", "int"), sinA, snap("bigint", "int"), diff.Cobertura{})
	if len(c.Conflictos) != 1 || c.Conflictos[0].Aspecto != "existencia" || c.Conflictos[0].ID != "t1.a|existencia" {
		t.Fatalf("baja contra cambio: %+v", c.Conflictos)
	}
}

func TestMismaBajaEnAmbosLadosNoEsConflicto(t *testing.T) {
	sinB := diff.Instantanea{Elementos: slices.Clone(snap("int", "int").Elementos[:2])}
	c := TresBandas(snap("int", "int"), sinB, sinB, diff.Cobertura{})
	if len(c.Conflictos) != 0 || len(c.Cambios) != 1 || c.Cambios[0].Origen != OrigenAmbos {
		t.Fatalf("la misma baja en ambos lados: %+v", c)
	}
}

func TestMismaAltaEnAmbosLadosSoloSiSonIguales(t *testing.T) {
	nueva := func(tipo string) diff.Instantanea {
		return snap("int", "int", el("t1.c", "columna", "t1", "c", "tipo", tipo, "nula", "true"))
	}
	c := TresBandas(snap("int", "int"), nueva("text"), nueva("text"), diff.Cobertura{})
	if len(c.Conflictos) != 0 || len(c.Cambios) != 1 || c.Cambios[0].Origen != OrigenAmbos {
		t.Fatalf("misma alta: %+v", c)
	}
	c = TresBandas(snap("int", "int"), nueva("text"), nueva("uuid"), diff.Cobertura{})
	if len(c.Conflictos) != 1 || c.Conflictos[0].Aspecto != "existencia" {
		t.Fatalf("altas distintas: %+v", c)
	}
}

func TestEntreMotoresMismoNombreDeTipoNoBastaSiCambiaElMotor(t *testing.T) {
	tb, err := migrations.CargarTablas()
	if err != nil {
		t.Fatal(err)
	}
	a, b := snap("datetimeoffset(7)", "bigint"), snap("datetimeoffset(7)", "bigint")
	r := EntreMotores(a, b, sql.SQLServer, sql.PostgreSQL, tb)
	clase := map[string]Clase{}
	for _, p := range r.Tipos {
		clase[p.Columna] = p.Clase
	}
	if clase["a"] == ClaseEquivalente {
		t.Errorf("un tipo con pérdida no es equivalente por llamarse igual en otro motor: %v", clase)
	}
	if clase["b"] != ClaseEquivalente {
		t.Errorf("bigint es equivalente: %v", clase)
	}
	// En el mismo motor, solo cambia la capitalización: equivalente.
	m := EntreMotores(snap("INT", "int"), snap("int", "INT"), sql.PostgreSQL, sql.PostgreSQL, tb)
	for _, p := range m.Tipos {
		if p.Clase != ClaseEquivalente {
			t.Errorf("mismo motor, mismo tipo: %+v", p)
		}
	}
}

// Solo las tablas de primer nivel cuentan como tablas.
func TestEntreMotoresIgnoraLoQueNoEsTablaDeRaiz(t *testing.T) {
	tb, _ := migrations.CargarTablas()
	a := snap("int", "int", el("v1", "vista", "", "v1"), el("anidada", "tabla", "t1", "anidada"))
	r := EntreMotores(a, snap("int", "int"), sql.PostgreSQL, sql.PostgreSQL, tb)
	if len(r.SoloOrigen) != 0 {
		t.Fatalf("una vista o una tabla anidada no es una tabla de raíz: %v", r.SoloOrigen)
	}
}

func TestExcepcionarSustituyeSinDuplicar(t *testing.T) {
	var c Conjunto
	c.Excepcionar(conf("A", "B"))
	c.Excepcionar(conf("A", "C"))
	c.Excepcionar(conf("X", "Y"))
	if len(c.Excepciones) != 2 || c.Excepciones[0].Destino.Nombre != "C" {
		t.Fatalf("excepciones = %+v", c.Excepciones)
	}
}

func TestContradiceSoloConUnaExcepcionDistinta(t *testing.T) {
	p := Conjunto{Excepciones: []Correspondencia{conf("A", "C")}}
	if !contradice(p, conf("A", "D")) {
		t.Error("otra excepción contradice")
	}
	if contradice(p, conf("A", "C")) {
		t.Error("la misma no contradice")
	}
	if contradice(p, conf("Z", "D")) || contradice(Conjunto{}, conf("A", "D")) {
		t.Error("sin excepción para ese origen no hay contradicción")
	}
}

func biblioteca(v int, cs ...Correspondencia) Conjunto {
	return Conjunto{ID: "b1", Nombre: "n", Ubicacion: UbicacionBiblioteca, Version: v, Correspondencias: cs}
}

func TestAceptarAplicaAltasBajasYCambios(t *testing.T) {
	p := Vincular(biblioteca(1, conf("A", "B"), conf("C", "D")))
	// Baja del primero (índice 0), cambio del segundo y alta de uno nuevo.
	nueva := biblioteca(2, conf("C", "Z"), conf("E", "F"))
	if err := Aceptar(&p, nueva, nil); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, x := range p.Correspondencias {
		got[x.Origen.Nombre] = x.Destino.Nombre
	}
	if len(got) != 2 || got["C"] != "Z" || got["E"] != "F" || p.Version != 2 {
		t.Fatalf("correspondencias = %v, versión %d", got, p.Version)
	}
}

func TestAceptarCambioEnElPrimerIndice(t *testing.T) {
	p := Vincular(biblioteca(1, conf("A", "B")))
	if err := Aceptar(&p, biblioteca(2, conf("A", "Q")), nil); err != nil || p.Correspondencias[0].Destino.Nombre != "Q" {
		t.Fatalf("%+v %v", p.Correspondencias, err)
	}
}

func TestAceptarParcialNoActualizaLaVersion(t *testing.T) {
	p := Vincular(biblioteca(1, conf("A", "B"), conf("C", "D")))
	nueva := biblioteca(2, conf("A", "X"), conf("C", "Y"))
	if err := Aceptar(&p, nueva, []string{"A"}); err != nil {
		t.Fatal(err)
	}
	if p.Version != 1 || p.Correspondencias[0].Destino.Nombre != "X" || p.Correspondencias[1].Destino.Nombre != "D" {
		t.Fatalf("lo aceptado solo es A: %+v versión %d", p.Correspondencias, p.Version)
	}
	if err := Aceptar(&p, nueva, []string{"C"}); err != nil || p.Version != 2 {
		t.Fatalf("al aceptar lo que falta se actualiza la versión: %d %v", p.Version, err)
	}
}

func conjuntoValido() Conjunto {
	return Conjunto{ID: "cj-1", Nombre: "n", Correspondencias: []Correspondencia{conf("A", "B")}}
}

func TestValidarCadaCampoEnSuLimite(t *testing.T) {
	mal := func(c Conjunto, campo string) {
		t.Helper()
		err := c.Validar()
		var ve *validation.Error
		if !validation.Es(err, CodigoConjuntoNoVale) {
			t.Errorf("%s: se esperaba rechazo, %v", campo, err)
			return
		}
		_ = ve
	}
	bien := func(c Conjunto, campo string) {
		t.Helper()
		if err := c.Validar(); err != nil {
			t.Errorf("%s: se esperaba válido, %v", campo, err)
		}
	}
	bien(conjuntoValido(), "base")
	c := conjuntoValido()
	c.Nombre = "  "
	mal(c, "nombre en blanco")
	c.Nombre = strings.Repeat("n", maxNombreConjunto)
	bien(c, "nombre en el límite")
	c.Nombre = strings.Repeat("n", maxNombreConjunto+1)
	mal(c, "nombre largo")
	c = conjuntoValido()
	c.Biblioteca = "../x"
	mal(c, "biblioteca")
	c.Biblioteca = "b-1"
	bien(c, "biblioteca válida")
	c = conjuntoValido()
	c.Correspondencias = slices.Repeat([]Correspondencia{conf("A", "B")}, maxCorrespondencias)
	bien(c, "correspondencias en el límite")
	c.Excepciones = []Correspondencia{conf("A", "B")}
	mal(c, "correspondencias y excepciones superan el límite")
	for campo, f := range map[string]func(*Correspondencia, string){
		"origen.nombre":  func(x *Correspondencia, s string) { x.Origen.Nombre = s },
		"origen.huella":  func(x *Correspondencia, s string) { x.Origen.Huella = s },
		"destino.nombre": func(x *Correspondencia, s string) { x.Destino.Nombre = s },
		"destino.huella": func(x *Correspondencia, s string) { x.Destino.Huella = s },
	} {
		c = conjuntoValido()
		f(&c.Correspondencias[0], "")
		mal(c, campo+" vacío")
		f(&c.Correspondencias[0], strings.Repeat("x", maxExtremoConjunto))
		bien(c, campo+" en el límite")
		f(&c.Correspondencias[0], strings.Repeat("x", maxExtremoConjunto+1))
		mal(c, campo+" largo")
		// Una excepción también se valida.
		c = conjuntoValido()
		c.Excepciones = []Correspondencia{conf("A", "B")}
		f(&c.Excepciones[0], "")
		mal(c, campo+" de una excepción")
	}
}

func TestPublicarAnadeSustituyePorOrigenYSubeLaVersion(t *testing.T) {
	b := biblioteca(3, conf("a", "x"))
	Publicar(&b, conf("b", "y"))
	if len(b.Correspondencias) != 2 || b.Version != 4 || b.Correspondencias[1].Origen.Nombre != "b" {
		t.Fatalf("alta: %+v", b)
	}
	Publicar(&b, conf("a", "z"))
	if len(b.Correspondencias) != 2 || b.Version != 5 || b.Correspondencias[0].Destino.Nombre != "z" || b.Correspondencias[1].Destino.Nombre != "y" {
		t.Fatalf("sustitución: %+v", b)
	}
}
