package migrations

// 015 T017 · Pruebas añadidas tras clasificar los mutantes vivos de Gremlins
// en simulacion.go (TST-003).

import (
	"errors"

	"context"
	"diagramas/internal/validation"
	"slices"
	"testing"
	"time"
)

func modeloConRelaciones() Modelo {
	return Modelo{Tablas: []TablaModelo{
		{Esquema: "p", Nombre: "padre", Columnas: []ColumnaDef{{Nombre: "id", Tipo: "integer"}}, Clave: []string{"id"}},
		{Esquema: "p", Nombre: "hija", Columnas: []ColumnaDef{{Nombre: "id", Tipo: "integer"}, {Nombre: "padre_id", Tipo: "integer"}},
			Foraneas: []ForaneaModelo{{Nombre: "fk", Columnas: []string{"padre_id"}, RefEsquema: "p", RefTabla: "padre", RefColumnas: []string{"id"}}}},
		{Esquema: "q", Nombre: "padre", Columnas: []ColumnaDef{{Nombre: "id", Tipo: "integer"}}},
		{Esquema: "p", Nombre: "auto", Columnas: []ColumnaDef{{Nombre: "id", Tipo: "integer"}, {Nombre: "sup", Tipo: "integer"}},
			Foraneas: []ForaneaModelo{{Nombre: "fka", Columnas: []string{"sup"}, RefEsquema: "p", RefTabla: "auto", RefColumnas: []string{"id"}}, {Nombre: "fkb", Columnas: []string{"sup"}, RefEsquema: "p", RefTabla: "auto", RefColumnas: []string{"id"}}}},
	}}
}

func TestResumirCuentaTablasColumnasYRelaciones(t *testing.T) {
	r := modeloConRelaciones().Resumir()
	if r.Tablas != 4 || r.Columnas != 6 || r.Relaciones != 3 {
		t.Fatalf("resumen = %+v", r)
	}
}

func simula(t *testing.T, m Modelo, ops ...Operacion) ResultadoSim {
	t.Helper()
	r, err := Simular(context.Background(), m, ops)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSimularAdvierteSoloLasOperacionesIndeterminadas(t *testing.T) {
	ok := opd("ok", OpCrearTabla, Detalle{Esquema: "p", Tabla: "nueva"})
	desc := opd("desc", OpCrearRutina, Detalle{})
	soloRiesgo := Operacion{ID: "r", Tipo: OpCrearTabla, Detalle: Detalle{Esquema: "p", Tabla: "t1"}, Riesgo: RiesgoIndeterminado, Reversibilidad: ReversibilidadEstructural}
	soloRev := Operacion{ID: "v", Tipo: OpCrearTabla, Detalle: Detalle{Esquema: "p", Tabla: "t2"}, Riesgo: RiesgoBajo, Reversibilidad: ReversibilidadIndeterminada}
	r := simula(t, Modelo{}, ok, desc, soloRiesgo, soloRev)
	if !slices.Equal(r.Advertencias, []string{"desc", "r", "v"}) || len(r.Correctas) != 4 {
		t.Fatalf("advertencias = %v, correctas = %v", r.Advertencias, r.Correctas)
	}
}

func TestSimularRenombrarTabla(t *testing.T) {
	m := modeloConRelaciones()
	r := simula(t, m, opd("ren", OpRenombrarTabla, Detalle{Esquema: "p", Tabla: "padre", Nuevo: "madre"}))
	if len(r.Errores) != 0 {
		t.Fatalf("errores: %+v", r.Errores)
	}
	var hija, otra TablaModelo
	for _, tb := range r.Modelo.Tablas {
		switch tb.Esquema + "." + tb.Nombre {
		case "p.hija":
			hija = tb
		case "q.padre":
			otra = tb
		}
	}
	if hija.Foraneas[0].RefTabla != "madre" || otra.Nombre != "padre" {
		t.Fatalf("la clave foránea sigue a la tabla renombrada: %+v", hija.Foraneas)
	}
	// Una tabla de otro esquema con el mismo nombre no se toca.
	r2 := simula(t, m, opd("ren", OpRenombrarTabla, Detalle{Esquema: "q", Tabla: "padre", Nuevo: "madre"}))
	for _, tb := range r2.Modelo.Tablas {
		if tb.Nombre == "hija" && tb.Foraneas[0].RefTabla != "padre" {
			t.Fatalf("la clave de p.hija apunta a p.padre y no cambia: %+v", tb.Foraneas)
		}
	}
	// Renombrar a un nombre existente en el mismo esquema es un error; en otro esquema no.
	e := simula(t, m, opd("ren", OpRenombrarTabla, Detalle{Esquema: "p", Tabla: "padre", Nuevo: "hija"}))
	if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimDestinoExiste || e.Errores[0].Parametros["tabla"] != "hija" {
		t.Fatalf("destino existente: %+v", e.Errores)
	}
	otroEsq := simula(t, m, opd("ren", OpRenombrarTabla, Detalle{Esquema: "p", Tabla: "hija", Nuevo: "q_padre"}))
	if len(otroEsq.Errores) != 0 {
		t.Fatalf("%+v", otroEsq.Errores)
	}
	sinTabla := simula(t, m, opd("ren", OpRenombrarTabla, Detalle{Esquema: "p", Tabla: "nadie", Nuevo: "x"}))
	if len(sinTabla.Errores) != 1 || sinTabla.Errores[0].Codigo != CodigoSimTablaInexistente || sinTabla.Errores[0].Parametros["tabla"] != "nadie" {
		t.Fatalf("%+v", sinTabla.Errores)
	}
}

func TestSimularBorrarTablaReferida(t *testing.T) {
	m := modeloConRelaciones()
	r := simula(t, m, opd("b", OpBorrarTabla, Detalle{Esquema: "p", Tabla: "padre"}))
	if len(r.Errores) != 1 || r.Errores[0].Codigo != CodigoSimTablaReferida || r.Errores[0].Parametros["desde"] != "hija" || r.Errores[0].Parametros["tabla"] != "padre" {
		t.Fatalf("%+v", r.Errores)
	}
	// La de otro esquema con el mismo nombre no está referida.
	if r := simula(t, m, opd("b", OpBorrarTabla, Detalle{Esquema: "q", Tabla: "padre"})); len(r.Errores) != 0 || len(r.Modelo.Tablas) != 3 {
		t.Fatalf("%+v", r)
	}
	// Una tabla que se referencia a sí misma se puede borrar.
	if r := simula(t, m, opd("b", OpBorrarTabla, Detalle{Esquema: "p", Tabla: "auto"})); len(r.Errores) != 0 || len(r.Modelo.Tablas) != 3 {
		t.Fatalf("%+v", r)
	}
}

func TestSimularColumnas(t *testing.T) {
	m := modeloConRelaciones()
	m.Tablas[0].Columnas = append(m.Tablas[0].Columnas, ColumnaDef{Nombre: "a", Tipo: "text"}, ColumnaDef{Nombre: "b", Tipo: "text"}, ColumnaDef{Nombre: "c", Tipo: "text"})
	// Borrar una columna intermedia deja las demás en orden.
	r := simula(t, m, opd("b", OpBorrarColumna, Detalle{Esquema: "p", Tabla: "padre", Columna: "a"}))
	nombres := []string{}
	for _, c := range r.Modelo.Tablas[0].Columnas {
		nombres = append(nombres, c.Nombre)
	}
	if !slices.Equal(nombres, []string{"id", "b", "c"}) {
		t.Fatalf("columnas = %v", nombres)
	}
	// La última, también.
	r = simula(t, m, opd("b", OpBorrarColumna, Detalle{Esquema: "p", Tabla: "padre", Columna: "c"}))
	if len(r.Modelo.Tablas[0].Columnas) != 3 || r.Modelo.Tablas[0].Columnas[2].Nombre != "b" {
		t.Fatalf("%+v", r.Modelo.Tablas[0].Columnas)
	}
	// Columnas inexistentes e en uso.
	for _, tipo := range []string{OpBorrarColumna, OpRenombrarColumna, OpCambiarTipo, OpCambiarNulidad, OpCambiarPredeterm} {
		e := simula(t, m, opd("x", tipo, Detalle{Esquema: "p", Tabla: "padre", Columna: "zzz", Nuevo: "n"}))
		if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimColumnaInexistente || e.Errores[0].Parametros["columna"] != "zzz" || e.Errores[0].Parametros["tabla"] != "padre" {
			t.Errorf("%s: %+v", tipo, e.Errores)
		}
	}
	e := simula(t, m, opd("x", OpBorrarColumna, Detalle{Esquema: "p", Tabla: "padre", Columna: "id"}))
	if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimColumnaEnUso {
		t.Fatalf("%+v", e.Errores)
	}
	e = simula(t, m, opd("x", OpAnadirColumna, Detalle{Esquema: "p", Tabla: "padre", Columna: "a", TipoDespues: "text"}))
	if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimColumnaExiste || e.Errores[0].Parametros["columna"] != "a" {
		t.Fatalf("%+v", e.Errores)
	}
	e = simula(t, m, opd("x", OpRenombrarColumna, Detalle{Esquema: "p", Tabla: "padre", Columna: "a", Nuevo: "b"}))
	if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimDestinoExiste || e.Errores[0].Parametros["columna"] != "b" {
		t.Fatalf("%+v", e.Errores)
	}
}

func TestSimularRenombrarColumnaActualizaLasReferencias(t *testing.T) {
	m := modeloConRelaciones()
	m.Tablas[3].Restricciones = []RestriccionModelo{{Nombre: "u", Columnas: []string{"id", "sup"}, Unica: true}}
	r := simula(t, m, opd("r", OpRenombrarColumna, Detalle{Esquema: "p", Tabla: "padre", Columna: "id", Nuevo: "codigo"}))
	if len(r.Errores) != 0 {
		t.Fatalf("%+v", r.Errores)
	}
	p, hija := r.Modelo.Tablas[0], r.Modelo.Tablas[1]
	if p.Columnas[0].Nombre != "codigo" || !slices.Equal(p.Clave, []string{"codigo"}) || !slices.Equal(hija.Foraneas[0].RefColumnas, []string{"codigo"}) {
		t.Fatalf("referencias: %+v %+v", p, hija.Foraneas)
	}
	// Las claves que apuntan a otra tabla con la misma columna no cambian.
	r = simula(t, m, opd("r", OpRenombrarColumna, Detalle{Esquema: "q", Tabla: "padre", Columna: "id", Nuevo: "codigo"}))
	if !slices.Equal(r.Modelo.Tablas[1].Foraneas[0].RefColumnas, []string{"id"}) || !slices.Equal(r.Modelo.Tablas[0].Clave, []string{"id"}) {
		t.Fatalf("no debe cambiar: %+v", r.Modelo.Tablas[1].Foraneas)
	}
	// Dentro de la propia tabla se renombra en restricciones y claves propias.
	r = simula(t, m, opd("r", OpRenombrarColumna, Detalle{Esquema: "p", Tabla: "auto", Columna: "sup", Nuevo: "jefe"}))
	a := r.Modelo.Tablas[3]
	if !slices.Equal(a.Restricciones[0].Columnas, []string{"id", "jefe"}) || !slices.Equal(a.Foraneas[0].Columnas, []string{"jefe"}) || !slices.Equal(a.Foraneas[1].Columnas, []string{"jefe"}) {
		t.Fatalf("%+v", a)
	}
	// Cambia el tipo, la nulidad y el predeterminado sin tocar lo demás.
	r = simula(t, m,
		opd("t", OpCambiarTipo, Detalle{Esquema: "p", Tabla: "padre", Columna: "id", TipoDespues: "bigint"}),
		opd("n", OpCambiarNulidad, Detalle{Esquema: "p", Tabla: "padre", Columna: "id", Nula: true}),
		opd("d", OpCambiarPredeterm, Detalle{Esquema: "p", Tabla: "padre", Columna: "id", Predeterminado: "0"}))
	if c := r.Modelo.Tablas[0].Columnas[0]; c.Tipo != "bigint" || !c.Nula || c.Predeterminado != "0" || c.Nombre != "id" {
		t.Fatalf("%+v", c)
	}
}

func TestSimularRestriccionesYClaves(t *testing.T) {
	m := modeloConRelaciones()
	crear := simula(t, m,
		opd("i", OpCrearIndice, Detalle{Esquema: "p", Tabla: "hija", Nombre: "ix", Columnas: []string{"id"}}),
		opd("iu", OpCrearIndice, Detalle{Esquema: "p", Tabla: "hija", Nombre: "ixu", Columnas: []string{"id"}, Unico: true}),
		opd("u", OpCrearUnica, Detalle{Esquema: "p", Tabla: "hija", Nombre: "uq", Columnas: []string{"padre_id"}}))
	if len(crear.Errores) != 0 {
		t.Fatalf("%+v", crear.Errores)
	}
	rs := crear.Modelo.Tablas[1].Restricciones
	if len(rs) != 3 || rs[0].Unica || !rs[0].Indice || !rs[1].Unica || !rs[1].Indice || !rs[2].Unica || rs[2].Indice {
		t.Fatalf("restricciones: %+v", rs)
	}
	// Borrar una del medio conserva las otras, en orden.
	b := simula(t, crear.Modelo, opd("b", OpBorrarIndice, Detalle{Esquema: "p", Tabla: "hija", Nombre: "ixu"}))
	if rs := b.Modelo.Tablas[1].Restricciones; len(rs) != 2 || rs[0].Nombre != "ix" || rs[1].Nombre != "uq" {
		t.Fatalf("%+v", rs)
	}
	for _, tipo := range []string{OpBorrarIndice, OpBorrarUnica, OpBorrarForanea} {
		e := simula(t, m, opd("b", tipo, Detalle{Esquema: "p", Tabla: "hija", Nombre: "no-existe"}))
		if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimRestriccionInexistente || e.Errores[0].Parametros["nombre"] != "no-existe" || e.Errores[0].Parametros["tabla"] != "hija" {
			t.Errorf("%s: %+v", tipo, e.Errores)
		}
	}
	for _, tipo := range []string{OpCrearIndice, OpCrearUnica, OpCrearClavePrim, OpCrearForanea} {
		d := Detalle{Esquema: "p", Tabla: "hija", Nombre: "x", Columnas: []string{"id", "fantasma"}, RefEsquema: "p", RefTabla: "padre", RefColumnas: []string{"id"}}
		e := simula(t, m, opd("c", tipo, d))
		if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimColumnaInexistente || e.Errores[0].Parametros["columna"] != "fantasma" || e.Errores[0].Parametros["tabla"] != "hija" {
			t.Errorf("%s: %+v", tipo, e.Errores)
		}
	}
	// Clave primaria: crear y borrar.
	cp := simula(t, m, opd("c", OpCrearClavePrim, Detalle{Esquema: "p", Tabla: "hija", Columnas: []string{"id"}}))
	if !slices.Equal(cp.Modelo.Tablas[1].Clave, []string{"id"}) {
		t.Fatalf("%+v", cp.Modelo.Tablas[1])
	}
	if bp := simula(t, cp.Modelo, opd("b", OpBorrarClavePrim, Detalle{Esquema: "p", Tabla: "hija"})); len(bp.Modelo.Tablas[1].Clave) != 0 {
		t.Fatalf("%+v", bp.Modelo.Tablas[1])
	}
	// Clave foránea: tabla y columnas de referencia deben existir.
	fk := func(d Detalle) ResultadoSim {
		d.Esquema, d.Tabla = "q", "padre"
		return simula(t, m, opd("f", OpCrearForanea, d))
	}
	if e := fk(Detalle{Nombre: "f", Columnas: []string{"id"}, RefEsquema: "p", RefTabla: "nadie", RefColumnas: []string{"id"}}); len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimTablaInexistente || e.Errores[0].Parametros["tabla"] != "nadie" {
		t.Fatalf("%+v", e.Errores)
	}
	if e := fk(Detalle{Nombre: "f", Columnas: []string{"id"}, RefEsquema: "p", RefTabla: "padre", RefColumnas: []string{"nada"}}); len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimColumnaInexistente || e.Errores[0].Parametros["tabla"] != "padre" {
		t.Fatalf("%+v", e.Errores)
	}
	ok := fk(Detalle{Nombre: "nuevo", Columnas: []string{"id"}, RefEsquema: "p", RefTabla: "padre", RefColumnas: []string{"id"}})
	if f := ok.Modelo.Tablas[2].Foraneas; len(ok.Errores) != 0 || len(f) != 1 || f[0].Nombre != "nuevo" || f[0].RefTabla != "padre" || f[0].RefEsquema != "p" {
		t.Fatalf("%+v", ok)
	}
	// Borrar una clave foránea del medio.
	bf := simula(t, m, opd("b", OpBorrarForanea, Detalle{Esquema: "p", Tabla: "auto", Nombre: "fka"}))
	if f := bf.Modelo.Tablas[3].Foraneas; len(f) != 1 || f[0].Nombre != "fkb" {
		t.Fatalf("%+v", f)
	}
}

func TestSimularNoModificaElModeloDeEntradaNiSeCuelaElTipoDeObjetoOpaco(t *testing.T) {
	m := modeloConRelaciones()
	antes := m.Resumir()
	r := simula(t, m, opd("v", OpCrearVista, Detalle{Esquema: "zzz", Tabla: "no-existe"}), opd("c", OpCrearTabla, Detalle{Esquema: "p", Tabla: "hija"}))
	if m.Resumir() != antes || r.Inicial != antes {
		t.Fatal("la entrada no cambia")
	}
	if len(r.Correctas) != 1 || r.Correctas[0] != "v" || len(r.Errores) != 1 || r.Errores[0].Codigo != CodigoSimTablaExiste || r.Errores[0].Parametros["tabla"] != "hija" {
		t.Fatalf("%+v", r)
	}
}

func TestExigirSimulacionTodasLasRamas(t *testing.T) {
	bajo := []Operacion{opd("b", OpCrearTabla, Detalle{})}
	alto := []Operacion{opd("a", OpCambiarNulidad, Detalle{Nula: false})}
	if alto[0].Riesgo != RiesgoAlto {
		t.Fatal("precondición")
	}
	vigente := &Simulacion{Huella: "h"}
	vieja := &Simulacion{Huella: "x"}
	casos := []struct {
		nombre    string
		ops       []Operacion
		sim       *Simulacion
		descartar bool
		codigo    string
	}{
		{"vigente cubre", alto, vigente, false, ""},
		{"vigente aun descartada", alto, vigente, true, ""},
		{"alto sin simulación", alto, nil, false, CodigoSimulacionRequerida},
		{"alto sin simulación y descartada", alto, nil, true, CodigoSimulacionRequerida},
		{"alto con simulación vieja", alto, vieja, false, CodigoSimulacionObsoleta},
		{"alto con simulación vieja y descartada", alto, vieja, true, CodigoSimulacionRequerida},
		{"bajo sin simulación", bajo, nil, false, ""},
		{"bajo sin simulación y descartada", bajo, nil, true, ""},
		{"bajo con simulación vieja", bajo, vieja, false, CodigoSimulacionObsoleta},
		{"bajo con simulación vieja y descartada", bajo, vieja, true, ""},
		{"nada que generar", nil, nil, false, ""},
	}
	for _, c := range casos {
		err := ExigirSimulacion(c.ops, c.sim, "h", c.descartar)
		if c.codigo == "" && err != nil {
			t.Errorf("%s: error inesperado %v", c.nombre, err)
		}
		if c.codigo != "" && (err == nil || err.Error() == "" || !contieneCodigo(err, c.codigo)) {
			t.Errorf("%s: se esperaba %s y salió %v", c.nombre, c.codigo, err)
		}
	}
}

func TestLimitesParaConservanLaProporcion(t *testing.T) {
	l := LimitesPara(200)
	if l.Tablas != 200 || l.Columnas != 2000 || l.Relaciones != 600 || l.Operaciones != LimitesPorDefecto().Operaciones || l.Profundidad != LimitesPorDefecto().Profundidad {
		t.Fatalf("%+v", l)
	}
}

func TestDecidirRecalculoCadaFactorYSuLimiteExacto(t *testing.T) {
	l := Limites{Tablas: 10, Columnas: 20, Relaciones: 30, Operaciones: 40, Profundidad: 5}
	en := Tamano{10, 20, 30, 40, 5}
	if d := DecidirRecalculo(en, l, PreferenciaAuto); d.Modo != ModoAutomatico || d.Factor != "" {
		t.Fatalf("en el límite sigue automático: %+v", d)
	}
	casos := []struct {
		t Tamano
		f string
	}{
		{Tamano{11, 20, 30, 40, 5}, FactorTablas},
		{Tamano{10, 21, 30, 40, 5}, FactorColumnas},
		{Tamano{10, 20, 31, 40, 5}, FactorRelaciones},
		{Tamano{10, 20, 30, 41, 5}, FactorOperaciones},
		{Tamano{10, 20, 30, 40, 6}, FactorProfundidad},
	}
	for _, c := range casos {
		if d := DecidirRecalculo(c.t, l, ""); d.Modo != ModoManual || d.Factor != c.f {
			t.Errorf("%+v: %+v", c.t, d)
		}
	}
	if d := DecidirRecalculo(en, l, PreferenciaManual); d.Modo != ModoManual || d.Factor != FactorPreferencia {
		t.Fatalf("%+v", d)
	}
	// Con varios factores a la vez, el primero de la lista es el que se informa.
	if d := DecidirRecalculo(Tamano{99, 99, 99, 99, 99}, l, PreferenciaManual); d.Factor != FactorPreferencia {
		t.Fatalf("%+v", d)
	}
	if d := DecidirRecalculo(Tamano{99, 99, 99, 99, 99}, l, ""); d.Factor != FactorTablas {
		t.Fatalf("%+v", d)
	}
}

func TestOfrecerPasoAManualCadaCondicion(t *testing.T) {
	auto := Decision{Modo: ModoAutomatico}
	manual := Decision{Modo: ModoManual, Factor: FactorTablas}
	lenta := 11 * time.Second
	if !OfrecerPasoAManual(auto, "", lenta, 10) || !OfrecerPasoAManual(auto, PreferenciaManual, lenta, 10) {
		t.Fatal("se ofrece tras una simulación lenta en modo automático")
	}
	if OfrecerPasoAManual(auto, PreferenciaAuto, lenta, 10) || OfrecerPasoAManual(manual, "", lenta, 10) || OfrecerPasoAManual(auto, "", 10*time.Second, 10) || OfrecerPasoAManual(auto, "", 0, 10) {
		t.Fatal("no se ofrece si eligió automático, ya es manual o no superó el umbral")
	}
}

func contieneCodigo(err error, codigo string) bool {
	var v *validation.Error
	return errors.As(err, &v) && v.Codigo == codigo
}
