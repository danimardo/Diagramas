//go:build bases

package mysql

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"testing"

	driver "github.com/go-sql-driver/mysql"

	"diagramas/internal/connectors"
	"diagramas/tests/bases"
)

// 013 T012 y T023 con MySQL 8.4 y MariaDB 11.8 reales (TST-006).

func TestMain(m *testing.M) {
	codigo := m.Run()
	bases.Terminar()
	os.Exit(codigo)
}

func conexionDe(b *bases.Base, motor connectors.Motor) func(u bases.Usuario) connectors.Conexion {
	return func(u bases.Usuario) connectors.Conexion {
		return connectors.Conexion{ID: "my", Motor: motor, Parametros: connectors.Parametros{
			Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: u.Nombre,
		}}
	}
}

var sesion = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^start transaction read only$`),
	regexp.MustCompile(`(?i)^rollback$`),
	regexp.MustCompile(`(?i)^set names \w+( collate \w+)?$`),
}

func probar(t *testing.T, b *bases.Base, c *Conector, motor connectors.Motor) {
	t.Helper()
	amp := bases.Ampliado{
		Rutinas: []string{"doble", "limpiar"}, Triggers: []string{"tg_pedido"},
		NoSoportadas: []string{connectors.ParteMaterializadas},
	}
	if motor == connectors.MotorMariaDB {
		amp.Secuencias = []string{"sec_pedido"}
		amp.NoSoportadas = append(amp.NoSoportadas, connectors.ParteDependencias)
	} else {
		amp.DepVista = true
		amp.NoSoportadas = append(amp.NoSoportadas, connectors.ParteSecuencias)
	}
	bases.ProbarMotor(t, bases.Motor{
		Base: b, Conector: c, Conexion: conexionDe(b, motor), Esquema: "prueba", Prefijo: "mysql",
		Sentencias: func(t *testing.T) []string {
			t.Helper()
			return b.SentenciasMySQL(t, "escritor")
		},
		Sesion:    sesion,
		Bloqueado: connectors.ClaseCuentaBloqueada, SinPermisos: connectors.ClasePermisos, Ampliado: amp,
	})
	t.Run("la transacción rechaza escrituras", func(t *testing.T) {
		t.Helper()
		cx := conexionDe(b, motor)(b.Escritor)
		db, v, f := abrir(cx, connectors.NuevoSecreto(b.Escritor.Contrasena))
		if f != nil {
			t.Fatal(f)
		}
		f = connectors.Sesion(t.Context(), cx.Tiempos, db, true, traducir, v, func(ctx context.Context, c connectors.Consultor) *connectors.Fallo {
			_, err := c.(*sql.Tx).ExecContext(ctx, "DELETE FROM prueba.cliente")
			var me *driver.MySQLError
			if !errors.As(err, &me) || me.Number != 1792 { // ER_CANT_EXECUTE_IN_READ_ONLY_TRANSACTION
				t.Errorf("la transacción aceptó una escritura: %v", err)
			}
			return nil
		})
		if f != nil {
			t.Fatal(f)
		}
		var n int
		if err := b.Admin().QueryRowContext(t.Context(), "SELECT COUNT(*) FROM prueba.cliente").Scan(&n); err != nil || n != 1 {
			t.Fatalf("los datos cambiaron: %d %v", n, err)
		}
	})
}

func TestMySQLReal(t *testing.T) {
	probar(t, bases.MySQL(t), Nuevo(), connectors.MotorMySQL)
}

func TestMariaDBReal(t *testing.T) {
	probar(t, bases.MariaDB(t), NuevoMariaDB(), connectors.MotorMariaDB)
}
