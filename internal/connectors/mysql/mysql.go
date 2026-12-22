// Package mysql es el conector de MySQL y MariaDB (013 T012) con
// go-sql-driver/mysql: transacción READ ONLY, sin varias sentencias por
// consulta ni parámetros de sesión, y solo las consultas `mysql/*` de
// contracts/consultas.md.
package mysql

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"strconv"
	"strings"

	driver "github.com/go-sql-driver/mysql"

	"diagramas/internal/connectors"
)

// Conector de MySQL y MariaDB. El motor del catálogo sale de VERSION().
type Conector struct{ motor connectors.Motor }

// Nuevo crea el conector para MySQL.
func Nuevo() *Conector { return &Conector{motor: connectors.MotorMySQL} }

// NuevoMariaDB crea el conector para MariaDB.
func NuevoMariaDB() *Conector { return &Conector{motor: connectors.MotorMariaDB} }

// Motor devuelve el motor declarado.
func (c *Conector) Motor() connectors.Motor { return c.motor }

// configuracion construye la configuración del controlador con todas las
// opciones peligrosas desactivadas y sin parámetros de sesión (R2-21).
func configuracion(cx connectors.Conexion, s *connectors.Secreto) (*driver.Config, error) {
	p := cx.Parametros
	motor := cx.Motor
	if motor != connectors.MotorMariaDB {
		motor = connectors.MotorMySQL
	}
	if err := connectors.ValidarParametros(motor, p); err != nil {
		return nil, err
	}
	puerto := p.Puerto
	if puerto == 0 {
		puerto = 3306
	}
	cfg := driver.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(strings.Trim(p.Servidor, "[]"), strconv.Itoa(puerto))
	cfg.DBName = p.Base
	cfg.User = p.Usuario
	cfg.Passwd = s.Valor()
	cfg.Timeout = cx.Tiempos.Efectivos().Conectar
	cfg.Params = nil
	cfg.MultiStatements = false
	cfg.AllowAllFiles = false
	cfg.InterpolateParams = false
	cfg.AllowCleartextPasswords = false
	cfg.AllowOldPasswords = false
	if v := p.Opcion("tls"); v != "" {
		cfg.TLSConfig = v
	}
	return cfg, nil
}

var porNumero = map[uint16]connectors.Clase{
	1045: connectors.ClaseCredencialesRechazadas, // ER_ACCESS_DENIED_ERROR
	3118: connectors.ClaseCuentaBloqueada,        // ER_ACCOUNT_HAS_BEEN_LOCKED (MySQL)
	4151: connectors.ClaseCuentaBloqueada,        // ER_ACCOUNT_HAS_BEEN_LOCKED (MariaDB)
	1862: connectors.ClaseCuentaBloqueada,        // ER_MUST_CHANGE_PASSWORD_LOGIN
	1820: connectors.ClaseCuentaBloqueada,        // ER_MUST_CHANGE_PASSWORD
	1044: connectors.ClasePermisos,               // ER_DBACCESS_DENIED_ERROR
	1142: connectors.ClasePermisos,               // ER_TABLEACCESS_DENIED_ERROR
	1143: connectors.ClasePermisos,               // ER_COLUMNACCESS_DENIED_ERROR
	1227: connectors.ClasePermisos,               // ER_SPECIFIC_ACCESS_DENIED_ERROR
	1049: connectors.ClasePermisos,               // ER_BAD_DB_ERROR
	1040: connectors.ClaseConectividad,           // ER_CON_COUNT_ERROR
	1129: connectors.ClaseConectividad,           // ER_HOST_IS_BLOCKED
	1053: connectors.ClaseConectividad,           // ER_SERVER_SHUTDOWN
	3024: connectors.ClaseTiempoDeEspera,         // ER_QUERY_TIMEOUT
	1969: connectors.ClaseTiempoDeEspera,         // ER_STATEMENT_TIMEOUT (MariaDB)
	3159: connectors.ClaseTLS,                    // ER_SECURE_TRANSPORT_REQUIRED
}

// traducir clasifica un error (research.md R-003) sin su mensaje.
func traducir(ctx context.Context, err error) *connectors.Fallo {
	if me, ok := errors.AsType[*driver.MySQLError](err); ok {
		codigo := strconv.Itoa(int(me.Number))
		if c, ok := porNumero[me.Number]; ok {
			return connectors.NuevoFallo(c, codigo)
		}
		return connectors.NuevoFallo(connectors.ClaseDesconocido, codigo)
	}
	if f := connectors.ClasificarComun(ctx, err); f != nil {
		return f
	}
	if errors.Is(err, driver.ErrInvalidConn) || errors.Is(err, driver.ErrMalformPkt) {
		return connectors.NuevoFallo(connectors.ClaseConectividad, "CONEXION")
	}
	if errors.Is(err, driver.ErrNoTLS) {
		return connectors.NuevoFallo(connectors.ClaseTLS, "SIN-TLS")
	}
	return connectors.NuevoFallo(connectors.ClaseDesconocido, "MYSQL")
}

func abrir(cx connectors.Conexion, s *connectors.Secreto) (*sql.DB, *connectors.Vigia, *connectors.Fallo) {
	v := &connectors.Vigia{}
	cfg, err := configuracion(cx, s)
	if err != nil {
		return nil, nil, connectors.NuevoFallo(connectors.ClaseDesconocido, connectors.CodigoNoValida)
	}
	cfg.DialFunc = v.DialContext
	conector, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, nil, connectors.NuevoFallo(connectors.ClaseControlador, "CONFIGURACION")
	}
	return sql.OpenDB(conector), v, nil
}

func version(ctx context.Context, c connectors.Consultor) (connectors.InfoServidor, *connectors.Fallo) {
	var v string
	if err := connectors.Escalar(ctx, c, connectors.MySQLVersion, &v); err != nil {
		return connectors.InfoServidor{}, traducir(ctx, err)
	}
	m := connectors.MotorMySQL
	if connectors.EsMariaDB(v) {
		m = connectors.MotorMariaDB
	}
	return connectors.InfoServidor{Motor: m, Version: v, Admitida: connectors.VersionAdmitida(m, v)}, nil
}

// Probar conecta y lee la versión.
func (*Conector) Probar(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto) (connectors.InfoServidor, *connectors.Fallo) {
	db, v, f := abrir(cx, s)
	if f != nil {
		return connectors.InfoServidor{}, f
	}
	var info connectors.InfoServidor
	f = connectors.Sesion(ctx, cx.Tiempos, db, true, traducir, v, func(ctx context.Context, c connectors.Consultor) *connectors.Fallo {
		var fv *connectors.Fallo
		info, fv = version(ctx, c)
		return fv
	})
	return info, f
}

// LeerCatalogo lee las bases visibles para el usuario, salvo las del sistema.
func (*Conector) LeerCatalogo(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, filtro connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	db, v, f := abrir(cx, s)
	if f != nil {
		return connectors.Catalogo{}, f
	}
	var cat connectors.Catalogo
	f = connectors.Sesion(ctx, cx.Tiempos, db, true, traducir, v, func(ctx context.Context, c connectors.Consultor) *connectors.Fallo {
		info, fv := version(ctx, c)
		if fv != nil {
			return fv
		}
		if fv := connectors.ComprobarVersion(info.Motor, info.Version); fv != nil {
			return fv
		}
		a := connectors.NuevoArmador(info.Motor, info.Version, filtro)
		if err := leer(ctx, c, a); err != nil {
			return traducir(ctx, err)
		}
		cat = a.Catalogo()
		return nil
	})
	return cat, f
}

func leer(ctx context.Context, c connectors.Consultor, a *connectors.Armador) error {
	if err := connectors.Recorrer(ctx, c, connectors.MySQLObjetos, func(f *sql.Rows) error {
		var esquema, nombre, tipo string
		if err := f.Scan(&esquema, &nombre, &tipo); err != nil {
			return err
		}
		if tipo == "SEQUENCE" { // MariaDB: se lee como secuencia, no como tabla
			return nil
		}
		t := connectors.TipoTabla
		if strings.Contains(tipo, "VIEW") {
			t = connectors.TipoVista
		}
		a.Objeto(esquema, nombre, t)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.MySQLColumnas, func(f *sql.Rows) error {
		var esquema, tabla, nombre, tipo, nula string
		var pos int
		var def sql.NullString
		if err := f.Scan(&esquema, &tabla, &nombre, &pos, &tipo, &nula, &def); err != nil {
			return err
		}
		col := connectors.Columna{Nombre: nombre, Posicion: pos, Tipo: tipo, Nula: nula == "YES"}
		if def.Valid {
			v := def.String
			col.Predefinido = &v
		}
		a.Columna(esquema, tabla, col)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.MySQLRestricciones, func(f *sql.Rows) error {
		var esquema, tabla, nombre, tipo, columna, refEsq, refTabla, refCol, act, bor string
		var pos int
		if err := f.Scan(&esquema, &tabla, &nombre, &tipo, &pos, &columna, &refEsq, &refTabla, &refCol, &act, &bor); err != nil {
			return err
		}
		switch tipo {
		case "PRIMARY KEY":
			a.Restriccion(esquema, tabla, nombre, connectors.RestriccionPrimaria, pos, columna, "", "", "", "", "")
		case "UNIQUE":
			a.Restriccion(esquema, tabla, nombre, connectors.RestriccionUnica, pos, columna, "", "", "", "", "")
		case "FOREIGN KEY":
			a.Restriccion(esquema, tabla, nombre, connectors.RestriccionForanea, pos, columna, refEsq, refTabla, refCol, act, bor)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.MySQLIndices, func(f *sql.Rows) error {
		var esquema, tabla, indice, columna string
		var noUnico, pos int
		if err := f.Scan(&esquema, &tabla, &indice, &noUnico, &pos, &columna); err != nil {
			return err
		}
		a.Indice(esquema, tabla, indice, noUnico == 0, pos, columna)
		return nil
	}); err != nil {
		return err
	}
	return leerAmpliacion(ctx, c, a)
}

// leerAmpliacion lee definiciones, rutinas, triggers, secuencias y
// dependencias (contracts/consultas.md, ampliación de 013).
// information_schema solo muestra lo que el usuario puede ver; una
// definición vacía indica falta de permiso. MariaDB no ofrece dependencias
// de vistas y MySQL no tiene secuencias ni vistas materializadas.
func leerAmpliacion(ctx context.Context, c connectors.Consultor, a *connectors.Armador) error {
	mariadb := a.Motor() == connectors.MotorMariaDB
	if err := connectors.Recorrer(ctx, c, connectors.MySQLVistas, func(f *sql.Rows) error {
		var esquema, nombre string
		var def sql.NullString
		if err := f.Scan(&esquema, &nombre, &def); err != nil {
			return err
		}
		a.Definicion(esquema, nombre, def.String, def.Valid)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.MySQLRutinas, func(f *sql.Rows) error {
		var esquema, nombre, tipo string
		var def sql.NullString
		if err := f.Scan(&esquema, &nombre, &tipo, &def); err != nil {
			return err
		}
		a.Rutina(connectors.Rutina{Esquema: esquema, Nombre: nombre, Funcion: tipo == "FUNCTION", Definicion: def.String}, def.Valid)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.MySQLTriggers, func(f *sql.Rows) error {
		var esquema, nombre, esquemaTabla, tabla string
		var def sql.NullString
		if err := f.Scan(&esquema, &nombre, &esquemaTabla, &tabla, &def); err != nil {
			return err
		}
		a.Trigger(connectors.Trigger{Esquema: esquemaTabla, Nombre: nombre, Tabla: tabla, Definicion: def.String}, def.Valid)
		return nil
	}); err != nil {
		return err
	}
	if mariadb {
		if err := connectors.Recorrer(ctx, c, connectors.MySQLSecuencias, func(f *sql.Rows) error {
			var esquema, nombre string
			if err := f.Scan(&esquema, &nombre); err != nil {
				return err
			}
			a.Secuencia(connectors.Secuencia{Esquema: esquema, Nombre: nombre})
			return nil
		}); err != nil {
			return err
		}
		a.NoSoportada(connectors.ParteDependencias)
	} else {
		if err := connectors.Recorrer(ctx, c, connectors.MySQLDependencias, func(f *sql.Rows) error {
			var oe, on, de, dn string
			if err := f.Scan(&oe, &on, &de, &dn); err != nil {
				return err
			}
			a.Dependencia(connectors.Dependencia{
				Origen:  connectors.Referencia{Categoria: connectors.RefVista, Esquema: oe, Nombre: on},
				Destino: connectors.Referencia{Categoria: connectors.RefObjeto, Esquema: de, Nombre: dn}})
			return nil
		}); err != nil {
			return err
		}
		a.NoSoportada(connectors.ParteSecuencias)
	}
	a.NoSoportada(connectors.ParteMaterializadas)
	return nil
}
