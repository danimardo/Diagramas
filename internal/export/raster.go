package export

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/vector"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

type pt struct{ x, y float64 }

type subtrazado struct {
	puntos  []pt
	cerrado bool
}

// aplanar convierte un trazado (ya en píxeles) en polilíneas.
func aplanar(segs []svg.Segmento) []subtrazado {
	var out []subtrazado
	var cur *subtrazado
	var p0, p pt
	cerrar := func() {
		if cur != nil && len(cur.puntos) > 0 {
			out = append(out, *cur)
		}
		cur = nil
	}
	for _, s := range segs {
		switch s.Orden {
		case svg.Mover:
			cerrar()
			p = pt{s.Puntos[0].X, s.Puntos[0].Y}
			p0 = p
			cur = &subtrazado{puntos: []pt{p}}
		case svg.Linea:
			if cur == nil {
				cur = &subtrazado{puntos: []pt{p}}
			}
			p = pt{s.Puntos[0].X, s.Puntos[0].Y}
			cur.puntos = append(cur.puntos, p)
		case svg.Cubica:
			if cur == nil {
				cur = &subtrazado{puntos: []pt{p}}
			}
			a, b, c := pt{s.Puntos[0].X, s.Puntos[0].Y}, pt{s.Puntos[1].X, s.Puntos[1].Y}, pt{s.Puntos[2].X, s.Puntos[2].Y}
			long := math.Hypot(a.x-p.x, a.y-p.y) + math.Hypot(b.x-a.x, b.y-a.y) + math.Hypot(c.x-b.x, c.y-b.y)
			n := int(math.Min(math.Max(math.Ceil(long/3), 2), 64))
			for i := 1; i <= n; i++ {
				t := float64(i) / float64(n)
				u := 1 - t
				cur.puntos = append(cur.puntos, pt{
					u*u*u*p.x + 3*u*u*t*a.x + 3*u*t*t*b.x + t*t*t*c.x,
					u*u*u*p.y + 3*u*u*t*a.y + 3*u*t*t*b.y + t*t*t*c.y,
				})
			}
			p = c
		case svg.Cerrar:
			if cur != nil {
				cur.cerrado = true
				cerrar()
				p = p0
			}
		}
	}
	cerrar()
	return out
}

// poligono: contorno cerrado orientado siempre igual para que el
// rasterizador (suma de áreas con signo) los una sin huecos.
type poligono []pt

func (g poligono) area() float64 {
	var a float64
	for i := range g {
		j := (i + 1) % len(g)
		a += g[i].x*g[j].y - g[j].x*g[i].y
	}
	return a / 2
}

func (g poligono) orientado() poligono {
	if g.area() >= 0 {
		return g
	}
	r := make(poligono, len(g))
	for i, p := range g {
		r[len(g)-1-i] = p
	}
	return r
}

func circulo(c pt, r float64) poligono {
	n := int(math.Min(math.Max(math.Ceil(r*2), 8), 48))
	g := make(poligono, n)
	for i := range n {
		a := 2 * math.Pi * float64(i) / float64(n)
		g[i] = pt{c.x + r*math.Cos(a), c.y + r*math.Sin(a)}
	}
	return g
}

// contorno del trazo: polígonos que, unidos, cubren el trazo.
func contornoTrazo(subs []subtrazado, w float64, extremo, union string, guiones []float64) []poligono {
	hw := w / 2
	var out []poligono
	if len(guiones) > 0 {
		subs = discontinuo(subs, guiones)
	}
	for _, s := range subs {
		pts := limpiar(s.puntos)
		if len(pts) == 1 {
			if extremo == "round" {
				out = append(out, circulo(pts[0], hw))
			}
			continue
		}
		if len(pts) == 0 {
			continue
		}
		n := len(pts) - 1
		if s.cerrado && (pts[0] != pts[n]) {
			pts = append(pts, pts[0])
			n++
		}
		for i := range n {
			a, b := pts[i], pts[i+1]
			dx, dy := b.x-a.x, b.y-a.y
			l := math.Hypot(dx, dy)
			ux, uy := dx/l, dy/l
			if extremo == "square" && !s.cerrado {
				if i == 0 {
					a = pt{a.x - ux*hw, a.y - uy*hw}
				}
				if i == n-1 {
					b = pt{b.x + ux*hw, b.y + uy*hw}
				}
			}
			nx, ny := -uy*hw, ux*hw
			out = append(out, poligono{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}.orientado())
		}
		for i := 1; i < n; i++ {
			out = append(out, unionEn(pts[i-1], pts[i], pts[i+1], hw, union)...)
		}
		if s.cerrado && n >= 2 {
			out = append(out, unionEn(pts[n-1], pts[0], pts[1], hw, union)...)
		}
		if extremo == "round" && !s.cerrado {
			out = append(out, circulo(pts[0], hw), circulo(pts[n], hw))
		}
	}
	return out
}

func limpiar(p []pt) []pt {
	var out []pt
	for _, q := range p {
		if len(out) == 0 || math.Hypot(q.x-out[len(out)-1].x, q.y-out[len(out)-1].y) > 1e-9 {
			out = append(out, q)
		}
	}
	return out
}

func unionEn(a, v, b pt, hw float64, union string) []poligono {
	if union == "round" {
		return []poligono{circulo(v, hw)}
	}
	d0x, d0y := v.x-a.x, v.y-a.y
	d1x, d1y := b.x-v.x, b.y-v.y
	l0, l1 := math.Hypot(d0x, d0y), math.Hypot(d1x, d1y)
	d0x, d0y, d1x, d1y = d0x/l0, d0y/l0, d1x/l1, d1y/l1
	cruz := d0x*d1y - d0y*d1x
	if math.Abs(cruz) < 1e-9 {
		return nil
	}
	lado := -1.0 // el exterior de la curva
	if cruz < 0 {
		lado = 1
	}
	n0 := pt{-d0y * lado * hw, d0x * lado * hw}
	n1 := pt{-d1y * lado * hw, d1x * lado * hw}
	p0 := pt{v.x + n0.x, v.y + n0.y}
	p1 := pt{v.x + n1.x, v.y + n1.y}
	bisel := poligono{v, p0, p1}.orientado()
	if union == "bevel" {
		return []poligono{bisel}
	}
	// Ángulo de inglete: límite 4 (el predeterminado de SVG).
	cos := d0x*d1x + d0y*d1y
	if math.Sqrt(2/(1+cos)) > 4 {
		return []poligono{bisel}
	}
	mx, my := n0.x+n1.x, n0.y+n1.y
	k := 2 * hw * hw / (mx*n0.x + my*n0.y)
	pico := pt{v.x + mx*k, v.y + my*k}
	return []poligono{poligono{v, p0, pico, p1}.orientado()}
}

func discontinuo(subs []subtrazado, patron []float64) []subtrazado {
	var total float64
	for _, v := range patron {
		if v < 0 || math.IsNaN(v) {
			return subs
		}
		total += v
	}
	if total <= 0 {
		return subs
	}
	if len(patron)%2 == 1 {
		patron = append(append([]float64{}, patron...), patron...)
	}
	var out []subtrazado
	for _, s := range subs {
		pts := s.puntos
		if s.cerrado && len(pts) > 0 {
			pts = append(append([]pt{}, pts...), pts[0])
		}
		idx, resto, pinta := 0, patron[0], true
		var cur []pt
		if len(pts) > 0 {
			cur = []pt{pts[0]}
		}
		guardias := 0
		for i := 1; i < len(pts); i++ {
			a, b := pts[i-1], pts[i]
			l := math.Hypot(b.x-a.x, b.y-a.y)
			pos := 0.0
			for l-pos > resto && guardias < 1_000_000 {
				guardias++
				pos += resto
				t := pos / l
				q := pt{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t}
				if pinta {
					cur = append(cur, q)
					out = append(out, subtrazado{puntos: cur})
					cur = nil
				} else {
					cur = []pt{q}
				}
				pinta = !pinta
				idx = (idx + 1) % len(patron)
				resto = patron[idx]
				if resto <= 0 {
					resto = 1e-6
				}
			}
			resto -= l - pos
			if pinta {
				cur = append(cur, b)
			}
		}
		if pinta && len(cur) > 1 {
			out = append(out, subtrazado{puntos: cur})
		}
	}
	return out
}

// pintorRaster dibuja sobre una imagen RGBA.
type pintorRaster struct {
	img    *image.RGBA
	esc    float64
	clip   image.Rectangle
	ras    vector.Rasterizer
	avisos map[string]int
}

func (p *pintorRaster) rellenar(polis []poligono, c svg.Color) {
	if c.A <= 0 || len(polis) == 0 {
		return
	}
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, g := range polis {
		for _, q := range g {
			minX, maxX = math.Min(minX, q.x), math.Max(maxX, q.x)
			minY, maxY = math.Min(minY, q.y), math.Max(maxY, q.y)
		}
	}
	if math.IsInf(minX, 0) || math.IsNaN(minX) || math.IsNaN(maxX) || math.IsNaN(minY) || math.IsNaN(maxY) {
		return
	}
	caja := image.Rect(int(math.Floor(math.Max(minX, -1e6))), int(math.Floor(math.Max(minY, -1e6))), int(math.Ceil(math.Min(maxX, 1e6)))+1, int(math.Ceil(math.Min(maxY, 1e6)))+1).Intersect(p.clip)
	if caja.Empty() {
		return
	}
	p.ras.Reset(caja.Dx(), caja.Dy())
	p.ras.DrawOp = draw.Over
	ox, oy := float64(caja.Min.X), float64(caja.Min.Y)
	for _, g := range polis {
		if len(g) < 3 {
			continue
		}
		p.ras.MoveTo(float32(g[0].x-ox), float32(g[0].y-oy))
		for _, q := range g[1:] {
			p.ras.LineTo(float32(q.x-ox), float32(q.y-oy))
		}
		p.ras.ClosePath()
	}
	a := math.Min(c.A, 1)
	src := image.NewUniform(color.RGBA{uint8(math.Round(c.R * a * 255)), uint8(math.Round(c.G * a * 255)), uint8(math.Round(c.B * a * 255)), uint8(math.Round(a * 255))})
	p.ras.Draw(p.img, caja, src, image.Point{})
}

func (p *pintorRaster) figura(f svg.Figura) {
	if f.Texto != nil {
		p.texto(f.Texto)
		return
	}
	subs := aplanar(escalarSegs(f.Trazado, p.esc))
	if f.Relleno != nil {
		var polis []poligono
		for _, s := range subs {
			if len(s.puntos) >= 3 {
				polis = append(polis, poligono(s.puntos))
			}
		}
		p.rellenar(polis, *f.Relleno)
	}
	if f.Trazo != nil && f.Grosor > 0 {
		w := math.Max(f.Grosor*p.esc, 0.75)
		var gs []float64
		for _, v := range f.Discontinuo {
			gs = append(gs, v*p.esc)
		}
		p.rellenar(contornoTrazo(subs, w, f.Extremo, f.Union, gs), *f.Trazo)
	}
}

func escalarSegs(segs []svg.Segmento, k float64) []svg.Segmento {
	out := make([]svg.Segmento, len(segs))
	for i, s := range segs {
		out[i].Orden = s.Orden
		for j := range s.Puntos {
			out[i].Puntos[j] = svg.Punto{X: s.Puntos[j].X * k, Y: s.Puntos[j].Y * k}
		}
	}
	return out
}

// textoDisposicion calcula la posición de salida y el avance total.
func textoDisposicion(t *svg.Texto, f *Fuente) (x0, y0 float64, gs []Glifo, falta int) {
	gs, falta = f.Glifos(t.Cadena)
	var a float64
	for _, g := range gs {
		a += g.Ancho
	}
	a *= t.Tamano / f.upem
	x0 = t.X
	switch t.Anclaje {
	case svg.Medio:
		x0 -= a / 2
	case svg.Fin:
		x0 -= a
	}
	y0 = t.Y + f.desplazamientoBase(t.LineaBase, t.Tamano)
	return
}

func (p *pintorRaster) texto(t *svg.Texto) {
	if t.Relleno == nil || t.Tamano <= 0 {
		return
	}
	f, exacta, err := ElegirFuente(t.Familia, t.Negrita, t.Cursiva)
	if err != nil {
		return
	}
	if !exacta {
		p.avisos["EXP-FUENTE-APROXIMADA"]++
	}
	x0, y0, gs, falta := textoDisposicion(t, f)
	if falta > 0 {
		p.avisos[AvisoGlifoAusente] += falta
	}
	k := t.Tamano / f.upem
	m := t.Matriz
	var polis []poligono
	pen := 0.0
	for _, g := range gs {
		segs := f.contorno(g.ID)
		var g0 poligono
		var ini pt
		vaciar := func() {
			if len(g0) >= 3 {
				polis = append(polis, g0)
			}
			g0 = nil
		}
		proy := func(a [2]float64) pt {
			lx, ly := x0+(pen+a[0])*k, y0+a[1]*k
			q := m.Aplicar(svg.Punto{X: lx, Y: ly})
			return pt{q.X * p.esc, q.Y * p.esc}
		}
		var cur pt
		for _, s := range segs {
			pa := func(i int) [2]float64 { return [2]float64{float64(s.Args[i].X) / 64, float64(s.Args[i].Y) / 64} }
			switch s.Op {
			case sfnt.SegmentOpMoveTo:
				vaciar()
				cur = proy(pa(0))
				ini = cur
				g0 = poligono{cur}
			case sfnt.SegmentOpLineTo:
				cur = proy(pa(0))
				g0 = append(g0, cur)
			case sfnt.SegmentOpQuadTo:
				c, e := proy(pa(0)), proy(pa(1))
				for i := 1; i <= 6; i++ {
					t := float64(i) / 6
					u := 1 - t
					g0 = append(g0, pt{u*u*cur.x + 2*u*t*c.x + t*t*e.x, u*u*cur.y + 2*u*t*c.y + t*t*e.y})
				}
				cur = e
			case sfnt.SegmentOpCubeTo:
				c1, c2, e := proy(pa(0)), proy(pa(1)), proy(pa(2))
				for i := 1; i <= 8; i++ {
					t := float64(i) / 8
					u := 1 - t
					g0 = append(g0, pt{u*u*u*cur.x + 3*u*u*t*c1.x + 3*u*t*t*c2.x + t*t*t*e.x, u*u*u*cur.y + 3*u*u*t*c1.y + 3*u*t*t*c2.y + t*t*t*e.y})
				}
				cur = e
			}
		}
		_ = ini
		vaciar()
		pen += g.Ancho
	}
	p.rellenar(polis, *t.Relleno)
}

// Rasterizar dibuja la lámina con esc píxeles por unidad. Sin Fondo, el
// resultado es transparente.
func Rasterizar(l Lamina, esc float64) (*image.RGBA, map[string]int, error) {
	d, err := DimensionesImagen(diagrams.Rect{Ancho: l.Ancho, Alto: l.Alto}, OpcionesImagen{Escala: esc})
	if err != nil {
		return nil, nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, d.Ancho, d.Alto))
	p := &pintorRaster{img: img, esc: esc, clip: img.Bounds(), avisos: map[string]int{}}
	if l.Fondo != nil {
		c := *l.Fondo
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{uint8(c.R * 255), uint8(c.G * 255), uint8(c.B * 255), 255}), image.Point{}, draw.Src)
	}
	if r := l.Recorte; r != nil {
		p.clip = p.clip.Intersect(image.Rect(int(math.Floor(r.X*esc)), int(math.Floor(r.Y*esc)), int(math.Ceil((r.X+r.Ancho)*esc)), int(math.Ceil((r.Y+r.Alto)*esc))))
	}
	for _, f := range l.Figuras {
		p.figura(f)
	}
	p.clip = img.Bounds()
	for _, f := range l.Sobre {
		p.figura(f)
	}
	return img, p.avisos, nil
}

func avisosDe(m map[string]int) []Aviso {
	var out []Aviso
	for _, k := range []string{"EXP-FUENTE-APROXIMADA", AvisoGlifoAusente} {
		if n := m[k]; n > 0 {
			out = append(out, Aviso{Codigo: k})
		}
	}
	return out
}

// CodificarPNG rasteriza la lámina y escribe un PNG con canal alfa
// (transparente salvo lo dibujado). Las dimensiones y el tope de memoria
// de RF-041 se comprueban antes de dibujar.
func CodificarPNG(w io.Writer, l Lamina, esc float64) (Dimensiones, error) {
	d, err := DimensionesImagen(diagrams.Rect{Ancho: l.Ancho, Alto: l.Alto}, OpcionesImagen{Escala: esc})
	if err != nil {
		return d, err
	}
	img, av, err := Rasterizar(l, esc)
	if err != nil {
		return d, err
	}
	d.Avisos = append(d.Avisos, avisosDe(av)...)
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	return d, enc.Encode(w, img)
}

// CodificarJPEG escribe un JPEG con la calidad dada (1 a 100) sobre fondo
// blanco.
func CodificarJPEG(w io.Writer, l Lamina, esc float64, calidad int) (Dimensiones, error) {
	if calidad < 1 || calidad > 100 {
		return Dimensiones{}, opcionNoValida("calidad")
	}
	d, err := DimensionesImagen(diagrams.Rect{Ancho: l.Ancho, Alto: l.Alto}, OpcionesImagen{Escala: esc})
	if err != nil {
		return d, err
	}
	blanco := svg.Color{R: 1, G: 1, B: 1, A: 1}
	l.Fondo = &blanco
	img, av, err := Rasterizar(l, esc)
	if err != nil {
		return d, err
	}
	d.Avisos = append(d.Avisos, avisosDe(av)...)
	return d, jpeg.Encode(w, img, &jpeg.Options{Quality: calidad})
}
