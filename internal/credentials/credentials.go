// Package credentials guarda secretos voluntarios en el almacén seguro del
// sistema (Administrador de credenciales en Windows) bajo referencias
// opacas (ADR-004, D-002-4). Ni los errores ni los registros contienen el
// secreto. No depende de Wails.
package credentials

import (
	"errors"
	"sync"

	"github.com/zalando/go-keyring"

	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoNoEncontrado       = "CRE-NO-ENCONTRADO"
	CodigoNoDisponible       = "CRE-NO-DISPONIBLE"
	CodigoSecretoNoValido    = "CRE-SECRETO-NO-VALIDO" //nolint:gosec // código de error, no una credencial
	CodigoReferenciaNoValida = "CRE-REFERENCIA-NO-VALIDA"
)

// MaxSecreto en bytes: por debajo del límite de 2560 bytes del
// Administrador de credenciales.
const MaxSecreto = 1024

// ServicioPorDefecto agrupa los secretos de la aplicación.
const ServicioPorDefecto = "Diagramas"

// Almacen de secretos. La configuración local solo guarda la referencia.
type Almacen interface {
	Guardar(referencia, secreto string) error
	Leer(referencia string) (string, error)
	// Olvidar elimina el secreto; olvidar uno inexistente no falla.
	Olvidar(referencia string) error
}

// NuevaReferencia devuelve una referencia opaca nueva.
func NuevaReferencia() string { return ids.Nuevo() }

func validar(referencia, secreto string) error {
	if !ids.Valido(referencia) {
		return validation.Nuevo(CodigoReferenciaNoValida, nil)
	}
	if secreto == "" || len(secreto) > MaxSecreto {
		return validation.Nuevo(CodigoSecretoNoValido, nil)
	}
	return nil
}

// traducir convierte los errores del almacén en códigos sin detalle.
func traducir(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, keyring.ErrNotFound):
		return validation.Nuevo(CodigoNoEncontrado, nil)
	case errors.Is(err, keyring.ErrSetDataTooBig):
		return validation.Nuevo(CodigoSecretoNoValido, nil)
	default:
		return validation.Nuevo(CodigoNoDisponible, nil)
	}
}

// Sistema usa el almacén seguro del sistema operativo.
type Sistema struct{ servicio string }

// NuevoSistema crea el adaptador con el nombre de servicio indicado.
func NuevoSistema(servicio string) *Sistema { return &Sistema{servicio: servicio} }

// Guardar guarda o sustituye el secreto.
func (s *Sistema) Guardar(referencia, secreto string) error {
	if err := validar(referencia, secreto); err != nil {
		return err
	}
	return traducir(keyring.Set(s.servicio, referencia, secreto))
}

// Leer devuelve el secreto.
func (s *Sistema) Leer(referencia string) (string, error) {
	if !ids.Valido(referencia) {
		return "", validation.Nuevo(CodigoReferenciaNoValida, nil)
	}
	secreto, err := keyring.Get(s.servicio, referencia)
	return secreto, traducir(err)
}

// Olvidar elimina el secreto.
func (s *Sistema) Olvidar(referencia string) error {
	if !ids.Valido(referencia) {
		return validation.Nuevo(CodigoReferenciaNoValida, nil)
	}
	if err := keyring.Delete(s.servicio, referencia); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return traducir(err)
	}
	return nil
}

// Memoria es un almacén para pruebas. Rechazar simula un almacén que niega
// el acceso.
type Memoria struct {
	mu       sync.Mutex
	datos    map[string]string
	Rechazar bool
}

// NuevaMemoria crea un almacén vacío.
func NuevaMemoria() *Memoria { return &Memoria{datos: map[string]string{}} }

func (m *Memoria) rechazo() error {
	if m.Rechazar {
		return validation.Nuevo(CodigoNoDisponible, nil)
	}
	return nil
}

// Guardar guarda o sustituye el secreto.
func (m *Memoria) Guardar(referencia, secreto string) error {
	if err := validar(referencia, secreto); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.rechazo(); err != nil {
		return err
	}
	m.datos[referencia] = secreto
	return nil
}

// Leer devuelve el secreto.
func (m *Memoria) Leer(referencia string) (string, error) {
	if !ids.Valido(referencia) {
		return "", validation.Nuevo(CodigoReferenciaNoValida, nil)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.rechazo(); err != nil {
		return "", err
	}
	s, ok := m.datos[referencia]
	if !ok {
		return "", validation.Nuevo(CodigoNoEncontrado, nil)
	}
	return s, nil
}

// Olvidar elimina el secreto.
func (m *Memoria) Olvidar(referencia string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.rechazo(); err != nil {
		return err
	}
	delete(m.datos, referencia)
	return nil
}

// Revocar simula que el usuario borra el secreto fuera de la aplicación.
func (m *Memoria) Revocar(referencia string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.datos, referencia)
}
