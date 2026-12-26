package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"slices"
	"sync"
	"time"

	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/notices"
	"diagramas/internal/policy"
	"diagramas/internal/reverse"
	"diagramas/internal/scheduling"
	"diagramas/internal/schema/diff"
	"diagramas/internal/schema/relations"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Códigos propios de IngenieriaInversaService (014 contracts/servicios.md).
const (
	CodigoInversaPropuestaCaducada = "RI-PROPUESTA-CADUCADA"
	CodigoInversaSinImportacion    = "RI-SIN-IMPORTACION"
	CodigoInversaNoDisponible      = "RI-NO-DISPONIBLE"
)

const (
	vidaPropuestaInversa = 30 * time.Minute
	maxPropuestasInversa = 4
	proximasPorDefecto   = 3
)

// DependenciasIngenieria de 014, inyectadas por la composición. Sin ellas
// los servicios responden RI-NO-DISPONIBLE.
type DependenciasIngenieria struct {
	Almacen *reverse.Almacen
	Avisos  *notices.Almacen
	// Leer lee el catálogo de una conexión y lo convierte en la fuente de la
	// importación. La composición lo implementa con los conectores de 013.
	Leer func(ctx context.Context, proyectoID, conexionID string) (reverse.Fuente, error)
	// Programador de 014; nil crea uno con el reloj del sistema.
	Programador *scheduling.Programador
	Emisor      Emisor
	// Notificador de las notificaciones del sistema (T014); puede ser nil.
	Notificador notices.Notificador
	Reloj       func() time.Time
	// nucleo lo asigna ingenieriaDe: da acceso a los proyectos abiertos.
	nucleo *Nucleo

	mu sync.Mutex
}

func (d *DependenciasIngenieria) ahora() time.Time {
	if d.Reloj != nil {
		return d.Reloj()
	}
	return time.Now()
}

func (d *DependenciasIngenieria) programador() *scheduling.Programador {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Programador == nil {
		d.Programador = scheduling.NuevoProgramador(scheduling.OpcionesProgramador{})
	}
	return d.Programador
}

func (d *DependenciasIngenieria) emitir(nombre string, datos any) {
	if d != nil && d.Emisor != nil {
		d.Emisor.Emitir(nombre, datos)
	}
}

func ingenieriaDe(d *Dependencias) (*DependenciasIngenieria, error) {
	if d == nil || d.Ingenieria == nil || d.Ingenieria.Almacen == nil || d.Ingenieria.Avisos == nil || d.Ingenieria.Leer == nil {
		return nil, validation.Nuevo(CodigoInversaNoDisponible, nil)
	}
	d.Ingenieria.mu.Lock()
	if d.Ingenieria.nucleo == nil {
		d.Ingenieria.nucleo = d.Nucleo
	}
	d.Ingenieria.mu.Unlock()
	return d.Ingenieria, nil
}

// ---- DTO ----

// ExplorarInversaDTO identifica la conexión que se lee.
type ExplorarInversaDTO struct {
	ProyectoID string `json:"proyectoId"`
	ConexionID string `json:"conexionId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ExplorarInversaDTO) UnmarshalJSON(d []byte) error {
	type alias ExplorarInversaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ExplorarInversaDTO(a)
	return err
}

// ObjetoArbolDTO es un objeto del árbol.
type ObjetoArbolDTO struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

// CategoriaArbolDTO agrupa los objetos de una categoría.
type CategoriaArbolDTO struct {
	Categoria string           `json:"categoria"`
	Estado    string           `json:"estado"`
	Objetos   []ObjetoArbolDTO `json:"objetos"`
}

// EsquemaArbolDTO es un esquema del árbol (UI-DEC-018).
type EsquemaArbolDTO struct {
	Esquema    string              `json:"esquema"`
	Estado     string              `json:"estado"`
	Categorias []CategoriaArbolDTO `json:"categorias"`
}

// ArbolInversaDTO es el resultado de Explorar.
type ArbolInversaDTO struct {
	Motor    string            `json:"motor"`
	Esquemas []EsquemaArbolDTO `json:"esquemas"`
	NoLeidas []string          `json:"noLeidas"`
}

// PerfilInversaDTO es el perfil de importación (sin datos de conexión).
type PerfilInversaDTO struct {
	Esquemas    []string `json:"esquemas,omitempty"`
	Nombres     []string `json:"nombres,omitempty"`
	Tipos       []string `json:"tipos,omitempty"`
	Sentido     string   `json:"sentido,omitempty"`
	Profundidad int      `json:"profundidad,omitempty"`
	Exclusiones []string `json:"exclusiones,omitempty"`
}

// ProponerInversaDTO pide la propuesta de una importación.
type ProponerInversaDTO struct {
	ProyectoID string           `json:"proyectoId"`
	ConexionID string           `json:"conexionId"`
	Perfil     PerfilInversaDTO `json:"perfil"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ProponerInversaDTO) UnmarshalJSON(d []byte) error {
	type alias ProponerInversaDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = ProponerInversaDTO(a)
	return err
}

// PropuestaInversaDTO no crea nada hasta confirmar.
type PropuestaInversaDTO struct {
	PropuestaID  string         `json:"propuestaId"`
	Objetos      []string       `json:"objetos"`
	Dependencias []string       `json:"dependencias"`
	Excluidos    []string       `json:"excluidos"`
	NoLeidas     []string       `json:"noLeidas"`
	Recuento     map[string]int `json:"recuento"`
}

// ConfirmarInversaDTO confirma una propuesta. Las definiciones solo se
// conservan si la persona lo pide (RF-058).
type ConfirmarInversaDTO struct {
	PropuestaID           string `json:"propuestaId"`
	ConservarDefiniciones bool   `json:"conservarDefiniciones,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConfirmarInversaDTO) UnmarshalJSON(d []byte) error {
	type alias ConfirmarInversaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ConfirmarInversaDTO(a)
	return err
}

// VistaInversaDTO es una vista generada: referencias, nunca copias.
type VistaInversaDTO struct {
	ID      string   `json:"id"`
	Tipo    string   `json:"tipo"`
	Nombre  string   `json:"nombre,omitempty"`
	Objetos []string `json:"objetos"`
}

// ResultadoInversaDTO es el resultado de Confirmar.
type ResultadoInversaDTO struct {
	Documento DocumentoDTO      `json:"documento"`
	Vistas    []VistaInversaDTO `json:"vistas"`
}

// DiferenciaInversaDTO es una diferencia estructural. No expone texto de
// definiciones, solo sus huellas.
type DiferenciaInversaDTO struct {
	ID           string   `json:"id"`
	Tipo         string   `json:"tipo"`
	Objeto       string   `json:"objeto"`
	Destino      string   `json:"destino,omitempty"`
	ElementoTipo string   `json:"elementoTipo"`
	Padre        string   `json:"padre,omitempty"`
	Esquema      string   `json:"esquema,omitempty"`
	Aspecto      string   `json:"aspecto,omitempty"`
	Antes        string   `json:"antes,omitempty"`
	Despues      string   `json:"despues,omitempty"`
	Confianza    float64  `json:"confianza,omitempty"`
	Ambigua      bool     `json:"ambigua,omitempty"`
	Alternativas []string `json:"alternativas,omitempty"`
}

// ComparacionInversaDTO es el resultado de Comparar. Pendientes son los
// objetos no leídos cuya baja puede confirmar la persona a mano (D-EJ-03).
type ComparacionInversaDTO struct {
	Diferencias []DiferenciaInversaDTO `json:"diferencias"`
	NoLeidas    []string               `json:"noLeidas"`
	Pendientes  []string               `json:"pendientes"`
}

// AplicarDiferenciasDTO aplica solo lo seleccionado. Simular lista lo
// afectado sin cambiar nada: las diferencias se muestran antes de aplicar.
type AplicarDiferenciasDTO struct {
	DocumentoID      string   `json:"documentoId"`
	RevisionBase     int64    `json:"revisionBase"`
	Seleccion        []string `json:"seleccion,omitempty"`
	Renombrados      []string `json:"renombrados,omitempty"`
	BajasConfirmadas []string `json:"bajasConfirmadas,omitempty"`
	Simular          bool     `json:"simular,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AplicarDiferenciasDTO) UnmarshalJSON(d []byte) error {
	type alias AplicarDiferenciasDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = AplicarDiferenciasDTO(a)
	return err
}

// AplicacionInversaDTO es el resultado de AplicarDiferencias.
type AplicacionInversaDTO struct {
	Revision      int64    `json:"revision"`
	PuntoPrevioID string   `json:"puntoPrevioId,omitempty"`
	Afectadas     []string `json:"afectadas"`
}

// LinajeInversaDTO pide el linaje de un objeto o columna.
type LinajeInversaDTO struct {
	DocumentoID string `json:"documentoId"`
	ObjetoID    string `json:"objetoId"`
	Sentido     string `json:"sentido"`
	Profundidad int    `json:"profundidad"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *LinajeInversaDTO) UnmarshalJSON(d []byte) error {
	type alias LinajeInversaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = LinajeInversaDTO(a)
	return err
}

// EnlaceLinajeDTO es una arista del linaje.
type EnlaceLinajeDTO struct {
	Origen         string `json:"origen"`
	Destino        string `json:"destino"`
	Transformacion string `json:"transformacion"`
}

// NodoLinajeDTO es un nodo del recorrido.
type NodoLinajeDTO struct {
	ID    string `json:"id"`
	Nivel int    `json:"nivel"`
}

// GrafoLinajeDTO es el resultado de Linaje.
type GrafoLinajeDTO struct {
	Nodos   []NodoLinajeDTO   `json:"nodos"`
	Aristas []EnlaceLinajeDTO `json:"aristas"`
}

// VentanaDTO es una franja permitida.
type VentanaDTO struct {
	Dias  []int  `json:"dias,omitempty"`
	Desde string `json:"desde,omitempty"`
	Hasta string `json:"hasta,omitempty"`
}

// CitaDTO es una hora local de un día de la semana.
type CitaDTO struct {
	Dia  int    `json:"dia"`
	Hora string `json:"hora"`
}

// ProgramarDTO configura las comprobaciones de una conexión. El intervalo se
// mide en tiempo transcurrido (RF-059b).
type ProgramarDTO struct {
	ProyectoID       string       `json:"proyectoId"`
	ConexionID       string       `json:"conexionId"`
	IntervaloMinutos int          `json:"intervaloMinutos,omitempty"`
	Citas            []CitaDTO    `json:"citas,omitempty"`
	Ventanas         []VentanaDTO `json:"ventanas,omitempty"`
	Zona             string       `json:"zona,omitempty"`
	AlAbrir          bool         `json:"alAbrir,omitempty"`
	Produccion       bool         `json:"produccion,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ProgramarDTO) UnmarshalJSON(d []byte) error {
	type alias ProgramarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ProgramarDTO(a)
	return err
}

// RefProgramacionDTO identifica una programación.
type RefProgramacionDTO struct {
	ProyectoID string `json:"proyectoId"`
	ConexionID string `json:"conexionId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefProgramacionDTO) UnmarshalJSON(d []byte) error {
	type alias RefProgramacionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefProgramacionDTO(a)
	return err
}

// ProximaDTO es una próxima ejecución en hora local.
type ProximaDTO struct {
	Instante     string `json:"instante"`
	Local        string `json:"local"`
	ZonaLocal    string `json:"zonaLocal"`
	ZonaConexion string `json:"zonaConexion"`
}

// ProgramacionEstadoDTO es el estado y las próximas ejecuciones.
type ProgramacionEstadoDTO struct {
	Pausada         bool         `json:"pausada"`
	DetenidaPorZona bool         `json:"detenidaPorZona"`
	Proximas        []ProximaDTO `json:"proximas"`
}

// ---- Servicio ----

type propuestaInversa struct {
	fuente   reverse.Fuente
	p        reverse.Propuesta
	proyecto string
	conexion string
	creada   time.Time
}

// IngenieriaInversaService adapta los casos de uso de 014. Solo lee: ninguna
// operación ejecuta SQL de migración ni modifica la base de datos externa.
type IngenieriaInversaService struct {
	n   *Nucleo
	d   *Dependencias
	an  *dbml.Analizador
	mu  sync.Mutex
	pps map[string]propuestaInversa
}

// NuevoIngenieriaInversa crea el servicio.
func NuevoIngenieriaInversa(d *Dependencias) *IngenieriaInversaService {
	s := &IngenieriaInversaService{n: nucleo(d), d: d, pps: map[string]propuestaInversa{}}
	if d != nil {
		s.an = d.ModeloDBML
		if di, err := ingenieriaDe(d); err == nil && s.n != nil {
			s.n.ingenieria.Store(di)
		}
	}
	return s
}

func (s *IngenieriaInversaService) dep() (*DependenciasIngenieria, error) { return ingenieriaDe(s.d) }

func fuenteDe(ctx context.Context, di *DependenciasIngenieria, proyecto, conexion string) (reverse.Fuente, error) {
	if proyecto == "" || conexion == "" {
		return reverse.Fuente{}, validation.Nuevo(CodigoInversaSinImportacion, map[string]string{"campo": "ids"})
	}
	f, err := di.Leer(ctx, proyecto, conexion)
	if err != nil {
		return reverse.Fuente{}, err
	}
	f.Normalizar()
	return f, nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nuevoID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Explorar lee el árbol de esquemas y objetos (UI-DEC-018).
func (s *IngenieriaInversaService) Explorar(x ExplorarInversaDTO) (ArbolInversaDTO, error) {
	di, err := s.dep()
	if err != nil {
		return ArbolInversaDTO{}, err
	}
	if err = s.n.exigir(policy.OpImportar); err != nil {
		return ArbolInversaDTO{}, err
	}
	f, err := fuenteDe(context.Background(), di, x.ProyectoID, x.ConexionID)
	if err != nil {
		return ArbolInversaDTO{}, err
	}
	r := ArbolInversaDTO{Motor: f.Motor, Esquemas: []EsquemaArbolDTO{}, NoLeidas: nonNil(f.NoLeidas)}
	for _, e := range reverse.Arbol(f) {
		ed := EsquemaArbolDTO{Esquema: e.Esquema, Estado: string(e.Estado), Categorias: []CategoriaArbolDTO{}}
		for _, c := range e.Categorias {
			cd := CategoriaArbolDTO{Categoria: string(c.Categoria), Estado: string(c.Estado), Objetos: []ObjetoArbolDTO{}}
			for _, o := range c.Objetos {
				cd.Objetos = append(cd.Objetos, ObjetoArbolDTO(o))
			}
			ed.Categorias = append(ed.Categorias, cd)
		}
		r.Esquemas = append(r.Esquemas, ed)
	}
	return r, nil
}

func perfilDe(p PerfilInversaDTO) reverse.Perfil {
	r := reverse.Perfil{Esquemas: p.Esquemas, Nombres: p.Nombres, Exclusiones: p.Exclusiones,
		Dependencias: reverse.Dependencias{Sentido: relations.Direccion(p.Sentido), Profundidad: p.Profundidad}}
	for _, t := range p.Tipos {
		r.Tipos = append(r.Tipos, reverse.Categoria(t))
	}
	return r
}

// Proponer calcula la selección de un perfil sin crear nada.
func (s *IngenieriaInversaService) Proponer(x ProponerInversaDTO) (PropuestaInversaDTO, error) {
	di, err := s.dep()
	if err != nil {
		return PropuestaInversaDTO{}, err
	}
	fin, err := s.n.iniciarTrabajo(policy.OpImportar)
	if err != nil {
		return PropuestaInversaDTO{}, err
	}
	defer fin()
	f, err := fuenteDe(context.Background(), di, x.ProyectoID, x.ConexionID)
	if err != nil {
		return PropuestaInversaDTO{}, err
	}
	p, err := reverse.Proponer(f, perfilDe(x.Perfil))
	if err != nil {
		return PropuestaInversaDTO{}, err
	}
	id := nuevoID()
	s.guardar(id, propuestaInversa{fuente: f, p: p, proyecto: x.ProyectoID, conexion: x.ConexionID, creada: di.ahora()})
	rec := map[string]int{}
	for k, v := range p.Recuento {
		rec[string(k)] = v
	}
	return PropuestaInversaDTO{PropuestaID: id, Objetos: nonNil(p.Objetos), Dependencias: nonNil(p.Dependencias), Excluidos: nonNil(p.Excluidos),
		NoLeidas: nonNil(p.NoLeidas), Recuento: rec}, nil
}

func (s *IngenieriaInversaService) guardar(id string, p propuestaInversa) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.pps {
		if p.creada.Sub(v.creada) > vidaPropuestaInversa {
			delete(s.pps, k)
		}
	}
	for len(s.pps) >= maxPropuestasInversa {
		var vieja string
		for k, v := range s.pps {
			if vieja == "" || v.creada.Before(s.pps[vieja].creada) {
				vieja = k
			}
		}
		delete(s.pps, vieja)
	}
	s.pps[id] = p
}

func (s *IngenieriaInversaService) tomar(di *DependenciasIngenieria, id string) (propuestaInversa, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pps[id]
	if !ok || di.ahora().Sub(p.creada) > vidaPropuestaInversa {
		delete(s.pps, id)
		return propuestaInversa{}, validation.Nuevo(CodigoInversaPropuestaCaducada, nil)
	}
	return p, nil
}

// Confirmar crea un documento DBML nuevo, sin ruta, con la importación y
// guarda la referencia de la siguiente comparación. La propuesta se consume.
func (s *IngenieriaInversaService) Confirmar(x ConfirmarInversaDTO) (ResultadoInversaDTO, error) {
	di, err := s.dep()
	if err != nil {
		return ResultadoInversaDTO{}, err
	}
	fin, err := s.n.iniciarTrabajo(policy.OpImportar)
	if err != nil {
		return ResultadoInversaDTO{}, err
	}
	defer fin()
	p, err := s.tomar(di, x.PropuestaID)
	if err != nil {
		return ResultadoInversaDTO{}, err
	}
	imp := reverse.Importar(p.fuente, p.p, reverse.OpcionesImportacion{ID: "importacion:" + nuevoID(), ConexionID: p.conexion,
		Instante: di.ahora().UTC(), ConservarDefiniciones: x.ConservarDefiniciones})
	docs := &DocumentosService{n: s.n}
	nuevo, err := docs.crearSinGuarda(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		return ResultadoInversaDTO{}, err
	}
	if _, err = docs.aplicarSinGuarda(CambiosDTO{DocumentoID: nuevo.ID, RevisionBase: nuevo.Revision,
		Cambios: []CambioDTO{{Desde: 0, Hasta: 0, Texto: reverse.EmitirDBML(imp, nil)}}, Grupo: "ingenieria-inversa", Origen: string(documents.OrigenCodigo)}); err != nil {
		s.n.docs.Cerrar(nuevo.ID)
		return ResultadoInversaDTO{}, err
	}
	if err = di.guardarRegistro(context.Background(), reverse.Registro{DocumentoID: nuevo.ID, ProyectoID: p.proyecto, ConexionID: p.conexion, Importacion: imp}); err != nil {
		s.n.docs.Cerrar(nuevo.ID)
		return ResultadoInversaDTO{}, err
	}
	s.mu.Lock()
	delete(s.pps, x.PropuestaID)
	s.mu.Unlock()
	i, err := s.n.docs.Instantanea(nuevo.ID)
	if err != nil {
		return ResultadoInversaDTO{}, err
	}
	r := ResultadoInversaDTO{Documento: docs.dto(i), Vistas: []VistaInversaDTO{}}
	for _, v := range reverse.Vistas(imp) {
		r.Vistas = append(r.Vistas, VistaInversaDTO{ID: v.ID, Tipo: string(v.Tipo), Nombre: v.Nombre, Objetos: nonNil(v.Objetos)})
	}
	return r, nil
}

func diferenciaDTO(d diff.Diferencia) DiferenciaInversaDTO {
	return DiferenciaInversaDTO{ID: d.ID, Tipo: string(d.Tipo), Objeto: d.Objeto, Destino: d.Destino, ElementoTipo: d.ElementoTipo, Padre: d.Padre,
		Esquema: d.Esquema, Aspecto: d.Aspecto, Antes: d.ValorAntes, Despues: d.ValorDespues, Confianza: d.Confianza, Ambigua: d.Ambigua,
		Alternativas: d.Alternativas}
}

func (s *IngenieriaInversaService) registro(documento string) (*DependenciasIngenieria, reverse.Registro, error) {
	di, err := s.dep()
	if err != nil {
		return nil, reverse.Registro{}, err
	}
	reg, ok := di.registroDe(context.Background(), documento)
	if !ok {
		return nil, reverse.Registro{}, validation.Nuevo(CodigoInversaSinImportacion, nil)
	}
	return di, reg, nil
}

// Comparar lee la base y la compara con la importación del documento, con
// el perfil de esa importación. No modifica nada.
func (s *IngenieriaInversaService) Comparar(r RefDocumentoDTO) (ComparacionInversaDTO, error) {
	di, reg, err := s.registro(r.DocumentoID)
	if err != nil {
		return ComparacionInversaDTO{}, err
	}
	if err = s.n.exigir(policy.OpComparar); err != nil {
		return ComparacionInversaDTO{}, err
	}
	f, err := fuenteDe(context.Background(), di, reg.ProyectoID, reg.ConexionID)
	if err != nil {
		return ComparacionInversaDTO{}, err
	}
	c, err := reverse.Comparar(reg.Importacion, f)
	if err != nil {
		return ComparacionInversaDTO{}, err
	}
	out := ComparacionInversaDTO{Diferencias: []DiferenciaInversaDTO{}, NoLeidas: nonNil(c.NoLeidas), Pendientes: nonNil(c.Pendientes)}
	for _, d := range c.Diferencias {
		out.Diferencias = append(out.Diferencias, diferenciaDTO(d))
	}
	return out, nil
}

// conservacion extrae del documento actual las anotaciones que se mantienen
// al regenerarlo (notas, color y alias de tablas, y notas de columnas).
func (s *IngenieriaInversaService) conservacion(texto string) *reverse.Conservacion {
	if s.an == nil {
		return nil
	}
	m, _, err := s.an.Analizar(context.Background(), texto)
	if err != nil || m == nil {
		return nil
	}
	c := &reverse.Conservacion{Tablas: map[string]reverse.AnotacionTabla{}, Columnas: map[string]string{}}
	for _, t := range m.Tablas {
		c.Tablas[reverse.IDObjeto(reverse.CategoriaTabla, t.Esquema, t.Nombre)] = reverse.AnotacionTabla{Nota: t.Nota, Color: t.Color, Alias: t.Alias}
		for _, col := range t.Columnas {
			if col.Nota != nil {
				c.Columnas[reverse.IDColumna(t.Esquema, t.Nombre, col.Nombre)] = *col.Nota
			}
		}
	}
	return c
}

// AplicarDiferencias incorpora solo lo seleccionado a la importación y
// regenera el documento, tras un punto previo como operación de 002. Un
// renombrado solo se aplica si está confirmado; la baja de un objeto no
// leído solo se aplica si la persona la confirma (D-EJ-03). Con Simular
// devuelve lo afectado sin cambiar nada.
func (s *IngenieriaInversaService) AplicarDiferencias(x AplicarDiferenciasDTO) (AplicacionInversaDTO, error) {
	di, reg, err := s.registro(x.DocumentoID)
	if err != nil {
		return AplicacionInversaDTO{}, err
	}
	if err = s.n.exigir(policy.OpEditar); err != nil {
		return AplicacionInversaDTO{}, err
	}
	ctx := context.Background()
	inst, err := s.n.docs.Instantanea(x.DocumentoID)
	if err != nil {
		return AplicacionInversaDTO{}, err
	}
	if inst.Revision != x.RevisionBase {
		return AplicacionInversaDTO{}, validation.Nuevo(documents.CodigoConflicto, nil)
	}
	f, err := fuenteDe(ctx, di, reg.ProyectoID, reg.ConexionID)
	if err != nil {
		return AplicacionInversaDTO{}, err
	}
	c, err := reverse.Comparar(reg.Importacion, f)
	if err != nil {
		return AplicacionInversaDTO{}, err
	}
	nueva, err := reverse.Aplicar(reg.Importacion, f, c, x.Seleccion, x.Renombrados,
		reverse.OpcionesImportacion{ID: "importacion:" + nuevoID(), Instante: di.ahora().UTC(), BajasConfirmadas: x.BajasConfirmadas})
	if err != nil {
		return AplicacionInversaDTO{}, err
	}
	afectadas := reverse.Afectadas(c, x.Seleccion, x.Renombrados)
	afectadas = append(afectadas, reverse.AfectadasPorBajas(c, x.BajasConfirmadas)...)
	slices.Sort(afectadas)
	afectadas = slices.Compact(afectadas)
	if x.Simular {
		return AplicacionInversaDTO{Revision: inst.Revision, Afectadas: nonNil(afectadas)}, nil
	}
	texto := reverse.EmitirDBML(nueva, s.conservacion(inst.Texto))
	punto, err := s.n.hist.CrearPunto(ctx, x.DocumentoID, []byte(inst.Texto), history.Manual, EtiquetaPrevia)
	if err != nil {
		s.n.degradado(err)
		return AplicacionInversaDTO{}, err
	}
	docs := &DocumentosService{n: s.n}
	rev, err := docs.AplicarCambios(CambiosDTO{DocumentoID: x.DocumentoID, RevisionBase: x.RevisionBase,
		Cambios: []CambioDTO{{Desde: 0, Hasta: text.LongitudUTF16(inst.Texto), Texto: texto}}, Grupo: "ingenieria-inversa", Origen: string(documents.OrigenCodigo)})
	if err != nil {
		return AplicacionInversaDTO{}, err
	}
	anterior := reg.Importacion
	reg.Importacion = nueva
	if err = di.guardarRegistro(ctx, reg); err != nil {
		return AplicacionInversaDTO{}, err
	}
	// Lo incorporado deja de estar pendiente en el centro de avisos.
	if hs := incorporadasDe(c, x, reg, anterior); len(hs) > 0 {
		if _, err := di.Avisos.Incorporar(ctx, reg.ProyectoID, reg.ConexionID, hs); err == nil {
			di.emitirContadores()
		}
	}
	return AplicacionInversaDTO{Revision: rev.Revision, PuntoPrevioID: punto.ID, Afectadas: nonNil(afectadas)}, nil
}

// incorporadasDe devuelve las huellas de los avisos que corresponden a las
// diferencias aplicadas.
func incorporadasDe(c reverse.Comparacion, x AplicarDiferenciasDTO, reg reverse.Registro, anterior reverse.Importacion) []string {
	var r []string
	for _, d := range c.Diferencias {
		if slices.Contains(x.Seleccion, d.ID) && (d.Tipo != diff.Renombrado || slices.Contains(x.Renombrados, d.ID)) {
			r = append(r, deteccionDe(reg.ProyectoID, reg.ConexionID, d, anterior, false).Huella())
		}
	}
	return r
}

// Linaje devuelve el grafo de linaje de la importación del documento.
func (s *IngenieriaInversaService) Linaje(x LinajeInversaDTO) (GrafoLinajeDTO, error) {
	_, reg, err := s.registro(x.DocumentoID)
	if err != nil {
		return GrafoLinajeDTO{}, err
	}
	g, err := reverse.Recorrer(reg.Importacion.Linaje, x.ObjetoID, relations.Direccion(x.Sentido), x.Profundidad)
	if err != nil {
		return GrafoLinajeDTO{}, err
	}
	out := GrafoLinajeDTO{Nodos: []NodoLinajeDTO{}, Aristas: []EnlaceLinajeDTO{}}
	for _, n := range g.Nodos {
		out.Nodos = append(out.Nodos, NodoLinajeDTO(n))
	}
	for _, a := range g.Aristas {
		out.Aristas = append(out.Aristas, EnlaceLinajeDTO{Origen: a.Origen, Destino: a.Destino, Transformacion: string(a.Transformacion)})
	}
	return out, nil
}

// ColumnaBaseDTO es una columna de una vista de la base de datos.
type ColumnaBaseDTO struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Tipo   string `json:"tipo"`
}

// VistaBaseDTO es una vista importada para el diagrama, sin su definición.
type VistaBaseDTO struct {
	ID            string           `json:"id"`
	Esquema       string           `json:"esquema"`
	Nombre        string           `json:"nombre"`
	Materializada bool             `json:"materializada"`
	Columnas      []ColumnaBaseDTO `json:"columnas"`
	DependeDe     []string         `json:"dependeDe"`
}

// VistasBase devuelve las vistas de la importación del documento (RF-057a)
// sin consultar la base. Sin importación no hay vistas.
func (s *IngenieriaInversaService) VistasBase(r RefDocumentoDTO) ([]VistaBaseDTO, error) {
	_, reg, err := s.registro(r.DocumentoID)
	out := []VistaBaseDTO{}
	if validation.Es(err, CodigoInversaSinImportacion) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, v := range reverse.VistasDeBase(reg.Importacion) {
		d := VistaBaseDTO{ID: v.ID, Esquema: v.Esquema, Nombre: v.Nombre, Materializada: v.Materializada,
			Columnas: []ColumnaBaseDTO{}, DependeDe: v.DependeDe}
		for _, c := range v.Columnas {
			d.Columnas = append(d.Columnas, ColumnaBaseDTO(c))
		}
		out = append(out, d)
	}
	return out, nil
}

// Programar guarda las comprobaciones de una conexión y devuelve las tres
// próximas ejecuciones en hora local (RF-ACL-061).
func (s *IngenieriaInversaService) Programar(x ProgramarDTO) (ProgramacionEstadoDTO, error) {
	di, err := s.dep()
	if err != nil {
		return ProgramacionEstadoDTO{}, err
	}
	p := programacionDe(x)
	if err = di.programador().Registrar(p, di.ultimaEjecucion(x.ProyectoID, x.ConexionID)); err != nil {
		return ProgramacionEstadoDTO{}, err
	}
	if err = di.guardarProgramacion(context.Background(), p); err != nil {
		return ProgramacionEstadoDTO{}, err
	}
	return di.estado(x.ProyectoID, x.ConexionID), nil
}

// Pausar detiene las comprobaciones de una conexión sin perder su
// configuración (RF-059b).
func (s *IngenieriaInversaService) Pausar(r RefProgramacionDTO) (ProgramacionEstadoDTO, error) {
	return s.cambiarPausa(r, true)
}

// Reanudar reanuda las comprobaciones con el intervalo reiniciado.
func (s *IngenieriaInversaService) Reanudar(r RefProgramacionDTO) (ProgramacionEstadoDTO, error) {
	return s.cambiarPausa(r, false)
}

func (s *IngenieriaInversaService) cambiarPausa(r RefProgramacionDTO, pausar bool) (ProgramacionEstadoDTO, error) {
	di, err := s.dep()
	if err != nil {
		return ProgramacionEstadoDTO{}, err
	}
	pr := di.programador()
	p, ok := pr.Programacion(r.ConexionID, r.ProyectoID)
	if !ok {
		return ProgramacionEstadoDTO{}, validation.Nuevo(scheduling.CodigoProgramacionAusente, nil)
	}
	if pausar {
		pr.Pausar(r.ConexionID, r.ProyectoID)
	} else {
		pr.Reanudar(r.ConexionID, r.ProyectoID)
	}
	p.Pausada = pausar
	if err = di.guardarProgramacion(context.Background(), p); err != nil {
		return ProgramacionEstadoDTO{}, err
	}
	return di.estado(r.ProyectoID, r.ConexionID), nil
}
