//go:build !server

package main

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"diagramas/services"
)

// enviadorWails es el adaptador de las notificaciones del sistema (014 T014):
// traduce las opciones de services al servicio de notificaciones de Wails v3,
// que en Windows usa go-toast. Es el único punto que importa Wails para esto.
type enviadorWails struct {
	enviar func(notifications.NotificationOptions) error
}

var errSinServicioNotificaciones = errors.New("servicio de notificaciones no disponible")

// SendNotification entrega la notificación al sistema o devuelve su fallo.
func (e enviadorWails) SendNotification(o services.OpcionesNotificacion) error {
	if e.enviar == nil {
		return errSinServicioNotificaciones
	}
	return e.enviar(notifications.NotificationOptions{ID: o.ID, Title: o.Title, Body: o.Body, Data: o.Data})
}

// respuestaNotificacion atiende la pulsación del cuerpo de una notificación:
// pide abrir la comparación y trae la ventana al frente.
func respuestaNotificacion(d *services.Dependencias, alFrente func()) func(notifications.NotificationResult) {
	return func(r notifications.NotificationResult) {
		if r.Error != nil || r.Response.ActionIdentifier != notifications.DefaultActionIdentifier {
			return
		}
		if services.PulsacionNotificacion(d, r.Response.UserInfo) {
			alFrente()
		}
	}
}

// conectarNotificaciones registra el servicio de Wails y lo conecta a los
// avisos. Solo en escritorio: la server build no notifica.
func conectarNotificaciones(op *application.Options, d *services.Dependencias) {
	if d.Ingenieria == nil {
		return
	}
	s := notifications.New()
	s.OnNotificationResponse(respuestaNotificacion(d, func() {
		if v := ventanaPrincipal; v != nil {
			v.Restore()
			v.Focus()
		}
	}))
	op.Services = append(op.Services, application.NewService(s))
	d.Ingenieria.Notificador = services.NuevoNotificadorSistema(enviadorWails{enviar: s.SendNotification},
		services.ImportanciasNotificadas(d.Preferencias))
}
