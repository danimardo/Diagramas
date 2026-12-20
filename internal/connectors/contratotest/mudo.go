package contratotest

import (
	"net"
	"sync"
	"testing"
)

// ServidorMudo acepta conexiones TCP en 127.0.0.1 y nunca responde: simula
// un servidor que no contesta (CA-122). Devuelve el puerto.
func ServidorMudo(t *testing.T) int {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var abiertas []net.Conn
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			abiertas = append(abiertas, c)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = l.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range abiertas {
			_ = c.Close()
		}
	})
	dir, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatal("dirección no TCP")
	}
	return dir.Port
}
