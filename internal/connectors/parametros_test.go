package connectors_test

import (
	"testing"

	"diagramas/internal/connectors"
	"diagramas/internal/validation"
)

// 013 T024 (R2-21): lista blanca de parámetros y cadenas hostiles.

func TestParametrosValidos(t *testing.T) {
	casos := map[connectors.Motor]connectors.Parametros{
		connectors.MotorPostgres:  {Servidor: "db.local", Puerto: 5432, Base: "ventas", Usuario: "lector", Opciones: map[string]string{"sslmode": "require"}},
		connectors.MotorSQLServer: {Servidor: "srv", Instancia: "SQLEXPRESS", Base: "ventas", Opciones: map[string]string{"encrypt": "true", "TrustServerCertificate": "false"}},
		connectors.MotorMySQL:     {Servidor: "127.0.0.1", Puerto: 3306, Base: "ventas", Opciones: map[string]string{"tls": "preferred"}},
		connectors.MotorMariaDB:   {Servidor: "[::1]", Base: "ventas"},
		connectors.MotorSQLite:    {Ruta: `C:\datos\ventas.db`},
		connectors.MotorODBC:      {Controlador: "ODBC Driver 18 for SQL Server", Servidor: "srv", Base: "ventas"},
	}
	for m, p := range casos {
		if err := connectors.ValidarParametros(m, p); err != nil {
			t.Errorf("%s: %v", m, err)
		}
	}
}

func TestParametrosHostiles(t *testing.T) {
	casos := []struct {
		nombre string
		motor  connectors.Motor
		p      connectors.Parametros
		codigo string
	}{
		{"contraseña en opciones", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"password": "x"}}, connectors.CodigoParametroProhibido},
		{"PWD en ODBC", connectors.MotorODBC, connectors.Parametros{Controlador: "x", Opciones: map[string]string{"PWD": "x"}}, connectors.CodigoParametroProhibido},
		{"opciones de sesión pg", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"options": "-c default_transaction_read_only=off"}}, connectors.CodigoParametroProhibido},
		{"solo lectura desactivada", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"default_transaction_read_only": "off"}}, connectors.CodigoParametroProhibido},
		{"intención de aplicación", connectors.MotorSQLServer, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"ApplicationIntent": "ReadWrite"}}, connectors.CodigoParametroProhibido},
		{"comando inicial mysql", connectors.MotorMySQL, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"init_command": "DROP TABLE t"}}, connectors.CodigoParametroProhibido},
		{"opción desconocida", connectors.MotorMySQL, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"multiStatements": "true"}}, connectors.CodigoOpcionNoAdmitida},
		{"valor no admitido", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Opciones: map[string]string{"sslmode": "require; DROP"}}, connectors.CodigoOpcionNoAdmitida},
		{"inyección en base ODBC", connectors.MotorODBC, connectors.Parametros{Controlador: "x", Base: "v;PWD=robada"}, connectors.CodigoNoValida},
		{"llaves en usuario", connectors.MotorODBC, connectors.Parametros{Controlador: "x", Usuario: "u}"}, connectors.CodigoNoValida},
		{"servidor con espacios", connectors.MotorPostgres, connectors.Parametros{Servidor: "a b"}, connectors.CodigoNoValida},
		{"servidor con consulta", connectors.MotorSQLServer, connectors.Parametros{Servidor: "a?x=1"}, connectors.CodigoNoValida},
		{"control en base", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Base: "v\nx"}, connectors.CodigoNoValida},
		{"ruta relativa", connectors.MotorSQLite, connectors.Parametros{Ruta: "ventas.db"}, connectors.CodigoNoValida},
		{"ruta con parámetros de URI", connectors.MotorSQLite, connectors.Parametros{Ruta: `C:\v.db?mode=rw`}, connectors.CodigoNoValida},
		{"sin servidor", connectors.MotorPostgres, connectors.Parametros{}, connectors.CodigoNoValida},
		{"puerto fuera de rango", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Puerto: 70000}, connectors.CodigoNoValida},
		{"windows en postgres", connectors.MotorPostgres, connectors.Parametros{Servidor: "a", Autenticacion: connectors.AutenticacionWindows}, connectors.CodigoNoValida},
		{"motor desconocido", "oracle", connectors.Parametros{Servidor: "a"}, connectors.CodigoMotorDesconocido},
	}
	for _, c := range casos {
		err := connectors.ValidarParametros(c.motor, c.p)
		if !validation.Es(err, c.codigo) {
			t.Errorf("%s: %v, esperado %s", c.nombre, err, c.codigo)
		}
	}
}
