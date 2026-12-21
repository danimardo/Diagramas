package migrations

import (
	"slices"
	"testing"
)

func TestEvaluarTablaD0153(t *testing.T) {
	casos := []struct {
		nombre string
		op     Operacion
		riesgo Riesgo
		rev    Reversibilidad
		destr  bool
	}{
		{"crear tabla", Operacion{Tipo: OpCrearTabla}, RiesgoBajo, ReversibilidadEstructural, false},
		{"columna que admite nulos", Operacion{Tipo: OpAnadirColumna, Detalle: Detalle{Nula: true}}, RiesgoBajo, ReversibilidadEstructural, false},
		{"columna obligatoria (sin regla)", Operacion{Tipo: OpAnadirColumna}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
		{"indice no unico", Operacion{Tipo: OpCrearIndice}, RiesgoBajo, ReversibilidadEstructural, false},
		{"indice unico", Operacion{Tipo: OpCrearIndice, Detalle: Detalle{Unico: true}}, RiesgoMedio, ReversibilidadEstructural, false},
		{"unica", Operacion{Tipo: OpCrearUnica}, RiesgoMedio, ReversibilidadEstructural, false},
		{"clave foranea", Operacion{Tipo: OpCrearForanea}, RiesgoMedio, ReversibilidadEstructural, false},
		{"ampliar tipo", Operacion{Tipo: OpCambiarTipo, Detalle: Detalle{Cambio: CambioAmplia}}, RiesgoMedio, ReversibilidadCondicionada, false},
		{"reducir tipo", Operacion{Tipo: OpCambiarTipo, Detalle: Detalle{Cambio: CambioReduce}}, RiesgoAlto, ReversibilidadDependienteCopia, false},
		{"hacer obligatoria", Operacion{Tipo: OpCambiarNulidad}, RiesgoAlto, ReversibilidadCondicionada, false},
		{"admitir nulos (sin regla)", Operacion{Tipo: OpCambiarNulidad, Detalle: Detalle{Nula: true}}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
		{"renombrar columna", Operacion{Tipo: OpRenombrarColumna}, RiesgoAlto, ReversibilidadCondicionada, false},
		{"renombrar tabla", Operacion{Tipo: OpRenombrarTabla}, RiesgoAlto, ReversibilidadCondicionada, false},
		{"borrar tabla", Operacion{Tipo: OpBorrarTabla}, RiesgoCritico, ReversibilidadDependienteCopia, true},
		{"borrar columna", Operacion{Tipo: OpBorrarColumna}, RiesgoCritico, ReversibilidadDependienteCopia, true},
		{"tipo con perdida", Operacion{Tipo: OpCambiarTipo, Detalle: Detalle{Cambio: CambioPerdida}}, RiesgoCritico, ReversibilidadDependienteCopia, true},
		{"tipo sin clasificar", Operacion{Tipo: OpCambiarTipo}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
		{"rutina", Operacion{Tipo: OpCrearRutina}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
		{"trigger", Operacion{Tipo: OpCrearDisparador}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
		{"sin regla", Operacion{Tipo: "inventada"}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
		{"vista con dependencias desconocidas", Operacion{Tipo: OpCrearVista, DependenciasDesconocidas: true}, RiesgoIndeterminado, ReversibilidadIndeterminada, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			o := Evaluar(c.op)
			if o.Riesgo != c.riesgo || o.Reversibilidad != c.rev || o.Destructiva != c.destr {
				t.Fatalf("Evaluar = %s/%s/%v, se esperaba %s/%s/%v", o.Riesgo, o.Reversibilidad, o.Destructiva, c.riesgo, c.rev, c.destr)
			}
		})
	}
}

func opr(id, tipo string, deps ...string) Operacion {
	o := Evaluar(Operacion{ID: id, Tipo: tipo, Objeto: id})
	for _, d := range deps {
		o.Dependencias = append(o.Dependencias, Dependencia{Operacion: d})
	}
	return o
}

func estados(s Seleccion) map[string]Estado {
	m := map[string]Estado{}
	for _, e := range s.Entradas {
		m[e.Operacion.ID] = e.Estado
	}
	return m
}

func TestSeleccionarDestructivasExcluidasPorDefecto(t *testing.T) {
	ops := []Operacion{opr("t", OpCrearTabla), opr("b", OpBorrarColumna)}
	s := Seleccionar(ops, Autorizacion{})
	if e := estados(s); e["t"] != EstadoIncluida || e["b"] != EstadoExcluida {
		t.Fatalf("estados = %v", e)
	}
	if len(s.Registro) == 0 {
		t.Fatal("la exclusión de la destructiva debe registrarse")
	}
}

func TestSeleccionarAutorizacionSelectivaSeRegistra(t *testing.T) {
	ops := []Operacion{opr("b1", OpBorrarColumna), opr("b2", OpBorrarTabla)}
	s := Seleccionar(ops, Autorizacion{Destructivas: []string{"b2"}})
	if e := estados(s); e["b1"] != EstadoExcluida || e["b2"] != EstadoIncluida {
		t.Fatalf("la autorización es por operación, no global: %v", e)
	}
	var reg []Registro
	for _, r := range s.Registro {
		if r.Operacion == "b2" {
			reg = append(reg, r)
		}
	}
	if len(reg) != 1 || reg[0].Accion != AccionAutorizada {
		t.Fatalf("la autorización de b2 no consta: %+v", s.Registro)
	}
}

func TestSeleccionarIndeterminadasARevisionHastaConfirmar(t *testing.T) {
	ops := []Operacion{opr("r", OpCrearRutina), opr("t", OpCrearTabla)}
	s := Seleccionar(ops, Autorizacion{})
	if e := estados(s); e["r"] != EstadoRevision || e["t"] != EstadoIncluida {
		t.Fatalf("estados = %v", e)
	}
	s = Seleccionar(ops, Autorizacion{Revision: []string{"r"}})
	if e := estados(s); e["r"] != EstadoIncluida {
		t.Fatalf("confirmada expresamente debe incluirse: %v", e)
	}
	found := false
	for _, r := range s.Registro {
		found = found || (r.Operacion == "r" && r.Accion == AccionConfirmadaRevision)
	}
	if !found {
		t.Fatal("la confirmación de revisión manual debe registrarse")
	}
}

func TestSeleccionarBloqueoNoSeAutorizaDesdeLaAplicacion(t *testing.T) {
	o := opr("c", OpCambiarTipo)
	o.Riesgo, o.Reversibilidad = RiesgoMedio, ReversibilidadCondicionada
	o.Bloqueo = "sin-verificar"
	s := Seleccionar([]Operacion{o}, Autorizacion{Revision: []string{"c"}, Destructivas: []string{"c"}, Decisiones: []string{"c"}})
	if e := estados(s); e["c"] != EstadoRevision {
		t.Fatalf("una fila sin verificar no se aplica ni con autorización: %v", e)
	}
	if s.Entradas[0].Motivo != "sin-verificar" {
		t.Fatalf("el motivo debe ser visible: %q", s.Entradas[0].Motivo)
	}
}

func TestSeleccionarDecisionExplicita(t *testing.T) {
	o := opr("p", OpCambiarTipo)
	o.Riesgo, o.Reversibilidad = RiesgoMedio, ReversibilidadCondicionada
	o.Decision = "con-perdida"
	if e := estados(Seleccionar([]Operacion{o}, Autorizacion{})); e["p"] != EstadoRevision {
		t.Fatalf("sin decisión debe quedar en revisión: %v", e)
	}
	if e := estados(Seleccionar([]Operacion{o}, Autorizacion{Decisiones: []string{"p"}})); e["p"] != EstadoIncluida {
		t.Fatalf("con decisión explícita debe incluirse: %v", e)
	}
}

func TestSeleccionarDependientesNoSeVenListos(t *testing.T) {
	ops := []Operacion{opr("tabla", OpBorrarTabla), opr("fk", OpCrearUnica, "tabla"), opr("otra", OpCrearTabla)}
	s := Seleccionar(ops, Autorizacion{})
	e := estados(s)
	if e["tabla"] != EstadoExcluida || e["fk"] != EstadoRevision || e["otra"] != EstadoIncluida {
		t.Fatalf("estados = %v", e)
	}
	for _, x := range s.Entradas {
		if x.Operacion.ID == "fk" && x.Motivo != "depende-de:tabla" {
			t.Fatalf("motivo = %q", x.Motivo)
		}
	}
}

func TestArbolExclusion(t *testing.T) {
	ops := []Operacion{opr("t", OpCrearTabla), opr("u", OpCrearUnica, "t"), opr("f", OpCrearForanea, "u"), opr("x", OpCrearTabla)}
	a := ArbolExclusion(ops, "t")
	if a.Raiz != "t" || len(a.Ramas) != 1 || a.Ramas[0].Operacion != "u" || a.Ramas[0].Requisito != "t" {
		t.Fatalf("árbol = %+v", a)
	}
	if h := a.Ramas[0].Ramas; len(h) != 1 || h[0].Operacion != "f" || h[0].Requisito != "u" {
		t.Fatalf("la rama indirecta debe indicar el requisito que falta: %+v", h)
	}
	if !slices.Equal(a.Afectadas(), []string{"u", "f"}) {
		t.Fatalf("afectadas = %v", a.Afectadas())
	}
	if b := ArbolExclusion(ops, "x"); len(b.Ramas) != 0 {
		t.Fatalf("x no tiene dependientes: %+v", b)
	}
}

func TestClasificarCambioTipo(t *testing.T) {
	casos := []struct {
		a, d string
		w    CambioTipo
	}{
		{"varchar(10)", "varchar(20)", CambioAmplia},
		{"varchar(20)", "varchar(10)", CambioReduce},
		{"varchar(10)", "varchar(10)", CambioIndeterminado},
		{"smallint", "integer", CambioAmplia},
		{"bigint", "int", CambioReduce},
		{"decimal(10,2)", "decimal(12,2)", CambioAmplia},
		{"decimal(10,2)", "decimal(10,1)", CambioPerdida},
		{"int", "varchar(10)", CambioPerdida},
		{"text", "int", CambioPerdida},
	}
	for _, c := range casos {
		if g := ClasificarCambioTipo(c.a, c.d); g != c.w {
			t.Errorf("%s → %s = %q, se esperaba %q", c.a, c.d, g, c.w)
		}
	}
}
