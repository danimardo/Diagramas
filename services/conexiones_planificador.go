package services

import (
	"context"
	"errors"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/connections"
	"diagramas/internal/connectors"
	"diagramas/internal/scheduling"
	"diagramas/internal/validation"
)

// CodigoCredencialesSuspendidas: el servidor rechazó las credenciales y no se
// reenvían hasta que la persona dé otras o las vuelva a escribir
// (RF-CRED-02).
const CodigoCredencialesSuspendidas = "CON-CREDENCIALES-SUSPENDIDAS" //nolint:gosec // código de error, no una credencial

// planificador devuelve el único dueño de las lecturas de catálogo (013
// research R-007); lo crea en el primer uso. No lee nada por sí solo.
func (dc *DependenciasConexiones) planificador(d *Dependencias) *scheduling.Planificador {
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if dc.plan != nil {
		return dc.plan
	}
	elegible := ElegibleConexiones(d)
	registrar := RegistrarConexiones(d)
	dc.plan = scheduling.Nuevo(scheduling.Opciones{
		Reloj:    dc.Reloj,
		Ejecutar: EjecutorConexiones(d),
		Elegible: func(s scheduling.Solicitud) error { return elegibleEnPlan(d, elegible, s) },
		Politica: func(id string) scheduling.PoliticaReintentos { return politicaDe(dc, id) },
		Registrar: func(l scheduling.LecturaCatalogo) {
			dc.anotarSuspension(l.ConexionID)
			registrar(l)
		},
		Iniciada: func(id string) {
			dc.emitirEstado(d.Emisor, ConexionEstadoEventoDTO{ConexionID: id})
		},
		Entregar: func(s scheduling.Solicitud, r scheduling.Resultado) {
			if d.Ingenieria != nil {
				d.Ingenieria.entregarReintento(s, r)
			}
		},
	})
	// Una suspensión sobrevive al cierre: la contraseña guardada en el
	// llavero no se reenvía sola al reabrir.
	if s, err := dc.Biblioteca.Suspensiones(); err == nil {
		for id, clase := range s {
			dc.plan.Suspender(id, clase)
		}
	}
	return dc.plan
}

// repeticionAviso es el intervalo mínimo de programación (RF-059b): cada
// turno avisa una vez y un reintento en espera no repite el aviso.
const repeticionAviso = scheduling.IntervaloMinimo

func (dc *DependenciasConexiones) avisar(em Emisor, a ConexionAvisoEventoDTO) {
	reloj := dc.Reloj
	if reloj == nil {
		reloj = clock.Sistema()
	}
	ahora := reloj.Ahora()
	dc.mu.Lock()
	defer dc.mu.Unlock()
	if t, ok := dc.avisados[a]; ok && ahora.Sub(t) < repeticionAviso {
		return
	}
	if dc.avisados == nil {
		dc.avisados = map[ConexionAvisoEventoDTO]time.Time{}
	}
	dc.avisados[a] = ahora
	em.Emitir(EventoConexionAviso, a)
}

// anotarSuspension guarda o retira la suspensión según el estado actual.
func (dc *DependenciasConexiones) anotarSuspension(conexionID string) {
	dc.mu.Lock()
	p := dc.plan
	dc.mu.Unlock()
	if p == nil {
		return
	}
	c := p.Ciclo(conexionID)
	clase := connectors.Clase("")
	if c.Suspendido {
		clase = c.Clase
	}
	_ = dc.Biblioteca.GuardarSuspension(conexionID, clase) // en memoria sigue suspendida
}

// completarEstado añade el ciclo de fallo y la lectura en curso.
func (dc *DependenciasConexiones) completarEstado(p *scheduling.Planificador, e *ConexionEstadoEventoDTO) {
	c := p.Ciclo(e.ConexionID)
	e.EnCurso = p.EnCurso(e.ConexionID)
	if !c.Activo() {
		return
	}
	e.ClaseFallo, e.Suspendida = string(c.Clase), c.Suspendido
	if e.EnCurso || c.Proximo.IsZero() {
		return
	}
	e.Intento, e.Intentos = c.Intentos+1, len(politicaDe(dc, e.ConexionID).Esperas)
	e.Proximo = c.Proximo.UTC().Format(time.RFC3339)
}

func (dc *DependenciasConexiones) emitirEstado(em Emisor, e ConexionEstadoEventoDTO) {
	if em == nil {
		return
	}
	dc.mu.Lock()
	p := dc.plan
	dc.mu.Unlock()
	if p != nil {
		dc.completarEstado(p, &e)
	}
	em.Emitir(EventoConexionEstado, e)
}

// elegibleEnPlan añade a la autorización y las credenciales las condiciones
// de una lectura en curso: mismo destino (RF-CONEX-04) y, para las
// automáticas, proyecto abierto, sin pausa y en horario (RF-CRED-01).
func elegibleEnPlan(d *Dependencias, elegible func(scheduling.Solicitud) error, s scheduling.Solicitud) error {
	dc, err := conexionesDe(d)
	if err != nil {
		return err
	}
	if c, ok := dc.Biblioteca.Conexion(s.ConexionID); ok && s.Clave != connections.HuellaDestino(c) {
		return validation.Nuevo(connections.CodigoDestinoCambiado, nil)
	}
	if err := elegible(s); err != nil {
		return err
	}
	if s.Origen != scheduling.OrigenManual && d.Ingenieria != nil &&
		!d.Ingenieria.programador().PermiteReintento(s.ConexionID, s.ProyectoID) {
		return validation.Nuevo(connections.CodigoSinAutorizacion, map[string]string{"motivo": "horario"})
	}
	return nil
}

// politicaDe aplica los reintentos de la conexión (RF-CRED-03); sin
// configurar, los de 1, 5 y 15 minutos.
func politicaDe(dc *DependenciasConexiones, id string) scheduling.PoliticaReintentos {
	c, ok := dc.Biblioteca.Conexion(id)
	r := c.Reintentos
	if !ok || (!r.Activos && r.Numero == 0 && len(r.Esperas) == 0) {
		return scheduling.PoliticaPorDefecto()
	}
	return scheduling.PoliticaReintentos{Activos: r.Activos, Esperas: r.Esperas}
}

// leerCatalogo pide al planificador una lectura y espera su resultado. Antes
// comprueba la elegibilidad y las credenciales para devolver su código.
func leerCatalogo(ctx context.Context, d *Dependencias, proyectoID, conexionID string, origen scheduling.Origen) (connectors.Catalogo, error) {
	var vacio connectors.Catalogo
	dc, err := conexionesDe(d)
	if err != nil {
		return vacio, err
	}
	p := dc.planificador(d) //nolint:contextcheck // el registro de actividad no depende del contexto del llamante
	c, ok := dc.Biblioteca.Conexion(conexionID)
	if !ok {
		return vacio, validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	if _, ok := dc.conector(c.Motor); !ok {
		return vacio, validation.Nuevo(connections.CodigoNoValida, map[string]string{"campo": "motor"})
	}
	if p.Ciclo(conexionID).Suspendido {
		return vacio, validation.Nuevo(CodigoCredencialesSuspendidas, nil)
	}
	s := scheduling.Solicitud{ConexionID: conexionID, ProyectoID: proyectoID, Origen: origen, Clave: connections.HuellaDestino(c)}
	if err = elegibleEnPlan(d, ElegibleConexiones(d), s); err != nil {
		return vacio, err
	}
	po := connections.OrigenManual
	if origen != scheduling.OrigenManual {
		po = connections.OrigenAutomatico
	}
	secreto, err := dc.Credenciales.Obtener(c, po)
	if err != nil {
		return vacio, frontera(err)
	}
	secreto.Borrar()
	select {
	case r := <-p.Solicitar(s).Resultado():
		switch {
		case r.Estado == scheduling.Entregado && r.Fallo != nil:
			return vacio, falloFrontera(r.Fallo)
		case r.Estado == scheduling.Entregado:
			return r.Catalogo, nil
		case r.Motivo == scheduling.MotivoSuspendida:
			return vacio, validation.Nuevo(CodigoCredencialesSuspendidas, nil)
		case r.Motivo == scheduling.MotivoNoElegible:
			if e := elegibleEnPlan(d, ElegibleConexiones(d), s); e != nil {
				return vacio, e
			}
		}
		return vacio, validation.Nuevo(CodigoConexionInterno, nil)
	case <-ctx.Done():
		return vacio, validation.Nuevo(CodigoConexionInterno, nil)
	}
}

const cadaProcesar = 5 * time.Second

// CicloReintentos inicia los reintentos vencidos hasta que ctx termina. La
// composición lo arranca; sin lecturas fallidas no hace nada.
func CicloReintentos(ctx context.Context, d *Dependencias) {
	t := time.NewTicker(cadaProcesar)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			ProcesarReintentos(d) //nolint:contextcheck // la lectura usa el contexto del planificador
		}
	}
}

// ProcesarReintentos inicia los reintentos vencidos.
func ProcesarReintentos(d *Dependencias) {
	if dc, err := conexionesDe(d); err == nil {
		dc.planificador(d).Procesar()
	}
}

// CerrarLecturas cancela las lecturas en curso y detiene los reintentos
// (RF-CRED-01, CA-CRED-04).
func CerrarLecturas(d *Dependencias) {
	if dc, err := conexionesDe(d); err == nil {
		dc.planificador(d).Cerrar()
	}
}

// esCodigo indica si el error de frontera tiene ese código.
func esCodigo(err error, codigo string) bool {
	v, ok := errors.AsType[*validation.Error](err)
	return ok && v.Codigo == codigo
}
