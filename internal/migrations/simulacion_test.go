package migrations

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

func modeloBase() Modelo {
	return Modelo{Tablas: []TablaModelo{
		{Esquema: "public", Nombre: "clientes", Columnas: []ColumnaDef{{Nombre: "id", Tipo: "integer"}, {Nombre: "nombre", Tipo: "text", Nula: true}}, Clave: []string{"id"}},
		{Esquema: "public", Nombre: "pedidos", Columnas: []ColumnaDef{{Nombre: "id", Tipo: "integer"}, {Nombre: "cliente", Tipo: "integer"}}, Clave: []string{"id"}},
	}}
}

func opd(id, tipo string, d Detalle, deps ...string) Operacion {
	o := Evaluar(Operacion{ID: id, Tipo: tipo, Objeto: id, Detalle: d})
	for _, x := range deps {
		o.Dependencias = append(o.Dependencias, Dependencia{Operacion: x})
	}
	return o
}

func TestSimularAplicaEnCopia(t *testing.T) {
	m := modeloBase()
	ops := []Operacion{opd("c", OpAnadirColumna, Detalle{Esquema: "public", Tabla: "clientes", Columna: "email", TipoDespues: "text", Nula: true})}
	r, err := Simular(t.Context(), m, ops)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Errores) != 0 || !slices.Equal(r.Correctas, []string{"c"}) {
		t.Fatalf("resultado = %+v", r)
	}
	if r.Inicial.Columnas != 4 || r.Final.Columnas != 5 {
		t.Fatalf("resumen = %+v → %+v", r.Inicial, r.Final)
	}
	if len(m.Tablas[0].Columnas) != 2 {
		t.Fatal("la simulación no debe modificar el modelo de entrada")
	}
}

func TestSimularErroresBloqueanDependientes(t *testing.T) {
	// CA-063y: clave única sobre columna inexistente, clave foránea que
	// depende de ella e índice válido en otra tabla.
	ops := []Operacion{
		opd("u", OpCrearUnica, Detalle{Esquema: "public", Tabla: "clientes", Nombre: "uq", Columnas: []string{"fantasma"}}),
		opd("f", OpCrearForanea, Detalle{Esquema: "public", Tabla: "pedidos", Nombre: "fk", Columnas: []string{"cliente"}, RefEsquema: "public", RefTabla: "clientes", RefColumnas: []string{"fantasma"}}, "u"),
		opd("i", OpCrearIndice, Detalle{Esquema: "public", Tabla: "pedidos", Nombre: "ix", Columnas: []string{"cliente"}}),
	}
	r, err := Simular(t.Context(), modeloBase(), ops)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Errores) != 1 || r.Errores[0].Operacion != "u" || r.Errores[0].Codigo != CodigoSimColumnaInexistente || r.Errores[0].Parametros["columna"] != "fantasma" {
		t.Fatalf("errores = %+v", r.Errores)
	}
	if len(r.Bloqueadas) != 1 || r.Bloqueadas[0].Operacion != "f" || r.Bloqueadas[0].Causa != "u" {
		t.Fatalf("bloqueadas = %+v", r.Bloqueadas)
	}
	if !slices.Equal(r.Correctas, []string{"i"}) {
		t.Fatalf("solo el índice debe quedar: %v", r.Correctas)
	}
}

func TestSimularDetectaReferenciasRotas(t *testing.T) {
	m := modeloBase()
	m.Tablas[1].Foraneas = []ForaneaModelo{{Nombre: "fk", Columnas: []string{"cliente"}, RefEsquema: "public", RefTabla: "clientes", RefColumnas: []string{"id"}}}
	casos := []struct {
		nombre string
		op     Operacion
		codigo string
	}{
		{"borrar tabla referida", opd("x", OpBorrarTabla, Detalle{Esquema: "public", Tabla: "clientes"}), CodigoSimTablaReferida},
		{"borrar columna en uso", opd("x", OpBorrarColumna, Detalle{Esquema: "public", Tabla: "pedidos", Columna: "cliente"}), CodigoSimColumnaEnUso},
		{"tabla ya existe", opd("x", OpCrearTabla, Detalle{Esquema: "public", Tabla: "clientes"}), CodigoSimTablaExiste},
		{"tabla inexistente", opd("x", OpAnadirColumna, Detalle{Esquema: "public", Tabla: "nada", Columna: "a"}), CodigoSimTablaInexistente},
		{"columna ya existe", opd("x", OpAnadirColumna, Detalle{Esquema: "public", Tabla: "clientes", Columna: "id"}), CodigoSimColumnaExiste},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r, _ := Simular(t.Context(), m, []Operacion{c.op})
			if len(r.Errores) != 1 || r.Errores[0].Codigo != c.codigo {
				t.Fatalf("errores = %+v, se esperaba %s", r.Errores, c.codigo)
			}
		})
	}
}

func TestSimularBorrarClaveYLuegoTablaEsValido(t *testing.T) {
	m := modeloBase()
	m.Tablas[1].Foraneas = []ForaneaModelo{{Nombre: "fk", Columnas: []string{"cliente"}, RefEsquema: "public", RefTabla: "clientes", RefColumnas: []string{"id"}}}
	ops := []Operacion{
		opd("a", OpBorrarForanea, Detalle{Esquema: "public", Tabla: "pedidos", Nombre: "fk"}),
		opd("b", OpBorrarTabla, Detalle{Esquema: "public", Tabla: "clientes"}, "a"),
	}
	r, _ := Simular(t.Context(), m, ops)
	if len(r.Errores) != 0 || r.Final.Tablas != 1 {
		t.Fatalf("resultado = %+v", r)
	}
}

func TestSimularCancelable(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	_, err := Simular(ctx, modeloBase(), []Operacion{opd("a", OpCrearTabla, Detalle{Tabla: "x"})})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, se esperaba cancelación", err)
	}
}

func TestSimularAdvierteIndeterminadas(t *testing.T) {
	r, _ := Simular(t.Context(), modeloBase(), []Operacion{opd("r", OpCrearRutina, Detalle{Nombre: "f"})})
	if len(r.Advertencias) != 1 || r.Advertencias[0] != "r" {
		t.Fatalf("una operación de compatibilidad desconocida no es resultado garantizado: %+v", r)
	}
}

func configHuella() ConfigHuella {
	return ConfigHuella{Motor: sql.PostgreSQL, Version: "16", Estrategia: EstrategiaBloques, Modalidad: "unico",
		Incluidas: []Operacion{opd("c", OpCrearTabla, Detalle{Tabla: "x"})}, Correspondencias: []string{"a=b"}}
}

func TestHuellaVigencia(t *testing.T) {
	m, c := modeloBase(), configHuella()
	base := Huella(m, c)
	// Orden de tablas y cambios que no son de estructura: no invalidan.
	m2 := modeloBase()
	slices.Reverse(m2.Tablas)
	if Huella(m2, c) != base {
		t.Fatal("el orden de las tablas no es un cambio de estructura")
	}
	casos := map[string]func(*Modelo, *ConfigHuella){
		"una columna":         func(m *Modelo, _ *ConfigHuella) { m.Tablas[0].Columnas[0].Tipo = "bigint" },
		"el motor":            func(_ *Modelo, c *ConfigHuella) { c.Motor = sql.MySQL },
		"la versión":          func(_ *Modelo, c *ConfigHuella) { c.Version = "17" },
		"la estrategia":       func(_ *Modelo, c *ConfigHuella) { c.Estrategia = EstrategiaGlobal },
		"la selección":        func(_ *Modelo, c *ConfigHuella) { c.Incluidas = nil },
		"una correspondencia": func(_ *Modelo, c *ConfigHuella) { c.Correspondencias = []string{"a=c"} },
		"la modalidad":        func(_ *Modelo, c *ConfigHuella) { c.Modalidad = "varios" },
	}
	for nombre, f := range casos {
		m, c := modeloBase(), configHuella()
		f(&m, &c)
		if Huella(m, c) == base {
			t.Errorf("cambiar %s debe invalidar la simulación", nombre)
		}
	}
}

func TestExigirSimulacion(t *testing.T) {
	bajas := []Operacion{opd("a", OpCrearTabla, Detalle{Tabla: "x"})}
	destructiva := []Operacion{opd("d", OpBorrarColumna, Detalle{})}
	alto := []Operacion{opd("r", OpRenombrarColumna, Detalle{})}
	indet := []Operacion{opd("i", OpCrearRutina, Detalle{})}
	vigente := &Simulacion{Huella: "H"}
	casos := []struct {
		nombre    string
		ops       []Operacion
		sim       *Simulacion
		descartar bool
		codigo    string
	}{
		{"bajo sin simular se permite", bajas, nil, false, ""},
		{"destructiva exige simulación", destructiva, nil, false, CodigoSimulacionRequerida},
		{"alto exige simulación", alto, nil, false, CodigoSimulacionRequerida},
		{"indeterminado exige simulación", indet, nil, false, CodigoSimulacionRequerida},
		{"destructiva con vigente se permite", destructiva, vigente, false, ""},
		{"destructiva con obsoleta se bloquea", destructiva, &Simulacion{Huella: "OTRA"}, false, CodigoSimulacionObsoleta},
		{"bajo con obsoleta se bloquea (RF-063j)", bajas, &Simulacion{Huella: "OTRA"}, false, CodigoSimulacionObsoleta},
		{"bajo con obsoleta descartada se permite (CA-127a)", bajas, &Simulacion{Huella: "OTRA"}, true, ""},
		{"destructiva descartada sigue exigiendo", destructiva, &Simulacion{Huella: "OTRA"}, true, CodigoSimulacionRequerida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := ExigirSimulacion(c.ops, c.sim, "H", c.descartar)
			if c.codigo == "" && err != nil || c.codigo != "" && !validation.Es(err, c.codigo) {
				t.Fatalf("err = %v, se esperaba %q", err, c.codigo)
			}
		})
	}
}

func TestModoRecalculo(t *testing.T) {
	l := LimitesPorDefecto()
	en := Tamano{Tablas: 1000, Columnas: 10000, Relaciones: 3000}
	if DecidirRecalculo(en, l, PreferenciaAuto).Modo != ModoAutomatico {
		t.Fatal("igualar los tres límites no basta para superarlos")
	}
	for nombre, t2 := range map[string]Tamano{
		"tablas":      {Tablas: 1001, Columnas: 10000, Relaciones: 3000},
		"columnas":    {Tablas: 1000, Columnas: 10001, Relaciones: 3000},
		"relaciones":  {Tablas: 1000, Columnas: 10000, Relaciones: 3001},
		"operaciones": {Operaciones: l.Operaciones + 1},
		"profundidad": {Profundidad: l.Profundidad + 1},
	} {
		if DecidirRecalculo(t2, l, PreferenciaAuto).Modo != ModoManual {
			t.Errorf("superar %s debe activar el modo manual", nombre)
		}
	}
	if DecidirRecalculo(Tamano{}, l, PreferenciaManual).Modo != ModoManual {
		t.Fatal("la preferencia manual manda en un modelo pequeño")
	}
	if DecidirRecalculo(en, l, PreferenciaAuto).Modo == ModoManual {
		t.Fatal("regresión")
	}
}

// RF-063p y RF-063q (decisión del promotor, 21-12-2026): la duración previa
// nunca cambia el modo; solo da lugar a la oferta de pasar a manual.
func TestDuracionPreviaNoCambiaElModo(t *testing.T) {
	l := LimitesPorDefecto()
	d := DecidirRecalculo(Tamano{Tablas: 1}, l, "")
	if d.Modo != ModoAutomatico || d.Factor != "" {
		t.Fatalf("decisión = %+v", d)
	}
	casos := []struct {
		nombre      string
		d           Decision
		preferencia string
		previa      time.Duration
		oferta      bool
	}{
		{"sin tiempos previos", d, "", 0, false},
		{"igual al umbral", d, "", 10 * time.Second, false},
		{"por encima del umbral", d, "", 10*time.Second + time.Nanosecond, true},
		{"ya eligió automático", d, PreferenciaAuto, time.Minute, false},
		{"ya está en manual por elección", Decision{ModoManual, FactorPreferencia}, PreferenciaManual, time.Minute, false},
		{"manual por tamaño", Decision{ModoManual, FactorTablas}, "", time.Minute, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if g := OfrecerPasoAManual(c.d, c.preferencia, c.previa, UmbralPorDefecto); g != c.oferta {
				t.Fatalf("oferta = %v, se esperaba %v", g, c.oferta)
			}
		})
	}
	if OfrecerPasoAManual(d, "", 31*time.Second, 30) != true || OfrecerPasoAManual(d, "", 30*time.Second, 30) {
		t.Fatal("la oferta usa el umbral elegido")
	}
}

func TestUmbralTiempo(t *testing.T) {
	for _, s := range []int{3, 5, 10, 15, 30, 60} {
		if !UmbralValido(s) {
			t.Errorf("%d s es válido", s)
		}
	}
	for _, s := range []int{0, 2, 4, 61, 100} {
		if UmbralValido(s) {
			t.Errorf("%d s no es válido", s)
		}
	}
	if UmbralPorDefecto != 10 {
		t.Fatal("el umbral por defecto es 10 s")
	}
	if SuperaUmbral(10*time.Second, 10) || !SuperaUmbral(10*time.Second+time.Millisecond, 10) {
		t.Fatal("al cumplirse 10 s aún no se ofrece el cambio; al superarlos sí")
	}
}

func TestProfundidadDependencias(t *testing.T) {
	ops := []Operacion{opr("a", OpCrearTabla), opr("b", OpCrearUnica, "a"), opr("c", OpCrearForanea, "b"), opr("d", OpCrearTabla)}
	if p := Profundidad(ops); p != 3 {
		t.Fatalf("profundidad = %d, se esperaba 3", p)
	}
}
