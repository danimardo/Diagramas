//go:build windows

// Package windows concentra lo exclusivo de Windows (CON-007): idioma, tema,
// transparencia, movimiento reducido y rutas de datos del usuario.
package windows

import (
	"errors"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Rutas de datos del usuario.
type Rutas struct {
	Datos        string
	Registros    string
	Preferencias string
}

// RutasDesde calcula las rutas con la función de entorno indicada.
func RutasDesde(getenv func(string) string) (Rutas, error) {
	roaming, local := getenv("APPDATA"), getenv("LOCALAPPDATA")
	if roaming == "" || local == "" {
		return Rutas{}, errors.New("faltan APPDATA o LOCALAPPDATA")
	}
	if !filepath.IsAbs(roaming) || !filepath.IsAbs(local) {
		return Rutas{}, errors.New("APPDATA y LOCALAPPDATA deben ser rutas absolutas")
	}
	datos := filepath.Join(roaming, "Diagramas")
	return Rutas{
		Datos:        datos,
		Registros:    filepath.Join(local, "Diagramas", "Registros"),
		Preferencias: filepath.Join(datos, "preferencias.db"),
	}, nil
}

// IdiomaSistema devuelve la primera etiqueta de idioma preferida del usuario,
// por ejemplo «es-ES». Si no se puede leer, devuelve «es».
func IdiomaSistema() string {
	idiomas, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil || len(idiomas) == 0 || idiomas[0] == "" {
		return "es"
	}
	return idiomas[0]
}

// Apariencia del sistema.
type Apariencia struct {
	Oscuro             bool
	Transparencia      bool
	MovimientoReducido bool
}

const claveTemas = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

// AparienciaSistema lee el tema, la transparencia y la animación de Windows.
// Ante un error usa claro, con transparencia y sin reducción de movimiento.
func AparienciaSistema() Apariencia {
	a := Apariencia{Transparencia: true}
	if k, err := registry.OpenKey(registry.CURRENT_USER, claveTemas, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetIntegerValue("AppsUseLightTheme"); err == nil {
			a.Oscuro = v == 0
		}
		if v, _, err := k.GetIntegerValue("EnableTransparency"); err == nil {
			a.Transparencia = v != 0
		}
		_ = k.Close()
	}
	a.MovimientoReducido = !animacionActiva()
	return a
}

var (
	user32                = windows.NewLazySystemDLL("user32.dll")
	systemParametersInfoW = user32.NewProc("SystemParametersInfoW")
)

const spiGetClientAreaAnimation = 0x1042

func animacionActiva() bool {
	var activa int32 = 1
	r, _, _ := systemParametersInfoW.Call(spiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&activa)), 0) //nolint:gosec // SystemParametersInfoW exige un puntero a la variable de salida
	if r == 0 {
		return true
	}
	return activa != 0
}
