package editing

import (
	"context"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/text"
)

// EditorMermaid aplica la matriz de D-009-2 (opción A, 009 T011): en las
// familias con escena, estilos (complemento) y cambiar etiqueta (edición
// mínima) y mover (complemento); redimensionar deshabilitado porque mermaid
// calcula la distribución; la familia sequence delega en la matriz y la edición de 007.
// 009 anotó que aplicar las operaciones es trabajo de 010: este editor
// localiza la etiqueta dentro del rango del elemento y la sustituye solo si
// aparece una única vez.
type EditorMermaid struct {
	an        *mermaid.Analizador
	secuencia *EditorSecuencias
}

// NuevoEditorMermaid crea el editor sobre el analizador de 009.
func NuevoEditorMermaid(an *mermaid.Analizador) *EditorMermaid {
	return &EditorMermaid{an: an, secuencia: &EditorSecuencias{sintaxis: sequence.SintaxisMermaid, lenguaje: diagrams.LenguajeMermaid}}
}

var (
	_ Editor     = (*EditorMermaid)(nil)
	_ ConFamilia = (*EditorMermaid)(nil)
)

// Capacidades publica una matriz por familia del inventario.
func (e *EditorMermaid) Capacidades() []Capacidad {
	var out []Capacidad
	for _, f := range mermaid.Inventario() {
		if f.Estado == mermaid.Delegada {
			s := &EditorSecuencias{sintaxis: sequence.SintaxisMermaid, lenguaje: diagrams.LenguajeMermaid, familia: f.ID}
			out = append(out, s.Capacidades()...)
			continue
		}
		filas, ok := mermaid.MatrizEdicion(f.ID)
		if !ok {
			continue
		}
		for _, c := range filas {
			x := Capacidad{Lenguaje: diagrams.LenguajeMermaid, Familia: f.ID, Operacion: string(c.Operacion), Estado: Admitida, Motivo: c.Motivo}
			if !c.Admitida {
				x.Estado = NoAdmitida
			}
			out = append(out, x)
		}
	}
	return out
}

// Familia identifica la familia por la cabecera; vacía si no se reconoce.
func (*EditorMermaid) Familia(fuente string) string {
	doc, d := mermaid.Detectar(fuente)
	if d != nil {
		return ""
	}
	return doc.Familia.ID
}

func (e *EditorMermaid) escena(ctx context.Context, fuente string) (*diagrams.Escena, []diagrams.Diagnostico, error) {
	r, err := mermaid.NuevoMotor(e.an).Renderizar(ctx, diagrams.SolicitudEscena{Lenguaje: diagrams.LenguajeMermaid, Fuente: fuente, Revision: 0})
	if err != nil {
		return nil, nil, err
	}
	return r.Escena, r.Diagnosticos, nil
}

// etiquetaMermaidValida rechaza lo que cambiaría la estructura: saltos de
// línea, delimitadores de forma, comillas, punto y coma y comentarios.
func etiquetaMermaidValida(s string) bool {
	return strings.TrimSpace(s) != "" && len(s) <= diagrams.MaxParametro &&
		!strings.ContainsAny(s, "\r\n[](){}|\"<>;`#") && !strings.Contains(s, "%%") && !strings.Contains(s, "--")
}

func elementoMermaid(e *diagrams.Escena, id diagrams.ID) *diagrams.Elemento {
	if e == nil {
		return nil
	}
	for i := range e.Elementos {
		if e.Elementos[i].ID == id {
			return &e.Elementos[i]
		}
	}
	return nil
}

// Proponer aplica estilos y cambiar etiqueta; delega la familia sequence.
func (e *EditorMermaid) Proponer(ctx context.Context, f languages.Fuente, esc *diagrams.Escena, op OperacionGrafica) (CambiosDocumento, error) {
	if _, err := Validar(capacidadesDe(e, f.Texto), op.Tipo); err != nil {
		return CambiosDocumento{}, err
	}
	doc, d := mermaid.Detectar(f.Texto)
	if d != nil {
		return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
	}
	if doc.Familia.Estado == mermaid.Delegada {
		return e.secuencia.Proponer(ctx, f, esc, op)
	}
	if o := mermaid.OperacionEdicion(op.Tipo); o == mermaid.OpEstilos || o == mermaid.OpMover {
		return CambiosDocumento{SoloComplemento: true}, nil
	}
	if e.an == nil {
		return CambiosDocumento{}, noAdmitida(MotivoSinEditor)
	}
	nueva := parametro(op, "etiqueta")
	if !etiquetaMermaidValida(nueva) {
		return CambiosDocumento{}, noValida("etiqueta")
	}
	nueva = strings.TrimSpace(nueva)
	antes, diags, err := e.escena(ctx, f.Texto)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if antes == nil {
		return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
	}
	el := elementoMermaid(antes, op.ElementoID)
	if el == nil || el.Rango == nil || el.Etiqueta == "" {
		return CambiosDocumento{}, noValida("elemento")
	}
	c, err := localizarEtiqueta(f.Texto, *el.Rango, el.Etiqueta)
	if err != nil {
		return CambiosDocumento{}, err
	}
	c.Texto = nueva
	cambios := []languages.Cambio{c}
	nuevo, err := AplicarCambios(f.Texto, cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	despues, diags2, err := e.escena(ctx, nuevo)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if despues == nil || !sinErroresNuevos(diags, diags2) {
		return CambiosDocumento{}, verificacionFallida("fuente-no-valida")
	}
	el2 := elementoMermaid(despues, op.ElementoID)
	if el2 == nil || strings.TrimSpace(el2.Etiqueta) != nueva || len(despues.Elementos) != len(antes.Elementos) || len(despues.Relaciones) != len(antes.Relaciones) {
		return CambiosDocumento{}, verificacionFallida("escena-distinta")
	}
	return CambiosDocumento{Cambios: cambios}, nil
}

// localizarEtiqueta busca la etiqueta en el rango del elemento, ampliado
// hasta el final de su línea (mermaid da el rango del nodo del AST, que no
// siempre incluye la forma). Debe aparecer exactamente una vez.
func localizarEtiqueta(f string, r diagrams.Rango, etiqueta string) (languages.Cambio, error) {
	ini, err1 := text.BytesDesdeUTF16(f, r.Desde)
	fin, err2 := text.BytesDesdeUTF16(f, r.Hasta)
	if err1 != nil || err2 != nil {
		return languages.Cambio{}, noValida("rango")
	}
	if k := strings.IndexByte(f[fin:], '\n'); k >= 0 {
		fin += k
	} else {
		fin = len(f)
	}
	ventana := f[ini:fin]
	if strings.Count(ventana, etiqueta) != 1 {
		return languages.Cambio{}, ambigua("etiqueta-no-localizable")
	}
	i := ini + strings.Index(ventana, etiqueta)
	a, _ := text.UTF16DesdeBytes(f, i)
	b, _ := text.UTF16DesdeBytes(f, i+len(etiqueta))
	return languages.Cambio{Desde: a, Hasta: b}, nil
}

// Fragmentos devuelve los elementos con rango de una fuente que se dibuja.
func (e *EditorMermaid) Fragmentos(ctx context.Context, f languages.Fuente) ([]Fragmento, error) {
	doc, d := mermaid.Detectar(f.Texto)
	if d != nil {
		return nil, nil
	}
	if doc.Familia.Estado == mermaid.Delegada {
		return e.secuencia.Fragmentos(ctx, f)
	}
	if e.an == nil {
		return nil, nil
	}
	esc, _, err := e.escena(ctx, f.Texto)
	if err != nil || esc == nil {
		return nil, err
	}
	var out []Fragmento
	for _, el := range esc.Elementos {
		if el.Rango != nil {
			out = append(out, Fragmento{ElementoID: el.ID, Rango: *el.Rango})
		}
	}
	return out, nil
}
