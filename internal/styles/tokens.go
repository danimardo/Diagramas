package styles

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// tokensJSON es la copia de frontend/src/design-system/tokens.json con los
// colores de lienzo de cada tema (T017). tests/tokens/generar.mjs la genera
// desde los tokens CSS y tests/tokens comprueba que coinciden.
//
//go:embed tokens.json
var tokensJSON []byte

// TemaTokens son los colores de lienzo de un tema.
type TemaTokens struct {
	Lienzo         string   `json:"lienzo"`
	Rejilla        string   `json:"rejilla"`
	Relacion       string   `json:"relacion"`
	Categorias     []string `json:"categorias"`
	TextoCategoria string   `json:"textoCategoria"`
}

// Tokens es el contenido de tokens.json.
type Tokens struct {
	Version int                   `json:"version"`
	Temas   map[string]TemaTokens `json:"temas"`
}

var errTokens = errors.New("styles: tokens.json incrustado no válido")

var cargaTokens = sync.OnceValues(func() (Tokens, error) {
	var t Tokens
	if err := json.Unmarshal(tokensJSON, &t); err != nil {
		return Tokens{}, fmt.Errorf("%w: %w", errTokens, err)
	}
	for nombre, tema := range t.Temas {
		if _, ok := parsearColor(tema.Lienzo); !ok || len(tema.Categorias) == 0 {
			return Tokens{}, fmt.Errorf("%w: tema %s", errTokens, nombre)
		}
	}
	if len(t.Temas) == 0 {
		return Tokens{}, errTokens
	}
	return t, nil
})

// CargarTokens devuelve los tokens incrustados.
func CargarTokens() (Tokens, error) { return cargaTokens() }

// Contraste devuelve la relación de contraste WCAG entre dos colores #RRGGBB
// o #RGB.
func Contraste(a, b string) (float64, error) {
	ca, ok := parsearColor(a)
	cb, okb := parsearColor(b)
	if !ok || !okb {
		return 0, errors.New("styles: color no válido")
	}
	return relacion(ca, cb), nil
}
