package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/exporting"
	"diagramas/internal/validation"
)

// Motivos estables de la exportación por lotes.
const (
	MotivoSoloEscritorio      = "CLI-ENTRADA-SOLO-ESCRITORIO"
	MotivoEntradaNoAdmitida   = "CLI-ENTRADA-NO-ADMITIDA"
	MotivoFormatoNoDisponible = "CLI-FORMATO-NO-DISPONIBLE"
	MotivoSimulacion          = "CLI-SIMULACION"
	MotivoPerfilConflicto     = "CLI-PERFIL-CONFLICTO"
	MotivoSinCambios          = "CLI-SIN-CAMBIOS"
	// MaxFuenteBytes acota la lectura de cada fuente (VAL-003).
	MaxFuenteBytes = 10 << 20
)

// FormatoPorDefecto cuando no se indica --format.
const FormatoPorDefecto = "svg"

// propiedadesOrdinarias son las que siguen el orden de RF-047.
var propiedadesOrdinarias = []string{
	"page-size", "orientation", "fit", "tile", "scale", "min-font-size", "width", "height",
	"dpi", "quality", "background", "theme", "include-source", "template",
}

// tipoPorExtension da el lenguaje del documento y, para las extensiones de
// importación, el motivo de rechazo.
func tipoPorExtension(nombre string) (tipo, motivo string) {
	switch strings.ToLower(filepath.Ext(nombre)) {
	case ".dbml":
		return "dbml", ""
	case ".mmd", ".mermaid":
		return "mermaid", ""
	case ".puml", ".plantuml":
		return "plantuml", ""
	case ".seq":
		return "diagrams", ""
	case ".bpmn":
		return "bpmn", ""
	case ".sql", ".drawio", ".dio":
		return "", MotivoSoloEscritorio
	}
	return "", MotivoEntradaNoAdmitida
}

// par es un documento y un formato: la unidad de resultado (RF-029).
type par struct {
	doc      Documento
	entrada  string
	formato  string
	destino  string
	estado   exporting.Estado // distinto de "" si se decidió antes de generar
	motivo   string
	exec     int // índice en las entradas de exporting, o -1
	sol      Solicitud
	duracion time.Duration
	// huella calculada para el manifiesto (T013).
	huella *huellasSalida
	// perfil de la carpeta de la entrada (--profile) y, en un consolidado,
	// sus documentos.
	perfil   *perfilCargado
	miembros []Documento
}

type registroDiag struct {
	mu   sync.Mutex
	ws   []io.Writer
	json bool
}

func (r *registroDiag) activo() bool { return len(r.ws) > 0 }

func (r *registroDiag) Linea(msg string, kv ...string) {
	if !r.activo() {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	if r.json {
		b.WriteString(`{"msg":` + strconv.Quote(msg))
		for i := 0; i+1 < len(kv); i += 2 {
			b.WriteString(`,` + strconv.Quote(kv[i]) + `:` + strconv.Quote(kv[i+1]))
		}
		b.WriteString("}")
	} else {
		b.WriteString(msg)
		for i := 0; i+1 < len(kv); i += 2 {
			b.WriteString(" " + kv[i] + "=" + kv[i+1])
		}
	}
	for _, w := range r.ws {
		_, _ = fmt.Fprintln(w, b.String())
	}
}

func nuevoDiag(env Entorno, o Opciones) (*registroDiag, func(), error) {
	d := &registroDiag{json: o.Texto("log-format") == "json"}
	cierre := func() {}
	if o.Bool("verbose") {
		d.ws = append(d.ws, env.Stderr)
	}
	if ruta := o.Texto("log-file"); ruta != "" {
		f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600) //nolint:gosec // destino elegido con --log-file
		if err != nil {
			return nil, cierre, fmt.Errorf("no se pudo abrir el archivo de registro: %w", err)
		}
		d.ws = append(d.ws, f)
		cierre = func() { _ = f.Close() }
	}
	return d, cierre, nil
}

func ejecutarExport(ctx context.Context, env Entorno, inv *Invocacion) int {
	o := inv.Opciones
	if env.Exportador == nil {
		fallo(env, errors.New("el motor de exportación no está conectado"))
		return CodigoFallo
	}
	inicio := env.ahora()
	formatos := o.Lista("format")
	explicito := len(formatos) > 0
	if !explicito {
		formatos = []string{FormatoPorDefecto}
		if o.Bool("combine") {
			formatos = []string{"pdf"}
		}
	}
	plan := PlanNombres{
		Plantilla: o.Texto("name-template"), Colision: o.Texto("collision"), Aplanar: o.Bool("flatten"),
		AgruparPorFormato: o.Texto("group-by") == "format", Ahora: inicio.Local(),
	}
	// La plantilla se valida antes de leer ninguna entrada (código 2).
	if _, err := ResolverNombres(nil, formatos, plan); err != nil {
		fallo(env, err)
		return CodigoDeError(err)
	}
	diag, cerrarDiag, err := nuevoDiag(env, o)
	if err != nil {
		fallo(env, err)
		return CodigoFallo
	}
	defer cerrarDiag()

	entradasPaquete, fallosPaquete, limpiarPaquetes := expandirPaquetes(inv.Entradas)
	defer limpiarPaquetes()
	inv.Entradas = entradasPaquete

	raices, err := NuevasRaices(inv.Entradas, o.Lista("allow-read"))
	if err != nil {
		fallo(env, err)
		return CodigoParametros
	}
	defer func() { _ = raices.Cerrar() }()
	anadirAdministradas(env, raices, diag)

	// El perfil (RF-047) se lee antes que las entradas: puede dar los formatos.
	cargador := nuevoCargador(o.Texto("profile"), raices)
	if cargador != nil && !explicito {
		var delPerfil []string
		for _, ent := range inv.Entradas {
			for _, f := range cargador.de(raizDeEntrada(ent)).formatos() {
				if !slices.Contains(delPerfil, f) {
					delPerfil = append(delPerfil, f)
				}
			}
		}
		if len(delPerfil) > 0 {
			formatos = delPerfil
		}
	}
	pares := reunirPares(env, inv, raices, formatos, explicito, cargador, diag)
	for _, ent := range slices.Sorted(maps.Keys(fallosPaquete)) {
		for _, f := range formatos {
			pares = append(pares, par{entrada: filepath.Base(ent), formato: f, estado: exporting.Fallido, motivo: fallosPaquete[ent], exec: -1})
		}
	}
	if o.Bool("combine") {
		pares = combinar(pares)
	}
	asignarNombres(inv, pares, formatos, plan)
	politica := politicaDestino(o)
	preparar(env, inv, raices, pares)

	dry := o.Bool("dry-run")
	var raizSalida *os.Root
	salidaAbs, err := filepath.Abs(o.Texto("out"))
	if err != nil {
		fallo(env, errors.New("--out no es una ruta válida"))
		return CodigoParametros
	}
	if !dry {
		if errDir := os.MkdirAll(salidaAbs, 0o750); errDir != nil {
			fallo(env, fmt.Errorf("no se pudo crear la carpeta de salida: %w", errDir))
			return CodigoFallo
		}
		raizSalida, err = os.OpenRoot(salidaAbs)
		if err != nil {
			fallo(env, fmt.Errorf("no se pudo abrir la carpeta de salida: %w", err))
			return CodigoFallo
		}
		defer func() { _ = raizSalida.Close() }()
	}
	existe := func(rel string) bool {
		if raizSalida == nil {
			_, errStat := os.Lstat(filepath.Join(salidaAbs, filepath.FromSlash(rel)))
			return errStat == nil
		}
		_, errStat := raizSalida.Lstat(rel)
		return errStat == nil
	}

	if politica == "rename" {
		renombrarExistentes(pares, existe)
	}
	inc := prepararIncremental(ctx, env, inv, raizSalida, existe, pares, raices, diag)
	entradas := entradasEjecutables(pares, dry)
	var resultados []exporting.Resultado
	if len(entradas) > 0 {
		generar := func(ctx context.Context, e exporting.Entrada, w io.Writer) (exporting.Informe, error) {
			k, _ := strconv.Atoi(e.Documento)
			p := &pares[k]
			if politica == "" && existe(e.Destino) {
				return exporting.Informe{}, validation.Nuevo(exporting.MotivoExistente, nil)
			}
			t0 := time.Now()
			sol := p.sol
			sol.Destino = e.Destino
			sol.Auxiliar = func(ruta string, datos []byte) error {
				if errD := raizSalida.MkdirAll(path.Dir(ruta), 0o750); errD != nil {
					return errD
				}
				return raizSalida.WriteFile(ruta, datos, 0o600)
			}
			inf, errGen := env.Exportador.Generar(ctx, sol, w)
			p.duracion = time.Since(t0)
			diag.Linea("generado", "entrada", p.entrada, "formato", p.formato, "destino", p.destino)
			return inf, errGen
		}
		resultados, err = exporting.Ejecutar(ctx, raizSalida, entradas, generar, exporting.Opciones{
			Estricto: o.Bool("strict"), PermitirParcial: o.Bool("allow-partial"), OmitirExistentes: politica == "skip-existing",
			DetenerAlFallar: o.Bool("fail-fast"), Conflicto: inc.conflicto,
		})
		if err != nil {
			fallo(env, err)
			return CodigoParametros
		}
	}
	rs := construirResultados(pares, resultados, dry)
	inc.cerrar(pares, resultados, raizSalida)
	for _, r := range rs {
		diag.Linea("resultado", "entrada", r.Entrada, "formato", r.Formato, "estado", r.Estado, "motivo", r.Motivo)
	}
	codigo := codigoGlobal(rs)
	escribirInforme(env.Stdout, nuevoInforme(inicio, env.ahora(), rs, codigo), o.Bool("json"))
	return codigo
}

func politicaDestino(o Opciones) string {
	for _, p := range politicasDestino {
		if o.Bool(p) {
			return p
		}
	}
	return ""
}

func anadirAdministradas(env Entorno, r *Raices, diag *registroDiag) {
	if env.ProgramData == "" {
		return
	}
	cfg, err := LeerAdministrada(env.ProgramData, env.Seguridad)
	if err != nil {
		diag.Linea("configuración administrada ignorada", "motivo", motivoDeError(err))
		return
	}
	for _, d := range cfg.RaicesLectura {
		if err := r.AnadirCarpeta(d); err != nil {
			diag.Linea("raíz administrada ignorada", "motivo", motivoDeError(err))
		}
	}
}

func motivoDeError(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	if errors.Is(err, ErrAdministradaInsegura) {
		return "CLI-CONFIGURACION-NO-CONFIABLE"
	}
	return "CLI-ERROR"
}

// reunirPares recorre las entradas, lee las fuentes y crea un par por
// documento y formato. Lo que no se puede procesar queda con su estado y
// motivo sin llamar al motor.
func reunirPares(env Entorno, inv *Invocacion, raices *Raices, formatos []string, explicito bool, cargador *cargadorPerfiles, diag *registroDiag) []par {
	o := inv.Opciones
	maxP := -1
	if n, ok := o.Entero("max-depth"); ok {
		maxP = n
	}
	op := OpcionesRecorrido{Recursivo: o.Bool("recursive"), Incluir: o.Lista("include"), Excluir: o.Lista("exclude"), MaxProfundidad: maxP}
	soportados := env.Exportador.Formatos()
	var pares []par
	vistos := map[string]bool{}
	falla := func(entrada, motivo string, st exporting.Estado) {
		for _, f := range formatos {
			pares = append(pares, par{entrada: entrada, formato: f, estado: st, motivo: motivo, exec: -1})
		}
	}
	for _, ent := range inv.Entradas {
		raiz := raizDeEntrada(ent)
		pc := cargador.de(raiz)
		if pc != nil && pc.motivo != "" {
			falla(filepath.Base(ent), pc.motivo, exporting.Fallido)
			continue
		}
		fmts := formatos
		if pf := pc.formatos(); !explicito && len(pf) > 0 {
			fmts = pf
		}
		opEnt := op
		if esProyecto(raiz, ent) {
			opEnt.Recursivo = true // un proyecto se exporta entero
		}
		hs, om, err := Recorrer(ent, opEnt)
		if err != nil {
			falla(filepath.Base(ent), motivoDeError(err), exporting.Fallido)
			continue
		}
		proyecto := nombreProyecto(ent)
		for _, x := range om {
			pares = append(pares, par{entrada: path.Join(filepath.Base(ent), x.Relativa), estado: exporting.Omitido, motivo: x.Motivo, exec: -1})
		}
		for _, h := range hs {
			clave := strings.ToLower(h.Ruta)
			if vistos[clave] {
				continue
			}
			vistos[clave] = true
			tipo, rechazo := tipoPorExtension(h.Relativa)
			if rechazo != "" {
				falla(h.Relativa, rechazo, exporting.Fallido)
				continue
			}
			if pc.excluye(h.Relativa) {
				for _, f := range fmts {
					pares = append(pares, par{entrada: h.Relativa, formato: f, estado: exporting.Omitido, motivo: MotivoPerfilExcluido, exec: -1})
				}
				continue
			}
			datos, err := raices.Leer(h.Ruta, MaxFuenteBytes)
			if err != nil {
				falla(h.Relativa, motivoDeError(err), exporting.Fallido)
				continue
			}
			doc := Documento{
				Ruta: h.Ruta, Relativa: h.Relativa, Nombre: strings.TrimSuffix(path.Base(h.Relativa), path.Ext(h.Relativa)),
				Tipo: tipo, Carpeta: filepath.Base(filepath.Dir(h.Ruta)), Proyecto: proyecto, Fuente: datos, RaizProyecto: raiz,
			}
			for _, f := range fmts {
				p := par{doc: doc, entrada: h.Relativa, formato: f, exec: -1, perfil: pc}
				if !slices.Contains(soportados, f) {
					p.estado, p.motivo = exporting.Fallido, MotivoFormatoNoDisponible
				}
				pares = append(pares, p)
			}
		}
	}
	diag.Linea("documentos", "pares", strconv.Itoa(len(pares)))
	return pares
}

// nombreProyecto es el nombre de la carpeta de la entrada ({project}).
func nombreProyecto(entrada string) string {
	abs, err := filepath.Abs(entrada)
	if err != nil {
		return ""
	}
	if st, err := os.Stat(abs); err == nil && !st.IsDir() {
		abs = filepath.Dir(abs)
	}
	return filepath.Base(abs)
}

// asignarNombres resuelve los destinos de todo el lote antes de escribir.
func asignarNombres(inv *Invocacion, pares []par, formatos []string, plan PlanNombres) {
	var es []EntradaNombre
	idx := map[string]int{}
	for i := range pares {
		p := pares[i]
		if p.doc.Ruta == "" || idx[p.doc.Ruta] != 0 || p.motivo == MotivoPerfilExcluido {
			continue
		}
		idx[p.doc.Ruta] = len(es) + 1
		es = append(es, EntradaNombre{Indice: len(es) + 1, Relativa: p.doc.Relativa, Carpeta: p.doc.Carpeta, Proyecto: p.doc.Proyecto, Tipo: p.doc.Tipo})
	}
	ds, err := ResolverNombres(es, formatos, plan)
	if err != nil {
		return // la plantilla ya se validó
	}
	// Las dos entradas con la misma Relativa de entradas distintas se
	// distinguen por Indice.
	porClave := map[string]Destino{}
	for _, d := range ds {
		porClave[strconv.Itoa(d.Entrada)+"\x00"+d.Formato] = d
	}
	for i := range pares {
		p := &pares[i]
		if p.doc.Ruta == "" {
			continue
		}
		d := porClave[strconv.Itoa(idx[p.doc.Ruta])+"\x00"+p.formato]
		p.destino = d.Ruta
		if d.Motivo != "" && p.estado == "" {
			p.estado, p.motivo = exporting.Conflicto, d.Motivo
		}
	}
	_ = inv
}

// renombrarExistentes sustituye cada destino que ya existe por el primero
// libre con sufijo _1, _2… (--rename), sin repetir nombres del lote.
func renombrarExistentes(pares []par, existe func(string) bool) {
	usados := map[string]bool{}
	for _, p := range pares {
		if p.destino != "" {
			usados[strings.ToLower(p.destino)] = true
		}
	}
	for i := range pares {
		p := &pares[i]
		if p.destino == "" || p.estado != "" || !existe(p.destino) {
			continue
		}
		ext := path.Ext(p.destino)
		base := strings.TrimSuffix(p.destino, ext)
		for n := 1; ; n++ {
			cand := fmt.Sprintf("%s_%d%s", base, n, ext)
			if !existe(cand) && !usados[strings.ToLower(cand)] {
				usados[strings.ToLower(cand)] = true
				p.destino = cand
				break
			}
		}
	}
}

// entradasEjecutables prepara las entradas de exporting y las solicitudes.
func entradasEjecutables(pares []par, dry bool) []exporting.Entrada {
	var es []exporting.Entrada
	if dry {
		return nil
	}
	for i := range pares {
		p := &pares[i]
		if p.estado != "" {
			continue
		}
		p.exec = len(es)
		es = append(es, exporting.Entrada{Documento: strconv.Itoa(i), Formato: p.formato, Destino: p.destino})
	}
	return es
}

func construirResultados(pares []par, rs []exporting.Resultado, dry bool) []ResultadoJSON {
	out := make([]ResultadoJSON, 0, len(pares))
	for _, p := range pares {
		r := ResultadoJSON{Entrada: p.entrada, Formato: p.formato, Destino: p.destino}
		switch {
		case p.estado != "":
			r.Estado, r.Motivo = string(p.estado), p.motivo
		case dry:
			r.Estado, r.Motivo = EstadoOmitido, MotivoSimulacion
		case p.exec >= 0 && p.exec < len(rs):
			x := rs[p.exec]
			r.Estado, r.Motivo = string(x.Estado), x.Motivo
			r.Avisos = x.Avisos
			if x.Estado == exporting.RequiereDecision {
				r.Perdidas = x.Omisiones
			} else {
				r.Omisiones = x.Omisiones
			}
			r.Duracion = p.duracion.Milliseconds()
		default:
			r.Estado, r.Motivo = string(exporting.Fallido), "CLI-SIN-RESULTADO"
		}
		out = append(out, r)
	}
	return out
}

// preparar resuelve las propiedades ordinarias de cada documento (RF-047) y
// crea la solicitud al motor. Un conflicto con lo que el perfil excluye deja
// el par fallido sin revelar contenido (CA-PERFIL-01).
func preparar(env Entorno, inv *Invocacion, raices *Raices, pares []par) {
	for i := range pares {
		p := &pares[i]
		if p.estado != "" {
			continue
		}
		f := FuentesDe(inv)
		if env.AjustesDe != nil {
			f = env.AjustesDe(p.doc)
			f.CLI, f.UsarLocal = inv.Opciones.Mapa(), inv.Opciones.Bool("use-local-settings")
		}
		p.perfil.aplicar(&f)
		props := map[string]string{}
		for _, k := range propiedadesOrdinarias {
			v, _, err := f.ResolverOrdinaria(k)
			if err != nil {
				p.estado, p.motivo = exporting.Fallido, MotivoPerfilConflicto
				break
			}
			if v != "" {
				props[k] = v
			}
		}
		p.sol = Solicitud{Documento: p.doc, Formato: p.formato, Propiedades: props, Identidad: p.perfil.identidad(), Leer: raices.Leer, Documentos: p.miembros}
	}
}

// raizDeEntrada es la carpeta de una entrada: ella misma, o la que contiene
// al archivo.
func raizDeEntrada(entrada string) string {
	abs, err := filepath.Abs(entrada)
	if err != nil {
		return entrada
	}
	if st, err := os.Stat(abs); err == nil && !st.IsDir() {
		return filepath.Dir(abs)
	}
	return abs
}

// MotivoCombinarFormato: --combine solo admite pdf, html y markdown.
const MotivoCombinarFormato = "CLI-COMBINE-FORMATO-NO-ADMITIDO"

// combinar sustituye los pares de cada carpeta de entrada y formato por un
// único consolidado (RF-032). Lo que ya había fallado u omitido se conserva
// tal cual; un formato que no admite consolidado falla con su motivo.
func combinar(pares []par) []par {
	type clave struct{ raiz, formato string }
	var orden []clave
	grupos := map[clave][]par{}
	var out []par
	for _, p := range pares {
		if p.estado != "" || p.doc.Ruta == "" {
			out = append(out, p)
			continue
		}
		k := clave{p.doc.RaizProyecto, p.formato}
		if _, ok := grupos[k]; !ok {
			orden = append(orden, k)
		}
		grupos[k] = append(grupos[k], p)
	}
	for _, k := range orden {
		g := grupos[k]
		titulo := nombreConsolidado(nombreProyecto(k.raiz))
		if !slices.Contains(FormatosConsolidado, k.formato) {
			out = append(out, par{entrada: titulo, formato: k.formato, estado: exporting.Fallido, motivo: MotivoCombinarFormato, exec: -1})
			continue
		}
		var docs []Documento
		for _, p := range g {
			docs = append(docs, p.doc)
		}
		doc := Documento{
			Ruta: filepath.Join(k.raiz, "(consolidado)"), Relativa: titulo + ".consolidado", Nombre: titulo, Tipo: "consolidado",
			Carpeta: titulo, Proyecto: titulo, RaizProyecto: k.raiz, Fuente: huellaConsolidado(docs),
		}
		out = append(out, par{doc: doc, entrada: titulo, formato: k.formato, exec: -1, perfil: g[0].perfil, miembros: docs})
	}
	return out
}

// esProyecto indica si la entrada es la carpeta de un proyecto (RF-119): la
// que tiene manifest.json.
func esProyecto(raiz, entrada string) bool {
	if st, err := os.Stat(entrada); err != nil || !st.IsDir() {
		return false
	}
	st, err := os.Stat(filepath.Join(raiz, "manifest.json"))
	return err == nil && st.Mode().IsRegular()
}
