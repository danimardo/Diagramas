//go:build server

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"

	"diagramas/internal/credentials"
	"diagramas/internal/logging"
	"diagramas/services"
)

// En la server build (solo pruebas, TST-001) los datos llegan por
// DIAGRAMAS_DATOS, nunca de la carpeta real del usuario, y el servidor
// escucha solo en el bucle local (R-004, R1-29).
func nuevoEntorno() (entorno, error) {
	datos, err := dirAbsoluto("DIAGRAMAS_DATOS", os.Getenv("DIAGRAMAS_DATOS"))
	if err != nil {
		return entorno{}, err
	}
	puerto, err := strconv.Atoi(os.Getenv("DIAGRAMAS_PUERTO"))
	if err != nil || puerto <= 0 || puerto > 65535 {
		puerto = 34115
	}
	idioma := os.Getenv("DIAGRAMAS_IDIOMA_SISTEMA")
	if idioma == "" {
		idioma = "es-ES"
	}
	oscuro := os.Getenv("DIAGRAMAS_TEMA_SISTEMA") == "oscuro"
	secreto, err := secretoDeEntorno(os.Getenv("DIAGRAMAS_SECRETO"))
	if err != nil {
		return entorno{}, err
	}
	origen := "http://127.0.0.1:" + strconv.Itoa(puerto)
	ficheroSistema := filepath.Join(datos, "sistema.json")
	inicial := services.AparienciaSistema{Oscuro: oscuro, Transparencia: true}
	var deps *services.Dependencias
	var registro *logging.Registrador
	return entorno{
		credenciales: credentials.NuevaMemoria(),
		// Solo pruebas: DIAGRAMAS_CLAVES_POLITICA lleva claves efímeras de
		// las pruebas de extremo a extremo. El paquete distribuido no
		// contiene este código (verify:paquete).
		clavesPolitica:   func() string { return os.Getenv("DIAGRAMAS_CLAVES_POLITICA") },
		registrarProceso: func(string) (io.Closer, error) { return nil, nil },
		actualizador:     func(*application.App, *services.Dependencias) {},
		sistema:          func() string { return "server build de pruebas" },
		rutas: rutas{
			Datos:        datos,
			Registros:    filepath.Join(datos, "Registros"),
			Preferencias: filepath.Join(datos, "preferencias.db"),
			// Nunca la carpeta Documentos real en las pruebas.
			Documentos: filepath.Join(datos, "Documentos"),
		},
		idiomaSistema: func() string { return idioma },
		apariencia:    func() services.AparienciaSistema { return leerSistema(ficheroSistema, inicial) },
		ajustar: func(op *application.Options, d *services.Dependencias, reg *logging.Registrador) {
			deps = d
			registro = reg
			op.Server = application.ServerOptions{
				Host:                     "127.0.0.1",
				Port:                     puerto,
				WebSocketOriginPatterns:  []string{"127.0.0.1:" + strconv.Itoa(puerto)},
				WebSocketAllowAllOrigins: false,
			}
			op.Assets.Middleware = proteger(secreto, origen)
		},
		ventana: func(app *application.App, d *services.Dependencias) {
			// Sin ventanas nativas: la prueba abre la página de la segunda
			// ventana (/?ventana=lienzo) y Go solo lleva el estado compartido.
			d.AbrirVentanaLienzo = func(string) error { return nil }
			// ApplicationStarted no se emite en la server build: sin esto el
			// borrador y el guardado automático no se ejercitarían en las e2e.
			go nucleoEnMarcha(app.Context(), d.Nucleo)
			go vigilarSegundaInstancia(app.Context(), filepath.Join(datos, "segunda-instancia.json"), func(s segundaInstancia) {
				recibirDeOtraInstancia(d, registro, s.Args, s.Dir)
			})
			go vigilarInterrupcion(app.Context(), filepath.Join(datos, "interrupcion-simulada.json"), func(carpeta string) {
				if err := d.Nucleo.SimularInterrupcion(app.Context(), carpeta); err != nil {
					registro.Registrar("PAN-CONTENIDO", "", logging.Campos{"operacion": "simular-interrupcion", "origen": "servicio"})
				}
			})
			go vigilarPulsacion(app.Context(), filepath.Join(datos, "pulsar-notificacion.json"), func(m map[string]any) {
				services.PulsacionNotificacion(d, m)
			})
			go vigilarSistema(app.Context(), ficheroSistema, func() { services.NotificarApariencia(deps) })
		},
	}, nil
}

// dirAbsoluto exige una ruta absoluta.
func dirAbsoluto(nombre, ruta string) (string, error) {
	if ruta == "" || !filepath.IsAbs(ruta) {
		return "", fmt.Errorf("%s debe ser una ruta absoluta", nombre)
	}
	return ruta, nil
}
