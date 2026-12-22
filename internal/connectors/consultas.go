package connectors

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// El conjunto fijo de consultas de catálogo (RF-121, D-013-2) está
// incrustado en el binario y descrito en contracts/consultas.md. No hay
// ninguna ruta de código que acepte SQL de la persona ni del proyecto.
//
//go:embed consultas/*/*.sql
var incrustadas embed.FS

// IDConsulta identifica una consulta del conjunto fijo. Sus campos no son
// exportados: fuera de este paquete solo se pueden usar los identificadores
// declarados abajo.
type IDConsulta struct {
	motor  string
	nombre string
}

func (id IDConsulta) String() string { return id.motor + "/" + id.nombre }

var registro []IDConsulta

func consulta(motor, nombre string) IDConsulta {
	id := IDConsulta{motor: motor, nombre: nombre}
	registro = append(registro, id)
	return id
}

// Consultas de contracts/consultas.md.
var (
	PostgresVersion       = consulta("postgres", "version")
	PostgresObjetos       = consulta("postgres", "objetos")
	PostgresColumnas      = consulta("postgres", "columnas")
	PostgresRestricciones = consulta("postgres", "restricciones")
	PostgresIndices       = consulta("postgres", "indices")
	PostgresVistas        = consulta("postgres", "vistas")
	PostgresRutinas       = consulta("postgres", "rutinas")
	PostgresTriggers      = consulta("postgres", "triggers")
	PostgresSecuencias    = consulta("postgres", "secuencias")
	PostgresDependencias  = consulta("postgres", "dependencias")

	SQLServerVersion       = consulta("sqlserver", "version")
	SQLServerObjetos       = consulta("sqlserver", "objetos")
	SQLServerColumnas      = consulta("sqlserver", "columnas")
	SQLServerRestricciones = consulta("sqlserver", "restricciones")
	SQLServerForaneas      = consulta("sqlserver", "foraneas")
	SQLServerIndices       = consulta("sqlserver", "indices")
	SQLServerVistas        = consulta("sqlserver", "vistas")
	SQLServerRutinas       = consulta("sqlserver", "rutinas")
	SQLServerTriggers      = consulta("sqlserver", "triggers")
	SQLServerSecuencias    = consulta("sqlserver", "secuencias")
	SQLServerDependencias  = consulta("sqlserver", "dependencias")

	MySQLVersion       = consulta("mysql", "version")
	MySQLObjetos       = consulta("mysql", "objetos")
	MySQLColumnas      = consulta("mysql", "columnas")
	MySQLRestricciones = consulta("mysql", "restricciones")
	MySQLIndices       = consulta("mysql", "indices")
	MySQLVistas        = consulta("mysql", "vistas")
	MySQLRutinas       = consulta("mysql", "rutinas")
	MySQLTriggers      = consulta("mysql", "triggers")
	MySQLSecuencias    = consulta("mysql", "secuencias")
	MySQLDependencias  = consulta("mysql", "dependencias")

	SQLiteVersion  = consulta("sqlite", "version")
	SQLiteObjetos  = consulta("sqlite", "objetos")
	SQLiteColumnas = consulta("sqlite", "columnas")
	SQLiteForaneas = consulta("sqlite", "foraneas")
	SQLiteIndices  = consulta("sqlite", "indices")
	SQLiteVistas   = consulta("sqlite", "vistas")
	SQLiteTriggers = consulta("sqlite", "triggers")
)

// Consultas devuelve los identificadores registrados.
func Consultas() []IDConsulta { return append([]IDConsulta(nil), registro...) }

// TextoDe devuelve el texto incrustado de la consulta, o vacío si no existe.
func TextoDe(id IDConsulta) string {
	if id.motor == "" || id.nombre == "" {
		return ""
	}
	b, err := incrustadas.ReadFile(path.Join("consultas", id.motor, id.nombre+".sql"))
	if err != nil {
		return ""
	}
	return string(b)
}

// ArchivosIncrustados lista las consultas incrustadas como `motor/nombre`.
func ArchivosIncrustados() ([]string, error) {
	var nombres []string
	err := fs.WalkDir(incrustadas, "consultas", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".sql") {
			nombres = append(nombres, strings.TrimSuffix(strings.TrimPrefix(p, "consultas/"), ".sql"))
		}
		return nil
	})
	sort.Strings(nombres)
	return nombres, err
}

// Consultor es la parte de *sql.DB, *sql.Conn o *sql.Tx que usa Consultar.
type Consultor interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// ErrConsultaDesconocida indica un identificador que no está en el conjunto.
var ErrConsultaDesconocida = errors.New("consulta fuera del conjunto fijo")

// Consultar es el único punto de ejecución de los conectores (RF-121).
// Recibe un identificador del conjunto fijo y argumentos ligados; nunca
// texto SQL. La prueba estática de contrato_test.go lo comprueba.
func Consultar(ctx context.Context, c Consultor, id IDConsulta, args ...any) (*sql.Rows, error) {
	texto := TextoDe(id)
	if texto == "" || c == nil {
		return nil, ErrConsultaDesconocida
	}
	return c.QueryContext(ctx, texto, args...)
}
