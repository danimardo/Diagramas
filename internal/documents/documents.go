// Package documents es el dueño de la fuente en memoria de cada documento y
// de su revisión (002, R-006, RF-016): aplica los cambios de las vistas,
// guarda con seguridad (R-005) y resuelve el conflicto una vez por documento
// (RF-ACL-074). No depende de Wails ni de la base interna.
package documents

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/ids"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Códigos de error estables (contrato de servicios de 002).
const (
	CodigoNoEncontrado        = "DOC-NO-ENCONTRADO"
	CodigoRevisionObsoleta    = "DOC-REVISION-OBSOLETA"
	CodigoSoloLectura         = "DOC-SOLO-LECTURA"
	CodigoConflicto           = "DOC-CONFLICTO"
	CodigoSinPermiso          = "DOC-SIN-PERMISO"
	CodigoSinEspacio          = "DOC-SIN-ESPACIO"
	CodigoRutaNoValida        = "DOC-RUTA-NO-VALIDA"
	CodigoTipoNoAdmitido      = "DOC-TIPO-NO-ADMITIDO"
	CodigoOrigenNoValido      = "DOC-ORIGEN-NO-VALIDO"
	CodigoAccionNoValida      = "DOC-ACCION-NO-VALIDA"
	CodigoRevisionDesconocida = "REN-REVISION-DESCONOCIDA"
	// CodigoCaracterNoAdmitido: el texto tiene un carácter que no cabe en la
	// codificación que declara el archivo.
	CodigoCaracterNoAdmitido = "DOC-CARACTER-NO-ADMITIDO"
)

// Topes del contrato (D-002-2, a confirmar con la medición de T034).
const (
	MaxCambios         = 1000
	MaxTexto           = 16 << 20
	MaxRegistroCambios = 256
)

// TiposAdmitidos son los tipos de documento de 002; otras funcionalidades
// añaden los suyos. «diagrams» es la sintaxis de secuencias propia de Diagramas
// (extensión .seq; 007, H-1).
var TiposAdmitidos = map[string]bool{"dbml": true, "mermaid": true, "plantuml": true, "diagrams": true, "bpmn": true}

// Origen de un cambio (deshacer.origen, T030).
type Origen string

// Orígenes admitidos.
const (
	OrigenCodigo   Origen = "codigo"
	OrigenLienzo   Origen = "lienzo"
	OrigenRefactor Origen = "refactor"
)

// Estado del documento (data-model.md de 002).
type Estado string

// Estados del documento.
const (
	Limpio         Estado = "limpio"
	Modificado     Estado = "modificado"
	Guardando      Estado = "guardando"
	EnConflicto    Estado = "en-conflicto"
	FalloAlGuardar Estado = "fallo-al-guardar"
)

// Cambio sustituye el rango UTF-16 [Desde, Hasta) por Texto (T031).
type Cambio struct {
	Desde int    `json:"desde"`
	Hasta int    `json:"hasta"`
	Texto string `json:"texto"`
}

// Solicitud de AplicarCambios.
type Solicitud struct {
	DocumentoID  string
	RevisionBase int64
	Cambios      []Cambio
	Grupo        string
	Origen       Origen
}

// RegistroCambio es lo que llevó el documento a Revision.
type RegistroCambio struct {
	Revision int64    `json:"revision"`
	Cambios  []Cambio `json:"cambios"`
	Origen   Origen   `json:"origen"`
}

// Resultado de AplicarCambios. Con DOC-REVISION-OBSOLETA lleva los cambios
// desde la revisión base para que la vista rebase los suyos (T032), o pide el
// texto completo si esos cambios ya no se conservan.
type Resultado struct {
	Revision      int64
	CambiosDesde  []RegistroCambio
	RequiereTexto bool
}

// Huella de lo último leído o escrito (R-005).
type Huella struct {
	SHA        string
	Tamano     int64
	Modificado time.Time
}

// Instantanea de un documento.
type Instantanea struct {
	ID          string
	Nombre      string
	Ruta        string
	Tipo        string
	Revision    int64
	Texto       string
	Estado      Estado
	SoloLectura bool
	Motivo      string
}

// InfoEstado es el estado visible de un documento.
type InfoEstado struct {
	Estado      Estado
	SoloLectura bool
	Motivo      string
}

// Tipos de evento (contrato de servicios de 002).
const (
	EventoRevision = "documento:revision"
	EventoEstado   = "documento:estado"
)

// Evento avisa a las vistas; el estado se consulta después.
type Evento struct {
	Tipo        string
	DocumentoID string
	Revision    int64
	Origen      Origen
	Estado      Estado
	SoloLectura bool
	Motivo      string
}

// Opciones del almacén.
type Opciones struct {
	Reloj     clock.Reloj
	Notificar func(Evento)
	Sistema   Sistema
	// Esperar se sustituye en las pruebas para no dormir.
	Esperar func(time.Duration)
}

type documento struct {
	mu          sync.Mutex
	guardar     sync.Mutex // serializa los guardados del documento
	id          string
	nombre      string
	ruta        string
	tipo        string
	texto       string
	revision    int64
	estado      Estado
	soloLectura bool
	motivo      string
	base        Huella
	conflicto   Huella // lo que había en disco al detectar el conflicto
	registro    []RegistroCambio
}

func (d *documento) instantanea() Instantanea {
	return Instantanea{ID: d.id, Nombre: d.nombre, Ruta: d.ruta, Tipo: d.tipo, Revision: d.revision,
		Texto: d.texto, Estado: d.estado, SoloLectura: d.soloLectura, Motivo: d.motivo}
}

func (d *documento) eventoEstado() Evento {
	return Evento{Tipo: EventoEstado, DocumentoID: d.id, Revision: d.revision, Estado: d.estado,
		SoloLectura: d.soloLectura, Motivo: d.motivo}
}

// Almacen guarda una fuente en memoria por documento.
type Almacen struct {
	mu      sync.Mutex
	op      Opciones
	docs    map[string]*documento
	porRuta map[string]string
	nuevos  int
}

// NuevoAlmacen crea el almacén.
func NuevoAlmacen(op Opciones) *Almacen {
	if op.Reloj == nil {
		op.Reloj = clock.Sistema()
	}
	if op.Notificar == nil {
		op.Notificar = func(Evento) {}
	}
	if op.Sistema == nil {
		op.Sistema = SistemaOS{}
	}
	if op.Esperar == nil {
		op.Esperar = time.Sleep
	}
	return &Almacen{op: op, docs: map[string]*documento{}, porRuta: map[string]string{}}
}

func (a *Almacen) notificar(eventos ...Evento) {
	for _, e := range eventos {
		a.op.Notificar(e)
	}
}

func huellaDe(datos []byte) string {
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}

func claveRuta(ruta string) string { return strings.ToLower(filepath.Clean(ruta)) }

func (a *Almacen) doc(id string) (*documento, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.docs[id]
	if !ok {
		return nil, validation.Nuevo(CodigoNoEncontrado, nil)
	}
	return d, nil
}

// Rutas devuelve los archivos de los documentos abiertos.
func (a *Almacen) Rutas() []string {
	a.mu.Lock()
	docs := slices.Collect(maps.Values(a.docs))
	a.mu.Unlock()
	var r []string
	for _, d := range docs {
		d.mu.Lock()
		if d.ruta != "" {
			r = append(r, d.ruta)
		}
		d.mu.Unlock()
	}
	return r
}

// Abrir lee un archivo y devuelve su documento. Una ruta ya abierta devuelve
// el mismo documento: nunca hay dos fuentes en memoria (RF-016).
func (a *Almacen) Abrir(ruta, tipo string) (Instantanea, error) {
	return a.abrir(ids.Nuevo(), ruta, tipo, false)
}

// AbrirComo abre un archivo con un identificador estable, el del manifiesto o
// el que la base local asigna a su ruta. Una ruta ya abierta con otro
// identificador se rechaza.
func (a *Almacen) AbrirComo(id, ruta, tipo string) (Instantanea, error) {
	if !ids.Valido(id) {
		return Instantanea{}, validation.Nuevo(CodigoNoEncontrado, nil)
	}
	return a.abrir(id, ruta, tipo, true)
}

func (a *Almacen) abrir(nuevoID, ruta, tipo string, estable bool) (Instantanea, error) {
	if !TiposAdmitidos[tipo] {
		return Instantanea{}, validation.Nuevo(CodigoTipoNoAdmitido, nil)
	}
	if !filepath.IsAbs(ruta) {
		return Instantanea{}, validation.Nuevo(CodigoRutaNoValida, nil)
	}
	a.mu.Lock()
	if id, ok := a.porRuta[claveRuta(ruta)]; ok {
		d := a.docs[id]
		a.mu.Unlock()
		if estable && id != nuevoID {
			return Instantanea{}, validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "otro-identificador"})
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		return d.instantanea(), nil
	}
	a.mu.Unlock()
	h, datos, err := a.leerHuella(ruta)
	if err != nil {
		return Instantanea{}, err
	}
	d := &documento{id: nuevoID, nombre: filepath.Base(ruta), ruta: ruta, tipo: tipo,
		texto: textoDeArchivo(tipo, datos), estado: Limpio, base: h}
	a.mu.Lock()
	defer a.mu.Unlock()
	if id, ok := a.porRuta[claveRuta(ruta)]; ok { // otra llamada lo abrió a la vez
		return a.docs[id].instantanea(), nil
	}
	a.docs[d.id] = d
	a.porRuta[claveRuta(ruta)] = d.id
	return d.instantanea(), nil
}

// Nuevo crea un documento sin ruta con nombre provisional (RF-020).
func (a *Almacen) Nuevo(tipo string) (Instantanea, error) { return a.NuevoCon(tipo, "") }

// NuevoCon es Nuevo con un texto de partida, que no cuenta como cambio (RF-020d).
func (a *Almacen) NuevoCon(tipo, texto string) (Instantanea, error) {
	if !TiposAdmitidos[tipo] {
		return Instantanea{}, validation.Nuevo(CodigoTipoNoAdmitido, nil)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.nuevos++
	d := &documento{id: ids.Nuevo(), nombre: fmt.Sprintf("Sin título %d", a.nuevos), tipo: tipo, texto: texto, estado: Limpio}
	a.docs[d.id] = d
	return d.instantanea(), nil
}

// Texto devuelve el texto vigente y su revisión.
func (a *Almacen) Texto(id string) (string, int64) {
	d, err := a.doc(id)
	if err != nil {
		return "", 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.texto, d.revision
}

// Instantanea devuelve el documento completo.
func (a *Almacen) Instantanea(id string) (Instantanea, error) {
	d, err := a.doc(id)
	if err != nil {
		return Instantanea{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.instantanea(), nil
}

// TextoDeRevision devuelve el texto si revision es la vigente (T040).
func (a *Almacen) TextoDeRevision(id string, revision int64) (string, error) {
	d, err := a.doc(id)
	if err != nil {
		return "", err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.revision != revision {
		return "", validation.Nuevo(CodigoRevisionDesconocida, nil)
	}
	return d.texto, nil
}

// Estado devuelve el estado visible del documento.
func (a *Almacen) Estado(id string) InfoEstado {
	d, err := a.doc(id)
	if err != nil {
		return InfoEstado{}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return InfoEstado{Estado: d.estado, SoloLectura: d.soloLectura, Motivo: d.motivo}
}

// HuellaBase devuelve la huella de lo último leído o escrito.
func (a *Almacen) HuellaBase(id string) Huella {
	d, err := a.doc(id)
	if err != nil {
		return Huella{}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.base
}

// FijarSoloLectura marca el documento con su motivo (formato incompatible,
// recuperación pendiente, proyecto ajeno o modo restringido).
func (a *Almacen) FijarSoloLectura(id string, soloLectura bool, motivo string) error {
	d, err := a.doc(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.soloLectura, d.motivo = soloLectura, motivo
	if !soloLectura {
		d.motivo = ""
	}
	ev := d.eventoEstado()
	d.mu.Unlock()
	a.notificar(ev)
	return nil
}

func origenValido(o Origen) bool {
	return o == OrigenCodigo || o == OrigenLienzo || o == OrigenRefactor
}

// AplicarCambios aplica los cambios en orden sobre la revisión base. Todo o
// nada: un cambio inválido no deja ninguno aplicado.
func (a *Almacen) AplicarCambios(s Solicitud) (Resultado, error) {
	d, err := a.doc(s.DocumentoID)
	if err != nil {
		return Resultado{}, err
	}
	if !origenValido(s.Origen) {
		return Resultado{}, validation.Nuevo(CodigoOrigenNoValido, nil)
	}
	if len(s.Cambios) > MaxCambios {
		return Resultado{}, validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "cambios", "maximo": strconv.Itoa(MaxCambios)})
	}
	d.mu.Lock()
	nuevo, r, err := d.calcular(s)
	if err != nil {
		d.mu.Unlock()
		return r, err
	}
	eventos := d.confirmar(nuevo, s.Cambios, s.Origen)
	d.mu.Unlock()
	a.notificar(eventos...)
	return r, nil
}

// cambiosDesde devuelve los cambios posteriores a base o pide el texto si ya
// no se conservan. Requiere d.mu.
func (d *documento) cambiosDesde(base int64) ([]RegistroCambio, bool) {
	if base > d.revision || base < 0 {
		return nil, true
	}
	if len(d.registro) == 0 || base < d.registro[0].Revision-1 {
		return nil, true
	}
	var res []RegistroCambio
	for _, r := range d.registro {
		if r.Revision > base {
			res = append(res, r)
		}
	}
	return res, false
}

// reemplazarTexto sustituye todo el texto como un cambio más (recargar).
// Requiere d.mu.
func (d *documento) reemplazarTexto(nuevo string, origen Origen) {
	c := Cambio{Desde: 0, Hasta: text.LongitudUTF16(d.texto), Texto: nuevo}
	d.texto = nuevo
	d.revision++
	d.registro = append(d.registro, RegistroCambio{Revision: d.revision, Cambios: []Cambio{c}, Origen: origen})
	if len(d.registro) > MaxRegistroCambios {
		d.registro = d.registro[len(d.registro)-MaxRegistroCambios:]
	}
}

// AplicarBorrador pone sobre un documento limpio el borrador creado en el
// instante dado, sin escribir el archivo (RF-007). Si el archivo se modificó
// después, queda en conflicto para que no se sobrescriba sin decidir (RF-005).
// Sin diferencias, con cambios ya hechos o en solo lectura no hace nada.
func (a *Almacen) AplicarBorrador(id, texto string, creado time.Time) (Instantanea, error) {
	d, err := a.doc(id)
	if err != nil {
		return Instantanea{}, err
	}
	if err := validation.BytesMax("texto", texto, MaxTexto); err != nil {
		return Instantanea{}, err
	}
	d.mu.Lock()
	if d.estado != Limpio || d.soloLectura || d.texto == texto {
		defer d.mu.Unlock()
		return d.instantanea(), nil
	}
	d.reemplazarTexto(texto, OrigenCodigo)
	d.estado = Modificado
	// El instante del punto se guarda al segundo: solo es posterior con seguridad
	// lo que pasa de ese segundo.
	if d.base.Modificado.After(creado.Add(time.Second)) {
		d.estado, d.conflicto = EnConflicto, d.base
	}
	res, ev := d.instantanea(), d.eventoEstado()
	d.mu.Unlock()
	a.notificar(ev)
	return res, nil
}

// Cerrar libera la fuente en memoria de un documento. Quien llama decide
// antes qué hacer con sus cambios (RF-007).
func (a *Almacen) Cerrar(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.docs[id]
	if !ok {
		return
	}
	delete(a.docs, id)
	if d.ruta != "" {
		delete(a.porRuta, claveRuta(d.ruta))
	}
}

// Abiertos devuelve los identificadores de los documentos en memoria.
func (a *Almacen) Abiertos() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	res := make([]string, 0, len(a.docs))
	for id := range a.docs {
		res = append(res, id)
	}
	return res
}

// Recuperar vuelve a abrir un documento sin ruta con el texto de su borrador
// y su identificador (RF-007, UI-TEST-013). Queda con cambios sin guardar.
// La numeración de «Sin título» continúa después de la recuperada.
func (a *Almacen) Recuperar(id, nombre, tipo, texto string) (Instantanea, error) {
	if !ids.Valido(id) {
		return Instantanea{}, validation.Nuevo(CodigoNoEncontrado, nil)
	}
	if !TiposAdmitidos[tipo] {
		return Instantanea{}, validation.Nuevo(CodigoTipoNoAdmitido, nil)
	}
	if err := validation.BytesMax("texto", texto, MaxTexto); err != nil {
		return Instantanea{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if d, ok := a.docs[id]; ok {
		return d.instantanea(), nil
	}
	var n int
	if _, err := fmt.Sscanf(nombre, "Sin título %d", &n); err == nil && n > a.nuevos {
		a.nuevos = n
	}
	d := &documento{id: id, nombre: nombre, tipo: tipo, texto: texto, estado: Modificado}
	a.docs[id] = d
	return d.instantanea(), nil
}
