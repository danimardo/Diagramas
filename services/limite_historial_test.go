package services

import (
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/credentials"
	"diagramas/internal/history"
	"diagramas/internal/storage"
)

// RF-009 y CA-009: si lo que queda por encima de un límite está protegido,
// se avisa sin borrar; el aviso se repite mientras dure y se retira al volver
// a los límites.
func TestAvisoSoloProtegidos(t *testing.T) {
	em := &emisorEventos{}
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	reloj := clock.NuevoFijo(time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC))
	n := NuevoNucleo(OpcionesNucleo{Base: b.DB(), Datos: t.TempDir(), Reloj: reloj, Credenciales: credentials.NuevaMemoria(), Emisor: em})
	limites := history.LimitesIniciales()
	limites.BytesTotales = 1
	n.hist = history.Nuevo(b.DB(), reloj, limites)
	avisos := func() []bool {
		em.mu.Lock()
		defer em.mu.Unlock()
		var r []bool
		for i, e := range em.eventos {
			if e == EventoHistorialLimite {
				r = append(r, em.datos[i].(HistorialLimiteEventoDTO).SoloProtegidos)
			}
		}
		return r
	}
	if _, err = n.hist.CrearPunto(t.Context(), "d1", []byte("protegido"), history.Manual, ""); err != nil {
		t.Fatal(err)
	}
	n.AlArrancar(t.Context())
	if a := avisos(); len(a) != 1 || !a[0] {
		t.Fatalf("al arrancar: %v", a)
	}
	// La ventana puede no estar escuchando al arrancar: se repite.
	reloj.Avanzar(time.Second)
	n.Tic(t.Context())
	if len(avisos()) != 1 {
		t.Fatalf("antes de 5 s: %v", avisos())
	}
	reloj.Avanzar(5 * time.Second)
	n.Tic(t.Context())
	if a := avisos(); len(a) != 2 || !a[1] {
		t.Fatalf("a los 5 s: %v", a)
	}
	if ps, errL := n.hist.Puntos(t.Context(), "d1"); errL != nil || len(ps) != 1 {
		t.Fatalf("se borró un punto protegido: %v %v", ps, errL)
	}
	// Al volver a los límites el aviso se retira una sola vez.
	n.hist = history.Nuevo(b.DB(), reloj, history.LimitesIniciales())
	n.purgar(t.Context())
	reloj.Avanzar(10 * time.Second)
	n.Tic(t.Context())
	if a := avisos(); len(a) != 3 || a[2] {
		t.Fatalf("al recuperarse: %v", a)
	}
}
