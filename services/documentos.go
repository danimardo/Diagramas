package services

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/documents"
	"diagramas/internal/documents/ejemplos"
	"diagramas/internal/history"
	"diagramas/internal/policy"
	"diagramas/internal/recovery"
	"diagramas/internal/validation"
)

// decodificar aplica la política de campos desconocidos (VAL-002) a un
// alias sin métodos del DTO.
func decodificar[A any](datos []byte, tope int) (A, error) {
	var a A
	err := validation.DecodificarEstricto(datos, &a, tope)
	return a, err
}

const (
	topeRef     = 8 * 1024
	topeCambios = 20 * 1024 * 1024 // 16 MiB de texto más la envoltura JSON
)

// AbrirDTO referencia un documento de proyecto, uno ya abierto o un archivo.
type AbrirDTO struct {
	ProyectoID  string `json:"proyectoId,omitempty"`
	DocumentoID string `json:"documentoId,omitempty"`
	RutaLocal   string `json:"rutaLocal,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AbrirDTO) UnmarshalJSON(d []byte) error {
	type alias AbrirDTO
	a, err := decodificar[alias](d, topeRef)
	*x = AbrirDTO(a)
	return err
}

// NuevoDTO pide un documento sin ruta.
type NuevoDTO struct {
	Tipo string `json:"tipo"`
	// Ejemplo es el idioma del ejemplo con el que empieza (RF-020d); vacío, en blanco.
	Ejemplo string `json:"ejemplo,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *NuevoDTO) UnmarshalJSON(d []byte) error {
	type alias NuevoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = NuevoDTO(a)
	return err
}

// CambioDTO sustituye [desde, hasta) en unidades UTF-16.
type CambioDTO struct {
	Desde int    `json:"desde"`
	Hasta int    `json:"hasta"`
	Texto string `json:"texto"`
}

// CambiosDTO es la entrada de AplicarCambios.
type CambiosDTO struct {
	DocumentoID  string      `json:"documentoId"`
	RevisionBase int64       `json:"revisionBase"`
	Cambios      []CambioDTO `json:"cambios"`
	Grupo        string      `json:"grupo"`
	Origen       string      `json:"origen"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CambiosDTO) UnmarshalJSON(d []byte) error {
	type alias CambiosDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = CambiosDTO(a)
	return err
}

// RefDocumentoDTO identifica un documento abierto.
type RefDocumentoDTO struct {
	DocumentoID string `json:"documentoId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefDocumentoDTO) UnmarshalJSON(d []byte) error {
	type alias RefDocumentoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefDocumentoDTO(a)
	return err
}

// GuardarComoDTO elige un destino nuevo.
type GuardarComoDTO struct {
	DocumentoID string `json:"documentoId"`
	Destino     string `json:"destino"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *GuardarComoDTO) UnmarshalJSON(d []byte) error {
	type alias GuardarComoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = GuardarComoDTO(a)
	return err
}

// AlcanceDTO de un guardado múltiple: todo, proyecto (id) o ventana
// (documentos de la ventana, decidido por delegación).
type AlcanceDTO struct {
	Alcance    string   `json:"alcance"`
	ID         string   `json:"id,omitempty"`
	Documentos []string `json:"documentos,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AlcanceDTO) UnmarshalJSON(d []byte) error {
	type alias AlcanceDTO
	a, err := decodificar[alias](d, 64*1024)
	*x = AlcanceDTO(a)
	return err
}

// ResolverDTO resuelve un conflicto (UI-DEC-004).
type ResolverDTO struct {
	DocumentoID string `json:"documentoId"`
	Accion      string `json:"accion"`
	Destino     string `json:"destino,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ResolverDTO) UnmarshalJSON(d []byte) error {
	type alias ResolverDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ResolverDTO(a)
	return err
}

// CerrarDTO cierra documentos con una decisión (RF-007).
type CerrarDTO struct {
	Documentos []string `json:"documentos"`
	Decision   string   `json:"decision"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CerrarDTO) UnmarshalJSON(d []byte) error {
	type alias CerrarDTO
	a, err := decodificar[alias](d, 64*1024)
	*x = CerrarDTO(a)
	return err
}

// DocumentoDTO es la salida de Abrir y Nuevo.
type DocumentoDTO struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Revision    int64  `json:"revision"`
	Texto       string `json:"texto"`
	Estado      string `json:"estado"`
	SoloLectura bool   `json:"soloLectura"`
	Motivo      string `json:"motivo,omitempty"`
	ProyectoID  string `json:"proyectoId,omitempty"`
}

// RevisionDTO es la revisión resultante.
type RevisionDTO struct {
	Revision int64 `json:"revision"`
}

// ResultadoGuardadoDTO es el resultado real de un documento (RF-014).
type ResultadoGuardadoDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    int64  `json:"revision"`
	Estado      string `json:"estado"`
	Codigo      string `json:"codigo,omitempty"`
	Motivo      string `json:"motivo,omitempty"`
}

// ResultadoCierreDTO lista los cerrados y los que siguen abiertos.
type ResultadoCierreDTO struct {
	Cerrados []string               `json:"cerrados"`
	Abiertos []ResultadoGuardadoDTO `json:"abiertos"`
}

func documentoDTO(i documents.Instantanea, proyecto string) DocumentoDTO {
	return DocumentoDTO{ID: i.ID, Nombre: i.Nombre, Tipo: i.Tipo, Revision: i.Revision, Texto: i.Texto,
		Estado: string(i.Estado), SoloLectura: i.SoloLectura, Motivo: i.Motivo, ProyectoID: proyecto}
}

// DocumentosService es dueño de la fuente en memoria (contracts/servicios.md).
type DocumentosService struct{ n *Nucleo }

// NuevoDocumentos crea el servicio.
func NuevoDocumentos(d *Dependencias) *DocumentosService { return &DocumentosService{n: nucleo(d)} }

func (s *DocumentosService) dto(i documents.Instantanea) DocumentoDTO {
	pid := ""
	if p := s.n.proyectoDe(i.ID); p != nil {
		pid = p.id
	}
	return documentoDTO(i, pid)
}

// Abrir abre o devuelve un documento.
func (s *DocumentosService) Abrir(ref AbrirDTO) (DocumentoDTO, error) {
	i, err := s.n.abrirDocumento(context.Background(), ref)
	if err != nil {
		return DocumentoDTO{}, err
	}
	return s.dto(i), nil
}

// Nuevo crea un documento sin ruta («Sin título N»).
func (s *DocumentosService) Nuevo(n NuevoDTO) (DocumentoDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return DocumentoDTO{}, err
	}
	return s.crearSinGuarda(n)
}

// crearSinGuarda es Nuevo para un trabajo que ya pasó la guarda.
func (s *DocumentosService) crearSinGuarda(n NuevoDTO) (DocumentoDTO, error) {
	var texto string
	if n.Ejemplo != "" && documents.TiposAdmitidos[n.Tipo] {
		var ok bool
		if texto, ok = ejemplos.Texto(n.Tipo, n.Ejemplo); !ok {
			return DocumentoDTO{}, validation.Nuevo(CodigoEjemploNoAdmitido, nil)
		}
	}
	i, err := s.n.docs.NuevoCon(n.Tipo, texto)
	if err != nil {
		return DocumentoDTO{}, err
	}
	s.n.preparar(context.Background(), i)
	return s.dto(i), nil
}

// AplicarCambios aplica cambios sobre la revisión base y registra el paso
// de deshacer. Con DOC-REVISION-OBSOLETA la vista vuelve a pedir el texto.
func (s *DocumentosService) AplicarCambios(c CambiosDTO) (RevisionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return RevisionDTO{}, err
	}
	return s.aplicarSinGuarda(c)
}

// aplicarSinGuarda es AplicarCambios para un trabajo que ya pasó la guarda.
func (s *DocumentosService) aplicarSinGuarda(c CambiosDTO) (RevisionDTO, error) {
	cambios := make([]documents.Cambio, len(c.Cambios))
	for i, x := range c.Cambios {
		cambios[i] = documents.Cambio{Desde: x.Desde, Hasta: x.Hasta, Texto: x.Texto}
	}
	r, err := s.n.docs.AplicarCambios(documents.Solicitud{DocumentoID: c.DocumentoID, RevisionBase: c.RevisionBase,
		Cambios: cambios, Grupo: c.Grupo, Origen: documents.Origen(c.Origen)})
	if err != nil {
		return RevisionDTO{}, err
	}
	texto, rev := s.n.docs.Texto(c.DocumentoID)
	if rev == r.Revision {
		s.n.degradado(s.n.hist.RegistrarEstado(context.Background(), history.EntradaDeshacer{
			DocumentoID: c.DocumentoID, Grupo: c.Grupo, Origen: c.Origen, Ambito: history.AmbitoDocumento, Datos: []byte(texto)}))
	}
	return RevisionDTO{Revision: r.Revision}, nil
}

func (s *DocumentosService) mover(ref RefDocumentoDTO, rehacer bool) (RevisionDTO, error) {
	ctx := context.Background()
	if _, err := s.n.docs.Instantanea(ref.DocumentoID); err != nil {
		return RevisionDTO{}, err
	}
	mover := s.n.hist.Deshacer
	if rehacer {
		mover = s.n.hist.Rehacer
	}
	e, err := mover(ctx, ref.DocumentoID, history.AmbitoDocumento)
	if err != nil {
		return RevisionDTO{}, err
	}
	if err = s.n.docs.RestaurarGrupo(map[string]string{ref.DocumentoID: string(e.Datos)}, "deshacer", documents.OrigenCodigo); err != nil {
		// La fuente no cambió: se devuelve el cursor a su sitio.
		if rehacer {
			_, _ = s.n.hist.Deshacer(ctx, ref.DocumentoID, history.AmbitoDocumento)
		} else {
			_, _ = s.n.hist.Rehacer(ctx, ref.DocumentoID, history.AmbitoDocumento)
		}
		return RevisionDTO{}, err
	}
	_, rev := s.n.docs.Texto(ref.DocumentoID)
	return RevisionDTO{Revision: rev}, nil
}

// Deshacer vuelve al paso anterior del deshacer persistente.
func (s *DocumentosService) Deshacer(ref RefDocumentoDTO) (RevisionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return RevisionDTO{}, err
	}
	return s.mover(ref, false)
}

// Rehacer avanza al paso siguiente.
func (s *DocumentosService) Rehacer(ref RefDocumentoDTO) (RevisionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return RevisionDTO{}, err
	}
	return s.mover(ref, true)
}

// PasarAUTF8 cambia la declaración de un .bpmn de ISO-8859-1 a UTF-8 cuando un
// carácter no cabe (DOC-CARACTER-NO-ADMITIDO). Es un paso de deshacer y no
// guarda. Si no hace falta, devuelve la revisión vigente.
func (s *DocumentosService) PasarAUTF8(ref RefDocumentoDTO) (RevisionDTO, error) {
	inst, err := s.n.docs.Instantanea(ref.DocumentoID)
	if err != nil {
		return RevisionDTO{}, err
	}
	c, ok := documents.CambioAUTF8(inst.Tipo, inst.Texto)
	if !ok {
		return RevisionDTO{Revision: inst.Revision}, nil
	}
	return s.AplicarCambios(CambiosDTO{DocumentoID: inst.ID, RevisionBase: inst.Revision, Grupo: "utf8-" + strconv.FormatInt(inst.Revision, 10),
		Origen: string(documents.OrigenCodigo), Cambios: []CambioDTO{{Desde: c.Desde, Hasta: c.Hasta, Texto: c.Texto}}})
}

func resultadoDTO(id string, r documents.ResultadoGuardado, err error, estado documents.InfoEstado) ResultadoGuardadoDTO {
	out := ResultadoGuardadoDTO{DocumentoID: id, Revision: r.Revision, Estado: string(estado.Estado)}
	if e, ok := errors.AsType[*validation.Error](err); ok {
		out.Codigo, out.Motivo = e.Codigo, e.Parametros["motivo"]
	} else if err != nil {
		out.Codigo = documents.CodigoNoEncontrado
	}
	return out
}

// Guardar escribe el documento con el procedimiento seguro (R-005).
func (s *DocumentosService) Guardar(ref RefDocumentoDTO) (ResultadoGuardadoDTO, error) {
	ctx := context.Background()
	previo, errPrevio := s.n.docs.Instantanea(ref.DocumentoID)
	r, err := s.n.guardarUno(ctx, ref.DocumentoID)
	if err != nil {
		return ResultadoGuardadoDTO{}, err
	}
	if errPrevio == nil {
		s.n.versionGuardado(ctx, previo, r.Revision)
	}
	return resultadoDTO(ref.DocumentoID, r, nil, s.n.docs.Estado(ref.DocumentoID)), nil
}

// GuardarComo escribe en un destino nuevo y lo adopta.
func (s *DocumentosService) GuardarComo(g GuardarComoDTO) (ResultadoGuardadoDTO, error) {
	r, err := s.n.guardarComo(context.Background(), g.DocumentoID, g.Destino)
	if err != nil {
		return ResultadoGuardadoDTO{}, err
	}
	return resultadoDTO(g.DocumentoID, r, nil, s.n.docs.Estado(g.DocumentoID)), nil
}

// GuardarAlcance guarda varios documentos y responde por documento (RF-014).
// Los documentos internos de un mismo proyecto se escriben con diario (R-005).
func (s *DocumentosService) GuardarAlcance(a AlcanceDTO) ([]ResultadoGuardadoDTO, error) {
	ids, err := s.n.alcance(a)
	if err != nil {
		return nil, err
	}
	return s.n.guardarVarios(context.Background(), ids), nil
}

// ResolverConflicto aplica la decisión del usuario (UI-DEC-004).
func (s *DocumentosService) ResolverConflicto(r ResolverDTO) (DocumentoDTO, error) {
	ctx := context.Background()
	if r.Accion == "guardar-como" {
		if _, err := s.n.guardarComo(ctx, r.DocumentoID, r.Destino); err != nil {
			return DocumentoDTO{}, err
		}
		i, err := s.n.docs.Instantanea(r.DocumentoID)
		return s.dto(i), err
	}
	previo, errPrevio := s.n.docs.Instantanea(r.DocumentoID)
	enConflicto := errPrevio == nil && previo.Estado == documents.EnConflicto
	// RF-010: recargar descarta el texto local; sin versión previa no se recarga.
	if enConflicto && r.Accion == string(documents.Recargar) {
		if _, err := s.n.hist.CrearPunto(ctx, r.DocumentoID, []byte(previo.Texto), history.Manual, history.EtiquetaPrevia); err != nil {
			s.n.degradado(err)
			return DocumentoDTO{}, err
		}
	}
	i, err := s.n.docs.ResolverConflicto(ctx, r.DocumentoID, documents.Accion(r.Accion))
	if err != nil {
		return DocumentoDTO{}, err
	}
	if enConflicto && r.Accion == string(documents.Sobrescribir) {
		s.n.versionGuardado(ctx, previo, i.Revision)
	}
	if r.Accion == string(documents.Sobrescribir) {
		err = s.n.reempaquetar(s.n.proyectoDe(r.DocumentoID))
	}
	return s.dto(i), err
}

// Cerrar cierra documentos con la decisión del diálogo agrupado (RF-007):
// guardar, mantener-borradores o descartar. Sin protección disponible no
// se descarta nada (RF-008).
func (s *DocumentosService) Cerrar(c CerrarDTO) (ResultadoCierreDTO, error) {
	ctx := context.Background()
	res := ResultadoCierreDTO{Cerrados: []string{}, Abiertos: []ResultadoGuardadoDTO{}}
	switch c.Decision {
	case "guardar":
		for _, r := range s.n.guardarVarios(ctx, c.Documentos) {
			if r.Codigo != "" {
				res.Abiertos = append(res.Abiertos, r)
				continue
			}
			s.n.cerrar(r.DocumentoID)
			res.Cerrados = append(res.Cerrados, r.DocumentoID)
		}
	case "mantener-borradores":
		for _, id := range c.Documentos {
			i, err := s.n.docs.Instantanea(id)
			if err != nil {
				continue
			}
			if i.Estado != documents.Limpio {
				// RF-008: una base temporal no protege nada.
				if s.n.op.SinProteccion {
					return res, validation.Nuevo(CodigoProteccion, nil)
				}
				if _, err = s.n.hist.CrearPunto(ctx, id, []byte(i.Texto), history.Borrador, ""); err != nil {
					s.n.degradado(err)
					return res, validation.Nuevo(CodigoProteccion, nil)
				}
			}
			s.n.cerrar(id)
			res.Cerrados = append(res.Cerrados, id)
		}
	case "descartar":
		for _, id := range c.Documentos {
			s.n.cerrar(id)
			res.Cerrados = append(res.Cerrados, id)
		}
	default:
		return res, validation.Nuevo(CodigoDecisionNoValida, nil)
	}
	return res, nil
}

// alcance resuelve los documentos de un guardado múltiple.
func (n *Nucleo) alcance(a AlcanceDTO) ([]string, error) {
	abiertos := n.docs.Abiertos()
	slices.Sort(abiertos)
	switch a.Alcance {
	case "todo":
		return abiertos, nil
	case "proyecto":
		if _, err := n.proyecto(a.ID); err != nil {
			return nil, err
		}
		var ids []string
		n.mu.Lock()
		for _, id := range abiertos {
			if n.docProyecto[id] == a.ID {
				ids = append(ids, id)
			}
		}
		n.mu.Unlock()
		return ids, nil
	case "ventana":
		return a.Documentos, nil
	}
	return nil, validation.Nuevo(CodigoAlcanceNoValido, nil)
}

func (n *Nucleo) cerrar(id string) {
	n.docs.Cerrar(id)
	n.mu.Lock()
	delete(n.planes, id)
	delete(n.docProyecto, id)
	delete(n.lenguajes, id)
	n.mu.Unlock()
	if r := n.rendimiento.Load(); r != nil {
		OlvidarRendimiento(r, id)
	}
}

// guardarVarios comprueba todos antes de escribir ninguno (RF-014, RF-019)
// y agrupa en una operación con diario los documentos internos de cada
// proyecto; el resto se guarda uno a uno.
func (n *Nucleo) guardarVarios(ctx context.Context, ids []string) []ResultadoGuardadoDTO {
	n.guardando.Lock()
	defer n.guardando.Unlock()
	var res []ResultadoGuardadoDTO
	porProyecto := map[string][]string{}
	var sueltos []string
	previos := map[string]documents.Instantanea{}
	for _, c := range n.docs.ComprobarVarios(ids) {
		switch c.Situacion {
		case "listo":
			if i, err := n.docs.Instantanea(c.DocumentoID); err == nil {
				previos[c.DocumentoID] = i
			}
			p := n.proyectoDe(c.DocumentoID)
			if p != nil && n.interno(p, c.DocumentoID) {
				porProyecto[p.id] = append(porProyecto[p.id], c.DocumentoID)
			} else {
				sueltos = append(sueltos, c.DocumentoID)
			}
		case "sin-cambios":
			res = append(res, ResultadoGuardadoDTO{DocumentoID: c.DocumentoID, Estado: string(n.docs.Estado(c.DocumentoID).Estado)})
		case "conflicto":
			res = append(res, ResultadoGuardadoDTO{DocumentoID: c.DocumentoID, Estado: string(documents.EnConflicto), Codigo: documents.CodigoConflicto})
		case "solo-lectura":
			res = append(res, ResultadoGuardadoDTO{DocumentoID: c.DocumentoID, Estado: string(n.docs.Estado(c.DocumentoID).Estado), Codigo: documents.CodigoSoloLectura})
		case "sin-ruta":
			res = append(res, ResultadoGuardadoDTO{DocumentoID: c.DocumentoID, Estado: string(n.docs.Estado(c.DocumentoID).Estado), Codigo: documents.CodigoRutaNoValida, Motivo: "sin-ruta"})
		default:
			res = append(res, ResultadoGuardadoDTO{DocumentoID: c.DocumentoID, Codigo: documents.CodigoNoEncontrado})
		}
	}
	proyectos := make([]string, 0, len(porProyecto))
	for id := range porProyecto {
		proyectos = append(proyectos, id)
	}
	slices.Sort(proyectos)
	for _, pid := range proyectos {
		res = append(res, n.guardarConDiario(ctx, pid, porProyecto[pid])...)
	}
	for _, r := range n.docs.GuardarVarios(ctx, sueltos) {
		res = append(res, resultadoDTO(r.DocumentoID, r.Resultado, r.Error, n.docs.Estado(r.DocumentoID)))
	}
	for _, r := range res {
		if i, ok := previos[r.DocumentoID]; ok && r.Codigo == "" {
			n.versionGuardado(ctx, i, r.Revision)
		}
	}
	return res
}

func (n *Nucleo) interno(p *proyectoAbierto, docID string) bool {
	for _, d := range p.m.Documentos {
		if d.ID == docID {
			return !d.Vinculado
		}
	}
	return false
}

func claveDestino(ruta string) string { return strings.ToLower(filepath.Clean(ruta)) }

// guardarConDiario escribe los documentos de un proyecto como una operación
// recuperable: si el proceso termina a medias, Recuperación la ofrece.
func (n *Nucleo) guardarConDiario(ctx context.Context, pid string, ids []string) []ResultadoGuardadoDTO {
	p, err := n.proyecto(pid)
	if err != nil {
		return fallidos(ids, err, n)
	}
	op := recovery.Operacion{ProyectoID: pid, Raiz: p.raiz, Tipo: "guardar"}
	inst := map[string]instantanea{}
	var noCaben []ResultadoGuardadoDTO
	escritos := make([]string, 0, len(ids))
	for _, id := range ids {
		foto, errFoto := n.docs.Instantanea(id)
		if errFoto != nil {
			noCaben = append(noCaben, fallidos([]string{id}, errFoto, n)...)
			continue
		}
		texto, rev := foto.Texto, foto.Revision
		// El diario guarda los bytes del archivo: tras un corte los escribe tal cual.
		datos, errDatos := documents.BytesDeArchivo(foto.Tipo, texto)
		if errDatos != nil {
			noCaben = append(noCaben, fallidos([]string{id}, errDatos, n)...)
			continue
		}
		escritos = append(escritos, id)
		var ruta string
		for _, d := range p.m.Documentos {
			if d.ID == id {
				ruta = d.Ruta
			}
		}
		op.Elementos = append(op.Elementos, recovery.Elemento{DocumentoID: id, Ruta: ruta, Datos: datos})
		inst[claveDestino(filepath.Join(p.raiz, filepath.FromSlash(ruta)))] = instantanea{id: id, texto: texto, revision: rev}
	}
	if len(escritos) == 0 {
		return noCaben
	}
	ids = escritos
	opID, err := n.diario.Preparar(ctx, op)
	if err != nil {
		// Sin diario no hay garantía de recuperación: se guarda uno a uno.
		n.degradado(err)
		res := noCaben
		for _, r := range n.docs.GuardarVarios(ctx, ids) {
			res = append(res, resultadoDTO(r.DocumentoID, r.Resultado, r.Error, n.docs.Estado(r.DocumentoID)))
		}
		return res
	}
	n.mu.Lock()
	maps.Copy(n.pendientes, inst)
	n.mu.Unlock()
	err = n.diario.Aplicar(ctx, opID)
	n.mu.Lock()
	for k := range inst {
		delete(n.pendientes, k)
	}
	n.mu.Unlock()
	if err == nil {
		err = n.reempaquetar(p)
	}
	if err != nil {
		if afectados := n.refrescarRecuperacion(ctx); len(afectados) > 0 {
			n.emitir(EventoRecuperacionPendiente, RecuperacionPendienteEventoDTO{Proyectos: afectados})
		}
		return append(noCaben, fallidos(ids, err, n)...)
	}
	res := noCaben
	for _, id := range ids {
		_, rev := n.docs.Texto(id)
		res = append(res, ResultadoGuardadoDTO{DocumentoID: id, Revision: rev, Estado: string(n.docs.Estado(id).Estado)})
	}
	return res
}

func fallidos(ids []string, err error, n *Nucleo) []ResultadoGuardadoDTO {
	res := make([]ResultadoGuardadoDTO, 0, len(ids))
	for _, id := range ids {
		res = append(res, resultadoDTO(id, documents.ResultadoGuardado{}, err, n.docs.Estado(id)))
	}
	return res
}
