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

// 014 T030: solo la pulsación del cuerpo, sin error, abre la comparación y
// trae la ventana al frente.
func TestRespuestaDeNotificacion(t *testing.T) {
	em := &emisorContado{}
	frente := 0
	responder := respuestaNotificacion(&services.Dependencias{Emisor: em}, func() { frente++ })
	datos := map[string]any{"proyecto": "p", "aviso": "a"}
	respuesta := func(accion string, fallo error) notifications.NotificationResult {
		return notifications.NotificationResult{Error: fallo, Response: notifications.NotificationResponse{ActionIdentifier: accion, UserInfo: datos}}
	}
	responder(respuesta("otra", nil))
	responder(respuesta(notifications.DefaultActionIdentifier, errors.New("ilegible")))
	if frente != 0 || em.n != 0 {
		t.Fatal("actuó sin pulsación válida")
	}
	responder(respuesta(notifications.DefaultActionIdentifier, nil))
	if frente != 1 || em.n != 1 {
		t.Fatalf("frente=%d eventos=%d", frente, em.n)
	}
}

type emisorContado struct{ n int }

func (e *emisorContado) Emitir(string, any) { e.n++ }
