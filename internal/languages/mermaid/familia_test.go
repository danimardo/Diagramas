package mermaid

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
)

// T004 · Inventario de D-009-1: 32 admitidas, sequence delegada en 007 y
// zenuml excluida con su motivo.
func TestInventarioD0091(t *testing.T) {
	inv := Inventario()
	if len(inv) != 34 {
		t.Fatalf("familias = %d, quiero 34 (33 de primera parte admitidas y zenuml)", len(inv))
	}
	cuenta := map[Estado]int{}
	ids := map[string]bool{}
	for _, f := range inv {
		if f.ID == "" || ids[f.ID] {
			t.Fatalf("identificador vacío o repetido: %q", f.ID)
		}
		ids[f.ID] = true
		if len(f.PalabrasClave) == 0 {
			t.Errorf("%s sin palabras clave", f.ID)
		}
		cuenta[f.Estado]++
		switch f.Estado {
		case Excluida:
			if f.Motivo == "" {
				t.Errorf("%s excluida sin motivo", f.ID)
			}
		case Admitida, Delegada:
			if f.Motivo != "" {
				t.Errorf("%s admitida con motivo %q", f.ID, f.Motivo)
			}
		default:
			t.Errorf("%s con estado %q", f.ID, f.Estado)
		}
	}
	if cuenta[Admitida] != 32 || cuenta[Delegada] != 1 || cuenta[Excluida] != 1 {
		t.Fatalf("estados = %v, quiero 32 admitidas, 1 delegada y 1 excluida", cuenta)
	}
	if f, ok := FamiliaPorID("sequence"); !ok || f.Estado != Delegada {
		t.Errorf("sequence = %+v, %v; quiero delegada", f, ok)
	}
	if f, ok := FamiliaPorID("zenuml"); !ok || f.Estado != Excluida || f.Motivo != MotivoRenderizadorExterno {
		t.Errorf("zenuml = %+v, %v; quiero excluida por %s", f, ok, MotivoRenderizadorExterno)
	}
	if _, ok := FamiliaPorID("desconocida"); ok {
		t.Error("FamiliaPorID acepta un identificador desconocido")
	}
}

// T004 · El corpus de familias (T003) tiene un ejemplo por familia admitida
// y su nombre es el identificador que se detecta.
func TestDetectarCorpus(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "tests", "corpus", "mermaid", "familias")
	archivos, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]bool{}
	for _, a := range archivos {
		datos, err := os.ReadFile(filepath.Join(dir, a.Name()))
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSuffix(a.Name(), ".mmd")
		doc, d := Detectar(string(datos))
		if d != nil {
			t.Errorf("%s: diagnóstico %s", a.Name(), d.Codigo)
			continue
		}
		if doc.Familia.ID != id {
			t.Errorf("%s: familia %q", a.Name(), doc.Familia.ID)
		}
		vistos[id] = true
	}
	for _, f := range Inventario() {
		if f.Estado != Excluida && !vistos[f.ID] {
			t.Errorf("sin ejemplo en el corpus: %s", f.ID)
		}
	}
}

// T004 · Detección por la palabra clave de cabecera, tras el frontmatter,
// las directivas y los comentarios; el rango de la cabecera es UTF-16.
func TestDetectarCabecera(t *testing.T) {
	casos := []struct {
		nombre, fuente, familia, tipo, cabecera string
	}{
		{"graph", "graph TD\n A-->B", "flowchart", "flowchart-v2", "graph"},
		{"flowchart con espacios", "\n\n  flowchart LR\n A-->B", "flowchart", "flowchart-v2", "flowchart"},
		{"elk", "flowchart-elk TD\n A-->B", "flowchart", "flowchart-elk", "flowchart-elk"},
		{"swimlane", "swimlane\n", "flowchart", "swimlane", "swimlane"},
		{"estado v2", "stateDiagram-v2\n [*]-->A", "state", "stateDiagram", "stateDiagram-v2"},
		{"requisitos", "requirementDiagram\n", "requirement", "requirement", "requirementDiagram"},
		{"c4", "C4Container\n", "c4", "c4", "C4Container"},
		{"c4 beta", "c4-beta\n", "c4", "c4beta", "c4-beta"},
		{"railroad abnf", "railroad-abnf\n", "railroad", "railroadAbnf", "railroad-abnf"},
		{"yaml", "yaml\nclave: 1", "json", "yaml", "yaml"},
		{"xychart beta", "xychart-beta\n", "xychart", "xychart", "xychart-beta"},
		{"frontmatter", "---\ntitle: Título\n---\nsequenceDiagram\n A->>B: x", "sequence", "sequence", "sequenceDiagram"},
		{"directiva y comentario", "%%{init: {\"theme\": \"dark\"}}%%\n%% comentario\npie\n \"a\": 1", "pie", "pie", "pie"},
		{"directiva multilínea", "%%{\n  init: {}\n}%%\nmindmap\n raiz", "mindmap", "mindmap", "mindmap"},
		{"comentario tras la cabecera", "gantt %% plan\n title x", "gantt", "gantt", "gantt"},
		{"ñ antes", "%% año 😀\nkanban\n", "kanban", "kanban", "kanban"},
		{"zenuml", "zenuml\n A.b()", "zenuml", "zenuml", "zenuml"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			doc, d := Detectar(c.fuente)
			if doc.Familia.ID != c.familia || doc.Tipo != c.tipo {
				t.Fatalf("familia %q tipo %q; quiero %q %q", doc.Familia.ID, doc.Tipo, c.familia, c.tipo)
			}
			if doc.Fuente != c.fuente {
				t.Error("la detección cambia la fuente")
			}
			desde, err := text.BytesDesdeUTF16(c.fuente, doc.Cabecera.Desde)
			if err != nil {
				t.Fatal(err)
			}
			hasta, err := text.BytesDesdeUTF16(c.fuente, doc.Cabecera.Hasta)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.fuente[desde:hasta]; got != c.cabecera {
				t.Errorf("cabecera %q, quiero %q", got, c.cabecera)
			}
			if c.familia == "zenuml" {
				if d == nil || d.Codigo != CodigoFamiliaNoAdmitida {
					t.Fatalf("zenuml sin %s: %+v", CodigoFamiliaNoAdmitida, d)
				}
				if d.Parametros["familia"] != "zenuml" || d.Parametros["motivo"] != MotivoRenderizadorExterno {
					t.Errorf("parámetros %v", d.Parametros)
				}
				if d.Rango == nil || *d.Rango != doc.Cabecera || d.Gravedad != diagrams.Error || d.Clase != diagrams.Semantica {
					t.Errorf("diagnóstico %+v", d)
				}
				if err := d.Validar(); err != nil {
					t.Error(err)
				}
			} else if d != nil {
				t.Errorf("diagnóstico inesperado %s", d.Codigo)
			}
		})
	}
}

// T004 · Familia desconocida y casos de frontera: diagnóstico estable, sin
// texto libre, fuente intacta.
func TestDetectarDesconocida(t *testing.T) {
	casos := []struct {
		nombre, fuente string
		rango          *diagrams.Rango
	}{
		{"palabra desconocida", "diagramaRaro\n A", &diagrams.Rango{Desde: 0, Hasta: 12}},
		{"prefijo sin frontera", "zenumlx\n", &diagrams.Rango{Desde: 0, Hasta: 7}},
		{"venn pegado", "vennx\n", &diagrams.Rango{Desde: 0, Hasta: 5}},
		{"vacío", "", nil},
		{"solo comentarios", "%% nada\n\n", nil},
		{"frontmatter sin cerrar", "---\ntitle: x\nflowchart\n", &diagrams.Rango{Desde: 0, Hasta: 3}},
		{"tras ñ", "%% ñ\nraro", &diagrams.Rango{Desde: 5, Hasta: 9}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			doc, d := Detectar(c.fuente)
			if d == nil || d.Codigo != CodigoFamiliaDesconocida {
				t.Fatalf("diagnóstico %+v, quiero %s", d, CodigoFamiliaDesconocida)
			}
			if doc.Familia.ID != "" || doc.Fuente != c.fuente {
				t.Errorf("documento %+v", doc)
			}
			if (d.Rango == nil) != (c.rango == nil) || (d.Rango != nil && *d.Rango != *c.rango) {
				t.Errorf("rango %v, quiero %v", d.Rango, c.rango)
			}
			if len(d.Parametros) != 0 {
				t.Errorf("parámetros con texto de la fuente: %v", d.Parametros)
			}
			if err := d.Validar(); err != nil {
				t.Error(err)
			}
		})
	}
}

// FuzzDetectar: ninguna fuente hace fallar la detección ni produce rangos
// fuera del texto.
func FuzzDetectar(f *testing.F) {
	for _, s := range []string{"graph TD", "---\na: b\n---\npie", "%%{init:{}}%%\nzenuml", "\x00%%", "ñ😀"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		doc, d := Detectar(s)
		for _, r := range []*diagrams.Rango{&doc.Cabecera, rangoDe(d)} {
			if r == nil {
				continue
			}
			if r.Desde < 0 || r.Hasta < r.Desde || r.Hasta > text.LongitudUTF16(s) {
				t.Fatalf("rango %v fuera de %q", r, s)
			}
		}
	})
}

func rangoDe(d *diagrams.Diagnostico) *diagrams.Rango {
	if d == nil {
		return nil
	}
	return d.Rango
}
