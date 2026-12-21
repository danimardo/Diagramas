package services

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/documents"
	"diagramas/internal/projects"
)

const latin1BPMN = "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><a n=\""

// Un .bpmn interno en ISO-8859-1 se guarda con el diario en su codificación;
// si un carácter no cabe se avisa, los demás documentos se guardan y pasar a
// UTF-8 lo resuelve con un paso de deshacer.
func TestGuardarTodoConservaISO88591(t *testing.T) {
	e := nuevo002(t)
	rutaM := filepath.Join(e.carpeta, "manifest.json")
	datos, err := os.ReadFile(rutaM)
	if err != nil {
		t.Fatal(err)
	}
	m, err := projects.LeerManifiesto(datos)
	if err != nil {
		t.Fatal(err)
	}
	id, err := m.AgregarDocumento("modelos/pedido.bpmn", "bpmn", false)
	if err != nil {
		t.Fatal(err)
	}
	if datos, err = m.Serializar(); err != nil {
		t.Fatal(err)
	}
	archivo := filepath.Join(e.carpeta, "modelos", "pedido.bpmn")
	for ruta, contenido := range map[string]string{rutaM: string(datos), archivo: latin1BPMN + "\xf1\"/>"} {
		if err = os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p := e.abrirVentas(t, true)
	abrir := func(doc string) DocumentoDTO {
		t.Helper()
		d, errAbrir := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: doc})
		if errAbrir != nil {
			t.Fatal(errAbrir)
		}
		return d
	}
	guardar := func() map[string]ResultadoGuardadoDTO {
		t.Helper()
		rs, errG := e.c.Documentos.GuardarAlcance(AlcanceDTO{Alcance: "todo"})
		if errG != nil {
			t.Fatal(errG)
		}
		out := map[string]ResultadoGuardadoDTO{}
		for _, r := range rs {
			out[r.DocumentoID] = r
		}
		return out
	}
	enDisco := func() string {
		b, _ := os.ReadFile(archivo)
		return string(b)
	}

	reemplazarTodo(t, e, abrir(id), latin1BPMN+"é\"/>", "g1")
	if r := guardar(); r[id].Codigo != "" || enDisco() != latin1BPMN+"\xe9\"/>" {
		t.Fatalf("ISO-8859-1: %+v %q", r[id], enDisco())
	}
	reemplazarTodo(t, e, abrir(id), latin1BPMN+"€\"/>", "g2")
	reemplazarTodo(t, e, abrir(idVentas), "Table otra {}\n", "g3")
	r := guardar()
	if r[id].Codigo != documents.CodigoCaracterNoAdmitido || enDisco() != latin1BPMN+"\xe9\"/>" {
		t.Fatalf("carácter que no cabe: %+v %q", r[id], enDisco())
	}
	if r[idVentas].Codigo != "" || contenidoVentas(t, e) != "Table otra {}\n" {
		t.Fatalf("los demás se guardan: %+v", r[idVentas])
	}
	if _, err = e.c.Documentos.PasarAUTF8(RefDocumentoDTO{DocumentoID: id}); err != nil {
		t.Fatal(err)
	}
	if r = guardar(); r[id].Codigo != "" || enDisco() != "<?xml version=\"1.0\" encoding=\"UTF-8\"?><a n=\"€\"/>" {
		t.Fatalf("UTF-8: %+v %q", r[id], enDisco())
	}
	if _, err = e.c.Documentos.Deshacer(RefDocumentoDTO{DocumentoID: id}); err != nil {
		t.Fatal(err)
	}
	if texto, _ := e.n.docs.Texto(id); texto != latin1BPMN+"€\"/>" {
		t.Fatalf("pasar a UTF-8 se deshace en un paso: %q", texto)
	}
}
