// Package scheduling es el único dueño de las lecturas de catálogo (013
// T008, research.md R-007), compartido con 014: una consulta activa por
// conexión, reintentos escalonados con reloj inyectable, suspensión ante
// credenciales rechazadas y agrupación de solicitudes compatibles sin
// ampliar el acceso de ningún proyecto. No depende de Wails.
package scheduling

import (
	"context"
	"sync"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/connectors"
	"diagramas/internal/ids"
)

// Origen de una lectura (LOG-004).
type Origen string

// Orígenes.
const (
	OrigenManual     Origen = "manual"
	OrigenProgramada Origen = "programada"
	OrigenAlAbrir    Origen = "al-abrir"
	OrigenReintento  Origen = "reintento"
)

// Estado de la entrega a un proyecto.
type Estado string

// Estados de entrega.
const (
	Entregado  Estado = "entregado"
	Descartado Estado = "descartado"
	Omitida    Estado = "omitida"
)

// Motivos de omisión o descarte, sin contenido de la persona.
const (
	MotivoNoElegible = "no-elegible"
	MotivoSuspendida = "suspendida"
	MotivoCerrado    = "cerrado"
)

// Solicitud de lectura de un proyecto. Clave resume el destino efectivo,
// la identidad y los filtros: dos solicitudes con la misma conexión y clave
// son compatibles (RF-CONEX-05).
type Solicitud struct {
	ConexionID string
	ProyectoID string
	Origen     Origen
	Clave      string
	// ConfirmaReutilizar levanta la suspensión en una comprobación manual
	// que reutiliza credenciales rechazadas (RF-CRED-02).
	ConfirmaReutilizar bool
}

// Resultado entregado a un proyecto.
type Resultado struct {
	ProyectoID   string
	Estado       Estado
	Motivo       string
	Catalogo     connectors.Catalogo
	Fallo        *connectors.Fallo
	Compartida   bool
	Recuperacion bool
}

// Espera da acceso al resultado de una solicitud.
type Espera struct{ c chan Resultado }

// Resultado devuelve el canal con el único resultado.
func (e *Espera) Resultado() <-chan Resultado { return e.c }

// CicloFallo es el estado de fallo de una conexión (data-model.md).
type CicloFallo struct {
	ConexionID  string
	Clase       connectors.Clase
	Intentos    int
	Proximo     time.Time
	Suspendido  bool
	Agotado     bool
	solicitudes []Solicitud
}

// Activo indica que hay un fallo sin recuperar.
func (c CicloFallo) Activo() bool { return c.Clase != "" }

func (c CicloFallo) pendiente() bool { return !c.Proximo.IsZero() }

// LecturaCatalogo es la entrada del registro de actividad (LOG-004). No
// contiene credenciales, cadenas de conexión ni datos.
type LecturaCatalogo struct {
	ID             string
	ConexionID     string
	Proyectos      []string
	Origen         Origen
	Inicio         time.Time
	Fin            time.Time
	Resultado      string
	ClaseFallo     connectors.Clase
	PartesNoLeidas []string
	Recuperacion   bool
}

// Resultados del registro.
const (
	ResultadoExito     = "exito"
	ResultadoFallo     = "fallo"
	ResultadoCancelada = "cancelada"
)

// PoliticaReintentos de una conexión (RF-CRED-03).
type PoliticaReintentos struct {
	Activos bool
	Esperas []time.Duration
}

// PoliticaPorDefecto: tres reintentos a 1, 5 y 15 minutos.
func PoliticaPorDefecto() PoliticaReintentos {
	return PoliticaReintentos{Activos: true, Esperas: []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute}}
}

// Ejecutor lee el catálogo de una conexión. Debe respetar ctx.
type Ejecutor func(ctx context.Context, conexionID, clave string) (connectors.Catalogo, *connectors.Fallo)

// Opciones del planificador. Elegible comprueba horario, pausa,
// autorización y vigencia del destino; se llama antes de cada intento y
// antes de entregar. Ni Elegible ni Politica pueden llamar al planificador;
// Iniciada, Registrar y Entregar se llaman fuera de su cerrojo.
type Opciones struct {
	Reloj     clock.Reloj
	Ejecutar  Ejecutor
	Elegible  func(Solicitud) error
	Politica  func(conexionID string) PoliticaReintentos
	Registrar func(LecturaCatalogo)
	// Iniciada avisa de que empieza la lectura de una conexión (RF-CRED-05).
	Iniciada func(conexionID string)
	// Entregar recibe los resultados sin nadie esperando: los de los
	// reintentos (RF-ACL-063). Se llama fuera del planificador.
	Entregar func(Solicitud, Resultado)
}

const maxEntregas = 32

type lectura struct {
	conexion    string
	clave       string
	origen      Origen
	cuenta      bool
	inicio      time.Time
	solicitudes []Solicitud
	esperas     []*Espera
	compartidas []bool
	generacion  int
}

type pendiente struct {
	s Solicitud
	e *Espera
}

type estadoConexion struct {
	activa *lectura
	cola   []pendiente
	ciclo  CicloFallo
	// generacion cambia con las credenciales o el destino: el resultado de
	// una lectura anterior al cambio no altera el ciclo.
	generacion int
}

// Planificador de lecturas de catálogo.
type Planificador struct {
	mu       sync.Mutex
	op       Opciones
	ctx      context.Context //nolint:containedctx // contexto raíz que Cerrar cancela
	cancelar context.CancelFunc
	cerrado  bool
	conexion map[string]*estadoConexion
	entregas map[string][]Resultado
	wg       sync.WaitGroup
}

// Nuevo crea el planificador.
func Nuevo(op Opciones) *Planificador {
	if op.Reloj == nil {
		op.Reloj = clock.Sistema()
	}
	if op.Elegible == nil {
		op.Elegible = func(Solicitud) error { return nil }
	}
	if op.Politica == nil {
		op.Politica = func(string) PoliticaReintentos { return PoliticaPorDefecto() }
	}
	if op.Registrar == nil {
		op.Registrar = func(LecturaCatalogo) {}
	}
	if op.Iniciada == nil {
		op.Iniciada = func(string) {}
	}
	if op.Entregar == nil {
		op.Entregar = func(Solicitud, Resultado) {}
	}
	ctx, cancelar := context.WithCancel(context.Background())
	return &Planificador{op: op, ctx: ctx, cancelar: cancelar,
		conexion: map[string]*estadoConexion{}, entregas: map[string][]Resultado{}}
}

func (p *Planificador) estado(id string) *estadoConexion {
	e, ok := p.conexion[id]
	if !ok {
		e = &estadoConexion{ciclo: CicloFallo{ConexionID: id}}
		p.conexion[id] = e
	}
	return e
}

func nuevaEspera() *Espera { return &Espera{c: make(chan Resultado, 1)} }

func (p *Planificador) entregar(e *Espera, r Resultado) {
	p.anotar(r)
	if e != nil {
		e.c <- r
	}
}

func (p *Planificador) anotar(r Resultado) {
	h := p.entregas[r.ProyectoID]
	h = append(h, r)
	if len(h) > maxEntregas {
		h = h[len(h)-maxEntregas:]
	}
	p.entregas[r.ProyectoID] = h
}

// Solicitar pide una lectura. Nunca bloquea: el resultado llega por la
// espera devuelta.
func (p *Planificador) Solicitar(s Solicitud) *Espera {
	e := nuevaEspera()
	p.mu.Lock()
	defer p.mu.Unlock()
	p.solicitar(s, e)
	return e
}

func (p *Planificador) solicitar(s Solicitud, e *Espera) {
	omitir := func(motivo string) {
		p.entregar(e, Resultado{ProyectoID: s.ProyectoID, Estado: Omitida, Motivo: motivo})
	}
	if p.cerrado {
		omitir(MotivoCerrado)
		return
	}
	if err := p.op.Elegible(s); err != nil {
		omitir(MotivoNoElegible)
		return
	}
	est := p.estado(s.ConexionID)
	if est.ciclo.Suspendido {
		if s.Origen != OrigenManual || !s.ConfirmaReutilizar {
			omitir(MotivoSuspendida)
			return
		}
		est.ciclo = CicloFallo{ConexionID: s.ConexionID}
	}
	if a := est.activa; a != nil {
		if a.clave == s.Clave {
			a.solicitudes = append(a.solicitudes, s)
			a.esperas = append(a.esperas, e)
			a.compartidas = append(a.compartidas, true)
			return
		}
		est.cola = append(est.cola, pendiente{s, e})
		return
	}
	l := &lectura{conexion: s.ConexionID, clave: s.Clave, origen: s.Origen,
		solicitudes: []Solicitud{s}, esperas: []*Espera{e}, compartidas: []bool{false}}
	// Una comprobación ordinaria que coincide con un reintento pendiente lo
	// sustituye y cuenta dentro del ciclo (RF-CRED-04).
	if s.Origen != OrigenManual && est.ciclo.pendiente() {
		l.cuenta = true
		p.sumarPendientes(l, est.ciclo.solicitudes)
	}
	p.iniciar(est, l)
}

// sumarPendientes añade a la lectura las solicitudes del ciclo compatibles
// y elegibles que aún no están.
func (p *Planificador) sumarPendientes(l *lectura, pendientes []Solicitud) {
	for _, s := range pendientes {
		if s.Clave != l.clave || p.op.Elegible(s) != nil {
			continue
		}
		ya := false
		for _, x := range l.solicitudes {
			ya = ya || x.ProyectoID == s.ProyectoID
		}
		if !ya {
			l.solicitudes = append(l.solicitudes, s)
			l.esperas = append(l.esperas, nil)
			l.compartidas = append(l.compartidas, true)
		}
	}
}

func (p *Planificador) iniciar(est *estadoConexion, l *lectura) {
	l.inicio = p.op.Reloj.Ahora()
	l.generacion = est.generacion
	est.activa = l
	p.wg.Go(func() {
		p.op.Iniciada(l.conexion)
		cat, fallo := p.op.Ejecutar(p.ctx, l.conexion, l.clave)
		p.terminar(est, l, cat, fallo)
	})
}

func (p *Planificador) terminar(est *estadoConexion, l *lectura, cat connectors.Catalogo, fallo *connectors.Fallo) {
	p.mu.Lock()
	ahora := p.op.Reloj.Ahora()
	est.activa = nil
	reg := LecturaCatalogo{ID: ids.Nuevo(), ConexionID: l.conexion, Origen: l.origen, Inicio: l.inicio, Fin: ahora}
	for _, s := range l.solicitudes {
		reg.Proyectos = append(reg.Proyectos, s.ProyectoID)
	}
	if p.cerrado {
		reg.Resultado = ResultadoCancelada
		for i, s := range l.solicitudes {
			p.entregar(l.esperas[i], Resultado{ProyectoID: s.ProyectoID, Estado: Descartado, Motivo: MotivoCerrado})
		}
		p.mu.Unlock()
		p.op.Registrar(reg)
		return
	}
	recuperacion := false
	vigente := l.generacion == est.generacion
	if fallo == nil {
		reg.Resultado = ResultadoExito
		for _, parte := range cat.PartesNoLeidas {
			reg.PartesNoLeidas = append(reg.PartesNoLeidas, parte.Parte)
		}
		if vigente {
			recuperacion = est.ciclo.Activo()
			est.ciclo = CicloFallo{ConexionID: l.conexion}
		}
	} else {
		reg.Resultado = ResultadoFallo
		reg.ClaseFallo = fallo.Clase
		if vigente {
			p.actualizarCiclo(est, l, fallo.Clase, ahora)
		}
	}
	reg.Recuperacion = recuperacion
	var avisos []func()
	for i, s := range l.solicitudes {
		r := Resultado{ProyectoID: s.ProyectoID, Compartida: l.compartidas[i], Recuperacion: recuperacion}
		// Se vuelve a comprobar la elegibilidad antes de entregar (RF-ACL-063).
		if p.op.Elegible(s) != nil {
			r.Estado, r.Motivo = Descartado, MotivoNoElegible
		} else {
			r.Estado, r.Catalogo, r.Fallo = Entregado, cat, fallo
		}
		p.anotar(r)
		switch e := l.esperas[i]; {
		case e != nil:
			avisos = append(avisos, func() { e.c <- r })
		case r.Estado == Entregado:
			avisos = append(avisos, func() { p.op.Entregar(s, r) })
		}
	}
	cola := est.cola
	est.cola = nil
	for _, x := range cola {
		p.solicitar(x.s, x.e)
	}
	p.mu.Unlock()
	// Se registra antes de entregar: quien espera ya ve la actividad.
	p.op.Registrar(reg)
	for _, avisar := range avisos {
		avisar()
	}
}

func (p *Planificador) actualizarCiclo(est *estadoConexion, l *lectura, clase connectors.Clase, ahora time.Time) {
	c := &est.ciclo
	pol := connectors.PoliticaDe(clase)
	switch {
	case pol.Suspender:
		*c = CicloFallo{ConexionID: l.conexion, Clase: clase, Suspendido: true}
	case !pol.Reintentar:
		*c = CicloFallo{ConexionID: l.conexion, Clase: clase}
	case l.origen == OrigenManual:
		// Una manual fallida conserva el contador y los horarios (RF-CRED-05)
		// y, sin ciclo, no inicia reintentos automáticos.
		if !c.Activo() || (!c.pendiente() && !c.Agotado) {
			*c = CicloFallo{ConexionID: l.conexion, Clase: clase}
		}
	case l.cuenta && c.pendiente():
		esperas := p.esperas(l.conexion)
		c.Clase = clase
		c.Intentos++
		if c.Intentos < len(esperas) {
			c.Proximo = ahora.Add(esperas[c.Intentos])
		} else {
			c.Proximo, c.Agotado = time.Time{}, true
		}
	default:
		esperas := p.esperas(l.conexion)
		*c = CicloFallo{ConexionID: l.conexion, Clase: clase, solicitudes: append([]Solicitud(nil), l.solicitudes...)}
		if len(esperas) > 0 {
			c.Proximo = ahora.Add(esperas[0])
		} else {
			c.Agotado = true
		}
	}
}

func (p *Planificador) esperas(conexion string) []time.Duration {
	pol := p.op.Politica(conexion)
	if !pol.Activos {
		return nil
	}
	return pol.Esperas
}

// Procesar inicia los reintentos vencidos. La composición lo llama
// periódicamente; las pruebas, tras mover el reloj.
func (p *Planificador) Procesar() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cerrado {
		return
	}
	ahora := p.op.Reloj.Ahora()
	for id, est := range p.conexion {
		c := est.ciclo
		if est.activa != nil || !c.pendiente() || ahora.Before(c.Proximo) {
			continue
		}
		var elegibles []Solicitud
		for _, s := range c.solicitudes {
			if p.op.Elegible(s) == nil {
				elegibles = append(elegibles, s)
			}
		}
		if len(elegibles) == 0 {
			continue // pausa, horario o autorización: se intenta cuando vuelva a ser elegible
		}
		l := &lectura{conexion: id, clave: elegibles[0].Clave, origen: OrigenReintento, cuenta: true}
		p.sumarPendientes(l, elegibles)
		p.iniciar(est, l)
	}
}

// Ciclo devuelve el estado de fallo de una conexión.
func (p *Planificador) Ciclo(conexionID string) CicloFallo {
	p.mu.Lock()
	defer p.mu.Unlock()
	c := p.estado(conexionID).ciclo
	c.solicitudes = nil
	return c
}

// EnCurso indica si hay una lectura activa en la conexión.
func (p *Planificador) EnCurso(conexionID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.estado(conexionID).activa != nil
}

// Entregas devuelve los últimos resultados entregados a un proyecto.
func (p *Planificador) Entregas(proyectoID string) []Resultado {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]Resultado(nil), p.entregas[proyectoID]...)
}

// CredencialesCambiadas levanta la suspensión de una conexión (RF-CRED-02).
func (p *Planificador) CredencialesCambiadas(conexionID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	est := p.estado(conexionID)
	est.generacion++
	if est.ciclo.Suspendido {
		est.ciclo = CicloFallo{ConexionID: conexionID}
	}
}

// DestinoCambiado descarta los reintentos del destino anterior (RF-CONEX-04).
// La suspensión por credenciales se conserva.
func (p *Planificador) DestinoCambiado(conexionID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	est := p.estado(conexionID)
	est.generacion++
	if !est.ciclo.Suspendido {
		est.ciclo = CicloFallo{ConexionID: conexionID}
	}
}

// Olvidar descarta el estado de una conexión borrada.
func (p *Planificador) Olvidar(conexionID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	est := p.estado(conexionID)
	est.generacion++
	est.ciclo = CicloFallo{ConexionID: conexionID}
}

// Suspender restablece una suspensión guardada de una sesión anterior.
func (p *Planificador) Suspender(conexionID string, clase connectors.Clase) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.estado(conexionID).ciclo = CicloFallo{ConexionID: conexionID, Clase: clase, Suspendido: true}
}

// Informar anota el resultado de una comprobación manual hecha fuera de una
// lectura de catálogo («Probar»): un rechazo suspende y un éxito cancela los
// reintentos (RF-CRED-02, RF-CRED-05).
func (p *Planificador) Informar(conexionID string, fallo *connectors.Fallo) {
	p.mu.Lock()
	defer p.mu.Unlock()
	est := p.estado(conexionID)
	switch {
	case fallo == nil:
		est.ciclo = CicloFallo{ConexionID: conexionID}
	case connectors.PoliticaDe(fallo.Clase).Suspender:
		est.ciclo = CicloFallo{ConexionID: conexionID, Clase: fallo.Clase, Suspendido: true}
	}
}

// Esperar espera a que terminen las lecturas en curso.
func (p *Planificador) Esperar() { p.wg.Wait() }

// Cerrar cancela las lecturas en curso, descarta sus resultados y detiene
// los reintentos (RF-CRED-01, CA-CRED-04). Es idempotente.
func (p *Planificador) Cerrar() {
	p.mu.Lock()
	p.cerrado = true
	for _, est := range p.conexion {
		for _, x := range est.cola {
			p.entregar(x.e, Resultado{ProyectoID: x.s.ProyectoID, Estado: Omitida, Motivo: MotivoCerrado})
		}
		est.cola = nil
		est.ciclo.Proximo = time.Time{}
	}
	p.mu.Unlock()
	p.cancelar()
	p.wg.Wait()
}
