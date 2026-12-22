package dbml

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Matriz de edición gráfica de DBML (D-006-2, R-005), que 010 consume. Las
// operaciones admitidas producen cambios mínimos de la fuente en unidades
// UTF-16 sobre la revisión; las de presentación solo tocan el complemento
// visual; los borrados exigen mostrar diferencias y confirmar (CA-FUENTE-01).

// Códigos de error de la edición.
const (
	CodigoEdicionNoAdmitida = "DBML-EDICION-NO-ADMITIDA"
	CodigoEdicionNoValida   = "DBML-EDICION-NO-VALIDA"
)

// Operacion de edición gráfica.
type Operacion string

// Operaciones de la matriz.
const (
	OpMover              Operacion = "mover"
	OpRedimensionar      Operacion = "redimensionar"
	OpEstilo             Operacion = "estilo"
	OpRenombrarTabla     Operacion = "renombrar-tabla"
	OpRenombrarColumna   Operacion = "renombrar-columna"
	OpCambiarTipo        Operacion = "cambiar-tipo"
	OpCambiarNulabilidad Operacion = "cambiar-nulabilidad"
	OpCambiarNota        Operacion = "cambiar-nota"
	OpCrearTabla         Operacion = "crear-tabla"
	OpCrearColumna       Operacion = "crear-columna"
	OpCrearRelacion      Operacion = "crear-relacion"
	OpBorrarTabla        Operacion = "borrar-tabla"
	OpBorrarColumna      Operacion = "borrar-columna"
	OpBorrarRelacion     Operacion = "borrar-relacion"
	OpMoverColumna       Operacion = "mover-columna"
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

// Matriz devuelve la matriz de edición de D-006-2.
func Matriz() []Capacidad {
	return []Capacidad{
		{OpMover, Admitida, "complemento", ""},
		{OpRedimensionar, Admitida, "complemento", ""},
		{OpEstilo, Admitida, "complemento", ""},
		{OpRenombrarTabla, Admitida, "edicion-minima", ""},
		{OpRenombrarColumna, Admitida, "edicion-minima", ""},
		{OpCambiarTipo, Admitida, "edicion-minima", ""},
		{OpCambiarNulabilidad, Admitida, "edicion-minima", ""},
		{OpCambiarNota, Admitida, "edicion-minima", ""},
		{OpCrearTabla, Admitida, "insercion-final", ""},
		{OpCrearColumna, Admitida, "insercion-final-bloque", ""},
		{OpCrearRelacion, Admitida, "insercion-ref", ""},
		{OpBorrarTabla, AdmitidaConDiferencias, "borrado-confirmado", ""},
		{OpBorrarColumna, AdmitidaConDiferencias, "borrado-confirmado", ""},
		{OpBorrarRelacion, AdmitidaConDiferencias, "borrado-confirmado", ""},
		{OpMoverColumna, NoAdmitida, "", "ambigua"},
	}
}

// Cambio de la fuente (el de 004).
type Cambio = languages.Cambio

// ColumnaNueva para crear tablas.
type ColumnaNueva struct {
	Nombre   string
	TipoDato string
	PK       bool
}

// Edicion es una operación con sus datos. Cada operación usa los campos que
// necesita.
type Edicion struct {
	Operacion    Operacion
	Tabla        diagrams.ID
	Columna      string
	Relacion     diagrams.ID
	Esquema      string
	Nombre       string
	TipoDato     string
	Nulable      *bool
	Nota         string
	Columnas     []ColumnaNueva
	Origen       Extremo
	Destino      Extremo
	Cardinalidad string
	// FinDeLinea de las inserciones; vacío, el de la fuente. Lo indica quien
	// edita un fragmento de una fuente mayor.
	FinDeLinea string
}

// FinDeLinea devuelve «\r\n» si la mayoría de las líneas de s acaban así y
// «\n» en otro caso.
func FinDeLinea(s string) string {
	if crlf := strings.Count(s, "\r\n"); crlf > strings.Count(s, "\n")-crlf {
		return "\r\n"
	}
	return "\n"
}

// Resultado de una edición: los cambios no se solapan.
type Resultado struct {
	Cambios []Cambio
	// RequiereConfirmacion: la interfaz muestra las diferencias y pide
	// confirmación antes de aplicar (borrados y renombrado con menciones).
	RequiereConfirmacion bool
	// SoloComplemento: la operación no cambia la fuente.
	SoloComplemento bool
}

func noValida(campo string) error {
	return validation.Nuevo(CodigoEdicionNoValida, map[string]string{"campo": campo})
}

var (
	reIdentSimple = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reTipoDato    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*(\(\s*[0-9]+(\s*,\s*[0-9]+)*\s*\))?(\[[0-9]*\])*$`)
	identPat      = `(?:"(?:[^"\\]|\\.)*"|[\p{L}\p{N}_]+)`
	reCabecera    = regexp.MustCompile(`^(?i:table)\s+(` + identPat + `)(?:\s*\.\s*(` + identPat + `))?`)
	reColumna     = regexp.MustCompile(`^(` + identPat + `)\s+((?:"(?:[^"\\]|\\.)*"|[^\s\[("])+(?:\s*\([^)]*\))?(?:\[[0-9]*\])*)`)
	reRefLinea    = regexp.MustCompile(`^(?i:ref)\b`)
)

// identificador escribe un nombre DBML, entre comillas si hace falta.
func identificador(n string) string {
	if reIdentSimple.MatchString(n) {
		return n
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(n) + `"`
}

func nombreValido(n string) bool {
	return n != "" && len(n) <= diagrams.MaxParametro && !strings.ContainsFunc(n, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

// editor localiza fragmentos de la fuente en bytes y los devuelve como
// cambios en UTF-16.
type editor struct {
	f   string
	m   *Modelo
	err error
}

func (e *editor) bytes(r diagrams.Rango) (int, int) {
	i, err1 := text.BytesDesdeUTF16(e.f, r.Desde)
	j, err2 := text.BytesDesdeUTF16(e.f, r.Hasta)
	if err1 != nil || err2 != nil {
		e.fallo("rango")
		return 0, 0
	}
	return i, j
}

func (e *editor) fallo(campo string) {
	if e.err == nil {
		e.err = noValida(campo)
	}
}

func (e *editor) cambio(i, j int, texto string) Cambio {
	a, err1 := text.UTF16DesdeBytes(e.f, i)
	b, err2 := text.UTF16DesdeBytes(e.f, j)
	if err1 != nil || err2 != nil {
		e.fallo("rango")
	}
	return Cambio{Desde: a, Hasta: b, Texto: texto}
}

func (e *editor) tabla(id diagrams.ID) *Tabla {
	t, ok := e.m.Tabla(id)
	if !ok {
		e.fallo("tabla")
		return &Tabla{}
	}
	return t
}

func (e *editor) columna(t *Tabla, nombre string) *Columna {
	for i := range t.Columnas {
		if t.Columnas[i].Nombre == nombre {
			return &t.Columnas[i]
		}
	}
	e.fallo("columna")
	return &Columna{}
}

// sinComentarios sustituye por espacios los comentarios de un fragmento,
// sin cambiar su longitud ni los saltos de línea, para localizar nombre,
// tipo y ajustes sin confundirlos con lo comentado. Las cadenas y los
// identificadores entrecomillados se conservan.
func sinComentarios(s string) string {
	b := []byte(s)
	blanquear := func(i, j int) {
		for ; i < j; i++ {
			if b[i] != '\n' && b[i] != '\r' {
				b[i] = ' '
			}
		}
	}
	// hasta devuelve el final del primer cierre a partir de desde, o el del texto.
	hasta := func(desde int, cierre string) int {
		if k := strings.Index(s[desde:], cierre); k >= 0 {
			return desde + k + len(cierre)
		}
		return len(s)
	}
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "//"):
			j := hasta(i, "\n")
			blanquear(i, j)
			i = j - 1
		case strings.HasPrefix(s[i:], "/*"):
			j := hasta(i+2, "*/")
			blanquear(i, j)
			i = j - 1
		case strings.HasPrefix(s[i:], "'''"):
			i = hasta(i+3, "'''") - 1
		case s[i] == '\'' || s[i] == '"' || s[i] == '`':
			q := s[i]
			for i++; i < len(s) && s[i] != q; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		}
	}
	return string(b)
}

// lineaCompleta amplía [i, j) a las líneas enteras si solo hay espacios
// antes y después, incluido el salto de línea final.
func (e *editor) lineaCompleta(i, j int) (int, int) {
	a := i
	for a > 0 && (e.f[a-1] == ' ' || e.f[a-1] == '\t') {
		a--
	}
	if a > 0 && e.f[a-1] != '\n' {
		a = i
	}
	b := j
	for b < len(e.f) && (e.f[b] == ' ' || e.f[b] == '\t' || e.f[b] == '\r') {
		b++
	}
	switch {
	case b < len(e.f) && e.f[b] == '\n':
		b++
	case b < len(e.f):
		b = j
	}
	return a, b
}

// ajustes localiza el bloque [ ... ] de una columna: sus límites en bytes
// (fin incluye «]») y sus elementos. Sin bloque, ini = -1 e inserta indica
// dónde añadirlo.
type ajustes struct {
	ini, fin, inserta int
	items             []string
	// pos guarda el inicio y el fin en bytes de cada elemento.
	pos [][2]int
}

func (e *editor) ajustesDe(c *Columna) ajustes {
	i, j := e.bytes(c.Rango)
	frag := sinComentarios(e.f[i:j])
	loc := reColumna.FindStringSubmatchIndex(frag)
	if loc == nil {
		e.fallo("columna")
		return ajustes{ini: -1}
	}
	resto := loc[1]
	k := strings.IndexByte(frag[resto:], '[')
	if k < 0 {
		return ajustes{ini: -1, inserta: i + resto}
	}
	ini := i + resto + k
	a := ajustes{ini: ini}
	desde := ini + 1
	cerrar := func(p int) {
		crudo := e.f[desde:p]
		if s := strings.TrimSpace(crudo); s != "" {
			off := desde + strings.Index(crudo, s)
			a.items = append(a.items, s)
			a.pos = append(a.pos, [2]int{off, off + len(s)})
		}
		desde = p + 1
	}
	comilla := byte(0)
	for p := ini + 1; p < j; p++ {
		ch := frag[p-i]
		switch {
		case comilla != 0 && ch == '\\':
			p++ // carácter escapado
		case comilla != 0:
			if ch == comilla {
				comilla = 0
			}
		case ch == '\'' || ch == '"' || ch == '`':
			comilla = ch
		case ch == ',':
			cerrar(p)
		case ch == ']':
			cerrar(p)
			a.fin = p + 1
			return a
		}
	}
	e.fallo("ajustes")
	return ajustes{ini: -1}
}

func claveAjuste(item string) string {
	k, _, _ := strings.Cut(item, ":")
	return strings.ToLower(strings.Join(strings.Fields(k), " "))
}

// reescribir devuelve el cambio que sustituye el bloque de ajustes.
func (e *editor) reescribir(a ajustes, items []string) Cambio {
	switch {
	case a.ini < 0 && len(items) == 0:
		return e.cambio(a.inserta, a.inserta, "")
	case a.ini < 0:
		return e.cambio(a.inserta, a.inserta, " ["+strings.Join(items, ", ")+"]")
	case len(items) == 0:
		ini := a.ini
		for ini > 0 && (e.f[ini-1] == ' ' || e.f[ini-1] == '\t') {
			ini--
		}
		return e.cambio(ini, a.fin, "")
	}
	return e.cambio(a.ini, a.fin, "["+strings.Join(items, ", ")+"]")
}

// Editar calcula los cambios de una edición gráfica sobre la fuente de la
// que se obtuvo m. No modifica nada.
func Editar(fuente string, m *Modelo, op Edicion) (Resultado, error) {
	e := &editor{f: fuente, m: m}
	var r Resultado
	switch op.Operacion {
	case OpMover, OpRedimensionar, OpEstilo:
		return Resultado{SoloComplemento: true}, nil
	case OpMoverColumna:
		return Resultado{}, validation.Nuevo(CodigoEdicionNoAdmitida, map[string]string{"motivo": "ambigua"})
	case OpRenombrarTabla:
		r.Cambios = e.renombrarTabla(op)
	case OpRenombrarColumna:
		r.Cambios = e.renombrarColumna(op)
		// Con menciones fuera de la definición se muestran las diferencias.
		r.RequiereConfirmacion = len(r.Cambios) > 1
	case OpCambiarTipo:
		r.Cambios = e.cambiarTipo(op)
	case OpCambiarNulabilidad:
		r.Cambios = e.cambiarNulabilidad(op)
	case OpCambiarNota:
		r.Cambios = e.cambiarNota(op)
	case OpCrearTabla:
		r.Cambios = e.crearTabla(op)
	case OpCrearColumna:
		r.Cambios = e.crearColumna(op)
	case OpCrearRelacion:
		r.Cambios = e.crearRelacion(op)
	case OpBorrarTabla, OpBorrarColumna, OpBorrarRelacion:
		r.Cambios = e.borrar(op)
		r.RequiereConfirmacion = true
	default:
		return Resultado{}, noValida("operacion")
	}
	if e.err != nil {
		return Resultado{}, e.err
	}
	return r, nil
}

func (e *editor) renombrarTabla(op Edicion) []Cambio {
	if !nombreValido(op.Nombre) {
		e.fallo("nombre")
		return nil
	}
	t := e.tabla(op.Tabla)
	if e.err != nil {
		return nil
	}
	i, j := e.bytes(t.Rango)
	loc := reCabecera.FindStringSubmatchIndex(e.f[i:j])
	if loc == nil {
		e.fallo("tabla")
		return nil
	}
	a, b := loc[2], loc[3]
	if loc[4] >= 0 {
		a, b = loc[4], loc[5]
	}
	return []Cambio{e.cambio(i+a, i+b, identificador(op.Nombre))}
}

func (e *editor) partesColumna(op Edicion) (int, []int) {
	t := e.tabla(op.Tabla)
	if e.err != nil {
		return 0, nil
	}
	c := e.columna(t, op.Columna)
	if e.err != nil {
		return 0, nil
	}
	i, j := e.bytes(c.Rango)
	loc := reColumna.FindStringSubmatchIndex(sinComentarios(e.f[i:j]))
	if loc == nil {
		e.fallo("columna")
	}
	return i, loc
}

func (e *editor) renombrarColumna(op Edicion) []Cambio {
	if !nombreValido(op.Nombre) {
		e.fallo("nombre")
		return nil
	}
	i, loc := e.partesColumna(op)
	if e.err != nil {
		return nil
	}
	def := e.cambio(i+loc[2], i+loc[3], identificador(op.Nombre))
	t := e.tabla(op.Tabla)
	cambios := append(e.menciones(e.columna(t, op.Columna), op.Nombre), def)
	slices.SortFunc(cambios, func(a, b Cambio) int { return a.Desde - b.Desde })
	return cambios
}

func (e *editor) cambiarTipo(op Edicion) []Cambio {
	if !reTipoDato.MatchString(op.TipoDato) {
		e.fallo("tipo")
		return nil
	}
	i, loc := e.partesColumna(op)
	if e.err != nil {
		return nil
	}
	return []Cambio{e.cambio(i+loc[4], i+loc[5], op.TipoDato)}
}

func (e *editor) cambiarAjuste(op Edicion, quitar []string, anadir string) []Cambio {
	t := e.tabla(op.Tabla)
	if e.err != nil {
		return nil
	}
	c := e.columna(t, op.Columna)
	if e.err != nil {
		return nil
	}
	a := e.ajustesDe(c)
	if e.err != nil {
		return nil
	}
	var items []string
	if anadir != "" {
		items = append(items, anadir)
	}
	for _, it := range a.items {
		if !slices.Contains(quitar, claveAjuste(it)) {
			items = append(items, it)
		}
	}
	return []Cambio{e.reescribir(a, items)}
}

func (e *editor) cambiarNulabilidad(op Edicion) []Cambio {
	if op.Nulable == nil {
		e.fallo("nulable")
		return nil
	}
	anadir := "not null"
	if *op.Nulable {
		anadir = ""
	}
	return e.cambiarAjuste(op, []string{"not null", "null"}, anadir)
}

func (e *editor) cambiarNota(op Edicion) []Cambio {
	if strings.ContainsAny(op.Nota, "\r\n") || len(op.Nota) > 4096 {
		e.fallo("nota")
		return nil
	}
	anadir := ""
	if op.Nota != "" {
		anadir = "note: '" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(op.Nota) + "'"
	}
	return e.cambiarAjuste(op, []string{"note"}, anadir)
}

func lineaColumna(c ColumnaNueva) string {
	l := identificador(c.Nombre) + " " + c.TipoDato
	if c.PK {
		l += " [pk]"
	}
	return l
}

func columnaNuevaValida(c ColumnaNueva) bool {
	return nombreValido(c.Nombre) && reTipoDato.MatchString(c.TipoDato)
}

func (e *editor) crearTabla(op Edicion) []Cambio {
	if !nombreValido(op.Nombre) || (op.Esquema != "" && !nombreValido(op.Esquema)) || len(op.Columnas) == 0 {
		e.fallo("tabla")
		return nil
	}
	nl := finDeLinea(e.f, op)
	var b strings.Builder
	if e.f != "" && !strings.HasSuffix(e.f, "\n") {
		b.WriteString(nl)
	}
	if e.f != "" {
		b.WriteString(nl)
	}
	b.WriteString("Table ")
	if op.Esquema != "" && op.Esquema != esquemaPorDefecto {
		b.WriteString(identificador(op.Esquema) + ".")
	}
	b.WriteString(identificador(op.Nombre) + " {" + nl)
	for _, c := range op.Columnas {
		if !columnaNuevaValida(c) {
			e.fallo("columnas")
			return nil
		}
		b.WriteString("  " + lineaColumna(c) + nl)
	}
	b.WriteString("}" + nl)
	return []Cambio{e.cambio(len(e.f), len(e.f), b.String())}
}

func (e *editor) crearColumna(op Edicion) []Cambio {
	c := ColumnaNueva{Nombre: op.Nombre, TipoDato: op.TipoDato}
	if !columnaNuevaValida(c) {
		e.fallo("columna")
		return nil
	}
	t := e.tabla(op.Tabla)
	if e.err != nil {
		return nil
	}
	i, j := e.bytes(t.Rango)
	cierre := i + strings.LastIndexByte(e.f[i:j], '}')
	if cierre < i {
		e.fallo("tabla")
		return nil
	}
	sangria := "  "
	if len(t.Columnas) > 0 {
		ci, _ := e.bytes(t.Columnas[0].Rango)
		a := ci
		for a > 0 && (e.f[a-1] == ' ' || e.f[a-1] == '\t') {
			a--
		}
		if a == 0 || e.f[a-1] == '\n' {
			sangria = e.f[a:ci]
		}
	}
	nl := finDeLinea(e.f, op)
	a := cierre
	for a > i && (e.f[a-1] == ' ' || e.f[a-1] == '\t') {
		a--
	}
	if e.f[a-1] == '\n' {
		return []Cambio{e.cambio(a, a, sangria+lineaColumna(c)+nl)}
	}
	return []Cambio{e.cambio(cierre, cierre, nl+sangria+lineaColumna(c)+nl)}
}

func (e *editor) referencia(x Extremo) string {
	t := e.tabla(x.Tabla)
	if e.err != nil || len(x.Columnas) == 0 {
		e.fallo("extremo")
		return ""
	}
	for _, c := range x.Columnas {
		e.columna(t, c)
	}
	s := identificador(t.Nombre)
	if t.Esquema != esquemaPorDefecto {
		s = identificador(t.Esquema) + "." + s
	}
	if len(x.Columnas) == 1 {
		return s + "." + identificador(x.Columnas[0])
	}
	cols := make([]string, len(x.Columnas))
	for i, c := range x.Columnas {
		cols[i] = identificador(c)
	}
	return s + ".(" + strings.Join(cols, ", ") + ")"
}

func (e *editor) crearRelacion(op Edicion) []Cambio {
	signo, ok := map[string]string{"": ">", "N:1": ">", "1:1": "-", "N:M": "<>"}[op.Cardinalidad]
	if !ok {
		e.fallo("cardinalidad")
		return nil
	}
	o, d := e.referencia(op.Origen), e.referencia(op.Destino)
	if e.err != nil {
		return nil
	}
	nl := finDeLinea(e.f, op)
	prefijo := ""
	if e.f != "" && !strings.HasSuffix(e.f, "\n") {
		prefijo = nl
	}
	return []Cambio{e.cambio(len(e.f), len(e.f), prefijo+"Ref: "+o+" "+signo+" "+d+nl)}
}

// borrar elimina el objeto y, para que la fuente siga compilando, lo que lo
// nombra: las relaciones (las Ref de línea propia se borran enteras y las
// referencias en línea se quitan de los ajustes de su columna), los índices de
// una columna y las entradas de grupo de una tabla (RF-055g).
func (e *editor) borrar(op Edicion) []Cambio {
	var bloque [2]int
	var arrastre [][2]int // índices y entradas de grupo
	afecta := func(Relacion) bool { return false }
	switch op.Operacion {
	case OpBorrarTabla:
		t := e.tabla(op.Tabla)
		if e.err != nil {
			return nil
		}
		bloque[0], bloque[1] = e.lineaCompleta(e.bytes(t.Rango))
		arrastre = e.entradasDeGrupo(t)
		afecta = func(r Relacion) bool { return r.Origen.Tabla == t.ID || r.Destino.Tabla == t.ID }
	case OpBorrarColumna:
		t := e.tabla(op.Tabla)
		if e.err != nil {
			return nil
		}
		c := e.columna(t, op.Columna)
		if e.err != nil {
			return nil
		}
		if len(t.Columnas) == 1 {
			// DBML no admite una tabla sin columnas.
			e.err = validation.Nuevo(CodigoEdicionNoAdmitida, map[string]string{"motivo": "tabla-sin-columnas"})
			return nil
		}
		bloque[0], bloque[1] = e.lineaCompleta(e.bytes(c.Rango))
		reciben := e.m.TablasConColumna(c)
		arrastre = e.indicesCon(reciben, c.Nombre)
		usa := func(x Extremo) bool { return reciben[x.Tabla] && slices.Contains(x.Columnas, c.Nombre) }
		afecta = func(r Relacion) bool { return usa(r.Origen) || usa(r.Destino) }
	case OpBorrarRelacion:
		i := slices.IndexFunc(e.m.Relaciones, func(r Relacion) bool { return r.ID == op.Relacion })
		if i < 0 {
			e.fallo("relacion")
			return nil
		}
		bloque = [2]int{-1, -1}
		afecta = func(r Relacion) bool { return r.ID == op.Relacion }
	}
	var cambios []Cambio
	if bloque[0] >= 0 {
		cambios = append(cambios, e.cambio(bloque[0], bloque[1], ""))
	}
	for _, x := range arrastre {
		if x[0] >= bloque[0] && x[1] <= bloque[1] {
			continue // se va con el bloque
		}
		a, b := e.entrada(x[0], x[1])
		cambios = append(cambios, e.cambio(a, b, ""))
	}
	enLinea := map[diagrams.ID][][2]int{} // columna → rangos en bytes de las referencias que se quitan
	columnas := map[diagrams.ID]*Columna{}
	for _, r := range e.m.Relaciones {
		if !afecta(r) || r.Rango == nil {
			continue
		}
		i, j := e.bytes(*r.Rango)
		if bloque[0] >= 0 && i >= bloque[0] && j <= bloque[1] {
			continue // se va con el bloque
		}
		// Dentro de una columna es una referencia en línea, aunque su «ref:»
		// empiece una línea de unos ajustes repartidos en varias.
		c := e.columnaQueContiene(i, j)
		if c == nil {
			if !reRefLinea.MatchString(e.f[i:j]) {
				e.fallo("relacion")
				return nil
			}
			a, b := e.lineaCompleta(i, j)
			cambios = append(cambios, e.cambio(a, b, ""))
			continue
		}
		columnas[c.ID] = c
		enLinea[c.ID] = append(enLinea[c.ID], [2]int{i, j})
	}
	for id, quitar := range enLinea {
		a := e.ajustesDe(columnas[id])
		var items []string
		for k, it := range a.items {
			solapa := slices.ContainsFunc(quitar, func(q [2]int) bool { return a.pos[k][0] < q[1] && q[0] < a.pos[k][1] })
			if !solapa {
				items = append(items, it)
			}
		}
		cambios = append(cambios, e.reescribir(a, items))
	}
	slices.SortFunc(cambios, func(a, b Cambio) int { return a.Desde - b.Desde })
	return cambios
}

func (e *editor) columnaQueContiene(i, j int) *Columna {
	for ti := range e.m.Tablas {
		for ci := range e.m.Tablas[ti].Columnas {
			c := &e.m.Tablas[ti].Columnas[ci]
			a, b := e.bytes(c.Rango)
			if a <= i && j <= b {
				return c
			}
		}
	}
	return nil
}
