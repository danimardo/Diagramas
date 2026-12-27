package services

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/validation"
)

// 002 RF-020d: el ejemplo no cuenta como cambio hasta que se modifica.
func TestNuevoConEjemplo(t *testing.T) {
	e := nuevo002(t)
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "mermaid", Ejemplo: "fr"})
	if err != nil || doc.Texto == "" || doc.Estado != "limpio" || doc.Nombre != "Sin título 1" {
		t.Fatalf("ejemplo: %v %+v", err, doc)
	}
	blanco, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "mermaid"})
	if err != nil || blanco.Texto != "" {
		t.Fatalf("en blanco: %v %+v", err, blanco)
	}
	if _, err = e.c.Documentos.Nuevo(NuevoDTO{Tipo: "mermaid", Ejemplo: "../es"}); !validation.Es(err, CodigoEjemploNoAdmitido) {
		t.Fatalf("idioma desconocido: %v", err)
	}
	if _, err = e.c.Documentos.Nuevo(NuevoDTO{Tipo: "otro", Ejemplo: "es"}); !validation.Es(err, "DOC-TIPO-NO-ADMITIDO") {
		t.Fatalf("tipo desconocido: %v", err)
	}
	// Deshacer tras editar vuelve al ejemplo, no a un documento vacío.
	reemplazarTodo(t, e, doc, "flowchart LR\n a --> b\n", "g1")
	if _, err = e.c.Documentos.Deshacer(RefDocumentoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatal(err)
	}
	i, err := e.n.docs.Instantanea(doc.ID)
	if err != nil || i.Texto != doc.Texto {
		t.Fatalf("deshacer: %v %q", err, i.Texto)
	}
}

// 002 RF-007b: cerrar un proyecto no toca sus archivos.
func TestCerrarProyecto(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	ref := ProyectoRefDTO{ProyectoID: p.ID}
	ruta := filepath.Join(e.carpeta, "manifest.json")
	antes, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	if err = e.c.Proyectos.CerrarProyecto(ref); !validation.Es(err, CodigoProyectoConDocumentos) || len(e.n.ProyectosAbiertos()) != 1 {
		t.Fatalf("con documentos abiertos no se cierra: %v", err)
	}
	if _, err = e.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{doc.ID}, Decision: "descartar"}); err != nil {
		t.Fatal(err)
	}
	if err = e.c.Proyectos.CerrarProyecto(ref); err != nil || len(e.n.ProyectosAbiertos()) != 0 {
		t.Fatalf("cerrar: %v %v", err, e.n.ProyectosAbiertos())
	}
	if err = e.c.Proyectos.CerrarProyecto(ref); !validation.Es(err, CodigoProyectoNoAbierto) {
		t.Fatalf("dos veces: %v", err)
	}
	if ahora, _ := os.ReadFile(ruta); string(ahora) != string(antes) {
		t.Fatal("cerrar no debe escribir en el proyecto")
	}
	if rs, _ := e.c.Proyectos.Recientes(); len(rs) == 0 {
		t.Fatal("sigue en recientes")
	}
	// Se vuelve a abrir con los permisos que ya tenía.
	otra, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: e.carpeta})
	if err != nil || otra.ID != p.ID || otra.Ajeno {
		t.Fatalf("reabrir: %v %+v", err, otra)
	}
}

// Una copia que termina después de cerrar el proyecto no deja un aviso.
func TestCerrarProyectoRetiraElFalloDeCopia(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	pend := e.n.copiasPendientes(time.Now().Add(24 * time.Hour))
	if len(pend) != 1 {
		t.Fatalf("pendientes %v", pend)
	}
	fallo := validation.Nuevo("COP-DESTINO-NO-VALIDO", nil)
	e.n.anotarCopia(t.Context(), pend[0], fallo)
	if len(e.n.fallosCopia) != 1 {
		t.Fatal("falta el aviso de partida")
	}
	if err := e.c.Proyectos.CerrarProyecto(ProyectoRefDTO{ProyectoID: p.ID}); err != nil {
		t.Fatal(err)
	}
	e.n.anotarCopia(t.Context(), pend[0], fallo)
	if len(e.n.fallosCopia) != 0 {
		t.Fatalf("avisos de un proyecto cerrado: %v", e.n.fallosCopia)
	}
}
