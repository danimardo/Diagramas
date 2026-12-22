// Package inuse detecta los procesos de escritorio y de CLI que se ejecutan
// desde la instalación (RF-073, D-016-1, R-002). Cada proceso mantiene
// bloqueado un archivo en-uso/<tipo>-<pid> durante su vida; el instalador y el
// actualizador intentan borrarlos: los que siguen bloqueados son procesos
// vivos y los demás son restos que se borran. El bloqueo lo aporta el
// adaptador del sistema (internal/platform/windows).
package inuse

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Carpeta de las marcas dentro de la carpeta de datos de la instalación.
const Carpeta = "en-uso"

// Tipo de proceso.
type Tipo string

// Tipos admitidos.
const (
	TipoEscritorio Tipo = "escritorio"
	TipoCLI        Tipo = "cli"
)

// ProcesoEnUso es un proceso vivo detectado (data-model.md).
type ProcesoEnUso struct {
	PID     int
	Tipo    Tipo
	Archivo string
}

// Bloqueador crea y bloquea en exclusiva un archivo hasta que se cierra.
type Bloqueador func(ruta string) (io.Closer, error)

// ErrTipo indica un tipo de proceso no admitido.
var ErrTipo = errors.New("tipo de proceso no admitido")

// Registrar crea la marca del proceso y la mantiene bloqueada hasta Close.
func Registrar(dir string, pid int, tipo Tipo, bloquear Bloqueador) (io.Closer, error) {
	if tipo != TipoEscritorio && tipo != TipoCLI {
		return nil, ErrTipo
	}
	carpeta := filepath.Join(dir, Carpeta)
	if err := os.MkdirAll(carpeta, 0o700); err != nil {
		return nil, err
	}
	return bloquear(filepath.Join(carpeta, string(tipo)+"-"+strconv.Itoa(pid)))
}

// Detectar devuelve los procesos vivos, salvo excluirPID (el propio), y el
// número de restos borrados. Los archivos que no siguen el patrón no se tocan.
func Detectar(dir string, excluirPID int) (vivos []ProcesoEnUso, restos int, err error) {
	carpeta := filepath.Join(dir, Carpeta)
	entradas, err := os.ReadDir(carpeta)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	for _, e := range entradas {
		tipo, pid, ok := interpretar(e.Name())
		if !ok || e.IsDir() {
			continue
		}
		if pid == excluirPID {
			continue
		}
		ruta := filepath.Join(carpeta, e.Name())
		if errRm := os.Remove(ruta); errRm != nil {
			if errors.Is(errRm, os.ErrNotExist) {
				continue
			}
			vivos = append(vivos, ProcesoEnUso{PID: pid, Tipo: tipo, Archivo: ruta})
			continue
		}
		restos++
	}
	return vivos, restos, nil
}

func interpretar(nombre string) (Tipo, int, bool) {
	t, p, ok := strings.Cut(nombre, "-")
	if !ok || (Tipo(t) != TipoEscritorio && Tipo(t) != TipoCLI) {
		return "", 0, false
	}
	pid, err := strconv.Atoi(p)
	if err != nil || pid <= 0 {
		return "", 0, false
	}
	return Tipo(t), pid, true
}
