package services

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/models"
	"diagramas/internal/policy"
	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

// CodigoSugerenciaDesconocida: la sugerencia no existe en la última consulta
// del documento (contracts/servicios.md de 006).
const CodigoSugerenciaDesconocida = "DBML-SUGERENCIA-DESCONOCIDA"

// tiempoModelo limita el análisis que piden los métodos del servicio.
const tiempoModelo = 60 * time.Second

// DocumentoRevisionDTO referencia la revisión vigente de un documento.
type DocumentoRevisionDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    *int64 `json:"revision"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *DocumentoRevisionDTO) UnmarshalJSON(d []byte) error {
	type alias DocumentoRevisionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = DocumentoRevisionDTO(a)
	return err
}

// ExtremoDTO de una relación.
type ExtremoDTO struct {
	Tabla    string   `json:"tabla"`
	Columnas []string `json:"columnas"`
}

// SugerenciaDTO es una relación sugerida con su motivo y su estado.
type SugerenciaDTO struct {
	ID      string     `json:"id"`
	Origen  ExtremoDTO `json:"origen"`
	Destino ExtremoDTO `json:"destino"`
	Motivo  string     `json:"motivo"`
	Estado  string     `json:"estado"`
}

// DecisionSugerenciaDTO decide sobre una sugerencia: aceptar, rechazar u
// ocultar.
type DecisionSugerenciaDTO struct {
	DocumentoID string `json:"documentoId"`
	ID          string `json:"id"`
	Decision    string `json:"decision"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *DecisionSugerenciaDTO) UnmarshalJSON(d []byte) error {
	type alias DecisionSugerenciaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = DecisionSugerenciaDTO(a)
	return err
}

// ExploracionDTO pide una previsualización de dependencias (RF-055b).
type ExploracionDTO struct {
	DocumentoID string   `json:"documentoId"`
	Revision    *int64   `json:"revision"`
	Origen      string   `json:"origen"`
	Profundidad int      `json:"profundidad"`
	Direccion   string   `json:"direccion"`
	Tipos       []string `json:"tipos,omitempty"`
	Esquemas    []string `json:"esquemas,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ExploracionDTO) UnmarshalJSON(d []byte) error {
	type alias ExploracionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ExploracionDTO(a)
	return err
}

// NodoExploracionDTO es una tabla de la previsualización y su nivel.
type NodoExploracionDTO struct {
	ID    string `json:"id"`
	Nivel int    `json:"nivel"`
}

// ExploracionPreviaDTO es el resultado de Explorar, sin efectos sobre la
// vista.
type ExploracionPreviaDTO struct {
	Tablas     []NodoExploracionDTO `json:"tablas"`
	Relaciones []string             `json:"relaciones"`
}

// ModeloService ofrece las sugerencias de relaciones y la exploración de
// dependencias del modelo DBML (006 T009). Las decisiones se conservan por
// documento mientras dura la sesión; su persistencia en el proyecto llega
// con T016 y T012 (contracts/modelo-proyecto.md).
type ModeloService struct {
	n  *Nucleo
	an *dbml.Analizador

	mu         sync.Mutex
	decisiones map[string]map[string]relations.Estado
	logicas    map[string][]relations.Relacion
	ultimas    map[string]map[string]relations.Sugerencia
	// archivos conserva lo leído de relaciones/<documento>.json (y, con ello,
	// lo desconocido que hay que devolver al escribir); su presencia indica
	// que el documento ya se cargó.
	archivos map[string]*models.Relaciones
	// vistasMu serializa las escrituras de vistas guardadas (014 RF-061c).
	vistasMu sync.Mutex
}

// NuevoModelo crea el servicio.
func NuevoModelo(d *Dependencias) *ModeloService {
	s := &ModeloService{n: nucleo(d), decisiones: map[string]map[string]relations.Estado{},
		logicas: map[string][]relations.Relacion{}, ultimas: map[string]map[string]relations.Sugerencia{},
		archivos: map[string]*models.Relaciones{}}
	if d != nil {
		s.an = d.ModeloDBML
	}
	return s
}

// esquema analiza la revisión vigente y devuelve su esquema con las
// relaciones lógicas aceptadas, o un esquema vacío si la fuente no compila.
func (s *ModeloService) esquema(documentoID string, revision *int64) (relations.Esquema, error) {
	if s.an == nil {
		return relations.Esquema{}, validation.Nuevo(diagrams.CodigoLenguajeNoAdmitido, map[string]string{"lenguaje": string(diagrams.LenguajeDBML)})
	}
	if _, err := s.n.docs.Instantanea(documentoID); err != nil {
		return relations.Esquema{}, err
	}
	texto, vigente := s.n.docs.Texto(documentoID)
	if revision == nil || *revision != vigente {
		return relations.Esquema{}, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoModelo)
	defer cancelar()
	m, _, err := s.an.Analizar(ctx, texto)
	if err != nil {
		return relations.Esquema{}, err
	}
	if m == nil {
		return relations.Esquema{}, nil
	}
	e := m.Esquema()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err = s.cargarRelaciones(documentoID); err != nil {
		return relations.Esquema{}, err
	}
	e.Relaciones = append(e.Relaciones, s.logicas[documentoID]...)
	return e, nil
}

func sugerenciaDTO(x relations.Sugerencia) SugerenciaDTO {
	return SugerenciaDTO{
		ID:      x.ID,
		Origen:  ExtremoDTO{Tabla: x.Relacion.Origen.Tabla, Columnas: slices.Clone(x.Relacion.Origen.Columnas)},
		Destino: ExtremoDTO{Tabla: x.Relacion.Destino.Tabla, Columnas: slices.Clone(x.Relacion.Destino.Columnas)},
		Motivo:  x.Motivo, Estado: string(x.Estado),
	}
}

// Sugerencias devuelve las sugerencias de la revisión vigente con el estado
// decidido; las aceptadas ya son relaciones lógicas y no aparecen.
func (s *ModeloService) Sugerencias(x DocumentoRevisionDTO) ([]SugerenciaDTO, error) {
	e, err := s.esquema(x.DocumentoID, x.Revision)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := relations.Sugerir(e, s.decisiones[x.DocumentoID])
	ultimas := make(map[string]relations.Sugerencia, len(lista))
	out := make([]SugerenciaDTO, 0, len(lista))
	for _, sg := range lista {
		ultimas[sg.ID] = sg
		out = append(out, sugerenciaDTO(sg))
	}
	s.ultimas[x.DocumentoID] = ultimas
	return out, nil
}

// DecidirSugerencia acepta, rechaza u oculta una sugerencia de la última
// consulta. Aceptar crea una relación lógica, nunca una clave foránea ni una
// migración, y no cambia la fuente (RF-055).
func (s *ModeloService) DecidirSugerencia(x DecisionSugerenciaDTO) (SugerenciaDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return SugerenciaDTO{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sg, ok := s.ultimas[x.DocumentoID][x.ID]
	if !ok {
		return SugerenciaDTO{}, validation.Nuevo(CodigoSugerenciaDesconocida, nil)
	}
	nueva, err := relations.Decidir(sg, relations.Decision(x.Decision))
	if err != nil {
		return SugerenciaDTO{}, err
	}
	logicas := slices.Clone(s.logicas[x.DocumentoID])
	if nueva.Estado == relations.Aceptada {
		r, errA := relations.Aceptar(sg)
		if errA != nil {
			return SugerenciaDTO{}, errA
		}
		logicas = append(logicas, r)
	}
	decisiones := maps.Clone(s.decisiones[x.DocumentoID])
	if decisiones == nil {
		decisiones = map[string]relations.Estado{}
	}
	decisiones[x.ID] = nueva.Estado
	// Primero el disco: si falla, la memoria sigue igual que el archivo.
	if err = s.persistirRelaciones(x.DocumentoID, logicas, decisiones); err != nil {
		return SugerenciaDTO{}, err
	}
	s.logicas[x.DocumentoID] = logicas
	s.decisiones[x.DocumentoID] = decisiones
	s.ultimas[x.DocumentoID][x.ID] = nueva
	return sugerenciaDTO(nueva), nil
}

// Explorar devuelve la previsualización de dependencias desde una tabla,
// sin efectos sobre ninguna vista (RF-055b, CA-055c).
func (s *ModeloService) Explorar(x ExploracionDTO) (ExploracionPreviaDTO, error) {
	e, err := s.esquema(x.DocumentoID, x.Revision)
	if err != nil {
		return ExploracionPreviaDTO{}, err
	}
	tipos := make([]relations.TipoRelacion, len(x.Tipos))
	for i, t := range x.Tipos {
		tipos[i] = relations.TipoRelacion(t)
	}
	if slices.Contains(x.Tipos, string(relations.Sugerida)) {
		s.mu.Lock()
		for _, sg := range relations.Sugerir(e, s.decisiones[x.DocumentoID]) {
			if sg.Estado == relations.Propuesta {
				e.Relaciones = append(e.Relaciones, sg.Relacion)
			}
		}
		s.mu.Unlock()
	}
	r, err := relations.Explorar(e, relations.Exploracion{
		Origen: x.Origen, Profundidad: x.Profundidad, Direccion: relations.Direccion(x.Direccion), Tipos: tipos, Esquemas: x.Esquemas,
	})
	if err != nil {
		return ExploracionPreviaDTO{}, err
	}
	out := ExploracionPreviaDTO{Tablas: make([]NodoExploracionDTO, 0, len(r.Tablas)), Relaciones: r.Relaciones}
	if out.Relaciones == nil {
		out.Relaciones = []string{}
	}
	for _, n := range r.Tablas {
		out.Tablas = append(out.Tablas, NodoExploracionDTO{ID: n.ID, Nivel: n.Nivel})
	}
	return out, nil
}
