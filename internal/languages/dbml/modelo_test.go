package dbml

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// salida compone la salida JSON del paquete analizarDbml para las pruebas de
// conversión, sin pasar por Node.
type salida map[string]any

func (s salida) json(tb testing.TB) []byte {
	tb.Helper()
	for _, k := range []string{"tablas", "relaciones", "enumeraciones", "grupos", "notas", "diagnosticos"} {
		if _, ok := s[k]; !ok {
			s[k] = []any{}
		}
	}
	d, err := json.Marshal(map[string]any(s))
	if err != nil {
		tb.Fatal(err)
	}
	return d
}

func col(nombre, tipo string, pk, noNulo bool, desde, hasta int) map[string]any {
	return map[string]any{
		"nombre": nombre, "tipo": tipo, "tipoEsquema": nil, "pk": pk, "noNulo": noNulo, "unica": false,
		"incremento": false, "predeterminado": nil, "nota": nil, "enumeracion": nil, "rango": []int{desde, hasta},
	}
}

func tab(esquema any, nombre string, desde, hasta int, columnas ...map[string]any) map[string]any {
	return map[string]any{
		"esquema": esquema, "nombre": nombre, "alias": nil, "nota": nil, "rangoNota": nil, "color": nil,
		"columnas": columnas, "indices": []any{}, "rango": []int{desde, hasta},
	}
}

func ext(esquema, tabla string, columnas []string, relacion string, desde, hasta int) map[string]any {
	return map[string]any{"esquema": esquema, "tabla": tabla, "columnas": columnas, "relacion": relacion, "rango": []int{desde, hasta}}
}

func codigo(t *testing.T, err error) (string, map[string]string) {
	t.Helper()
	if err == nil {
		t.Fatal("se esperaba un error")
	}
	v, ok := errors.AsType[*validation.Error](err)
	if !ok {
		t.Fatalf("error sin código estable: %v", err)
	}
	return v.Codigo, v.Parametros
}

const fuenteBase = "Table ventas.clientes {\n  id integer [pk]\n}\nTable pedidos {\n  id int [pk]\n  cliente_id integer\n}\nRef: pedidos.cliente_id > ventas.clientes.id\n"

func modeloBase(t *testing.T) *Modelo {
	t.Helper()
	s := salida{
		"tablas": []any{
			tab("ventas", "clientes", 0, 40, col("id", "integer", true, false, 26, 38)),
			tab("public", "pedidos", 41, 90, col("id", "int", true, false, 58, 69), col("cliente_id", "integer", false, false, 72, 90)),
		},
		"relaciones": []any{map[string]any{"nombre": nil, "rango": []int{93, 137}, "extremos": []any{
			ext("public", "pedidos", []string{"cliente_id"}, "*", 98, 115),
			ext("ventas", "clientes", []string{"id"}, "1", 118, 137),
		}}},
	}
	m, diags, err := Convertir(s.json(t), fuenteBase)
	if err != nil {
		t.Fatalf("Convertir: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("diagnósticos inesperados: %+v", diags)
	}
	return m
}

func TestConvertirIdentificadoresDeTabla(t *testing.T) {
	m := modeloBase(t)
	if got := []diagrams.ID{m.Tablas[0].ID, m.Tablas[1].ID}; got[0] != "tabla:ventas.clientes" || got[1] != "tabla:public.pedidos" {
		t.Fatalf("ids = %v", got)
	}
	if m.Tablas[1].Columnas[1].ID != "columna:public.pedidos.cliente_id" {
		t.Fatalf("id de columna = %s", m.Tablas[1].Columnas[1].ID)
	}
	if strings.Join(m.Esquemas, ",") != "public,ventas" {
		t.Fatalf("esquemas = %v", m.Esquemas)
	}
}

// T017 (R1-37): «.», «"», «%» y el espacio se codifican con %XX y el esquema
// por defecto es public.
func TestConvertirCodificaNombres(t *testing.T) {
	fuente := strings.Repeat(" ", 100)
	s := salida{"tablas": []any{
		tab("esquema raro", "tabla.con punto", 0, 10, col(`con "comillas"`, "varchar", false, false, 1, 2), col("id%", "int", true, false, 3, 4)),
		tab(nil, "año", 11, 20),
	}}
	m, _, err := Convertir(s.json(t), fuente)
	if err != nil {
		t.Fatal(err)
	}
	casos := map[diagrams.ID]diagrams.ID{
		m.Tablas[0].ID:             "tabla:esquema%20raro.tabla%2Econ%20punto",
		m.Tablas[0].Columnas[0].ID: "columna:esquema%20raro.tabla%2Econ%20punto.con%20%22comillas%22",
		m.Tablas[0].Columnas[1].ID: "columna:esquema%20raro.tabla%2Econ%20punto.id%25",
		m.Tablas[1].ID:             "tabla:public.año",
	}
	for got, want := range casos {
		if got != want {
			t.Errorf("id = %s; se esperaba %s", got, want)
		}
		if !got.Valido() {
			t.Errorf("id no válido según el contrato de escena: %s", got)
		}
	}
	if m.Tablas[1].Esquema != "public" {
		t.Errorf("esquema por defecto = %q", m.Tablas[1].Esquema)
	}
}

func TestConvertirNulableYClaves(t *testing.T) {
	fuente := strings.Repeat(" ", 100)
	t1 := tab("public", "lineas", 0, 50,
		col("pedido_id", "integer", false, false, 1, 2),
		col("producto_id", "integer", false, false, 3, 4),
		col("cantidad", "integer", false, true, 5, 6),
		col("nota", "text", false, false, 7, 8),
	)
	t1["indices"] = []any{map[string]any{"nombre": nil, "columnas": []string{"pedido_id", "producto_id"}, "unico": false, "pk": true, "rango": []int{9, 30}}}
	m, _, err := Convertir(salida{"tablas": []any{t1}}.json(t), fuente)
	if err != nil {
		t.Fatal(err)
	}
	c := m.Tablas[0].Columnas
	casos := []struct {
		i           int
		pk, nulable bool
	}{{0, true, false}, {1, true, false}, {2, false, false}, {3, false, true}}
	for _, k := range casos {
		if c[k.i].PK != k.pk || c[k.i].Nulable != k.nulable {
			t.Errorf("%s: pk=%v nulable=%v; se esperaba pk=%v nulable=%v", c[k.i].Nombre, c[k.i].PK, c[k.i].Nulable, k.pk, k.nulable)
		}
	}
	if len(m.Tablas[0].Indices) != 1 || !m.Tablas[0].Indices[0].PK {
		t.Fatalf("índices = %+v", m.Tablas[0].Indices)
	}
}

func TestConvertirRelacionFisica(t *testing.T) {
	m := modeloBase(t)
	if len(m.Relaciones) != 1 {
		t.Fatalf("relaciones = %+v", m.Relaciones)
	}
	r := m.Relaciones[0]
	switch {
	case r.Tipo != Fisica:
		t.Errorf("tipo = %s", r.Tipo)
	case r.Rango == nil || r.Rango.Desde != 93 || r.Rango.Hasta != 137:
		t.Errorf("rango = %+v", r.Rango)
	case r.Origen.Tabla != "tabla:public.pedidos" || r.Destino.Tabla != "tabla:ventas.clientes":
		t.Errorf("extremos = %+v -> %+v", r.Origen, r.Destino)
	case r.Cardinalidad != "N:1":
		t.Errorf("cardinalidad = %s", r.Cardinalidad)
	case !r.ID.Valido():
		t.Errorf("id no válido: %s", r.ID)
	}
}

// El extremo «muchos» se normaliza como origen aunque la fuente lo escriba
// en segundo lugar (PAR-001: ambos extremos de una relación uno a muchos).
func TestConvertirNormalizaCardinalidad(t *testing.T) {
	fuente := strings.Repeat(" ", 200)
	s := salida{
		"tablas": []any{tab("public", "a", 0, 10, col("id", "int", true, false, 1, 2)), tab("public", "b", 11, 20, col("a_id", "int", false, false, 12, 13))},
		"relaciones": []any{
			map[string]any{"nombre": "r1", "rango": []int{30, 40}, "extremos": []any{ext("public", "a", []string{"id"}, "1", 30, 35), ext("public", "b", []string{"a_id"}, "*", 36, 40)}},
			map[string]any{"nombre": "r2", "rango": []int{41, 50}, "extremos": []any{ext("public", "a", []string{"id"}, "1", 41, 45), ext("public", "b", []string{"a_id"}, "1", 46, 50)}},
			map[string]any{"nombre": "r3", "rango": []int{51, 60}, "extremos": []any{ext("public", "a", []string{"id"}, "*", 51, 55), ext("public", "b", []string{"a_id"}, "*", 56, 60)}},
		},
	}
	m, _, err := Convertir(s.json(t), fuente)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ origen, card string }{{"tabla:public.b", "N:1"}, {"tabla:public.a", "1:1"}, {"tabla:public.a", "N:M"}}
	for i, w := range want {
		if string(m.Relaciones[i].Origen.Tabla) != w.origen || m.Relaciones[i].Cardinalidad != w.card {
			t.Errorf("relación %d: %s %s", i, m.Relaciones[i].Origen.Tabla, m.Relaciones[i].Cardinalidad)
		}
	}
}

func TestConvertirTopes(t *testing.T) {
	fuente := strings.Repeat(" ", 10)
	muchas := make([]any, MaxTablas+1)
	for i := range muchas {
		muchas[i] = tab("public", fmt.Sprintf("t%d", i), 0, 1)
	}
	anchas := make([]map[string]any, MaxElementosModelo)
	for i := range anchas {
		anchas[i] = col(fmt.Sprintf("c%d", i), "int", false, false, 0, 1)
	}
	casos := []struct {
		nombre string
		s      salida
		campo  string
	}{
		{"tablas", salida{"tablas": muchas}, "tablas"},
		{"elementos", salida{"tablas": []any{tab("public", "t", 0, 1, anchas...)}}, "elementos"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, _, err := Convertir(c.s.json(t), fuente)
			cod, par := codigo(t, err)
			if cod != diagrams.CodigoTopeSuperado || par["campo"] != c.campo {
				t.Fatalf("error = %s %v", cod, par)
			}
		})
	}
}

// TopesPrevios se aplica antes de invocar el analizador (VAL-003).
func TestTopesPrevios(t *testing.T) {
	if err := TopesPrevios("Table a {\n id int\n}\n"); err != nil {
		t.Fatalf("fuente pequeña: %v", err)
	}
	var b strings.Builder
	for i := range MaxTablas + 1 {
		fmt.Fprintf(&b, "Table t%d {\n}\n", i)
	}
	cod, par := codigo(t, TopesPrevios(b.String()))
	if cod != diagrams.CodigoTopeSuperado || par["campo"] != "tablas" {
		t.Fatalf("error = %s %v", cod, par)
	}
	cod, par = codigo(t, TopesPrevios(strings.Repeat("x", diagrams.MaxFuente+1)))
	if cod != diagrams.CodigoTopeSuperado || par["campo"] != "fuente" {
		t.Fatalf("error = %s %v", cod, par)
	}
}

func TestConvertirRechazaSalidaNoValida(t *testing.T) {
	fuente := "Table a {}"
	casos := map[string][]byte{
		"no-json":         []byte("{"),
		"campo-extra":     []byte(`{"tablas":[],"relaciones":[],"enumeraciones":[],"grupos":[],"notas":[],"diagnosticos":[],"otro":1}`),
		"rango-invertido": salida{"tablas": []any{tab("public", "a", 5, 2)}}.json(t),
		"rango-fuera":     salida{"tablas": []any{tab("public", "a", 0, 99)}}.json(t),
		"nombre-vacio":    salida{"tablas": []any{tab("public", "", 0, 1)}}.json(t),
		"tabla-repetida":  salida{"tablas": []any{tab("public", "a", 0, 1), tab(nil, "a", 0, 1)}}.json(t),
		"extremo-ajeno": salida{"tablas": []any{tab("public", "a", 0, 1)}, "relaciones": []any{map[string]any{
			"nombre": nil, "rango": []int{0, 1}, "extremos": []any{ext("public", "a", []string{"id"}, "*", 0, 1), ext("public", "z", []string{"id"}, "1", 0, 1)},
		}}}.json(t),
	}
	for nombre, datos := range casos {
		t.Run(nombre, func(t *testing.T) {
			m, _, err := Convertir(datos, fuente)
			cod, par := codigo(t, err)
			if cod != diagrams.CodigoMotorFallo || par["motivo"] != "salida-no-valida" || m != nil {
				t.Fatalf("error = %s %v, modelo %v", cod, par, m)
			}
		})
	}
}

// Los diagnósticos de @dbml/core llegan solo con código numérico y rango; Go
// los convierte en códigos DBML- estables, sin texto libre (RF-101).
func TestConvertirDiagnosticos(t *testing.T) {
	fuente := "Table a {\n  id int\n"
	s := salida{"diagnosticos": []any{
		map[string]any{"codigo": 1005, "variante": "llave", "rango": []int{19, 19}},
		map[string]any{"codigo": 1000, "variante": "", "rango": []int{0, 1}},
		map[string]any{"codigo": 3023, "variante": "", "rango": []int{2, 3}},
		map[string]any{"codigo": 4000, "variante": "", "rango": []int{4, 5}},
		map[string]any{"codigo": 5001, "variante": "", "rango": []int{6, 7}},
	}}
	m, diags, err := Convertir(s.json(t), fuente)
	if err != nil {
		t.Fatal(err)
	}
	if m != nil {
		t.Fatal("con diagnósticos de compilación no hay modelo")
	}
	want := []struct {
		codigo string
		clase  diagrams.Clase
	}{
		{CodigoLlaveSinCerrar, diagrams.Sintaxis},
		{CodigoSintaxis, diagrams.Sintaxis},
		{CodigoValidacion, diagrams.Semantica},
		{CodigoReferenciaDesconocida, diagrams.Semantica},
		{CodigoSemantica, diagrams.Semantica},
	}
	if len(diags) != len(want) {
		t.Fatalf("diagnósticos = %+v", diags)
	}
	for i, w := range want {
		d := diags[i]
		if d.Codigo != w.codigo || d.Clase != w.clase || d.Gravedad != diagrams.Error || d.Rango == nil {
			t.Errorf("diagnóstico %d = %+v", i, d)
		}
		if err := d.Validar(); err != nil {
			t.Errorf("diagnóstico %d fuera del contrato: %v", i, err)
		}
	}
	if diags[2].Parametros["codigoDbml"] != "3023" {
		t.Errorf("parámetros = %v", diags[2].Parametros)
	}
	if !diags[0].SuspendeGuardado() || diags[3].SuspendeGuardado() {
		t.Error("solo la sintaxis suspende el guardado automático")
	}
}

// PAR-033 a PAR-035: grupos, enumeraciones y notas pasan al modelo.
func TestConvertirGruposEnumeracionesYNotas(t *testing.T) {
	fuente := strings.Repeat(" ", 300)
	c := col("estado", "estado_cuenta", false, true, 50, 60)
	c["enumeracion"] = map[string]any{"esquema": "public", "nombre": "estado_cuenta"}
	s := salida{
		"tablas": []any{tab("public", "cuentas", 40, 80, c), tab("public", "auditoria", 81, 90)},
		"enumeraciones": []any{map[string]any{"esquema": "public", "nombre": "estado_cuenta", "nota": nil, "rango": []int{0, 39}, "valores": []any{
			map[string]any{"nombre": "activa", "nota": nil, "rango": []int{20, 26}},
			map[string]any{"nombre": "bloqueada", "nota": "Por impago", "rango": []int{29, 38}},
		}}},
		"grupos": []any{map[string]any{"esquema": "public", "nombre": "contabilidad", "color": "#3a6ea5", "nota": "Núcleo", "rango": []int{100, 150},
			"tablas": []any{map[string]any{"esquema": "public", "nombre": "cuentas"}}}},
		"notas": []any{map[string]any{"nombre": "revision", "contenido": "Revisar", "rango": []int{151, 200}}},
	}
	m, _, err := Convertir(s.json(t), fuente)
	if err != nil {
		t.Fatal(err)
	}
	switch {
	case len(m.Enumeraciones) != 1 || m.Enumeraciones[0].ID != "enum:public.estado_cuenta" || len(m.Enumeraciones[0].Valores) != 2:
		t.Errorf("enumeraciones = %+v", m.Enumeraciones)
	case m.Tablas[0].Columnas[0].Enumeracion != "enum:public.estado_cuenta":
		t.Errorf("uso de la enumeración = %q", m.Tablas[0].Columnas[0].Enumeracion)
	case len(m.Grupos) != 1 || m.Grupos[0].ID != "grupo:public.contabilidad" || len(m.Grupos[0].Tablas) != 1 || m.Grupos[0].Tablas[0] != "tabla:public.cuentas":
		t.Errorf("grupos = %+v", m.Grupos)
	case len(m.Notas) != 1 || m.Notas[0].ID != "nota:revision" || m.Notas[0].Contenido != "Revisar":
		t.Errorf("notas = %+v", m.Notas)
	}
}

// FuzzConvertir: ninguna salida del paquete, por extraña que sea, hace entrar
// en pánico a la conversión ni produce un modelo con rangos fuera del texto.
func FuzzConvertir(f *testing.F) {
	f.Add(salida{"tablas": []any{tab("public", "a", 0, 3, col("id", "int", true, false, 1, 2))}}.json(f), "abcd")
	f.Add([]byte(`{"tablas":null}`), "")
	f.Add([]byte(`[]`), "x")
	f.Fuzz(func(t *testing.T, datos []byte, fuente string) {
		m, diags, err := Convertir(datos, fuente)
		if err != nil {
			if m != nil || diags != nil {
				t.Fatal("un error no devuelve modelo ni diagnósticos")
			}
			return
		}
		for _, d := range diags {
			if d.Validar() != nil {
				t.Fatalf("diagnóstico fuera del contrato: %+v", d)
			}
		}
		if m == nil {
			return
		}
		for _, tb := range m.Tablas {
			if !tb.ID.Valido() || tb.Rango.Hasta < tb.Rango.Desde {
				t.Fatalf("tabla no válida: %+v", tb)
			}
		}
	})
}

// El modelo se traduce al esquema genérico de internal/schema/relations, que
// usan las sugerencias y la exploración.
func TestModeloEsquema(t *testing.T) {
	m := modeloBase(t)
	e := m.Esquema()
	if len(e.Tablas) != 2 || e.Tablas[1].ID != "tabla:public.pedidos" || e.Tablas[1].Esquema != "public" || !e.Tablas[1].Columnas[0].PK {
		t.Fatalf("tablas = %+v", e.Tablas)
	}
	if len(e.Relaciones) != 1 || e.Relaciones[0].Tipo != "fisica" || e.Relaciones[0].Origen.Tabla != "tabla:public.pedidos" || e.Relaciones[0].ID != string(m.Relaciones[0].ID) {
		t.Fatalf("relaciones = %+v", e.Relaciones)
	}
}
