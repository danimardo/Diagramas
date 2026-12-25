package migrations

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"diagramas/internal/migrations/emit"
	"diagramas/internal/validation"
)

// CodigoNadaGenerable: no hay SQL principal generable; los archivos
// anteriores se conservan (RF-ACL-067).
const CodigoNadaGenerable = "MIG-NADA-GENERABLE"

// Modalidades de salida (RF-063a).
const (
	ModalidadUnico  = "unico"
	ModalidadVarios = "varios"
)

// TipoArchivo de un archivo generado.
type TipoArchivo string

// Tipos de archivo (data-model.md, ConjuntoGenerado).
const (
	ArchivoPrincipal      TipoArchivo = "principal"
	ArchivoReversion      TipoArchivo = "reversion"
	ArchivoRevisionManual TipoArchivo = "revision-manual"
	ArchivoInforme        TipoArchivo = "informe"
)

// Archivo generado. Nunca se ejecuta.
type Archivo struct {
	Nombre    string
	Orden     int
	Tipo      TipoArchivo
	Contenido string
}

// Solicitud de Generar.
type Solicitud struct {
	Documento    string
	Motor        Motor
	Version      string
	Estrategia   Estrategia
	Modalidad    string
	Operaciones  []Operacion
	Autorizacion Autorizacion
	Tablas       *Tablas
	// Instantanea del catálogo de destino (RF-128) y Ahora, ambos en UTC al escribirse.
	Instantanea time.Time
	Ahora       time.Time
	ConjuntoID  string
	// SimulacionDescartada consta en el informe (RF-127a).
	SimulacionDescartada bool
	// NoComparados son los aspectos que la comparación no miró, o solo en
	// parte, por venir de un modelo DBML.
	NoComparados []string
	// BloqueosSimulacion: operaciones con error de simulación → código.
	BloqueosSimulacion map[string]string
}

// InformeOp es una operación en el informe de riesgos y reversibilidad.
type InformeOp struct {
	ID             string
	Tipo           string
	Objeto         string
	Riesgo         Riesgo
	Reversibilidad Reversibilidad
	Estado         string
	Motivo         string
	// Transaccion: «cubierta», «fuera-de-bloque», «sin-transaccion» o «incierta».
	Transaccion   string
	NecesitaCopia bool
}

// Informe de una generación (RF-065, RF-065b).
type Informe struct {
	Operaciones []InformeOp
	Registro    []Registro
	Estrategia  Estrategia
	Motivo      string
	Descartada  bool
}

// Conjunto generado: se prepara completo y sustituye entero al anterior.
type Conjunto struct {
	ID         string
	GeneradoEn time.Time
	Archivos   []Archivo
	Informe    Informe
}

type unidad struct {
	op    Operacion
	sents []string
	clase string // «compatible», «incompatible» o «incierta»
}

func aEmit(o Operacion) emit.Op {
	d := o.Detalle
	var defs []emit.Columna
	for _, c := range d.Definiciones {
		defs = append(defs, emit.Columna{Nombre: c.Nombre, Tipo: c.Tipo, Nula: c.Nula, Predeterminado: c.Predeterminado})
	}
	return emit.Op{Tipo: o.Tipo, Esquema: d.Esquema, Tabla: d.Tabla, Columna: d.Columna, Nuevo: d.Nuevo, Nombre: d.Nombre,
		TipoAntes: d.TipoAntes, TipoDespues: d.TipoDespues, Nula: d.Nula, Predeterminado: d.Predeterminado,
		Columnas: d.Columnas, Definiciones: defs, Clave: d.Clave, Unico: d.Unico, RefEsquema: d.RefEsquema,
		RefTabla: d.RefTabla, RefColumnas: d.RefColumnas, AlBorrar: d.AlBorrar, AlActualizar: d.AlActualizar}
}

// Generar produce el conjunto de archivos de una migración sin ejecutar
// nada. Si no hay SQL principal devuelve CodigoNadaGenerable junto con el
// archivo de revisión y el informe, que no sustituyen a los principales
// anteriores.
func Generar(e Solicitud) (Conjunto, error) {
	if e.Tablas == nil {
		e.Tablas = &Tablas{}
	}
	ops := slices.Clone(e.Operaciones)
	for i := range ops {
		if c, ok := e.BloqueosSimulacion[ops[i].ID]; ok {
			ops[i].Bloqueo = "simulacion:" + c
		}
	}
	sel := Seleccionar(ops, e.Autorizacion)
	incl := sel.Incluidas()
	orden, err := Ordenar(incl)
	if err != nil {
		return Conjunto{}, err
	}
	motivos := map[string]string{}
	estados := map[string]Estado{}
	for _, en := range sel.Entradas {
		estados[en.Operacion.ID], motivos[en.Operacion.ID] = en.Estado, en.Motivo
	}
	for _, p := range orden.Revision {
		estados[p.Operacion.ID], motivos[p.Operacion.ID] = EstadoRevision, string(p.Motivo)
	}
	// Emisión en orden; lo no emitible y sus dependientes van a revisión.
	var unidades []unidad
	fuera := map[string]bool{}
	for _, o := range orden.Principal {
		if d := slices.IndexFunc(o.Dependencias, func(x Dependencia) bool { return fuera[x.Operacion] }); d >= 0 {
			fuera[o.ID], estados[o.ID], motivos[o.ID] = true, EstadoRevision, "depende-de:"+o.Dependencias[d].Operacion
			continue
		}
		r, err := emit.Sentencias(e.Motor, aEmit(o))
		switch {
		case err != nil:
			fuera[o.ID], estados[o.ID], motivos[o.ID] = true, EstadoRevision, "no-emitible"
		case r.Manual != "":
			fuera[o.ID], estados[o.ID], motivos[o.ID] = true, EstadoRevision, r.Manual
		default:
			unidades = append(unidades, unidad{op: o, sents: r.Sentencias, clase: claseTransaccion(e, o)})
		}
	}
	principales := make([]Operacion, len(unidades))
	for i, u := range unidades {
		principales[i] = u.op
	}
	rec := e.Tablas.Recomendar(e.Motor, e.Version, principales)
	c := Conjunto{ID: e.ConjuntoID, GeneradoEn: e.Ahora.UTC()}
	est := e.Estrategia
	if est == "" {
		est = EstrategiaNinguna
	}
	c.Informe = informe(e, ops, estados, motivos, unidades, rec, est, sel)

	cab := func(tipo TipoArchivo, orden, total int) string {
		return emit.Cabecera{Tipo: string(tipo), Dialecto: e.Motor, Version: e.Version, Documento: e.Documento,
			Instantanea: e.Instantanea, GeneradoEn: e.Ahora, Orden: orden, TotalArchivos: total}.Texto() + "\n"
	}
	var principal []Archivo
	if len(unidades) > 0 {
		if e.Modalidad == ModalidadVarios {
			principal = variosArchivos(e, unidades, est)
		} else {
			principal = []Archivo{{Nombre: "001-migracion.sql", Orden: 1, Tipo: ArchivoPrincipal, Contenido: cuerpo(e, unidades, est)}}
		}
		for i := range principal {
			principal[i].Contenido = cab(ArchivoPrincipal, principal[i].Orden, len(principal)) + principal[i].Contenido
		}
		c.Archivos = append(c.Archivos, principal...)
		if rev := reversion(e, unidades); rev != "" {
			c.Archivos = append(c.Archivos, Archivo{Nombre: "reversion.sql", Orden: len(principal) + 1, Tipo: ArchivoReversion, Contenido: cab(ArchivoReversion, 1, 1) + rev})
		}
	}
	if rm := revisionManual(e, ops, estados, motivos); rm != "" {
		c.Archivos = append(c.Archivos, Archivo{Nombre: "revision-manual.sql", Orden: 0, Tipo: ArchivoRevisionManual, Contenido: cab(ArchivoRevisionManual, 1, 1) + rm})
	}
	c.Archivos = append(c.Archivos, Archivo{Nombre: "informe.md", Tipo: ArchivoInforme, Contenido: textoInforme(e, c.Informe)})
	if len(unidades) == 0 {
		return c, validation.Nuevo(CodigoNadaGenerable, nil)
	}
	return c, nil
}

func claseTransaccion(e Solicitud, o Operacion) string {
	c := e.Tablas.CapacidadOperacion(e.Motor, e.Version, o.Tipo)
	switch {
	case c.Capacidad == CapSi && c.Verificada:
		return "compatible"
	case c.Capacidad == CapNo:
		return "incompatible"
	}
	return "incierta"
}

func grupoVarios(o Operacion) string {
	if o.Destructiva {
		return "destructivas"
	}
	switch o.Tipo {
	case OpCrearTabla, OpBorrarTabla, OpRenombrarTabla:
		return "tablas"
	case OpAnadirColumna, OpBorrarColumna, OpRenombrarColumna, OpCambiarTipo, OpCambiarNulidad, OpCambiarPredeterm:
		return "columnas"
	case OpCrearIndice, OpBorrarIndice, OpCrearUnica, OpBorrarUnica, OpCrearClavePrim, OpBorrarClavePrim, OpCrearForanea, OpBorrarForanea:
		return "restricciones"
	}
	return "otros"
}

func variosArchivos(e Solicitud, us []unidad, est Estrategia) []Archivo {
	if est == EstrategiaGlobal {
		est = EstrategiaBloques // no existe transacción global entre archivos (A-21)
	}
	var r []Archivo
	for i := 0; i < len(us); {
		g := grupoVarios(us[i].op)
		j := i
		for j < len(us) && grupoVarios(us[j].op) == g {
			j++
		}
		n := len(r) + 1
		r = append(r, Archivo{Nombre: fmt.Sprintf("%03d-%s.sql", n, g), Orden: n, Tipo: ArchivoPrincipal, Contenido: cuerpo(e, us[i:j], est)})
		i = j
	}
	return r
}

// cuerpo compone el SQL de un archivo según la estrategia: los bloques
// destructivos se identifican y, con bloques, solo lo compatible va en
// transacción.
func cuerpo(e Solicitud, us []unidad, est Estrategia) string {
	var lineas []string
	for i := 0; i < len(us); {
		d, cl := us[i].op.Destructiva, us[i].clase
		j := i
		var sents, ids []string
		for j < len(us) && us[j].op.Destructiva == d && (est != EstrategiaBloques || us[j].clase == cl) {
			sents = append(sents, us[j].sents...)
			ids = append(ids, us[j].op.ID)
			j++
		}
		if est == EstrategiaBloques && cl == "compatible" {
			sents = emit.Envolver(e.Motor, sents)
		}
		if d {
			lineas = append(lineas, "-- >>> BLOQUE DESTRUCTIVO (autorizado): "+ddlComentario(strings.Join(ids, ", ")))
			lineas = append(lineas, sents...)
			lineas = append(lineas, "-- <<< FIN DEL BLOQUE DESTRUCTIVO")
		} else {
			lineas = append(lineas, sents...)
		}
		i = j
	}
	if est == EstrategiaGlobal {
		lineas = emit.Envolver(e.Motor, lineas)
	}
	return strings.Join(lineas, "\n") + "\n"
}

func ddlComentario(s string) string {
	return strings.TrimSuffix(strings.TrimPrefix(emit.Comentario(s), "-- "), "\n")
}

func reversion(e Solicitud, us []unidad) string {
	var b strings.Builder
	for _, u := range slices.Backward(us) {
		o := u.op
		if o.Reversibilidad != ReversibilidadEstructural && o.Reversibilidad != ReversibilidadCondicionada {
			continue
		}
		inv, ok := emit.Inversa(aEmit(o))
		if !ok {
			continue
		}
		r, err := emit.Sentencias(e.Motor, inv)
		if err != nil || r.Manual != "" {
			continue
		}
		b.WriteString(emit.Comentario("Revierte "+o.ID+" ("+o.Tipo+"; reversibilidad "+string(o.Reversibilidad)+")") + strings.Join(r.Sentencias, "\n") + "\n")
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String()
}

func revisionManual(e Solicitud, ops []Operacion, estados map[string]Estado, motivos map[string]string) string {
	var b strings.Builder
	for _, o := range ops {
		if estados[o.ID] != EstadoRevision {
			continue
		}
		b.WriteString(emit.Comentario(fmt.Sprintf("Operación %s (%s) sobre %s. Motivo: %s. Riesgo %s, reversibilidad %s.", o.ID, o.Tipo, o.Objeto, motivos[o.ID], o.Riesgo, o.Reversibilidad)))
		if o.Decision != "" {
			b.WriteString(emit.Comentario("Exige una decisión explícita: " + o.Decision))
		}
		if o.Detalle.Definicion != "" {
			b.WriteString(emit.Comentario("Definición original:"))
			b.WriteString(emit.Comentario(o.Detalle.Definicion))
		}
		if r, err := emit.Sentencias(e.Motor, aEmit(o)); err == nil && len(r.Sentencias) > 0 {
			b.WriteString("-- Propuesta (no se aplica sola):\n")
			for _, s := range r.Sentencias {
				b.WriteString(emit.Comentario(s))
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

func informe(e Solicitud, ops []Operacion, estados map[string]Estado, motivos map[string]string, us []unidad, rec Recomendacion, est Estrategia, sel Seleccion) Informe {
	cubre := map[string]string{}
	for _, u := range us {
		switch {
		case est == EstrategiaNinguna:
			cubre[u.op.ID] = "sin-transaccion"
		case u.clase == "compatible" || est == EstrategiaGlobal:
			cubre[u.op.ID] = "cubierta"
		case u.clase == "incompatible":
			cubre[u.op.ID] = "fuera-de-bloque"
		default:
			cubre[u.op.ID] = "incierta"
		}
		if est == EstrategiaGlobal && u.clase != "compatible" {
			cubre[u.op.ID] = "incierta"
		}
	}
	inf := Informe{Estrategia: est, Motivo: rec.Motivo, Descartada: e.SimulacionDescartada, Registro: sel.Registro}
	for _, o := range ops {
		st := string(estados[o.ID])
		if st == string(EstadoIncluida) && cubre[o.ID] == "" {
			st = string(EstadoRevision)
		}
		inf.Operaciones = append(inf.Operaciones, InformeOp{ID: o.ID, Tipo: o.Tipo, Objeto: o.Objeto, Riesgo: o.Riesgo,
			Reversibilidad: o.Reversibilidad, Estado: st, Motivo: motivos[o.ID], Transaccion: cubre[o.ID],
			NecesitaCopia: o.Reversibilidad == ReversibilidadDependienteCopia || o.Destructiva})
	}
	return inf
}

var textoNoComparado = map[string]string{
	"vistas":                    "vistas, rutinas, disparadores y secuencias",
	"accionesForaneas":          "acciones de las claves foráneas",
	"indicesNoEscritos":         "índices que el modelo no escribe",
	"unicasNoEscritas":          "restricciones únicas que el modelo no escribe",
	"nulosNoEscritos":           "nulos de las columnas sin «null» ni «not null»",
	"predeterminadosNoEscritos": "predeterminados que el modelo no escribe",
}

func textoInforme(e Solicitud, inf Informe) string {
	var b strings.Builder
	b.WriteString("# Informe de la migración\n\n")
	b.WriteString(emit.Comentario("")) // sin efecto; mantiene la dependencia explícita
	fmt.Fprintf(&b, "- Documento: %s\n- Destino: %s %s\n", linea(e.Documento), e.Motor, linea(e.Version))
	if e.Instantanea.IsZero() {
		b.WriteString("- Instantánea del catálogo de destino: no disponible\n")
	} else {
		fmt.Fprintf(&b, "- Instantánea del catálogo de destino (UTC): %s\n", e.Instantanea.UTC().Format(time.RFC3339))
	}
	fmt.Fprintf(&b, "- Generado (UTC): %s\n- Estrategia transaccional: %s (motivo: %s)\n", e.Ahora.UTC().Format(time.RFC3339), inf.Estrategia, inf.Motivo)
	if inf.Descartada {
		b.WriteString("- Simulación descartada por la persona (RF-127a): la generación se hizo sin simulación vigente.\n")
	}
	if len(e.NoComparados) > 0 {
		var t []string
		for _, c := range e.NoComparados {
			t = append(t, cmp.Or(textoNoComparado[c], c))
		}
		fmt.Fprintf(&b, "- No comparado, porque un origen es un modelo DBML: %s.\n", strings.Join(t, "; "))
	}
	b.WriteString("\nLa aplicación no ejecuta estos scripts. Las operaciones destructivas necesitan una copia de seguridad.\n\n")
	b.WriteString("| Operación | Tipo | Objeto | Riesgo | Reversibilidad | Estado | Transacción | Motivo |\n|---|---|---|---|---|---|---|---|\n")
	for _, o := range inf.Operaciones {
		copia := ""
		if o.NecesitaCopia {
			copia = " (necesita copia)"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s%s | %s | %s | %s |\n", linea(o.ID), o.Tipo, linea(o.Objeto), o.Riesgo, o.Reversibilidad, copia, o.Estado, o.Transaccion, linea(o.Motivo))
	}
	b.WriteString("\n## Registro de decisiones\n\n")
	for _, r := range inf.Registro {
		fmt.Fprintf(&b, "- %s: %s %s\n", linea(r.Operacion), r.Accion, linea(r.Motivo))
	}
	return b.String()
}

// linea sanea un texto para una celda o una línea: sin saltos ni barras de tabla.
func linea(s string) string {
	s = strings.TrimSuffix(strings.TrimPrefix(emit.Comentario(s), "-- "), "\n")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\n-- ", " "), "|", "/")
	return s
}
