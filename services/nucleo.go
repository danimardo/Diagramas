package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"diagramas/internal/backups"
	"diagramas/internal/clock"
	"diagramas/internal/credentials"
	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/policy"
	"diagramas/internal/preferences"
	"diagramas/internal/projects"
	"diagramas/internal/projects/vinculos"
	"diagramas/internal/recovery"
	"diagramas/internal/rendering"
	"diagramas/internal/session"
	"diagramas/internal/trust"
	"diagramas/internal/validation"
)

// Eventos de 002 (contracts/servicios.md).
const (
	EventoDocumentoRevision     = "documento:revision"
	EventoDocumentoEstado       = "documento:estado"
	EventoAlmacenEstado         = "almacen:estado"
	EventoHistorialLimite       = "historial:limite"
	EventoRecuperacionPendiente = "recuperacion:pendiente"
	EventoAbrir                 = "aplicacion:abrir"
)

// Códigos propios de los servicios de 002.
const (
	CodigoProyectoNoAbierto    = "PRY-NO-ABIERTO"
	CodigoProteccion           = "DOC-PROTECCION-NO-DISPONIBLE"
	CodigoAlcanceNoValido      = "DOC-ALCANCE-NO-VALIDO"
	CodigoDecisionNoValida     = "DOC-DECISION-NO-VALIDA"
	CodigoRecuperacionNoValida = "REC-ACCION-NO-VALIDA"
	// CodigoProyectoDuplicado avisa de que el identificador ya está abierto
	// desde otra ruta (RF-015a). Parámetros: ruta de la copia abierta y nombre.
	CodigoProyectoDuplicado = "PRY-DUPLICADO"
	// CodigoProyectoConCambios impide convertir un proyecto con documentos
	// sin guardar: la conversión parte de los archivos (RF-096).
	CodigoProyectoConCambios = "PRY-CON-CAMBIOS"
	// CodigoProyectoConDocumentos impide cerrar un proyecto con documentos abiertos (RF-007b).
	CodigoProyectoConDocumentos = "PRY-CON-DOCUMENTOS"
	// CodigoEjemploNoAdmitido rechaza un ejemplo en un idioma que no existe (RF-020d).
	CodigoEjemploNoAdmitido = "DOC-EJEMPLO-NO-ADMITIDO"
)

// modoApertura decide qué hacer si el proyecto ya está abierto desde otra ruta.
type modoApertura int

const (
	// abrirAvisando rechaza el duplicado con PRY-DUPLICADO (RF-015a).
	abrirAvisando modoApertura = iota
	// abrirComoCopia abre el duplicado aislado y en solo lectura.
	abrirComoCopia
	// abrirReemplazando sustituye el registro, como al convertir un proyecto.
	abrirReemplazando
)

// OpcionesNucleo reúne lo que la composición inyecta para 002.
type OpcionesNucleo struct {
	Base         *sql.DB
	Datos        string
	Reloj        clock.Reloj
	Credenciales credentials.Almacen
	Emisor       Emisor
	// Parametros de Argon2id; vacío usa los de R-008. Solo las pruebas lo cambian.
	Parametros backups.Parametros
	// Motores de escena por lenguaje (003); vacío hasta elegir el motor JS (D-003-2).
	Motores []diagrams.Motor
	// SinProteccion indica que Base es una base temporal porque la del
	// historial no abrió (RF-008): el aviso de almacén degradado se repite.
	SinProteccion bool
	// Preferencias decide el guardado automático (RF-002, RF-004). Sin ellas
	// el guardado automático queda desactivado.
	Preferencias *preferences.Servicio
	// CarpetaDocumentos es la carpeta de documentos del usuario, base de la
	// carpeta de copias por omisión (RF-081).
	CarpetaDocumentos string
	// Entorno lee las variables de entorno (detección de OneDrive, RF-081).
	// Sin ella se usa el entorno del proceso.
	Entorno func(string) string
}

type proyectoAbierto struct {
	id, raiz, paquete, huellaPaquete string
	m                                *projects.Manifiesto
	soloLectura                      bool
	faltan                           []string
	// copia: duplicado de otro proyecto abierto, con identidad propia y sin
	// escritura (RF-015a).
	copia bool
	// pendiente avisa de lo que no llegó al paquete en una sesión anterior.
	pendiente *SinEmpaquetarDTO
}

// origen es la ruta que eligió el usuario: el paquete o la carpeta.
func (p *proyectoAbierto) origen() string {
	if p.paquete != "" {
		return p.paquete
	}
	return p.raiz
}

// idCopia deriva de forma estable el identificador de una copia duplicada a
// partir del original y de su ruta, con formato UUID.
func idCopia(id, origen string) string {
	h := sha256.Sum256([]byte("copia|" + id + "|" + claveDestino(origen)))
	b := h[:16]
	b[6] = b[6]&0x0f | 0x50
	b[8] = b[8]&0x3f | 0x80
	x := hex.EncodeToString(b)
	return x[0:8] + "-" + x[8:12] + "-" + x[12:16] + "-" + x[16:20] + "-" + x[20:32]
}

// decidirApertura aplica RF-015a y dice si el proyecto debe aislarse como copia.
func (n *Nucleo) decidirApertura(id, origen string, modo modoApertura) (bool, error) {
	if modo == abrirReemplazando {
		return false, nil
	}
	n.mu.Lock()
	ex := n.proyectos[id]
	n.mu.Unlock()
	switch {
	case ex == nil:
		return modo == abrirComoCopia, nil
	case claveDestino(ex.origen()) == claveDestino(origen):
		return false, nil
	case !existe(ex.origen()):
		// El proyecto abierto se movió o se borró: la ruta nueva lo sustituye
		// (relocalizar un reciente no es un duplicado).
		return false, nil
	case modo == abrirComoCopia:
		return true, nil
	}
	return false, validation.Nuevo(CodigoProyectoDuplicado, map[string]string{"ruta": ex.origen(), "nombre": ex.m.Proyecto.Nombre})
}

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}

// aislar da al proyecto y a sus documentos identificadores propios, que no
// chocan con los del original y se repiten al volver a abrir la misma ruta.
// Solo cambia la memoria: ningún archivo se reescribe.
func aislar(pa *projects.ProyectoAbierto, origen string) {
	m := pa.Manifiesto
	m.Proyecto.ID = idCopia(m.Proyecto.ID, origen)
	nuevos := map[string]string{}
	for i := range m.Documentos {
		viejo := m.Documentos[i].ID
		m.Documentos[i].ID = idCopia(viejo, origen)
		nuevos[viejo] = m.Documentos[i].ID
	}
	for i := range m.Vistas {
		if v, ok := nuevos[m.Vistas[i].Documento]; ok {
			m.Vistas[i].Documento = v
		}
	}
	for i, f := range pa.Faltan {
		if v, ok := nuevos[f]; ok {
			pa.Faltan[i] = v
		}
	}
	pa.SoloLectura = true
}

type instantanea struct {
	id, texto string
	revision  int64
}

// Nucleo compone los casos de uso de internal/ para los servicios de 002.
type Nucleo struct {
	op OpcionesNucleo
	// ultimoAviso solo lo tocan AlArrancar y Tic, en la misma gorrutina.
	ultimoAviso time.Time
	// soloProtegidos es el resultado de la última purga; ultimoAvisoLimite,
	// como ultimoAviso, solo lo tocan AlArrancar y Tic.
	soloProtegidos    atomic.Bool
	ultimoAvisoLimite time.Time
	// cierreAutorizado deja cerrar la ventana tras resolver los cambios.
	cierreAutorizado atomic.Bool
	salir            func()
	docs             *documents.Almacen
	hist             *history.Historial
	diario           *recovery.Diario
	confianza        *trust.Confianza
	recientes        *trust.Recientes
	vinculos         *vinculos.Vinculos
	copias           *backups.Copias
	sesion           *session.Almacen
	escenas          *rendering.Planificador

	mu          sync.Mutex
	proyectos   map[string]*proyectoAbierto
	docProyecto map[string]string
	planes      map[string]*documents.Planificador
	pendientes  map[string]instantanea // ruta → instantánea del guardado múltiple en curso
	// enRecuperacion: proyectos con operaciones sin cerrar (UI-DEC-005).
	enRecuperacion map[string]bool
	guardando      sync.Mutex
	// ingenieria es 014, para que la referencia de importación siga al
	// archivo. Nil si no está compuesta.
	ingenieria atomic.Pointer[DependenciasIngenieria]
	// guarda es GuardaPolitica de 016 (RF-130). Nil permite todo.
	guarda atomic.Pointer[policy.Guarda]
	// rendimiento recibe el tamaño de cada escena (017); nil si no se registra.
	rendimiento atomic.Pointer[RendimientoService]
	// lenguajes es el de la última escena pedida por documento (con mu).
	lenguajes map[string]diagrams.Lenguaje

	// Copias automáticas: próxima revisión y fallos vigentes por proyecto
	// (con mu); una sola tanda en segundo plano.
	proximaCopia     map[string]time.Time
	fallosCopia      map[string]CopiaFalloEventoDTO
	ultimoAvisoCopia time.Time
	// Avisos de carpeta en OneDrive sin atender (con mu).
	avisosNube      map[string]CopiaNubeEventoDTO
	ultimoAvisoNube time.Time
	// omitidosCopia: lo que le falta a la última copia de cada proyecto.
	omitidosCopia       map[string]CopiaOmitidosEventoDTO
	ultimoAvisoOmitidos time.Time
	copiando            atomic.Bool
	tandas              sync.WaitGroup
}

// NuevoNucleo crea el núcleo de 002.
func NuevoNucleo(op OpcionesNucleo) *Nucleo {
	if op.Reloj == nil {
		op.Reloj = clock.Sistema()
	}
	if op.Entorno == nil {
		op.Entorno = os.Getenv
	}
	n := &Nucleo{op: op, proyectos: map[string]*proyectoAbierto{}, docProyecto: map[string]string{},
		planes: map[string]*documents.Planificador{}, pendientes: map[string]instantanea{}, enRecuperacion: map[string]bool{}, lenguajes: map[string]diagrams.Lenguaje{},
		proximaCopia: map[string]time.Time{}, fallosCopia: map[string]CopiaFalloEventoDTO{}, avisosNube: map[string]CopiaNubeEventoDTO{}, omitidosCopia: map[string]CopiaOmitidosEventoDTO{}}
	n.docs = documents.NuevoAlmacen(documents.Opciones{Reloj: op.Reloj, Notificar: n.notificar})
	n.hist = history.Nuevo(op.Base, op.Reloj, history.LimitesIniciales())
	// Sin lectura de la base valen los iniciales; el almacén se avisa aparte.
	_ = n.hist.CargarLimites(context.Background())
	n.diario = recovery.Nuevo(op.Base, n.hist, op.Reloj, recovery.Opciones{Escribir: n.escribirInstantanea})
	n.confianza = trust.NuevaConfianza(op.Base, op.Reloj)
	n.recientes = trust.NuevosRecientes(op.Base, op.Reloj, nil)
	n.vinculos = vinculos.NuevosVinculos(op.Base)
	n.sesion = session.Nuevo(op.Base)
	n.escenas = rendering.Nuevo(op.Motores...)
	n.escenas.AlTerminar(func(doc string, rev int64, opID string) {
		n.informarTamano(doc, opID)
		n.emitir(EventoEscenaLista, EscenaListaEventoDTO{DocumentoID: doc, Revision: rev, OperacionID: opID})
	})
	n.copias = backups.Nuevas(op.Base, backups.Opciones{Reloj: op.Reloj, Credenciales: op.Credenciales, Parametros: op.Parametros})
	return n
}

func (n *Nucleo) emitir(nombre string, datos any) {
	if n.op.Emisor != nil {
		n.op.Emisor.Emitir(nombre, datos)
	}
}

// DocumentoRevisionEventoDTO es la carga de documento:revision.
type DocumentoRevisionEventoDTO struct {
	DocumentoID string `json:"documentoId"`
	Revision    int64  `json:"revision"`
	Origen      string `json:"origen"`
}

// DocumentoEstadoEventoDTO es la carga de documento:estado.
type DocumentoEstadoEventoDTO struct {
	DocumentoID string `json:"documentoId"`
	Estado      string `json:"estado"`
	SoloLectura bool   `json:"soloLectura"`
	Motivo      string `json:"motivo,omitempty"`
}

// AlmacenEstadoEventoDTO es la carga de almacen:estado (RF-008).
type AlmacenEstadoEventoDTO struct {
	Estado string `json:"estado"`
}

// HistorialLimiteEventoDTO es la carga de historial:limite (RF-009, CA-009).
type HistorialLimiteEventoDTO struct {
	// SoloProtegidos: se supera un límite del historial y lo que queda está
	// protegido; no se ha borrado.
	SoloProtegidos bool `json:"soloProtegidos"`
}

// purgar aplica la retención y avisa cuando cambia el estado de los límites.
func (n *Nucleo) purgar(ctx context.Context) {
	inf, err := n.hist.Purgar(ctx)
	if err != nil {
		n.degradado(err)
		return
	}
	if n.soloProtegidos.Swap(inf.SoloProtegidos) != inf.SoloProtegidos {
		n.emitir(EventoHistorialLimite, HistorialLimiteEventoDTO{SoloProtegidos: inf.SoloProtegidos})
	}
}

// RecuperacionPendienteEventoDTO es la carga de recuperacion:pendiente.
type RecuperacionPendienteEventoDTO struct {
	Proyectos []string `json:"proyectos"`
}

// AbrirEventoDTO es la carga de aplicacion:abrir (T039).
type AbrirEventoDTO struct {
	Documentos []string      `json:"documentos"`
	Proyectos  []ProyectoDTO `json:"proyectos"`
	Fallidas   int           `json:"fallidas"`
}

func (n *Nucleo) notificar(e documents.Evento) {
	switch e.Tipo {
	case documents.EventoRevision:
		n.mu.Lock()
		if p := n.planes[e.DocumentoID]; p != nil {
			p.Cambio(n.op.Reloj.Ahora())
		}
		n.mu.Unlock()
		if n.escenas != nil {
			n.escenas.FijarRevision(e.DocumentoID, e.Revision)
		}
		n.emitir(EventoDocumentoRevision, DocumentoRevisionEventoDTO{DocumentoID: e.DocumentoID, Revision: e.Revision, Origen: string(e.Origen)})
	case documents.EventoEstado:
		n.emitir(EventoDocumentoEstado, DocumentoEstadoEventoDTO{DocumentoID: e.DocumentoID, Estado: string(e.Estado), SoloLectura: e.SoloLectura, Motivo: e.Motivo})
	}
}

// intervaloAviso repite el aviso sin protección para que la banda aparezca
// aunque la interfaz se conecte después del arranque.
const intervaloAviso = 5 * time.Second

func (n *Nucleo) avisarSinProteccion() {
	n.ultimoAviso = n.op.Reloj.Ahora()
	n.emitir(EventoAlmacenEstado, AlmacenEstadoEventoDTO{Estado: "degradado"})
}

// degradado avisa de que la base interna no protege los cambios (RF-008).
func (n *Nucleo) degradado(err error) {
	if err != nil {
		n.emitir(EventoAlmacenEstado, AlmacenEstadoEventoDTO{Estado: "degradado"})
	}
}

func huellaArchivo(ruta string) string {
	f, err := os.Open(ruta) //nolint:gosec // paquete abierto por el usuario
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }() // lectura
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// tipoPorExtension deduce el tipo de un archivo independiente.
func tipoPorExtension(ruta string) string {
	switch strings.ToLower(filepath.Ext(ruta)) {
	case ".dbml":
		return "dbml"
	case ".mmd", ".mermaid":
		return "mermaid"
	case ".puml", ".plantuml":
		return "plantuml"
	case ".seq":
		return "diagrams"
	case ".bpmn":
		return "bpmn"
	}
	return ""
}

func (n *Nucleo) proyecto(id string) (*proyectoAbierto, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	p, ok := n.proyectos[id]
	if !ok {
		return nil, validation.Nuevo(CodigoProyectoNoAbierto, nil)
	}
	return p, nil
}

func (n *Nucleo) proyectoDe(docID string) *proyectoAbierto {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.proyectos[n.docProyecto[docID]]
}

// proyectoConDocumento devuelve el proyecto abierto que declara el documento,
// esté o no abierto el documento (vistas guardadas desde el explorador).
func (n *Nucleo) proyectoConDocumento(docID string) *proyectoAbierto {
	if p := n.proyectoDe(docID); p != nil {
		return p
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, p := range n.proyectos {
		if slices.ContainsFunc(p.m.Documentos, func(d projects.Documento) bool { return d.ID == docID }) {
			return p
		}
	}
	return nil
}

// restringir aplica el modo de solo lectura de un documento de proyecto:
// formato posterior o proyecto sin escritura concedida (RF-022, RF-080).
func (n *Nucleo) restringir(ctx context.Context, p *proyectoAbierto, docID string) {
	motivo := n.motivoRestriccion(ctx, p)
	_ = n.docs.FijarSoloLectura(docID, motivo != "", motivo) // el documento está abierto
}

// motivoRestriccion dice por qué no se puede escribir en el proyecto, o "".
func (n *Nucleo) motivoRestriccion(ctx context.Context, p *proyectoAbierto) string {
	n.mu.Lock()
	recuperando := n.enRecuperacion[p.id]
	n.mu.Unlock()
	switch {
	case recuperando:
		return "recuperacion"
	case p.copia:
		return "copia-duplicada"
	case p.soloLectura:
		return "formato-posterior"
	case !n.confianza.Permite(ctx, p.id, trust.RecursoProyecto, trust.Escritura):
		return "proyecto-ajeno"
	}
	return ""
}

// preparar crea el planificador y el estado de partida del deshacer.
func (n *Nucleo) preparar(ctx context.Context, inst documents.Instantanea) {
	n.mu.Lock()
	if n.planes[inst.ID] == nil {
		p, _ := documents.NuevoPlanificador(documents.IntervaloInicial, n.op.Reloj.Ahora()) // intervalo admitido
		n.planes[inst.ID] = p
	}
	n.mu.Unlock()
	e, err := n.hist.Actual(ctx, inst.ID, history.AmbitoDocumento)
	if err == nil && string(e.Datos) == inst.Texto {
		return // el deshacer persistente sigue donde estaba
	}
	if err != nil && !validation.Es(err, history.CodigoSinHistorial) {
		n.degradado(err)
		return
	}
	n.degradado(n.hist.IniciarDeshacer(ctx, inst.ID, history.AmbitoDocumento, []byte(inst.Texto)))
}

func (n *Nucleo) registrarProyecto(p *proyectoAbierto) {
	n.mu.Lock()
	previo := n.proyectos[p.id]
	n.proyectos[p.id] = p
	retirar := false
	if previo != nil && previo.raiz != p.raiz {
		// Relocalizado: lo que falló con la ruta anterior ya no vale.
		_, retirar = n.fallosCopia[p.id]
		delete(n.fallosCopia, p.id)
		delete(n.proximaCopia, p.id)
	}
	nombre := p.m.Proyecto.Nombre
	n.mu.Unlock()
	if retirar {
		n.emitir(EventoCopiaFallo, CopiaFalloEventoDTO{ProyectoID: p.id, Nombre: nombre})
	}
}

// cerrarProyecto retira un proyecto sin documentos abiertos. No toca sus
// archivos: lo que no llegó a un paquete se vuelve a ofrecer al abrirlo.
func (n *Nucleo) cerrarProyecto(id string) error {
	n.guardando.Lock() // un guardado múltiple en curso termina antes
	defer n.guardando.Unlock()
	n.mu.Lock()
	p, ok := n.proyectos[id]
	if !ok {
		n.mu.Unlock()
		return validation.Nuevo(CodigoProyectoNoAbierto, nil)
	}
	for _, pid := range n.docProyecto {
		if pid == id {
			n.mu.Unlock()
			return validation.Nuevo(CodigoProyectoConDocumentos, nil)
		}
	}
	nombre := p.m.Proyecto.Nombre
	_, retirar := n.fallosCopia[id]
	delete(n.proyectos, id)
	delete(n.fallosCopia, id)
	delete(n.proximaCopia, id)
	n.mu.Unlock()
	if retirar {
		n.emitir(EventoCopiaFallo, CopiaFalloEventoDTO{ProyectoID: id, Nombre: nombre})
	}
	return nil
}

// abrirCarpeta registra un proyecto en carpeta.
func (n *Nucleo) abrirCarpeta(ctx context.Context, raiz string, modo modoApertura) (*proyectoAbierto, error) {
	if !filepath.IsAbs(raiz) {
		return nil, validation.Nuevo(projects.CodigoRutaNoValida, nil)
	}
	pa, err := projects.AbrirCarpeta(raiz)
	if err != nil {
		return nil, err
	}
	copia, err := n.decidirApertura(pa.Manifiesto.Proyecto.ID, raiz, modo)
	if err != nil {
		return nil, err
	}
	if copia {
		aislar(pa, raiz)
	}
	p := &proyectoAbierto{id: pa.Manifiesto.Proyecto.ID, raiz: raiz, m: pa.Manifiesto, soloLectura: pa.SoloLectura, faltan: pa.Faltan, copia: copia}
	n.registrarProyecto(p)
	n.asignarHistorial(ctx, p)
	n.degradado(n.recientes.Anotar(ctx, trust.Reciente{Tipo: trust.TipoProyecto, Ruta: raiz, Nombre: p.m.Proyecto.Nombre}))
	return p, nil
}

// asignarHistorial relaciona con el proyecto el historial que ya tengan sus
// documentos (RF-088).
func (n *Nucleo) asignarHistorial(ctx context.Context, p *proyectoAbierto) {
	docs := make([]string, 0, len(p.m.Documentos))
	for _, d := range p.m.Documentos {
		docs = append(docs, d.ID)
	}
	n.degradado(n.hist.AsignarProyecto(ctx, p.id, p.m.Proyecto.Nombre, docs))
}

// abrirPaquete valida el paquete y lo extrae en una carpeta de trabajo
// propia; al guardar se vuelve a empaquetar. Lo que no llegó al paquete en un
// guardado anterior no se borra (prepararTrabajo).
func (n *Nucleo) abrirPaquete(ctx context.Context, ruta string, modo modoApertura) (*proyectoAbierto, error) {
	if !filepath.IsAbs(ruta) {
		return nil, validation.Nuevo(projects.CodigoRutaNoValida, nil)
	}
	f, err := os.Open(ruta) //nolint:gosec // paquete elegido por el usuario
	if err != nil {
		return nil, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	inf, err := projects.ValidarPaquete(f, info.Size(), projects.TopesIniciales())
	_ = f.Close() // lectura
	if err != nil {
		return nil, err
	}
	copia, err := n.decidirApertura(inf.Manifiesto.Proyecto.ID, ruta, modo)
	if err != nil {
		return nil, err
	}
	idTrabajo := inf.Manifiesto.Proyecto.ID
	if copia {
		idTrabajo = idCopia(idTrabajo, ruta) // no pisar la carpeta de trabajo del original
	}
	trabajo := filepath.Join(n.op.Datos, "trabajo", idTrabajo)
	aviso, err := n.prepararTrabajo(trabajo, ruta)
	if err != nil {
		return nil, err
	}
	pa, err := projects.AbrirCarpeta(trabajo)
	if err != nil {
		return nil, err
	}
	if copia {
		aislar(pa, ruta)
	}
	p := &proyectoAbierto{id: pa.Manifiesto.Proyecto.ID, raiz: trabajo, paquete: ruta, huellaPaquete: huellaArchivo(ruta),
		m: pa.Manifiesto, soloLectura: pa.SoloLectura, faltan: pa.Faltan, copia: copia, pendiente: aviso}
	n.registrarProyecto(p)
	n.asignarHistorial(ctx, p)
	n.degradado(n.recientes.Anotar(ctx, trust.Reciente{Tipo: trust.TipoProyecto, Ruta: ruta, Nombre: p.m.Proyecto.Nombre}))
	return p, nil
}

// reempaquetar sustituye el paquete por la carpeta de trabajo si nadie lo
// cambió fuera desde que se abrió.
func (n *Nucleo) reempaquetar(p *proyectoAbierto) error {
	if p == nil || p.paquete == "" {
		return nil
	}
	if huellaArchivo(p.paquete) != p.huellaPaquete {
		return validation.Nuevo(documents.CodigoConflicto, map[string]string{"motivo": "paquete"})
	}
	tmp := filepath.Join(filepath.Dir(p.paquete), "."+filepath.Base(p.paquete)+"-"+p.id[:8]+".tmp")
	_ = os.Remove(tmp) // restos de un intento anterior propio
	// Antes de empaquetar: lo que se escriba después no cuenta como incluido.
	carpeta, err := huellaCarpeta(p.raiz)
	if err != nil {
		return err
	}
	if err := projects.Empaquetar(p.raiz, tmp, projects.TopesIniciales()); err != nil {
		return err
	}
	if err := os.Rename(tmp, p.paquete); err != nil {
		_ = os.Remove(tmp) // temporal propio
		return err
	}
	huella := huellaArchivo(p.paquete)
	n.mu.Lock()
	p.huellaPaquete, p.pendiente = huella, nil
	n.mu.Unlock()
	n.sellar(p.raiz, p.paquete, huella, carpeta)
	return nil
}

// documentoDeProyecto busca la ruta entre los documentos propios de los
// proyectos abiertos: el archivo conserva una sola identidad (CA-019) aunque
// se abra por su ruta.
func (n *Nucleo) documentoDeProyecto(ruta string) (AbrirDTO, bool) {
	clave := claveDestino(ruta)
	n.mu.Lock()
	defer n.mu.Unlock()
	for id, p := range n.proyectos {
		for _, d := range p.m.Documentos {
			if !d.Vinculado && claveDestino(filepath.Join(p.raiz, filepath.FromSlash(d.Ruta))) == clave {
				return AbrirDTO{ProyectoID: id, DocumentoID: d.ID}, true
			}
		}
	}
	return AbrirDTO{}, false
}

// rutaEnProyecto localiza el archivo de un documento del proyecto. Uno
// vinculado exige su ruta local y el permiso de lectura.
func (n *Nucleo) rutaEnProyecto(ctx context.Context, p *proyectoAbierto, documentoID string) (projects.Documento, string, error) {
	for _, doc := range p.m.Documentos {
		if doc.ID != documentoID {
			continue
		}
		if !doc.Vinculado {
			return doc, filepath.Join(p.raiz, filepath.FromSlash(doc.Ruta)), nil
		}
		local, ok, err := n.vinculos.Ruta(ctx, doc.ID)
		if err != nil || !ok {
			return doc, "", validation.Nuevo(documents.CodigoNoEncontrado, map[string]string{"motivo": "vinculo-pendiente"})
		}
		if !n.confianza.Permite(ctx, p.id, local, trust.Lectura) {
			return doc, "", validation.Nuevo(documents.CodigoSinPermiso, map[string]string{"motivo": "recurso-externo"})
		}
		return doc, local, nil
	}
	return projects.Documento{}, "", validation.Nuevo(documents.CodigoNoEncontrado, nil)
}

// abrirDocumento sigue la referencia del contrato.
func (n *Nucleo) abrirDocumento(ctx context.Context, ref AbrirDTO) (documents.Instantanea, error) {
	switch {
	case ref.RutaLocal != "":
		if !filepath.IsAbs(ref.RutaLocal) {
			return documents.Instantanea{}, validation.Nuevo(documents.CodigoRutaNoValida, nil)
		}
		if propio, ok := n.documentoDeProyecto(ref.RutaLocal); ok {
			// RUTA-NO-VALIDA: ya estaba abierto como suelto y conserva esa identidad.
			if inst, err := n.abrirDocumento(ctx, propio); !validation.Es(err, documents.CodigoRutaNoValida) {
				return inst, err
			}
		}
		tipo := tipoPorExtension(ref.RutaLocal)
		if tipo == "" {
			return documents.Instantanea{}, validation.Nuevo(documents.CodigoTipoNoAdmitido, nil)
		}
		id, err := n.hist.DocumentoPorRuta(ctx, filepath.Clean(ref.RutaLocal))
		if err != nil {
			n.degradado(err)
			inst, errAbrir := n.docs.Abrir(ref.RutaLocal, tipo)
			return inst, errAbrir
		}
		inst, err := n.docs.AbrirComo(id, ref.RutaLocal, tipo)
		if err != nil {
			return inst, err
		}
		n.degradado(n.recientes.Anotar(ctx, trust.Reciente{Tipo: trust.TipoDocumento, Ruta: ref.RutaLocal, Nombre: inst.Nombre}))
		n.preparar(ctx, inst)
		return inst, nil
	case ref.ProyectoID != "":
		p, err := n.proyecto(ref.ProyectoID)
		if err != nil {
			return documents.Instantanea{}, err
		}
		doc, ruta, err := n.rutaEnProyecto(ctx, p, ref.DocumentoID)
		if err != nil {
			return documents.Instantanea{}, err
		}
		inst, err := n.docs.AbrirComo(doc.ID, ruta, doc.Tipo)
		if err != nil {
			return inst, err
		}
		n.mu.Lock()
		n.docProyecto[doc.ID] = p.id
		n.mu.Unlock()
		// El consumo del historial se muestra por proyecto (RF-088).
		n.degradado(n.hist.AnotarDocumento(ctx, doc.ID, p.id))
		n.restringir(ctx, p, doc.ID)
		n.preparar(ctx, inst)
		return n.docs.Instantanea(doc.ID)
	case ref.DocumentoID != "":
		if p := n.proyectoDe(ref.DocumentoID); p != nil {
			n.restringir(ctx, p, ref.DocumentoID)
		}
		return n.docs.Instantanea(ref.DocumentoID)
	}
	return documents.Instantanea{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
}

// escribirInstantanea es el escritor del diario: guarda la instantánea
// preparada del documento cuya ruta coincide.
func (n *Nucleo) escribirInstantanea(ruta string, datos []byte) error {
	n.mu.Lock()
	s, ok := n.pendientes[claveDestino(ruta)]
	n.mu.Unlock()
	if !ok {
		// Revertir o completar tras reiniciar: no hay fuente abierta.
		return recovery.EscribirSeguro(ruta, datos)
	}
	_, err := n.docs.GuardarInstantanea(context.Background(), s.id, s.texto, s.revision)
	return err
}

// guardarUno guarda un documento y, si es de un paquete, lo reempaqueta.
func (n *Nucleo) guardarUno(ctx context.Context, id string) (documents.ResultadoGuardado, error) {
	r, err := n.docs.Guardar(ctx, id)
	if err != nil {
		return r, err
	}
	return r, n.reempaquetar(n.proyectoDe(id))
}

// guardarComo escribe en un destino nuevo y deja la versión del guardado manual.
func (n *Nucleo) guardarComo(ctx context.Context, id, destino string) (documents.ResultadoGuardado, error) {
	previo, errPrevio := n.docs.Instantanea(id)
	referencia := n.referenciaSuelta(ctx, id)
	r, err := n.docs.GuardarComo(ctx, id, destino)
	if err == nil && errPrevio == nil {
		n.versionGuardado(ctx, previo, r.Revision)
	}
	if di := n.ingenieria.Load(); err == nil && di != nil && referencia != "" {
		n.seguirImportacion(ctx, referencia, di.idDeArchivo(ctx, id))
	}
	return r, err
}

// versionGuardado crea la versión de un guardado manual con cambios (002
// RF-010). previo es la instantánea tomada antes de escribir y revision la
// que quedó guardada. El archivo ya está escrito: un fallo del historial solo
// avisa. El guardado automático no pasa por aquí.
func (n *Nucleo) versionGuardado(ctx context.Context, previo documents.Instantanea, revision int64) {
	if previo.Estado == documents.Limpio {
		return
	}
	texto := previo.Texto
	if t, err := n.docs.TextoDeRevision(previo.ID, revision); err == nil {
		texto = t
	}
	_, err := n.hist.CrearPunto(ctx, previo.ID, []byte(texto), history.Automatico, history.EtiquetaGuardado)
	if err != nil {
		n.degradado(err)
		return
	}
	n.purgar(ctx)
}

// ResultadoRecibidas resume las rutas recibidas de otra instancia.
type ResultadoRecibidas = AbrirEventoDTO

// AbrirRecibidas abre las rutas que reenvía una segunda instancia (T039) y
// avisa a la ventana. Las rutas ya vienen validadas por internal/instance.
func (n *Nucleo) AbrirRecibidas(ctx context.Context, rutas []string) ResultadoRecibidas {
	res := ResultadoRecibidas{Documentos: []string{}, Proyectos: []ProyectoDTO{}}
	for _, r := range rutas {
		var err error
		switch {
		case strings.EqualFold(filepath.Ext(r), ".diagramas"):
			var p *proyectoAbierto
			if p, err = n.abrirPaquete(ctx, r, abrirAvisando); err == nil {
				err = n.anotarProyecto(ctx, &res, p)
			}
		case strings.EqualFold(filepath.Base(r), "manifest.json"):
			var p *proyectoAbierto
			if p, err = n.abrirCarpeta(ctx, filepath.Dir(r), abrirAvisando); err == nil {
				err = n.anotarProyecto(ctx, &res, p)
			}
		default:
			var inst documents.Instantanea
			if inst, err = n.abrirDocumento(ctx, AbrirDTO{RutaLocal: r}); err == nil {
				res.Documentos = append(res.Documentos, inst.ID)
			}
		}
		if err != nil {
			res.Fallidas++
		}
	}
	n.emitir(EventoAbrir, res)
	return res
}

// AlArrancar avisa de operaciones interrumpidas y purga el historial.
func (n *Nucleo) AlArrancar(ctx context.Context) {
	if n.op.SinProteccion {
		n.avisarSinProteccion()
	}
	if ids := n.refrescarRecuperacion(ctx); len(ids) > 0 {
		n.emitir(EventoRecuperacionPendiente, RecuperacionPendienteEventoDTO{Proyectos: ids})
	}
	n.purgar(ctx)
	n.ultimoAvisoLimite = n.op.Reloj.Ahora()
}

// Tic ejecuta lo que toca de borrador, guardado automático y punto (R-007).
// La composición lo llama cada segundo.
func (n *Nucleo) Tic(ctx context.Context) {
	ahora := n.op.Reloj.Ahora()
	if n.op.SinProteccion && ahora.Sub(n.ultimoAviso) >= intervaloAviso {
		n.avisarSinProteccion()
	}
	// La ventana puede no estar escuchando cuando cambió: el aviso se repite.
	if n.soloProtegidos.Load() && ahora.Sub(n.ultimoAvisoLimite) >= intervaloAviso {
		n.ultimoAvisoLimite = ahora
		n.emitir(EventoHistorialLimite, HistorialLimiteEventoDTO{SoloProtegidos: true})
	}
	n.copiarProgramadas(ctx, ahora)
	n.mu.Lock()
	planes := make(map[string]*documents.Planificador, len(n.planes))
	maps.Copy(planes, n.planes)
	n.mu.Unlock()
	// RF-002: el guardado automático está desactivado por omisión; el borrador
	// y el punto automático no dependen de él.
	autoguardado, intervalo := false, documents.IntervaloInicial
	if n.op.Preferencias != nil && len(planes) > 0 {
		autoguardado, intervalo = n.op.Preferencias.Autoguardado() //nolint:contextcheck // lectura breve de preferencias, sin cancelación
	}
	for id, p := range planes {
		_ = p.FijarIntervalo(intervalo) // los valores de preferencias ya están validados
		inst, err := n.docs.Instantanea(id)
		if err != nil {
			continue
		}
		acc := p.Tic(ahora, documents.Situacion{
			Modificado:   inst.Estado == documents.Modificado || inst.Estado == documents.FalloAlGuardar,
			TieneRuta:    inst.Ruta != "" && !inst.SoloLectura,
			Autoguardado: autoguardado,
			EnConflicto:  inst.Estado == documents.EnConflicto,
		})
		if acc.Borrador {
			if _, err = n.hist.CrearPunto(ctx, id, []byte(inst.Texto), history.Borrador, ""); err == nil {
				p.Hecho(documents.AccionBorrador, ahora)
			}
			n.degradado(err)
		}
		if acc.Guardar {
			if _, err = n.guardarUno(ctx, id); err == nil {
				p.Hecho(documents.AccionGuardar, ahora)
			}
		}
		if acc.Punto {
			if _, err = n.hist.CrearPunto(ctx, id, []byte(inst.Texto), history.Automatico, ""); err == nil {
				p.Hecho(documents.AccionPunto, ahora)
				n.purgar(ctx)
			} else {
				n.degradado(err)
			}
		}
	}
}

// nucleo tolera unas dependencias vacías, como en la prueba de superficie.
func nucleo(d *Dependencias) *Nucleo {
	if d == nil {
		return nil
	}
	return d.Nucleo
}

func (n *Nucleo) anotarProyecto(ctx context.Context, res *ResultadoRecibidas, p *proyectoAbierto) error {
	dto, err := n.proyectoDTO(ctx, p)
	if err == nil {
		res.Proyectos = append(res.Proyectos, dto)
	}
	return err
}

// refrescarRecuperacion recalcula los proyectos con operaciones sin cerrar,
// reaplica la restricción a sus documentos abiertos y los devuelve.
func (n *Nucleo) refrescarRecuperacion(ctx context.Context) []string {
	pend, err := n.diario.Pendientes(ctx)
	n.degradado(err)
	nuevos := map[string]bool{}
	ids := []string{}
	for _, p := range pend {
		if !nuevos[p.ProyectoID] {
			nuevos[p.ProyectoID] = true
			ids = append(ids, p.ProyectoID)
		}
	}
	n.mu.Lock()
	n.enRecuperacion = nuevos
	abiertos := map[string]*proyectoAbierto{}
	for doc, pid := range n.docProyecto {
		if p := n.proyectos[pid]; p != nil {
			abiertos[doc] = p
		}
	}
	n.mu.Unlock()
	for doc, p := range abiertos {
		n.restringir(ctx, p, doc)
	}
	return ids
}

// EventoCerrarVentana pide a la interfaz el diálogo de cierre agrupado
// (RF-007) porque la ventana se cerró con cambios sin guardar.
const EventoCerrarVentana = "ventana:cerrar"

// CerrarVentanaEventoDTO es la carga de ventana:cerrar.
type CerrarVentanaEventoDTO struct {
	Documentos []string `json:"documentos"`
}

// conCambios devuelve los documentos abiertos que se perderían al salir.
func (n *Nucleo) conCambios() []string {
	var ids []string
	for _, id := range n.docs.Abiertos() {
		i, err := n.docs.Instantanea(id)
		if err != nil {
			continue
		}
		switch i.Estado {
		case documents.Modificado, documents.FalloAlGuardar, documents.EnConflicto:
			ids = append(ids, id)
		}
	}
	return ids
}

// SolicitarCierre decide si la ventana puede cerrarse. Con cambios sin
// guardar y sin permiso previo, emite ventana:cerrar y devuelve false para
// que la composición cancele el cierre.
func (n *Nucleo) SolicitarCierre() bool {
	if n.cierreAutorizado.Load() {
		return true
	}
	ids := n.conCambios()
	if len(ids) == 0 {
		return true
	}
	n.emitir(EventoCerrarVentana, CerrarVentanaEventoDTO{Documentos: ids})
	return false
}

// AlSalir fija cómo cierra la composición la ventana tras PermitirCierre.
func (n *Nucleo) AlSalir(f func()) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.salir = f
}

func (n *Nucleo) permitirCierre() {
	n.cierreAutorizado.Store(true)
	n.mu.Lock()
	f := n.salir
	n.mu.Unlock()
	if f != nil {
		f()
	}
}
