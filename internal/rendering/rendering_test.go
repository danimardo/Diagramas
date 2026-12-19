package rendering

import (
	"errors"
	"testing"
	"testing/synctest"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// CA-099: sin revisión o con lenguaje no admitido se rechaza antes del motor.
func TestRechazoAntesDelMotor(t *testing.T) {
	m := &motorPrueba{}
	p := Nuevo(m)
	defer p.Cerrar()
	s := sol(diagrams.SinRevision)
	if _, err := p.Solicitar(s); !validation.Es(err, diagrams.CodigoRevisionDesconocida) {
		t.Fatalf("sin revisión: %v", err)
	}
	s = sol(1)
	s.Lenguaje = diagrams.LenguajeBPMN
	if _, err := p.Solicitar(s); !validation.Es(err, diagrams.CodigoLenguajeNoAdmitido) {
		t.Fatalf("lenguaje: %v", err)
	}
	if m.veces() != 0 {
		t.Fatal("no debe invocarse ningún motor")
	}
	if _, _, err := p.Resultado("no-existe"); !validation.Es(err, diagrams.CodigoOperacionDesconocida) {
		t.Fatalf("operación: %v", err)
	}
}

func esperar(t *testing.T, p *Planificador, op string) diagrams.ResultadoEscena {
	t.Helper()
	synctest.Wait()
	r, terminada, err := p.Resultado(op)
	if err != nil || !terminada {
		t.Fatalf("resultado %s: terminada=%v %v", op, terminada, err)
	}
	return r
}

// Un fallo del motor o una escena fuera del contrato no borran la última
// escena válida: queda como obsoleta (contracts/escena.md).
func TestFallosDelMotor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{fallo: map[int64]error{2: errors.New("se rompió")}}
		p := Nuevo(m)
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op, _ := p.Solicitar(sol(1))
		if r := esperar(t, p, op); r.Estado != diagrams.Terminada || r.Escena == nil || r.Escena.Estado != diagrams.Vigente {
			t.Fatalf("válida: %+v", r)
		}
		p.FijarRevision("d1", 2)
		op, _ = p.Solicitar(sol(2))
		r := esperar(t, p, op)
		if r.Estado != diagrams.Fallida || len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != diagrams.CodigoMotorFallo {
			t.Fatalf("fallo: %+v", r)
		}
		if r.Escena == nil || r.Escena.Estado != diagrams.Obsoleta || r.Escena.Revision != 1 {
			t.Fatalf("última válida: %+v", r.Escena)
		}
		m.idRoto = true
		p.FijarRevision("d1", 3)
		op, _ = p.Solicitar(sol(3))
		if r = esperar(t, p, op); r.Estado != diagrams.Fallida || r.Diagnosticos[0].Codigo != diagrams.CodigoMotorFallo || r.Escena.Revision != 1 {
			t.Fatalf("escena fuera del contrato: %+v", r)
		}
	})
}

// RF-104, VAL-003: superar el tope produce un diagnóstico, nunca una escena truncada.
func TestTopeDeElementos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{elementos: diagrams.MaxElementos + 1}
		p := Nuevo(m)
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op, _ := p.Solicitar(sol(1))
		r := esperar(t, p, op)
		if r.Estado != diagrams.Fallida || r.Escena != nil || r.Diagnosticos[0].Codigo != diagrams.CodigoTopeSuperado {
			t.Fatalf("tope: estado=%s escena=%v %+v", r.Estado, r.Escena != nil, r.Diagnosticos)
		}
	})
}
