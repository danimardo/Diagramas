package migrations

import (
	"testing"

	"diagramas/internal/interchange/sql"
)

func TestTraducirSoloVerificadasSeAplicanSolas(t *testing.T) {
	tb := tablasReales(t)
	casos := []struct {
		nombre         string
		o, d           Motor
		tipo           string
		resultado      ResultadoTipo
		motivoContiene string
	}{
		{"verificada y equivalente", sql.SQLServer, sql.PostgreSQL, "bigint", TipoAplicar, ""},
		{"mismo motor", sql.MySQL, sql.MySQL, "geometry", TipoAplicar, "mismo-motor"},
		{"sin verificar se bloquea", sql.SQLServer, sql.PostgreSQL, "tinyint", TipoBloqueado, "sin-verificar"},
		{"sin fila se bloquea", sql.SQLServer, sql.PostgreSQL, "tipoinventado", TipoBloqueado, "sin-fila"},
		{"con pérdida pide decisión", sql.SQLServer, sql.PostgreSQL, "datetimeoffset(7)", TipoDecision, ""},
		{"condicional pide decisión", sql.SQLServer, sql.PostgreSQL, "time(3)", TipoDecision, "condicional"},
		{"sin correspondencia se bloquea", sql.PostgreSQL, sql.SQLServer, "interval", TipoBloqueado, ""},
		{"ambigua verificada pide decisión", sql.SQLServer, sql.PostgreSQL, "char(10)", TipoDecision, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			g := tb.Traducir(c.o, c.d, c.tipo)
			if g.Resultado != c.resultado {
				t.Fatalf("Traducir = %+v, se esperaba %s", g, c.resultado)
			}
			if c.motivoContiene != "" && g.Motivo != c.motivoContiene {
				t.Fatalf("motivo = %q", g.Motivo)
			}
		})
	}
}

func TestTraducirNuncaEligeEnAmbiguasNiPerdida(t *testing.T) {
	// Propiedad sobre todas las filas: ninguna con pérdida, ambigua,
	// condicionada, sin correspondencia o sin verificar se aplica sola.
	tb := tablasReales(t)
	for _, f := range tb.Tipos {
		g := tb.Traducir(f.Origen, f.Destino, f.TipoOrigen)
		if g.Resultado == TipoAplicar && (f.Clase != ClaseEquivalente || f.Ambigua || !f.Verificada) {
			t.Fatalf("%s→%s %s se aplicaría sola: %+v", f.Origen, f.Destino, f.TipoOrigen, f)
		}
	}
}

func TestInstanciarTipoDestino(t *testing.T) {
	casos := []struct{ origen, plantilla, want string }{
		{"char(10)", "char(n)", "char(10)"},
		{"datetime2(3)", "timestamp(p)", "timestamp(3)"},
		{"decimal(10,2)", "numeric(p,s)", "numeric(10,2)"},
		{"bigint", "bigint", "bigint"},
		{"varchar(max)", "text", "text"},
		{"integer", "int", "int"},
	}
	for _, c := range casos {
		got, ok := InstanciarTipo(c.origen, c.plantilla)
		if !ok || got != c.want {
			t.Errorf("InstanciarTipo(%q,%q) = %q,%v; se esperaba %q", c.origen, c.plantilla, got, ok, c.want)
		}
	}
	for _, c := range [][2]string{{"integer", "char(n)"}, {"char(10)", "CHAR(36) o BINARY(16)"}, {"x", "—"}} {
		if got, ok := InstanciarTipo(c[0], c[1]); ok {
			t.Errorf("InstanciarTipo(%q,%q) = %q, no debe poder emitirse", c[0], c[1], got)
		}
	}
}
