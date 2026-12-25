package services

import (
	"errors"
	"fmt"

	"diagramas/internal/notices"
	"diagramas/internal/preferences"
)

// ErrNotificacionSistema indica que el sistema no entregó la notificación
// (permiso denegado o servicio no disponible). Los avisos siguen en el
// centro integrado y en los indicadores del proyecto (CA-059h).
var ErrNotificacionSistema = errors.New("notificación del sistema no entregada")

// OpcionesNotificacion es lo que se entrega al sistema, con los campos del
// servicio de notificaciones de Wails v3 que se usan.
type OpcionesNotificacion struct {
	ID    string
	Title string
	Body  string
	Data  map[string]any
}

// EnviadorNotificaciones entrega una notificación al sistema. El adaptador
// de Windows sería el servicio de Wails v3 (notifications.New()), pero su
// implementación importa go-toast (git.sr.ht/~jackmordaunt/go-toast/v2), que
// no figura en docs/versiones.md ni en go.sum: hasta autorizarla no se
// registra (014 research.md, T014). Para que el toast salga con la identidad
// de la aplicación hace falta además el AppUserModelID y el acceso directo
// del instalador de 016 (T012).
type EnviadorNotificaciones interface {
	SendNotification(OpcionesNotificacion) error
}

// NotificadorSistema implementa notices.Notificador con el adaptador de
// Windows de Wails v3. El contenido es mínimo: tipo de cambio y de
// elemento, sin nombres, valores ni definiciones.
type NotificadorSistema struct {
	envio  EnviadorNotificaciones
	activa func(notices.Importancia) bool
}

// NuevoNotificadorSistema crea el notificador. activa decide qué
// importancias se notifican; nil las notifica todas. envio nil no envía.
func NuevoNotificadorSistema(envio EnviadorNotificaciones, activa func(notices.Importancia) bool) *NotificadorSistema {
	return &NotificadorSistema{envio: envio, activa: activa}
}

// ImportanciasNotificadas decide con los ajustes de la persona qué
// importancias se notifican en el sistema (014 RF-059e).
func ImportanciasNotificadas(p *preferences.Servicio) func(notices.Importancia) bool {
	return func(i notices.Importancia) bool { return p.NotificaImportancia(string(i)) }
}

var nombresCambio = map[string]string{"alta": "Alta", "baja": "Eliminación", "cambio": "Cambio", "renombrado": "Posible renombrado"}

// Notificar envía la notificación si su importancia está activada.
func (n *NotificadorSistema) Notificar(x notices.Notificacion) error {
	if n.envio == nil || (n.activa != nil && !n.activa(x.Importancia)) {
		return nil
	}
	cambio := nombresCambio[x.Tipo]
	if cambio == "" {
		cambio = "Cambio"
	}
	err := n.envio.SendNotification(OpcionesNotificacion{
		ID:    x.ID,
		Title: "Diagramas: cambio en la base de datos",
		Body:  fmt.Sprintf("%s de %s (importancia %s). Abre el centro de avisos para revisarlo.", cambio, x.ElementoTipo, x.Importancia),
		Data:  map[string]any{"proyecto": x.ProyectoID, "aviso": x.ID},
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotificacionSistema, err)
	}
	return nil
}

// EventoAbrirComparacion pide a la ventana abrir la comparación del aviso
// cuya notificación del sistema se pulsó (RF-059e, CA-059h).
const EventoAbrirComparacion = "aviso:abrir-comparacion"

// AbrirComparacionEventoDTO identifica el aviso pulsado.
type AbrirComparacionEventoDTO struct {
	ProyectoID string `json:"proyectoId"`
	AvisoID    string `json:"avisoId"`
}

// PulsacionNotificacion valida los datos que devuelve el sistema (los de
// Notificar) y, si valen, pide abrir la comparación. No aplica nada.
func PulsacionNotificacion(d *Dependencias, datos map[string]any) bool {
	proyecto, _ := datos["proyecto"].(string)
	aviso, _ := datos["aviso"].(string)
	const maximo = 200
	if d.Emisor == nil || proyecto == "" || aviso == "" || len(proyecto) > maximo || len(aviso) > maximo {
		return false
	}
	d.Emisor.Emitir(EventoAbrirComparacion, AbrirComparacionEventoDTO{ProyectoID: proyecto, AvisoID: aviso})
	return true
}
