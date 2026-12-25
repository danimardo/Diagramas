// Package identidad es la identidad que la persona escribe sobre una
// plantilla de publicación (011 RF-036): logotipo del proyecto, colores,
// tipografía, encabezado, pie, título, descripción y autor. La comparten los
// perfiles, el generador, el escritorio y la CLI. El logotipo es una entrada
// no confiable.
package identidad

import (
	"bytes"
	"image"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	_ "image/jpeg" // formatos admitidos del logotipo
	_ "image/png"

	"diagramas/internal/validation"
)

// Códigos estables (contracts/servicios.md).
const (
	// CodigoIdentidadNoValida: un campo no cumple su formato. Parámetro campo.
	CodigoIdentidadNoValida = "EXP-IDENTIDAD-NO-VALIDA"
	// CodigoLogotipoNoValido: parámetro motivo (ruta, tipo, tamano,
	// dimensiones, contenido o no-encontrado).
	CodigoLogotipoNoValido = "EXP-LOGOTIPO-NO-VALIDO"
)

// Topes del logotipo y de los textos.
const (
	MaxLogotipo    = 2 << 20
	maxLadoPx      = 4096
	maxRuta        = 240
	maxBanda       = 200
	maxTitulo      = 200
	maxDescripcion = 2000
	maxAutor       = 120
)

// Tipografias son las fuentes incrustadas (DS-003).
var Tipografias = []string{"Inter", "JetBrains Mono"}

// Marcadores admitidos en el encabezado y el pie.
var Marcadores = []string{"{titulo}", "{descripcion}", "{autor}", "{fecha}", "{pagina}", "{paginas}"}

var (
	reColor    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	reMarcador = regexp.MustCompile(`\{[^{}]*\}`)
)

// Identidad: un campo vacío es el de la plantilla.
type Identidad struct {
	Logotipo          string `json:"logotipo,omitempty"`
	ColorPrimario     string `json:"colorPrimario,omitempty"`
	ColorAcento       string `json:"colorAcento,omitempty"`
	ColorTexto        string `json:"colorTexto,omitempty"`
	ColorFondo        string `json:"colorFondo,omitempty"`
	TipografiaTitulos string `json:"tipografiaTitulos,omitempty"`
	TipografiaTexto   string `json:"tipografiaTexto,omitempty"`
	Encabezado        string `json:"encabezado,omitempty"`
	Pie               string `json:"pie,omitempty"`
	Titulo            string `json:"titulo,omitempty"`
	Descripcion       string `json:"descripcion,omitempty"`
	Autor             string `json:"autor,omitempty"`
}

// Textos devuelve todos los valores, para las comprobaciones de quien guarda.
func (i Identidad) Textos() []string {
	return []string{i.Logotipo, i.ColorPrimario, i.ColorAcento, i.ColorTexto, i.ColorFondo, i.TipografiaTitulos, i.TipografiaTexto,
		i.Encabezado, i.Pie, i.Titulo, i.Descripcion, i.Autor}
}

func noValida(campo string) error {
	return validation.Nuevo(CodigoIdentidadNoValida, map[string]string{"campo": campo})
}

func logotipoNoValido(motivo string) error {
	return validation.Nuevo(CodigoLogotipoNoValido, map[string]string{"motivo": motivo})
}

// rutaLogotipo: relativa al proyecto, sin unidad, raíz, esquema, «..» ni
// controles, y con extensión PNG o JPEG.
func rutaLogotipo(s string) error {
	if s == "" || len(s) > maxRuta || strings.ContainsAny(s, ":\\") || strings.HasPrefix(s, "/") ||
		strings.ContainsFunc(s, unicode.IsControl) || path.Clean(s) != s || slices.Contains(strings.Split(s, "/"), "..") {
		return logotipoNoValido("ruta")
	}
	if !slices.Contains([]string{".png", ".jpg", ".jpeg"}, strings.ToLower(path.Ext(s))) {
		return logotipoNoValido("tipo")
	}
	return nil
}

func texto(s string, maximo int, multilinea bool) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= maximo && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && (!multilinea || r != '\n' && r != '\r' && r != '\t')
	})
}

// Validar comprueba el formato de los campos; el archivo del logotipo se
// comprueba al leerlo.
func (i Identidad) Validar() error {
	if i.Logotipo != "" && rutaLogotipo(i.Logotipo) != nil {
		return noValida("logotipo")
	}
	for _, c := range []struct{ campo, v string }{{"colorPrimario", i.ColorPrimario}, {"colorAcento", i.ColorAcento}, {"colorTexto", i.ColorTexto}, {"colorFondo", i.ColorFondo}} {
		if c.v != "" && !reColor.MatchString(c.v) {
			return noValida(c.campo)
		}
	}
	for _, c := range []struct{ campo, v string }{{"tipografiaTitulos", i.TipografiaTitulos}, {"tipografiaTexto", i.TipografiaTexto}} {
		if c.v != "" && !slices.Contains(Tipografias, c.v) {
			return noValida(c.campo)
		}
	}
	for _, c := range []struct {
		campo, v   string
		maximo     int
		multilinea bool
	}{{"encabezado", i.Encabezado, maxBanda, false}, {"pie", i.Pie, maxBanda, false}, {"titulo", i.Titulo, maxTitulo, false},
		{"descripcion", i.Descripcion, maxDescripcion, true}, {"autor", i.Autor, maxAutor, false}} {
		if !texto(c.v, c.maximo, c.multilinea) {
			return noValida(c.campo)
		}
	}
	for _, m := range reMarcador.FindAllString(i.Encabezado+" "+i.Pie, -1) {
		if !slices.Contains(Marcadores, m) {
			return noValida("marcador")
		}
	}
	return nil
}

// ValidarLogotipo comprueba la ruta, el tamaño, el formato real y las
// dimensiones. Solo PNG y JPEG: SVG no se admite.
func ValidarLogotipo(ruta string, datos []byte) error {
	if err := rutaLogotipo(ruta); err != nil {
		return err
	}
	if len(datos) > MaxLogotipo {
		return logotipoNoValido("tamano")
	}
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil || (formato != "png" && formato != "jpeg") {
		return logotipoNoValido("contenido")
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxLadoPx || cfg.Height > maxLadoPx {
		return logotipoNoValido("dimensiones")
	}
	if _, _, err = image.Decode(bytes.NewReader(datos)); err != nil {
		return logotipoNoValido("contenido")
	}
	return nil
}

// LeerLogotipo lee y valida el logotipo dentro del proyecto; la raíz impide
// salir de él, también por enlaces.
func LeerLogotipo(raiz *os.Root, ruta string) ([]byte, error) {
	if err := rutaLogotipo(ruta); err != nil {
		return nil, err
	}
	info, err := raiz.Stat(ruta)
	if err != nil || !info.Mode().IsRegular() {
		return nil, logotipoNoValido("no-encontrado")
	}
	f, err := raiz.Open(ruta)
	if err != nil {
		return nil, logotipoNoValido("no-encontrado")
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, MaxLogotipo+1))
	if err != nil {
		return nil, logotipoNoValido("contenido")
	}
	return datos, ValidarLogotipo(ruta, datos)
}
