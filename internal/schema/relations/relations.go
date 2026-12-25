// Package relations calcula sugerencias de relaciones y exploraciones de
// dependencias sobre un esquema de tablas (006 T008, RF-055 a RF-055b). No
// depende de DBML ni de ningún lenguaje, para que 014 y 015 lo reutilicen con
// esquemas leídos de una base de datos. Todas sus funciones son puras: no
// modifican sus entradas.
package relations

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoOrigenDesconocido   = "REL-ORIGEN-DESCONOCIDO"
	CodigoExploracionNoValida = "REL-EXPLORACION-NO-VALIDA"
	CodigoEstadoNoValido      = "REL-ESTADO-NO-VALIDO"
	CodigoDecisionNoValida    = "REL-DECISION-NO-VALIDA"
)

// MaxProfundidad de una exploración.
const MaxProfundidad = 10

// TipoRelacion: física (declarada en la fuente), lógica (sugerencia aceptada,
// guardada en el proyecto) o sugerida (RF-055).
type TipoRelacion string

// Tipos de relación.
const (
	Fisica   TipoRelacion = "fisica"
	Logica   TipoRelacion = "logica"
	Sugerida TipoRelacion = "sugerida"
)

// Columna de una tabla. Nulo, Predeterminado y Unica solo llevan lo que la
// fuente escribe: nil o falso significa «no dicho».
type Columna struct {
	Nombre         string
	Tipo           string
	PK             bool
	Unica          bool
	Nulo           *bool
	Predeterminado *Predeterminado
}

// Predeterminado escrito en la fuente; Tipo es number, string, boolean o
// expression.
type Predeterminado struct {
	Valor string
	Tipo  string
}

// Indice escrito en la fuente; PK es la clave primaria compuesta.
type Indice struct {
	Nombre   string
	Columnas []string
	Unico    bool
	PK       bool
}

// Tabla de un esquema; ID es el identificador estable (tabla:<esquema>.<nombre>).
type Tabla struct {
	ID       string
	Esquema  string
	Nombre   string
	Columnas []Columna
	Indices  []Indice
}

// Extremo de una relación.
type Extremo struct {
	Tabla    string
	Columnas []string
}

// Relacion dirigida: el origen referencia al destino.
type Relacion struct {
	ID      string
	Tipo    TipoRelacion
	Origen  Extremo
	Destino Extremo
}

// EsClaveForanea indica si la relación es una clave foránea declarada. Solo
// lo son las físicas: una lógica no genera DDL ni migraciones salvo
// conversión explícita de la persona (RF-055, CA-055).
func (r Relacion) EsClaveForanea() bool { return r.Tipo == Fisica }

// Esquema es el conjunto de tablas y relaciones conocidas.
type Esquema struct {
	Tablas     []Tabla
	Relaciones []Relacion
}

func (e *Esquema) tabla(id string) (*Tabla, bool) {
	for i := range e.Tablas {
		if e.Tablas[i].ID == id {
			return &e.Tablas[i], true
		}
	}
	return nil, false
}

// --- Sugerencias -------------------------------------------------------

// Motivos de una sugerencia (códigos estables, data-model.md).
const (
	MotivoTablaID    = "nombre-tabla-id"    // <tabla>_id
	MotivoIDTabla    = "nombre-id-tabla"    // id_<tabla>
	MotivoSingularID = "nombre-singular-id" // <tabla en singular>_id
)

// Estado de una sugerencia.
type Estado string

// Estados.
const (
	Propuesta Estado = "propuesta"
	Aceptada  Estado = "aceptada"
	Rechazada Estado = "rechazada"
	Oculta    Estado = "oculta"
)

// Decision sobre una sugerencia (contrato DecidirSugerencia).
type Decision string

// Decisiones.
const (
	DecisionAceptar  Decision = "aceptar"
	DecisionRechazar Decision = "rechazar"
	DecisionOcultar  Decision = "ocultar"
)

// Sugerencia de relación con su motivo.
type Sugerencia struct {
	ID       string
	Relacion Relacion
	Motivo   string
	Estado   Estado
}

// Sugerir propone relaciones de una columna hacia la clave primaria de una
// sola columna de otra tabla, por convención de nombre y con tipos
// compatibles, si no existe ya una relación física o lógica entre ellas.
// decisiones asigna el estado guardado en el proyecto a cada sugerencia por
// su ID; las aceptadas ya son relaciones lógicas y no se devuelven. El
// resultado está ordenado por ID.
func Sugerir(e Esquema, decisiones map[string]Estado) []Sugerencia {
	existentes := map[string]bool{}
	for _, r := range e.Relaciones {
		if len(r.Origen.Columnas) == 1 {
			existentes[r.Origen.Tabla+"\x00"+r.Origen.Columnas[0]+"\x00"+r.Destino.Tabla] = true
		}
	}
	var out []Sugerencia
	for _, destino := range e.Tablas {
		clave, ok := clavePrimariaSimple(destino)
		if !ok {
			continue
		}
		nombres := map[string]string{
			strings.ToLower(destino.Nombre) + "_id": MotivoTablaID,
			"id_" + strings.ToLower(destino.Nombre): MotivoIDTabla,
		}
		for _, s := range singulares(strings.ToLower(destino.Nombre)) {
			if _, ok := nombres[s+"_id"]; !ok {
				nombres[s+"_id"] = MotivoSingularID
			}
		}
		for _, origen := range e.Tablas {
			for _, c := range origen.Columnas {
				motivo, ok := nombres[strings.ToLower(c.Nombre)]
				if !ok || (origen.ID == destino.ID && c.PK) || !TiposCompatibles(c.Tipo, clave.Tipo) ||
					existentes[origen.ID+"\x00"+c.Nombre+"\x00"+destino.ID] {
					continue
				}
				s := Sugerencia{
					ID: "sugerencia:" + origen.ID + "." + c.Nombre + "->" + destino.ID + "." + clave.Nombre,
					Relacion: Relacion{
						Tipo:    Sugerida,
						Origen:  Extremo{Tabla: origen.ID, Columnas: []string{c.Nombre}},
						Destino: Extremo{Tabla: destino.ID, Columnas: []string{clave.Nombre}},
					},
					Motivo: motivo,
					Estado: Propuesta,
				}
				s.Relacion.ID = s.ID
				if d, ok := decisiones[s.ID]; ok {
					if d == Aceptada {
						continue
					}
					s.Estado = d
				}
				out = append(out, s)
			}
		}
	}
	slices.SortFunc(out, func(a, b Sugerencia) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

func clavePrimariaSimple(t Tabla) (Columna, bool) {
	var pk []Columna
	for _, c := range t.Columnas {
		if c.PK {
			pk = append(pk, c)
		}
	}
	if len(pk) != 1 {
		return Columna{}, false
	}
	return pk[0], true
}

// singulares devuelve las formas singulares candidatas de un nombre en plural:
// sin «s» («clientes» → «cliente»), sin «es» («autores» → «autor») y con
// «ces» → «z» («luces» → «luz»). Sin plural reconocible no devuelve ninguna.
func singulares(n string) []string {
	var out []string
	if strings.HasSuffix(n, "s") && len(n) > 1 {
		out = append(out, n[:len(n)-1])
	}
	if strings.HasSuffix(n, "es") && len(n) > 3 {
		out = append(out, n[:len(n)-2])
	}
	if strings.HasSuffix(n, "ces") && len(n) > 4 {
		out = append(out, n[:len(n)-3]+"z")
	}
	return out
}

func estadoNoValido(e Estado) error {
	return validation.Nuevo(CodigoEstadoNoValido, map[string]string{"estado": string(e)})
}

// Aceptar convierte una sugerencia propuesta u oculta en relación lógica.
// No genera clave foránea ni migración (RF-055).
func Aceptar(s Sugerencia) (Relacion, error) {
	if s.Estado != Propuesta && s.Estado != Oculta {
		return Relacion{}, estadoNoValido(s.Estado)
	}
	r := s.Relacion
	r.Tipo = Logica
	r.ID = "logica:" + strings.TrimPrefix(s.ID, "sugerencia:")
	r.Origen.Columnas = slices.Clone(r.Origen.Columnas)
	r.Destino.Columnas = slices.Clone(r.Destino.Columnas)
	return r, nil
}

// Decidir aplica una decisión y devuelve la sugerencia con su nuevo estado.
func Decidir(s Sugerencia, d Decision) (Sugerencia, error) {
	switch d {
	case DecisionAceptar:
		if _, err := Aceptar(s); err != nil {
			return s, err
		}
		s.Estado = Aceptada
	case DecisionRechazar:
		s.Estado = Rechazada
	case DecisionOcultar:
		s.Estado = Oculta
	default:
		return s, validation.Nuevo(CodigoDecisionNoValida, nil)
	}
	return s, nil
}

var reArgs = regexp.MustCompile(`\s*\(.*\)\s*$`)

var sinonimos = map[string]string{
	"int": "integer", "int4": "integer", "serial": "integer",
	"int8": "bigint", "bigserial": "bigint",
	"int2":              "smallint",
	"bool":              "boolean",
	"character varying": "varchar", "text": "varchar", "string": "varchar",
	"character": "char",
}

// NormalizarTipo pasa a minúsculas, quita los argumentos de tamaño y
// resuelve sinónimos habituales.
func NormalizarTipo(t string) string {
	n := strings.ToLower(reArgs.ReplaceAllString(strings.TrimSpace(t), ""))
	if s, ok := sinonimos[n]; ok {
		return s
	}
	return n
}

// TiposCompatibles compara dos tipos normalizados; un tipo desconocido
// (vacío) es compatible con cualquiera.
func TiposCompatibles(a, b string) bool {
	na, nb := NormalizarTipo(a), NormalizarTipo(b)
	return na == "" || nb == "" || na == nb
}

// --- Exploración -------------------------------------------------------

// Direccion de una exploración: ascendente sigue cada relación del origen al
// destino (las tablas que referencia), descendente del destino al origen (las
// que la referencian) y ambas las dos.
type Direccion string

// Direcciones.
const (
	Ascendente  Direccion = "ascendente"
	Descendente Direccion = "descendente"
	Ambas       Direccion = "ambas"
)

// Exploracion desde una tabla (data-model.md). Tipos y Esquemas vacíos no
// filtran.
type Exploracion struct {
	Origen      string
	Profundidad int
	Direccion   Direccion
	Tipos       []TipoRelacion
	Esquemas    []string
}

// Nodo de una exploración con su nivel (0 es el origen).
type Nodo struct {
	ID    string
	Nivel int
}

// Resultado es la previsualización: tablas en orden de recorrido, sin
// duplicados, y las relaciones admitidas entre ellas, ordenadas por ID.
type Resultado struct {
	Tablas     []Nodo
	Relaciones []string
}

func exploracionNoValida(campo string) error {
	return validation.Nuevo(CodigoExploracionNoValida, map[string]string{"campo": campo})
}

func (x Exploracion) validar(e *Esquema) error {
	switch {
	case x.Profundidad > MaxProfundidad:
		return validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "profundidad", "maximo": strconv.Itoa(MaxProfundidad)})
	case x.Profundidad < 1:
		return exploracionNoValida("profundidad")
	case x.Direccion != Ascendente && x.Direccion != Descendente && x.Direccion != Ambas:
		return exploracionNoValida("direccion")
	}
	for _, t := range x.Tipos {
		if t != Fisica && t != Logica && t != Sugerida {
			return exploracionNoValida("tipos")
		}
	}
	if _, ok := e.tabla(x.Origen); !ok {
		return validation.Nuevo(CodigoOrigenDesconocido, nil)
	}
	return nil
}

// Explorar recorre en anchura desde el origen con un conjunto de visitados,
// de modo que un ciclo no repite tablas. Es una previsualización: no cambia
// el esquema ni ninguna vista (CA-055c).
func Explorar(e Esquema, x Exploracion) (Resultado, error) {
	if err := x.validar(&e); err != nil {
		return Resultado{}, err
	}
	admitida := func(r Relacion) bool { return len(x.Tipos) == 0 || slices.Contains(x.Tipos, r.Tipo) }
	enEsquema := map[string]bool{}
	for _, t := range e.Tablas {
		enEsquema[t.ID] = len(x.Esquemas) == 0 || slices.Contains(x.Esquemas, t.Esquema)
	}
	vecinos := map[string][]string{}
	for _, r := range e.Relaciones {
		if !admitida(r) {
			continue
		}
		if x.Direccion != Descendente {
			vecinos[r.Origen.Tabla] = append(vecinos[r.Origen.Tabla], r.Destino.Tabla)
		}
		if x.Direccion != Ascendente {
			vecinos[r.Destino.Tabla] = append(vecinos[r.Destino.Tabla], r.Origen.Tabla)
		}
	}
	visitados := map[string]bool{x.Origen: true}
	res := Resultado{Tablas: []Nodo{{ID: x.Origen}}}
	frontera := []string{x.Origen}
	for nivel := 1; nivel <= x.Profundidad && len(frontera) > 0; nivel++ {
		var siguiente []string
		for _, id := range frontera {
			vs := slices.Clone(vecinos[id])
			slices.Sort(vs)
			for _, v := range slices.Compact(vs) {
				if visitados[v] || !enEsquema[v] {
					continue
				}
				visitados[v] = true
				siguiente = append(siguiente, v)
			}
		}
		slices.Sort(siguiente)
		for _, v := range siguiente {
			res.Tablas = append(res.Tablas, Nodo{ID: v, Nivel: nivel})
		}
		frontera = siguiente
	}
	for _, r := range e.Relaciones {
		if admitida(r) && visitados[r.Origen.Tabla] && visitados[r.Destino.Tabla] {
			res.Relaciones = append(res.Relaciones, r.ID)
		}
	}
	slices.Sort(res.Relaciones)
	res.Relaciones = slices.Compact(res.Relaciones)
	return res, nil
}

// Incorporar añade a la vista las tablas del resultado que no tiene, en el
// orden del recorrido, sin duplicar ninguna (RF-055a). Devuelve una vista
// nueva.
func Incorporar(vista []string, r Resultado) []string {
	out := slices.Clone(vista)
	esta := map[string]bool{}
	for _, id := range out {
		esta[id] = true
	}
	for _, n := range r.Tablas {
		if !esta[n.ID] {
			esta[n.ID] = true
			out = append(out, n.ID)
		}
	}
	return out
}
