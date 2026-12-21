package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// informeDiagnostico es el contenido del informe: solo versión, plataforma y
// estado de la política. No lleva variables de entorno, rutas del usuario,
// credenciales ni contenido de documentos, y no se envía a ninguna parte
// (RNF-078).
type informeDiagnostico struct {
	Formato  int    `json:"formato"`
	Programa string `json:"programa"`
	Version  string `json:"version"`
	Sistema  string `json:"sistema"`
	Go       string `json:"go"`
	Instante string `json:"instante"`
	Modo     string `json:"modo"`
	Minima   string `json:"minima,omitempty"`
	Origen   string `json:"origen,omitempty"`
}

func ejecutarDiagnostico(env Entorno, inv *Invocacion) int {
	inf := informeDiagnostico{
		Formato: 1, Programa: "diagramas-cli", Version: env.Version,
		Sistema: runtime.GOOS + "/" + runtime.GOARCH, Go: runtime.Version(),
		Instante: env.ahora().UTC().Format(time.RFC3339), Modo: "sin-politica",
	}
	if env.Politica != nil {
		e := env.Politica.Guarda().Estado()
		inf.Modo, inf.Minima = string(e.Modo), e.Minima
		if v := env.Politica.Vigente(); v != nil {
			inf.Origen = string(v.Origen)
		}
	}
	datos, err := json.MarshalIndent(inf, "", "  ")
	if err != nil {
		fallo(env, err)
		return CodigoFallo
	}
	if err := escribirNuevo(inv.Opciones.Texto("out"), append(datos, '\n')); err != nil {
		fallo(env, err)
		return CodigoFallo
	}
	return CodigoCorrecto
}

func (e Entorno) ahora() time.Time {
	if e.Ahora != nil {
		return e.Ahora()
	}
	return time.Now()
}

// escribirNuevo crea el archivo sin sustituir uno existente.
func escribirNuevo(ruta string, datos []byte) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		return fmt.Errorf("no se pudo crear la carpeta de %s: %w", filepath.Base(ruta), err)
	}
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // destino elegido por la persona con --out
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s ya existe; no se sobrescribe", filepath.Base(ruta))
	}
	if err != nil {
		return fmt.Errorf("no se pudo crear %s: %w", filepath.Base(ruta), err)
	}
	_, errW := f.Write(datos)
	if errC := f.Close(); errW == nil {
		errW = errC
	}
	if errW != nil {
		_ = os.Remove(ruta)
		return fmt.Errorf("no se pudo escribir %s: %w", filepath.Base(ruta), errW)
	}
	return nil
}
