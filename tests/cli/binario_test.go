// Package cli prueba diagramas-cli como lo usaría una automatización: el
// ejecutable real, sin pantalla, con APPDATA y LOCALAPPDATA propios y un
// entorno mínimo (012 T015, T016), con el motor de exportación de 011
// conectado (png, svg, pdf, jpeg, webp, markdown, html y consolidados).
package cli

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	clipkg "diagramas/internal/cli"
)

var (
	muBin    sync.Mutex
	binarios = map[string]string{}
	dirBin   string
)

func TestMain(m *testing.M) {
	d, err := os.MkdirTemp("", "diagramas-cli-pruebas")
	if err != nil {
		panic(err)
	}
	dirBin = d
	codigo := m.Run()
	_ = os.RemoveAll(d)
	os.Exit(codigo)
}

// construir compila diagramas-cli con los -ldflags indicados.
func construir(t *testing.T, ldflags string) string {
	t.Helper()
	return construirCon(t, ldflags, "")
}

// construirCon es construir con etiquetas de compilación (por ejemplo
// «produccion», la de las versiones publicadas).
func construirCon(t *testing.T, ldflags, etiquetas string) string {
	t.Helper()
	muBin.Lock()
	defer muBin.Unlock()
	clave := ldflags + "|" + etiquetas
	if exe, ok := binarios[clave]; ok {
		return exe
	}
	exe := filepath.Join(dirBin, "cli"+string(rune('a'+len(binarios)))+".exe")
	args := []string{"build", "-o", exe}
	if ldflags != "" {
		args = append(args, "-ldflags", ldflags)
	}
	if etiquetas != "" {
		args = append(args, "-tags", etiquetas)
	}
	args = append(args, "diagramas/cmd/diagramas-cli")
	out, err := exec.CommandContext(context.Background(), "go", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	binarios[clave] = exe
	return exe
}

type perfil struct{ appdata, local string }

func nuevoPerfil(t *testing.T) perfil {
	t.Helper()
	d := t.TempDir()
	p := perfil{appdata: filepath.Join(d, "Roaming"), local: filepath.Join(d, "Local")}
	for _, r := range []string{p.appdata, p.local} {
		if err := os.MkdirAll(r, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func node(t *testing.T) string {
	t.Helper()
	n, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sin Node.js: la CLI no puede abrir los motores de lenguaje")
	}
	return n
}

// resultado de una ejecución.
type salida struct {
	codigo         int
	stdout, stderr string
}

// correr ejecuta la CLI con un entorno mínimo: el sistema, el perfil dado y
// el Node que usa el anfitrión de 003 (en producto va junto al ejecutable).
// Las variables extra se añaden para comprobar que no influyen.
func correr(t *testing.T, exe string, p perfil, extra []string, args ...string) salida {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), exe, args...)
	cmd.Env = append([]string{
		"SystemRoot=" + os.Getenv("SystemRoot"), "APPDATA=" + p.appdata, "LOCALAPPDATA=" + p.local, "TEMP=" + os.TempDir(),
		"DIAGRAMAS_NODE=" + node(t),
	}, extra...)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	cmd.Stdin = nil // sin entrada: una orden que pidiera interacción fallaría
	err := cmd.Run()
	codigo := 0
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		codigo = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("no se pudo ejecutar: %v", err)
	}
	return salida{codigo, o.String(), e.String()}
}

func informe(t *testing.T, s salida) clipkg.InformeLote {
	t.Helper()
	var inf clipkg.InformeLote
	if err := json.Unmarshal([]byte(s.stdout), &inf); err != nil {
		t.Fatalf("la salida estándar no es el informe: %v\n%s\nstderr: %s", err, s.stdout, s.stderr)
	}
	return inf
}

func corpus(rel ...string) string {
	return filepath.Join(append([]string{"..", "corpus"}, rel...)...)
}

func escribir(t *testing.T, r, c string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(r), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r, []byte(c), 0o600); err != nil {
		t.Fatal(err)
	}
	return r
}

func leer(t *testing.T, r string) string {
	t.Helper()
	b, err := os.ReadFile(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// clavesDePrueba genera una clave efímera y devuelve el -ldflags que la
// inyecta junto a la versión del producto.
func clavesDePrueba(t *testing.T, version string) (ldflags string, priv ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return "-X main.clavesPolitica=prueba:" + base64.StdEncoding.EncodeToString(pub) + " -X main.version=" + version, priv
}
