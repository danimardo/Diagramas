//go:build windows

// Frontera con la API ODBC de Windows: punteros a búferes, SQLRETURN de 16
// bits y retornos de liberación sin uso.
//
//nolint:gosec // ver arriba
package odbc

import (
	"runtime"
	"strconv"
	"time"
	"unsafe"

	"github.com/alexbrainman/odbc/api"
	"golang.org/x/sys/windows"

	"diagramas/internal/connectors"
)

// Funciones de odbc32.dll. alexbrainman/odbc aporta las constantes y la
// conversión UTF-16; las funciones de catálogo no están en su paquete api.
var (
	odbc32             = windows.NewLazySystemDLL("odbc32.dll")
	procAllocHandle    = odbc32.NewProc("SQLAllocHandle")
	procFreeHandle     = odbc32.NewProc("SQLFreeHandle")
	procSetEnvAttr     = odbc32.NewProc("SQLSetEnvAttr")
	procSetConnectAttr = odbc32.NewProc("SQLSetConnectAttrW")
	procSetStmtAttr    = odbc32.NewProc("SQLSetStmtAttrW")
	procDriverConnect  = odbc32.NewProc("SQLDriverConnectW")
	procDisconnect     = odbc32.NewProc("SQLDisconnect")
	procGetDiagRec     = odbc32.NewProc("SQLGetDiagRecW")
	procGetInfo        = odbc32.NewProc("SQLGetInfoW")
	procTables         = odbc32.NewProc("SQLTablesW")
	procColumns        = odbc32.NewProc("SQLColumnsW")
	procPrimaryKeys    = odbc32.NewProc("SQLPrimaryKeysW")
	procForeignKeys    = odbc32.NewProc("SQLForeignKeysW")
	procFetch          = odbc32.NewProc("SQLFetch")
	procGetData        = odbc32.NewProc("SQLGetData")
	procCloseCursor    = odbc32.NewProc("SQLCloseCursor")
	procFreeStmt       = odbc32.NewProc("SQLFreeStmt")
)

// Atributos y valores de la API ODBC que no exporta el paquete api.
const (
	sqlAttrAccessMode        = 101
	sqlModeReadOnly          = 1
	sqlAttrLoginTimeout      = 103
	sqlAttrConnectionTimeout = 113
	sqlAttrQueryTimeout      = 0
	sqlIsUInteger            = ^uintptr(4) // SQL_IS_UINTEGER = -5
	sqlDBMSName              = 17
	sqlDBMSVer               = 18
	sqlClose                 = 0
)

// sqlCWChar es SQL_C_WCHAR (-8) en complemento a dos.
const sqlCWChar = ^uintptr(7)

type conexion struct {
	env, dbc    uintptr
	controlador string
	consulta    time.Duration
}

// llamar invoca una función de odbc32.dll y devuelve su SQLRETURN, un
// SQLSMALLINT. El error de Call es el último error de Windows y no aplica a
// ODBC, que informa por SQLRETURN y SQLGetDiagRec. uintptrescapes lleva al
// montón lo apuntado por uintptr(unsafe.Pointer(&x)) en los argumentos, para
// que un crecimiento de la pila no deje punteros colgantes.
//
//go:uintptrescapes
func llamar(p *windows.LazyProc, args ...uintptr) int16 {
	r, _, _ := p.Call(args...)
	return int16(r) // SQLRETURN es SQLSMALLINT: la conversión trunca a propósito
}

func exito(r int16) bool {
	return r == api.SQL_SUCCESS || r == api.SQL_SUCCESS_WITH_INFO
}

// diagnostico lee el primer registro de diagnóstico: SQLSTATE y error
// nativo. El texto del mensaje no se lee para no arrastrar contenido.
func diagnostico(tipo, h uintptr) (string, int32) {
	estado := make([]uint16, 6)
	var nativo int32
	var largo int16
	r := llamar(procGetDiagRec, tipo, h, 1, uintptr(unsafe.Pointer(&estado[0])),
		uintptr(unsafe.Pointer(&nativo)), 0, 0, uintptr(unsafe.Pointer(&largo)))
	if !exito(r) {
		return "", 0
	}
	return api.UTF16ToString(estado), nativo
}

func (c *conexion) fallo(tipo, h uintptr) *connectors.Fallo {
	estado, nativo := diagnostico(tipo, h)
	return clasificar(estado, nativo, c.controlador)
}

func conectar(texto, controlador string, t connectors.Tiempos) (*conexion, *connectors.Fallo) {
	if err := odbc32.Load(); err != nil {
		return nil, connectors.NuevoFallo(connectors.ClaseControlador, CodigoSinGestor)
	}
	c := &conexion{controlador: controlador, consulta: t.Catalogo}
	if r := llamar(procAllocHandle, api.SQL_HANDLE_ENV, 0, uintptr(unsafe.Pointer(&c.env))); !exito(r) {
		return nil, connectors.NuevoFallo(connectors.ClaseControlador, CodigoSinGestor)
	}
	llamar(procSetEnvAttr, c.env, api.SQL_ATTR_ODBC_VERSION, api.SQL_OV_ODBC3, 0) // el resultado se comprueba al conectar
	if r := llamar(procAllocHandle, api.SQL_HANDLE_DBC, c.env, uintptr(unsafe.Pointer(&c.dbc))); !exito(r) {
		f := c.fallo(api.SQL_HANDLE_ENV, c.env)
		llamar(procFreeHandle, api.SQL_HANDLE_ENV, c.env) // liberación
		return nil, f
	}
	segundos := func(d time.Duration) uintptr { return uintptr(max(1, int(d.Seconds()))) }
	llamar(procSetConnectAttr, c.dbc, sqlAttrLoginTimeout, segundos(t.Conectar), sqlIsUInteger)      // orientativo
	llamar(procSetConnectAttr, c.dbc, sqlAttrConnectionTimeout, segundos(t.Catalogo), sqlIsUInteger) // orientativo
	llamar(procSetConnectAttr, c.dbc, sqlAttrAccessMode, sqlModeReadOnly, sqlIsUInteger)             // orientativo según el controlador
	entrada := api.StringToUTF16(texto)
	r := llamar(procDriverConnect, c.dbc, 0, uintptr(unsafe.Pointer(&entrada[0])), ^uintptr(2), // SQL_NTS = -3
		0, 0, 0, api.SQL_DRIVER_NOPROMPT)
	for i := range entrada {
		entrada[i] = 0
	}
	if !exito(r) {
		f := c.fallo(api.SQL_HANDLE_DBC, c.dbc)
		llamar(procFreeHandle, api.SQL_HANDLE_DBC, c.dbc) // liberación
		llamar(procFreeHandle, api.SQL_HANDLE_ENV, c.env) // liberación
		return nil, f
	}
	return c, nil
}

func (c *conexion) cerrar() {
	llamar(procDisconnect, c.dbc)                     // liberación
	llamar(procFreeHandle, api.SQL_HANDLE_DBC, c.dbc) // liberación
	llamar(procFreeHandle, api.SQL_HANDLE_ENV, c.env) // liberación
}

func (c *conexion) info(tipo uintptr) (string, *connectors.Fallo) {
	buf := make([]uint16, 256)
	var largo int16
	r := llamar(procGetInfo, c.dbc, tipo, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)*2), uintptr(unsafe.Pointer(&largo)))
	if !exito(r) {
		return "", c.fallo(api.SQL_HANDLE_DBC, c.dbc)
	}
	return api.UTF16ToString(buf), nil
}

func (c *conexion) version() (string, *connectors.Fallo) {
	nombre, f := c.info(sqlDBMSName)
	if f != nil {
		return "", f
	}
	v, f := c.info(sqlDBMSVer)
	if f != nil {
		return "", f
	}
	return nombre + " " + v, nil
}

// sentencia es un manejador de sentencia para una función de catálogo.
type sentencia struct {
	c *conexion
	h uintptr
}

func (c *conexion) sentencia() (*sentencia, *connectors.Fallo) {
	s := &sentencia{c: c}
	if r := llamar(procAllocHandle, api.SQL_HANDLE_STMT, c.dbc, uintptr(unsafe.Pointer(&s.h))); !exito(r) {
		return nil, c.fallo(api.SQL_HANDLE_DBC, c.dbc)
	}
	llamar(procSetStmtAttr, s.h, sqlAttrQueryTimeout, uintptr(max(1, int(c.consulta.Seconds()))), sqlIsUInteger) // orientativo
	return s, nil
}

func (s *sentencia) liberar() {
	llamar(procFreeStmt, s.h, sqlClose)              // liberación
	llamar(procFreeHandle, api.SQL_HANDLE_STMT, s.h) // liberación
}

// vivos conserva los textos UTF-16 pasados a odbc32.dll hasta después de
// cada llamada.
type vivos [][]uint16

// texto devuelve un puntero UTF-16 y su longitud, o nulo para «todos».
func (vs *vivos) texto(v *string) (uintptr, uintptr) {
	if v == nil {
		return 0, 0
	}
	u := api.StringToUTF16(*v)
	*vs = append(*vs, u)
	return uintptr(unsafe.Pointer(&u[0])), uintptr(len(u) - 1)
}

// recorrer lee cada fila de la función de catálogo como textos; nil es NULL.
func (s *sentencia) recorrer(columnas int, fila func([]*string)) *connectors.Fallo {
	defer llamar(procCloseCursor, s.h) // liberación
	for {
		r := llamar(procFetch, s.h)
		if r == api.SQL_NO_DATA {
			return nil
		}
		if !exito(r) {
			return s.c.fallo(api.SQL_HANDLE_STMT, s.h)
		}
		valores := make([]*string, columnas)
		for i := range columnas {
			v, f := s.dato(i + 1)
			if f != nil {
				return f
			}
			valores[i] = v
		}
		fila(valores)
	}
}

func (s *sentencia) dato(columna int) (*string, *connectors.Fallo) {
	var resultado []uint16
	buf := make([]uint16, 1024)
	for {
		var largo int64
		r := llamar(procGetData, s.h, uintptr(columna), sqlCWChar, uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)*2), uintptr(unsafe.Pointer(&largo)))
		ret := r
		if ret == api.SQL_NO_DATA {
			break
		}
		if !exito(r) {
			return nil, s.c.fallo(api.SQL_HANDLE_STMT, s.h)
		}
		if largo == api.SQL_NULL_DATA {
			return nil, nil
		}
		if ret == api.SQL_SUCCESS_WITH_INFO {
			// Truncado: el búfer lleno menos el terminador; sigue en la siguiente llamada.
			resultado = append(resultado, buf[:len(buf)-1]...)
			continue
		}
		n := min(int(largo/2), len(buf)-1)
		resultado = append(resultado, buf[:max(0, n)]...)
		break
	}
	v := windows.UTF16ToString(resultado)
	return &v, nil
}

func val(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// esquema devuelve el esquema ODBC o, si el controlador no usa esquemas
// (MySQL, MariaDB), el catálogo, que hace de base de datos.
func esquema(catalogo, esq *string) string {
	if esq == nil || *esq == "" {
		return val(catalogo)
	}
	return *esq
}

func entero(p *string) int {
	n, _ := strconv.Atoi(val(p))
	return n
}

var reglas = map[int]string{0: connectors.AccionCascada, 1: connectors.AccionRestringir, 2: connectors.AccionNulo,
	3: connectors.AccionSinAccion, 4: connectors.AccionPredeterminado}

func (c *conexion) leer(a *connectors.Armador) *connectors.Fallo {
	type tabla struct{ catalogo, esquema, nombre *string }
	var tablas []tabla

	// odbc/tablas
	s, f := c.sentencia()
	if f != nil {
		return f
	}
	tipos := "TABLE,VIEW"
	var vs vivos
	pt, lt := vs.texto(&tipos)
	r := llamar(procTables, s.h, 0, 0, 0, 0, 0, 0, pt, lt)
	runtime.KeepAlive(vs)
	if !exito(r) {
		defer s.liberar()
		return c.fallo(api.SQL_HANDLE_STMT, s.h)
	}
	f = s.recorrer(4, func(v []*string) {
		t := connectors.TipoTabla
		if val(v[3]) == "VIEW" {
			t = connectors.TipoVista
		}
		a.Objeto(esquema(v[0], v[1]), val(v[2]), t)
		tablas = append(tablas, tabla{v[0], v[1], v[2]})
	})
	s.liberar()
	if f != nil {
		return f
	}

	// odbc/columnas, odbc/primarias y odbc/foraneas, por tabla.
	for _, t := range tablas {
		var vs vivos
		pc, lc := vs.texto(t.catalogo)
		pe, le := vs.texto(t.esquema)
		pn, ln := vs.texto(t.nombre)
		pasos := []struct {
			proc     *windows.LazyProc
			args     []uintptr
			columnas int
			fila     func([]*string)
		}{
			{procColumns, []uintptr{pc, lc, pe, le, pn, ln, 0, 0}, 18, func(v []*string) {
				// Esquema y tabla son patrones en SQLColumns: solo se aceptan
				// las filas de la tabla exacta.
				if val(v[0]) != val(t.catalogo) || val(v[1]) != val(t.esquema) || val(v[2]) != val(t.nombre) {
					return
				}
				col := connectors.Columna{Nombre: val(v[3]), Posicion: entero(v[16]), Tipo: val(v[5]), Nula: entero(v[10]) != 0}
				col.Predefinido = v[12]
				a.Columna(esquema(v[0], v[1]), val(v[2]), col)
			}},
			{procPrimaryKeys, []uintptr{pc, lc, pe, le, pn, ln}, 6, func(v []*string) {
				a.Restriccion(esquema(v[0], v[1]), val(v[2]), val(v[5]), connectors.RestriccionPrimaria, entero(v[4]), val(v[3]), "", "", "", "", "")
			}},
			{procForeignKeys, []uintptr{0, 0, 0, 0, 0, 0, pc, lc, pe, le, pn, ln}, 12, func(v []*string) {
				a.Restriccion(esquema(v[4], v[5]), val(v[6]), val(v[11]), connectors.RestriccionForanea, entero(v[8]), val(v[7]),
					esquema(v[0], v[1]), val(v[2]), val(v[3]), reglas[entero(v[9])], reglas[entero(v[10])])
			}},
		}
		for _, p := range pasos {
			s, f := c.sentencia()
			if f != nil {
				return f
			}
			r := llamar(p.proc, append([]uintptr{s.h}, p.args...)...)
			runtime.KeepAlive(vs)
			if !exito(r) {
				f = c.fallo(api.SQL_HANDLE_STMT, s.h)
			} else {
				f = s.recorrer(p.columnas, p.fila)
			}
			s.liberar()
			if f != nil {
				return f
			}
		}
	}
	return nil
}
