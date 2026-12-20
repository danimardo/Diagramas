// Package updates contiene la máquina de estados del actualizador y su
// diferimiento ante trabajo activo (HU-016-A, RF-073, R-003), sin Wails
// (T024). La fuente concreta —el actualizador de Wails con el proveedor
// endpoint— la aporta un adaptador en services/actualizador.go.
package updates

import (
	"context"
	"errors"
	"sync"
	"time"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// Códigos estables (contracts/servicios.md de 016).
const (
	CodigoBloqueada = "ACT-BLOQUEADA"
	CodigoEspacio   = "ACT-ESPACIO"
	CodigoFirma     = "ACT-FIRMA"
	CodigoRed       = "ACT-RED"
)

// Parámetros iniciales del patrón (security-maintenance.md).
const (
	PrimerBytePorDefecto    = 30 * time.Second
	SinDatosPorDefecto      = 30 * time.Second
	EntreIntentosPorDefecto = 60 * time.Second
	IntervaloPorDefecto     = 24 * time.Hour
	ReintentoPorDefecto     = 10 * time.Minute
	ProgresoPorDefecto      = 250 * time.Millisecond
	ReevaluarPorDefecto     = time.Minute
	MaxIntentosAutomaticos  = 2
	MargenEspacio           = 50 * 1024 * 1024
	AlgoritmoFirma          = "ed25519"
	tamanoFirmaEd25519      = 64
)

// EstadoNombre es el estado de R-003.
type EstadoNombre string

// Estados.
const (
	EstadoInactivo    EstadoNombre = "inactivo"
	EstadoComprobando EstadoNombre = "comprobando"
	EstadoAlDia       EstadoNombre = "al-dia"
	EstadoDisponible  EstadoNombre = "disponible"
	EstadoDescargando EstadoNombre = "descargando"
	EstadoVerificando EstadoNombre = "verificando"
	EstadoLista       EstadoNombre = "lista"
	EstadoInstalando  EstadoNombre = "instalando"
	EstadoFallo       EstadoNombre = "fallo"
)

// Canal de publicación (PreferenciasActualizacion.canal).
type Canal string

// Canales.
const (
	CanalEstable    Canal = "estable"
	CanalPreliminar Canal = "preliminar"
)

// Preferencias del usuario sobre las actualizaciones.
type Preferencias struct {
	Canal      Canal
	Automatica bool
}

// Firma de una versión publicada.
type Firma struct {
	Algoritmo string
	Valor     []byte
}

// Version publicada que ofrece la fuente.
type Version struct {
	Numero string
	Canal  Canal
	Notas  string
	Tamano int64
	Firma  *Firma
	// Resumen indica que la publicación trae solo un resumen (digest) sin
	// firma: se rechaza (T025).
	Resumen bool
}

// Tipos de bloqueo que difieren la descarga o la instalación.
const (
	BloqueoTrabajo    = "trabajo"
	BloqueoProcesoCLI = "proceso-cli"
	BloqueoSinGuardar = "sin-guardar"
	BloqueoConflicto  = "conflicto"
	BloqueoEscritorio = "proceso-escritorio"
)

// Bloqueo es un trabajo que difiere la actualización.
type Bloqueo struct {
	Tipo    string
	Detalle string
}

// Errores que devuelve una Fuente.
var (
	// ErrNoEncontrado: el canal no existe en el servidor (404).
	ErrNoEncontrado = errors.New("canal no publicado")
	// ErrFirma: el paquete descargado no verifica con la clave incrustada.
	ErrFirma = errors.New("firma del paquete no válida")
)

// Fuente busca, descarga y verifica, e instala. Descargar debe verificar la
// firma con la clave incrustada y devolver ErrFirma si no coincide.
type Fuente interface {
	Buscar(ctx context.Context, canal Canal) (*Version, error)
	Descargar(ctx context.Context, v Version, progreso func(escrito, total int64)) error
	Instalar(ctx context.Context) error
}

// Opciones del actualizador. Los plazos a cero toman los valores por defecto.
type Opciones struct {
	Version      string
	Fuente       Fuente
	Bloqueos     func() []Bloqueo
	EspacioLibre func() (uint64, error)
	Preferencias func() Preferencias
	Notificar    func(Estado)

	PrimerByte, SinDatos, EntreIntentos, Intervalo, Reintento, Progreso, ReevaluarCada time.Duration
}

// Estado observable (EstadoActualizacion, solo en memoria).
type Estado struct {
	Estado   EstadoNombre
	Version  string
	Canal    Canal
	Notas    string
	Escrito  int64
	Total    int64
	Intentos int
	Error    string
	Bloqueos []Bloqueo
}

// Actualizador es la máquina de estados. Un solo flujo a la vez.
type Actualizador struct {
	op    Opciones
	flujo sync.Mutex

	mu                sync.Mutex
	e                 Estado
	pendiente         *Version
	descargaPendiente bool
	instalarPendiente bool
	cancelar          context.CancelCauseFunc
	ultimoProgreso    time.Time
}

var (
	errCancelado = errors.New("cancelado por el usuario")
	errPlazo     = errors.New("plazo sin datos agotado")
)

// Nuevo crea el actualizador en estado inactivo.
func Nuevo(op Opciones) *Actualizador {
	def := func(d *time.Duration, v time.Duration) {
		if *d <= 0 {
			*d = v
		}
	}
	def(&op.PrimerByte, PrimerBytePorDefecto)
	def(&op.SinDatos, SinDatosPorDefecto)
	def(&op.EntreIntentos, EntreIntentosPorDefecto)
	def(&op.Intervalo, IntervaloPorDefecto)
	def(&op.Reintento, ReintentoPorDefecto)
	def(&op.Progreso, ProgresoPorDefecto)
	def(&op.ReevaluarCada, ReevaluarPorDefecto)
	if op.Bloqueos == nil {
		op.Bloqueos = func() []Bloqueo { return nil }
	}
	if op.Preferencias == nil {
		op.Preferencias = func() Preferencias { return Preferencias{Canal: CanalEstable} }
	}
	return &Actualizador{op: op, e: Estado{Estado: EstadoInactivo, Canal: CanalEstable}}
}

// EsCodigo indica si err es un error estable con ese código.
func EsCodigo(err error, codigo string) bool { return validation.Es(err, codigo) }

// Estado devuelve una copia del estado.
func (a *Actualizador) Estado() Estado {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.copia()
}

func (a *Actualizador) copia() Estado {
	c := a.e
	c.Bloqueos = append([]Bloqueo(nil), a.e.Bloqueos...)
	return c
}

// cambiar aplica f bajo el cerrojo y notifica fuera de él.
func (a *Actualizador) cambiar(f func(e *Estado)) {
	a.mu.Lock()
	f(&a.e)
	c := a.copia()
	a.mu.Unlock()
	if a.op.Notificar != nil {
		a.op.Notificar(c)
	}
}

// Buscar es «Buscar actualizaciones»: reinicia el contador de intentos y
// comprueba ahora. Si hay versión, la descarga en segundo plano salvo que
// haya bloqueos.
func (a *Actualizador) Buscar(ctx context.Context) error {
	if !a.flujo.TryLock() {
		return nil
	}
	defer a.flujo.Unlock()
	_, err := a.comprobar(ctx, true)
	return err
}

// Descargar reintenta a petición del usuario la descarga de la versión
// disponible; también reinicia el contador.
func (a *Actualizador) Descargar(ctx context.Context) error {
	if !a.flujo.TryLock() {
		return nil
	}
	defer a.flujo.Unlock()
	a.mu.Lock()
	v := a.pendiente
	if v != nil {
		a.e.Intentos = 0
	}
	a.mu.Unlock()
	if v == nil {
		return validation.Nuevo(CodigoBloqueada, map[string]string{"motivo": "sin-version"})
	}
	return a.descargar(ctx, *v)
}

// Cancelar detiene la descarga en curso o la espera entre intentos.
func (a *Actualizador) Cancelar() {
	a.mu.Lock()
	c := a.cancelar
	a.descargaPendiente = false
	a.instalarPendiente = false
	a.mu.Unlock()
	if c != nil {
		c(errCancelado)
	}
}

// Instalar instala la versión lista. Con bloqueos los devuelve con
// ACT-BLOQUEADA y la instalación queda pedida: se reanuda sola al
// desaparecer (UI-DEC-016).
func (a *Actualizador) Instalar(ctx context.Context) error {
	if !a.flujo.TryLock() {
		return validation.Nuevo(CodigoBloqueada, map[string]string{"motivo": "en-curso"})
	}
	defer a.flujo.Unlock()
	return a.instalar(ctx)
}

func (a *Actualizador) instalar(ctx context.Context) error {
	a.mu.Lock()
	lista := a.e.Estado == EstadoLista
	a.mu.Unlock()
	if !lista {
		return validation.Nuevo(CodigoBloqueada, map[string]string{"motivo": "no-lista"})
	}
	if b := a.op.Bloqueos(); len(b) > 0 {
		a.mu.Lock()
		a.instalarPendiente = true
		a.mu.Unlock()
		a.cambiar(func(e *Estado) { e.Bloqueos = b })
		return validation.Nuevo(CodigoBloqueada, map[string]string{"motivo": "trabajo-activo"})
	}
	a.mu.Lock()
	a.instalarPendiente = false
	a.mu.Unlock()
	a.cambiar(func(e *Estado) { e.Estado, e.Bloqueos, e.Error = EstadoInstalando, nil, "" })
	if err := a.op.Fuente.Instalar(ctx); err != nil {
		a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoLista, CodigoBloqueada })
		return validation.Nuevo(CodigoBloqueada, map[string]string{"motivo": "instalar"})
	}
	return nil
}

// Reevaluar reanuda lo diferido si los bloqueos han desaparecido: la
// descarga automática pendiente o la instalación pedida.
func (a *Actualizador) Reevaluar(ctx context.Context) {
	if !a.flujo.TryLock() {
		return
	}
	defer a.flujo.Unlock()
	a.mu.Lock()
	v, descargar, instalar := a.pendiente, a.descargaPendiente, a.instalarPendiente
	estado, intentos := a.e.Estado, a.e.Intentos
	a.mu.Unlock()
	bloqueos := a.op.Bloqueos()
	if len(bloqueos) > 0 {
		if descargar || instalar {
			a.cambiar(func(e *Estado) { e.Bloqueos = bloqueos })
		}
		return
	}
	switch {
	case descargar && v != nil && estado == EstadoDisponible && intentos < MaxIntentosAutomaticos:
		_ = a.descargar(ctx, *v)
	case instalar && estado == EstadoLista:
		_ = a.instalar(ctx)
	}
}

// Ejecutar es el planificador: comprueba al arrancar y cada 24 h, reintenta
// a los 10 min tras un fallo de comprobación y reevalúa lo diferido cada
// minuto. Termina al cancelar ctx.
func (a *Actualizador) Ejecutar(ctx context.Context) {
	espera := time.Duration(0)
	reevaluar := time.NewTicker(a.op.ReevaluarCada)
	defer reevaluar.Stop()
	for {
		t := time.NewTimer(espera)
	esperar:
		for {
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-reevaluar.C:
				a.Reevaluar(ctx)
			case <-t.C:
				break esperar
			}
		}
		espera = a.op.Intervalo
		if a.flujo.TryLock() {
			falloBusqueda, _ := a.comprobar(ctx, false)
			a.flujo.Unlock()
			if falloBusqueda {
				espera = a.op.Reintento
			}
		}
	}
}

// comprobar busca una versión. manual reinicia el contador y vuelve a
// admitir una versión rechazada. Devuelve si falló la búsqueda en sí.
func (a *Actualizador) comprobar(ctx context.Context, manual bool) (bool, error) {
	a.mu.Lock()
	ocupado := a.e.Estado == EstadoLista || a.e.Estado == EstadoInstalando
	a.mu.Unlock()
	if ocupado && !manual {
		return false, nil
	}
	pref := a.op.Preferencias()
	if pref.Canal != CanalPreliminar {
		pref.Canal = CanalEstable
	}
	a.cambiar(func(e *Estado) { e.Estado, e.Error, e.Canal = EstadoComprobando, "", pref.Canal })
	v, err := a.op.Fuente.Buscar(ctx, pref.Canal)
	if pref.Canal == CanalPreliminar && errors.Is(err, ErrNoEncontrado) {
		v, err = a.op.Fuente.Buscar(ctx, CanalEstable)
	}
	if err != nil {
		a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoFallo, CodigoRed })
		return true, validation.Nuevo(CodigoRed, map[string]string{"fase": "comprobar"})
	}
	if v == nil || !a.posterior(v, pref.Canal) {
		a.mu.Lock()
		a.pendiente, a.descargaPendiente = nil, false
		a.mu.Unlock()
		a.cambiar(func(e *Estado) { *e = Estado{Estado: EstadoAlDia, Canal: pref.Canal} })
		return false, nil
	}
	if !firmaAceptable(v) {
		a.cambiar(func(e *Estado) {
			*e = Estado{Estado: EstadoFallo, Canal: pref.Canal, Version: v.Numero, Error: CodigoFirma}
		})
		return false, validation.Nuevo(CodigoFirma, map[string]string{"motivo": "sin-firma-ed25519"})
	}
	a.mu.Lock()
	nueva := a.pendiente == nil || a.pendiente.Numero != v.Numero
	if nueva || manual {
		a.e.Intentos = 0
	}
	a.pendiente = v
	a.mu.Unlock()
	a.cambiar(func(e *Estado) {
		e.Estado, e.Version, e.Notas, e.Escrito, e.Total, e.Error = EstadoDisponible, v.Numero, v.Notas, 0, v.Tamano, ""
	})
	if !manual && !nueva && a.Estado().Intentos >= MaxIntentosAutomaticos {
		return false, nil
	}
	return false, a.descargar(ctx, *v)
}

// posterior: estrictamente mayor que la instalada y, en el canal estable,
// sin parte preliminar.
func (a *Actualizador) posterior(v *Version, canal Canal) bool {
	pv, err := policy.ParsearVersion(v.Numero)
	if err != nil {
		return false
	}
	if canal == CanalEstable && len(pv.Pre) > 0 {
		return false
	}
	c, err := policy.Comparar(v.Numero, a.op.Version)
	return err == nil && c > 0
}

func firmaAceptable(v *Version) bool {
	return v.Firma != nil && v.Firma.Algoritmo == AlgoritmoFirma && len(v.Firma.Valor) == tamanoFirmaEd25519
}

// descargar aplica el diferimiento, el espacio y los dos intentos.
func (a *Actualizador) descargar(ctx context.Context, v Version) error {
	if b := a.op.Bloqueos(); len(b) > 0 {
		a.mu.Lock()
		a.descargaPendiente = true
		a.mu.Unlock()
		a.cambiar(func(e *Estado) { e.Estado, e.Bloqueos = EstadoDisponible, b })
		return validation.Nuevo(CodigoBloqueada, map[string]string{"motivo": "trabajo-activo"})
	}
	a.mu.Lock()
	a.descargaPendiente = false
	a.mu.Unlock()
	if a.op.EspacioLibre != nil {
		libre, err := a.op.EspacioLibre()
		necesario := uint64(max(v.Tamano, 0)) + MargenEspacio
		if err != nil || libre < necesario {
			a.cambiar(func(e *Estado) { e.Estado, e.Error, e.Bloqueos = EstadoFallo, CodigoEspacio, nil })
			return validation.Nuevo(CodigoEspacio, nil)
		}
	}
	flujo, cancelar := context.WithCancelCause(ctx)
	defer cancelar(nil)
	a.mu.Lock()
	a.cancelar = cancelar
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.cancelar = nil
		a.mu.Unlock()
	}()
	for {
		a.mu.Lock()
		a.e.Intentos++
		intento := a.e.Intentos
		a.mu.Unlock()
		err := a.intento(flujo, v)
		switch {
		case err == nil:
			a.cambiar(func(e *Estado) { e.Estado, e.Error, e.Bloqueos = EstadoLista, "", nil })
			if a.op.Preferencias().Automatica {
				return a.instalar(ctx)
			}
			return nil
		case errors.Is(context.Cause(flujo), errCancelado):
			a.cambiar(func(e *Estado) { e.Estado, e.Escrito, e.Error = EstadoDisponible, 0, "" })
			return nil
		case errors.Is(err, ErrFirma):
			// El paquete se descarta y la versión instalada queda intacta.
			a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoFallo, CodigoFirma })
			return validation.Nuevo(CodigoFirma, map[string]string{"motivo": "verificacion"})
		case ctx.Err() != nil:
			a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoFallo, CodigoRed })
			return validation.Nuevo(CodigoRed, map[string]string{"fase": "descargar"})
		}
		if intento >= MaxIntentosAutomaticos {
			a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoFallo, CodigoRed })
			return validation.Nuevo(CodigoRed, map[string]string{"fase": "descargar"})
		}
		a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoDisponible, CodigoRed })
		t := time.NewTimer(a.op.EntreIntentos)
		select {
		case <-flujo.Done():
			t.Stop()
			if errors.Is(context.Cause(flujo), errCancelado) {
				a.cambiar(func(e *Estado) { e.Estado, e.Escrito, e.Error = EstadoDisponible, 0, "" })
				return nil
			}
			a.cambiar(func(e *Estado) { e.Estado, e.Error = EstadoFallo, CodigoRed })
			return validation.Nuevo(CodigoRed, map[string]string{"fase": "descargar"})
		case <-t.C:
		}
	}
}

// intento ejecuta una descarga con el vigilante de plazos: PrimerByte hasta
// el primer progreso y SinDatos entre progresos.
func (a *Actualizador) intento(ctx context.Context, v Version) error {
	d, cancelar := context.WithCancelCause(ctx)
	defer cancelar(nil)
	senal := make(chan struct{}, 1)
	hecho := make(chan struct{})
	var vigilante sync.WaitGroup
	vigilante.Go(func() {
		t := time.NewTimer(a.op.PrimerByte)
		defer t.Stop()
		for {
			select {
			case <-hecho:
				return
			case <-senal:
				t.Reset(a.op.SinDatos)
			case <-t.C:
				cancelar(errPlazo)
				return
			}
		}
	})
	a.mu.Lock()
	a.ultimoProgreso = time.Time{}
	a.mu.Unlock()
	a.cambiar(func(e *Estado) { e.Estado, e.Escrito, e.Total, e.Bloqueos = EstadoDescargando, 0, v.Tamano, nil })
	err := a.op.Fuente.Descargar(d, v, func(escrito, total int64) {
		select {
		case senal <- struct{}{}:
		default:
		}
		a.progreso(escrito, total)
	})
	close(hecho)
	vigilante.Wait()
	if err == nil && d.Err() != nil {
		err = context.Cause(d)
	}
	return err
}

// progreso actualiza el estado y notifica como máximo cada 250 ms, salvo el
// final, que siempre se notifica.
func (a *Actualizador) progreso(escrito, total int64) {
	ahora := time.Now()
	a.mu.Lock()
	a.e.Escrito, a.e.Total = escrito, total
	final := total > 0 && escrito >= total
	if final {
		a.e.Estado = EstadoVerificando
	}
	if !final && !a.ultimoProgreso.IsZero() && ahora.Sub(a.ultimoProgreso) < a.op.Progreso {
		a.mu.Unlock()
		return
	}
	a.ultimoProgreso = ahora
	c := a.copia()
	a.mu.Unlock()
	if a.op.Notificar != nil {
		a.op.Notificar(c)
	}
}
