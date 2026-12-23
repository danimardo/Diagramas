package editing

import (
	"context"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/text"
)

// esquemaDBML es el esquema por omisión de @dbml/core.
const esquemaDBML = "public"

// EditorDBML aplica la matriz de D-006-2 (006 T013) con dbml.Editar y
// verifica cada propuesta volviendo a analizar el resultado.
type EditorDBML struct{ an *dbml.Analizador }

// NuevoEditorDBML crea el editor sobre el analizador de 006.
func NuevoEditorDBML(an *dbml.Analizador) *EditorDBML { return &EditorDBML{an: an} }

var _ Editor = (*EditorDBML)(nil)

// estadoDe traduce los estados de las matrices de los lenguajes.
func estadoDe(s string) Estado {
	switch s {
	case "admitida":
		return Admitida
	case "admitida-con-diferencias", "diferencias":
		return ConDiferencias
	}
	return NoAdmitida
}

// Capacidades publica la matriz de D-006-2.
func (*EditorDBML) Capacidades() []Capacidad {
	var out []Capacidad
	for _, c := range dbml.Matriz() {
		out = append(out, Capacidad{Lenguaje: diagrams.LenguajeDBML, Operacion: string(c.Operacion), Estado: estadoDe(string(c.Estado)), Motivo: c.Motivo})
	}
	return out
}

// operacionesParcialesDBML son las que se admiten con la fuente con errores
// (RF-052): solo cambian el interior de una tabla aislable. Renombrar exige
// además que el nombre anterior no aparezca fuera de la tabla.
var operacionesParcialesDBML = map[dbml.Operacion]bool{
	dbml.OpCambiarTipo: true, dbml.OpCambiarNulabilidad: true, dbml.OpCambiarNota: true,
	dbml.OpCrearColumna: true, dbml.OpRenombrarColumna: true, dbml.OpRenombrarTabla: true,
}

// Proponer calcula los cambios mínimos de la operación.
func (e *EditorDBML) Proponer(ctx context.Context, f languages.Fuente, _ *diagrams.Escena, op OperacionGrafica) (CambiosDocumento, error) {
	if e.an == nil {
		return CambiosDocumento{}, noAdmitida(MotivoSinEditor)
	}
	m, diags, err := e.an.Analizar(ctx, f.Texto)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m == nil {
		return e.proponerParcial(ctx, f.Texto, diags, op)
	}
	ed, err := edicionDBML(m, op)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if columnaRepetida(m, ed) {
		return CambiosDocumento{}, ambiguaDuplicado()
	}
	if dbml.BorradoConRecords(f.Texto, m, ed) {
		return CambiosDocumento{}, noAdmitida(MotivoConRecords)
	}
	r, err := dbml.Editar(f.Texto, m, ed)
	if err != nil {
		return CambiosDocumento{}, traducirError(err)
	}
	if r.SoloComplemento {
		return CambiosDocumento{SoloComplemento: true}, nil
	}
	nuevo, err := AplicarCambios(f.Texto, r.Cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	m2, diags2, err := e.an.Analizar(ctx, nuevo)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m2 == nil || !sinErroresNuevos(diags, diags2) {
		return CambiosDocumento{}, verificacionFallida("fuente-no-valida")
	}
	if !comprobarDBML(m, m2, ed) {
		return CambiosDocumento{}, verificacionFallida("escena-distinta")
	}
	if ed.Operacion == dbml.OpBorrarColumna {
		if err = e.conservaColumnas(ctx, f.Texto, nuevo, m, ed); err != nil {
			return CambiosDocumento{}, err
		}
	}
	return CambiosDocumento{Cambios: r.Cambios, Regeneracion: r.RequiereConfirmacion, TablasAfectadas: tablasAfectadas(m, m2, ed),
		ExpresionesAfectadas: expresionesAfectadas(f.Texto, m, ed)}, nil
}

// columnaRepetida indica si el nombre nuevo de una columna ya lo usa otra en
// alguna de las tablas que reciben la definición.
func columnaRepetida(m *dbml.Modelo, ed dbml.Edicion) bool {
	if ed.Operacion != dbml.OpRenombrarColumna || ed.Nombre == ed.Columna {
		return false
	}
	reciben := tablasQueReciben(m, ed)
	return slices.ContainsFunc(m.Tablas, func(t dbml.Tabla) bool { return reciben[t.ID] && tieneColumna(&t, ed.Nombre) })
}

func tablasQueReciben(m *dbml.Modelo, ed dbml.Edicion) map[diagrams.ID]bool {
	if t, ok := m.Tabla(ed.Tabla); ok {
		if i := slices.IndexFunc(t.Columnas, func(c dbml.Columna) bool { return c.Nombre == ed.Columna }); i >= 0 {
			return m.TablasConColumna(&t.Columnas[i])
		}
	}
	return nil
}

// relacionesConservadas exige que tras renombrar una columna cada relación
// siga uniendo las mismas columnas, ya con el nombre nuevo.
func relacionesConservadas(antes, despues *dbml.Modelo, ed dbml.Edicion) bool {
	reciben := tablasQueReciben(antes, ed)
	clave := func(r dbml.Relacion, renombrar bool) string {
		partes := []string{r.Cardinalidad}
		for _, x := range []dbml.Extremo{r.Origen, r.Destino} {
			partes = append(partes, string(x.Tabla))
			for _, c := range x.Columnas {
				if renombrar && reciben[x.Tabla] && c == ed.Columna {
					c = ed.Nombre
				}
				partes = append(partes, c)
			}
		}
		return strings.Join(partes, "\x00")
	}
	quedan := map[string]int{}
	for _, r := range despues.Relaciones {
		quedan[clave(r, false)]++
	}
	for _, r := range antes.Relaciones {
		k := clave(r, true)
		if quedan[k] == 0 {
			return false
		}
		quedan[k]--
	}
	return true
}

// sondaParcial es la tabla que se añade para contar las columnas de un parcial.
const sondaParcial = "__sonda_parcial__"

var (
	reInicioParcial   = regexp.MustCompile(`^(?i:tablepartial)\s`)
	reCabeceraParcial = regexp.MustCompile(`^(?i:tablepartial)\s+(` + identDBML + `)`)
)

// conservaColumnas rechaza el borrado de la única columna de un TablePartial
// (RF-055f): quedaría un bloque sin sentido en todas las tablas que lo usan.
// Cuenta con el analizador, usando el parcial en una tabla de sonda.
func (e *EditorDBML) conservaColumnas(ctx context.Context, antes, despues string, m *dbml.Modelo, ed dbml.Edicion) error {
	t, ok := m.Tabla(ed.Tabla)
	if !ok {
		return nil
	}
	i := slices.IndexFunc(t.Columnas, func(c dbml.Columna) bool { return c.Nombre == ed.Columna })
	if i < 0 {
		return nil
	}
	r := t.Columnas[i].Rango
	if r.Desde >= t.Rango.Desde && r.Hasta <= t.Rango.Hasta {
		return nil // definida en la propia tabla
	}
	pos, err := text.BytesDesdeUTF16(antes, r.Desde)
	if err != nil {
		return err
	}
	for _, b := range bloquesPrimerNivel(antes, reInicioParcial) {
		if pos < b[0] || pos >= b[1] {
			continue
		}
		nombre := reCabeceraParcial.FindStringSubmatch(antes[b[0]:b[1]])
		if nombre == nil {
			break
		}
		m2, _, err := e.an.Analizar(ctx, despues+"\nTable "+sondaParcial+" {\n  ~"+nombre[1]+"\n}\n")
		if err != nil {
			return err
		}
		if m2 != nil {
			if s, ok := m2.Tabla(dbml.IDTabla(esquemaDBML, sondaParcial)); ok && len(s.Columnas) > 0 {
				return nil
			}
		}
		return noAdmitida(MotivoParcialSinColumnas)
	}
	return nil
}

func nombreVisible(t *dbml.Tabla) string {
	if t.Esquema == esquemaDBML {
		return t.Nombre
	}
	return t.Esquema + "." + t.Nombre
}

// columnasSinPosicion copia las columnas sin sus rangos, que se desplazan.
func columnasSinPosicion(t *dbml.Tabla) []dbml.Columna {
	out := slices.Clone(t.Columnas)
	for i := range out {
		out[i].Rango = diagrams.Rango{}
	}
	return out
}

// indicesSinPosicion copia los índices sin sus rangos.
func indicesSinPosicion(t *dbml.Tabla) []dbml.Indice {
	out := slices.Clone(t.Indices)
	for i := range out {
		out[i].Rango = nil
	}
	return out
}

// tablasAfectadas devuelve las tablas distintas de la editada a las que la
// propuesta cambia las columnas o los índices, y las que pierden una relación distinta de
// la borrada: ocurre cuando la definición está en un TablePartial compartido.
func tablasAfectadas(antes, despues *dbml.Modelo, ed dbml.Edicion) []string {
	afectada := map[diagrams.ID]bool{}
	for i := range antes.Tablas {
		t := &antes.Tablas[i]
		if t.ID == ed.Tabla {
			continue
		}
		if d, ok := despues.Tabla(t.ID); ok && (!reflect.DeepEqual(columnasSinPosicion(t), columnasSinPosicion(d)) ||
			!reflect.DeepEqual(indicesSinPosicion(t), indicesSinPosicion(d))) {
			afectada[t.ID] = true
		}
	}
	if ed.Operacion == dbml.OpBorrarRelacion {
		quedan := map[diagrams.ID]bool{}
		for _, r := range despues.Relaciones {
			quedan[r.ID] = true
		}
		i := slices.IndexFunc(antes.Relaciones, func(r dbml.Relacion) bool { return r.ID == ed.Relacion })
		if i < 0 {
			return nil
		}
		pedida := antes.Relaciones[i]
		for _, r := range antes.Relaciones {
			if r.ID == ed.Relacion || r.Rango == nil || quedan[r.ID] {
				continue
			}
			for _, x := range []diagrams.ID{r.Origen.Tabla, r.Destino.Tabla} {
				if x != pedida.Origen.Tabla && x != pedida.Destino.Tabla {
					afectada[x] = true
				}
			}
		}
	}
	var out []string
	for i := range antes.Tablas {
		if afectada[antes.Tablas[i].ID] {
			out = append(out, nombreVisible(&antes.Tablas[i]))
		}
	}
	return out
}

// columnaPorID localiza una columna por su identificador de escena.
func columnaPorID(m *dbml.Modelo, id diagrams.ID) (*dbml.Tabla, *dbml.Columna) {
	for ti := range m.Tablas {
		for ci := range m.Tablas[ti].Columnas {
			if m.Tablas[ti].Columnas[ci].ID == id {
				return &m.Tablas[ti], &m.Tablas[ti].Columnas[ci]
			}
		}
	}
	return nil, nil
}

func extremoDBML(m *dbml.Modelo, id string) (dbml.Extremo, bool) {
	t, c := columnaPorID(m, diagrams.ID(id))
	if c == nil {
		return dbml.Extremo{}, false
	}
	return dbml.Extremo{Tabla: t.ID, Columnas: []string{c.Nombre}}, true
}

// edicionDBML traduce la operación gráfica a la edición de 006.
func edicionDBML(m *dbml.Modelo, op OperacionGrafica) (dbml.Edicion, error) {
	ed := dbml.Edicion{Operacion: dbml.Operacion(op.Tipo), Nombre: parametro(op, "nombre"), TipoDato: parametro(op, "tipo"),
		Nota: parametro(op, "nota"), Esquema: parametro(op, "esquema"), Cardinalidad: parametro(op, "cardinalidad")}
	switch ed.Operacion {
	case dbml.OpMover, dbml.OpRedimensionar, dbml.OpEstilo, dbml.OpMoverColumna:
		return ed, nil
	case dbml.OpRenombrarTabla, dbml.OpCrearColumna, dbml.OpBorrarTabla:
		if _, ok := m.Tabla(op.ElementoID); !ok {
			return ed, noValida("elemento")
		}
		ed.Tabla = op.ElementoID
	case dbml.OpRenombrarColumna, dbml.OpCambiarTipo, dbml.OpCambiarNulabilidad, dbml.OpCambiarNota, dbml.OpBorrarColumna:
		t, c := columnaPorID(m, op.ElementoID)
		if c == nil {
			return ed, noValida("elemento")
		}
		ed.Tabla, ed.Columna = t.ID, c.Nombre
		if ed.Operacion == dbml.OpCambiarNulabilidad {
			v, err := strconv.ParseBool(parametro(op, "nulable"))
			if err != nil {
				return ed, noValida("nulable")
			}
			ed.Nulable = &v
		}
	case dbml.OpBorrarRelacion:
		ed.Relacion = op.ElementoID
	case dbml.OpCrearTabla:
		col, tipo := parametro(op, "columna"), parametro(op, "tipoColumna")
		if col == "" {
			col = "id"
		}
		if tipo == "" {
			tipo = "integer"
		}
		ed.Columnas = []dbml.ColumnaNueva{{Nombre: col, TipoDato: tipo, PK: true}}
	case dbml.OpCrearRelacion:
		o, ok1 := extremoDBML(m, parametro(op, "origen"))
		d, ok2 := extremoDBML(m, parametro(op, "destino"))
		if !ok1 || !ok2 {
			return ed, noValida("extremo")
		}
		ed.Origen, ed.Destino = o, d
	}
	return ed, nil
}

func tieneColumna(t *dbml.Tabla, nombre string) bool {
	return slices.ContainsFunc(t.Columnas, func(c dbml.Columna) bool { return c.Nombre == nombre })
}

func relacionesConRango(m *dbml.Modelo) int {
	n := 0
	for _, r := range m.Relaciones {
		if r.Rango != nil {
			n++
		}
	}
	return n
}

// comprobarDBML coteja el modelo resultante con la operación pedida: el
// elemento existe con su valor nuevo y no aparece ni desaparece nada más.
func comprobarDBML(antes, despues *dbml.Modelo, ed dbml.Edicion) bool {
	nt := len(antes.Tablas)
	switch ed.Operacion {
	case dbml.OpCrearTabla:
		esq := ed.Esquema
		if esq == "" {
			esq = esquemaDBML
		}
		_, ok := despues.Tabla(dbml.IDTabla(esq, ed.Nombre))
		return ok && len(despues.Tablas) == nt+1
	case dbml.OpBorrarTabla:
		_, ok := despues.Tabla(ed.Tabla)
		return !ok && len(despues.Tablas) == nt-1
	case dbml.OpCrearRelacion:
		return len(despues.Tablas) == nt && relacionesConRango(despues) == relacionesConRango(antes)+1
	case dbml.OpBorrarRelacion:
		return len(despues.Tablas) == nt && !slices.ContainsFunc(despues.Relaciones, func(r dbml.Relacion) bool { return r.ID == ed.Relacion })
	}
	if len(despues.Tablas) != nt {
		return false
	}
	ta, _ := antes.Tabla(ed.Tabla)
	if ed.Operacion == dbml.OpRenombrarTabla {
		_, ok := despues.Tabla(dbml.IDTabla(ta.Esquema, ed.Nombre))
		return ok
	}
	td, ok := despues.Tabla(ed.Tabla)
	if !ok {
		return false
	}
	switch ed.Operacion {
	case dbml.OpRenombrarColumna:
		return tieneColumna(td, ed.Nombre) && len(td.Columnas) == len(ta.Columnas) && relacionesConservadas(antes, despues, ed)
	case dbml.OpCrearColumna:
		return tieneColumna(td, ed.Nombre) && len(td.Columnas) == len(ta.Columnas)+1
	case dbml.OpBorrarColumna:
		return !tieneColumna(td, ed.Columna) && len(td.Columnas) == len(ta.Columnas)-1
	}
	if len(td.Columnas) != len(ta.Columnas) {
		return false
	}
	i := slices.IndexFunc(td.Columnas, func(c dbml.Columna) bool { return c.Nombre == ed.Columna })
	if i < 0 {
		return false
	}
	c := td.Columnas[i]
	// Solo «cambiar tipo» puede cambiar el tipo.
	if ed.Operacion != dbml.OpCambiarTipo &&
		!slices.ContainsFunc(ta.Columnas, func(x dbml.Columna) bool { return x.Nombre == ed.Columna && x.Tipo == c.Tipo }) {
		return false
	}
	switch ed.Operacion {
	case dbml.OpCambiarTipo:
		return strings.EqualFold(strings.Join(strings.Fields(c.Tipo), ""), strings.Join(strings.Fields(ed.TipoDato), ""))
	case dbml.OpCambiarNulabilidad:
		return c.Nulable == *ed.Nulable || c.PK
	case dbml.OpCambiarNota:
		return ed.Nota == "" && c.Nota == nil || c.Nota != nil && *c.Nota == ed.Nota
	}
	return true
}

// ---- Fragmentos y edición parcial (RF-052) ----

var (
	identDBML     = `(?:"(?:[^"\\]|\\.)*"|[\p{L}\p{N}_]+)`
	reCabeceraDBM = regexp.MustCompile(`^(?i:table)\s+(` + identDBML + `)(?:\s*\.\s*(` + identDBML + `))?`)
	reInicioTabla = regexp.MustCompile(`^(?i:table)\s`)
	reColumnaDBML = regexp.MustCompile(`^(` + identDBML + `)\s+\S`)
)

// bloqueDBML es una tabla de la fuente en bytes, con la llave de cierre.
type bloqueDBML struct {
	ini, fin int
	id       diagrams.ID
	columnas []diagrams.ID
}

func desentrecomillar(s string) string {
	if len(s) >= 2 && s[0] == '"' {
		return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(s[1 : len(s)-1])
	}
	return s
}

// bloquesDBML devuelve las tablas de primer nivel cerradas. Sirve para
// aislar tablas cuando la fuente entera no compila.
func bloquesDBML(f string) []bloqueDBML {
	var out []bloqueDBML
	for _, b := range bloquesPrimerNivel(f, reInicioTabla) {
		out = append(out, nuevoBloque(f, b[0], b[1]))
	}
	return out
}

// bloquesPrimerNivel recorre la fuente sin analizarla y devuelve, en bytes,
// los bloques de primer nivel cerrados cuya línea empieza como inicio,
// saltando comentarios y cadenas.
func bloquesPrimerNivel(f string, inicio *regexp.Regexp) [][2]int {
	var out [][2]int
	prof, ini, inicioLinea := 0, -1, true
	for i := 0; i < len(f); i++ {
		switch {
		case strings.HasPrefix(f[i:], "//"):
			j := strings.IndexByte(f[i:], '\n')
			if j < 0 {
				return out
			}
			i += j
			inicioLinea = true
			continue
		case strings.HasPrefix(f[i:], "/*"):
			j := strings.Index(f[i+2:], "*/")
			if j < 0 {
				return out
			}
			i += j + 3
			continue
		case strings.HasPrefix(f[i:], "'''"):
			j := strings.Index(f[i+3:], "'''")
			if j < 0 {
				return out
			}
			i += j + 5
			continue
		case f[i] == '\'' || f[i] == '"' || f[i] == '`':
			q := f[i]
			j := i + 1
			for j < len(f) && f[j] != q && f[j] != '\n' {
				if f[j] == '\\' {
					j++
				}
				j++
			}
			i = j
			continue
		case f[i] == '{':
			prof++
		case f[i] == '}':
			if prof > 0 {
				prof--
			}
			if prof == 0 && ini >= 0 {
				out = append(out, [2]int{ini, i + 1})
				ini = -1
			}
		case prof == 0 && inicioLinea && inicio.MatchString(f[i:]):
			ini = i
		}
		switch f[i] {
		case '\n':
			inicioLinea = true
		case ' ', '\t', '\r':
		default:
			inicioLinea = false
		}
	}
	return out
}

func nuevoBloque(f string, ini, fin int) bloqueDBML {
	b := bloqueDBML{ini: ini, fin: fin}
	frag := f[ini:fin]
	loc := reCabeceraDBM.FindStringSubmatch(frag)
	if loc == nil {
		return b
	}
	esq, nombre := esquemaDBML, desentrecomillar(loc[1])
	if loc[2] != "" {
		esq, nombre = nombre, desentrecomillar(loc[2])
	}
	b.id = dbml.IDTabla(esq, nombre)
	cuerpo := frag[strings.IndexByte(frag, '{')+1:]
	for linea := range strings.SplitSeq(cuerpo, "\n") {
		l := strings.TrimSpace(linea)
		m := reColumnaDBML.FindStringSubmatch(l)
		if m == nil || strings.EqualFold(m[1], "note") || strings.EqualFold(m[1], "indexes") {
			continue
		}
		b.columnas = append(b.columnas, dbml.IDColumna(esq, nombre, desentrecomillar(m[1])))
	}
	return b
}

func rangoUTF16(f string, i, j int) (diagrams.Rango, bool) {
	a, err1 := text.UTF16DesdeBytes(f, i)
	b, err2 := text.UTF16DesdeBytes(f, j)
	return diagrams.Rango{Desde: a, Hasta: b}, err1 == nil && err2 == nil
}

// Fragmentos devuelve las tablas, columnas y relaciones si la fuente compila;
// si no, las tablas cerradas que no se solapan con ningún error.
func (e *EditorDBML) Fragmentos(ctx context.Context, f languages.Fuente) ([]Fragmento, error) {
	if e.an == nil {
		return nil, nil
	}
	m, diags, err := e.an.Analizar(ctx, f.Texto)
	if err != nil {
		return nil, err
	}
	var out []Fragmento
	if m != nil {
		for _, t := range m.Tablas {
			out = append(out, Fragmento{ElementoID: t.ID, Rango: t.Rango})
			for _, c := range t.Columnas {
				out = append(out, Fragmento{ElementoID: c.ID, Rango: c.Rango})
			}
		}
		for _, r := range m.Relaciones {
			if r.Rango != nil {
				out = append(out, Fragmento{ElementoID: r.ID, Rango: *r.Rango})
			}
		}
		return out, nil
	}
	for _, b := range e.aislables(f.Texto, diags) {
		r, _ := rangoUTF16(f.Texto, b.ini, b.fin)
		out = append(out, Fragmento{ElementoID: b.id, Rango: r})
		for _, c := range b.columnas {
			out = append(out, Fragmento{ElementoID: c, Rango: r})
		}
	}
	return out, nil
}

// aislables devuelve las tablas cerradas, con identificador único y sin
// errores dentro.
func (*EditorDBML) aislables(f string, diags []diagrams.Diagnostico) []bloqueDBML {
	bs := bloquesDBML(f)
	cuenta := map[diagrams.ID]int{}
	for _, b := range bs {
		cuenta[b.id]++
	}
	var out []bloqueDBML
	for _, b := range bs {
		r, ok := rangoUTF16(f, b.ini, b.fin)
		if b.id == "" || cuenta[b.id] != 1 || !ok || solapaError(diags, r.Desde, r.Hasta) {
			continue
		}
		out = append(out, b)
	}
	return out
}

// nombreFuera indica si el nombre aparece como palabra fuera de [ini, fin).
func nombreFuera(f string, ini, fin int, nombre string) bool {
	re := regexp.MustCompile(`(^|[^\p{L}\p{N}_])` + regexp.QuoteMeta(nombre) + `($|[^\p{L}\p{N}_])`)
	return re.MatchString(f[:ini]) || re.MatchString(f[fin:])
}

// proponerParcial edita una tabla aislable de una fuente que no compila: la
// analiza sola, aplica la edición de 006 sobre ella y desplaza los cambios.
// El fragmento erróneo no se toca (CA-052).
func (e *EditorDBML) proponerParcial(ctx context.Context, f string, diags []diagrams.Diagnostico, op OperacionGrafica) (CambiosDocumento, error) {
	tipo := dbml.Operacion(op.Tipo)
	if tipo == dbml.OpMover || tipo == dbml.OpRedimensionar || tipo == dbml.OpEstilo {
		return CambiosDocumento{SoloComplemento: true}, nil
	}
	if !operacionesParcialesDBML[tipo] {
		return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
	}
	var bloque *bloqueDBML
	for _, b := range e.aislables(f, diags) {
		if b.id == op.ElementoID || slices.Contains(b.columnas, op.ElementoID) {
			bloque = &b
			break
		}
	}
	if bloque == nil {
		return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
	}
	frag := f[bloque.ini:bloque.fin]
	m, _, err := e.an.Analizar(ctx, frag)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m == nil {
		return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
	}
	ed, err := edicionDBML(m, op)
	if err != nil {
		return CambiosDocumento{}, err
	}
	ed.FinDeLinea = dbml.FinDeLinea(f)
	if columnaRepetida(m, ed) {
		return CambiosDocumento{}, ambiguaDuplicado()
	}
	// Renombrar en una fuente que no se puede comprobar entera solo es seguro
	// si nada fuera de la tabla puede nombrar el elemento.
	if anterior := nombreAnterior(m, ed); anterior != "" && nombreFuera(f, bloque.ini, bloque.fin, anterior) {
		return CambiosDocumento{}, ambigua("nombre-fuera-del-fragmento")
	}
	r, err := dbml.Editar(frag, m, ed)
	if err != nil {
		return CambiosDocumento{}, traducirError(err)
	}
	nuevoFrag, err := AplicarCambios(frag, r.Cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	m2, _, err := e.an.Analizar(ctx, nuevoFrag)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m2 == nil || !comprobarDBML(m, m2, ed) {
		return CambiosDocumento{}, verificacionFallida("escena-distinta")
	}
	base, _ := text.UTF16DesdeBytes(f, bloque.ini)
	cambios := desplazar(r.Cambios, base)
	// La fuente entera sigue sin compilar, pero sin errores nuevos.
	nuevo, err := AplicarCambios(f, cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	_, diags2, err := e.an.Analizar(ctx, nuevo)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if !sinErroresNuevos(diags, diags2) {
		return CambiosDocumento{}, verificacionFallida("errores-nuevos")
	}
	return CambiosDocumento{Cambios: cambios, Regeneracion: r.RequiereConfirmacion, ExpresionesAfectadas: expresionesAfectadas(frag, m, ed)}, nil
}

func nombreAnterior(m *dbml.Modelo, ed dbml.Edicion) string {
	switch ed.Operacion {
	case dbml.OpRenombrarTabla:
		if t, ok := m.Tabla(ed.Tabla); ok {
			return t.Nombre
		}
	case dbml.OpRenombrarColumna:
		return ed.Columna
	}
	return ""
}
