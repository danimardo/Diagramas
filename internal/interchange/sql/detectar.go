package sql

import "regexp"

// marca sintáctica de un dialecto y su peso.
type marca struct {
	re   *regexp.Regexp
	peso int
}

var (
	marcasPostgres = []marca{
		{regexp.MustCompile(`\$[A-Za-z_]*\$`), 2},
		{regexp.MustCompile(`(?i)\b(big)?serial\b`), 1},
		{regexp.MustCompile(`::[A-Za-z]`), 1},
		{regexp.MustCompile(`(?i)\bplpgsql\b`), 2},
		{regexp.MustCompile(`(?i)generated\s+(always|by\s+default)\s+as\s+identity`), 2},
		{regexp.MustCompile(`(?i)\b(jsonb|bytea|timestamptz)\b`), 1},
	}
	marcasSQLServer = []marca{
		{regexp.MustCompile(`(?im)^\s*GO\s*$`), 2},
		{regexp.MustCompile(`\[[A-Za-z_][^\]\n]*\]`), 1},
		{regexp.MustCompile(`(?i)\bnvarchar\b`), 1},
		{regexp.MustCompile(`(?i)\bidentity\s*\(`), 2},
		{regexp.MustCompile(`(?i)\b(non)?clustered\b`), 1},
		{regexp.MustCompile(`\bN'`), 1},
	}
	marcasMySQL = []marca{
		{regexp.MustCompile("`"), 1},
		{regexp.MustCompile(`(?i)\bauto_increment\b`), 2},
		{regexp.MustCompile(`(?i)\bengine\s*=`), 2},
		{regexp.MustCompile(`(?i)\bdefault\s+charset\b`), 1},
		{regexp.MustCompile(`(?i)\bunsigned\b`), 1},
		{regexp.MustCompile(`(?im)^\s*delimiter\s+\S+\s*$`), 2},
	}
	marcasMariaDB = []marca{
		{regexp.MustCompile(`(?i)create\s+or\s+replace\s+table`), 2},
		{regexp.MustCompile(`(?i)\bengine\s*=\s*aria\b`), 2},
		{regexp.MustCompile(`(?i)create\s+sequence\b`), 1},
		{regexp.MustCompile(`/\*M!`), 2},
	}
	marcasSQLite = []marca{
		{regexp.MustCompile(`(?i)\bautoincrement\b`), 2},
		{regexp.MustCompile(`(?i)without\s+rowid`), 2},
		{regexp.MustCompile(`(?i)\bpragma\b`), 2},
		{regexp.MustCompile(`(?i)\binteger\s+primary\s+key\b`), 1},
	}
)

func puntuar(texto string, ms []marca) int {
	n := 0
	for _, m := range ms {
		if m.re.MatchString(texto) {
			n += m.peso
		}
	}
	return n
}

// Detectar devuelve el dialecto por marcas sintácticas o, si es ambiguo, ""
// y los candidatos empatados en el orden de Dialectos (sin marcas, todos).
// Sin marcas propias de MariaDB, la familia MySQL se detecta como MySQL:
// MariaDB se analiza igual (D-011-3). Decidido por delegación (20-12-2026).
func Detectar(texto string) (Dialecto, []Dialecto) {
	if len(texto) > MaxBytesPorOmision {
		texto = texto[:MaxBytesPorOmision]
	}
	familia := puntuar(texto, marcasMySQL)
	propias := puntuar(texto, marcasMariaDB)
	puntos := map[Dialecto]int{
		PostgreSQL: puntuar(texto, marcasPostgres),
		SQLServer:  puntuar(texto, marcasSQLServer),
		MySQL:      familia,
		SQLite:     puntuar(texto, marcasSQLite),
	}
	if propias > 0 {
		puntos[MariaDB] = familia + propias
		puntos[MySQL] = 0
	}
	mejor := 0
	for _, p := range puntos {
		mejor = max(mejor, p)
	}
	if mejor == 0 {
		return "", append([]Dialecto(nil), Dialectos...)
	}
	var empatados []Dialecto
	for _, d := range Dialectos {
		if puntos[d] == mejor {
			empatados = append(empatados, d)
		}
	}
	if len(empatados) == 1 {
		return empatados[0], empatados
	}
	return "", empatados
}
