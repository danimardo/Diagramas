package odbc

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
	"diagramas/internal/connectors/sqlite"
)

// 013 T013 (RF-121, RF-122, CA-122, R2-21): cadena ODBC, traducción y
// controlador ausente. Con un controlador real: odbc_bases_test.go.

const sembrado = "se}cre;to-sembrado-Ñ"

func TestCadena(t *testing.T) {
	p := connectors.Parametros{Controlador: "ODBC Driver 18 for SQL Server", Servidor: "srv", Instancia: "SQLEXPRESS", Puerto: 1433,
		Base: "ventas", Usuario: "lector", Opciones: map[string]string{"Encrypt": "yes"}}
	c, err := cadena(p, connectors.NuevoSecreto(sembrado))
	if err != nil {
		t.Fatal(err)
	}
	esperada := `DRIVER={ODBC Driver 18 for SQL Server};SERVER={srv\SQLEXPRESS,1433};DATABASE={ventas};UID={lector};PWD={se}}cre;to-sembrado-Ñ};Encrypt=yes`
	if c != esperada {
		t.Fatalf("cadena:\n%s\n%s", c, esperada)
	}
	m := connectors.Parametros{Controlador: "MySQL ODBC 8.0 Unicode Driver", Servidor: "srv", Puerto: 3307, Usuario: "u"}
	if c, _ := cadena(m, nil); c != "DRIVER={MySQL ODBC 8.0 Unicode Driver};SERVER={srv};PORT=3307;UID={u}" {
		t.Fatalf("cadena MySQL: %s", c)
	}
	p.Autenticacion = connectors.AutenticacionWindows
	if c, _ := cadena(p, connectors.NuevoSecreto(sembrado)); strings.Contains(c, "PWD") || !strings.Contains(c, "Trusted_Connection=Yes") {
		t.Fatalf("autenticación de Windows: %s", c)
	}
	for _, hostil := range []connectors.Parametros{
		{Controlador: "x};PWD={robada"},
		{Controlador: "x", Base: "v;UID=sa"},
		{Controlador: "x", Opciones: map[string]string{"PWD": "x"}},
		{Controlador: "x", Opciones: map[string]string{"Driver": "otro"}},
		{},
	} {
		if _, err := cadena(hostil, nil); err == nil {
			t.Errorf("aceptó %+v", hostil)
		}
	}
}

func TestClasificar(t *testing.T) {
	casos := []struct {
		estado string
		nativo int32
		clase  connectors.Clase
	}{
		{"IM002", 0, connectors.ClaseControlador},
		{"IM003", 0, connectors.ClaseControlador},
		{"28000", 18456, connectors.ClaseCredencialesRechazadas},
		{"28000", 18470, connectors.ClaseCuentaBloqueada},
		{"42000", 4060, connectors.ClasePermisos},
		{"08001", 0, connectors.ClaseConectividad},
		{"HYT00", 0, connectors.ClaseTiempoDeEspera},
		{"HY000", 0, connectors.ClaseDesconocido},
	}
	for _, c := range casos {
		contratotest.ComprobarFallo(t, clasificar(c.estado, c.nativo, "x"), c.clase, sembrado)
	}
}

func TestControladorAusenteNoAfectaALasDemas(t *testing.T) { // CA-122
	if runtime.GOOS != "windows" {
		t.Skip("ODBC solo en Windows en la primera versión (DEC-022)")
	}
	ausente := connectors.Conexion{ID: "o", Motor: connectors.MotorODBC, Parametros: connectors.Parametros{
		Controlador: "Controlador Diagramas Inexistente 99", Servidor: "srv", Usuario: "u",
	}}
	_, f := Nuevo().LeerCatalogo(t.Context(), ausente, connectors.NuevoSecreto(sembrado), connectors.Filtro{})
	contratotest.ComprobarFallo(t, f, connectors.ClaseControlador, sembrado)
	if f.CodigoBase != "IM002" || f.Parametros["controlador"] != "Controlador Diagramas Inexistente 99" {
		t.Fatalf("debe nombrar el controlador ausente: %v", f)
	}
	// Otra conexión sigue funcionando.
	ruta := filepath.Join(t.TempDir(), "vacia.db")
	contratotest.CrearSQLite(t, ruta)
	if _, f := sqlite.Nuevo().LeerCatalogo(t.Context(), connectors.Conexion{Motor: connectors.MotorSQLite,
		Parametros: connectors.Parametros{Ruta: ruta}}, nil, connectors.Filtro{}); f != nil {
		t.Fatalf("la otra conexión falló: %v", f)
	}
}

func TestServidorQueNoRespondeConControladorReal(t *testing.T) { // CA-122
	if runtime.GOOS != "windows" {
		t.Skip("ODBC solo en Windows en la primera versión (DEC-022)")
	}
	c := connectors.Conexion{ID: "o", Motor: connectors.MotorODBC, Parametros: connectors.Parametros{
		Controlador: "SQL Server", Servidor: "127.0.0.1", Puerto: contratotest.ServidorMudo(t), Base: "x", Usuario: "u",
	}, Tiempos: connectors.Tiempos{Conectar: time.Second, Catalogo: time.Second}}
	inicio := time.Now()
	_, f := Nuevo().LeerCatalogo(t.Context(), c, connectors.NuevoSecreto(sembrado), connectors.Filtro{})
	if f == nil || (f.Clase != connectors.ClaseTiempoDeEspera && f.Clase != connectors.ClaseConectividad) {
		t.Fatalf("servidor mudo: %v", f)
	}
	contratotest.ComprobarFallo(t, f, f.Clase, sembrado)
	if d := time.Since(inicio); d > 5*time.Second {
		t.Fatalf("no respetó el plazo: %v", d)
	}
}
