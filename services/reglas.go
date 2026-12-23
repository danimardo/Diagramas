package services

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/preferences"
	"diagramas/internal/validation"
)

// Códigos de ReglasService (004, contracts/servicios.md).
const (
	CodigoReglaNoDesactivable       = "REGLA-NO-DESACTIVABLE"
	CodigoReglaDesconocida          = "REGLA-DESCONOCIDA"
	CodigoReglaLenguajeSinAdaptador = "REGLA-LENGUAJE-SIN-ADAPTADOR"
)

const (
	maxLenguajeRegla = 32
	maxCodigoRegla   = 64
)

// activacionReglas guarda qué reglas desactivó la persona, por lenguaje y
// código, en el almacén de preferencias de 001 (RF-050). Sin almacén (pruebas
// sin preferencias) vive en memoria.
type activacionReglas struct {
	almacen *preferences.Servicio
	mu      sync.Mutex
	apag    map[string]bool
}

func (a *activacionReglas) fijar(lenguaje, codigo string, activa bool) error {
	if a.almacen != nil {
		return a.almacen.FijarRegla(lenguaje, codigo, activa)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.apag == nil {
		a.apag = map[string]bool{}
	}
	if activa {
		delete(a.apag, lenguaje+"/"+codigo)
	} else {
		a.apag[lenguaje+"/"+codigo] = true
	}
	return nil
}

// apagadas devuelve una copia de las reglas desactivadas como «lenguaje/código».
func (a *activacionReglas) apagadas() map[string]bool {
	if a.almacen != nil {
		return a.almacen.ReglasDesactivadas()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return maps.Clone(a.apag)
}

// reglasDe devuelve la activación compartida por los servicios de 004.
func reglasDe(d *Dependencias) *activacionReglas {
	if d == nil {
		return &activacionReglas{}
	}
	d.onceReglas.Do(func() { d.reglas = &activacionReglas{almacen: d.Preferencias} })
	return d.reglas
}

// LenguajeReglasDTO es la entrada de Listar.
type LenguajeReglasDTO struct {
	Lenguaje string `json:"lenguaje"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *LenguajeReglasDTO) UnmarshalJSON(d []byte) error {
	type alias LenguajeReglasDTO
	a, err := decodificar[alias](d, topeRef)
	*x = LenguajeReglasDTO(a)
	return err
}

// ActivarReglaDTO es la entrada de Activar.
type ActivarReglaDTO struct {
	Lenguaje string `json:"lenguaje"`
	Codigo   string `json:"codigo"`
	Activa   bool   `json:"activa"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ActivarReglaDTO) UnmarshalJSON(d []byte) error {
	type alias ActivarReglaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ActivarReglaDTO(a)
	return err
}

// ReglaCalidadDTO es una regla del adaptador con su estado de activación.
type ReglaCalidadDTO struct {
	Lenguaje           string `json:"lenguaje"`
	Codigo             string `json:"codigo"`
	GravedadPorDefecto string `json:"gravedadPorDefecto"`
	Desactivable       bool   `json:"desactivable"`
	Activa             bool   `json:"activa"`
}

// ReglasService lista y activa las reglas de calidad por lenguaje (RF-050, 004 T012).
type ReglasService struct {
	reg *languages.Registro
	act *activacionReglas
}

// NuevoReglas crea el servicio. Los adaptadores se registran en Dependencias.Lenguajes.
func NuevoReglas(d *Dependencias) *ReglasService {
	reg := languages.NuevoRegistro()
	if d != nil && d.Lenguajes != nil {
		reg = d.Lenguajes
	}
	return &ReglasService{reg: reg, act: reglasDe(d)}
}

func (s *ReglasService) reglas(lenguaje string) ([]languages.ReglaCalidad, error) {
	if err := validation.TextoMax("lenguaje", lenguaje, maxLenguajeRegla); err != nil {
		return nil, err
	}
	l, ok := s.reg.Obtener(diagrams.Lenguaje(lenguaje))
	if !ok {
		return nil, validation.Nuevo(CodigoReglaLenguajeSinAdaptador, map[string]string{"lenguaje": lenguaje})
	}
	rs := slices.Clone(l.Reglas())
	slices.SortFunc(rs, func(a, b languages.ReglaCalidad) int { return strings.Compare(a.Codigo, b.Codigo) })
	return rs, nil
}

func (s *ReglasService) dto(lenguaje string, r languages.ReglaCalidad, apagadas map[string]bool) ReglaCalidadDTO {
	return ReglaCalidadDTO{Lenguaje: lenguaje, Codigo: r.Codigo, GravedadPorDefecto: string(r.GravedadPorDefecto),
		Desactivable: r.Desactivable, Activa: !apagadas[lenguaje+"/"+r.Codigo]}
}

// Listar devuelve las reglas del lenguaje con su estado de activación.
func (s *ReglasService) Listar(x LenguajeReglasDTO) ([]ReglaCalidadDTO, error) {
	rs, err := s.reglas(x.Lenguaje)
	if err != nil {
		return nil, err
	}
	out := make([]ReglaCalidadDTO, 0, len(rs))
	apagadas := s.act.apagadas()
	for _, r := range rs {
		out = append(out, s.dto(x.Lenguaje, r, apagadas))
	}
	return out, nil
}

// Activar activa o desactiva una regla. Una regla no desactivable se rechaza
// con REGLA-NO-DESACTIVABLE y no cambia.
func (s *ReglasService) Activar(x ActivarReglaDTO) (ReglaCalidadDTO, error) {
	if err := validation.TextoMax("codigo", x.Codigo, maxCodigoRegla); err != nil {
		return ReglaCalidadDTO{}, err
	}
	rs, err := s.reglas(x.Lenguaje)
	if err != nil {
		return ReglaCalidadDTO{}, err
	}
	i := slices.IndexFunc(rs, func(r languages.ReglaCalidad) bool { return r.Codigo == x.Codigo })
	if i < 0 {
		return ReglaCalidadDTO{}, validation.Nuevo(CodigoReglaDesconocida, map[string]string{"codigo": x.Codigo})
	}
	if !x.Activa && !rs[i].Desactivable {
		return ReglaCalidadDTO{}, validation.Nuevo(CodigoReglaNoDesactivable, map[string]string{"codigo": x.Codigo})
	}
	if err := s.act.fijar(x.Lenguaje, x.Codigo, x.Activa); err != nil {
		return ReglaCalidadDTO{}, err
	}
	return s.dto(x.Lenguaje, rs[i], s.act.apagadas()), nil
}
