//go:build bases

package bases_test

import (
	"os"
	"testing"
	"time"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/mysql"
	"diagramas/internal/connectors/postgres"
	"diagramas/internal/connectors/sqlserver"
	"diagramas/tests/bases"
)

// 013 T014 (D-013-1): tiempos de conexión y de lectura con 1.000 tablas en
// bases locales. Confirma los plazos por defecto de 15 s y 120 s con
// margen; la latencia de red real se añade aparte (research.md).

func TestMain(m *testing.M) {
	codigo := m.Run()
	bases.Terminar()
	os.Exit(codigo)
}

const tablas = 1000

func medir(t *testing.T, b *bases.Base, c connectors.Conector, cx connectors.Conexion) {
	t.Helper()
	inicio := time.Now()
	b.CrearTablas(t, tablas)
	t.Logf("%s: preparación de %d tablas en %v", b.Motor, tablas, time.Since(inicio).Round(time.Millisecond))
	s := connectors.NuevoSecreto(b.Escritor.Contrasena)
	inicio = time.Now()
	if _, f := c.Probar(t.Context(), cx, s); f != nil {
		t.Fatal(f)
	}
	conectar := time.Since(inicio)
	inicio = time.Now()
	cat, f := c.LeerCatalogo(t.Context(), cx, s, connectors.Filtro{Esquemas: []string{"masivo"}})
	if f != nil {
		t.Fatal(f)
	}
	leer := time.Since(inicio)
	if len(cat.Objetos) != tablas {
		t.Fatalf("%d objetos, esperados %d", len(cat.Objetos), tablas)
	}
	columnas := 0
	for _, o := range cat.Objetos {
		columnas += len(o.Columnas)
	}
	t.Logf("MEDIDA %s: conexión y versión %v; catálogo %v (%d tablas, %d columnas)", b.Motor,
		conectar.Round(time.Millisecond), leer.Round(time.Millisecond), len(cat.Objetos), columnas)
	por := connectors.Tiempos{}.Efectivos()
	if conectar > por.Conectar/3 || leer > por.Catalogo/3 {
		t.Errorf("sin margen frente a %v y %v", por.Conectar, por.Catalogo)
	}
}

func TestEscalaPostgres(t *testing.T) {
	b := bases.Postgres(t)
	medir(t, b, postgres.Nuevo(), connectors.Conexion{ID: "pg", Motor: connectors.MotorPostgres, Parametros: connectors.Parametros{
		Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: b.Escritor.Nombre, Opciones: map[string]string{"sslmode": "disable"},
	}})
}

func TestEscalaSQLServer(t *testing.T) {
	b := bases.SQLServer(t)
	medir(t, b, sqlserver.Nuevo(), connectors.Conexion{ID: "ms", Motor: connectors.MotorSQLServer, Parametros: connectors.Parametros{
		Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: b.Escritor.Nombre, Opciones: map[string]string{"encrypt": "disable"},
	}})
}

func TestEscalaMySQL(t *testing.T) {
	b := bases.MySQL(t)
	medir(t, b, mysql.Nuevo(), connectors.Conexion{ID: "my", Motor: connectors.MotorMySQL, Parametros: connectors.Parametros{
		Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: b.Escritor.Nombre,
	}})
}
