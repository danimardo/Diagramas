// Package models lee, valida y escribe los archivos del proyecto que guardan
// el estado de 006 fuera de la fuente: las vistas guardadas (vistas/*.json) y
// las relaciones lógicas y decisiones sobre sugerencias de cada documento
// (relaciones/<documento>.json). Contrato en
// specs/006-dbml/contracts/modelo-proyecto.md. Conserva al reescribir toda
// propiedad desconocida (VAL-002). No depende de Wails ni de DBML.
package models

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/ids"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// Códigos de error.
const (
	CodigoVistaIlegible      = "PRY-VISTA-ILEGIBLE"
	CodigoRelacionesIlegible = "PRY-RELACIONES-ILEGIBLE"
	CodigoFormatoPosterior   = projects.CodigoFormatoPosterior
	CodigoTopeSuperado       = projects.CodigoTopeSuperado
)

// Topes del contrato.
const (
	Formato        = 1
	MaxArchivo     = 16 << 20
	MaxTablasVista = 5000
	MaxEntradas    = 25000
	MaxProfundidad = 10
	maxTexto       = 256
)

// Modalidad de una vista guardada (RF-055c).
type Modalidad string

// Modalidades.
const (
	Estatica Modalidad = "estatica"
	Dinamica Modalidad = "dinamica"
)

var (
	direcciones = []string{"ascendente", "descendente", "ambas"}
	tipos       = []string{"fisica", "logica", "sugerida"}
	niveles     = []string{"", "esquematico", "relaciones", "compacto", "completo", "detallado"}
	estados     = []string{"aceptada", "rechazada", "oculta"}
)

// objeto conserva las propiedades de un objeto JSON que aún no se han leído.
type objeto map[string]json.RawMessage

// par es una propiedad para la escritura en orden fijo.
type par struct {
	clave string
	valor any
}

// ordenado se escribe con las propiedades en el orden dado.
type ordenado []par

// MarshalJSON escribe las propiedades en orden.
func (o ordenado) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, p := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := json.Marshal(p.clave)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(p.valor)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// conResto añade las propiedades desconocidas, en orden alfabético.
func conResto(conocidas ordenado, r objeto) ordenado {
	claves := make([]string, 0, len(r))
	for k := range r {
		claves = append(claves, k)
	}
	slices.Sort(claves)
	for _, k := range claves {
		conocidas = append(conocidas, par{k, r[k]})
	}
	return conocidas
}

func escribir(o ordenado) ([]byte, error) {
	d, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(d, '\n'), nil
}

// lector acumula el primer error de una lectura.
type lector struct {
	codigo string
	err    error
}

func (l *lector) ilegible(motivo string) {
	if l.err == nil {
		l.err = validation.Nuevo(l.codigo, map[string]string{"motivo": motivo})
	}
}

func (l *lector) tope(campo string, maximo int) {
	if l.err == nil {
		l.err = validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": campo, "maximo": strconv.Itoa(maximo)})
	}
}

func (l *lector) objeto(datos []byte, motivo string) objeto {
	var o objeto
	if err := json.Unmarshal(datos, &o); err != nil || o == nil {
		l.ilegible(motivo)
		return objeto{}
	}
	return o
}

// sacar retira una propiedad y la decodifica. Devuelve si estaba.
func sacar(l *lector, o objeto, clave string, destino any, obligatoria bool, motivo string) bool {
	v, ok := o[clave]
	if !ok {
		if obligatoria {
			l.ilegible(motivo)
		}
		return false
	}
	delete(o, clave)
	if err := json.Unmarshal(v, destino); err != nil {
		l.ilegible(motivo)
	}
	return true
}

func (l *lector) formato(o objeto) {
	var f int
	sacar(l, o, "formato", &f, true, "formato")
	switch {
	case l.err != nil:
	case f > Formato:
		l.err = validation.Nuevo(CodigoFormatoPosterior, map[string]string{"formato": strconv.Itoa(f)})
	case f < 1:
		l.ilegible("formato")
	}
}

func (l *lector) id(valor, motivo string) {
	if !diagrams.ID(valor).Valido() {
		l.ilegible(motivo)
	}
}

func (l *lector) texto(valor, campo string) {
	if len(valor) > maxTexto {
		l.tope(campo, maxTexto)
	}
}

// --- Vista guardada --------------------------------------------------------

// Exploracion guardada (parámetros de relations.Exploracion).
type Exploracion struct {
	Origen      string
	Profundidad int
	Direccion   string
	Tipos       []string
	Esquemas    []string
	resto       objeto
}

// Posicion de una tabla en la vista.
type Posicion struct {
	X, Y  float64
	resto objeto
}

// Personalizacion de una tabla en la vista (RF-054, ACL-010).
type Personalizacion struct {
	Nivel         string
	Fijada        bool
	CamposOcultos []string
	resto         objeto
}

// VistaGuardada es el contenido de vistas/<nombre>.json.
type VistaGuardada struct {
	ID                string
	Documento         string
	Nombre            string
	Modalidad         Modalidad
	Exploracion       Exploracion
	Tablas            []string
	Distribucion      map[string]Posicion
	Personalizaciones map[string]Personalizacion
	resto             objeto
}

// LeerVista valida y lee una vista guardada.
func LeerVista(datos []byte) (*VistaGuardada, error) {
	l := &lector{codigo: CodigoVistaIlegible}
	if len(datos) > MaxArchivo {
		l.tope("archivo", MaxArchivo)
		return nil, l.err
	}
	o := l.objeto(datos, "objeto")
	l.formato(o)
	v := &VistaGuardada{}
	var modalidad string
	sacar(l, o, "id", &v.ID, true, "id")
	sacar(l, o, "documento", &v.Documento, true, "documento")
	sacar(l, o, "nombre", &v.Nombre, false, "nombre")
	sacar(l, o, "modalidad", &modalidad, true, "modalidad")
	v.Modalidad = Modalidad(modalidad)
	var exp json.RawMessage
	sacar(l, o, "exploracion", &exp, true, "exploracion")
	hayTablas := sacar(l, o, "tablas", &v.Tablas, false, "tablas")
	var dist, pers map[string]json.RawMessage
	sacar(l, o, "distribucion", &dist, false, "distribucion")
	sacar(l, o, "personalizaciones", &pers, false, "personalizaciones")
	if l.err != nil {
		return nil, l.err
	}
	switch {
	case !ids.Valido(v.ID):
		l.ilegible("id")
	case !ids.Valido(v.Documento):
		l.ilegible("documento")
	case v.Modalidad != Estatica && v.Modalidad != Dinamica:
		l.ilegible("modalidad")
	case v.Modalidad == Estatica && !hayTablas:
		l.ilegible("tablas")
	}
	l.texto(v.Nombre, "nombre")
	v.Exploracion = l.exploracion(exp)
	if len(v.Tablas) > MaxTablasVista {
		l.tope("tablas", MaxTablasVista)
	}
	for _, t := range v.Tablas {
		l.id(t, "tablas")
	}
	v.Distribucion = l.distribucion(dist)
	v.Personalizaciones = l.personalizaciones(pers)
	if l.err != nil {
		return nil, l.err
	}
	v.resto = o
	return v, nil
}

func (l *lector) exploracion(datos json.RawMessage) Exploracion {
	var x Exploracion
	if l.err != nil {
		return x
	}
	o := l.objeto(datos, "exploracion")
	sacar(l, o, "origen", &x.Origen, true, "exploracion")
	sacar(l, o, "profundidad", &x.Profundidad, true, "exploracion")
	sacar(l, o, "direccion", &x.Direccion, true, "exploracion")
	sacar(l, o, "tipos", &x.Tipos, false, "exploracion")
	sacar(l, o, "esquemas", &x.Esquemas, false, "exploracion")
	l.id(x.Origen, "exploracion")
	switch {
	case x.Profundidad > MaxProfundidad:
		l.tope("profundidad", MaxProfundidad)
	case x.Profundidad < 1 || !slices.Contains(direcciones, x.Direccion):
		l.ilegible("exploracion")
	}
	for _, t := range x.Tipos {
		if !slices.Contains(tipos, t) {
			l.ilegible("exploracion")
		}
	}
	if len(x.Esquemas) > MaxTablasVista {
		l.tope("esquemas", MaxTablasVista)
	}
	for _, e := range x.Esquemas {
		l.texto(e, "esquemas")
	}
	x.resto = o
	return x
}

func (l *lector) distribucion(m map[string]json.RawMessage) map[string]Posicion {
	if m == nil || l.err != nil {
		return nil
	}
	if len(m) > MaxTablasVista {
		l.tope("distribucion", MaxTablasVista)
		return nil
	}
	out := make(map[string]Posicion, len(m))
	for k, v := range m {
		l.id(k, "distribucion")
		o := l.objeto(v, "distribucion")
		var p Posicion
		sacar(l, o, "x", &p.X, true, "distribucion")
		sacar(l, o, "y", &p.Y, true, "distribucion")
		if math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			l.ilegible("distribucion")
		}
		p.resto = o
		out[k] = p
	}
	return out
}

func (l *lector) personalizaciones(m map[string]json.RawMessage) map[string]Personalizacion {
	if m == nil || l.err != nil {
		return nil
	}
	if len(m) > MaxTablasVista {
		l.tope("personalizaciones", MaxTablasVista)
		return nil
	}
	out := make(map[string]Personalizacion, len(m))
	for k, v := range m {
		l.id(k, "personalizaciones")
		o := l.objeto(v, "personalizaciones")
		var p Personalizacion
		sacar(l, o, "nivel", &p.Nivel, false, "personalizaciones")
		sacar(l, o, "fijada", &p.Fijada, false, "personalizaciones")
		sacar(l, o, "camposOcultos", &p.CamposOcultos, false, "personalizaciones")
		if !slices.Contains(niveles, p.Nivel) {
			l.ilegible("personalizaciones")
		}
		if len(p.CamposOcultos) > MaxEntradas {
			l.tope("camposOcultos", MaxEntradas)
		}
		for _, c := range p.CamposOcultos {
			l.texto(c, "camposOcultos")
		}
		p.resto = o
		out[k] = p
	}
	return out
}

// Serializar escribe la vista con las claves en orden fijo y conserva las
// propiedades desconocidas.
func (v *VistaGuardada) Serializar() ([]byte, error) {
	x := v.Exploracion
	exp := ordenado{{"origen", x.Origen}, {"profundidad", x.Profundidad}, {"direccion", x.Direccion}}
	if x.Tipos != nil {
		exp = append(exp, par{"tipos", x.Tipos})
	}
	if x.Esquemas != nil {
		exp = append(exp, par{"esquemas", x.Esquemas})
	}
	o := ordenado{{"formato", Formato}, {"id", v.ID}, {"documento", v.Documento}, {"nombre", v.Nombre},
		{"modalidad", v.Modalidad}, {"exploracion", conResto(exp, x.resto)}}
	if v.Tablas != nil {
		o = append(o, par{"tablas", v.Tablas})
	}
	if v.Distribucion != nil {
		d := make(map[string]ordenado, len(v.Distribucion))
		for k, p := range v.Distribucion {
			d[k] = conResto(ordenado{{"x", p.X}, {"y", p.Y}}, p.resto)
		}
		o = append(o, par{"distribucion", d})
	}
	if v.Personalizaciones != nil {
		d := make(map[string]ordenado, len(v.Personalizaciones))
		for k, p := range v.Personalizaciones {
			campos := p.CamposOcultos
			if campos == nil {
				campos = []string{}
			}
			d[k] = conResto(ordenado{{"nivel", p.Nivel}, {"fijada", p.Fijada}, {"camposOcultos", campos}}, p.resto)
		}
		o = append(o, par{"personalizaciones", d})
	}
	return escribir(conResto(o, v.resto))
}

// --- Relaciones del documento ------------------------------------------------

// Extremo de una relación lógica.
type Extremo struct {
	Tabla    string
	Columnas []string
	resto    objeto
}

// Logica es una relación lógica guardada en el proyecto; nunca es una clave
// foránea (CA-055).
type Logica struct {
	ID      string
	Origen  Extremo
	Destino Extremo
	resto   objeto
}

// Decision sobre una sugerencia.
type Decision struct {
	Sugerencia string
	Estado     string
	resto      objeto
}

// Relaciones es el contenido de relaciones/<documento>.json.
type Relaciones struct {
	Documento  string
	Logicas    []Logica
	Decisiones []Decision
	resto      objeto
}

// LeerRelaciones valida y lee el archivo de relaciones de un documento.
func LeerRelaciones(datos []byte) (*Relaciones, error) {
	l := &lector{codigo: CodigoRelacionesIlegible}
	if len(datos) > MaxArchivo {
		l.tope("archivo", MaxArchivo)
		return nil, l.err
	}
	o := l.objeto(datos, "objeto")
	l.formato(o)
	r := &Relaciones{}
	var logicas, decisiones []json.RawMessage
	sacar(l, o, "documento", &r.Documento, true, "documento")
	sacar(l, o, "logicas", &logicas, true, "logicas")
	sacar(l, o, "decisiones", &decisiones, true, "decisiones")
	if l.err != nil {
		return nil, l.err
	}
	if !ids.Valido(r.Documento) {
		l.ilegible("documento")
	}
	if len(logicas) > MaxEntradas {
		l.tope("logicas", MaxEntradas)
	}
	if len(decisiones) > MaxEntradas {
		l.tope("decisiones", MaxEntradas)
	}
	for _, d := range logicas {
		if l.err != nil {
			break
		}
		lo := l.objeto(d, "logicas")
		var x Logica
		var origen, destino json.RawMessage
		sacar(l, lo, "id", &x.ID, true, "logicas")
		sacar(l, lo, "origen", &origen, true, "logicas")
		sacar(l, lo, "destino", &destino, true, "logicas")
		l.id(x.ID, "logicas")
		x.Origen, x.Destino = l.extremo(origen), l.extremo(destino)
		x.resto = lo
		r.Logicas = append(r.Logicas, x)
	}
	for _, d := range decisiones {
		if l.err != nil {
			break
		}
		do := l.objeto(d, "decisiones")
		var x Decision
		sacar(l, do, "sugerencia", &x.Sugerencia, true, "decisiones")
		sacar(l, do, "estado", &x.Estado, true, "decisiones")
		l.id(x.Sugerencia, "decisiones")
		if !slices.Contains(estados, x.Estado) {
			l.ilegible("decisiones")
		}
		x.resto = do
		r.Decisiones = append(r.Decisiones, x)
	}
	if l.err != nil {
		return nil, l.err
	}
	r.resto = o
	return r, nil
}

func (l *lector) extremo(datos json.RawMessage) Extremo {
	var x Extremo
	if l.err != nil {
		return x
	}
	o := l.objeto(datos, "logicas")
	sacar(l, o, "tabla", &x.Tabla, true, "logicas")
	sacar(l, o, "columnas", &x.Columnas, true, "logicas")
	l.id(x.Tabla, "logicas")
	if len(x.Columnas) == 0 || len(x.Columnas) > maxTexto {
		l.ilegible("logicas")
	}
	for _, c := range x.Columnas {
		if c == "" {
			l.ilegible("logicas")
		}
		l.texto(c, "columnas")
	}
	x.resto = o
	return x
}

func extremoOrdenado(x Extremo) ordenado {
	return conResto(ordenado{{"tabla", x.Tabla}, {"columnas", x.Columnas}}, x.resto)
}

// Serializar escribe las relaciones con las claves en orden fijo y conserva
// las propiedades desconocidas.
func (r *Relaciones) Serializar() ([]byte, error) {
	logicas := make([]ordenado, 0, len(r.Logicas))
	for _, x := range r.Logicas {
		logicas = append(logicas, conResto(ordenado{{"id", x.ID}, {"origen", extremoOrdenado(x.Origen)}, {"destino", extremoOrdenado(x.Destino)}}, x.resto))
	}
	decisiones := make([]ordenado, 0, len(r.Decisiones))
	for _, x := range r.Decisiones {
		decisiones = append(decisiones, conResto(ordenado{{"sugerencia", x.Sugerencia}, {"estado", x.Estado}}, x.resto))
	}
	return escribir(conResto(ordenado{{"formato", Formato}, {"documento", r.Documento}, {"logicas", logicas}, {"decisiones", decisiones}}, r.resto))
}
