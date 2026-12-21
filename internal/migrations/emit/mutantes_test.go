package emit

// 015 T017 · Matriz de emisión por operación y dialecto, revisada a mano
// frente a la sintaxis de cada motor; fija el SQL exacto y sus rutas de
// revisión manual (TST-003). Para regenerarla: DIAGRAMAS_ACTUALIZAR=1.

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"diagramas/internal/interchange/sql"
)

func operacionesDeLaMatriz() []Op {
	return []Op{
		{Tipo: CrearTabla, Esquema: "s", Tabla: "t", Definiciones: []Columna{{"a", "integer", false, ""}, {"b", "text", true, "'x'"}}, Clave: []string{"a"}},
		{Tipo: CrearTabla, Tabla: "t", Definiciones: []Columna{{"a", "integer", true, ""}}},
		{Tipo: RenombrarTabla, Esquema: "s", Tabla: "t", Nuevo: "u"},
		{Tipo: AnadirColumna, Esquema: "s", Tabla: "t", Columna: "c", TipoDespues: "integer", Nula: true},
		{Tipo: RenombrarColumna, Esquema: "s", Tabla: "t", Columna: "c", Nuevo: "d"},
		{Tipo: CambiarTipo, Esquema: "s", Tabla: "t", Columna: "c", TipoDespues: "bigint", Nula: true},
		{Tipo: CambiarNulidad, Esquema: "s", Tabla: "t", Columna: "c", TipoDespues: "bigint"},
		{Tipo: CambiarNulidad, Esquema: "s", Tabla: "t", Columna: "c", Nula: true},
		{Tipo: CambiarNulidad, Esquema: "s", Tabla: "t", Columna: "c"},
		{Tipo: CambiarTipo, Esquema: "s", Tabla: "t", Columna: "c"},
		{Tipo: CambiarPredeterm, Esquema: "s", Tabla: "t", Columna: "c", Predeterminado: "0"},
		{Tipo: CambiarPredeterm, Esquema: "s", Tabla: "t", Columna: "c"},
		{Tipo: CrearIndice, Esquema: "s", Tabla: "t", Nombre: "ix", Columnas: []string{"a", "b"}, Unico: true},
		{Tipo: CrearIndice, Tabla: "t", Nombre: "ix", Columnas: []string{"a"}},
		{Tipo: BorrarIndice, Esquema: "s", Tabla: "t", Nombre: "ix"},
		{Tipo: CrearUnica, Esquema: "s", Tabla: "t", Nombre: "uq", Columnas: []string{"a"}},
		{Tipo: BorrarUnica, Esquema: "s", Tabla: "t", Nombre: "uq"},
		{Tipo: CrearForanea, Esquema: "s", Tabla: "t", Nombre: "fk", Columnas: []string{"a"}, RefEsquema: "s", RefTabla: "r", RefColumnas: []string{"id"}, AlBorrar: "cascade", AlActualizar: "set null"},
		{Tipo: BorrarForanea, Esquema: "s", Tabla: "t", Nombre: "fk"},
		{Tipo: CrearClavePrim, Esquema: "s", Tabla: "t", Columnas: []string{"a"}},
		{Tipo: BorrarClavePrim, Esquema: "s", Tabla: "t", Nombre: "pk"},
		{Tipo: BorrarClavePrim, Esquema: "s", Tabla: "t"},
		{Tipo: BorrarColumna, Esquema: "s", Tabla: "t", Columna: "c"},
		{Tipo: BorrarTabla, Esquema: "s", Tabla: "t"},
	}
}

func TestMatrizDeEmisionPorOperacionYDialecto(t *testing.T) {
	var b strings.Builder
	for _, o := range operacionesDeLaMatriz() {
		for _, d := range sql.Dialectos {
			r, err := Sentencias(d, o)
			fmt.Fprintf(&b, "%s|%s|%q|%q|%v\n", o.Tipo, d, r.Sentencias, r.Manual, err)
		}
	}
	if os.Getenv("DIAGRAMAS_ACTUALIZAR") == "1" {
		if err := os.WriteFile("testdata/matriz.txt", []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	esperado, err := os.ReadFile("testdata/matriz.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, want := strings.Split(b.String(), "\n"), strings.Split(strings.ReplaceAll(string(esperado), "\r\n", "\n"), "\n")
	if len(got) != len(want) {
		t.Fatalf("líneas: %d, se esperaban %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("línea %d:\n  obtenido: %s\n  esperado: %s", i+1, got[i], want[i])
		}
	}
}

func TestIdentificadorRechazaCadaCaracterDeControl(t *testing.T) {
	for _, r := range []rune{0x00, 0x09, 0x0a, 0x1f, 0x7f, '\u0085', '\u2028', '\u2029'} {
		if _, err := Sentencias(sql.PostgreSQL, Op{Tipo: BorrarTabla, Tabla: "a" + string(r) + "b"}); err == nil {
			t.Errorf("U+%04X debe rechazarse", r)
		}
	}
	// Los inmediatamente fuera del rango no son de control.
	for _, r := range []rune{0x20, 0x7e, 0x80, 0x84, 0x86, 'é'} {
		if _, err := Sentencias(sql.PostgreSQL, Op{Tipo: BorrarTabla, Tabla: "a" + string(r) + "b"}); err != nil && !strings.Contains(err.Error(), "identificador") {
			t.Errorf("U+%04X: %v", r, err)
		}
	}
	if _, err := Sentencias(sql.PostgreSQL, Op{Tipo: BorrarTabla, Tabla: "ok", Esquema: "es\nquema"}); err == nil {
		t.Error("el esquema también se valida")
	}
	if _, err := Sentencias(sql.PostgreSQL, Op{Tipo: CrearIndice, Tabla: "t", Nombre: "n", Columnas: []string{"a", "b\nc"}}); err == nil {
		t.Error("cada columna se valida")
	}
}

func TestEmisionRechazaEntradasIncompletasOMalformadas(t *testing.T) {
	casos := map[string]Op{
		"tabla sin columnas":         {Tipo: CrearTabla, Tabla: "t"},
		"clave con control":          {Tipo: CrearTabla, Tabla: "t", Definiciones: []Columna{{"a", "integer", true, ""}}, Clave: []string{"x\ny"}},
		"columna con tipo hostil":    {Tipo: CrearTabla, Tabla: "t", Definiciones: []Columna{{"a", "integer); DROP", true, ""}}},
		"predeterminado hostil":      {Tipo: CrearTabla, Tabla: "t", Definiciones: []Columna{{"a", "integer", true, "1; DROP TABLE x"}}},
		"renombrar con nombre malo":  {Tipo: RenombrarTabla, Tabla: "t", Nuevo: "a\nb"},
		"añadir columna sin tipo":    {Tipo: AnadirColumna, Tabla: "t", Columna: "c", TipoDespues: "int);--"},
		"borrar columna mala":        {Tipo: BorrarColumna, Tabla: "t", Columna: "c\nd"},
		"renombrar columna nombre":   {Tipo: RenombrarColumna, Tabla: "t", Columna: "c", Nuevo: "d\ne"},
		"renombrar columna origen":   {Tipo: RenombrarColumna, Tabla: "t", Columna: "c\nd", Nuevo: "e"},
		"predeterminado columna":     {Tipo: CambiarPredeterm, Tabla: "t", Columna: "c", Predeterminado: "1; --"},
		"predeterminado col mala":    {Tipo: CambiarPredeterm, Tabla: "t", Columna: "c\nd", Predeterminado: "1"},
		"índice sin columnas":        {Tipo: CrearIndice, Tabla: "t", Nombre: "ix"},
		"índice nombre malo":         {Tipo: CrearIndice, Tabla: "t", Nombre: "i\nx", Columnas: []string{"a"}},
		"índice borrar nombre malo":  {Tipo: BorrarIndice, Tabla: "t", Nombre: "i\nx", Esquema: "s"},
		"única sin columnas":         {Tipo: CrearUnica, Tabla: "t", Nombre: "u"},
		"única nombre malo":          {Tipo: CrearUnica, Tabla: "t", Nombre: "u\nq", Columnas: []string{"a"}},
		"foránea sin referencia":     {Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r"},
		"foránea tabla mala":         {Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r\nx", RefColumnas: []string{"id"}},
		"foránea acción hostil":      {Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"id"}, AlBorrar: "CASCADE; DROP"},
		"foránea acción actualizar":  {Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"id"}, AlActualizar: "x"},
		"borrar única nombre malo":   {Tipo: BorrarUnica, Tabla: "t", Nombre: "u\nq"},
		"clave sin columnas":         {Tipo: CrearClavePrim, Tabla: "t"},
		"tipo de operación ausente":  {Tipo: "no-existe", Tabla: "t"},
		"cambiar tipo hostil":        {Tipo: CambiarTipo, Tabla: "t", Columna: "c", TipoDespues: "int); --"},
		"cambiar tipo en sqlite":     {Tipo: CambiarTipo, Tabla: "t", Columna: "c", TipoDespues: "int); --"},
		"cambiar columna nombre":     {Tipo: CambiarTipo, Tabla: "t", Columna: "c\nd", TipoDespues: "int"},
		"cambiar nulidad hostil":     {Tipo: CambiarNulidad, Tabla: "t", Columna: "c", TipoDespues: "x;y"},
		"tabla vacía":                {Tipo: BorrarTabla},
		"restricción sin nombre":     {Tipo: CrearUnica, Tabla: "t", Columnas: []string{"a"}},
		"foránea esquema referencia": {Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefEsquema: "e\nx", RefTabla: "r", RefColumnas: []string{"id"}},
	}
	for nombre, o := range casos {
		for _, d := range sql.Dialectos {
			if r, err := Sentencias(d, o); err == nil && r.Manual == "" {
				t.Errorf("%s (%s) debe rechazarse o ir a revisión: %v", nombre, d, r.Sentencias)
			}
		}
	}
	if _, err := Sentencias(sql.Dialecto("oracle"), Op{Tipo: BorrarTabla, Tabla: "t"}); err == nil {
		t.Error("un dialecto desconocido se rechaza")
	}
	// Las acciones referenciales válidas se normalizan en mayúsculas y espacios.
	r, err := Sentencias(sql.PostgreSQL, Op{Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"id"}, AlBorrar: " set   default ", AlActualizar: "no action"})
	if err != nil || !strings.Contains(r.Sentencias[0], "ON DELETE SET DEFAULT ON UPDATE NO ACTION;") {
		t.Fatalf("%v %v", r, err)
	}
	r, _ = Sentencias(sql.PostgreSQL, Op{Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"id"}, AlActualizar: "restrict"})
	if !strings.HasSuffix(r.Sentencias[0], `("id") ON UPDATE RESTRICT;`) {
		t.Fatalf("%v", r)
	}
}

func TestCabeceraConVariosArchivosIndicaElOrden(t *testing.T) {
	c := Cabecera{Tipo: "principal", Dialecto: sql.PostgreSQL, Version: "16", Documento: "d", GeneradoEn: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Orden: 2, TotalArchivos: 3}
	if s := c.Texto(); !strings.Contains(s, "Orden de aplicación: 2 de 3") || !strings.Contains(s, "no disponible") {
		t.Fatalf("%s", s)
	}
	c.TotalArchivos = 1
	if s := c.Texto(); strings.Contains(s, "Orden de aplicación") {
		t.Fatalf("un solo archivo no lleva orden:\n%s", s)
	}
	c.TotalArchivos, c.Instantanea = 0, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if s := c.Texto(); strings.Contains(s, "Orden de aplicación") || !strings.Contains(s, "2026-01-01T00:00:00Z") {
		t.Fatalf("%s", s)
	}
}

func TestComentarioPartePorTodosLosSaltosYDescartaLoVacio(t *testing.T) {
	if got := Comentario("a\r\nb\u2028c\u2029d\u0085e\n\n\nf"); got != "-- a\n-- b\n-- c\n-- d\n-- e\n-- f\n" {
		t.Fatalf("%q", got)
	}
	if Comentario("") != "" || Comentario("\n\n") != "" {
		t.Fatal("sin texto no hay comentario")
	}
}

func TestEnvolverPorMotor(t *testing.T) {
	cuerpo := []string{"X;"}
	casos := map[sql.Dialecto][]string{
		sql.PostgreSQL: {"BEGIN;", "X;", "COMMIT;"},
		sql.SQLite:     {"BEGIN;", "X;", "COMMIT;"},
		sql.MySQL:      {"START TRANSACTION;", "X;", "COMMIT;"},
		sql.MariaDB:    {"START TRANSACTION;", "X;", "COMMIT;"},
		sql.SQLServer:  {"SET XACT_ABORT ON;", "BEGIN TRANSACTION;", "X;", "COMMIT TRANSACTION;"},
	}
	for d, w := range casos {
		if got := Envolver(d, cuerpo); strings.Join(got, "|") != strings.Join(w, "|") {
			t.Errorf("%s: %v", d, got)
		}
	}
	if len(cuerpo) != 1 {
		t.Fatal("no modifica la entrada")
	}
}

func TestIdentificadorConEspacioSeCitaYNoSeRechaza(t *testing.T) {
	r, err := Sentencias(sql.PostgreSQL, Op{Tipo: BorrarTabla, Tabla: "a b"})
	if err != nil || r.Sentencias[0] != `DROP TABLE "a b";` {
		t.Fatalf("%v %v", r, err)
	}
}
