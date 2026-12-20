package services

import (
	"context"

	"diagramas/internal/backups"
	"diagramas/internal/policy"
)

// CrearCopiaDTO pide una copia de un proyecto abierto.
type CrearCopiaDTO struct {
	ProyectoID string `json:"proyectoId"`
	Destino    string `json:"destino"`
	Cifrar     bool   `json:"cifrar,omitempty"`
	Contrasena string `json:"contrasena,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CrearCopiaDTO) UnmarshalJSON(d []byte) error {
	type alias CrearCopiaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CrearCopiaDTO(a)
	return err
}

// CopiaRefDTO identifica una copia; la contraseña solo si está cifrada y
// no se guardó en el llavero.
type CopiaRefDTO struct {
	CopiaID    string `json:"copiaId"`
	Contrasena string `json:"contrasena,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CopiaRefDTO) UnmarshalJSON(d []byte) error {
	type alias CopiaRefDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CopiaRefDTO(a)
	return err
}

// RestaurarCopiaDTO restaura en una carpeta nueva.
type RestaurarCopiaDTO struct {
	CopiaID    string `json:"copiaId"`
	Destino    string `json:"destino"`
	Contrasena string `json:"contrasena,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RestaurarCopiaDTO) UnmarshalJSON(d []byte) error {
	type alias RestaurarCopiaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RestaurarCopiaDTO(a)
	return err
}

// CopiaDTO es una copia registrada.
type CopiaDTO struct {
	ID         string `json:"id"`
	ProyectoID string `json:"proyectoId"`
	Ruta       string `json:"ruta"`
	Creada     string `json:"creada"`
	Estado     string `json:"estado"`
	Cifrada    bool   `json:"cifrada"`
}

// RestauracionDTO es el proyecto independiente restaurado.
type RestauracionDTO struct {
	Carpeta      string `json:"carpeta"`
	ProyectoID   string `json:"proyectoId"`
	Dependencias int    `json:"dependencias"`
}

func copiaDTO(c backups.Copia) CopiaDTO {
	return CopiaDTO{ID: c.ID, ProyectoID: c.ProyectoID, Ruta: c.Ruta, Creada: c.Creada, Estado: c.Estado, Cifrada: c.Cifrada}
}

// CopiasService crea, verifica y restaura copias (RF-082).
type CopiasService struct{ n *Nucleo }

// NuevoCopias crea el servicio.
func NuevoCopias(d *Dependencias) *CopiasService { return &CopiasService{n: nucleo(d)} }

// Crear copia el proyecto abierto en destino.
func (s *CopiasService) Crear(c CrearCopiaDTO) (CopiaDTO, error) {
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return CopiaDTO{}, err
	}
	cp, err := s.n.copias.Crear(context.Background(), backups.Solicitud{Origen: p.raiz, Destino: c.Destino, Cifrar: c.Cifrar, Contrasena: c.Contrasena})
	return copiaDTO(cp), err
}

// Listar devuelve las copias del proyecto.
func (s *CopiasService) Listar(r ProyectoRefDTO) ([]CopiaDTO, error) {
	cs, err := s.n.copias.Listar(context.Background(), r.ProyectoID)
	if err != nil {
		return nil, err
	}
	out := make([]CopiaDTO, 0, len(cs))
	for _, c := range cs {
		out = append(out, copiaDTO(c))
	}
	return out, nil
}

// Verificar comprueba la copia sin restaurarla.
func (s *CopiasService) Verificar(r CopiaRefDTO) error {
	return s.n.copias.Verificar(context.Background(), r.CopiaID, r.Contrasena)
}

// Restaurar crea un proyecto independiente a partir de la copia.
func (s *CopiasService) Restaurar(r RestaurarCopiaDTO) (RestauracionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return RestauracionDTO{}, err
	}
	ctx := context.Background()
	c, err := s.n.copias.Buscar(ctx, r.CopiaID)
	if err != nil {
		return RestauracionDTO{}, err
	}
	res, err := s.n.copias.Restaurar(ctx, c.Ruta, r.Destino, r.Contrasena)
	return RestauracionDTO{Carpeta: res.Carpeta, ProyectoID: res.ProyectoID, Dependencias: len(res.Dependencias)}, err
}
