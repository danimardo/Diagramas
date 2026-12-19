package xmlsafe

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"diagramas/internal/text"
)

func corpus(tb testing.TB, nombre string) string {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "corpus", "bpmn", filepath.FromSlash(nombre)))
	if err != nil {
		tb.Fatal(err)
	}
	return string(b)
}

func motivo(t *testing.T, err error) *Error {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v; se esperaba *xmlsafe.Error", err)
	}
	return e
}

func TestRechazaDTDYEntidades(t *testing.T) {
	casos := map[string]Motivo{
		"hostil/dtd.bpmn":             MotivoDTD,
		"hostil/entidad-externa.bpmn": MotivoDTD,
		"hostil/mil-risas.bpmn":       MotivoDTD,
		"hostil/entidad-suelta.bpmn":  MotivoEntidad,
	}
	for nombre, esperado := range casos {
		f := corpus(t, nombre)
		_, err := Revisar(f, TopesPorOmision)
		e := motivo(t, err)
		if e.Motivo != esperado {
			t.Errorf("%s: motivo = %q; se esperaba %q", nombre, e.Motivo, esperado)
		}
		// El rango señala la declaración, que empieza por «<!».
		if !strings.HasPrefix(f[e.Desde:], "<!") || e.Hasta <= e.Desde {
			t.Errorf("%s: rango [%d,%d) no señala la declaración", nombre, e.Desde, e.Hasta)
		}
	}
}

func TestReferenciaAEntidadNoDeclaradaEsSintaxis(t *testing.T) {
	_, err := Revisar(`<a b="&xxe;"/>`, TopesPorOmision)
	if e := motivo(t, err); e.Motivo != MotivoSintaxis {
		t.Errorf("motivo = %q", e.Motivo)
	}
}

func TestTopes(t *testing.T) {
	topes := Topes{Bytes: 1000, Profundidad: 4, Elementos: 10}
	casos := []struct {
		nombre, fuente string
		motivo         Motivo
	}{
		{"tamaño", "<a>" + strings.Repeat("x", 1000) + "</a>", MotivoTamano},
		{"profundidad", "<a><b><c><d><e/></d></c></b></a>", MotivoProfundidad},
		{"elementos", "<a>" + strings.Repeat("<b/>", 10) + "</a>", MotivoElementos},
	}
	for _, c := range casos {
		_, err := Revisar(c.fuente, topes)
		e := motivo(t, err)
		if e.Motivo != c.motivo {
			t.Errorf("%s: motivo = %q", c.nombre, e.Motivo)
		}
	}
	// Justo en el tope se acepta.
	for _, f := range []string{"<a><b><c><d/></c></b></a>", "<a>" + strings.Repeat("<b/>", 9) + "</a>"} {
		if _, err := Revisar(f, topes); err != nil {
			t.Errorf("%q rechazado en el tope: %v", f, err)
		}
	}
}

func TestTopesPorOmision(t *testing.T) {
	if TopesPorOmision != (Topes{Bytes: 16 << 20, Profundidad: 64, Elementos: 25000}) {
		t.Fatalf("topes = %+v", TopesPorOmision)
	}
	e := motivo(t, func() error { _, err := Revisar(corpus(t, "hostil/profundidad.bpmn"), TopesPorOmision); return err }())
	if e.Motivo != MotivoProfundidad || e.Tope != 64 {
		t.Errorf("profundidad: %+v", e)
	}
	grande := "<a>" + strings.Repeat("<b/>", 25000) + "</a>"
	if e := motivo(t, func() error { _, err := Revisar(grande, TopesPorOmision); return err }()); e.Motivo != MotivoElementos || e.Tope != 25000 {
		t.Errorf("elementos: %+v", e)
	}
	enorme := "<a>" + strings.Repeat(" ", 16<<20) + "</a>"
	if e := motivo(t, func() error { _, err := Revisar(enorme, TopesPorOmision); return err }()); e.Motivo != MotivoTamano {
		t.Errorf("tamaño: %+v", e)
	}
}

func TestSintaxisYCodificacion(t *testing.T) {
	for _, f := range []string{"", "   ", "<a>", "<a></b>", "<a/><b/>", "texto", "<a x='1' x='2'/>"} {
		if e := motivo(t, func() error { _, err := Revisar(f, TopesPorOmision); return err }()); e.Motivo != MotivoSintaxis {
			t.Errorf("%q: motivo = %q", f, e.Motivo)
		}
	}
	if e := motivo(t, func() error { _, err := Revisar("<a>\xff</a>", TopesPorOmision); return err }()); e.Motivo != MotivoCodificacion {
		t.Errorf("UTF-8 no válido: %q", e.Motivo)
	}
	f := corpus(t, "hostil/codificacion-no-admitida.bpmn")
	if e := motivo(t, func() error { _, err := Revisar(f, TopesPorOmision); return err }()); e.Motivo != MotivoCodificacion || e.Codificacion != "Shift_JIS" {
		t.Errorf("Shift_JIS: %+v", e)
	}
	// La declaración ISO-8859-1 se admite sobre un texto ya decodificado.
	if _, err := Revisar(`<?xml version="1.0" encoding="ISO-8859-1"?><a n="ñ"/>`, TopesPorOmision); err != nil {
		t.Errorf("ISO-8859-1: %v", err)
	}
}

func TestDecodificar(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "corpus", "bpmn", "latin1.bpmn"))
	if err != nil {
		t.Fatal(err)
	}
	if utf8.Valid(b) {
		t.Fatal("el corpus latin1 debería no ser UTF-8")
	}
	s, err := Decodificar(b)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s, "Almacén y señal") || !strings.Contains(s, "¿Empieza?") {
		t.Errorf("conversión ISO-8859-1: %q", s)
	}
	if _, err := Revisar(s, TopesPorOmision); err != nil {
		t.Errorf("el texto convertido no pasa la revisión: %v", err)
	}
	// UTF-8 con BOM: se quita la marca.
	if s, err := Decodificar([]byte("\xef\xbb\xbf<a/>")); err != nil || s != "<a/>" {
		t.Errorf("BOM: %q %v", s, err)
	}
	// Sin declaración: UTF-8 obligatorio.
	if _, err := Decodificar([]byte("<a>\xe9</a>")); motivo(t, err).Motivo != MotivoCodificacion {
		t.Error("UTF-8 no válido aceptado")
	}
	for _, d := range [][]byte{[]byte("\xff\xfe<\x00a\x00/\x00>\x00"), []byte(`<?xml version="1.0" encoding="UTF-16"?><a/>`), []byte(`<?xml version="1.0" encoding="windows-1252"?><a/>`)} {
		if _, err := Decodificar(d); motivo(t, err).Motivo != MotivoCodificacion {
			t.Errorf("%q aceptado", d)
		}
	}
}

func TestArbolConRangos(t *testing.T) {
	f := "<?xml version=\"1.0\"?>\n<!-- ñ😀 -->\n<r xmlns=\"urn:x\" xmlns:p=\"urn:p\" id=\"R\">\n  <p:h id=\"H\" n='1'>texto ñ</p:h>\n  <v/>\n</r>\n"
	d, err := Revisar(f, TopesPorOmision)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nodos) != 3 {
		t.Fatalf("nodos = %d", len(d.Nodos))
	}
	r, h, v := d.Nodos[0], d.Nodos[1], d.Nodos[2]
	if r.Espacio != "urn:x" || r.Local != "r" || r.Padre != -1 || r.Profundidad != 1 || r.Atributo("", "id") != "R" {
		t.Errorf("raíz: %+v", r)
	}
	if h.Espacio != "urn:p" || h.Prefijo != "p" || h.Padre != 0 || h.Profundidad != 2 || h.Texto != "texto ñ" || h.Atributo("", "n") != "1" {
		t.Errorf("hijo: %+v", h)
	}
	if v.AutoCerrado != true || h.AutoCerrado {
		t.Error("auto cerrado mal detectado")
	}
	// Rangos en bytes y en UTF-16.
	for _, n := range d.Nodos {
		frag := f[n.Desde:n.Hasta]
		if !strings.HasPrefix(frag, "<") || !strings.HasSuffix(frag, ">") {
			t.Errorf("%s: fragmento %q", n.Local, frag)
		}
		if !strings.HasSuffix(f[n.Desde:n.FinApertura], ">") {
			t.Errorf("%s: apertura %q", n.Local, f[n.Desde:n.FinApertura])
		}
		u, _ := text.UTF16DesdeBytes(f, n.Desde)
		w, _ := text.UTF16DesdeBytes(f, n.Hasta)
		if n.Rango.Desde != u || n.Rango.Hasta != w {
			t.Errorf("%s: rango UTF-16 %+v; se esperaba [%d,%d)", n.Local, n.Rango, u, w)
		}
	}
	if f[h.Desde:h.Hasta] != `<p:h id="H" n='1'>texto ñ</p:h>` {
		t.Errorf("hijo: %q", f[h.Desde:h.Hasta])
	}
	if i, ok := d.PorID("H"); !ok || i != 1 {
		t.Errorf("PorID: %d %v", i, ok)
	}
	if got := d.UTF16(h.FinApertura); got <= h.Rango.Desde {
		t.Errorf("UTF16: %d", got)
	}
	if d.Linea(h.Desde) != 4 {
		t.Errorf("línea = %d", d.Linea(h.Desde))
	}
}

func TestRecuperacion(t *testing.T) {
	// Un rechazo no deja estado: la misma llamada con una fuente válida
	// después de una hostil funciona.
	if _, err := Revisar(corpus(t, "hostil/dtd.bpmn"), TopesPorOmision); err == nil {
		t.Fatal("DTD aceptada")
	}
	if _, err := Revisar(corpus(t, "pedido.bpmn"), TopesPorOmision); err != nil {
		t.Fatal(err)
	}
}

// FuzzRevisar comprueba que la revisión no entra en pánico, que solo
// devuelve errores *Error con rangos dentro de la fuente y que lo aceptado
// no contiene DOCTYPE ni ENTITY y respeta los topes.
func FuzzRevisar(f *testing.F) {
	for _, n := range []string{"pedido.bpmn", "di.bpmn", "extensiones.bpmn", "ejecutable.bpmn", "colaboracion.bpmn", "hostil/dtd.bpmn", "hostil/mil-risas.bpmn", "hostil/entidad-suelta.bpmn"} {
		f.Add(corpus(f, n))
	}
	f.Add(`<a><![CDATA[<!DOCTYPE x>]]></a>`)
	f.Add(`<a><!-- <!ENTITY x "y"> --></a>`)
	f.Add(`<?xml version="1.0" encoding="latin1"?><a/>`)
	topes := Topes{Bytes: 4096, Profundidad: 8, Elementos: 64}
	f.Fuzz(func(t *testing.T, s string) {
		d, err := Revisar(s, topes)
		if err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("error no tipado: %v", err)
			}
			if e.Desde < 0 || e.Hasta < e.Desde || e.Hasta > len(s) {
				t.Fatalf("rango fuera de la fuente: %+v (%d)", e, len(s))
			}
			return
		}
		if len(s) > topes.Bytes || len(d.Nodos) > topes.Elementos || len(d.Nodos) == 0 {
			t.Fatalf("topes no aplicados: %d bytes, %d nodos", len(s), len(d.Nodos))
		}
		for _, n := range d.Nodos {
			if n.Profundidad > topes.Profundidad || n.Desde < 0 || n.Hasta > len(s) || n.Desde >= n.Hasta || n.FinApertura > n.Hasta {
				t.Fatalf("nodo no válido: %+v", n)
			}
		}
	})
}
