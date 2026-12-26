package policy

import (
	"sync"

	"diagramas/internal/validation"
)

// Operacion es una acción que la guarda autoriza o bloquea (RF-130).
type Operacion string

// Operaciones permitidas siempre, también en modo restringido.
const (
	OpLeer          Operacion = "leer"
	OpExportarCopia Operacion = "exportar-copia"
	OpDiagnostico   Operacion = "diagnostico"
	OpActualizar    Operacion = "actualizar"
	OpSalir         Operacion = "salir"
	OpCancelar      Operacion = "cancelar"
	// OpTerminar protege el trabajo en curso: guardar lo ya editado antes
	// del bloqueo (RF-ACL-073).
	OpTerminar Operacion = "terminar"
)

// Operaciones bloqueadas por debajo de la mínima.
const (
	OpEditar    Operacion = "editar"
	OpImportar  Operacion = "importar"
	OpConectar  Operacion = "conectar"
	OpComparar  Operacion = "comparar"
	OpMigrar    Operacion = "migrar"
	OpConvertir Operacion = "convertir"
)

var permitidas = map[Operacion]bool{
	OpLeer: true, OpExportarCopia: true, OpDiagnostico: true, OpActualizar: true,
	OpSalir: true, OpCancelar: true, OpTerminar: true,
}

var bloqueables = []Operacion{OpEditar, OpImportar, OpConectar, OpComparar, OpMigrar, OpConvertir}

// Operaciones devuelve todas las operaciones conocidas.
func Operaciones() []Operacion {
	return append([]Operacion{OpLeer, OpExportarCopia, OpDiagnostico, OpActualizar, OpSalir, OpCancelar, OpTerminar}, bloqueables...)
}

// Modo de la aplicación (EstadoPolitica.modo).
type Modo string

// Modos.
const (
	ModoNormal      Modo = "normal"
	ModoRestringido Modo = "restringido"
)

// Estado de la guarda para la interfaz y la CLI.
type Estado struct {
	Modo    Modo
	Version string
	Minima  string
	EnCurso int
	// Anteriores son los trabajos en curso que empezaron antes de restringir:
	// los que se pueden terminar o cancelar (RF-ACL-073).
	Anteriores int
	Bloqueadas []Operacion
}

// Guarda es la única decisión sobre qué operaciones admite el estado actual
// (GuardaPolitica). La consultan el escritorio y la CLI.
type Guarda struct {
	mu        sync.Mutex
	version   string
	minima    string
	enCurso   int
	previos   int // en curso iniciados sin restricción
	alCambiar func(Estado)
}

// NuevaGuarda crea la guarda para la versión instalada, sin mínima.
func NuevaGuarda(version string) *Guarda { return &Guarda{version: version} }

// AlCambiar registra quien recibe cada cambio de estado. Se llama fuera del
// cerrojo de la guarda.
func (g *Guarda) AlCambiar(f func(Estado)) {
	g.mu.Lock()
	g.alCambiar = f
	g.mu.Unlock()
}

// FijarMinima eleva la mínima. Nunca la baja.
func (g *Guarda) FijarMinima(minima string) {
	g.mu.Lock()
	nueva := mayor(g.minima, minima)
	cambio := nueva != g.minima
	g.minima = nueva
	e, f := g.estado(), g.alCambiar
	g.mu.Unlock()
	if cambio && f != nil {
		f(e)
	}
}

// Estado devuelve el estado actual.
func (g *Guarda) Estado() Estado {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.estado()
}

func (g *Guarda) estado() Estado {
	e := Estado{Modo: ModoNormal, Version: g.version, Minima: g.minima, EnCurso: g.enCurso, Anteriores: g.previos}
	if Inferior(g.version, g.minima) {
		e.Modo = ModoRestringido
		e.Bloqueadas = append([]Operacion(nil), bloqueables...)
	}
	return e
}

// Permitir devuelve POL-RESTRINGIDO, con la mínima y la operación como
// motivo, si el estado no admite la operación. Una operación desconocida se
// trata como bloqueable (falla cerrado).
func (g *Guarda) Permitir(op Operacion) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.permitir(op)
}

func (g *Guarda) permitir(op Operacion) error {
	if permitidas[op] || !Inferior(g.version, g.minima) {
		return nil
	}
	return validation.Nuevo(CodigoRestringido, map[string]string{"minima": g.minima, "operacion": string(op)})
}

// Iniciar autoriza un trabajo y lo cuenta como en curso hasta que se llame a
// fin (idempotente). Un trabajo ya iniciado termina aunque la mínima suba
// mientras tanto (RF-ACL-073).
func (g *Guarda) Iniciar(op Operacion) (fin func(), err error) {
	g.mu.Lock()
	if err := g.permitir(op); err != nil {
		g.mu.Unlock()
		return func() {}, err
	}
	g.enCurso++
	previo := !Inferior(g.version, g.minima)
	if previo {
		g.previos++
	}
	e, f := g.estado(), g.alCambiar
	g.mu.Unlock()
	if f != nil {
		f(e)
	}
	var una sync.Once
	return func() {
		una.Do(func() {
			g.mu.Lock()
			g.enCurso--
			if previo {
				g.previos--
			}
			e, f := g.estado(), g.alCambiar
			g.mu.Unlock()
			if f != nil {
				f(e)
			}
		})
	}, nil
}
