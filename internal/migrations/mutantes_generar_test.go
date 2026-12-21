package migrations

// 015 T017 · Pruebas añadidas tras clasificar los mutantes vivos de Gremlins
// en generar.go (TST-003).

import (
	"strings"
	"testing"

	"diagramas/internal/interchange/sql"
)

func indice(id, nombre string) Operacion {
	return opd(id, OpCrearIndice, Detalle{Esquema: "s", Tabla: "t", Nombre: nombre, Columnas: []string{"a"}})
}

func tabla(id, nombre string) Operacion {
	return opd(id, OpCrearTabla, Detalle{Esquema: "s", Tabla: nombre, Definiciones: []ColumnaDef{{Nombre: "id", Tipo: "integer"}}})
}

func transacciones(c Conjunto) map[string]string {
	r := map[string]string{}
	for _, o := range c.Informe.Operaciones {
		r[o.ID] = o.Transaccion
	}
	return r
}

func TestInformeIndicaLaCoberturaTransaccionalDeCadaOperacion(t *testing.T) {
	// PostgreSQL 16: el índice está verificado como transaccional y la tabla no.
	casos := []struct {
		nombre string
		motor  Motor
		ver    string
		est    Estrategia
		ops    []Operacion
		esp    map[string]string
	}{
		{"ninguna", sql.PostgreSQL, "16", EstrategiaNinguna, []Operacion{indice("i", "ix"), tabla("t", "n")}, map[string]string{"i": "sin-transaccion", "t": "sin-transaccion"}},
		{"bloques pg", sql.PostgreSQL, "16", EstrategiaBloques, []Operacion{indice("i", "ix"), tabla("t", "n")}, map[string]string{"i": "cubierta", "t": "incierta"}},
		{"bloques mysql", sql.MySQL, "8.4", EstrategiaBloques, []Operacion{tabla("t", "n")}, map[string]string{"t": "fuera-de-bloque"}},
		{"global pg", sql.PostgreSQL, "16", EstrategiaGlobal, []Operacion{indice("i", "ix"), tabla("t", "n")}, map[string]string{"i": "cubierta", "t": "incierta"}},
		{"global mysql", sql.MySQL, "8.4", EstrategiaGlobal, []Operacion{tabla("t", "n")}, map[string]string{"t": "incierta"}},
	}
	for _, c := range casos {
		e := entrada(t, c.motor, c.ops...)
		e.Version, e.Estrategia = c.ver, c.est
		g, err := Generar(e)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		got := transacciones(g)
		for id, w := range c.esp {
			if got[id] != w {
				t.Errorf("%s: %s = %q, se esperaba %q", c.nombre, id, got[id], w)
			}
		}
		for _, o := range g.Informe.Operaciones {
			if o.Estado != string(EstadoIncluida) {
				t.Errorf("%s: %s debería ir incluida: %q", c.nombre, o.ID, o.Estado)
			}
		}
	}
}

func TestCuerpoConBloquesSoloEnvuelveLoCompatibleYSeparaPorClase(t *testing.T) {
	e := entrada(t, sql.PostgreSQL, indice("i1", "ix1"), indice("i2", "ix2"), tabla("t", "n"), indice("i3", "ix3"))
	e.Estrategia = EstrategiaBloques
	g, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	s := archivo(g, ArchivoPrincipal)[0].Contenido
	// Dos bloques compatibles separados por la tabla (incierta).
	if strings.Count(s, "BEGIN;") != 2 || strings.Count(s, "COMMIT;") != 2 {
		t.Fatalf("dos transacciones:\n%s", s)
	}
	pt := strings.Index(s, "CREATE TABLE")
	b1, b2 := strings.Index(s, "BEGIN;"), strings.LastIndex(s, "BEGIN;")
	if !(b1 < pt && pt < b2) {
		t.Fatalf("la tabla queda entre los dos bloques:\n%s", s)
	}
	if strings.Count(s[:pt], "CREATE INDEX") != 2 || strings.Count(s[pt:], "CREATE INDEX") != 1 {
		t.Fatalf("dos índices antes de la tabla y uno después:\n%s", s)
	}
}

func TestCuerpoIdentificaElBloqueDestructivoYNoMezclaDestructivasConLasDemas(t *testing.T) {
	borrar := opd("b", OpBorrarTabla, Detalle{Esquema: "s", Tabla: "vieja"})
	e := entrada(t, sql.PostgreSQL, indice("i1", "ix1"), borrar, indice("i2", "ix2"))
	e.Autorizacion = Autorizacion{Destructivas: []string{"b"}}
	for _, est := range []Estrategia{EstrategiaNinguna, EstrategiaBloques, EstrategiaGlobal} {
		e.Estrategia = est
		g, err := Generar(e)
		if err != nil {
			t.Fatal(err)
		}
		s := archivo(g, ArchivoPrincipal)[0].Contenido
		i, f := strings.Index(s, ">>> BLOQUE DESTRUCTIVO"), strings.Index(s, "<<< FIN DEL BLOQUE DESTRUCTIVO")
		d := strings.Index(s, "DROP TABLE")
		if i < 0 || f < 0 || !(i < d && d < f) || !strings.Contains(s[i:f], "b") {
			t.Fatalf("%s: el borrado va dentro del bloque destructivo:\n%s", est, s)
		}
		if a, b := strings.Index(s, "ix1"), strings.Index(s, "ix2"); !(a < i && f < b) {
			t.Fatalf("%s: los índices quedan fuera del bloque:\n%s", est, s)
		}
		if est == EstrategiaNinguna && strings.Contains(s, "BEGIN") {
			t.Fatalf("sin transacción:\n%s", s)
		}
		if est == EstrategiaGlobal && strings.Count(s, "BEGIN;") != 1 {
			t.Fatalf("global = una transacción:\n%s", s)
		}
	}
}

func TestReversionSoloIncluyeLoEstructuralOCondicionadoYEnOrdenInverso(t *testing.T) {
	cambiar := opd("ct", OpCambiarTipo, Detalle{Esquema: "s", Tabla: "t", Columna: "c", TipoAntes: "integer", TipoDespues: "bigint", Cambio: CambioAmplia})
	e := entrada(t, sql.PostgreSQL, indice("i1", "ix1"), indice("i2", "ix2"), cambiar)
	e.Estrategia = EstrategiaBloques
	g, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	rev := archivo(g, ArchivoReversion)
	if len(rev) != 1 {
		t.Fatalf("reversión: %d", len(rev))
	}
	r := rev[0]
	p := archivo(g, ArchivoPrincipal)
	if r.Orden != len(p)+1 || r.Orden != 2 {
		t.Fatalf("la reversión va después de los principales: %d", r.Orden)
	}
	if !strings.Contains(r.Contenido, "DROP INDEX") || strings.Index(r.Contenido, "ix2") > strings.Index(r.Contenido, "ix1") {
		t.Fatalf("orden inverso:\n%s", r.Contenido)
	}
	if strings.Contains(r.Contenido, "Revierte ct") && !strings.Contains(r.Contenido, "TYPE integer") {
		t.Fatalf("revertir el tipo vuelve al anterior:\n%s", r.Contenido)
	}
	// Con varios archivos la reversión va después del último.
	e.Modalidad = ModalidadVarios
	g, _ = Generar(e)
	p, rev = archivo(g, ArchivoPrincipal), archivo(g, ArchivoReversion)
	if len(p) < 2 || rev[0].Orden != len(p)+1 {
		t.Fatalf("orden de reversión %d con %d principales", rev[0].Orden, len(p))
	}
	// Una operación de riesgo crítico (dependiente de copia) no se revierte con SQL.
	d := opd("b", OpBorrarTabla, Detalle{Esquema: "s", Tabla: "vieja"})
	e2 := entrada(t, sql.PostgreSQL, d)
	e2.Autorizacion = Autorizacion{Destructivas: []string{"b"}}
	g, _ = Generar(e2)
	if len(archivo(g, ArchivoReversion)) != 0 {
		t.Fatal("un borrado no genera reversión")
	}
}

func TestRevisionManualExplicaMotivoDecisionDefinicionYPropuesta(t *testing.T) {
	ok := indice("ok", "ix")
	dec := opd("dec", OpCrearIndice, Detalle{Esquema: "s", Tabla: "t", Nombre: "iz", Columnas: []string{"a"}})
	dec.Decision = "con-perdida:json"
	vista := opd("v", OpCrearVista, Detalle{Esquema: "s", Nombre: "vv", Definicion: "select 1 from original"})
	vista.DependenciasDesconocidas = true
	sinPropuesta := opd("x", OpCrearRutina, Detalle{Esquema: "s", Nombre: "rr"})
	e := entrada(t, sql.PostgreSQL, ok, dec, vista, sinPropuesta)
	g, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	rm := archivo(g, ArchivoRevisionManual)
	if len(rm) != 1 {
		t.Fatalf("archivos de revisión: %d", len(rm))
	}
	s := rm[0].Contenido
	for _, w := range []string{"Operación dec", "Exige una decisión explícita: con-perdida:json", "Operación v (crear-vista)", "Definición original:", "select 1 from original", "Operación x"} {
		if !strings.Contains(s, w) {
			t.Errorf("falta %q:\n%s", w, s)
		}
	}
	if strings.Contains(s, "Operación ok") {
		t.Errorf("lo incluido no va a revisión:\n%s", s)
	}
	// Una decisión pendiente con propuesta: se propone en comentario y no se aplica.
	if !strings.Contains(s, "Propuesta (no se aplica sola):") || !strings.Contains(s, "-- CREATE INDEX") {
		t.Errorf("la propuesta va comentada:\n%s", s)
	}
	if strings.Contains(s[strings.Index(s, "Operación x"):], "Definición original") || strings.Contains(s[strings.Index(s, "Operación x"):], "Exige") {
		t.Errorf("x no tiene decisión ni definición:\n%s", s)
	}
	if rm[0].Orden != 0 {
		t.Errorf("la revisión manual no tiene orden de aplicación: %d", rm[0].Orden)
	}
}

func TestGenerarSolicitudSinTablasNoFallaYRevisaLoNoEmitible(t *testing.T) {
	e := entrada(t, sql.PostgreSQL, tabla("t", "n"))
	e.Tablas = nil
	if _, err := Generar(e); err != nil {
		t.Fatal(err)
	}
	// Una operación no emitible y su dependiente van a revisión con su motivo.
	malo := opd("m", OpCrearIndice, Detalle{Esquema: "s", Tabla: "t", Nombre: "x"}) // sin columnas
	hijo := opd("h", OpCrearTabla, Detalle{Esquema: "s", Tabla: "h", Definiciones: []ColumnaDef{{Nombre: "id", Tipo: "integer"}}}, "m")
	e = entrada(t, sql.PostgreSQL, malo, hijo, tabla("t2", "libre"))
	g, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	est := map[string]InformeOp{}
	for _, o := range g.Informe.Operaciones {
		est[o.ID] = o
	}
	if est["m"].Estado != string(EstadoRevision) || est["m"].Motivo != "no-emitible" || est["h"].Estado != string(EstadoRevision) || est["h"].Motivo != "depende-de:m" || est["t2"].Estado != string(EstadoIncluida) {
		t.Fatalf("%+v", est)
	}
	if est["m"].NecesitaCopia || est["t2"].NecesitaCopia {
		t.Fatal("solo lo destructivo o dependiente de copia necesita copia")
	}
}

func TestInformeMarcaNecesitaCopiaYDescarteDeSimulacion(t *testing.T) {
	borrar := opd("b", OpBorrarTabla, Detalle{Esquema: "s", Tabla: "vieja"})
	reduce := opd("r", OpCambiarTipo, Detalle{Esquema: "s", Tabla: "t", Columna: "c", TipoAntes: "bigint", TipoDespues: "integer", Cambio: CambioReduce})
	e := entrada(t, sql.PostgreSQL, borrar, reduce, indice("i", "ix"))
	e.Autorizacion = Autorizacion{Destructivas: []string{"b"}}
	e.SimulacionDescartada = true
	g, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]InformeOp{}
	for _, o := range g.Informe.Operaciones {
		m[o.ID] = o
	}
	if !m["b"].NecesitaCopia || !m["r"].NecesitaCopia || m["i"].NecesitaCopia || !g.Informe.Descartada {
		t.Fatalf("%+v", g.Informe)
	}
	txt := archivo(g, ArchivoInforme)[0].Contenido
	if !strings.Contains(txt, "(necesita copia)") || !strings.Contains(txt, "Simulación descartada") {
		t.Fatalf("informe:\n%s", txt)
	}
}
