package dbml

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Cada operación se comprueba con la fuente resultante completa: una edición
// que toque un carácter de más (comentarios, sangría, ajustes vecinos) falla.

// editarExacto aplica la edición sobre la fuente y exige el texto esperado y
// que vuelva a compilar.
func editarExacto(t *testing.T, fuente string, op Edicion, want string) {
	t.Helper()
	an := analizadorDePrueba(t)
	m, diags, err := an.Analizar(t.Context(), fuente)
	if err != nil || m == nil {
		t.Fatalf("la fuente de partida no compila: %v %+v", err, diags)
	}
	r, err := Editar(fuente, m, op)
	if err != nil {
		t.Fatalf("Editar(%s): %v", op.Operacion, err)
	}
	got := aplicar(t, fuente, r.Cambios)
	if got != want {
		t.Fatalf("fuente editada:\n%q\nse esperaba:\n%q", got, want)
	}
	// Los cambios van en orden y no se solapan.
	if op.Operacion == OpBorrarTabla || op.Operacion == OpBorrarColumna || op.Operacion == OpBorrarRelacion {
		for i := 1; i < len(r.Cambios); i++ {
			if r.Cambios[i].Desde < r.Cambios[i-1].Hasta {
				t.Fatalf("cambios solapados o desordenados: %+v", r.Cambios)
			}
		}
	}
	if m2, diags, err := an.Analizar(t.Context(), got); err != nil || m2 == nil {
		t.Fatalf("la fuente editada no compila: %v %+v\n%s", err, diags, got)
	}
}

func relacionDe(t *testing.T, fuente string, columna string) diagrams.ID {
	t.Helper()
	m, _, err := analizadorDePrueba(t).Analizar(t.Context(), fuente)
	if err != nil || m == nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(m.Relaciones, func(r Relacion) bool { return r.Origen.Columnas[0] == columna })
	if i < 0 {
		t.Fatalf("sin relación desde %s: %+v", columna, m.Relaciones)
	}
	return m.Relaciones[i].ID
}

func ajusteNulable(v bool) Edicion {
	return Edicion{Operacion: OpCambiarNulabilidad, Tabla: "tabla:public.a", Columna: "x", Nulable: &v}
}

func TestEditarAjustesExactos(t *testing.T) {
	casos := []struct {
		nombre, fuente string
		op             Edicion
		want           string
	}{
		{
			"coma, corchete y escape dentro de una cadena",
			"Table a {\n  x varchar [default: 'a\\'], b', null]\n}\n", ajusteNulable(false),
			"Table a {\n  x varchar [not null, default: 'a\\'], b']\n}\n",
		},
		{
			"expresión entre acentos graves con corchete",
			"Table a {\n  x int [default: `ARRAY[1,2]`, unique]\n}\n", ajusteNulable(false),
			"Table a {\n  x int [not null, default: `ARRAY[1,2]`, unique]\n}\n",
		},
		{
			"quitar el único ajuste elimina el bloque y el espacio",
			"Table a {\n  x int \t[not null] // queda\n}\n", ajusteNulable(true),
			"Table a {\n  x int // queda\n}\n",
		},
		{
			"hacer nulable una columna sin ajustes no cambia nada",
			"Table a {\n  x int // queda\n}\n", ajusteNulable(true),
			"Table a {\n  x int // queda\n}\n",
		},
		{
			"mayúsculas y espacios del ajuste anterior",
			"Table a {\n  x int [NOT   NULL, pk]\n}\n", ajusteNulable(true),
			"Table a {\n  x int [pk]\n}\n",
		},
		{
			"tipo con argumentos",
			"Table a {\n  x decimal(10,2) [pk]\n}\n", ajusteNulable(false),
			"Table a {\n  x decimal(10,2) [not null, pk]\n}\n",
		},
		{
			"cambiar la nota conserva los demás ajustes",
			"Table a {\n  x int [pk, note: 'vieja, con coma', unique]\n}\n",
			Edicion{Operacion: OpCambiarNota, Tabla: "tabla:public.a", Columna: "x", Nota: `c:\d 'e'`},
			"Table a {\n  x int [note: 'c:\\\\d \\'e\\'', pk, unique]\n}\n",
		},
		{
			"nota vacía la quita",
			"Table a {\n  x int [note: 'n', pk]\n}\n",
			Edicion{Operacion: OpCambiarNota, Tabla: "tabla:public.a", Columna: "x"},
			"Table a {\n  x int [pk]\n}\n",
		},
		{
			"nota en el límite de 4096 bytes",
			"Table a {\n  x int\n}\n",
			Edicion{Operacion: OpCambiarNota, Tabla: "tabla:public.a", Columna: "x", Nota: strings.Repeat("n", 4096)},
			"Table a {\n  x int [note: '" + strings.Repeat("n", 4096) + "']\n}\n",
		},
		{
			"tipo nuevo sustituye solo el tipo",
			"Table a {\n  x decimal (10, 2) [pk] // c\n}\n",
			Edicion{Operacion: OpCambiarTipo, Tabla: "tabla:public.a", Columna: "x", TipoDato: "varchar(20)"},
			"Table a {\n  x varchar(20) [pk] // c\n}\n",
		},
		{
			"renombrar una tabla con esquema y ajustes de cabecera",
			"Table s . a [headercolor: #fff] {\n  x int\n}\n",
			Edicion{Operacion: OpRenombrarTabla, Tabla: "tabla:s.a", Nombre: `b "c"`},
			"Table s . \"b \\\"c\\\"\" [headercolor: #fff] {\n  x int\n}\n",
		},
		{
			"renombrar una columna entre comillas",
			"Table a {\n  \"x y\" int [pk]\n}\n",
			Edicion{Operacion: OpRenombrarColumna, Tabla: "tabla:public.a", Columna: "x y", Nombre: "x_1"},
			"Table a {\n  x_1 int [pk]\n}\n",
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) { editarExacto(t, c.fuente, c.op, c.want) })
	}
}

func TestEditarCreacionExacta(t *testing.T) {
	nueva := Edicion{Operacion: OpCrearColumna, Tabla: "tabla:public.a", Nombre: "z", TipoDato: "int"}
	tabla := func(esquema, nombre string) Edicion {
		return Edicion{Operacion: OpCrearTabla, Esquema: esquema, Nombre: nombre, Columnas: []ColumnaNueva{{Nombre: "id", TipoDato: "int", PK: true}, {Nombre: "a b", TipoDato: "int[]"}}}
	}
	cuerpo := " {\n  id int [pk]\n  \"a b\" int[]\n}\n"
	const dos = "Table a {\n  id int\n  b int\n}\nTable s.c {\n  id int\n  b int\n}"
	ref := func(card string, o, d []string) Edicion {
		return Edicion{Operacion: OpCrearRelacion, Cardinalidad: card, Origen: Extremo{Tabla: "tabla:public.a", Columnas: o}, Destino: Extremo{Tabla: "tabla:s.c", Columnas: d}}
	}
	id, b := []string{"id"}, []string{"b"}
	casos := []struct {
		nombre, fuente string
		op             Edicion
		want           string
	}{
		{"sangría con tabulador y llave sangrada", "Table a {\n\tx int\n  }\n", nueva, "Table a {\n\tx int\n\tz int\n  }\n"},
		{"sangría de cuatro espacios", "Table a {\n    x int\n}\n", nueva, "Table a {\n    x int\n    z int\n}\n"},
		{"llave en la línea de la última columna", "Table a {\n    x int }\n", nueva, "Table a {\n    x int \n    z int\n}\n"},
		{"primera columna en la línea de cabecera", "Table a { x int\n}\n", nueva, "Table a { x int\n  z int\n}\n"},
		{"tabla en fuente vacía", "", tabla("", "n"), "Table n" + cuerpo},
		{"tabla tras fuente sin salto final", "// c", tabla("public", "n"), "// c\n\nTable n" + cuerpo},
		{"tabla tras fuente con salto final y con esquema", "// c\n", tabla("s x", "n"), "// c\n\nTable \"s x\".n" + cuerpo},
		{"relación sin cardinalidad y sin salto final", dos, ref("", b, id), dos + "\nRef: a.b > s.c.id\n"},
		{"relación N:1 con salto final", dos + "\n", ref("N:1", b, id), dos + "\nRef: a.b > s.c.id\n"},
		{"relación 1:1", dos, ref("1:1", b, id), dos + "\nRef: a.b - s.c.id\n"},
		{"relación N:M", dos, ref("N:M", id, id), dos + "\nRef: a.id <> s.c.id\n"},
		{"relación compuesta", dos, ref("", []string{"id", "b"}, []string{"id", "b"}), dos + "\nRef: a.(id, b) > s.c.(id, b)\n"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) { editarExacto(t, c.fuente, c.op, c.want) })
	}
}

func TestEditarBorradoExacto(t *testing.T) {
	const b = "Table b {\n  id int\n  j int\n}\n"
	col := func(c string) Edicion {
		return Edicion{Operacion: OpBorrarColumna, Tabla: "tabla:public.a", Columna: c}
	}
	tablaB := Edicion{Operacion: OpBorrarTabla, Tabla: "tabla:public.b"}
	casos := []struct {
		nombre, fuente string
		op             Edicion
		want           string
	}{
		{"columna intermedia con su línea", "Table a {\n\tx int\n\ty int\n\tz int\n}\n", col("y"), "Table a {\n\tx int\n\tz int\n}\n"},
		{"columna en la línea de cabecera", "Table a { x int\n  y int\n}\n", col("x"), "Table a {   y int\n}\n"},
		{"columna seguida de la llave", "Table a {\n  y int\n  x int }\n", col("x"), "Table a {\n  y int\n }\n"},
		{"columna con comentario detrás", "Table a {\n  x int // queda\n  y int\n}\n", col("x"), "Table a {\n // queda\n  y int\n}\n"},
		{"columna con fin de línea CRLF", "Table a {\r\n  x int\r\n  y int\r\n}\r\n", col("x"), "Table a {\r\n  y int\r\n}\r\n"},
		{
			"columna con referencia en línea no toca las demás relaciones",
			b + "Table a {\n  x int [ref: > b.id]\n  y int [ref: > b.j]\n}\n", col("x"),
			b + "Table a {\n  y int [ref: > b.j]\n}\n",
		},
		{
			"columna destino quita la referencia en línea de la otra tabla",
			b + "Table a {\n  x int [pk, ref: > b.id]\n}\n",
			Edicion{Operacion: OpBorrarColumna, Tabla: "tabla:public.b", Columna: "id"},
			"Table b {\n  j int\n}\nTable a {\n  x int [pk]\n}\n",
		},
		{
			"tabla con dos referencias en línea y una Ref sangrada",
			b + "Table a {\n  x int [ref: > b.id, not null, ref: > b.j]\n  y int\n}\n  Ref r: a.y > b.id // c\n", tablaB,
			"Table a {\n  x int [not null]\n  y int\n}\n // c\n",
		},
		{
			"tabla destino de referencia única en línea",
			b + "Table a {\n  x int [ref: > b.id]\n}\n", tablaB,
			"Table a {\n  x int\n}\n",
		},
		{
			"tabla al final sin salto",
			"Table a {\n  x int\n}\n" + strings.TrimSuffix(b, "\n"), tablaB,
			"Table a {\n  x int\n}\n",
		},
		{
			"tabla con esquema y Ref que no la nombra",
			b + "Table a {\n  x int\n  y int\n}\nTable s.b {\n  id int\n}\nRef: a.x > b.id\nRef: a.y > s.b.id\n",
			Edicion{Operacion: OpBorrarTabla, Tabla: "tabla:s.b"},
			b + "Table a {\n  x int\n  y int\n}\nRef: a.x > b.id\n",
		},
		{
			"Ref escrita en la primera línea, antes de la tabla que se borra",
			"Ref: a.x > b.id\nTable a {\n  x int\n}\n" + b, tablaB,
			"Table a {\n  x int\n}\n",
		},
		{
			"referencia en línea muy separada del ajuste anterior",
			b + "Table a {\n  x int [pk,                              ref: > b.id]\n}\n", tablaB,
			"Table a {\n  x int [pk]\n}\n",
		},
		{"columna con espacios al final de la línea", "Table a {\n  x int \t \n  y int\n}\n", col("x"), "Table a {\n  y int\n}\n"},
		{"tabla final con espacios y sin salto", "Table a {\n  x int\n}\n" + strings.TrimSuffix(b, "\n") + " \t", tablaB, "Table a {\n  x int\n}\n"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) { editarExacto(t, c.fuente, c.op, c.want) })
	}
	t.Run("Ref en forma de bloque", func(t *testing.T) {
		fuente := b + "Table a {\n  x int\n}\nRef r {\n  a.x > b.id\n}\n// fin\n"
		editarExacto(t, fuente, Edicion{Operacion: OpBorrarRelacion, Relacion: relacionDe(t, fuente, "x")}, b+"Table a {\n  x int\n}\n// fin\n")
	})
}

// Fallo: datos no válidos o que no existen; nunca se devuelven cambios.
func TestEditarLimitesDeNombre(t *testing.T) {
	m, _, err := analizadorDePrueba(t).Analizar(t.Context(), fuenteBase)
	if err != nil || m == nil {
		t.Fatal(err)
	}
	renombrar := func(n string) error {
		_, err := Editar(fuenteBase, m, Edicion{Operacion: OpRenombrarColumna, Tabla: "tabla:public.pedidos", Columna: "id", Nombre: n})
		return err
	}
	for _, n := range []string{"a b", strings.Repeat("n", diagrams.MaxParametro), "ñ😀"} {
		if err := renombrar(n); err != nil {
			t.Errorf("%q rechazado: %v", n, err)
		}
	}
	for _, n := range []string{"", strings.Repeat("n", diagrams.MaxParametro+1), "a\nb", "a\x00", "a\x1f", "a\x7f"} {
		if err := renombrar(n); !validation.Es(err, CodigoEdicionNoValida) {
			t.Errorf("%q aceptado: %v", n, err)
		}
	}
}

func TestEditarMasRechazos(t *testing.T) {
	m, _, err := analizadorDePrueba(t).Analizar(t.Context(), fuenteBase)
	if err != nil || m == nil {
		t.Fatal(err)
	}
	ok := ColumnaNueva{Nombre: "id", TipoDato: "int"}
	ext := Extremo{Tabla: "tabla:public.pedidos", Columnas: []string{"id"}}
	casos := map[string]Edicion{
		"tabla nueva sin nombre":            {Operacion: OpCrearTabla, Columnas: []ColumnaNueva{ok}},
		"esquema nuevo con salto":           {Operacion: OpCrearTabla, Esquema: "a\nb", Nombre: "n", Columnas: []ColumnaNueva{ok}},
		"columna nueva sin nombre":          {Operacion: OpCrearTabla, Nombre: "n", Columnas: []ColumnaNueva{ok, {TipoDato: "int"}}},
		"columna nueva con tipo inyectado":  {Operacion: OpCrearTabla, Nombre: "n", Columnas: []ColumnaNueva{{Nombre: "x", TipoDato: "int\n}"}}},
		"añadir columna con tipo no válido": {Operacion: OpCrearColumna, Tabla: "tabla:public.pedidos", Nombre: "x", TipoDato: "int [pk]"},
		"añadir columna sin nombre":         {Operacion: OpCrearColumna, Tabla: "tabla:public.pedidos", TipoDato: "int"},
		"añadir columna a tabla ajena":      {Operacion: OpCrearColumna, Tabla: "tabla:public.z", Nombre: "x", TipoDato: "int"},
		"nota con salto de línea":           {Operacion: OpCambiarNota, Tabla: "tabla:public.pedidos", Columna: "id", Nota: "a\nb"},
		"nota con retorno":                  {Operacion: OpCambiarNota, Tabla: "tabla:public.pedidos", Columna: "id", Nota: "a\rb"},
		"nota demasiado larga":              {Operacion: OpCambiarNota, Tabla: "tabla:public.pedidos", Columna: "id", Nota: strings.Repeat("n", 4097)},
		"cardinalidad desconocida":          {Operacion: OpCrearRelacion, Origen: ext, Destino: ext, Cardinalidad: "1:N"},
		"extremo sin columnas":              {Operacion: OpCrearRelacion, Origen: Extremo{Tabla: ext.Tabla}, Destino: ext},
		"extremo con columna ajena":         {Operacion: OpCrearRelacion, Origen: ext, Destino: Extremo{Tabla: ext.Tabla, Columnas: []string{"z"}}},
		"extremo con tabla ajena":           {Operacion: OpCrearRelacion, Origen: Extremo{Tabla: "tabla:public.z", Columnas: []string{"id"}}, Destino: ext},
		"borrar tabla ajena":                {Operacion: OpBorrarTabla, Tabla: "tabla:public.z"},
		"borrar columna ajena":              {Operacion: OpBorrarColumna, Tabla: "tabla:public.pedidos", Columna: "z"},
		"borrar columna de tabla ajena":     {Operacion: OpBorrarColumna, Tabla: "tabla:public.z", Columna: "id"},
		"borrar relación ajena":             {Operacion: OpBorrarRelacion, Relacion: "relacion:x"},
	}
	for nombre, e := range casos {
		t.Run(nombre, func(t *testing.T) {
			r, err := Editar(fuenteBase, m, e)
			if !validation.Es(err, CodigoEdicionNoValida) || len(r.Cambios) != 0 {
				t.Fatalf("resultado = %+v, %v", r, err)
			}
		})
	}
}

// Un modelo de otra revisión (rangos fuera de la fuente o que ya no contienen
// el objeto) se rechaza sin producir cambios ni entrar en pánico.
func TestEditarModeloDesfasado(t *testing.T) {
	falso := false
	// La última fuente corta las tablas por la mitad: el inicio de sus rangos
	// existe y el final no.
	for _, fuente := range []string{fuenteBase[:60], "", strings.Repeat(" ", text.LongitudUTF16(fuenteBase))} {
		m := modeloBase(t)
		for _, e := range []Edicion{
			{Operacion: OpRenombrarTabla, Tabla: "tabla:public.pedidos", Nombre: "x"},
			{Operacion: OpRenombrarColumna, Tabla: "tabla:public.pedidos", Columna: "id", Nombre: "x"},
			{Operacion: OpCambiarTipo, Tabla: "tabla:public.pedidos", Columna: "id", TipoDato: "int"},
			{Operacion: OpCambiarNulabilidad, Tabla: "tabla:public.pedidos", Columna: "id", Nulable: &falso},
			{Operacion: OpCrearColumna, Tabla: "tabla:public.pedidos", Nombre: "x", TipoDato: "int"},
		} {
			r, err := Editar(fuente, m, e)
			if !validation.Es(err, CodigoEdicionNoValida) || len(r.Cambios) != 0 {
				t.Errorf("%s sobre %d bytes: %+v, %v", e.Operacion, len(fuente), r, err)
			}
		}
	}
}
