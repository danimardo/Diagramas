package dbml

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// completo es una salida del paquete con un elemento de cada clase.
func completo() salida {
	c := col("estado", "e", false, false, 1, 2)
	c["enumeracion"] = map[string]any{"esquema": nil, "nombre": "e"}
	c["predeterminado"] = map[string]any{"valor": "a", "tipo": "string"}
	return salida{
		"tablas":        []any{tab("", "a", 0, 10, c)},
		"enumeraciones": []any{map[string]any{"esquema": "x", "nombre": "o", "nota": nil, "rango": []int{0, 1}, "valores": []any{}}, map[string]any{"esquema": nil, "nombre": "e", "nota": nil, "rango": []int{0, 1}, "valores": []any{map[string]any{"nombre": "v", "nota": nil, "rango": []int{0, 1}}}}},
		"grupos":        []any{map[string]any{"esquema": "g", "nombre": "g", "color": nil, "nota": nil, "rango": []int{0, 1}, "tablas": []any{map[string]any{"esquema": nil, "nombre": "a"}}}},
		"notas": []any{
			map[string]any{"nombre": nil, "contenido": "uno", "rango": []int{0, 1}},
			map[string]any{"nombre": "", "contenido": "dos", "rango": []int{0, 100}},
		},
		"relaciones": []any{map[string]any{"nombre": nil, "rango": nil, "extremos": []any{ext("", "a", []string{"estado"}, "*", 0, 1), ext("public", "a", []string{"estado"}, "1", 0, 1)}}},
	}
}

func TestConvertirElementosYEsquemas(t *testing.T) {
	fuente := strings.Repeat(" ", 100)
	m, diags, err := Convertir(completo().json(t), fuente)
	if err != nil || diags == nil || len(diags) != 0 {
		t.Fatal(err, diags)
	}
	// 1 tabla + 2 enumeraciones + 1 grupo + 2 notas + 1 relación + 1 columna
	// + 1 uso de enumeración + 1 valor.
	if n := m.Elementos(); n != 10 {
		t.Errorf("elementos = %d", n)
	}
	if !slices.Equal(m.Esquemas, []string{"g", "public", "x"}) {
		t.Errorf("esquemas = %v", m.Esquemas)
	}
	if m.Notas[0].ID != "nota:nota1" || m.Notas[1].ID != "nota:nota2" {
		t.Errorf("notas sin nombre = %+v", m.Notas)
	}
	if p := m.Tablas[0].Columnas[0].Predeterminado; p == nil || p.Valor != "a" || p.Tipo != "string" {
		t.Errorf("predeterminado = %+v", p)
	}
	if m.Relaciones[0].Rango != nil || m.Relaciones[0].Origen.Rango == nil {
		t.Errorf("rangos de la relación = %+v", m.Relaciones[0])
	}
}

// Cada lista ausente o nula es una salida no válida, no un modelo incompleto.
func TestConvertirRechazaListasAusentes(t *testing.T) {
	for _, k := range []string{"tablas", "relaciones", "enumeraciones", "grupos", "notas", "diagnosticos"} {
		t.Run(k, func(t *testing.T) {
			s := salida{}
			s.json(t)
			s[k] = nil
			d, err := json.Marshal(map[string]any(s))
			if err != nil {
				t.Fatal(err)
			}
			m, diags, err := Convertir(d, "")
			if !validation.Es(err, diagrams.CodigoMotorFallo) || m != nil || diags != nil {
				t.Fatalf("%v %v %v", m, diags, err)
			}
		})
	}
}

func TestConvertirRechazaIncoherencias(t *testing.T) {
	fuente := strings.Repeat(" ", 100)
	casos := map[string]func(s salida){
		"diagnóstico fuera de la fuente": func(s salida) {
			s["diagnosticos"] = []any{map[string]any{"codigo": 1000, "variante": "", "rango": []int{0, 101}}}
		},
		"rango negativo": func(s salida) { s["tablas"] = []any{tab("", "a", -1, 2)} },
		"rango de tres cifras": func(s salida) {
			s["notas"] = []any{map[string]any{"nombre": "n", "contenido": "", "rango": []int{0, 1, 2}}}
		},
		"enumeración inexistente": func(s salida) {
			c := col("x", "e", false, false, 1, 2)
			c["enumeracion"] = map[string]any{"esquema": nil, "nombre": "no"}
			s["tablas"] = []any{tab("", "a", 0, 10, c)}
		},
		"grupo con tabla inexistente": func(s salida) {
			s["grupos"] = []any{map[string]any{"esquema": nil, "nombre": "g", "color": nil, "nota": nil, "rango": []int{0, 1}, "tablas": []any{map[string]any{"esquema": nil, "nombre": "no"}}}}
		},
		"relación de un extremo": func(s salida) {
			s["relaciones"] = []any{map[string]any{"nombre": nil, "rango": nil, "extremos": []any{ext("", "a", []string{"x"}, "1", 0, 1)}}}
		},
		"extremo con columna inexistente": relacionMala([]string{"no"}, "1"),
		"extremo sin columnas":            relacionMala([]string{}, "1"),
		"extremo con cardinalidad rara":   relacionMala([]string{"x"}, "0"),
		"columna repetida": func(s salida) {
			s["tablas"] = []any{tab("", "a", 0, 10, col("x", "int", false, false, 1, 2), col("x", "int", false, false, 3, 4))}
		},
		"valor sin nombre": func(s salida) {
			s["enumeraciones"] = []any{map[string]any{"esquema": nil, "nombre": "e", "nota": nil, "rango": []int{0, 1}, "valores": []any{map[string]any{"nombre": "", "nota": nil, "rango": []int{0, 1}}}}}
		},
	}
	for nombre, preparar := range casos {
		t.Run(nombre, func(t *testing.T) {
			s := salida{"tablas": []any{tab("", "a", 0, 10, col("x", "int", false, false, 1, 2))}}
			preparar(s)
			m, diags, err := Convertir(s.json(t), fuente)
			if !validation.Es(err, diagrams.CodigoMotorFallo) || m != nil || diags != nil {
				t.Fatalf("%v %v %v", m, diags, err)
			}
		})
	}
}

func relacionMala(columnas []string, cardinalidad string) func(salida) {
	return func(s salida) {
		s["relaciones"] = []any{map[string]any{"nombre": nil, "rango": nil, "extremos": []any{ext("", "a", []string{"x"}, "*", 0, 1), ext("", "a", columnas, cardinalidad, 0, 1)}}}
	}
}

// Dos relaciones sobre los mismos extremos reciben identificadores distintos.
func TestConvertirRelacionesRepetidas(t *testing.T) {
	r := map[string]any{"nombre": nil, "rango": nil, "extremos": []any{ext("", "a", []string{"x"}, "*", 0, 1), ext("", "a", []string{"x"}, "1", 0, 1)}}
	s := salida{"tablas": []any{tab("", "a", 0, 1, col("x", "int", false, false, 0, 1))}, "relaciones": []any{r, r, r}}
	m, _, err := Convertir(s.json(t), " ")
	if err != nil {
		t.Fatal(err)
	}
	const base = "relacion:public.a.x->public.a.x"
	got := []diagrams.ID{m.Relaciones[0].ID, m.Relaciones[1].ID, m.Relaciones[2].ID}
	if !slices.Equal(got, []diagrams.ID{base, base + "~2", base + "~3"}) {
		t.Fatalf("ids = %v", got)
	}
}

// El tope de columnas y el de elementos son inclusivos.
func TestConvertirTopesExactos(t *testing.T) {
	tabla := func(columnas int) salida {
		cs := make([]map[string]any, columnas)
		for i := range cs {
			cs[i] = col(fmt.Sprintf("c%d", i), "int", false, false, 0, 1)
		}
		return salida{"tablas": []any{tab("", "a", 0, 1, cs...)}}
	}
	if _, _, err := Convertir(tabla(MaxElementosModelo-1).json(t), " "); err != nil {
		t.Errorf("modelo en el tope: %v", err)
	}
	_, _, err := Convertir(tabla(MaxColumnas+1).json(t), " ")
	if c, p := codigo(t, err); c != diagrams.CodigoTopeSuperado || p["campo"] != "columnas" {
		t.Errorf("error = %s %v", c, p)
	}
	// Las columnas se suman entre tablas.
	dos := tabla(MaxColumnas)
	dos["tablas"] = append(dos["tablas"].([]any), tab("", "b", 0, 1, col("x", "int", false, false, 0, 1)))
	_, _, err = Convertir(dos.json(t), " ")
	if c, p := codigo(t, err); c != diagrams.CodigoTopeSuperado || p["campo"] != "columnas" {
		t.Errorf("error = %s %v", c, p)
	}
	_, _, err = Convertir(tabla(MaxColumnas).json(t), " ")
	if c, p := codigo(t, err); c != diagrams.CodigoTopeSuperado || p["campo"] != "elementos" {
		t.Errorf("error = %s %v", c, p)
	}
}

func TestClasificarLimites(t *testing.T) {
	casos := map[int]string{
		999: CodigoSemantica, 1000: CodigoSintaxis, 1999: CodigoSintaxis, 2000: CodigoSemantica,
		2999: CodigoSemantica, 3000: CodigoValidacion, 3999: CodigoValidacion,
		4000: CodigoReferenciaDesconocida, 4999: CodigoReferenciaDesconocida, 5000: CodigoSemantica,
	}
	for n, want := range casos {
		if got, _ := clasificar(n, ""); got != want {
			t.Errorf("%d = %s; se esperaba %s", n, got, want)
		}
	}
}

// Los topes previos solo cuentan líneas que declaran una tabla.
func TestTopesPreviosCuentaDeclaraciones(t *testing.T) {
	lleno := strings.Repeat("Table t {\n", MaxTablas)
	for _, extra := range []string{"", "tables x\n", "Table\n", "// Table x\n", "TableGroup g {\n"} {
		if err := TopesPrevios(lleno + extra); err != nil {
			t.Errorf("%q contada como tabla: %v", extra, err)
		}
	}
	for _, extra := range []string{"Table x", "  TABLE x", "\ttable\tx", `Table"x" {`} {
		if err := TopesPrevios(lleno + extra); !validation.Es(err, diagrams.CodigoTopeSuperado) {
			t.Errorf("%q no contada: %v", extra, err)
		}
	}
	if err := TopesPrevios("table"); err != nil {
		t.Errorf("palabra suelta al final: %v", err)
	}
	if err := TopesPrevios(strings.Repeat("x", diagrams.MaxFuente)); err != nil {
		t.Errorf("fuente en el tope: %v", err)
	}
}

// Identificadores y parámetros largos se recortan sin partir caracteres y sin
// colisionar.
func TestRecortesDeTextoLargo(t *testing.T) {
	justo := strings.Repeat("a", diagrams.MaxID)
	if string(acotar(justo)) != justo {
		t.Error("un identificador en el tope no se recorta")
	}
	a, b := acotar("tabla:"+strings.Repeat("ñ", diagrams.MaxID)+"1"), acotar("tabla:"+strings.Repeat("ñ", diagrams.MaxID)+"2")
	if !utf8.ValidString(string(a)) || a == b || !a.Valido() || !b.Valido() || len(a) > diagrams.MaxID || len(a) < diagrams.MaxID-1 {
		t.Errorf("recorte de identificadores: %d %d %v", len(a), len(b), a == b)
	}
	exacto := strings.Repeat("p", diagrams.MaxParametro)
	for entrada, want := range map[string]string{
		exacto:       exacto,
		exacto + "q": exacto,
		// El carácter de dos bytes queda a caballo del tope: se quita entero.
		exacto[1:] + "ñ": exacto[1:],
	} {
		if got := recortar(entrada); got != want {
			t.Errorf("recortar(%d bytes) = %d bytes", len(entrada), len(got))
		}
	}
	largo := strings.Repeat("e", maxEtiqueta-1)
	for entrada, want := range map[string]string{largo + "e": largo + "e", largo + "ee": largo + "e", largo + "ñ": largo} {
		if got := etiqueta(entrada); got != want {
			t.Errorf("etiqueta(%d bytes) = %d bytes", len(entrada), len(got))
		}
	}
}

// El aviso de tipos compara columna a columna, una sola vez por relación, y
// ignora las relaciones lógicas.
func TestCalidadTiposPorPosicion(t *testing.T) {
	m := &Modelo{Tablas: []Tabla{
		{ID: "tabla:public.a", Nombre: "a", Columnas: []Columna{{Nombre: "i", Tipo: "int", PK: true}, {Nombre: "t", Tipo: "text"}, {Nombre: "u", Tipo: "uuid"}}},
	}}
	rel := func(tipo TipoRelacion, o, d []string) Relacion {
		return Relacion{Tipo: tipo, Origen: Extremo{Tabla: "tabla:public.a", Columnas: o}, Destino: Extremo{Tabla: "tabla:public.a", Columnas: d}}
	}
	m.Relaciones = []Relacion{
		rel(Fisica, []string{"i", "t"}, []string{"i", "u"}),
		rel(Fisica, []string{"t", "u"}, []string{"i", "i"}),
		rel(Logica, []string{"i"}, []string{"t"}),
		rel(Fisica, []string{"i"}, []string{"t", "u"}),
		rel(Fisica, []string{"i"}, []string{"no-existe"}),
	}
	d := Calidad(m)
	if len(d) != 2 || d[0].Parametros["origen"] != "a.t" || d[0].Parametros["destino"] != "a.u" || d[1].Parametros["origen"] != "a.t" || d[1].Parametros["destino"] != "a.i" {
		t.Fatalf("diagnósticos = %+v", d)
	}
}

// La llave se cierra donde falta, sin duplicar correcciones y sin proponer
// nada ante diagnósticos sin rango o de otra revisión.
func TestCorreccionesDeLlave(t *testing.T) {
	d := func(desde int) diagrams.Diagnostico {
		return diagrams.Diagnostico{Codigo: CodigoLlaveSinCerrar, Rango: &diagrams.Rango{Desde: desde, Hasta: desde}}
	}
	texto := "a {\n"
	cs := NuevoLenguaje(nil).Correcciones(languages.Fuente{Texto: texto}, []diagrams.Diagnostico{
		{Codigo: CodigoLlaveSinCerrar}, d(99), d(4), d(4), d(3), d(0),
		{Codigo: CodigoSintaxis, Rango: &diagrams.Rango{Desde: 1, Hasta: 1}},
	})
	got := []string{}
	for _, c := range cs {
		got = append(got, fmt.Sprintf("%d:%q", c.Cambios[0].Desde, c.Cambios[0].Texto))
	}
	if want := []string{`4:"}"`, `3:"\n}"`, `0:"}"`}; !slices.Equal(got, want) {
		t.Fatalf("correcciones = %v", got)
	}
}

// La búsqueda estructural analiza por sí misma una fuente que aún no está en
// la caché.
func TestSimbolosDeFuenteNoAnalizada(t *testing.T) {
	l := NuevoLenguaje(analizadorDePrueba(t))
	if s := l.Simbolos(languages.Fuente{Texto: "Table solo_para_simbolos {\n  id int\n}\n"}); len(s) != 2 {
		t.Fatalf("símbolos = %+v", s)
	}
}

// Quien recibe los diagnósticos puede modificarlos sin alterar la caché.
func TestAnalizarNoComparteDiagnosticos(t *testing.T) {
	an := analizadorDePrueba(t)
	const fuente = "Table cache_de_diagnosticos {\n"
	var rango diagrams.Rango
	var codigoDbml string
	for i := range 3 {
		_, d, err := an.Analizar(t.Context(), fuente)
		if err != nil || len(d) == 0 {
			t.Fatal(d, err)
		}
		if i == 0 {
			rango, codigoDbml = *d[0].Rango, d[0].Parametros["codigoDbml"]
		} else if *d[0].Rango != rango || d[0].Parametros["codigoDbml"] != codigoDbml {
			t.Fatalf("la caché se alteró: %+v", d[0])
		}
		d[0].Rango.Desde, d[0].Parametros["codigoDbml"] = -1, "x"
	}
}

// El aviso de modo de rendimiento empieza por encima del tope, no en él.
func TestModoRendimientoEnElTope(t *testing.T) {
	var b strings.Builder
	for i := range TopeDistribucion {
		fmt.Fprintf(&b, "Table tope%d {\n  id int [pk]\n}\n", i)
	}
	r := renderizar(t, b.String(), "")
	if r.Escena == nil || slices.ContainsFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoModoRendimiento }) {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
}
