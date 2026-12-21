package migrations

import (
	"slices"
	"testing"
	"testing/fstest"

	"diagramas/internal/interchange/sql"
)

func tablasReales(t *testing.T) *Tablas {
	t.Helper()
	tb, err := CargarTablas()
	if err != nil {
		t.Fatal(err)
	}
	return tb
}

func TestCargarTablasIncrustadas(t *testing.T) {
	tb := tablasReales(t)
	if len(tb.Tipos) < 400 || len(tb.Transaccional) < 20 {
		t.Fatalf("tablas incompletas: %d tipos, %d transaccional", len(tb.Tipos), len(tb.Transaccional))
	}
}

func TestCargarTablasRechazaFilasNoValidas(t *testing.T) {
	malo := fstest.MapFS{
		"pares.csv":         {Data: []byte("origen,destino,tipo_origen,tipo_destino,condicion,clase,ambigua,motivo,estado,fuentes\nX,PostgreSQL,a,b,,equivalente,no,m,verificado,F\n")},
		"transaccional.csv": {Data: []byte("motor,versiones,operacion,transaccional,nota,fuentes,estado\n")},
	}
	if _, err := CargarTablasDe(malo); err == nil {
		t.Fatal("un motor desconocido debe rechazarse")
	}
}

func TestCapacidadPorMotor(t *testing.T) {
	tb := tablasReales(t)
	casos := []struct {
		motor   Motor
		version string
		tipo    string
		cap     Capacidad
		verif   bool
	}{
		{sql.PostgreSQL, "16", OpCrearIndice, CapSi, true},
		{sql.PostgreSQL, "16", OpCrearTabla, CapSi, false},
		{sql.PostgreSQL, "14", OpCrearIndice, "", false}, // fuera de las versiones de la tabla
		{sql.MySQL, "8.4", OpCrearTabla, CapNo, true},
		{sql.MariaDB, "11.4", OpAnadirColumna, CapNo, true},
		{sql.SQLServer, "2022", OpAnadirColumna, CapSi, true},
		{sql.SQLServer, "2019", OpAnadirColumna, CapSi, false},
		{sql.SQLServer, "2022", OpCrearVista, CapParcial, false},
		{sql.SQLite, "3.54.1", OpCrearTabla, CapSi, false},
	}
	for _, c := range casos {
		got := tb.CapacidadOperacion(c.motor, c.version, c.tipo)
		if got.Capacidad != c.cap || got.Verificada != c.verif {
			t.Errorf("%s %s %s = %+v, se esperaba %s verificada=%v", c.motor, c.version, c.tipo, got, c.cap, c.verif)
		}
	}
}

func opsTipos(tipos ...string) []Operacion {
	var r []Operacion
	for i, t := range tipos {
		r = append(r, Evaluar(Operacion{ID: string(rune('a' + i)), Tipo: t, Detalle: Detalle{Nula: true}}))
	}
	return r
}

func TestRecomendarSinVerificarNoAsumeTransaccion(t *testing.T) {
	tb := tablasReales(t)
	// PostgreSQL: CREATE TABLE es «si» pero sin verificar: no se asume.
	r := tb.Recomendar(sql.PostgreSQL, "16", opsTipos(OpCrearTabla, OpAnadirColumna))
	if r.Estrategia != EstrategiaNinguna || r.Motivo != MotivoCapacidadNoVerificada || !slices.Equal(r.Inciertas, []string{"a", "b"}) {
		t.Fatalf("recomendación = %+v", r)
	}
	// Solo índices: verificado «si» en PostgreSQL.
	r = tb.Recomendar(sql.PostgreSQL, "16", opsTipos(OpCrearIndice))
	if r.Estrategia != EstrategiaGlobal || r.Motivo != MotivoTodasTransaccionales {
		t.Fatalf("recomendación = %+v", r)
	}
}

func TestRecomendarMotorSinDDLTransaccional(t *testing.T) {
	r := tablasReales(t).Recomendar(sql.MySQL, "8.4", opsTipos(OpCrearTabla, OpCrearIndice))
	if r.Estrategia != EstrategiaNinguna || r.Motivo != MotivoMotorSinDDL || len(r.Incompatibles) != 2 {
		t.Fatalf("recomendación = %+v", r)
	}
}

func TestRecomendarBloquesSiHayMezcla(t *testing.T) {
	// PostgreSQL: el índice es compatible; CREATE DATABASE no existe como operación, así que
	// se usa una tabla de pruebas con una incompatible verificada.
	tb := &Tablas{Transaccional: []FilaTransaccional{
		{Motor: sql.PostgreSQL, Versiones: "15 a 19", Operacion: "CREATE INDEX (sin CONCURRENTLY)", Capacidad: CapSi, Verificada: true},
		{Motor: sql.PostgreSQL, Versiones: "15 a 19", Operacion: "CREATE TABLE, ALTER TABLE", Capacidad: CapNo, Verificada: true},
	}}
	r := tb.Recomendar(sql.PostgreSQL, "16", opsTipos(OpCrearIndice, OpCrearTabla))
	if r.Estrategia != EstrategiaBloques || r.Motivo != MotivoBloquesPorIncompatibles ||
		!slices.Equal(r.Compatibles, []string{"a"}) || !slices.Equal(r.Incompatibles, []string{"b"}) {
		t.Fatalf("recomendación = %+v", r)
	}
}

func TestRecomendarVersionDesconocidaExponeIncertidumbre(t *testing.T) {
	r := tablasReales(t).Recomendar(sql.PostgreSQL, "99", opsTipos(OpCrearIndice))
	if r.Estrategia != EstrategiaNinguna || len(r.Inciertas) != 1 {
		t.Fatalf("una versión sin fila no se asume transaccional: %+v", r)
	}
}

func TestValidarEstrategiaGlobalConIncompatibles(t *testing.T) {
	tb := tablasReales(t)
	ops := opsTipos(OpCrearTabla)
	r := tb.Recomendar(sql.MySQL, "8.4", ops)
	av := ValidarEstrategia(r, EstrategiaGlobal)
	if len(av) != 1 || av[0].Codigo != AvisoOperacionIncompatible || !slices.Equal(av[0].Operaciones, []string{"a"}) {
		t.Fatalf("avisos = %+v", av)
	}
	if len(ValidarEstrategia(r, EstrategiaNinguna)) != 0 {
		t.Fatal("sin transacción no hay conflicto")
	}
	r = tb.Recomendar(sql.PostgreSQL, "16", ops)
	if av := ValidarEstrategia(r, EstrategiaGlobal); len(av) != 1 || av[0].Codigo != AvisoCapacidadIncierta {
		t.Fatalf("elegir global con capacidad sin verificar debe avisar: %+v", av)
	}
}
