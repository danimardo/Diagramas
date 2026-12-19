// Diagramas: composición de la aplicación de escritorio y de la server build
// de pruebas. Aquí se conectan los adaptadores, el dominio y Wails.
package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"diagramas/internal/clock"
	"diagramas/internal/logging"
	"diagramas/internal/preferences"
	"diagramas/services"
)

// version del producto; la sustituye la construcción con -ldflags.
var version = "0.1.0"

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[services.AparienciaEventoDTO](services.EventoApariencia)
	application.RegisterEvent[services.RegistroEventoDTO](services.EventoRegistro)
}

// emisor adapta el gestor de eventos de Wails a services.Emisor.
type emisor struct{ app *application.App }

func (e emisor) Emitir(nombre string, datos any) {
	if e.app != nil {
		e.app.Event.Emit(nombre, datos)
	}
}

// entorno reúne lo que cambia entre escritorio y server build.
type entorno struct {
	rutas         rutas
	idiomaSistema func() string
	apariencia    func() services.AparienciaSistema
	ajustar       func(op *application.Options, d *services.Dependencias, reg *logging.Registrador)
	ventana       func(app *application.App)
}

type rutas struct {
	Registros    string
	Preferencias string
	Personal     string
}

func main() {
	if err := ejecutar(); err != nil {
		log.Fatal(err)
	}
}

func ejecutar() error {
	inicio := time.Now()
	ent, err := nuevoEntorno()
	if err != nil {
		return err
	}
	reloj := clock.Sistema()
	d := &services.Dependencias{
		Version:       version,
		IdiomaSistema: ent.idiomaSistema,
		Apariencia:    ent.apariencia,
	}
	em := &emisor{}
	d.Emisor = em
	reg, err := logging.Nuevo(logging.Opciones{
		Dir:             ent.rutas.Registros,
		Reloj:           reloj,
		Depuracion:      services.Depuracion(version),
		Personal:        ent.rutas.Personal,
		AlCambiarEstado: func(e logging.Estado) { services.NotificarRegistro(d, e) },
	})
	if err != nil {
		return err
	}
	defer reg.Cerrar()
	d.Registro = reg
	d.DesdeProceso = func() time.Duration { return time.Since(inicio) }
	reg.Registrar("ARR-PROCESO", "", logging.Campos{"monotonicoMs": int64(0)})

	prefs, err := preferences.Abrir(context.Background(), ent.rutas.Preferencias, reloj)
	if err != nil {
		return fmt.Errorf("preferencias: %w", err)
	}
	defer prefs.Cerrar()
	if prefs.Ilegible() {
		reg.Registrar("PRF-ILEGIBLE", "", logging.Campos{"motivo": "base-ilegible"})
	}
	d.Preferencias = prefs

	c := services.Nuevos(d)
	servicios := []application.Service{
		application.NewService(c.Aplicacion),
		application.NewService(c.Preferencias),
		application.NewService(c.Registro),
	}
	op := application.Options{
		Name:        "Diagramas",
		Description: "Diagramas técnicos desde código",
		Services:    servicios,
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		PanicHandler: func(p *application.PanicDetails) {
			reg.Registrar("PAN-CONTENIDO", "", logging.Campos{"operacion": "desconocida", "origen": "servicio"})
		},
	}
	ent.ajustar(&op, d, reg)
	app := application.New(op)
	em.app = app

	app.Event.OnApplicationEvent(events.Windows.SystemThemeChanged, func(*application.ApplicationEvent) {
		services.NotificarApariencia(d)
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		reg.Registrar("ARR-INICIO", "", logging.Campos{"version": version, "depuracion": services.Depuracion(version)})
	})
	ent.ventana(app)

	err = app.Run()
	reg.Registrar("ARR-CIERRE", "", logging.Campos{"duracionMs": time.Since(inicio).Milliseconds()})
	return err
}

// dirAbsoluto exige una ruta absoluta.
func dirAbsoluto(nombre, ruta string) (string, error) {
	if ruta == "" || !filepath.IsAbs(ruta) {
		return "", fmt.Errorf("%s debe ser una ruta absoluta", nombre)
	}
	return ruta, nil
}
