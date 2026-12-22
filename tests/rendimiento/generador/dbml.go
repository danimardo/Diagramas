package generador

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

var tiposDBML = []string{"integer", "varchar(120)", "timestamp", "decimal(10,2)", "boolean", "text"}

func dbml(t Tamanos, rng *rand.Rand) ([]byte, error) {
	if t.Tablas <= 0 || t.Relaciones < 0 || t.Columnas < t.Tablas {
		return nil, invalido("dbml con %d tablas, %d columnas y %d relaciones", t.Tablas, t.Columnas, t.Relaciones)
	}
	if t.Relaciones > t.Tablas*(t.Tablas-1) {
		return nil, invalido("dbml admite como máximo %d relaciones distintas con %d tablas", t.Tablas*(t.Tablas-1), t.Tablas)
	}
	// Columnas por tabla: reparto uniforme, el resto a las primeras tablas.
	cols := make([]int, t.Tablas)
	for i := range cols {
		cols[i] = t.Columnas / t.Tablas
		if i < t.Columnas%t.Tablas {
			cols[i]++
		}
	}
	var b strings.Builder
	for i := range t.Tablas {
		fmt.Fprintf(&b, "Table tabla_%05d {\n  id integer [pk]\n", i)
		for c := 1; c < cols[i]; c++ {
			fmt.Fprintf(&b, "  col_%03d %s\n", c, tiposDBML[rng.IntN(len(tiposDBML))])
		}
		b.WriteString("}\n")
	}
	for _, p := range paresDistintos(rng, t.Tablas, t.Relaciones) {
		// El origen usa una columna propia distinta de la clave si existe.
		col := "id"
		if cols[p[0]] > 1 {
			col = fmt.Sprintf("col_%03d", 1+rng.IntN(cols[p[0]]-1))
		}
		fmt.Fprintf(&b, "Ref: tabla_%05d.%s > tabla_%05d.id\n", p[0], col, p[1])
	}
	return []byte(b.String()), nil
}
