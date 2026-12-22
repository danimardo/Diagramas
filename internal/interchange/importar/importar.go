// Package importar es el caso de uso de importación de 011 (RF-067 y
// RF-068): analiza un Draw.io o un SQL en una propuesta sin efectos y, al
// confirmar la selección, devuelve el texto DBML del documento nuevo. No
// escribe archivos, no abre conexiones y nunca ejecuta SQL. Lo adapta
// services/importacion.go.
package importar

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/drawio"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/interchange/sql/sqlite"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
)

// Códigos estables (contracts/servicios.md y propios).
const (
	// CodigoDialectoAmbiguo: parámetro candidatos, separados por comas.
	CodigoDialectoAmbiguo = "IMP-DIALECTO-AMBIGUO"
	// CodigoFormatoNoAdmitido: la extensión no es .drawio, .xml ni .sql.
	CodigoFormatoNoAdmitido = "IMP-FORMATO-NO-ADMITIDO"
	// CodigoCodificacion: el SQL no es UTF-8 válido.
	CodigoCodificacion = "IMP-CODIFICACION"
	// CodigoAnalizadorPendiente: el dialecto se analiza por sentencia con
	// @dbml/core en el motor JS (T018), aún no disponible. Parámetro
	// dialecto.
	CodigoAnalizadorPendiente = "IMP-ANALIZADOR-PENDIENTE"
	// CodigoDBMLNoValido: el DBML que resulta de las sentencias aceptadas no
	// compila; no debería ocurrir y se informa sin contenido.
	CodigoDBMLNoValido = "IMP-DBML-NO-VALIDO"
	// CodigoRelacionSinTabla: una clave foránea apunta a una tabla que el
	// archivo no define o cuya sentencia se rechazó; se descartan sus
	// relaciones y se avisa. Parámetro cantidad.
	CodigoRelacionSinTabla  = "IMP-RELACION-SIN-TABLA"
	CodigoSeleccionNoValida = "IMP-SELECCION-NO-VALIDA"
	CodigoSeleccionVacia    = "IMP-SELECCION-VACIA"
)

// Origen de la propuesta.
type Origen string

// Orígenes.
const (
	OrigenDrawio Origen = "drawio"
	OrigenSQL    Origen = "sql"
)

// Tipos de objeto.
const (
	TipoTabla    = "tabla"
	TipoRelacion = "relacion"
	TipoGrafico  = "grafico"
)

// PerdidaSinDocumento: un gráfico de Draw.io que no se convierte en
// documento en esta iteración.
const PerdidaSinDocumento = "sin-documento"

// Objeto de la propuesta (data-model.md, ImportacionPropuesta).
type Objeto struct {
	ID           string
	Tipo         string
	Etiqueta     string
	Seleccionado bool
	Perdidas     []string
}

// NoInterpretada es una sentencia SQL fuera del alcance.
type NoInterpretada struct {
	Linea int
	Texto string
}

// Incidencia sin contenido del usuario.
type Incidencia struct {
	Codigo     string
	Linea      int
	Parametros map[string]string
}

// Propuesta de importación: no crea nada hasta confirmar.
type Propuesta struct {
	Origen          Origen
	Dialecto        sql.Dialecto
	Objetos         []Objeto
	NoInterpretadas []NoInterpretada
	Errores         []Incidencia
	Avisos          []Incidencia
	Esquema         ddl.Esquema
	// Huella SHA-256 de los bytes analizados.
	Huella string
}

func idTabla(r ddl.Ref) string {
	if r.Esquema == "" {
		return "tabla:" + r.Nombre
	}
	return "tabla:" + r.Esquema + "." + r.Nombre
}

func idRelacion(k int) string { return "relacion:" + strconv.Itoa(k) }

// ResultadoSQL es lo que devuelve el motor de @dbml/core: el DBML de las
// sentencias aceptadas y las incidencias de las demás.
type ResultadoSQL struct {
	DBML     string
	Errores  []sql.Incidencia
	Avisos   []sql.Incidencia
	Enviadas int
}

// MotorSQL analiza sentencias PostgreSQL, SQL Server o MySQL con @dbml/core
// (internal/interchange/sql/dbmlcore). Sin él, esos dialectos devuelven
// CodigoAnalizadorPendiente.
type MotorSQL interface {
	Importar(ctx context.Context, d sql.Dialecto, ss []sql.Sentencia) (ResultadoSQL, error)
}

// AnalizadorDBML compila DBML al modelo de 006.
type AnalizadorDBML interface {
	Analizar(ctx context.Context, fuente string) (*dbml.Modelo, []diagrams.Diagnostico, error)
}

// Motores que necesita el análisis de SQL no SQLite.
type Motores struct {
	SQL  MotorSQL
	DBML AnalizadorDBML
}

// Interpretable indica si una sentencia se envía a @dbml/core: tablas,
// tipos, índices y ALTER TABLE. El resto se informa como no interpretado.
func Interpretable(s sql.Sentencia) bool {
	if s.Descartada || s.Clase != sql.ClaseDDL {
		return false
	}
	switch s.Verbo {
	case "CREATE":
		return s.Objeto == "TABLE" || s.Objeto == "TYPE" || s.Objeto == "INDEX"
	case "ALTER":
		return s.Objeto == "TABLE"
	}
	return false
}

// Analizar interpreta los datos según la extensión del nombre. dialecto
// vacío detecta el del SQL; si hay empate, CodigoDialectoAmbiguo con los
// candidatos. Sin motores solo analiza SQLite y Draw.io.
func Analizar(nombre string, datos []byte, dialecto string) (*Propuesta, error) {
	return AnalizarCon(context.Background(), nombre, datos, dialecto, Motores{})
}

// AnalizarCon es Analizar con los motores de @dbml/core.
func AnalizarCon(ctx context.Context, nombre string, datos []byte, dialecto string, mo Motores) (*Propuesta, error) {
	suma := sha256.Sum256(datos)
	var p *Propuesta
	var err error
	switch strings.ToLower(path.Ext(strings.ReplaceAll(nombre, "\\", "/"))) {
	case ".drawio", ".xml":
		p, err = desdeDrawio(datos)
	case ".sql":
		p, err = desdeSQL(ctx, datos, sql.Dialecto(dialecto), mo)
	default:
		return nil, validation.Nuevo(CodigoFormatoNoAdmitido, nil)
	}
	if err != nil {
		return nil, err
	}
	p.Huella = hex.EncodeToString(suma[:])
	p.anadirEsquema()
	return p, nil
}

func (p *Propuesta) anadirEsquema() {
	var objs []Objeto
	for _, t := range p.Esquema.Tablas {
		objs = append(objs, Objeto{ID: idTabla(t.Ref()), Tipo: TipoTabla, Etiqueta: t.Nombre, Seleccionado: true})
	}
	for k, f := range p.Esquema.ClavesForaneas {
		objs = append(objs, Objeto{ID: idRelacion(k), Tipo: TipoRelacion, Etiqueta: f.Tabla.Nombre + " → " + f.Referencia.Nombre, Seleccionado: true})
	}
	p.Objetos = append(objs, p.Objetos...)
}

func desdeDrawio(datos []byte) (*Propuesta, error) {
	d, err := drawio.Analizar(datos, drawio.Opciones{})
	if err != nil {
		return nil, err
	}
	p := &Propuesta{Origen: OrigenDrawio, Esquema: d.Esquema}
	for _, o := range d.Objetos {
		if o.Tipo != drawio.TipoGrafico {
			continue
		}
		perdidas := append([]string{PerdidaSinDocumento}, o.Perdidas...)
		p.Objetos = append(p.Objetos, Objeto{ID: "grafico:" + o.ID, Tipo: TipoGrafico, Etiqueta: o.Etiqueta, Perdidas: perdidas})
	}
	for _, b := range d.Bloqueados {
		p.Avisos = append(p.Avisos, Incidencia{Codigo: drawio.CodigoContenidoActivo, Parametros: map[string]string{"motivo": b.Motivo}})
	}
	for _, dg := range d.Diagnosticos {
		p.Avisos = append(p.Avisos, Incidencia{Codigo: dg.Codigo, Parametros: dg.Parametros})
	}
	return p, nil
}

func desdeSQL(ctx context.Context, datos []byte, d sql.Dialecto, mo Motores) (*Propuesta, error) {
	if !utf8.Valid(datos) {
		return nil, validation.Nuevo(CodigoCodificacion, nil)
	}
	texto := string(datos)
	if d == "" {
		det, candidatos := sql.Detectar(texto)
		if det == "" {
			var cs []string
			for _, c := range candidatos {
				cs = append(cs, string(c))
			}
			return nil, validation.Nuevo(CodigoDialectoAmbiguo, map[string]string{"candidatos": strings.Join(cs, ",")})
		}
		d = det
	}
	if !slices.Contains(sql.Dialectos, d) {
		return nil, validation.Nuevo(sql.CodigoDialectoNoAdmitido, map[string]string{"dialecto": "otro"})
	}
	if d != sql.SQLite && (mo.SQL == nil || mo.DBML == nil) {
		return nil, validation.Nuevo(CodigoAnalizadorPendiente, map[string]string{"dialecto": string(d)})
	}
	div, err := sql.Dividir(texto, sql.Opciones{Dialecto: d})
	if err != nil {
		return nil, err
	}
	p := &Propuesta{Origen: OrigenSQL, Dialecto: d}
	for _, a := range div.Avisos {
		p.Avisos = append(p.Avisos, Incidencia(a))
	}
	for _, e := range div.Errores {
		p.Errores = append(p.Errores, Incidencia(e))
	}
	if d != sql.SQLite {
		return p, p.desdeDBMLCore(ctx, div.Sentencias, mo)
	}
	r := sqlite.Analizar(div.Sentencias)
	p.Esquema = r.Esquema
	for _, n := range r.NoInterpretadas {
		p.NoInterpretadas = append(p.NoInterpretadas, NoInterpretada(n))
	}
	for _, e := range r.Errores {
		p.Errores = append(p.Errores, Incidencia(e))
	}
	return p, nil
}

// Confirmar devuelve el DBML de los objetos elegidos. seleccion nil toma
// los preseleccionados; una relación entra solo si sus dos tablas entran.
func Confirmar(p *Propuesta, seleccion []string) (string, []ddl.Aviso, error) {
	elegidos := map[string]bool{}
	if seleccion == nil {
		for _, o := range p.Objetos {
			if o.Seleccionado {
				elegidos[o.ID] = true
			}
		}
	} else {
		if len(seleccion) == 0 {
			return "", nil, validation.Nuevo(CodigoSeleccionVacia, nil)
		}
		for _, id := range seleccion {
			i := slices.IndexFunc(p.Objetos, func(o Objeto) bool { return o.ID == id })
			if i < 0 || p.Objetos[i].Tipo == TipoGrafico {
				return "", nil, validation.Nuevo(CodigoSeleccionNoValida, nil)
			}
			elegidos[id] = true
		}
		// Elegir una tabla sin decir nada de sus relaciones las incluye si
		// la otra tabla también está.
		hayRelacion := slices.ContainsFunc(seleccion, func(s string) bool { return strings.HasPrefix(s, "relacion:") })
		if !hayRelacion {
			for k := range p.Esquema.ClavesForaneas {
				elegidos[idRelacion(k)] = true
			}
		}
	}
	var e ddl.Esquema
	for _, t := range p.Esquema.Tablas {
		if elegidos[idTabla(t.Ref())] {
			e.Tablas = append(e.Tablas, t)
		}
	}
	if len(e.Tablas) == 0 {
		return "", nil, validation.Nuevo(CodigoSeleccionVacia, nil)
	}
	for k, f := range p.Esquema.ClavesForaneas {
		if elegidos[idRelacion(k)] && elegidos[idTabla(f.Tabla)] && elegidos[idTabla(f.Referencia)] {
			e.ClavesForaneas = append(e.ClavesForaneas, f)
		}
	}
	texto, avisos := EscribirDBML(e)
	return texto, avisos, nil
}

const maxTextoNoInterpretada = 512

func acotarTexto(s string) string {
	if len(s) <= maxTextoNoInterpretada {
		return s
	}
	n := maxTextoNoInterpretada
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// desdeDBMLCore analiza el SQL de PostgreSQL, SQL Server o MySQL con
// @dbml/core por sentencia y fusiona los resultados en Go (T018 y T030): lo
// que la biblioteca rechaza se informa con su línea y el resto sigue.
func (p *Propuesta) desdeDBMLCore(ctx context.Context, ss []sql.Sentencia, mo Motores) error {
	for _, s := range ss {
		if !s.Descartada && !Interpretable(s) && s.Clase != sql.ClaseDatos {
			p.NoInterpretadas = append(p.NoInterpretadas, NoInterpretada{Linea: s.Linea, Texto: acotarTexto(s.Texto)})
		}
	}
	r, err := mo.SQL.Importar(ctx, p.Dialecto, ss)
	if err != nil {
		return err
	}
	for _, e := range r.Errores {
		p.Errores = append(p.Errores, Incidencia(e))
	}
	for _, a := range r.Avisos {
		p.Avisos = append(p.Avisos, Incidencia(a))
	}
	if strings.TrimSpace(r.DBML) == "" {
		return nil
	}
	m, _, err := mo.DBML.Analizar(ctx, r.DBML)
	if err != nil {
		return err
	}
	if m == nil {
		// Una relación hacia una tabla ausente no compila: se descartan las
		// relaciones y se avisa.
		sin, n := sinRelaciones(r.DBML)
		m, _, err = mo.DBML.Analizar(ctx, sin)
		if err != nil {
			return err
		}
		if m == nil {
			return validation.Nuevo(CodigoDBMLNoValido, nil)
		}
		p.Avisos = append(p.Avisos, Incidencia{Codigo: CodigoRelacionSinTabla, Parametros: map[string]string{"cantidad": strconv.Itoa(n)}})
	}
	var avisos []ddl.Aviso
	p.Esquema, avisos = ddl.DesdeModelo(m)
	for _, a := range avisos {
		p.Avisos = append(p.Avisos, Incidencia{Codigo: a.Codigo, Parametros: a.Parametros})
	}
	return nil
}

func sinRelaciones(dbml string) (string, int) {
	var out []string
	n := 0
	for l := range strings.SplitSeq(dbml, "\n") {
		if strings.HasPrefix(l, "Ref") {
			n++
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n"), n
}
