package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/logging"
	"diagramas/internal/preferences"
	"diagramas/internal/validation"
)

type emisorPrueba struct{ eventos []string }

func (e *emisorPrueba) Emitir(nombre string, _ any) { e.eventos = append(e.eventos, nombre) }

func entorno(t *testing.T) (*Dependencias, *emisorPrueba) {
	t.Helper()
	dir := t.TempDir()
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	prefs, err := preferences.Abrir(context.Background(), filepath.Join(dir, "preferencias.db"), reloj)
	if err != nil {
		t.Fatal(err)
	}
	reg, _ := logging.Nuevo(logging.Opciones{Dir: filepath.Join(dir, "registros"), Reloj: reloj, Depuracion: true})
	t.Cleanup(func() { prefs.Cerrar(); reg.Cerrar() })
	em := &emisorPrueba{}
	return &Dependencias{
		Version:       "0.1.0",
		Preferencias:  prefs,
		Registro:      reg,
		Emisor:        em,
		IdiomaSistema: func() string { return "fr-FR" },
		Apariencia:    func() AparienciaSistema { return AparienciaSistema{Oscuro: true, Transparencia: true} },
	}, em
}

func TestEstadoAplicacion(t *testing.T) {
	d, _ := entorno(t)
	e := NuevoAplicacion(d).Estado()
	if e.Version != "0.1.0" || !e.Depuracion || e.IdiomaSistema != "fr" || e.TemaSistema != "oscuro" || !e.Transparencia || e.PreferenciasIlegibles {
		t.Fatalf("estado %+v", e)
	}
}

func TestDepuracionSoloAntesDe100(t *testing.T) {
	for v, esperado := range map[string]bool{"0.1.0": true, "0.99.3": true, "1.0.0": false, "2.3.1": false} {
		if Depuracion(v) != esperado {
			t.Fatalf("Depuracion(%s)", v)
		}
	}
}

func TestPreferenciasActualizarDevuelveEstadoCompleto(t *testing.T) {
	d, _ := entorno(t)
	s := NuevoPreferencias(d)
	p, err := s.Actualizar(CambioPreferenciaDTO{Clave: "apariencia", Valor: "claro"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Apariencia != "claro" || p.Idioma != "sistema" || p.Efectos != "automatico" {
		t.Fatalf("respuesta %+v", p)
	}
	_, err = s.Actualizar(CambioPreferenciaDTO{Clave: "apariencia", Valor: "violeta"})
	if !validation.Es(err, preferences.CodigoValorNoAdmitido) {
		t.Fatalf("error %v", err)
	}
	p, _ = s.Obtener()
	if p.Apariencia != "claro" {
		t.Fatal("un error no debe cambiar el valor anterior")
	}
}

func TestCampoDesconocidoRechazado(t *testing.T) {
	var c CambioPreferenciaDTO
	err := json.Unmarshal([]byte(`{"clave":"idioma","valor":"es","extra":true}`), &c)
	if !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("se esperaba %s: %v", validation.CodigoCampoDesconocido, err)
	}
	var ev EventoFrontendDTO
	err = json.Unmarshal([]byte(`{"codigo":"FRT-ERROR-NO-CONTROLADO","campos":{},"otro":1}`), &ev)
	if !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("evento con campo extra: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"clave":"idioma","valor":"es"}`), &c); err != nil || c.Clave != "idioma" {
		t.Fatalf("DTO válido rechazado: %v", err)
	}
}

func TestErrorSerializaCodigoEstable(t *testing.T) {
	var err error = validation.Nuevo(preferences.CodigoValorNoAdmitido, map[string]string{"clave": "idioma"})
	datos, _ := json.Marshal(&err)
	if !strings.Contains(string(datos), `"codigo":"PRF-VALOR-NO-ADMITIDO"`) {
		t.Fatalf("el frontend debe recibir el código: %s", datos)
	}
}

func TestRegistrar(t *testing.T) {
	d, _ := entorno(t)
	s := NuevoRegistro(d)
	if err := s.Registrar(EventoFrontendDTO{Codigo: "FRT-ERROR-NO-CONTROLADO", Campos: map[string]string{"componente": "ventana", "codigo": "x"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Registrar(EventoFrontendDTO{Codigo: "ARR-INICIO"}); !validation.Es(err, logging.CodigoEventoInvalido) {
		t.Fatalf("solo FRT-: %v", err)
	}
}

func TestEventoAparienciaYRegistro(t *testing.T) {
	d, em := entorno(t)
	NotificarApariencia(d)
	NotificarRegistro(d, logging.EstadoSuspendido)
	if len(em.eventos) != 2 || em.eventos[0] != EventoApariencia || em.eventos[1] != EventoRegistro {
		t.Fatalf("eventos %v", em.eventos)
	}
}

// T051: la primera llamada a Estado, que el frontend hace con la vista ya
// montada, registra ARR-VENTANA-UTIL una sola vez con el tiempo desde el proceso.
func TestVentanaUtilUnaVez(t *testing.T) {
	d, _ := entorno(t)
	dir := t.TempDir()
	reg, err := logging.Nuevo(logging.Opciones{Dir: dir, Reloj: clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))})
	if err != nil {
		t.Fatal(err)
	}
	d.Registro = reg
	d.DesdeProceso = func() time.Duration { return 1234 * time.Millisecond }
	util := make(chan struct{}, 2)
	d.AlVentanaUtil = func() { util <- struct{}{} }
	s := NuevoAplicacion(d)
	s.Estado()
	s.Estado()
	<-util // los archivos del arranque se abren una vez, con la ventana lista
	if len(util) != 0 {
		t.Fatal("AlVentanaUtil se llamó dos veces")
	}
	reg.Cerrar()
	archivos, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	n := 0
	for _, a := range archivos {
		datos, _ := os.ReadFile(a)
		for l := range strings.SplitSeq(string(datos), "\n") {
			if strings.Contains(l, `"ARR-VENTANA-UTIL"`) {
				n++
				if !strings.Contains(l, `"desdeProcesoMs":1234`) {
					t.Fatalf("campo desdeProcesoMs ausente: %s", l)
				}
			}
		}
	}
	if n != 1 {
		t.Fatalf("ARR-VENTANA-UTIL registrado %d veces, se esperaba 1", n)
	}
}
