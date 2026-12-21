//go:build !server

package main

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"diagramas/services"
)

// 014 T014: el adaptador de Windows traduce las opciones del servicio sin
// añadir datos y propaga el fallo del sistema. No se entrega ninguna
// notificación real: la comprobación nativa es T018.
func TestAdaptadorNotificacionesTraduceYPropagaElFallo(t *testing.T) {
	var recibido notifications.NotificationOptions
	ok := enviadorWails{enviar: func(o notifications.NotificationOptions) error { recibido = o; return nil }}
	err := ok.SendNotification(services.OpcionesNotificacion{ID: "a1", Title: "T", Body: "B", Data: map[string]any{"proyecto": "p"}})
	if err != nil || recibido.ID != "a1" || recibido.Title != "T" || recibido.Body != "B" || recibido.Data["proyecto"] != "p" {
		t.Fatalf("traducción: %+v %v", recibido, err)
	}
	fallo := errors.New("sin permiso")
	mal := enviadorWails{enviar: func(notifications.NotificationOptions) error { return fallo }}
	if err = mal.SendNotification(services.OpcionesNotificacion{ID: "a2", Title: "T"}); !errors.Is(err, fallo) {
		t.Fatalf("el fallo debe propagarse: %v", err)
	}
	if err = (enviadorWails{}).SendNotification(services.OpcionesNotificacion{ID: "a3", Title: "T"}); err == nil {
		t.Fatal("sin servicio debe fallar, no entregar en silencio")
	}
}
