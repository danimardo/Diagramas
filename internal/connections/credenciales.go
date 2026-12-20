package connections

import (
	"fmt"
	"sync"

	"diagramas/internal/connectors"
	"diagramas/internal/credentials"
	"diagramas/internal/validation"
)

// Códigos de credenciales (RF-CRED-06, R-005).
const (
	// CodigoSinCredenciales: comprobación automática sin credenciales; se
	// omite y deja un aviso, sin diálogo ni robo del foco.
	CodigoSinCredenciales = "CON-SIN-CREDENCIALES" //nolint:gosec // código de error, no una credencial
	// CodigoPedirCredenciales: acción de la persona sin credenciales; la
	// interfaz abre el diálogo (UI-SCR-027).
	CodigoPedirCredenciales = "CON-PEDIR-CREDENCIALES" //nolint:gosec // código de error, no una credencial
	// CodigoDestinoCambiado: el destino cambió y la credencial no se envía
	// hasta confirmarlo (A-16).
	CodigoDestinoCambiado = "CON-DESTINO-CAMBIADO"
	// CodigoLlavero: el almacén seguro no está disponible o rechazó la
	// operación.
	CodigoLlavero = "CRED-ALMACEN-NO-DISPONIBLE"
)

// Origen de la petición de credenciales.
type Origen string

// Orígenes.
const (
	OrigenManual     Origen = "manual"
	OrigenAutomatico Origen = "automatico"
)

type deSesion struct {
	secreto *connectors.Secreto
	destino string
}

// Credenciales de la sesión. Los secretos viven en memoria y se borran al
// cerrar; el llavero solo se usa con consentimiento explícito.
type Credenciales struct {
	mu      sync.Mutex
	llavero credentials.Almacen
	sesion  map[string]deSesion
}

// NuevasCredenciales crea el gestor de credenciales de una sesión.
func NuevasCredenciales(llavero credentials.Almacen) *Credenciales {
	return &Credenciales{llavero: llavero, sesion: map[string]deSesion{}}
}

// String no muestra contenido.
func (*Credenciales) String() string { return "[credenciales]" }

// GoString no muestra contenido.
func (*Credenciales) GoString() string { return "[credenciales]" }

// Format no muestra contenido con ningún verbo.
func (*Credenciales) Format(f fmt.State, _ rune) {
	_, _ = f.Write([]byte("[credenciales]"))
}

func llavero(err error) error {
	if validation.Es(err, credentials.CodigoNoEncontrado) {
		return nil
	}
	return &Error{Codigo: CodigoLlavero}
}

// Usar guarda el secreto para la sesión. Con consentimiento, también en el
// llavero, y devuelve la referencia que la conexión debe guardar. Si el
// llavero falla, el secreto queda solo en la sesión y se devuelve
// CodigoLlavero.
func (cr *Credenciales) Usar(c Conexion, secreto string, guardar bool) (string, error) {
	if secreto == "" || len(secreto) > credentials.MaxSecreto {
		return "", noValida("secreto")
	}
	cr.mu.Lock()
	if anterior, ok := cr.sesion[c.ID]; ok {
		anterior.secreto.Borrar()
	}
	cr.sesion[c.ID] = deSesion{secreto: connectors.NuevoSecreto(secreto), destino: HuellaDestino(c)}
	cr.mu.Unlock()
	if !guardar {
		return "", nil
	}
	ref := c.CredencialRef
	if ref == "" {
		ref = credentials.NuevaReferencia()
	}
	if cr.llavero == nil {
		return "", &Error{Codigo: CodigoLlavero}
	}
	if err := cr.llavero.Guardar(ref, secreto); err != nil {
		if validation.Es(err, credentials.CodigoSecretoNoValido) {
			return "", noValida("secreto")
		}
		return "", &Error{Codigo: CodigoLlavero}
	}
	return ref, nil
}

// Obtener devuelve una copia del secreto para una lectura. El llamante la
// borra al terminar. Sin credenciales, una petición automática devuelve
// CodigoSinCredenciales y una manual CodigoPedirCredenciales.
func (cr *Credenciales) Obtener(c Conexion, origen Origen) (*connectors.Secreto, error) {
	switch c.Parametros.Autenticacion {
	case connectors.AutenticacionWindows, connectors.AutenticacionNinguna:
		return connectors.NuevoSecreto(""), nil
	}
	if c.Motor == connectors.MotorSQLite {
		return connectors.NuevoSecreto(""), nil
	}
	destino := HuellaDestino(c)
	cr.mu.Lock()
	s, ok := cr.sesion[c.ID]
	cr.mu.Unlock()
	if ok {
		if s.destino != destino {
			return nil, &Error{Codigo: CodigoDestinoCambiado}
		}
		return connectors.NuevoSecreto(s.secreto.Valor()), nil
	}
	if c.CredencialRef != "" {
		if c.DestinoCredencial != destino {
			return nil, &Error{Codigo: CodigoDestinoCambiado}
		}
		if cr.llavero == nil {
			return nil, &Error{Codigo: CodigoLlavero}
		}
		v, err := cr.llavero.Leer(c.CredencialRef)
		if err == nil {
			return connectors.NuevoSecreto(v), nil
		}
		if e := llavero(err); e != nil {
			return nil, e
		}
	}
	if origen == OrigenAutomatico {
		return nil, &Error{Codigo: CodigoSinCredenciales}
	}
	return nil, &Error{Codigo: CodigoPedirCredenciales}
}

// Olvidar borra el secreto de sesión de una conexión.
func (cr *Credenciales) Olvidar(conexionID string) {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	if s, ok := cr.sesion[conexionID]; ok {
		s.secreto.Borrar()
		delete(cr.sesion, conexionID)
	}
}

// Retirar borra el secreto de sesión y el del llavero.
func (cr *Credenciales) Retirar(c Conexion) error {
	cr.Olvidar(c.ID)
	if c.CredencialRef == "" {
		return nil
	}
	if cr.llavero == nil {
		return &Error{Codigo: CodigoLlavero}
	}
	if err := cr.llavero.Olvidar(c.CredencialRef); err != nil {
		return &Error{Codigo: CodigoLlavero}
	}
	return nil
}

// Cerrar borra todos los secretos de la sesión.
func (cr *Credenciales) Cerrar() {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	for id, s := range cr.sesion {
		s.secreto.Borrar()
		delete(cr.sesion, id)
	}
}
