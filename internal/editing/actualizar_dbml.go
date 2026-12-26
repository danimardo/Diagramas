package editing

import (
	"context"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/reverse"
	"diagramas/internal/schema/diff"
	"diagramas/internal/text"
)

// «Actualizar el modelo» (015 RF-060b): escribe en un DBML cambios leídos del
// catálogo, uno a uno, con cambios mínimos y volviendo a analizar el resultado.
// Lo que no se puede escribir con seguridad queda para hacerlo a mano; ante la
// duda, a mano.

// Motivos de un cambio que hay que hacer a mano (contracts/servicios.md de 015).
const (
	ManualRenombrado        = "renombrado"
	ManualClavePrimaria     = "clave-primaria"
	ManualNoSeEscribe       = "no-se-escribe"
	ManualNoEsta            = "no-esta-en-el-modelo"
	ManualYaExiste          = "ya-existe"
	ManualTablaParcial      = "tabla-parcial"
	ManualEnumeracion       = "enumeracion"
	ManualComentarios       = "comentarios"
	ManualAjustesEnLineas   = "ajustes-en-varias-lineas"
	ManualEnUso             = "en-uso"
	ManualCambiosLocales    = "cambios-locales"
	ManualConFilas          = "con-filas"
	ManualTablaSinColumnas  = "tabla-sin-columnas"
	ManualValorNoEscribible = "valor-no-escribible"
	ManualAmbiguo           = "ambiguo"
	ManualNoVerificado      = "no-verificado"
)

// CambioCatalogo es un cambio de la base de datos que llevar al modelo.
type CambioCatalogo struct {
	ID, Objeto, Aspecto string
	Tipo                diff.TipoDiferencia
	// Elemento es el de la base de datos (alta y cambio) o el que desaparece.
	Elemento diff.Elemento
	// Tabla es la del elemento; Referida, el destino de una clave foránea.
	Tabla, Referida diff.Elemento
	// Partes son las de una tabla que se añade o desaparece.
	Partes []diff.Elemento
	// Referidas resuelve el destino de las foráneas de una tabla nueva.
	Referidas map[string]diff.Elemento
	// Valor es el de la base de datos en un cambio de propiedad.
	Valor string
}

// CambioAplicado es un cambio que se escribe, con las líneas afectadas.
type CambioAplicado struct {
	ID, Objeto, Aspecto, Antes, Despues string
}

// CambioManual es un cambio que no se escribe y por qué.
type CambioManual struct {
	ID, Objeto, Aspecto, Motivo string
}

// ActualizacionModelo es el resultado de ActualizarModelo, sin efectos.
type ActualizacionModelo struct {
	// Cambios llevan el texto de partida al nuevo; vacío si nada cambia.
	Cambios   []languages.Cambio
	Aplicados []CambioAplicado
	Manuales  []CambioManual
}

type actualizador struct {
	e     *EditorDBML
	ctx   context.Context //nolint:containedctx // vive lo que dura una llamada a ActualizarModelo
	texto string
	m     *dbml.Modelo
	r     ActualizacionModelo
}

// fase ordena: primero lo que quita referencias, luego lo que se quita, lo
// que se crea, las propiedades y por último lo que referencia a lo creado.
func fase(c CambioCatalogo) int {
	switch {
	case c.Tipo == diff.Baja && (c.Elemento.Tipo == "foranea" || c.Elemento.Tipo == "indice" || c.Elemento.Tipo == "unica"):
		return 0
	case c.Tipo == diff.Baja && c.Elemento.Tipo == "columna":
		return 1
	case c.Tipo == diff.Baja:
		return 2
	case c.Tipo == diff.Alta && c.Elemento.Tipo == "tabla":
		return 3
	case c.Tipo == diff.Alta && c.Elemento.Tipo == "columna":
		return 4
	case c.Tipo == diff.Cambio:
		return 5
	case c.Tipo == diff.Alta && c.Elemento.Tipo == "foranea":
		return 7
	}
	return 6
}

// ActualizarModelo calcula, sin modificar nada, cómo quedaría el texto. Falla
// si el texto de partida no compila.
func (e *EditorDBML) ActualizarModelo(ctx context.Context, texto string, cs []CambioCatalogo) (ActualizacionModelo, error) {
	m, _, err := e.an.Analizar(ctx, texto)
	if err != nil {
		return ActualizacionModelo{}, err
	}
	if m == nil {
		return ActualizacionModelo{}, noAdmitida(MotivoFuenteConErrores)
	}
	a := &actualizador{e: e, ctx: ctx, texto: texto, m: m}
	orden := slices.Clone(cs)
	// Las foráneas de las tablas nuevas se escriben cuando existen todas.
	for _, c := range cs {
		if c.Tipo == diff.Alta && c.Elemento.Tipo == "tabla" {
			for _, p := range c.Partes {
				if p.Tipo == "foranea" {
					ref, _, _ := strings.Cut(p.Propiedades["referencia"], "(")
					orden = append(orden, CambioCatalogo{ID: c.ID, Objeto: p.ID, Aspecto: "foranea", Tipo: diff.Alta,
						Elemento: p, Tabla: c.Elemento, Referida: c.Referidas[ref]})
				}
			}
		}
	}
	slices.SortStableFunc(orden, func(x, y CambioCatalogo) int { return fase(x) - fase(y) })
	for _, c := range orden {
		if err := ctx.Err(); err != nil {
			return ActualizacionModelo{}, err
		}
		if motivo := a.uno(c); motivo != "" {
			a.r.Manuales = append(a.r.Manuales, CambioManual{ID: c.ID, Objeto: c.Objeto, Aspecto: c.Aspecto, Motivo: motivo})
		}
	}
	a.r.Cambios = cambioUnico(texto, a.texto)
	return a.r, nil
}

// cambioUnico sustituye solo lo que va entre el principio y el final comunes.
func cambioUnico(antes, despues string) []languages.Cambio {
	if antes == despues {
		return nil
	}
	i := 0
	for i < len(antes) && i < len(despues) && antes[i] == despues[i] {
		i++
	}
	for i > 0 && i < len(antes) && !utf8.RuneStart(antes[i]) {
		i--
	}
	j := 0
	for j < len(antes)-i && j < len(despues)-i && antes[len(antes)-1-j] == despues[len(despues)-1-j] {
		j++
	}
	for j > 0 && !utf8.RuneStart(antes[len(antes)-j]) {
		j--
	}
	desde, err1 := text.UTF16DesdeBytes(antes, i)
	hasta, err2 := text.UTF16DesdeBytes(antes, len(antes)-j)
	if err1 != nil || err2 != nil {
		return []languages.Cambio{{Desde: 0, Hasta: longitud(antes), Texto: despues}}
	}
	return []languages.Cambio{{Desde: desde, Hasta: hasta, Texto: despues[i : len(despues)-j]}}
}

// lineas devuelve las líneas que tocan los cambios, antes y después.
func lineas(texto string, cambios []languages.Cambio) (string, string) {
	orden := slices.Clone(cambios)
	slices.SortStableFunc(orden, func(a, b languages.Cambio) int { return a.Desde - b.Desde })
	var antes, despues []string
	for _, c := range orden {
		i, err1 := text.BytesDesdeUTF16(texto, c.Desde)
		j, err2 := text.BytesDesdeUTF16(texto, c.Hasta)
		if err1 != nil || err2 != nil {
			continue
		}
		a := strings.LastIndexByte(texto[:i], '\n') + 1
		b := j
		switch {
		case i == j && j == a && strings.HasSuffix(c.Texto, "\n"):
			// Líneas nuevas: no sustituyen a ninguna.
		case j > i && texto[j-1] == '\n':
		default:
			if k := strings.IndexByte(texto[j:], '\n'); k >= 0 {
				b = j + k
			} else {
				b = len(texto)
			}
		}
		if b < a {
			b = a
		}
		viejo := texto[a:b]
		nuevo := texto[a:i] + c.Texto + texto[j:b]
		if v := strings.Trim(viejo, "\r\n"); v != "" {
			antes = append(antes, v)
		}
		if n := strings.Trim(nuevo, "\r\n"); n != "" {
			despues = append(despues, n)
		}
	}
	return strings.Join(antes, "\n"), strings.Join(despues, "\n")
}

// escribir aplica los cambios de un paso si el resultado compila, no altera
// otras tablas que las indicadas y cumple la comprobación.
func (a *actualizador) escribir(c CambioCatalogo, cambios []dbml.Cambio, err error, tablas []diagrams.ID, comprobar func(*dbml.Modelo) bool) string {
	if err != nil {
		return ManualNoVerificado
	}
	nuevo, err := AplicarCambios(a.texto, cambios)
	if err != nil {
		return ManualNoVerificado
	}
	m, _, err := a.e.an.Analizar(a.ctx, nuevo)
	if err != nil || m == nil || !comprobar(m) {
		return ManualNoVerificado
	}
	for i := range a.m.Tablas {
		t := &a.m.Tablas[i]
		if slices.Contains(tablas, t.ID) {
			continue
		}
		d, ok := m.Tabla(t.ID)
		if !ok || !reflect.DeepEqual(columnasSinPosicion(t), columnasSinPosicion(d)) || !reflect.DeepEqual(indicesSinPosicion(t), indicesSinPosicion(d)) {
			return ManualNoVerificado
		}
	}
	antes, despues := lineas(a.texto, cambios)
	a.r.Aplicados = append(a.r.Aplicados, CambioAplicado{ID: c.ID, Objeto: c.Objeto, Aspecto: c.Aspecto, Antes: antes, Despues: despues})
	a.texto, a.m = nuevo, m
	return ""
}

func (a *actualizador) tabla(e diff.Elemento) *dbml.Tabla {
	for i := range a.m.Tablas {
		if t := &a.m.Tablas[i]; t.Esquema == e.Esquema && t.Nombre == e.Nombre {
			return t
		}
	}
	return nil
}

func columnaDe(t *dbml.Tabla, nombre string) *dbml.Columna {
	for i := range t.Columnas {
		if t.Columnas[i].Nombre == nombre {
			return &t.Columnas[i]
		}
	}
	return nil
}

func enLaTabla(t *dbml.Tabla, r diagrams.Rango) bool {
	return r.Desde >= t.Rango.Desde && r.Hasta <= t.Rango.Hasta
}

func normalizarTipo(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "")) }

func nada(p *dbml.Predeterminado) bool {
	return p == nil || p.Tipo != "expression" && p.Tipo != "string" && strings.EqualFold(p.Valor, "null")
}

func (a *actualizador) uno(c CambioCatalogo) string {
	if c.Tipo == diff.Renombrado {
		return ManualRenombrado
	}
	switch c.Elemento.Tipo {
	case "tabla":
		switch c.Tipo {
		case diff.Alta:
			return a.nuevaTabla(c)
		case diff.Baja:
			return a.quitarTabla(c)
		}
	case "columna":
		if c.Tabla.Tipo != "tabla" {
			return ManualNoSeEscribe
		}
		switch c.Tipo {
		case diff.Alta:
			return a.nuevaColumna(c)
		case diff.Baja:
			return a.quitarColumna(c)
		case diff.Cambio:
			return a.propiedadColumna(c)
		}
	case "foranea":
		switch c.Tipo {
		case diff.Alta:
			return a.nuevaForanea(c)
		case diff.Baja:
			return a.quitarForanea(c)
		}
	case "indice", "unica":
		switch c.Tipo {
		case diff.Alta:
			return a.nuevoIndice(c)
		case diff.Baja:
			return a.quitarIndice(c)
		}
	case "clave":
		return ManualClavePrimaria
	}
	return ManualNoSeEscribe
}

// predeterminadoEscrito devuelve el ajuste «default» de un valor SQL.
func predeterminadoEscrito(v string) (string, bool) {
	if v == "" {
		return "default: null", true
	}
	if strings.ContainsAny(v, "`\r\n") {
		return "", false
	}
	return "default: `" + v + "`", true
}

func (a *actualizador) propiedadColumna(c CambioCatalogo) string {
	t := a.tabla(c.Tabla)
	if t == nil {
		return ManualNoEsta
	}
	col := columnaDe(t, c.Elemento.Nombre)
	if col == nil {
		return ManualNoEsta
	}
	if !enLaTabla(t, col.Rango) {
		return ManualTablaParcial
	}
	nombre := col.Nombre
	comprobar := func(cumple func(dbml.Columna) bool) func(*dbml.Modelo) bool {
		n := len(t.Columnas)
		id := t.ID
		return func(m *dbml.Modelo) bool {
			d, ok := m.Tabla(id)
			if !ok || len(d.Columnas) != n {
				return false
			}
			x := columnaDe(d, nombre)
			return x != nil && cumple(*x)
		}
	}
	ajustes := func(quitar []string, nuevo string, cumple func(dbml.Columna) bool) string {
		_, varias, comentados, err := dbml.AjustesDeColumna(a.texto, a.m, col)
		switch {
		case err != nil:
			return ManualNoVerificado
		case comentados:
			return ManualComentarios
		case varias:
			return ManualAjustesEnLineas
		}
		cs, err := dbml.ReemplazarAjustes(a.texto, a.m, t.ID, nombre, quitar, nuevo)
		return a.escribir(c, cs, err, []diagrams.ID{t.ID}, comprobar(cumple))
	}
	switch c.Aspecto {
	case "tipo":
		if normalizarTipo(col.Tipo) == normalizarTipo(c.Valor) {
			return ""
		}
		if col.Enumeracion != "" {
			return ManualEnumeracion
		}
		if c.Valor == "" || strings.ContainsAny(c.Valor, "\r\n") {
			return ManualValorNoEscribible
		}
		cs, err := dbml.ReemplazarTipo(a.texto, a.m, t.ID, nombre, reverse.TipoDBML(c.Valor))
		return a.escribir(c, cs, err, []diagrams.ID{t.ID}, comprobar(func(x dbml.Columna) bool {
			return normalizarTipo(x.Tipo) == normalizarTipo(c.Valor)
		}))
	case "nula":
		nula, err := strconv.ParseBool(c.Valor)
		if err != nil {
			return ManualValorNoEscribible
		}
		if col.PK {
			return ManualClavePrimaria
		}
		if col.NuloEscrito && col.Nulable == nula {
			return ""
		}
		// «null» se escribe: quitar «not null» no diría que admite nulos.
		nuevo := "not null"
		if nula {
			nuevo = "null"
		}
		return ajustes([]string{"null", "not null"}, nuevo, func(x dbml.Columna) bool { return x.NuloEscrito && x.Nulable == nula })
	case "predeterminado":
		nuevo, ok := predeterminadoEscrito(c.Valor)
		if !ok {
			return ManualValorNoEscribible
		}
		if p := col.Predeterminado; p != nil && (c.Valor == "" && nada(p) || p.Tipo == "expression" && p.Valor == c.Valor) {
			return ""
		}
		return ajustes([]string{"default"}, nuevo, func(x dbml.Columna) bool {
			if c.Valor == "" {
				return nada(x.Predeterminado)
			}
			return x.Predeterminado != nil && x.Predeterminado.Valor == c.Valor
		})
	}
	return ManualNoSeEscribe
}

func (a *actualizador) nuevaColumna(c CambioCatalogo) string {
	t := a.tabla(c.Tabla)
	if t == nil {
		return ManualNoEsta
	}
	p := c.Elemento.Propiedades
	if col := columnaDe(t, c.Elemento.Nombre); col != nil {
		if normalizarTipo(col.Tipo) == normalizarTipo(p["tipo"]) {
			return ""
		}
		return ManualYaExiste
	}
	var ajustes []string
	if p["nula"] == "false" {
		ajustes = append(ajustes, "not null")
	}
	if v := p["predeterminado"]; v != "" {
		d, ok := predeterminadoEscrito(v)
		if !ok {
			return ManualValorNoEscribible
		}
		ajustes = append(ajustes, d)
	}
	n, id := len(t.Columnas), t.ID
	cs, err := dbml.InsertarColumna(a.texto, a.m, id, dbml.ColumnaNueva{Nombre: c.Elemento.Nombre, TipoDato: reverse.TipoDBML(p["tipo"])}, ajustes)
	return a.escribir(c, cs, err, []diagrams.ID{id}, func(m *dbml.Modelo) bool {
		d, ok := m.Tabla(id)
		return ok && len(d.Columnas) == n+1 && columnaDe(d, c.Elemento.Nombre) != nil
	})
}

// enRelacion indica si alguna relación usa la columna de la tabla.
func (a *actualizador) enRelacion(t diagrams.ID, columna string) bool {
	return slices.ContainsFunc(a.m.Relaciones, func(r dbml.Relacion) bool {
		return slices.ContainsFunc([]dbml.Extremo{r.Origen, r.Destino}, func(x dbml.Extremo) bool {
			return x.Tabla == t && slices.Contains(x.Columnas, columna)
		})
	})
}

func (a *actualizador) quitarColumna(c CambioCatalogo) string {
	t := a.tabla(c.Tabla)
	if t == nil {
		return ""
	}
	col := columnaDe(t, c.Elemento.Nombre)
	if col == nil {
		return ""
	}
	ed := dbml.Edicion{Operacion: dbml.OpBorrarColumna, Tabla: t.ID, Columna: col.Nombre}
	switch {
	case !enLaTabla(t, col.Rango):
		return ManualTablaParcial
	case col.PK:
		return ManualClavePrimaria
	case len(t.Columnas) == 1:
		return ManualTablaSinColumnas
	case dbml.BorradoConRecords(a.texto, a.m, ed):
		return ManualConFilas
	case a.enRelacion(t.ID, col.Nombre) || slices.ContainsFunc(t.Indices, func(i dbml.Indice) bool { return slices.Contains(i.Columnas, col.Nombre) }):
		return ManualEnUso
	case dbml.TieneComentarios(a.texto, col.Rango):
		return ManualComentarios
	}
	n, id := len(t.Columnas), t.ID
	r, err := dbml.Editar(a.texto, a.m, ed)
	return a.escribir(c, r.Cambios, err, []diagrams.ID{id}, func(m *dbml.Modelo) bool {
		d, ok := m.Tabla(id)
		return ok && len(d.Columnas) == n-1 && columnaDe(d, c.Elemento.Nombre) == nil
	})
}

func (a *actualizador) nuevaTabla(c CambioCatalogo) string {
	if a.tabla(c.Elemento) != nil {
		return ManualYaExiste
	}
	o := reverse.Objeto{ID: c.Elemento.ID, Categoria: reverse.CategoriaTabla, Esquema: c.Elemento.Esquema, Nombre: c.Elemento.Nombre}
	partes := slices.Clone(c.Partes)
	slices.SortStableFunc(partes, func(x, y diff.Elemento) int {
		i, _ := strconv.Atoi(x.Propiedades[diff.PropiedadPosicion])
		j, _ := strconv.Atoi(y.Propiedades[diff.PropiedadPosicion])
		return i - j
	})
	for _, p := range partes {
		cols := strings.Split(p.Propiedades["columnas"], ",")
		switch p.Tipo {
		case "columna":
			x := reverse.Columna{Nombre: p.Nombre, Tipo: p.Propiedades["tipo"], Nula: p.Propiedades["nula"] != "false"}
			if v := p.Propiedades["predeterminado"]; v != "" {
				if _, ok := predeterminadoEscrito(v); !ok {
					return ManualValorNoEscribible
				}
				x.Predeterminado = &v
			}
			o.Columnas = append(o.Columnas, x)
		case "clave":
			o.Clave = cols
		case "unica":
			o.Unicas = append(o.Unicas, cols)
		case "indice":
			if slices.Contains(cols, "") {
				return ManualNoSeEscribe
			}
			o.Indices = append(o.Indices, reverse.Indice{Nombre: p.Nombre, Columnas: cols, Unico: p.Propiedades["unico"] == "true"})
		}
	}
	if len(o.Columnas) == 0 {
		return ManualTablaSinColumnas
	}
	emitido := reverse.EmitirDBML(reverse.Importacion{Objetos: []reverse.Objeto{o}}, nil)
	_, bloque, ok := strings.Cut(emitido, "\nTable ")
	if !ok {
		return ManualNoVerificado
	}
	nl := dbml.FinDeLinea(a.texto)
	bloque = strings.ReplaceAll("\nTable "+bloque, "\n", nl)
	if a.texto != "" && !strings.HasSuffix(a.texto, "\n") {
		bloque = nl + bloque
	}
	fin := longitud(a.texto)
	n := len(a.m.Tablas)
	return a.escribir(c, []dbml.Cambio{{Desde: fin, Hasta: fin, Texto: bloque}}, nil, nil, func(m *dbml.Modelo) bool {
		return len(m.Tablas) == n+1 && slices.ContainsFunc(m.Tablas, func(t dbml.Tabla) bool {
			return t.Esquema == o.Esquema && t.Nombre == o.Nombre && len(t.Columnas) == len(o.Columnas)
		})
	})
}

func (a *actualizador) quitarTabla(c CambioCatalogo) string {
	t := a.tabla(c.Elemento)
	if t == nil {
		return ""
	}
	ed := dbml.Edicion{Operacion: dbml.OpBorrarTabla, Tabla: t.ID}
	conocidas := map[string]bool{}
	propias := 0
	for _, p := range c.Partes {
		switch p.Tipo {
		case "columna":
			conocidas[p.Nombre] = true
		case "foranea":
			propias++
		}
	}
	salientes := 0
	for _, r := range a.m.Relaciones {
		switch {
		case r.Origen.Tabla == t.ID:
			salientes++
		case r.Destino.Tabla == t.ID:
			return ManualEnUso
		}
	}
	switch {
	case slices.ContainsFunc(t.Columnas, func(k dbml.Columna) bool { return !conocidas[k.Nombre] }) || salientes > propias:
		// El modelo tiene algo que la base nunca tuvo: se perdería.
		return ManualCambiosLocales
	case dbml.BorradoConRecords(a.texto, a.m, ed):
		return ManualConFilas
	case dbml.TieneComentarios(a.texto, t.Rango):
		return ManualComentarios
	}
	n, id := len(a.m.Tablas), t.ID
	r, err := dbml.Editar(a.texto, a.m, ed)
	return a.escribir(c, r.Cambios, err, []diagrams.ID{id}, func(m *dbml.Modelo) bool {
		_, ok := m.Tabla(id)
		return !ok && len(m.Tablas) == n-1
	})
}

// extremos traduce una clave foránea del catálogo a las tablas del modelo.
func (a *actualizador) extremos(c CambioCatalogo) (o, d dbml.Extremo, ok bool) {
	to, td := a.tabla(c.Tabla), a.tabla(c.Referida)
	_, resto, _ := strings.Cut(c.Elemento.Propiedades["referencia"], "(")
	if to == nil || td == nil {
		return o, d, false
	}
	o = dbml.Extremo{Tabla: to.ID, Columnas: strings.Split(c.Elemento.Propiedades["columnas"], ",")}
	d = dbml.Extremo{Tabla: td.ID, Columnas: strings.Split(strings.TrimSuffix(resto, ")"), ",")}
	if len(o.Columnas) != len(d.Columnas) {
		return o, d, false
	}
	for i := range o.Columnas {
		if columnaDe(to, o.Columnas[i]) == nil || columnaDe(td, d.Columnas[i]) == nil {
			return o, d, false
		}
	}
	return o, d, true
}

func mismoExtremo(x, y dbml.Extremo) bool {
	return x.Tabla == y.Tabla && slices.Equal(x.Columnas, y.Columnas)
}

func relacionesEntre(m *dbml.Modelo, o, d dbml.Extremo) []dbml.Relacion {
	var r []dbml.Relacion
	for _, x := range m.Relaciones {
		if mismoExtremo(x.Origen, o) && mismoExtremo(x.Destino, d) || mismoExtremo(x.Origen, d) && mismoExtremo(x.Destino, o) {
			r = append(r, x)
		}
	}
	return r
}

var accionesRef = map[string]string{
	"cascada": "cascade", "restringir": "restrict", "nulo": "set null", "predeterminado": "set default", "sin-accion": "no action",
}

func (a *actualizador) nuevaForanea(c CambioCatalogo) string {
	o, d, ok := a.extremos(c)
	if !ok {
		return ManualNoEsta
	}
	if len(relacionesEntre(a.m, o, d)) > 0 {
		return ""
	}
	var acciones []string
	for _, x := range [][2]string{{"delete", "alBorrar"}, {"update", "alActualizar"}} {
		if v, ok := accionesRef[c.Elemento.Propiedades[x[1]]]; ok && v != "no action" {
			acciones = append(acciones, x[0]+": "+v)
		}
	}
	nombre := c.Elemento.Nombre
	if slices.ContainsFunc(a.m.Relaciones, func(r dbml.Relacion) bool { return r.Nombre == nombre }) {
		nombre = ""
	}
	n := len(a.m.Relaciones)
	cs, err := dbml.InsertarRef(a.texto, a.m, nombre, o, d, acciones)
	return a.escribir(c, cs, err, nil, func(m *dbml.Modelo) bool {
		return len(m.Relaciones) == n+1 && len(relacionesEntre(m, o, d)) == 1
	})
}

func (a *actualizador) quitarForanea(c CambioCatalogo) string {
	o, d, ok := a.extremos(c)
	if !ok {
		return ""
	}
	rs := relacionesEntre(a.m, o, d)
	switch {
	case len(rs) == 0:
		return ""
	case len(rs) > 1:
		return ManualAmbiguo
	case rs[0].Rango == nil:
		return ManualNoSeEscribe
	case dbml.TieneComentarios(a.texto, *rs[0].Rango):
		return ManualComentarios
	}
	n := len(a.m.Relaciones)
	r, err := dbml.Editar(a.texto, a.m, dbml.Edicion{Operacion: dbml.OpBorrarRelacion, Relacion: rs[0].ID})
	// Una relación escrita en la propia columna cambia sus ajustes.
	return a.escribir(c, r.Cambios, err, []diagrams.ID{o.Tabla, d.Tabla}, func(m *dbml.Modelo) bool {
		return len(m.Relaciones) == n-1 && len(relacionesEntre(m, o, d)) == 0
	})
}

func columnasDe(c CambioCatalogo) []string {
	return strings.Split(c.Elemento.Propiedades["columnas"], ",")
}

// indicesIguales devuelve los índices de la tabla que corresponden al del
// catálogo: por columnas y, si es un índice con nombre, por nombre.
func indicesIguales(t *dbml.Tabla, c CambioCatalogo) []dbml.Indice {
	cols := columnasDe(c)
	var r []dbml.Indice
	for _, i := range t.Indices {
		if i.PK || !slices.Equal(i.Columnas, cols) {
			continue
		}
		if c.Elemento.Tipo == "unica" && i.Unico || c.Elemento.Tipo == "indice" && i.Nombre == c.Elemento.Nombre {
			r = append(r, i)
		}
	}
	return r
}

func (a *actualizador) nuevoIndice(c CambioCatalogo) string {
	t := a.tabla(c.Tabla)
	if t == nil {
		return ManualNoEsta
	}
	cols := columnasDe(c)
	for _, x := range cols {
		if x == "" {
			return ManualNoSeEscribe
		}
		if columnaDe(t, x) == nil {
			return ManualNoEsta
		}
	}
	nombre, unico := "", true
	if c.Elemento.Tipo == "indice" {
		nombre, unico = c.Elemento.Nombre, c.Elemento.Propiedades["unico"] == "true"
		if slices.ContainsFunc(t.Indices, func(i dbml.Indice) bool { return i.Nombre == nombre }) {
			if len(indicesIguales(t, c)) > 0 {
				return ""
			}
			return ManualYaExiste
		}
	} else if len(indicesIguales(t, c)) > 0 || len(cols) == 1 && columnaDe(t, cols[0]).Unica {
		return ""
	}
	n, id := len(t.Indices), t.ID
	cs, err := dbml.InsertarIndice(a.texto, a.m, id, cols, nombre, unico)
	return a.escribir(c, cs, err, []diagrams.ID{id}, func(m *dbml.Modelo) bool {
		d, ok := m.Tabla(id)
		return ok && len(d.Indices) == n+1
	})
}

func (a *actualizador) quitarIndice(c CambioCatalogo) string {
	t := a.tabla(c.Tabla)
	if t == nil {
		return ""
	}
	is := indicesIguales(t, c)
	id := t.ID
	if len(is) == 0 {
		cols := columnasDe(c)
		if c.Elemento.Tipo != "unica" || len(cols) != 1 {
			return ""
		}
		col := columnaDe(t, cols[0])
		if col == nil || !col.Unica {
			return ""
		}
		_, varias, comentados, err := dbml.AjustesDeColumna(a.texto, a.m, col)
		if err != nil || varias || comentados || !enLaTabla(t, col.Rango) {
			return ManualNoSeEscribe
		}
		cs, err := dbml.ReemplazarAjustes(a.texto, a.m, id, col.Nombre, []string{"unique"}, "")
		return a.escribir(c, cs, err, []diagrams.ID{id}, func(m *dbml.Modelo) bool {
			d, ok := m.Tabla(id)
			return ok && columnaDe(d, cols[0]) != nil && !columnaDe(d, cols[0]).Unica
		})
	}
	switch {
	case len(is) > 1:
		return ManualAmbiguo
	case is[0].Rango == nil:
		return ManualNoSeEscribe
	case !enLaTabla(t, *is[0].Rango):
		return ManualTablaParcial
	case dbml.TieneComentarios(a.texto, *is[0].Rango):
		return ManualComentarios
	}
	n := len(t.Indices)
	cs, err := dbml.BorrarIndice(a.texto, a.m, *is[0].Rango)
	return a.escribir(c, cs, err, []diagrams.ID{id}, func(m *dbml.Modelo) bool {
		d, ok := m.Tabla(id)
		return ok && len(d.Indices) == n-1
	})
}
