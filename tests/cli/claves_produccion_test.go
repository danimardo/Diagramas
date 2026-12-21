package cli

import (
	"context"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/claves"
)

// 016 T001 y T027: las claves de prueba nunca entran en un binario compilado
// con -tags production. El binario se niega a arrancar (código 70) con una
// clave de prueba, ya sea por su identificador o por ser una de las
// deterministas del proyecto, y arranca con claves reales (aquí, generadas en
// una carpeta temporal).
func TestBinarioDeProduccionRechazaClavesDePrueba(t *testing.T) {
	real, err := claves.Generar(claves.Opciones{Carpeta: filepath.Join(t.TempDir(), "claves")})
	if err != nil {
		t.Fatal(err)
	}
	pubPrueba, _ := claves.ParDePrueba("politica")
	b64Prueba := base64.StdEncoding.EncodeToString(pubPrueba)

	// Con la clave real arranca y responde.
	ok := construirCon(t, "-X main.clavesPolitica="+real.Politica.ID+":"+real.Politica.Base64+" -X main.version=1.0.0", "production")
	if s := correr(t, ok, nuevoPerfil(t), nil, "version"); s.codigo != 0 {
		t.Fatalf("clave real: %d %s", s.codigo, s.stderr)
	}
	for nombre, ldflags := range map[string]string{
		"id de prueba":          "-X main.clavesPolitica=prueba:" + real.Politica.Base64,
		"clave determinista":    "-X main.clavesPolitica=real:" + b64Prueba,
		"de prueba en rotación": "-X main.clavesPolitica=real:" + real.Politica.Base64 + ",vieja:" + b64Prueba,
	} {
		exe := construirCon(t, ldflags+" -X main.version=1.0.0", "production")
		s := correr(t, exe, nuevoPerfil(t), nil, "version")
		if s.codigo != 70 || s.stdout != "" || !strings.Contains(s.stderr, "prueba") {
			t.Errorf("%s: %+v", nombre, s)
		}
	}
	// Sin la etiqueta production, las claves de prueba siguen valiendo (las
	// usan las demás pruebas).
	dev := construir(t, "-X main.clavesPolitica=prueba:"+real.Politica.Base64+" -X main.version=1.0.0")
	if s := correr(t, dev, nuevoPerfil(t), nil, "version"); s.codigo != 0 {
		t.Fatalf("desarrollo: %d %s", s.codigo, s.stderr)
	}
}

// Lo mismo para el escritorio: se compila (no se abre ninguna ventana, porque el
// proceso termina antes) y se comprueba el rechazo.
func TestEscritorioDeProduccionRechazaClavesDePrueba(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "frontend", "dist", "index.html")); err != nil {
		t.Skip("NO COMPROBADO: falta frontend/dist (wails3 task frontend:dist)")
	}
	real, err := claves.Generar(claves.Opciones{Carpeta: filepath.Join(t.TempDir(), "claves")})
	if err != nil {
		t.Fatal(err)
	}
	pubPrueba, _ := claves.ParDePrueba("actualizador")
	for nombre, ldflags := range map[string]string{
		"id de política de prueba": "-X main.clavesPolitica=prueba-1:" + real.Politica.Base64,
		"actualizador de prueba":   "-X main.clavesPolitica=real:" + real.Politica.Base64 + " -X main.claveActualizador=" + base64.StdEncoding.EncodeToString(pubPrueba),
	} {
		exe := filepath.Join(t.TempDir(), "Diagramas.exe")
		out, err := exec.CommandContext(context.Background(), "go", "build", "-tags", "production", "-ldflags", ldflags, "-o", exe, "diagramas").CombinedOutput()
		if err != nil {
			t.Fatalf("%s: go build: %v\n%s", nombre, err, out)
		}
		cmd := exec.CommandContext(context.Background(), exe)
		cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "APPDATA=" + t.TempDir(), "LOCALAPPDATA=" + t.TempDir()}
		var e strings.Builder
		cmd.Stderr = &e
		runErr := cmd.Run()
		ee, esExit := runErr.(*exec.ExitError) //nolint:errorlint // se compara el tipo directo
		if !esExit || ee.ExitCode() != 70 || !strings.Contains(e.String(), "claves de firma rechazadas") {
			t.Errorf("%s: %v %q", nombre, runErr, e.String())
		}
	}
}
