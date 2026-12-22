//go:build bases

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"diagramas/internal/connectors"
	"diagramas/tests/bases"
)

// 013 T010 y T023 con PostgreSQL real (TST-006): wails3 task test:bases.

func TestMain(m *testing.M) {
	codigo := m.Run()
	bases.Terminar()
	os.Exit(codigo)
}

func conexionDe(b *bases.Base) func(u bases.Usuario) connectors.Conexion {
	return func(u bases.Usuario) connectors.Conexion {
		return connectors.Conexion{ID: "pg", Motor: connectors.MotorPostgres, Parametros: connectors.Parametros{
			Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: u.Nombre,
			Opciones: map[string]string{"sslmode": "disable"},
		}}
	}
}

func TestPostgresReal(t *testing.T) {
	b := bases.Postgres(t)
	bases.ProbarMotor(t, bases.Motor{
		Base: b, Conector: Nuevo(), Conexion: conexionDe(b), Esquema: "ventas", Prefijo: "postgres",
		Sentencias: func(t *testing.T) []string {
			t.Helper()
			return b.SentenciasPostgres(t, "escritor")
		},
		Sesion: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^begin( isolation level [a-z ]+)?( read only)?$`),
			regexp.MustCompile(`(?i)^rollback$`),
			regexp.MustCompile(`(?i)^select 1$`), // comprobación de conexión de database/sql
			regexp.MustCompile(`(?i)^;?$`),       // Ping de pgx: consulta vacía
		},
		Bloqueado: connectors.ClaseCuentaBloqueada, SinPermisos: connectors.ClasePermisos,
		Ampliado: bases.Ampliado{
			Rutinas: []string{"doble(", "limpiar(", "tg_auditar("}, Triggers: []string{"tg_pedido"},
			Secuencias: []string{"sec_pedido"}, Materializada: "mv_totales", DepVista: true,
		},
	})
}

func TestSesionRechazaEscrituras(t *testing.T) { // T023, R2-20
	b := bases.Postgres(t)
	cx := conexionDe(b)(b.Escritor)
	db, v, f := abrir(cx, connectors.NuevoSecreto(b.Escritor.Contrasena))
	if f != nil {
		t.Fatal(f)
	}
	defer db.Close()
	solo := func(err error) bool {
		var pe *pgconn.PgError
		return errors.As(err, &pe) && pe.Code == "25006"
	}
	// Fuera de transacción explícita: default_transaction_read_only=on.
	if _, err := db.ExecContext(t.Context(), "INSERT INTO ventas.cliente(id, nombre) VALUES (99, 'x')"); !solo(err) {
		t.Fatalf("la sesión aceptó una escritura: %v", err)
	}
	if _, err := db.ExecContext(t.Context(), "CREATE TABLE ventas.intrusa(x int)"); !solo(err) {
		t.Fatalf("la sesión aceptó DDL: %v", err)
	}
	// Dentro de la transacción de la sesión del conector.
	f = connectors.Sesion(t.Context(), cx.Tiempos, db, true, traducir, v, func(ctx context.Context, c connectors.Consultor) *connectors.Fallo {
		tx := c.(*sql.Tx)
		if _, err := tx.ExecContext(ctx, "DELETE FROM ventas.cliente"); !solo(err) {
			t.Errorf("la transacción aceptó una escritura: %v", err)
		}
		return nil
	})
	if f != nil {
		t.Fatal(f)
	}
	var n int
	if err := b.Admin().QueryRowContext(t.Context(), "SELECT count(*) FROM ventas.cliente").Scan(&n); err != nil || n != 1 {
		t.Fatalf("los datos cambiaron: %d %v", n, err)
	}
}

func TestTLSExigidoSinTLS(t *testing.T) {
	b := bases.Postgres(t)
	cx := conexionDe(b)(b.Escritor)
	cx.Parametros.Opciones = map[string]string{"sslmode": "require"}
	_, f := Nuevo().Probar(t.Context(), cx, connectors.NuevoSecreto(b.Escritor.Contrasena))
	if f == nil || f.Clase != connectors.ClaseTLS {
		t.Fatalf("se esperaba tls: %v", f)
	}
}
