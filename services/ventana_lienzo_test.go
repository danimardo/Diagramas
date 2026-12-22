package services

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// 005 T012: el lienzo pasa a otra ventana, sigue al documento activo y vuelve.
func TestVentanaLienzo(t *testing.T) {
	e := nuevo002(t, motorTablas{})
	s := e.c.VentanaLienzo
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}

	if err = s.Abrir(AbrirVentanaLienzoDTO{Titulo: "Lienzo"}); !validation.Es(err, CodigoVentanaNoDisponible) {
		t.Fatalf("sin ventanas nativas: %v", err)
	}
	var titulos []string
	fallo := errors.New("webview")
	cerradas := 0
	s.d.AbrirVentanaLienzo = func(titulo string) error { titulos = append(titulos, titulo); return fallo }
	s.d.CerrarVentanaLienzo = func() { cerradas++ }
	if err = s.Abrir(AbrirVentanaLienzoDTO{Titulo: "Lienzo"}); !validation.Es(err, CodigoVentanaNoDisponible) || s.Estado().Abierta {
		t.Fatalf("un fallo al abrir no deja la ventana abierta: %v", err)
	}
	for _, malo := range []string{"", "a\nb", strings.Repeat("x", 201)} {
		if s.Abrir(AbrirVentanaLienzoDTO{Titulo: malo}) == nil {
			t.Fatalf("título %q aceptado", malo)
		}
	}
	fallo = nil
	if err = s.Abrir(AbrirVentanaLienzoDTO{Titulo: "Lienzo"}); err != nil || !s.Estado().Abierta {
		t.Fatalf("abrir: %v", err)
	}

	if err = s.FijarDocumento(doc.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.FijarSeleccion(SeleccionLienzoDTO{DocumentoID: doc.ID, Elementos: []string{"tabla:a"}, Origen: "lienzo"}); err != nil {
		t.Fatal(err)
	}
	est := s.Estado()
	if est.DocumentoID != doc.ID || !slices.Equal(est.Seleccion, []string{"tabla:a"}) || est.Origen != "lienzo" || !est.Disponible {
		t.Fatalf("estado %+v", est)
	}
	for nombre, x := range map[string]SeleccionLienzoDTO{
		"otro documento": {DocumentoID: "x", Elementos: []string{"tabla:a"}, Origen: "lienzo"},
		"origen":         {DocumentoID: doc.ID, Origen: "otra"},
		"identificador":  {DocumentoID: doc.ID, Elementos: []string{"a\x00"}, Origen: "lienzo"},
		"tope":           {DocumentoID: doc.ID, Elementos: make([]string, maxSeleccionVisual+1), Origen: "lienzo"},
	} {
		if s.FijarSeleccion(x) == nil {
			t.Errorf("%s: aceptado", nombre)
		}
	}
	if err = s.FijarDocumento("no-existe"); err == nil {
		t.Error("documento desconocido aceptado")
	}

	// La escena vigente se lee sin pedir otra, que cancelaría la de la ventana principal.
	if r, errEscena := s.Escena(doc.ID); errEscena != nil || r.Escena != nil {
		t.Fatalf("sin escena: %+v %v", r, err)
	}
	op, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Lenguaje: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	esperarEscena(t, e, op.OperacionID)
	if r, err := s.Escena(doc.ID); err != nil || r.Escena == nil || r.Escena.DocumentoID != doc.ID {
		t.Fatalf("escena: %+v %v", r, err)
	}
	if s.Estado().Lenguaje != "dbml" {
		t.Fatalf("lenguaje %q", s.Estado().Lenguaje)
	}

	// Un cambio del complemento avisa a la otra ventana.
	si := true
	if _, err := e.c.Complemento.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: doc.ID, Grupo: "g",
		Cambios: []CambioVisualDTO{{Tipo: "fijado", ElementoID: "tabla:a", Fijado: &si}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Complemento.Deshacer(RefComplementoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range e.em.nombres() {
		if x == EventoComplementoCambio {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("lienzo:complemento emitido %d veces, se esperaban 2", n)
	}

	// Cambiar de documento vacía la selección; cerrar la ventana la devuelve.
	if err := s.FijarDocumento(""); err != nil || len(s.Estado().Seleccion) != 0 {
		t.Fatalf("sin documento: %v %+v", err, s.Estado())
	}
	NotificarVentanaLienzoCerrada(s.d)
	if s.Estado().Abierta {
		t.Fatal("la persona cerró la ventana y sigue abierta")
	}
	if err := s.Cerrar(); err != nil || cerradas != 0 {
		t.Fatalf("cerrar sin ventana abierta no hace nada: %v %d", err, cerradas)
	}
	if err := s.Abrir(AbrirVentanaLienzoDTO{Titulo: "Lienzo"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Cerrar(); err != nil || cerradas != 1 || s.Estado().Abierta {
		t.Fatalf("cerrar: %v %d", err, cerradas)
	}
	if !slices.Contains(e.em.nombres(), EventoVentanaLienzo) {
		t.Fatal("no se emitió lienzo:ventana")
	}
}
