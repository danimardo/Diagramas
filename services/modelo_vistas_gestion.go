package services

// 014 RF-061c · Renombrar y borrar vistas guardadas (aprobado por el promotor
// el 22-12-2026). Ninguna de las dos acciones toca la fuente ni las demás
// vistas, y ambas sirven también para un documento sin abrir (explorador).

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"diagramas/internal/documents"
	"diagramas/internal/models"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/recovery"
	"diagramas/internal/validation"
)

// CodigoVistaNombreVacio: el nombre de una vista no puede quedar en blanco.
const CodigoVistaNombreVacio = "DBML-VISTA-NOMBRE-VACIO"

// EventoVistaCambio avisa a todas las ventanas de que una vista se guardó, se
// renombró o se borró, para que releean su selector y el explorador (005 RF-017).
const EventoVistaCambio = "modelo:vista"

// VistaCambioDTO es la carga de modelo:vista.
type VistaCambioDTO struct {
	DocumentoID string `json:"documentoId"`
	VistaID     string `json:"vistaId"`
	Borrada     bool   `json:"borrada"`
}

// VistaExploradorDTO identifica una vista sin exigir la revisión del
// documento, que puede estar sin abrir.
type VistaExploradorDTO struct {
	DocumentoID string `json:"documentoId"`
	VistaID     string `json:"vistaId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *VistaExploradorDTO) UnmarshalJSON(d []byte) error {
	type alias VistaExploradorDTO
	a, err := decodificar[alias](d, topeRef)
	*x = VistaExploradorDTO(a)
	return err
}

// RenombrarVistaDTO es el nombre nuevo de una vista.
type RenombrarVistaDTO struct {
	DocumentoID string `json:"documentoId"`
	VistaID     string `json:"vistaId"`
	Nombre      string `json:"nombre"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RenombrarVistaDTO) UnmarshalJSON(d []byte) error {
	type alias RenombrarVistaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RenombrarVistaDTO(a)
	return err
}

// vistaEscribible localiza una vista que se puede modificar: proyecto con
// escritura (y documento, si está abierto) y archivo legible que declara esa
// misma vista y ese documento.
func (s *ModeloService) vistaEscribible(documentoID, vistaID string) (*proyectoAbierto, *models.VistaGuardada, string, error) {
	p := s.n.proyectoConDocumento(documentoID)
	if p == nil {
		return nil, nil, "", validation.Nuevo(CodigoVistaSinProyecto, nil)
	}
	if _, err := s.n.docs.Instantanea(documentoID); err == nil {
		if _, err = s.raizEscritura(documentoID); err != nil {
			return nil, nil, "", err
		}
	}
	if motivo := s.n.motivoRestriccion(context.Background(), p); motivo != "" {
		return nil, nil, "", validation.Nuevo(documents.CodigoSoloLectura, map[string]string{"motivo": motivo})
	}
	_, v, abs, err := s.leerVista(documentoID, vistaID)
	if err != nil {
		return nil, nil, "", err
	}
	if v.ID != vistaID || v.Documento != documentoID {
		return nil, nil, "", validation.Nuevo(models.CodigoVistaIlegible, map[string]string{"motivo": "id"})
	}
	return p, v, abs, nil
}

// RenombrarVista cambia solo el nombre de la vista. Como al crear, se recortan
// los espacios, no se admite en blanco y sí repetido.
func (s *ModeloService) RenombrarVista(x RenombrarVistaDTO) error {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return err
	}
	nombre := strings.TrimSpace(x.Nombre)
	if nombre == "" {
		return validation.Nuevo(CodigoVistaNombreVacio, nil)
	}
	s.vistasMu.Lock()
	defer s.vistasMu.Unlock()
	p, v, abs, err := s.vistaEscribible(x.DocumentoID, x.VistaID)
	if err != nil {
		return err
	}
	previo, err := os.ReadFile(abs) //nolint:gosec // ruta del manifiesto validada dentro de la raíz
	if err != nil {
		return err
	}
	v.Nombre = nombre
	datos, err := v.Serializar()
	if err != nil {
		return err
	}
	if _, err = models.LeerVista(datos); err != nil {
		return err
	}
	if err = recovery.EscribirSeguro(abs, datos); err != nil {
		return err
	}
	if err = s.n.reempaquetar(p); err != nil {
		_ = recovery.EscribirSeguro(abs, previo) // se devuelve el error original
		return err
	}
	s.n.emitir(EventoVistaCambio, VistaCambioDTO{DocumentoID: x.DocumentoID, VistaID: x.VistaID})
	return nil
}

// BorrarVista quita la vista del manifiesto y elimina su archivo. No hay
// papelera: la confirmación es de la interfaz. Si algo falla, todo queda como
// estaba.
func (s *ModeloService) BorrarVista(x VistaExploradorDTO) error {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return err
	}
	s.vistasMu.Lock()
	defer s.vistasMu.Unlock()
	p, _, abs, err := s.vistaEscribible(x.DocumentoID, x.VistaID)
	if err != nil {
		return err
	}
	previo, err := os.ReadFile(abs) //nolint:gosec // ruta del manifiesto validada dentro de la raíz
	if err != nil {
		return err
	}
	s.n.mu.Lock()
	anteriores := p.m.Vistas
	p.m.Vistas = slices.DeleteFunc(slices.Clone(anteriores), func(v projects.Vista) bool { return v.ID == x.VistaID })
	manifiesto, err := p.m.Serializar()
	s.n.mu.Unlock()
	restaurarMemoria := func() {
		s.n.mu.Lock()
		p.m.Vistas = anteriores
		s.n.mu.Unlock()
	}
	if err != nil {
		restaurarMemoria()
		return err
	}
	rutaManifiesto := filepath.Join(p.raiz, "manifest.json")
	if err = recovery.EscribirSeguro(rutaManifiesto, manifiesto); err != nil {
		restaurarMemoria()
		return err
	}
	// Deshacer es de mejor esfuerzo: se devuelve el error original.
	deshacer := func() {
		restaurarMemoria()
		s.n.mu.Lock()
		original, errSerie := p.m.Serializar()
		s.n.mu.Unlock()
		if errSerie == nil {
			_ = recovery.EscribirSeguro(rutaManifiesto, original)
		}
		_ = recovery.EscribirSeguro(abs, previo)
	}
	if err = os.Remove(abs); err != nil {
		deshacer()
		return err
	}
	if err = s.n.reempaquetar(p); err != nil {
		deshacer()
		return err
	}
	s.n.emitir(EventoVistaCambio, VistaCambioDTO{DocumentoID: x.DocumentoID, VistaID: x.VistaID, Borrada: true})
	return nil
}
