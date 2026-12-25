package services

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/migrations"
	"diagramas/internal/policy"
	"diagramas/internal/recovery"
	"diagramas/internal/trust"
	"diagramas/internal/validation"
)

const carpetaMigraciones = "migraciones"

// ---- DTO ----

// PrepararDTO prepara una migración a partir de una comparación.
type PrepararDTO struct {
	ProyectoID    string `json:"proyectoId"`
	ComparacionID string `json:"comparacionId"`
	Motor         string `json:"motor"`
	Version       string `json:"version"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *PrepararDTO) UnmarshalJSON(d []byte) error {
	type alias PrepararDTO
	a, err := decodificar[alias](d, topeRef)
	*x = PrepararDTO(a)
	return err
}

// RefMigracionDTO identifica una migración del proyecto.
type RefMigracionDTO struct {
	ProyectoID  string `json:"proyectoId"`
	MigracionID string `json:"migracionId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefMigracionDTO) UnmarshalJSON(d []byte) error {
	type alias RefMigracionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefMigracionDTO(a)
	return err
}

// ConfigurarDTO cambia la configuración de una migración. Los campos con
// puntero solo cambian si vienen; las listas son por operación: nada se
// autoriza en bloque.
type ConfigurarDTO struct {
	ProyectoID      string  `json:"proyectoId"`
	MigracionID     string  `json:"migracionId"`
	Motor           *string `json:"motor,omitempty"`
	Version         *string `json:"version,omitempty"`
	Estrategia      *string `json:"estrategia,omitempty"` // global, bloques o ninguna; vacía vuelve a la recomendada
	Modalidad       *string `json:"modalidad,omitempty"`
	RecalculoManual *bool   `json:"recalculoManual,omitempty"`
	UmbralSegundos  *int    `json:"umbralSegundos,omitempty"` // 3, 5, 10, 15, 30 o 60
	// RestablecerModo y RestablecerUmbral quitan la excepción del proyecto y
	// vuelven al ajuste general (RF-018a).
	RestablecerModo   bool     `json:"restablecerModo,omitempty"`
	RestablecerUmbral bool     `json:"restablecerUmbral,omitempty"`
	Excluir           []string `json:"excluir,omitempty"`
	Incluir           []string `json:"incluir,omitempty"`
	Autorizar         []string `json:"autorizar,omitempty"`
	Revocar           []string `json:"revocar,omitempty"`
	ConfirmarRevision []string `json:"confirmarRevision,omitempty"`
	RevocarRevision   []string `json:"revocarRevision,omitempty"`
	Decidir           []string `json:"decidir,omitempty"`
	RevocarDecision   []string `json:"revocarDecision,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConfigurarDTO) UnmarshalJSON(d []byte) error {
	type alias ConfigurarDTO
	a, err := decodificar[alias](d, 64*1024)
	*x = ConfigurarDTO(a)
	return err
}

// GenerarDTO genera los archivos. Con la ruta vacía solo previsualiza.
type GenerarDTO struct {
	ProyectoID  string `json:"proyectoId"`
	MigracionID string `json:"migracionId"`
	Ruta        string `json:"ruta,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *GenerarDTO) UnmarshalJSON(d []byte) error {
	type alias GenerarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = GenerarDTO(a)
	return err
}

// OperacionMigDTO es una operación con su estado.
type OperacionMigDTO struct {
	ID             string   `json:"id"`
	Tipo           string   `json:"tipo"`
	Objeto         string   `json:"objeto"`
	Riesgo         string   `json:"riesgo"`
	Reversibilidad string   `json:"reversibilidad"`
	Destructiva    bool     `json:"destructiva"`
	Estado         string   `json:"estado"` // incluida, excluida o revision-manual
	Motivo         string   `json:"motivo,omitempty"`
	Bloqueo        string   `json:"bloqueo,omitempty"`
	Decision       string   `json:"decision,omitempty"`
	Dependencias   []string `json:"dependencias"`
	Autorizada     bool     `json:"autorizada"`
	Transaccion    string   `json:"transaccion,omitempty"`
}

// RamaDTO es una rama del árbol de dependencias afectadas.
type RamaDTO struct {
	Operacion string    `json:"operacion"`
	Requisito string    `json:"requisito"`
	Ramas     []RamaDTO `json:"ramas"`
}

// ArbolDTO es el árbol de dependencias de una operación excluida (RF-063f).
type ArbolDTO struct {
	Raiz  string    `json:"raiz"`
	Ramas []RamaDTO `json:"ramas"`
}

// RecomendacionDTO es la estrategia transaccional recomendada con su motivo.
type RecomendacionDTO struct {
	Estrategia    string   `json:"estrategia"`
	Motivo        string   `json:"motivo"`
	Compatibles   []string `json:"compatibles"`
	Incompatibles []string `json:"incompatibles"`
	Inciertas     []string `json:"inciertas"`
}

// AvisoMigDTO es un aviso de la estrategia elegida.
type AvisoMigDTO struct {
	Codigo      string   `json:"codigo"`
	Operaciones []string `json:"operaciones"`
}

// ErrorSimDTO es un error estructural de la simulación.
type ErrorSimDTO struct {
	Operacion  string            `json:"operacion"`
	Codigo     string            `json:"codigo"`
	Parametros map[string]string `json:"parametros,omitempty"`
}

// BloqueadaSimDTO es una operación bloqueada por depender de una con error.
type BloqueadaSimDTO struct {
	Operacion string `json:"operacion"`
	Causa     string `json:"causa"`
}

// SimulacionDTO es la última simulación completada (RF-063i).
type SimulacionDTO struct {
	Vigente         bool              `json:"vigente"`
	CompletadaEn    string            `json:"completadaEn"`
	Correctas       []string          `json:"correctas"`
	Errores         []ErrorSimDTO     `json:"errores"`
	Bloqueadas      []BloqueadaSimDTO `json:"bloqueadas"`
	Advertencias    []string          `json:"advertencias"`
	TablasAntes     int               `json:"tablasAntes"`
	TablasDespues   int               `json:"tablasDespues"`
	ColumnasAntes   int               `json:"columnasAntes"`
	ColumnasDespues int               `json:"columnasDespues"`
}

// SeccionDTO es una sección de la preparación con su estado (UI-DEC-020).
type SeccionDTO struct {
	ID     string `json:"id"`     // destino, operaciones, estrategia, simulacion o generacion
	Estado string `json:"estado"` // completa, pendiente o bloqueada
	Motivo string `json:"motivo,omitempty"`
}

// MigracionDTO es una migración con su estado de preparación.
type MigracionDTO struct {
	ID                   string              `json:"id"`
	ProyectoID           string              `json:"proyectoId"`
	ComparacionID        string              `json:"comparacionId"`
	Documento            string              `json:"documento"`
	Motor                string              `json:"motor"`
	Version              string              `json:"version"`
	Estrategia           string              `json:"estrategia"`
	EstrategiaElegida    bool                `json:"estrategiaElegida"`
	Modalidad            string              `json:"modalidad"`
	Recomendacion        RecomendacionDTO    `json:"recomendacion"`
	Avisos               []AvisoMigDTO       `json:"avisos"`
	Operaciones          []OperacionMigDTO   `json:"operaciones"`
	Arboles              map[string]ArbolDTO `json:"arboles"`
	Simulacion           *SimulacionDTO      `json:"simulacion,omitempty"`
	SimulacionDescartada bool                `json:"simulacionDescartada"`
	CausaObsoleta        string              `json:"causaObsoleta,omitempty"`
	ModoRecalculo        string              `json:"modoRecalculo"`
	// FactorRecalculo explica un modo manual: preferencia, tablas, columnas,
	// relaciones, operaciones o profundidad. La duración previa nunca lo cambia.
	FactorRecalculo string `json:"factorRecalculo,omitempty"`
	// OfertaManual: la simulación anterior superó el umbral; se ofrece pasar a
	// manual sin cambiar el modo (RF-063q).
	OfertaManual bool `json:"ofertaManual"`
	// OrigenModo y OrigenUmbral dicen de dónde viene cada valor: proyecto,
	// general o predeterminado (RF-018a).
	OrigenModo   string `json:"origenModo"`
	OrigenUmbral string `json:"origenUmbral"`
	// TareaID de la simulación en curso.
	TareaID             string       `json:"tareaId,omitempty"`
	RecalculoManual     bool         `json:"recalculoManual"`
	UmbralSegundos      int          `json:"umbralSegundos"`
	Secciones           []SeccionDTO `json:"secciones"`
	GenerarHabilitado   bool         `json:"generarHabilitado"`
	MotivoGenerar       string       `json:"motivoGenerar,omitempty"`
	InstantaneaAnterior bool         `json:"instantaneaAnterior"`
	Instantanea         string       `json:"instantanea,omitempty"`
	UltimoConjunto      string       `json:"ultimoConjunto,omitempty"`
	Pendientes          []string     `json:"pendientes"`
}

// TareaSimulacionDTO identifica una simulación en curso.
type TareaSimulacionDTO struct {
	TareaID string `json:"tareaId"`
}

// ArchivoGeneradoDTO es un archivo del conjunto, con su contenido para
// previsualizarlo antes de escribir.
type ArchivoGeneradoDTO struct {
	Nombre    string `json:"nombre"`
	Orden     int    `json:"orden"`
	Tipo      string `json:"tipo"`
	Contenido string `json:"contenido"`
}

// ConjuntoGeneradoDTO es el resultado de Generar. Si no hay SQL principal
// generable, NadaGenerable es verdadero con el código MIG-NADA-GENERABLE, el
// informe y el archivo de revisión, y los archivos anteriores se conservan
// (RF-ACL-067): el resultado lleva el informe, por eso no es un error.
type ConjuntoGeneradoDTO struct {
	ID            string               `json:"id"`
	Escrito       bool                 `json:"escrito"`
	Ruta          string               `json:"ruta,omitempty"`
	Archivos      []ArchivoGeneradoDTO `json:"archivos"`
	NadaGenerable bool                 `json:"nadaGenerable"`
	Codigo        string               `json:"codigo,omitempty"`
	GeneradoEn    string               `json:"generadoEn"`
}

// ---- estado ----

type simulacionGuardada struct {
	Huella       string
	Resultado    migrations.ResultadoSim
	CompletadaEn time.Time
}

type migracionViva struct {
	ID, ProyectoID, ComparacionID string
	Documento                     string
	OrigenRef, DestinoRef         OrigenDTO
	MotorOrigen, MotorDestino     migrations.Motor
	VersionDestino                string
	Estrategia                    migrations.Estrategia
	EstrategiaElegida             bool
	Modalidad                     string
	Operaciones                   []migrations.Operacion
	Autorizacion                  migrations.Autorizacion
	Correspondencias              []string
	Pendientes                    []string
	Inicial, Objetivo             migrations.Modelo
	Instantanea                   time.Time
	Ultima                        *simulacionGuardada
	SimulacionDescartada          bool
	UltimoConjunto                string
	InstantaneaAnterior           bool
	// Vinculos elegidos por la persona, para rehacer la comparación.
	Vinculos map[string]string
	// OperacionesAnteriores: un origen cambió y no se pudieron rehacer.
	OperacionesAnteriores bool
	// NoComparados consta en el informe; HuellaOrigen y HuellaDestino son las
	// de las instantáneas leídas, para detectar cambios en lo escrito.
	NoComparados                []string
	HuellaOrigen, HuellaDestino string

	// Estado de esta sesión: no se guarda en el proyecto.
	mu                                  sync.Mutex
	tarea, huellaTarea, huellaCancelada string
	previa                              time.Duration
}

// MigracionesService prepara y genera migraciones. Nunca ejecuta SQL ni abre
// conexiones: solo escribe archivos para revisión (CON-012).
type MigracionesService struct {
	n *Nucleo
	d *Dependencias
}

// NuevoMigraciones crea el servicio.
func NuevoMigraciones(d *Dependencias) *MigracionesService {
	return &MigracionesService{n: nucleo(d), d: d}
}

func (s *MigracionesService) dep() (*DependenciasMigraciones, error) { return migracionesDe(s.d) }

func (s *MigracionesService) cargar(dm *DependenciasMigraciones, proyectoID, id string) (*migracionViva, error) {
	dm.mu.Lock()
	m, ok := dm.migraciones[id]
	dm.mu.Unlock()
	if ok && m.ProyectoID == proyectoID {
		return m, nil
	}
	m = &migracionViva{}
	if err := s.n.leerJSON(proyectoID, carpetaMigraciones, id, m); err != nil {
		return nil, err
	}
	dm.mu.Lock()
	defer dm.mu.Unlock()
	if otra, ya := dm.migraciones[id]; ya && otra.ProyectoID == proyectoID {
		return otra, nil // otra llamada la cargó a la vez
	}
	dm.migraciones[id] = m
	return m, nil
}

func (s *MigracionesService) guardar(m *migracionViva) error {
	if s.n == nil {
		return nil
	}
	return s.n.guardarJSON(m.ProyectoID, carpetaMigraciones, m.ID, m)
}

func (m *migracionViva) config(sel migrations.Seleccion, est migrations.Estrategia) migrations.ConfigHuella {
	return migrations.ConfigHuella{Objetivo: m.Objetivo, Motor: m.MotorDestino, Version: m.VersionDestino, Estrategia: est,
		Modalidad: m.Modalidad, Incluidas: sel.Incluidas(), Correspondencias: m.Correspondencias}
}

func (m *migracionViva) efectiva(rec migrations.Recomendacion) migrations.Estrategia {
	if m.EstrategiaElegida {
		return m.Estrategia
	}
	return rec.Estrategia
}

func (s *MigracionesService) analisis(dm *DependenciasMigraciones, m *migracionViva) (migrations.Seleccion, migrations.Recomendacion, migrations.Estrategia, string, error) {
	t, err := dm.tablas()
	if err != nil {
		return migrations.Seleccion{}, migrations.Recomendacion{}, "", "", err
	}
	sel := migrations.Seleccionar(m.Operaciones, m.Autorizacion)
	rec := t.Recomendar(m.MotorDestino, m.VersionDestino, sel.Incluidas())
	est := m.efectiva(rec)
	huella := migrations.Huella(m.Inicial, m.config(sel, est))
	if m.desfasada() {
		huella += "|desfasada"
	}
	return sel, rec, est, huella, nil
}

func (s *MigracionesService) dto(dm *DependenciasMigraciones, m *migracionViva) (MigracionDTO, error) {
	sel, rec, est, huella, err := s.analisis(dm, m)
	if err != nil {
		return MigracionDTO{}, err
	}
	aj := s.ajustes(m.ProyectoID)
	dec := m.decision(aj)
	r := MigracionDTO{ID: m.ID, ProyectoID: m.ProyectoID, ComparacionID: m.ComparacionID, Documento: m.Documento, Motor: string(m.MotorDestino),
		Version: m.VersionDestino, Estrategia: string(est), EstrategiaElegida: m.EstrategiaElegida, Modalidad: m.Modalidad,
		Recomendacion: RecomendacionDTO{Estrategia: string(rec.Estrategia), Motivo: rec.Motivo, Compatibles: nz(rec.Compatibles), Incompatibles: nz(rec.Incompatibles), Inciertas: nz(rec.Inciertas)},
		Avisos:        []AvisoMigDTO{}, Operaciones: []OperacionMigDTO{}, Arboles: map[string]ArbolDTO{}, SimulacionDescartada: m.SimulacionDescartada,
		ModoRecalculo: string(dec.Modo), FactorRecalculo: dec.Factor, TareaID: m.tarea,
		RecalculoManual: aj.Preferencia == migrations.PreferenciaManual, UmbralSegundos: aj.Umbral,
		OfertaManual: migrations.OfrecerPasoAManual(dec, aj.Preferencia, m.previa, aj.Umbral), OrigenModo: aj.OrigenModo, OrigenUmbral: aj.OrigenUmbral, InstantaneaAnterior: m.InstantaneaAnterior, UltimoConjunto: m.UltimoConjunto,
		Pendientes: nz(m.Pendientes)}
	if !m.Instantanea.IsZero() {
		r.Instantanea = m.Instantanea.UTC().Format(time.RFC3339)
	}
	for _, a := range migrations.ValidarEstrategia(rec, est) {
		r.Avisos = append(r.Avisos, AvisoMigDTO{Codigo: a.Codigo, Operaciones: a.Operaciones})
	}
	for _, e := range sel.Entradas {
		o := e.Operacion
		deps := []string{}
		for _, d := range o.Dependencias {
			deps = append(deps, d.Operacion)
		}
		x := OperacionMigDTO{ID: o.ID, Tipo: o.Tipo, Objeto: o.Objeto, Riesgo: string(o.Riesgo), Reversibilidad: string(o.Reversibilidad), Destructiva: o.Destructiva,
			Estado: string(e.Estado), Motivo: e.Motivo, Bloqueo: o.Bloqueo, Decision: o.Decision, Dependencias: deps,
			Autorizada: slices.Contains(m.Autorizacion.Destructivas, o.ID) || slices.Contains(m.Autorizacion.Revision, o.ID) || slices.Contains(m.Autorizacion.Decisiones, o.ID)}
		switch {
		case e.Estado != migrations.EstadoIncluida:
		case slices.Contains(rec.Compatibles, o.ID):
			x.Transaccion = "compatible"
		case slices.Contains(rec.Incompatibles, o.ID):
			x.Transaccion = "incompatible"
		default:
			x.Transaccion = "incierta"
		}
		r.Operaciones = append(r.Operaciones, x)
	}
	for _, id := range m.Autorizacion.Excluidas {
		r.Arboles[id] = arbolDTO(migrations.ArbolExclusion(m.Operaciones, id))
	}
	var sim *migrations.Simulacion
	if m.Ultima != nil {
		sim = &migrations.Simulacion{Huella: m.Ultima.Huella, Resultado: m.Ultima.Resultado, CompletadaEn: m.Ultima.CompletadaEn}
		res := m.Ultima.Resultado
		r.Simulacion = &SimulacionDTO{Vigente: sim.Vigente(huella), CompletadaEn: m.Ultima.CompletadaEn.UTC().Format(time.RFC3339), Correctas: nz(res.Correctas),
			Errores: []ErrorSimDTO{}, Bloqueadas: []BloqueadaSimDTO{}, Advertencias: nz(res.Advertencias),
			TablasAntes: res.Inicial.Tablas, TablasDespues: res.Final.Tablas, ColumnasAntes: res.Inicial.Columnas, ColumnasDespues: res.Final.Columnas}
		for _, e := range res.Errores {
			r.Simulacion.Errores = append(r.Simulacion.Errores, ErrorSimDTO{Operacion: e.Operacion, Codigo: e.Codigo, Parametros: e.Parametros})
		}
		for _, b := range res.Bloqueadas {
			r.Simulacion.Bloqueadas = append(r.Simulacion.Bloqueadas, BloqueadaSimDTO{Operacion: b.Operacion, Causa: b.Causa})
		}
		if !r.Simulacion.Vigente {
			r.CausaObsoleta = "cambio-de-configuracion"
			if m.desfasada() {
				r.CausaObsoleta = "origen-cambiado"
			}
		}
	}
	errGen := migrations.ExigirSimulacion(sel.Incluidas(), sim, huella, m.SimulacionDescartada)
	r.GenerarHabilitado = errGen == nil
	if e, ok := errors.AsType[*validation.Error](errGen); ok {
		r.MotivoGenerar = e.Codigo
	}
	r.Secciones = secciones(r, sel)
	return r, nil
}

func nz(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func arbolDTO(a migrations.Arbol) ArbolDTO {
	var conv func(rs []migrations.Rama) []RamaDTO
	conv = func(rs []migrations.Rama) []RamaDTO {
		out := []RamaDTO{}
		for _, x := range rs {
			out = append(out, RamaDTO{Operacion: x.Operacion, Requisito: x.Requisito, Ramas: conv(x.Ramas)})
		}
		return out
	}
	return ArbolDTO{Raiz: a.Raiz, Ramas: conv(a.Ramas)}
}

func secciones(r MigracionDTO, sel migrations.Seleccion) []SeccionDTO {
	pendientes := 0
	for _, o := range r.Operaciones {
		if o.Estado == string(migrations.EstadoRevision) {
			pendientes++
		}
	}
	op := SeccionDTO{ID: "operaciones", Estado: "completa"}
	if pendientes > 0 {
		op.Estado, op.Motivo = "pendiente", "revision-manual"
	}
	est := SeccionDTO{ID: "estrategia", Estado: "completa"}
	if len(r.Avisos) > 0 {
		est.Estado, est.Motivo = "pendiente", r.Avisos[0].Codigo
	}
	sim := SeccionDTO{ID: "simulacion", Estado: "pendiente", Motivo: "sin-simular"}
	switch {
	case r.Simulacion != nil && !r.Simulacion.Vigente:
		sim.Motivo = "desactualizada"
	case r.Simulacion != nil && len(r.Simulacion.Errores) > 0:
		sim.Estado, sim.Motivo = "bloqueada", "errores"
	case r.Simulacion != nil:
		sim.Estado, sim.Motivo = "completa", ""
	case len(sel.Incluidas()) == 0 || r.GenerarHabilitado:
		sim.Motivo = "opcional"
	}
	gen := SeccionDTO{ID: "generacion", Estado: "completa"}
	if !r.GenerarHabilitado {
		gen.Estado, gen.Motivo = "bloqueada", r.MotivoGenerar
	}
	return []SeccionDTO{{ID: "destino", Estado: "completa"}, op, est, sim, gen}
}

// ---- métodos ----

// Preparar crea una migración desde una comparación: las operaciones con su
// riesgo y reversibilidad, el orden y la estrategia transaccional
// recomendada con su motivo. Se guarda en el proyecto (RF-127).
func (s *MigracionesService) Preparar(x PrepararDTO) (MigracionDTO, error) {
	if err := s.n.exigir(policy.OpMigrar); err != nil {
		return MigracionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return MigracionDTO{}, err
	}
	motor, ok := motorDe(x.Motor)
	if !ok {
		return MigracionDTO{}, validation.Nuevo(CodigoCmpMotorNoAdmitido, map[string]string{"motor": x.Motor})
	}
	if strings.TrimSpace(x.Version) == "" || len(x.Version) > 64 {
		return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "version"})
	}
	dm.mu.Lock()
	c, ok := dm.comparaciones[x.ComparacionID]
	dm.mu.Unlock()
	if !ok || c.ProyectoID != x.ProyectoID {
		return MigracionDTO{}, validation.Nuevo(CodigoCmpNoEncontrada, nil)
	}
	// Las resoluciones de RF-060 no se trasladan a las operaciones: preparar
	// desde aquí las ignoraría y generaría SQL contra lo que se dejó pendiente.
	if c.ModoTres {
		return MigracionDTO{}, validation.Nuevo(CodigoMigTresBandas, nil)
	}
	m := &migracionViva{ID: nuevoIDMig("mig"), ProyectoID: x.ProyectoID, ComparacionID: c.ID, Documento: c.Origen.Etiqueta, OrigenRef: c.OrigenRef,
		DestinoRef: c.DestinoRef, MotorOrigen: c.Origen.Motor, MotorDestino: motor, VersionDestino: x.Version, Modalidad: migrations.ModalidadUnico,
		Instantanea: c.Destino.Instante}
	if err = s.reconstruir(dm, m, c); err != nil {
		return MigracionDTO{}, err
	}
	dm.mu.Lock()
	dm.migraciones[m.ID] = m
	dm.mu.Unlock()
	if err = s.guardar(m); err != nil {
		return MigracionDTO{}, err
	}
	return s.dto(dm, m)
}

func (s *MigracionesService) reconstruir(dm *DependenciasMigraciones, m *migracionViva, c *comparacionViva) error {
	t, err := dm.tablas()
	if err != nil {
		return err
	}
	origen := m.MotorOrigen
	if origen == "" {
		origen = m.MotorDestino
	}
	dm.mu.Lock()
	conf := map[string]bool{}
	maps.Copy(conf, c.Confirmados)
	m.Vinculos = maps.Clone(c.Vinculos)
	dm.mu.Unlock()
	r := migrations.Construir(c.Res, migrations.Contexto{Origen: origen, Destino: m.MotorDestino, Tablas: t, Antes: c.Destino.Instantanea, Despues: c.Origen.Instantanea, Confirmados: conf})
	m.Operaciones, m.Pendientes = r.Operaciones, r.Pendientes
	m.Inicial, m.Objetivo = migrations.ModeloDesde(c.Destino.Instantanea), migrations.ModeloDesde(c.Origen.Instantanea)
	m.HuellaOrigen, m.HuellaDestino = huellaInstantanea(c.CrudoOrigen), huellaInstantanea(c.CrudoDestino)
	m.NoComparados = nil
	if c.Origen.Modelo || c.Destino.Modelo {
		m.NoComparados = noComparadosModelo()
	}
	m.Correspondencias = nil
	for id := range conf {
		m.Correspondencias = append(m.Correspondencias, id)
	}
	slices.Sort(m.Correspondencias)
	ids := map[string]bool{}
	for _, o := range m.Operaciones {
		ids[o.ID] = true
	}
	keep := func(l []string) []string {
		return slices.DeleteFunc(slices.Clone(l), func(id string) bool { return !ids[id] })
	}
	m.Autorizacion = migrations.Autorizacion{Destructivas: keep(m.Autorizacion.Destructivas), Revision: keep(m.Autorizacion.Revision),
		Decisiones: keep(m.Autorizacion.Decisiones), Excluidas: keep(m.Autorizacion.Excluidas)}
	return nil
}

// Obtener devuelve una migración guardada en el proyecto con su vigencia
// recalculada; si los orígenes siguen disponibles comprueba además si la
// estructura cambió (RF-063k, RF-128).
func (s *MigracionesService) Obtener(x RefMigracionDTO) (MigracionDTO, error) {
	if err := s.n.exigir(policy.OpMigrar); err != nil {
		return MigracionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return MigracionDTO{}, err
	}
	m, err := s.cargar(dm, x.ProyectoID, x.MigracionID)
	if err != nil {
		return MigracionDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s.refrescar(dm, m)
	s.recalcularSiProcede(dm, m)
	return s.dto(dm, m)
}

// Configurar cambia la configuración. Puede invalidar la simulación: la
// huella cambia sola y la simulación queda desactualizada, no se borra.
func (s *MigracionesService) Configurar(x ConfigurarDTO) (MigracionDTO, error) {
	if err := s.n.exigir(policy.OpMigrar); err != nil {
		return MigracionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return MigracionDTO{}, err
	}
	m, err := s.cargar(dm, x.ProyectoID, x.MigracionID)
	if err != nil {
		return MigracionDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cambiaDestino := false
	if x.Motor != nil {
		mo, ok := motorDe(*x.Motor)
		if !ok {
			return MigracionDTO{}, validation.Nuevo(CodigoCmpMotorNoAdmitido, map[string]string{"motor": *x.Motor})
		}
		cambiaDestino = mo != m.MotorDestino
		m.MotorDestino = mo
	}
	if x.Version != nil {
		if strings.TrimSpace(*x.Version) == "" || len(*x.Version) > 64 {
			return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "version"})
		}
		m.VersionDestino = *x.Version
	}
	if x.Estrategia != nil {
		switch migrations.Estrategia(*x.Estrategia) {
		case migrations.EstrategiaGlobal, migrations.EstrategiaBloques, migrations.EstrategiaNinguna:
			m.Estrategia, m.EstrategiaElegida = migrations.Estrategia(*x.Estrategia), true
		case "":
			m.Estrategia, m.EstrategiaElegida = "", false
		default:
			return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "estrategia"})
		}
	}
	if x.Modalidad != nil {
		if *x.Modalidad != migrations.ModalidadUnico && *x.Modalidad != migrations.ModalidadVarios {
			return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "modalidad"})
		}
		m.Modalidad = *x.Modalidad
	}
	if (x.RestablecerModo && x.RecalculoManual != nil) || (x.RestablecerUmbral && x.UmbralSegundos != nil) {
		return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "restablecer"})
	}
	if x.UmbralSegundos != nil {
		if !migrations.UmbralValido(*x.UmbralSegundos) {
			return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "umbralSegundos"})
		}
		if err = s.fijarAjuste(m.ProyectoID, trust.ClaveUmbralDuracion, strconv.Itoa(*x.UmbralSegundos*1000)); err != nil {
			return MigracionDTO{}, err
		}
	}
	if x.RecalculoManual != nil {
		modo := migrations.PreferenciaAuto
		if *x.RecalculoManual {
			modo = migrations.PreferenciaManual
		}
		if err = s.fijarAjuste(m.ProyectoID, trust.ClaveModoRecalculo, modo); err != nil {
			return MigracionDTO{}, err
		}
	}
	for _, q := range []struct {
		quitar bool
		clave  string
	}{{x.RestablecerModo, trust.ClaveModoRecalculo}, {x.RestablecerUmbral, trust.ClaveUmbralDuracion}} {
		if q.quitar {
			if err = s.quitarAjuste(m.ProyectoID, q.clave); err != nil {
				return MigracionDTO{}, err
			}
		}
	}
	if x.soloLocal() {
		// Las preferencias locales no cambian el archivo del proyecto (RF-018a).
		s.recalcularSiProcede(dm, m)
		return s.dto(dm, m)
	}
	if cambiaDestino {
		dm.mu.Lock()
		c := dm.comparaciones[m.ComparacionID]
		dm.mu.Unlock()
		if c == nil {
			return MigracionDTO{}, validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "motor", "motivo": "comparacion-no-disponible"})
		}
		if err = s.reconstruir(dm, m, c); err != nil {
			return MigracionDTO{}, err
		}
	}
	if err = aplicarListas(m, x); err != nil {
		return MigracionDTO{}, err
	}
	if err = s.guardar(m); err != nil {
		return MigracionDTO{}, err
	}
	s.recalcularSiProcede(dm, m)
	return s.dto(dm, m)
}

// soloLocal indica que el cambio solo afecta a las preferencias locales.
func (x ConfigurarDTO) soloLocal() bool {
	return x.Motor == nil && x.Version == nil && x.Estrategia == nil && x.Modalidad == nil && len(x.Excluir)+len(x.Incluir)+len(x.Autorizar)+
		len(x.Revocar)+len(x.ConfirmarRevision)+len(x.RevocarRevision)+len(x.Decidir)+len(x.RevocarDecision) == 0
}

func aplicarListas(m *migracionViva, x ConfigurarDTO) error {
	for _, l := range [][]string{x.Excluir, x.Incluir, x.Autorizar, x.Revocar, x.ConfirmarRevision, x.RevocarRevision, x.Decidir, x.RevocarDecision} {
		for _, id := range l {
			if !slices.ContainsFunc(m.Operaciones, func(o migrations.Operacion) bool { return o.ID == id }) {
				return validation.Nuevo(CodigoMigConfiguracion, map[string]string{"campo": "operacion"})
			}
		}
	}
	anadir := func(dst *[]string, ids []string) {
		for _, id := range ids {
			if !slices.Contains(*dst, id) {
				*dst = append(*dst, id)
			}
		}
	}
	quitar := func(dst *[]string, ids []string) {
		*dst = slices.DeleteFunc(*dst, func(id string) bool { return slices.Contains(ids, id) })
	}
	a := &m.Autorizacion
	anadir(&a.Excluidas, x.Excluir)
	quitar(&a.Excluidas, x.Incluir)
	anadir(&a.Destructivas, x.Autorizar)
	quitar(&a.Destructivas, x.Revocar)
	anadir(&a.Revision, x.ConfirmarRevision)
	quitar(&a.Revision, x.RevocarRevision)
	anadir(&a.Decisiones, x.Decidir)
	quitar(&a.Decisiones, x.RevocarDecision)
	return nil
}

// Simular lanza la simulación en segundo plano, cancelable; informa con el
// evento simulacion:progreso. Aplica los cambios a una copia en memoria: no
// toca ninguna base de datos.
func (s *MigracionesService) Simular(x RefMigracionDTO) (TareaSimulacionDTO, error) {
	if err := s.n.exigir(policy.OpMigrar); err != nil {
		return TareaSimulacionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return TareaSimulacionDTO{}, err
	}
	m, err := s.cargar(dm, x.ProyectoID, x.MigracionID)
	if err != nil {
		return TareaSimulacionDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s.refrescar(dm, m)
	tarea, err := s.lanzar(dm, m, false)
	if err != nil {
		return TareaSimulacionDTO{}, err
	}
	return TareaSimulacionDTO{TareaID: tarea}, nil
}

// CancelarSimulacion cancela una simulación en curso: se conserva la última
// completada con su advertencia (CA-035b).
func (s *MigracionesService) CancelarSimulacion(x TareaSimulacionDTO) error {
	if err := s.n.exigir(policy.OpCancelar); err != nil {
		return err
	}
	dm, err := s.dep()
	if err != nil {
		return err
	}
	dm.mu.Lock()
	c := dm.tareas[x.TareaID]
	dm.mu.Unlock()
	if c != nil {
		c()
	}
	return nil
}

// esperar bloquea hasta que termina la tarea; solo lo usan las pruebas.
func (dm *DependenciasMigraciones) esperar(tarea string) {
	dm.mu.Lock()
	c := dm.esperas[tarea]
	dm.mu.Unlock()
	if c != nil {
		<-c
	}
}

// DescartarSimulacion descarta la simulación desactualizada; consta en el
// informe (RF-127a). El descarte no exime a las operaciones que exigen
// simulación vigente.
func (s *MigracionesService) DescartarSimulacion(x RefMigracionDTO) (MigracionDTO, error) {
	if err := s.n.exigir(policy.OpMigrar); err != nil {
		return MigracionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return MigracionDTO{}, err
	}
	m, err := s.cargar(dm, x.ProyectoID, x.MigracionID)
	if err != nil {
		return MigracionDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SimulacionDescartada = true
	if err = s.guardar(m); err != nil {
		return MigracionDTO{}, err
	}
	return s.dto(dm, m)
}

// Generar escribe los archivos de la migración en la carpeta indicada, sin
// ejecutar nada. Con la ruta vacía solo previsualiza. El conjunto se prepara
// completo en una carpeta temporal y sustituye entero al anterior; si no hay
// SQL principal generable, los archivos anteriores se conservan.
func (s *MigracionesService) Generar(x GenerarDTO) (ConjuntoGeneradoDTO, error) {
	if err := s.n.exigir(policy.OpMigrar); err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	m, err := s.cargar(dm, x.ProyectoID, x.MigracionID)
	if err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if x.Ruta != "" && !filepath.IsAbs(x.Ruta) {
		return ConjuntoGeneradoDTO{}, validation.Nuevo(CodigoMigRutaNoValida, nil)
	}
	s.refrescar(dm, m)
	sel, _, est, huella, err := s.analisis(dm, m)
	if err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	var sim *migrations.Simulacion
	if m.Ultima != nil {
		sim = &migrations.Simulacion{Huella: m.Ultima.Huella, Resultado: m.Ultima.Resultado, CompletadaEn: m.Ultima.CompletadaEn}
	}
	if err = migrations.ExigirSimulacion(sel.Incluidas(), sim, huella, m.SimulacionDescartada); err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	bloqueos := map[string]string{}
	if sim != nil && sim.Vigente(huella) {
		for _, e := range sim.Resultado.Errores {
			bloqueos[e.Operacion] = e.Codigo
		}
		for _, b := range sim.Resultado.Bloqueadas {
			bloqueos[b.Operacion] = "depende-de:" + b.Causa
		}
	}
	t, err := dm.tablas()
	if err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	ahora := dm.ahora()
	conj, errG := migrations.Generar(migrations.Solicitud{Documento: m.Documento, Motor: m.MotorDestino, Version: m.VersionDestino, Estrategia: est, Modalidad: m.Modalidad,
		Operaciones: m.Operaciones, Autorizacion: m.Autorizacion, Tablas: t, Instantanea: m.Instantanea, Ahora: ahora, ConjuntoID: nuevoIDMig("cjt"),
		SimulacionDescartada: m.SimulacionDescartada, BloqueosSimulacion: bloqueos, NoComparados: m.NoComparados})
	nada := validation.Es(errG, migrations.CodigoNadaGenerable)
	if errG != nil && !nada {
		return ConjuntoGeneradoDTO{}, errG
	}
	r := ConjuntoGeneradoDTO{ID: conj.ID, Archivos: []ArchivoGeneradoDTO{}, NadaGenerable: nada, GeneradoEn: ahora.Format(time.RFC3339)}
	if nada {
		r.Codigo = migrations.CodigoNadaGenerable
	}
	for _, a := range conj.Archivos {
		r.Archivos = append(r.Archivos, ArchivoGeneradoDTO{Nombre: a.Nombre, Orden: a.Orden, Tipo: string(a.Tipo), Contenido: a.Contenido})
	}
	if x.Ruta == "" {
		return r, nil
	}
	destino, err := escribirConjunto(x.Ruta, m.ID, conj, nada)
	if err != nil {
		return ConjuntoGeneradoDTO{}, err
	}
	r.Escrito, r.Ruta = true, destino
	if !nada {
		m.UltimoConjunto = conj.ID
		if err = s.guardar(m); err != nil {
			return ConjuntoGeneradoDTO{}, err
		}
	}
	return r, nil
}

// escribirConjunto escribe todos los archivos en una carpeta temporal y la
// renombra: el conjunto sustituye entero al anterior. Sin SQL principal solo
// se escriben el informe y la revisión manual, en una subcarpeta aparte, y
// el conjunto anterior no se toca.
func escribirConjunto(ruta, migracionID string, c migrations.Conjunto, sinSQL bool) (string, error) {
	base := filepath.Join(ruta, "migracion-"+migracionID)
	if sinSQL {
		for _, a := range c.Archivos {
			if err := recovery.EscribirSeguro(filepath.Join(base, "informe-sin-sql", a.Nombre), []byte(a.Contenido)); err != nil {
				return "", err
			}
		}
		return base, nil
	}
	tmp := filepath.Join(ruta, ".migracion-"+migracionID+".tmp-"+c.ID)
	if err := os.MkdirAll(tmp, 0o750); err != nil {
		return "", err
	}
	type entrada struct {
		Nombre string `json:"nombre"`
		Orden  int    `json:"orden"`
		Tipo   string `json:"tipo"`
	}
	man := struct {
		Conjunto   string    `json:"conjunto"`
		GeneradoEn string    `json:"generadoEn"`
		Archivos   []entrada `json:"archivos"`
	}{Conjunto: c.ID, GeneradoEn: c.GeneradoEn.Format(time.RFC3339)}
	for _, a := range c.Archivos {
		if err := recovery.EscribirSeguro(filepath.Join(tmp, a.Nombre), []byte(a.Contenido)); err != nil {
			_ = os.RemoveAll(tmp)
			return "", err
		}
		man.Archivos = append(man.Archivos, entrada{a.Nombre, a.Orden, string(a.Tipo)})
	}
	datos, _ := json.MarshalIndent(man, "", "  ")
	if err := recovery.EscribirSeguro(filepath.Join(tmp, "manifiesto.json"), datos); err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	viejo := base + ".anterior"
	_ = os.RemoveAll(viejo)
	if _, err := os.Stat(base); err == nil {
		if err = os.Rename(base, viejo); err != nil {
			_ = os.RemoveAll(tmp)
			return "", err
		}
	}
	if err := os.Rename(tmp, base); err != nil {
		_ = os.Rename(viejo, base)
		_ = os.RemoveAll(tmp)
		return "", err
	}
	_ = os.RemoveAll(viejo)
	return base, nil
}
