package sqlserver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	mssql "github.com/microsoft/go-mssqldb"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
)

// 013 T011 (RF-121, RF-123, R2-21): configuración de SQL Server, tipos y
// traducción de fallos. Con SQL Server real: sqlserver_bases_test.go.

const sembrado = "secreto-sembrado-Ñ-789"

func cx() connectors.Conexion {
	return connectors.Conexion{ID: "s", Motor: connectors.MotorSQLServer, Parametros: connectors.Parametros{
		Servidor: "srv.local", Instancia: "SQLEXPRESS", Base: "ventas", Usuario: "lector",
		Opciones: map[string]string{"encrypt": "true", "TrustServerCertificate": "true"},
	}, Tiempos: connectors.Tiempos{Conectar: 11 * time.Second}}
}

func TestConfiguracion(t *testing.T) {
	cfg, err := configuracion(cx(), connectors.NuevoSecreto(sembrado))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "srv.local" || cfg.Instance != "SQLEXPRESS" || cfg.Database != "ventas" || cfg.User != "lector" ||
		cfg.Password != sembrado || cfg.DialTimeout != 11*time.Second || !cfg.TrustServerCertificate || cfg.ReadOnlyIntent || !cfg.DisableRetry {
		t.Fatalf("configuración: %+v", cfg.Host)
	}
	for k, v := range cfg.Parameters {
		if strings.Contains(v, sembrado) || strings.EqualFold(k, "password") {
			t.Fatalf("el secreto aparece en los parámetros: %s", k)
		}
	}
	c := cx()
	c.Parametros.Instancia = "x&password=robada"
	if _, err := configuracion(c, nil); err == nil {
		t.Fatal("aceptó una instancia con parámetros")
	}
	c = cx()
	c.Parametros.Base = "v;password=x"
	if _, err := configuracion(c, nil); err == nil {
		t.Fatal("aceptó una base con punto y coma")
	}
}

func TestTipos(t *testing.T) {
	casos := map[string]string{
		tipo("nvarchar", 100, 0, 0): "nvarchar(50)",
		tipo("nvarchar", -1, 0, 0):  "nvarchar(max)",
		tipo("varchar", 40, 0, 0):   "varchar(40)",
		tipo("varbinary", -1, 0, 0): "varbinary(max)",
		tipo("decimal", 9, 10, 2):   "decimal(10,2)",
		tipo("datetime2", 8, 27, 7): "datetime2(7)",
		tipo("int", 4, 10, 0):       "int",
	}
	for got, want := range casos {
		if got != want {
			t.Errorf("%q, esperado %q", got, want)
		}
	}
}

func TestTraduccionDeFallos(t *testing.T) {
	ms := func(n int32) error { return mssql.Error{Number: n, Message: "mensaje " + sembrado} }
	casos := []struct {
		err   error
		clase connectors.Clase
	}{
		{ms(18456), connectors.ClaseCredencialesRechazadas},
		{ms(18470), connectors.ClaseCuentaBloqueada},
		{ms(18486), connectors.ClaseCuentaBloqueada},
		{ms(18487), connectors.ClaseCuentaBloqueada},
		{ms(4060), connectors.ClasePermisos},
		{ms(4063), connectors.ClasePermisos},
		{ms(229), connectors.ClasePermisos},
		{ms(916), connectors.ClasePermisos},
		{ms(1222), connectors.ClaseTiempoDeEspera},
		{ms(40613), connectors.ClaseConectividad},
		{ms(50000), connectors.ClaseDesconocido},
		{fmt.Errorf("envuelto: %w", ms(18456)), connectors.ClaseCredencialesRechazadas},
		{mssql.ServerError{}, connectors.ClaseDesconocido},
		{context.DeadlineExceeded, connectors.ClaseTiempoDeEspera},
		{errors.New("raro " + sembrado), connectors.ClaseDesconocido},
	}
	for _, c := range casos {
		contratotest.ComprobarFallo(t, traducir(context.Background(), c.err), c.clase, sembrado)
	}
}

func TestServidorQueNoResponde(t *testing.T) { // CA-122
	c := cx()
	c.Parametros = connectors.Parametros{Servidor: "127.0.0.1", Puerto: contratotest.ServidorMudo(t), Base: "x", Usuario: "u",
		Opciones: map[string]string{"encrypt": "disable"}}
	c.Tiempos = connectors.Tiempos{Conectar: 500 * time.Millisecond, Catalogo: time.Second}
	inicio := time.Now()
	_, f := Nuevo().LeerCatalogo(t.Context(), c, connectors.NuevoSecreto(sembrado), connectors.Filtro{})
	contratotest.ComprobarFallo(t, f, connectors.ClaseTiempoDeEspera, sembrado)
	if d := time.Since(inicio); d > 5*time.Second {
		t.Fatalf("no respetó el plazo: %v", d)
	}
}
