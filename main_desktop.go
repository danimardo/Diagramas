//go:build !server

package main

import (
	"io"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"diagramas/internal/credentials"
	"diagramas/internal/inuse"
	"diagramas/internal/logging"
	"diagramas/internal/menu"
	winplat "diagramas/internal/platform/windows"
	"diagramas/internal/updates"
	"diagramas/services"
)

func nuevoEntorno() (entorno, error) {
	r, err := winplat.RutasDesde(os.Getenv)
	if err != nil {
		return entorno{}, err
	}
	personal, _ := os.UserHomeDir()
	return entorno{
		rutas:          rutas{Datos: r.Datos, Registros: r.Registros, Preferencias: r.Preferencias, Personal: personal, Documentos: winplat.CarpetaDocumentos()},
		credenciales:   credentials.NuevoSistema("Diagramas"),
		clavesPolitica: func() string { return clavesPolitica },
		registrarProceso: func(datos string) (io.Closer, error) {
			return inuse.Registrar(datos, os.Getpid(), inuse.TipoEscritorio, winplat.BloquearExclusivo)
		},
		actualizador:  conectarActualizador,
		sistema:       winplat.VersionSistema,
		idiomaSistema: winplat.IdiomaSistema,
		apariencia: func() services.AparienciaSistema {
			a := winplat.AparienciaSistema()
			return services.AparienciaSistema{Oscuro: a.Oscuro, Transparencia: a.Transparencia, MovimientoReducido: a.MovimientoReducido}
		},
		ajustar: func(op *application.Options, d *services.Dependencias, reg *logging.Registrador) {
			ajustarMedida(op)
			if args := os.Args[1:]; len(args) > 0 {
				dir, _ := os.Getwd() // sin carpeta, solo se aceptan rutas absolutas
				d.AlVentanaUtil = func() { recibirDeOtraInstancia(d, reg, args, dir) }
			}
			conectarNotificaciones(op, d)
			op.SingleInstance = &application.SingleInstanceOptions{
				UniqueID: "app.diagramas.escritorio",
				OnSecondInstanceLaunch: func(datos application.SecondInstanceData) {
					args := datos.Args
					if len(args) > 0 {
						args = args[1:]
					}
					recibirDeOtraInstancia(d, reg, args, datos.WorkingDir)
					if v := ventanaPrincipal; v != nil {
						v.Restore()
						v.Focus()
					}
				},
			}
		},
		ventana: func(app *application.App, d *services.Dependencias) {
			v := app.Window.NewWithOptions(application.WebviewWindowOptions{
				Name:             "principal",
				Title:            "Diagramas",
				Width:            1280,
				Height:           800,
				MinWidth:         1024,
				MinHeight:        640,
				BackgroundColour: application.NewRGB(245, 244, 241),
				URL:              "/",
			})
			ventanaPrincipal = v
			// 001 T053: la barra de menú nativa se levanta cuando la interfaz
			// aporta las etiquetas traducidas y se rehace al cambiar de idioma.
			d.CerrarVentana = func() { v.Close() }
			// 002 T099: «Abrir carpeta» de los cambios apartados.
			d.AbrirCarpetaSistema = func(ruta string) error { return app.Env.OpenFileManager(ruta, false) }
			d.AplicarMenu = func(et menu.Etiquetas, hab menu.Habilitadas) {
				v.SetMenu(construirMenuNativo(et, hab, func(a menu.Accion) { services.PulsarMenu(d, a) }))
			}
			conectarVentanaLienzo(app, d)
			// RF-007: con cambios sin guardar, el cierre se cancela y la interfaz
			// muestra el diálogo agrupado; PermitirCierre vuelve a cerrar.
			if d.Nucleo != nil {
				d.Nucleo.AlSalir(func() { v.Close() })
				v.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
					if !d.Nucleo.SolicitarCierre() {
						e.Cancel()
						return
					}
					cerrarVentanaLienzo(app) // sin la principal no queda nada que mostrar
				})
			}
		},
	}, nil
}

var ventanaPrincipal *application.WebviewWindow

const nombreVentanaLienzo = "lienzo"

// conectarVentanaLienzo crea bajo demanda la segunda ventana, que muestra solo
// el lienzo del documento activo (005 T012, RF-017).
func conectarVentanaLienzo(app *application.App, d *services.Dependencias) {
	d.AbrirVentanaLienzo = func(titulo string) error {
		if v, ok := app.Window.GetByName(nombreVentanaLienzo); ok {
			v.Restore()
			v.Focus()
			return nil
		}
		v := app.Window.NewWithOptions(application.WebviewWindowOptions{
			Name:             nombreVentanaLienzo,
			Title:            titulo,
			Width:            1000,
			Height:           700,
			MinWidth:         640,
			MinHeight:        480,
			BackgroundColour: application.NewRGB(245, 244, 241),
			URL:              "/?ventana=lienzo",
		})
		v.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) { services.NotificarVentanaLienzoCerrada(d) })
		return nil
	}
	d.CerrarVentanaLienzo = func() { cerrarVentanaLienzo(app) }
}

func cerrarVentanaLienzo(app *application.App) {
	if v, ok := app.Window.GetByName(nombreVentanaLienzo); ok {
		v.Close()
	}
}

// Claves y dirección de producción del escritorio (ver main_claves.go). Vacías
// hasta T001 y la publicación humana.
var (
	clavesPolitica     string
	claveActualizador  string
	urlActualizaciones string
)

// conectarActualizador crea el actualizador sobre app.Updater solo si el
// paquete lleva clave pública y dirección (T001 y publicación humana). Sin
// ellas la búsqueda queda deshabilitada (fail closed).
func conectarActualizador(app *application.App, d *services.Dependencias) {
	exe, errExe := os.Executable()
	var rec *updates.Recuperador
	if errExe == nil {
		rec = verificarArranqueTrasActualizar(app, d.DatosInstalacion)
		d.Recuperador = rec
	}
	clave, err := parsearClave(claveActualizador)
	if err != nil || urlActualizaciones == "" || errExe != nil {
		return
	}
	fuente, err := services.NuevaFuenteWails(app.Updater, services.ConfigActualizador{URL: urlActualizaciones, ClavePublica: clave, Version: version, Recuperador: rec, Ejecutable: exe})
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	services.ConectarActualizacion(d, fuente, func() (uint64, error) { return winplat.EspacioLibre(dir) })
}

// verificarArranqueTrasActualizar aplica T026: si la versión actual es una
// recién instalada que no confirmó su arranque a tiempo, vuelve el ejecutable
// anterior (se usa en el siguiente arranque); si está dentro del plazo, confirma
// cuando la aplicación arranca. Los datos del usuario no se tocan.
func verificarArranqueTrasActualizar(app *application.App, datos string) *updates.Recuperador {
	rec := &updates.Recuperador{Dir: filepath.Join(datos, "actualizacion"), Bloquear: winplat.BloquearExclusivo}
	if res, _ := rec.Evaluar(version); res == updates.EnCurso {
		app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) { _ = rec.Confirmar() })
	}
	return rec
}
