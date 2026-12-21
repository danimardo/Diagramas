//go:build !server

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"diagramas/internal/menu"
)

// constructorNativo adapta la barra de Wails a menu.Constructor.
type constructorNativo struct{ barra *application.Menu }

func (c constructorNativo) AnadirMenu(etiqueta string) menu.Cuerpo {
	return cuerpoNativo{c.barra.AddSubmenu(etiqueta)}
}

type cuerpoNativo struct{ m *application.Menu }

// AnadirEntrada no registra acelerador: el atajo va en la etiqueta como texto
// y lo atiende la ventana, para que no se ejecute dos veces (001 T054).
func (c cuerpoNativo) AnadirEntrada(etiqueta string, habilitada bool, pulsar func()) {
	c.m.Add(etiqueta).SetEnabled(habilitada).OnClick(func(*application.Context) { pulsar() })
}

func (c cuerpoNativo) AnadirSeparador() { c.m.AddSeparator() }

// construirMenuNativo levanta una barra nueva con las etiquetas de la interfaz.
// Los atajos solo se muestran: los registra la interfaz (menu.Entrada).
func construirMenuNativo(et menu.Etiquetas, hab menu.Habilitadas, pulsar func(menu.Accion)) *application.Menu {
	barra := application.NewMenu()
	menu.Construir(constructorNativo{barra}, et, hab, pulsar)
	return barra
}
