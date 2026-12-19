package documents

import (
	"slices"
	"time"

	"diagramas/internal/validation"
)

// CodigoIntervaloNoValido indica un intervalo de guardado fuera de RF-004.
const CodigoIntervaloNoValido = "DOC-INTERVALO-NO-VALIDO"

// Periodos de R-007 (RF-004, RF-010).
const (
	IntervaloInicial = 30 * time.Second
	PeriodoBorrador  = 5 * time.Second
	PeriodoPunto     = 5 * time.Minute
)

// IntervalosAdmitidos son las opciones de inactividad de RF-004.
var IntervalosAdmitidos = []time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second, 60 * time.Second, 120 * time.Second}

// Situacion del documento cuando el planificador decide.
type Situacion struct {
	Modificado    bool
	TieneRuta     bool
	Autoguardado  bool
	ErrorSintaxis bool
	EnConflicto   bool
}

// Acciones que tocan ahora.
type Acciones struct {
	Borrador bool
	Guardar  bool
	Punto    bool
}

// Accion hecha, para Hecho.
type AccionHecha int

// Acciones del planificador.
const (
	AccionBorrador AccionHecha = iota
	AccionGuardar
	AccionPunto
)

// Planificador decide, con el reloj que le pasan, cuándo actualizar el
// borrador, guardar solo y crear un punto automático (R-007). No escribe:
// quien lo usa ejecuta las acciones y llama a Hecho.
type Planificador struct {
	intervalo         time.Duration
	ultimoCambio      time.Time
	ultimoBorrador    time.Time
	inicioEdicion     time.Time
	pendienteBorrador bool
	pendienteGuardado bool
	pendientePunto    bool
}

// NuevoPlanificador crea un planificador con el intervalo de inactividad.
func NuevoPlanificador(intervalo time.Duration, ahora time.Time) (*Planificador, error) {
	valido := false
	for _, i := range IntervalosAdmitidos {
		valido = valido || i == intervalo
	}
	if !valido {
		return nil, validation.Nuevo(CodigoIntervaloNoValido, nil)
	}
	return &Planificador{intervalo: intervalo, ultimoBorrador: ahora}, nil
}

// FijarIntervalo cambia la inactividad exigida para guardar solo (RF-004).
// Un valor no admitido se rechaza y se conserva el anterior.
func (p *Planificador) FijarIntervalo(intervalo time.Duration) error {
	if !slices.Contains(IntervalosAdmitidos, intervalo) {
		return validation.Nuevo(CodigoIntervaloNoValido, nil)
	}
	p.intervalo = intervalo
	return nil
}

// Cambio anota una edición.
func (p *Planificador) Cambio(ahora time.Time) {
	p.ultimoCambio = ahora
	p.pendienteBorrador, p.pendienteGuardado = true, true
	if !p.pendientePunto {
		p.pendientePunto, p.inicioEdicion = true, ahora
	}
}

// Tic devuelve lo que toca hacer ahora. Sin cambios no se escribe nada.
func (p *Planificador) Tic(ahora time.Time, s Situacion) Acciones {
	return Acciones{
		// El borrador se actualiza cada 5 s con cambios, también con escritura continua.
		Borrador: p.pendienteBorrador && ahora.Sub(p.ultimoBorrador) >= PeriodoBorrador,
		// Los errores de sintaxis y el conflicto suspenden solo el guardado del original.
		Guardar: p.pendienteGuardado && s.Modificado && s.TieneRuta && s.Autoguardado &&
			!s.ErrorSintaxis && !s.EnConflicto && ahora.Sub(p.ultimoCambio) >= p.intervalo,
		Punto: p.pendientePunto && ahora.Sub(p.inicioEdicion) >= PeriodoPunto,
	}
}

// Hecho anota que una acción se ejecutó.
func (p *Planificador) Hecho(a AccionHecha, ahora time.Time) {
	switch a {
	case AccionBorrador:
		p.pendienteBorrador, p.ultimoBorrador = false, ahora
	case AccionGuardar:
		// Lo guardado sustituye al borrador pendiente.
		p.pendienteGuardado, p.pendienteBorrador = false, false
	case AccionPunto:
		p.pendientePunto = false
	}
}
