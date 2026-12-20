//go:build bases

package bases

import (
	"strings"
	"testing"
)

// El analizador del registro general reconoce las líneas de MySQL y de
// MariaDB, también con la hora de una cifra (fallo visto a las 0:30).
func TestLineaGeneral(t *testing.T) {
	for linea, hilo := range map[string]string{
		"2026-12-20T00:30:59.123456Z\t   12 Query\tSELECT 1": "12",
		"261220  0:30:59\t     5 Query\tSELECT 1":            "5",
		"261220 10:30:59\t     5 Query\tSELECT 1":            "5",
		"\t\t     7 Query\tSELECT 1":                         "7",
	} {
		m := lineaGeneral.FindStringSubmatch(strings.TrimSpace(linea)) // como SentenciasMySQL
		if m == nil || m[1] != hilo || m[2] != "Query" || m[3] != "SELECT 1" {
			t.Errorf("%q: %q", linea, m)
		}
	}
}
