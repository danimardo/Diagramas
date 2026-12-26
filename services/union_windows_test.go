package services

import (
	"os/exec"
	"testing"
)

// crearUnion crea una unión de Windows, que no exige privilegios.
func crearUnion(t *testing.T, destino, enlace string) {
	t.Helper()
	if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", enlace, destino).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v %s", err, out)
	}
}
