package scheduling

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
	_ "time/tzdata" // zonas IANA incluidas en el binario (R-005): no dependen de la base del sistema

	"diagramas/internal/validation"
)

// Programación de comprobaciones de 014 (RF-059a a RF-059d, RF-ACL-061,
// RF-ACL-062, ACL-039 a ACL-042): calendarios por conexión con zona IANA,
// intervalos medidos en tiempo transcurrido, citas de hora local con
// cambios de hora, solo con el proyecto abierto y con agrupación de lo
// vencido al reabrir. El Programador decide cuándo toca una lectura; la
// lectura la hace el Planificador de 013. No depende de Wails.

// Códigos de error estables.
const (
	CodigoProgramacionNoValida = "PRG-NO-VALIDA"
	CodigoIntervaloNoValido    = "PRG-INTERVALO-NO-VALIDO"
	CodigoZonaNoValida         = "PRG-ZONA-NO-VALIDA"
	CodigoVentanaNoValida      = "PRG-VENTANA-NO-VALIDA"
	CodigoCitaNoValida         = "PRG-CITA-NO-VALIDA"
	CodigoSinCalendario        = "PRG-SIN-CALENDARIO"
	CodigoProgramacionAusente  = "PRG-NO-ENCONTRADA"
)

// Límites del intervalo (RF-059b): de 15 minutos a una semana, ambos incluidos.
const (
	IntervaloMinimo = 15 * time.Minute
	IntervaloMaximo = 7 * 24 * time.Hour
	// EscalonPorDefecto separa las comprobaciones pendientes de la reapertura (CA-CRED-05).
	EscalonPorDefecto = 30 * time.Second
	// ToleranciaSaltoPorDefecto es la diferencia entre el reloj de pared y el
	// monótono a partir de la cual se detecta un salto o una suspensión.
	ToleranciaSaltoPorDefecto = 2 * time.Minute
	maxElementosProgramacion  = 32
)

// Ventana permitida: días de la semana (vacío son todos) y franja
// [Desde, Hasta) en hora local de la zona de la programación (vacía es todo
// el día).
type Ventana struct {
	Dias  []time.Weekday `json:"dias,omitempty"`
	Desde string         `json:"desde,omitempty"`
	Hasta string         `json:"hasta,omitempty"`
}

// Cita de hora local en un día de la semana. Una hora repetida por un cambio
// de hora se ejecuta una vez; una inexistente queda pendiente hasta la
// primera oportunidad permitida (RF-ACL-062).
type Cita struct {
	Dia  time.Weekday `json:"dia"`
	Hora string       `json:"hora"`
}

// Programacion de una conexión en un proyecto (data-model.md). Intervalo se
// mide en tiempo transcurrido y Zona vacía es la zona del equipo.
// ZonaAceptada es la zona del equipo que la persona aceptó para una
// conexión de producción (RF-ACL-061a).
type Programacion struct {
	ConexionID   string        `json:"conexionId"`
	ProyectoID   string        `json:"proyectoId"`
	Intervalo    time.Duration `json:"intervalo,omitempty"`
	Citas        []Cita        `json:"citas,omitempty"`
	Ventanas     []Ventana     `json:"ventanas,omitempty"`
	Zona         string        `json:"zona,omitempty"`
	AlAbrir      bool          `json:"alAbrir,omitempty"`
	Pausada      bool          `json:"pausada,omitempty"`
	Produccion   bool          `json:"produccion,omitempty"`
	ZonaAceptada string        `json:"zonaAceptada,omitempty"`
}

var patronHM = regexp.MustCompile(`^\d{2}:\d{2}$`)

// minutosDelDia interpreta HH:MM.
func minutosDelDia(s string) (int, bool) {
	if !patronHM.MatchString(s) {
		return 0, false
	}
	h, _ := strconv.Atoi(s[:2])
	m, _ := strconv.Atoi(s[3:])
	if h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func cargarZona(nombre string) (*time.Location, error) {
	if nombre == "" || nombre == "Local" {
		return time.Local, nil
	}
	return time.LoadLocation(nombre)
}

func errPrg(codigo, campo string) error {
	return validation.Nuevo(codigo, map[string]string{"campo": campo})
}

// Validar comprueba la programación.
func (p Programacion) Validar() error {
	if p.ConexionID == "" || p.ProyectoID == "" || len(p.ConexionID) > 128 || len(p.ProyectoID) > 128 {
		return errPrg(CodigoProgramacionNoValida, "id")
	}
	if p.Intervalo != 0 && (p.Intervalo < IntervaloMinimo || p.Intervalo > IntervaloMaximo) {
		return errPrg(CodigoIntervaloNoValido, "intervalo")
	}
	if _, err := cargarZona(p.Zona); err != nil {
		return errPrg(CodigoZonaNoValida, "zona")
	}
	if len(p.Ventanas) > maxElementosProgramacion {
		return errPrg(CodigoVentanaNoValida, "ventanas")
	}
	for _, v := range p.Ventanas {
		for _, d := range v.Dias {
			if d < time.Sunday || d > time.Saturday {
				return errPrg(CodigoVentanaNoValida, "dias")
			}
		}
		if v.Desde == "" && v.Hasta == "" {
			continue
		}
		d, ok1 := minutosDelDia(v.Desde)
		h, ok2 := minutosDelDia(v.Hasta)
		if !ok1 || !ok2 || d >= h {
			return errPrg(CodigoVentanaNoValida, "franja")
		}
	}
	if len(p.Citas) > maxElementosProgramacion {
		return errPrg(CodigoCitaNoValida, "citas")
	}
	for _, c := range p.Citas {
		if _, ok := minutosDelDia(c.Hora); !ok || c.Dia < time.Sunday || c.Dia > time.Saturday {
			return errPrg(CodigoCitaNoValida, "hora")
		}
	}
	if p.Intervalo == 0 && len(p.Citas) == 0 && !p.AlAbrir {
		return errPrg(CodigoSinCalendario, "calendario")
	}
	return nil
}

// RelojDoble ofrece la hora de pared (que puede saltar) y el tiempo
// monótono (que solo avanza). Las pruebas lo simulan, con saltos.
type RelojDoble interface {
	Pared() time.Time
	Monotono() time.Duration
}

type relojSistema struct{ inicio time.Time }

func (r relojSistema) Pared() time.Time        { return time.Now().UTC() }
func (r relojSistema) Monotono() time.Duration { return time.Since(r.inicio) }

// RelojDelSistema devuelve el reloj real: hora de pared UTC y tiempo
// monótono desde su creación.
func RelojDelSistema() RelojDoble { return relojSistema{inicio: time.Now()} }

// OpcionesProgramador inyecta el reloj y la zona del equipo.
type OpcionesProgramador struct {
	Reloj      RelojDoble
	ZonaEquipo func() string
	Escalon    time.Duration
	Tolerancia time.Duration
}

// Disparo es una lectura que toca ahora. El llamante la solicita al
// Planificador y después llama a Ejecutada u Omitida.
type Disparo struct {
	ConexionID string
	ProyectoID string
	Origen     Origen
	// Recuperada indica que venía vencida de un cierre, una suspensión o una
	// hora inexistente (ACL-042).
	Recuperada bool
	Instante   time.Time
}

// EstadoProgramacion para la interfaz.
type EstadoProgramacion struct {
	Existe          bool
	Pausada         bool
	DetenidaPorZona bool
	Pendiente       bool
	ProyectoAbierto bool
}

// Proxima es una próxima ejecución en hora local del equipo, con fecha y
// zona, y la zona de la conexión (RF-ACL-061).
type Proxima struct {
	Instante     time.Time
	Local        string
	ZonaLocal    string
	ZonaConexion string
}

type clave struct{ conexion, proyecto string }

type entrada struct {
	p          Programacion
	ultima     time.Time
	desde      time.Time
	acum       time.Duration
	pendiente  bool
	recuperada bool
	origen     Origen
	emitido    bool
}

// Programador calcula qué lecturas tocan, con reloj inyectable.
type Programador struct {
	mu       sync.Mutex
	o        OpcionesProgramador
	ents     map[clave]*entrada
	abiertos map[string]bool
	mono     time.Duration
	pared    time.Time
	libre    time.Duration // el monótono a partir del cual se libera la siguiente pendiente
}

// NuevoProgramador crea el programador.
func NuevoProgramador(o OpcionesProgramador) *Programador {
	if o.Reloj == nil {
		o.Reloj = RelojDelSistema()
	}
	if o.ZonaEquipo == nil {
		o.ZonaEquipo = func() string { return time.Local.String() }
	}
	if o.Escalon <= 0 {
		o.Escalon = EscalonPorDefecto
	}
	if o.Tolerancia <= 0 {
		o.Tolerancia = ToleranciaSaltoPorDefecto
	}
	return &Programador{o: o, ents: map[clave]*entrada{}, abiertos: map[string]bool{},
		mono: o.Reloj.Monotono(), pared: o.Reloj.Pared()}
}

// sincronizar suma el tiempo transcurrido desde la última lectura del reloj
// a las programaciones activas. Combina el monótono y la pared: un avance de
// la pared mayor que el del monótono (suspensión o salto adelante) cuenta
// como transcurrido y se agrupa como una sola lectura vencida; un retroceso
// se ignora (RF-ACL-062).
func (g *Programador) sincronizar() {
	m, w := g.o.Reloj.Monotono(), g.o.Reloj.Pared()
	dm, dw := m-g.mono, w.Sub(g.pared)
	g.mono, g.pared = m, w
	delta := dm
	if dw-dm > g.o.Tolerancia {
		delta = dw
	}
	if delta <= 0 {
		return
	}
	for _, e := range g.ents {
		if !e.p.Pausada {
			e.acum += delta
		}
	}
}

func (g *Programador) zonaEquipo() *time.Location {
	l, err := cargarZona(g.o.ZonaEquipo())
	if err != nil {
		return time.Local
	}
	return l
}

func (e *entrada) zona(g *Programador) *time.Location {
	if e.p.Zona == "" {
		return g.zonaEquipo()
	}
	l, err := cargarZona(e.p.Zona)
	if err != nil {
		return time.UTC
	}
	return l
}

// Registrar añade o sustituye una programación. ultima es la última
// ejecución conocida (UTC; cero si no hay): lo vencido desde entonces, por
// ejemplo durante un cierre, queda como una sola comprobación pendiente.
func (g *Programador) Registrar(p Programacion, ultima time.Time) error {
	if err := p.Validar(); err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	now := g.pared
	e := &entrada{p: p, ultima: ultima.UTC(), desde: now}
	if !ultima.IsZero() && now.After(ultima) {
		e.acum = now.Sub(ultima)
	}
	if !ultima.IsZero() && g.vencida(e, now) {
		e.pendiente, e.recuperada, e.origen = true, true, OrigenProgramada
	}
	g.ents[clave{p.ConexionID, p.ProyectoID}] = e
	return nil
}

// Quitar elimina una programación.
func (g *Programador) Quitar(conexion, proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.ents, clave{conexion, proyecto})
}

// Programacion devuelve la programación vigente.
func (g *Programador) Programacion(conexion, proyecto string) (Programacion, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.ents[clave{conexion, proyecto}]
	if !ok {
		return Programacion{}, false
	}
	return e.p, true
}

func (g *Programador) detenidaPorZona(e *entrada) bool {
	return e.p.Produccion && e.p.Zona == "" && e.p.ZonaAceptada != g.o.ZonaEquipo()
}

// permitida indica si el instante cae en alguna ventana (zona de la programación).
func (g *Programador) permitida(e *entrada, t time.Time) bool {
	if len(e.p.Ventanas) == 0 {
		return true
	}
	l := t.In(e.zona(g))
	min := l.Hour()*60 + l.Minute()
	for _, v := range e.p.Ventanas {
		if len(v.Dias) > 0 && !slices.Contains(v.Dias, l.Weekday()) {
			continue
		}
		if v.Desde == "" && v.Hasta == "" {
			return true
		}
		d, _ := minutosDelDia(v.Desde)
		h, _ := minutosDelDia(v.Hasta)
		if min >= d && min < h {
			return true
		}
	}
	return false
}

// instanteCita devuelve el primer instante del día local y hora indicados:
// una hora repetida cuenta una vez (la primera aparición) y una inexistente
// es el primer instante posterior al salto del reloj.
func instanteCita(y int, m time.Month, d, minutos int, l *time.Location) time.Time {
	h, mi := minutos/60, minutos%60
	t := time.Date(y, m, d, h, mi, 0, 0, l)
	if tl := t.In(l); tl.Day() == d && tl.Hour() == h && tl.Minute() == mi {
		mejor := t
		for delta := -3 * time.Hour; delta <= 3*time.Hour; delta += 15 * time.Minute {
			u := t.Add(delta)
			if ul := u.In(l); ul.Day() == d && ul.Hour() == h && ul.Minute() == mi && u.Before(mejor) {
				mejor = u
			}
		}
		return mejor
	}
	medianoche := time.Date(y, m, d, 0, 0, 0, 0, l)
	for i := range 27 * 60 {
		x := medianoche.Add(time.Duration(i) * time.Minute)
		if xl := x.In(l); xl.Day() == d && xl.Hour()*60+xl.Minute() >= minutos {
			return x
		}
	}
	return t
}

// citasEntre devuelve los instantes de cita en (desde, hasta].
func (g *Programador) citasEntre(e *entrada, desde, hasta time.Time) []time.Time {
	var r []time.Time
	l := e.zona(g)
	dia := desde.In(l).AddDate(0, 0, -1)
	fin := hasta.In(l).AddDate(0, 0, 1)
	for ; !dia.After(fin); dia = dia.AddDate(0, 0, 1) {
		for _, c := range e.p.Citas {
			if c.Dia != dia.Weekday() {
				continue
			}
			mn, _ := minutosDelDia(c.Hora)
			t := instanteCita(dia.Year(), dia.Month(), dia.Day(), mn, l)
			if t.After(desde) && !t.After(hasta) {
				r = append(r, t)
			}
		}
	}
	slices.SortFunc(r, func(a, b time.Time) int { return a.Compare(b) })
	return r
}

// vencida indica si, sin mirar horarios, toca una lectura: el intervalo
// transcurrido o una cita pasada desde la última ejecución.
func (g *Programador) vencida(e *entrada, now time.Time) bool {
	if e.p.Intervalo > 0 && e.acum >= e.p.Intervalo {
		return true
	}
	if len(e.p.Citas) == 0 {
		return false
	}
	base := e.ultima
	if base.IsZero() || e.desde.After(base) {
		base = e.desde
	}
	return len(g.citasEntre(e, base, now)) > 0
}

func (g *Programador) claves() []clave {
	ks := make([]clave, 0, len(g.ents))
	for k := range g.ents {
		ks = append(ks, k)
	}
	slices.SortFunc(ks, func(a, b clave) int {
		return cmp.Or(cmp.Compare(a.proyecto, b.proyecto), cmp.Compare(a.conexion, b.conexion))
	})
	return ks
}

// liberar devuelve las lecturas que tocan ahora. Una lectura vencida de un
// cierre o una suspensión se escalona respecto de la anterior.
func (g *Programador) liberar(now time.Time) []Disparo {
	var r []Disparo
	for _, k := range g.claves() {
		e := g.ents[k]
		if !g.abiertos[k.proyecto] || e.p.Pausada || e.emitido || g.detenidaPorZona(e) {
			continue
		}
		if !e.pendiente && g.vencida(e, now) {
			e.pendiente = true
			if e.origen == "" {
				e.origen = OrigenProgramada
			}
		}
		if !e.pendiente || !g.permitida(e, now) {
			continue
		}
		if e.recuperada || e.origen == OrigenAlAbrir {
			if g.mono < g.libre {
				continue
			}
			g.libre = g.mono + g.o.Escalon
		}
		e.emitido = true
		r = append(r, Disparo{ConexionID: k.conexion, ProyectoID: k.proyecto, Origen: e.origen, Recuperada: e.recuperada, Instante: now})
	}
	return r
}

// ProyectoAbierto activa la programación de un proyecto. Devuelve las
// lecturas que tocan al abrir: la comprobación al abrir y las pendientes
// coinciden en una sola lectura por conexión.
func (g *Programador) ProyectoAbierto(proyecto string) []Disparo {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	g.abiertos[proyecto] = true
	for _, e := range g.ents {
		if e.p.ProyectoID == proyecto && e.p.AlAbrir && !e.emitido {
			e.pendiente, e.origen = true, OrigenAlAbrir
		}
	}
	return g.liberar(g.pared)
}

// ProyectoCerrado detiene la programación de un proyecto (RF-059c).
func (g *Programador) ProyectoCerrado(proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.abiertos, proyecto)
	for _, e := range g.ents {
		if e.p.ProyectoID == proyecto {
			e.emitido = false
		}
	}
}

// Tick avanza el reloj y devuelve las lecturas que tocan.
func (g *Programador) Tick() []Disparo {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	return g.liberar(g.pared)
}

// Ejecutada registra que la lectura se hizo: reinicia el intervalo.
func (g *Programador) Ejecutada(conexion, proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	if e, ok := g.ents[clave{conexion, proyecto}]; ok {
		e.ultima, e.acum = g.pared, 0
		e.pendiente, e.recuperada, e.emitido, e.origen = false, false, false, ""
	}
}

// Omitida devuelve la lectura a pendiente (no era elegible): se vuelve a
// proponer en el siguiente Tick.
func (g *Programador) Omitida(conexion, proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if e, ok := g.ents[clave{conexion, proyecto}]; ok {
		e.emitido = false
	}
}

// Pausar detiene las comprobaciones de una conexión sin afectar a las demás
// ni perder su configuración (RF-059b).
func (g *Programador) Pausar(conexion, proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	if e, ok := g.ents[clave{conexion, proyecto}]; ok {
		e.p.Pausada = true
		e.pendiente, e.recuperada, e.emitido = false, false, false
	}
}

// Reanudar reanuda una conexión pausada con un intervalo nuevo.
func (g *Programador) Reanudar(conexion, proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	if e, ok := g.ents[clave{conexion, proyecto}]; ok && e.p.Pausada {
		e.p.Pausada, e.acum, e.desde = false, 0, g.pared
	}
}

// AceptarZona acepta la zona actual del equipo para una conexión de
// producción que la usa (RF-ACL-061a): hasta entonces no hay comprobaciones
// automáticas.
func (g *Programador) AceptarZona(conexion, proyecto string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if e, ok := g.ents[clave{conexion, proyecto}]; ok {
		e.p.ZonaAceptada = g.o.ZonaEquipo()
	}
}

// Estado devuelve el estado de una programación.
func (g *Programador) Estado(conexion, proyecto string) EstadoProgramacion {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.ents[clave{conexion, proyecto}]
	if !ok {
		return EstadoProgramacion{}
	}
	return EstadoProgramacion{Existe: true, Pausada: e.p.Pausada, DetenidaPorZona: g.detenidaPorZona(e),
		Pendiente: e.pendiente, ProyectoAbierto: g.abiertos[proyecto]}
}

// PermiteReintento indica si la programación del par admite ahora un
// reintento: sin programación no hay restricción; con ella, proyecto abierto,
// sin pausa, zona aceptada y dentro de la ventana (RF-CRED-01).
func (g *Programador) PermiteReintento(conexion, proyecto string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	e, ok := g.ents[clave{conexion, proyecto}]
	if !ok {
		return true
	}
	return g.abiertos[proyecto] && !e.p.Pausada && !g.detenidaPorZona(e) && g.permitida(e, g.pared)
}

// Proximas calcula las n próximas ejecuciones previstas, en hora local del
// equipo con fecha y zona, respetando días, ventanas y la zona de la
// conexión (RF-ACL-061).
func (g *Programador) Proximas(conexion, proyecto string, n int) ([]Proxima, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sincronizar()
	e, ok := g.ents[clave{conexion, proyecto}]
	if !ok {
		return nil, validation.Nuevo(CodigoProgramacionAusente, nil)
	}
	now := g.pared
	var cand []time.Time
	if e.p.Intervalo > 0 {
		t := now
		if falta := e.p.Intervalo - e.acum; falta > 0 {
			t = now.Add(falta)
		}
		for range n {
			t = g.alinear(e, t)
			cand = append(cand, t)
			t = t.Add(e.p.Intervalo)
		}
	}
	if len(e.p.Citas) > 0 {
		base := e.ultima
		if base.IsZero() || e.desde.After(base) {
			base = e.desde
		}
		for _, c := range g.citasEntre(e, base, now.AddDate(0, 0, 15)) {
			cand = append(cand, g.alinear(e, c))
		}
	}
	slices.SortFunc(cand, func(a, b time.Time) int { return a.Compare(b) })
	if len(cand) > n {
		cand = cand[:n]
	}
	local := g.zonaEquipo()
	zonaCx := e.p.Zona
	if zonaCx == "" {
		zonaCx = local.String()
	}
	out := make([]Proxima, 0, len(cand))
	for _, t := range cand {
		out = append(out, Proxima{Instante: t.UTC(), Local: t.In(local).Format("2006-01-02 15:04"), ZonaLocal: local.String(), ZonaConexion: zonaCx})
	}
	return out, nil
}

// alinear devuelve el primer instante permitido desde t.
func (g *Programador) alinear(e *entrada, t time.Time) time.Time {
	if g.permitida(e, t) {
		return t
	}
	t = t.Truncate(time.Minute).Add(time.Minute)
	for range 8 * 24 * 60 {
		if g.permitida(e, t) {
			return t
		}
		t = t.Add(time.Minute)
	}
	return t
}
