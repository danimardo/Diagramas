package services

import "diagramas/internal/menu"

// EventoMenuAccion avisa a la interfaz de que se pulsó una entrada de la barra
// de menú nativa (001 T053). La interfaz ejecuta la misma acción que su atajo.
const EventoMenuAccion = "menu:accion"

// MenuAccionEventoDTO es la carga de menu:accion.
type MenuAccionEventoDTO struct {
	Accion string `json:"accion"`
}

// PulsarMenu atiende una entrada del menú nativo. «Salir» cierra la ventana
// por su camino normal, que conserva el trabajo sin guardar (RF-007); las
// demás acciones las ejecuta la interfaz.
func PulsarMenu(d *Dependencias, a menu.Accion) {
	if a == menu.AccionSalir {
		if d.CerrarVentana != nil {
			d.CerrarVentana()
		}
		return
	}
	d.Emisor.Emitir(EventoMenuAccion, MenuAccionEventoDTO{Accion: string(a)})
}
