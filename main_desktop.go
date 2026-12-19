//go:build !server

package main

import (
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"diagramas/internal/instance"
	"diagramas/internal/logging"
	winplat "diagramas/internal/platform/windows"
	"diagramas/services"
)

// tiposAdmitidos de la segunda instancia: vacía en 001; 002 la amplía.
var tiposAdmitidos []string

func nuevoEntorno() (entorno, error) {
	r, err := winplat.RutasDesde(os.Getenv)
	if err != nil {
		return entorno{}, err
	}
	personal, _ := os.UserHomeDir()
	return entorno{
		rutas:         rutas{Registros: r.Registros, Preferencias: r.Preferencias, Personal: personal},
		idiomaSistema: winplat.IdiomaSistema,
		apariencia: func() services.AparienciaSistema {
			a := winplat.AparienciaSistema()
			return services.AparienciaSistema{Oscuro: a.Oscuro, Transparencia: a.Transparencia, MovimientoReducido: a.MovimientoReducido}
		},
		ajustar: func(op *application.Options, d *services.Dependencias, reg *logging.Registrador) {
			op.SingleInstance = &application.SingleInstanceOptions{
				UniqueID: "app.diagramas.escritorio",
				OnSecondInstanceLaunch: func(datos application.SecondInstanceData) {
					args := datos.Args
					if len(args) > 0 {
						args = args[1:]
					}
					res := instance.Validar(args, datos.WorkingDir, tiposAdmitidos)
					descartados := 0
					for _, n := range res.Descartados {
						descartados += n
					}
					reg.Registrar("INS-ARGUMENTOS-RECIBIDOS", "", logging.Campos{"aceptados": len(res.Aceptadas), "descartados": descartados})
					for _, x := range res.Detalle {
						reg.Registrar("INS-ARGUMENTO-DESCARTADO", "", logging.Campos{"motivo": string(x.Motivo), "extension": x.Extension})
					}
					if v := ventanaPrincipal; v != nil {
						v.Restore()
						v.Focus()
					}
				},
			}
		},
		ventana: func(app *application.App) {
			ventanaPrincipal = app.Window.NewWithOptions(application.WebviewWindowOptions{
				Name:             "principal",
				Title:            "Diagramas",
				Width:            1280,
				Height:           800,
				MinWidth:         1024,
				MinHeight:        640,
				BackgroundColour: application.NewRGB(245, 244, 241),
				URL:              "/",
			})
		},
	}, nil
}

var ventanaPrincipal *application.WebviewWindow
