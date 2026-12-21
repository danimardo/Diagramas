package services

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/performance"
	"diagramas/internal/validation"
)

// 017 T007: contrato de RendimientoService (specs/017-validacion/contracts/rendimiento.md)
// y del evento rendimiento:modo.

type emisorRendimiento struct {
	mu      sync.Mutex
	cargas  []RendimientoModoEventoDTO
	ajenos  int
	nombres []string
}

func (e *emisorRendimiento) Emitir(nombre string, datos any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.nombres = append(e.nombres, nombre)
	if c, ok := datos.(RendimientoModoEventoDTO); ok {
		e.cargas = append(e.cargas, c)
		return
	}
	e.ajenos++
}

func (e *emisorRendimiento) eventos() []RendimientoModoEventoDTO {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]RendimientoModoEventoDTO(nil), e.cargas...)
}

var base017 = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

func muestraDTO(seg int, fps float64) MuestraFpsDTO {
	return MuestraFpsDTO{Instante: base017.Add(time.Duration(seg) * time.Second).Format(time.RFC3339), FPS: fps}
}

func serieDTO(ini, n int, fps float64) []MuestraFpsDTO {
	r := make([]MuestraFpsDTO, n)
	for i := range r {
		r[i] = muestraDTO(ini+i, fps)
	}
	return r
}

func nuevoRendimiento() (*RendimientoService, *emisorRendimiento) {
	em := &emisorRendimiento{}
	return NuevoRendimiento(&Dependencias{Emisor: em}), em
}

func TestRendimientoEstadoInicialInactivo(t *testing.T) {
	s, _ := nuevoRendimiento()
	m, err := s.Estado("doc-1")
	if err != nil || m.Activo || m.Motivo != "" || m.Desde != "" {
		t.Fatalf("estado = %+v, err = %v", m, err)
	}
}

func TestRendimientoActivaPorFluidezYEmiteUnaVez(t *testing.T) {
	s, em := nuevoRendimiento()
	m, err := s.Muestras("doc-1", serieDTO(0, 3, 40))
	if err != nil {
		t.Fatal(err)
	}
	if !m.Activo || m.Motivo != "fluidez" || m.Desde != base017.Add(2*time.Second).Format(time.RFC3339) {
		t.Fatalf("modo = %+v", m)
	}
	ev := em.eventos()
	if len(ev) != 1 || ev[0].DocumentoID != "doc-1" || !ev[0].Activo || ev[0].Motivo != "fluidez" {
		t.Fatalf("eventos = %+v", ev)
	}
	if em.nombres[0] != EventoRendimientoModo {
		t.Fatalf("nombre del evento %q", em.nombres[0])
	}
	// Más muestras bajas no repiten el aviso (se anuncia una sola vez).
	if _, err := s.Muestras("doc-1", serieDTO(3, 10, 40)); err != nil {
		t.Fatal(err)
	}
	if got := len(em.eventos()); got != 1 {
		t.Fatalf("eventos = %d, se esperaba 1", got)
	}
}

func TestRendimientoDesactivaYEmite(t *testing.T) {
	s, em := nuevoRendimiento()
	s.Muestras("doc-1", serieDTO(0, 3, 30))
	m, err := s.Muestras("doc-1", serieDTO(3, 10, 60))
	if err != nil || m.Activo {
		t.Fatalf("modo = %+v, err = %v", m, err)
	}
	ev := em.eventos()
	if len(ev) != 2 || ev[1].Activo || ev[1].Motivo != "" {
		t.Fatalf("eventos = %+v", ev)
	}
}

func TestRendimientoDocumentosIndependientes(t *testing.T) {
	s, _ := nuevoRendimiento()
	s.Muestras("a", serieDTO(0, 3, 30))
	if m, _ := s.Estado("b"); m.Activo {
		t.Fatal("el estado de un documento no debe afectar a otro")
	}
	if m, _ := s.Estado("a"); !m.Activo {
		t.Fatal("el documento a debe seguir activo")
	}
}

func TestRendimientoTopeDe120MuestrasPorLlamada(t *testing.T) {
	s, _ := nuevoRendimiento()
	if _, err := s.Muestras("doc", serieDTO(0, 120, 60)); err != nil {
		t.Fatalf("120 muestras deben admitirse: %v", err)
	}
	_, err := s.Muestras("doc", serieDTO(200, 121, 60))
	if !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("err = %v, se esperaba VAL-TOPE-SUPERADO", err)
	}
}

func TestRendimientoRechazaEntradasNoValidasSinCambiarElEstado(t *testing.T) {
	casos := map[string][]MuestraFpsDTO{
		"instante mal formado":   {{Instante: "ayer", FPS: 30}},
		"instante vacío":         {{FPS: 30}},
		"FPS negativo":           {muestraDTO(0, -1)},
		"FPS NaN":                {muestraDTO(0, math.NaN())},
		"FPS desmedido":          {muestraDTO(0, 99999)},
		"instantes decrecientes": {muestraDTO(5, 30), muestraDTO(4, 30)},
		"mala al final":          {muestraDTO(0, 30), muestraDTO(1, 30), muestraDTO(2, -2)},
	}
	for nombre, ms := range casos {
		t.Run(nombre, func(t *testing.T) {
			s, em := nuevoRendimiento()
			_, err := s.Muestras("doc", ms)
			if !validation.Es(err, CodigoRendimientoMuestraNoValida) {
				t.Fatalf("err = %v, se esperaba %s", err, CodigoRendimientoMuestraNoValida)
			}
			if m, _ := s.Estado("doc"); m.Activo || len(em.eventos()) != 0 {
				t.Fatal("una llamada rechazada no debe cambiar el estado ni emitir")
			}
		})
	}
}

func TestRendimientoRechazaDocumentosNoValidos(t *testing.T) {
	s, _ := nuevoRendimiento()
	for _, id := range []string{"", strings.Repeat("x", 129), "con\nsalto"} {
		if _, err := s.Estado(id); !validation.Es(err, CodigoRendimientoDocumentoNoValido) {
			t.Fatalf("Estado(%q): err = %v", id, err)
		}
		if _, err := s.Muestras(id, nil); !validation.Es(err, CodigoRendimientoDocumentoNoValido) {
			t.Fatalf("Muestras(%q): err = %v", id, err)
		}
	}
}

func TestRendimientoTopeDeDocumentos(t *testing.T) {
	s, _ := nuevoRendimiento()
	for i := range 256 {
		if _, err := s.Muestras(fmt.Sprintf("doc-%d", i), serieDTO(0, 1, 60)); err != nil {
			t.Fatalf("documento %d: %v", i, err)
		}
	}
	if _, err := s.Muestras("uno-mas", serieDTO(0, 1, 60)); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("err = %v, se esperaba VAL-TOPE-SUPERADO", err)
	}
	OlvidarRendimiento(s, "doc-0")
	if _, err := s.Muestras("uno-mas", serieDTO(0, 1, 60)); err != nil {
		t.Fatalf("tras olvidar un documento debe haber sitio: %v", err)
	}
}

func TestRendimientoActivaPorTamano(t *testing.T) {
	s, em := nuevoRendimiento()
	if err := FijarTamanoRendimiento(s, "doc", performance.Tamano{Tablas: 5000, Relaciones: 15000}, base017); err != nil {
		t.Fatal(err)
	}
	m, _ := s.Estado("doc")
	if !m.Activo || m.Motivo != "tamaño" {
		t.Fatalf("modo = %+v", m)
	}
	if ev := em.eventos(); len(ev) != 1 || ev[0].Motivo != "tamaño" {
		t.Fatalf("eventos = %+v", ev)
	}
	if err := FijarTamanoRendimiento(s, "doc", performance.Tamano{Tablas: -1}, base017); err == nil {
		t.Fatal("un tamaño negativo debe rechazarse")
	}
}

func TestRendimientoDTOsRechazanCamposDesconocidos(t *testing.T) {
	var m MuestraFpsDTO
	if err := json.Unmarshal([]byte(`{"instante":"2026-12-21T10:00:00Z","fps":60,"extra":1}`), &m); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("err = %v", err)
	}
	if err := json.Unmarshal([]byte(`{"instante":"2026-12-21T10:00:00Z","fps":60}`), &m); err != nil || m.FPS != 60 {
		t.Fatalf("muestra válida: %+v, %v", m, err)
	}
}

func TestRendimientoConcurrente(t *testing.T) {
	s, _ := nuevoRendimiento()
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			id := fmt.Sprintf("doc-%d", i%4)
			for k := range 20 {
				// Cada documento lo usan dos goroutines: los instantes pueden
				// llegar desordenados y la llamada se rechaza sin romper nada.
				_, _ = s.Muestras(id, []MuestraFpsDTO{muestraDTO(i*100+k, 50)})
				_, _ = s.Estado(id)
			}
		})
	}
	wg.Wait()
}
