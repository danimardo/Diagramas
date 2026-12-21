package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

// ErrUso es un error de parámetros: se detecta antes de leer entradas y
// devuelve el código 2 (RF-118).
type ErrUso struct{ Motivo string }

func (e *ErrUso) Error() string { return e.Motivo }

func uso(formato string, a ...any) *ErrUso { return &ErrUso{Motivo: fmt.Sprintf(formato, a...)} }

// MensajeEscritorio es el motivo de las órdenes reservadas (RF-066).
const MensajeEscritorio = "Disponible solo en la aplicación de escritorio"

// CodigoDeError devuelve el código de salida de un error del análisis.
func CodigoDeError(err error) int {
	if err == nil {
		return CodigoCorrecto
	}
	if _, ok := errors.AsType[*ErrUso](err); ok {
		return CodigoParametros
	}
	return CodigoFallo
}

type tipoOpcion int

const (
	tBool    tipoOpcion = iota // sin valor
	tTexto                     // un valor
	tEntero                    // un entero
	tLista                     // se repite; cada aparición añade un valor
	tListaCS                   // se repite y admite «a,b»
)

// DefOpcion describe una opción de una orden. De la tabla salen el análisis
// y la ayuda, de modo que cada opción documentada existe (D-012-1).
type DefOpcion struct {
	Nombre    string
	Tipo      tipoOpcion
	Argumento string // nombre del valor en la ayuda
	Ayuda     string
}

// DefOrden describe una orden.
type DefOrden struct {
	Nombre  string
	Uso     string
	Resumen string
}

var ordenes = []DefOrden{
	{"export", "diagramas-cli export <entradas…> --out <carpeta> [opciones]", "Exporta documentos y carpetas a imágenes, PDF, HTML, Markdown, fuente o Draw.io."},
	{"convert", "diagramas-cli convert <entrada>… --to <sintaxis|dialecto> --out <ruta|carpeta> [--aceptar-perdidas] [--fail-fast] [--json]", "Convierte secuencias a otra sintaxis o DBML a DDL; con varias entradas, --out es una carpeta."},
	{"policy", "diagramas-cli policy check | refresh | import <archivo>", "Consulta, actualiza o importa la política de versión mínima."},
	{"version", "diagramas-cli version", "Muestra la versión."},
	{"help", "diagramas-cli help [orden]", "Muestra la ayuda."},
	{"diagnostico", "diagramas-cli diagnostico --out <ruta>", "Escribe un informe de diagnóstico sin datos de los documentos."},
}

var reservadas = []string{"db", "compare", "migrate"}

var opcionesComunes = []DefOpcion{
	{"json", tBool, "", "Escribe el informe en JSON por la salida estándar."},
	{"verbose", tBool, "", "Escribe diagnóstico en la salida de errores."},
	{"log-format", tTexto, "text|json", "Formato del diagnóstico."},
	{"log-file", tTexto, "ruta", "Copia el diagnóstico a un archivo."},
}

var opcionesExport = []DefOpcion{
	{"out", tTexto, "carpeta", "Carpeta de salida (obligatoria)."},
	{"format", tListaCS, "png,svg,pdf,…", "Formatos: " + strings.Join(FormatosExport, ", ") + "."},
	{"profile", tTexto, "nombre", "Perfil de exportación."},
	{"recursive", tBool, "", "Recorre las subcarpetas."},
	{"include", tLista, "patrón", "Incluye solo los archivos que casen (repetible)."},
	{"exclude", tLista, "patrón", "Excluye los archivos y carpetas que casen (repetible)."},
	{"max-depth", tEntero, "n", "Profundidad máxima del recorrido."},
	{"flatten", tBool, "", "No conserva la estructura de carpetas."},
	{"combine", tBool, "", "Salida conjunta (consolidados)."},
	{"group-by", tTexto, "format", "Agrupa las salidas por formato."},
	{"name-template", tTexto, "plantilla", "Plantilla de nombre: {name} {project} {folder} {type} {format} {date} {time} {index}."},
	{"collision", tTexto, "error|number|folder|hash", "Qué hacer con los nombres repetidos del lote."},
	{"overwrite", tBool, "", "Sustituye los destinos existentes."},
	{"skip-existing", tBool, "", "Omite los destinos existentes."},
	{"rename", tBool, "", "Renombra con sufijo si el destino existe."},
	{"update", tBool, "", "Regenera solo lo cambiado (manifiesto .diagramas-export.json)."},
	{"on-conflict", tTexto, "rename|overwrite", "Con --update, qué hacer con una salida ajena o modificada."},
	{"page-size", tTexto, "tamaño", "Tamaño de página."},
	{"orientation", tTexto, "orientación", "Orientación de página."},
	{"fit", tBool, "", "Ajusta a una página (incompatible con --tile y --scale)."},
	{"tile", tBool, "", "Reparte en varias páginas."},
	{"scale", tTexto, "factor", "Escala."},
	{"min-font-size", tEntero, "7–14", "Tamaño mínimo de letra."},
	{"width", tEntero, "px", "Ancho de la imagen."},
	{"height", tEntero, "px", "Alto de la imagen."},
	{"dpi", tEntero, "n", "Resolución."},
	{"quality", tEntero, "n", "Calidad de JPEG y WebP."},
	{"background", tTexto, "color", "Fondo."},
	{"theme", tTexto, "tema", "Tema de la imagen («actual» no se admite)."},
	{"include-source", tBool, "", "Incluye la fuente en la salida cuando el formato lo admite."},
	{"allow-partial", tBool, "", "Admite salidas incompletas (se marcan como tales)."},
	{"strict", tBool, "", "Convierte en fallo lo incompleto o ilegible."},
	{"fail-fast", tBool, "", "Se detiene tras el primer fallo."},
	{"dry-run", tBool, "", "Calcula el plan sin escribir."},
	{"allow-read", tLista, "ruta", "Amplía las raíces de lectura (repetible)."},
	{"use-local-settings", tBool, "", "Aplica los ajustes locales (RF-047)."},
}

var opcionesConvert = []DefOpcion{
	{"to", tTexto, "sintaxis|dialecto", "Destino: diagrams, mermaid, plantuml o un dialecto SQL (sqlite)."},
	{"out", tTexto, "ruta", "Archivo de salida, o carpeta con varias entradas (obligatorio)."},
	{"fail-fast", tBool, "", "Se detiene tras el primer resultado que no sea completo."},
	{"aceptar-perdidas", tBool, "", "Acepta las pérdidas de la conversión de secuencias."},
}

var opcionesDiagnostico = []DefOpcion{{"out", tTexto, "ruta", "Archivo del informe (obligatorio)."}}

// FormatosExport son los identificadores de formato de --format.
var FormatosExport = []string{"png", "svg", "pdf", "jpeg", "webp", "markdown", "html", "fuente", "drawio"}

// Ordenes devuelve la tabla de órdenes.
func Ordenes() []DefOrden { return slices.Clone(ordenes) }

// OpcionesDe devuelve las opciones de una orden.
func OpcionesDe(orden string) []DefOpcion {
	switch orden {
	case "export":
		return slices.Concat(opcionesExport, opcionesComunes)
	case "convert":
		return slices.Concat(opcionesConvert, []DefOpcion{opcionesComunes[0]})
	case "diagnostico":
		return slices.Clone(opcionesDiagnostico)
	}
	return nil
}

// Ayuda genera la ayuda general o la de una orden desde la tabla. Una orden
// desconocida devuelve "".
func Ayuda(orden string) string {
	var b strings.Builder
	if orden == "" {
		b.WriteString("diagramas-cli: conversión y exportación sin interfaz.\n\nÓrdenes:\n")
		for _, o := range ordenes {
			fmt.Fprintf(&b, "  %-12s %s\n", o.Nombre, o.Resumen)
		}
		b.WriteString("\nUse «diagramas-cli help <orden>» para ver sus opciones.\n")
		b.WriteString("Códigos de salida: 0 correcto, 1 fallo, 2 parámetros, 3 requiere decisión, 4 versión inferior a la mínima.\n")
		return b.String()
	}
	i := slices.IndexFunc(ordenes, func(o DefOrden) bool { return o.Nombre == orden })
	if i < 0 {
		return ""
	}
	fmt.Fprintf(&b, "%s\n\n%s\n", ordenes[i].Uso, ordenes[i].Resumen)
	if ops := OpcionesDe(orden); len(ops) > 0 {
		b.WriteString("\nOpciones:\n")
		for _, o := range ops {
			cab := "--" + o.Nombre
			if o.Argumento != "" {
				cab += " <" + o.Argumento + ">"
			}
			fmt.Fprintf(&b, "  %-34s %s\n", cab, o.Ayuda)
		}
	}
	return b.String()
}

// Opciones son los valores que escribió la persona, por nombre.
type Opciones struct {
	valores map[string][]string
	tipos   map[string]tipoOpcion
}

// Establecida indica si la opción apareció en la línea de órdenes.
func (o Opciones) Establecida(n string) bool { _, ok := o.valores[n]; return ok }

// Bool devuelve el valor de una opción sin argumento.
func (o Opciones) Bool(n string) bool {
	v := o.valores[n]
	if len(v) == 0 {
		return false
	}
	b, err := strconv.ParseBool(v[len(v)-1])
	return err == nil && b
}

// Texto devuelve el último valor de la opción o "".
func (o Opciones) Texto(n string) string {
	v := o.valores[n]
	if len(v) == 0 {
		return ""
	}
	return v[len(v)-1]
}

// Entero devuelve el valor numérico y si estaba establecido.
func (o Opciones) Entero(n string) (int, bool) {
	v := o.valores[n]
	if len(v) == 0 {
		return 0, false
	}
	x, err := strconv.Atoi(v[len(v)-1])
	return x, err == nil
}

// Lista devuelve todos los valores de una opción repetible.
func (o Opciones) Lista(n string) []string { return slices.Clone(o.valores[n]) }

// Nombres devuelve las opciones establecidas, ordenadas.
func (o Opciones) Nombres() []string {
	var ns []string
	for n := range o.valores {
		ns = append(ns, n)
	}
	slices.Sort(ns)
	return ns
}

// Invocacion es la línea de órdenes analizada (data-model.md).
type Invocacion struct {
	Orden      string
	Subcomando string
	Entradas   []string
	Opciones   Opciones
}

type valorOpcion struct {
	def  DefOpcion
	dest *Opciones
	err  *error
}

func (v *valorOpcion) String() string { return "" }

func (v *valorOpcion) IsBoolFlag() bool { return v.def.Tipo == tBool }

func (v *valorOpcion) Set(s string) error {
	n := v.def.Nombre
	switch v.def.Tipo {
	case tBool:
		if _, err := strconv.ParseBool(s); err != nil {
			*v.err = uso("--%s no admite el valor %q", n, s)
			return *v.err
		}
		v.dest.valores[n] = []string{s}
	case tEntero:
		if _, err := strconv.Atoi(s); err != nil {
			*v.err = uso("--%s: valor no numérico", n)
			return *v.err
		}
		v.dest.valores[n] = []string{s}
	case tTexto:
		v.dest.valores[n] = []string{s}
	case tLista:
		v.dest.valores[n] = append(v.dest.valores[n], s)
	case tListaCS:
		for p := range strings.SplitSeq(s, ",") {
			if p = strings.TrimSpace(p); p != "" {
				v.dest.valores[n] = append(v.dest.valores[n], p)
			}
		}
		if _, ok := v.dest.valores[n]; !ok {
			v.dest.valores[n] = []string{}
		}
	}
	return nil
}

// Analizar interpreta la línea de órdenes (sin el nombre del programa) y
// valida las combinaciones. Un error es siempre *ErrUso (código 2).
func Analizar(args []string) (*Invocacion, error) {
	if len(args) == 0 {
		return nil, uso("falta la orden; use «diagramas-cli help»")
	}
	orden, resto := args[0], args[1:]
	switch orden {
	case "-h", "--help", "-help":
		return &Invocacion{Orden: "help", Entradas: resto[:min(len(resto), 1)]}, nil
	case "--version", "-version":
		return &Invocacion{Orden: "version"}, nil
	}
	if slices.Contains(reservadas, orden) {
		return nil, uso("%s: %s", orden, MensajeEscritorio)
	}
	if !slices.ContainsFunc(ordenes, func(o DefOrden) bool { return o.Nombre == orden }) {
		return nil, uso("orden desconocida %q; use «diagramas-cli help»", orden)
	}
	inv := &Invocacion{Orden: orden}
	if orden == "policy" {
		if len(resto) == 0 {
			return nil, uso("policy necesita check, refresh o import <archivo>")
		}
		inv.Subcomando, resto = resto[0], resto[1:]
		if !slices.Contains([]string{"check", "refresh", "import"}, inv.Subcomando) {
			return nil, uso("policy %s: subcomando desconocido", inv.Subcomando)
		}
	}
	if slices.Contains(resto, "-h") || slices.Contains(resto, "--help") {
		return &Invocacion{Orden: "help", Entradas: []string{orden}}, nil
	}
	opts, entradas, err := analizarOpciones(orden, resto)
	if err != nil {
		return nil, err
	}
	inv.Opciones, inv.Entradas = opts, entradas
	if err := validar(inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func analizarOpciones(orden string, args []string) (Opciones, []string, error) {
	opts := Opciones{valores: map[string][]string{}, tipos: map[string]tipoOpcion{}}
	var errValor error
	fs := flag.NewFlagSet(orden, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	for _, d := range OpcionesDe(orden) {
		fs.Var(&valorOpcion{def: d, dest: &opts, err: &errValor}, d.Nombre, d.Ayuda)
		opts.tipos[d.Nombre] = d.Tipo
	}
	var entradas []string
	for len(args) > 0 {
		if args[0] == "--" {
			entradas = append(entradas, args[1:]...)
			break
		}
		if err := fs.Parse(args); err != nil {
			if errValor != nil {
				return opts, nil, errValor
			}
			if m, ok := strings.CutPrefix(err.Error(), "flag provided but not defined: "); ok {
				return opts, nil, uso("opción desconocida --%s en %s", strings.TrimLeft(m, "-"), orden)
			}
			if m, ok := strings.CutPrefix(err.Error(), "flag needs an argument: "); ok {
				return opts, nil, uso("la opción --%s necesita un valor", strings.TrimLeft(m, "-"))
			}
			return opts, nil, uso("%v", err)
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		if n := len(args) - len(rest); n > 0 && args[n-1] == "--" {
			// flag consumió el «--»: todo lo que sigue son entradas.
			entradas = append(entradas, rest...)
			break
		}
		entradas = append(entradas, rest[0])
		args = rest[1:]
	}
	return opts, entradas, nil
}

// Políticas de destino, mutuamente excluyentes (RF-025).
var politicasDestino = []string{"overwrite", "skip-existing", "rename", "update"}

func validar(inv *Invocacion) error {
	o := inv.Opciones
	switch inv.Orden {
	case "version":
		if len(inv.Entradas) > 0 {
			return uso("version no admite argumentos")
		}
	case "help":
		if len(inv.Entradas) > 1 {
			return uso("help admite una sola orden")
		}
	case "diagnostico":
		if len(inv.Entradas) > 0 {
			return uso("diagnostico no admite entradas; use --out")
		}
		if o.Texto("out") == "" {
			return uso("diagnostico necesita --out <ruta>")
		}
	case "policy":
		if err := validarPolitica(inv); err != nil {
			return err
		}
	case "convert":
		if len(inv.Entradas) == 0 {
			return uso("convert necesita al menos una entrada")
		}
		if o.Texto("to") == "" {
			return uso("convert necesita --to <sintaxis|dialecto>")
		}
		if o.Texto("out") == "" {
			return uso("convert necesita --out <ruta>")
		}
		if len(inv.Entradas) > 1 {
			if st, err := os.Stat(o.Texto("out")); err == nil && !st.IsDir() {
				return uso("con varias entradas, --out debe ser una carpeta")
			}
		}
	case "export":
		return validarExport(inv)
	}
	return nil
}

func validarPolitica(inv *Invocacion) error {
	switch inv.Subcomando {
	case "import":
		if len(inv.Entradas) != 1 {
			return uso("policy import necesita un archivo")
		}
	default:
		if len(inv.Entradas) > 0 {
			return uso("policy %s no admite argumentos", inv.Subcomando)
		}
	}
	return nil
}

func validarExport(inv *Invocacion) error {
	o := inv.Opciones
	if len(inv.Entradas) == 0 {
		return uso("export necesita al menos una entrada")
	}
	if o.Texto("out") == "" {
		return uso("export necesita --out <carpeta>")
	}
	if o.Bool("fit") && (o.Bool("tile") || o.Establecida("scale")) {
		return uso("--fit no se combina con --tile ni con --scale")
	}
	if o.Bool("strict") && o.Bool("allow-partial") {
		return uso("--strict no se combina con --allow-partial")
	}
	var pol []string
	for _, p := range politicasDestino {
		if o.Bool(p) {
			pol = append(pol, "--"+p)
		}
	}
	if len(pol) > 1 {
		return uso("solo se admite una política de destino y se pidieron %s", strings.Join(pol, ", "))
	}
	if o.Establecida("on-conflict") {
		if !o.Bool("update") {
			return uso("--on-conflict solo se admite con --update")
		}
		if v := o.Texto("on-conflict"); v != "rename" && v != "overwrite" {
			return uso("--on-conflict admite rename u overwrite, no %q", v)
		}
	}
	if o.Texto("theme") == "actual" {
		return uso("el tema «actual» no se admite en la CLI; indique un tema concreto")
	}
	for _, f := range o.Lista("format") {
		if !slices.Contains(FormatosExport, f) {
			return uso("formato %q no admitido; use %s", f, strings.Join(FormatosExport, ", "))
		}
	}
	if o.Bool("combine") {
		for _, f := range o.Lista("format") {
			if !slices.Contains(FormatosConsolidado, f) {
				return uso("--combine solo admite los formatos %s, no %q", strings.Join(FormatosConsolidado, ", "), f)
			}
		}
	}
	n := 0
	for _, c := range []string{"width", "height", "dpi"} {
		if o.Establecida(c) {
			n++
		}
	}
	if n > 1 {
		return uso("--width, --height y --dpi son excluyentes")
	}
	if v := o.Texto("collision"); o.Establecida("collision") && !slices.Contains(Colisiones, v) {
		return uso("--collision admite %s, no %q", strings.Join(Colisiones, ", "), v)
	}
	if v := o.Texto("group-by"); o.Establecida("group-by") && v != "format" {
		return uso("--group-by solo admite format, no %q", v)
	}
	if n, ok := o.Entero("min-font-size"); ok && (n < 7 || n > 14) {
		return uso("--min-font-size debe estar entre 7 y 14")
	}
	if n, ok := o.Entero("max-depth"); ok && n < 0 {
		return uso("--max-depth no puede ser negativo")
	}
	for _, c := range []string{"width", "height", "dpi", "quality"} {
		if n, ok := o.Entero(c); ok && n <= 0 {
			return uso("--%s debe ser positivo", c)
		}
	}
	if s := o.Texto("scale"); o.Establecida("scale") {
		if x, err := strconv.ParseFloat(s, 64); err != nil || x <= 0 {
			return uso("--scale debe ser un número positivo")
		}
	}
	if v := o.Texto("log-format"); o.Establecida("log-format") && v != "json" && v != "text" {
		return uso("--log-format admite text o json")
	}
	return nil
}

// Colisiones son las estrategias de --collision (RF-031).
var Colisiones = []string{"error", "number", "folder", "hash"}
