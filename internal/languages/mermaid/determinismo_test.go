package mermaid

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/engines/js"
)

// T015 · Las tablas de métricas se fijan con su hash (fuentes/README.md):
// regenerarlas sin actualizar el registro hace fallar la prueba.
func TestTablasDeMetricasFijadas(t *testing.T) {
	fijadas := map[string]string{
		"inter.json":          "174a68371d6069f4553c3b49aa6b645113944752743135217d9555f44c3a3e93",
		"jetbrains-mono.json": "7bcb5da8b46b91feaba15a600a3223fbe401a4ded742195e2564f34de166c664",
	}
	for nombre, hash := range fijadas {
		datos, err := os.ReadFile(filepath.Join("fuentes", nombre))
		if err != nil {
			t.Fatal(err)
		}
		// Git puede convertir los finales de línea en Windows: el hash se
		// calcula sobre LF, como se generó.
		datos = []byte(strings.ReplaceAll(string(datos), "\r\n", "\n"))
		suma := sha256.Sum256(datos)
		if got := hex.EncodeToString(suma[:]); got != hash {
			t.Errorf("%s: SHA-256 %s, fijado %s", nombre, got, hash)
		}
	}
}

// T008 · RF-103: el mismo corpus produce el mismo SVG en dos perfiles: dos
// procesos Node independientes, con distinto tope de memoria y orden de
// trabajo inverso, sin estado compartido entre operaciones.
func TestSVGIdenticoEnDosPerfiles(t *testing.T) {
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "..", "..", "tests", "corpus", "mermaid", "familias")
	archivos, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var fuentes []string
	for _, a := range archivos {
		fuentes = append(fuentes, corpus(t, "familias", a.Name()))
	}
	perfil := func(memoria int, orden []string) map[string]string {
		anf := js.Nuevo(js.Opciones{Node: node, MemoriaMB: memoria})
		t.Cleanup(func() { _ = anf.Cerrar() })
		an, err := NuevoAnalizador(anf)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, f := range orden {
			dib, ds, err := an.Dibujar(context.Background(), f)
			if err != nil || dib == nil {
				t.Fatalf("%.30q: %v %v", f, err, codigos(ds))
			}
			out[f] = dib.SVG
		}
		return out
	}
	a := perfil(512, fuentes)
	inverso := slices.Clone(fuentes)
	slices.Reverse(inverso)
	b := perfil(1024, inverso)
	for _, f := range fuentes {
		if a[f] != b[f] {
			t.Errorf("SVG distinto entre perfiles para %.30q", f)
		}
		if strings.Contains(a[f], "<foreignObject") {
			t.Errorf("SVG con foreignObject para %.30q", f)
		}
	}
}
