// Package dbml es el adaptador de DBML y entidad-relación de 006: convierte
// la salida de @dbml/core (ejecutado en el anfitrión JS de 003) en un modelo
// semántico propio, compartido con 011, 014 y 015, produce la escena de 003 e
// implementa la interfaz Lenguaje de 004. No depende de Wails.
package dbml

import (
	"slices"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Códigos de diagnóstico de 006 (prefijo DBML-, contracts/servicios.md).
// Llevan como parámetro codigoDbml el código numérico de @dbml/core.
const (
	// CodigoSintaxis: error léxico o sintáctico (códigos 1000 a 1999).
	CodigoSintaxis = "DBML-SINTAXIS"
	// CodigoLlaveSinCerrar: falta la llave de cierre de un bloque; tiene
	// corrección determinista.
	CodigoLlaveSinCerrar = "DBML-LLAVE-SIN-CERRAR"
	// CodigoValidacion: elemento mal formado o duplicado (3000 a 3999).
	CodigoValidacion = "DBML-VALIDACION"
	// CodigoReferenciaDesconocida: referencia a una tabla, columna o
	// enumeración que no existe (4000 a 4999).
	CodigoReferenciaDesconocida = "DBML-REFERENCIA-DESCONOCIDA"
	// CodigoSemantica: incoherencia del modelo, como referencias repetidas
	// o circulares (5000 en adelante y códigos desconocidos).
	CodigoSemantica = "DBML-SEMANTICA"
)

// Topes del analizador (VAL-003, R-001). El de elementos es el de D-003-1 y
// cuenta todo lo que llega a la escena.
const (
	MaxTablas          = 5000
	MaxColumnas        = 100000
	MaxElementosModelo = diagrams.MaxElementos
	maxSalida          = 64 << 20
	esquemaPorDefecto  = "public"
)

// TipoRelacion distingue relaciones físicas, lógicas y sugeridas (RF-055).
type TipoRelacion string

// Tipos de relación.
const (
	Fisica   TipoRelacion = "fisica"
	Logica   TipoRelacion = "logica"
	Sugerida TipoRelacion = "sugerida"
)

// Modelo semántico de una revisión DBML (data-model.md).
type Modelo struct {
	Esquemas      []string
	Tablas        []Tabla
	Relaciones    []Relacion
	Enumeraciones []Enumeracion
	Grupos        []Grupo
	Notas         []Nota
}

// Tabla del modelo; ID = tabla:<esquema>.<nombre>.
type Tabla struct {
	ID        diagrams.ID
	Esquema   string
	Nombre    string
	Alias     string
	Color     string
	Columnas  []Columna
	Indices   []Indice
	Nota      *string
	RangoNota *diagrams.Rango
	Rango     diagrams.Rango
}

// Predeterminado de una columna: el valor y su tipo en @dbml/core (number,
// string, boolean o expression).
type Predeterminado struct {
	Valor string
	Tipo  string
}

// Columna de una tabla.
type Columna struct {
	ID      diagrams.ID
	Nombre  string
	Tipo    string
	Nulable bool
	// NuloEscrito: la fuente escribe «null» o «not null».
	NuloEscrito    bool
	PK             bool
	Unica          bool
	Incremento     bool
	Predeterminado *Predeterminado
	Nota           *string
	// Enumeracion es el identificador de la enumeración que usa, o vacío.
	Enumeracion diagrams.ID
	Rango       diagrams.Rango
}

// Indice de una tabla.
type Indice struct {
	Nombre   string
	Columnas []string
	Unico    bool
	PK       bool
	Rango    *diagrams.Rango
}

// Extremo de una relación.
type Extremo struct {
	Tabla    diagrams.ID
	Columnas []string
	// Rango del extremo en la fuente; nil en relaciones lógicas y sugeridas.
	Rango *diagrams.Rango
}

// Relacion entre tablas. Las lógicas y sugeridas no tienen rango: viven en
// el proyecto.
type Relacion struct {
	ID           diagrams.ID
	Nombre       string
	Tipo         TipoRelacion
	Origen       Extremo
	Destino      Extremo
	Cardinalidad string
	Rango        *diagrams.Rango
}

// ValorEnum es un valor de una enumeración.
type ValorEnum struct {
	ID     diagrams.ID
	Nombre string
	Nota   *string
	Rango  diagrams.Rango
}

// Enumeracion (PAR-034).
type Enumeracion struct {
	ID      diagrams.ID
	Esquema string
	Nombre  string
	Nota    *string
	Valores []ValorEnum
	Rango   diagrams.Rango
}

// Grupo de tablas (PAR-033).
type Grupo struct {
	ID      diagrams.ID
	Esquema string
	Nombre  string
	Color   string
	Nota    *string
	Tablas  []diagrams.ID
	Rango   diagrams.Rango
}

// Nota adhesiva de la fuente (PAR-035).
type Nota struct {
	ID        diagrams.ID
	Nombre    string
	Contenido string
	Rango     diagrams.Rango
}

// Tabla devuelve la tabla con ese identificador.
func (m *Modelo) Tabla(id diagrams.ID) (*Tabla, bool) {
	for i := range m.Tablas {
		if m.Tablas[i].ID == id {
			return &m.Tablas[i], true
		}
	}
	return nil, false
}

// Elementos cuenta lo que el modelo lleva a la escena: tablas, columnas,
// enumeraciones y sus valores, grupos, notas, relaciones y usos de
// enumeraciones.
func (m *Modelo) Elementos() int {
	n := len(m.Tablas) + len(m.Enumeraciones) + len(m.Grupos) + len(m.Notas) + len(m.Relaciones)
	for _, t := range m.Tablas {
		n += len(t.Columnas)
		for _, c := range t.Columnas {
			if c.Enumeracion != "" {
				n++
			}
		}
	}
	for _, e := range m.Enumeraciones {
		n += len(e.Valores)
	}
	return n
}

// --- Salida del paquete JS (motores/js/entradas/dbml.js) -------------------

type rangoJS []int

type salidaJS struct {
	Tablas        []tablaJS       `json:"tablas"`
	Relaciones    []relacionJS    `json:"relaciones"`
	Enumeraciones []enumJS        `json:"enumeraciones"`
	Grupos        []grupoJS       `json:"grupos"`
	Notas         []notaJS        `json:"notas"`
	Diagnosticos  []diagnosticoJS `json:"diagnosticos"`
}

type tablaJS struct {
	Esquema   *string     `json:"esquema"`
	Nombre    string      `json:"nombre"`
	Alias     *string     `json:"alias"`
	Nota      *string     `json:"nota"`
	RangoNota rangoJS     `json:"rangoNota"`
	Color     *string     `json:"color"`
	Columnas  []columnaJS `json:"columnas"`
	Indices   []indiceJS  `json:"indices"`
	Rango     rangoJS     `json:"rango"`
}

type refJS struct {
	Esquema *string `json:"esquema"`
	Nombre  string  `json:"nombre"`
}

type columnaJS struct {
	Nombre         string            `json:"nombre"`
	Tipo           string            `json:"tipo"`
	TipoEsquema    *string           `json:"tipoEsquema"`
	PK             bool              `json:"pk"`
	NoNulo         bool              `json:"noNulo"`
	NuloEscrito    bool              `json:"nuloEscrito"`
	Unica          bool              `json:"unica"`
	Incremento     bool              `json:"incremento"`
	Predeterminado *predeterminadoJS `json:"predeterminado"`
	Nota           *string           `json:"nota"`
	Enumeracion    *refJS            `json:"enumeracion"`
	Rango          rangoJS           `json:"rango"`
}

type predeterminadoJS struct {
	Valor *string `json:"valor"`
	Tipo  string  `json:"tipo"`
}

type indiceJS struct {
	Nombre   *string  `json:"nombre"`
	Columnas []string `json:"columnas"`
	Unico    bool     `json:"unico"`
	PK       bool     `json:"pk"`
	Rango    rangoJS  `json:"rango"`
}

type extremoJS struct {
	Esquema  *string  `json:"esquema"`
	Tabla    string   `json:"tabla"`
	Columnas []string `json:"columnas"`
	Relacion string   `json:"relacion"`
	Rango    rangoJS  `json:"rango"`
}

type relacionJS struct {
	Nombre   *string     `json:"nombre"`
	Extremos []extremoJS `json:"extremos"`
	Rango    rangoJS     `json:"rango"`
}

type valorJS struct {
	Nombre string  `json:"nombre"`
	Nota   *string `json:"nota"`
	Rango  rangoJS `json:"rango"`
}

type enumJS struct {
	Esquema *string   `json:"esquema"`
	Nombre  string    `json:"nombre"`
	Nota    *string   `json:"nota"`
	Valores []valorJS `json:"valores"`
	Rango   rangoJS   `json:"rango"`
}

type grupoJS struct {
	Esquema *string `json:"esquema"`
	Nombre  string  `json:"nombre"`
	Color   *string `json:"color"`
	Nota    *string `json:"nota"`
	Tablas  []refJS `json:"tablas"`
	Rango   rangoJS `json:"rango"`
}

type notaJS struct {
	Nombre    *string `json:"nombre"`
	Contenido string  `json:"contenido"`
	Rango     rangoJS `json:"rango"`
}

type diagnosticoJS struct {
	Codigo   int     `json:"codigo"`
	Variante string  `json:"variante"`
	Rango    rangoJS `json:"rango"`
}

func salidaNoValida() error {
	return validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "salida-no-valida"})
}

func topeSuperado(campo string, maximo int) error {
	return validation.Nuevo(diagrams.CodigoTopeSuperado, map[string]string{"campo": campo, "maximo": strconv.Itoa(maximo)})
}

// conversor acumula el estado de una conversión.
type conversor struct {
	longitud int
	err      error
	ids      map[diagrams.ID]bool
}

func (c *conversor) fallar() {
	if c.err == nil {
		c.err = salidaNoValida()
	}
}

func (c *conversor) rango(r rangoJS) diagrams.Rango {
	if len(r) != 2 || r[0] < 0 || r[1] < r[0] || r[1] > c.longitud {
		c.fallar()
		return diagrams.Rango{}
	}
	return diagrams.Rango{Desde: r[0], Hasta: r[1]}
}

func (c *conversor) rangoOpcional(r rangoJS) *diagrams.Rango {
	if r == nil {
		return nil
	}
	x := c.rango(r)
	return &x
}

func (c *conversor) nombre(n string) string {
	if n == "" {
		c.fallar()
	}
	return n
}

// unico registra un identificador y falla si se repite.
func (c *conversor) unico(id diagrams.ID) diagrams.ID {
	if c.ids[id] || !id.Valido() {
		c.fallar()
	}
	c.ids[id] = true
	return id
}

func esquema(e *string) string {
	if e == nil || *e == "" {
		return esquemaPorDefecto
	}
	return *e
}

func cadena(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// Convertir valida la salida JSON del paquete DBML sobre la fuente analizada
// y la convierte al modelo. Si la fuente no compila devuelve nil y los
// diagnósticos. Una salida mal formada o fuera de los topes devuelve un error
// estable (REN-MOTOR-FALLO con motivo salida-no-valida, o REN-TOPE-SUPERADO).
func Convertir(datos []byte, fuente string) (*Modelo, []diagrams.Diagnostico, error) {
	var s salidaJS
	if err := validation.DecodificarEstricto(datos, &s, maxSalida); err != nil {
		return nil, nil, salidaNoValida()
	}
	if s.Tablas == nil || s.Relaciones == nil || s.Enumeraciones == nil || s.Grupos == nil || s.Notas == nil || s.Diagnosticos == nil {
		return nil, nil, salidaNoValida()
	}
	c := &conversor{longitud: text.LongitudUTF16(fuente), ids: map[diagrams.ID]bool{}}
	if len(s.Diagnosticos) > 0 {
		diags := c.diagnosticos(s.Diagnosticos)
		if c.err != nil {
			return nil, nil, c.err
		}
		return nil, diags, nil
	}
	if len(s.Tablas) > MaxTablas {
		return nil, nil, topeSuperado("tablas", MaxTablas)
	}
	columnas := 0
	for _, t := range s.Tablas {
		columnas += len(t.Columnas)
	}
	if columnas > MaxColumnas {
		return nil, nil, topeSuperado("columnas", MaxColumnas)
	}
	m := c.modelo(&s)
	if c.err != nil {
		return nil, nil, c.err
	}
	if m.Elementos() > MaxElementosModelo {
		return nil, nil, topeSuperado("elementos", MaxElementosModelo)
	}
	return m, []diagrams.Diagnostico{}, nil
}

func (c *conversor) diagnosticos(ds []diagnosticoJS) []diagrams.Diagnostico {
	out := make([]diagrams.Diagnostico, 0, len(ds))
	for _, d := range ds {
		r := c.rango(d.Rango)
		codigo, clase := clasificar(d.Codigo, d.Variante)
		out = append(out, diagrams.Diagnostico{
			Codigo: codigo, Gravedad: diagrams.Error, Clase: clase, Rango: &r,
			Parametros: map[string]string{"codigoDbml": strconv.Itoa(d.Codigo)},
		})
	}
	return out
}

// clasificar asigna el código estable y la clase a un código de @dbml/core.
func clasificar(codigo int, variante string) (string, diagrams.Clase) {
	switch {
	case variante == "llave":
		return CodigoLlaveSinCerrar, diagrams.Sintaxis
	case codigo >= 1000 && codigo < 2000:
		return CodigoSintaxis, diagrams.Sintaxis
	case codigo >= 3000 && codigo < 4000:
		return CodigoValidacion, diagrams.Semantica
	case codigo >= 4000 && codigo < 5000:
		return CodigoReferenciaDesconocida, diagrams.Semantica
	default:
		return CodigoSemantica, diagrams.Semantica
	}
}

func (c *conversor) modelo(s *salidaJS) *Modelo {
	m := &Modelo{}
	esquemas := map[string]bool{}
	for _, e := range s.Enumeraciones {
		m.Enumeraciones = append(m.Enumeraciones, c.enumeracion(e))
		esquemas[esquema(e.Esquema)] = true
	}
	for _, t := range s.Tablas {
		m.Tablas = append(m.Tablas, c.tabla(t))
		esquemas[esquema(t.Esquema)] = true
	}
	for _, r := range s.Relaciones {
		m.Relaciones = append(m.Relaciones, c.relacion(m, r))
	}
	for _, g := range s.Grupos {
		m.Grupos = append(m.Grupos, c.grupo(m, g))
		esquemas[esquema(g.Esquema)] = true
	}
	for i, n := range s.Notas {
		nombre := cadena(n.Nombre)
		if nombre == "" {
			nombre = "nota" + strconv.Itoa(i+1)
		}
		m.Notas = append(m.Notas, Nota{ID: c.unico(diagrams.ID("nota:" + codificar(nombre))), Nombre: nombre, Contenido: n.Contenido, Rango: c.rango(n.Rango)})
	}
	for e := range esquemas {
		m.Esquemas = append(m.Esquemas, e)
	}
	slices.Sort(m.Esquemas)
	return m
}

func (c *conversor) enumeracion(e enumJS) Enumeracion {
	esq := esquema(e.Esquema)
	nombre := c.nombre(e.Nombre)
	id := c.unico(IDEnumeracion(esq, nombre))
	out := Enumeracion{ID: id, Esquema: esq, Nombre: nombre, Nota: e.Nota, Rango: c.rango(e.Rango)}
	for _, v := range e.Valores {
		vn := c.nombre(v.Nombre)
		out.Valores = append(out.Valores, ValorEnum{ID: c.unico(componer("valor", esq, nombre, vn)), Nombre: vn, Nota: v.Nota, Rango: c.rango(v.Rango)})
	}
	return out
}

func (c *conversor) tabla(t tablaJS) Tabla {
	esq := esquema(t.Esquema)
	nombre := c.nombre(t.Nombre)
	out := Tabla{
		ID: c.unico(IDTabla(esq, nombre)), Esquema: esq, Nombre: nombre, Alias: cadena(t.Alias), Color: cadena(t.Color),
		Nota: t.Nota, RangoNota: c.rangoOpcional(t.RangoNota), Rango: c.rango(t.Rango),
	}
	pkIndice := map[string]bool{}
	for _, i := range t.Indices {
		out.Indices = append(out.Indices, Indice{Nombre: cadena(i.Nombre), Columnas: slices.Clone(i.Columnas), Unico: i.Unico, PK: i.PK, Rango: c.rangoOpcional(i.Rango)})
		if i.PK {
			for _, n := range i.Columnas {
				pkIndice[n] = true
			}
		}
	}
	for _, k := range t.Columnas {
		cn := c.nombre(k.Nombre)
		pk := k.PK || pkIndice[cn]
		col := Columna{
			ID: c.unico(IDColumna(esq, nombre, cn)), Nombre: cn, Tipo: k.Tipo, PK: pk, Nulable: !k.NoNulo && !pk, NuloEscrito: k.NuloEscrito,
			Unica: k.Unica, Incremento: k.Incremento, Nota: k.Nota, Rango: c.rango(k.Rango),
		}
		if k.Predeterminado != nil {
			col.Predeterminado = &Predeterminado{Valor: cadena(k.Predeterminado.Valor), Tipo: k.Predeterminado.Tipo}
		}
		if k.Enumeracion != nil {
			col.Enumeracion = IDEnumeracion(esquema(k.Enumeracion.Esquema), k.Enumeracion.Nombre)
			if !c.ids[col.Enumeracion] {
				c.fallar()
			}
		}
		out.Columnas = append(out.Columnas, col)
	}
	return out
}

func (c *conversor) extremo(m *Modelo, e extremoJS) Extremo {
	id := IDTabla(esquema(e.Esquema), e.Tabla)
	t, ok := m.Tabla(id)
	if !ok || len(e.Columnas) == 0 {
		c.fallar()
		return Extremo{Tabla: id}
	}
	for _, n := range e.Columnas {
		if !slices.ContainsFunc(t.Columnas, func(k Columna) bool { return k.Nombre == n }) {
			c.fallar()
		}
	}
	if e.Relacion != "1" && e.Relacion != "*" {
		c.fallar()
	}
	return Extremo{Tabla: id, Columnas: slices.Clone(e.Columnas), Rango: c.rangoOpcional(e.Rango)}
}

func (c *conversor) relacion(m *Modelo, r relacionJS) Relacion {
	if len(r.Extremos) != 2 {
		c.fallar()
		return Relacion{}
	}
	a, b := r.Extremos[0], r.Extremos[1]
	// El extremo «muchos» es el origen (PAR-001).
	if a.Relacion == "1" && b.Relacion == "*" {
		a, b = b, a
	}
	card := map[[2]string]string{{"*", "1"}: "N:1", {"1", "1"}: "1:1", {"*", "*"}: "N:M"}[[2]string{a.Relacion, b.Relacion}]
	out := Relacion{Nombre: cadena(r.Nombre), Tipo: Fisica, Origen: c.extremo(m, a), Destino: c.extremo(m, b), Cardinalidad: card, Rango: c.rangoOpcional(r.Rango)}
	out.ID = c.idRelacion(out.Origen, out.Destino)
	return out
}

// idRelacion compone relacion:<origen>-><destino> y añade ~n si se repite.
func (c *conversor) idRelacion(o, d Extremo) diagrams.ID {
	base := IDRelacion(o, d)
	id := base
	for n := 2; c.ids[id]; n++ {
		id = acotar(string(base) + "~" + strconv.Itoa(n))
	}
	return c.unico(id)
}

func (c *conversor) grupo(m *Modelo, g grupoJS) Grupo {
	esq := esquema(g.Esquema)
	nombre := c.nombre(g.Nombre)
	out := Grupo{ID: c.unico(componer("grupo", esq, nombre)), Esquema: esq, Nombre: nombre, Color: cadena(g.Color), Nota: g.Nota, Rango: c.rango(g.Rango)}
	for _, t := range g.Tablas {
		id := IDTabla(esquema(t.Esquema), t.Nombre)
		if _, ok := m.Tabla(id); !ok {
			c.fallar()
		}
		out.Tablas = append(out.Tablas, id)
	}
	return out
}
