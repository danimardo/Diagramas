package mysql

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
)

// 013 T012 (RF-121, RF-123, R2-21): configuración de MySQL y MariaDB y
// traducción de fallos. Con bases reales: mysql_bases_test.go.

const sembrado = "secreto-sembrado-Ñ-456"

func cx() connectors.Conexion {
	return connectors.Conexion{ID: "m", Motor: connectors.MotorMySQL, Parametros: connectors.Parametros{
		Servidor: "db.local", Puerto: 3307, Base: "ventas", Usuario: "lector", Opciones: map[string]string{"tls": "skip-verify"},
	}, Tiempos: connectors.Tiempos{Conectar: 9 * time.Second}}
}

func TestConfiguracion(t *testing.T) {
	cfg, err := configuracion(cx(), connectors.NuevoSecreto(sembrado))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "db.local:3307" || cfg.DBName != "ventas" || cfg.User != "lector" || cfg.Passwd != sembrado || cfg.Timeout != 9*time.Second {
		t.Fatalf("configuración: %s %s %s %v", cfg.Addr, cfg.DBName, cfg.User, cfg.Timeout)
	}
	if cfg.MultiStatements || cfg.AllowAllFiles || cfg.InterpolateParams || cfg.AllowCleartextPasswords || cfg.AllowOldPasswords || len(cfg.Params) != 0 {
		t.Fatalf("opciones peligrosas activas: %+v", cfg)
	}
	if cfg.TLSConfig != "skip-verify" {
		t.Fatalf("tls: %q", cfg.TLSConfig)
	}
	c := cx()
	c.Parametros.Puerto = 0
	c.Parametros.Servidor = "::1"
	if cfg, _ := configuracion(c, nil); cfg.Addr != "[::1]:3306" {
		t.Fatalf("dirección por defecto: %s", cfg.Addr)
	}
	c = cx()
	c.Parametros.Opciones = map[string]string{"multiStatements": "true"}
	if _, err := configuracion(c, nil); err == nil {
		t.Fatal("aceptó multiStatements")
	}
}

func TestTraduccionDeFallos(t *testing.T) {
	my := func(n uint16) error { return &driver.MySQLError{Number: n, Message: "mensaje " + sembrado} }
	casos := []struct {
		err   error
		clase connectors.Clase
	}{
		{my(1045), connectors.ClaseCredencialesRechazadas},
		{my(3118), connectors.ClaseCuentaBloqueada},
		{my(4151), connectors.ClaseCuentaBloqueada},
		{my(1862), connectors.ClaseCuentaBloqueada},
		{my(1820), connectors.ClaseCuentaBloqueada},
		{my(1044), connectors.ClasePermisos},
		{my(1142), connectors.ClasePermisos},
		{my(1049), connectors.ClasePermisos},
		{my(1040), connectors.ClaseConectividad},
		{my(3024), connectors.ClaseTiempoDeEspera},
		{my(9999), connectors.ClaseDesconocido},
		{fmt.Errorf("envuelto: %w", my(1045)), connectors.ClaseCredencialesRechazadas},
		{driver.ErrInvalidConn, connectors.ClaseConectividad},
		{context.Canceled, connectors.ClaseConectividad},
		{errors.New("raro " + sembrado), connectors.ClaseDesconocido},
	}
	for _, c := range casos {
		contratotest.ComprobarFallo(t, traducir(context.Background(), c.err), c.clase, sembrado)
	}
}

func TestServidorQueNoResponde(t *testing.T) { // CA-122
	c := cx()
	c.Parametros = connectors.Parametros{Servidor: "127.0.0.1", Puerto: contratotest.ServidorMudo(t), Base: "x", Usuario: "u"}
	c.Tiempos = connectors.Tiempos{Conectar: 500 * time.Millisecond, Catalogo: time.Second}
	inicio := time.Now()
	_, f := Nuevo().LeerCatalogo(t.Context(), c, connectors.NuevoSecreto(sembrado), connectors.Filtro{})
	contratotest.ComprobarFallo(t, f, connectors.ClaseTiempoDeEspera, sembrado)
	if d := time.Since(inicio); d > 5*time.Second {
		t.Fatalf("no respetó el plazo: %v", d)
	}
}
