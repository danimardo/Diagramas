// Package mermaid analiza y emite el sequenceDiagram de mermaid 13.0.0 en
// Go (D-007-1). 009 delega aquí las secuencias Mermaid.
package mermaid

import (
	"encoding/json"
	"regexp"
	"strings"

	dg "diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
)

type flecha struct {
	token string
	trazo sequence.Trazo
	punta sequence.Punta
	media bool // media punta (v11.12.3+): se admite como llena con aviso
}

// Flechas de mermaid 13.0.0 (sequenceDiagram.md, «Supported Arrow Types»).
var flechas = []flecha{
	{"<<-->>", sequence.TrazoDiscontinuo, sequence.PuntaDoble, false},
	{"<<->>", sequence.TrazoContinuo, sequence.PuntaDoble, false},
	{"-->>", sequence.TrazoDiscontinuo, sequence.PuntaLlena, false},
	{"->>", sequence.TrazoContinuo, sequence.PuntaLlena, false},
	{"--x", sequence.TrazoDiscontinuo, sequence.PuntaCruz, false},
	{"-x", sequence.TrazoContinuo, sequence.PuntaCruz, false},
	{"--)", sequence.TrazoDiscontinuo, sequence.PuntaAbierta, false},
	{"-)", sequence.TrazoContinuo, sequence.PuntaAbierta, false},
	{"--|\\", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"-|\\", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"--|/", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"-|/", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"/|--", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"/|-", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"\\|--", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"\\|-", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"--\\\\", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"-\\\\", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"--//", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"-//", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"//--", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"//-", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"\\\\--", sequence.TrazoDiscontinuo, sequence.PuntaLlena, true},
	{"\\\\-", sequence.TrazoContinuo, sequence.PuntaLlena, true},
	{"-->", sequence.TrazoDiscontinuo, sequence.PuntaNinguna, false},
	{"->", sequence.TrazoContinuo, sequence.PuntaNinguna, false},
}

// Tipos de participante de mermaid 13 (@{ "type": … }).
var tiposMermaid = map[string]sequence.TipoParticipante{
	"participant": sequence.ParticipanteNormal,
	"actor":       sequence.ParticipanteActor,
	"database":    sequence.ParticipanteBaseDeDatos,
	"queue":       sequence.ParticipanteCola,
	"entity":      sequence.ParticipanteEntidad,
	"boundary":    sequence.ParticipanteLimite,
	"control":     sequence.ParticipanteControl,
	"collections": sequence.ParticipanteColecciones,
}

var (
	reNota  = regexp.MustCompile(`(?i)^note\s+(over|left of|right of)\s+([^:]+?)\s*:(.*)$`)
	reBr    = regexp.MustCompile(`(?i)<br\s*/?>`)
	reColor = regexp.MustCompile(`(?i)^(rgba?\([^)]*\)|hsla?\([^)]*\)|#[0-9a-f]{3,8}\b|transparent\b)\s*`)
)

var fragmentos = map[string]sequence.TipoFragmento{
	"loop": sequence.FragmentoLoop, "alt": sequence.FragmentoAlt, "opt": sequence.FragmentoOpt,
	"par": sequence.FragmentoPar, "critical": sequence.FragmentoCritical, "break": sequence.FragmentoBreak,
	"rect": sequence.FragmentoResaltado,
}

// ramas: separador de rama admitido por cada fragmento.
var ramas = map[sequence.TipoFragmento]string{
	sequence.FragmentoAlt: "else", sequence.FragmentoPar: "and", sequence.FragmentoCritical: "option",
}

var estilos = []string{"accTitle", "accDescr", "links", "link", "properties", "details"}

type analizador struct {
	c        *sequence.Constructor
	caja     *sequence.Caja
	cabecera bool
	inicio   bool
	yaml     bool
	bloque   bool // accDescr { … }
}

// Analizar interpreta un sequenceDiagram. Nunca devuelve una secuencia nil.
func Analizar(fuente string) sequence.Resultado {
	a := &analizador{c: sequence.NuevoConstructor(sequence.SintaxisMermaid, fuente)}
	for _, l := range sequence.Lineas(fuente) {
		a.linea(l)
	}
	if a.caja != nil {
		a.c.Diagnostico(sequence.CodigoBloqueSinCerrar, dg.Error, dg.Sintaxis, a.caja.Pos, map[string]string{"bloque": "box"})
	}
	return a.c.Terminar()
}

func (a *analizador) estilo(clave string, l sequence.Linea) {
	a.c.S.Estilos = append(a.c.S.Estilos, sequence.Estilo{Clave: clave, Pos: l.Pos()})
}

func (a *analizador) linea(l sequence.Linea) {
	t := l.Texto
	switch {
	case a.yaml:
		if t == "---" {
			a.yaml = false
		}
		return
	case a.bloque:
		if strings.HasSuffix(t, "}") {
			a.bloque = false
		}
		return
	case t == "":
		return
	case !a.inicio && t == "---":
		a.inicio, a.yaml = true, true
		a.estilo("configuracion", l)
		return
	case strings.HasPrefix(t, "%%{"):
		a.estilo("configuracion", l)
		return
	case strings.HasPrefix(t, "%%"):
		a.c.Agregar(&sequence.Comentario{Texto: strings.TrimSpace(t[2:]), Pos: l.Pos()})
		return
	}
	a.inicio = true
	if !a.cabecera {
		a.cabecera = true
		if _, ok := sequence.PalabraClave(t, "sequenceDiagram"); ok {
			return
		}
		a.c.Diagnostico(sequence.CodigoFaltaCabecera, dg.Error, dg.Sintaxis, l.Pos(), nil)
	}
	a.sentencia(l)
}

func (a *analizador) sentencia(l sequence.Linea) {
	t := l.Texto
	palabra, resto, _ := strings.Cut(t, " ")
	resto = strings.TrimSpace(resto)
	kw := strings.ToLower(palabra)
	switch kw {
	case "participant", "actor":
		a.declarar(l, kw, resto)
		return
	case "create":
		a.estilo("create", l)
		if p, r, _ := strings.Cut(resto, " "); p == "participant" || p == "actor" {
			a.declarar(l, p, strings.TrimSpace(r))
			return
		}
	case "destroy":
		if resto != "" {
			a.estilo("destroy", l)
			return
		}
	case "autonumber":
		if strings.EqualFold(resto, "off") {
			a.c.S.Numeracion = false
		} else {
			a.c.S.Numeracion = true
			pos := l.Pos()
			a.c.S.NumeracionPos = &pos
		}
		return
	case "title":
		a.c.S.Titulo = resto
		pos := l.Pos()
		a.c.S.TituloPos = &pos
		return
	case "activate", "deactivate":
		if resto != "" && !strings.Contains(resto, ":") {
			a.c.Agregar(&sequence.Orden{Participante: resto, Activar: kw == "activate", Pos: l.Pos()})
			return
		}
	case "box":
		a.abrirCaja(l, resto)
		return
	case "end":
		if resto == "" {
			a.fin(l)
			return
		}
	case "else", "and", "option":
		a.rama(l, kw, resto)
		return
	}
	if tipo, ok := fragmentos[kw]; ok {
		f := &sequence.Fragmento{Tipo: tipo, Condicion: resto, Pos: l.Pos()}
		if tipo == sequence.FragmentoResaltado {
			f.Condicion, f.Color = "", resto
		}
		a.c.Abrir(f)
		return
	}
	for _, e := range estilos {
		if strings.HasPrefix(t, e) && (len(t) == len(e) || strings.ContainsAny(t[len(e):len(e)+1], " :{")) {
			a.estilo(e, l)
			a.bloque = strings.HasSuffix(t, "{")
			return
		}
	}
	if m := reNota.FindStringSubmatch(t); m != nil {
		a.nota(l, m)
		return
	}
	if a.mensaje(l) {
		return
	}
	a.c.NoReconocida(l)
}

func (a *analizador) declarar(l sequence.Linea, kw, resto string) {
	nombre, etiqueta := resto, ""
	if i := strings.Index(strings.ToLower(nombre), " as "); i >= 0 {
		nombre, etiqueta = strings.TrimSpace(nombre[:i]), strings.TrimSpace(nombre[i+4:])
	}
	tipo := tiposMermaid[kw]
	if i := strings.Index(nombre, "@{"); i >= 0 {
		var conf struct {
			Type  string `json:"type"`
			Alias string `json:"alias"`
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(nombre[i+1:])), &conf); err != nil {
			a.c.NoReconocida(l)
			return
		}
		nombre = strings.TrimSpace(nombre[:i])
		if t, ok := tiposMermaid[conf.Type]; ok {
			tipo = t
		}
		if etiqueta == "" {
			etiqueta = conf.Alias
		}
	}
	if nombre == "" {
		a.c.NoReconocida(l)
		return
	}
	p := a.c.S.Participante(nombre)
	if p == nil {
		p = a.c.S.Asegurar(nombre, l.Pos())
		p.Explicito = true
		p.Tipo = tipo
	}
	if etiqueta != "" && etiqueta != nombre {
		p.Etiqueta = etiqueta
	}
	if a.caja != nil {
		a.caja.Participantes = append(a.caja.Participantes, nombre)
	}
}

func (a *analizador) abrirCaja(l sequence.Linea, resto string) {
	if a.caja != nil || a.c.Profundidad() > 0 {
		a.c.NoReconocida(l)
		return
	}
	c := &sequence.Caja{Pos: l.Pos()}
	if m := reColor.FindStringSubmatch(resto); m != nil {
		c.Color = m[1]
		resto = resto[len(m[0]):]
	}
	c.Etiqueta = strings.TrimSpace(resto)
	a.caja = c
	a.c.S.Cajas = append(a.c.S.Cajas, c)
}

func (a *analizador) fin(l sequence.Linea) {
	if a.caja != nil && a.c.Profundidad() == 0 {
		a.caja = nil
		return
	}
	if !a.c.Cerrar() {
		a.c.Diagnostico(sequence.CodigoFinSinBloque, dg.Error, dg.Sintaxis, l.Pos(), nil)
	}
}

func (a *analizador) rama(l sequence.Linea, kw, resto string) {
	f := a.c.Abierto()
	if f == nil {
		a.c.Diagnostico(sequence.CodigoRamaSinBloque, dg.Error, dg.Sintaxis, l.Pos(), nil)
		return
	}
	if ramas[f.Tipo] != kw {
		a.c.NoReconocida(l)
		return
	}
	a.c.Rama(&sequence.Rama{Condicion: resto, Pos: l.Pos()})
}

func (a *analizador) nota(l sequence.Linea, m []string) {
	n := &sequence.Nota{Participantes: sequence.SepararLista(m[2]), Texto: reBr.ReplaceAllString(strings.TrimSpace(m[3]), "\n"), Pos: l.Pos()}
	switch strings.ToLower(strings.Join(strings.Fields(m[1]), " ")) {
	case "over":
		n.Posicion = sequence.NotaSobre
	case "left of":
		n.Posicion = sequence.NotaIzquierda
	default:
		n.Posicion = sequence.NotaDerecha
	}
	a.c.Agregar(n)
}

// mensaje: actor flecha [+|-] actor : texto. Gana la flecha más a la
// izquierda y, a igualdad, la más larga.
func (a *analizador) mensaje(l sequence.Linea) bool {
	t := l.Texto
	mejor, idx := flecha{}, -1
	for _, f := range flechas {
		i := strings.Index(t, f.token)
		if i <= 0 {
			continue
		}
		if idx < 0 || i < idx || i == idx && len(f.token) > len(mejor.token) {
			mejor, idx = f, i
		}
	}
	if idx < 0 {
		return false
	}
	origen := strings.TrimSpace(t[:idx])
	resto := strings.TrimLeft(t[idx+len(mejor.token):], " \t")
	m := &sequence.Mensaje{Origen: origen, Trazo: mejor.trazo, Punta: mejor.punta, Tipo: sequence.TipoDe(mejor.trazo, mejor.punta), Pos: l.Pos()}
	switch {
	case strings.HasPrefix(resto, "+"):
		m.Activa, resto = true, resto[1:]
	case strings.HasPrefix(resto, "-"):
		m.Desactiva, resto = true, resto[1:]
	}
	destino, texto, conTexto := strings.Cut(resto, ":")
	m.Destino, m.Texto = strings.TrimSpace(destino), strings.TrimSpace(texto)
	if m.Origen == "" || m.Destino == "" || strings.ContainsAny(m.Origen+m.Destino, ",") {
		return false
	}
	if mejor.media {
		a.c.Diagnostico(sequence.CodigoFlechaNoAdmitida, dg.Advertencia, dg.Semantica, l.Sub(idx, idx+len(mejor.token)), map[string]string{"flecha": mejor.token})
	}
	if !conTexto {
		a.c.Diagnostico(sequence.CodigoSinTexto, dg.Error, dg.Sintaxis, l.Pos(), nil)
	}
	a.c.Agregar(m)
	return true
}
