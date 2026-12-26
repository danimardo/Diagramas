package export

import (
	"bytes"
	"context"
	"image"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting"
	"diagramas/internal/exporting/svg"
)

// 011 RF-053 (26-12-2026): un gráfico parcial se exporta con la marca visible
// «Incompleto»; uno completo, sin ella.

type unProveedor struct{ errores string }

func (p unProveedor) Contenido(context.Context, Documento) (Contenido, error) {
	e := diagrams.Escena{Limites: diagrams.Rect{Ancho: 40, Alto: 30}, Elementos: []diagrams.Elemento{{ID: "a", Geometria: diagrams.Rect{Ancho: 40, Alto: 30}, Etiqueta: "a"}}}
	return Contenido{Escena: &e, ConErrores: p.errores}, nil
}

func salidaDe(t *testing.T, errores, formato string) (exporting.Informe, []byte) {
	t.Helper()
	g := NuevoGenerador(unProveedor{errores}, []Documento{{ID: "d", Ruta: "d.dbml", Nombre: "d", Tipo: "dbml"}}, nil, Opciones{Auxiliar: func(string, []byte) error { return nil }})
	var b bytes.Buffer
	inf, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d", Formato: formato, Destino: "d." + formato}, &b)
	if err != nil {
		t.Fatal(err)
	}
	return inf, b.Bytes()
}

func TestParcialMarcaSVGyHTML(t *testing.T) {
	for _, formato := range []string{"svg", "html"} {
		inf, parcial := salidaDe(t, "DBML-SINTAXIS", formato)
		_, completo := salidaDe(t, "", formato)
		if !inf.Incompleto || !strings.Contains(string(parcial), ">Incompleto</text>") {
			t.Errorf("%s parcial sin marca", formato)
		}
		if strings.Contains(string(completo), "Incompleto") {
			t.Errorf("%s completo con marca", formato)
		}
	}
}

func TestParcialMarcaImagenes(t *testing.T) {
	for _, formato := range []string{"png", "jpeg", "webp"} {
		_, parcial := salidaDe(t, "DBML-SINTAXIS", formato)
		_, completo := salidaDe(t, "", formato)
		if bytes.Equal(parcial, completo) {
			t.Errorf("%s parcial idéntico al completo", formato)
		}
		if formato == "webp" {
			continue
		}
		p, _, errP := image.DecodeConfig(bytes.NewReader(parcial))
		c, _, errC := image.DecodeConfig(bytes.NewReader(completo))
		// La marca va en una franja propia: no tapa el dibujo y cabe entera.
		if errP != nil || errC != nil || p.Height <= c.Height || p.Width < c.Width {
			t.Errorf("%s: %dx%d frente a %dx%d (%v %v)", formato, p.Width, p.Height, c.Width, c.Height, errP, errC)
		}
	}
	// Las dimensiones que se anuncian son las que se escriben.
	g := NuevoGenerador(unProveedor{"DBML-SINTAXIS"}, nil, nil, Opciones{})
	d, err := g.DimensionesDe(t.Context(), Documento{ID: "d"})
	_, png := salidaDe(t, "DBML-SINTAXIS", "png")
	cfg, _, _ := image.DecodeConfig(bytes.NewReader(png))
	if err != nil || d.Alto != cfg.Height || d.Ancho != cfg.Width {
		t.Errorf("dimensiones %+v frente a %dx%d %v", d, cfg.Width, cfg.Height, err)
	}
}

func marcada(fs []svg.Figura) bool {
	for _, f := range fs {
		if f.Texto != nil && f.Texto.Cadena == "Incompleto" {
			return true
		}
	}
	return false
}

func TestParcialMarcaCadaPaginaPDF(t *testing.T) {
	g := NuevoGenerador(unProveedor{"DBML-SINTAXIS"}, nil, nil, Opciones{})
	for _, errores := range []string{"DBML-SINTAXIS", ""} {
		g.p = unProveedor{errores}
		it, err := g.preparar(t.Context(), Documento{ID: "d"})
		if err != nil {
			t.Fatal(err)
		}
		plan, err := Paginar(it.escena, g.op.Pagina)
		if err != nil {
			t.Fatal(err)
		}
		for i := range plan.Paginas {
			if got := marcada(g.laminaPagina(it, plan, i).Sobre); got != (errores != "") {
				t.Errorf("página %d con errores %q: marca %v", i, errores, got)
			}
		}
	}
}

// La marca sigue el idioma de la interfaz; sin idioma, o con uno que no se
// ofrece, es la española.
func TestParcialMarcaEnElIdiomaPedido(t *testing.T) {
	for idioma, texto := range map[string]string{"": "Incompleto", "es": "Incompleto", "en": "Incomplete", "pt": "Incompleto", "fr": "Incomplet", "de": "Incompleto"} {
		g := NuevoGenerador(unProveedor{"DBML-SINTAXIS"}, []Documento{{ID: "d", Ruta: "d.dbml", Nombre: "d", Tipo: "dbml"}}, nil,
			Opciones{Idioma: idioma, Auxiliar: func(string, []byte) error { return nil }})
		for _, formato := range []string{"svg", "html"} {
			var b bytes.Buffer
			if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d", Formato: formato, Destino: "d." + formato}, &b); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(b.String(), ">"+texto+"</text>") {
				t.Errorf("%q %s: falta %s", idioma, formato, texto)
			}
		}
		it, err := g.preparar(t.Context(), Documento{ID: "d"})
		if err != nil {
			t.Fatal(err)
		}
		plan, err := Paginar(it.escena, g.op.Pagina)
		if err != nil {
			t.Fatal(err)
		}
		if got := textos(g.laminaPagina(it, plan, 0).Sobre); !slices.Contains(got, texto) {
			t.Errorf("%q página de PDF: %v, falta %s", idioma, got, texto)
		}
		if got := textos(g.laminaImagen(it).Figuras); !slices.Contains(got, texto) {
			t.Errorf("%q imagen: %v, falta %s", idioma, got, texto)
		}
	}
}

func textos(fs []svg.Figura) []string {
	var out []string
	for _, f := range fs {
		if f.Texto != nil {
			out = append(out, f.Texto.Cadena)
		}
	}
	return out
}
