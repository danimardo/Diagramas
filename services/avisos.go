package services

import (
	"context"
	"time"

	"diagramas/internal/notices"
	"diagramas/internal/validation"
)

// FiltroAvisosDTO filtra la lista. Estado vacío son los pendientes;
// "resuelto" es el historial.
type FiltroAvisosDTO struct {
	ProyectoID  string `json:"proyectoId,omitempty"`
	ConexionID  string `json:"conexionId,omitempty"`
	Estado      string `json:"estado,omitempty"`
	Importancia string `json:"importancia,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *FiltroAvisosDTO) UnmarshalJSON(d []byte) error {
	type alias FiltroAvisosDTO
	a, err := decodificar[alias](d, topeRef)
	*x = FiltroAvisosDTO(a)
	return err
}

// AvisoDTO es un aviso agrupado.
type AvisoDTO struct {
	ID                       string   `json:"id"`
	ProyectoID               string   `json:"proyectoId"`
	ConexionID               string   `json:"conexionId"`
	Objeto                   string   `json:"objeto"`
	ElementoTipo             string   `json:"elementoTipo"`
	Tipo                     string   `json:"tipo"`
	Aspecto                  string   `json:"aspecto,omitempty"`
	Antes                    string   `json:"antes,omitempty"`
	Despues                  string   `json:"despues,omitempty"`
	Importancia              string   `json:"importancia"`
	Reglas                   []string `json:"reglas"`
	Predeterminada           bool     `json:"predeterminada"`
	Dependientes             int      `json:"dependientes"`
	DependenciasDesconocidas bool     `json:"dependenciasDesconocidas"`
	Primera                  string   `json:"primera"`
	Ultima                   string   `json:"ultima"`
	Repeticiones             int      `json:"repeticiones"`
	Estado                   string   `json:"estado"`
	Resolucion               string   `json:"resolucion,omitempty"`
	ResueltoEn               string   `json:"resueltoEn,omitempty"`
}

func avisoDTO(a notices.Aviso) AvisoDTO {
	r := AvisoDTO{ID: a.ID, ProyectoID: a.ProyectoID, ConexionID: a.ConexionID, Objeto: a.Objeto, ElementoTipo: a.ElementoTipo, Tipo: a.Tipo,
		Aspecto: a.Aspecto, Antes: a.Antes, Despues: a.Despues, Importancia: string(a.Importancia), Reglas: nonNil(a.Reglas),
		Predeterminada: a.Predeterminada, Dependientes: a.Dependientes, DependenciasDesconocidas: a.DependenciasDesconocidas,
		Primera: a.Primera.UTC().Format(time.RFC3339), Ultima: a.Ultima.UTC().Format(time.RFC3339), Repeticiones: a.Repeticiones,
		Estado: a.Estado, Resolucion: a.Resolucion}
	if !a.ResueltoEn.IsZero() {
		r.ResueltoEn = a.ResueltoEn.UTC().Format(time.RFC3339)
	}
	return r
}

// ResolverAvisoDTO cierra un aviso con su motivo.
type ResolverAvisoDTO struct {
	ID     string `json:"id"`
	Motivo string `json:"motivo"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ResolverAvisoDTO) UnmarshalJSON(d []byte) error {
	type alias ResolverAvisoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ResolverAvisoDTO(a)
	return err
}

// DescartarAvisoDTO descarta un aviso y crea la exclusión elegida.
type DescartarAvisoDTO struct {
	ID    string `json:"id"`
	Modo  string `json:"modo"`
	Hasta string `json:"hasta,omitempty"`
	// Motivo es una nota opcional de la persona.
	Motivo string `json:"motivo,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *DescartarAvisoDTO) UnmarshalJSON(d []byte) error {
	type alias DescartarAvisoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = DescartarAvisoDTO(a)
	return err
}

// RefProyectoAvisosDTO identifica un proyecto.
type RefProyectoAvisosDTO struct {
	ProyectoID string `json:"proyectoId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefProyectoAvisosDTO) UnmarshalJSON(d []byte) error {
	type alias RefProyectoAvisosDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefProyectoAvisosDTO(a)
	return err
}

// ReglaAvisoDTO es una regla de importancia.
type ReglaAvisoDTO struct {
	ID          string `json:"id,omitempty"`
	ProyectoID  string `json:"proyectoId"`
	Ambito      string `json:"ambito"`
	Objetivo    string `json:"objetivo,omitempty"`
	TipoCambio  string `json:"tipoCambio,omitempty"`
	Importancia string `json:"importancia"`
	Prioridad   int    `json:"prioridad,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ReglaAvisoDTO) UnmarshalJSON(d []byte) error {
	type alias ReglaAvisoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ReglaAvisoDTO(a)
	return err
}

// BorrarReglaDTO identifica una regla.
type BorrarReglaDTO struct {
	ProyectoID string `json:"proyectoId"`
	ID         string `json:"id"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *BorrarReglaDTO) UnmarshalJSON(d []byte) error {
	type alias BorrarReglaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = BorrarReglaDTO(a)
	return err
}

// BorrarExclusionDTO identifica una exclusión.
type BorrarExclusionDTO struct {
	ProyectoID string `json:"proyectoId"`
	ID         string `json:"id"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *BorrarExclusionDTO) UnmarshalJSON(d []byte) error {
	type alias BorrarExclusionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = BorrarExclusionDTO(a)
	return err
}

// ExclusionAvisoDTO es una exclusión personal.
type ExclusionAvisoDTO struct {
	ID         string `json:"id"`
	ProyectoID string `json:"proyectoId"`
	ConexionID string `json:"conexionId"`
	Modo       string `json:"modo"`
	Objeto     string `json:"objeto"`
	TipoCambio string `json:"tipoCambio"`
	Hasta      string `json:"hasta,omitempty"`
	Motivo     string `json:"motivo,omitempty"`
	Creada     string `json:"creada"`
}

// maxHorasRecordatorio es un año, el mismo tope que admite el almacén.
const maxHorasRecordatorio = 365 * 24

// RecordatorioDTO es cada cuántas horas se recuerda un aviso pendiente de una
// importancia (RF-059h). Cero es sin recordatorio.
type RecordatorioDTO struct {
	Importancia string `json:"importancia"`
	Horas       int    `json:"horas"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RecordatorioDTO) UnmarshalJSON(d []byte) error {
	type alias RecordatorioDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RecordatorioDTO(a)
	return err
}

// AvisosService expone el centro de avisos de 014. Las exclusiones solo
// afectan a los avisos: la comparación manual muestra todo.
type AvisosService struct{ d *Dependencias }

// NuevoAvisos crea el servicio.
func NuevoAvisos(d *Dependencias) *AvisosService { return &AvisosService{d: d} }

func (s *AvisosService) dep() (*DependenciasIngenieria, error) { return ingenieriaDe(s.d) }

// Listar devuelve los avisos pendientes o el historial.
func (s *AvisosService) Listar(f FiltroAvisosDTO) ([]AvisoDTO, error) {
	di, err := s.dep()
	if err != nil {
		return nil, err
	}
	out := []AvisoDTO{}
	for _, a := range di.Avisos.Listar(notices.Filtro{Proyecto: f.ProyectoID, ConexionID: f.ConexionID, Estado: f.Estado, Importancia: notices.Importancia(f.Importancia)}) {
		out = append(out, avisoDTO(a))
	}
	return out, nil
}

// Resolver cierra un aviso con su motivo.
func (s *AvisosService) Resolver(x ResolverAvisoDTO) error {
	di, err := s.dep()
	if err != nil {
		return err
	}
	if err = di.Avisos.Resolver(context.Background(), x.ID, x.Motivo); err == nil {
		di.emitirContadores()
	}
	return err
}

// Descartar resuelve el aviso como descartado y crea la exclusión elegida:
// durante un plazo, mientras la diferencia sea idéntica o permanente.
func (s *AvisosService) Descartar(x DescartarAvisoDTO) error {
	di, err := s.dep()
	if err != nil {
		return err
	}
	var hasta time.Time
	if x.Hasta != "" {
		if hasta, err = time.Parse(time.RFC3339, x.Hasta); err != nil {
			return validation.Nuevo(notices.CodigoExclusionNoValida, map[string]string{"campo": "hasta"})
		}
	}
	if err = di.Avisos.Descartar(context.Background(), x.ID, x.Modo, hasta, x.Motivo); err == nil {
		di.emitirContadores()
	}
	return err
}

// Reglas devuelve las reglas de importancia de un proyecto.
func (s *AvisosService) Reglas(r RefProyectoAvisosDTO) ([]ReglaAvisoDTO, error) {
	di, err := s.dep()
	if err != nil {
		return nil, err
	}
	out := []ReglaAvisoDTO{}
	for _, x := range di.Avisos.Reglas(r.ProyectoID) {
		out = append(out, ReglaAvisoDTO{ID: x.ID, ProyectoID: x.ProyectoID, Ambito: x.Ambito, Objetivo: x.Objetivo, TipoCambio: x.TipoCambio,
			Importancia: string(x.Importancia), Prioridad: x.Prioridad})
	}
	return out, nil
}

// GuardarRegla crea o actualiza una regla.
func (s *AvisosService) GuardarRegla(x ReglaAvisoDTO) error {
	di, err := s.dep()
	if err != nil {
		return err
	}
	return di.Avisos.GuardarRegla(context.Background(), notices.Regla{ID: x.ID, ProyectoID: x.ProyectoID, Ambito: x.Ambito, Objetivo: x.Objetivo,
		TipoCambio: x.TipoCambio, Importancia: notices.Importancia(x.Importancia), Prioridad: x.Prioridad})
}

// BorrarRegla elimina una regla.
func (s *AvisosService) BorrarRegla(x BorrarReglaDTO) error {
	di, err := s.dep()
	if err != nil {
		return err
	}
	return di.Avisos.BorrarRegla(context.Background(), x.ProyectoID, x.ID)
}

// Exclusiones devuelve las exclusiones vigentes de un proyecto.
func (s *AvisosService) Exclusiones(r RefProyectoAvisosDTO) ([]ExclusionAvisoDTO, error) {
	di, err := s.dep()
	if err != nil {
		return nil, err
	}
	out := []ExclusionAvisoDTO{}
	for _, x := range di.Avisos.Exclusiones(r.ProyectoID) {
		e := ExclusionAvisoDTO{ID: x.ID, ProyectoID: x.ProyectoID, ConexionID: x.ConexionID, Modo: x.Modo, Objeto: x.Objeto, TipoCambio: x.TipoCambio,
			Motivo: x.Motivo, Creada: x.Creada.UTC().Format(time.RFC3339)}
		if !x.Hasta.IsZero() {
			e.Hasta = x.Hasta.UTC().Format(time.RFC3339)
		}
		out = append(out, e)
	}
	return out, nil
}

// BorrarExclusion elimina una exclusión: la siguiente comprobación vuelve a
// avisar si la diferencia persiste.
func (s *AvisosService) BorrarExclusion(x BorrarExclusionDTO) error {
	di, err := s.dep()
	if err != nil {
		return err
	}
	return di.Avisos.BorrarExclusion(context.Background(), x.ProyectoID, x.ID)
}

// ConfiguracionRecordatorios devuelve el recordatorio de cada importancia.
// Vale para todos los proyectos de esta cuenta.
func (s *AvisosService) ConfiguracionRecordatorios() ([]RecordatorioDTO, error) {
	di, err := s.dep()
	if err != nil {
		return nil, err
	}
	out := []RecordatorioDTO{}
	for _, i := range []notices.Importancia{notices.Alta, notices.Media, notices.Baja, notices.Informativa} {
		out = append(out, RecordatorioDTO{Importancia: string(i), Horas: int(di.Avisos.IntervaloRecordatorio(i) / time.Hour)})
	}
	return out, nil
}

// ConfigurarRecordatorio activa o desactiva el recordatorio de una
// importancia.
func (s *AvisosService) ConfigurarRecordatorio(x RecordatorioDTO) error {
	di, err := s.dep()
	if err != nil {
		return err
	}
	// El rango se comprueba antes de convertir: las horas podrían desbordar.
	if x.Horas < 0 || x.Horas > maxHorasRecordatorio {
		return validation.Nuevo(notices.CodigoResolucionNoValida, map[string]string{"campo": "horas"})
	}
	return di.Avisos.ConfigurarRecordatorio(context.Background(), notices.Importancia(x.Importancia), time.Duration(x.Horas)*time.Hour)
}
