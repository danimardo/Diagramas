package migrations

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func op(id string, deps ...string) Operacion {
	o := Operacion{ID: id, Tipo: "crear-tabla", Objeto: id}
	for _, d := range deps {
		o.Dependencias = append(o.Dependencias, Dependencia{Operacion: d})
	}
	return o
}

// fk crea una operación de tabla con claves foráneas diferibles.
func fk(id string, refs ...string) Operacion {
	o := Operacion{ID: id, Tipo: "crear-tabla", Objeto: id}
	for _, r := range refs {
		o.Dependencias = append(o.Dependencias, Dependencia{Operacion: r, Diferible: true})
	}
	return o
}

func vista(id string, deps ...string) Operacion {
	o := op(id, deps...)
	o.Tipo = "crear-vista"
	return o
}

func ids(ops []Operacion) []string {
	r := make([]string, 0, len(ops))
	for _, o := range ops {
		r = append(r, o.ID)
	}
	return r
}

func idsRevision(p []Pendiente) []string {
	r := make([]string, 0, len(p))
	for _, x := range p {
		r = append(r, x.Operacion.ID)
	}
	return r
}

func posicion(t *testing.T, ops []Operacion, id string) int {
	t.Helper()
	i := slices.IndexFunc(ops, func(o Operacion) bool { return o.ID == id })
	if i < 0 {
		t.Fatalf("falta %q en %v", id, ids(ops))
	}
	return i
}

func TestOrdenSinDependenciasConservaLaEntrada(t *testing.T) {
	o, err := Ordenar([]Operacion{op("c"), op("a"), op("b")})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(o.Principal); !reflect.DeepEqual(got, []string{"c", "a", "b"}) {
		t.Fatalf("orden = %v, se esperaba el de entrada", got)
	}
	if len(o.Revision) != 0 || len(o.Ciclos) != 0 {
		t.Fatalf("no se esperaba revisión ni ciclos: %+v", o)
	}
}

func TestOrdenTopologicoEstable(t *testing.T) {
	// d depende de b y c; b y c dependen de a; e es independiente.
	ops := []Operacion{op("d", "b", "c"), op("e"), op("c", "a"), op("b", "a"), op("a")}
	o, err := Ordenar(ops)
	if err != nil {
		t.Fatal(err)
	}
	// Entre listas, gana la posición de entrada: e (1.º disponible), luego a, c, b, d.
	if got := ids(o.Principal); !reflect.DeepEqual(got, []string{"e", "a", "c", "b", "d"}) {
		t.Fatalf("orden = %v", got)
	}
	// Repetir da lo mismo y no modifica la entrada.
	copia := slices.Clone(ops)
	o2, _ := Ordenar(ops)
	if !reflect.DeepEqual(o, o2) || !reflect.DeepEqual(ops, copia) {
		t.Fatal("el resultado no es determinista o se modificó la entrada")
	}
}

func TestOrdenDependenciaExternaSeDaPorSatisfecha(t *testing.T) {
	o, err := Ordenar([]Operacion{op("b", "existente")})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(o.Principal); !reflect.DeepEqual(got, []string{"b"}) || len(o.Revision) != 0 {
		t.Fatalf("resultado = %+v", o)
	}
}

func TestOrdenEntradaNoValida(t *testing.T) {
	casos := map[string][]Operacion{
		"identificador vacío":    {op("")},
		"identificador repetido": {op("a"), op("a")},
	}
	for nombre, ops := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Ordenar(ops); !errors.Is(err, ErrOperacionNoValida) {
				t.Fatalf("err = %v, se esperaba ErrOperacionNoValida", err)
			}
		})
	}
}

func TestCicloDeClavesForaneasSeResuelveAnadiendoLaClaveDespues(t *testing.T) {
	// clientes ↔ pedidos; facturas depende de pedidos de forma estricta.
	ops := []Operacion{fk("clientes", "pedidos"), fk("pedidos", "clientes"), op("facturas", "pedidos")}
	o, err := Ordenar(ops)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Revision) != 0 {
		t.Fatalf("un ciclo de claves no debe ir a revisión: %v", idsRevision(o.Revision))
	}
	if len(o.Ciclos) != 1 || o.Ciclos[0].Resolucion != ResolucionClaveDiferida {
		t.Fatalf("ciclos = %+v", o.Ciclos)
	}
	if got := o.Ciclos[0].Operaciones; !reflect.DeepEqual(got, []string{"clientes", "pedidos"}) {
		t.Fatalf("operaciones del ciclo = %v", got)
	}
	if len(o.Ciclos[0].Claves) != 2 {
		t.Fatalf("claves diferidas = %v, se esperaban 2", o.Ciclos[0].Claves)
	}
	if len(o.Principal) != 5 {
		t.Fatalf("principal = %v, se esperaban 3 operaciones y 2 claves", ids(o.Principal))
	}
	for _, c := range o.Ciclos[0].Claves {
		k := o.Principal[posicion(t, o.Principal, c)]
		if k.Tipo != TipoClaveDiferida {
			t.Fatalf("tipo de %q = %q", c, k.Tipo)
		}
		if posicion(t, o.Principal, c) < posicion(t, o.Principal, "clientes") || posicion(t, o.Principal, c) < posicion(t, o.Principal, "pedidos") {
			t.Fatalf("la clave %q precede a una tabla del ciclo: %v", c, ids(o.Principal))
		}
		for _, d := range k.Dependencias {
			if d.Diferible {
				t.Fatalf("la clave diferida no debe depender de forma diferible: %+v", k)
			}
		}
	}
	if posicion(t, o.Principal, "facturas") < posicion(t, o.Principal, "pedidos") {
		t.Fatalf("facturas precede a pedidos: %v", ids(o.Principal))
	}
}

func TestCicloDeTresTablas(t *testing.T) {
	o, err := Ordenar([]Operacion{fk("a", "b"), fk("b", "c"), fk("c", "a")})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Revision) != 0 || len(o.Ciclos) != 1 || len(o.Ciclos[0].Operaciones) != 3 || len(o.Principal) != 6 {
		t.Fatalf("resultado = %+v", o)
	}
}

func TestClaveASiMismaNoEsCiclo(t *testing.T) {
	o, err := Ordenar([]Operacion{fk("empleados", "empleados")})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Ciclos) != 0 || len(o.Revision) != 0 || !reflect.DeepEqual(ids(o.Principal), []string{"empleados"}) {
		t.Fatalf("la auto-referencia va en la propia tabla: %+v", o)
	}
}

func TestCicloEntreVistasVaARevisionManual(t *testing.T) {
	ops := []Operacion{op("t"), vista("v1", "v2"), vista("v2", "v1"), vista("v3", "v1"), op("u", "t")}
	o, err := Ordenar(ops)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(o.Principal); !reflect.DeepEqual(got, []string{"t", "u"}) {
		t.Fatalf("principal = %v, las independientes deben seguir", got)
	}
	motivos := map[string]MotivoRevision{}
	for _, p := range o.Revision {
		motivos[p.Operacion.ID] = p.Motivo
	}
	if motivos["v1"] != MotivoCiclo || motivos["v2"] != MotivoCiclo || motivos["v3"] != MotivoDependeDeRevision || len(motivos) != 3 {
		t.Fatalf("revisión = %v", motivos)
	}
	if len(o.Ciclos) != 1 || o.Ciclos[0].Resolucion != ResolucionRevisionManual || len(o.Ciclos[0].Claves) != 0 {
		t.Fatalf("ciclos = %+v", o.Ciclos)
	}
}

func TestCicloMixtoConDependenciaEstrictaNoSeResuelveSolo(t *testing.T) {
	// a ↔ b con una clave, pero a además necesita b de forma estricta y b
	// necesita a: aplazar la clave no rompe el ciclo.
	a := fk("a", "b")
	a.Dependencias = append(a.Dependencias, Dependencia{Operacion: "b"})
	o, err := Ordenar([]Operacion{a, op("b", "a")})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Principal) != 0 || !reflect.DeepEqual(idsRevision(o.Revision), []string{"a", "b"}) {
		t.Fatalf("resultado = %+v", o)
	}
	if len(o.Ciclos) != 1 || o.Ciclos[0].Resolucion != ResolucionRevisionManual {
		t.Fatalf("ciclos = %+v", o.Ciclos)
	}
}

func TestClaveDiferibleResolubleConDependenciaEstrictaEnUnSentido(t *testing.T) {
	// a ↔ b por claves y b necesita a de forma estricta: se crea a, después b
	// y al final la clave de a hacia b.
	b := fk("b", "a")
	b.Dependencias = append(b.Dependencias, Dependencia{Operacion: "a"})
	o, err := Ordenar([]Operacion{fk("a", "b"), b})
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(o.Principal); !reflect.DeepEqual(got, []string{"a", "b", "a→b#clave"}) || len(o.Revision) != 0 {
		t.Fatalf("resultado = %+v", o)
	}
}

func TestDependenciasDesconocidasVanARevisionConSusDependientes(t *testing.T) {
	rutina := Operacion{ID: "r", Tipo: "crear-rutina", Objeto: "r", DependenciasDesconocidas: true}
	ops := []Operacion{op("t"), rutina, op("trg", "r", "t"), op("x", "t")}
	o, err := Ordenar(ops)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(o.Principal); !reflect.DeepEqual(got, []string{"t", "x"}) {
		t.Fatalf("principal = %v", got)
	}
	if got := idsRevision(o.Revision); !reflect.DeepEqual(got, []string{"r", "trg"}) {
		t.Fatalf("revisión = %v", got)
	}
	if o.Revision[0].Motivo != MotivoDependenciaDesconocida || o.Revision[1].Motivo != MotivoDependeDeRevision {
		t.Fatalf("motivos = %v, %v", o.Revision[0].Motivo, o.Revision[1].Motivo)
	}
}

func TestDependenciaPropiaNoDiferibleEsCiclo(t *testing.T) {
	o, err := Ordenar([]Operacion{op("a", "a")})
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Principal) != 0 || len(o.Revision) != 1 || o.Revision[0].Motivo != MotivoCiclo {
		t.Fatalf("resultado = %+v", o)
	}
}
