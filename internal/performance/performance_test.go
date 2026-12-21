package performance

import (
	"errors"
	"math"
	"os/exec"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

func en(seg int) time.Time { return t0.Add(time.Duration(seg) * time.Second) }

func muestra(seg int, fps float64) Muestra { return Muestra{Instante: en(seg), FPS: fps} }

// serie crea una muestra por segundo desde el segundo ini con los FPS dados.
func serie(ini int, fps ...float64) []Muestra {
	r := make([]Muestra, len(fps))
	for i, f := range fps {
		r[i] = muestra(ini+i, f)
	}
	return r
}

func repetir(n int, fps float64) []float64 {
	r := make([]float64, n)
	for i := range r {
		r[i] = fps
	}
	return r
}

func mustMuestras(t *testing.T, m *Monitor, ms []Muestra) (Modo, bool) {
	t.Helper()
	modo, cambio, err := m.Muestras(ms)
	if err != nil {
		t.Fatalf("Muestras: %v", err)
	}
	return modo, cambio
}

// --- Activación por tamaño (RNF-071) ---

func TestActivacionPorTamano(t *testing.T) {
	l := LimitesPorDefecto()
	dentro := Tamano{Tablas: 1000, Columnas: 10000, Relaciones: 3000, Participantes: 100, Mensajes: 2000, Fragmentos: 200, Carriles: 20, Elementos: 1000, Flujos: 1500, Nodos: 1000, Aristas: 3000}
	casos := map[string]func(*Tamano){
		"tablas":        func(x *Tamano) { x.Tablas++ },
		"columnas":      func(x *Tamano) { x.Columnas++ },
		"relaciones":    func(x *Tamano) { x.Relaciones++ },
		"participantes": func(x *Tamano) { x.Participantes++ },
		"mensajes":      func(x *Tamano) { x.Mensajes++ },
		"fragmentos":    func(x *Tamano) { x.Fragmentos++ },
		"carriles":      func(x *Tamano) { x.Carriles++ },
		"elementos":     func(x *Tamano) { x.Elementos++ },
		"flujos":        func(x *Tamano) { x.Flujos++ },
		"nodos":         func(x *Tamano) { x.Nodos++ },
		"aristas":       func(x *Tamano) { x.Aristas++ },
	}
	for nombre, sube := range casos {
		t.Run(nombre, func(t *testing.T) {
			m := Nuevo(l)
			if modo, cambio := m.Tamano(dentro, en(0)); modo.Activo || cambio {
				t.Fatalf("en el límite no se activa (los tamaños deben superarse): %+v", modo)
			}
			encima := dentro
			sube(&encima)
			modo, cambio := m.Tamano(encima, en(1))
			if !modo.Activo || modo.Motivo != MotivoTamano || !modo.Desde.Equal(en(1)) || !cambio {
				t.Fatalf("modo = %+v cambio = %v", modo, cambio)
			}
		})
	}
}

func TestEstresDeCA072ActivaPorTamano(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	modo, _ := m.Tamano(Tamano{Tablas: 5000, Columnas: 50000, Relaciones: 15000}, en(0))
	if !modo.Activo || modo.Motivo != MotivoTamano {
		t.Fatalf("modo = %+v", modo)
	}
}

func TestSeguirPorEncimaDelTamanoNoVuelveAAnunciar(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	m.Tamano(Tamano{Tablas: 1001}, en(0))
	if _, cambio := m.Tamano(Tamano{Tablas: 1500}, en(1)); cambio {
		t.Fatal("seguir por encima del límite no es un cambio de estado")
	}
	if _, cambio := mustMuestras(t, m, serie(2, repetir(20, 60)...)); cambio {
		t.Fatal("con el tamaño superado, la fluidez no desactiva ni cambia el motivo")
	}
	if !m.Estado().Activo {
		t.Fatal("el modo debe seguir activo mientras el tamaño supere el límite")
	}
}

func TestLimitesPropiosIndependientesDeRecalculo(t *testing.T) {
	// El modo usa sus propios límites: cambiarlos no depende de RF-063p.
	m := Nuevo(Limites{Tablas: 10, Columnas: 100, Relaciones: 30, Participantes: 5, Mensajes: 50, Fragmentos: 5, Carriles: 3, Elementos: 20, Flujos: 30, Nodos: 20, Aristas: 40})
	if modo, _ := m.Tamano(Tamano{Tablas: 11}, en(0)); !modo.Activo {
		t.Fatal("con un límite propio de 10 tablas, 11 debe activar el modo")
	}
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", "{{.ImportPath}}", "diagramas/internal/performance").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for d := range strings.SplitSeq(string(out), "\n") {
		d = strings.TrimSpace(d)
		if strings.HasPrefix(d, "github.com/wailsapp/") || strings.HasPrefix(d, "diagramas/internal/migrations") || strings.HasPrefix(d, "diagramas/internal/connect") {
			t.Fatalf("internal/performance no puede depender de %s", d)
		}
	}
}

// --- Activación por fluidez (D-017-2) ---

func TestFluidezActivaConPercentil5BajoElUmbralDurante3s(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	if modo, _ := mustMuestras(t, m, serie(0, 44, 44)); modo.Activo {
		t.Fatalf("con 1 s de muestras bajas no puede activarse: %+v", modo)
	}
	modo, cambio := mustMuestras(t, m, serie(2, 44))
	if !modo.Activo || modo.Motivo != MotivoFluidez || !modo.Desde.Equal(en(2)) || !cambio {
		t.Fatalf("modo = %+v cambio = %v", modo, cambio)
	}
}

func TestFluidezNoActivaEnElUmbralNiPorUnaCaidaSuave(t *testing.T) {
	casos := map[string][]float64{
		"exactamente 45":         repetir(20, 45),
		"46 sostenidos":          repetir(20, 46),
		"una caída aislada a 44": {60, 60, 44, 60, 60, 60, 60},
	}
	for nombre, fps := range casos {
		t.Run(nombre, func(t *testing.T) {
			m := Nuevo(LimitesPorDefecto())
			if modo, _ := mustMuestras(t, m, serie(0, fps...)); modo.Activo {
				t.Fatalf("no debe activarse: %+v", modo)
			}
		})
	}
}

// --- Desactivación (D-017-2) ---

func activoPorFluidez(t *testing.T) *Monitor {
	t.Helper()
	m := Nuevo(LimitesPorDefecto())
	if modo, _ := mustMuestras(t, m, serie(0, repetir(3, 30)...)); !modo.Activo {
		t.Fatal("preparación: debería estar activo")
	}
	return m
}

func TestDesactivaConAlMenos50FPSDurante10s(t *testing.T) {
	m := activoPorFluidez(t)
	if modo, _ := mustMuestras(t, m, serie(3, repetir(8, 50)...)); !modo.Activo { // t=3..10: la ventana aún contiene bajos y no cubre 9 s
		t.Fatalf("aún debe estar activo: %+v", modo)
	}
	modo, cambio := mustMuestras(t, m, serie(11, 50, 50))
	if modo.Activo || !cambio || !modo.Desde.IsZero() {
		t.Fatalf("modo = %+v cambio = %v", modo, cambio)
	}
}

func TestNoDesactivaEntre45y50(t *testing.T) {
	m := activoPorFluidez(t)
	if modo, _ := mustMuestras(t, m, serie(3, repetir(60, 49)...)); !modo.Activo {
		t.Fatalf("con 49 FPS el modo debe mantenerse: %+v", modo)
	}
}

func TestUnaCaidaSostenidaImpideDesactivar(t *testing.T) {
	m := activoPorFluidez(t)
	// Dos muestras de 49 (segundos 8 y 9): el percentil 5 de la ventana de 10 s
	// las contiene hasta el segundo 17 y queda por debajo de 50. Una sola
	// muestra baja se tolera: es lo que significa un percentil 5.
	fps := append(repetir(5, 60), 49, 49)
	fps = append(fps, repetir(8, 60)...)
	if modo, _ := mustMuestras(t, m, serie(3, fps...)); !modo.Activo {
		t.Fatalf("dos muestras de 49 FPS dentro de los últimos 10 s impiden desactivar: %+v", modo)
	}
}

func TestTamanoImpideDesactivarPorFluidez(t *testing.T) {
	m := activoPorFluidez(t)
	m.Tamano(Tamano{Tablas: 1001}, en(3))
	if modo, _ := mustMuestras(t, m, serie(3, repetir(30, 60)...)); !modo.Activo {
		t.Fatalf("con el tamaño por encima del límite no se desactiva: %+v", modo)
	}
}

func TestVolverBajoElLimiteDesactivaTrasDiezSegundosDeFluidez(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	m.Tamano(Tamano{Tablas: 1001}, en(0))
	m.Tamano(Tamano{Tablas: 900}, en(1))
	if !m.Estado().Activo {
		t.Fatal("sin muestras que confirmen la fluidez, el modo se mantiene")
	}
	modo, cambio := mustMuestras(t, m, serie(1, repetir(10, 55)...))
	if modo.Activo || !cambio {
		t.Fatalf("modo = %+v cambio = %v", modo, cambio)
	}
}

// --- Sin oscilaciones ---

func TestSinOscilacionesConFPSEnLaZonaDeHisteresis(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	cambios := 0
	for i := range 120 {
		fps := 44.0
		if i%2 == 1 {
			fps = 49 // por encima de 45 pero sin llegar a 50
		}
		if _, c := mustMuestras(t, m, []Muestra{muestra(i, fps)}); c {
			cambios++
		}
	}
	if cambios != 1 || !m.Estado().Activo {
		t.Fatalf("cambios = %d, estado = %+v; se esperaba una sola activación", cambios, m.Estado())
	}
}

func TestSinOscilacionesConDienteDeSierra(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	cambios := 0
	for i := range 300 {
		fps := 40 + float64(i%5)*5 // 40, 45, 50, 55, 60
		if _, c := mustMuestras(t, m, []Muestra{muestra(i, fps)}); c {
			cambios++
		}
	}
	if cambios != 1 {
		t.Fatalf("cambios = %d, se esperaba 1", cambios)
	}
}

// --- Entradas no válidas y recursos ---

func TestMuestrasNoValidasNoCambianElEstado(t *testing.T) {
	casos := map[string][]Muestra{
		"negativa":               {muestra(0, -1)},
		"NaN":                    {muestra(0, math.NaN())},
		"infinita":               {muestra(0, math.Inf(1))},
		"por encima del tope":    {muestra(0, 100000)},
		"instante cero":          {{FPS: 30}},
		"instantes decrecientes": {muestra(2, 30), muestra(1, 30)},
		"instantes repetidos":    {muestra(2, 30), muestra(2, 30)},
		"válida y luego mala":    {muestra(0, 30), muestra(1, 30), muestra(2, -5)},
	}
	for nombre, ms := range casos {
		t.Run(nombre, func(t *testing.T) {
			m := Nuevo(LimitesPorDefecto())
			if _, _, err := m.Muestras(ms); !errors.Is(err, ErrMuestra) {
				t.Fatalf("err = %v, se esperaba ErrMuestra", err)
			}
			if m.Estado().Activo || m.Retenidas() != 0 {
				t.Fatalf("una entrada rechazada no debe dejar rastro: %+v, %d retenidas", m.Estado(), m.Retenidas())
			}
		})
	}
}

func TestInstanteAnteriorAlUltimoSeRechaza(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	mustMuestras(t, m, serie(5, 60))
	if _, _, err := m.Muestras(serie(4, 60)); !errors.Is(err, ErrMuestra) {
		t.Fatalf("err = %v", err)
	}
}

func TestMemoriaAcotada(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	for i := range 100000 {
		mustMuestras(t, m, []Muestra{muestra(i, 60)})
	}
	if n := m.Retenidas(); n > 16 {
		t.Fatalf("se retienen %d muestras; solo hacen falta las de los últimos 10 s", n)
	}
}

func TestTamanoNegativoSeRechaza(t *testing.T) {
	if err := (Tamano{Tablas: -1}).Validar(); !errors.Is(err, ErrTamano) {
		t.Fatalf("err = %v, se esperaba ErrTamano", err)
	}
	if err := (Tamano{Tablas: 5000}).Validar(); err != nil {
		t.Fatalf("un tamaño grande es válido: %v", err)
	}
}
