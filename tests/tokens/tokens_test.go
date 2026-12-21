// Package tokens comprueba que los colores de lienzo de cada tema coinciden
// entre los tokens CSS del sistema de diseño, el tokens.json derivado y la
// copia que internal/styles incrusta (005 T017, R1-23).
package tokens_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"diagramas/internal/styles"
)

const (
	rutaCSS   = "../../frontend/src/design-system/tokens/tokens.css"
	rutaJSON  = "../../frontend/src/design-system/tokens.json"
	rutaCopia = "../../internal/styles/tokens.json"
)

var reDeclaracion = regexp.MustCompile(`(--(?:canvas|canvas-grid|canvas-relation|cat-[0-7]|cat-text)):\s*(#[0-9A-Fa-f]{6})\s*;`)

// bloque devuelve el texto de la regla CSS que empieza en selector.
func bloque(t *testing.T, css, selector string) string {
	t.Helper()
	i := strings.Index(css, selector+" {")
	if i < 0 {
		t.Fatalf("no hay el selector %q en tokens.css", selector)
	}
	resto := css[i:]
	cuerpo, _, cierra := strings.Cut(resto, "\n}")
	if !cierra {
		t.Fatalf("el selector %q no se cierra", selector)
	}
	return cuerpo
}

func declaraciones(t *testing.T, css, selector string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range reDeclaracion.FindAllStringSubmatch(bloque(t, css, selector), -1) {
		out[m[1]] = strings.ToUpper(m[2])
	}
	return out
}

func TestTokensJSONCoincideConElCSS(t *testing.T) {
	css, err := os.ReadFile(filepath.FromSlash(rutaCSS))
	if err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(filepath.FromSlash(rutaJSON))
	if err != nil {
		t.Fatalf("falta tokens.json (genere con tests/tokens/generar.mjs): %v", err)
	}
	var doc styles.Tokens
	if err := json.Unmarshal(crudo, &doc); err != nil {
		t.Fatal(err)
	}
	temas := map[string]string{"claro": ":root", "oscuro": `:root[data-theme="dark"]`}
	for nombre, selector := range temas {
		d := declaraciones(t, string(css), selector)
		tema, ok := doc.Temas[nombre]
		if !ok {
			t.Fatalf("tokens.json no tiene el tema %q", nombre)
		}
		if tema.Lienzo != d["--canvas"] || tema.Rejilla != d["--canvas-grid"] || tema.Relacion != d["--canvas-relation"] || tema.TextoCategoria != d["--cat-text"] {
			t.Errorf("tema %s: tokens.json %+v no coincide con el CSS %v", nombre, tema, d)
		}
		if len(tema.Categorias) != 8 {
			t.Fatalf("tema %s: %d categorías, se esperaban 8", nombre, len(tema.Categorias))
		}
		for i, c := range tema.Categorias {
			if want := d["--cat-"+string(rune('0'+i))]; c != want {
				t.Errorf("tema %s: categoría %d es %s y el CSS dice %s", nombre, i, c, want)
			}
		}
	}
}

func TestLaCopiaIncrustadaEsIgualAlOriginal(t *testing.T) {
	a, err := os.ReadFile(filepath.FromSlash(rutaJSON))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.FromSlash(rutaCopia))
	if err != nil {
		t.Fatalf("falta la copia incrustada: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("internal/styles/tokens.json difiere de frontend/src/design-system/tokens.json: regenere con tests/tokens/generar.mjs")
	}
}

func TestStylesUsaLosTokensIncrustados(t *testing.T) {
	d, err := styles.CargarTokens()
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Temas["claro"].Lienzo; got != "#FAF9F7" {
		t.Errorf("lienzo claro = %s", got)
	}
	if got := d.Temas["oscuro"].Lienzo; got != "#15171A" {
		t.Errorf("lienzo oscuro = %s", got)
	}
	// Un color libre sin contraste sigue rechazándose con los valores incrustados.
	err = styles.ValidarAjuste(styles.Ajuste{Propiedad: "relleno", Valor: "#F0EFEC"})
	if err == nil {
		t.Fatal("se esperaba rechazo por contraste")
	}
}

func TestTokensDeCategoriaCumplenElContraste(t *testing.T) {
	d, err := styles.CargarTokens()
	if err != nil {
		t.Fatal(err)
	}
	for nombre, tema := range d.Temas {
		for i, c := range tema.Categorias {
			r, err := styles.Contraste(c, tema.Lienzo)
			if err != nil || r < styles.ContrasteMinimo {
				t.Errorf("tema %s categoría %d (%s): contraste %.2f sobre el lienzo (mínimo 3), error %v", nombre, i, c, r, err)
			}
		}
	}
}
