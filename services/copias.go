package services

import (
	"context"
	"strings"

	"diagramas/internal/backups"
	"diagramas/internal/policy"
	"diagramas/internal/trust"
)

// CrearCopiaDTO pide una copia de un proyecto abierto.
type CrearCopiaDTO struct {
	ProyectoID string `json:"proyectoId"`
	Destino    string `json:"destino"`
	Cifrar     bool   `json:"cifrar,omitempty"`
	Contrasena string `json:"contrasena,omitempty"`
	// IncluirVinculados es la inclusión explícita de RF-082; por omisión no.
	IncluirVinculados bool `json:"incluirVinculados,omitempty"`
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
	// Dependencias: archivos vinculados que no han entrado en la copia recién
	// creada (CA-082). Listar no las informa.
	Dependencias int `json:"dependencias,omitempty"`
	// Omitidos: referencias de ingeniería que no han entrado en la copia
	// recién creada (RF-082). Listar no las informa.
	Omitidos []OmitidoDTO `json:"omitidos,omitempty"`
}

func omitidosDTO(i backups.Informe) []OmitidoDTO {
	var r []OmitidoDTO
	for _, e := range i.Omitidas() {
		r = append(r, OmitidoDTO{Ruta: e.Ruta, Motivo: e.Motivo})
	}
	return r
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
	// Copiar está permitido siempre (RF-130); se cuenta como trabajo en curso.
	fin, err := s.n.iniciarTrabajo(policy.OpExportarCopia)
	if err != nil {
		return CopiaDTO{}, err
	}
	defer fin()
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return CopiaDTO{}, err
	}
	ctx := context.Background()
	sol := backups.Solicitud{Origen: p.raiz, Destino: c.Destino, Cifrar: c.Cifrar, Contrasena: c.Contrasena}
	if c.IncluirVinculados {
		sol.Vinculados = s.n.vinculadosLegibles(ctx, p)
	}
	cp, err := s.n.copias.Crear(ctx, sol)
	out := copiaDTO(cp)
	out.Omitidos = omitidosDTO(cp.Informe)
	// Una copia completa retira el aviso de la automática; si le falta algo,
	// lo dice la respuesta.
	if cp.Ruta != "" && len(out.Omitidos) == 0 {
		s.n.anotarOmitidos(CopiaOmitidosEventoDTO{ProyectoID: p.id, Nombre: s.n.nombreProyecto(p)})
	}
	out.Dependencias = len(cp.Informe.Dependencias)
	for _, e := range cp.Informe.Inaccesibles {
		if strings.HasPrefix(e.Ruta, "vinculados/") {
			out.Dependencias++
		}
	}
	return out, err
}

// vinculadosLegibles son las rutas locales de los documentos vinculados del
// proyecto con permiso de lectura concedido (RF-022). El resto queda como
// dependencia de la copia.
func (n *Nucleo) vinculadosLegibles(ctx context.Context, p *proyectoAbierto) map[string]string {
	rutas := map[string]string{}
	for _, d := range p.m.Documentos {
		if !d.Vinculado {
			continue
		}
		ruta, ok, err := n.vinculos.Ruta(ctx, d.ID)
		if err != nil {
			n.degradado(err)
			continue
		}
		if ok && n.confianza.Permite(ctx, p.id, ruta, trust.Lectura) {
			rutas[d.ID] = ruta
		}
	}
	return rutas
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
	fin, err := s.n.iniciarTrabajo(policy.OpEditar)
	if err != nil {
		return RestauracionDTO{}, err
	}
	defer fin()
	ctx := context.Background()
	c, err := s.n.copias.Buscar(ctx, r.CopiaID)
	if err != nil {
		return RestauracionDTO{}, err
	}
	res, err := s.n.copias.Restaurar(ctx, c.Ruta, r.Destino, r.Contrasena)
	return RestauracionDTO{Carpeta: res.Carpeta, ProyectoID: res.ProyectoID, Dependencias: len(res.Dependencias)}, err
}
