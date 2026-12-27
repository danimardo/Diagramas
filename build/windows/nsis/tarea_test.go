package nsis

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// 016 T012: la tarea `instalador` se ensaya con `-dry`, sin compilar nada.
func ensayoInstalador(t *testing.T, variables ...string) string {
	t.Helper()
	if _, err := exec.LookPath("wails3"); err != nil {
		t.Skip("wails3 no está en PATH")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelar()
	cmd := exec.CommandContext(ctx, "wails3", append([]string{"task", "-dry", "instalador", "NODE=node.exe"}, variables...)...)
	cmd.Dir = "../../.."
	salida, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("el ensayo falla: %v\n%s", err, salida)
	}
	return string(salida)
}

// Las claves y direcciones son opcionales: sin ellas queda el uso local (RF-131).
func TestTareaSinDirecciones(t *testing.T) {
	ensayoInstalador(t)
}

// Dos `npm ci` a la vez en motores/js se borran los archivos entre sí (EPERM).
func TestTareaPreparaLosMotoresUnaVez(t *testing.T) {
	salida := ensayoInstalador(t, "URL_ACTUALIZACIONES=")
	// Al día o no, cada ejecución deja una línea.
	if n := strings.Count(salida, "node construir.mjs") + strings.Count(salida, `"motores:js" is up to date`); n != 1 {
		t.Fatalf("motores:js se ejecuta %d veces:\n%s", n, salida)
	}
}

// El ejecutable instalado llevaba el icono genérico de Windows: faltaba generar
// el recurso (.syso) antes de compilarlo.
func TestTareaIncrustaElIconoAntesDeCompilar(t *testing.T) {
	salida := ensayoInstalador(t)
	recurso := strings.Index(salida, "generate syso")
	compilacion := strings.Index(salida, `-o "`)
	if recurso < 0 || compilacion < 0 || recurso > compilacion || !strings.Contains(salida, "icon.ico") {
		t.Fatalf("el recurso con el icono no se genera antes de compilar:\n%s", salida)
	}
}

func TestDatosDelEjecutableSinValoresDePlantilla(t *testing.T) {
	for _, archivo := range []string{"../info.json", "../wails.exe.manifest"} {
		contenido, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatal(err)
		}
		for _, plantilla := range []string{"My Company", "My Product", "This is a comment", "A diagramas application", "com.example"} {
			if strings.Contains(string(contenido), plantilla) {
				t.Errorf("%s conserva «%s»", archivo, plantilla)
			}
		}
	}
}
