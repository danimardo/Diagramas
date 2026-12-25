package services

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// Comparaciones guardadas (RF-062j): el resultado y la estructura comparada se
// guardan en el proyecto y se reabren sin las fuentes, solo para consultarlos.

const carpetaComparaciones = "comparaciones"

// CodigoCmpNombreNoValido rechaza un nombre vacío o demasiado largo.
const CodigoCmpNombreNoValido = "CMP-NOMBRE-NO-VALIDO"

// GuardarComparacionDTO guarda una comparación con un nombre.
type GuardarComparacionDTO struct {
	ProyectoID    string `json:"proyectoId"`
	ComparacionID string `json:"comparacionId"`
	Nombre        string `json:"nombre"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *GuardarComparacionDTO) UnmarshalJSON(d []byte) error {
	type alias GuardarComparacionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = GuardarComparacionDTO(a)
	return err
}

// RefGuardadaDTO identifica una comparación guardada.
type RefGuardadaDTO struct {
	ProyectoID string `json:"proyectoId"`
	ID         string `json:"id"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefGuardadaDTO) UnmarshalJSON(d []byte) error {
	type alias RefGuardadaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefGuardadaDTO(a)
	return err
}

// ResumenGuardadaDTO es una entrada de la lista.
type ResumenGuardadaDTO struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Creada string `json:"creada"` // UTC, RFC 3339
}

// ComparacionGuardadaDTO es una comparación guardada completa.
type ComparacionGuardadaDTO struct {
	ID          string         `json:"id"`
	Nombre      string         `json:"nombre"`
	Creada      string         `json:"creada"`
	Comparacion ComparacionDTO `json:"comparacion"`
}

// Guardar conserva en el proyecto una comparación viva.
func (s *ComparacionService) Guardar(x GuardarComparacionDTO) (ResumenGuardadaDTO, error) {
	var r ResumenGuardadaDTO
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return r, err
	}
	dm, err := s.dep()
	if err != nil {
		return r, err
	}
	nombre := strings.TrimSpace(x.Nombre)
	if nombre == "" || utf8.RuneCountInString(nombre) > 120 {
		return r, validation.Nuevo(CodigoCmpNombreNoValido, nil)
	}
	c, err := s.viva(dm, x.ComparacionID)
	if err != nil {
		return r, err
	}
	if c.ProyectoID != x.ProyectoID {
		return r, validation.Nuevo(CodigoCmpNoEncontrada, nil)
	}
	dm.mu.Lock()
	dto := c.dto(dm)
	dm.mu.Unlock()
	g := ComparacionGuardadaDTO{ID: nuevoIDMig("cmg"), Nombre: nombre, Creada: dm.ahora().Format(time.RFC3339), Comparacion: dto}
	if err = s.n.guardarJSON(x.ProyectoID, carpetaComparaciones, g.ID, g); err != nil {
		return r, err
	}
	return ResumenGuardadaDTO{ID: g.ID, Nombre: g.Nombre, Creada: g.Creada}, nil
}

// Guardadas lista las comparaciones del proyecto, la más reciente primero.
func (s *ComparacionService) Guardadas(x ProyectoRefDTO) ([]ResumenGuardadaDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return nil, err
	}
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return nil, err
	}
	r := []ResumenGuardadaDTO{}
	ents, _ := os.ReadDir(filepath.Join(p.raiz, carpetaComparaciones))
	for _, e := range ents {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() {
			continue
		}
		var g ComparacionGuardadaDTO
		if s.n.leerJSON(x.ProyectoID, carpetaComparaciones, id, &g) == nil && g.ID == id {
			r = append(r, ResumenGuardadaDTO{ID: g.ID, Nombre: g.Nombre, Creada: g.Creada})
		}
	}
	slices.SortFunc(r, func(a, b ResumenGuardadaDTO) int {
		return cmp.Or(cmp.Compare(b.Creada, a.Creada), cmp.Compare(a.Nombre, b.Nombre))
	})
	return r, nil
}

// Abrir devuelve una comparación guardada sin leer ninguna fuente.
func (s *ComparacionService) Abrir(x RefGuardadaDTO) (ComparacionGuardadaDTO, error) {
	var g ComparacionGuardadaDTO
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return g, err
	}
	if err := s.n.leerJSON(x.ProyectoID, carpetaComparaciones, x.ID, &g); err != nil {
		return ComparacionGuardadaDTO{}, validation.Nuevo(CodigoCmpNoEncontrada, nil)
	}
	return g, nil
}
