//go:build server

package services

import "testing"

// UI-TEST-009: el punto de prueba de la server build deja una operación
// interrumpida en el diario del proyecto abierto y avisa a la interfaz.
func TestSimularInterrupcion(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)

	if err := e.n.SimularInterrupcion(t.Context(), e.carpeta+"-otro"); err == nil {
		t.Fatal("un proyecto que no está abierto debe rechazarse")
	}
	if e.em.cuenta(EventoRecuperacionPendiente) != 0 {
		t.Fatal("el rechazo no debe avisar")
	}

	if err := e.n.SimularInterrupcion(t.Context(), e.carpeta); err != nil {
		t.Fatal(err)
	}
	if e.em.cuenta(EventoRecuperacionPendiente) != 1 {
		t.Fatalf("aviso: %v", e.em.eventos)
	}
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil || !doc.SoloLectura || doc.Motivo != "recuperacion" {
		t.Fatalf("restringido: %+v %v", doc, err)
	}

	// Recuperación: resolverla libera el documento.
	pend, _ := e.c.Recuperacion.Pendientes()
	if len(pend) != 1 || len(pend[0].Opciones) == 0 {
		t.Fatalf("pendientes: %+v", pend)
	}
	if err = e.c.Recuperacion.Resolver(ResolverRecuperacionDTO{OperacionID: pend[0].ID, Accion: pend[0].Opciones[0]}); err != nil {
		t.Fatal(err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); doc.SoloLectura {
		t.Fatalf("resuelto: %+v", doc)
	}
}
