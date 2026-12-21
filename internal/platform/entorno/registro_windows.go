//go:build windows

package entorno

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	valorPath      = "Path"
	valorAnadido   = "PathAnadido"
	prefijoPruebas = `Software\DiagramasPruebas\`
)

// ErrDestinoPruebas indica una subclave de pruebas fuera de su prefijo.
var ErrDestinoPruebas = errors.New("la clave de pruebas debe estar bajo Software\\DiagramasPruebas")

// Destino indica dónde se escribe: el PATH del usuario y la clave donde el
// instalador anota lo que añadió. Siempre bajo HKEY_CURRENT_USER.
type Destino struct {
	entorno string
	estado  string
	avisar  bool
}

// Real es el destino de producción: HKCU\Environment y HKCU\Software\Diagramas.
func Real() Destino {
	return Destino{entorno: "Environment", estado: `Software\Diagramas`, avisar: true}
}

// Pruebas es un destino propio bajo HKCU\Software\DiagramasPruebas\<sub>. Nunca
// toca el PATH real ni avisa a las demás aplicaciones.
func Pruebas(sub string) (Destino, error) {
	sub = strings.Trim(sub, `\`)
	if sub == "" || strings.Contains(sub, "..") || strings.Contains(sub, "/") {
		return Destino{}, ErrDestinoPruebas
	}
	base := prefijoPruebas + sub
	return Destino{entorno: base + `\Environment`, estado: base + `\Estado`}, nil
}

// Resultado de una operación.
type Resultado struct {
	// Cambio es verdadero si se escribió el PATH.
	Cambio bool
	// Entrada es la carpeta añadida o retirada.
	Entrada string
}

func (d Destino) abrirEntorno() (registry.Key, error) {
	if !d.avisar { // destino de pruebas: la clave puede no existir
		k, _, err := registry.CreateKey(registry.CURRENT_USER, d.entorno, registry.QUERY_VALUE|registry.SET_VALUE)
		return k, err
	}
	return registry.OpenKey(registry.CURRENT_USER, d.entorno, registry.QUERY_VALUE|registry.SET_VALUE)
}

func leerPath(k registry.Key) (valor string, tipo uint32, existe bool, err error) {
	v, t, err := k.GetStringValue(valorPath)
	switch {
	case errors.Is(err, registry.ErrNotExist):
		return "", registry.EXPAND_SZ, false, nil
	case err != nil:
		return "", 0, false, fmt.Errorf("el PATH del usuario no es una cadena: %w", err)
	}
	return v, t, true, nil
}

func escribirPath(k registry.Key, valor string, tipo uint32, existe bool) error {
	if valor == "" && !existe {
		return nil
	}
	if valor == "" {
		return k.DeleteValue(valorPath)
	}
	if tipo == registry.EXPAND_SZ {
		return k.SetExpandStringValue(valorPath, valor)
	}
	return k.SetStringValue(valorPath, valor)
}

func (d Destino) anotado() (string, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, d.estado, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer k.Close()
	v, _, err := k.GetStringValue(valorAnadido)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	return v, err
}

// Anadir añade la carpeta al PATH del usuario conservando su tipo y su
// contenido. Si ya estaba, no la anota como añadida por el instalador (y no la
// retirará). Si el instalador había añadido otra carpeta antes, la sustituye.
func (d Destino) Anadir(carpeta string) (Resultado, error) {
	k, err := d.abrirEntorno()
	if err != nil {
		return Resultado{}, err
	}
	defer k.Close()
	valor, tipo, existe, err := leerPath(k)
	if err != nil {
		return Resultado{}, err
	}
	if err = ValidarCarpeta(carpeta, tipo == registry.EXPAND_SZ); err != nil {
		return Resultado{}, err
	}
	nuevo := valor
	previa, err := d.anotado()
	if err != nil {
		return Resultado{}, err
	}
	if previa != "" && normal(previa) != normal(carpeta) {
		nuevo, _ = Quitar(nuevo, previa)
	}
	nuevo, anadida, err := Anadir(nuevo, carpeta)
	if err != nil {
		return Resultado{}, err
	}
	if nuevo != valor {
		if err = escribirPath(k, nuevo, tipo, existe); err != nil {
			return Resultado{}, err
		}
		d.avisarCambio()
	}
	if anadida {
		if err = d.anotar(carpeta); err != nil {
			return Resultado{}, err
		}
	}
	return Resultado{Cambio: nuevo != valor, Entrada: carpeta}, nil
}

// Quitar retira solo la entrada que anotó Anadir.
func (d Destino) Quitar() (Resultado, error) {
	entrada, err := d.anotado()
	if err != nil || entrada == "" {
		return Resultado{}, err
	}
	k, err := d.abrirEntorno()
	if err != nil {
		return Resultado{}, err
	}
	defer k.Close()
	valor, tipo, existe, err := leerPath(k)
	if err != nil {
		return Resultado{}, err
	}
	nuevo, quitada := Quitar(valor, entrada)
	if quitada {
		if err = escribirPath(k, nuevo, tipo, existe); err != nil {
			return Resultado{}, err
		}
		d.avisarCambio()
	}
	if ek, errAbrir := registry.OpenKey(registry.CURRENT_USER, d.estado, registry.SET_VALUE); errAbrir == nil {
		_ = ek.DeleteValue(valorAnadido)
		_ = ek.Close()
	}
	return Resultado{Cambio: quitada, Entrada: entrada}, nil
}

func (d Destino) anotar(carpeta string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, d.estado, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(valorAnadido, carpeta)
}

// avisarCambio informa a Windows y a las aplicaciones abiertas de que cambió el
// entorno (WM_SETTINGCHANGE). Con plazo y sin bloquear si una ventana no
// responde. En el destino de pruebas no hace nada.
func (d Destino) avisarCambio() {
	if !d.avisar {
		return
	}
	const (
		hwndBroadcast   = 0xFFFF
		wmSettingChange = 0x001A
		smtoAbortIfHung = 0x0002
	)
	p, err := windows.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	proc := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")
	var res uintptr
	_, _, _ = proc.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(p)), smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&res))) //nolint:gosec // llamada a la API de Windows
}
