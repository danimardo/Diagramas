package cli

import (
	"errors"
	"strings"
	"testing"
)

// T004 · RF-047, CA-047: orden de las seis fuentes y variables de entorno
// sin efecto.
func TestPrecedenciaSeisFuentes(t *testing.T) {
	f := Fuentes{
		CLI:             map[string]string{"theme": "cli"},
		Perfil:          map[string]string{"theme": "perfil"},
		Complemento:     map[string]string{"theme": "complemento"},
		Proyecto:        map[string]string{"theme": "proyecto"},
		Local:           map[string]string{"theme": "local"},
		Predeterminados: map[string]string{"theme": "predeterminado"},
		UsarLocal:       true,
	}
	esperado := []struct{ valor, origen string }{
		{"cli", "cli"}, {"perfil", "perfil"}, {"complemento", "complemento"},
		{"proyecto", "proyecto"}, {"local", "local"}, {"predeterminado", "predeterminado"},
	}
	for i, e := range esperado {
		v, o, ok := f.Resolver("theme")
		if !ok || v != e.valor || string(o) != e.origen {
			t.Fatalf("paso %d: %q desde %q (%v), quiero %q desde %q", i, v, o, ok, e.valor, e.origen)
		}
		// Se retira la fuente ganadora.
		switch i {
		case 0:
			f.CLI = nil
		case 1:
			f.Perfil = nil
		case 2:
			f.Complemento = nil
		case 3:
			f.Proyecto = nil
		case 4:
			f.Local = nil
		}
	}
	f.Predeterminados = nil
	if _, _, ok := f.Resolver("theme"); ok {
		t.Fatal("sin ninguna fuente no hay valor")
	}
}

// Los ajustes locales solo cuentan con --use-local-settings.
func TestAjustesLocalesSoloSiSePide(t *testing.T) {
	f := Fuentes{Local: map[string]string{"theme": "local"}, Predeterminados: map[string]string{"theme": "pred"}}
	if v, o, _ := f.Resolver("theme"); v != "pred" || o != OrigenPredeterminado {
		t.Fatalf("sin --use-local-settings: %q %q", v, o)
	}
	f.UsarLocal = true
	if v, o, _ := f.Resolver("theme"); v != "local" || o != OrigenLocal {
		t.Fatalf("con --use-local-settings: %q %q", v, o)
	}
}

func TestVariablesDeEntornoNoInfluyen(t *testing.T) {
	for _, n := range []string{"theme", "THEME", "DIAGRAMAS_THEME", "DIAGRAMAS_CLI_THEME", "DIAGRAMAS_OUT", "out", "OUT"} {
		t.Setenv(n, "desde-el-entorno")
	}
	f := Fuentes{Predeterminados: map[string]string{"theme": "claro"}}
	if v, o, _ := f.Resolver("theme"); v != "claro" || o != OrigenPredeterminado {
		t.Fatalf("el entorno cambió el valor: %q desde %q", v, o)
	}
	inv, err := Analizar([]string{"export", "a.dbml", "--out", "o"})
	if err != nil {
		t.Fatal(err)
	}
	if got := inv.Opciones.Texto("out"); got != "o" {
		t.Fatalf("--out leyó el entorno: %q", got)
	}
	if got := FuentesDe(inv).CLI["theme"]; got != "" {
		t.Fatalf("la fuente CLI tomó el tema del entorno: %q", got)
	}
}

func TestFuentesDeLaInvocacion(t *testing.T) {
	inv, err := Analizar([]string{"export", "a.dbml", "--out", "o", "--theme", "oscuro", "--include-source", "--include", "a", "--include", "b"})
	if err != nil {
		t.Fatal(err)
	}
	f := FuentesDe(inv)
	if f.CLI["theme"] != "oscuro" || f.CLI["include-source"] != "true" || f.CLI["include"] != "a\nb" {
		t.Fatalf("CLI: %v", f.CLI)
	}
	if f.UsarLocal {
		t.Fatal("sin --use-local-settings")
	}
	origenes := f.Origenes([]string{"theme", "dpi"})
	if origenes["theme"] != OrigenCLI || origenes["dpi"] != "" {
		t.Fatalf("origenes %v", origenes)
	}
}

// CA-PERFIL-01 y RF-087: un parámetro ordinario no puede incluir la fuente
// que el perfil excluye; el error no revela contenido.
func TestExclusionDelPerfilPrevalece(t *testing.T) {
	f := Fuentes{
		CLI:       map[string]string{"include-source": "true", "theme": "oscuro"},
		Perfil:    map[string]string{"theme": "claro"},
		Excluidas: []string{"include-source"},
	}
	_, _, err := f.ResolverOrdinaria("include-source")
	var uso *ErrUso
	if !errors.As(err, &uso) || !strings.Contains(err.Error(), "include-source") {
		t.Fatalf("debía informar del conflicto: %v", err)
	}
	if CodigoDeError(err) != 2 {
		t.Fatalf("código %d", CodigoDeError(err))
	}
	// Un parámetro ordinario sí cambia el tema.
	if v, _, err := f.ResolverOrdinaria("theme"); err != nil || v != "oscuro" {
		t.Fatalf("tema %q %v", v, err)
	}
	// Sin pedir la fuente no hay conflicto y queda excluida.
	f.CLI = map[string]string{}
	if v, _, err := f.ResolverOrdinaria("include-source"); err != nil || v != "false" {
		t.Fatalf("sin pedirla: %q %v", v, err)
	}
}
