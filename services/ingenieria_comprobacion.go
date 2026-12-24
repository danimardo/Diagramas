package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"diagramas/internal/connections"
	"diagramas/internal/notices"
	"diagramas/internal/reverse"
	"diagramas/internal/scheduling"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// Eventos de 014 (contracts/servicios.md).
const (
	EventoAvisosCambio       = "avisos:cambio"
	EventoComprobacionEstado = "comprobacion:estado"
)

// ComprobacionEstadoDTO es el evento comprobacion:estado.
type ComprobacionEstadoDTO struct {
	ProyectoID string `json:"proyectoId"`
	ConexionID string `json:"conexionId"`
	Estado     string `json:"estado"`
	Origen     string `json:"origen,omitempty"`
	Codigo     string `json:"codigo,omitempty"`
}

// ContadoresAvisosDTO es el evento avisos:cambio: contadores por proyecto.
type ContadoresAvisosDTO struct {
	Proyectos map[string]ContadorProyectoDTO `json:"proyectos"`
}

// ContadorProyectoDTO son los avisos pendientes de un proyecto.
type ContadorProyectoDTO struct {
	Pendientes     int            `json:"pendientes"`
	PorImportancia map[string]int `json:"porImportancia"`
}

// ProyectosAbiertos devuelve los identificadores de los proyectos abiertos.
func (n *Nucleo) ProyectosAbiertos() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	r := make([]string, 0, len(n.proyectos))
	for id := range n.proyectos {
		r = append(r, id)
	}
	slices.Sort(r)
	return r
}

func programacionDe(x ProgramarDTO) scheduling.Programacion {
	p := scheduling.Programacion{ConexionID: x.ConexionID, ProyectoID: x.ProyectoID, Intervalo: time.Duration(x.IntervaloMinutos) * time.Minute,
		Zona: x.Zona, AlAbrir: x.AlAbrir, Produccion: x.Produccion}
	for _, c := range x.Citas {
		p.Citas = append(p.Citas, scheduling.Cita{Dia: time.Weekday(c.Dia), Hora: c.Hora})
	}
	for _, v := range x.Ventanas {
		w := scheduling.Ventana{Desde: v.Desde, Hasta: v.Hasta}
		for _, d := range v.Dias {
			w.Dias = append(w.Dias, time.Weekday(d))
		}
		p.Ventanas = append(p.Ventanas, w)
	}
	return p
}

func (di *DependenciasIngenieria) estado(proyecto, conexion string) ProgramacionEstadoDTO {
	pr := di.programador()
	e := pr.Estado(conexion, proyecto)
	r := ProgramacionEstadoDTO{Pausada: e.Pausada, DetenidaPorZona: e.DetenidaPorZona, Proximas: []ProximaDTO{}}
	if ps, err := pr.Proximas(conexion, proyecto, proximasPorDefecto); err == nil {
		for _, p := range ps {
			r.Proximas = append(r.Proximas, ProximaDTO{Instante: p.Instante.Format(time.RFC3339), Local: p.Local, ZonaLocal: p.ZonaLocal, ZonaConexion: p.ZonaConexion})
		}
	}
	return r
}

// ResultadoComprobacion resume una comprobación.
type ResultadoComprobacion struct {
	Nuevos      int
	Repetidos   int
	Silenciados int
	Resueltos   int
	NoLeidas    []string
}

func codigoErrorInversa(err error) string {
	if err == nil {
		return ""
	}
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return CodigoConexionInterno
}

// Comprobar lee la conexión de un proyecto, la compara con sus importaciones
// y registra los avisos. Una parte no leída nunca resuelve avisos ni crea
// bajas (RF-ACL-064). Emite comprobacion:estado y avisos:cambio.
func (di *DependenciasIngenieria) Comprobar(ctx context.Context, proyecto, conexion string, origen scheduling.Origen) (ResultadoComprobacion, error) {
	di.emitir(EventoComprobacionEstado, ComprobacionEstadoDTO{ProyectoID: proyecto, ConexionID: conexion, Estado: "ejecutando", Origen: string(origen)})
	r, err := di.comprobar(ConOrigenLectura(ctx, origen), proyecto, conexion)
	di.cerrarComprobacion(ctx, proyecto, conexion, origen, r, err)
	switch {
	case origen == scheduling.OrigenManual:
		// La manual no consume el turno programado (RF-CRED-05).
	case esCodigo(err, connections.CodigoSinAutorizacion):
		// No era elegible (pausa, horario o autorización): sigue pendiente.
		di.programador().Omitida(conexion, proyecto)
	default:
		// El turno se consume también si falla: los reintentos son del
		// planificador de 013 y una credencial rechazada no se reenvía.
		di.programador().Ejecutada(conexion, proyecto)
	}
	return r, err
}

func (di *DependenciasIngenieria) cerrarComprobacion(ctx context.Context, proyecto, conexion string, origen scheduling.Origen, r ResultadoComprobacion, err error) {
	estado := "ok"
	if err != nil {
		estado = "fallo"
	} else if len(r.NoLeidas) > 0 {
		estado = "parcial"
	}
	di.emitir(EventoComprobacionEstado, ComprobacionEstadoDTO{ProyectoID: proyecto, ConexionID: conexion, Estado: estado, Origen: string(origen), Codigo: codigoErrorInversa(err)})
	if err == nil {
		_ = di.guardarUltima(ctx, proyecto, conexion)
		di.emitirContadores()
	}
}

// entregarReintento compara con la lectura de un reintento del planificador,
// sin volver a leer y sin desplazar el turno ordinario (RF-CRED-04).
func (di *DependenciasIngenieria) entregarReintento(s scheduling.Solicitud, x scheduling.Resultado) {
	ctx := context.Background()
	var r ResultadoComprobacion
	var err error
	if x.Fallo != nil {
		err = falloFrontera(x.Fallo)
	} else {
		r, err = di.comparar(ctx, s.ProyectoID, s.ConexionID, di.propios(s.ProyectoID, s.ConexionID), reverse.DesdeCatalogo(x.Catalogo, reverse.Ampliacion{}))
	}
	di.cerrarComprobacion(ctx, s.ProyectoID, s.ConexionID, scheduling.OrigenReintento, r, err)
}

func (di *DependenciasIngenieria) propios(proyecto, conexion string) []reverse.Registro {
	var propios []reverse.Registro
	for _, g := range di.registrosDe(proyecto) {
		if g.ConexionID == conexion {
			propios = append(propios, g)
		}
	}
	return propios
}

func (di *DependenciasIngenieria) comprobar(ctx context.Context, proyecto, conexion string) (ResultadoComprobacion, error) {
	propios := di.propios(proyecto, conexion)
	if len(propios) == 0 {
		return ResultadoComprobacion{}, nil
	}
	f, err := di.Leer(ctx, proyecto, conexion)
	if err != nil {
		return ResultadoComprobacion{}, err
	}
	return di.comparar(ctx, proyecto, conexion, propios, f)
}

func (di *DependenciasIngenieria) comparar(ctx context.Context, proyecto, conexion string, propios []reverse.Registro, f reverse.Fuente) (ResultadoComprobacion, error) {
	var r ResultadoComprobacion
	if len(propios) == 0 {
		return r, nil
	}
	f.Normalizar()
	vigentes := map[string]bool{}
	var noLeidas []string
	for _, reg := range propios {
		c, errC := reverse.Comparar(reg.Importacion, f)
		if errC != nil {
			return r, errC
		}
		noLeidas = append(noLeidas, c.NoLeidas...)
		for _, d := range c.Diferencias {
			det := deteccionDe(proyecto, conexion, d, reg.Importacion, len(f.NoLeidas) > 0)
			res, errR := di.Avisos.Registrar(ctx, det)
			if errR != nil {
				return r, errR
			}
			vigentes[det.Huella()] = true
			switch res.Estado {
			case notices.Nuevo:
				r.Nuevos++
				di.notificar(res.Aviso)
			case notices.Repetido:
				r.Repetidos++
			case notices.Silenciado:
				r.Silenciados++
			}
		}
	}
	slices.Sort(noLeidas)
	r.NoLeidas = slices.Compact(noLeidas)
	cubierto := func(objeto string) bool {
		for _, n := range r.NoLeidas {
			if n == objeto || (strings.HasPrefix(n, "esquema:") && strings.Contains(objeto, ":"+strings.TrimPrefix(n, "esquema:")+".")) {
				return true
			}
		}
		return false
	}
	n, err := di.Avisos.Conciliar(ctx, proyecto, conexion, vigentes, cubierto)
	if err != nil {
		return r, err
	}
	r.Resueltos = n
	_, _ = di.Avisos.Limpiar(ctx)
	return r, nil
}

func (di *DependenciasIngenieria) notificar(a notices.Aviso) {
	// Qué importancias se notifican lo decide el notificador (ajustes).
	if di.Notificador == nil {
		return
	}
	_ = di.Notificador.Notificar(notices.Notificacion{ID: a.ID, ProyectoID: a.ProyectoID, Importancia: a.Importancia, Tipo: a.Tipo, ElementoTipo: a.ElementoTipo})
}

// deteccionDe convierte una diferencia en una detección de avisos. Los
// dependientes salen de las dependencias y el linaje de la importación.
func deteccionDe(proyecto, conexion string, d diff.Diferencia, imp reverse.Importacion, incompleta bool) notices.Deteccion {
	tabla := d.Padre
	if tabla == "" {
		tabla = d.Objeto
	}
	det := notices.Deteccion{ProyectoID: proyecto, ConexionID: conexion, Objeto: d.Objeto, Tabla: tabla, Esquema: d.Esquema, ElementoTipo: d.ElementoTipo,
		Tipo: string(d.Tipo), Aspecto: d.Aspecto, Antes: d.ValorAntes, Despues: d.ValorDespues, DependenciasDesconocidas: incompleta}
	if d.Despues != nil {
		det.Nula = d.Despues.Propiedades["nula"] == "true"
		det.Unico = d.Despues.Propiedades["unico"] == "true"
	}
	dependientes := map[string]bool{}
	for _, x := range imp.Dependencias {
		if x.Destino == tabla && x.Origen != tabla {
			dependientes[x.Origen] = true
		}
	}
	for _, l := range imp.Linaje {
		if l.Origen == tabla || l.Origen == d.Objeto {
			dependientes[l.Destino] = true
		}
	}
	det.Dependientes = len(dependientes)
	return det
}

func (di *DependenciasIngenieria) contadores() ContadoresAvisosDTO {
	r := ContadoresAvisosDTO{Proyectos: map[string]ContadorProyectoDTO{}}
	for p, c := range di.Avisos.Contadores() {
		por := map[string]int{}
		for k, v := range c.PorImportancia {
			por[string(k)] = v
		}
		r.Proyectos[p] = ContadorProyectoDTO{Pendientes: c.Pendientes, PorImportancia: por}
	}
	return r
}

func (di *DependenciasIngenieria) emitirContadores() { di.emitir(EventoAvisosCambio, di.contadores()) }

// ---- Persistencia de la programación ----

const prefijoProg = "programacion:"

func (di *DependenciasIngenieria) guardarProgramacion(ctx context.Context, p scheduling.Programacion) error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return di.Almacen.GuardarAjuste(ctx, prefijoProg+p.ProyectoID+"\x00"+p.ConexionID, string(b))
}

func (di *DependenciasIngenieria) guardarUltima(ctx context.Context, proyecto, conexion string) error {
	return di.Almacen.GuardarAjuste(ctx, "ultima:"+proyecto+"\x00"+conexion, di.ahora().UTC().Format(time.RFC3339Nano))
}

func (di *DependenciasIngenieria) ultimaEjecucion(proyecto, conexion string) time.Time {
	v, ok := di.Almacen.Ajuste("ultima:" + proyecto + "\x00" + conexion)
	if !ok {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339Nano, v)
	return t
}

// Restaurar vuelve a registrar las programaciones guardadas. La composición
// lo llama al arrancar; lo vencido durante el cierre queda como una sola
// comprobación pendiente por conexión (RF-059c).
func (di *DependenciasIngenieria) Restaurar() error {
	for _, valor := range di.Almacen.Ajustes(prefijoProg) {
		var p scheduling.Programacion
		if json.Unmarshal([]byte(valor), &p) != nil {
			continue
		}
		if err := di.programador().Registrar(p, di.ultimaEjecucion(p.ProyectoID, p.ConexionID)); err != nil {
			return err
		}
	}
	return nil
}

// recordar entrega los recordatorios vencidos (RF-059h).
func (di *DependenciasIngenieria) recordar(ctx context.Context) {
	for _, a := range di.Avisos.Recordatorios(ctx) {
		di.notificar(a)
	}
}

// Ciclo atiende la programación hasta que ctx termina: cada paso pide al
// Programador lo que toca para los proyectos abiertos y ejecuta las
// comprobaciones una a una. abiertos devuelve los proyectos abiertos.
func (di *DependenciasIngenieria) Ciclo(ctx context.Context, cada time.Duration, abiertos func() []string) {
	antes := map[string]bool{}
	t := time.NewTicker(cada)
	defer t.Stop()
	for {
		ahora := map[string]bool{}
		var disparos []scheduling.Disparo
		for _, id := range abiertos() {
			ahora[id] = true
			if !antes[id] {
				disparos = append(disparos, di.programador().ProyectoAbierto(id)...)
			}
		}
		for id := range antes {
			if !ahora[id] {
				di.programador().ProyectoCerrado(id)
			}
		}
		antes = ahora
		disparos = append(disparos, di.programador().Tick()...)
		for _, d := range disparos {
			if ctx.Err() != nil {
				return
			}
			_, _ = di.Comprobar(ctx, d.ProyectoID, d.ConexionID, d.Origen)
		}
		di.recordar(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
