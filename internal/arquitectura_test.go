package internal_test

import (
	"os/exec"
	"strings"
	"testing"
)

// TestDominioSinWails comprueba que ningún paquete de internal/ depende de
// Wails, ni directa ni transitivamente (ARCHITECTURE, principio III).
func TestDominioSinWails(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", "{{.ImportPath}}", "diagramas/internal/...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for linea := range strings.SplitSeq(string(out), "\n") {
		if strings.HasPrefix(strings.TrimSpace(linea), "github.com/wailsapp/") {
			t.Fatalf("internal/ depende de Wails: %s", linea)
		}
	}
}
