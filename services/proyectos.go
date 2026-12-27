package services

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/documents"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/recovery"
	"diagramas/internal/reverse"
	"diagramas/internal/trust"
	"diagramas/internal/validation"
)

// RutaDTO lleva una ruta absoluta elegida por el usuario.
type RutaDTO struct {
	Ruta string `json:"ruta"`
	// CopiaSoloLectura confirma abrir un duplicado como copia aislada y en
	// solo lectura (RF-015a). Sin él, un duplicado responde PRY-DUPLICADO.
	CopiaSoloLectura bool `json:"copiaSoloLectura,omitempty"`
}

func (x RutaDTO) modo() modoApertura {
	if x.CopiaSoloLectura {
		return abrirComoCopia
	}
	return abrirAvisando
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RutaDTO) UnmarshalJSON(d []byte) error {
	type alias RutaDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RutaDTO(a)
	return err
}

// ConvertirDTO convierte entre carpeta y paquete.
type ConvertirDTO struct {
	ProyectoID string `json:"proyectoId"`
	Destino    string `json:"destino"`
	// IncluirDefiniciones lleva al paquete las definiciones SQL completas
	// (014 RF-058); por omisión no salen de la carpeta.
	IncluirDefiniciones bool `json:"incluirDefiniciones,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConvertirDTO) UnmarshalJSON(d []byte) error {
	type alias ConvertirDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ConvertirDTO(a)
	return err
}

// ClaveDTO identifica un reciente.
type ClaveDTO struct {
	Clave string `json:"clave"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ClaveDTO) UnmarshalJSON(d []byte) error {
	type alias ClaveDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ClaveDTO(a)
	return err
}

// ProyectoRefDTO identifica un proyecto abierto.
type ProyectoRefDTO struct {
	ProyectoID string `json:"proyectoId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ProyectoRefDTO) UnmarshalJSON(d []byte) error {
	type alias ProyectoRefDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ProyectoRefDTO(a)
	return err
}

// ConcederDTO fija los permisos de un recurso; sin ninguno, revoca.
type ConcederDTO struct {
	ProyectoID string `json:"proyectoId"`
	Recurso    string `json:"recurso"`
	Lectura    bool   `json:"lectura"`
	Escritura  bool   `json:"escritura"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConcederDTO) UnmarshalJSON(d []byte) error {
	type alias ConcederDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ConcederDTO(a)
	return err
}

// RelocalizarDTO da la ruta nueva de un documento que falta o está vinculado.
type RelocalizarDTO struct {
	DocumentoID string `json:"documentoId"`
	Ruta        string `json:"ruta"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RelocalizarDTO) UnmarshalJSON(d []byte) error {
	type alias RelocalizarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RelocalizarDTO(a)
	return err
}

// DocumentoProyectoDTO es un documento del manifiesto.
type DocumentoProyectoDTO struct {
	ID        string `json:"id"`
	Ruta      string `json:"ruta"`
	Tipo      string `json:"tipo"`
	Vinculado bool   `json:"vinculado"`
	// Pendiente: falta el archivo o el vínculo local.
	Pendiente bool `json:"pendiente"`
	// Etiquetas portables del documento (011 RF-034).
	Etiquetas []string `json:"etiquetas"`
}

// Tipos de PendienteDTO.
const (
	// PendienteRecuperado: se abrió la carpeta de trabajo, con cambios que no
	// están en el paquete.
	PendienteRecuperado = "recuperado"
	// PendienteApartado: el paquete cambió; los cambios sin empaquetar se
	// conservan aparte y se abrió el paquete.
	PendienteApartado = "apartado"
)

// SinEmpaquetarDTO avisa de cambios que no llegaron a un paquete (002 RF-014).
type SinEmpaquetarDTO struct {
	Tipo    string `json:"tipo"`
	Carpeta string `json:"carpeta"`
}

// ProyectoDTO describe un proyecto abierto.
type ProyectoDTO struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Paquete     bool   `json:"paquete"`
	SoloLectura bool   `json:"soloLectura"`
	Ajeno       bool   `json:"ajeno"`
	// Copia: duplicado abierto aislado y en solo lectura (RF-015a).
	Copia      bool                   `json:"copia"`
	Documentos []DocumentoProyectoDTO `json:"documentos"`
	// Pendiente solo en un paquete con cambios que no se empaquetaron.
	Pendiente *SinEmpaquetarDTO `json:"pendiente,omitempty"`
}

// RecienteDTO es un reciente con su disponibilidad.
type RecienteDTO struct {
	Clave      string `json:"clave"`
	Tipo       string `json:"tipo"`
	Nombre     string `json:"nombre"`
	Ruta       string `json:"ruta"`
	UltimoUso  string `json:"ultimoUso"`
	Disponible bool   `json:"disponible"`
	Motivo     string `json:"motivo,omitempty"`
}

// PermisoDTO es un permiso concedido.
type PermisoDTO struct {
	Recurso   string `json:"recurso"`
	Lectura   bool   `json:"lectura"`
	Escritura bool   `json:"escritura"`
	Concedida string `json:"concedida"`
}

// AccesoDTO es el estado de confianza de un proyecto (RF-022).
type AccesoDTO struct {
	Ajeno    bool         `json:"ajeno"`
	Recursos []PermisoDTO `json:"recursos"`
}

// ProyectosService abre proyectos y gestiona su confianza local.
type ProyectosService struct{ n *Nucleo }

// NuevoProyectos crea el servicio.
func NuevoProyectos(d *Dependencias) *ProyectosService { return &ProyectosService{n: nucleo(d)} }

func (n *Nucleo) proyectoDTO(ctx context.Context, p *proyectoAbierto) (ProyectoDTO, error) {
	acc, err := n.confianza.Acceso(ctx, p.id)
	if err != nil {
		return ProyectoDTO{}, err
	}
	pend, err := n.vinculos.Pendientes(ctx, p.m)
	if err != nil {
		n.degradado(err)
	}
	faltan := map[string]bool{}
	for _, id := range append(pend, p.faltan...) {
		faltan[id] = true
	}
	out := ProyectoDTO{ID: p.id, Nombre: p.m.Proyecto.Nombre, Paquete: p.paquete != "", SoloLectura: p.soloLectura,
		Ajeno: acc.Ajeno, Copia: p.copia, Documentos: make([]DocumentoProyectoDTO, 0, len(p.m.Documentos))}
	n.mu.Lock()
	out.Pendiente = p.pendiente
	n.mu.Unlock()
	for _, d := range p.m.Documentos {
		out.Documentos = append(out.Documentos, DocumentoProyectoDTO{ID: d.ID, Ruta: d.Ruta, Tipo: d.Tipo, Vinculado: d.Vinculado, Pendiente: faltan[d.ID],
			Etiquetas: append([]string{}, d.Etiquetas...)})
	}
	return out, nil
}

// AbrirCarpeta abre un proyecto en carpeta.
func (s *ProyectosService) AbrirCarpeta(r RutaDTO) (ProyectoDTO, error) {
	ctx := context.Background()
	p, err := s.n.abrirCarpeta(ctx, r.Ruta, r.modo())
	if err != nil {
		return ProyectoDTO{}, err
	}
	return s.n.proyectoDTO(ctx, p)
}

// AbrirPaquete valida y abre un paquete .diagramas.
func (s *ProyectosService) AbrirPaquete(r RutaDTO) (ProyectoDTO, error) {
	ctx := context.Background()
	p, err := s.n.abrirPaquete(ctx, r.Ruta, r.modo())
	if err != nil {
		return ProyectoDTO{}, err
	}
	return s.n.proyectoDTO(ctx, p)
}

// Convertir crea la otra forma del proyecto (carpeta ↔ paquete) en destino,
// con los mismos identificadores, y la abre. Con documentos sin guardar no
// convierte; los abiertos se cierran para que se reabran en la forma nueva y
// no sigan escribiendo en la anterior.
func (s *ProyectosService) Convertir(c ConvertirDTO) (ProyectoDTO, error) {
	fin, err := s.n.iniciarTrabajo(policy.OpConvertir)
	if err != nil {
		return ProyectoDTO{}, err
	}
	defer fin()
	ctx := context.Background()
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return ProyectoDTO{}, err
	}
	if !filepath.IsAbs(c.Destino) {
		return ProyectoDTO{}, validation.Nuevo(projects.CodigoRutaNoValida, nil)
	}
	if p.copia {
		return ProyectoDTO{}, validation.Nuevo(CodigoProyectoDuplicado, map[string]string{"motivo": "copia-solo-lectura"})
	}
	if _, err = os.Lstat(c.Destino); err == nil {
		return ProyectoDTO{}, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "existe"})
	}
	s.n.guardando.Lock()
	defer s.n.guardando.Unlock()
	abiertos, err := s.n.alcance(AlcanceDTO{Alcance: "proyecto", ID: p.id})
	if err != nil {
		return ProyectoDTO{}, err
	}
	for _, id := range abiertos {
		if s.n.docs.Estado(id).Estado != documents.Limpio {
			return ProyectoDTO{}, validation.Nuevo(CodigoProyectoConCambios, nil)
		}
	}
	var nuevo *proyectoAbierto
	if p.paquete == "" {
		if !strings.EqualFold(filepath.Ext(c.Destino), ".diagramas") {
			return ProyectoDTO{}, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "extension"})
		}
		var filtros []projects.Transformacion
		if !c.IncluirDefiniciones {
			filtros = append(filtros, reverse.SinDefinicionesAlCompartir)
		}
		if err = projects.Empaquetar(p.raiz, c.Destino, projects.TopesIniciales(), filtros...); err != nil {
			return ProyectoDTO{}, err
		}
		nuevo, err = s.n.abrirPaquete(ctx, c.Destino, abrirReemplazando)
	} else {
		// La carpeta nueva sale del paquete: con cambios que no llegaron a él
		// quedarían atrás.
		pendiente, errP := sinEmpaquetar(p.raiz, p.paquete)
		if errP != nil {
			return ProyectoDTO{}, errP
		}
		if pendiente {
			return ProyectoDTO{}, validation.Nuevo(CodigoProyectoConCambios, nil)
		}
		if err = projects.ExtraerPaquete(p.paquete, c.Destino, projects.TopesIniciales()); err != nil {
			return ProyectoDTO{}, err
		}
		nuevo, err = s.n.abrirCarpeta(ctx, c.Destino, abrirReemplazando)
	}
	if err != nil {
		return ProyectoDTO{}, err
	}
	for _, id := range abiertos {
		s.n.cerrar(id)
	}
	return s.n.proyectoDTO(ctx, nuevo)
}

// CerrarProyecto retira un proyecto abierto sin modificar sus archivos (RF-007b).
func (s *ProyectosService) CerrarProyecto(r ProyectoRefDTO) error {
	return s.n.cerrarProyecto(r.ProyectoID)
}

// Recientes lista proyectos y documentos recientes con su disponibilidad.
func (s *ProyectosService) Recientes() ([]RecienteDTO, error) {
	lista, err := s.n.recientes.Listar(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]RecienteDTO, 0, len(lista))
	for _, r := range lista {
		m := s.n.recientes.Comprobar(r)
		out = append(out, RecienteDTO{Clave: r.Ruta, Tipo: r.Tipo, Nombre: r.Nombre, Ruta: r.Ruta, UltimoUso: r.UltimoUso,
			Disponible: m == trust.MotivoDisponible, Motivo: string(m)})
	}
	return out, nil
}

// QuitarReciente borra un reciente de la lista.
func (s *ProyectosService) QuitarReciente(c ClaveDTO) error {
	return s.n.recientes.Quitar(context.Background(), c.Clave)
}

func accesoDTO(a trust.Acceso) AccesoDTO {
	out := AccesoDTO{Ajeno: a.Ajeno, Recursos: make([]PermisoDTO, 0, len(a.Recursos))}
	for _, p := range a.Recursos {
		out.Recursos = append(out.Recursos, PermisoDTO{Recurso: p.Recurso, Lectura: p.Permisos.Lectura, Escritura: p.Permisos.Escritura, Concedida: p.Concedida})
	}
	return out
}

// Acceso devuelve la confianza local del proyecto.
func (s *ProyectosService) Acceso(r ProyectoRefDTO) (AccesoDTO, error) {
	if _, err := s.n.proyecto(r.ProyectoID); err != nil {
		return AccesoDTO{}, err
	}
	a, err := s.n.confianza.Acceso(context.Background(), r.ProyectoID)
	return accesoDTO(a), err
}

// ConcederAcceso concede o revoca permisos y reaplica la restricción a los
// documentos abiertos del proyecto.
func (s *ProyectosService) ConcederAcceso(c ConcederDTO) (AccesoDTO, error) {
	ctx := context.Background()
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return AccesoDTO{}, err
	}
	if !c.Lectura && !c.Escritura {
		err = s.n.confianza.Revocar(ctx, c.ProyectoID, c.Recurso)
	} else {
		err = s.n.confianza.Conceder(ctx, c.ProyectoID, c.Recurso, trust.Permisos{Lectura: c.Lectura, Escritura: c.Escritura})
	}
	if err != nil {
		return AccesoDTO{}, err
	}
	s.n.mu.Lock()
	var abiertos []string
	for id, pid := range s.n.docProyecto {
		if pid == p.id {
			abiertos = append(abiertos, id)
		}
	}
	s.n.mu.Unlock()
	for _, id := range abiertos {
		s.n.restringir(ctx, p, id)
	}
	a, err := s.n.confianza.Acceso(ctx, c.ProyectoID)
	return accesoDTO(a), err
}

// Relocalizar fija la ruta local de un documento vinculado, o la nueva ruta
// dentro del proyecto de uno que falta, y lo abre.
func (s *ProyectosService) Relocalizar(r RelocalizarDTO) (DocumentoDTO, error) {
	ctx := context.Background()
	if !filepath.IsAbs(r.Ruta) {
		return DocumentoDTO{}, validation.Nuevo(projects.CodigoRutaNoValida, nil)
	}
	var p *proyectoAbierto
	var doc *projects.Documento
	s.n.mu.Lock()
	for _, x := range s.n.proyectos {
		for i := range x.m.Documentos {
			if x.m.Documentos[i].ID == r.DocumentoID {
				p, doc = x, &x.m.Documentos[i]
			}
		}
	}
	s.n.mu.Unlock()
	if doc == nil {
		return DocumentoDTO{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	if p.copia {
		return DocumentoDTO{}, validation.Nuevo(documents.CodigoSoloLectura, map[string]string{"motivo": "copia-duplicada"})
	}
	if _, err := os.Stat(r.Ruta); err != nil {
		return DocumentoDTO{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	if doc.Vinculado {
		if err := s.n.vinculos.Fijar(ctx, doc.ID, r.Ruta); err != nil {
			return DocumentoDTO{}, err
		}
	} else {
		rel, err := filepath.Rel(p.raiz, r.Ruta)
		if err != nil || strings.HasPrefix(rel, "..") {
			return DocumentoDTO{}, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "fuera-del-proyecto"})
		}
		if err = p.m.Renombrar(doc.ID, filepath.ToSlash(rel)); err != nil {
			return DocumentoDTO{}, err
		}
		datos, err := p.m.Serializar()
		if err != nil {
			return DocumentoDTO{}, err
		}
		if err = recovery.EscribirSeguro(filepath.Join(p.raiz, "manifest.json"), datos); err != nil {
			return DocumentoDTO{}, err
		}
		if err = s.n.reempaquetar(p); err != nil {
			return DocumentoDTO{}, err
		}
	}
	i, err := s.n.abrirDocumento(ctx, AbrirDTO{ProyectoID: p.id, DocumentoID: doc.ID})
	if err != nil {
		return DocumentoDTO{}, err
	}
	return documentoDTO(i, p.id), nil
}
