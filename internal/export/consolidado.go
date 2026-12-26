package export

import (
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"

	_ "image/jpeg" // decodificadores del logotipo
	_ "image/png"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/validation"
)

// Textos de los documentos generados. La salida es en español, como el
// producto; el idioma de la interfaz no cambia el contenido exportado.
const (
	textoIndice         = "Índice"
	textoRaiz           = "Documentos"
	textoErrorTitulo    = "Gráfico no disponible"
	textoErrorCuerpo    = "Este documento no se pudo representar y su gráfico se ha sustituido por esta sección. Corrija el documento y vuelva a exportar."
	textoCodigo         = "Código"
	textoFuente         = "Fuente"
	textoFuenteTruncada = "…"
	filasIndice         = 42
	a4Ancho             = 210 * ptPorMM
	a4Alto              = 297 * ptPorMM
)

// seccion agrupa los documentos de una carpeta.
type seccion struct {
	carpeta string
	items   []int // índices en los items
}

type numerado struct {
	item
	num  string // «2.3»
	id   string // «d-5»
	nseq int
}

// preparaConsolidado prepara todos los documentos, en el orden de las
// carpetas y de las rutas, y los numera.
func (g *Generador) prepararTodos(ctx context.Context, c Consolidado) ([]numerado, []seccion, error) {
	docs := slices.Clone(c.Documentos)
	slices.SortStableFunc(docs, func(a, b Documento) int {
		da, db := path.Dir(a.Ruta), path.Dir(b.Ruta)
		switch {
		case da == db:
			return strings.Compare(a.Ruta, b.Ruta)
		case da == ".":
			return -1
		case db == ".":
			return 1
		}
		return strings.Compare(da, db)
	})
	var out []numerado
	var secs []seccion
	for _, d := range docs {
		it, err := g.preparar(ctx, d)
		if err != nil {
			return nil, nil, err
		}
		carpeta := path.Dir(d.Ruta)
		if carpeta == "." || d.Ruta == "" {
			carpeta = ""
		}
		if len(secs) == 0 || secs[len(secs)-1].carpeta != carpeta {
			secs = append(secs, seccion{carpeta: carpeta})
		}
		s := &secs[len(secs)-1]
		n := numerado{item: it, nseq: len(out) + 1, id: "d-" + strconv.Itoa(len(out)+1)}
		n.num = strconv.Itoa(len(secs)) + "." + strconv.Itoa(len(s.items)+1)
		s.items = append(s.items, len(out))
		out = append(out, n)
	}
	return out, secs, nil
}

func (g *Generador) consolidado(ctx context.Context, e exporting.Entrada, c Consolidado, w io.Writer) (exporting.Informe, error) {
	var inf exporting.Informe
	switch e.Formato {
	case "pdf", "html", "md":
	default:
		return inf, validation.Nuevo(CodigoFormatoNoAdmitido, map[string]string{"formato": Comentario(e.Formato)})
	}
	items, secs, err := g.prepararTodos(ctx, c)
	if err != nil {
		return inf, err
	}
	for _, it := range items {
		if !it.ok || it.parcial {
			inf.Incompleto = true
			inf.Omisiones = append(inf.Omisiones, it.doc.ID)
		}
	}
	if e.Formato != "pdf" {
		inf.Avisos = append(inf.Avisos, codigosAvisos(AvisosContraste(g.op.Plantilla, g.op.Tema))...)
	}
	switch e.Formato {
	case "html":
		return inf, g.escribirHTML(w, c, items, secs)
	case "md":
		return inf, g.escribirMD(e, w, c, items, secs)
	}
	return g.escribirPDFConsolidado(&inf, w, c, items, secs)
}

// ---------------------------------------------------------------- colores

type paleta struct{ primario, acento, texto, fondo, tenue svg.Color }

func (g *Generador) paleta() paleta {
	t := g.tema()
	p := paleta{primario: hx("#0f172a"), acento: hx("#c25b3f"), texto: t.Texto, fondo: hx("#ffffff"), tenue: hx("#64748b")}
	if t.Fondo != nil {
		p.fondo, p.primario = *t.Fondo, t.Texto
	}
	if pl := g.op.Plantilla; pl != nil {
		if c, ok := ColorHex(pl.Colores.Primario); ok {
			p.primario = c
		}
		if c, ok := ColorHex(pl.Colores.Acento); ok {
			p.acento = c
		}
		if c, ok := ColorHex(pl.Colores.Texto); ok {
			p.texto = c
		}
		if c, ok := ColorHex(pl.Colores.Fondo); ok {
			p.fondo = c
		}
	}
	return p
}

func cssColor(c svg.Color) string { return hexColor(c) }

// ---------------------------------------------------------------- PDF

type escritorPagina struct {
	l *Lamina
	// titulos y cuerpo son las familias de la plantilla (RF-036).
	titulos, cuerpo string
}

// familia de un texto: el código es siempre de ancho fijo.
func (p escritorPagina) familia(negrita, mono bool) string {
	switch {
	case mono:
		return "JetBrains Mono"
	case negrita && p.titulos != "":
		return p.titulos
	case !negrita && p.cuerpo != "":
		return p.cuerpo
	}
	return "Inter"
}

func (g *Generador) pagina(l *Lamina) escritorPagina {
	p := escritorPagina{l: l}
	if pl := g.op.Plantilla; pl != nil {
		p.titulos, p.cuerpo = pl.Tipografia.Titulos, pl.Tipografia.Texto
	}
	return p
}

func (p escritorPagina) texto(s string, x, y, tam float64, negrita, mono bool, c svg.Color, a svg.Anclaje) {
	if s != "" {
		f := textoFigura(s, x, y, tam, negrita, mono, c, a)
		f.Texto.Familia = p.familia(negrita, mono)
		p.l.Figuras = append(p.l.Figuras, f)
	}
}

// parrafo escribe texto ajustado al ancho y devuelve la «y» siguiente; con
// maxLineas > 0 trunca con «…».
func (p escritorPagina) parrafo(s string, x, y, ancho, tam, inter float64, negrita, mono bool, c svg.Color, maxLineas int) float64 {
	f, _, _ := ElegirFuente(p.familia(negrita, mono), negrita, false)
	n := 0
	for _, linea := range ajustar(f, s, tam, ancho) {
		if maxLineas > 0 && n >= maxLineas {
			p.texto(textoFuenteTruncada, x, y, tam, negrita, mono, c, svg.Inicio)
			return y + inter
		}
		p.texto(linea, x, y, tam, negrita, mono, c, svg.Inicio)
		y += inter
		n++
	}
	return y
}

func ajustar(f *Fuente, s string, tam, ancho float64) []string {
	var out []string
	for parr := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		actual := ""
		for pal := range strings.FieldsSeq(parr) {
			for f.Ancho(pal, tam) > ancho && len([]rune(pal)) > 1 {
				// una palabra más ancha que la línea se parte.
				r := []rune(pal)
				k := len(r)
				for k > 1 && f.Ancho(string(r[:k]), tam) > ancho {
					k--
				}
				if actual != "" {
					out = append(out, actual)
					actual = ""
				}
				out = append(out, string(r[:k]))
				pal = string(r[k:])
			}
			cand := pal
			if actual != "" {
				cand = actual + " " + pal
			}
			if actual != "" && f.Ancho(cand, tam) > ancho {
				out = append(out, actual)
				actual = pal
			} else {
				actual = cand
			}
		}
		out = append(out, actual)
	}
	return out
}

func (g *Generador) laminaA4(pal paleta) Lamina {
	l := Lamina{Ancho: a4Ancho, Alto: a4Alto}
	f := pal.fondo
	if f != hx("#ffffff") {
		l.Fondo = &f
	}
	return l
}

func (g *Generador) escribirPDFConsolidado(inf *exporting.Informe, w io.Writer, c Consolidado, items []numerado, secs []seccion) (exporting.Informe, error) {
	pal := g.paleta()
	margen := 56.0
	plan := make([]PlanPaginas, len(items))
	for i, it := range items {
		if !it.ok {
			continue
		}
		p, err := Paginar(it.escena, g.op.Pagina)
		if err != nil {
			return *inf, err
		}
		plan[i] = p
		for _, a := range p.Avisos {
			inf.Avisos = append(inf.Avisos, a.Codigo)
			if a.Codigo == CodigoTextoIlegible {
				inf.Ilegible = true
			}
		}
	}
	filas := len(items) + len(secs)
	paginasIndice := max((filas+filasIndice-1)/filasIndice, 1)
	// Índices (desde 0) de la portadilla de cada documento.
	inicio := make([]int, len(items))
	defs := make([][]Lamina, len(items))
	n := 1 + paginasIndice
	for i, it := range items {
		inicio[i] = n
		n++
		if it.ok {
			n += len(plan[i].Paginas)
		}
		defs[i] = g.laminasDefiniciones(it.defs, pal)
		n += len(defs[i])
	}
	total := n

	var ls []Lamina
	// Portada.
	portada := g.laminaA4(pal)
	pp := g.pagina(&portada)
	y := 200.0
	if len(g.op.Logotipo) > 0 {
		if cfg, _, err := image.DecodeConfig(strings.NewReader(string(g.op.Logotipo))); err == nil && cfg.Width > 0 {
			h := 56.0
			wl := h * float64(cfg.Width) / float64(cfg.Height)
			portada.Imagenes = append(portada.Imagenes, Imagen{Rect: diagrams.Rect{X: margen, Y: 90, Ancho: wl, Alto: h}, Datos: g.op.Logotipo})
		}
	}
	y = pp.parrafo(c.Titulo, margen, y, a4Ancho-2*margen, 28, 34, true, false, pal.primario, 4)
	y = pp.parrafo(c.Descripcion, margen, y+10, a4Ancho-2*margen, 12, 17, false, false, pal.texto, 12)
	if c.Autor != "" {
		pp.texto(c.Autor, margen, y+24, 11, false, false, pal.tenue, svg.Inicio)
	}
	if c.Fecha != "" {
		pp.texto(c.Fecha, margen, y+42, 11, false, false, pal.tenue, svg.Inicio)
	}
	ls = append(ls, portada)
	// Índice enlazado.
	k := 0
	for pi := range paginasIndice {
		l := g.laminaA4(pal)
		e := g.pagina(&l)
		y := margen + 20
		if pi == 0 {
			e.texto(textoIndice, margen, y, 20, true, false, pal.primario, svg.Inicio)
			y += 30
		}
		cuenta := 0
		for cuenta < filasIndice && k < filas {
			// Cada sección ocupa una fila y luego sus documentos.
			si, di := localizar(secs, k)
			if di < 0 {
				e.texto(nombreCarpeta(secs[si].carpeta, si+1), margen, y, 11, true, false, pal.primario, svg.Inicio)
			} else {
				ix := secs[si].items[di]
				it := items[ix]
				fila := it.num + "  " + it.doc.Nombre
				e.texto(fila, margen+14, y, 10, false, false, pal.texto, svg.Inicio)
				e.texto(strconv.Itoa(inicio[ix]+1), a4Ancho-margen, y, 10, false, false, pal.tenue, svg.Fin)
				l.Enlaces = append(l.Enlaces, Enlace{Rect: diagrams.Rect{X: margen, Y: y - 10, Ancho: a4Ancho - 2*margen, Alto: 14}, Pagina: inicio[ix]})
			}
			y += 16
			k++
			cuenta++
		}
		ls = append(ls, l)
	}
	// Documentos.
	for i, it := range items {
		l := g.laminaA4(pal)
		e := g.pagina(&l)
		y := margen + 20
		if car := path.Dir(it.doc.Ruta); car != "." && car != "" {
			e.texto(car+"/", margen, y-14, 9, false, true, pal.tenue, svg.Inicio)
		}
		y = e.parrafo(it.num+"  "+it.doc.Nombre, margen, y+10, a4Ancho-2*margen, 20, 26, true, false, pal.primario, 3)
		e.texto(it.doc.Ruta+" · "+it.doc.Tipo, margen, y, 9, false, true, pal.tenue, svg.Inicio)
		y = e.parrafo(it.doc.Descripcion, margen, y+22, a4Ancho-2*margen, 11, 16, false, false, pal.texto, 14)
		if !it.ok {
			y += 14
			l.Figuras = append(l.Figuras, rectRelleno(margen, y, a4Ancho-2*margen, 96, pal.acento))
			e.texto(textoErrorTitulo, margen+14, y+28, 13, true, false, pal.acento, svg.Inicio)
			yy := e.parrafo(textoErrorCuerpo, margen+14, y+48, a4Ancho-2*margen-28, 10, 14, false, false, pal.texto, 3)
			e.texto(textoCodigo+": "+it.codigo, margen+14, yy+8, 9, false, true, pal.texto, svg.Inicio)
			y += 120
		}
		if it.fuente != "" {
			e.texto(textoFuente, margen, y+16, 11, true, false, pal.primario, svg.Inicio)
			e.parrafo(it.fuente, margen, y+34, a4Ancho-2*margen, 7.5, 10, false, true, pal.texto, int((a4Alto-y-34-margen)/10))
		}
		l.Enlaces = append(l.Enlaces, Enlace{Rect: diagrams.Rect{X: margen, Y: margen, Ancho: 1, Alto: 1}, Pagina: 1})
		l.Enlaces = l.Enlaces[:0]
		ls = append(ls, l)
		if it.ok {
			for pi := range plan[i].Paginas {
				ls = append(ls, g.laminaPagina(it.item, plan[i], pi))
			}
		}
		ls = append(ls, defs[i]...)
	}
	// Encabezado y pie: los de la plantilla o la numeración sencilla.
	pl := g.op.Plantilla
	if pl == nil {
		pl = &Plantilla{Pie: Banda{Centro: "{pagina} / {paginas}"}, Colores: Colores{Texto: cssColor(pal.tenue)}}
	}
	g.bandas(ls, pl, Valores{Titulo: c.Titulo, Descripcion: c.Descripcion, Autor: c.Autor, Fecha: c.Fecha})
	inf.Avisos = append(inf.Avisos, codigosAvisos(AvisosContraste(g.op.Plantilla, g.op.Tema))...)
	av, err := EscribirPDF(w, DocumentoPDF{Titulo: c.Titulo, Autor: c.Autor, Idioma: "es", PtPorUnidad: 1, Laminas: ls})
	inf.Avisos = append(inf.Avisos, codigosAvisos(av)...)
	_ = total
	return *inf, err
}

func rectRelleno(x, y, w, h float64, borde svg.Color) svg.Figura {
	b := borde
	r := Rectangulo(x, y, w, h)
	return svg.Figura{Trazado: r, Trazo: &b, Grosor: 1.2, Extremo: "butt", Union: "round"}
}

// Rectangulo devuelve el trazado de un rectángulo.
func Rectangulo(x, y, w, h float64) []svg.Segmento {
	return rectangulo(diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h})
}

func localizar(secs []seccion, k int) (si, di int) {
	for si = range secs {
		if k == 0 {
			return si, -1
		}
		k--
		if k < len(secs[si].items) {
			return si, k
		}
		k -= len(secs[si].items)
	}
	return len(secs) - 1, 0
}

func nombreCarpeta(c string, n int) string {
	if c == "" {
		return strconv.Itoa(n) + "  " + textoRaiz
	}
	return strconv.Itoa(n) + "  " + c
}

// ---------------------------------------------------------------- HTML

func (g *Generador) escribirHTML(w io.Writer, c Consolidado, items []numerado, secs []seccion) error {
	pal := g.paleta()
	var cuerpo strings.Builder
	var usadas []*Fuente
	vistas := map[*Fuente]bool{}
	fmtd := func(f string, a ...any) { fmt.Fprintf(&cuerpo, f, a...) }
	esc := html.EscapeString
	fmtd("<header>\n")
	if len(g.op.Logotipo) > 0 {
		fmtd(`<img class="logo" alt="" src="data:%s;base64,%s">`+"\n", mimeImagen(g.op.Logotipo), base64Std(g.op.Logotipo))
	}
	fmtd("<h1>%s</h1>\n<p class=\"descripcion\">%s</p>\n", esc(c.Titulo), esc(c.Descripcion))
	if c.Autor != "" || c.Fecha != "" {
		fmtd("<p class=\"meta\">%s</p>\n", esc(strings.TrimSpace(c.Autor+" · "+c.Fecha)))
	}
	fmtd("</header>\n<nav aria-label=\"%s\">\n<h2>%s</h2>\n<ol>\n", textoIndice, textoIndice)
	for si, s := range secs {
		fmtd("<li class=\"carpeta\">%s\n<ol>\n", esc(strings.TrimSpace(strings.TrimPrefix(nombreCarpeta(s.carpeta, si+1), strconv.Itoa(si+1)))))
		for _, ix := range s.items {
			it := items[ix]
			fmtd("<li><a href=\"#%s\">%s  %s</a></li>\n", it.id, esc(it.num), esc(it.doc.Nombre))
		}
		fmtd("</ol></li>\n")
	}
	fmtd("</ol>\n</nav>\n<main>\n")
	for _, it := range items {
		fmtd("<section id=\"%s\">\n<h2>%s  %s</h2>\n<p class=\"ruta\">%s</p>\n", it.id, esc(it.num), esc(it.doc.Nombre), esc(it.doc.Ruta))
		if it.doc.Descripcion != "" {
			fmtd("<p>%s</p>\n", esc(it.doc.Descripcion))
		}
		if !it.ok {
			fmtd("<div class=\"error\" role=\"alert\"><h3>%s</h3><p>%s</p><p>%s: <code>%s</code></p></div>\n", textoErrorTitulo, textoErrorCuerpo, textoCodigo, esc(it.codigo))
		} else {
			l := LaminaDeDibujo(it.dibujo, MargenImagen)
			if it.parcial {
				l = marcarImagen(l, g.op.Idioma)
			}
			frag, fs, _, err := FragmentoSVG(l)
			if err != nil {
				return err
			}
			for _, f := range fs {
				if !vistas[f] {
					vistas[f] = true
					usadas = append(usadas, f)
				}
			}
			fmtd("<figure>\n%s\n</figure>\n", frag)
		}
		if it.fuente != "" {
			fmtd("<details open><summary>%s</summary><pre>%s</pre></details>\n", textoFuente, esc(it.fuente))
		}
		if len(it.defs) > 0 {
			fmtd("<details open><summary>%s</summary>\n", textoDefiniciones)
			for _, d := range it.defs {
				fmtd("<h3>%s</h3>\n<pre>%s</pre>\n", esc(d.Nombre), esc(d.Texto))
			}
			fmtd("</details>\n")
		}
		fmtd("</section>\n")
	}
	fmtd("</main>\n")
	_, err := fmt.Fprintf(w, "<!DOCTYPE html>\n<html lang=\"es\">\n<head>\n<meta charset=\"utf-8\">\n"+
		"<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; img-src data:; style-src 'unsafe-inline'; font-src data:\">\n"+
		"<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n<title>%s</title>\n<style>\n%s\n"+
		"body{font-family:'%s',sans-serif;color:%s;background:%s;max-width:60rem;margin:2rem auto;padding:0 1rem;line-height:1.5}\n"+
		"h1,h2,h3{color:%s;font-family:'%s',sans-serif}.meta,.ruta{color:%s;font-size:.85rem}.ruta{font-family:'JetBrains Mono',monospace}\n"+
		"a{color:%s}figure{margin:1rem 0;overflow:auto}svg{max-width:100%%;height:auto}\n"+
		".error{border:1.5px solid %s;border-radius:6px;padding:.5rem 1rem}.logo{max-height:4rem}pre{overflow:auto;font-family:'JetBrains Mono',monospace;font-size:.8rem}\n"+
		"nav ol{list-style:none;padding-left:1rem}.carpeta{font-weight:600}.carpeta li{font-weight:400}\n</style>\n</head>\n<body>\n%s</body>\n</html>\n",
		esc(c.Titulo), CSSFuentes(append(usadas, fuentesBase()...)), g.pagina(nil).familia(false, false), cssColor(pal.texto), cssColor(pal.fondo), cssColor(pal.primario), g.pagina(nil).familia(true, false), cssColor(pal.tenue), cssColor(pal.acento), cssColor(pal.acento), cuerpo.String())
	return err
}

func fuentesBase() []*Fuente {
	fs, _ := cargarFuentes()
	if len(fs) < 3 {
		return nil
	}
	return []*Fuente{fs[0], fs[2]}
}

func mimeImagen(d []byte) string {
	if len(d) > 2 && d[0] == 0xff && d[1] == 0xd8 {
		return "image/jpeg"
	}
	return "image/png"
}

// ---------------------------------------------------------------- Markdown

func (g *Generador) escribirMD(e exporting.Entrada, w io.Writer, c Consolidado, items []numerado, secs []seccion) error {
	var b strings.Builder
	base := strings.TrimSuffix(path.Base(e.Destino), path.Ext(e.Destino))
	carpeta := base + "-imagenes"
	mdEsc := strings.NewReplacer("[", `\[`, "]", `\]`, "\n", " ", "\r", " ")
	fmt.Fprintf(&b, "# %s\n\n", mdEsc.Replace(c.Titulo))
	if c.Descripcion != "" {
		fmt.Fprintf(&b, "%s\n\n", c.Descripcion)
	}
	if c.Autor != "" || c.Fecha != "" {
		fmt.Fprintf(&b, "_%s_\n\n", strings.TrimSpace(c.Autor+" · "+c.Fecha))
	}
	fmt.Fprintf(&b, "## %s\n\n", textoIndice)
	for si, s := range secs {
		fmt.Fprintf(&b, "%d. **%s**\n", si+1, mdEsc.Replace(strings.TrimSpace(strings.TrimPrefix(nombreCarpeta(s.carpeta, si+1), strconv.Itoa(si+1)))))
		for _, ix := range s.items {
			it := items[ix]
			fmt.Fprintf(&b, "   - [%s %s](#%s)\n", it.num, mdEsc.Replace(it.doc.Nombre), it.id)
		}
	}
	b.WriteString("\n")
	for _, it := range items {
		fmt.Fprintf(&b, "<a id=\"%s\"></a>\n\n## %s %s\n\n`%s`\n\n", it.id, it.num, mdEsc.Replace(it.doc.Nombre), strings.ReplaceAll(it.doc.Ruta, "`", ""))
		if it.doc.Descripcion != "" {
			fmt.Fprintf(&b, "%s\n\n", it.doc.Descripcion)
		}
		if !it.ok {
			fmt.Fprintf(&b, "> **%s.** %s\n> %s: `%s`\n\n", textoErrorTitulo, textoErrorCuerpo, textoCodigo, it.codigo)
		} else {
			l := g.laminaImagen(it.item)
			d, err := DimensionesImagen(diagrams.Rect{Ancho: l.Ancho, Alto: l.Alto}, g.op.Imagen)
			if err != nil {
				return err
			}
			var png strings.Builder
			if _, err := CodificarPNG(&png, l, d.Escala); err != nil {
				return err
			}
			if g.op.Auxiliar == nil {
				return validation.Nuevo(CodigoFormatoNoAdmitido, map[string]string{"formato": "md-sin-carpeta"})
			}
			nombre := it.id + ".png"
			if err := g.op.Auxiliar(path.Join(path.Dir(e.Destino), carpeta, nombre), []byte(png.String())); err != nil {
				return err
			}
			fmt.Fprintf(&b, "![%s](%s/%s)\n\n", mdEsc.Replace(it.doc.Nombre), carpeta, nombre)
		}
		if it.fuente != "" {
			bloqueMD(&b, "### "+textoFuente, it.fuente)
		}
		if len(it.defs) > 0 {
			fmt.Fprintf(&b, "### %s\n\n", textoDefiniciones)
			for _, d := range it.defs {
				bloqueMD(&b, "#### "+mdEsc.Replace(d.Nombre), d.Texto)
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// bloqueMD escribe un título y su texto en un bloque cuya valla no puede
// cerrarse desde dentro.
func bloqueMD(b *strings.Builder, titulo, texto string) {
	valla := "```"
	for strings.Contains(texto, valla) {
		valla += "`"
	}
	fmt.Fprintf(b, "%s\n\n%s\n%s\n%s\n\n", titulo, valla, texto, valla)
}

func base64Std(d []byte) string { return base64.StdEncoding.EncodeToString(d) }
