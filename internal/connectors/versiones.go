package connectors

import (
	"slices"
	"strconv"
	"strings"
)

// Versiones de servidor admitidas (D-013-3), copiadas de docs/versiones.md:
// solo las que tienen soporte vigente del fabricante a 19-12-2026.
var (
	postgresAdmitidas  = []int{15, 16, 17, 18, 19}
	sqlServerAdmitidas = []int{14, 15, 16, 17}
	mySQLAdmitidas     = []string{"8.4", "9.7"}
	mariaDBAdmitidas   = []string{"10.11", "11.4", "11.8", "12.3", "13.1", "13.2"}
)

// VersionAdmitida indica si la versión informada por el servidor está
// admitida. PostgreSQL usa server_version_num; SQL Server, ProductVersion;
// MySQL y MariaDB, VERSION(). El texto de MariaDB decide su lista aunque la
// conexión se declare MySQL, y al revés.
func VersionAdmitida(m Motor, version string) bool {
	switch m {
	case MotorPostgres:
		n, err := strconv.Atoi(strings.TrimSpace(version))
		return err == nil && slices.Contains(postgresAdmitidas, n/10000)
	case MotorSQLServer:
		mayor, _, _ := strings.Cut(version, ".")
		n, err := strconv.Atoi(mayor)
		return err == nil && slices.Contains(sqlServerAdmitidas, n)
	case MotorMySQL, MotorMariaDB:
		if EsMariaDB(version) {
			return slices.Contains(mariaDBAdmitidas, mayorMenor(strings.TrimPrefix(version, "5.5.5-")))
		}
		return slices.Contains(mySQLAdmitidas, mayorMenor(version))
	case MotorSQLite, MotorODBC:
		return true
	}
	return false
}

// EsMariaDB indica si el texto de VERSION() es de MariaDB.
func EsMariaDB(version string) bool { return strings.Contains(strings.ToLower(version), "mariadb") }

func mayorMenor(v string) string {
	partes := strings.SplitN(v, ".", 3)
	if len(partes) < 2 {
		return ""
	}
	menor := partes[1]
	if i := strings.IndexFunc(menor, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
		menor = menor[:i]
	}
	return partes[0] + "." + menor
}
