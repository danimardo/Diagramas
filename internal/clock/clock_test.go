package clock

import (
	"errors"
	"testing"
	"time"
)

func zona(t *testing.T, nombre string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(nombre)
	if err != nil {
		t.Fatalf("zona %s: %v", nombre, err)
	}
	return loc
}

func TestFijoDevuelveUTCYAvanza(t *testing.T) {
	madrid := zona(t, "Europe/Madrid")
	r := NuevoFijo(time.Date(2026, 3, 29, 3, 30, 0, 0, madrid))
	if got := r.Ahora(); got.Location() != time.UTC {
		t.Fatalf("Ahora debe estar en UTC, está en %v", got.Location())
	}
	antes := r.Ahora()
	r.Avanzar(90 * time.Minute)
	if d := r.Ahora().Sub(antes); d != 90*time.Minute {
		t.Fatalf("avance %v, se esperaba 90m", d)
	}
}

func TestSistemaDevuelveUTC(t *testing.T) {
	if Sistema().Ahora().Location() != time.UTC {
		t.Fatal("el reloj del sistema debe devolver UTC")
	}
}

func TestFormatoInstanteRFC3339UTC(t *testing.T) {
	madrid := zona(t, "Europe/Madrid")
	got := FormatoInstante(time.Date(2026, 7, 1, 12, 0, 0, 0, madrid))
	if got != "2026-07-01T10:00:00Z" {
		t.Fatalf("instante %q", got)
	}
}

func TestHoraLocal(t *testing.T) {
	madrid := zona(t, "Europe/Madrid")
	casos := []struct {
		nombre, fecha, hora string
		err                 error
		utc                 string
	}{
		{"normal", "2026-07-01", "10:15", nil, "2026-07-01T08:15:00Z"},
		{"invierno", "2026-01-15", "10:15", nil, "2026-01-15T09:15:00Z"},
		{"hueco del cambio de hora", "2026-03-29", "02:30", ErrHoraInexistente, ""},
		{"hora repetida", "2026-10-25", "02:30", ErrHoraAmbigua, ""},
		{"formato de hora", "2026-07-01", "10.15", ErrFormato, ""},
		{"fecha imposible", "2026-02-30", "10:15", ErrFormato, ""},
		{"fecha con zona", "2026-07-01T00:00", "10:15", ErrFormato, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := HoraLocal(c.fecha, c.hora, madrid)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("error %v, se esperaba %v", err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if FormatoInstante(got) != c.utc {
				t.Fatalf("UTC %s, se esperaba %s", FormatoInstante(got), c.utc)
			}
		})
	}
}

func TestFechaCalendario(t *testing.T) {
	if _, err := FechaCalendario("2026-12-19"); err != nil {
		t.Fatalf("fecha válida rechazada: %v", err)
	}
	for _, mala := range []string{"19-12-2026", "2026-13-01", "2026-12-19Z", "2026-1-1", ""} {
		if _, err := FechaCalendario(mala); !errors.Is(err, ErrFormato) {
			t.Fatalf("%q debería rechazarse", mala)
		}
	}
}

func TestFormatosCLI(t *testing.T) {
	madrid := zona(t, "Europe/Madrid")
	instante := time.Date(2026, 12, 19, 22, 5, 9, 0, time.UTC)
	if got := FechaCLI(instante, madrid); got != "2026-12-19" {
		t.Fatalf("{date} %q", got)
	}
	if got := HoraCLI(instante, madrid); got != "230509" {
		t.Fatalf("{time} %q", got)
	}
}
