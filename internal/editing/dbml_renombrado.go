package editing

import (
	"context"
	"regexp"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/text"
)

// Renombrado de tablas DBML (RF-049, R-004). La identidad de una tabla es
// esquema.nombre: en el ámbito del proyecto, una tabla con la misma clave
// en otro documento DBML es la misma tabla (decidido por delegación); una
// con el mismo nombre en otro esquema es un homónimo.

var _ Renombrador = (*EditorDBML)(nil)

var (
	reIdentSimpleDBML = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// reRutaDBML: [esquema.]tabla.(columna | (columnas)) dentro de un extremo.
	reRutaDBML = regexp.MustCompile(`(?:(` + identDBML + `)\s*\.\s*)?(` + identDBML + `)\s*\.\s*(?:\(|` + identDBML + `)`)
)

func claveTabla(t *dbml.Tabla) string { return t.Esquema + "." + t.Nombre }

// SimboloDe identifica la tabla; otros elementos no se renombran con
// referencias (se usan las operaciones de la matriz).
func (e *EditorDBML) SimboloDe(ctx context.Context, f languages.Fuente, id diagrams.ID) (Simbolo, error) {
	if e.an == nil {
		return Simbolo{}, noAdmitida(MotivoSinEditor)
	}
	m, _, err := e.an.Analizar(ctx, f.Texto)
	if err != nil {
		return Simbolo{}, err
	}
	if m == nil {
		return Simbolo{}, noAdmitida(MotivoFuenteConErrores)
	}
	t, ok := m.Tabla(id)
	if !ok {
		return Simbolo{}, noAdmitida("renombrado-solo-tablas")
	}
	return Simbolo{Lenguaje: diagrams.LenguajeDBML, Tipo: "tabla", Nombre: t.Nombre, Clave: claveTabla(t)}, nil
}

func esquemaDe(s Simbolo) string {
	esq, _, _ := strings.Cut(s.Clave, ".")
	return esq
}

// Existe indica si la fuente define ya esquema.nombre.
func (e *EditorDBML) Existe(ctx context.Context, f languages.Fuente, s Simbolo, nombre string) (bool, error) {
	m, _, err := e.an.Analizar(ctx, f.Texto)
	if err != nil || m == nil {
		return false, err
	}
	_, ok := m.Tabla(dbml.IDTabla(esquemaDe(s), nombre))
	return ok, nil
}

// Sustituto conserva las comillas del original.
func (*EditorDBML) Sustituto(_ Simbolo, original, nombre string) string {
	if strings.HasPrefix(original, `"`) || !reIdentSimpleDBML.MatchString(nombre) {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(nombre) + `"`
	}
	return nombre
}

// Verificar exige que una fuente que compilaba siga compilando sin errores
// nuevos: una referencia rota no se aplica.
func (e *EditorDBML) Verificar(ctx context.Context, antes Documento, despues string) error {
	m0, d0, err := e.an.Analizar(ctx, antes.Texto)
	if err != nil {
		return err
	}
	m1, d1, err := e.an.Analizar(ctx, despues)
	if err != nil {
		return err
	}
	if m0 != nil && m1 == nil || !sinErroresNuevos(d0, d1) {
		return verificacionFallida("fuente-no-valida")
	}
	return nil
}

// zonasTextoDBML devuelve los comentarios y cadenas (no los identificadores
// entre comillas dobles) en bytes.
func zonasTextoDBML(f string) [][2]int {
	var out [][2]int
	for i := 0; i < len(f); i++ {
		fin := -1
		switch {
		case strings.HasPrefix(f[i:], "//"):
			fin = strings.IndexByte(f[i:], '\n')
			if fin < 0 {
				fin = len(f) - i
			}
		case strings.HasPrefix(f[i:], "/*"):
			if j := strings.Index(f[i+2:], "*/"); j >= 0 {
				fin = j + 4
			} else {
				fin = len(f) - i
			}
		case strings.HasPrefix(f[i:], "'''"):
			if j := strings.Index(f[i+3:], "'''"); j >= 0 {
				fin = j + 6
			} else {
				fin = len(f) - i
			}
		case f[i] == '\'' || f[i] == '`':
			j := i + 1
			for j < len(f) && f[j] != f[i] && f[j] != '\n' {
				if f[j] == '\\' {
					j++
				}
				j++
			}
			fin = min(j+1, len(f)) - i
		case f[i] == '"':
			j := i + 1
			for j < len(f) && f[j] != '"' && f[j] != '\n' {
				if f[j] == '\\' {
					j++
				}
				j++
			}
			i = j
			continue
		}
		if fin >= 0 {
			out = append(out, [2]int{i, i + fin})
			i += fin - 1
		}
	}
	return out
}

func dentro(zs [][2]int, i, j int) bool {
	for _, z := range zs {
		if z[0] <= i && j <= z[1] {
			return true
		}
	}
	return false
}

// tokenCabecera devuelve el tramo en bytes del nombre en la cabecera.
func tokenCabecera(f string, t *dbml.Tabla) (int, int, bool) {
	i, err1 := text.BytesDesdeUTF16(f, t.Rango.Desde)
	j, err2 := text.BytesDesdeUTF16(f, t.Rango.Hasta)
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	loc := reCabeceraDBM.FindStringSubmatchIndex(f[i:j])
	if loc == nil {
		return 0, 0, false
	}
	if loc[4] >= 0 {
		return i + loc[4], i + loc[5], true
	}
	return i + loc[2], i + loc[3], true
}

// Ocurrencias clasifica las apariciones del nombre: definiciones y
// referencias resueltas a la tabla (inequívocas), homónimos de otro esquema
// y otros símbolos (ambiguas) y comentarios o cadenas (texto libre). Una
// fuente que no compila solo tiene ambiguas.
func (e *EditorDBML) Ocurrencias(ctx context.Context, f languages.Fuente, s Simbolo) ([]Ocurrencia, error) {
	m, _, err := e.an.Analizar(ctx, f.Texto)
	if err != nil {
		return nil, err
	}
	t := f.Texto
	var out []Ocurrencia
	if m == nil {
		for _, w := range palabras(t, s.Nombre) {
			out = append(out, ocurrenciaEn(t, w[0], w[1], Ambigua, MotivoFuenteConErrores))
		}
		return out, nil
	}
	tomados := map[[2]int]bool{}
	clasificar := func(tb *dbml.Tabla) (ClaseOcurrencia, string) {
		if claveTabla(tb) == s.Clave {
			return Inequivoca, ""
		}
		return Ambigua, MotivoHomonimo
	}
	for i := range m.Tablas {
		tb := &m.Tablas[i]
		if tb.Nombre != s.Nombre {
			continue
		}
		if a, b, ok := tokenCabecera(t, tb); ok && !tomados[[2]int{a, b}] {
			tomados[[2]int{a, b}] = true
			c, mot := clasificar(tb)
			out = append(out, ocurrenciaEn(t, a, b, c, mot))
		}
	}
	for _, r := range m.Relaciones {
		for _, x := range []dbml.Extremo{r.Origen, r.Destino} {
			tb, ok := m.Tabla(x.Tabla)
			if !ok || x.Rango == nil || tb.Nombre != s.Nombre {
				continue
			}
			i, err1 := text.BytesDesdeUTF16(t, x.Rango.Desde)
			j, err2 := text.BytesDesdeUTF16(t, x.Rango.Hasta)
			if err1 != nil || err2 != nil {
				continue
			}
			for _, loc := range reRutaDBML.FindAllStringSubmatchIndex(t[i:j], -1) {
				a, b := i+loc[4], i+loc[5]
				if desentrecomillar(t[a:b]) != tb.Nombre || tomados[[2]int{a, b}] {
					continue
				}
				if loc[2] >= 0 && desentrecomillar(t[i+loc[2]:i+loc[3]]) != tb.Esquema {
					continue
				}
				if loc[2] < 0 && tb.Esquema != esquemaDBML {
					continue
				}
				tomados[[2]int{a, b}] = true
				c, mot := clasificar(tb)
				out = append(out, ocurrenciaEn(t, a, b, c, mot))
			}
		}
	}
	for i := range m.Tablas {
		tb := &m.Tablas[i]
		if tb.Nombre != s.Nombre {
			continue
		}
		for _, k := range append(dbml.NombresEnGrupos(t, m, tb), dbml.NombresEnRecords(t, m, tb)...) {
			if !tomados[k] {
				tomados[k] = true
				c, mot := clasificar(tb)
				out = append(out, ocurrenciaEn(t, k[0], k[1], c, mot))
			}
		}
	}
	zonas := zonasTextoDBML(t)
	for _, w := range palabras(t, s.Nombre) {
		cubierta := false
		for k := range tomados {
			if k[0] <= w[0] && w[1] <= k[1] {
				cubierta = true
				break
			}
		}
		if cubierta {
			continue
		}
		if dentro(zonas, w[0], w[1]) {
			out = append(out, ocurrenciaEn(t, w[0], w[1], TextoLibre, MotivoComentario))
		} else {
			out = append(out, ocurrenciaEn(t, w[0], w[1], Ambigua, MotivoOtroSimbolo))
		}
	}
	return out, nil
}
