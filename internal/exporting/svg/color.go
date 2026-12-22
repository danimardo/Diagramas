package svg

import (
	"math"
	"strconv"
	"strings"
)

var nombrados = map[string]Color{
	"black": {0, 0, 0, 1}, "white": {1, 1, 1, 1}, "transparent": {0, 0, 0, 0},
	"red": {1, 0, 0, 1}, "green": {0, 128.0 / 255, 0, 1}, "blue": {0, 0, 1, 1},
	"gray": {128.0 / 255, 128.0 / 255, 128.0 / 255, 1}, "grey": {128.0 / 255, 128.0 / 255, 128.0 / 255, 1},
	"lightgray": {211.0 / 255, 211.0 / 255, 211.0 / 255, 1}, "lightgrey": {211.0 / 255, 211.0 / 255, 211.0 / 255, 1},
	"darkgray": {169.0 / 255, 169.0 / 255, 169.0 / 255, 1}, "yellow": {1, 1, 0, 1}, "orange": {1, 165.0 / 255, 0, 1},
	"purple": {128.0 / 255, 0, 128.0 / 255, 1}, "silver": {192.0 / 255, 192.0 / 255, 192.0 / 255, 1},
	"navy": {0, 0, 128.0 / 255, 1}, "teal": {0, 128.0 / 255, 128.0 / 255, 1},
}

// ParsearColor interpreta un color CSS ya sin var(): nombres básicos, #rgb,
// #rgba, #rrggbb, #rrggbbaa, rgb() y rgba() (con comas o espacios y «/»),
// color-mix(in srgb, …) y color(from … srgb|srgb-linear …).
func ParsearColor(s string) (Color, bool) {
	return parsearColor(strings.TrimSpace(s), 0)
}

func parsearColor(s string, prof int) (Color, bool) {
	if prof > 16 {
		return Color{}, false
	}
	l := strings.ToLower(s)
	if c, ok := nombrados[l]; ok {
		return c, true
	}
	if strings.HasPrefix(l, "#") {
		return hex(l[1:])
	}
	nombre, args, ok := funcion(l)
	if !ok {
		return Color{}, false
	}
	switch nombre {
	case "rgb", "rgba":
		if resto, ok := strings.CutPrefix(strings.TrimSpace(args), "from "); ok {
			return relativo("from "+resto, prof, true)
		}
		return rgb(args)
	case "color-mix":
		return mezcla(args, prof)
	case "color":
		return relativo(args, prof, false)
	}
	return Color{}, false
}

func funcion(s string) (string, string, bool) {
	k := strings.IndexByte(s, '(')
	if k <= 0 || !strings.HasSuffix(s, ")") || cierre(s, k) != len(s)-1 {
		return "", "", false
	}
	return strings.TrimSpace(s[:k]), s[k+1 : len(s)-1], true
}

func hex(h string) (Color, bool) {
	var v []float64
	switch len(h) {
	case 3, 4:
		for k := range len(h) {
			n, err := strconv.ParseUint(h[k:k+1], 16, 8)
			if err != nil {
				return Color{}, false
			}
			v = append(v, float64(n*17)/255)
		}
	case 6, 8:
		for k := 0; k < len(h); k += 2 {
			n, err := strconv.ParseUint(h[k:k+2], 16, 8)
			if err != nil {
				return Color{}, false
			}
			v = append(v, float64(n)/255)
		}
	default:
		return Color{}, false
	}
	if len(v) == 3 {
		v = append(v, 1)
	}
	return Color{v[0], v[1], v[2], v[3]}, true
}

// partirNivel separa por sep fuera de paréntesis.
func partirNivel(s string, sep func(byte) bool) []string {
	var out []string
	prof, ini := 0, 0
	for k := range len(s) {
		switch c := s[k]; {
		case c == '(':
			prof++
		case c == ')':
			prof--
		case prof == 0 && sep(c):
			if t := strings.TrimSpace(s[ini:k]); t != "" {
				out = append(out, t)
			}
			ini = k + 1
		}
	}
	if t := strings.TrimSpace(s[ini:]); t != "" {
		out = append(out, t)
	}
	return out
}

func canal(s string, escala float64) (float64, bool) {
	if p, ok := strings.CutSuffix(s, "%"); ok {
		f, err := strconv.ParseFloat(p, 64)
		return clamp(f/100, 0, 1), err == nil
	}
	f, err := strconv.ParseFloat(s, 64)
	return clamp(f/escala, 0, 1), err == nil && !math.IsNaN(f)
}

func rgb(args string) (Color, bool) {
	args = strings.ReplaceAll(args, "/", " / ")
	partes := partirNivel(args, func(c byte) bool { return c == ',' || c == ' ' })
	alfa := 1.0
	if k := indice(partes, "/"); k >= 0 {
		if k != 3 || len(partes) != 5 {
			return Color{}, false
		}
		a, ok := canal(partes[4], 1)
		if !ok {
			return Color{}, false
		}
		alfa, partes = a, partes[:3]
	}
	if len(partes) == 4 {
		a, ok := canal(partes[3], 1)
		if !ok {
			return Color{}, false
		}
		alfa, partes = a, partes[:3]
	}
	if len(partes) != 3 {
		return Color{}, false
	}
	var v [3]float64
	for k, p := range partes {
		f, ok := canal(p, 255)
		if !ok {
			return Color{}, false
		}
		v[k] = f
	}
	return Color{v[0], v[1], v[2], alfa}, true
}

func indice(xs []string, x string) int {
	for k, v := range xs {
		if v == x {
			return k
		}
	}
	return -1
}

// mezcla: color-mix(in srgb, A [p%], B [q%]).
func mezcla(args string, prof int) (Color, bool) {
	partes := partirNivel(args, func(c byte) bool { return c == ',' })
	if len(partes) != 3 || strings.Join(strings.Fields(partes[0]), " ") != "in srgb" {
		return Color{}, false
	}
	color := func(s string) (Color, float64, bool) {
		trozos := partirNivel(s, func(c byte) bool { return c == ' ' })
		p := -1.0
		if n := len(trozos); n > 1 && strings.HasSuffix(trozos[n-1], "%") {
			f, err := strconv.ParseFloat(strings.TrimSuffix(trozos[n-1], "%"), 64)
			if err != nil {
				return Color{}, 0, false
			}
			p, trozos = f/100, trozos[:n-1]
		}
		c, ok := parsearColor(strings.Join(trozos, " "), prof+1)
		return c, p, ok
	}
	a, pa, ok1 := color(partes[1])
	b, pb, ok2 := color(partes[2])
	if !ok1 || !ok2 {
		return Color{}, false
	}
	switch {
	case pa < 0 && pb < 0:
		pa, pb = 0.5, 0.5
	case pa < 0:
		pa = 1 - pb
	case pb < 0:
		pb = 1 - pa
	}
	if pa+pb <= 0 {
		return Color{}, false
	}
	suma := pa + pb
	pa, pb = pa/suma, pb/suma
	// Interpolación premultiplicada (CSS Color 5).
	alfa := a.A*pa + b.A*pb
	if alfa == 0 {
		return Color{0, 0, 0, 0}, true
	}
	mix := func(x, y float64) float64 { return (x*a.A*pa + y*b.A*pb) / alfa }
	return Color{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), alfa}, true
}

func lineal(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func gamma(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

// relativo: color(from ORIGEN ESPACIO e1 e2 e3 [/ a]) con espacio srgb o
// srgb-linear, o rgb(from ORIGEN e1 e2 e3 [/ a]) con canales de 0 a 255;
// r, g, b y alpha valen los canales del origen en ese espacio.
func relativo(args string, prof int, esRGB bool) (Color, bool) {
	args = strings.ReplaceAll(args, "/", " / ")
	partes := partirNivel(args, func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' })
	if esRGB {
		// Sin espacio explícito: se inserta uno ficticio.
		partes = append(partes[:2:2], append([]string{"rgb"}, partes[min(2, len(partes)):]...)...)
	}
	if len(partes) < 6 || partes[0] != "from" {
		return Color{}, false
	}
	origen, ok := parsearColor(partes[1], prof+1)
	if !ok {
		return Color{}, false
	}
	espacio := partes[2]
	vars := map[string]float64{"r": origen.R, "g": origen.G, "b": origen.B, "alpha": origen.A}
	escala := 1.0
	switch espacio {
	case "srgb":
	case "rgb":
		escala = 255
		vars["r"], vars["g"], vars["b"] = origen.R*255, origen.G*255, origen.B*255
	case "srgb-linear":
		vars["r"], vars["g"], vars["b"] = lineal(origen.R), lineal(origen.G), lineal(origen.B)
	default:
		return Color{}, false
	}
	resto := partes[3:]
	alfa := origen.A
	if k := indice(resto, "/"); k >= 0 {
		if k != 3 || len(resto) != 5 {
			return Color{}, false
		}
		a, ok := evaluar(resto[4], vars)
		if !ok {
			return Color{}, false
		}
		alfa, resto = a, resto[:3]
	}
	if len(resto) != 3 {
		return Color{}, false
	}
	var v [3]float64
	for k, e := range resto {
		f, ok := evaluar(e, vars)
		if !ok {
			return Color{}, false
		}
		v[k] = clamp(f/escala, 0, 1)
	}
	if espacio == "srgb-linear" {
		v[0], v[1], v[2] = gamma(v[0]), gamma(v[1]), gamma(v[2])
	}
	return Color{v[0], v[1], v[2], clamp(alfa, 0, 1)}, true
}

// evaluar calcula expresiones de calc(), clamp(), min() y max() con + - * /,
// números (con exponente) y las variables de canal.
func evaluar(s string, vars map[string]float64) (float64, bool) {
	p := &analizadorExpr{s: s, vars: vars}
	v, ok := p.suma()
	p.espacios()
	if !ok || p.k != len(p.s) || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

type analizadorExpr struct {
	s    string
	k    int
	vars map[string]float64
	prof int
}

func (p *analizadorExpr) espacios() {
	for p.k < len(p.s) && (p.s[p.k] == ' ' || p.s[p.k] == '\t' || p.s[p.k] == '\n') {
		p.k++
	}
}

func (p *analizadorExpr) suma() (float64, bool) {
	v, ok := p.producto()
	for ok {
		p.espacios()
		if p.k >= len(p.s) || (p.s[p.k] != '+' && p.s[p.k] != '-') {
			break
		}
		op := p.s[p.k]
		p.k++
		w, ok2 := p.producto()
		if !ok2 {
			return 0, false
		}
		if op == '+' {
			v += w
		} else {
			v -= w
		}
	}
	return v, ok
}

func (p *analizadorExpr) producto() (float64, bool) {
	v, ok := p.unario()
	for ok {
		p.espacios()
		if p.k >= len(p.s) || (p.s[p.k] != '*' && p.s[p.k] != '/') {
			break
		}
		op := p.s[p.k]
		p.k++
		w, ok2 := p.unario()
		if !ok2 {
			return 0, false
		}
		if op == '*' {
			v *= w
		} else {
			v /= w
		}
	}
	return v, ok
}

func (p *analizadorExpr) unario() (float64, bool) {
	p.espacios()
	if p.k < len(p.s) && p.s[p.k] == '-' && (p.k+1 >= len(p.s) || (p.s[p.k+1] < '0' || p.s[p.k+1] > '9') && p.s[p.k+1] != '.') {
		p.k++
		v, ok := p.unario()
		return -v, ok
	}
	return p.primario()
}

func (p *analizadorExpr) primario() (float64, bool) {
	p.espacios()
	if p.k >= len(p.s) {
		return 0, false
	}
	p.prof++
	defer func() { p.prof-- }()
	if p.prof > 64 {
		return 0, false
	}
	c := p.s[p.k]
	switch {
	case c == '(':
		p.k++
		v, ok := p.suma()
		p.espacios()
		if !ok || p.k >= len(p.s) || p.s[p.k] != ')' {
			return 0, false
		}
		p.k++
		return v, true
	case c >= '0' && c <= '9' || c == '.' || c == '-' || c == '+':
		e := &escaner{s: p.s, k: p.k}
		v, ok := e.numero()
		p.k = e.k
		if ok && p.k < len(p.s) && p.s[p.k] == '%' {
			p.k++
			v /= 100
		}
		return v, ok
	}
	ini := p.k
	for p.k < len(p.s) && (p.s[p.k] >= 'a' && p.s[p.k] <= 'z' || p.s[p.k] == '-') {
		p.k++
	}
	nombre := p.s[ini:p.k]
	if p.k < len(p.s) && p.s[p.k] == '(' {
		p.k++
		var args []float64
		for {
			v, ok := p.suma()
			if !ok {
				return 0, false
			}
			args = append(args, v)
			p.espacios()
			if p.k < len(p.s) && p.s[p.k] == ',' {
				p.k++
				continue
			}
			if p.k < len(p.s) && p.s[p.k] == ')' {
				p.k++
				break
			}
			return 0, false
		}
		switch {
		case nombre == "calc" && len(args) == 1:
			return args[0], true
		case nombre == "clamp" && len(args) == 3:
			return math.Max(args[0], math.Min(args[1], args[2])), true
		case nombre == "min" && len(args) > 0:
			m := args[0]
			for _, a := range args[1:] {
				m = math.Min(m, a)
			}
			return m, true
		case nombre == "max" && len(args) > 0:
			m := args[0]
			for _, a := range args[1:] {
				m = math.Max(m, a)
			}
			return m, true
		}
		return 0, false
	}
	v, ok := p.vars[nombre]
	return v, ok
}
