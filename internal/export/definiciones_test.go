package export_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"diagramas/internal/export"
	"diagramas/internal/exporting"
)

// 014 T029: las definiciones SQL completas solo salen si se piden.

const definicionSecreta = "SECRETO-DE-LA-VISTA"

type proveedorConDefiniciones struct{ proveedorPrueba }

func (p *proveedorConDefiniciones) Contenido(ctx context.Context, d export.Documento) (export.Contenido, error) {
	c, err := p.proveedorPrueba.Contenido(ctx, d)
	// Más líneas de las que caben en una página: no se truncan.
	c.Definiciones = []export.Definicion{{Nombre: "vista public.activos", Texto: "SELECT 1\n" + strings.Repeat("  -- relleno\n", 150) + "  -- " + definicionSecreta}}
	return c, err
}

func TestDefinicionesSoloSiSePiden(t *testing.T) {
	p := &proveedorConDefiniciones{proveedorPrueba{escena: escenaPrueba()}}
	ds := documentos(2)
	for _, formato := range []string{"html", "md"} {
		_, sin, _ := generar(t, p, ds, formato, export.Opciones{})
		if strings.Contains(string(sin), definicionSecreta) || strings.Contains(string(sin), "public.activos") {
			t.Errorf("%s: salen definiciones sin pedirlas", formato)
		}
		_, con, _ := generar(t, p, ds, formato, export.Opciones{IncluirDefiniciones: true})
		if !strings.Contains(string(con), definicionSecreta) || !strings.Contains(string(con), "public.activos") {
			t.Errorf("%s: faltan las definiciones pedidas", formato)
		}
	}
	individual := func(incluir bool) []byte {
		g := export.NuevoGenerador(p, ds, nil, export.Opciones{IncluirDefiniciones: incluir})
		var b bytes.Buffer
		if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: ds[0].ID, Formato: "pdf", Destino: "a.pdf"}, &b); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	paginas := func(pdf []byte) int { return bytes.Count(pdf, []byte("/Type /Page ")) }
	sin, con := individual(false), individual(true)
	// 150 líneas piden al menos dos páginas más.
	if paginas(con) < paginas(sin)+2 {
		t.Errorf("PDF individual: %d páginas sin y %d con", paginas(sin), paginas(con))
	}
	_, cs, _ := generar(t, p, ds, "pdf", export.Opciones{})
	_, cc, _ := generar(t, p, ds, "pdf", export.Opciones{IncluirDefiniciones: true})
	if paginas(cc) < paginas(cs)+4 {
		t.Errorf("PDF consolidado: %d páginas sin y %d con", paginas(cs), paginas(cc))
	}
}
