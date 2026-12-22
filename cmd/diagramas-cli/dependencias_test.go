package main

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// prohibidas son las dependencias que la CLI no puede arrastrar (012 T001 y
// T021, R2-24, RF-066): ni Wails, ni la capa de servicios del escritorio, ni
// conectores, credenciales, controladores de bases de datos o database/sql.
var prohibidas = []string{
	"github.com/wailsapp/",
	"diagramas/services",
	"diagramas/internal/connectors",
	"diagramas/internal/credentials",
	"database/sql",
	"github.com/go-sql-driver/",
	"github.com/microsoft/go-mssqldb",
	"github.com/jackc/pgx",
	"github.com/lib/pq",
	"modernc.org/sqlite",
	"github.com/sijms/go-ora",
	"github.com/alexbrainman/odbc",
}

func dependencias(t *testing.T, paquete string) []string {
	t.Helper()
	// Una CLI pensada para Windows: se comprueba el grafo real de ese destino.
	cmd := exec.CommandContext(context.Background(), "go", "list", "-deps", paquete)
	cmd.Env = append(cmd.Environ(), "GOOS=windows", "GOARCH=amd64")
	salida, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps %s: %v\n%s", paquete, err, salida)
	}
	return strings.Fields(string(salida))
}

func TestCLINoImportaPaquetesProhibidos(t *testing.T) {
	deps := dependencias(t, "diagramas/cmd/diagramas-cli")
	if !slices.Contains(deps, "diagramas/internal/cli") {
		t.Fatal("el binario diagramas-cli no existe o no usa internal/cli: la comprobación no mide nada")
	}
	for _, dep := range deps {
		for _, p := range prohibidas {
			if dep == p || strings.HasPrefix(dep, p) || (strings.HasSuffix(p, "/") && strings.HasPrefix(dep+"/", p)) {
				t.Errorf("diagramas-cli depende de %s (prohibido: %s)", dep, p)
			}
		}
	}
}

// La propia prueba debe poder detectar una dependencia prohibida.
func TestDetectaDependenciaProhibida(t *testing.T) {
	deps := dependencias(t, "diagramas/internal/projects/vinculos")
	hallada := false
	for _, d := range deps {
		if d == "database/sql" {
			hallada = true
		}
	}
	if !hallada {
		t.Skip("internal/projects/vinculos ya no arrastra database/sql: la prueba de control pierde su sentido")
	}
}

// 012 T021 y 016: la lectura de proyectos (manifiesto y paquete) no arrastra
// database/sql; solo el almacén de vínculos, que la CLI no usa.
func TestLecturaDeProyectosNoArrastraSQL(t *testing.T) {
	for _, d := range dependencias(t, "diagramas/internal/projects") {
		if d == "database/sql" {
			t.Fatal("internal/projects vuelve a depender de database/sql")
		}
	}
}
