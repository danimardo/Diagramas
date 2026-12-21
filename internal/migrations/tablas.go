package migrations

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"diagramas/data/equivalencias"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
)

func ddlTipoSeguro(t string) bool { return ddl.TipoSeguro(t) }

// Motor identifica el dialecto de destino u origen. Es el de 011.
type Motor = sql.Dialecto

// nombreTabla es el nombre que usan los CSV de data/equivalencias.
func nombreTabla(m Motor) string {
	switch m {
	case sql.PostgreSQL:
		return "PostgreSQL"
	case sql.SQLServer:
		return "SQL Server"
	case sql.MySQL:
		return "MySQL"
	case sql.MariaDB:
		return "MariaDB"
	case sql.SQLite:
		return "SQLite"
	}
	return string(m)
}

// Clase de la equivalencia de un tipo (contracts/equivalencias.md).
type Clase string

// Clases.
const (
	ClaseEquivalente        Clase = "equivalente"
	ClaseConPerdida         Clase = "con-perdida"
	ClaseSinCorrespondencia Clase = "sin-correspondencia"
)

// Resolucion de la traducción de un tipo para la migración.
type ResultadoTipo string

// Resultados. Solo las filas verificadas, equivalentes y sin ambigüedad se
// aplican solas; las demás nunca se eligen por la persona.
const (
	TipoAplicar   ResultadoTipo = "aplicar"
	TipoBloqueado ResultadoTipo = "bloqueado"
	TipoDecision  ResultadoTipo = "decision"
)

// FilaTipo es una fila de pares.csv.
type FilaTipo struct {
	Origen, Destino         Motor
	TipoOrigen, TipoDestino string
	Condicion               string
	Clase                   Clase
	Ambigua                 bool
	Motivo                  string
	Verificada              bool
}

// Capacidad de DDL transaccional: «si», «no» o «parcial».
type Capacidad string

// Capacidades de transaccional.csv.
const (
	CapSi      Capacidad = "si"
	CapNo      Capacidad = "no"
	CapParcial Capacidad = "parcial"
)

// FilaTransaccional es una fila de transaccional.csv.
type FilaTransaccional struct {
	Motor      Motor
	Versiones  string
	Operacion  string
	Capacidad  Capacidad
	Nota       string
	Verificada bool
}

// Tablas son los datos revisables de equivalencias y transacciones.
type Tablas struct {
	Tipos         []FilaTipo
	Transaccional []FilaTransaccional
}

func motorDeTabla(s string) (Motor, bool) {
	for _, m := range sql.Dialectos {
		if nombreTabla(m) == s {
			return m, true
		}
	}
	return "", false
}

// CargarTablas lee las tablas incrustadas.
func CargarTablas() (*Tablas, error) { return CargarTablasDe(equivalencias.Archivos) }

func leerCSV(fsys fs.FS, nombre string, columnas int) ([][]string, error) {
	f, err := fsys.Open(nombre)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", nombre, err)
	}
	if len(filas) == 0 {
		return nil, fmt.Errorf("%s: vacío", nombre)
	}
	var r [][]string
	for i, fila := range filas[1:] {
		if len(fila) < columnas {
			return nil, fmt.Errorf("%s: la fila %d tiene %d columnas y se esperaban %d", nombre, i+2, len(fila), columnas)
		}
		r = append(r, fila)
	}
	return r, nil
}

// CargarTablasDe lee pares.csv y transaccional.csv de un sistema de
// archivos (las pruebas y las correcciones del promotor).
func CargarTablasDe(fsys fs.FS) (*Tablas, error) {
	t := &Tablas{}
	pares, err := leerCSV(fsys, "pares.csv", 10)
	if err != nil {
		return nil, err
	}
	for _, f := range pares {
		o, ok1 := motorDeTabla(f[0])
		d, ok2 := motorDeTabla(f[1])
		c := Clase(f[5])
		if !ok1 || !ok2 || (c != ClaseEquivalente && c != ClaseConPerdida && c != ClaseSinCorrespondencia) {
			return nil, errors.New("pares.csv: fila no válida: " + strings.Join(f[:6], ","))
		}
		t.Tipos = append(t.Tipos, FilaTipo{Origen: o, Destino: d, TipoOrigen: f[2], TipoDestino: f[3], Condicion: f[4],
			Clase: c, Ambigua: f[6] == "sí" || f[6] == "si", Motivo: f[7], Verificada: f[8] == "verificado"})
	}
	trans, err := leerCSV(fsys, "transaccional.csv", 7)
	if err != nil {
		return nil, err
	}
	for _, f := range trans {
		m, ok := motorDeTabla(f[0])
		c := Capacidad(f[3])
		if !ok || (c != CapSi && c != CapNo && c != CapParcial) {
			return nil, errors.New("transaccional.csv: fila no válida: " + strings.Join(f[:4], ","))
		}
		t.Transaccional = append(t.Transaccional, FilaTransaccional{Motor: m, Versiones: f[1], Operacion: f[2], Capacidad: c, Nota: f[4], Verificada: f[6] == "verificado"})
	}
	return t, nil
}

var reParametros = regexp.MustCompile(`\(.*\)`)

// BaseTipo normaliza un tipo a su nombre sin parámetros ni mayúsculas.
func BaseTipo(t string) string {
	t = strings.ToLower(strings.TrimSpace(reParametros.ReplaceAllString(t, "")))
	return strings.Join(strings.Fields(t), " ")
}

// Traduccion de un tipo entre motores.
type Traduccion struct {
	Resultado  ResultadoTipo
	Destino    string
	Clase      Clase
	Ambigua    bool
	Verificada bool
	// Motivo explica por qué no se aplica sola: el de la fila o uno propio
	// («sin-fila», «condicional», «sin-verificar»).
	Motivo string
}

// Traducir decide qué hacer con un tipo al pasar de un motor a otro. Solo
// una fila verificada, equivalente y sin ambigüedad se aplica sola. Una fila
// «sin verificar», sin correspondencia o ausente bloquea la operación. Una
// fila con pérdida, ambigua o condicionada por parámetros exige decisión
// explícita: nunca se elige un destino.
func (t *Tablas) Traducir(origen, destino Motor, tipo string) Traduccion {
	if origen == destino {
		return Traduccion{Resultado: TipoAplicar, Destino: tipo, Clase: ClaseEquivalente, Verificada: true, Motivo: "mismo-motor"}
	}
	base := BaseTipo(tipo)
	var cand []FilaTipo
	for _, f := range t.Tipos {
		if f.Origen == origen && f.Destino == destino && BaseTipo(f.TipoOrigen) == base {
			cand = append(cand, f)
		}
	}
	if len(cand) == 0 {
		return Traduccion{Resultado: TipoBloqueado, Motivo: "sin-fila"}
	}
	for _, f := range cand {
		if !f.Verificada {
			return Traduccion{Resultado: TipoBloqueado, Clase: f.Clase, Destino: f.TipoDestino, Ambigua: f.Ambigua, Motivo: "sin-verificar"}
		}
	}
	if len(cand) > 1 {
		return Traduccion{Resultado: TipoDecision, Verificada: true, Motivo: "condicional"}
	}
	f := cand[0]
	r := Traduccion{Destino: f.TipoDestino, Clase: f.Clase, Ambigua: f.Ambigua, Verificada: true, Motivo: f.Motivo}
	switch {
	case f.Clase == ClaseSinCorrespondencia:
		r.Resultado = TipoBloqueado
	case f.Clase == ClaseConPerdida || f.Ambigua || f.Condicion != "":
		r.Resultado = TipoDecision
	default:
		r.Resultado = TipoAplicar
	}
	return r
}

// versionCoincide indica si la versión de servidor está en el texto de
// versiones de una fila: «15 a 19», «8.4 y 9.7», «10.11; 11.4» o «3.54.1».
func versionCoincide(texto, version string) bool {
	version = strings.TrimSpace(version)
	if version == "" {
		return false
	}
	if a, b, ok := strings.Cut(texto, " a "); ok {
		v, e1 := primerNumero(version)
		lo, e2 := primerNumero(strings.TrimSpace(a))
		hi, e3 := primerNumero(strings.TrimSpace(b))
		return e1 == nil && e2 == nil && e3 == nil && v >= lo && v <= hi
	}
	for _, p := range strings.FieldsFunc(texto, func(r rune) bool { return r == ';' || r == ',' }) {
		for q := range strings.SplitSeq(p, " y ") {
			q = strings.TrimSpace(q)
			if q != "" && (version == q || strings.HasPrefix(version, q+".")) {
				return true
			}
		}
	}
	return false
}

func primerNumero(s string) (int, error) {
	n, _, _ := strings.Cut(s, ".")
	return strconv.Atoi(n)
}

var reLetrasParam = regexp.MustCompile(`^[A-Za-z, ]+$`)

// InstanciarTipo sustituye los parámetros de la plantilla del destino
// («char(n)», «numeric(p,s)») por los del tipo de origen. Devuelve false si la
// plantilla no es un tipo emitible (texto libre, parámetros que el origen no
// aporta): nada se inventa.
func InstanciarTipo(origen, plantilla string) (string, bool) {
	plantilla = strings.TrimSpace(plantilla)
	if plantilla == "" || strings.ContainsAny(plantilla, "—/") || strings.Contains(plantilla, " o ") {
		return "", false
	}
	i := strings.Index(plantilla, "(")
	if i < 0 {
		return plantilla, ddlTipoSeguro(plantilla)
	}
	if !strings.HasSuffix(plantilla, ")") {
		return "", false
	}
	base, params := plantilla[:i], plantilla[i+1:len(plantilla)-1]
	// «max» es un literal del destino (varchar(max)), no un parámetro.
	if !reLetrasParam.MatchString(params) || strings.EqualFold(strings.TrimSpace(params), "max") {
		return plantilla, ddlTipoSeguro(plantilla)
	}
	j := strings.Index(origen, "(")
	if j < 0 || !strings.HasSuffix(origen, ")") {
		return "", false
	}
	valores := origen[j+1 : len(origen)-1]
	if strings.Count(valores, ",") != strings.Count(params, ",") {
		return "", false
	}
	r := base + "(" + valores + ")"
	return r, ddlTipoSeguro(r)
}
