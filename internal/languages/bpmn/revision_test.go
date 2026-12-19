package bpmn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
)

func corpus(tb testing.TB, nombre string) string {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "corpus", "bpmn", filepath.FromSlash(nombre)))
	if err != nil {
		tb.Fatal(err)
	}
	return string(b)
}

func TestRevisionRechazaDTDYEntidades(t *testing.T) {
	for _, n := range []string{"hostil/dtd.bpmn", "hostil/entidad-externa.bpmn", "hostil/mil-risas.bpmn", "hostil/entidad-suelta.bpmn"} {
		f := corpus(t, n)
		_, d := Revisar(f)
		if d == nil || d.Codigo != CodigoDTDRechazada || d.Gravedad != diagrams.Error || d.Clase != diagrams.Sintaxis {
			t.Fatalf("%s: diagnóstico %+v", n, d)
		}
		if err := d.Validar(); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		b, err := text.BytesDesdeUTF16(f, d.Rango.Desde)
		if err != nil || !strings.HasPrefix(f[b:], "<!") {
			t.Errorf("%s: el rango %+v no señala la declaración", n, d.Rango)
		}
	}
}

func TestRevisionTopes(t *testing.T) {
	casos := map[string]string{
		"profundidad": corpus(t, "hostil/profundidad.bpmn"),
		"elementos":   "<a>" + strings.Repeat("<b/>", 25000) + "</a>",
		"fuente":      "<a>" + strings.Repeat(" ", 16<<20) + "</a>",
	}
	for campo, f := range casos {
		_, d := Revisar(f)
		if d == nil || d.Codigo != CodigoTopeSuperado || d.Parametros["campo"] != campo || d.Parametros["maximo"] == "" {
			t.Fatalf("%s: diagnóstico %+v", campo, d)
		}
		if err := d.Validar(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRevisionSintaxisYCodificacion(t *testing.T) {
	_, d := Revisar("<bpmn:definitions>")
	if d == nil || d.Codigo != CodigoXMLNoValido || d.Rango == nil {
		t.Fatalf("XML roto: %+v", d)
	}
	_, d = Revisar(corpus(t, "hostil/codificacion-no-admitida.bpmn"))
	if d == nil || d.Codigo != CodigoCodificacionNoAdmitida || d.Parametros["codificacion"] != "Shift_JIS" {
		t.Fatalf("codificación: %+v", d)
	}
}

func TestRevisionAceptaElCorpus(t *testing.T) {
	for _, n := range []string{"pedido.bpmn", "di.bpmn", "extensiones.bpmn", "ejecutable.bpmn", "colaboracion.bpmn", "rama-sin-destino.bpmn"} {
		doc, d := Revisar(corpus(t, n))
		if d != nil || doc == nil || len(doc.Nodos) == 0 {
			t.Errorf("%s: %+v", n, d)
		}
	}
}

// FuzzRevisarBPMN: la revisión nunca entra en pánico y cada rechazo es un
// diagnóstico válido del contrato con rango dentro de la fuente.
func FuzzRevisarBPMN(f *testing.F) {
	for _, n := range []string{"pedido.bpmn", "hostil/dtd.bpmn", "hostil/mil-risas.bpmn", "hostil/profundidad.bpmn"} {
		f.Add(corpus(f, n))
	}
	f.Fuzz(func(t *testing.T, s string) {
		doc, d := Revisar(s)
		if (doc == nil) == (d == nil) {
			t.Fatal("se esperaba documento o diagnóstico")
		}
		if d == nil {
			return
		}
		if err := d.Validar(); err != nil {
			t.Fatal(err)
		}
		if d.Rango != nil && d.Rango.Hasta > text.LongitudUTF16(s) {
			t.Fatalf("rango fuera: %+v", d.Rango)
		}
	})
}
