// Package reverse convierte el catálogo leído por 013 en el modelo de 006
// (014, research.md R-001): selección jerárquica con dependencias y
// exclusiones, perfiles de importación sin credenciales, linaje sin texto de
// expresiones, comparación con la importación anterior sobre
// internal/schema/diff y emisión DBML. Solo trabaja con metadatos ya leídos:
// no abre conexiones ni ejecuta SQL (la lectura es de internal/connectors).
// No depende de Wails.
package reverse

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"diagramas/internal/connectors"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

// Códigos de error estables (contracts/servicios.md).
const (
	CodigoSeleccionVacia        = "RI-SELECCION-VACIA"
	CodigoPerfilNoValido        = "RI-PERFIL-NO-VALIDO"
	CodigoFuenteNoValida        = "RI-FUENTE-NO-VALIDA"
	CodigoDiferenciaDesconocida = "RI-DIFERENCIA-DESCONOCIDA"
)

// Categoria de objeto del catálogo (RF-056). Columnas, claves, índices y
// relaciones son partes de tablas y vistas.
type Categoria string

// Categorías.
const (
	CategoriaTabla              Categoria = "tabla"
	CategoriaVista              Categoria = "vista"
	CategoriaVistaMaterializada Categoria = "vista-materializada"
	CategoriaProcedimiento      Categoria = "procedimiento"
	CategoriaFuncion            Categoria = "funcion"
	CategoriaTrigger            Categoria = "trigger"
	CategoriaSecuencia          Categoria = "secuencia"
)

// Categorias devuelve las categorías en orden de presentación.
func Categorias() []Categoria {
	return []Categoria{CategoriaTabla, CategoriaVista, CategoriaVistaMaterializada, CategoriaProcedimiento,
		CategoriaFuncion, CategoriaTrigger, CategoriaSecuencia}
}

func categoriaValida(c Categoria) bool { return slices.Contains(Categorias(), c) }

// conColumnas indica las categorías cuyas columnas forman parte del modelo.
func conColumnas(c Categoria) bool {
	return c == CategoriaTabla || c == CategoriaVista || c == CategoriaVistaMaterializada
}

// Columna de una tabla o vista.
type Columna struct {
	Nombre         string  `json:"nombre"`
	Tipo           string  `json:"tipo"`
	Nula           bool    `json:"nula,omitempty"`
	Predeterminado *string `json:"predeterminado,omitempty"`
}

// Foranea es una clave foránea.
type Foranea struct {
	Nombre          string   `json:"nombre,omitempty"`
	Columnas        []string `json:"columnas"`
	EsquemaReferido string   `json:"esquemaReferido"`
	TablaReferida   string   `json:"tablaReferida"`
	Referidas       []string `json:"referidas"`
	AlBorrar        string   `json:"alBorrar,omitempty"`
	AlActualizar    string   `json:"alActualizar,omitempty"`
}

// Destino devuelve el identificador de la tabla referida.
func (f Foranea) Destino() string {
	return IDObjeto(CategoriaTabla, f.EsquemaReferido, f.TablaReferida)
}

// Indice de una tabla. Una columna vacía es una expresión.
type Indice struct {
	Nombre   string   `json:"nombre"`
	Unico    bool     `json:"unico,omitempty"`
	Columnas []string `json:"columnas"`
}

// Objeto del catálogo o del modelo importado. Nunca contiene el texto de su
// definición: solo su huella, para detectar cambios (RF-058).
type Objeto struct {
	ID               string     `json:"id,omitempty"`
	Categoria        Categoria  `json:"categoria"`
	Esquema          string     `json:"esquema"`
	Nombre           string     `json:"nombre"`
	Columnas         []Columna  `json:"columnas,omitempty"`
	Clave            []string   `json:"clave,omitempty"`
	Unicas           [][]string `json:"unicas,omitempty"`
	Foraneas         []Foranea  `json:"foraneas,omitempty"`
	Indices          []Indice   `json:"indices,omitempty"`
	Tabla            string     `json:"tabla,omitempty"`
	HuellaDefinicion string     `json:"huellaDefinicion,omitempty"`
}

// Dependencia entre objetos del catálogo: Origen depende de Destino.
type Dependencia struct {
	Origen  string `json:"origen"`
	Destino string `json:"destino"`
}

// Fuente es el catálogo de una lectura en la forma que usa 014.
//   - Definiciones: texto de vistas y rutinas por ID. Solo vive en memoria
//     durante la lectura; la importación lo descarta salvo permiso.
//   - Admitidas: categorías que el conector sabe leer; vacío son todas.
//   - NoLeidas: partes no leídas, como en diff.Cobertura.
type Fuente struct {
	Motor        string            `json:"motor"`
	Objetos      []Objeto          `json:"objetos"`
	Dependencias []Dependencia     `json:"dependencias,omitempty"`
	Definiciones map[string]string `json:"definiciones,omitempty"`
	Admitidas    []Categoria       `json:"admitidas,omitempty"`
	NoLeidas     []string          `json:"noLeidas,omitempty"`
}

const maxFuente = 64 << 20

// IDObjeto devuelve <categoria>:<esquema>.<nombre> con la codificación de
// los identificadores de 006, de modo que las tablas importadas tienen el
// mismo ID que en el modelo DBML.
func IDObjeto(c Categoria, esquema, nombre string) string {
	return string(c) + strings.TrimPrefix(string(dbml.IDTabla(esquema, nombre)), "tabla")
}

// IDColumna devuelve el identificador de 006 de una columna.
func IDColumna(esquema, objeto, columna string) string {
	return string(dbml.IDColumna(esquema, objeto, columna))
}

// LeerFuente lee una fuente JSON (corpus y pruebas) y la normaliza.
func LeerFuente(datos []byte) (Fuente, error) {
	var f Fuente
	if err := validation.DecodificarEstricto(datos, &f, maxFuente); err != nil {
		return Fuente{}, validation.Nuevo(CodigoFuenteNoValida, nil)
	}
	for _, o := range f.Objetos {
		if !categoriaValida(o.Categoria) || o.Nombre == "" {
			return Fuente{}, validation.Nuevo(CodigoFuenteNoValida, map[string]string{"campo": "objetos"})
		}
	}
	f.Normalizar()
	return f, nil
}

// Normalizar calcula los identificadores y ordena los objetos.
func (f *Fuente) Normalizar() {
	for i := range f.Objetos {
		o := &f.Objetos[i]
		o.ID = IDObjeto(o.Categoria, o.Esquema, o.Nombre)
	}
	slices.SortFunc(f.Objetos, func(a, b Objeto) int { return cmp.Compare(a.ID, b.ID) })
}

func (f Fuente) admitida(c Categoria) bool {
	return len(f.Admitidas) == 0 || slices.Contains(f.Admitidas, c)
}

func (f Fuente) noLeida(parte string) bool { return slices.Contains(f.NoLeidas, parte) }

// Ampliacion son los metadatos que el conector de 013 aún no entrega
// (rutinas, triggers, secuencias, vistas materializadas, dependencias y
// definiciones). Vacía, solo se admiten tablas y vistas.
type Ampliacion struct {
	Admitidas      []Categoria
	Objetos        []Objeto
	Materializadas []string
	Dependencias   []Dependencia
	Definiciones   map[string]string
	NoLeidas       []string
}

// DesdeCatalogo convierte el Catalogo de 013 en una Fuente. Con la
// ampliación de 013 (Catalogo.Ampliado) se importan además rutinas,
// triggers, secuencias, vistas materializadas, dependencias y definiciones;
// una parte `no-soportado` deja la categoría como no admitida y nunca
// produce bajas, y un tope o un permiso la deja como no leída. Un tope de
// VAL-003 deja sin cobertura las categorías afectadas. La Ampliacion
// explícita sigue sirviendo a catálogos de pruebas sin ampliación.
func DesdeCatalogo(c connectors.Catalogo, a Ampliacion) Fuente {
	f := Fuente{Motor: string(c.Motor), Admitidas: a.Admitidas, Dependencias: slices.Clone(a.Dependencias),
		Definiciones: maps.Clone(a.Definiciones), NoLeidas: slices.Clone(a.NoLeidas)}
	if f.Definiciones == nil {
		f.Definiciones = map[string]string{}
	}
	if len(f.Admitidas) == 0 {
		f.Admitidas = admitidasDe(c)
	}
	for _, o := range c.Objetos {
		cat := CategoriaTabla
		if o.Tipo == connectors.TipoVista {
			cat = CategoriaVista
			if o.Materializada || slices.Contains(a.Materializadas, IDObjeto(CategoriaVista, o.Esquema, o.Nombre)) {
				cat = CategoriaVistaMaterializada
			}
		}
		n := Objeto{Categoria: cat, Esquema: o.Esquema, Nombre: o.Nombre}
		for _, col := range o.Columnas {
			n.Columnas = append(n.Columnas, Columna{Nombre: col.Nombre, Tipo: col.Tipo, Nula: col.Nula, Predeterminado: col.Predefinido})
		}
		for _, r := range o.Restricciones {
			switch r.Tipo {
			case connectors.RestriccionPrimaria:
				n.Clave = slices.Clone(r.Columnas)
			case connectors.RestriccionUnica:
				n.Unicas = append(n.Unicas, slices.Clone(r.Columnas))
			case connectors.RestriccionForanea:
				n.Foraneas = append(n.Foraneas, Foranea{Nombre: r.Nombre, Columnas: slices.Clone(r.Columnas),
					EsquemaReferido: r.EsquemaReferido, TablaReferida: r.TablaReferida, Referidas: slices.Clone(r.ColumnasReferidas),
					AlBorrar: r.AlBorrar, AlActualizar: r.AlActualizar})
			}
		}
		for _, ix := range o.Indices {
			n.Indices = append(n.Indices, Indice{Nombre: ix.Nombre, Unico: ix.Unico, Columnas: slices.Clone(ix.Columnas)})
		}
		f.Objetos = append(f.Objetos, n)
		if o.Definicion != "" {
			f.Definiciones[IDObjeto(cat, o.Esquema, o.Nombre)] = o.Definicion
		}
	}
	f.Objetos = append(f.Objetos, a.Objetos...)
	f.ampliar(c)
	for _, p := range c.PartesNoLeidas {
		f.NoLeidas = append(f.NoLeidas, partesDeCatalogo(p)...)
	}
	slices.Sort(f.NoLeidas)
	f.NoLeidas = slices.Compact(f.NoLeidas)
	f.Normalizar()
	f.derivarDependencias()
	if len(f.Definiciones) == 0 {
		f.Definiciones = nil
	}
	return f
}

// categoriaDeParte devuelve las categorías de objeto que cubre una parte de
// la ampliación de 013.
func categoriaDeParte(parte string) []Categoria {
	switch parte {
	case connectors.ParteRutinas:
		return []Categoria{CategoriaProcedimiento, CategoriaFuncion}
	case connectors.ParteTriggers:
		return []Categoria{CategoriaTrigger}
	case connectors.ParteSecuencias:
		return []Categoria{CategoriaSecuencia}
	case connectors.ParteMaterializadas:
		return []Categoria{CategoriaVistaMaterializada}
	}
	return nil
}

// admitidasDe devuelve las categorías que el conector sabe leer: tablas y
// vistas siempre y, con la ampliación, las que no figuran como no soportadas.
func admitidasDe(c connectors.Catalogo) []Categoria {
	if !c.Ampliado {
		return []Categoria{CategoriaTabla, CategoriaVista}
	}
	no := map[Categoria]bool{}
	for _, p := range c.PartesNoLeidas {
		if p.Motivo == connectors.MotivoNoSoportado {
			for _, cat := range categoriaDeParte(p.Parte) {
				no[cat] = true
			}
		}
	}
	var r []Categoria
	for _, cat := range Categorias() {
		if !no[cat] {
			r = append(r, cat)
		}
	}
	return r
}

// ampliar incorpora rutinas, triggers, secuencias y dependencias.
func (f *Fuente) ampliar(c connectors.Catalogo) {
	pasos := map[string]int{}
	for _, t := range c.Triggers {
		pasos[t.Esquema+"\x00"+t.Nombre]++
	}
	for _, r := range c.Rutinas {
		cat := CategoriaProcedimiento
		if r.Funcion {
			cat = CategoriaFuncion
		}
		f.Objetos = append(f.Objetos, Objeto{Categoria: cat, Esquema: r.Esquema, Nombre: r.Nombre})
		if r.Definicion != "" {
			f.Definiciones[IDObjeto(cat, r.Esquema, r.Nombre)] = r.Definicion
		}
	}
	// Una tabla o vista a la que pertenece un trigger: se prefiere la tabla.
	destino := func(esquema, nombre string) string {
		for _, cat := range []Categoria{CategoriaTabla, CategoriaVista, CategoriaVistaMaterializada} {
			id := IDObjeto(cat, esquema, nombre)
			if slices.ContainsFunc(f.Objetos, func(o Objeto) bool {
				return o.ID == id || o.Categoria == cat && o.Esquema == esquema && o.Nombre == nombre
			}) {
				return IDObjeto(cat, esquema, nombre)
			}
		}
		return IDObjeto(CategoriaTabla, esquema, nombre)
	}
	for _, t := range c.Triggers {
		nombre := t.Nombre
		if pasos[t.Esquema+"\x00"+t.Nombre] > 1 {
			nombre = t.Tabla + "." + t.Nombre
		}
		f.Objetos = append(f.Objetos, Objeto{Categoria: CategoriaTrigger, Esquema: t.Esquema, Nombre: nombre, Tabla: destino(t.Esquema, t.Tabla)})
		if t.Definicion != "" {
			f.Definiciones[IDObjeto(CategoriaTrigger, t.Esquema, nombre)] = t.Definicion
		}
	}
	for _, s := range c.Secuencias {
		f.Objetos = append(f.Objetos, Objeto{Categoria: CategoriaSecuencia, Esquema: s.Esquema, Nombre: s.Nombre})
	}
	// Las dependencias se resuelven contra los objetos ya convertidos.
	resolver := func(r connectors.Referencia) string {
		var cats []Categoria
		switch r.Categoria {
		case connectors.RefVista:
			cats = []Categoria{CategoriaVista, CategoriaVistaMaterializada}
		case connectors.RefRutina:
			cats = []Categoria{CategoriaProcedimiento, CategoriaFuncion}
		case connectors.RefTrigger:
			cats = []Categoria{CategoriaTrigger}
		default:
			cats = []Categoria{CategoriaTabla, CategoriaVista, CategoriaVistaMaterializada}
		}
		for _, o := range f.Objetos {
			if o.Esquema != r.Esquema || !slices.Contains(cats, o.Categoria) {
				continue
			}
			base := o.Nombre
			if o.Categoria == CategoriaFuncion || o.Categoria == CategoriaProcedimiento {
				base, _, _ = strings.Cut(base, "(")
			}
			if o.Categoria == CategoriaTrigger {
				base = o.Nombre[strings.LastIndex(o.Nombre, ".")+1:]
			}
			if base == r.Nombre {
				return IDObjeto(o.Categoria, o.Esquema, o.Nombre)
			}
		}
		return ""
	}
	for _, d := range c.Dependencias {
		if o, t := resolver(d.Origen), resolver(d.Destino); o != "" && t != "" {
			f.Dependencias = append(f.Dependencias, Dependencia{Origen: o, Destino: t})
		}
	}
}

// derivarDependencias añade las dependencias que el catálogo no declara
// (MariaDB, SQLite, ODBC) analizando el SELECT de las vistas con definición.
// El texto no se conserva.
func (f *Fuente) derivarDependencias() {
	porClave := map[string]string{}
	for _, o := range f.Objetos {
		if conColumnas(o.Categoria) {
			porClave[claveObjeto(o.ID)] = o.ID
		}
	}
	tiene := map[string]bool{}
	for _, d := range f.Dependencias {
		tiene[d.Origen] = true
	}
	for _, o := range f.Objetos {
		if o.Categoria != CategoriaVista && o.Categoria != CategoriaVistaMaterializada || tiene[o.ID] {
			continue
		}
		def, ok := f.Definiciones[o.ID]
		if !ok {
			continue
		}
		ls, err := AnalizarVista(*f, f.Motor, o, def)
		if err != nil {
			continue
		}
		for _, l := range ls {
			if destino, ok := porClave[claveObjeto(l.Origen)]; ok && destino != o.ID {
				f.Dependencias = append(f.Dependencias, Dependencia{Origen: o.ID, Destino: destino})
			}
		}
	}
	slices.SortFunc(f.Dependencias, func(a, b Dependencia) int { return cmp.Compare(a.Origen+"\x00"+a.Destino, b.Origen+"\x00"+b.Destino) })
	f.Dependencias = slices.Compact(f.Dependencias)
}

// partesDeCatalogo traduce una parte no leída de 013 a entradas de
// cobertura. Los topes de objetos y de elementos dejan sin cobertura todas
// las categorías que pudieron quedar fuera. Una parte no soportada no es no
// leída: la categoría figura como no admitida.
func partesDeCatalogo(p connectors.ParteNoLeida) []string {
	if p.Motivo == connectors.MotivoNoSoportado {
		return nil
	}
	var r []string
	switch p.Parte {
	case "objetos":
		for _, c := range Categorias() {
			r = append(r, "categoria:"+string(c))
		}
	case "elementos":
		for _, c := range Categorias() {
			r = append(r, "categoria:"+string(c))
		}
		r = append(r, "categoria:columna", "categoria:clave", "categoria:unica", "categoria:foranea", "categoria:indice")
	case connectors.ParteRutinas, connectors.ParteTriggers, connectors.ParteSecuencias, connectors.ParteMaterializadas:
		for _, c := range categoriaDeParte(p.Parte) {
			r = append(r, "categoria:"+string(c))
		}
	default:
		r = append(r, p.Parte)
	}
	return r
}

// ---- Árbol (Explorar) ----

// Estado de un nodo del árbol.
type Estado string

// Estados.
const (
	Legible    Estado = "legible"
	SinPermiso Estado = "sin-permiso"
	NoAdmitida Estado = "no-admitida"
)

// NodoObjeto del árbol.
type NodoObjeto struct {
	ID     string
	Nombre string
}

// NodoCategoria del árbol.
type NodoCategoria struct {
	Categoria Categoria
	Estado    Estado
	Objetos   []NodoObjeto
}

// NodoEsquema del árbol esquema › categoría › objeto (UI-DEC-018).
type NodoEsquema struct {
	Esquema    string
	Estado     Estado
	Categorias []NodoCategoria
}

// Arbol devuelve el árbol de la fuente. Un esquema sin permiso aparece sin
// categorías; una categoría sin soporte aparece como no admitida.
func Arbol(f Fuente) []NodoEsquema {
	porEsquema := map[string]map[Categoria][]NodoObjeto{}
	for _, o := range f.Objetos {
		if porEsquema[o.Esquema] == nil {
			porEsquema[o.Esquema] = map[Categoria][]NodoObjeto{}
		}
		porEsquema[o.Esquema][o.Categoria] = append(porEsquema[o.Esquema][o.Categoria], NodoObjeto{ID: o.ID, Nombre: o.Nombre})
	}
	for _, p := range f.NoLeidas {
		if e, ok := strings.CutPrefix(p, "esquema:"); ok && porEsquema[e] == nil {
			porEsquema[e] = nil
		}
	}
	var r []NodoEsquema
	for _, e := range slices.Sorted(maps.Keys(porEsquema)) {
		n := NodoEsquema{Esquema: e, Estado: Legible}
		if f.noLeida("esquema:" + e) {
			n.Estado = SinPermiso
			r = append(r, n)
			continue
		}
		for _, c := range Categorias() {
			nc := NodoCategoria{Categoria: c, Estado: Legible}
			switch {
			case !f.admitida(c):
				nc.Estado = NoAdmitida
			case f.noLeida("categoria:" + string(c)):
				nc.Estado = SinPermiso
			default:
				nc.Objetos = porEsquema[e][c]
				slices.SortFunc(nc.Objetos, func(a, b NodoObjeto) int { return cmp.Compare(a.Nombre, b.Nombre) })
			}
			n.Categorias = append(n.Categorias, nc)
		}
		r = append(r, n)
	}
	return r
}

// ---- Perfil de importación ----

// ProfundidadCompleta recorre las dependencias sin límite.
const ProfundidadCompleta = -1

// Dependencias de la selección: sentido vacío no añade ninguna.
type Dependencias struct {
	Sentido     relations.Direccion `json:"sentido,omitempty"`
	Profundidad int                 `json:"profundidad,omitempty"`
}

// Perfil de importación (PerfilImportacion). Se guarda en el proyecto y no
// tiene ningún campo de conexión ni de credenciales.
type Perfil struct {
	Esquemas     []string     `json:"esquemas,omitempty"`
	Nombres      []string     `json:"nombres,omitempty"`
	Tipos        []Categoria  `json:"tipos,omitempty"`
	Dependencias Dependencias `json:"dependencias"`
	Exclusiones  []string     `json:"exclusiones,omitempty"`
}

const (
	formatoPerfil   = 1
	maxPerfil       = 256 * 1024
	maxPatrones     = 256
	maxTextoPatron  = 256
	perfilNoValido  = CodigoPerfilNoValido
	selecVaciaCampo = "objetos"
)

func noValido(campo string) error {
	return validation.Nuevo(perfilNoValido, map[string]string{"campo": campo})
}

// Validar comprueba el perfil.
func (p Perfil) Validar() error {
	switch p.Dependencias.Sentido {
	case "", relations.Ascendente, relations.Descendente, relations.Ambas:
	default:
		return noValido("sentido")
	}
	if d := p.Dependencias.Profundidad; d != ProfundidadCompleta && (d < 0 || d > relations.MaxProfundidad) {
		return noValido("profundidad")
	}
	for _, t := range p.Tipos {
		if !categoriaValida(t) {
			return noValido("tipos")
		}
	}
	for campo, lista := range map[string][]string{"esquemas": p.Esquemas, "nombres": p.Nombres, "exclusiones": p.Exclusiones} {
		if len(lista) > maxPatrones {
			return noValido(campo)
		}
		for _, x := range lista {
			if x == "" || len(x) > maxTextoPatron {
				return noValido(campo)
			}
			if _, err := path.Match(strings.ToLower(x), ""); err != nil {
				return noValido(campo)
			}
		}
	}
	return nil
}

type perfilJSON struct {
	Formato int `json:"formato"`
	Perfil
}

// Serializar escribe el perfil para el proyecto.
func (p Perfil) Serializar() ([]byte, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	return jsonOrdenado(perfilJSON{Formato: formatoPerfil, Perfil: p})
}

// LeerPerfil valida un perfil del proyecto. Rechaza los campos desconocidos,
// así que no admite credenciales ni datos de conexión.
func LeerPerfil(datos []byte) (Perfil, error) {
	var x perfilJSON
	if err := validation.DecodificarEstricto(datos, &x, maxPerfil); err != nil {
		return Perfil{}, noValido("json")
	}
	if x.Formato != formatoPerfil {
		return Perfil{}, noValido("formato")
	}
	if err := x.Validar(); err != nil {
		return Perfil{}, err
	}
	return x.Perfil, nil
}

func coincide(patrones []string, valores ...string) bool {
	for _, p := range patrones {
		p = strings.ToLower(p)
		for _, v := range valores {
			if ok, _ := path.Match(p, strings.ToLower(v)); ok {
				return true
			}
		}
	}
	return false
}

func excluido(p Perfil, o Objeto) bool {
	return slices.Contains(p.Exclusiones, o.ID) || coincide(p.Exclusiones, o.Esquema+"."+o.Nombre, o.Nombre)
}

// ---- Propuesta ----

// Propuesta de importación (ImportacionPropuestaDTO): objetos elegidos,
// dependencias añadidas, excluidos y partes no leídas.
type Propuesta struct {
	ID           string
	Perfil       Perfil
	Objetos      []string
	Dependencias []string
	Excluidos    []string
	NoLeidas     []string
	Recuento     map[Categoria]int
}

// grafo de dependencias: salida[a] son los objetos de los que a depende.
type grafo struct{ salida, entrada map[string][]string }

func grafoDe(f Fuente) grafo {
	g := grafo{salida: map[string][]string{}, entrada: map[string][]string{}}
	arista := func(a, b string) {
		if a == b || b == "" {
			return
		}
		g.salida[a] = append(g.salida[a], b)
		g.entrada[b] = append(g.entrada[b], a)
	}
	for _, o := range f.Objetos {
		for _, fk := range o.Foraneas {
			arista(o.ID, fk.Destino())
		}
		arista(o.ID, o.Tabla)
	}
	for _, d := range f.Dependencias {
		arista(d.Origen, d.Destino)
	}
	for k, v := range g.salida {
		slices.Sort(v)
		g.salida[k] = slices.Compact(v)
	}
	for k, v := range g.entrada {
		slices.Sort(v)
		g.entrada[k] = slices.Compact(v)
	}
	return g
}

// Proponer calcula la selección de un perfil sin crear nada: semillas por
// esquema, nombre y tipo; dependencias por sentido y profundidad; las
// exclusiones se aplican antes y cortan el recorrido (CA-061d).
func Proponer(f Fuente, p Perfil) (Propuesta, error) {
	if err := p.Validar(); err != nil {
		return Propuesta{}, err
	}
	r := Propuesta{Perfil: p, NoLeidas: slices.Clone(f.NoLeidas), Recuento: map[Categoria]int{}}
	elegible := map[string]Objeto{}
	for _, o := range f.Objetos {
		if !f.admitida(o.Categoria) || f.noLeida("esquema:"+o.Esquema) || f.noLeida("categoria:"+string(o.Categoria)) {
			continue
		}
		if excluido(p, o) {
			r.Excluidos = append(r.Excluidos, o.ID)
			continue
		}
		elegible[o.ID] = o
	}
	elegidos := map[string]bool{}
	var frontera []string
	for _, id := range slices.Sorted(maps.Keys(elegible)) {
		o := elegible[id]
		if len(p.Esquemas) > 0 && !slices.Contains(p.Esquemas, o.Esquema) {
			continue
		}
		if len(p.Nombres) > 0 && !coincide(p.Nombres, o.Nombre) {
			continue
		}
		if len(p.Tipos) > 0 && !slices.Contains(p.Tipos, o.Categoria) {
			continue
		}
		elegidos[id] = true
		frontera = append(frontera, id)
	}
	if p.Dependencias.Sentido != "" && p.Dependencias.Profundidad != 0 {
		g := grafoDe(f)
		for nivel := 1; len(frontera) > 0 && (p.Dependencias.Profundidad == ProfundidadCompleta || nivel <= p.Dependencias.Profundidad); nivel++ {
			var siguiente []string
			for _, id := range frontera {
				var vecinos []string
				if p.Dependencias.Sentido != relations.Descendente {
					vecinos = append(vecinos, g.salida[id]...)
				}
				if p.Dependencias.Sentido != relations.Ascendente {
					vecinos = append(vecinos, g.entrada[id]...)
				}
				for _, v := range vecinos {
					if _, ok := elegible[v]; ok && !elegidos[v] {
						elegidos[v] = true
						r.Dependencias = append(r.Dependencias, v)
						siguiente = append(siguiente, v)
					}
				}
			}
			slices.Sort(siguiente)
			frontera = siguiente
		}
	}
	r.Objetos = slices.Sorted(maps.Keys(elegidos))
	slices.Sort(r.Dependencias)
	slices.Sort(r.Excluidos)
	if len(r.Objetos) == 0 {
		return Propuesta{}, validation.Nuevo(CodigoSeleccionVacia, map[string]string{"campo": selecVaciaCampo})
	}
	for _, id := range r.Objetos {
		r.Recuento[elegible[id].Categoria]++
	}
	h := sha256.New()
	datos, _ := jsonOrdenado(p) //nolint:errchkjson // tipos simples
	h.Write(datos)
	for _, id := range r.Objetos {
		h.Write([]byte(id + "\x00"))
	}
	r.ID = "propuesta:" + hex.EncodeToString(h.Sum(nil))[:16]
	return r, nil
}

// ---- Importación ----

// Importacion es la referencia de la siguiente comparación (data-model.md).
// Definiciones solo existe con DefinicionesConservadas (RF-058).
type Importacion struct {
	ID                      string            `json:"id"`
	ConexionID              string            `json:"conexionId"`
	Instante                time.Time         `json:"instante"`
	Motor                   string            `json:"motor"`
	Perfil                  Perfil            `json:"perfil"`
	Objetos                 []Objeto          `json:"objetos"`
	Dependencias            []Dependencia     `json:"dependencias,omitempty"`
	Linaje                  []Linaje          `json:"linaje,omitempty"`
	NoLeidas                []string          `json:"noLeidas,omitempty"`
	DefinicionesConservadas bool              `json:"definicionesConservadas"`
	Definiciones            map[string]string `json:"definiciones,omitempty"`
}

// OpcionesImportacion de Importar y Aplicar.
type OpcionesImportacion struct {
	ID                    string
	ConexionID            string
	Instante              time.Time
	ConservarDefiniciones bool
	// BajasConfirmadas son los objetos no leídos cuya baja confirma la
	// persona a mano (D-EJ-03). Solo se admiten los de Comparacion.Pendientes.
	BajasConfirmadas []string
}

func huella(texto string) string {
	s := sha256.Sum256([]byte(texto))
	return hex.EncodeToString(s[:16])
}

// Importar crea la importación de una propuesta: estructura, dependencias
// entre objetos elegidos y linaje calculado. El texto de las definiciones
// se analiza y se descarta salvo ConservarDefiniciones.
func Importar(f Fuente, p Propuesta, o OpcionesImportacion) Importacion {
	imp := Importacion{ID: o.ID, ConexionID: o.ConexionID, Instante: o.Instante.UTC(), Motor: f.Motor, Perfil: p.Perfil,
		NoLeidas: slices.Clone(f.NoLeidas), DefinicionesConservadas: o.ConservarDefiniciones}
	elegido := map[string]bool{}
	for _, id := range p.Objetos {
		elegido[id] = true
	}
	for _, x := range f.Objetos {
		if !elegido[x.ID] {
			continue
		}
		x = clonarObjeto(x)
		if d, ok := f.Definiciones[x.ID]; ok {
			x.HuellaDefinicion = huella(d)
		}
		imp.Objetos = append(imp.Objetos, x)
	}
	for _, d := range f.Dependencias {
		if elegido[d.Origen] && elegido[d.Destino] {
			imp.Dependencias = append(imp.Dependencias, d)
		}
	}
	imp.Linaje = calcularLinaje(f, imp.Objetos, imp.Dependencias)
	if o.ConservarDefiniciones {
		imp.Definiciones = map[string]string{}
		for id := range elegido {
			if d, ok := f.Definiciones[id]; ok {
				imp.Definiciones[id] = d
			}
		}
	}
	return imp
}

// SinDefiniciones retira las definiciones conservando estructura y linaje
// (RF-058, CA-058).
func (imp Importacion) SinDefiniciones() Importacion {
	imp.Definiciones = nil
	imp.DefinicionesConservadas = false
	imp.Objetos = slices.Clone(imp.Objetos)
	imp.Linaje = slices.Clone(imp.Linaje)
	return imp
}

func clonarObjeto(o Objeto) Objeto {
	o.Columnas = slices.Clone(o.Columnas)
	o.Clave = slices.Clone(o.Clave)
	o.Unicas = slices.Clone(o.Unicas)
	o.Foraneas = slices.Clone(o.Foraneas)
	o.Indices = slices.Clone(o.Indices)
	return o
}
