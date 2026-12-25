package emit

import (
	"errors"
	"strings"
	"testing"
	"time"

	"diagramas/internal/interchange/sql"
)

// analizar recorre un script respetando comillas, identificadores y
// comentarios de línea. Devuelve el número de sentencias terminadas en «;» y
// el texto restante sin lo citado. Falla si queda algo sin cerrar.
func analizar(t *testing.T, d sql.Dialecto, s string) (sentencias int, resto string) {
	t.Helper()
	var r strings.Builder
	cierre := map[byte]byte{'"': '"', '`': '`', '[': ']'}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			t.Fatalf("comentario de bloque sin citar en %q", s)
		case c == '\'':
			i++
			for ; i < len(s); i++ {
				if d == sql.MySQL || d == sql.MariaDB {
					if s[i] == '\\' {
						i++
						continue
					}
				}
				if s[i] == '\'' {
					if i+1 < len(s) && s[i+1] == '\'' {
						i++
						continue
					}
					break
				}
			}
			if i >= len(s) {
				t.Fatalf("cadena sin cerrar en %q", s)
			}
		case (c == '"' && d != sql.SQLServer) || c == '`' || (c == '[' && d == sql.SQLServer):
			fin := cierre[c]
			i++
			for ; i < len(s); i++ {
				if s[i] == fin {
					if i+1 < len(s) && s[i+1] == fin {
						i++
						continue
					}
					break
				}
			}
			if i >= len(s) {
				t.Fatalf("identificador sin cerrar en %q", s)
			}
		case c == ';':
			sentencias++
		default:
			r.WriteByte(c)
		}
	}
	return sentencias, r.String()
}

var hostiles = []string{
	`a"; DROP TABLE victima; --`,
	`a]; DROP TABLE victima; --`,
	"a`; DROP TABLE victima; --",
	`a'; DROP TABLE victima; --`,
	"a\n-- x\nDROP TABLE victima;",
	"a\u2028DROP TABLE victima;",
	`*/ DROP TABLE victima; /*`,
	`a\'; DROP TABLE victima; --`,
	"]]\"\"``''",
}

func opsCompletas(n string) []Op {
	return []Op{
		{Tipo: CrearTabla, Esquema: n, Tabla: n, Definiciones: []Columna{{Nombre: n, Tipo: "integer"}}, Clave: []string{n}},
		{Tipo: BorrarTabla, Esquema: n, Tabla: n},
		{Tipo: RenombrarTabla, Esquema: n, Tabla: n, Nuevo: n + "2"},
		{Tipo: AnadirColumna, Esquema: n, Tabla: n, Columna: n, TipoDespues: "integer", Nula: true},
		{Tipo: BorrarColumna, Esquema: n, Tabla: n, Columna: n},
		{Tipo: RenombrarColumna, Esquema: n, Tabla: n, Columna: n, Nuevo: n + "2"},
		{Tipo: CambiarTipo, Esquema: n, Tabla: n, Columna: n, TipoAntes: "integer", TipoDespues: "bigint"},
		{Tipo: CambiarNulidad, Esquema: n, Tabla: n, Columna: n, TipoDespues: "integer"},
		{Tipo: CambiarPredeterm, Esquema: n, Tabla: n, Columna: n, Predeterminado: "0"},
		{Tipo: CrearIndice, Esquema: n, Tabla: n, Nombre: n, Columnas: []string{n}, Unico: true},
		{Tipo: BorrarIndice, Esquema: n, Tabla: n, Nombre: n},
		{Tipo: CrearUnica, Esquema: n, Tabla: n, Nombre: n, Columnas: []string{n}},
		{Tipo: BorrarUnica, Esquema: n, Tabla: n, Nombre: n},
		{Tipo: CrearClavePrim, Esquema: n, Tabla: n, Columnas: []string{n}},
		{Tipo: BorrarClavePrim, Esquema: n, Tabla: n, Nombre: n},
		{Tipo: CrearForanea, Esquema: n, Tabla: n, Nombre: n, Columnas: []string{n}, RefEsquema: n, RefTabla: n, RefColumnas: []string{n}, AlBorrar: "cascade"},
		{Tipo: BorrarForanea, Esquema: n, Tabla: n, Nombre: n},
	}
}

func TestIdentificadoresHostilesNoInyectan(t *testing.T) {
	for _, d := range sql.Dialectos {
		for _, h := range hostiles {
			for _, o := range opsCompletas(h) {
				r, err := Sentencias(d, o)
				if err != nil {
					continue // rechazar es válido
				}
				for _, s := range r.Sentencias {
					n, resto := analizar(t, d, s)
					if n != 1 {
						t.Fatalf("%s %s %q: %d sentencias en %q", d, o.Tipo, h, n, s)
					}
					if strings.Contains(resto, "victima") || strings.ContainsAny(resto, "\r\u2028") {
						t.Fatalf("%s %s %q: texto sin citar %q en %q", d, o.Tipo, h, resto, s)
					}
				}
			}
		}
	}
}

func TestIdentificadoresInvalidosSeRechazan(t *testing.T) {
	for _, d := range sql.Dialectos {
		for _, n := range []string{"", "a\x00b", strings.Repeat("x", 2000), "a\xff", "a\nb", "a\u2028b", "a\tb"} {
			for _, o := range opsCompletas(n) {
				if _, err := Sentencias(d, o); !errors.Is(err, ErrOperacionNoValida) {
					t.Fatalf("%s %s %q: debe rechazarse, err = %v", d, o.Tipo, n, err)
				}
			}
		}
	}
}

func TestTiposYExpresionesHostilesSeRechazan(t *testing.T) {
	malos := []Op{
		{Tipo: AnadirColumna, Tabla: "t", Columna: "c", TipoDespues: "int); DROP TABLE victima;--"},
		{Tipo: AnadirColumna, Tabla: "t", Columna: "c", TipoDespues: "int", Predeterminado: "0); DROP TABLE victima; --"},
		{Tipo: AnadirColumna, Tabla: "t", Columna: "c", TipoDespues: "int", Predeterminado: "'sin cerrar"},
		{Tipo: CambiarTipo, Tabla: "t", Columna: "c", TipoDespues: "int'; DROP"},
		{Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"b"}, AlBorrar: "CASCADE; DROP TABLE victima"},
		{Tipo: "inventada", Tabla: "t"},
	}
	for _, d := range sql.Dialectos {
		for _, o := range malos {
			if _, err := Sentencias(d, o); !errors.Is(err, ErrOperacionNoValida) {
				t.Errorf("%s %s: debe rechazarse, err = %v", d, o.Tipo, err)
			}
		}
	}
	if _, err := Sentencias("oracle", Op{Tipo: BorrarTabla, Tabla: "t"}); !errors.Is(err, ErrOperacionNoValida) {
		t.Fatal("un dialecto desconocido debe rechazarse")
	}
}

func TestSentenciasPorDialecto(t *testing.T) {
	casos := []struct {
		d    sql.Dialecto
		o    Op
		want string
	}{
		{sql.PostgreSQL, Op{Tipo: AnadirColumna, Esquema: "public", Tabla: "t", Columna: "c", TipoDespues: "text", Nula: true}, `ALTER TABLE "public"."t" ADD COLUMN "c" text;`},
		{sql.SQLServer, Op{Tipo: AnadirColumna, Esquema: "dbo", Tabla: "t", Columna: "c", TipoDespues: "int"}, `ALTER TABLE [dbo].[t] ADD [c] int NOT NULL;`},
		{sql.MySQL, Op{Tipo: BorrarIndice, Tabla: "t", Nombre: "ix"}, "DROP INDEX `ix` ON `t`;"},
		{sql.PostgreSQL, Op{Tipo: BorrarIndice, Esquema: "s", Tabla: "t", Nombre: "ix"}, `DROP INDEX "s"."ix";`},
		{sql.SQLServer, Op{Tipo: RenombrarColumna, Esquema: "dbo", Tabla: "t", Columna: "a", Nuevo: "b"}, `EXEC sp_rename N'[dbo].[t].[a]', N'b', N'COLUMN';`},
		{sql.MariaDB, Op{Tipo: RenombrarTabla, Tabla: "t", Nuevo: "u"}, "RENAME TABLE `t` TO `u`;"},
		{sql.SQLite, Op{Tipo: RenombrarTabla, Tabla: "t", Nuevo: "u"}, `ALTER TABLE "t" RENAME TO "u";`},
		{sql.MySQL, Op{Tipo: CambiarTipo, Tabla: "t", Columna: "c", TipoDespues: "bigint", Nula: true}, "ALTER TABLE `t` MODIFY COLUMN `c` bigint NULL;"},
		{sql.PostgreSQL, Op{Tipo: CambiarTipo, Tabla: "t", Columna: "c", TipoDespues: "bigint"}, `ALTER TABLE "t" ALTER COLUMN "c" TYPE bigint;`},
		{sql.MySQL, Op{Tipo: BorrarForanea, Tabla: "t", Nombre: "fk"}, "ALTER TABLE `t` DROP FOREIGN KEY `fk`;"},
		{sql.PostgreSQL, Op{Tipo: CrearForanea, Tabla: "p", Nombre: "fk", Columnas: []string{"c"}, RefTabla: "r", RefColumnas: []string{"id"}, AlBorrar: "set  null"}, `ALTER TABLE "p" ADD CONSTRAINT "fk" FOREIGN KEY ("c") REFERENCES "r" ("id") ON DELETE SET NULL;`},
	}
	for _, c := range casos {
		r, err := Sentencias(c.d, c.o)
		if err != nil || len(r.Sentencias) != 1 || r.Sentencias[0] != c.want {
			t.Errorf("%s %s = %v, %v; se esperaba %q", c.d, c.o.Tipo, r, err, c.want)
		}
	}
}

func TestSinEquivalenteVaARevisionManual(t *testing.T) {
	for _, o := range []Op{{Tipo: CambiarTipo, Tabla: "t", Columna: "c", TipoDespues: "int"}, {Tipo: CrearForanea, Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"b"}}} {
		r, err := Sentencias(sql.SQLite, o)
		if err != nil || r.Manual == "" || len(r.Sentencias) != 0 {
			t.Fatalf("SQLite %s debe ser manual: %+v, %v", o.Tipo, r, err)
		}
	}
}

func TestEnvoltorios(t *testing.T) {
	cuerpo := []string{"X;"}
	casos := map[sql.Dialecto][]string{
		sql.PostgreSQL: {"BEGIN;", "X;", "COMMIT;"},
		sql.SQLite:     {"BEGIN;", "X;", "COMMIT;"},
		sql.MySQL:      {"START TRANSACTION;", "X;", "COMMIT;"},
		sql.MariaDB:    {"START TRANSACTION;", "X;", "COMMIT;"},
		sql.SQLServer:  {"SET XACT_ABORT ON;", "BEGIN TRANSACTION;", "X;", "COMMIT TRANSACTION;"},
	}
	for d, want := range casos {
		if got := Envolver(d, cuerpo); strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s = %v", d, got)
		}
	}
	if len(cuerpo) != 1 {
		t.Fatal("no debe modificar la entrada")
	}
}

func TestCabeceraSaneaYUsaUTC(t *testing.T) {
	zona := time.FixedZone("x", 2*3600)
	c := Cabecera{Tipo: "principal", Dialecto: sql.PostgreSQL, Version: "16", Documento: "a\nDROP TABLE victima; /* x */\u2028y",
		Instantanea: time.Date(2026, 12, 21, 12, 0, 0, 0, zona), GeneradoEn: time.Date(2026, 12, 21, 13, 0, 0, 0, zona)}
	s := c.Texto()
	for l := range strings.SplitSeq(strings.TrimSuffix(s, "\n"), "\n") {
		if !strings.HasPrefix(l, "-- ") {
			t.Fatalf("línea sin comentario: %q", l)
		}
	}
	if strings.Contains(s, "/*") || strings.Contains(s, "*/") || strings.Contains(s, "\u2028") {
		t.Fatalf("cabecera sin sanear: %q", s)
	}
	if !strings.Contains(s, "2026-12-21T10:00:00Z") || !strings.Contains(s, "2026-12-21T11:00:00Z") {
		t.Fatalf("las fechas deben ir en UTC RFC 3339: %q", s)
	}
	if got := Comentario("a\nDROP TABLE x\r\nb"); got != "-- a\n-- DROP TABLE x\n-- b\n" {
		t.Fatalf("Comentario = %q", got)
	}
}

func TestInversa(t *testing.T) {
	i, ok := Inversa(Op{Tipo: RenombrarColumna, Columna: "a", Nuevo: "b"})
	if !ok || i.Columna != "b" || i.Nuevo != "a" {
		t.Fatalf("inversa = %+v", i)
	}
	if i, ok = Inversa(Op{Tipo: AnadirColumna}); !ok || i.Tipo != BorrarColumna {
		t.Fatalf("inversa = %+v", i)
	}
	for _, tp := range []string{BorrarTabla, BorrarColumna, "inventada"} {
		if _, ok := Inversa(Op{Tipo: tp}); ok {
			t.Errorf("%s no tiene inversa sin copia", tp)
		}
	}
	if _, ok := Inversa(Op{Tipo: CambiarTipo, TipoDespues: "bigint"}); ok {
		t.Fatal("sin el tipo anterior no hay inversa")
	}
}

// SQL Server no tiene los literales true y false que escribe un DBML.
func TestBooleanoPredeterminadoEnSQLServer(t *testing.T) {
	for d, quiere := range map[sql.Dialecto]string{sql.SQLServer: "DEFAULT 1", sql.PostgreSQL: "DEFAULT true"} {
		r, err := Sentencias(d, Op{Tipo: AnadirColumna, Tabla: "t", Columna: "c", TipoDespues: "int", Nula: true, Predeterminado: "true"})
		if err != nil || !strings.Contains(strings.Join(r.Sentencias, " "), quiere) {
			t.Errorf("%s: %v %v", d, r.Sentencias, err)
		}
	}
}
