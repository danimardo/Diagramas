package migrations

import (
	"os/exec"
	"strings"
	"testing"
)

// prefijosProhibidos son los paquetes que un generador de migraciones no
// puede importar ni de forma transitiva: el generador es puro y nunca accede
// a una conexión ejecutora (ARCHITECTURE, «Prohibido»; 015 plan R-004).
var prefijosProhibidos = []string{
	"diagramas/internal/connectors",
	"diagramas/internal/connections",
	"diagramas/internal/credentials",
	"github.com/wailsapp/",
}

// importacionesProhibidas devuelve, de una lista de rutas de importación, las
// que el generador no puede usar.
func importacionesProhibidas(deps []string) []string {
	var r []string
	for _, d := range deps {
		d = strings.TrimSpace(d)
		for _, p := range prefijosProhibidos {
			if d == p || strings.HasPrefix(d, p+"/") || (strings.HasSuffix(p, "/") && strings.HasPrefix(d, p)) {
				r = append(r, d)
				break
			}
		}
	}
	return r
}

// TestFronteraDetectaRegresion simula en memoria la importación prohibida
// para demostrar que la comprobación la detectaría.
func TestFronteraDetectaRegresion(t *testing.T) {
	deps := []string{"fmt", "diagramas/internal/migrations", "diagramas/internal/connectors/postgres", "diagramas/internal/connectorsx"}
	got := importacionesProhibidas(deps)
	if len(got) != 1 || got[0] != "diagramas/internal/connectors/postgres" {
		t.Fatalf("prohibidas = %v, se esperaba solo el subpaquete de conectores", got)
	}
	if got := importacionesProhibidas([]string{"fmt", "diagramas/internal/connections", "github.com/wailsapp/wails/v3/pkg/application"}); len(got) != 2 {
		t.Fatalf("prohibidas = %v, se esperaban conexiones y Wails", got)
	}
}

// TestFronteraSinConectores falla si internal/migrations depende, directa o
// transitivamente, de los conectores, las conexiones, las credenciales o Wails.
func TestFronteraSinConectores(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", "{{.ImportPath}}", "diagramas/internal/migrations").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	if malas := importacionesProhibidas(strings.Split(string(out), "\n")); len(malas) > 0 {
		t.Fatalf("internal/migrations depende de paquetes prohibidos: %v", malas)
	}
}
