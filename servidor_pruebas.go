//go:build server

package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"diagramas/services"
)

// Infraestructura de la server build, que solo usan las pruebas de extremo a
// extremo (TST-001, T049, R1-29). Nunca entra en la build de escritorio.

const cookieSesion = "diagramas_prueba"

// secretoDeEntorno exige un secreto aleatorio por ejecución en DIAGRAMAS_SECRETO.
func secretoDeEntorno(v string) (string, error) {
	if len(v) < 32 {
		return "", errors.New("DIAGRAMAS_SECRETO debe tener al menos 32 caracteres aleatorios")
	}
	return v, nil
}

func iguales(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// proteger exige el secreto de la ejecución y el origen de la prueba. La
// primera carga presenta ?secreto=…, que se canjea por una cookie HttpOnly
// SameSite=Strict; el resto de peticiones (recursos y llamadas) llevan la
// cookie. Cualquier cabecera Origin distinta de la de la prueba se rechaza.
func proteger(secreto, origen string) application.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if o := r.Header.Get("Origin"); o != "" && o != origen {
				http.Error(w, "origen no admitido", http.StatusForbidden)
				return
			}
			if s := r.URL.Query().Get("secreto"); s != "" {
				if !iguales(s, secreto) {
					http.Error(w, "secreto no válido", http.StatusForbidden)
					return
				}
				// Sin Secure: el servidor de pruebas sirve HTTP en 127.0.0.1.
				http.SetCookie(w, &http.Cookie{ //nolint:gosec // HTTP en el bucle local, solo pruebas
					Name: cookieSesion, Value: secreto, Path: "/",
					HttpOnly: true, SameSite: http.SameSiteStrictMode,
				})
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			c, err := r.Cookie(cookieSesion)
			if err != nil || !iguales(c.Value, secreto) {
				http.Error(w, "falta el secreto de la ejecución", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// sistemaFalso es el contenido de <datos>/sistema.json, con el que las pruebas
// simulan la apariencia de Windows (UI-TEST-001 y UI-TEST-002).
type sistemaFalso struct {
	Tema               string `json:"tema"`
	Transparencia      *bool  `json:"transparencia"`
	MovimientoReducido bool   `json:"movimientoReducido"`
}

func leerSistema(ruta string, porDefecto services.AparienciaSistema) services.AparienciaSistema {
	datos, err := os.ReadFile(ruta) //nolint:gosec // archivo de la carpeta temporal de la prueba
	if err != nil {
		return porDefecto
	}
	var s sistemaFalso
	if json.Unmarshal(datos, &s) != nil {
		return porDefecto
	}
	a := porDefecto
	if s.Tema != "" {
		a.Oscuro = s.Tema == "oscuro"
	}
	if s.Transparencia != nil {
		a.Transparencia = *s.Transparencia
	}
	a.MovimientoReducido = s.MovimientoReducido
	return a
}

// vigilarSistema emite sistema:apariencia cuando cambia sistema.json, como
// haría Windows al cambiar el tema (SystemThemeChanged).
func vigilarSistema(ctx context.Context, ruta string, notificar func()) {
	var ultima time.Time
	if fi, err := os.Stat(ruta); err == nil { //nolint:gosec // archivo de la carpeta temporal de la prueba
		ultima = fi.ModTime()
	}
	t := time.NewTicker(150 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fi, err := os.Stat(ruta) //nolint:gosec // archivo de la carpeta temporal de la prueba
			if err != nil || !fi.ModTime().After(ultima) {
				continue
			}
			ultima = fi.ModTime()
			notificar()
		}
	}
}

// segundaInstancia es el contenido de <datos>/segunda-instancia.json. Solo
// existe en la server build: simula los argumentos que reenviaría otra
// instancia del escritorio (002 T039), que aquí no tiene instancia única.
type segundaInstancia struct {
	Args []string `json:"args"`
	Dir  string   `json:"dir"`
}

func leerSegundaInstancia(ruta string) (segundaInstancia, bool) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // archivo de la carpeta temporal de la prueba
	if err != nil {
		return segundaInstancia{}, false
	}
	var s segundaInstancia
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if dec.Decode(&s) != nil {
		return segundaInstancia{}, false
	}
	return s, true
}

// vigilarSegundaInstancia entrega a recibir cada versión nueva del archivo,
// como lo haría OnSecondInstanceLaunch.
func vigilarSegundaInstancia(ctx context.Context, ruta string, recibir func(segundaInstancia)) {
	alModificarse(ctx, ruta, func() {
		if s, ok := leerSegundaInstancia(ruta); ok {
			recibir(s)
		}
	})
}

// interrupcionSimulada es el contenido de <datos>/interrupcion-simulada.json:
// la carpeta de un proyecto abierto en el que simular un corte (UI-TEST-009).
type interrupcionSimulada struct {
	Carpeta string `json:"carpeta"`
}

func leerInterrupcion(ruta string) (interrupcionSimulada, bool) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // archivo de la carpeta temporal de la prueba
	if err != nil {
		return interrupcionSimulada{}, false
	}
	var s interrupcionSimulada
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if dec.Decode(&s) != nil || s.Carpeta == "" {
		return interrupcionSimulada{}, false
	}
	return s, true
}

// vigilarInterrupcion entrega a simular cada carpeta nueva del archivo.
func vigilarInterrupcion(ctx context.Context, ruta string, simular func(carpeta string)) {
	alModificarse(ctx, ruta, func() {
		if s, ok := leerInterrupcion(ruta); ok {
			simular(s.Carpeta)
		}
	})
}

// vigilarPulsacion simula la pulsación de una notificación del sistema (014
// T030), que la server build no puede mostrar: el archivo lleva sus datos.
func vigilarPulsacion(ctx context.Context, ruta string, pulsar func(map[string]any)) {
	alModificarse(ctx, ruta, func() {
		datos, err := os.ReadFile(ruta) //nolint:gosec // archivo de la carpeta temporal de la prueba
		var m map[string]any
		if err == nil && json.Unmarshal(datos, &m) == nil {
			pulsar(m)
		}
	})
}

// alModificarse llama a cb cada vez que cambia la fecha de modificación de ruta.
func alModificarse(ctx context.Context, ruta string, cb func()) {
	var ultima time.Time
	if fi, err := os.Stat(ruta); err == nil { //nolint:gosec // archivo de la carpeta temporal de la prueba
		ultima = fi.ModTime()
	}
	t := time.NewTicker(150 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			fi, err := os.Stat(ruta) //nolint:gosec // archivo de la carpeta temporal de la prueba
			if err != nil || !fi.ModTime().After(ultima) {
				continue
			}
			ultima = fi.ModTime()
			cb()
		}
	}
}
