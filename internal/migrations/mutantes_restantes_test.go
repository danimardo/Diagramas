package migrations

// 015 T017 · Segunda tanda: huecos reales que dejó la segunda medición de
// Gremlins (primer elemento de las listas, extremos de índices y rutas de
// reversión y de revisión manual).

import (
	"strings"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/schema/diff"
)

func TestSimularDestinoQueEsLaPrimeraTablaOColumnaYBorrarLaPrimeraRestriccion(t *testing.T) {
	m := modeloConRelaciones()
	// «padre» es la tabla de índice 0 de p.
	e := simula(t, m, opd("r", OpRenombrarTabla, Detalle{Esquema: "p", Tabla: "hija", Nuevo: "padre"}))
	if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimDestinoExiste {
		t.Fatalf("%+v", e.Errores)
	}
	// «id» es la columna de índice 0.
	e = simula(t, m, opd("r", OpRenombrarColumna, Detalle{Esquema: "p", Tabla: "hija", Columna: "padre_id", Nuevo: "id"}))
	if len(e.Errores) != 1 || e.Errores[0].Codigo != CodigoSimDestinoExiste {
		t.Fatalf("%+v", e.Errores)
	}
	m.Tablas[1].Restricciones = []RestriccionModelo{{Nombre: "primera", Columnas: []string{"id"}}, {Nombre: "segunda", Columnas: []string{"id"}}}
	r := simula(t, m, opd("b", OpBorrarIndice, Detalle{Esquema: "p", Tabla: "hija", Nombre: "primera"}))
	if len(r.Errores) != 0 || len(r.Modelo.Tablas[1].Restricciones) != 1 || r.Modelo.Tablas[1].Restricciones[0].Nombre != "segunda" {
		t.Fatalf("%+v", r)
	}
}

func TestVariosArchivosSinTransaccionNoEnvuelveNada(t *testing.T) {
	e := entrada(t, sql.PostgreSQL, opsBase()...)
	e.Modalidad = ModalidadVarios
	e.Estrategia = EstrategiaNinguna
	g, err := Generar(e)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range archivo(g, ArchivoPrincipal) {
		if strings.Contains(a.Contenido, "BEGIN") || strings.Contains(a.Contenido, "COMMIT") {
			t.Fatalf("sin transacción:\n%s", a.Contenido)
		}
	}
}

func TestReversionExcluyeLoQueDependeDeUnaCopiaAunqueTengaInversa(t *testing.T) {
	reduce := opd("r", OpCambiarTipo, Detalle{Esquema: "s", Tabla: "t", Columna: "c", TipoAntes: "bigint", TipoDespues: "integer", Cambio: CambioReduce})
	g, err := Generar(entrada(t, sql.PostgreSQL, reduce))
	if err != nil {
		t.Fatal(err)
	}
	if len(archivo(g, ArchivoReversion)) != 0 {
		t.Fatalf("revertir una reducción exige la copia, no un script:\n%s", archivo(g, ArchivoReversion)[0].Contenido)
	}
}

func TestRevisionManualSinSentenciasNoOfreceUnaPropuestaVacia(t *testing.T) {
	// En SQLite la clave foránea no tiene equivalente directo: se emite como «manual».
	fk := opd("fk", OpCrearForanea, Detalle{Esquema: "main", Tabla: "t", Nombre: "f", Columnas: []string{"a"}, RefTabla: "r", RefColumnas: []string{"id"}})
	g, _ := Generar(entrada(t, sql.SQLite, fk, indice("i", "ix")))
	rm := archivo(g, ArchivoRevisionManual)
	if len(rm) != 1 || !strings.Contains(rm[0].Contenido, "Operación fk") || strings.Contains(rm[0].Contenido, "Propuesta") {
		t.Fatalf("%+v", rm)
	}
}

func TestTraducirSinTablasConMotoresDistintosNoFalla(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{el("tabla:p.t", "tabla", "", "p", "t")}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("c", "columna", "tabla:p.t", "p", "c", "tipo", "integer", "nula", "true"),
	}}
	c := Construir(diff.Comparar(antes, despues, diff.Cobertura{}), Contexto{Origen: sql.SQLServer, Destino: sql.PostgreSQL, Antes: antes, Despues: despues})
	o, ok := buscar(c, "anadir-columna:c")
	if !ok || o.Detalle.TipoDespues != "integer" || o.Bloqueo != "" {
		t.Fatalf("%+v", o)
	}
}

func TestVariosArchivosConEstrategiaGlobalAgrupaPorBloquesYSinTransaccionNoEnvuelve(t *testing.T) {
	// Dos índices (compatibles en PostgreSQL 16): con «ninguna» no hay BEGIN; con «global» o «bloques» cada archivo envuelve lo suyo.
	ops := []Operacion{indice("i1", "ix1"), indice("i2", "ix2")}
	for est, envuelve := range map[Estrategia]bool{EstrategiaNinguna: false, EstrategiaBloques: true, EstrategiaGlobal: true} {
		e := entrada(t, sql.PostgreSQL, ops...)
		e.Modalidad, e.Estrategia = ModalidadVarios, est
		g, err := Generar(e)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range archivo(g, ArchivoPrincipal) {
			if strings.Contains(a.Contenido, "BEGIN;") != envuelve {
				t.Errorf("%s: envolver = %v esperado, archivo:\n%s", est, envuelve, a.Contenido)
			}
		}
	}
}
