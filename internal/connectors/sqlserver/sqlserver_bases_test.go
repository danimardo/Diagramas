//go:build bases

package sqlserver

import (
	"os"
	"regexp"
	"testing"

	"diagramas/internal/connectors"
	"diagramas/tests/bases"
)

// 013 T011 con SQL Server 2022 real (TST-006). Sin sesión de solo lectura:
// el monitor de Extended Events demuestra que solo se ejecuta el conjunto
// fijo con un usuario db_owner.

func TestMain(m *testing.M) {
	codigo := m.Run()
	bases.Terminar()
	os.Exit(codigo)
}

func TestSQLServerReal(t *testing.T) {
	b := bases.SQLServer(t)
	bases.ProbarMotor(t, bases.Motor{
		Base: b, Conector: Nuevo(), Esquema: "ventas", Prefijo: "sqlserver",
		Conexion: func(u bases.Usuario) connectors.Conexion {
			return connectors.Conexion{ID: "ms", Motor: connectors.MotorSQLServer, Parametros: connectors.Parametros{
				Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: u.Nombre,
				Opciones: map[string]string{"encrypt": "disable"},
			}}
		},
		Sentencias: func(t *testing.T) []string {
			t.Helper()
			return b.SentenciasSQLServer(t)
		},
		Sesion: []*regexp.Regexp{
			regexp.MustCompile(`(?i)^exec sp_reset_connection$`),
			regexp.MustCompile(`(?i)^select 1$`), // Ping de go-mssqldb
		},
		Bloqueado: connectors.ClaseCuentaBloqueada, SinPermisos: connectors.ClasePermisos,
		Ampliado: bases.Ampliado{
			Rutinas: []string{"doble", "limpiar"}, Triggers: []string{"tg_pedido"}, Secuencias: []string{"sec_pedido"},
			DepVista: true, NoSoportadas: []string{connectors.ParteMaterializadas}, SinDefinicionLector: true,
		},
	})
}
