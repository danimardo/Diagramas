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
	// Linea es el color de las relaciones: el de la pantalla (DS-002).
	Linea svg.Color
	// Fondo: nil es transparente en las imágenes (en el PDF, blanco).
	Fondo *svg.Color
	// Categorias son las ocho de las tablas (011 RF-042b) y Clave el color de
	// la marca de clave primaria. El monocromático no tiene ninguna.
	Categorias []svg.Color
	Clave      svg.Color
	// Tinta, dentro de una tarjeta con fondo propio, sustituye a los colores de
	// textos, iconos y marcas (005 RF-154a).
	Tinta *svg.Color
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

func lineaDe(tema string) svg.Color {
	tk, err := styles.CargarTokens()
	if err != nil {
		return svg.Color{A: 1}
	}
	return hx(tk.Temas[tema].Relacion)
}

// valor traduce un valor de estilo («token:…» o «#…») al color del tema. El
// monocromático no cambia de color.
func (t Tema) valor(v string) (svg.Color, bool) {
	if v == "" || t.Nombre == "monocromatico" {
		return svg.Color{}, false
	}
	if token, ok := strings.CutPrefix(v, styles.PrefijoToken); ok {
		if n, ok := strings.CutPrefix(token, "cat-"); ok && len(n) == 1 && n[0] >= '0' && n[0] <= '7' && len(t.Categorias) == 8 {
			return t.Categorias[n[0]-'0'], true
		}
		c, ok := map[string]svg.Color{"surface-raised": t.Relleno, "border": t.Borde, "text-primary": t.Texto}[token]
		return c, ok
	}
	h := strings.TrimPrefix(v, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	return ColorHex(h)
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
	// Claro y oscuro usan los colores de tokens.css del sistema de diseño
	// (011 RF-042b); una prueba impide que diverjan.
	switch n {
	case "", "claro":
		return Tema{Nombre: "claro", Texto: hx("#1d1e22"), Borde: hx("#d8d4cd"), Relleno: hx("#ffffff"), Cabecera: hx("#eeece8"), Relacion: hx("#c25b3f"), Linea: lineaDe("claro"), Categorias: categoriasDe("claro"), Clave: hx("#875700")}, nil
	case "oscuro":
		f := hx("#15171a")
		return Tema{Nombre: "oscuro", Texto: hx("#ecebe8"), Borde: hx("#3a3e45"), Relleno: hx("#1a1d21"), Cabecera: hx("#23262b"), Relacion: hx("#f0876a"), Linea: lineaDe("oscuro"), Fondo: &f, Categorias: categoriasDe("oscuro"), Clave: hx("#e3b45c")}, nil
	case "monocromatico":
		return Tema{Nombre: "monocromatico", Texto: hx("#000000"), Borde: hx("#000000"), Relleno: hx("#ffffff"), Cabecera: hx("#d4d4d4"), Relacion: hx("#000000"), Linea: hx("#000000"), Clave: hx("#000000")}, nil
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
