// Package emit genera sentencias ALTER, CREATE, DROP y RENAME por dialecto y
// los envoltorios transaccionales de las migraciones de 015 (T018). Es puro:
// no abre conexiones, no ejecuta nada ni usa el anfitrión JS. De 011 solo
// reutiliza el citado de identificadores y los saneadores de ddl. Toda
// entrada de la persona (identificadores, tipos, expresiones, comentarios)
// se cita o se rechaza; nunca se interpola sin comprobar.
package emit

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
)

// Tipos de operación. Los comparte internal/migrations.
const (
	CrearTabla       = "crear-tabla"
	BorrarTabla      = "borrar-tabla"
	RenombrarTabla   = "renombrar-tabla"
	AnadirColumna    = "anadir-columna"
	BorrarColumna    = "borrar-columna"
	RenombrarColumna = "renombrar-columna"
	CambiarTipo      = "cambiar-tipo"
	CambiarNulidad   = "cambiar-nulidad"
	CambiarPredeterm = "cambiar-predeterminado"
	CrearIndice      = "crear-indice"
	BorrarIndice     = "borrar-indice"
	CrearUnica       = "crear-unica"
	BorrarUnica      = "borrar-unica"
	CrearClavePrim   = "crear-clave-primaria"
	BorrarClavePrim  = "borrar-clave-primaria"
	CrearForanea     = "crear-clave-foranea"
	BorrarForanea    = "borrar-clave-foranea"
)

// ErrOperacionNoValida: una entrada que no se puede emitir con seguridad.
var ErrOperacionNoValida = errors.New("operación no emitible")

// Columna de una tabla nueva.
type Columna struct {
	Nombre         string
	Tipo           string
	Nula           bool
	Predeterminado string
}

// Op es una operación en los términos de la emisión.
type Op struct {
	Tipo                   string
	Esquema, Tabla         string
	Columna, Nuevo, Nombre string
	TipoAntes, TipoDespues string
	Nula                   bool
	Predeterminado         string
	Columnas               []string
	Definiciones           []Columna
	Clave                  []string
	Unico                  bool
	RefEsquema, RefTabla   string
	RefColumnas            []string
	AlBorrar, AlActualizar string
}

// Resultado de emitir una operación. Si Manual no está vacío, el dialecto no
// tiene equivalente directo o faltan datos: no se escribe SQL y la operación
// va al archivo de revisión manual con ese motivo.
type Resultado struct {
	Sentencias []string
	Manual     string
}

func rechazo(formato string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrOperacionNoValida, fmt.Sprintf(formato, a...))
}

func id(d sql.Dialecto, s string) (string, error) {
	// Un identificador con saltos de línea o control es legal si se cita, pero
	// rompe el análisis línea a línea y los comentarios: se rechaza.
	if strings.ContainsFunc(s, func(r rune) bool {
		return r < 0x20 || r == 0x7f || r == '\u2028' || r == '\u2029' || r == '\u0085'
	}) {
		return "", rechazo("carácter de control en un identificador")
	}
	r, err := ddl.Identificador(d, s)
	if err != nil {
		return "", rechazo("%v", err)
	}
	return r, nil
}

func ids(d sql.Dialecto, ss []string) (string, error) {
	if len(ss) == 0 {
		return "", rechazo("lista de columnas vacía")
	}
	p := make([]string, len(ss))
	for i, s := range ss {
		q, err := id(d, s)
		if err != nil {
			return "", err
		}
		p[i] = q
	}
	return strings.Join(p, ", "), nil
}

func calificado(d sql.Dialecto, esq, nombre string) (string, error) {
	n, err := id(d, nombre)
	if err != nil {
		return "", err
	}
	if esq == "" {
		return n, nil
	}
	e, err := id(d, esq)
	if err != nil {
		return "", err
	}
	return e + "." + n, nil
}

func tipoSeguro(t string) (string, error) {
	if !ddl.TipoSeguro(t) {
		return "", rechazo("tipo no emitible")
	}
	return t, nil
}

func predeterminado(d sql.Dialecto, p string) (string, error) {
	// SQL Server no tiene literales booleanos.
	if d == sql.SQLServer {
		switch strings.ToLower(p) {
		case "true":
			p = "1"
		case "false":
			p = "0"
		}
	}
	if !ddl.ExpresionSegura(p) {
		return "", rechazo("expresión predeterminada no emitible")
	}
	return " DEFAULT " + p, nil
}

func accion(a string) (string, error) {
	a = strings.ToUpper(strings.Join(strings.Fields(a), " "))
	if slices.Contains([]string{"CASCADE", "SET NULL", "SET DEFAULT", "NO ACTION", "RESTRICT"}, a) {
		return a, nil
	}
	return "", rechazo("acción referencial no admitida")
}

func definicion(d sql.Dialecto, c Columna) (string, error) {
	n, err := id(d, c.Nombre)
	if err != nil {
		return "", err
	}
	t, err := tipoSeguro(c.Tipo)
	if err != nil {
		return "", err
	}
	s := n + " " + t
	if !c.Nula {
		s += " NOT NULL"
	}
	if c.Predeterminado != "" {
		p, err := predeterminado(d, c.Predeterminado)
		if err != nil {
			return "", err
		}
		s += p
	}
	return s, nil
}

func uno(s string) Resultado      { return Resultado{Sentencias: []string{s}} }
func manual(m string) Resultado   { return Resultado{Manual: m} }
func esMySQL(d sql.Dialecto) bool { return d == sql.MySQL || d == sql.MariaDB }

// Sentencias emite una operación en un dialecto. Cada sentencia termina en «;».
func Sentencias(d sql.Dialecto, o Op) (Resultado, error) {
	if !slices.Contains(sql.Dialectos, d) {
		return Resultado{}, rechazo("dialecto no admitido")
	}
	t, err := calificado(d, o.Esquema, o.Tabla)
	if err != nil {
		return Resultado{}, err
	}
	alt := "ALTER TABLE " + t + " "
	switch o.Tipo {
	case CrearTabla:
		var cols []string
		for _, c := range o.Definiciones {
			s, err := definicion(d, c)
			if err != nil {
				return Resultado{}, err
			}
			cols = append(cols, "  "+s)
		}
		if len(o.Clave) > 0 {
			k, err := ids(d, o.Clave)
			if err != nil {
				return Resultado{}, err
			}
			cols = append(cols, "  PRIMARY KEY ("+k+")")
		}
		if len(cols) == 0 {
			return Resultado{}, rechazo("una tabla sin columnas")
		}
		return uno("CREATE TABLE " + t + " (\n" + strings.Join(cols, ",\n") + "\n);"), nil
	case BorrarTabla:
		return uno("DROP TABLE " + t + ";"), nil
	case RenombrarTabla:
		n, err := id(d, o.Nuevo)
		if err != nil {
			return Resultado{}, err
		}
		switch d {
		case sql.SQLServer:
			return uno("EXEC sp_rename N" + ddl.Cadena(d, t) + ", N" + ddl.Cadena(d, o.Nuevo) + ", N'OBJECT';"), nil
		case sql.MySQL, sql.MariaDB:
			nq, err := calificado(d, o.Esquema, o.Nuevo)
			if err != nil {
				return Resultado{}, err
			}
			return uno("RENAME TABLE " + t + " TO " + nq + ";"), nil
		}
		return uno(alt + "RENAME TO " + n + ";"), nil
	case AnadirColumna:
		c, err := definicion(d, Columna{o.Columna, o.TipoDespues, o.Nula, o.Predeterminado})
		if err != nil {
			return Resultado{}, err
		}
		if d == sql.SQLServer {
			return uno(alt + "ADD " + c + ";"), nil
		}
		return uno(alt + "ADD COLUMN " + c + ";"), nil
	case BorrarColumna:
		c, err := id(d, o.Columna)
		if err != nil {
			return Resultado{}, err
		}
		return uno(alt + "DROP COLUMN " + c + ";"), nil
	case RenombrarColumna:
		c, err := id(d, o.Columna)
		if err != nil {
			return Resultado{}, err
		}
		n, err := id(d, o.Nuevo)
		if err != nil {
			return Resultado{}, err
		}
		if d == sql.SQLServer {
			return uno("EXEC sp_rename N" + ddl.Cadena(d, t+"."+c) + ", N" + ddl.Cadena(d, o.Nuevo) + ", N'COLUMN';"), nil
		}
		return uno(alt + "RENAME COLUMN " + c + " TO " + n + ";"), nil
	case CambiarTipo, CambiarNulidad:
		return cambiarColumna(d, o, alt)
	case CambiarPredeterm:
		c, err := id(d, o.Columna)
		if err != nil {
			return Resultado{}, err
		}
		if d == sql.SQLServer || d == sql.SQLite {
			return manual("sin-equivalente-directo"), nil
		}
		if o.Predeterminado == "" {
			return uno(alt + "ALTER COLUMN " + c + " DROP DEFAULT;"), nil
		}
		p, err := predeterminado(d, o.Predeterminado)
		if err != nil {
			return Resultado{}, err
		}
		return uno(alt + "ALTER COLUMN " + c + " SET" + p + ";"), nil
	case CrearIndice:
		n, err := id(d, o.Nombre)
		if err != nil {
			return Resultado{}, err
		}
		c, err := ids(d, o.Columnas)
		if err != nil {
			return Resultado{}, err
		}
		u := ""
		if o.Unico {
			u = "UNIQUE "
		}
		if d == sql.SQLite && o.Esquema != "" {
			e, err := id(d, o.Esquema)
			if err != nil {
				return Resultado{}, err
			}
			tn, _ := id(d, o.Tabla)
			return uno("CREATE " + u + "INDEX " + e + "." + n + " ON " + tn + " (" + c + ");"), nil
		}
		return uno("CREATE " + u + "INDEX " + n + " ON " + t + " (" + c + ");"), nil
	case BorrarIndice:
		if d == sql.PostgreSQL || d == sql.SQLite {
			n, err := calificado(d, o.Esquema, o.Nombre)
			if err != nil {
				return Resultado{}, err
			}
			return uno("DROP INDEX " + n + ";"), nil
		}
		n, err := id(d, o.Nombre)
		if err != nil {
			return Resultado{}, err
		}
		return uno("DROP INDEX " + n + " ON " + t + ";"), nil
	case CrearUnica, CrearForanea:
		return restriccion(d, o, alt)
	case BorrarUnica, BorrarForanea:
		if d == sql.SQLite {
			return manual("sin-equivalente-directo"), nil
		}
		n, err := id(d, o.Nombre)
		if err != nil {
			return Resultado{}, err
		}
		switch {
		case esMySQL(d) && o.Tipo == BorrarUnica:
			return uno(alt + "DROP INDEX " + n + ";"), nil
		case esMySQL(d):
			return uno(alt + "DROP FOREIGN KEY " + n + ";"), nil
		}
		return uno(alt + "DROP CONSTRAINT " + n + ";"), nil
	case CrearClavePrim:
		if d == sql.SQLite {
			return manual("sin-equivalente-directo"), nil
		}
		c, err := ids(d, o.Columnas)
		if err != nil {
			return Resultado{}, err
		}
		return uno(alt + "ADD PRIMARY KEY (" + c + ");"), nil
	case BorrarClavePrim:
		switch {
		case d == sql.SQLite:
			return manual("sin-equivalente-directo"), nil
		case esMySQL(d):
			return uno(alt + "DROP PRIMARY KEY;"), nil
		case o.Nombre == "":
			return manual("falta-nombre-de-restriccion"), nil
		}
		n, err := id(d, o.Nombre)
		if err != nil {
			return Resultado{}, err
		}
		return uno(alt + "DROP CONSTRAINT " + n + ";"), nil
	}
	return Resultado{}, rechazo("tipo de operación %q sin emisión", o.Tipo)
}

func cambiarColumna(d sql.Dialecto, o Op, alt string) (Resultado, error) {
	c, err := id(d, o.Columna)
	if err != nil {
		return Resultado{}, err
	}
	if o.TipoDespues != "" {
		if _, err := tipoSeguro(o.TipoDespues); err != nil {
			return Resultado{}, err
		}
	}
	if d == sql.SQLite {
		return manual("sin-equivalente-directo"), nil
	}
	tipo := o.TipoDespues
	if tipo == "" {
		if d == sql.PostgreSQL && o.Tipo == CambiarNulidad {
			if o.Nula {
				return uno(alt + "ALTER COLUMN " + c + " DROP NOT NULL;"), nil
			}
			return uno(alt + "ALTER COLUMN " + c + " SET NOT NULL;"), nil
		}
		return manual("falta-el-tipo-de-la-columna"), nil
	}
	if _, err := tipoSeguro(tipo); err != nil {
		return Resultado{}, err
	}
	nn := " NOT NULL"
	if o.Nula {
		nn = " NULL"
	}
	switch d {
	case sql.PostgreSQL:
		if o.Tipo == CambiarNulidad {
			if o.Nula {
				return uno(alt + "ALTER COLUMN " + c + " DROP NOT NULL;"), nil
			}
			return uno(alt + "ALTER COLUMN " + c + " SET NOT NULL;"), nil
		}
		return uno(alt + "ALTER COLUMN " + c + " TYPE " + tipo + ";"), nil
	case sql.SQLServer:
		return uno(alt + "ALTER COLUMN " + c + " " + tipo + nn + ";"), nil
	}
	return uno(alt + "MODIFY COLUMN " + c + " " + tipo + nn + ";"), nil
}

func restriccion(d sql.Dialecto, o Op, alt string) (Resultado, error) {
	n, err := id(d, o.Nombre)
	if err != nil {
		return Resultado{}, err
	}
	c, err := ids(d, o.Columnas)
	if err != nil {
		return Resultado{}, err
	}
	if o.Tipo == CrearUnica {
		if d == sql.SQLite {
			return manual("sin-equivalente-directo"), nil
		}
		return uno(alt + "ADD CONSTRAINT " + n + " UNIQUE (" + c + ");"), nil
	}
	r, err := calificado(d, o.RefEsquema, o.RefTabla)
	if err != nil {
		return Resultado{}, err
	}
	rc, err := ids(d, o.RefColumnas)
	if err != nil {
		return Resultado{}, err
	}
	var acciones strings.Builder
	for _, a := range [][2]string{{" ON DELETE ", o.AlBorrar}, {" ON UPDATE ", o.AlActualizar}} {
		if a[1] == "" {
			continue
		}
		v, err := accion(a[1])
		if err != nil {
			return Resultado{}, err
		}
		acciones.WriteString(a[0] + v)
	}
	if d == sql.SQLite {
		return manual("sin-equivalente-directo"), nil
	}
	s := alt + "ADD CONSTRAINT " + n + " FOREIGN KEY (" + c + ") REFERENCES " + r + " (" + rc + ")"
	s += acciones.String()
	return uno(s + ";"), nil
}

// Inversa devuelve la operación que deshace una estructural o condicionada.
// Las que pierden datos (borrados) no tienen inversa: dependen de una copia.
func Inversa(o Op) (Op, bool) {
	i := o
	switch o.Tipo {
	case CrearTabla:
		i.Tipo = BorrarTabla
	case AnadirColumna:
		i.Tipo = BorrarColumna
	case CrearIndice:
		i.Tipo = BorrarIndice
	case CrearUnica:
		i.Tipo = BorrarUnica
	case CrearForanea:
		i.Tipo = BorrarForanea
	case RenombrarTabla:
		i.Tabla, i.Nuevo = o.Nuevo, o.Tabla
	case RenombrarColumna:
		i.Columna, i.Nuevo = o.Nuevo, o.Columna
	case CambiarTipo:
		if o.TipoAntes == "" {
			return Op{}, false
		}
		i.TipoAntes, i.TipoDespues = o.TipoDespues, o.TipoAntes
	case CambiarNulidad:
		i.Nula = !o.Nula
	default:
		return Op{}, false
	}
	return i, true
}

// Estrategia de los envoltorios (global y bloques usan el mismo texto).
func Envolver(d sql.Dialecto, cuerpo []string) []string {
	ini, fin := "BEGIN;", "COMMIT;"
	switch d {
	case sql.SQLServer:
		return append(append([]string{"SET XACT_ABORT ON;", "BEGIN TRANSACTION;"}, cuerpo...), "COMMIT TRANSACTION;")
	case sql.MySQL, sql.MariaDB:
		ini = "START TRANSACTION;"
	}
	return append(append([]string{ini}, cuerpo...), fin)
}

// Cabecera de cada archivo: instantánea del catálogo y generación en UTC
// (RFC 3339). Todo se sanea para una línea de comentario.
type Cabecera struct {
	Tipo          string
	Dialecto      sql.Dialecto
	Version       string
	Documento     string
	Instantanea   time.Time
	GeneradoEn    time.Time
	Orden         int
	TotalArchivos int
}

// Texto devuelve la cabecera como líneas de comentario «--».
func (c Cabecera) Texto() string {
	var b strings.Builder
	l := func(s string) { b.WriteString("-- " + ddl.Comentario(s) + "\n") }
	l("Generado por Diagramas. No se ha ejecutado: revísalo antes de aplicarlo.")
	l("Tipo de archivo: " + c.Tipo)
	l("Dialecto: " + string(c.Dialecto) + " " + c.Version)
	l("Documento: " + c.Documento)
	if c.TotalArchivos > 1 {
		l(fmt.Sprintf("Orden de aplicación: %d de %d", c.Orden, c.TotalArchivos))
	}
	if c.Instantanea.IsZero() {
		l("Instantánea del catálogo de destino: no disponible")
	} else {
		l("Instantánea del catálogo de destino (UTC): " + c.Instantanea.UTC().Format(time.RFC3339))
	}
	l("Generado (UTC): " + c.GeneradoEn.UTC().Format(time.RFC3339))
	return b.String()
}

// Comentario devuelve un texto multilínea como comentarios «--», línea a línea.
func Comentario(s string) string {
	var b strings.Builder
	for _, l := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029' || r == '\u0085' }) {
		b.WriteString("-- " + ddl.Comentario(l) + "\n")
	}
	return b.String()
}
