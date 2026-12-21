package migrations

import (
	"strings"
	"testing"
	"time"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

var (
	instante = time.Date(2026, 12, 20, 9, 30, 0, 0, time.FixedZone("x", 3600))
	ahora    = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
)

func entrada(t *testing.T, motor Motor, ops ...Operacion) Solicitud {
	t.Helper()
	return Solicitud{Documento: "Ventas", Motor: motor, Version: "16", Estrategia: EstrategiaNinguna, Modalidad: ModalidadUnico,
		Operaciones: ops, Tablas: tablasReales(t), Instantanea: instante, Ahora: ahora, ConjuntoID: "c1"}
}

func archivo(c Conjunto, tipo TipoArchivo) []Archivo {
	var r []Archivo
	for _, a := range c.Archivos {
		if a.Tipo == tipo {
			r = append(r, a)
		}
	}
	return r
}

func opsBase() []Operacion {
	return []Operacion{
		opd("fk", OpCrearForanea, Detalle{Esquema: "public", Tabla: "pedidos", Nombre: "fk", Columnas: []string{"cliente"}, RefEsquema: "public", RefTabla: "clientes", RefColumnas: []string{"id"}}, "t"),
		opd("t", OpCrearTabla, Detalle{Esquema: "public", Tabla: "clientes", Definiciones: []ColumnaDef{{Nombre: "id", Tipo: "integer"}}, Clave: []string{"id"}}),
		opd("c", OpAnadirColumna, Detalle{Esquema: "public", Tabla: "clientes", Columna: "email", TipoDespues: "text", Nula: true}, "t"),
	}
}

func TestGenerarUnArchivoEnOrdenConCabecera(t *testing.T) {
	c, err := Generar(entrada(t, sql.PostgreSQL, opsBase()...))
	if err != nil {
		t.Fatal(err)
	}
	p := archivo(c, ArchivoPrincipal)
	if len(p) != 1 {
		t.Fatalf("archivos principales = %d", len(p))
	}
	s := p[0].Contenido
	i, j := strings.Index(s, "CREATE TABLE"), strings.Index(s, "FOREIGN KEY")
	if i < 0 || j < 0 || i > j {
		t.Fatalf("la tabla debe preceder a la clave foránea:\n%s", s)
	}
	for _, w := range []string{"2026-12-20T08:30:00Z", "2026-12-21T12:00:00Z", "No se ha ejecutado"} {
		if !strings.Contains(s, w) {
			t.Errorf("la cabecera debe contener %q", w)
		}
	}
	if len(archivo(c, ArchivoReversion)) != 1 || len(archivo(c, ArchivoInforme)) != 1 {
		t.Fatalf("faltan reversión o informe: %+v", c.Archivos)
	}
}

func TestGenerarReversionSoloDeCompatiblesEnOrdenInverso(t *testing.T) {
	ops := append(opsBase(), opd("b", OpBorrarColumna, Detalle{Esquema: "public", Tabla: "x", Columna: "viejo"}))
	e := entrada(t, sql.PostgreSQL, ops...)
	e.Autorizacion = Autorizacion{Destructivas: []string{"b"}}
	c, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	rev := archivo(c, ArchivoReversion)[0].Contenido
	if strings.Contains(rev, `"viejo"`) {
		t.Fatalf("una baja de columna no se revierte sin copia:\n%s", rev)
	}
	a, b := strings.Index(rev, "DROP CONSTRAINT"), strings.Index(rev, "DROP TABLE")
	if a < 0 || b < 0 || a > b {
		t.Fatalf("la reversión respeta las dependencias a la inversa:\n%s", rev)
	}
	inf := archivo(c, ArchivoInforme)[0].Contenido
	if !strings.Contains(inf, "dependiente-de-copia") {
		t.Fatalf("el informe debe distinguir la necesidad de copia:\n%s", inf)
	}
}

func TestGenerarDestructivasExcluidasYRegistradas(t *testing.T) {
	ops := append(opsBase(), opd("b", OpBorrarTabla, Detalle{Esquema: "public", Tabla: "viejo"}))
	c, err := Generar(entrada(t, sql.PostgreSQL, ops...))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(archivo(c, ArchivoPrincipal)[0].Contenido, `"viejo"`) {
		t.Fatal("la destructiva no autorizada no debe emitirse")
	}
	if !strings.Contains(archivo(c, ArchivoInforme)[0].Contenido, "excluida") {
		t.Fatal("el informe registra las excluidas")
	}
	e := entrada(t, sql.PostgreSQL, ops...)
	e.Autorizacion = Autorizacion{Destructivas: []string{"b"}}
	c, _ = Generar(e)
	s := archivo(c, ArchivoPrincipal)[0].Contenido
	if !strings.Contains(s, "BLOQUE DESTRUCTIVO") || !strings.Contains(s, `DROP TABLE "public"."viejo"`) {
		t.Fatalf("la autorizada va en un bloque identificado:\n%s", s)
	}
	if !strings.Contains(archivo(c, ArchivoInforme)[0].Contenido, "autorizada") {
		t.Fatal("la autorización consta en el informe")
	}
}

func TestGenerarNadaGenerableConservaYExplica(t *testing.T) {
	e := entrada(t, sql.PostgreSQL, opd("b", OpBorrarTabla, Detalle{Tabla: "viejo"}))
	c, err := Generar(e)
	if !validation.Es(err, CodigoNadaGenerable) {
		t.Fatalf("err = %v", err)
	}
	if len(archivo(c, ArchivoPrincipal)) != 0 || len(archivo(c, ArchivoInforme)) != 1 {
		t.Fatalf("sin principal pero con informe: %+v", c.Archivos)
	}
	if _, err = Generar(entrada(t, sql.PostgreSQL)); !validation.Es(err, CodigoNadaGenerable) {
		t.Fatalf("sin diferencias también es nada generable: %v", err)
	}
}

func TestGenerarRevisionManualEsSoloComentarios(t *testing.T) {
	ops := append(opsBase(), opd("r", OpCrearRutina, Detalle{Nombre: "f", Definicion: "CREATE FUNCTION f() ...;\nDROP TABLE victima;"}))
	c, err := Generar(entrada(t, sql.PostgreSQL, ops...))
	if err != nil {
		t.Fatal(err)
	}
	rev := archivo(c, ArchivoRevisionManual)
	if len(rev) != 1 {
		t.Fatal("la rutina va al archivo de revisión manual aunque se pida uno solo")
	}
	for l := range strings.SplitSeq(strings.TrimSpace(rev[0].Contenido), "\n") {
		if l != "" && !strings.HasPrefix(l, "--") {
			t.Fatalf("la revisión manual no debe contener SQL ejecutable: %q", l)
		}
	}
	if strings.Contains(archivo(c, ArchivoPrincipal)[0].Contenido, "FUNCTION") {
		t.Fatal("la rutina no entra en el principal sin confirmación")
	}
	e := entrada(t, sql.PostgreSQL, ops...)
	e.Autorizacion = Autorizacion{Revision: []string{"r"}}
	c, _ = Generar(e)
	// Las definiciones de vistas, rutinas y triggers vienen de la persona y no se
	// emiten: aun confirmadas siguen en revisión manual (D-EJ-06).
	if r := archivo(c, ArchivoRevisionManual); len(r) != 1 || !strings.Contains(r[0].Contenido, "no-emitible") {
		t.Fatal("una rutina confirmada sigue en revisión manual porque no se emite")
	}
}

func TestGenerarBloqueadaPorTipoSinVerificarVaARevisionConMotivo(t *testing.T) {
	o := opd("x", OpAnadirColumna, Detalle{Esquema: "public", Tabla: "t", Columna: "c", TipoDespues: "tinyint", Nula: true})
	o.Bloqueo = "sin-verificar"
	c, err := Generar(entrada(t, sql.PostgreSQL, append(opsBase(), o)...))
	if err != nil {
		t.Fatal(err)
	}
	rev := archivo(c, ArchivoRevisionManual)[0].Contenido
	if !strings.Contains(rev, "sin-verificar") {
		t.Fatalf("el motivo debe ser visible:\n%s", rev)
	}
	if strings.Contains(archivo(c, ArchivoPrincipal)[0].Contenido, "tinyint") {
		t.Fatal("una fila sin verificar nunca se aplica sola")
	}
}

func TestGenerarEstrategias(t *testing.T) {
	ops := []Operacion{
		opd("i", OpCrearIndice, Detalle{Esquema: "s", Tabla: "t", Nombre: "ix", Columnas: []string{"a"}}),
		opd("j", OpCrearIndice, Detalle{Esquema: "s", Tabla: "t", Nombre: "iy", Columnas: []string{"b"}}),
	}
	e := entrada(t, sql.PostgreSQL, ops...)
	e.Estrategia = EstrategiaGlobal
	c, _ := Generar(e)
	s := archivo(c, ArchivoPrincipal)[0].Contenido
	if strings.Count(s, "BEGIN;") != 1 || strings.Count(s, "COMMIT;") != 1 {
		t.Fatalf("global = una transacción:\n%s", s)
	}
	e.Estrategia = EstrategiaNinguna
	c, _ = Generar(e)
	if s = archivo(c, ArchivoPrincipal)[0].Contenido; strings.Contains(s, "BEGIN") {
		t.Fatalf("sin transacción:\n%s", s)
	}
	// MySQL: DDL sin transacción; con bloques no se envuelve lo incompatible.
	e = entrada(t, sql.MySQL, ops...)
	e.Estrategia = EstrategiaBloques
	c, _ = Generar(e)
	if s = archivo(c, ArchivoPrincipal)[0].Contenido; strings.Contains(s, "START TRANSACTION") {
		t.Fatalf("lo incompatible queda fuera de los bloques:\n%s", s)
	}
}

func TestGenerarVariosArchivosConOrden(t *testing.T) {
	e := entrada(t, sql.PostgreSQL, opsBase()...)
	e.Modalidad = ModalidadVarios
	e.Estrategia = EstrategiaGlobal
	c, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	p := archivo(c, ArchivoPrincipal)
	if len(p) < 2 {
		t.Fatalf("varios archivos agrupados por tipo: %d", len(p))
	}
	for i, a := range p {
		if a.Orden != i+1 || !strings.Contains(a.Contenido, "Orden de aplicación") {
			t.Fatalf("el orden entre archivos debe constar: %+v", a)
		}
		if strings.Count(a.Contenido, "BEGIN;") > 1 {
			t.Fatal("cada archivo define sus propios bloques")
		}
	}
}

func TestGenerarCicloSeResuelveConClavesDiferidas(t *testing.T) {
	ops := []Operacion{
		opd("ta", OpCrearTabla, Detalle{Tabla: "a", Definiciones: []ColumnaDef{{Nombre: "id", Tipo: "int"}, {Nombre: "b", Tipo: "int", Nula: true}}}),
		opd("tb", OpCrearTabla, Detalle{Tabla: "b", Definiciones: []ColumnaDef{{Nombre: "id", Tipo: "int"}, {Nombre: "a", Tipo: "int", Nula: true}}}),
	}
	fa := opd("fa", OpCrearForanea, Detalle{Tabla: "a", Nombre: "fa", Columnas: []string{"b"}, RefTabla: "b", RefColumnas: []string{"id"}})
	fa.Dependencias = []Dependencia{{"ta", false}, {"tb", true}}
	fb := opd("fb", OpCrearForanea, Detalle{Tabla: "b", Nombre: "fb", Columnas: []string{"a"}, RefTabla: "a", RefColumnas: []string{"id"}})
	fb.Dependencias = []Dependencia{{"tb", false}, {"ta", true}}
	c, err := Generar(entrada(t, sql.PostgreSQL, append(ops, fa, fb)...))
	if err != nil {
		t.Fatal(err)
	}
	s := archivo(c, ArchivoPrincipal)[0].Contenido
	if strings.LastIndex(s, "CREATE TABLE") > strings.Index(s, "FOREIGN KEY") {
		t.Fatalf("las claves del ciclo van después de las tablas:\n%s", s)
	}
}

func TestGenerarIdentificadoresHostilesEnCabeceraYComentarios(t *testing.T) {
	h := `a"]; DROP TABLE victima; --`
	doc := h + "\n" + `]; DROP TABLE victima; --`
	e := entrada(t, sql.SQLServer,
		opd("t", OpCrearTabla, Detalle{Esquema: h, Tabla: h, Definiciones: []ColumnaDef{{Nombre: h, Tipo: "int"}}}),
		opd("r", OpCrearRutina, Detalle{Nombre: h, Definicion: doc}))
	e.Documento = doc
	c, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range c.Archivos {
		if a.Tipo == ArchivoInforme {
			continue
		}
		for l := range strings.SplitSeq(a.Contenido, "\n") {
			if strings.Contains(l, "victima") && !strings.HasPrefix(l, "--") && !strings.Contains(l, "[a\"]]") {
				t.Fatalf("%s: texto sin citar ni comentar: %q", a.Nombre, l)
			}
		}
	}
}

func TestGenerarSoloCitaIdentificadoresRechazaInvalidos(t *testing.T) {
	c, err := Generar(entrada(t, sql.PostgreSQL, append(opsBase(), opd("x", OpCrearTabla, Detalle{Tabla: "a\x00b", Definiciones: []ColumnaDef{{Nombre: "c", Tipo: "int"}}}))...))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(archivo(c, ArchivoRevisionManual)[0].Contenido, "no-emitible") {
		t.Fatal("lo que no se puede emitir con seguridad va a revisión manual con su motivo")
	}
}

func TestInformeIncluyeDescarteDeSimulacion(t *testing.T) {
	e := entrada(t, sql.PostgreSQL, opsBase()...)
	e.SimulacionDescartada = true
	c, _ := Generar(e)
	if !strings.Contains(archivo(c, ArchivoInforme)[0].Contenido, "Simulación descartada") {
		t.Fatal("el descarte consta en el informe (RF-127a)")
	}
}
