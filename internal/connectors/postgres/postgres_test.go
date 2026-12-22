package postgres

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
)

// 013 T010 (RF-121, RF-123, R2-20, R2-21): configuración de sesión de solo
// lectura y tabla de traducción de fallos. Sin base: las pruebas con
// PostgreSQL real están en postgres_bases_test.go (etiqueta `bases`).

const sembrado = "secreto-sembrado-Ñ-123"

func cx() connectors.Conexion {
	return connectors.Conexion{ID: "c", Motor: connectors.MotorPostgres, Parametros: connectors.Parametros{
		Servidor: "db.local", Puerto: 5433, Base: "ventas", Usuario: "lector", Opciones: map[string]string{"sslmode": "disable"},
	}, Tiempos: connectors.Tiempos{Conectar: 7 * time.Second}}
}

func TestConfiguracionDeSoloLectura(t *testing.T) {
	t.Setenv("PGOPTIONS", "-c default_transaction_read_only=off")
	t.Setenv("PGAPPNAME", "otra")
	cfg, err := configuracion(cx(), connectors.NuevoSecreto(sembrado))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "db.local" || cfg.Port != 5433 || cfg.Database != "ventas" || cfg.User != "lector" || cfg.ConnectTimeout != 7*time.Second {
		t.Fatalf("configuración: %s %d %s %s %v", cfg.Host, cfg.Port, cfg.Database, cfg.User, cfg.ConnectTimeout)
	}
	if cfg.Password != sembrado {
		t.Fatal("la contraseña no llega al controlador")
	}
	if len(cfg.RuntimeParams) != 2 || cfg.RuntimeParams["default_transaction_read_only"] != "on" || cfg.RuntimeParams["application_name"] != "Diagramas" {
		t.Fatalf("parámetros de sesión: %v", cfg.RuntimeParams)
	}
	if strings.Contains(cfg.ConnString(), sembrado) {
		t.Fatal("la cadena de conexión contiene el secreto")
	}
}

func TestConfiguracionRechazaParametrosHostiles(t *testing.T) {
	c := cx()
	c.Parametros.Base = "ventas' options='-c default_transaction_read_only=off"
	if _, err := configuracion(c, nil); err == nil {
		t.Fatal("aceptó una base con comillas y opciones")
	}
	c = cx()
	c.Parametros.Opciones = map[string]string{"options": "-c x=y"}
	if _, err := configuracion(c, nil); err == nil {
		t.Fatal("aceptó opciones de sesión")
	}
}

func TestTraduccionDeFallos(t *testing.T) {
	pg := func(codigo string) error { return &pgconn.PgError{Code: codigo, Message: "mensaje con " + sembrado} }
	casos := []struct {
		err   error
		clase connectors.Clase
	}{
		{pg("28P01"), connectors.ClaseCredencialesRechazadas},
		{pg("28000"), connectors.ClaseCuentaBloqueada},
		{pg("42501"), connectors.ClasePermisos},
		{pg("3D000"), connectors.ClasePermisos},
		{pg("53300"), connectors.ClaseConectividad},
		{pg("57P03"), connectors.ClaseConectividad},
		{pg("08006"), connectors.ClaseConectividad},
		{pg("57014"), connectors.ClaseTiempoDeEspera},
		{pg("XX000"), connectors.ClaseDesconocido},
		{fmt.Errorf("envuelto: %w", pg("28P01")), connectors.ClaseCredencialesRechazadas},
		{&net.OpError{Op: "dial", Err: errors.New("rechazada " + sembrado)}, connectors.ClaseConectividad},
		{context.DeadlineExceeded, connectors.ClaseTiempoDeEspera},
		{errors.New("server refused TLS connection"), connectors.ClaseTLS},
		{errors.New("raro " + sembrado), connectors.ClaseDesconocido},
	}
	for _, c := range casos {
		f := traducir(context.Background(), c.err)
		contratotest.ComprobarFallo(t, f, c.clase, sembrado)
	}
}

func TestServidorQueNoResponde(t *testing.T) { // CA-122
	c := connectors.Conexion{Motor: connectors.MotorPostgres, Parametros: connectors.Parametros{
		Servidor: "127.0.0.1", Puerto: contratotest.ServidorMudo(t), Base: "x", Usuario: "u",
		Opciones: map[string]string{"sslmode": "disable"},
	}, Tiempos: connectors.Tiempos{Conectar: 500 * time.Millisecond, Catalogo: time.Second}}
	inicio := time.Now()
	_, f := Nuevo().LeerCatalogo(t.Context(), c, connectors.NuevoSecreto(sembrado), connectors.Filtro{})
	contratotest.ComprobarFallo(t, f, connectors.ClaseTiempoDeEspera, sembrado)
	if d := time.Since(inicio); d > 5*time.Second {
		t.Fatalf("no respetó el plazo de conexión: %v", d)
	}
}
