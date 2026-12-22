// Package clock ofrece el reloj y las utilidades de fecha y hora inyectables
// que exige VAL-004: instantes en UTC con RFC 3339, horas programadas como
// hora local con zona IANA y fechas de calendario sin zona.
package clock

import (
	"errors"
	"fmt"
	"regexp"
	"sync"
	"time"
)

// Reloj devuelve el instante actual en UTC.
type Reloj interface {
	Ahora() time.Time
}

type sistema struct{}

func (sistema) Ahora() time.Time { return time.Now().UTC() }

// Sistema devuelve el reloj real del equipo.
func Sistema() Reloj { return sistema{} }

// Fijo es un reloj controlado por las pruebas.
type Fijo struct {
	mu sync.Mutex
	t  time.Time
}

// NuevoFijo crea un reloj detenido en t.
func NuevoFijo(t time.Time) *Fijo { return &Fijo{t: t.UTC()} }

// Ahora devuelve el instante del reloj en UTC.
func (f *Fijo) Ahora() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.t
}

// Avanzar mueve el reloj d hacia delante.
func (f *Fijo) Avanzar(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t = f.t.Add(d)
}

// Errores de interpretación de fechas y horas.
var (
	ErrFormato         = errors.New("formato de fecha u hora no válido")
	ErrHoraAmbigua     = errors.New("la hora local se repite por un cambio de hora")
	ErrHoraInexistente = errors.New("la hora local no existe por un cambio de hora")
)

// FormatoInstante devuelve t en UTC con RFC 3339.
func FormatoInstante(t time.Time) string { return t.UTC().Format(time.RFC3339) }

var (
	patronFecha = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	patronHora  = regexp.MustCompile(`^\d{2}:\d{2}$`)
)

// FechaCalendario interpreta una fecha AAAA-MM-DD sin zona.
func FechaCalendario(s string) (time.Time, error) {
	if !patronFecha.MatchString(s) {
		return time.Time{}, fmt.Errorf("%w: %q", ErrFormato, s)
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", ErrFormato, s)
	}
	return t, nil
}

// HoraLocal interpreta una fecha y una hora HH:MM en la zona indicada.
// Rechaza las horas que no existen o se repiten por un cambio de hora.
func HoraLocal(fecha, hora string, loc *time.Location) (time.Time, error) {
	d, err := FechaCalendario(fecha)
	if err != nil {
		return time.Time{}, err
	}
	if !patronHora.MatchString(hora) {
		return time.Time{}, fmt.Errorf("%w: %q", ErrFormato, hora)
	}
	h, err := time.Parse("15:04", hora)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: %q", ErrFormato, hora)
	}
	t := time.Date(d.Year(), d.Month(), d.Day(), h.Hour(), h.Minute(), 0, 0, loc)
	if t.Hour() != h.Hour() || t.Minute() != h.Minute() || t.Day() != d.Day() {
		return time.Time{}, ErrHoraInexistente
	}
	for delta := -3 * time.Hour; delta <= 3*time.Hour; delta += 15 * time.Minute {
		if delta == 0 {
			continue
		}
		u := t.Add(delta).In(loc)
		if u.Year() == t.Year() && u.YearDay() == t.YearDay() && u.Hour() == t.Hour() && u.Minute() == t.Minute() {
			return time.Time{}, ErrHoraAmbigua
		}
	}
	return t, nil
}

// FechaCLI devuelve {date} de la CLI: AAAA-MM-DD en la hora local indicada.
func FechaCLI(t time.Time, loc *time.Location) string { return t.In(loc).Format(time.DateOnly) }

// HoraCLI devuelve {time} de la CLI: HHmmss en la hora local indicada.
func HoraCLI(t time.Time, loc *time.Location) string { return t.In(loc).Format("150405") }
