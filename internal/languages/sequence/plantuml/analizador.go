// Package plantuml analiza y emite secuencias PlantUML en Go, sin Java
// (RF-110, D-007-1). Antes de interpretar, el filtro rechaza toda directiva
// de preprocesador e imagen (RF-111): el analizador solo recibe texto y no
// tiene acceso a archivos, entorno ni red.
package plantuml

import (
	"regexp"
	"strings"

	dg "diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
)

var tipos = map[string]sequence.TipoParticipante{
	"participant": sequence.ParticipanteNormal, "actor": sequence.ParticipanteActor,
	"boundary": sequence.ParticipanteLimite, "control": sequence.ParticipanteControl,
	"entity": sequence.ParticipanteEntidad, "database": sequence.ParticipanteBaseDeDatos,
	"collections": sequence.ParticipanteColecciones, "queue": sequence.ParticipanteCola,
}

var fragmentos = map[string]sequence.TipoFragmento{
	"alt": sequence.FragmentoAlt, "opt": sequence.FragmentoOpt, "loop": sequence.FragmentoLoop,
	"par": sequence.FragmentoPar, "break": sequence.FragmentoBreak, "critical": sequence.FragmentoCritical,
	"group": sequence.FragmentoGroup,
}

// estilos: órdenes de presentación sin representación en el modelo.
var estilos = map[string]bool{
	"skinparam": true, "hide": true, "show": true, "autoactivate": true, "newpage": true,
	"scale": true, "skin": true, "mainframe": true, "header": true, "footer": true,
	"caption": true, "legend": true, "left": true, "right": true, "center": true,
}

var (
	reDirectivaInicio = regexp.MustCompile(`^!\s*(\$|[A-Za-z_][A-Za-z0-9_]*)?`)
	reFuncion         = regexp.MustCompile(`%([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	reImagen          = regexp.MustCompile(`(?i)<img\s*:`)
	reNoSecuencia     = regexp.MustCompile(`(?i)^(abstract\s+class|abstract|class|interface|enum|annotation|usecase|component|node|state|object|package|namespace|rectangle|artifact|cloud|frame|folder|storage|card|agent|stack|file|map|json)\s+\S|^(start|stop|fork|repeat|endif|endwhile|detach|kill)$|^:.*[;|<>/\]}]$|^(if|while|elseif)\s*\(|^\(\*\)|^\[\*\]`)
	reInicioOtro      = regexp.MustCompile(`(?i)^@start([a-z]+)`)
	reDecl            = regexp.MustCompile(`(?i)^(participant|actor|boundary|control|entity|database|collections|queue)\s+(.+)$`)
	reComo            = regexp.MustCompile(`(?i)^("[^"]*"|\S+)(?:\s+as\s+("[^"]*"|\S+))?$`)
	reColorFinal      = regexp.MustCompile(`\s+(#\S+)\s*$`)
	reOrdenDecl       = regexp.MustCompile(`(?i)\s+order\s+-?\d+`)
	reEstereotipo     = regexp.MustCompile(`\s*<<[^>]*>>`)
	reNombre          = regexp.MustCompile(`^("[^"]*"|[\p{L}\p{N}_.@$]+)`)
	reFlecha          = regexp.MustCompile(`^([xo])?(<<|<|//|\\\\|/|\\)?(-+)(\[[^\]]*\])?(-*)(>>|>|//|\\\\|/|\\)?([xo])?`)
	reNota            = regexp.MustCompile(`(?i)^[hr]?note\s+(over|left of|right of|left|right|across)\b\s*(.*)$`)
	reFinNota         = regexp.MustCompile(`(?i)^end\s*[hr]?note$`)
	reRef             = regexp.MustCompile(`(?i)^ref\s+over\s+(.*)$`)
	reDivisor         = regexp.MustCompile(`^==\s*(.*?)\s*==$`)
	reRetardo         = regexp.MustCompile(`^\.\.\.(.*?)(?:\.\.\.)?$`)
	reEspaciado       = regexp.MustCompile(`^\|\|\d*\|\|$|^\|\|\|$`)
	reCaja            = regexp.MustCompile(`(?i)^box\b\s*(.*)$`)
)

type llamada struct{ llamado, llamante string }

type analizador struct {
	c        *sequence.Constructor
	caja     *sequence.Caja
	nota     *sequence.Nota
	notaTxt  []string
	ref      *sequence.Fragmento
	refTxt   []string
	bloque   string // fin de un bloque de estilo (}, endlegend…)
	titulo   *[]string
	pila     []llamada
	ultimo   *sequence.Mensaje
	comento  *sequence.Comentario
	comTexto []string
}

// Analizar interpreta una secuencia PlantUML. Si el documento no es una
// secuencia devuelve una secuencia nil y SEQ-TIPO-NO-ADMITIDO (RF-112).
func Analizar(fuente string) sequence.Resultado {
	lineas := sequence.Lineas(fuente)
	if r, ok := noAdmitido(lineas); ok {
		return r
	}
	a := &analizador{c: sequence.NuevoConstructor(sequence.SintaxisPlantUML, fuente)}
	inicio, fin := -1, -1
	for i, l := range lineas {
		t := strings.ToLower(l.Texto)
		if inicio < 0 && strings.HasPrefix(t, "@startuml") {
			inicio = i
		} else if inicio >= 0 && strings.HasPrefix(t, "@enduml") {
			fin = i
			break
		}
	}
	cuerpo := lineas
	switch {
	case inicio < 0:
		for _, l := range lineas {
			if l.Texto != "" {
				a.c.Diagnostico(sequence.CodigoFaltaCabecera, dg.Error, dg.Sintaxis, l.Pos(), nil)
				break
			}
		}
	case fin < 0:
		a.c.Diagnostico(sequence.CodigoFaltaFin, dg.Advertencia, dg.Sintaxis, lineas[len(lineas)-1].Pos(), nil)
		cuerpo = lineas[inicio+1:]
	default:
		cuerpo = lineas[inicio+1 : fin]
	}
	for _, l := range cuerpo {
		a.linea(l)
	}
	a.cerrarBloques()
	return a.c.Terminar()
}

// noAdmitido detecta un @start distinto de @startuml o un diagrama UML que
// no es de secuencia.
func noAdmitido(lineas []sequence.Linea) (sequence.Resultado, bool) {
	enBloque := false
	for _, l := range lineas {
		t := l.Texto
		if enBloque {
			enBloque = !strings.Contains(t, "'/")
			continue
		}
		if strings.HasPrefix(t, "/'") {
			enBloque = !strings.Contains(t[2:], "'/")
			continue
		}
		if t == "" || strings.HasPrefix(t, "'") {
			continue
		}
		if m := reInicioOtro.FindStringSubmatch(t); m != nil && !strings.EqualFold(m[1], "uml") {
			return tipoNoAdmitido(l, m[1]), true
		}
		if reNoSecuencia.MatchString(t) && !strings.Contains(t, "->") && !strings.Contains(t, "<-") {
			return tipoNoAdmitido(l, ""), true
		}
	}
	return sequence.Resultado{}, false
}

func tipoNoAdmitido(l sequence.Linea, tipo string) sequence.Resultado {
	var p map[string]string
	if tipo != "" {
		p = map[string]string{"tipo": sequence.Recorte(strings.ToLower(tipo))}
	}
	return sequence.Resultado{Diagnosticos: []dg.Diagnostico{sequence.Diag(sequence.CodigoTipoNoAdmitido, dg.Error, dg.Semantica, l.Pos(), p)}}
}

// filtrar rechaza cada directiva de la línea (RF-111). Lista blanca vacía:
// todo «!», toda función «%…(» y toda imagen se rechazan (T021).
func (a *analizador) filtrar(l sequence.Linea) bool {
	t := l.Texto
	rechazada := false
	rechazar := func(nombre string, i, j int) {
		a.c.Diagnostico(sequence.CodigoDirectivaRechazada, dg.Error, dg.Semantica, l.Sub(i, j), map[string]string{"directiva": sequence.Recorte(nombre)})
		rechazada = true
	}
	if m := reDirectivaInicio.FindStringSubmatchIndex(t); m != nil {
		nombre := "!"
		if m[2] >= 0 {
			nombre += strings.ToLower(t[m[2]:m[3]])
		}
		rechazar(nombre, m[0], m[1])
	}
	for _, m := range reFuncion.FindAllStringSubmatchIndex(t, -1) {
		rechazar("%"+strings.ToLower(t[m[2]:m[3]]), m[0], m[1]-1)
	}
	for _, m := range reImagen.FindAllStringIndex(t, -1) {
		rechazar("<img>", m[0], m[1])
	}
	return rechazada
}

func (a *analizador) estilo(clave string, l sequence.Linea) {
	a.c.S.Estilos = append(a.c.S.Estilos, sequence.Estilo{Clave: clave, Pos: l.Pos()})
}

func (a *analizador) linea(l sequence.Linea) {
	t := l.Texto
	if a.comento != nil {
		if antes, _, ok := strings.Cut(t, "'/"); ok {
			a.comTexto = append(a.comTexto, strings.TrimSpace(antes))
			a.comento.Texto = strings.TrimSpace(strings.Join(a.comTexto, "\n"))
			a.comento = nil
			return
		}
		a.comTexto = append(a.comTexto, t)
		return
	}
	switch {
	case t == "":
		return
	case strings.HasPrefix(t, "'"):
		a.c.Agregar(&sequence.Comentario{Texto: strings.TrimSpace(t[1:]), Pos: l.Pos()})
		return
	case strings.HasPrefix(t, "/'"):
		resto := t[2:]
		if antes, _, ok := strings.Cut(resto, "'/"); ok {
			a.c.Agregar(&sequence.Comentario{Texto: strings.TrimSpace(antes), Pos: l.Pos()})
			return
		}
		a.comento = &sequence.Comentario{Pos: l.Pos()}
		a.comTexto = []string{strings.TrimSpace(resto)}
		a.c.Agregar(a.comento)
		return
	}
	if a.filtrar(l) {
		return
	}
	switch {
	case a.bloque != "":
		if strings.EqualFold(t, a.bloque) || a.bloque == "}" && strings.HasSuffix(t, "}") {
			a.bloque = ""
		}
	case a.nota != nil:
		if reFinNota.MatchString(t) {
			a.nota.Texto = strings.Join(a.notaTxt, "\n")
			a.nota = nil
			return
		}
		a.notaTxt = append(a.notaTxt, t)
	case a.ref != nil:
		if strings.EqualFold(strings.Join(strings.Fields(t), " "), "end ref") {
			a.ref.Condicion = strings.Join(a.refTxt, "\n")
			a.ref = nil
			return
		}
		a.refTxt = append(a.refTxt, t)
	case a.titulo != nil:
		if strings.EqualFold(strings.Join(strings.Fields(t), " "), "end title") || strings.EqualFold(t, "endtitle") {
			a.c.S.Titulo = strings.Join(*a.titulo, "\n")
			a.titulo = nil
			return
		}
		*a.titulo = append(*a.titulo, t)
	default:
		a.sentencia(l)
	}
}

func (a *analizador) cerrarBloques() {
	if a.nota != nil {
		a.c.Diagnostico(sequence.CodigoBloqueSinCerrar, dg.Error, dg.Sintaxis, a.nota.Pos, map[string]string{"bloque": "note"})
		a.nota.Texto = strings.Join(a.notaTxt, "\n")
	}
	if a.ref != nil {
		a.c.Diagnostico(sequence.CodigoBloqueSinCerrar, dg.Error, dg.Sintaxis, a.ref.Pos, map[string]string{"bloque": "ref"})
	}
	if a.caja != nil {
		a.c.Diagnostico(sequence.CodigoBloqueSinCerrar, dg.Error, dg.Sintaxis, a.caja.Pos, map[string]string{"bloque": "box"})
	}
}

func (a *analizador) sentencia(l sequence.Linea) {
	t := l.Texto
	palabra, resto, _ := strings.Cut(t, " ")
	resto = strings.TrimSpace(resto)
	kw := strings.ToLower(palabra)
	enLinea := strings.Join(strings.Fields(strings.ToLower(t)), " ")
	switch {
	case reDecl.MatchString(t) && !esMensaje(t):
		m := reDecl.FindStringSubmatch(t)
		a.declarar(l, tipos[strings.ToLower(m[1])], m[2])
		return
	case enLinea == "end box":
		if a.caja == nil {
			a.c.Diagnostico(sequence.CodigoFinSinBloque, dg.Error, dg.Sintaxis, l.Pos(), nil)
		}
		a.caja = nil
		return
	case reCaja.MatchString(t) && !esMensaje(t):
		a.abrirCaja(l, reCaja.FindStringSubmatch(t)[1])
		return
	case kw == "end" && resto == "":
		if !a.c.Cerrar() {
			a.c.Diagnostico(sequence.CodigoFinSinBloque, dg.Error, dg.Sintaxis, l.Pos(), nil)
		}
		return
	case kw == "else" && !esMensaje(t):
		if !a.c.Rama(&sequence.Rama{Condicion: resto, Pos: l.Pos()}) {
			a.c.Diagnostico(sequence.CodigoRamaSinBloque, dg.Error, dg.Sintaxis, l.Pos(), nil)
		}
		return
	case fragmentos[kw] != "" && !esMensaje(t):
		a.c.Abrir(&sequence.Fragmento{Tipo: fragmentos[kw], Condicion: resto, Pos: l.Pos()})
		return
	case kw == "autonumber":
		if p, _, _ := strings.Cut(strings.ToLower(resto), " "); p == "stop" || p == "resume" || p == "inc" {
			a.estilo("autonumber-"+p, l)
			return
		}
		a.c.S.Numeracion = true
		pos := l.Pos()
		a.c.S.NumeracionPos = &pos
		return
	case kw == "title":
		pos := l.Pos()
		a.c.S.TituloPos = &pos
		if resto == "" {
			a.titulo = &[]string{}
			return
		}
		a.c.S.Titulo = resto
		return
	case (kw == "activate" || kw == "deactivate") && resto != "" && !esMensaje(t):
		a.orden(l, kw == "activate", resto)
		return
	case (kw == "destroy" || kw == "create") && resto != "" && !esMensaje(t):
		a.estilo(kw, l)
		if kw == "create" {
			if m := reDecl.FindStringSubmatch(resto); m != nil {
				a.declarar(l, tipos[strings.ToLower(m[1])], m[2])
			} else {
				a.declarar(l, sequence.ParticipanteNormal, resto)
			}
		}
		return
	case kw == "return":
		a.retorno(l, resto)
		return
	case estilos[kw] && !esMensaje(t):
		a.estilo(kw, l)
		switch {
		case strings.HasSuffix(t, "{"):
			a.bloque = "}"
		case kw == "legend" || kw == "header" || kw == "footer":
			if resto == "" || resto == "left" || resto == "right" || resto == "center" || resto == "top" || resto == "bottom" {
				a.bloque = "end" + kw
			}
		}
		return
	case reEspaciado.MatchString(t):
		a.estilo("espaciado", l)
		return
	}
	if m := reDivisor.FindStringSubmatch(t); m != nil {
		a.c.Agregar(&sequence.Divisor{Texto: m[1], Pos: l.Pos()})
		return
	}
	if m := reRetardo.FindStringSubmatch(t); m != nil {
		a.c.Agregar(&sequence.Retardo{Texto: strings.TrimSpace(m[1]), Pos: l.Pos()})
		return
	}
	if m := reRef.FindStringSubmatch(t); m != nil {
		a.referencia(l, m[1])
		return
	}
	if m := reNota.FindStringSubmatch(t); m != nil && a.notaNueva(l, strings.ToLower(m[1]), m[2]) {
		return
	}
	if a.mensaje(l) {
		return
	}
	a.c.NoReconocida(l)
}

func esMensaje(t string) bool { return strings.Contains(t, "->") || strings.Contains(t, "<-") }

func sinComillas(s string) (string, bool) {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1], true
	}
	return s, false
}

func (a *analizador) declarar(l sequence.Linea, tipo sequence.TipoParticipante, resto string) {
	color := ""
	if m := reColorFinal.FindStringSubmatchIndex(resto); m != nil {
		color, resto = resto[m[2]:m[3]], resto[:m[0]]
	}
	resto = strings.TrimSpace(reEstereotipo.ReplaceAllString(reOrdenDecl.ReplaceAllString(resto, ""), ""))
	m := reComo.FindStringSubmatch(resto)
	if m == nil {
		a.c.NoReconocida(l)
		return
	}
	alias, etiqueta := "", ""
	izq, izqComillas := sinComillas(m[1])
	switch m[2] {
	case "":
		alias = izq
	default:
		der, derComillas := sinComillas(m[2])
		if derComillas && !izqComillas {
			alias, etiqueta = izq, der
		} else {
			alias, etiqueta = der, izq
		}
	}
	if alias == "" {
		a.c.NoReconocida(l)
		return
	}
	p := a.c.S.Participante(alias)
	if p == nil {
		p = a.c.S.Asegurar(alias, l.Pos())
		p.Explicito = true
		p.Tipo = tipo
	}
	if etiqueta != "" && etiqueta != alias {
		p.Etiqueta = etiqueta
	}
	if color != "" {
		p.Color = color
	}
	if a.caja != nil {
		a.caja.Participantes = append(a.caja.Participantes, alias)
	}
}

func (a *analizador) abrirCaja(l sequence.Linea, resto string) {
	if a.caja != nil || a.c.Profundidad() > 0 {
		a.c.NoReconocida(l)
		return
	}
	c := &sequence.Caja{Pos: l.Pos()}
	if m := reColorFinal.FindStringSubmatchIndex(" " + resto); m != nil {
		c.Color = (" " + resto)[m[2]:m[3]]
		resto = (" " + resto)[:m[0]]
	}
	c.Etiqueta, _ = sinComillas(strings.TrimSpace(resto))
	a.caja = c
	a.c.S.Cajas = append(a.c.S.Cajas, c)
}

func (a *analizador) orden(l sequence.Linea, activar bool, resto string) {
	nombre := strings.TrimSpace(reColorFinal.ReplaceAllString(" "+resto, ""))
	nombre, _ = sinComillas(nombre)
	if activar {
		llamante := ""
		if a.ultimo != nil && a.ultimo.Destino == nombre {
			llamante = a.ultimo.Origen
		}
		a.pila = append(a.pila, llamada{llamado: nombre, llamante: llamante})
	} else {
		a.quitar(nombre)
	}
	a.c.Agregar(&sequence.Orden{Participante: nombre, Activar: activar, Pos: l.Pos()})
}

func (a *analizador) quitar(llamado string) {
	for i := len(a.pila) - 1; i >= 0; i-- {
		if a.pila[i].llamado == llamado {
			a.pila = append(a.pila[:i], a.pila[i+1:]...)
			return
		}
	}
}

// retorno: «return texto» responde a la última activación con llamante.
func (a *analizador) retorno(l sequence.Linea, texto string) {
	n := len(a.pila)
	if n == 0 || a.pila[n-1].llamante == "" {
		a.c.Diagnostico(sequence.CodigoRetornoSinActivacion, dg.Advertencia, dg.Semantica, l.Pos(), nil)
		return
	}
	top := a.pila[n-1]
	a.pila = a.pila[:n-1]
	m := &sequence.Mensaje{Origen: top.llamado, Destino: top.llamante, Trazo: sequence.TrazoDiscontinuo, Punta: sequence.PuntaLlena,
		Tipo: sequence.MensajeRespuesta, Texto: texto, Desactiva: true, Pos: l.Pos()}
	a.ultimo = m
	a.c.Agregar(m)
}

func (a *analizador) referencia(l sequence.Linea, resto string) {
	destinos, texto, conTexto := strings.Cut(resto, ":")
	f := &sequence.Fragmento{Tipo: sequence.FragmentoRef, Participantes: nombres(destinos), Condicion: strings.TrimSpace(texto), Pos: l.Pos()}
	a.c.Agregar(f)
	if !conTexto {
		a.ref, a.refTxt = f, nil
	}
}

func nombres(s string) []string {
	var out []string
	for _, x := range sequence.SepararLista(reColorFinal.ReplaceAllString(" "+s, "")) {
		x, _ = sinComillas(x)
		out = append(out, x)
	}
	return out
}

func (a *analizador) notaNueva(l sequence.Linea, pos, resto string) bool {
	destinos, texto, conTexto := strings.Cut(resto, ":")
	n := &sequence.Nota{Pos: l.Pos()}
	switch pos {
	case "over":
		n.Posicion, n.Participantes = sequence.NotaSobre, nombres(destinos)
	case "across":
		n.Posicion = sequence.NotaSobre
	case "left of":
		n.Posicion, n.Participantes = sequence.NotaIzquierda, nombres(destinos)
	case "right of":
		n.Posicion, n.Participantes = sequence.NotaDerecha, nombres(destinos)
	case "left", "right":
		if a.ultimo == nil || strings.TrimSpace(reColorFinal.ReplaceAllString(" "+destinos, "")) != "" {
			return false
		}
		n.Posicion, n.Participantes = sequence.NotaIzquierda, []string{a.ultimo.Origen}
		if pos == "right" {
			n.Posicion, n.Participantes = sequence.NotaDerecha, []string{a.ultimo.Destino}
		}
	}
	if pos != "across" && pos != "left" && pos != "right" && len(n.Participantes) == 0 {
		return false
	}
	a.c.Agregar(n)
	if conTexto {
		n.Texto = strings.ReplaceAll(strings.TrimSpace(texto), `\n`, "\n")
	} else {
		a.nota, a.notaTxt = n, nil
	}
	return true
}

// mensaje: nombre flecha nombre [++|--|**|!!] [#color] [: texto].
func (a *analizador) mensaje(l sequence.Linea) bool {
	t := l.Texto
	i0 := reNombre.FindStringIndex(t)
	if i0 == nil {
		return false
	}
	origen, _ := sinComillas(t[:i0[1]])
	resto := strings.TrimLeft(t[i0[1]:], " \t")
	ini := len(t) - len(resto)
	f := reFlecha.FindStringSubmatchIndex(resto)
	if f == nil {
		return false
	}
	g := func(i int) string {
		if f[2*i] < 0 {
			return ""
		}
		return resto[f[2*i]:f[2*i+1]]
	}
	finFlecha := f[1]
	sufijo := g(7)
	if sufijo != "" && finFlecha < len(resto) && !strings.ContainsAny(resto[finFlecha:finFlecha+1], " \t:") {
		sufijo, finFlecha = "", finFlecha-1
	}
	izq, der := g(2), g(6)
	if izq == "" && der == "" {
		return false
	}
	despues := strings.TrimLeft(resto[finFlecha:], " \t")
	j := reNombre.FindStringIndex(despues)
	if j == nil {
		return false
	}
	destino, _ := sinComillas(despues[:j[1]])
	cola := strings.TrimSpace(despues[j[1]:])
	m := &sequence.Mensaje{Origen: origen, Destino: destino, Pos: l.Pos()}
	if color := g(4); color != "" {
		m.Color = strings.Trim(color, "[]")
	}
	m.Trazo = sequence.TrazoContinuo
	if len(g(3))+len(g(5)) >= 2 {
		m.Trazo = sequence.TrazoDiscontinuo
	}
	cabeza := der
	cruz := sufijo == "x"
	circulo := sufijo == "o"
	switch {
	case izq != "" && der != "":
		m.Punta = sequence.PuntaDoble
	case izq != "":
		m.Origen, m.Destino = m.Destino, m.Origen
		cabeza, cruz, circulo = izq, g(1) == "x", g(1) == "o"
	}
	if m.Punta == "" {
		switch {
		case cruz:
			m.Punta = sequence.PuntaCruz
		case cabeza == ">>" || cabeza == "<<":
			m.Punta = sequence.PuntaAbierta
		default:
			m.Punta = sequence.PuntaLlena
		}
	}
	if circulo || strings.ContainsAny(cabeza, `/\`) {
		a.c.Diagnostico(sequence.CodigoFlechaNoAdmitida, dg.Advertencia, dg.Semantica, l.Sub(ini, ini+finFlecha), map[string]string{"flecha": sequence.Recorte(resto[:finFlecha])})
	}
	m.Tipo = sequence.TipoDe(m.Trazo, m.Punta)
	switch {
	case strings.HasPrefix(cola, "++"):
		m.Activa, cola = true, cola[2:]
	case strings.HasPrefix(cola, "--"):
		m.Desactiva, cola = true, cola[2:]
	case strings.HasPrefix(cola, "**"), strings.HasPrefix(cola, "!!"):
		a.estilo(map[bool]string{true: "create", false: "destroy"}[cola[0] == '*'], l)
		cola = cola[2:]
	}
	cola = strings.TrimSpace(cola)
	if strings.HasPrefix(cola, "#") {
		_, cola, _ = strings.Cut(cola, " ")
		cola = strings.TrimSpace(cola)
	}
	switch {
	case cola == "":
	case cola[0] == ':':
		m.Texto = strings.TrimSpace(cola[1:])
	default:
		return false
	}
	if m.Activa {
		a.pila = append(a.pila, llamada{llamado: m.Destino, llamante: m.Origen})
	}
	if m.Desactiva {
		a.quitar(m.Origen)
	}
	a.ultimo = m
	a.c.Agregar(m)
	return true
}
