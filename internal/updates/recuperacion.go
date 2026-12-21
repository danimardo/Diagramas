package updates

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"diagramas/internal/validation"
)

// Recuperación tras una actualización (T026, R2-05, CA-016-A): antes de
// instalar se guarda una copia del ejecutable anterior; la versión nueva debe
// confirmar su arranque correcto dentro de un plazo; si no lo hace, el
// siguiente arranque restaura la copia. Solo se toca el ejecutable: los datos
// del usuario (proyectos, borradores, preferencias) no se leen ni se escriben.
//
// Cubre el caso en que la versión nueva llega a arrancar pero no se da por
// buena. Si ni siquiera arranca, lo restaura el ayudante de Wails (.bak), que
// es el que lanza el ejecutable nuevo; esa parte se comprueba con T019.

// Códigos y plazos.
const (
	CodigoRestauracion = "ACT-RESTAURACION"
	// CodigoIntercambio: otra instancia ya está intercambiando el ejecutable
	// (T032, R2-17).
	CodigoIntercambio = "ACT-INTERCAMBIO-EN-CURSO"
	// PlazoArranque es lo que tiene la versión nueva para confirmar que
	// arrancó (ventana lista).
	PlazoArranque = 2 * time.Minute

	archivoPendiente = "pendiente.json"
	archivoBloqueo   = "intercambio.lock"
	archivoAviso     = "restauracion.json"
	maxAviso         = 1024
	carpetaCopia     = "anterior"
	maxPendiente     = 4096
)

// Pendiente describe una actualización cuyo arranque aún no se confirmó.
type Pendiente struct {
	VersionAnterior string    `json:"versionAnterior"`
	VersionNueva    string    `json:"versionNueva"`
	Ejecutable      string    `json:"ejecutable"`
	Respaldo        string    `json:"respaldo"`
	Huella          string    `json:"huella"`
	Inicio          time.Time `json:"inicio"`
}

// Resultado de Evaluar.
type Resultado string

// Resultados.
const (
	// Nada: no había actualización pendiente.
	Nada Resultado = "nada"
	// EnCurso: la versión nueva aún está dentro del plazo de confirmación.
	EnCurso Resultado = "en-curso"
	// Restaurado: venció el plazo sin confirmar y se volvió al anterior.
	Restaurado Resultado = "restaurado"
	// Descartado: sigue la versión anterior; no hay nada que restaurar.
	Descartado Resultado = "descartado"
	// FalloRestauracion: había que restaurar y no fue posible.
	FalloRestauracion Resultado = "fallo-restauracion"
)

// Recuperador gestiona la copia y la señal de arranque dentro de Dir
// (carpeta propia en los datos de la instalación).
type Recuperador struct {
	Dir   string
	Ahora func() time.Time
	Plazo time.Duration
	// Bloquear toma el bloqueo exclusivo del intercambio (T032); en
	// producción, winplat.BloquearExclusivo. Nil lo desactiva. Windows lo
	// libera al terminar el proceso, también si cae.
	Bloquear func(ruta string) (io.Closer, error)

	mu     sync.Mutex
	cierre io.Closer
}

func (r *Recuperador) bloquear() error {
	if r.Bloquear == nil {
		return nil
	}
	if err := os.MkdirAll(r.Dir, 0o750); err != nil {
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "estado"})
	}
	c, err := r.Bloquear(filepath.Join(r.Dir, archivoBloqueo))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) || isSharing(err) {
			return validation.Nuevo(CodigoIntercambio, nil)
		}
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "bloqueo"})
	}
	r.mu.Lock()
	r.cierre = c
	r.mu.Unlock()
	return nil
}

func (r *Recuperador) liberar() {
	r.mu.Lock()
	c := r.cierre
	r.cierre = nil
	r.mu.Unlock()
	if c != nil {
		_ = c.Close() // el bloqueo no guarda datos
	}
}

func (r *Recuperador) ahora() time.Time {
	if r.Ahora != nil {
		return r.Ahora()
	}
	return time.Now()
}

func (r *Recuperador) plazo() time.Duration {
	if r.Plazo > 0 {
		return r.Plazo
	}
	return PlazoArranque
}

func huellaArchivo(ruta string) (string, error) {
	f, err := os.Open(ruta) //nolint:gosec // ejecutable propio o copia propia
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }() // lectura
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// copiarAtomico copia origen en destino mediante un temporal del mismo
// directorio y un renombrado.
func copiarAtomico(origen, destino string) error {
	in, err := os.Open(origen) //nolint:gosec // ejecutable propio o copia propia
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }() // lectura
	if err = os.MkdirAll(filepath.Dir(destino), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(destino), "."+filepath.Base(destino)+".*.tmp")
	if err != nil {
		return err
	}
	_, errC := io.Copy(tmp, in)
	if err = errors.Join(errC, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err = os.Rename(tmp.Name(), destino); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

func (r *Recuperador) escribirPendiente(p Pendiente) error {
	datos, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(r.Dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(r.Dir, ".pendiente.*.tmp")
	if err != nil {
		return err
	}
	_, errW := tmp.Write(datos)
	if err = errors.Join(errW, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err = os.Rename(tmp.Name(), filepath.Join(r.Dir, archivoPendiente)); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// Preparar guarda la copia del ejecutable en uso y deja pendiente la
// confirmación de la versión nueva. Llámese justo antes de instalar; si falla,
// no debe instalarse.
func (r *Recuperador) Preparar(ejecutable, versionAnterior, versionNueva string) (err error) {
	if err = r.bloquear(); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			r.liberar()
		}
	}()
	huella, err := huellaArchivo(ejecutable)
	if err != nil {
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "sin-ejecutable"})
	}
	copia := filepath.Join(r.Dir, carpetaCopia, filepath.Base(ejecutable)+".bak")
	if err = copiarAtomico(ejecutable, copia); err != nil {
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "copia"})
	}
	p := Pendiente{VersionAnterior: versionAnterior, VersionNueva: versionNueva, Ejecutable: ejecutable, Respaldo: copia, Huella: huella, Inicio: r.ahora().UTC()}
	if err = r.escribirPendiente(p); err != nil {
		_ = os.Remove(copia) // copia propia
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "estado"})
	}
	return nil
}

// Pendiente devuelve la actualización sin confirmar, si la hay. Un archivo
// ilegible se trata como ausente.
func (r *Recuperador) Pendiente() (Pendiente, bool, error) {
	f, err := os.Open(filepath.Join(r.Dir, archivoPendiente))
	if errors.Is(err, os.ErrNotExist) {
		return Pendiente{}, false, nil
	}
	if err != nil {
		return Pendiente{}, false, err
	}
	defer func() { _ = f.Close() }() // lectura
	datos, err := io.ReadAll(io.LimitReader(f, maxPendiente+1))
	var p Pendiente
	if err != nil || len(datos) > maxPendiente || json.Unmarshal(datos, &p) != nil || p.Ejecutable == "" || p.Respaldo == "" {
		return Pendiente{}, false, nil
	}
	return p, true, nil
}

func (r *Recuperador) limpiar() {
	_ = os.Remove(filepath.Join(r.Dir, archivoPendiente))
	_ = os.RemoveAll(filepath.Join(r.Dir, carpetaCopia))
	r.liberar()
}

// Confirmar es la señal de arranque correcto de la versión nueva: borra la
// copia y lo pendiente.
func (r *Recuperador) Confirmar() error {
	if _, ok, err := r.Pendiente(); err != nil || !ok {
		r.liberar()
		return err
	}
	r.limpiar()
	return nil
}

// Evaluar se llama al arrancar con la versión en ejecución.
//   - Sin pendiente: Nada.
//   - Corre la versión anterior (el instalador no llegó a cambiar nada):
//     Descartado.
//   - Corre la nueva dentro del plazo: EnCurso (debe llamar a Confirmar
//     cuando la ventana esté lista).
//   - Corre la nueva y venció el plazo sin confirmar: se restaura la copia.
func (r *Recuperador) Evaluar(versionEnEjecucion string) (Resultado, error) {
	p, ok, err := r.Pendiente()
	if err != nil {
		return Nada, err
	}
	if !ok {
		return Nada, nil
	}
	switch {
	case versionEnEjecucion == p.VersionAnterior:
		r.limpiar()
		return Descartado, nil
	case r.ahora().Sub(p.Inicio) <= r.plazo():
		return EnCurso, nil
	}
	if err = restaurar(p, r.ahora()); err != nil {
		return FalloRestauracion, err
	}
	r.limpiar()
	// El aviso es una cortesía: si no se puede guardar, la restauración ya
	// está hecha y queda en el registro.
	_ = r.guardarAviso(AvisoRestauracion{VersionFallida: p.VersionNueva, VersionRestaurada: p.VersionAnterior, Fecha: r.ahora().UTC()})
	return Restaurado, nil
}

// restaurar devuelve el ejecutable anterior. El fallido se conserva con otro
// nombre: Windows permite renombrar un ejecutable en marcha, no borrarlo.
func restaurar(p Pendiente, ahora time.Time) error {
	huella, err := huellaArchivo(p.Respaldo)
	if err != nil || huella != p.Huella {
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "copia-no-fiable"})
	}
	fallido := fmt.Sprintf("%s.fallido-%s", p.Ejecutable, ahora.UTC().Format("20060102T150405Z"))
	if err = os.Rename(p.Ejecutable, fallido); err != nil {
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "renombrar"})
	}
	if err = copiarAtomico(p.Respaldo, p.Ejecutable); err != nil {
		_ = os.Rename(fallido, p.Ejecutable) // deshacer: nunca dejar sin ejecutable
		return validation.Nuevo(CodigoRestauracion, map[string]string{"motivo": "copiar"})
	}
	return nil
}

// isSharing reconoce la violación de uso compartido de Windows
// (ERROR_SHARING_VIOLATION, 32): otro manejador mantiene el bloqueo.
func isSharing(err error) bool {
	var e syscall.Errno
	return errors.As(err, &e) && e == 32
}

// AvisoRestauracion informa de que se volvió a la versión anterior porque la
// nueva no confirmó su arranque. Solo lleva versiones y fecha.
type AvisoRestauracion struct {
	VersionFallida    string    `json:"versionFallida"`
	VersionRestaurada string    `json:"versionRestaurada"`
	Fecha             time.Time `json:"fecha"`
}

func (r *Recuperador) guardarAviso(a AvisoRestauracion) error {
	datos, err := json.Marshal(a)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(r.Dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(r.Dir, ".restauracion.*.tmp")
	if err != nil {
		return err
	}
	_, errW := tmp.Write(datos)
	if err = errors.Join(errW, tmp.Close()); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	if err = os.Rename(tmp.Name(), filepath.Join(r.Dir, archivoAviso)); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return nil
}

// versionLimpia acepta solo lo que puede ser una versión (SemVer): se muestra
// en la interfaz y no debe llevar texto libre.
func versionLimpia(v string) bool {
	if v == "" || len(v) > 64 {
		return false
	}
	for _, c := range v {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '.' || c == '-' || c == '+') {
			return false
		}
	}
	return true
}

// TomarAviso devuelve el aviso de la última restauración y lo borra: se da una
// sola vez, en el primer arranque que lo pide. Un archivo ilegible, grande o
// con versiones que no lo son se borra y se trata como ausente.
func (r *Recuperador) TomarAviso() (AvisoRestauracion, bool) {
	ruta := filepath.Join(r.Dir, archivoAviso)
	f, err := os.Open(ruta) //nolint:gosec // archivo propio de la carpeta de actualización
	if err != nil {
		return AvisoRestauracion{}, false
	}
	datos, errLeer := io.ReadAll(io.LimitReader(f, maxAviso+1))
	_ = f.Close() // lectura
	_ = os.Remove(ruta)
	var a AvisoRestauracion
	if errLeer != nil || len(datos) > maxAviso || json.Unmarshal(datos, &a) != nil || !versionLimpia(a.VersionFallida) || !versionLimpia(a.VersionRestaurada) {
		return AvisoRestauracion{}, false
	}
	return a, true
}
