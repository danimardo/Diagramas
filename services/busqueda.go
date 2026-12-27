package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/languages"
	"diagramas/internal/search"
	"diagramas/internal/validation"
)

// EventoBusquedaProgreso avisa de cuántas coincidencias lleva una búsqueda.
// Es solo un aviso: el resultado se pide con Resultado (004, contracts/servicios.md).
const EventoBusquedaProgreso = "busqueda:progreso"

// BusquedaProgresoEventoDTO es la carga de busqueda:progreso.
type BusquedaProgresoEventoDTO struct {
	OperacionID string `json:"operacionId"`
	Encontrados int    `json:"encontrados"`
}

const (
	maxTipos     = 16
	maxTipoTexto = 64
)

// ConsultaBusquedaDTO es la entrada de Buscar. Go valida la expresión y los
// topes (VAL-001); Zod solo da el mensaje inmediato. DocumentoID identifica el
// documento del ámbito «documento».
type ConsultaBusquedaDTO struct {
	Texto       string   `json:"texto"`
	Modo        string   `json:"modo"`
	Ambito      string   `json:"ambito"`
	DocumentoID string   `json:"documentoId,omitempty"`
	Exacta      bool     `json:"exacta"`
	Mayusculas  bool     `json:"mayusculas"`
	Regex       bool     `json:"regex"`
	Tipos       []string `json:"tipos"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConsultaBusquedaDTO) UnmarshalJSON(d []byte) error {
	type alias ConsultaBusquedaDTO
	a, err := decodificar[alias](d, 64*1024)
	*x = ConsultaBusquedaDTO(a)
	return err
}

// CoincidenciaDTO es una coincidencia de un documento; el rango va en unidades
// UTF-16 de la revisión abierta.
type CoincidenciaDTO struct {
	Rango      RangoDTO `json:"rango"`
	Contexto   string   `json:"contexto"`
	ElementoID string   `json:"elementoId,omitempty"`
}

// GrupoBusquedaDTO reúne las coincidencias de un documento de un proyecto.
type GrupoBusquedaDTO struct {
	Proyecto    string `json:"proyecto"`
	DocumentoID string `json:"documentoId"`
	// Nombres visibles: el documento puede no tener pestaña. NombreProyecto
	// queda vacío en un documento suelto.
	NombreProyecto  string            `json:"nombreProyecto"`
	NombreDocumento string            `json:"nombreDocumento"`
	Coincidencias   []CoincidenciaDTO `json:"coincidencias"`
}

// ResultadoBusquedaDTO es el estado de una búsqueda: aceptada no es terminada.
type ResultadoBusquedaDTO struct {
	OperacionID string             `json:"operacionId"`
	Terminada   bool               `json:"terminada"`
	Estado      string             `json:"estado,omitempty"`
	Grupos      []GrupoBusquedaDTO `json:"grupos"`
}

// BusquedaService busca texto y estructura en Go (RF-048, 004 T008).
type BusquedaService struct {
	b   *search.Buscador
	reg *languages.Registro
	n   *Nucleo
}

// NuevoBusqueda crea el servicio. Los adaptadores de 006 a 009 se registran en
// Dependencias.Lenguajes; sin él, la búsqueda estructural no aporta símbolos.
func NuevoBusqueda(d *Dependencias) *BusquedaService {
	reg := languages.NuevoRegistro()
	if d != nil && d.Lenguajes != nil {
		reg = d.Lenguajes
	}
	n := nucleo(d)
	progreso := func(op string, encontrados int) {
		if d != nil && d.Emisor != nil {
			d.Emisor.Emitir(EventoBusquedaProgreso, BusquedaProgresoEventoDTO{OperacionID: op, Encontrados: encontrados})
		}
	}
	fuentes := func(a search.Ambito, documentoID string) ([]search.Documento, error) {
		if n == nil {
			return nil, nil
		}
		return n.documentosDeBusqueda(a, documentoID)
	}
	b := search.Nuevo(reg, fuentes, search.Opciones{Progreso: progreso})
	if d != nil {
		d.buscador = b
	}
	return &BusquedaService{b: b, reg: reg, n: n}
}

// Buscar valida la consulta y arranca la búsqueda; una búsqueda nueva cancela
// la anterior.
func (s *BusquedaService) Buscar(c ConsultaBusquedaDTO) (OperacionDTO, error) {
	if err := validation.CantidadMax("tipos", len(c.Tipos), maxTipos); err != nil {
		return OperacionDTO{}, err
	}
	for _, t := range c.Tipos {
		if err := validation.TextoMax("tipos", t, maxTipoTexto); err != nil {
			return OperacionDTO{}, err
		}
	}
	id, err := s.b.Buscar(search.Consulta{Texto: c.Texto, Modo: search.Modo(c.Modo), Ambito: search.Ambito(c.Ambito),
		DocumentoID: c.DocumentoID, Exacta: c.Exacta, Mayusculas: c.Mayusculas, Regex: c.Regex, Tipos: c.Tipos})
	return OperacionDTO{OperacionID: id}, err
}

// Resultado devuelve lo encontrado hasta ahora y, al terminar, el estado.
func (s *BusquedaService) Resultado(x OperacionDTO) (ResultadoBusquedaDTO, error) {
	r, terminada, err := s.b.Resultado(x.OperacionID)
	if err != nil {
		return ResultadoBusquedaDTO{}, err
	}
	out := ResultadoBusquedaDTO{OperacionID: r.OperacionID, Terminada: terminada, Estado: string(r.Estado),
		Grupos: make([]GrupoBusquedaDTO, 0, len(r.Grupos))}
	for _, g := range r.Grupos {
		gd := GrupoBusquedaDTO{Proyecto: g.Proyecto, DocumentoID: g.DocumentoID, Coincidencias: make([]CoincidenciaDTO, 0, len(g.Coincidencias))}
		gd.NombreProyecto, gd.NombreDocumento = s.n.nombresDeGrupo(g.Proyecto, g.DocumentoID)
		for _, c := range g.Coincidencias {
			gd.Coincidencias = append(gd.Coincidencias, CoincidenciaDTO{Rango: RangoDTO{Desde: c.Rango.Desde, Hasta: c.Rango.Hasta},
				Contexto: c.Contexto, ElementoID: c.ElementoID})
		}
		out.Grupos = append(out.Grupos, gd)
	}
	return out, nil
}

// Cancelar pide cancelar; una operación desconocida o terminada no hace nada.
func (s *BusquedaService) Cancelar(x OperacionDTO) error {
	s.b.Cancelar(x.OperacionID)
	return nil
}

// lenguajeDeTipo traduce el tipo de documento de 002 al lenguaje de 003.
func lenguajeDeTipo(tipo string) diagrams.Lenguaje {
	if tipo == "plantuml" || tipo == "diagrams" {
		return diagrams.LenguajeSecuencias
	}
	return diagrams.Lenguaje(tipo)
}

func documentoAbierto(proyecto string, inst documents.Instantanea) search.Documento {
	texto := inst.Texto
	return search.Documento{Proyecto: proyecto, ID: inst.ID, Lenguaje: lenguajeDeTipo(inst.Tipo), Sintaxis: diagrams.SintaxisDeTipo(inst.Tipo), Revision: inst.Revision,
		Cargar: func(context.Context) (string, error) { return texto, nil }}
}

// documentoEnDisco lee un documento de proyecto que no está abierto. Solo lee
// dentro del proyecto abierto y respeta el tope de la fuente.
func documentoEnDisco(proyecto string, d documentoManifiesto, ruta string) search.Documento {
	return search.Documento{Proyecto: proyecto, ID: d.id, Lenguaje: lenguajeDeTipo(d.tipo), Sintaxis: diagrams.SintaxisDeTipo(d.tipo), Revision: -1,
		Cargar: func(ctx context.Context) (string, error) {
			if err := ctx.Err(); err != nil {
				return "", err
			}
			info, err := os.Stat(ruta)
			if err != nil {
				return "", err
			}
			if info.Size() > diagrams.MaxFuente {
				return "", validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "fuente"})
			}
			datos, err := os.ReadFile(ruta) //nolint:gosec // ruta del manifiesto del proyecto abierto, validada por internal/projects
			if err != nil {
				return "", err
			}
			datos = []byte(strings.TrimPrefix(string(datos), "\uFEFF"))
			if !utf8.Valid(datos) {
				return "", errors.New("texto no válido")
			}
			return string(datos), nil
		}}
}

type documentoManifiesto struct{ id, tipo string }

// documentosDeBusqueda reúne los documentos de un ámbito: «documento» y
// «abiertos» usan el texto vigente en memoria; «proyecto» recorre además los
// documentos de los proyectos abiertos que no lo están, salvo los vinculados a
// archivos fuera del proyecto (no se leen sin pasar por la confianza de 002).
func (n *Nucleo) documentosDeBusqueda(a search.Ambito, documentoID string) ([]search.Documento, error) {
	type clave struct {
		proyecto, nombre string
		orden            int
	}
	type entrada struct {
		k clave
		d search.Documento
	}
	var out []entrada
	switch a {
	case search.AmbitoDocumento:
		inst, err := n.docs.Instantanea(documentoID)
		if err != nil {
			if validation.Es(err, documents.CodigoNoEncontrado) {
				return nil, nil
			}
			return nil, err
		}
		return []search.Documento{documentoAbierto(n.idProyectoDe(documentoID), inst)}, nil
	case search.AmbitoAbiertos:
		for _, id := range n.docs.Abiertos() {
			inst, err := n.docs.Instantanea(id)
			if err != nil {
				continue
			}
			p := n.idProyectoDe(id)
			out = append(out, entrada{clave{p, inst.Nombre, 0}, documentoAbierto(p, inst)})
		}
	case search.AmbitoProyecto:
		n.mu.Lock()
		proyectos := make([]*proyectoAbierto, 0, len(n.proyectos))
		for _, p := range n.proyectos {
			proyectos = append(proyectos, p)
		}
		n.mu.Unlock()
		for _, p := range proyectos {
			for i, d := range p.m.Documentos {
				if inst, err := n.docs.Instantanea(d.ID); err == nil {
					out = append(out, entrada{clave{p.id, "", i}, documentoAbierto(p.id, inst)})
				} else if !d.Vinculado {
					ruta := filepath.Join(p.raiz, filepath.FromSlash(d.Ruta))
					out = append(out, entrada{clave{p.id, "", i}, documentoEnDisco(p.id, documentoManifiesto{d.ID, d.Tipo}, ruta)})
				}
			}
		}
	}
	slices.SortStableFunc(out, func(x, y entrada) int {
		if c := strings.Compare(x.k.proyecto, y.k.proyecto); c != 0 {
			return c
		}
		if c := strings.Compare(x.k.nombre, y.k.nombre); c != 0 {
			return c
		}
		return x.k.orden - y.k.orden
	})
	res := make([]search.Documento, len(out))
	for i, e := range out {
		res[i] = e.d
	}
	return res, nil
}

// nombresDeGrupo da el nombre del proyecto y el del documento de un resultado.
func (n *Nucleo) nombresDeGrupo(proyectoID, documentoID string) (proyecto, documento string) {
	if n == nil {
		return "", ""
	}
	if inst, err := n.docs.Instantanea(documentoID); err == nil {
		documento = inst.Nombre
	}
	p, err := n.proyecto(proyectoID)
	if err != nil {
		return "", documento
	}
	if documento == "" {
		for _, d := range p.m.Documentos {
			if d.ID == documentoID {
				documento = filepath.Base(filepath.FromSlash(d.Ruta))
			}
		}
	}
	return p.m.Proyecto.Nombre, documento
}

func (n *Nucleo) idProyectoDe(docID string) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.docProyecto[docID]
}
