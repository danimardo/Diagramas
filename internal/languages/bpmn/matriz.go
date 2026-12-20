package bpmn

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/bpmn/textual"
	"diagramas/internal/text"
	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

// Matriz de edición gráfica de BPMN (D-008-1, R-005), que 010 consume. Las
// operaciones admitidas producen cambios mínimos de la fuente en unidades
// UTF-16 sobre la revisión; las de presentación solo tocan el complemento
// visual, salvo que el documento tenga BPMN DI, que es parte de la fuente y
// se escribe tras confirmar; los borrados exigen mostrar diferencias y
// confirmar. El contenido ejecutable no se edita gráficamente (RF-113).

// Códigos de error de la edición.
const (
	CodigoEdicionNoAdmitida = "BPMN-EDICION-NO-ADMITIDA"
	CodigoEdicionNoValida   = "BPMN-EDICION-NO-VALIDA"
)

// Espacios de nombres de BPMN DI.
const (
	nsBPMNDI = "http://www.omg.org/spec/BPMN/20100524/DI"
	nsDC     = "http://www.omg.org/spec/DD/20100524/DC"
	// maxNombre acota un nombre nuevo.
	maxNombre = 4096
)

// Operacion de edición gráfica.
type Operacion string

// Operaciones de la matriz.
const (
	OpMover            Operacion = "mover"
	OpRedimensionar    Operacion = "redimensionar"
	OpEstilo           Operacion = "estilo"
	OpRenombrar        Operacion = "renombrar"
	OpCrearTarea       Operacion = "crear-tarea"
	OpCrearEvento      Operacion = "crear-evento"
	OpCrearCompuerta   Operacion = "crear-compuerta"
	OpCrearFlujo       Operacion = "crear-flujo"
	OpBorrar           Operacion = "borrar"
	OpEditarEjecutable Operacion = "editar-ejecutable"
)

// EstadoOperacion en la matriz.
type EstadoOperacion string

// Estados.
const (
	Admitida               EstadoOperacion = "admitida"
	AdmitidaConDiferencias EstadoOperacion = "admitida-con-diferencias"
	NoAdmitida             EstadoOperacion = "no-admitida"
)

// Capacidad es una fila de la matriz. Efecto y Motivo son códigos, no texto.
type Capacidad struct {
	Operacion Operacion
	Estado    EstadoOperacion
	Efecto    string
	Motivo    string
}

// Matriz devuelve la matriz de edición de D-008-1.
func Matriz() []Capacidad {
	return []Capacidad{
		{OpMover, Admitida, "complemento-o-di", ""},
		{OpRedimensionar, Admitida, "complemento-o-di", ""},
		{OpEstilo, Admitida, "complemento", ""},
		{OpRenombrar, Admitida, "edicion-minima", ""},
		{OpCrearTarea, Admitida, "insercion-proceso-o-carril", ""},
		{OpCrearEvento, Admitida, "insercion-proceso-o-carril", ""},
		{OpCrearCompuerta, Admitida, "insercion-proceso-o-carril", ""},
		{OpCrearFlujo, Admitida, "insercion-proceso", ""},
		{OpBorrar, AdmitidaConDiferencias, "borrado-confirmado", ""},
		{OpEditarEjecutable, NoAdmitida, "", "contenido-ejecutable"},
	}
}

// Edicion es una operación con sus datos. Cada operación usa los campos que
// necesita: Elemento (identificador BPMN, o el de la sintaxis textual) para
// mover, renombrar y borrar; ID, Tipo, Nombre, Proceso y Carril para crear
// nodos; ID, Origen, Destino y Nombre para crear flujos.
type Edicion struct {
	Operacion Operacion
	Elemento  string
	ID        string
	Tipo      Tipo
	Nombre    string
	Proceso   string
	Carril    string
	Origen    string
	Destino   string
	Geometria *diagrams.Rect
}

// Resultado de una edición: los cambios no se solapan.
type Resultado struct {
	Cambios []languages.Cambio
	// RequiereConfirmacion: la interfaz muestra las diferencias y pide
	// confirmación antes de aplicar.
	RequiereConfirmacion bool
	// SoloComplemento: la operación no cambia la fuente.
	SoloComplemento bool
}

func noValida(campo string) error {
	return validation.Nuevo(CodigoEdicionNoValida, map[string]string{"campo": campo})
}

func noAdmitida(op Operacion, motivo string) error {
	return validation.Nuevo(CodigoEdicionNoAdmitida, map[string]string{"operacion": recortar(string(op)), "motivo": motivo})
}

// localXML traduce los tipos que se pueden crear a su elemento BPMN. La
// tarea de guion no se crea: sería contenido ejecutable.
var localXML = map[Tipo]string{
	TipoTarea: "task", TipoTareaUsuario: "userTask", TipoTareaServicio: "serviceTask", TipoTareaManual: "manualTask",
	TipoTareaEnvio: "sendTask", TipoTareaRecepcion: "receiveTask", TipoTareaRegla: "businessRuleTask",
	TipoEventoInicio: "startEvent", TipoEventoFin: "endEvent", TipoEventoIntermedio: "intermediateThrowEvent",
	TipoCompuertaExclusiva: "exclusiveGateway", TipoCompuertaParalela: "parallelGateway", TipoCompuertaInclusiva: "inclusiveGateway",
	TipoCompuertaCompleja: "complexGateway", TipoCompuertaEventos: "eventBasedGateway",
}

// tipoTexto traduce los tipos que admite la sintaxis textual.
var tipoTexto = map[Tipo]string{
	TipoTarea: "task", TipoTareaUsuario: "user", TipoTareaServicio: "service", TipoEventoInicio: "start",
	TipoEventoFin: "end", TipoEventoIntermedio: "event", TipoCompuertaExclusiva: "xor", TipoCompuertaParalela: "and",
}

var reNCName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// tipoParaCrear comprueba que el tipo corresponde a la operación.
func tipoParaCrear(op Operacion, t Tipo) error {
	if t == TipoTareaScript {
		return noAdmitida(op, "contenido-ejecutable")
	}
	familia := map[Operacion]string{OpCrearTarea: "tarea", OpCrearEvento: "evento", OpCrearCompuerta: "compuerta"}[op]
	if _, ok := localXML[t]; !ok || Familia(t) != familia {
		return noValida("tipo")
	}
	return nil
}

func nombreValido(s string) bool {
	return len(s) <= maxNombre && utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// Editar calcula los cambios de una operación sobre la fuente de la que
// salió el modelo. Una operación no admitida o con datos no válidos devuelve
// un error estable y ningún cambio.
func Editar(fuente string, m *Modelo, op Edicion) (Resultado, error) {
	i := slices.IndexFunc(Matriz(), func(c Capacidad) bool { return c.Operacion == op.Operacion })
	if i < 0 {
		return Resultado{}, noAdmitida(op.Operacion, "desconocida")
	}
	if c := Matriz()[i]; c.Estado == NoAdmitida {
		return Resultado{}, noAdmitida(op.Operacion, c.Motivo)
	}
	if m == nil || m.Formato != FormatoDe(fuente) {
		return Resultado{}, noValida("modelo")
	}
	if !nombreValido(op.Nombre) {
		return Resultado{}, noValida("nombre")
	}
	switch op.Operacion {
	case OpMover, OpRedimensionar:
		if g := op.Geometria; g == nil || math.IsNaN(g.X+g.Y+g.Ancho+g.Alto) || math.IsInf(g.X+g.Y+g.Ancho+g.Alto, 0) || g.Ancho < 0 || g.Alto < 0 {
			return Resultado{}, noValida("geometria")
		}
	case OpCrearTarea, OpCrearEvento, OpCrearCompuerta:
		if err := tipoParaCrear(op.Operacion, op.Tipo); err != nil {
			return Resultado{}, err
		}
	}
	if m.Formato == FormatoTexto {
		return editarTexto(fuente, op)
	}
	doc, err := xmlsafe.Revisar(fuente, xmlsafe.TopesPorOmision)
	if err != nil {
		return Resultado{}, noValida("fuente")
	}
	e := &editorXML{doc: doc, m: m}
	return e.editar(op)
}

// --- XML ---

type editorXML struct {
	doc *xmlsafe.Documento
	m   *Modelo
}

func (e *editorXML) cambio(i, j int, texto string) languages.Cambio {
	return languages.Cambio{Desde: e.doc.UTF16(i), Hasta: e.doc.UTF16(j), Texto: texto}
}

// escaparAtributo escribe un valor entre comillas dobles.
func escaparAtributo(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "\n", "&#10;", "\r", "&#13;", "\t", "&#9;")
	return r.Replace(s)
}

func escaparTexto(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func (e *editorXML) qname(i int, local string) string {
	if p := e.doc.Nodos[i].Prefijo; p != "" {
		return p + ":" + local
	}
	return local
}

// sangria devuelve el espacio en blanco que precede al nodo en su línea.
func (e *editorXML) sangria(i int) string {
	s := e.doc.Fuente
	ini := strings.LastIndexByte(s[:e.doc.Nodos[i].Desde], '\n') + 1
	if strings.TrimLeft(s[ini:e.doc.Nodos[i].Desde], " \t") != "" {
		return ""
	}
	return s[ini:e.doc.Nodos[i].Desde]
}

// paso es la sangría de un nivel: la diferencia con el primer hijo, o dos
// espacios.
func (e *editorXML) paso(i int) string {
	for j := i + 1; j < len(e.doc.Nodos) && e.doc.Nodos[j].Profundidad > e.doc.Nodos[i].Profundidad; j++ {
		if e.doc.Nodos[j].Padre == i {
			a, b := e.sangria(i), e.sangria(j)
			if strings.HasPrefix(b, a) && len(b) > len(a) {
				return b[len(a):]
			}
			break
		}
	}
	return "  "
}

// dentroAl final: inserta un hijo como último del nodo i, expandiendo un
// elemento auto cerrado si hace falta.
func (e *editorXML) hijoAlFinal(i int, hijo string) languages.Cambio {
	n := e.doc.Nodos[i]
	s := e.doc.Fuente
	base := e.sangria(i)
	dentro := base + e.paso(i)
	if n.AutoCerrado {
		k := strings.LastIndex(s[n.Desde:n.FinApertura], "/>") + n.Desde
		for k > n.Desde && espacioXML(s[k-1]) {
			k--
		}
		return e.cambio(k, n.FinApertura, ">\n"+dentro+hijo+"\n"+base+"</"+e.qnameDe(i)+">")
	}
	cierre := strings.LastIndex(s[n.Desde:n.Hasta], "</") + n.Desde
	ini := strings.LastIndexByte(s[:cierre], '\n') + 1
	if strings.TrimLeft(s[ini:cierre], " \t") == "" {
		return e.cambio(ini, ini, dentro+hijo+"\n")
	}
	return e.cambio(cierre, cierre, "\n"+dentro+hijo+"\n"+base)
}

// qnameDe devuelve el nombre cualificado del nodo tal como se escribió.
func (e *editorXML) qnameDe(i int) string {
	n := e.doc.Nodos[i]
	q := e.doc.Fuente[n.Desde+1 : n.FinApertura]
	if k := strings.IndexAny(q, " \t\r\n/>"); k >= 0 {
		q = q[:k]
	}
	return q
}

// elementoDelModelo busca un nodo, flujo, carril o participante por id.
func (e *editorXML) existe(id string) bool {
	_, ok := e.doc.PorID(id)
	return ok && id != ""
}

func (e *editorXML) procesoDe(id string) (*Proceso, *ElementoBPMN) {
	for pi := range e.m.Procesos {
		p := &e.m.Procesos[pi]
		for k := range p.Elementos {
			if p.Elementos[k].ID == id {
				return p, &p.Elementos[k]
			}
		}
	}
	return nil, nil
}

func (e *editorXML) editar(op Edicion) (Resultado, error) {
	switch op.Operacion {
	case OpEstilo:
		if !e.existe(op.Elemento) {
			return Resultado{}, noValida("elemento")
		}
		return Resultado{SoloComplemento: true}, nil
	case OpMover, OpRedimensionar:
		return e.mover(op)
	case OpRenombrar:
		return e.renombrar(op)
	case OpCrearTarea, OpCrearEvento, OpCrearCompuerta:
		return e.crearNodo(op)
	case OpCrearFlujo:
		return e.crearFlujo(op)
	case OpBorrar:
		return e.borrar(op)
	}
	return Resultado{}, noAdmitida(op.Operacion, "desconocida")
}

func numero(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func (e *editorXML) mover(op Edicion) (Resultado, error) {
	if !e.existe(op.Elemento) {
		return Resultado{}, noValida("elemento")
	}
	for i, n := range e.doc.Nodos {
		if n.Espacio != nsBPMNDI || n.Local != "BPMNShape" || n.Atributo("", "bpmnElement") != op.Elemento {
			continue
		}
		for j := i + 1; j < len(e.doc.Nodos) && e.doc.Nodos[j].Profundidad > n.Profundidad; j++ {
			b := e.doc.Nodos[j]
			if b.Padre != i || b.Espacio != nsDC || b.Local != "Bounds" {
				continue
			}
			g := op.Geometria
			valores := map[string]string{"x": numero(g.X), "y": numero(g.Y), "width": numero(g.Ancho), "height": numero(g.Alto)}
			var cs []languages.Cambio
			for _, a := range atributosFuente(e.doc, j) {
				if v, ok := valores[a.Nombre]; ok {
					cs = append(cs, e.cambio(a.ValorDesde, a.ValorHasta, v))
					delete(valores, a.Nombre)
				}
			}
			if len(valores) > 0 {
				return Resultado{}, noValida("di")
			}
			return Resultado{Cambios: cs, RequiereConfirmacion: true}, nil
		}
	}
	return Resultado{SoloComplemento: true}, nil
}

func (e *editorXML) renombrar(op Edicion) (Resultado, error) {
	i, ok := e.doc.PorID(op.Elemento)
	if !ok || op.Elemento == "" {
		return Resultado{}, noValida("elemento")
	}
	if a, ok := atributoLocal(e.doc, i, "name"); ok {
		return Resultado{Cambios: []languages.Cambio{e.cambio(a.ValorDesde, a.ValorHasta, escaparAtributo(op.Nombre))}}, nil
	}
	p := e.doc.Nodos[i].Desde + 1 + len(e.qnameDe(i))
	return Resultado{Cambios: []languages.Cambio{e.cambio(p, p, ` name="`+escaparAtributo(op.Nombre)+`"`)}}, nil
}

func (e *editorXML) nodoDe(id, local string) (int, bool) {
	i, ok := e.doc.PorID(id)
	if !ok || id == "" || e.doc.Nodos[i].Espacio != nsBPMN || e.doc.Nodos[i].Local != local {
		return 0, false
	}
	return i, true
}

func (e *editorXML) idNuevo(id string) error {
	if !reNCName.MatchString(id) || len(id) > diagrams.MaxID/2 || e.existe(id) {
		return noValida("id")
	}
	return nil
}

func (e *editorXML) crearNodo(op Edicion) (Resultado, error) {
	if err := e.idNuevo(op.ID); err != nil {
		return Resultado{}, err
	}
	proceso := op.Proceso
	if proceso == "" && len(e.m.Procesos) == 1 {
		proceso = e.m.Procesos[0].ID
	}
	pi, ok := e.nodoDe(proceso, "process")
	if !ok {
		return Resultado{}, noValida("proceso")
	}
	etiqueta := "<" + e.qname(pi, localXML[op.Tipo]) + ` id="` + op.ID + `"`
	if op.Nombre != "" {
		etiqueta += ` name="` + escaparAtributo(op.Nombre) + `"`
	}
	etiqueta += " />"
	cs := []languages.Cambio{}
	if op.Carril != "" {
		li, ok := e.nodoDe(op.Carril, "lane")
		if !ok || !e.contiene(pi, li) {
			return Resultado{}, noValida("carril")
		}
		cs = append(cs, e.refEnCarril(li, op.ID))
	}
	cs = append(cs, e.hijoAlFinal(pi, etiqueta))
	return Resultado{Cambios: cs}, nil
}

// contiene indica si el nodo j está dentro del nodo i.
func (e *editorXML) contiene(i, j int) bool {
	for ; j >= 0; j = e.doc.Nodos[j].Padre {
		if j == i {
			return true
		}
	}
	return false
}

// refEnCarril añade flowNodeRef tras la última del carril, o como primer
// hijo (antes de un childLaneSet, como pide el esquema).
func (e *editorXML) refEnCarril(li int, id string) languages.Cambio {
	ref := "<" + e.qname(li, "flowNodeRef") + ">" + escaparTexto(id) + "</" + e.qname(li, "flowNodeRef") + ">"
	ultima := -1
	for j := li + 1; j < len(e.doc.Nodos) && e.doc.Nodos[j].Profundidad > e.doc.Nodos[li].Profundidad; j++ {
		if e.doc.Nodos[j].Padre == li && e.doc.Nodos[j].Local == "flowNodeRef" {
			ultima = j
		}
	}
	if ultima >= 0 {
		p := e.doc.Nodos[ultima].Hasta
		return e.cambio(p, p, "\n"+e.sangria(ultima)+ref)
	}
	if e.doc.Nodos[li].AutoCerrado {
		return e.hijoAlFinal(li, ref)
	}
	p := e.doc.Nodos[li].FinApertura
	return e.cambio(p, p, "\n"+e.sangria(li)+e.paso(li)+ref)
}

func (e *editorXML) crearFlujo(op Edicion) (Resultado, error) {
	if err := e.idNuevo(op.ID); err != nil {
		return Resultado{}, err
	}
	po, o := e.procesoDe(op.Origen)
	pd, d := e.procesoDe(op.Destino)
	if o == nil || d == nil || po != pd || o.Padre != d.Padre {
		return Resultado{}, noValida("extremos")
	}
	contenedor := po.ID
	local := "process"
	if o.Padre != "" {
		contenedor, local = o.Padre, "subProcess"
	}
	ci, ok := e.nodoDe(contenedor, local)
	if !ok {
		return Resultado{}, noValida("proceso")
	}
	etiqueta := "<" + e.qname(ci, "sequenceFlow") + ` id="` + op.ID + `"`
	if op.Nombre != "" {
		etiqueta += ` name="` + escaparAtributo(op.Nombre) + `"`
	}
	etiqueta += ` sourceRef="` + op.Origen + `" targetRef="` + op.Destino + `" />`
	return Resultado{Cambios: []languages.Cambio{e.hijoAlFinal(ci, etiqueta)}}, nil
}

// lineaCompleta amplía [i, j) a líneas enteras si solo hay espacio en blanco
// alrededor.
func lineaCompleta(s string, i, j int) (int, int) {
	ini := strings.LastIndexByte(s[:i], '\n') + 1
	if strings.TrimLeft(s[ini:i], " \t") != "" {
		return i, j
	}
	fin := strings.IndexByte(s[j:], '\n')
	if fin < 0 {
		fin = len(s) - j
	}
	if strings.TrimRight(s[j:j+fin], " \t\r") != "" {
		return i, j
	}
	if j+fin < len(s) {
		fin++
	}
	return ini, j + fin
}

func (e *editorXML) borrar(op Edicion) (Resultado, error) {
	raiz, ok := e.doc.PorID(op.Elemento)
	if !ok || op.Elemento == "" || e.doc.Nodos[raiz].Padre < 0 {
		return Resultado{}, noValida("elemento")
	}
	quitar := map[string]bool{}
	for j := raiz; j < len(e.doc.Nodos) && (j == raiz || e.doc.Nodos[j].Profundidad > e.doc.Nodos[raiz].Profundidad); j++ {
		if id := e.doc.Nodos[j].Atributo("", "id"); id != "" {
			quitar[id] = true
		}
	}
	// Flujos y eventos de borde que dependen de lo borrado, hasta un punto fijo.
	for cambio := true; cambio; {
		cambio = false
		for _, n := range e.doc.Nodos {
			id := n.Atributo("", "id")
			if id == "" || quitar[id] {
				continue
			}
			if quitar[n.Atributo("", "sourceRef")] || quitar[n.Atributo("", "targetRef")] || quitar[n.Atributo("", "attachedToRef")] {
				quitar[id] = true
				cambio = true
			}
		}
	}
	var tramos [][2]int
	for _, n := range e.doc.Nodos {
		borra := false
		switch {
		case quitar[n.Atributo("", "id")]:
			borra = true
		case n.Espacio == nsBPMN && n.Local == "flowNodeRef" && quitar[n.Texto]:
			borra = true
		case n.Espacio == nsBPMNDI && quitar[n.Atributo("", "bpmnElement")]:
			borra = true
		}
		if !borra {
			continue
		}
		// Un nodo dentro de otro que ya se borra no añade tramo.
		dentro := false
		for p := n.Padre; p >= 0; p = e.doc.Nodos[p].Padre {
			if len(tramos) > 0 && e.doc.Nodos[p].Desde >= tramos[0][0] && slices.ContainsFunc(tramos, func(t [2]int) bool { return t[0] <= e.doc.Nodos[p].Desde && e.doc.Nodos[p].Hasta <= t[1] }) {
				dentro = true
				break
			}
		}
		if dentro {
			continue
		}
		a, b := lineaCompleta(e.doc.Fuente, n.Desde, n.Hasta)
		tramos = append(tramos, [2]int{a, b})
	}
	cs := make([]languages.Cambio, 0, len(tramos))
	for _, t := range tramos {
		cs = append(cs, e.cambio(t[0], t[1], ""))
	}
	return Resultado{Cambios: cs, RequiereConfirmacion: true}, nil
}

// --- Sintaxis textual ---

func cambioTexto(i, j int, s string) languages.Cambio {
	return languages.Cambio{Desde: i, Hasta: j, Texto: s}
}

// finDeLinea devuelve la posición UTF-16 justo después del salto de línea
// de la línea que contiene p, y si existe ese salto.
func finDeLinea(fuente string, p int) (int, bool) {
	b, err := text.BytesDesdeUTF16(fuente, p)
	if err != nil {
		return p, false
	}
	k := strings.IndexByte(fuente[b:], '\n')
	if k < 0 {
		return text.LongitudUTF16(fuente), false
	}
	u, _ := text.UTF16DesdeBytes(fuente, b+k+1)
	return u, true
}

// inicioDeLinea devuelve la posición UTF-16 del inicio de la línea de p.
func inicioDeLinea(fuente string, p int) int {
	b, err := text.BytesDesdeUTF16(fuente, p)
	if err != nil {
		return p
	}
	u, _ := text.UTF16DesdeBytes(fuente, strings.LastIndexByte(fuente[:b], '\n')+1)
	return u
}

// lineaEntera devuelve el tramo de la línea de p, salto incluido.
func lineaEntera(fuente string, p int) (int, int) {
	fin, _ := finDeLinea(fuente, p)
	return inicioDeLinea(fuente, p), fin
}

// insertarLinea inserta una línea después de la que contiene p.
func insertarLinea(fuente string, p int, linea string) languages.Cambio {
	fin, salto := finDeLinea(fuente, p)
	if !salto {
		return cambioTexto(fin, fin, "\n"+linea)
	}
	return cambioTexto(fin, fin, linea+"\n")
}

var reIDTexto = regexp.MustCompile(`^[A-Za-z_][\w-]*$`)

func etiquetaTexto(s string) (string, error) {
	if strings.ContainsAny(s, "\r\n") {
		return "", noValida("nombre")
	}
	return `"` + s + `"`, nil
}

func editarTexto(fuente string, op Edicion) (Resultado, error) {
	d := textual.Analizar(fuente)
	nodo, esNodo := d.Nodo(op.Elemento)
	flujo := -1
	cuenta := map[string]int{}
	for k, f := range d.Flujos {
		clave := f.Origen + "\x00" + f.Destino
		cuenta[clave]++
		if IDFlujoTexto(f.Origen, f.Destino, cuenta[clave]) == op.Elemento {
			flujo = k
		}
	}
	switch op.Operacion {
	case OpMover, OpRedimensionar, OpEstilo:
		if !esNodo {
			return Resultado{}, noValida("elemento")
		}
		return Resultado{SoloComplemento: true}, nil
	case OpRenombrar:
		et, err := etiquetaTexto(op.Nombre)
		if err != nil {
			return Resultado{}, err
		}
		switch {
		case esNodo && nodo.Declarado:
			return Resultado{Cambios: []languages.Cambio{cambioTexto(nodo.RangoID.Hasta, nodo.Rango.Hasta, " "+et)}}, nil
		case esNodo:
			return Resultado{Cambios: []languages.Cambio{declaracionSinCarril(fuente, d, "task "+nodo.ID+" "+et)}}, nil
		case flujo >= 0:
			f := d.Flujos[flujo]
			return Resultado{Cambios: []languages.Cambio{cambioTexto(f.RangoDestino.Hasta, f.Rango.Hasta, " : "+et)}}, nil
		}
		return Resultado{}, noValida("elemento")
	case OpCrearTarea, OpCrearEvento, OpCrearCompuerta:
		tipo, ok := tipoTexto[op.Tipo]
		if !ok {
			return Resultado{}, noValida("tipo")
		}
		if _, ya := d.Nodo(op.ID); ya || !reIDTexto.MatchString(op.ID) {
			return Resultado{}, noValida("id")
		}
		linea := tipo + " " + op.ID
		if op.Nombre != "" {
			et, err := etiquetaTexto(op.Nombre)
			if err != nil {
				return Resultado{}, err
			}
			linea += " " + et
		}
		if op.Carril == "" {
			return Resultado{Cambios: []languages.Cambio{declaracionSinCarril(fuente, d, linea)}}, nil
		}
		k := slices.IndexFunc(d.Carriles, func(c textual.Carril) bool { return c.Nombre == op.Carril })
		if k < 0 {
			return Resultado{}, noValida("carril")
		}
		despues := d.Carriles[k].Rango.Desde
		for _, n := range d.Nodos {
			if n.Declarado && n.EnCarril && n.Carril == op.Carril && n.Rango.Desde > despues {
				despues = n.Rango.Desde
			}
		}
		return Resultado{Cambios: []languages.Cambio{insertarLinea(fuente, despues, "  "+linea)}}, nil
	case OpCrearFlujo:
		_, o := d.Nodo(op.Origen)
		_, de := d.Nodo(op.Destino)
		if !o || !de {
			return Resultado{}, noValida("extremos")
		}
		linea := op.Origen + " -> " + op.Destino
		if strings.EqualFold(op.Origen, "lane") {
			linea = op.Origen + "-> " + op.Destino
		}
		if op.Nombre != "" {
			et, err := etiquetaTexto(op.Nombre)
			if err != nil {
				return Resultado{}, err
			}
			linea += " : " + et
		}
		n := text.LongitudUTF16(fuente)
		if fuente != "" && !strings.HasSuffix(fuente, "\n") {
			linea = "\n" + linea
		}
		return Resultado{Cambios: []languages.Cambio{cambioTexto(n, n, linea+"\n")}}, nil
	case OpBorrar:
		var lineas []int
		switch {
		case esNodo:
			if nodo.Declarado {
				lineas = append(lineas, nodo.Rango.Desde)
			}
			for _, f := range d.Flujos {
				if f.Origen == op.Elemento || f.Destino == op.Elemento {
					lineas = append(lineas, f.Rango.Desde)
				}
			}
		case flujo >= 0:
			lineas = append(lineas, d.Flujos[flujo].Rango.Desde)
		default:
			return Resultado{}, noValida("elemento")
		}
		// Una declaración puede repetirse; se borra solo la última, que es la
		// vigente, y las líneas de sus flujos.
		slices.Sort(lineas)
		lineas = slices.Compact(lineas)
		cs := make([]languages.Cambio, 0, len(lineas))
		for _, p := range lineas {
			a, b := lineaEntera(fuente, p)
			cs = append(cs, cambioTexto(a, b, ""))
		}
		return Resultado{Cambios: cs, RequiereConfirmacion: true}, nil
	}
	return Resultado{}, noAdmitida(op.Operacion, "desconocida")
}

// declaracionSinCarril inserta una línea antes del primer carril, para que
// no pertenezca a ninguno; sin carriles, al final.
func declaracionSinCarril(fuente string, d *textual.Documento, linea string) languages.Cambio {
	if len(d.Carriles) > 0 {
		p := inicioDeLinea(fuente, d.Carriles[0].Rango.Desde)
		return cambioTexto(p, p, linea+"\n")
	}
	n := text.LongitudUTF16(fuente)
	if fuente != "" && !strings.HasSuffix(fuente, "\n") {
		return cambioTexto(n, n, "\n"+linea+"\n")
	}
	return cambioTexto(n, n, linea+"\n")
}
