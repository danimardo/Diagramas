package documents

import (
	"os"
	"path/filepath"
	"testing"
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
