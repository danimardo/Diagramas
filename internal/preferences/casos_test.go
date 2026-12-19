package preferences

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// casoCambio es una fila de tests/validation/casos-001.json (T033, VAL-001).
type casoCambio struct {
	Nombre       string `json:"nombre"`
	Clave        string `json:"clave"`
	Valor        string `json:"valor"`
	RepetirClave int    `json:"repetirClave"`
	RepetirValor int    `json:"repetirValor"`
	Codigo       string `json:"codigo"`
}

// TestCasosCompartidos aplica a Validar los mismos casos que usa Zod en el
// frontend. Si una regla cambia en un lado, la otra prueba lo detecta.
func TestCasosCompartidos(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("..", "..", "tests", "validation", "casos-001.json"))
	if err != nil {
		t.Fatal(err)
	}
	var archivo struct {
		CambioPreferencia []casoCambio `json:"cambioPreferencia"`
	}
	if err := json.Unmarshal(datos, &archivo); err != nil {
		t.Fatal(err)
	}
	if len(archivo.CambioPreferencia) == 0 {
		t.Fatal("sin casos")
	}
	for _, c := range archivo.CambioPreferencia {
		t.Run(c.Nombre, func(t *testing.T) {
			clave, valor := c.Clave, c.Valor
			if c.RepetirClave > 0 {
				clave = strings.Repeat("a", c.RepetirClave)
			}
			if c.RepetirValor > 0 {
				valor = strings.Repeat("a", c.RepetirValor)
			}
			err := Validar(clave, valor)
			if c.Codigo == "" {
				if err != nil {
					t.Fatalf("se esperaba válido, se obtuvo %v", err)
				}
				return
			}
			var ve *validation.Error
			if !errors.As(err, &ve) || ve.Codigo != c.Codigo {
				t.Fatalf("se esperaba %s, se obtuvo %v", c.Codigo, err)
			}
		})
	}
}
