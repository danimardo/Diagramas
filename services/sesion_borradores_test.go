package services

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/validation"
)

// conBorrador deja el documento de ventas «mantenido como borrador» y reinicia.
func conBorrador(t *testing.T) (*entorno002, DocumentoDTO, string) {
	t.Helper()
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	original, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, "Table borrador {}\n", "g")
	// El reloj del núcleo es fijo: el archivo es anterior al borrador.
	antes := e.reloj.Ahora().Add(-time.Hour)
	if err = os.Chtimes(ruta, antes, antes); err != nil {
		t.Fatal(err)
	}
	r, err := e.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{idVentas}, Decision: "mantener-borradores"})
	if err != nil || len(r.Cerrados) != 1 {
		t.Fatalf("mantener: %+v %v", r, err)
	}
	return e.reiniciar(t), doc, string(original)
}

func reabrirVentas(t *testing.T, e *entorno002) DocumentoDTO {
	t.Helper()
	p := e.abrirVentas(t, true)
	d, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.c.Sesion.RecuperarBorrador(BorradorDTO{DocumentoID: d.ID, Nombre: d.Nombre, Tipo: d.Tipo})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// 002 T084 · RF-007 y CA-007: el borrador de un documento con ruta se recupera
// sin alterar el original.
func TestRecuperarBorradorDeDocumentoConRuta(t *testing.T) {
	e, _, original := conBorrador(t)
	d := reabrirVentas(t, e)
	if d.Texto != "Table borrador {}\n" || d.Estado != "modificado" || d.ProyectoID == "" {
		t.Fatalf("recuperado: %+v", d)
	}
	ruta := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	if b, _ := os.ReadFile(ruta); string(b) != original {
		t.Fatal("el original no debe cambiar")
	}
	if _, err := e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
}

// El archivo cambió después del borrador: queda en conflicto, sin sobrescribir.
func TestRecuperarBorradorConArchivoCambiadoFuera(t *testing.T) {
	e, _, _ := conBorrador(t)
	ruta := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	if err := os.WriteFile(ruta, []byte("Table ajena {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	despues := e.reloj.Ahora().Add(time.Hour)
	if err := os.Chtimes(ruta, despues, despues); err != nil {
		t.Fatal(err)
	}
	d := reabrirVentas(t, e)
	if d.Texto != "Table borrador {}\n" || d.Estado != "en-conflicto" {
		t.Fatalf("conflicto: %+v", d)
	}
	if _, err := e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); !validation.Es(err, "DOC-CONFLICTO") {
		t.Fatalf("guardar: %v", err)
	}
	if b, _ := os.ReadFile(ruta); string(b) != "Table ajena {}\n" {
		t.Fatal("no se sobrescribe")
	}
}

// RF-008: sin protección, «mantener como borradores» no cierra con cambios.
func TestMantenerBorradoresSinProteccion(t *testing.T) {
	e := nuevo002(t)
	e.n.op.SinProteccion = true
	nuevo, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, nuevo, "Table a {}", "g")
	r, err := e.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{nuevo.ID}, Decision: "mantener-borradores"})
	if !validation.Es(err, CodigoProteccion) || len(r.Cerrados) != 0 {
		t.Fatalf("sin protección: %+v %v", r, err)
	}
}
