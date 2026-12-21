package export

import "diagramas/internal/diagrams"

// Formato de salida.
type Formato string

// Formatos de exportación individual (RF-031, RF-041).
const (
	FormatoPDF  Formato = "pdf"
	FormatoSVG  Formato = "svg"
	FormatoPNG  Formato = "png"
	FormatoWebP Formato = "webp"
)

// EntradaPlan es una salida prevista: documento, formato, destino relativo,
// páginas (o 1 para imágenes) y sus avisos.
type EntradaPlan struct {
	Documento string
	Formato   Formato
	Destino   string
	Paginas   int
	Avisos    []Aviso
}

// PlanExportacion (data-model.md): calculado antes de escribir; base de
// --dry-run.
type PlanExportacion struct {
	Entradas []EntradaPlan
	Avisos   []Aviso
}

// Paginas suma las páginas del plan.
func (p PlanExportacion) Paginas() int {
	n := 0
	for _, e := range p.Entradas {
		n += e.Paginas
	}
	return n
}

// Planificar calcula la entrada de un documento sin dibujar ni escribir.
// Las imágenes usan OpcionesImagen; PDF usa la paginación y SVG, una página
// a escala natural.
func Planificar(documento, destino string, f Formato, e diagrams.Escena, pag OpcionesPagina, img OpcionesImagen) (EntradaPlan, error) {
	ent := EntradaPlan{Documento: documento, Formato: f, Destino: destino, Paginas: 1}
	switch f {
	case FormatoPDF:
		plan, err := Paginar(e, pag)
		if err != nil {
			return ent, err
		}
		ent.Paginas, ent.Avisos = len(plan.Paginas), plan.Avisos
	case FormatoPNG, FormatoWebP:
		d, err := DimensionesImagen(e.Limites, img)
		if err != nil {
			return ent, err
		}
		ent.Avisos = d.Avisos
	case FormatoSVG:
	default:
		return ent, opcionNoValida("formato")
	}
	return ent, nil
}
