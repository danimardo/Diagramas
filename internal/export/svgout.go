package export

import (
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"diagramas/internal/exporting/svg"
)

func xmlEscapar(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteRune(' ')
		case r < 0x20 || r == 0xFFFE || r == 0xFFFF || r == utf8.RuneError || (r >= 0xD800 && r <= 0xDFFF):
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hexColor(c svg.Color) string {
	f := func(v float64) int { return int(math.Round(math.Min(math.Max(v, 0), 1) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", f(c.R), f(c.G), f(c.B))
}

// EscribirSVG escribe la lámina como SVG autónomo: texto como <text> con las
// tipografías usadas incrustadas en @font-face (data: font/ttf). Es
// determinista.
func EscribirSVG(w io.Writer, l Lamina) ([]Aviso, error) {
	cuerpo, sobre, usadas, av, err := cuerpoSVG(l)
	if err != nil {
		return nil, err
	}
	fs, err := cargarFuentes()
	if err != nil {
		return nil, err
	}
	css := cssFuentes(usadas, fs)
	clip := ""
	grupo, cierre := "", ""
	if r := l.Recorte; r != nil {
		clip = fmt.Sprintf(`<clipPath id="recorte"><rect x="%s" y="%s" width="%s" height="%s"/></clipPath>`, num(r.X), num(r.Y), num(r.Ancho), num(r.Alto))
		grupo, cierre = `<g clip-path="url(#recorte)">`+"\n", "</g>\n"
	}
	_, err = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`+"\n<defs><style>%s</style>%s</defs>\n%s%s%s</svg>\n",
		num(l.Ancho), num(l.Alto), num(l.Ancho), num(l.Alto), css, clip, grupo, cuerpo, cierre+sobre)
	if err != nil {
		return nil, err
	}
	return avisosDe(av), nil
}

// cssFuentes declara las fuentes usadas en @font-face con datos incrustados.
func cssFuentes(usadas map[*Fuente]bool, fs []*Fuente) string {
	var css strings.Builder
	for _, ft := range fs {
		if !usadas[ft] {
			continue
		}
		fmt.Fprintf(&css, "@font-face{font-family:'%s';font-weight:%d;font-style:normal;src:url(data:font/ttf;base64,%s) format('truetype')}\n",
			ft.Familia, ft.Peso, base64.StdEncoding.EncodeToString(ft.Datos))
	}
	css.WriteString("text{font-kerning:none;font-variant-ligatures:none;white-space:pre}")
	return css.String()
}

// FragmentoSVG devuelve un elemento <svg> sin fuentes ni prólogo, para
// incrustarlo en HTML (que declara las fuentes una sola vez) y las fuentes
// que usa.
func FragmentoSVG(l Lamina) (string, []*Fuente, []Aviso, error) {
	cuerpo, sobre, usadas, av, err := cuerpoSVG(l)
	if err != nil {
		return "", nil, nil, err
	}
	cuerpo += sobre
	fs, err := cargarFuentes()
	if err != nil {
		return "", nil, nil, err
	}
	var us []*Fuente
	for _, f := range fs {
		if usadas[f] {
			us = append(us, f)
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" role="img">`+"\n%s</svg>", num(l.Ancho), num(l.Alto), num(l.Ancho), num(l.Alto), cuerpo), us, avisosDe(av), nil
}

// CSSFuentes devuelve el CSS de @font-face de las fuentes dadas.
func CSSFuentes(fs []*Fuente) string {
	m := map[*Fuente]bool{}
	for _, f := range fs {
		m[f] = true
	}
	todas, _ := cargarFuentes()
	return cssFuentes(m, todas)
}

func cuerpoSVG(l Lamina) (string, string, map[*Fuente]bool, map[string]int, error) {
	if !(l.Ancho > 0 && l.Alto > 0) {
		return "", "", nil, nil, pdfNoValido("lamina")
	}
	av := map[string]int{}
	var cuerpo strings.Builder
	usadas := map[*Fuente]bool{}
	if l.Fondo != nil {
		fmt.Fprintf(&cuerpo, `<rect width="%s" height="%s" fill="%s"/>`+"\n", num(l.Ancho), num(l.Alto), hexColor(*l.Fondo))
	}
	pintura := func(attr string, c *svg.Color) string {
		if c == nil {
			return fmt.Sprintf(` %s="none"`, attr)
		}
		s := fmt.Sprintf(` %s="%s"`, attr, hexColor(*c))
		if c.A < 1 {
			s += fmt.Sprintf(` %s-opacity="%s"`, attr, num(c.A))
		}
		return s
	}
	var principal string
	for k, f := range append(slices.Clone(l.Figuras), l.Sobre...) {
		if k == len(l.Figuras) {
			principal = cuerpo.String()
			cuerpo.Reset()
		}
		if t := f.Texto; t != nil {
			if t.Relleno == nil || t.Cadena == "" || t.Tamano <= 0 {
				continue
			}
			ft, exacta, err := ElegirFuente(t.Familia, t.Negrita, t.Cursiva)
			if err != nil {
				return "", "", nil, nil, err
			}
			if !exacta {
				av["EXP-FUENTE-APROXIMADA"]++
			}
			_, falta := ft.Glifos(t.Cadena)
			av[AvisoGlifoAusente] += falta
			usadas[ft] = true
			m := t.Matriz
			anc := map[svg.Anclaje]string{svg.Inicio: "start", svg.Medio: "middle", svg.Fin: "end"}[t.Anclaje]
			base := ""
			if d := ft.desplazamientoBase(t.LineaBase, t.Tamano); d != 0 {
				base = fmt.Sprintf(` dy="%s"`, num(d))
			}
			fmt.Fprintf(&cuerpo, `<text transform="matrix(%s %s %s %s %s %s)" x="%s" y="%s"%s font-family="%s" font-weight="%d" font-size="%s" text-anchor="%s"%s>%s</text>`+"\n",
				num(m[0]), num(m[1]), num(m[2]), num(m[3]), num(m[4]), num(m[5]), num(t.X), num(t.Y), base,
				ft.Familia, ft.Peso, num(t.Tamano), anc, pintura("fill", t.Relleno), xmlEscapar(t.Cadena))
			continue
		}
		if len(f.Trazado) == 0 || (f.Relleno == nil && f.Trazo == nil) {
			continue
		}
		var d strings.Builder
		for _, s := range f.Trazado {
			switch s.Orden {
			case svg.Mover:
				fmt.Fprintf(&d, "M%s %s", num(s.Puntos[0].X), num(s.Puntos[0].Y))
			case svg.Linea:
				fmt.Fprintf(&d, "L%s %s", num(s.Puntos[0].X), num(s.Puntos[0].Y))
			case svg.Cubica:
				fmt.Fprintf(&d, "C%s %s %s %s %s %s", num(s.Puntos[0].X), num(s.Puntos[0].Y), num(s.Puntos[1].X), num(s.Puntos[1].Y), num(s.Puntos[2].X), num(s.Puntos[2].Y))
			case svg.Cerrar:
				d.WriteString("Z")
			}
		}
		attrs := pintura("fill", f.Relleno)
		if f.Trazo != nil {
			attrs += pintura("stroke", f.Trazo) + fmt.Sprintf(` stroke-width="%s"`, num(f.Grosor))
			if f.Extremo == "round" || f.Extremo == "square" {
				attrs += fmt.Sprintf(` stroke-linecap="%s"`, f.Extremo)
			}
			if f.Union == "round" || f.Union == "bevel" {
				attrs += fmt.Sprintf(` stroke-linejoin="%s"`, f.Union)
			}
			if len(f.Discontinuo) > 0 {
				var ps []string
				for _, v := range f.Discontinuo {
					ps = append(ps, num(v))
				}
				attrs += fmt.Sprintf(` stroke-dasharray="%s"`, strings.Join(ps, " "))
			}
		}
		fmt.Fprintf(&cuerpo, `<path d="%s"%s/>`+"\n", d.String(), attrs)
	}
	if len(l.Sobre) == 0 {
		return cuerpo.String(), "", usadas, av, nil
	}
	return principal, cuerpo.String(), usadas, av, nil
}
