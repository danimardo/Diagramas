package migrations

// 015 T002 · Corrección conservadora: si el rango del tipo de destino es
// menor que el del origen, la persona debe decidir (hay una fila con pérdida
// para los valores fuera del rango). Falla si un par queda como «equivalente»
// sin condición ocultando una posible pérdida.

import (
	"encoding/csv"
	"os"
	"strconv"
	"strings"
	"testing"
)

func leerTodo(t *testing.T, nombre string) [][]string {
	t.Helper()
	f, err := os.Open("../../data/equivalencias/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return filas[1:]
}

func rangoDe(atributos string) (lo, hi float64, ok bool) {
	var l, h string
	for kv := range strings.SplitSeq(atributos, ";") {
		k, v, _ := strings.Cut(strings.TrimSpace(kv), "=")
		switch k {
		case "lo":
			l = v
		case "hi":
			h = v
		}
	}
	a, e1 := strconv.ParseFloat(l, 64)
	b, e2 := strconv.ParseFloat(h, 64)
	return a, b, e1 == nil && e2 == nil
}

func TestRangoMenorDelDestinoNuncaEsEquivalenteSinCondicionNiPerdida(t *testing.T) {
	rangos := map[string][2]float64{}
	for _, f := range leerTodo(t, "tipos.csv") {
		if lo, hi, ok := rangoDe(f[4]); ok {
			rangos[f[0]+"|"+f[1]] = [2]float64{lo, hi}
		}
	}
	type clave struct{ o, d, t, td string }
	hayPerdida := map[clave]bool{}
	for _, f := range leerTodo(t, "pares.csv") {
		k := clave{f[0], f[1], f[2], f[3]}
		if f[5] == "con-perdida" || f[5] == "sin-correspondencia" {
			hayPerdida[k] = true
		} else if !hayPerdida[k] {
			hayPerdida[k] = false
		}
	}
	comprobados := 0
	for k, p := range hayPerdida {
		src, ok1 := rangos[k.o+"|"+k.t]
		dst, ok2 := rangos[k.d+"|"+k.td]
		if !ok1 || !ok2 {
			continue
		}
		comprobados++
		if (dst[0] > src[0] || dst[1] < src[1]) && !p {
			t.Errorf("%s → %s: %s → %s tiene rango menor (%v frente a %v) y ninguna fila con pérdida", k.o, k.d, k.t, k.td, dst, src)
		}
	}
	if comprobados < 20 {
		t.Fatalf("la comprobación apenas cubre pares (%d)", comprobados)
	}
}
