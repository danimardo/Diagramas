// Package performance es la regla del modo de rendimiento (017 R-003,
// RNF-072, D-017-2). Es pura y no usa Wails: recibe tamaños del documento y
// muestras de FPS y decide si el modo está activo y por qué. No persiste
// nada ni lee el reloj: el tiempo es el de las muestras y el que se pasa al
// informar un tamaño.
//
// Es independiente de los umbrales de recálculo de la migración (RF-063p):
// tiene sus propios límites.
package performance

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"
)

// Motivo por el que el modo está activo.
type Motivo string

// Motivos del modo (data-model.md: ModoRendimiento.motivo).
const (
	MotivoTamano  Motivo = "tamaño"
	MotivoFluidez Motivo = "fluidez"
)

// Parámetros de D-017-2.
const (
	// UmbralActivar: se activa si el percentil 5 queda por debajo.
	UmbralActivar = 45.0
	// UmbralDesactivar: se desactiva si el percentil 5 llega a este valor o más.
	UmbralDesactivar = 50.0
	// VentanaActivar y VentanaDesactivar son las ventanas de medida.
	VentanaActivar    = 3 * time.Second
	VentanaDesactivar = 10 * time.Second
	// MaxFPS es el tope de una muestra válida (VAL-003).
	MaxFPS = 1000.0
	// intervaloMuestreo es el máximo entre muestras (a lo sumo una por segundo,
	// contrato de rendimiento.md): una ventana está cubierta si sus muestras
	// abarcan la ventana menos un intervalo.
	intervaloMuestreo = time.Second
)

// Errores estables de la frontera.
var (
	ErrMuestra = errors.New("muestra de FPS no válida")
	ErrTamano  = errors.New("tamaño no válido")
)

// Tamano del documento en las magnitudes de RNF-071 y D-017-1. Cada lenguaje
// rellena solo las suyas.
type Tamano struct {
	Tablas, Columnas, Relaciones        int // DBML
	Participantes, Mensajes, Fragmentos int // secuencias
	Carriles, Elementos, Flujos         int // BPMN
	Nodos, Aristas                      int // Mermaid
}

// Validar rechaza magnitudes negativas.
func (t Tamano) Validar() error {
	for _, v := range []int{t.Tablas, t.Columnas, t.Relaciones, t.Participantes, t.Mensajes, t.Fragmentos, t.Carriles, t.Elementos, t.Flujos, t.Nodos, t.Aristas} {
		if v < 0 {
			return fmt.Errorf("%w: magnitud negativa", ErrTamano)
		}
	}
	return nil
}

// Limites son los tamaños que, superados, activan el modo.
type Limites Tamano

// LimitesPorDefecto son los de RNF-071 y D-017-1.
func LimitesPorDefecto() Limites {
	return Limites{
		Tablas: 1000, Columnas: 10000, Relaciones: 3000,
		Participantes: 100, Mensajes: 2000, Fragmentos: 200,
		Carriles: 20, Elementos: 1000, Flujos: 1500,
		Nodos: 1000, Aristas: 3000,
	}
}

func (l Limites) superado(t Tamano) bool {
	return t.Tablas > l.Tablas || t.Columnas > l.Columnas || t.Relaciones > l.Relaciones ||
		t.Participantes > l.Participantes || t.Mensajes > l.Mensajes || t.Fragmentos > l.Fragmentos ||
		t.Carriles > l.Carriles || t.Elementos > l.Elementos || t.Flujos > l.Flujos ||
		t.Nodos > l.Nodos || t.Aristas > l.Aristas
}

// Muestra de FPS (data-model.md: MuestraFps).
type Muestra struct {
	Instante time.Time
	FPS      float64
}

// Modo es el estado del modo de rendimiento (ModoRendimiento). Inactivo tiene
// Motivo vacío y Desde cero. No se persiste.
type Modo struct {
	Activo bool
	Motivo Motivo
	Desde  time.Time
}

// Monitor aplica la regla a un documento. No es seguro para uso concurrente:
// quien lo comparta debe sincronizarlo.
type Monitor struct {
	limites   Limites
	superado  bool
	sobreTope bool // tope de distribución (RNF-072a)
	modo      Modo
	muestras  []Muestra // solo las de los últimos VentanaDesactivar
	ultimo    time.Time
	hayUltimo bool
}

// Nuevo crea un monitor inactivo con los límites dados.
func Nuevo(l Limites) *Monitor { return &Monitor{limites: l} }

// Estado devuelve el modo actual.
func (m *Monitor) Estado() Modo { return m.modo }

// Retenidas devuelve cuántas muestras se conservan (acotado por la ventana).
func (m *Monitor) Retenidas() int { return len(m.muestras) }

// Tamano informa el tamaño actual del documento en el instante ahora. Si
// supera algún límite activa el modo con motivo «tamaño». Devuelve el modo y
// si cambió el estado (activo o motivo). El tamaño no desactiva por sí solo:
// hace falta la fluidez de VentanaDesactivar.
func (m *Monitor) Tamano(t Tamano, ahora time.Time) (Modo, bool) {
	antes := m.modo
	m.superado = m.limites.superado(t)
	if m.superado && !m.modo.Activo {
		m.modo = Modo{Activo: true, Motivo: MotivoTamano, Desde: ahora}
	}
	m.evaluarDesactivacion()
	return m.modo, m.modo != antes
}

// Distribucion informa de si una distribución supera el tope de RF-104a, que
// activa el modo con motivo «tamaño» (RNF-072a). Como el tamaño, no desactiva
// por sí sola: hace falta además la fluidez de VentanaDesactivar.
func (m *Monitor) Distribucion(superaTope bool, ahora time.Time) (Modo, bool) {
	antes := m.modo
	m.sobreTope = superaTope
	if superaTope && !m.modo.Activo {
		m.modo = Modo{Activo: true, Motivo: MotivoTamano, Desde: ahora}
	}
	m.evaluarDesactivacion()
	return m.modo, m.modo != antes
}

// Muestras incorpora, en orden, muestras de FPS con instantes estrictamente
// crecientes. Si alguna no es válida no se aplica ninguna. Devuelve el modo
// final y si cambió respecto al inicial.
func (m *Monitor) Muestras(ms []Muestra) (Modo, bool, error) {
	ult, hay := m.ultimo, m.hayUltimo
	for _, x := range ms {
		if x.Instante.IsZero() || math.IsNaN(x.FPS) || math.IsInf(x.FPS, 0) || x.FPS < 0 || x.FPS > MaxFPS {
			return m.modo, false, fmt.Errorf("%w: fuera de rango", ErrMuestra)
		}
		if hay && !x.Instante.After(ult) {
			return m.modo, false, fmt.Errorf("%w: el instante no crece", ErrMuestra)
		}
		ult, hay = x.Instante, true
	}
	antes := m.modo
	for _, x := range ms {
		m.muestras = append(m.muestras, x)
		m.ultimo, m.hayUltimo = x.Instante, true
		m.recortar(x.Instante)
		m.evaluarActivacion(x.Instante)
		m.evaluarDesactivacion()
	}
	return m.modo, m.modo != antes, nil
}

func (m *Monitor) recortar(ahora time.Time) {
	corte := ahora.Add(-VentanaDesactivar)
	i := 0
	for i < len(m.muestras) && !m.muestras[i].Instante.After(corte) {
		i++
	}
	m.muestras = slices.Delete(m.muestras, 0, i)
}

// ventana devuelve las muestras con instante posterior a ahora−ancho y si
// cubren la ventana (su extensión llega a ancho menos un intervalo).
func (m *Monitor) ventana(ancho time.Duration) ([]float64, bool) {
	if len(m.muestras) == 0 {
		return nil, false
	}
	ahora := m.muestras[len(m.muestras)-1].Instante
	corte := ahora.Add(-ancho)
	var v []float64
	var primero time.Time
	for _, x := range m.muestras {
		if x.Instante.After(corte) {
			if len(v) == 0 {
				primero = x.Instante
			}
			v = append(v, x.FPS)
		}
	}
	return v, ahora.Sub(primero) >= ancho-intervaloMuestreo
}

func (m *Monitor) evaluarActivacion(ahora time.Time) {
	if m.modo.Activo {
		return
	}
	v, cubierta := m.ventana(VentanaActivar)
	if cubierta && percentil5(v) < UmbralActivar {
		m.modo = Modo{Activo: true, Motivo: MotivoFluidez, Desde: ahora}
	}
}

func (m *Monitor) evaluarDesactivacion() {
	if !m.modo.Activo || m.superado || m.sobreTope {
		return
	}
	v, cubierta := m.ventana(VentanaDesactivar)
	if cubierta && percentil5(v) >= UmbralDesactivar {
		m.modo = Modo{}
	}
}

// percentil5 es el percentil 5 con interpolación lineal (como el método 7 de
// los paquetes estadísticos habituales). v no puede estar vacío.
func percentil5(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	pos := 0.05 * float64(len(s)-1)
	i := int(pos)
	if i+1 >= len(s) {
		return s[len(s)-1]
	}
	return s[i] + (pos-float64(i))*(s[i+1]-s[i])
}
