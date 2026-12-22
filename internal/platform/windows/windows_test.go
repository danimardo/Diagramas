//go:build windows

package windows

import (
	"regexp"
	"testing"
)

func TestRutasDesdeEntorno(t *testing.T) {
	env := map[string]string{
		"APPDATA":      `C:\Users\ana\AppData\Roaming`,
		"LOCALAPPDATA": `C:\Users\ana\AppData\Local`,
	}
	r, err := RutasDesde(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if r.Datos != `C:\Users\ana\AppData\Roaming\Diagramas` {
		t.Fatalf("datos %q", r.Datos)
	}
	if r.Registros != `C:\Users\ana\AppData\Local\Diagramas\Registros` {
		t.Fatalf("registros %q", r.Registros)
	}
	if r.Preferencias != `C:\Users\ana\AppData\Roaming\Diagramas\preferencias.db` {
		t.Fatalf("preferencias %q", r.Preferencias)
	}
}

func TestRutasSinEntorno(t *testing.T) {
	if _, err := RutasDesde(func(string) string { return "" }); err == nil {
		t.Fatal("sin APPDATA debe fallar")
	}
	if _, err := RutasDesde(func(k string) string { return "relativo" }); err == nil {
		t.Fatal("una ruta relativa debe rechazarse")
	}
}

func TestIdiomaDelSistema(t *testing.T) {
	idioma := IdiomaSistema()
	if !regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]+)*$`).MatchString(idioma) {
		t.Fatalf("etiqueta de idioma no válida: %q", idioma)
	}
}

func TestAparienciaDelSistema(t *testing.T) {
	a := AparienciaSistema()
	_ = a.Oscuro
	_ = a.Transparencia
	_ = a.MovimientoReducido
}
