package services

import (
	"errors"
	"strings"
	"testing"

	"diagramas/internal/notices"
)

// 014 T014: el contenido de la notificación del sistema no lleva
// definiciones, valores ni nombres de la base; y si el permiso se deniega, el
// centro integrado sigue disponible (CA-059h).

type enviadorFalso struct {
	enviadas []OpcionesNotificacion
	err      error
}

func (e *enviadorFalso) SendNotification(o OpcionesNotificacion) error {
	if e.err != nil {
		return e.err
	}
	e.enviadas = append(e.enviadas, o)
	return nil
}

func TestNotificadorSistemaSoloContenidoMinimo(t *testing.T) {
	f := &enviadorFalso{}
	n := NuevoNotificadorSistema(f, func(i notices.Importancia) bool { return i == notices.Alta || i == notices.Media })
	err := n.Notificar(notices.Notificacion{ID: "a1", ProyectoID: "p1", Importancia: notices.Alta, Tipo: "baja", ElementoTipo: "columna"})
	if err != nil || len(f.enviadas) != 1 {
		t.Fatalf("envío: %v %d", err, len(f.enviadas))
	}
	o := f.enviadas[0]
	if o.ID != "a1" || o.Title == "" || o.Body == "" || o.Data["proyecto"] != "p1" || o.Data["aviso"] != "a1" {
		t.Fatalf("opciones: %+v", o)
	}
	if !strings.Contains(strings.ToLower(o.Body), "columna") {
		t.Fatalf("el cuerpo indica el tipo de cambio: %q", o.Body)
	}
	// La importación desactivada no envía nada ni falla.
	if err := n.Notificar(notices.Notificacion{ID: "a2", ProyectoID: "p1", Importancia: notices.Baja, Tipo: "alta", ElementoTipo: "tabla"}); err != nil || len(f.enviadas) != 1 {
		t.Fatalf("importancia desactivada: %v %d", err, len(f.enviadas))
	}
}

func TestNotificadorSistemaPermisoDenegadoNoRompeElCentro(t *testing.T) {
	f := &enviadorFalso{err: errors.New("permiso denegado")}
	n := NuevoNotificadorSistema(f, func(notices.Importancia) bool { return true })
	err := n.Notificar(notices.Notificacion{ID: "a1", ProyectoID: "p1", Importancia: notices.Alta, Tipo: "baja", ElementoTipo: "tabla"})
	if !errors.Is(err, ErrNotificacionSistema) {
		t.Fatalf("debe devolver un error tipado para que el llamador use el centro interno: %v", err)
	}
	// Sin enviador (server build o sin permiso), no hay envío ni pánico.
	if err := NuevoNotificadorSistema(nil, nil).Notificar(notices.Notificacion{ID: "x", Importancia: notices.Alta}); err != nil {
		t.Fatalf("sin enviador: %v", err)
	}
}
