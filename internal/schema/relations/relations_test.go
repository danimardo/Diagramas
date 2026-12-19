package relations

import (
	"reflect"
	"slices"
	"strconv"
	"testing"

	"diagramas/internal/validation"
)

func tabla(esquema, nombre string, cols ...Columna) Tabla {
	return Tabla{ID: "tabla:" + esquema + "." + nombre, Esquema: esquema, Nombre: nombre, Columnas: cols}
}

func pk(nombre, tipo string) Columna    { return Columna{Nombre: nombre, Tipo: tipo, PK: true} }
func col(nombre, tipo string) Columna   { return Columna{Nombre: nombre, Tipo: tipo} }
func ext(t string, c ...string) Extremo { return Extremo{Tabla: t, Columnas: c} }

func esquemaSugerencias() Esquema {
	return Esquema{Tablas: []Tabla{
		tabla("public", "clientes", pk("id", "integer"), col("nombre", "varchar")),
		tabla("public", "pedidos", pk("id", "integer"), col("clientes_id", "int"), col("id_clientes", "integer"), col("cliente_id", "integer"), col("nota", "text")),
		tabla("public", "facturas", pk("id", "integer"), col("pedidos_id", "varchar"), col("cliente_id", "integer")),
	}, Relaciones: []Relacion{
		// facturas.cliente_id ya es física: no se sugiere.
		{ID: "r1", Tipo: Fisica, Origen: ext("tabla:public.facturas", "cliente_id"), Destino: ext("tabla:public.clientes", "id")},
	}}
}

// RF-055: sugerencias por nombre, tipo y clave, cada una con su motivo.
func TestSugerirConMotivo(t *testing.T) {
	s := Sugerir(esquemaSugerencias(), nil)
	type clave struct{ origen, columna, destino, motivo string }
	var got []clave
	for _, x := range s {
		if x.Estado != Propuesta || x.Relacion.Tipo != Sugerida || x.ID == "" {
			t.Errorf("sugerencia = %+v", x)
		}
		got = append(got, clave{x.Relacion.Origen.Tabla, x.Relacion.Origen.Columnas[0], x.Relacion.Destino.Tabla, x.Motivo})
	}
	want := []clave{
		{"tabla:public.pedidos", "cliente_id", "tabla:public.clientes", MotivoSingularID},
		{"tabla:public.pedidos", "clientes_id", "tabla:public.clientes", MotivoTablaID},
		{"tabla:public.pedidos", "id_clientes", "tabla:public.clientes", MotivoIDTabla},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sugerencias = %+v\nse esperaba %+v", got, want)
	}
	// facturas.pedidos_id es varchar y pedidos.id integer: tipos
	// incompatibles, sin sugerencia; facturas.cliente_id ya es física.
}

// Determinismo: la misma entrada da las mismas sugerencias con los mismos
// identificadores.
func TestSugerirDeterminista(t *testing.T) {
	a, b := Sugerir(esquemaSugerencias(), nil), Sugerir(esquemaSugerencias(), nil)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("las sugerencias cambian entre dos llamadas")
	}
}

// Las decisiones guardadas en el proyecto se respetan: rechazada y oculta
// se devuelven con su estado y no vuelven a proponerse.
func TestSugerirConDecisiones(t *testing.T) {
	s := Sugerir(esquemaSugerencias(), nil)
	dec := map[string]Estado{s[0].ID: Rechazada, s[1].ID: Oculta}
	s2 := Sugerir(esquemaSugerencias(), dec)
	if s2[0].Estado != Rechazada || s2[1].Estado != Oculta || s2[2].Estado != Propuesta {
		t.Fatalf("estados = %v %v %v", s2[0].Estado, s2[1].Estado, s2[2].Estado)
	}
}

// CA-055: aceptar convierte la sugerencia en relación lógica, sin clave
// foránea; al reabrir con la relación lógica guardada ya no se sugiere.
func TestAceptarDaRelacionLogica(t *testing.T) {
	e := esquemaSugerencias()
	s := Sugerir(e, nil)[0]
	r, err := Aceptar(s)
	if err != nil {
		t.Fatal(err)
	}
	if r.Tipo != Logica || r.EsClaveForanea() || r.Origen.Tabla != s.Relacion.Origen.Tabla {
		t.Fatalf("relación = %+v", r)
	}
	e.Relaciones = append(e.Relaciones, r)
	for _, x := range Sugerir(e, map[string]Estado{s.ID: Aceptada}) {
		if x.ID == s.ID {
			t.Fatalf("la sugerencia aceptada vuelve a proponerse: %+v", x)
		}
	}
	// Una sugerencia ya rechazada no se puede aceptar sin volver a proponerla.
	s.Estado = Rechazada
	if _, err := Aceptar(s); !validation.Es(err, CodigoEstadoNoValido) {
		t.Fatalf("error = %v", err)
	}
}

func TestDecidir(t *testing.T) {
	s := Sugerir(esquemaSugerencias(), nil)[0]
	for _, d := range []Decision{DecisionAceptar, DecisionRechazar, DecisionOcultar} {
		x, err := Decidir(s, d)
		if err != nil || x.Estado == Propuesta {
			t.Fatalf("Decidir(%s) = %+v, %v", d, x, err)
		}
	}
	if _, err := Decidir(s, "borrar"); !validation.Es(err, CodigoDecisionNoValida) {
		t.Fatalf("error = %v", err)
	}
}

func TestTiposCompatibles(t *testing.T) {
	casos := []struct {
		a, b string
		ok   bool
	}{
		{"int", "integer", true}, {"INTEGER", "int4", true}, {"varchar(255)", "text", true},
		{"bigint", "int8", true}, {"integer", "varchar", false}, {"", "integer", true}, {"uuid", "uuid", true},
	}
	for _, c := range casos {
		if TiposCompatibles(c.a, c.b) != c.ok {
			t.Errorf("TiposCompatibles(%q, %q) != %v", c.a, c.b, c.ok)
		}
	}
}

// ciclo A → B → C → A de CA-055c, con D colgando de B en otro esquema.
func esquemaCiclo() Esquema {
	return Esquema{Tablas: []Tabla{
		tabla("public", "a", pk("id", "int"), col("c_id", "int")),
		tabla("public", "b", pk("id", "int"), col("a_id", "int")),
		tabla("public", "c", pk("id", "int"), col("b_id", "int")),
		tabla("otro", "d", pk("id", "int"), col("b_id", "int")),
	}, Relaciones: []Relacion{
		// origen → destino: el origen referencia al destino.
		{ID: "ab", Tipo: Fisica, Origen: ext("tabla:public.b", "a_id"), Destino: ext("tabla:public.a", "id")},
		{ID: "bc", Tipo: Fisica, Origen: ext("tabla:public.c", "b_id"), Destino: ext("tabla:public.b", "id")},
		{ID: "ca", Tipo: Logica, Origen: ext("tabla:public.a", "c_id"), Destino: ext("tabla:public.c", "id")},
		{ID: "db", Tipo: Fisica, Origen: ext("tabla:otro.d", "b_id"), Destino: ext("tabla:public.b", "id")},
	}}
}

func ids(r Resultado) []string {
	out := make([]string, len(r.Tablas))
	for i, n := range r.Tablas {
		out[i] = n.ID
	}
	return out
}

// CA-055c: previsualización a uno y dos niveles en cada dirección y tres
// niveles sin duplicar A.
func TestExplorarCiclo(t *testing.T) {
	e := esquemaCiclo()
	casos := []struct {
		nombre string
		x      Exploracion
		want   []string
	}{
		// a referencia a c (ca): ascendente sigue origen → destino.
		{"asc-1", Exploracion{Origen: "tabla:public.a", Profundidad: 1, Direccion: Ascendente}, []string{"tabla:public.a", "tabla:public.c"}},
		{"asc-2", Exploracion{Origen: "tabla:public.a", Profundidad: 2, Direccion: Ascendente}, []string{"tabla:public.a", "tabla:public.c", "tabla:public.b"}},
		{"desc-1", Exploracion{Origen: "tabla:public.a", Profundidad: 1, Direccion: Descendente}, []string{"tabla:public.a", "tabla:public.b"}},
		{"desc-2", Exploracion{Origen: "tabla:public.a", Profundidad: 2, Direccion: Descendente}, []string{"tabla:public.a", "tabla:public.b", "tabla:otro.d", "tabla:public.c"}},
		{"ambas-1", Exploracion{Origen: "tabla:public.a", Profundidad: 1, Direccion: Ambas}, []string{"tabla:public.a", "tabla:public.b", "tabla:public.c"}},
		{"asc-3", Exploracion{Origen: "tabla:public.a", Profundidad: 3, Direccion: Ascendente}, []string{"tabla:public.a", "tabla:public.c", "tabla:public.b"}},
		{"ambas-3", Exploracion{Origen: "tabla:public.a", Profundidad: 3, Direccion: Ambas}, []string{"tabla:public.a", "tabla:public.b", "tabla:public.c", "tabla:otro.d"}},
		// Filtros: solo físicas corta ca; solo el esquema public deja fuera d.
		{"fisicas", Exploracion{Origen: "tabla:public.a", Profundidad: 3, Direccion: Ascendente, Tipos: []TipoRelacion{Fisica}}, []string{"tabla:public.a"}},
		{"esquema", Exploracion{Origen: "tabla:public.a", Profundidad: 3, Direccion: Ambas, Esquemas: []string{"public"}}, []string{"tabla:public.a", "tabla:public.b", "tabla:public.c"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r, err := Explorar(e, c.x)
			if err != nil {
				t.Fatal(err)
			}
			if got := ids(r); !slices.Equal(got, c.want) {
				t.Fatalf("tablas = %v; se esperaba %v", got, c.want)
			}
			for _, n := range r.Tablas[1:] {
				if n.Nivel < 1 || n.Nivel > c.x.Profundidad {
					t.Fatalf("nivel fuera de rango: %+v", n)
				}
			}
		})
	}
}

func TestExplorarRelacionesDelResultado(t *testing.T) {
	r, err := Explorar(esquemaCiclo(), Exploracion{Origen: "tabla:public.a", Profundidad: 3, Direccion: Ambas, Esquemas: []string{"public"}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Relaciones, []string{"ab", "bc", "ca"}) {
		t.Fatalf("relaciones = %v", r.Relaciones)
	}
}

// Cancelar la previsualización deja la vista intacta: Explorar no modifica
// el esquema ni la vista; solo Incorporar la cambia, sin duplicar.
func TestExplorarSinEfectosEIncorporar(t *testing.T) {
	e := esquemaCiclo()
	antes := esquemaCiclo()
	vista := []string{"tabla:public.a", "tabla:public.b"}
	copia := slices.Clone(vista)
	r, err := Explorar(e, Exploracion{Origen: "tabla:public.a", Profundidad: 3, Direccion: Ambas})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e, antes) || !slices.Equal(vista, copia) {
		t.Fatal("la previsualización modificó el esquema o la vista")
	}
	nueva := Incorporar(vista, r)
	if !slices.Equal(nueva, []string{"tabla:public.a", "tabla:public.b", "tabla:public.c", "tabla:otro.d"}) {
		t.Fatalf("vista = %v", nueva)
	}
	if !slices.Equal(vista, copia) {
		t.Fatal("Incorporar modificó la vista de entrada")
	}
}

func TestExplorarErrores(t *testing.T) {
	e := esquemaCiclo()
	casos := map[string]struct {
		x      Exploracion
		codigo string
	}{
		"origen":      {Exploracion{Origen: "tabla:public.z", Profundidad: 1, Direccion: Ambas}, CodigoOrigenDesconocido},
		"profundidad": {Exploracion{Origen: "tabla:public.a", Profundidad: MaxProfundidad + 1, Direccion: Ambas}, validation.CodigoTope},
		"cero":        {Exploracion{Origen: "tabla:public.a", Profundidad: 0, Direccion: Ambas}, CodigoExploracionNoValida},
		"direccion":   {Exploracion{Origen: "tabla:public.a", Profundidad: 1, Direccion: "lateral"}, CodigoExploracionNoValida},
		"tipo":        {Exploracion{Origen: "tabla:public.a", Profundidad: 1, Direccion: Ambas, Tipos: []TipoRelacion{"rara"}}, CodigoExploracionNoValida},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Explorar(e, c.x); !validation.Es(err, c.codigo) {
				t.Fatalf("error = %v; se esperaba %s", err, c.codigo)
			}
		})
	}
}

// Un grafo grande y muy conectado termina y no repite tablas.
func TestExplorarGrafoGrande(t *testing.T) {
	var e Esquema
	const n = 2000
	for i := range n {
		e.Tablas = append(e.Tablas, tabla("public", "t"+strconv.Itoa(i), pk("id", "int")))
	}
	for i := range n {
		for _, j := range []int{(i + 1) % n, (i * 7) % n, (i * 13) % n} {
			e.Relaciones = append(e.Relaciones, Relacion{ID: "r" + strconv.Itoa(i) + "-" + strconv.Itoa(j), Tipo: Fisica, Origen: ext("tabla:public.t"+strconv.Itoa(i), "id"), Destino: ext("tabla:public.t"+strconv.Itoa(j), "id")})
		}
	}
	r, err := Explorar(e, Exploracion{Origen: "tabla:public.t0", Profundidad: MaxProfundidad, Direccion: Ambas})
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]bool{}
	for _, x := range r.Tablas {
		if vistos[x.ID] {
			t.Fatalf("tabla repetida: %s", x.ID)
		}
		vistos[x.ID] = true
	}
}
