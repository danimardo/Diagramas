package migrations

// 015 T017 · Pruebas añadidas tras clasificar los mutantes vivos de Gremlins
// en orden.go y riesgo.go (TST-003).

import (
	"reflect"
	"slices"
	"testing"
)

// El montículo entrega siempre el menor, con cualquier orden de entrada.
func TestMontonEntregaLosMenoresEnOrden(t *testing.T) {
	var permutar func(a []int, k int, f func([]int))
	permutar = func(a []int, k int, f func([]int)) {
		if k == len(a) {
			f(a)
			return
		}
		for i := k; i < len(a); i++ {
			a[k], a[i] = a[i], a[k]
			permutar(a, k+1, f)
			a[k], a[i] = a[i], a[k]
		}
	}
	for n := 1; n <= 7; n++ {
		base := make([]int, n)
		for i := range base {
			base[i] = i * 3
		}
		permutar(slices.Clone(base), 0, func(p []int) {
			var m monton
			for _, v := range p {
				m.meter(v)
			}
			var salida []int
			for len(m) > 0 {
				salida = append(salida, m.sacar())
			}
			if !slices.Equal(salida, base) {
				t.Fatalf("entrada %v → salida %v", p, salida)
			}
		})
	}
	// Mezclando entradas y salidas.
	var m monton
	for _, v := range []int{5, 1, 9, 3} {
		m.meter(v)
	}
	if m.sacar() != 1 || m.sacar() != 3 {
		t.Fatal("el menor sale primero")
	}
	m.meter(0)
	m.meter(7)
	var resto []int
	for len(m) > 0 {
		resto = append(resto, m.sacar())
	}
	if !slices.Equal(resto, []int{0, 5, 7, 9}) {
		t.Fatalf("resto = %v", resto)
	}
}

// Con muchas operaciones disponibles a la vez gana siempre la posición de entrada.
func TestOrdenConMuchasOperacionesDisponiblesConservaLaPosicion(t *testing.T) {
	ops := []Operacion{}
	for _, id := range []string{"d9", "d8", "d7", "d6", "d5", "d4", "d3", "d2", "d1", "d0"} {
		ops = append(ops, op(id, "raiz"))
	}
	ops = append(ops, op("raiz"))
	o, err := Ordenar(ops)
	if err != nil {
		t.Fatal(err)
	}
	esperado := []string{"raiz", "d9", "d8", "d7", "d6", "d5", "d4", "d3", "d2", "d1", "d0"}
	if got := ids(o.Principal); !reflect.DeepEqual(got, esperado) {
		t.Fatalf("orden = %v", got)
	}
}

// Los ciclos salen por la posición de su primera operación, aunque el
// recorrido termine antes el segundo.
func TestCiclosSalenEnElOrdenDeEntrada(t *testing.T) {
	a := fk("a", "b")
	a.Dependencias = append(a.Dependencias, Dependencia{Operacion: "c", Diferible: true})
	o, err := Ordenar([]Operacion{a, fk("b", "a"), fk("c", "d"), fk("d", "c")})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Ciclos) != 2 || !reflect.DeepEqual(o.Ciclos[0].Operaciones, []string{"a", "b"}) || !reflect.DeepEqual(o.Ciclos[1].Operaciones, []string{"c", "d"}) {
		t.Fatalf("ciclos = %+v", o.Ciclos)
	}
}

// Una dependencia estricta repetida como diferible sigue siendo estricta.
func TestDependenciaEstrictaNoSeVuelveDiferiblePorRepetirse(t *testing.T) {
	a := Operacion{ID: "a", Tipo: "crear-tabla", Dependencias: []Dependencia{{Operacion: "b"}, {Operacion: "b", Diferible: true}}}
	b := fk("b", "a")
	o, err := Ordenar([]Operacion{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Ciclos) != 1 || o.Ciclos[0].Resolucion != ResolucionClaveDiferida || !reflect.DeepEqual(o.Ciclos[0].Claves, []string{"b→a#clave"}) {
		t.Fatalf("solo b→a se difiere: %+v", o.Ciclos)
	}
}

func TestClasificarCambioTipoCadaRama(t *testing.T) {
	casos := []struct {
		a, d string
		w    CambioTipo
	}{
		{"int", "int", CambioIndeterminado},
		{"integer", "smallint", CambioReduce},
		{"tinyint", "bigint", CambioAmplia},
		{"BIGINT", "Int", CambioReduce},
		{"INTEGER", "int", CambioIndeterminado},
		{"numeric(10,2)", "numeric(12,2)", CambioAmplia},
		{"numeric(10,2)", "numeric(12,3)", CambioAmplia},
		{"numeric(10,2)", "numeric(10,3)", CambioAmplia},
		{"numeric(10,2)", "numeric(9,2)", CambioReduce},
		{"numeric(10,2)", "numeric(10,1)", CambioPerdida},
		{"numeric(10,2)", "numeric(11,1)", CambioPerdida},
		{"numeric(10,2)", "numeric(8,3)", CambioReduce},
		{"numeric(10,2)", "numeric(10,2)", CambioIndeterminado},
		{"decimal(10)", "decimal(12)", CambioIndeterminado},
		{"decimal(10,2)", "numeric(12,2)", CambioAmplia},
		{"decimal(10,2)", "decimal(12)", CambioIndeterminado},
		{"varchar(10)", "varchar", CambioIndeterminado},
		{"varchar", "varchar(10)", CambioIndeterminado},
		{"varchar(10)", "varchar(max)", CambioIndeterminado},
		{"varchar(10)", "text", CambioPerdida},
		{"character  varying(10)", "CHARACTER VARYING(20)", CambioAmplia},
		{"bigint", "!!", CambioIndeterminado},
		{"!!", "bigint", CambioIndeterminado},
		{"", "", CambioIndeterminado},
		{"char(5)", "char(5)", CambioIndeterminado},
		{"numeric(10, 2)", "numeric(12, 2)", CambioAmplia},
	}
	for _, c := range casos {
		if g := ClasificarCambioTipo(c.a, c.d); g != c.w {
			t.Errorf("%q → %q = %q, se esperaba %q", c.a, c.d, g, c.w)
		}
	}
}

func TestSeleccionarRegistraCadaAccionConSuMotivo(t *testing.T) {
	ev := func(o Operacion) Operacion { return Evaluar(o) }
	baja := ev(Operacion{ID: "baja", Tipo: OpCrearTabla})
	destr := ev(Operacion{ID: "destr", Tipo: OpBorrarTabla})
	indet := ev(Operacion{ID: "indet", Tipo: "desconocido"})
	indetRev := ev(Operacion{ID: "indetRev", Tipo: "desconocido"})
	dec := ev(Operacion{ID: "dec", Tipo: OpCrearTabla})
	dec.Decision = "con-perdida:x"
	decOk := ev(Operacion{ID: "decOk", Tipo: OpCrearTabla})
	decOk.Decision = "ambigua:y"
	revNormal := ev(Operacion{ID: "revNormal", Tipo: OpCrearTabla})
	sinEvaluar := Operacion{ID: "sinEvaluar", Tipo: OpCrearTabla}
	sinEvaluarOk := Operacion{ID: "sinEvaluarOk", Tipo: OpCrearTabla}
	bloq := ev(Operacion{ID: "bloq", Tipo: OpCrearTabla})
	bloq.Bloqueo = "sin-verificar:x"
	rev := ev(Operacion{ID: "rev", Tipo: OpCrearTabla, Dependencias: []Dependencia{{Operacion: "destr"}}})
	s := Seleccionar([]Operacion{baja, destr, indet, indetRev, dec, decOk, revNormal, sinEvaluar, sinEvaluarOk, bloq, rev},
		Autorizacion{Revision: []string{"indetRev", "revNormal", "sinEvaluarOk"}, Decisiones: []string{"decOk"}})
	estado := map[string]Estado{}
	motivo := map[string]string{}
	for _, e := range s.Entradas {
		estado[e.Operacion.ID], motivo[e.Operacion.ID] = e.Estado, e.Motivo
	}
	reg := map[string]Registro{}
	for _, r := range s.Registro {
		reg[r.Operacion] = r
	}
	casos := []struct {
		id     string
		estado Estado
		motivo string
		accion Accion
		texto  string
	}{
		{"baja", EstadoIncluida, "", AccionIncluida, ""},
		{"destr", EstadoExcluida, "destructiva", AccionExcluida, "destructiva"},
		{"indet", EstadoRevision, "indeterminada", AccionPendiente, "indeterminada"},
		{"indetRev", EstadoIncluida, "", AccionConfirmadaRevision, "indeterminada"},
		{"dec", EstadoRevision, "decision-pendiente:con-perdida:x", AccionPendiente, "decision-pendiente:con-perdida:x"},
		{"decOk", EstadoIncluida, "", AccionDecidida, "ambigua:y"},
		{"revNormal", EstadoIncluida, "", AccionIncluida, ""},
		{"sinEvaluar", EstadoRevision, "indeterminada", AccionPendiente, "indeterminada"},
		{"sinEvaluarOk", EstadoIncluida, "", AccionIncluida, ""},
		{"bloq", EstadoRevision, "sin-verificar:x", AccionPendiente, "sin-verificar:x"},
		{"rev", EstadoRevision, "depende-de:destr", AccionPendiente, "depende-de:destr"},
	}
	for _, c := range casos {
		if estado[c.id] != c.estado || motivo[c.id] != c.motivo || reg[c.id].Accion != c.accion || reg[c.id].Motivo != c.texto {
			t.Errorf("%s: estado %q motivo %q acción %q (%q); se esperaba %q %q %q (%q)", c.id, estado[c.id], motivo[c.id], reg[c.id].Accion, reg[c.id].Motivo, c.estado, c.motivo, c.accion, c.texto)
		}
	}
	// Solo cambia el riesgo o la reversibilidad: cualquiera de los dos basta para la revisión.
	soloRiesgo := Operacion{ID: "r", Tipo: OpCrearTabla, Riesgo: RiesgoIndeterminado, Reversibilidad: ReversibilidadEstructural}
	soloRev := Operacion{ID: "v", Tipo: OpCrearTabla, Riesgo: RiesgoBajo, Reversibilidad: ReversibilidadIndeterminada}
	for _, o := range []Operacion{soloRiesgo, soloRev} {
		if got := Seleccionar([]Operacion{o}, Autorizacion{}).Entradas[0].Estado; got != EstadoRevision {
			t.Errorf("%s indeterminada debe ir a revisión: %s", o.ID, got)
		}
		g := Seleccionar([]Operacion{o}, Autorizacion{Revision: []string{o.ID}})
		if g.Entradas[0].Estado != EstadoIncluida || g.Registro[0].Accion != AccionConfirmadaRevision {
			t.Errorf("%s confirmada: %+v", o.ID, g)
		}
	}
	// Una exclusión expresa sale como excluida por la persona.
	x := Seleccionar([]Operacion{baja}, Autorizacion{Excluidas: []string{"baja"}})
	if x.Entradas[0].Estado != EstadoExcluida || x.Entradas[0].Motivo != "excluida-por-la-persona" {
		t.Fatalf("excluida: %+v", x.Entradas[0])
	}
}

func TestArbolDeExclusionEnVariosNiveles(t *testing.T) {
	ops := []Operacion{op("a"), op("b", "a"), op("c", "a"), op("d", "b", "c"), op("e", "d"), op("f")}
	a := ArbolExclusion(ops, "a")
	if a.Raiz != "a" || len(a.Ramas) != 2 {
		t.Fatalf("árbol = %+v", a)
	}
	if got := a.Afectadas(); !slices.Equal(got, []string{"b", "c", "d", "e"}) {
		t.Fatalf("afectadas en anchura = %v", got)
	}
	if a.Ramas[0].Requisito != "a" || a.Ramas[0].Ramas[0].Requisito != "b" || a.Ramas[0].Ramas[0].Ramas[0].Operacion != "e" {
		t.Fatalf("requisitos: %+v", a.Ramas[0])
	}
	if got := ArbolExclusion(ops, "f").Afectadas(); len(got) != 0 {
		t.Fatalf("f no tiene dependientes: %v", got)
	}
}
