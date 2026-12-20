package connectors

import (
	"context"
	"net"
	"sync"
)

// Vigia es un marcador de red que recuerda las conexiones abiertas para
// cortarlas cuando vence un plazo o se cancela la lectura, aunque el
// controlador no atienda el contexto en ese momento (por ejemplo, durante
// el saludo inicial de SQL Server). Así se cumple CA-122 y CA-CRED-04 con
// cualquier controlador que acepte un marcador propio.
type Vigia struct {
	mu       sync.Mutex
	d        net.Dialer
	abiertas []net.Conn
	cortada  bool
}

// DialContext abre una conexión TCP y la vigila.
func (v *Vigia) DialContext(ctx context.Context, red, direccion string) (net.Conn, error) {
	c, err := v.d.DialContext(ctx, red, direccion)
	if err != nil {
		return nil, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.cortada {
		_ = c.Close()
		return nil, context.Canceled
	}
	v.abiertas = append(v.abiertas, c)
	return c, nil
}

// Cortar cierra todas las conexiones vigiladas.
func (v *Vigia) Cortar() {
	if v == nil {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.cortada = true
	for _, c := range v.abiertas {
		_ = c.Close()
	}
	v.abiertas = nil
}
