//go:build !windows

package entorno

import "errors"

// ErrNoSoportado: el PATH del usuario en el registro solo existe en Windows.
var ErrNoSoportado = errors.New("el PATH del usuario solo se gestiona en Windows")

// Destino indica dónde se escribe (solo Windows).
type Destino struct{}

// Real es el destino de producción.
func Real() Destino { return Destino{} }

// Pruebas es el destino de prueba.
func Pruebas(string) (Destino, error) { return Destino{}, ErrNoSoportado }

// Anadir no está soportada fuera de Windows.
func (Destino) Anadir(string) (Resultado, error) { return Resultado{}, ErrNoSoportado }

// Quitar no está soportada fuera de Windows.
func (Destino) Quitar() (Resultado, error) { return Resultado{}, ErrNoSoportado }

// Resultado de una operación.
type Resultado struct {
	Cambio  bool
	Entrada string
}
