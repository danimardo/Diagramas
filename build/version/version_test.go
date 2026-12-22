package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 016 T013 · CA-VERSION-01 · CON-014: la versión se comprueba entre todos los
// archivos que la llevan; fijarla es una reserva humana y nunca se genera un
// instalador con la versión ya publicada.

func arbol(t *testing.T, v string) string {
	t.Helper()
	raiz := t.TempDir()
	archivos := map[string]string{
		"build/config.yml":          "info:\n  productName: \"Diagramas\"\n  version: \"" + v + "\" # versión\n",
		"build/windows/info.json":   `{"fixed":{"file_version":"` + v + `","product_version":"` + v + `"},"info":{"0409":{"FileVersion":"` + v + `","ProductVersion":"` + v + `"}}}`,
		"main.go":                   "package main\n\nvar version = \"" + v + "\"\n",
		"cmd/diagramas-cli/main.go": "package main\n\n// version del producto\nvar version = \"" + v + "\"\n",
		"frontend/package.json":     `{"name":"x","version":"` + v + `"}`,
		"CHANGELOG.md":              "# Novedades\n\n## [" + v + "]\n\nTexto.\n",
	}
	for r, c := range archivos {
		ruta := filepath.Join(raiz, filepath.FromSlash(r))
		if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return raiz
}

func TestComprobarVersionCoherente(t *testing.T) {
	raiz := arbol(t, "1.2.0")
	if err := Comprobar(raiz, ""); err != nil {
		t.Fatal(err)
	}
	// Una discrepancia en cualquier archivo se detecta y nombra el archivo.
	if err := os.WriteFile(filepath.Join(raiz, "main.go"), []byte("package main\n\nvar version = \"1.3.0\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := Comprobar(raiz, "")
	if err == nil || !strings.Contains(err.Error(), "main.go") {
		t.Fatalf("debía señalar main.go: %v", err)
	}
}

func TestVersionIgualALaPublicadaExigeDecisionHumana(t *testing.T) {
	raiz := arbol(t, "1.2.0")
	err := Comprobar(raiz, "1.2.0")
	if err == nil || !esDecisionHumana(err) {
		t.Fatalf("debía exigir decisión humana: %v", err)
	}
	if err = Comprobar(raiz, "1.1.0"); err != nil {
		t.Fatalf("versión nueva respecto a la publicada: %v", err)
	}
	if err = Comprobar(raiz, "no-es-version"); err == nil {
		t.Fatal("una publicada ilegible no debe pasar en silencio")
	}
}

func TestFijarVersionSoloConAutorizacionExpresa(t *testing.T) {
	raiz := arbol(t, "1.2.0")
	if err := Fijar(raiz, "1.3.0", "", ""); err == nil {
		t.Fatal("sin autorización no se cambia la versión")
	}
	if err := Fijar(raiz, "1.3.0", "1.4.0", ""); err == nil {
		t.Fatal("la autorización debe coincidir con la versión pedida")
	}
	if err := Fijar(raiz, "1.3", "1.3", ""); err == nil {
		t.Fatal("la versión debe ser SemVer")
	}
	if err := Fijar(raiz, "1.2.0", "1.2.0", "1.2.0"); err == nil || !esDecisionHumana(err) {
		t.Fatalf("no se fija la ya publicada: %v", err)
	}
	for _, f := range []string{"main.go", "CHANGELOG.md"} {
		b, _ := os.ReadFile(filepath.Join(raiz, f))
		if strings.Contains(string(b), "1.3.0") {
			t.Fatalf("%s cambió sin autorización", f)
		}
	}
	if err := Fijar(raiz, "1.3.0-beta.1", "1.3.0-beta.1", ""); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"build/config.yml", "build/windows/info.json", "main.go", "cmd/diagramas-cli/main.go", "frontend/package.json"} {
		b, _ := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(f)))
		if !strings.Contains(string(b), "1.3.0-beta.1") || strings.Contains(string(b), "1.2.0") {
			t.Errorf("%s: %s", f, b)
		}
	}
	// El CHANGELOG no se inventa: lo escribe una persona. Por eso la
	// comprobación avisa hasta que exista la sección.
	if err := Comprobar(raiz, ""); err == nil || !strings.Contains(err.Error(), "CHANGELOG.md") {
		t.Fatalf("falta la sección de novedades: %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(raiz, "build/config.yml"))
	if !strings.Contains(string(b), "# versión") {
		t.Fatalf("se perdió el comentario: %s", b)
	}
}
