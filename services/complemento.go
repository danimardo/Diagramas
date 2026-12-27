package services

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

// Códigos de ComplementoService (contracts/servicios.md de 005). Los tres
// últimos se añadieron por delegación.
const (
	CodigoComplementoIlegible            = "CMP-ILEGIBLE"
	CodigoComplementoRevisionObsoleta    = "CMP-REVISION-OBSOLETA"
	CodigoComplementoElementoDesconocido = "CMP-ELEMENTO-DESCONOCIDO"
	CodigoComplementoSolicitudNoValida   = "CMP-SOLICITUD-NO-VALIDA"
	CodigoComplementoSoloLectura         = "CMP-SOLO-LECTURA"
	CodigoComplementoEscritura           = "CMP-ESCRITURA"
)

// Topes de entrada (VAL-003).
const (
	maxCambiosVisuales  = 10000
	maxSeleccionVisual  = 10000
	maxReglasVisuales   = 256
	maxEstilosVisuales  = 256
	maxPropiedades      = 64
	maxValorVisual      = 128
	maxGrupoVisual      = 128
	maxNombreEstilo     = 128
	maxCoordenadaVisual = 1e7
	claveVisual         = "$visual" // entrada reservada de `estilos` del complemento de 002
	maxComplemento      = projects.MaxManifiesto
)

var (
	rePropiedad = regexp.MustCompile(`^[a-z][a-zA-Z0-9-]{0,31}$`)
	reIDEstilo  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
)

// temaBase es la capa «tema» de la precedencia: tokens del sistema de diseño.
var temaBase = map[string]string{
	"relleno": "token:surface-raised",
	"borde":   "token:border",
	"texto":   "token:text-primary",
	"grosor":  "1",
}

// ---- DTO ----

// RefComplementoDTO identifica el complemento de un documento y, con VistaID,
// la capa de una vista guardada.
type RefComplementoDTO struct {
	DocumentoID string `json:"documentoId"`
	VistaID     string `json:"vistaId,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefComplementoDTO) UnmarshalJSON(d []byte) error {
	type alias RefComplementoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefComplementoDTO(a)
	return err
}

// ElementoVisualDTO es lo que el complemento guarda de un elemento.
type ElementoVisualDTO struct {
	ID      string            `json:"id"`
	X       *float64          `json:"x,omitempty"`
	Y       *float64          `json:"y,omitempty"`
	Ancho   *float64          `json:"ancho,omitempty"`
	Alto    *float64          `json:"alto,omitempty"`
	Fijado  bool              `json:"fijado"`
	Estilo  string            `json:"estilo,omitempty"`
	Ajustes map[string]string `json:"ajustes,omitempty"`
}

// CondicionDTO es el criterio de una regla condicional.
type CondicionDTO struct {
	Campo  string `json:"campo"`
	Nombre string `json:"nombre,omitempty"`
	Valor  string `json:"valor"`
}

// ReglaDTO es una regla condicional: gana la de menor orden que coincide.
type ReglaDTO struct {
	Orden     int          `json:"orden"`
	Condicion CondicionDTO `json:"condicion"`
	Estilo    string       `json:"estilo"`
}

// EstiloDTO es un estilo reutilizable.
type EstiloDTO struct {
	ID          string            `json:"id"`
	Nombre      string            `json:"nombre"`
	Propiedades map[string]string `json:"propiedades"`
}

// ComplementoDTO es el complemento visual de un documento (ComplementoVisual
// de data-model.md).
type ComplementoDTO struct {
	DocumentoID    string              `json:"documentoId"`
	VistaID        string              `json:"vistaId,omitempty"`
	RevisionVisual int64               `json:"revisionVisual"`
	Elementos      []ElementoVisualDTO `json:"elementos"`
	Reglas         []ReglaDTO          `json:"reglas"`
	Estilos        []EstiloDTO         `json:"estilos"`
}

// CambioVisualDTO es un cambio del complemento. Tipos: `posicion` (x, y),
// `tamano` (ancho, alto), `quitar-geometria`, `fijado`, `ajuste` (propiedad, valor),
// `quitar-ajuste` (propiedad), `restablecer` (quita todos los ajustes
// manuales del elemento), `asignar-estilo` (estiloId; vacío lo quita),
// `definir-estilo` (estilo), `quitar-estilo` (estiloId), `definir-regla`
// (regla) y `quitar-regla` (orden).
type CambioVisualDTO struct {
	Tipo       string     `json:"tipo"`
	ElementoID string     `json:"elementoId,omitempty"`
	X          *float64   `json:"x,omitempty"`
	Y          *float64   `json:"y,omitempty"`
	Ancho      *float64   `json:"ancho,omitempty"`
	Alto       *float64   `json:"alto,omitempty"`
	Fijado     *bool      `json:"fijado,omitempty"`
	Propiedad  string     `json:"propiedad,omitempty"`
	Valor      string     `json:"valor,omitempty"`
	EstiloID   string     `json:"estiloId,omitempty"`
	Estilo     *EstiloDTO `json:"estilo,omitempty"`
	Regla      *ReglaDTO  `json:"regla,omitempty"`
	Orden      *int       `json:"orden,omitempty"`
}

// AplicarCambiosVisualesDTO es la entrada de AplicarCambiosVisuales. Con
// VistaID, los cambios `ajuste` y `quitar-ajuste` van a la capa de la vista.
type AplicarCambiosVisualesDTO struct {
	DocumentoID        string            `json:"documentoId"`
	VistaID            string            `json:"vistaId,omitempty"`
	RevisionVisualBase int64             `json:"revisionVisualBase"`
	Cambios            []CambioVisualDTO `json:"cambios"`
	Grupo              string            `json:"grupo"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AplicarCambiosVisualesDTO) UnmarshalJSON(d []byte) error {
	type alias AplicarCambiosVisualesDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = AplicarCambiosVisualesDTO(a)
	return err
}

// RevisionVisualDTO es la revisión visual resultante.
type RevisionVisualDTO struct {
	RevisionVisual int64 `json:"revisionVisual"`
}

// ResolverEstiloDTO pide el estilo resuelto de un elemento.
type ResolverEstiloDTO struct {
	DocumentoID string `json:"documentoId"`
	VistaID     string `json:"vistaId,omitempty"`
	ElementoID  string `json:"elementoId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ResolverEstiloDTO) UnmarshalJSON(d []byte) error {
	type alias ResolverEstiloDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ResolverEstiloDTO(a)
	return err
}

// ValorResueltoDTO es el valor efectivo de una propiedad con su origen
// (`vista`, `manual`, `regla`, `estilo`, `tipo` o `tema`).
type ValorResueltoDTO struct {
	Propiedad  string `json:"propiedad"`
	Valor      string `json:"valor"`
	Origen     string `json:"origen"`
	Referencia string `json:"referencia,omitempty"`
}

// QuitarAjusteDTO quita el ajuste manual de una propiedad.
type QuitarAjusteDTO struct {
	DocumentoID string `json:"documentoId"`
	VistaID     string `json:"vistaId,omitempty"`
	ElementoID  string `json:"elementoId"`
	Propiedad   string `json:"propiedad"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *QuitarAjusteDTO) UnmarshalJSON(d []byte) error {
	type alias QuitarAjusteDTO
	a, err := decodificar[alias](d, topeRef)
	*x = QuitarAjusteDTO(a)
	return err
}

// ---- estado en memoria ----

type elementoVisual struct {
	x, y, ancho, alto *float64
	fijado            bool
	estilo            string
	manual            map[string]string
	resto             map[string]json.RawMessage // propiedades desconocidas de estilos[id]
}

type estadoVisual struct {
	base      *projects.Complemento // forma persistida: conserva lo desconocido
	elementos map[string]*elementoVisual
	reglas    []styles.Regla
	estilos   map[string]styles.Estilo
	vistas    map[string]map[string]map[string]string
	resto     map[string]json.RawMessage // desconocido dentro de $visual
	revision  int64
	// delProyecto son los estilos del proyecto que se pueden asignar.
	delProyecto map[string]bool
}

// documentoVisual es el estado visual de un documento abierto.
type documentoVisual struct {
	ruta   string // complemento junto a la fuente; vacía si el documento no tiene archivo
	clave  string // clave en la base local
	huella string // del archivo visto o escrito
	// proyecto: el complemento vive en el proyecto y no en la base local.
	proyecto bool
	estado   *estadoVisual
}

// almacenVisual comparte el estado entre ComplementoService y
// DistribucionService: una sola revisión visual y un solo historial.
type almacenVisual struct {
	mu   sync.Mutex
	docs map[string]*documentoVisual
	// sistema y esperar se sustituyen en las pruebas para simular un destino
	// retenido sin dormir.
	sistema documents.Sistema
	esperar func(time.Duration)
}

func nuevoAlmacenVisual() *almacenVisual {
	return &almacenVisual{docs: map[string]*documentoVisual{}, sistema: documents.SistemaOS{}, esperar: time.Sleep}
}

// visualDe devuelve el almacén compartido de las dependencias.
func (d *Dependencias) visualDe() *almacenVisual {
	if d == nil {
		return nuevoAlmacenVisual()
	}
	d.onceVisual.Do(func() { d.visual = nuevoAlmacenVisual() })
	return d.visual
}

func solicitudVisualNoValida(campo string) error {
	return validation.Nuevo(CodigoComplementoSolicitudNoValida, map[string]string{"campo": campo})
}

func validacionEscritura() error { return validation.Nuevo(CodigoComplementoEscritura, nil) }

func ilegible(motivo string) error {
	return validation.Nuevo(CodigoComplementoIlegible, map[string]string{"motivo": motivo})
}

// ---- lectura y escritura del complemento ----

type visualJSON struct {
	Reglas  []reglaJSON                             `json:"reglas,omitempty"`
	Estilos []estiloJSON                            `json:"estilos,omitempty"`
	Vistas  map[string]map[string]map[string]string `json:"vistas,omitempty"`
}

type reglaJSON struct {
	Orden  int    `json:"orden"`
	Campo  string `json:"campo"`
	Nombre string `json:"nombre,omitempty"`
	Valor  string `json:"valor"`
	Estilo string `json:"estilo"`
}

type estiloJSON struct {
	ID          string            `json:"id"`
	Nombre      string            `json:"nombre"`
	Propiedades map[string]string `json:"propiedades"`
}

func vacioEstado() (*estadoVisual, error) {
	c, err := projects.LeerComplemento([]byte(`{"formato":1}`))
	if err != nil {
		return nil, err
	}
	return &estadoVisual{base: c, elementos: map[string]*elementoVisual{}, estilos: map[string]styles.Estilo{},
		vistas: map[string]map[string]map[string]string{}}, nil
}

// desdeBytes construye el estado desde el contenido de un complemento.
func desdeBytes(datos []byte) (*estadoVisual, error) {
	c, err := projects.LeerComplemento(datos)
	if err != nil {
		return nil, ilegible("complemento")
	}
	e, err := vacioEstado()
	if err != nil {
		return nil, err
	}
	e.base = c
	for id, p := range c.Posiciones {
		x, y := p.X, p.Y
		el := e.elemento(id)
		el.x, el.y = &x, &y
	}
	for id, crudo := range c.Estilos {
		if id == claveVisual {
			if err := e.leerVisual(crudo); err != nil {
				return nil, err
			}
			continue
		}
		if err := e.leerElemento(id, crudo); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func (e *estadoVisual) elemento(id string) *elementoVisual {
	el := e.elementos[id]
	if el == nil {
		el = &elementoVisual{}
		e.elementos[id] = el
	}
	return el
}

func (e *estadoVisual) leerElemento(id string, crudo json.RawMessage) error {
	var campos map[string]json.RawMessage
	if json.Unmarshal(crudo, &campos) != nil {
		return ilegible("estilo")
	}
	el := e.elemento(id)
	var prob []error
	leer := func(clave string, destino any) {
		if v, ok := campos[clave]; ok {
			prob = append(prob, json.Unmarshal(v, destino))
			delete(campos, clave)
		}
	}
	leer("ancho", &el.ancho)
	leer("alto", &el.alto)
	leer("fijado", &el.fijado)
	leer("estilo", &el.estilo)
	leer("manual", &el.manual)
	if validation.Comprobar(prob...) != nil {
		return ilegible("estilo")
	}
	if len(campos) > 0 {
		el.resto = campos
	}
	return nil
}

func (e *estadoVisual) leerVisual(crudo json.RawMessage) error {
	var campos map[string]json.RawMessage
	if json.Unmarshal(crudo, &campos) != nil {
		return ilegible("visual")
	}
	var v visualJSON
	var prob []error
	leer := func(clave string, destino any) {
		if c, ok := campos[clave]; ok {
			prob = append(prob, json.Unmarshal(c, destino))
			delete(campos, clave)
		}
	}
	leer("reglas", &v.Reglas)
	leer("estilos", &v.Estilos)
	leer("vistas", &v.Vistas)
	if validation.Comprobar(prob...) != nil {
		return ilegible("visual")
	}
	for _, r := range v.Reglas {
		e.reglas = append(e.reglas, styles.Regla{Orden: r.Orden, Condicion: styles.Condicion{Campo: r.Campo, Nombre: r.Nombre, Valor: r.Valor}, Estilo: r.Estilo})
	}
	for _, s := range v.Estilos {
		e.estilos[s.ID] = styles.Estilo{ID: s.ID, Nombre: s.Nombre, Propiedades: s.Propiedades}
	}
	if v.Vistas != nil {
		e.vistas = v.Vistas
	}
	if len(campos) > 0 {
		e.resto = campos
	}
	return nil
}

// serializar compone el complemento canónico con el estado actual. Parte de
// la forma leída para conservar las propiedades que el producto no conoce. Un
// formato posterior al conocido no se reescribe.
func (e *estadoVisual) serializar() ([]byte, error) {
	previo, err := e.base.Serializar()
	if err != nil {
		return nil, err
	}
	return e.componer(previo)
}

// componer aplica el estado sobre la forma previa.
func (e *estadoVisual) componer(previo []byte) ([]byte, error) {
	c, err := projects.LeerComplemento(previo)
	if err != nil {
		return nil, ilegible("complemento")
	}
	for id := range c.Posiciones {
		if el := e.elementos[id]; el == nil || el.x == nil || el.y == nil {
			delete(c.Posiciones, id)
		}
	}
	estilos := map[string]json.RawMessage{}
	for _, id := range sortedKeys(e.elementos) {
		el := e.elementos[id]
		if el.x != nil && el.y != nil {
			c.Mover(id, *el.x, *el.y)
		}
		raw, errE := objetoElemento(el)
		if errE != nil {
			return nil, errE
		}
		if raw != nil {
			estilos[id] = raw
		}
	}
	raw, err := e.objetoVisual()
	if err != nil {
		return nil, err
	}
	if raw != nil {
		estilos[claveVisual] = raw
	}
	c.Estilos = estilos
	return c.Serializar()
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func objetoElemento(el *elementoVisual) (json.RawMessage, error) {
	o := map[string]any{}
	for k, v := range el.resto {
		o[k] = v
	}
	if el.ancho != nil {
		o["ancho"] = *el.ancho
	}
	if el.alto != nil {
		o["alto"] = *el.alto
	}
	if el.fijado {
		o["fijado"] = true
	}
	if el.estilo != "" {
		o["estilo"] = el.estilo
	}
	if len(el.manual) > 0 {
		o["manual"] = el.manual
	}
	if len(o) == 0 {
		return nil, nil
	}
	return json.Marshal(o)
}

func (e *estadoVisual) objetoVisual() (json.RawMessage, error) {
	o := map[string]any{}
	for k, v := range e.resto {
		o[k] = v
	}
	if len(e.reglas) > 0 {
		rs := make([]reglaJSON, len(e.reglas))
		for i, r := range e.reglas {
			rs[i] = reglaJSON{Orden: r.Orden, Campo: r.Condicion.Campo, Nombre: r.Condicion.Nombre, Valor: r.Condicion.Valor, Estilo: r.Estilo}
		}
		o["reglas"] = rs
	}
	if len(e.estilos) > 0 {
		var ss []estiloJSON
		for _, id := range sortedKeys(e.estilos) {
			s := e.estilos[id]
			ss = append(ss, estiloJSON{ID: s.ID, Nombre: s.Nombre, Propiedades: s.Propiedades})
		}
		o["estilos"] = ss
	}
	vistas := map[string]map[string]map[string]string{}
	for v, porEl := range e.vistas {
		for id, props := range porEl {
			if len(props) == 0 {
				continue
			}
			if vistas[v] == nil {
				vistas[v] = map[string]map[string]string{}
			}
			vistas[v][id] = props
		}
	}
	if len(vistas) > 0 {
		o["vistas"] = vistas
	}
	if len(o) == 0 {
		return nil, nil
	}
	return json.Marshal(o)
}

// previoEscribible devuelve la forma sobre la que componer aunque el formato
// sea posterior al conocido (sirve para trabajar sobre una copia, no para
// escribir).
func (e *estadoVisual) previoEscribible() ([]byte, error) {
	if !e.base.Posterior() {
		return e.base.Serializar()
	}
	b := *e.base
	b.Formato = 1
	return b.Serializar()
}

// copia es una copia profunda por el camino de la serialización. Conserva la
// base original, de modo que un formato posterior sigue sin poder escribirse.
func (e *estadoVisual) copia() (*estadoVisual, error) {
	previo, err := e.previoEscribible()
	if err != nil {
		return nil, err
	}
	datos, err := e.componer(previo)
	if err != nil {
		return nil, err
	}
	c, err := desdeBytes(datos)
	if err != nil {
		return nil, err
	}
	c.revision, c.base = e.revision, e.base
	return c, nil
}

// ---- documento y archivo ----

// visualDocumento devuelve el estado visual del documento, cargándolo del
// complemento en disco la primera vez. Debe llamarse con el almacén bloqueado.
func (n *Nucleo) visualDocumento(a *almacenVisual, docID string) (*documentoVisual, error) {
	if n == nil {
		return nil, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	inst, err := n.docs.Instantanea(docID)
	if err != nil {
		return nil, err
	}
	if dv := a.docs[docID]; dv != nil {
		return dv, a.reubicar(n, docID, dv, inst)
	}
	dv, err := a.cargarVisual(n, docID, inst)
	if err != nil {
		return nil, err
	}
	a.docs[docID] = dv
	return dv, nil
}

// componerSobreBase serializa el estado de una copia (siempre de formato
// conocido) sin pasar por la comprobación del formato.
func (e *estadoVisual) componerSobreBase() ([]byte, error) {
	previo, err := e.previoEscribible()
	if err != nil {
		return nil, err
	}
	return e.componer(previo)
}

func leerLimitado(ruta string) ([]byte, error) {
	if ruta == "" {
		return nil, os.ErrNotExist
	}
	st, err := os.Stat(ruta)
	if err != nil {
		return nil, err
	}
	if st.IsDir() || st.Size() > maxComplemento {
		return nil, errors.New("complemento no legible")
	}
	raiz, err := os.OpenRoot(filepath.Dir(ruta))
	if err != nil {
		return nil, err
	}
	defer func() { _ = raiz.Close() }()
	return raiz.ReadFile(filepath.Base(ruta))
}

// escribirComplemento guarda el complemento junto a la fuente con un
// reemplazo atómico, que reintenta si otro proceso retiene el destino. Si
// falla, el archivo anterior se conserva. Sin ruta (documento sin archivo) no
// hace nada.
func (a *almacenVisual) escribirComplemento(ruta string, datos []byte) error {
	if ruta == "" {
		return nil
	}
	tmp, err := a.sistema.EscribirTemporal(filepath.Dir(ruta), "."+filepath.Base(ruta)+"-*.tmp", datos)
	if err != nil {
		return validation.Nuevo(CodigoComplementoEscritura, nil)
	}
	if err = documents.RenombrarConReintento(a.sistema, a.esperar, tmp, ruta); err != nil {
		_ = a.sistema.Borrar(tmp) // el complemento vigente sigue intacto
		return validation.Nuevo(CodigoComplementoEscritura, nil)
	}
	return nil
}

// ---- validación y aplicación de cambios ----

func finito(v *float64) bool {
	return v != nil && !math.IsNaN(*v) && !math.IsInf(*v, 0) && math.Abs(*v) <= maxCoordenadaVisual
}

func textoVisual(s string, maximo int) bool {
	return utf8.ValidString(s) && len(s) <= maximo && !strings.ContainsAny(s, "\x00\r\n")
}

func idElementoVisual(id string) error {
	if !diagrams.ID(id).Valido() || id == claveVisual {
		return validation.Nuevo(CodigoComplementoElementoDesconocido, map[string]string{"elemento": acortar(id)})
	}
	return nil
}

func acortar(s string) string {
	if len(s) > 64 {
		return s[:64]
	}
	return s
}

func propiedadVisual(p string) error {
	if !rePropiedad.MatchString(p) {
		return solicitudVisualNoValida("propiedad")
	}
	return nil
}

func ajusteVisual(propiedad, valor string) error {
	if err := propiedadVisual(propiedad); err != nil {
		return err
	}
	if valor == "" || !textoVisual(valor, maxValorVisual) {
		return solicitudVisualNoValida("valor")
	}
	return styles.ValidarAjuste(styles.Ajuste{Propiedad: propiedad, Valor: valor})
}

func estiloVisual(s *EstiloDTO) (styles.Estilo, error) {
	if s == nil || !reIDEstilo.MatchString(s.ID) || !textoVisual(s.Nombre, maxNombreEstilo) || len(s.Propiedades) > maxPropiedades {
		return styles.Estilo{}, solicitudVisualNoValida("estilo")
	}
	for _, p := range sortedKeys(s.Propiedades) {
		if err := ajusteVisual(p, s.Propiedades[p]); err != nil {
			return styles.Estilo{}, err
		}
	}
	return styles.Estilo{ID: s.ID, Nombre: s.Nombre, Propiedades: maps.Clone(s.Propiedades)}, nil
}

var camposRegla = []string{styles.CampoTipo, styles.CampoNombre, styles.CampoEsquema, styles.CampoEtiqueta, styles.CampoPropiedad}

func (e *estadoVisual) aplicarCambio(vista string, c CambioVisualDTO) error {
	switch c.Tipo {
	case "definir-estilo":
		s, err := estiloVisual(c.Estilo)
		if err != nil {
			return err
		}
		if _, existe := e.estilos[s.ID]; !existe && len(e.estilos) >= maxEstilosVisuales {
			return solicitudVisualNoValida("estilos")
		}
		e.estilos[s.ID] = s
		return nil
	case "quitar-estilo":
		if _, ok := e.estilos[c.EstiloID]; !ok {
			return solicitudVisualNoValida("estiloId")
		}
		delete(e.estilos, c.EstiloID)
		e.reglas = slices.DeleteFunc(e.reglas, func(r styles.Regla) bool { return r.Estilo == c.EstiloID })
		for _, el := range e.elementos {
			if el.estilo == c.EstiloID {
				el.estilo = ""
			}
		}
		return nil
	case "definir-regla":
		return e.definirRegla(c.Regla)
	case "quitar-regla":
		if c.Orden == nil {
			return solicitudVisualNoValida("orden")
		}
		e.reglas = slices.DeleteFunc(e.reglas, func(r styles.Regla) bool { return r.Orden == *c.Orden })
		return nil
	}
	if err := idElementoVisual(c.ElementoID); err != nil {
		return err
	}
	el := e.elemento(c.ElementoID)
	switch c.Tipo {
	case "posicion":
		if !finito(c.X) || !finito(c.Y) {
			return solicitudVisualNoValida("posicion")
		}
		x, y := *c.X, *c.Y
		el.x, el.y = &x, &y
	case "tamano":
		if !finito(c.Ancho) || !finito(c.Alto) || *c.Ancho <= 0 || *c.Alto <= 0 {
			return solicitudVisualNoValida("tamano")
		}
		a, h := *c.Ancho, *c.Alto
		el.ancho, el.alto = &a, &h
	case "fijado":
		if c.Fijado == nil {
			return solicitudVisualNoValida("fijado")
		}
		el.fijado = *c.Fijado
	case "ajuste":
		if err := ajusteVisual(c.Propiedad, c.Valor); err != nil {
			return err
		}
		e.capaAjustes(vista, el, c.ElementoID)[c.Propiedad] = c.Valor
	case "quitar-ajuste":
		if err := propiedadVisual(c.Propiedad); err != nil {
			return err
		}
		e.quitarAjuste(vista, el, c.ElementoID, c.Propiedad)
	case "restablecer":
		el.manual = nil
	case "quitar-geometria":
		// 010 T023: la geometría pasa a la fuente y el complemento deja de taparla.
		el.x, el.y, el.ancho, el.alto = nil, nil, nil, nil
	case "asignar-estilo":
		if c.EstiloID != "" {
			if _, ok := e.estilos[c.EstiloID]; !ok && !e.delProyecto[c.EstiloID] {
				return solicitudVisualNoValida("estiloId")
			}
		}
		el.estilo = c.EstiloID
	default:
		return solicitudVisualNoValida("tipo")
	}
	return nil
}

// capaAjustes devuelve, creándolo, el mapa de ajustes manuales de la vista o
// del modelo.
func (e *estadoVisual) capaAjustes(vista string, el *elementoVisual, id string) map[string]string {
	if vista == "" {
		if el.manual == nil {
			el.manual = map[string]string{}
		}
		return el.manual
	}
	if e.vistas[vista] == nil {
		e.vistas[vista] = map[string]map[string]string{}
	}
	if e.vistas[vista][id] == nil {
		e.vistas[vista][id] = map[string]string{}
	}
	return e.vistas[vista][id]
}

func (e *estadoVisual) quitarAjuste(vista string, el *elementoVisual, id, propiedad string) {
	if vista == "" {
		delete(el.manual, propiedad)
		return
	}
	delete(e.vistas[vista][id], propiedad)
}

func (e *estadoVisual) definirRegla(r *ReglaDTO) error {
	if r == nil || !slices.Contains(camposRegla, r.Condicion.Campo) || !textoVisual(r.Condicion.Valor, maxValorVisual) || !textoVisual(r.Condicion.Nombre, maxValorVisual) {
		return solicitudVisualNoValida("regla")
	}
	if r.Condicion.Campo == styles.CampoPropiedad && propiedadVisual(r.Condicion.Nombre) != nil {
		return solicitudVisualNoValida("regla")
	}
	if _, ok := e.estilos[r.Estilo]; !ok {
		return solicitudVisualNoValida("regla")
	}
	nueva := styles.Regla{Orden: r.Orden, Condicion: styles.Condicion{Campo: r.Condicion.Campo, Nombre: r.Condicion.Nombre, Valor: r.Condicion.Valor}, Estilo: r.Estilo}
	for i := range e.reglas {
		if e.reglas[i].Orden == r.Orden {
			e.reglas[i] = nueva
			return nil
		}
	}
	if len(e.reglas) >= maxReglasVisuales {
		return solicitudVisualNoValida("reglas")
	}
	e.reglas = append(e.reglas, nueva)
	sort.SliceStable(e.reglas, func(i, j int) bool { return e.reglas[i].Orden < e.reglas[j].Orden })
	return nil
}

// ---- operaciones sobre el almacén ----

// aplicar valida y aplica los cambios sobre una copia, escribe el complemento,
// registra el paso en el historial de 002 con origen `lienzo` y solo entonces
// sustituye el estado: un fallo no deja rastro. Con verificar, la revisión
// visual base debe ser la vigente.
func (a *almacenVisual) aplicar(n *Nucleo, docID, vista string, base int64, verificar bool, grupo string, cambios []CambioVisualDTO) (int64, error) {
	if len(cambios) == 0 || len(cambios) > maxCambiosVisuales || grupo == "" || !textoVisual(grupo, maxGrupoVisual) || !textoVisual(vista, maxGrupoVisual) {
		return 0, solicitudVisualNoValida("cambios")
	}
	if err := n.exigir(policy.OpEditar); err != nil {
		return 0, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	dv, err := n.visualDocumento(a, docID)
	if err != nil {
		return 0, err
	}
	if err = n.editable(docID); err != nil {
		return 0, err
	}
	if verificar && dv.estado.revision != base {
		return 0, validation.Nuevo(CodigoComplementoRevisionObsoleta, map[string]string{"vigente": strconv.FormatInt(dv.estado.revision, 10)})
	}
	trabajo, err := dv.estado.copia()
	if err != nil {
		return 0, err
	}
	trabajo.delProyecto = map[string]bool{}
	if p := n.proyectoDe(docID); p != nil {
		// Un archivo de estilos ilegible no impide mover ni ajustar.
		if conjunto, errC := leerEstilosProyecto(p.raiz); errC == nil {
			for _, s := range conjunto.estilos {
				trabajo.delProyecto[s.ID] = true
			}
		}
	}
	for _, c := range cambios {
		if err = trabajo.aplicarCambio(vista, c); err != nil {
			return 0, err
		}
	}
	return a.confirmar(n, docID, dv, trabajo, grupo)
}

// editable rechaza los documentos de solo lectura.
func (n *Nucleo) editable(docID string) error {
	inst, err := n.docs.Instantanea(docID)
	if err != nil {
		return err
	}
	if inst.SoloLectura {
		return validation.Nuevo(CodigoComplementoSoloLectura, map[string]string{"motivo": inst.Motivo})
	}
	return nil
}

// confirmar escribe el estado de trabajo, registra el historial y lo hace
// vigente con la revisión siguiente.
func (a *almacenVisual) confirmar(n *Nucleo, docID string, dv *documentoVisual, trabajo *estadoVisual, grupo string) (int64, error) {
	datos, err := trabajo.serializar()
	if err != nil {
		return 0, err
	}
	nuevo, err := desdeBytes(datos)
	if err != nil {
		return 0, err
	}
	previo, errPrevio := dv.estado.componerSobreBase()
	if err = a.persistir(n, docID, dv, datos); err != nil {
		return 0, err
	}
	err = n.hist.RegistrarEstado(context.Background(), history.EntradaDeshacer{DocumentoID: docID, Grupo: grupo, Origen: "lienzo",
		Ambito: history.AmbitoComplemento, HuellaComplemento: nuevo.base.Huella(), Datos: datos})
	if err != nil {
		// El historial es la fuente del deshacer: el archivo vuelve a su estado.
		if errPrevio == nil {
			_ = a.persistir(n, docID, dv, previo)
		}
		n.degradado(err)
		return 0, err
	}
	nuevo.revision = dv.estado.revision + 1
	dv.estado = nuevo
	n.emitir(EventoComplementoCambio, ComplementoCambioDTO{DocumentoID: docID, RevisionVisual: nuevo.revision})
	return nuevo.revision, nil
}

// mover aplica un paso de deshacer o rehacer del complemento.
func (a *almacenVisual) mover(n *Nucleo, docID string, rehacer bool) (int64, error) {
	if err := n.exigir(policy.OpEditar); err != nil {
		return 0, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	dv, err := n.visualDocumento(a, docID)
	if err != nil {
		return 0, err
	}
	if err = n.editable(docID); err != nil {
		return 0, err
	}
	ctx := context.Background()
	paso, inverso := n.hist.Deshacer, n.hist.Rehacer
	if rehacer {
		paso, inverso = inverso, paso
	}
	e, err := paso(ctx, docID, history.AmbitoComplemento)
	if err != nil {
		return 0, err
	}
	nuevo, err := desdeBytes(e.Datos)
	if err == nil {
		err = a.persistir(n, docID, dv, e.Datos)
	}
	if err != nil {
		_, _ = inverso(ctx, docID, history.AmbitoComplemento) // el cursor vuelve a su sitio
		return 0, err
	}
	nuevo.revision = dv.estado.revision + 1
	dv.estado = nuevo
	n.emitir(EventoComplementoCambio, ComplementoCambioDTO{DocumentoID: docID, RevisionVisual: nuevo.revision})
	return nuevo.revision, nil
}

// instantanea devuelve una copia de solo lectura del estado para consultas.
func (a *almacenVisual) leer(n *Nucleo, docID string, f func(*estadoVisual)) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	dv, err := n.visualDocumento(a, docID)
	if err != nil {
		return err
	}
	f(dv.estado)
	return nil
}

// ---- ComplementoService ----

// ComplementoService expone el complemento visual (RF-043 y RF-044, 005).
type ComplementoService struct {
	n *Nucleo
	a *almacenVisual
}

// NuevoComplemento crea el servicio.
func NuevoComplemento(d *Dependencias) *ComplementoService {
	return &ComplementoService{n: nucleo(d), a: d.visualDe()}
}

// Obtener devuelve el complemento visual del documento.
func (s *ComplementoService) Obtener(r RefComplementoDTO) (ComplementoDTO, error) {
	out := ComplementoDTO{DocumentoID: r.DocumentoID, VistaID: r.VistaID, Elementos: []ElementoVisualDTO{}, Reglas: []ReglaDTO{}, Estilos: []EstiloDTO{}}
	err := s.a.leer(s.n, r.DocumentoID, func(e *estadoVisual) {
		out.RevisionVisual = e.revision
		for _, id := range sortedKeys(e.elementos) {
			el := e.elementos[id]
			if el.x == nil && el.ancho == nil && !el.fijado && el.estilo == "" && len(el.manual) == 0 {
				continue
			}
			out.Elementos = append(out.Elementos, ElementoVisualDTO{ID: id, X: copiaF(el.x), Y: copiaF(el.y), Ancho: copiaF(el.ancho), Alto: copiaF(el.alto),
				Fijado: el.fijado, Estilo: el.estilo, Ajustes: maps.Clone(el.manual)})
		}
		for _, r := range e.reglas {
			out.Reglas = append(out.Reglas, ReglaDTO{Orden: r.Orden, Condicion: CondicionDTO{Campo: r.Condicion.Campo, Nombre: r.Condicion.Nombre, Valor: r.Condicion.Valor}, Estilo: r.Estilo})
		}
		for _, id := range sortedKeys(e.estilos) {
			st := e.estilos[id]
			out.Estilos = append(out.Estilos, EstiloDTO{ID: st.ID, Nombre: st.Nombre, Propiedades: maps.Clone(st.Propiedades)})
		}
	})
	return out, err
}

func copiaF(v *float64) *float64 {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

// AplicarCambiosVisuales aplica un grupo de cambios con la revisión visual
// base. Nunca modifica la fuente.
func (s *ComplementoService) AplicarCambiosVisuales(c AplicarCambiosVisualesDTO) (RevisionVisualDTO, error) {
	r, err := s.a.aplicar(s.n, c.DocumentoID, c.VistaID, c.RevisionVisualBase, true, c.Grupo, c.Cambios)
	return RevisionVisualDTO{RevisionVisual: r}, err
}

// ResolverEstilo devuelve el valor efectivo de cada propiedad del elemento y
// de qué capa procede (RF-044).
func (s *ComplementoService) ResolverEstilo(x ResolverEstiloDTO) ([]ValorResueltoDTO, error) {
	if err := idElementoVisual(x.ElementoID); err != nil {
		return nil, err
	}
	var out []ValorResueltoDTO
	var proyecto conjuntoEstilos
	if p := s.n.proyectoDe(x.DocumentoID); p != nil {
		// Ilegible: el lienzo sigue sin ellos y Estilos lo avisa.
		proyecto, _ = leerEstilosProyecto(p.raiz)
	}
	err := s.a.leer(s.n, x.DocumentoID, func(e *estadoVisual) {
		_, nombre, _ := strings.Cut(x.ElementoID, ":")
		el := styles.Elemento{ID: x.ElementoID, Tipo: diagrams.ID(x.ElementoID).Tipo(), Esquema: esquemaDe(x.ElementoID), Nombre: nombre}
		if esc := s.n.escenas.Escena(x.DocumentoID); esc != nil {
			for _, c := range esc.Elementos {
				if string(c.ID) == x.ElementoID {
					el.Tipo, el.Etiqueta = c.Tipo, c.Etiqueta
					if c.Etiqueta != "" {
						el.Nombre = c.Etiqueta
					}
				}
			}
		}
		if v := e.elementos[x.ElementoID]; v != nil {
			el.Estilo, el.Manual = v.estilo, v.manual
		}
		if x.VistaID != "" {
			el.Vista = e.vistas[x.VistaID][x.ElementoID]
		}
		vs := styles.Resolver(combinar(e, proyecto), el)
		out = make([]ValorResueltoDTO, len(vs))
		for i, v := range vs {
			out[i] = ValorResueltoDTO{Propiedad: v.Propiedad, Valor: v.Valor, Origen: string(v.Origen), Referencia: v.Referencia}
		}
		// 005 RF-154a · Lo que se lee sobre el fondo elegido; «claro|oscuro» si
		// cambia con el tema.
		if claro, oscuro, ok := styles.Tinta(vs); ok {
			if claro != oscuro {
				claro += "|" + oscuro
			}
			out = append(out, ValorResueltoDTO{Propiedad: "tinta", Valor: claro, Origen: string(styles.OrigenTema)})
		}
	})
	return out, err
}

// esquemaDe deduce el esquema del identificador «tipo:esquema.nombre».
func esquemaDe(id string) string {
	_, resto, _ := strings.Cut(id, ":")
	if esq, _, ok := strings.Cut(resto, "."); ok {
		return esq
	}
	return ""
}

// QuitarAjuste quita el ajuste manual de una propiedad (de la vista, si se
// indica) y deja que la precedencia vuelva a la capa siguiente.
func (s *ComplementoService) QuitarAjuste(x QuitarAjusteDTO) (RevisionVisualDTO, error) {
	r, err := s.a.aplicar(s.n, x.DocumentoID, x.VistaID, 0, false, "quitar-ajuste",
		[]CambioVisualDTO{{Tipo: "quitar-ajuste", ElementoID: x.ElementoID, Propiedad: x.Propiedad}})
	return RevisionVisualDTO{RevisionVisual: r}, err
}

// Deshacer vuelve al paso anterior del complemento en el historial de 002.
func (s *ComplementoService) Deshacer(r RefComplementoDTO) (RevisionVisualDTO, error) {
	rev, err := s.a.mover(s.n, r.DocumentoID, false)
	return RevisionVisualDTO{RevisionVisual: rev}, err
}

// Rehacer avanza al paso siguiente del complemento.
func (s *ComplementoService) Rehacer(r RefComplementoDTO) (RevisionVisualDTO, error) {
	rev, err := s.a.mover(s.n, r.DocumentoID, true)
	return RevisionVisualDTO{RevisionVisual: rev}, err
}
