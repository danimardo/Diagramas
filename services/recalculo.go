package services

import (
	"context"
	"encoding/json"
	"maps"
	"strconv"
	"time"

	"diagramas/internal/migrations"
	"diagramas/internal/notices"
	"diagramas/internal/policy"
	"diagramas/internal/schema/diff"
	"diagramas/internal/trust"
	"diagramas/internal/validation"
)

// CodigoMigOrigenCambiado: un origen cambió y las operaciones no se pudieron
// volver a calcular; hay que comparar otra vez.
const CodigoMigOrigenCambiado = "MIG-ORIGEN-CAMBIADO"

// Estados de EventoSimulacionProgreso.
const (
	simEnCurso    = "en-curso"
	simLenta      = "lenta" // un recálculo automático superó el umbral (RF-063q)
	simCompletada = "completada"
	simCancelada  = "cancelada"
)

// Origen de un ajuste de recálculo (RF-018a): la excepción del proyecto, el
// ajuste general de la persona en el equipo o el valor del producto.
const (
	OrigenAjusteProyecto       = "proyecto"
	OrigenAjusteGeneral        = "general"
	OrigenAjustePredeterminado = "predeterminado"
)

// ajustesRecalculo son las preferencias efectivas de un proyecto: la excepción
// local prevalece sobre el ajuste general y este sobre el valor del producto.
type ajustesRecalculo struct {
	Preferencia  string // "", automatico o manual
	Umbral       int
	Limites      migrations.Limites
	OrigenModo   string
	OrigenUmbral string
}

// ajustes combina el ajuste general (RF-018a) con las excepciones locales del
// proyecto. Ninguno viaja con el proyecto: viven en la base interna de la
// persona y del equipo.
func (s *MigracionesService) ajustes(proyectoID string) ajustesRecalculo {
	r := ajustesRecalculo{Umbral: migrations.UmbralPorDefecto, Limites: migrations.LimitesPorDefecto(),
		OrigenModo: OrigenAjustePredeterminado, OrigenUmbral: OrigenAjustePredeterminado}
	if s.n != nil && s.n.op.Preferencias != nil {
		if g, err := s.n.op.Preferencias.Obtener(); err == nil {
			switch g.RecalculoModo {
			case migrations.PreferenciaAuto, migrations.PreferenciaManual:
				r.Preferencia, r.OrigenModo = g.RecalculoModo, OrigenAjusteGeneral
			}
			if n, errN := strconv.Atoi(g.RecalculoUmbral); errN == nil && migrations.UmbralValido(n) && n != migrations.UmbralPorDefecto {
				r.Umbral, r.OrigenUmbral = n, OrigenAjusteGeneral
			}
		}
	}
	if s.n == nil || s.n.op.Base == nil {
		return r
	}
	ex, err := trust.NuevasPreferencias(s.n.op.Base).Excepciones(context.Background(), proyectoID)
	if err != nil {
		return r
	}
	if m := ex[trust.ClaveModoRecalculo]; m != "" {
		r.Preferencia, r.OrigenModo = m, OrigenAjusteProyecto
	}
	if ms, errN := strconv.Atoi(ex[trust.ClaveUmbralDuracion]); errN == nil && migrations.UmbralValido(ms/1000) {
		r.Umbral, r.OrigenUmbral = ms/1000, OrigenAjusteProyecto
	}
	if tablas, errN := strconv.Atoi(ex[trust.ClaveUmbralTamano]); errN == nil {
		r.Limites = migrations.LimitesPara(tablas)
	}
	return r
}

func (s *MigracionesService) quitarAjuste(proyectoID, clave string) error {
	return trust.NuevasPreferencias(s.n.op.Base).Quitar(context.Background(), proyectoID, clave)
}

func (s *MigracionesService) fijarAjuste(proyectoID, clave, valor string) error {
	return trust.NuevasPreferencias(s.n.op.Base).Fijar(context.Background(), proyectoID, clave, valor)
}

func (m *migracionViva) decision(a ajustesRecalculo) migrations.Decision {
	res := m.Inicial.Resumir()
	tam := migrations.Tamano{Tablas: res.Tablas, Columnas: res.Columnas, Relaciones: res.Relaciones,
		Operaciones: len(migrations.Seleccionar(m.Operaciones, m.Autorizacion).Incluidas()), Profundidad: migrations.Profundidad(m.Operaciones)}
	return migrations.DecidirRecalculo(tam, a.Limites, a.Preferencia)
}

// desfasada indica que las operaciones no corresponden a los orígenes: ni una
// simulación nueva las haría vigentes.
func (m *migracionViva) desfasada() bool { return m.OperacionesAnteriores || m.InstantaneaAnterior }

// recalcularSiProcede lanza el recálculo automático de una simulación que
// perdió la vigencia (RF-063o). No repite el que la persona canceló. Requiere
// m.mu tomado.
func (s *MigracionesService) recalcularSiProcede(dm *DependenciasMigraciones, m *migracionViva) {
	if m.Ultima == nil || m.desfasada() || m.SimulacionDescartada || m.decision(s.ajustes(m.ProyectoID)).Modo != migrations.ModoAutomatico {
		return
	}
	_, _, _, huella, err := s.analisis(dm, m)
	if err != nil || huella == m.Ultima.Huella || huella == m.huellaCancelada || (m.tarea != "" && huella == m.huellaTarea) {
		return
	}
	_, _ = s.lanzar(dm, m, true) // si no se puede ordenar, la simulación manual da el motivo
}

// lanzar inicia la simulación en segundo plano y sustituye a la que hubiera
// en curso para la misma migración. Requiere m.mu tomado.
func (s *MigracionesService) lanzar(dm *DependenciasMigraciones, m *migracionViva, automatica bool) (string, error) {
	if m.desfasada() {
		return "", validation.Nuevo(CodigoMigOrigenCambiado, nil)
	}
	sel, _, _, huella, err := s.analisis(dm, m)
	if err != nil {
		return "", err
	}
	ord, err := migrations.Ordenar(sel.Incluidas())
	if err != nil {
		return "", err
	}
	// El recálculo automático también es una simulación en curso (016 T041).
	fin, err := s.n.iniciarTrabajo(policy.OpMigrar)
	if err != nil {
		return "", err
	}
	tarea := nuevoIDMig("sim")
	ctx, cancelar := context.WithCancel(context.Background())
	hecho := make(chan struct{})
	dm.mu.Lock()
	if anterior := dm.tareas[m.tarea]; anterior != nil {
		anterior()
	}
	dm.tareas[tarea], dm.esperas[tarea] = cancelar, hecho
	dm.mu.Unlock()
	m.tarea, m.huellaTarea, m.huellaCancelada = tarea, huella, ""
	emitir := func(estado string, p float64) {
		dm.emitir(EventoSimulacionProgreso, SimulacionProgresoEventoDTO{TareaID: tarea, MigracionID: m.ID, Estado: estado, Progreso: p})
	}
	emitir(simEnCurso, 0)
	inicial := m.Inicial
	parar := func() bool { return true }
	if automatica {
		// Alcanzar el umbral no basta: se avisa al superarlo.
		parar = dm.temporizador(time.Duration(s.ajustes(m.ProyectoID).Umbral)*time.Second+time.Millisecond, func() { emitir(simLenta, 0) })
	}
	medir := dm.cronometro()
	go func() {
		defer close(hecho)
		defer cancelar()
		defer fin()
		if dm.Pausa != nil {
			dm.Pausa()
		}
		res, errS := migrations.Simular(ctx, inicial, ord.Principal)
		parar()
		m.mu.Lock()
		dm.mu.Lock()
		delete(dm.tareas, tarea)
		dm.mu.Unlock()
		if m.tarea == tarea {
			m.tarea = ""
		}
		if errS != nil || ctx.Err() != nil {
			if m.tarea == "" {
				m.huellaCancelada = huella
			}
			m.mu.Unlock()
			emitir(simCancelada, 0)
			return
		}
		res.Modelo = migrations.Modelo{}
		m.previa = medir()
		m.Ultima = &simulacionGuardada{Huella: huella, Resultado: res, CompletadaEn: dm.ahora()}
		m.SimulacionDescartada = false
		_ = s.guardar(m)
		m.mu.Unlock()
		emitir(simCompletada, 1)
	}()
	return tarea, nil
}

func (d *DependenciasMigraciones) temporizador(t time.Duration, f func()) func() bool {
	if d.Temporizador != nil {
		return d.Temporizador(t, f)
	}
	return time.AfterFunc(t, f).Stop
}

func (d *DependenciasMigraciones) cronometro() func() time.Duration {
	if d.Cronometro != nil {
		return d.Cronometro()
	}
	inicio := time.Now()
	return func() time.Duration { return time.Since(inicio) }
}

func mismoModelo(a, b migrations.Modelo) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}

// refrescar contrasta la migración con sus orígenes (RF-063l). Si cambió un
// documento, compara otra vez y rehace las operaciones; si no puede, la
// migración queda desfasada. No abre conexiones: del catálogo solo consulta
// los cambios que ya detectó 014 (RF-128). Requiere m.mu tomado.
func (s *MigracionesService) refrescar(dm *DependenciasMigraciones, m *migracionViva) {
	ctx := context.Background()
	if s.catalogoCambiado(m) {
		m.InstantaneaAnterior = true
	}
	origen, err := dm.Origen(ctx, m.ProyectoID, m.OrigenRef)
	if err != nil {
		return // sin el modelo a la vista se conserva lo guardado
	}
	destinoLeible := m.DestinoRef.Tipo != "conexion"
	var destino OrigenLeido
	if destinoLeible {
		if destino, err = dm.Origen(ctx, m.ProyectoID, m.DestinoRef); err != nil {
			return
		}
	}
	// Las migraciones guardadas antes no tienen huella: se compara el modelo.
	sinCambios := func(i diff.Instantanea, huella string, guardado migrations.Modelo) bool {
		if huella != "" {
			return huellaInstantanea(i) == huella
		}
		return mismoModelo(migrations.ModeloDesde(i), guardado)
	}
	igual := sinCambios(origen.Instantanea, m.HuellaOrigen, m.Objetivo) && (!destinoLeible || sinCambios(destino.Instantanea, m.HuellaDestino, m.Inicial))
	if igual && !m.OperacionesAnteriores {
		return
	}
	m.OperacionesAnteriores = true
	dm.mu.Lock()
	c := dm.comparaciones[m.ComparacionID]
	if c == nil && destinoLeible {
		c = &comparacionViva{ID: m.ComparacionID, ProyectoID: m.ProyectoID, OrigenRef: m.OrigenRef, DestinoRef: m.DestinoRef,
			Confirmados: map[string]bool{}, Vinculos: maps.Clone(m.Vinculos), Creada: dm.ahora()}
		if c.Vinculos == nil {
			c.Vinculos = map[string]string{}
		}
		for _, id := range m.Correspondencias {
			c.Confirmados[id] = true
		}
		dm.comparaciones[c.ID] = c
	}
	if c == nil || c.ModoTres {
		dm.mu.Unlock()
		return
	}
	c.Origen, c.CrudoOrigen = origen, origen.Instantanea
	if destinoLeible {
		c.Destino, c.CrudoDestino = destino, destino.Instantanea
	}
	c.recalcular()
	dm.mu.Unlock()
	m.OperacionesAnteriores = s.reconstruir(dm, m, c) != nil
}

// catalogoCambiado indica si 014 detectó cambios en el catálogo de destino
// después de la instantánea usada.
func (s *MigracionesService) catalogoCambiado(m *migracionViva) bool {
	if m.DestinoRef.Tipo != "conexion" {
		return false
	}
	di, err := ingenieriaDe(s.d)
	if err != nil {
		return false
	}
	for _, a := range di.Avisos.Listar(notices.Filtro{Proyecto: m.ProyectoID, ConexionID: m.DestinoRef.ConexionID}) {
		if a.Primera.After(m.Instantanea) {
			return true
		}
	}
	return false
}
