package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"diagramas/internal/validation"
)

// Configuración externa administrada (RF-023, T007, T018): un archivo en una
// ruta fija que solo puede añadir raíces de lectura.
const (
	// MaxConfiguracionAdministrada acota la lectura (VAL-003).
	MaxConfiguracionAdministrada = 64 * 1024
	CodigoAdministrada           = "CLI-CONFIGURACION-ADMINISTRADA"
)

// ErrAdministradaInsegura indica que el archivo existe pero no cumple los
// requisitos de propietario y permisos: se ignora por completo.
var ErrAdministradaInsegura = errors.New("la configuración administrada no es de confianza")

// ConfiguracionAdministrada (data-model.md).
type ConfiguracionAdministrada struct {
	Formato       int      `json:"formato"`
	RaicesLectura []string `json:"raicesLectura"`
}

// RutaAdministrada es <ProgramData>\Diagramas\cli.json. La carpeta ProgramData
// la da quien llama (el sistema o, en pruebas, una carpeta temporal).
func RutaAdministrada(programData string) string {
	return filepath.Join(programData, "Diagramas", "cli.json")
}

// Seguridad comprueba que el archivo es de confianza: propietario
// Administradores o SYSTEM y sin escritura para Usuarios (T018).
type Seguridad func(ruta string) error

// LeerAdministrada lee y valida la configuración. Sin archivo devuelve la
// configuración vacía. Un archivo que no pasa la comprobación de seguridad no
// se lee: devuelve ErrAdministradaInsegura y ninguna raíz.
func LeerAdministrada(programData string, seguridad Seguridad) (ConfiguracionAdministrada, error) {
	ruta := RutaAdministrada(programData)
	st, err := os.Lstat(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return ConfiguracionAdministrada{Formato: 1}, nil
	}
	if err != nil || !st.Mode().IsRegular() {
		return ConfiguracionAdministrada{}, ErrAdministradaInsegura
	}
	if seguridad == nil {
		return ConfiguracionAdministrada{}, ErrAdministradaInsegura
	}
	if errSeg := seguridad(ruta); errSeg != nil {
		return ConfiguracionAdministrada{}, errors.Join(ErrAdministradaInsegura, errSeg)
	}
	f, err := os.Open(ruta) //nolint:gosec // ruta fija comprobada
	if err != nil {
		return ConfiguracionAdministrada{}, ErrAdministradaInsegura
	}
	defer func() { _ = f.Close() }()
	datos, err := io.ReadAll(io.LimitReader(f, MaxConfiguracionAdministrada+1))
	if err != nil {
		return ConfiguracionAdministrada{}, ErrAdministradaInsegura
	}
	var c ConfiguracionAdministrada
	if err := validation.DecodificarEstricto(datos, &c, MaxConfiguracionAdministrada); err != nil {
		return ConfiguracionAdministrada{}, validation.Nuevo(CodigoAdministrada, map[string]string{"motivo": "formato"})
	}
	if c.Formato != 1 {
		return ConfiguracionAdministrada{}, validation.Nuevo(CodigoAdministrada, map[string]string{"motivo": "version"})
	}
	for _, r := range c.RaicesLectura {
		if r == "" || !filepath.IsAbs(r) {
			return ConfiguracionAdministrada{}, validation.Nuevo(CodigoAdministrada, map[string]string{"motivo": "raiz"})
		}
	}
	return c, nil
}
