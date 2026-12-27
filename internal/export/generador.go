package export

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"math"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/export/webp"
	"diagramas/internal/exporting"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/validation"
)

// Códigos del generador.
const (
	CodigoFormatoNoAdmitido     = "EXP-FORMATO-NO-ADMITIDO"
	CodigoDocumentoNoEncontrado = "EXP-DOCUMENTO-NO-ENCONTRADO"
	// CodigoGraficoFallido: sección de error de un consolidado.
	CodigoGraficoFallido = "EXP-GRAFICO-FALLIDO"
)

// Documento a exportar, ya resuelto por quien llama (servicio o CLI).
type Documento struct {
	ID          string
	Ruta        string // relativa al proyecto, con «/»
	Nombre      string
	Descripcion string
	Tipo        string
}

// Contenido de un documento. Escena o Dibujo (o SVG) dan el gráfico; un
// Codigo sin gráfico indica que el motor no pudo producirlo (diagnóstico de
// error): se convierte en una sección de error (RF-033).
type Contenido struct {
	Escena *diagrams.Escena
	// Visual es lo guardado en el complemento (RF-042c); se aplica a la
	// escena de los diagramas de grafo.
	Visual *Visual
	// Aviso acompaña al gráfico (por ejemplo, un complemento ilegible).
	Aviso string
	// Dibujo ya compuesto; si es nil se deriva de la escena o del SVG.
	Dibujo *svg.Dibujo
	// SVG propio del motor (Mermaid): es la salida SVG tal cual y la fuente
	// de PDF y PNG a través del lector de T029.
	SVG string
	// Fuente del documento: solo se escribe con IncluirFuente (RF-035).
	Fuente string
	// Definiciones SQL de sus objetos: solo con IncluirDefiniciones.
	Definiciones []Definicion
	Codigo       string
	// ConErrores: hay gráfico, pero con este error y posibles omisiones.
	ConErrores string
}

// Proveedor entrega el contenido de un documento. Lo implementan el
// servicio de escritorio y la CLI.
type Proveedor interface {
	Contenido(ctx context.Context, d Documento) (Contenido, error)
}

// Consolidado: varios documentos en un PDF, HTML o Markdown (RF-032).
type Consolidado struct {
	Titulo      string
	Descripcion string
	Autor       string
	Fecha       string // la escribe quien llama: la salida no lleva reloj
	Documentos  []Documento
}

// Opciones del generador.
type Opciones struct {
	Pagina        OpcionesPagina
	Imagen        OpcionesImagen
	Calidad       int // JPEG, 95 por omisión
	Tema          *Tema
	Plantilla     *Plantilla
	Logotipo      []byte // PNG o JPEG de la plantilla, ya leído del proyecto
	Fondo         *svg.Color
	IncluirFuente bool
	// IncluirDefiniciones escribe las definiciones SQL completas (014 RF-058).
	IncluirDefiniciones bool
	// Auxiliar escribe un archivo junto al destino (la carpeta de imágenes
	// del Markdown); la ruta es relativa a la raíz de la exportación.
	Auxiliar func(ruta string, datos []byte) error
	// Parcial: la persona confirmó que un PDF sin gráfico se escriba con su
	// sección de error (RF-053, RF-033).
	Parcial bool
	// Idioma de la marca de un gráfico parcial (es, en, pt o fr); vacío es es.
	Idioma string
}

// Generador implementa exporting.Generar sobre un Proveedor.
type Generador struct {
	p    Proveedor
	docs map[string]Documento
	cons map[string]Consolidado
	op   Opciones
}

// NuevoGenerador crea el generador. cons se indexa por Entrada.Documento.
func NuevoGenerador(p Proveedor, docs []Documento, cons map[string]Consolidado, op Opciones) *Generador {
	m := map[string]Documento{}
	for _, d := range docs {
		m[d.ID] = d
	}
	if op.Pagina == (OpcionesPagina{}) {
		op.Pagina = OpcionesPorOmision()
	}
	if op.Calidad == 0 {
		op.Calidad = 95
	}
	return &Generador{p: p, docs: m, cons: cons, op: op}
}

func (g *Generador) tema() Tema {
	if g.op.Tema != nil {
		return *g.op.Tema
	}
	t, _ := TemaPorNombre("claro")
	return t
}

// item es un documento preparado.
type item struct {
	doc    Documento
	ok     bool
	codigo string
	dibujo *svg.Dibujo
	escena diagrams.Escena
	svg    string
	fuente string
	defs   []Definicion
	avisos []string
	aviso  string
	// parcial: hay gráfico, pero el motor diagnosticó errores (RF-053).
	parcial bool
}

func (g *Generador) preparar(ctx context.Context, d Documento) (item, error) {
	it := item{doc: d}
	c, err := g.p.Contenido(ctx, d)
	if err != nil {
		if ctx.Err() != nil {
			return it, err
		}
		it.codigo = codigoError(err)
		return it, nil
	}
	if g.op.IncluirFuente {
		it.fuente = c.Fuente
	}
	if g.op.IncluirDefiniciones {
		it.defs = c.Definiciones
	}
	switch {
	case c.Dibujo != nil:
		it.dibujo = c.Dibujo
	case c.Escena != nil:
		e, estilos := *c.Escena, map[diagrams.ID]EstiloNodo(nil)
		if !esSecuencia(e) {
			e, estilos = AplicarVisual(e, c.Visual)
		}
		// La paginación usa los mismos límites que el dibujo.
		e = conLimites(e)
		c.Escena = &e
		it.dibujo = DibujoDeEscenaEstilos(e, g.tema(), estilos)
	case c.SVG != "":
		dib, err := svg.Leer(c.SVG, svg.TopesPorOmision)
		if err != nil {
			it.codigo = codigoError(err)
			return it, nil
		}
		it.dibujo = dib
		it.avisos = dib.Avisos
	default:
		it.codigo = c.Codigo
		if it.codigo == "" {
			it.codigo = CodigoGraficoFallido
		}
		return it, nil
	}
	it.svg = c.SVG
	it.aviso = c.Aviso
	it.parcial = c.ConErrores != ""
	if c.Escena != nil {
		it.escena = *c.Escena
	} else {
		it.escena = diagrams.Escena{Limites: diagrams.Rect{Ancho: it.dibujo.Ancho, Alto: it.dibujo.Alto}}
	}
	it.ok = true
	return it, nil
}

func codigoError(err error) string {
	if e, ok := errors.AsType[*validation.Error](err); ok {
		return e.Codigo
	}
	return CodigoGraficoFallido
}

// FijarAuxiliar sustituye el escritor de archivos auxiliares (la carpeta de
// imágenes del Markdown), que solo se conoce al ejecutar.
func (g *Generador) FijarAuxiliar(f func(ruta string, datos []byte) error) { g.op.Auxiliar = f }

// FijarParcial registra la confirmación, que llega al ejecutar.
func (g *Generador) FijarParcial(v bool) { g.op.Parcial = v }

// DimensionesDe calcula el tamaño en píxeles de la imagen de un documento,
// con su margen, sin dibujarla (CA-041). Sin gráfico devuelve su código.
func (g *Generador) DimensionesDe(ctx context.Context, d Documento) (Dimensiones, error) {
	it, err := g.preparar(ctx, d)
	if err != nil {
		return Dimensiones{}, err
	}
	if !it.ok {
		return Dimensiones{}, validation.Nuevo(it.codigo, nil)
	}
	l := g.laminaImagen(it)
	return DimensionesImagen(diagrams.Rect{Ancho: l.Ancho, Alto: l.Alto}, g.op.Imagen)
}

// Generar escribe la salida de una entrada.
func (g *Generador) Generar(ctx context.Context, e exporting.Entrada, w io.Writer) (exporting.Informe, error) {
	if c, ok := g.cons[e.Documento]; ok {
		return g.consolidado(ctx, e, c, w)
	}
	d, ok := g.docs[e.Documento]
	if !ok {
		return exporting.Informe{}, validation.Nuevo(CodigoDocumentoNoEncontrado, nil)
	}
	switch e.Formato {
	case "html", "md":
		return g.consolidado(ctx, e, Consolidado{Titulo: d.Nombre, Descripcion: d.Descripcion, Autor: autorPlantilla(g.op.Plantilla), Documentos: []Documento{d}}, w)
	case "pdf", "svg", "png", "jpeg", "webp":
	default:
		return exporting.Informe{}, validation.Nuevo(CodigoFormatoNoAdmitido, map[string]string{"formato": Comentario(e.Formato)})
	}
	it, err := g.preparar(ctx, d)
	if err != nil {
		return exporting.Informe{}, err
	}
	if !it.ok {
		if e.Formato == "pdf" && g.op.Parcial {
			return g.consolidado(ctx, e, Consolidado{Titulo: d.Nombre, Descripcion: d.Descripcion, Autor: autorPlantilla(g.op.Plantilla), Documentos: []Documento{d}}, w)
		}
		return exporting.Informe{}, validation.Nuevo(it.codigo, nil)
	}
	inf := exporting.Informe{}
	if it.parcial {
		inf.Incompleto, inf.Omisiones = true, []string{d.ID}
	}
	sumar := func(o exporting.Informe, err error) (exporting.Informe, error) {
		o.Incompleto, o.Omisiones = inf.Incompleto, inf.Omisiones
		return o, err
	}
	switch e.Formato {
	case "svg":
		if it.svg != "" && !it.parcial {
			_, err = io.WriteString(w, it.svg)
			return inf, err
		}
		av, err := EscribirSVG(w, g.laminaImagen(it))
		inf.Avisos = codigosAvisos(av)
		if it.aviso != "" {
			inf.Avisos = append(inf.Avisos, it.aviso)
		}
		return inf, err
	case "png", "jpeg", "webp":
		return sumar(conAviso(g.imagen(it, e.Formato, w))(it.aviso))
	}
	return sumar(conAviso(g.pdfIndividual(it, w))(it.aviso))
}

// conAviso añade al informe el aviso que acompaña al gráfico.
func conAviso(inf exporting.Informe, err error) func(string) (exporting.Informe, error) {
	return func(aviso string) (exporting.Informe, error) {
		if aviso != "" {
			inf.Avisos = append(inf.Avisos, aviso)
		}
		return inf, err
	}
}

func autorPlantilla(p *Plantilla) string {
	if p == nil {
		return ""
	}
	return p.Autor
}

func codigosAvisos(av []Aviso) []string {
	var out []string
	for _, a := range av {
		out = append(out, a.Codigo)
	}
	return out
}

func (g *Generador) laminaImagen(it item) Lamina {
	l := LaminaDeDibujo(it.dibujo, MargenImagen)
	l.Fondo = g.fondoImagen()
	if it.parcial {
		l = marcarImagen(l, g.op.Idioma)
	}
	return l
}

func (g *Generador) fondoImagen() *svg.Color {
	if g.op.Fondo != nil {
		return g.op.Fondo
	}
	return g.tema().Fondo
}

func (g *Generador) imagen(it item, formato string, w io.Writer) (exporting.Informe, error) {
	var inf exporting.Informe
	l := g.laminaImagen(it)
	d, err := DimensionesImagen(diagrams.Rect{Ancho: l.Ancho, Alto: l.Alto}, g.op.Imagen)
	if err != nil {
		return inf, err
	}
	var av []Aviso
	switch formato {
	case "png":
		var dd Dimensiones
		dd, err = CodificarPNG(w, l, d.Escala)
		av = dd.Avisos
	case "jpeg":
		var dd Dimensiones
		dd, err = CodificarJPEG(w, l, d.Escala, g.op.Calidad)
		av = dd.Avisos
	default:
		var img *image.RGBA
		var m map[string]int
		img, m, err = Rasterizar(l, d.Escala)
		if err == nil {
			err = webp.Codificar(w, img)
		}
		av = avisosDe(m)
	}
	for _, a := range d.Avisos {
		inf.Avisos = append(inf.Avisos, a.Codigo)
	}
	inf.Avisos = append(inf.Avisos, codigosAvisos(av)...)
	return inf, err
}

// pt de una medida en milímetros.
const ptPorMM = 72 / 25.4

func (g *Generador) pdfIndividual(it item, w io.Writer) (exporting.Informe, error) {
	var inf exporting.Informe
	plan, err := Paginar(it.escena, g.op.Pagina)
	if err != nil {
		return inf, err
	}
	for _, a := range plan.Avisos {
		inf.Avisos = append(inf.Avisos, a.Codigo)
		if a.Codigo == CodigoTextoIlegible {
			inf.Ilegible = true
		}
	}
	var ls []Lamina
	for i := range plan.Paginas {
		ls = append(ls, g.laminaPagina(it, plan, i))
	}
	if p := g.op.Plantilla; p != nil {
		v := Valores{Titulo: it.doc.Nombre, Descripcion: it.doc.Descripcion, Autor: p.Autor}
		g.bandas(ls, p, v)
	}
	ls = append(ls, g.laminasDefiniciones(it.defs, g.paleta())...)
	inf.Avisos = append(inf.Avisos, codigosAvisos(AvisosContraste(g.op.Plantilla, g.op.Tema))...)
	av, err := EscribirPDF(w, DocumentoPDF{Titulo: it.doc.Nombre, Autor: autorPlantilla(g.op.Plantilla), Idioma: "es", PtPorUnidad: 1, Laminas: ls})
	inf.Avisos = append(inf.Avisos, codigosAvisos(av)...)
	return inf, err
}

// laminaPagina compone una página del plan: el recorte de la escena a su
// escala, dentro de los márgenes y con las marcas de continuidad.
func (g *Generador) laminaPagina(it item, plan PlanPaginas, i int) Lamina {
	pg := plan.Paginas[i]
	W, H := pg.AnchoMM*ptPorMM, pg.AltoMM*ptPorMM
	mg := MargenMM * ptPorMM
	k := pg.Escala * MMPorUnidad * ptPorMM
	ox, oy := pg.Recorte.X-it.escena.Limites.X, pg.Recorte.Y-it.escena.Limites.Y
	tx, ty := mg-ox*k, mg-oy*k
	if pg.Recorte == it.escena.Limites || pg.VistaGeneral {
		// Una escena entera se centra en el área útil.
		tx += math.Max((W-2*mg-pg.Recorte.Ancho*k)/2, 0)
		ty += math.Max((H-2*mg-pg.Recorte.Alto*k)/2, 0)
	}
	l := Lamina{Ancho: W, Alto: H, Recorte: &diagrams.Rect{X: mg, Y: mg, Ancho: W - 2*mg, Alto: H - 2*mg}}
	if t := g.tema(); t.Fondo != nil {
		l.Fondo = t.Fondo
	}
	l.Figuras = Colocar(it.dibujo.Figuras, svg.Matriz{k, 0, 0, k, tx, ty})
	acento := g.tema().Relacion
	for _, m := range plan.Marcas {
		if m.Pagina != i {
			continue
		}
		x := (m.Punto.X-it.escena.Limites.X)*k + tx
		y := (m.Punto.Y-it.escena.Limites.Y)*k + ty
		c := acento
		l.Figuras = append(l.Figuras, circulo4(x, y, 3, c), textoFigura("p. "+strconv.Itoa(m.Destino+1)+" »", x+5, y-3, 7, true, false, c, svg.Inicio))
	}
	if it.parcial {
		marcarPagina(&l, g.op.Idioma)
	}
	return l
}

func circulo4(x, y, r float64, c svg.Color) svg.Figura {
	const q = 0.5522847498
	p := func(a, b float64) svg.Punto { return svg.Punto{X: a, Y: b} }
	return svg.Figura{Relleno: &c, Trazado: []svg.Segmento{
		{Orden: svg.Mover, Puntos: [3]svg.Punto{p(x+r, y)}},
		{Orden: svg.Cubica, Puntos: [3]svg.Punto{p(x+r, y+q*r), p(x+q*r, y+r), p(x, y+r)}},
		{Orden: svg.Cubica, Puntos: [3]svg.Punto{p(x-q*r, y+r), p(x-r, y+q*r), p(x-r, y)}},
		{Orden: svg.Cubica, Puntos: [3]svg.Punto{p(x-r, y-q*r), p(x-q*r, y-r), p(x, y-r)}},
		{Orden: svg.Cubica, Puntos: [3]svg.Punto{p(x+q*r, y-r), p(x+r, y-q*r), p(x+r, y)}},
		{Orden: svg.Cerrar},
	}}
}

func textoFigura(s string, x, y, tam float64, negrita, mono bool, c svg.Color, a svg.Anclaje) svg.Figura {
	fam := "Inter"
	if mono {
		fam = "JetBrains Mono"
	}
	return svg.Figura{Texto: &svg.Texto{Cadena: s, X: x, Y: y, Matriz: svg.Identidad, Tamano: tam, Familia: fam, Negrita: negrita, Anclaje: a, Relleno: &c}}
}

// bandas escribe el encabezado y el pie de la plantilla en cada lámina.
func (g *Generador) bandas(ls []Lamina, p *Plantilla, v Valores) {
	txt, ok := ColorHex(p.Colores.Texto)
	if !ok {
		txt = g.paleta().texto
	}
	for i := range ls {
		v.Pagina, v.Paginas = i+1, len(ls)
		l := &ls[i]
		for fila, b := range []Banda{p.Encabezado, p.Pie} {
			y := 20.0
			if fila == 1 {
				y = l.Alto - 14
			}
			ts := b.Componer(v)
			for col, s := range ts {
				if s == "" {
					continue
				}
				x, a := 28.0, svg.Inicio
				switch col {
				case 1:
					x, a = l.Ancho/2, svg.Medio
				case 2:
					x, a = l.Ancho-28, svg.Fin
				}
				f := textoFigura(s, x, y, 8, false, false, txt, a)
				if p.Tipografia.Texto != "" {
					f.Texto.Familia = p.Tipografia.Texto
				}
				l.Sobre = append(l.Sobre, f)
			}
		}
	}
}

// Previa de una página (UI-SCR-006): PNG de la página pagina (desde 0) del
// PDF del documento y el número total de páginas. ancho es el ancho en
// píxeles de la imagen, entre 100 y 2000.
func (g *Generador) Previsualizar(ctx context.Context, d Documento, pagina, ancho int) ([]byte, int, error) {
	if ancho < 100 || ancho > 2000 {
		return nil, 0, opcionNoValida("ancho")
	}
	it, err := g.preparar(ctx, d)
	if err != nil {
		return nil, 0, err
	}
	if !it.ok {
		return nil, 0, validation.Nuevo(it.codigo, nil)
	}
	plan, err := Paginar(it.escena, g.op.Pagina)
	if err != nil {
		return nil, 0, err
	}
	if pagina < 0 || pagina >= len(plan.Paginas) {
		return nil, len(plan.Paginas), opcionNoValida("pagina")
	}
	l := g.laminaPagina(it, plan, pagina)
	l.Fondo = g.paleta().fondoPtr()
	var b bytes.Buffer
	if _, err := CodificarPNG(&b, l, float64(ancho)/l.Ancho); err != nil {
		return nil, 0, err
	}
	return b.Bytes(), len(plan.Paginas), nil
}

func (p paleta) fondoPtr() *svg.Color { f := p.fondo; return &f }
