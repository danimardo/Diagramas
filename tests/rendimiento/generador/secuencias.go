package generador

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

var tiposFragmento = []string{"alt", "loop", "opt"}

// secuencias genera un diagrama de secuencia de Mermaid con fragmentos
// planos (sin anidar): cada fragmento envuelve el primer tramo de su bloque
// de mensajes.
func secuencias(t Tamanos, rng *rand.Rand) ([]byte, error) {
	if t.Participantes < 2 || t.Mensajes < 1 || t.Fragmentos < 0 || t.Fragmentos > t.Mensajes {
		return nil, invalido("secuencias con %d participantes, %d mensajes y %d fragmentos", t.Participantes, t.Mensajes, t.Fragmentos)
	}
	var b strings.Builder
	b.WriteString("sequenceDiagram\n")
	for i := range t.Participantes {
		fmt.Fprintf(&b, "  participant P%03d\n", i)
	}
	// Bloque k = mensajes [k*M/F, (k+1)*M/F); el fragmento cubre su primera mitad (al menos uno).
	abre := map[int]int{}    // mensaje donde abre → tipo
	cierra := map[int]bool{} // mensaje tras el cual cierra
	for k := range t.Fragmentos {
		ini := k * t.Mensajes / t.Fragmentos
		fin := (k + 1) * t.Mensajes / t.Fragmentos
		largo := max(1, (fin-ini)/2)
		abre[ini] = rng.IntN(len(tiposFragmento))
		cierra[ini+largo-1] = true
	}
	for m := range t.Mensajes {
		sangria := "  "
		if tipo, ok := abre[m]; ok {
			fmt.Fprintf(&b, "  %s condicion %d\n", tiposFragmento[tipo], m)
		}
		if _, dentro := abre[m]; dentro || fragmentoAbierto(abre, cierra, m) {
			sangria = "    "
		}
		o := rng.IntN(t.Participantes)
		d := rng.IntN(t.Participantes - 1)
		if d >= o {
			d++
		}
		fmt.Fprintf(&b, "%sP%03d->>P%03d: mensaje %d\n", sangria, o, d, m)
		if cierra[m] {
			b.WriteString("  end\n")
		}
	}
	return []byte(b.String()), nil
}

// fragmentoAbierto indica si el mensaje m queda dentro de un fragmento ya
// abierto (abierto en un mensaje anterior y aún sin cerrar).
func fragmentoAbierto(abre map[int]int, cierra map[int]bool, m int) bool {
	for i := m - 1; i >= 0; i-- {
		if cierra[i] {
			return false
		}
		if _, ok := abre[i]; ok {
			return true
		}
	}
	return false
}
