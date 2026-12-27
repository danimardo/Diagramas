package export

import (
	"strconv"
	"strings"

	"diagramas/internal/exporting/svg"
	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

// CodigoTemaNoValido: nombre de tema desconocido o sin definición.
const CodigoTemaNoValido = "EXP-TEMA-NO-VALIDO"

// Tema de color de las exportaciones (RF-042): independiente del editor.
// El tema claro es el predeterminado.
type Tema struct {
	Nombre   string
	Texto    svg.Color
	Borde    svg.Color
	Relleno  svg.Color
	Cabecera svg.Color
	Relacion svg.Color
	// Fondo: nil es transparente en las imágenes (en el PDF, blanco).
	Fondo *svg.Color
	// Categorias son las ocho de las tablas (011 RF-042b) y Clave el color de
	// la marca de clave primaria. El monocromático no tiene ninguna.
	Categorias []svg.Color
	Clave      svg.Color
}

// categoriasDe lee las categorías del tema de los tokens (DS-004).
func categoriasDe(tema string) []svg.Color {
	tk, err := styles.CargarTokens()
	if err != nil {
		return nil
	}
	var out []svg.Color
	for _, c := range tk.Temas[tema].Categorias {
		out = append(out, hx(c))
	}
	return out
}

// Color desde #rrggbb.
func ColorHex(s string) (svg.Color, bool) {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return svg.Color{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return svg.Color{}, false
	}
	return svg.Color{R: float64(v>>16&255) / 255, G: float64(v>>8&255) / 255, B: float64(v&255) / 255, A: 1}, true
}

func hx(s string) svg.Color { c, _ := ColorHex(s); return c }

// TemaPorNombre resuelve «claro» (y el vacío), «oscuro» y «monocromatico».
// «actual» y «personalizado» no existen en el motor: el primero lo resuelve
// quien llama a «claro» u «oscuro» y el segundo no tiene dónde definirse en
// el perfil de la primera versión.
func TemaPorNombre(n string) (Tema, error) {
	switch n {
	case "", "claro":
		return Tema{Nombre: "claro", Texto: hx("#1f2937"), Borde: hx("#64748b"), Relleno: hx("#f8fafc"), Cabecera: hx("#e2e8f0"), Relacion: hx("#c25b3f"), Categorias: categoriasDe("claro"), Clave: hx("#875700")}, nil
	case "oscuro":
		f := hx("#0f172a")
		return Tema{Nombre: "oscuro", Texto: hx("#e2e8f0"), Borde: hx("#94a3b8"), Relleno: hx("#1e293b"), Cabecera: hx("#334155"), Relacion: hx("#f0876a"), Fondo: &f, Categorias: categoriasDe("oscuro"), Clave: hx("#e3b45c")}, nil
	case "monocromatico":
		return Tema{Nombre: "monocromatico", Texto: hx("#000000"), Borde: hx("#000000"), Relleno: hx("#ffffff"), Cabecera: hx("#d4d4d4"), Relacion: hx("#000000"), Clave: hx("#000000")}, nil
	}
	return Tema{}, validation.Nuevo(CodigoTemaNoValido, map[string]string{"tema": Comentario(n)})
}

// Comentario acota un valor para un parámetro de error.
func Comentario(s string) string {
	if len(s) > 32 {
		s = s[:32]
	}
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}
