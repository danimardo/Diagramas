package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/ids"
	"diagramas/internal/models"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/recovery"
	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

// Códigos de las vistas guardadas de 006 (T012).
const (
	// CodigoVistaDesconocida: la vista no existe en el proyecto del documento.
	CodigoVistaDesconocida = "DBML-VISTA-DESCONOCIDA"
	// CodigoVistaEstatica: una vista estática no tiene diferencias que aceptar.
	CodigoVistaEstatica = "DBML-VISTA-ESTATICA"
	// CodigoVistaSinProyecto: el documento no pertenece a un proyecto, que es
	// donde viven las vistas y las relaciones lógicas.
	CodigoVistaSinProyecto = "DBML-VISTA-SIN-PROYECTO"
)

// Tope del cuerpo de una vista que llega de la interfaz (5.000 tablas).
const topeVista = 8 << 20

// ExploracionVistaDTO son los parámetros de exploración de una vista.
type ExploracionVistaDTO struct {
	Origen      string   `json:"origen"`
	Profundidad int      `json:"profundidad"`
	Direccion   string   `json:"direccion"`
	Tipos       []string `json:"tipos,omitempty"`
	Esquemas    []string `json:"esquemas,omitempty"`
}

// PosicionVistaDTO de una tabla en la vista.
type PosicionVistaDTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// PersonalizacionVistaDTO de una tabla en la vista (RF-054, ACL-010).
type PersonalizacionVistaDTO struct {
	Nivel         string   `json:"nivel"`
	Fijada        bool     `json:"fijada"`
	CamposOcultos []string `json:"camposOcultos,omitempty"`
}

// VistaGuardadaDTO es una vista guardada (RF-055c). Al guardar, ID vacío
// crea una vista nueva.
type VistaGuardadaDTO struct {
	DocumentoID       string                             `json:"documentoId"`
	Revision          *int64                             `json:"revision"`
	ID                string                             `json:"id,omitempty"`
	Nombre            string                             `json:"nombre"`
	Modalidad         string                             `json:"modalidad"`
	Exploracion       ExploracionVistaDTO                `json:"exploracion"`
	Tablas            []string                           `json:"tablas,omitempty"`
	Distribucion      map[string]PosicionVistaDTO        `json:"distribucion,omitempty"`
	Personalizaciones map[string]PersonalizacionVistaDTO `json:"personalizaciones,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *VistaGuardadaDTO) UnmarshalJSON(d []byte) error {
	type alias VistaGuardadaDTO
	a, err := decodificar[alias](d, topeVista)
	*x = VistaGuardadaDTO(a)
	return err
}

// VistaRefDTO identifica una vista de un documento en su revisión vigente.
type VistaRefDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    *int64 `json:"revision"`
	VistaID     string `json:"vistaId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *VistaRefDTO) UnmarshalJSON(d []byte) error {
	type alias VistaRefDTO
	a, err := decodificar[alias](d, topeRef)
	*x = VistaRefDTO(a)
	return err
}

// VistaGuardadaIDDTO es el resultado de guardar.
type VistaGuardadaIDDTO struct {
	VistaID string `json:"vistaId"`
}

// VistaResumenDTO es una vista en el listado del documento.
type VistaResumenDTO struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Modalidad string `json:"modalidad"`
	// Desactualizada: una vista dinámica cuya exploración ya no coincide con
	// la composición aceptada (marca del explorador, UI-DEC-009).
	Desactualizada bool `json:"desactualizada"`
	// Tablas de la composición aceptada, para «ir a la vista que las contiene» (RF-055a).
	Tablas []string `json:"tablas"`
}

// DiferenciasVistaDTO son las altas y bajas que propone una vista dinámica.
type DiferenciasVistaDTO struct {
	Altas []string `json:"altas"`
	Bajas []string `json:"bajas"`
}

// RelacionLogicaDTO es una relación lógica del documento (RF-055).
type RelacionLogicaDTO struct {
	ID      string     `json:"id"`
	Origen  ExtremoDTO `json:"origen"`
	Destino ExtremoDTO `json:"destino"`
}

// ---- archivos del proyecto ----

// raizEscritura devuelve la raíz del proyecto del documento, que debe poder
// escribirse. Los documentos sueltos no tienen dónde guardar.
func (s *ModeloService) raizEscritura(documentoID string) (*proyectoAbierto, error) {
	inst, err := s.n.docs.Instantanea(documentoID)
	if err != nil {
		return nil, err
	}
	p := s.n.proyectoDe(documentoID)
	if p == nil {
		return nil, validation.Nuevo(CodigoVistaSinProyecto, nil)
	}
	if inst.SoloLectura || p.copia || p.soloLectura {
		return nil, validation.Nuevo(documents.CodigoSoloLectura, map[string]string{"motivo": inst.Motivo})
	}
	return p, nil
}

func rutaRelaciones(p *proyectoAbierto, documentoID string) string {
	return filepath.Join(p.raiz, "relaciones", documentoID+".json")
}

// cargarRelaciones lee relaciones/<documento>.json la primera vez. Debe
// llamarse con s.mu tomado. Un archivo ilegible o de formato posterior se
// devuelve como error y nunca se reescribe.
func (s *ModeloService) cargarRelaciones(documentoID string) error {
	return s.cargarRelacionesDe(s.n.proyectoDe(documentoID), documentoID)
}

func (s *ModeloService) cargarRelacionesDe(p *proyectoAbierto, documentoID string) error {
	if _, ok := s.archivos[documentoID]; ok {
		return nil
	}
	if p == nil {
		s.archivos[documentoID] = nil
		return nil
	}
	datos, err := os.ReadFile(rutaRelaciones(p, documentoID))
	if errors.Is(err, os.ErrNotExist) {
		s.archivos[documentoID] = &models.Relaciones{Documento: documentoID}
		return nil
	}
	if err != nil {
		return validation.Nuevo(models.CodigoRelacionesIlegible, map[string]string{"motivo": "lectura"})
	}
	r, err := models.LeerRelaciones(datos)
	if err != nil {
		return err
	}
	s.archivos[documentoID] = r
	s.logicas[documentoID] = nil
	for _, l := range r.Logicas {
		s.logicas[documentoID] = append(s.logicas[documentoID], relations.Relacion{
			ID: l.ID, Tipo: relations.Logica,
			Origen:  relations.Extremo{Tabla: l.Origen.Tabla, Columnas: slices.Clone(l.Origen.Columnas)},
			Destino: relations.Extremo{Tabla: l.Destino.Tabla, Columnas: slices.Clone(l.Destino.Columnas)},
		})
	}
	if len(r.Decisiones) > 0 {
		s.decisiones[documentoID] = map[string]relations.Estado{}
	}
	for _, d := range r.Decisiones {
		s.decisiones[documentoID][d.Sugerencia] = relations.Estado(d.Estado)
	}
	return nil
}

// persistirRelaciones escribe lógicas y decisiones en el proyecto. Sin
// proyecto, o sin permiso de escritura en el documento, no hay archivo: las
// decisiones solo duran la sesión. Debe llamarse con s.mu tomado.
func (s *ModeloService) persistirRelaciones(documentoID string, logicas []relations.Relacion, decisiones map[string]relations.Estado) error {
	p := s.n.proyectoDe(documentoID)
	if p == nil {
		return nil
	}
	if _, err := s.raizEscritura(documentoID); err != nil {
		return err
	}
	if err := s.cargarRelaciones(documentoID); err != nil {
		return err
	}
	r := s.archivos[documentoID]
	if r == nil {
		r = &models.Relaciones{Documento: documentoID}
	}
	nuevo := *r
	nuevo.Logicas = nil
	for _, l := range logicas {
		prev := models.Logica{}
		for _, x := range r.Logicas {
			if x.ID == l.ID {
				prev = x // conserva lo desconocido de la entrada
			}
		}
		prev.ID = l.ID
		prev.Origen.Tabla, prev.Origen.Columnas = l.Origen.Tabla, l.Origen.Columnas
		prev.Destino.Tabla, prev.Destino.Columnas = l.Destino.Tabla, l.Destino.Columnas
		nuevo.Logicas = append(nuevo.Logicas, prev)
	}
	nuevo.Decisiones = nil
	claves := make([]string, 0, len(decisiones))
	for k := range decisiones {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	for _, k := range claves {
		d := models.Decision{}
		for _, x := range r.Decisiones {
			if x.Sugerencia == k {
				d = x
			}
		}
		d.Sugerencia, d.Estado = k, string(decisiones[k])
		nuevo.Decisiones = append(nuevo.Decisiones, d)
	}
	datos, err := nuevo.Serializar()
	if err != nil {
		return err
	}
	if _, err = models.LeerRelaciones(datos); err != nil {
		return err
	}
	ruta := rutaRelaciones(p, documentoID)
	if err = os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		return err
	}
	if err = recovery.EscribirSeguro(ruta, datos); err != nil {
		return err
	}
	if err = s.n.reempaquetar(p); err != nil {
		return err
	}
	s.archivos[documentoID] = &nuevo
	return nil
}

// RelacionesLogicas devuelve las relaciones lógicas aceptadas del documento,
// para dibujarlas con trazo discontinuo (RF-055).
func (s *ModeloService) RelacionesLogicas(x DocumentoRevisionDTO) ([]RelacionLogicaDTO, error) {
	if _, err := s.esquema(x.DocumentoID, x.Revision); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RelacionLogicaDTO, 0, len(s.logicas[x.DocumentoID]))
	for _, r := range s.logicas[x.DocumentoID] {
		out = append(out, RelacionLogicaDTO{ID: r.ID,
			Origen:  ExtremoDTO{Tabla: r.Origen.Tabla, Columnas: slices.Clone(r.Origen.Columnas)},
			Destino: ExtremoDTO{Tabla: r.Destino.Tabla, Columnas: slices.Clone(r.Destino.Columnas)}})
	}
	return out, nil
}

// ---- vistas ----

func (s *ModeloService) revisionVigente(documentoID string, revision *int64) error {
	if _, err := s.n.docs.Instantanea(documentoID); err != nil {
		return err
	}
	if _, vigente := s.n.docs.Texto(documentoID); revision == nil || *revision != vigente {
		return validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	return nil
}

func aVista(x VistaGuardadaDTO, id string) *models.VistaGuardada {
	v := &models.VistaGuardada{ID: id, Documento: x.DocumentoID, Nombre: x.Nombre, Modalidad: models.Modalidad(x.Modalidad), Tablas: slices.Clone(x.Tablas)}
	v.Exploracion = models.Exploracion{Origen: x.Exploracion.Origen, Profundidad: x.Exploracion.Profundidad, Direccion: x.Exploracion.Direccion,
		Tipos: slices.Clone(x.Exploracion.Tipos), Esquemas: slices.Clone(x.Exploracion.Esquemas)}
	if x.Distribucion != nil {
		v.Distribucion = map[string]models.Posicion{}
		for k, p := range x.Distribucion {
			v.Distribucion[k] = models.Posicion{X: p.X, Y: p.Y}
		}
	}
	if x.Personalizaciones != nil {
		v.Personalizaciones = map[string]models.Personalizacion{}
		for k, p := range x.Personalizaciones {
			v.Personalizaciones[k] = models.Personalizacion{Nivel: p.Nivel, Fijada: p.Fijada, CamposOcultos: slices.Clone(p.CamposOcultos)}
		}
	}
	return v
}

func deVista(v *models.VistaGuardada) VistaGuardadaDTO {
	x := VistaGuardadaDTO{DocumentoID: v.Documento, ID: v.ID, Nombre: v.Nombre, Modalidad: string(v.Modalidad), Tablas: slices.Clone(v.Tablas),
		Exploracion: ExploracionVistaDTO{Origen: v.Exploracion.Origen, Profundidad: v.Exploracion.Profundidad, Direccion: v.Exploracion.Direccion,
			Tipos: slices.Clone(v.Exploracion.Tipos), Esquemas: slices.Clone(v.Exploracion.Esquemas)}}
	if v.Distribucion != nil {
		x.Distribucion = map[string]PosicionVistaDTO{}
		for k, p := range v.Distribucion {
			x.Distribucion[k] = PosicionVistaDTO{X: p.X, Y: p.Y}
		}
	}
	if v.Personalizaciones != nil {
		x.Personalizaciones = map[string]PersonalizacionVistaDTO{}
		for k, p := range v.Personalizaciones {
			x.Personalizaciones[k] = PersonalizacionVistaDTO{Nivel: p.Nivel, Fijada: p.Fijada, CamposOcultos: slices.Clone(p.CamposOcultos)}
		}
	}
	return x
}

// GuardarVista guarda una exploración como vista estática o dinámica en
// vistas/<id>.json y la anota en el manifiesto. No toca la fuente (RF-055c).
func (s *ModeloService) GuardarVista(x VistaGuardadaDTO) (VistaGuardadaIDDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return VistaGuardadaIDDTO{}, err
	}
	if err := s.revisionVigente(x.DocumentoID, x.Revision); err != nil {
		return VistaGuardadaIDDTO{}, err
	}
	p, err := s.raizEscritura(x.DocumentoID)
	if err != nil {
		return VistaGuardadaIDDTO{}, err
	}
	s.vistasMu.Lock()
	defer s.vistasMu.Unlock()
	id := ids.Nuevo()
	datos, err := aVista(x, id).Serializar()
	if err != nil {
		return VistaGuardadaIDDTO{}, err
	}
	if _, err = models.LeerVista(datos); err != nil {
		return VistaGuardadaIDDTO{}, err
	}
	ruta := "vistas/" + id + ".json"
	s.n.mu.Lock()
	p.m.Vistas = append(p.m.Vistas, projects.Vista{ID: id, Documento: x.DocumentoID, Ruta: ruta})
	manifiesto, err := p.m.Serializar()
	if err != nil {
		p.m.Vistas = p.m.Vistas[:len(p.m.Vistas)-1]
		s.n.mu.Unlock()
		return VistaGuardadaIDDTO{}, err
	}
	s.n.mu.Unlock()
	abs := filepath.Join(p.raiz, filepath.FromSlash(ruta))
	deshacer := func() {
		_ = os.Remove(abs) // archivo propio recién creado
		s.n.mu.Lock()
		p.m.Vistas = slices.DeleteFunc(p.m.Vistas, func(v projects.Vista) bool { return v.ID == id })
		s.n.mu.Unlock()
	}
	if err = os.MkdirAll(filepath.Dir(abs), 0o750); err == nil {
		err = recovery.EscribirSeguro(abs, datos)
	}
	if err == nil {
		err = recovery.EscribirSeguro(filepath.Join(p.raiz, "manifest.json"), manifiesto)
	}
	if err == nil {
		err = s.n.reempaquetar(p)
	}
	if err != nil {
		deshacer()
		return VistaGuardadaIDDTO{}, err
	}
	s.n.emitir(EventoVistaCambio, VistaCambioDTO{DocumentoID: x.DocumentoID, VistaID: id})
	return VistaGuardadaIDDTO{VistaID: id}, nil
}

// leerVista busca la vista en el manifiesto del documento y la lee.
func (s *ModeloService) leerVista(documentoID, vistaID string) (*proyectoAbierto, *models.VistaGuardada, string, error) {
	p := s.n.proyectoConDocumento(documentoID)
	if p == nil {
		return nil, nil, "", validation.Nuevo(CodigoVistaSinProyecto, nil)
	}
	s.n.mu.Lock()
	var rel string
	for _, v := range p.m.Vistas {
		if v.ID == vistaID && v.Documento == documentoID {
			rel = v.Ruta
		}
	}
	s.n.mu.Unlock()
	if rel == "" {
		return nil, nil, "", validation.Nuevo(CodigoVistaDesconocida, nil)
	}
	abs := filepath.Join(p.raiz, filepath.FromSlash(rel))
	datos, err := os.ReadFile(abs) //nolint:gosec // ruta del manifiesto validada por internal/projects dentro de la raíz
	if err != nil {
		return nil, nil, "", validation.Nuevo(models.CodigoVistaIlegible, map[string]string{"motivo": "lectura"})
	}
	v, err := models.LeerVista(datos)
	if err != nil {
		return nil, nil, "", err
	}
	return p, v, abs, nil
}

// composicion recalcula la exploración de una vista sobre el modelo actual.
// Con un modelo vacío (la fuente no compila) o sin la tabla de origen, no
// propone cambios: devuelve nil.
func (s *ModeloService) composicion(documentoID string, revision *int64, v *models.VistaGuardada) ([]string, error) {
	e, err := s.esquema(documentoID, revision)
	if err != nil {
		return nil, err
	}
	if len(e.Tablas) == 0 {
		return nil, nil
	}
	x := relations.Exploracion{Origen: v.Exploracion.Origen, Profundidad: v.Exploracion.Profundidad, Direccion: relations.Direccion(v.Exploracion.Direccion), Esquemas: v.Exploracion.Esquemas}
	for _, t := range v.Exploracion.Tipos {
		x.Tipos = append(x.Tipos, relations.TipoRelacion(t))
	}
	if slices.Contains(v.Exploracion.Tipos, string(relations.Sugerida)) {
		s.mu.Lock()
		for _, sg := range relations.Sugerir(e, s.decisiones[documentoID]) {
			if sg.Estado == relations.Propuesta {
				e.Relaciones = append(e.Relaciones, sg.Relacion)
			}
		}
		s.mu.Unlock()
	}
	r, err := relations.Explorar(e, x)
	if err != nil {
		if validation.Es(err, relations.CodigoOrigenDesconocido) {
			return []string{}, nil
		}
		return nil, err
	}
	out := make([]string, 0, len(r.Tablas))
	for _, n := range r.Tablas {
		out = append(out, n.ID)
	}
	return out, nil
}

func diferencias(v *models.VistaGuardada, actual []string) DiferenciasVistaDTO {
	d := DiferenciasVistaDTO{Altas: []string{}, Bajas: []string{}}
	if v.Modalidad != models.Dinamica || actual == nil {
		return d
	}
	for _, t := range actual {
		if !slices.Contains(v.Tablas, t) {
			d.Altas = append(d.Altas, t)
		}
	}
	for _, t := range v.Tablas {
		if !slices.Contains(actual, t) {
			d.Bajas = append(d.Bajas, t)
		}
	}
	slices.Sort(d.Altas)
	slices.Sort(d.Bajas)
	return d
}

// Vistas lista las vistas guardadas del documento. Las ilegibles no se
// listan ni se tocan.
func (s *ModeloService) Vistas(x DocumentoRevisionDTO) ([]VistaResumenDTO, error) {
	if _, err := s.esquema(x.DocumentoID, x.Revision); err != nil {
		return nil, err
	}
	p := s.n.proyectoDe(x.DocumentoID)
	if p == nil {
		return []VistaResumenDTO{}, nil
	}
	s.n.mu.Lock()
	var candidatas []string
	for _, v := range p.m.Vistas {
		if v.Documento == x.DocumentoID {
			candidatas = append(candidatas, v.ID)
		}
	}
	s.n.mu.Unlock()
	out := []VistaResumenDTO{}
	for _, id := range candidatas {
		_, v, _, err := s.leerVista(x.DocumentoID, id)
		if err != nil {
			continue
		}
		r := VistaResumenDTO{ID: v.ID, Nombre: v.Nombre, Modalidad: string(v.Modalidad), Tablas: slices.Clone(v.Tablas)}
		if r.Tablas == nil {
			r.Tablas = []string{}
		}
		if v.Modalidad == models.Dinamica {
			actual, err := s.composicion(x.DocumentoID, x.Revision, v)
			if err != nil {
				return nil, err
			}
			d := diferencias(v, actual)
			r.Desactualizada = len(d.Altas)+len(d.Bajas) > 0
		}
		out = append(out, r)
	}
	return out, nil
}

// DocumentoVistasDTO referencia un documento sin exigir su revisión.
type DocumentoVistasDTO struct {
	DocumentoID string `json:"documentoId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *DocumentoVistasDTO) UnmarshalJSON(d []byte) error {
	type alias DocumentoVistasDTO
	a, err := decodificar[alias](d, topeRef)
	*x = DocumentoVistasDTO(a)
	return err
}

// VistaNombreDTO es una vista en el árbol del explorador.
type VistaNombreDTO struct {
	ID        string `json:"id"`
	Nombre    string `json:"nombre"`
	Modalidad string `json:"modalidad"`
}

// VistasGuardadas lista las vistas de un documento para el explorador (002 T044).
// Lee solo los archivos de las vistas: ni analiza ni abre la fuente del
// documento, así que sirve para uno sin abrir. Las ilegibles no se listan ni se tocan.
func (s *ModeloService) VistasGuardadas(x DocumentoVistasDTO) ([]VistaNombreDTO, error) {
	out := []VistaNombreDTO{}
	p := s.n.proyectoConDocumento(x.DocumentoID)
	if p == nil {
		return out, nil
	}
	s.n.mu.Lock()
	var candidatas []string
	for _, v := range p.m.Vistas {
		if v.Documento == x.DocumentoID {
			candidatas = append(candidatas, v.ID)
		}
	}
	s.n.mu.Unlock()
	for _, id := range candidatas {
		_, v, _, err := s.leerVista(x.DocumentoID, id)
		if err != nil {
			continue
		}
		out = append(out, VistaNombreDTO{ID: v.ID, Nombre: v.Nombre, Modalidad: string(v.Modalidad)})
	}
	return out, nil
}

// AbrirVista devuelve la vista guardada tal como se aceptó.
func (s *ModeloService) AbrirVista(x VistaRefDTO) (VistaGuardadaDTO, error) {
	if err := s.revisionVigente(x.DocumentoID, x.Revision); err != nil {
		return VistaGuardadaDTO{}, err
	}
	_, v, _, err := s.leerVista(x.DocumentoID, x.VistaID)
	if err != nil {
		return VistaGuardadaDTO{}, err
	}
	return deVista(v), nil
}

// DiferenciasVista propone las altas y bajas de una vista dinámica antes de
// incorporarlas. En una estática nunca hay diferencias (CA-055e).
func (s *ModeloService) DiferenciasVista(x VistaRefDTO) (DiferenciasVistaDTO, error) {
	if err := s.revisionVigente(x.DocumentoID, x.Revision); err != nil {
		return DiferenciasVistaDTO{}, err
	}
	_, v, _, err := s.leerVista(x.DocumentoID, x.VistaID)
	if err != nil {
		return DiferenciasVistaDTO{}, err
	}
	if v.Modalidad != models.Dinamica {
		return diferencias(v, nil), nil
	}
	actual, err := s.composicion(x.DocumentoID, x.Revision, v)
	if err != nil {
		return DiferenciasVistaDTO{}, err
	}
	return diferencias(v, actual), nil
}

// AceptarDiferenciasVista incorpora a una vista dinámica la composición
// actual de su exploración. La estática no tiene diferencias que aceptar.
func (s *ModeloService) AceptarDiferenciasVista(x VistaRefDTO) (VistaGuardadaDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return VistaGuardadaDTO{}, err
	}
	if err := s.revisionVigente(x.DocumentoID, x.Revision); err != nil {
		return VistaGuardadaDTO{}, err
	}
	p, err := s.raizEscritura(x.DocumentoID)
	if err != nil {
		return VistaGuardadaDTO{}, err
	}
	s.vistasMu.Lock()
	defer s.vistasMu.Unlock()
	_, v, abs, err := s.leerVista(x.DocumentoID, x.VistaID)
	if err != nil {
		return VistaGuardadaDTO{}, err
	}
	if v.Modalidad != models.Dinamica {
		return VistaGuardadaDTO{}, validation.Nuevo(CodigoVistaEstatica, nil)
	}
	actual, err := s.composicion(x.DocumentoID, x.Revision, v)
	if err != nil {
		return VistaGuardadaDTO{}, err
	}
	if actual != nil {
		v.Tablas = actual
	}
	datos, err := v.Serializar()
	if err != nil {
		return VistaGuardadaDTO{}, err
	}
	if _, err = models.LeerVista(datos); err != nil {
		return VistaGuardadaDTO{}, err
	}
	if err = recovery.EscribirSeguro(abs, datos); err != nil {
		return VistaGuardadaDTO{}, err
	}
	if err = s.n.reempaquetar(p); err != nil {
		return VistaGuardadaDTO{}, err
	}
	return deVista(v), nil
}

// ---- detalle de tablas (RF-054) ----

// ColumnaDetalleDTO es el detalle de una columna para los niveles completo y
// detallado.
type ColumnaDetalleDTO struct {
	ID             string `json:"id"`
	Nombre         string `json:"nombre"`
	Tipo           string `json:"tipo"`
	Nulable        bool   `json:"nulable"`
	PK             bool   `json:"pk"`
	Unica          bool   `json:"unica"`
	Incremento     bool   `json:"incremento"`
	Predeterminado string `json:"predeterminado,omitempty"`
	Nota           string `json:"nota,omitempty"`
}

// IndiceDetalleDTO es un índice de una tabla.
type IndiceDetalleDTO struct {
	Nombre   string   `json:"nombre"`
	Columnas []string `json:"columnas"`
	Unico    bool     `json:"unico"`
	PK       bool     `json:"pk"`
}

// TablaDetalleDTO reúne lo que la escena no lleva de una tabla.
type TablaDetalleDTO struct {
	ID       string              `json:"id"`
	Nota     string              `json:"nota,omitempty"`
	Columnas []ColumnaDetalleDTO `json:"columnas"`
	Indices  []IndiceDetalleDTO  `json:"indices"`
}

// DetalleTablas devuelve tipos, nulabilidad, claves, valores predeterminados,
// comentarios e índices de cada tabla de la revisión vigente. Una fuente que
// no compila no tiene detalle.
func (s *ModeloService) DetalleTablas(x DocumentoRevisionDTO) ([]TablaDetalleDTO, error) {
	if s.an == nil {
		return nil, validation.Nuevo(diagrams.CodigoLenguajeNoAdmitido, map[string]string{"lenguaje": string(diagrams.LenguajeDBML)})
	}
	if err := s.revisionVigente(x.DocumentoID, x.Revision); err != nil {
		return nil, err
	}
	texto, _ := s.n.docs.Texto(x.DocumentoID)
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoModelo)
	defer cancelar()
	m, _, err := s.an.Analizar(ctx, texto)
	if err != nil {
		return nil, err
	}
	out := []TablaDetalleDTO{}
	if m == nil {
		return out, nil
	}
	for _, t := range m.Tablas {
		d := TablaDetalleDTO{ID: string(t.ID), Columnas: []ColumnaDetalleDTO{}, Indices: []IndiceDetalleDTO{}}
		if t.Nota != nil {
			d.Nota = *t.Nota
		}
		for _, c := range t.Columnas {
			k := ColumnaDetalleDTO{ID: string(c.ID), Nombre: c.Nombre, Tipo: c.Tipo, Nulable: c.Nulable, PK: c.PK, Unica: c.Unica, Incremento: c.Incremento}
			if c.Predeterminado != nil {
				k.Predeterminado = c.Predeterminado.Valor
			}
			if c.Nota != nil {
				k.Nota = *c.Nota
			}
			d.Columnas = append(d.Columnas, k)
		}
		for _, i := range t.Indices {
			d.Indices = append(d.Indices, IndiceDetalleDTO{Nombre: i.Nombre, Columnas: slices.Clone(i.Columnas), Unico: i.Unico, PK: i.PK})
		}
		out = append(out, d)
	}
	return out, nil
}
