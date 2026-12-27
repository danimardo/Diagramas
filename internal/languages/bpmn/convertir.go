package bpmn

import (
	"math"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

// Espacios de nombres que se reconocen en la pasada de tokens.
const (
	nsBPMN = "http://www.omg.org/spec/BPMN/20100524/MODEL"
	// maxSalida acota la salida JSON del paquete.
	maxSalida = 64 << 20
)

// Salida del paquete JS (motores/js/entradas/bpmn.js).
type salidaJS struct {
	Error          *posJS           `json:"error"`
	Procesos       []procesoJS      `json:"procesos"`
	Colaboraciones []colaboracionJS `json:"colaboraciones"`
	Formas         []formaJS        `json:"formas"`
	Aristas        []aristaJS       `json:"aristas"`
	Avisos         []avisoJS        `json:"avisos"`
}

type posJS struct {
	Linea   int `json:"linea"`
	Columna int `json:"columna"`
}

type procesoJS struct {
	ID        *string      `json:"id"`
	Nombre    *string      `json:"nombre"`
	Elementos []elementoJS `json:"elementos"`
	Flujos    []flujoJS    `json:"flujos"`
	Carriles  []carrilJS   `json:"carriles"`
}

type elementoJS struct {
	ID         *string `json:"id"`
	Tipo       string  `json:"tipo"`
	Nombre     *string `json:"nombre"`
	Padre      *string `json:"padre"`
	Adjunto    *string `json:"adjunto"`
	Definicion *string `json:"definicion"`
}

type flujoJS struct {
	ID      *string `json:"id"`
	Tipo    string  `json:"tipo"`
	Nombre  *string `json:"nombre"`
	Origen  *string `json:"origen"`
	Destino *string `json:"destino"`
	Padre   *string `json:"padre"`
}

type carrilJS struct {
	ID     *string  `json:"id"`
	Nombre *string  `json:"nombre"`
	Padre  *string  `json:"padre"`
	Refs   []string `json:"refs"`
}

type colaboracionJS struct {
	ID            *string          `json:"id"`
	Nombre        *string          `json:"nombre"`
	Participantes []participanteJS `json:"participantes"`
	Flujos        []flujoJS        `json:"flujos"`
}

type participanteJS struct {
	ID      *string `json:"id"`
	Nombre  *string `json:"nombre"`
	Proceso *string `json:"proceso"`
}

type formaJS struct {
	Elemento string   `json:"elemento"`
	X        *float64 `json:"x"`
	Y        *float64 `json:"y"`
	Ancho    *float64 `json:"ancho"`
	Alto     *float64 `json:"alto"`
}

type aristaJS struct {
	Elemento string       `json:"elemento"`
	Puntos   [][]*float64 `json:"puntos"`
}

type avisoJS struct {
	Tipo     string  `json:"tipo"`
	Nombre   *string `json:"nombre"`
	Linea    int     `json:"linea"`
	Columna  int     `json:"columna"`
	Elemento *string `json:"elemento"`
}

func cad(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func salidaNoValida() error {
	return validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "salida-no-valida"})
}

// recortar acota un parámetro de diagnóstico sin partir un carácter.
func recortar(s string) string {
	if len(s) <= diagrams.MaxParametro {
		return s
	}
	n := diagrams.MaxParametro
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n]
}

// conversion acumula el estado de una conversión.
type conversion struct {
	doc   *xmlsafe.Documento
	m     *Modelo
	diags []diagrams.Diagnostico
	anon  int
}

func (c *conversion) rango(i int) diagrams.Rango {
	n := c.doc.Nodos[i]
	return diagrams.Rango{Desde: n.Rango.Desde, Hasta: n.Rango.Hasta}
}

// rangoDe devuelve el rango del elemento con ese id o, si no lo hay, el de
// la raíz.
func (c *conversion) rangoDe(id string) diagrams.Rango {
	if i, ok := c.doc.PorID(id); ok {
		return c.rango(i)
	}
	return c.rango(0)
}

// id devuelve el identificador o uno sintético estable por posición.
func (c *conversion) id(p *string) string {
	if p != nil && *p != "" {
		return *p
	}
	c.anon++
	return "_anonimo" + strconv.Itoa(c.anon)
}

// Convertir valida la salida del paquete y la combina con el árbol de la
// revisión: los rangos salen siempre de la pasada de tokens de Go (T015).
// Devuelve nil y un diagnóstico si bpmn-moddle no pudo leer el documento.
func Convertir(salida []byte, doc *xmlsafe.Documento) (*Modelo, []diagrams.Diagnostico, error) {
	var s salidaJS
	if err := validation.DecodificarEstricto(salida, &s, maxSalida); err != nil {
		return nil, nil, salidaNoValida()
	}
	if s.Error != nil {
		return nil, []diagrams.Diagnostico{noValido(doc, *s.Error)}, nil
	}
	c := &conversion{doc: doc, m: &Modelo{Formato: FormatoXML, Formas: map[string]diagrams.Rect{}, Aristas: map[string][]diagrams.Punto{}}}
	for _, p := range s.Procesos {
		c.proceso(p)
	}
	for _, x := range s.Colaboraciones {
		c.colaboracion(x)
	}
	if err := c.geometria(s); err != nil {
		return nil, nil, err
	}
	c.marcar()
	c.detalles()
	c.avisos(s.Avisos)
	c.ramas()
	return c.m, c.diags, nil
}

// noValido sitúa el error de bpmn-moddle en su línea si la conoce.
func noValido(doc *xmlsafe.Documento, p posJS) diagrams.Diagnostico {
	d := diagrams.Diagnostico{Codigo: CodigoXMLNoValido, Gravedad: diagrams.Error, Clase: diagrams.Sintaxis}
	r := diagrams.Rango{}
	if b := doc.InicioLinea(p.Linea); b >= 0 {
		u := doc.UTF16(b)
		r = diagrams.Rango{Desde: u, Hasta: u}
	}
	d.Rango = &r
	return d
}

func (c *conversion) proceso(p procesoJS) {
	pr := Proceso{ID: c.id(p.ID), Nombre: cad(p.Nombre)}
	pr.Rango = c.rangoDe(pr.ID)
	for _, e := range p.Elementos {
		t, ok := tiposBPMN[e.Tipo]
		if !ok {
			t = TipoOtro
		}
		el := ElementoBPMN{ID: c.id(e.ID), Tipo: t, Nombre: cad(e.Nombre), Padre: cad(e.Padre), Adjunto: cad(e.Adjunto), Definicion: cad(e.Definicion)}
		el.Rango = c.rangoDe(el.ID)
		pr.Elementos = append(pr.Elementos, el)
	}
	for _, f := range p.Flujos {
		pr.Flujos = append(pr.Flujos, c.flujo(f))
	}
	for _, x := range p.Carriles {
		ca := Carril{ID: c.id(x.ID), Nombre: cad(x.Nombre), Padre: cad(x.Padre), Elementos: x.Refs}
		ca.Rango = c.rangoDe(ca.ID)
		pr.Carriles = append(pr.Carriles, ca)
		// El carril más interno gana: los hijos vienen después del padre.
		for _, ref := range x.Refs {
			for i := range pr.Elementos {
				if pr.Elementos[i].ID == ref {
					pr.Elementos[i].Carril = ca.ID
				}
			}
		}
	}
	c.m.Procesos = append(c.m.Procesos, pr)
}

func (c *conversion) flujo(f flujoJS) Flujo {
	t := FlujoSecuencia
	switch f.Tipo {
	case "MessageFlow":
		t = FlujoMensaje
	case "Association", "DataInputAssociation", "DataOutputAssociation":
		t = FlujoAsociacion
	}
	fl := Flujo{ID: c.id(f.ID), Tipo: t, Nombre: cad(f.Nombre), Origen: cad(f.Origen), Destino: cad(f.Destino), Padre: cad(f.Padre)}
	fl.Rango = c.rangoDe(fl.ID)
	return fl
}

func (c *conversion) colaboracion(x colaboracionJS) {
	co := Colaboracion{ID: c.id(x.ID), Nombre: cad(x.Nombre)}
	co.Rango = c.rangoDe(co.ID)
	for _, p := range x.Participantes {
		pa := Participante{ID: c.id(p.ID), Nombre: cad(p.Nombre), Proceso: cad(p.Proceso)}
		pa.Rango = c.rangoDe(pa.ID)
		co.Participantes = append(co.Participantes, pa)
	}
	for _, f := range x.Flujos {
		fl := c.flujo(f)
		fl.Tipo = FlujoMensaje
		co.Flujos = append(co.Flujos, fl)
	}
	c.m.Colaboraciones = append(c.m.Colaboraciones, co)
}

func finito(p *float64) (float64, bool) {
	if p == nil || math.IsNaN(*p) || math.IsInf(*p, 0) {
		return 0, false
	}
	return *p, true
}

func (c *conversion) geometria(s salidaJS) error {
	for _, f := range s.Formas {
		x, ok1 := finito(f.X)
		y, ok2 := finito(f.Y)
		w, ok3 := finito(f.Ancho)
		h, ok4 := finito(f.Alto)
		if !ok1 || !ok2 || !ok3 || !ok4 || w < 0 || h < 0 {
			continue
		}
		c.m.Formas[f.Elemento] = diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h}
	}
	for _, a := range s.Aristas {
		var ps []diagrams.Punto
		for _, p := range a.Puntos {
			if len(p) != 2 {
				return salidaNoValida()
			}
			x, ok1 := finito(p[0])
			y, ok2 := finito(p[1])
			if ok1 && ok2 {
				ps = append(ps, diagrams.Punto{X: x, Y: y})
			}
		}
		c.m.Aristas[a.Elemento] = ps
	}
	return nil
}

// dueno devuelve el identificador del antepasado más cercano con id.
func (c *conversion) dueno(i int) string {
	for ; i >= 0; i = c.doc.Nodos[i].Padre {
		if id := c.doc.Nodos[i].Atributo("", "id"); id != "" {
			return id
		}
	}
	return ""
}

// esExpresion: condiciones y expresiones que un motor BPMN evaluaría.
var esExpresion = map[string]bool{"conditionExpression": true, "condition": true, "completionCondition": true, "loopCondition": true, "activationCondition": true}

// marcar recorre el árbol de tokens y marca el contenido ejecutable
// (RF-113, R-003): guiones, expresiones, importaciones, manejadores y URL
// javascript:. Nada de ello se ejecuta ni se carga. Marca también las
// extensiones conservadas.
func (c *conversion) marcar() {
	for i := range c.doc.Nodos {
		n := &c.doc.Nodos[i]
		tipo := TipoEjecutable("")
		switch {
		case n.Local == "script":
			tipo = EjecutableScript
		case n.Espacio == nsBPMN && n.Local == "scriptTask" && !c.tieneHijo(i, "script"):
			tipo = EjecutableScript
		case n.Espacio == nsBPMN && n.Local == "import":
			tipo = EjecutableImportacion
		case esExpresion[n.Local] || (n.Atributo("", "language") != "" && n.Local != "definitions"):
			tipo = EjecutableExpresion
		case strings.Contains(strings.ToLower(n.Local), "listener"):
			tipo = EjecutableManejador
		}
		if n.Espacio == nsBPMN && n.Local == "extensionElements" {
			c.m.Extensiones = append(c.m.Extensiones, Extension{Elemento: c.dueno(i), Rango: c.rango(i)})
		}
		if tipo != "" {
			c.ejecutable(i, tipo)
			continue
		}
		for _, a := range n.Atributos {
			v := strings.ToLower(strings.TrimSpace(a.Valor))
			manejador := len(a.Local) > 2 && strings.HasPrefix(a.Local, "on") && a.Espacio != nsBPMN && a.Espacio != "xmlns"
			if strings.HasPrefix(v, "javascript:") {
				c.ejecutable(i, EjecutableURL)
				break
			}
			if manejador {
				c.ejecutable(i, EjecutableManejador)
				break
			}
		}
	}
}

func (c *conversion) tieneHijo(i int, local string) bool {
	for j := i + 1; j < len(c.doc.Nodos) && c.doc.Nodos[j].Profundidad > c.doc.Nodos[i].Profundidad; j++ {
		if c.doc.Nodos[j].Padre == i && c.doc.Nodos[j].Local == local {
			return true
		}
	}
	return false
}

func (c *conversion) ejecutable(i int, tipo TipoEjecutable) {
	// Un nodo dentro de otro ya marcado (un guion dentro de un oyente) se
	// marca una sola vez, por el más externo.
	for p := c.doc.Nodos[i].Padre; p >= 0; p = c.doc.Nodos[p].Padre {
		for _, x := range c.m.Ejecutables {
			if r := c.rango(p); x.Rango == r {
				return
			}
		}
	}
	dueno := c.dueno(i)
	r := c.rango(i)
	c.m.Ejecutables = append(c.m.Ejecutables, Ejecutable{Elemento: dueno, Tipo: tipo, Rango: r})
	c.diags = append(c.diags, diagrams.Diagnostico{
		Codigo: CodigoNoSeEjecuta, Gravedad: diagrams.Informacion, Clase: diagrams.Semantica, Rango: &r,
		Parametros: map[string]string{"elemento": recortar(dueno), "tipo": string(tipo)},
	})
	for pi := range c.m.Procesos {
		p := &c.m.Procesos[pi]
		for k := range p.Elementos {
			if p.Elementos[k].ID == dueno {
				p.Elementos[k].Ejecutable = true
			}
		}
		for k := range p.Flujos {
			f := &p.Flujos[k]
			if f.ID != dueno {
				continue
			}
			f.Ejecutable = true
			if tipo == EjecutableExpresion && f.Condicion == nil {
				f.Condicion = &Condicion{Lenguaje: c.doc.Nodos[i].Atributo("", "language"), Rango: r}
			}
		}
	}
}

// avisos convierte los avisos de bpmn-moddle en BPMN-ELEMENTO-NO-ADMITIDO.
// Las referencias sin resolver se tratan en ramas().
func (c *conversion) avisos(as []avisoJS) {
	usados := map[int]bool{}
	for _, a := range as {
		var r diagrams.Rango
		nombre := cad(a.Nombre)
		switch a.Tipo {
		case "elemento":
			i, ok := c.nodoEnLinea(nombre, a.Linea, usados)
			if !ok {
				continue
			}
			usados[i] = true
			r = c.rango(i)
		case "atributo":
			r = c.rangoDe(cad(a.Elemento))
		default:
			continue
		}
		c.m.NoAdmitidos = append(c.m.NoAdmitidos, NoAdmitido{Nombre: nombre, Rango: r})
		c.diags = append(c.diags, diagrams.Diagnostico{
			Codigo: CodigoElementoNoAdmitido, Gravedad: diagrams.Informacion, Clase: diagrams.Semantica, Rango: &r,
			Parametros: map[string]string{"nombre": recortar(nombre)},
		})
	}
}

// nodoEnLinea busca el primer nodo no usado con ese nombre cualificado que
// empieza en la línea dada o antes y termina en ella o después.
func (c *conversion) nodoEnLinea(nombre string, linea int, usados map[int]bool) (int, bool) {
	for i, n := range c.doc.Nodos {
		q := n.Local
		if n.Prefijo != "" {
			q = n.Prefijo + ":" + n.Local
		}
		if q != nombre || usados[i] {
			continue
		}
		if linea == 0 || (c.doc.Linea(n.Desde) <= linea && linea <= c.doc.Linea(max(n.Hasta-1, n.Desde))) {
			return i, true
		}
	}
	return 0, false
}

// ramas: cada flujo sin origen o destino, o con uno que no existe, es un
// error con el rango del flujo (UI-TEST-046).
func (c *conversion) ramas() {
	existe := map[string]bool{}
	for _, p := range c.m.Procesos {
		existe[p.ID] = true
		for _, e := range p.Elementos {
			existe[e.ID] = true
		}
	}
	for _, co := range c.m.Colaboraciones {
		for _, p := range co.Participantes {
			existe[p.ID] = true
		}
	}
	revisar := func(f *Flujo) {
		if f.Tipo == FlujoAsociacion {
			return
		}
		extremo := ""
		switch {
		case f.Destino == "" || !existe[f.Destino]:
			f.Destino = ""
			extremo = "destino"
		case f.Origen == "" || !existe[f.Origen]:
			f.Origen = ""
			extremo = "origen"
		default:
			return
		}
		r := f.Rango
		c.diags = append(c.diags, diagrams.Diagnostico{
			Codigo: CodigoRamaSinDestino, Gravedad: diagrams.Error, Clase: diagrams.Semantica, Rango: &r,
			Parametros: map[string]string{"flujo": recortar(f.ID), "extremo": extremo},
		})
	}
	for pi := range c.m.Procesos {
		for k := range c.m.Procesos[pi].Flujos {
			revisar(&c.m.Procesos[pi].Flujos[k])
		}
	}
	for ci := range c.m.Colaboraciones {
		for k := range c.m.Colaboraciones[ci].Flujos {
			revisar(&c.m.Colaboraciones[ci].Flujos[k])
		}
	}
}

func numeroFinito(s string) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 1e7
}
