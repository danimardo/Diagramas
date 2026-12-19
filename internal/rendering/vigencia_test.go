package rendering

import (
	"os"
	"testing"
	"testing/synctest"
	"time"

	"diagramas/internal/diagrams"
)

// CA-102: el resultado tardío de la revisión 1 llega después del de la 2 y
// se descarta; solo la 2 queda vigente.
func TestVigenciaResultadoTardioSeDescarta(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{retraso: map[int64]time.Duration{1: 3 * time.Second, 2: time.Second}, ignorarCancelacion: true}
		var avisos []int64
		p := Nuevo(m)
		p.AlTerminar(func(doc string, rev int64, op string) { avisos = append(avisos, rev) })
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op1, _ := p.Solicitar(sol(1))
		p.FijarRevision("d1", 2)
		op2, _ := p.Solicitar(sol(2))
		time.Sleep(5 * time.Second)
		r1 := esperar(t, p, op1)
		r2 := esperar(t, p, op2)
		if r1.Estado != diagrams.Cancelada || r1.Escena != nil {
			t.Fatalf("revisión 1: %+v", r1)
		}
		if r2.Estado != diagrams.Terminada || r2.Escena.Revision != 2 {
			t.Fatalf("revisión 2: %+v", r2)
		}
		if e := p.Escena("d1"); e == nil || e.Revision != 2 || e.Estado != diagrams.Vigente {
			t.Fatalf("vigente: %+v", e)
		}
		if len(avisos) != 1 || avisos[0] != 2 {
			t.Fatalf("avisos %v", avisos)
		}
	})
}

// Un resultado de una revisión que ya no es la vigente se descarta aunque no
// se haya pedido otra escena.
func TestVigenciaRevisionSuperadaSinNuevaSolicitud(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{retraso: map[int64]time.Duration{1: time.Second}}
		p := Nuevo(m)
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op, _ := p.Solicitar(sol(1))
		p.FijarRevision("d1", 2)
		time.Sleep(2 * time.Second)
		if r := esperar(t, p, op); r.Estado != diagrams.Cancelada {
			t.Fatalf("%+v", r)
		}
		if p.Escena("d1") != nil {
			t.Fatal("no debe aplicarse")
		}
	})
}

// RF-102: cancelar libera los temporales y termina con estado cancelada.
func TestVigenciaCancelarLiberaTemporales(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{retraso: map[int64]time.Duration{1: time.Hour}, escribirTemporal: true}
		p := Nuevo(m)
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op, _ := p.Solicitar(sol(1))
		synctest.Wait()
		if _, terminada, _ := p.Resultado(op); terminada {
			t.Fatal("aceptada no es terminada")
		}
		p.Cancelar(op)
		r := esperar(t, p, op)
		if r.Estado != diagrams.Cancelada || r.Diagnosticos[0].Codigo != diagrams.CodigoCancelada {
			t.Fatalf("%+v", r)
		}
		if _, err := os.Stat(m.temporal); !os.IsNotExist(err) {
			t.Fatalf("temporal %q sigue: %v", m.temporal, err)
		}
	})
}

// RF-052: un error de sintaxis deja la última escena válida como obsoleta;
// una revisión válida posterior vuelve a vigente.
func TestVigenciaErrorDeSintaxisConservaLaUltimaValida(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{sintaxis: map[int64]bool{2: true}}
		p := Nuevo(m)
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op, _ := p.Solicitar(sol(1))
		esperar(t, p, op)
		p.FijarRevision("d1", 2)
		op, _ = p.Solicitar(sol(2))
		r := esperar(t, p, op)
		if r.Estado != diagrams.Terminada || r.Escena == nil || r.Escena.Estado != diagrams.Obsoleta || r.Escena.Revision != 1 || !r.Diagnosticos[0].SuspendeGuardado() {
			t.Fatalf("obsoleta: %+v", r)
		}
		if e := p.Escena("d1"); e.Estado != diagrams.Obsoleta {
			t.Fatalf("documento: %+v", e)
		}
		p.FijarRevision("d1", 3)
		op, _ = p.Solicitar(sol(3))
		if r = esperar(t, p, op); r.Escena.Estado != diagrams.Vigente || r.Escena.Revision != 3 {
			t.Fatalf("vuelve a vigente: %+v", r.Escena)
		}
	})
}

// Un resultado duplicado (la misma revisión pedida dos veces) solo aplica una vez.
func TestVigenciaSolicitudDuplicada(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &motorPrueba{retraso: map[int64]time.Duration{1: time.Second}}
		avisos := 0
		p := Nuevo(m)
		p.AlTerminar(func(string, int64, string) { avisos++ })
		defer p.Cerrar()
		p.FijarRevision("d1", 1)
		op1, _ := p.Solicitar(sol(1))
		op2, _ := p.Solicitar(sol(1))
		time.Sleep(2 * time.Second)
		if r := esperar(t, p, op1); r.Estado != diagrams.Cancelada {
			t.Fatalf("primera: %+v", r)
		}
		if r := esperar(t, p, op2); r.Estado != diagrams.Terminada {
			t.Fatalf("segunda: %+v", r)
		}
		if avisos != 1 {
			t.Fatalf("avisos %d", avisos)
		}
	})
}
