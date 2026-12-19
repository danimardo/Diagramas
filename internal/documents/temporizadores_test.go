package documents

import (
	"testing"
	"time"

	"diagramas/internal/validation"
)

// 002 T008 (RF-004, RF-010, R-007, CA-004): planificador con reloj controlado.

var t0 = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

func situacion() Situacion {
	return Situacion{Modificado: true, TieneRuta: true, Autoguardado: true}
}

func TestIntervalosAdmitidos(t *testing.T) {
	for _, s := range []int{5, 10, 30, 60, 120} {
		if _, err := NuevoPlanificador(time.Duration(s)*time.Second, t0); err != nil {
			t.Fatalf("%d s debe admitirse: %v", s, err)
		}
	}
	for _, s := range []int{0, 4, 15, 121} {
		if _, err := NuevoPlanificador(time.Duration(s)*time.Second, t0); !validation.Es(err, CodigoIntervaloNoValido) {
			t.Fatalf("%d s debe rechazarse: %v", s, err)
		}
	}
	if IntervaloInicial != 30*time.Second {
		t.Fatalf("intervalo inicial %v", IntervaloInicial)
	}
}

func TestGuardadoAutomaticoTrasLaInactividad(t *testing.T) {
	p, _ := NuevoPlanificador(IntervaloInicial, t0)
	p.Cambio(t0)
	if a := p.Tic(t0.Add(29*time.Second), situacion()); a.Guardar {
		t.Fatal("antes de 30 s no se guarda")
	}
	a := p.Tic(t0.Add(30*time.Second), situacion())
	if !a.Guardar {
		t.Fatal("a los 30 s de inactividad se guarda")
	}
	p.Hecho(AccionGuardar, t0.Add(30*time.Second))
	sin := situacion()
	sin.Modificado = false
	if a := p.Tic(t0.Add(90*time.Second), sin); a.Guardar || a.Borrador || a.Punto {
		t.Fatalf("sin cambios no se escribe nada: %+v", a)
	}
}

func TestEscrituraContinuaActualizaBorrador(t *testing.T) {
	p, _ := NuevoPlanificador(IntervaloInicial, t0)
	borradores := 0
	for s := range 21 {
		ahora := t0.Add(time.Duration(s) * time.Second)
		p.Cambio(ahora)
		a := p.Tic(ahora, situacion())
		if a.Guardar {
			t.Fatalf("con escritura continua no hay inactividad (s=%d)", s)
		}
		if a.Borrador {
			borradores++
			p.Hecho(AccionBorrador, ahora)
		}
	}
	if borradores != 4 {
		t.Fatalf("borrador cada 5 s durante 20 s: %d", borradores)
	}
}

func TestErrorDeSintaxisSuspendeSoloElGuardado(t *testing.T) {
	p, _ := NuevoPlanificador(5*time.Second, t0)
	p.Cambio(t0)
	s := situacion()
	s.ErrorSintaxis = true
	a := p.Tic(t0.Add(10*time.Second), s)
	if a.Guardar || !a.Borrador {
		t.Fatalf("con error de sintaxis: sin guardado y con borrador: %+v", a)
	}
	s = situacion()
	s.EnConflicto = true
	if a := p.Tic(t0.Add(11*time.Second), s); a.Guardar {
		t.Fatal("en conflicto se suspende el guardado automático (RF-005)")
	}
	s = situacion()
	s.TieneRuta = false
	if a := p.Tic(t0.Add(12*time.Second), s); a.Guardar {
		t.Fatal("un documento sin ruta no se guarda solo")
	}
}

func TestPuntoAutomaticoCadaCincoMinutosDeEdicion(t *testing.T) {
	p, _ := NuevoPlanificador(IntervaloInicial, t0)
	puntos := 0
	for m := range 11 * 60 {
		ahora := t0.Add(time.Duration(m) * time.Second)
		if m%10 == 0 {
			p.Cambio(ahora)
		}
		if a := p.Tic(ahora, situacion()); a.Punto {
			puntos++
			p.Hecho(AccionPunto, ahora)
		}
	}
	if puntos != 2 {
		t.Fatalf("11 minutos de edición dan 2 puntos: %d", puntos)
	}
}

// 002 T041 (RF-002, RF-004, PAR-026): guardado automático configurable.

func TestAutoguardadoDesactivadoNoGuardaPeroElBorradorSigue(t *testing.T) {
	p, _ := NuevoPlanificador(IntervaloInicial, t0)
	p.Cambio(t0)
	s := situacion()
	s.Autoguardado = false
	a := p.Tic(t0.Add(5*time.Second), s)
	if !a.Borrador {
		t.Fatal("el borrador cada 5 s sigue activo con el guardado automático desactivado")
	}
	if a := p.Tic(t0.Add(10*time.Minute), s); a.Guardar {
		t.Fatal("desactivado no guarda nunca, por larga que sea la inactividad")
	}
	// Al activarlo, el cambio pendiente se guarda tras el intervalo de inactividad.
	if a := p.Tic(t0.Add(10*time.Minute), situacion()); !a.Guardar {
		t.Fatal("al activarlo se guarda lo pendiente")
	}
}

func TestFijarIntervaloCambiaLaInactividadExigida(t *testing.T) {
	p, _ := NuevoPlanificador(IntervaloInicial, t0)
	p.Cambio(t0)
	if err := p.FijarIntervalo(10 * time.Second); err != nil {
		t.Fatal(err)
	}
	if a := p.Tic(t0.Add(9*time.Second), situacion()); a.Guardar {
		t.Fatal("antes de 10 s no se guarda")
	}
	if a := p.Tic(t0.Add(10*time.Second), situacion()); !a.Guardar {
		t.Fatal("a los 10 s se guarda con el intervalo nuevo")
	}
	if err := p.FijarIntervalo(7 * time.Second); !validation.Es(err, CodigoIntervaloNoValido) {
		t.Fatalf("7 s se rechaza: %v", err)
	}
	if a := p.Tic(t0.Add(10*time.Second), situacion()); !a.Guardar {
		t.Fatal("un intervalo rechazado conserva el anterior")
	}
}
