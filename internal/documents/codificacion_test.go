package documents

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/validation"
)

// 008 T016: un .bpmn en ISO-8859-1 se lee con xmlsafe.Decodificar; el resto
// de tipos y los casos que no se pueden decodificar conservan el texto tal
// cual para que el motor los diagnostique.

func abrirBytes(t *testing.T, nombre, tipo string, datos []byte) (*Almacen, Instantanea, string) {
	t.Helper()
	a, _ := nuevoAlmacen(t, nil)
	ruta := filepath.Join(t.TempDir(), nombre)
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := a.Abrir(ruta, tipo)
	if err != nil {
		t.Fatal(err)
	}
	return a, d, ruta
}

func TestBPMNISO88591SeLeeComoTexto(t *testing.T) {
	fuente := []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n<definitions name=\"Pedido de ni\xf1o\"/>")
	_, d, _ := abrirBytes(t, "a.bpmn", "bpmn", fuente)
	if want := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n<definitions name=\"Pedido de niño\"/>"; d.Texto != want {
		t.Fatalf("texto: %q", d.Texto)
	}
}

func TestBPMNRecargarDecodifica(t *testing.T) {
	a, d, ruta := abrirBytes(t, "a.bpmn", "bpmn", []byte("<a/>"))
	editar(t, a, d.ID, "<local/>")
	nuevo := []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><a n=\"\xe9\"/>")
	if err := os.WriteFile(ruta, nuevo, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _ = a.Guardar(t.Context(), d.ID)
	if _, err := a.ResolverConflicto(t.Context(), d.ID, Recargar); err != nil {
		t.Fatal(err)
	}
	if txt, _ := a.Texto(d.ID); txt != "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><a n=\"é\"/>" {
		t.Fatalf("recargado: %q", txt)
	}
}

func TestBPMNSinDecodificarConservaElTexto(t *testing.T) {
	casos := map[string][]byte{
		"shift-jis":     []byte("<?xml version=\"1.0\" encoding=\"Shift_JIS\"?><a n=\"\x82\xa0\"/>"),
		"utf8-invalido": []byte("<a n=\"\xff\"/>"),
		"bom-utf8":      []byte("\xef\xbb\xbf<a/>"),
	}
	for nombre, datos := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, d, _ := abrirBytes(t, "a.bpmn", "bpmn", datos)
			if d.Texto != string(datos) {
				t.Fatalf("texto cambiado: %q", d.Texto)
			}
		})
	}
}

func TestOtrosTiposNoSeDecodifican(t *testing.T) {
	datos := []byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\xe9")
	_, d, _ := abrirBytes(t, "a.dbml", "dbml", datos)
	if d.Texto != string(datos) {
		t.Fatalf("dbml: %q", d.Texto)
	}
}

// Decisión del promotor del 21-12-2026: un .bpmn declarado en ISO-8859-1 se
// guarda en ISO-8859-1. Guardar y volver a leer no cambia ningún carácter.

const cabeceraLatin1 = "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>"

func TestBPMNISO88591SeGuardaEnSuCodificacion(t *testing.T) {
	a, d, ruta := abrirBytes(t, "a.bpmn", "bpmn", []byte(cabeceraLatin1+"<a n=\"ni\xf1o\"/>"))
	editar(t, a, d.ID, cabeceraLatin1+"<a n=\"niño é\"/>")
	if _, err := a.Guardar(t.Context(), d.ID); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil || string(datos) != cabeceraLatin1+"<a n=\"ni\xf1o \xe9\"/>" {
		t.Fatalf("bytes: %q %v", datos, err)
	}
	// La huella es la del archivo: guardar otra vez no es un conflicto.
	editar(t, a, d.ID, cabeceraLatin1+"<a n=\"ü\"/>")
	if _, err = a.Guardar(t.Context(), d.ID); err != nil {
		t.Fatalf("segundo guardado: %v", err)
	}
}

func TestBPMNCaracterQueNoCabeNoSeGuarda(t *testing.T) {
	original := []byte(cabeceraLatin1 + "<a n=\"\xf1\"/>")
	a, d, ruta := abrirBytes(t, "a.bpmn", "bpmn", original)
	editar(t, a, d.ID, cabeceraLatin1+"<a n=\"ñ €\"/>")
	_, err := a.Guardar(t.Context(), d.ID)
	v, ok := errors.AsType[*validation.Error](err)
	if !ok || v.Codigo != CodigoCaracterNoAdmitido || v.Parametros["caracter"] != "€" {
		t.Fatalf("se avisa del carácter: %v", err)
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != string(original) {
		t.Fatalf("el archivo no cambia: %q", datos)
	}
	// Recuperación: con la declaración en UTF-8 cabe todo.
	c, ok := CambioAUTF8("bpmn", cabeceraLatin1+"<a n=\"ñ €\"/>")
	if !ok || c.Texto != "UTF-8" {
		t.Fatalf("cambio de declaración: %+v %v", c, ok)
	}
	if _, err = a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: revisionDe(a, d.ID), Cambios: []Cambio{c}, Grupo: "utf8", Origen: OrigenCodigo}); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Guardar(t.Context(), d.ID); err != nil {
		t.Fatal(err)
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != "<?xml version=\"1.0\" encoding=\"UTF-8\"?><a n=\"ñ €\"/>" {
		t.Fatalf("en UTF-8: %q", datos)
	}
}

func revisionDe(a *Almacen, id string) int64 {
	_, rev := a.Texto(id)
	return rev
}

func TestSoloSeRecodificaLoDeclarado(t *testing.T) {
	for _, c := range []struct{ tipo, texto string }{
		{"dbml", cabeceraLatin1 + "ñ"}, {"bpmn", "<a n=\"ñ\"/>"}, {"bpmn", "<?xml version=\"1.0\" encoding=\"UTF-8\"?><a n=\"ñ\"/>"},
	} {
		datos, err := BytesDeArchivo(c.tipo, c.texto)
		if err != nil || string(datos) != c.texto {
			t.Fatalf("%s %q: %q %v", c.tipo, c.texto, datos, err)
		}
		if _, ok := CambioAUTF8(c.tipo, c.texto); ok {
			t.Fatalf("%s %q no necesita cambio", c.tipo, c.texto)
		}
	}
}
