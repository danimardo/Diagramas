package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/credentials"
)

// 016 T033: `Diagramas.exe --desinstalar` con las opciones que elige el
// desinstalador NSIS.
func entornoDesinstalar(t *testing.T) (entorno, string) {
	t.Helper()
	raiz := t.TempDir()
	datos := filepath.Join(raiz, "Roaming", "Diagramas")
	reg := filepath.Join(raiz, "Local", "Diagramas", "Registros")
	for _, d := range []string{datos, reg} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{filepath.Join(datos, "preferencias.db"), filepath.Join(reg, "a.log")} {
		if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return entorno{rutas: rutas{Datos: datos, Registros: reg}, credenciales: credentials.NuevaMemoria()}, raiz
}

func TestDesinstalarSoloBorraConConfirmacionYLoElegido(t *testing.T) {
	env, _ := entornoDesinstalar(t)
	var o, e bytes.Buffer
	if c := desinstalar([]string{"--borrar=preferencias,registros"}, env, &o, &e); c != 2 {
		t.Fatalf("sin --confirmar: %d %s", c, e.String())
	}
	if _, err := os.Stat(filepath.Join(env.rutas.Datos, "preferencias.db")); err != nil {
		t.Fatal("sin confirmar no debe borrarse nada")
	}
	for _, args := range [][]string{{"--confirmar"}, {"--borrar=nada", "--confirmar"}, {"--borrar=preferencias", "--inventada", "--confirmar"}} {
		if c := desinstalar(args, env, &o, &e); c != 2 {
			t.Fatalf("%v: %d", args, c)
		}
	}
	o.Reset()
	if c := desinstalar([]string{"--borrar=preferencias", "--confirmar"}, env, &o, &e); c != 0 {
		t.Fatalf("%d %s", c, e.String())
	}
	var inf struct{ Borrado []string }
	if err := json.Unmarshal(o.Bytes(), &inf); err != nil || len(inf.Borrado) != 1 || inf.Borrado[0] != "preferencias" {
		t.Fatalf("%s %v", o.String(), err)
	}
	if _, err := os.Stat(filepath.Join(env.rutas.Datos, "preferencias.db")); err == nil {
		t.Fatal("preferencias debía borrarse")
	}
	if _, err := os.Stat(filepath.Join(env.rutas.Registros, "a.log")); err != nil {
		t.Fatal("los registros no se eligieron")
	}
}
