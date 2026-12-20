package svg

import (
	"math"
	"strconv"
	"strings"
)

// kappa: distancia de control de una cúbica que aproxima un cuarto de
// circunferencia.
const kappa = 0.5522847498307936

func (l *lector) forma(i int, e estado) ([]Segmento, bool) {
	n := func(nombre string) float64 {
		v, _ := l.longitud(l.atributo(i, nombre), e)
		return v
	}
	switch l.doc.Nodos[i].Local {
	case "path":
		return Trazado(l.atributo(i, "d"))
	case "rect":
		x, y, w, h := n("x"), n("y"), n("width"), n("height")
		if w <= 0 || h <= 0 {
			return nil, true
		}
		rx, okx := l.longitud(l.atributo(i, "rx"), e)
		ry, oky := l.longitud(l.atributo(i, "ry"), e)
		switch {
		case !okx && oky:
			rx = ry
		case okx && !oky:
			ry = rx
		}
		return rectangulo(x, y, w, h, clamp(rx, 0, w/2), clamp(ry, 0, h/2)), true
	case "circle":
		r := n("r")
		if r <= 0 {
			return nil, true
		}
		return elipse(n("cx"), n("cy"), r, r), true
	case "ellipse":
		rx, ry := n("rx"), n("ry")
		if rx <= 0 || ry <= 0 {
			return nil, true
		}
		return elipse(n("cx"), n("cy"), rx, ry), true
	case "line":
		return []Segmento{{Orden: Mover, Puntos: [3]Punto{{n("x1"), n("y1")}}}, {Orden: Linea, Puntos: [3]Punto{{n("x2"), n("y2")}}}}, true
	case "polyline", "polygon":
		v := numeros(l.atributo(i, "points"))
		if len(v) < 4 {
			return nil, len(v) == 0
		}
		var segs []Segmento
		for k := 0; k+1 < len(v); k += 2 {
			o := Linea
			if k == 0 {
				o = Mover
			}
			segs = append(segs, Segmento{Orden: o, Puntos: [3]Punto{{v[k], v[k+1]}}})
		}
		if l.doc.Nodos[i].Local == "polygon" {
			segs = append(segs, Segmento{Orden: Cerrar})
		}
		return segs, true
	}
	return nil, false
}

func rectangulo(x, y, w, h, rx, ry float64) []Segmento {
	if rx == 0 || ry == 0 {
		return []Segmento{
			{Orden: Mover, Puntos: [3]Punto{{x, y}}}, {Orden: Linea, Puntos: [3]Punto{{x + w, y}}},
			{Orden: Linea, Puntos: [3]Punto{{x + w, y + h}}}, {Orden: Linea, Puntos: [3]Punto{{x, y + h}}}, {Orden: Cerrar},
		}
	}
	kx, ky := rx*kappa, ry*kappa
	c := func(a, b, d Punto) Segmento { return Segmento{Orden: Cubica, Puntos: [3]Punto{a, b, d}} }
	l := func(p Punto) Segmento { return Segmento{Orden: Linea, Puntos: [3]Punto{p}} }
	return []Segmento{
		{Orden: Mover, Puntos: [3]Punto{{x + rx, y}}},
		l(Punto{x + w - rx, y}), c(Punto{x + w - rx + kx, y}, Punto{x + w, y + ry - ky}, Punto{x + w, y + ry}),
		l(Punto{x + w, y + h - ry}), c(Punto{x + w, y + h - ry + ky}, Punto{x + w - rx + kx, y + h}, Punto{x + w - rx, y + h}),
		l(Punto{x + rx, y + h}), c(Punto{x + rx - kx, y + h}, Punto{x, y + h - ry + ky}, Punto{x, y + h - ry}),
		l(Punto{x, y + ry}), c(Punto{x, y + ry - ky}, Punto{x + rx - kx, y}, Punto{x + rx, y}),
		{Orden: Cerrar},
	}
}

func elipse(cx, cy, rx, ry float64) []Segmento {
	kx, ky := rx*kappa, ry*kappa
	c := func(a, b, d Punto) Segmento { return Segmento{Orden: Cubica, Puntos: [3]Punto{a, b, d}} }
	return []Segmento{
		{Orden: Mover, Puntos: [3]Punto{{cx + rx, cy}}},
		c(Punto{cx + rx, cy + ky}, Punto{cx + kx, cy + ry}, Punto{cx, cy + ry}),
		c(Punto{cx - kx, cy + ry}, Punto{cx - rx, cy + ky}, Punto{cx - rx, cy}),
		c(Punto{cx - rx, cy - ky}, Punto{cx - kx, cy - ry}, Punto{cx, cy - ry}),
		c(Punto{cx + kx, cy - ry}, Punto{cx + rx, cy - ky}, Punto{cx + rx, cy}),
		{Orden: Cerrar},
	}
}

// escaner de números de un atributo d.
type escaner struct {
	s string
	k int
}

func (e *escaner) espacios() {
	for e.k < len(e.s) && (e.s[e.k] == ' ' || e.s[e.k] == ',' || e.s[e.k] == '\t' || e.s[e.k] == '\n' || e.s[e.k] == '\r') {
		e.k++
	}
}

func (e *escaner) hayNumero() bool {
	e.espacios()
	if e.k >= len(e.s) {
		return false
	}
	c := e.s[e.k]
	return c >= '0' && c <= '9' || c == '-' || c == '+' || c == '.'
}

func (e *escaner) numero() (float64, bool) {
	e.espacios()
	ini := e.k
	if e.k < len(e.s) && (e.s[e.k] == '-' || e.s[e.k] == '+') {
		e.k++
	}
	digitos, punto := false, false
	for e.k < len(e.s) {
		c := e.s[e.k]
		switch {
		case c >= '0' && c <= '9':
			digitos = true
		case c == '.' && !punto:
			punto = true
		default:
			goto exponente
		}
		e.k++
	}
exponente:
	if digitos && e.k < len(e.s) && (e.s[e.k] == 'e' || e.s[e.k] == 'E') {
		j := e.k + 1
		if j < len(e.s) && (e.s[j] == '-' || e.s[j] == '+') {
			j++
		}
		if j < len(e.s) && e.s[j] >= '0' && e.s[j] <= '9' {
			for j < len(e.s) && e.s[j] >= '0' && e.s[j] <= '9' {
				j++
			}
			e.k = j
		}
	}
	if !digitos {
		return 0, false
	}
	f, err := strconv.ParseFloat(e.s[ini:e.k], 64)
	return f, err == nil && !math.IsInf(f, 0)
}

// bandera de un arco: «0» o «1», con o sin separador.
func (e *escaner) bandera() (bool, bool) {
	e.espacios()
	if e.k < len(e.s) && (e.s[e.k] == '0' || e.s[e.k] == '1') {
		e.k++
		return e.s[e.k-1] == '1', true
	}
	return false, false
}

// Trazado interpreta el atributo d completo (M L H V C S Q T A Z, absolutas
// y relativas) en segmentos absolutos con cúbicas.
func Trazado(d string) ([]Segmento, bool) {
	e := &escaner{s: d}
	var segs []Segmento
	var actual, inicio, ctrl Punto
	var previa byte
	for {
		e.espacios()
		if e.k >= len(e.s) {
			return segs, true
		}
		orden := e.s[e.k]
		if !strings.ContainsRune("MmLlHhVvCcSsQqTtAaZz", rune(orden)) {
			return nil, false
		}
		e.k++
		rel := orden >= 'a'
		mayus := orden &^ 0x20
		base := func() Punto {
			if rel {
				return actual
			}
			return Punto{}
		}
		par := func() (Punto, bool) {
			x, ok1 := e.numero()
			y, ok2 := e.numero()
			b := base()
			return Punto{b.X + x, b.Y + y}, ok1 && ok2
		}
		if mayus == 'Z' {
			segs = append(segs, Segmento{Orden: Cerrar})
			actual, previa = inicio, 'Z'
			continue
		}
		primera := true
		for primera || e.hayNumero() {
			switch mayus {
			case 'M':
				p, ok := par()
				if !ok {
					return nil, false
				}
				if primera {
					segs = append(segs, Segmento{Orden: Mover, Puntos: [3]Punto{p}})
					inicio = p
				} else {
					segs = append(segs, Segmento{Orden: Linea, Puntos: [3]Punto{p}})
				}
				actual = p
			case 'L':
				p, ok := par()
				if !ok {
					return nil, false
				}
				segs = append(segs, Segmento{Orden: Linea, Puntos: [3]Punto{p}})
				actual = p
			case 'H', 'V':
				v, ok := e.numero()
				if !ok {
					return nil, false
				}
				p := actual
				switch {
				case mayus == 'H' && rel:
					p.X += v
				case mayus == 'H':
					p.X = v
				case rel:
					p.Y += v
				default:
					p.Y = v
				}
				segs = append(segs, Segmento{Orden: Linea, Puntos: [3]Punto{p}})
				actual = p
			case 'C':
				c1, ok1 := par()
				c2, ok2 := par()
				p, ok3 := par()
				if !ok1 || !ok2 || !ok3 {
					return nil, false
				}
				segs = append(segs, Segmento{Orden: Cubica, Puntos: [3]Punto{c1, c2, p}})
				ctrl, actual = c2, p
			case 'S':
				c1 := actual
				if previa == 'C' || previa == 'S' {
					c1 = Punto{2*actual.X - ctrl.X, 2*actual.Y - ctrl.Y}
				}
				c2, ok1 := par()
				p, ok2 := par()
				if !ok1 || !ok2 {
					return nil, false
				}
				segs = append(segs, Segmento{Orden: Cubica, Puntos: [3]Punto{c1, c2, p}})
				ctrl, actual = c2, p
			case 'Q', 'T':
				q := actual
				if mayus == 'Q' {
					var ok bool
					if q, ok = par(); !ok {
						return nil, false
					}
				} else if previa == 'Q' || previa == 'T' {
					q = Punto{2*actual.X - ctrl.X, 2*actual.Y - ctrl.Y}
				}
				p, ok := par()
				if !ok {
					return nil, false
				}
				segs = append(segs, cuadratica(actual, q, p))
				ctrl, actual = q, p
			case 'A':
				rx, ok1 := e.numero()
				ry, ok2 := e.numero()
				rot, ok3 := e.numero()
				grande, ok4 := e.bandera()
				barrido, ok5 := e.bandera()
				p, ok6 := par()
				if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
					return nil, false
				}
				segs = append(segs, arco(actual, p, math.Abs(rx), math.Abs(ry), rot, grande, barrido)...)
				actual = p
			}
			previa = mayus
			primera = false
			if mayus == 'M' {
				mayus = 'L' // pares siguientes a M son líneas
			}
		}
	}
}

func cuadratica(p0, q, p Punto) Segmento {
	c1 := Punto{p0.X + 2.0/3*(q.X-p0.X), p0.Y + 2.0/3*(q.Y-p0.Y)}
	c2 := Punto{p.X + 2.0/3*(q.X-p.X), p.Y + 2.0/3*(q.Y-p.Y)}
	return Segmento{Orden: Cubica, Puntos: [3]Punto{c1, c2, p}}
}

// arco convierte un arco elíptico en cúbicas (SVG 1.1, apéndice F.6.5).
func arco(p0, p Punto, rx, ry, rotGrados float64, grande, barrido bool) []Segmento {
	if p0 == p {
		return nil
	}
	if rx == 0 || ry == 0 {
		return []Segmento{{Orden: Linea, Puntos: [3]Punto{p}}}
	}
	phi := rotGrados * math.Pi / 180
	cos, sin := math.Cos(phi), math.Sin(phi)
	dx, dy := (p0.X-p.X)/2, (p0.Y-p.Y)/2
	x1 := cos*dx + sin*dy
	y1 := -sin*dx + cos*dy
	lambda := x1*x1/(rx*rx) + y1*y1/(ry*ry)
	if lambda > 1 {
		s := math.Sqrt(lambda)
		rx, ry = rx*s, ry*s
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	coef := 0.0
	if den != 0 && num > 0 {
		coef = math.Sqrt(num / den)
	}
	if grande == barrido {
		coef = -coef
	}
	cxp, cyp := coef*rx*y1/ry, -coef*ry*x1/rx
	cx := cos*cxp - sin*cyp + (p0.X+p.X)/2
	cy := sin*cxp + cos*cyp + (p0.Y+p.Y)/2
	angulo := func(ux, uy, vx, vy float64) float64 {
		return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
	}
	t1 := angulo(1, 0, (x1-cxp)/rx, (y1-cyp)/ry)
	dt := angulo((x1-cxp)/rx, (y1-cyp)/ry, (-x1-cxp)/rx, (-y1-cyp)/ry)
	if !barrido && dt > 0 {
		dt -= 2 * math.Pi
	} else if barrido && dt < 0 {
		dt += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dt) / (math.Pi / 2)))
	n = max(n, 1)
	paso := dt / float64(n)
	k := 4.0 / 3 * math.Tan(paso/4)
	punto := func(t float64) (Punto, Punto) {
		ct, st := math.Cos(t), math.Sin(t)
		pos := Punto{cx + rx*ct*cos - ry*st*sin, cy + rx*ct*sin + ry*st*cos}
		der := Punto{-rx*st*cos - ry*ct*sin, -rx*st*sin + ry*ct*cos}
		return pos, der
	}
	segs := make([]Segmento, 0, n)
	t := t1
	a, da := punto(t)
	for j := range n {
		t2 := t + paso
		b, db := punto(t2)
		if j == n-1 {
			b = p
		}
		segs = append(segs, Segmento{Orden: Cubica, Puntos: [3]Punto{
			{a.X + k*da.X, a.Y + k*da.Y}, {b.X - k*db.X, b.Y - k*db.Y}, b,
		}})
		t, a, da = t2, b, db
	}
	return segs
}

// transformacion interpreta la lista de transform.
func transformacion(s string) (Matriz, bool) {
	m := Identidad
	s = strings.TrimSpace(s)
	for s != "" {
		k := strings.IndexByte(s, '(')
		if k < 0 {
			return Identidad, false
		}
		nombre := strings.TrimSpace(s[:k])
		fin := strings.IndexByte(s, ')')
		if fin < k {
			return Identidad, false
		}
		v := numeros(s[k+1 : fin])
		if v == nil && strings.TrimSpace(s[k+1:fin]) != "" {
			return Identidad, false
		}
		var t Matriz
		switch {
		case nombre == "matrix" && len(v) == 6:
			t = Matriz{v[0], v[1], v[2], v[3], v[4], v[5]}
		case nombre == "translate" && (len(v) == 1 || len(v) == 2):
			v = append(v, 0)
			t = Matriz{1, 0, 0, 1, v[0], v[1]}
		case nombre == "scale" && (len(v) == 1 || len(v) == 2):
			if len(v) == 1 {
				v = append(v, v[0])
			}
			t = Matriz{v[0], 0, 0, v[1], 0, 0}
		case nombre == "rotate" && (len(v) == 1 || len(v) == 3):
			a := v[0] * math.Pi / 180
			t = Matriz{math.Cos(a), math.Sin(a), -math.Sin(a), math.Cos(a), 0, 0}
			if len(v) == 3 {
				t = Matriz{1, 0, 0, 1, v[1], v[2]}.Por(t).Por(Matriz{1, 0, 0, 1, -v[1], -v[2]})
			}
		case nombre == "skewX" && len(v) == 1:
			t = Matriz{1, 0, math.Tan(v[0] * math.Pi / 180), 1, 0, 0}
		case nombre == "skewY" && len(v) == 1:
			t = Matriz{1, math.Tan(v[0] * math.Pi / 180), 0, 1, 0, 0}
		default:
			return Identidad, false
		}
		m = m.Por(t)
		s = strings.TrimLeft(s[fin+1:], " ,\t\n\r")
	}
	return m, true
}
