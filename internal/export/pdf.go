package export

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"diagramas/internal/exporting/svg"
	"diagramas/internal/validation"
)

// CodigoPDFNoValido: el documento no se puede escribir.
const CodigoPDFNoValido = "EXP-PDF-NO-VALIDO"

func num(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	s := strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
	if s == "-0" {
		return "0"
	}
	return s
}

// hexUTF16 escribe una cadena de texto como cadena hexadecimal UTF-16BE con
// marca de orden: no necesita escapes.
func hexUTF16(s string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(s)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	b.WriteString(">")
	return b.String()
}

// cadenaPDF escribe una cadena literal ASCII con escape de «(», «)» y «\».
func cadenaPDF(s string) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r > 0x7e:
			b.WriteByte('?')
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(')')
	return b.String()
}

type pdfFuente struct {
	f    *Fuente
	usos map[uint16]rune
	id   int
}

type pdfImagen struct {
	datos     []byte
	ancho     int
	alto      int
	jpeg      bool
	id, smask int
}

type pdfEstado struct {
	imagenes []*pdfImagen
	fuentes  []*pdfFuente
	gs       map[string]int // alfa → índice
	gsOrden  []string
	avisos   map[string]int
}

func (e *pdfEstado) fuente(f *Fuente) *pdfFuente {
	for _, x := range e.fuentes {
		if x.f == f {
			return x
		}
	}
	x := &pdfFuente{f: f, usos: map[uint16]rune{}}
	e.fuentes = append(e.fuentes, x)
	return x
}

func trazadoPDF(b *bytes.Buffer, segs []svg.Segmento) {
	for _, s := range segs {
		switch s.Orden {
		case svg.Mover:
			fmt.Fprintf(b, "%s %s m\n", num(s.Puntos[0].X), num(s.Puntos[0].Y))
		case svg.Linea:
			fmt.Fprintf(b, "%s %s l\n", num(s.Puntos[0].X), num(s.Puntos[0].Y))
		case svg.Cubica:
			fmt.Fprintf(b, "%s %s %s %s %s %s c\n", num(s.Puntos[0].X), num(s.Puntos[0].Y), num(s.Puntos[1].X), num(s.Puntos[1].Y), num(s.Puntos[2].X), num(s.Puntos[2].Y))
		case svg.Cerrar:
			b.WriteString("h\n")
		}
	}
}

func colorPDF(c svg.Color, trazo bool) string {
	op := "rg"
	if trazo {
		op = "RG"
	}
	return fmt.Sprintf("%s %s %s %s\n", num(c.R), num(c.G), num(c.B), op)
}

func (e *pdfEstado) figura(b *bytes.Buffer, f svg.Figura) {
	if f.Texto != nil {
		e.texto(b, f.Texto)
		return
	}
	if len(f.Trazado) == 0 || (f.Relleno == nil && f.Trazo == nil) {
		return
	}
	b.WriteString("q\n")
	var ca, cA float64 = 1, 1
	if f.Relleno != nil {
		ca = f.Relleno.A
		fmt.Fprint(b, colorPDF(*f.Relleno, false))
	}
	if f.Trazo != nil {
		cA = f.Trazo.A
		fmt.Fprint(b, colorPDF(*f.Trazo, true))
		fmt.Fprintf(b, "%s w\n", num(math.Max(f.Grosor, 0)))
		switch f.Extremo {
		case "round":
			b.WriteString("1 J\n")
		case "square":
			b.WriteString("2 J\n")
		}
		switch f.Union {
		case "round":
			b.WriteString("1 j\n")
		case "bevel":
			b.WriteString("2 j\n")
		}
		if len(f.Discontinuo) > 0 {
			var ps []string
			for _, v := range f.Discontinuo {
				ps = append(ps, num(v))
			}
			fmt.Fprintf(b, "[%s] 0 d\n", strings.Join(ps, " "))
		}
	}
	if (f.Relleno != nil && ca < 1) || (f.Trazo != nil && cA < 1) {
		// Un solo estado gráfico con ambos alfas.
		k := num(ca) + "/" + num(cA)
		if _, ok := e.gs[k]; !ok {
			e.gs[k] = len(e.gsOrden) + 1
			e.gsOrden = append(e.gsOrden, k)
		}
		fmt.Fprintf(b, "/G%d gs\n", e.gs[k])
	}
	trazadoPDF(b, f.Trazado)
	switch {
	case f.Relleno != nil && f.Trazo != nil:
		b.WriteString("B\n")
	case f.Relleno != nil:
		b.WriteString("f\n")
	default:
		b.WriteString("S\n")
	}
	b.WriteString("Q\n")
}

func (e *pdfEstado) texto(b *bytes.Buffer, t *svg.Texto) {
	if t.Relleno == nil || t.Tamano <= 0 || t.Cadena == "" {
		return
	}
	f, exacta, err := ElegirFuente(t.Familia, t.Negrita, t.Cursiva)
	if err != nil {
		return
	}
	if !exacta {
		e.avisos["EXP-FUENTE-APROXIMADA"]++
	}
	x0, y0, gs, falta := textoDisposicion(t, f)
	if falta > 0 {
		e.avisos[AvisoGlifoAusente] += falta
	}
	pf := e.fuente(f)
	var hex strings.Builder
	for _, g := range gs {
		if r, ok := pf.usos[g.ID]; !ok || g.Runa < r {
			pf.usos[g.ID] = g.Runa
		}
		fmt.Fprintf(&hex, "%04X", g.ID)
	}
	// Texto en el eje Y hacia abajo: se voltea el glifo.
	m := t.Matriz.Por(svg.Matriz{1, 0, 0, -1, x0, y0})
	b.WriteString("q\n")
	fmt.Fprint(b, colorPDF(*t.Relleno, false))
	if t.Relleno.A < 1 {
		k := num(t.Relleno.A) + "/" + num(t.Relleno.A)
		if _, ok := e.gs[k]; !ok {
			e.gs[k] = len(e.gsOrden) + 1
			e.gsOrden = append(e.gsOrden, k)
		}
		fmt.Fprintf(b, "/G%d gs\n", e.gs[k])
	}
	fmt.Fprintf(b, "BT\n/F%d %s Tf\n%s %s %s %s %s %s Tm\n<%s> Tj\nET\nQ\n", pf.index(e), num(t.Tamano),
		num(m[0]), num(m[1]), num(m[2]), num(m[3]), num(m[4]), num(m[5]), hex.String())
}

func (p *pdfFuente) index(e *pdfEstado) int {
	for i, x := range e.fuentes {
		if x == p {
			return i + 1
		}
	}
	return 0
}

type pdfObjetos struct {
	buf     bytes.Buffer
	offsets []int
}

func (o *pdfObjetos) nuevo() int {
	o.offsets = append(o.offsets, -1)
	return len(o.offsets)
}

func (o *pdfObjetos) escribir(id int, cuerpo string) {
	o.offsets[id-1] = o.buf.Len()
	fmt.Fprintf(&o.buf, "%d 0 obj\n%s\nendobj\n", id, cuerpo)
}

func (o *pdfObjetos) flujo(id int, dict string, datos []byte, comprimir bool) error {
	if comprimir {
		var z bytes.Buffer
		zw, err := zlib.NewWriterLevel(&z, zlib.BestCompression)
		if err != nil {
			return err
		}
		if _, err := zw.Write(datos); err != nil {
			return err
		}
		if err := zw.Close(); err != nil {
			return err
		}
		datos = z.Bytes()
		dict += " /Filter /FlateDecode"
	}
	o.offsets[id-1] = o.buf.Len()
	fmt.Fprintf(&o.buf, "%d 0 obj\n<< %s /Length %d >>\nstream\n", id, dict, len(datos))
	o.buf.Write(datos)
	o.buf.WriteString("\nendstream\nendobj\n")
	return nil
}

func pdfNoValido(campo string) error {
	return validation.Nuevo(CodigoPDFNoValido, map[string]string{"campo": campo})
}

// EscribirPDF escribe el documento: una página por lámina, texto real con
// las fuentes incrustadas completas (permiso OS/2 comprobado), ToUnicode
// para buscarlo y copiarlo y sin fechas ni identificadores, de modo que la
// salida es idéntica byte a byte. Devuelve los avisos de pintura.
func EscribirPDF(w io.Writer, doc DocumentoPDF) ([]Aviso, error) {
	if len(doc.Laminas) == 0 {
		return nil, pdfNoValido("laminas")
	}
	k := doc.PtPorUnidad
	if !(k > 0) || math.IsInf(k, 0) {
		return nil, pdfNoValido("escala")
	}
	e := &pdfEstado{gs: map[string]int{}, avisos: map[string]int{}}
	// Contenidos primero: así se conocen las fuentes y los estados.
	contenidos := make([][]byte, len(doc.Laminas))
	for i, l := range doc.Laminas {
		if !(l.Ancho > 0 && l.Alto > 0) || l.Ancho*k > 14400 || l.Alto*k > 14400 {
			return nil, pdfNoValido("pagina")
		}
		var b bytes.Buffer
		fmt.Fprintf(&b, "%s 0 0 %s 0 %s cm\n", num(k), num(-k), num(l.Alto*k))
		if l.Fondo != nil {
			fmt.Fprintf(&b, "%s%s 0 %s %s re f\n", colorPDF(*l.Fondo, false), "0", num(l.Ancho), num(l.Alto))
		}
		if r := l.Recorte; r != nil {
			fmt.Fprintf(&b, "q\n%s %s %s %s re W n\n", num(r.X), num(r.Y), num(r.Ancho), num(r.Alto))
		}
		for _, f := range l.Figuras {
			e.figura(&b, f)
		}
		if l.Recorte != nil {
			b.WriteString("Q\n")
		}
		for _, f := range l.Sobre {
			e.figura(&b, f)
		}
		for _, im := range l.Imagenes {
			n, err := e.imagen(im.Datos)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "q\n%s 0 0 %s %s %s cm\n/I%d Do\nQ\n", num(im.Rect.Ancho), num(-im.Rect.Alto), num(im.Rect.X), num(im.Rect.Y+im.Rect.Alto), n)
		}
		contenidos[i] = b.Bytes()
	}
	o := &pdfObjetos{}
	catalogo, paginas := o.nuevo(), o.nuevo()
	pagIDs := make([]int, len(doc.Laminas))
	conIDs := make([]int, len(doc.Laminas))
	for i := range doc.Laminas {
		pagIDs[i], conIDs[i] = o.nuevo(), o.nuevo()
	}
	recursos, info := o.nuevo(), o.nuevo()
	o.buf.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	cat := fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R", paginas)
	if doc.Idioma != "" {
		cat += " /Lang " + cadenaPDF(doc.Idioma)
	}
	o.escribir(catalogo, cat+" >>")
	var kids []string
	for _, id := range pagIDs {
		kids = append(kids, fmt.Sprintf("%d 0 R", id))
	}
	o.escribir(paginas, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(kids)))
	for i, l := range doc.Laminas {
		var an strings.Builder
		for _, en := range l.Enlaces {
			if en.Pagina < 0 || en.Pagina >= len(pagIDs) {
				return nil, pdfNoValido("enlace")
			}
			fmt.Fprintf(&an, "<< /Type /Annot /Subtype /Link /Rect [%s %s %s %s] /Border [0 0 0] /Dest [%d 0 R /Fit] >> ",
				num(en.Rect.X*k), num((l.Alto-en.Rect.Y-en.Rect.Alto)*k), num((en.Rect.X+en.Rect.Ancho)*k), num((l.Alto-en.Rect.Y)*k), pagIDs[en.Pagina])
		}
		annots := ""
		if an.Len() > 0 {
			annots = " /Annots [" + an.String() + "]"
		}
		o.escribir(pagIDs[i], fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources %d 0 R /Contents %d 0 R%s >>",
			paginas, num(l.Ancho*k), num(l.Alto*k), recursos, conIDs[i], annots))
		if err := o.flujo(conIDs[i], "", contenidos[i], true); err != nil {
			return nil, err
		}
	}
	// Fuentes.
	var fr, gr strings.Builder
	for i, pf := range e.fuentes {
		t0, d, desc, fich, tu := o.nuevo(), o.nuevo(), o.nuevo(), o.nuevo(), o.nuevo()
		pf.id = t0
		fmt.Fprintf(&fr, "/F%d %d 0 R ", i+1, t0)
		f := pf.f
		o.escribir(t0, fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", f.Nombre, d, tu))
		gids := make([]int, 0, len(pf.usos))
		for g := range pf.usos {
			gids = append(gids, int(g))
		}
		sort.Ints(gids)
		var wv strings.Builder
		for _, g := range gids {
			fmt.Fprintf(&wv, "%d [%s] ", g, num(math.Round(f.avances[g]*1000/f.upem)))
		}
		o.escribir(d, fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /DW 0 /W [%s] /CIDToGIDMap /Identity >>", f.Nombre, desc, wv.String()))
		s := 1000 / f.upem
		o.escribir(desc, fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags 4 /FontBBox [%s %s %s %s] /ItalicAngle 0 /Ascent %s /Descent %s /CapHeight %s /StemV 80 /FontFile2 %d 0 R >>",
			f.Nombre, num(f.bbox[0]*s), num(f.bbox[1]*s), num(f.bbox[2]*s), num(f.bbox[3]*s), num(f.ascenso*s), num(-f.descenso*s), num(f.ascenso*s*0.7), fich))
		if err := o.flujo(fich, fmt.Sprintf("/Length1 %d", len(f.Datos)), f.Datos, true); err != nil {
			return nil, err
		}
		var cm strings.Builder
		cm.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
		for i := 0; i < len(gids); i += 100 {
			fin := min(i+100, len(gids))
			fmt.Fprintf(&cm, "%d beginbfchar\n", fin-i)
			for _, g := range gids[i:fin] {
				r := pf.usos[uint16(g)] //nolint:gosec // g viene de un glifo de 16 bits
				var us strings.Builder
				for _, u := range utf16.Encode([]rune{r}) {
					fmt.Fprintf(&us, "%04X", u)
				}
				fmt.Fprintf(&cm, "<%04X> <%s>\n", g, us.String())
			}
			cm.WriteString("endbfchar\n")
		}
		cm.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
		if err := o.flujo(tu, "", []byte(cm.String()), true); err != nil {
			return nil, err
		}
	}
	for i, k := range e.gsOrden {
		ca, cA, _ := strings.Cut(k, "/")
		if cA == "" {
			cA = ca
		}
		fmt.Fprintf(&gr, "/G%d << /ca %s /CA %s >> ", i+1, ca, cA)
	}
	var xo strings.Builder
	for i, im := range e.imagenes {
		im.id = o.nuevo()
		fmt.Fprintf(&xo, "/I%d %d 0 R ", i+1, im.id)
		if !im.jpeg {
			im.smask = o.nuevo()
		}
	}
	for _, im := range e.imagenes {
		if err := o.imagenXObject(im); err != nil {
			return nil, err
		}
	}
	o.escribir(recursos, fmt.Sprintf("<< /ProcSet [/PDF /Text /ImageC /ImageB] /Font << %s>> /ExtGState << %s>> /XObject << %s>> >>", fr.String(), gr.String(), xo.String()))
	meta := "<< /Producer " + cadenaPDF("Diagramas")
	if doc.Titulo != "" {
		meta += " /Title " + hexUTF16(doc.Titulo)
	}
	if doc.Autor != "" {
		meta += " /Author " + hexUTF16(doc.Autor)
	}
	o.escribir(info, meta+" >>")
	xref := o.buf.Len()
	fmt.Fprintf(&o.buf, "xref\n0 %d\n0000000000 65535 f \n", len(o.offsets)+1)
	for _, off := range o.offsets {
		fmt.Fprintf(&o.buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&o.buf, "trailer\n<< /Size %d /Root %d 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(o.offsets)+1, catalogo, info, xref)
	if _, err := w.Write(o.buf.Bytes()); err != nil {
		return nil, err
	}
	return avisosDe(e.avisos), nil
}

// imagen registra un PNG o JPEG y devuelve su número de recurso.
func (e *pdfEstado) imagen(datos []byte) (int, error) {
	for i, x := range e.imagenes {
		if bytes.Equal(x.datos, datos) {
			return i + 1, nil
		}
	}
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > 64<<20 {
		return 0, pdfNoValido("imagen")
	}
	im := &pdfImagen{datos: datos, ancho: cfg.Width, alto: cfg.Height}
	if formato == "jpeg" {
		// El JPEG se incrusta tal cual si es RGB o gris.
		if _, err := jpeg.DecodeConfig(bytes.NewReader(datos)); err != nil {
			return 0, pdfNoValido("imagen")
		}
		im.jpeg = true
	} else if formato != "png" {
		return 0, pdfNoValido("imagen")
	}
	e.imagenes = append(e.imagenes, im)
	return len(e.imagenes), nil
}

func (o *pdfObjetos) imagenXObject(im *pdfImagen) error {
	if im.jpeg {
		img, err := jpeg.Decode(bytes.NewReader(im.datos))
		if err != nil {
			return pdfNoValido("imagen")
		}
		cs := "/DeviceRGB"
		if _, ok := img.(*image.Gray); ok {
			cs = "/DeviceGray"
		}
		if _, ok := img.(*image.CMYK); ok {
			return pdfNoValido("imagen")
		}
		return o.flujo(im.id, fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /DCTDecode", im.ancho, im.alto, cs), im.datos, false)
	}
	img, err := png.Decode(bytes.NewReader(im.datos))
	if err != nil {
		return pdfNoValido("imagen")
	}
	r := img.Bounds()
	rgb := make([]byte, 0, im.ancho*im.alto*3)
	alfa := make([]byte, 0, im.ancho*im.alto)
	opaca := true
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			rgb = append(rgb, c.R, c.G, c.B)
			alfa = append(alfa, c.A)
			if c.A != 255 {
				opaca = false
			}
		}
	}
	extra := ""
	if !opaca {
		extra = fmt.Sprintf(" /SMask %d 0 R", im.smask)
		if err := o.flujo(im.smask, fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8", im.ancho, im.alto), alfa, true); err != nil {
			return err
		}
	} else {
		// El objeto reservado para la máscara queda como un nulo válido.
		o.escribir(im.smask, "null")
	}
	return o.flujo(im.id, fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8%s", im.ancho, im.alto, extra), rgb, true)
}
