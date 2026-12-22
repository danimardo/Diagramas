// Package sqlserver es el conector de SQL Server (013 T011) con
// go-mssqldb. El controlador no admite transacciones de solo lectura
// (research.md R-002, T023): la barrera es el conjunto fijo `sqlserver/*` de
// contracts/consultas.md y el único punto de ejecución.
package sqlserver

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strconv"
	"strings"

	mssql "github.com/microsoft/go-mssqldb"
	"github.com/microsoft/go-mssqldb/msdsn"

	"diagramas/internal/connectors"
)

// Conector de SQL Server.
type Conector struct{}

// Nuevo crea el conector.
func Nuevo() *Conector { return &Conector{} }

// Motor devuelve sqlserver.
func (*Conector) Motor() connectors.Motor { return connectors.MotorSQLServer }

// configuracion construye la configuración sin el secreto en ninguna cadena
// y sin intención de escritura ni reintentos automáticos (R2-21).
func configuracion(cx connectors.Conexion, s *connectors.Secreto) (msdsn.Config, error) {
	p := cx.Parametros
	if err := connectors.ValidarParametros(connectors.MotorSQLServer, p); err != nil {
		return msdsn.Config{}, err
	}
	host := p.Servidor
	if p.Puerto > 0 {
		host += ":" + strconv.Itoa(p.Puerto)
	}
	q := url.Values{"app name": {"Diagramas"}}
	if p.Base != "" {
		q.Set("database", p.Base)
	}
	if v := p.Opcion("encrypt"); v != "" {
		q.Set("encrypt", v)
	}
	if v := p.Opcion("trustservercertificate"); v != "" {
		q.Set("TrustServerCertificate", v)
	}
	u := &url.URL{Scheme: "sqlserver", Host: host, RawQuery: q.Encode()}
	if p.Usuario != "" && p.Autenticacion != connectors.AutenticacionWindows {
		u.User = url.User(p.Usuario)
	}
	if p.Instancia != "" {
		u.Path = "/" + p.Instancia
	}
	cfg, err := msdsn.Parse(u.String())
	if err != nil {
		return msdsn.Config{}, errors.New("configuración no válida")
	}
	if p.Autenticacion != connectors.AutenticacionWindows {
		cfg.Password = s.Valor()
	}
	cfg.DialTimeout = cx.Tiempos.Efectivos().Conectar
	cfg.ReadOnlyIntent = false
	cfg.DisableRetry = true
	cfg.ChangePassword = ""
	return cfg, nil
}

var porNumero = map[int32]connectors.Clase{
	18456: connectors.ClaseCredencialesRechazadas, // inicio de sesión fallido
	18470: connectors.ClaseCuentaBloqueada,        // inicio de sesión deshabilitado
	18486: connectors.ClaseCuentaBloqueada,        // cuenta bloqueada
	18487: connectors.ClaseCuentaBloqueada,        // contraseña caducada
	18488: connectors.ClaseCuentaBloqueada,        // contraseña que debe cambiarse
	4060:  connectors.ClasePermisos,               // no se puede abrir la base
	4063:  connectors.ClasePermisos,               // base pedida en el inicio de sesión inaccesible
	4064:  connectors.ClasePermisos,               // base predeterminada inaccesible
	229:   connectors.ClasePermisos,               // permiso denegado sobre el objeto
	230:   connectors.ClasePermisos,               // permiso denegado sobre la columna
	262:   connectors.ClasePermisos,               // permiso denegado en la base
	297:   connectors.ClasePermisos,               // sin permiso para la acción
	300:   connectors.ClasePermisos,               // permiso VIEW … denegado
	916:   connectors.ClasePermisos,               // sin acceso en el contexto de seguridad
	1222:  connectors.ClaseTiempoDeEspera,         // tiempo de bloqueo agotado
	40613: connectors.ClaseConectividad,           // base no disponible
	40501: connectors.ClaseConectividad,           // servicio ocupado
	10928: connectors.ClaseConectividad,           // límite de recursos
	10929: connectors.ClaseConectividad,           // límite de recursos
	17142: connectors.ClaseConectividad,           // servidor en pausa
	18401: connectors.ClaseConectividad,           // modo de usuario único o actualización
}

// traducir clasifica un error (research.md R-003) sin su mensaje.
func traducir(ctx context.Context, err error) *connectors.Fallo {
	var me mssql.Error
	if errors.As(err, &me) && me.Number != 0 {
		codigo := strconv.Itoa(int(me.Number))
		if c, ok := porNumero[me.Number]; ok {
			return connectors.NuevoFallo(c, codigo)
		}
		return connectors.NuevoFallo(connectors.ClaseDesconocido, codigo)
	}
	if f := connectors.ClasificarComun(ctx, err); f != nil {
		return f
	}
	if err != nil && strings.Contains(err.Error(), "TLS Handshake failed") {
		return connectors.NuevoFallo(connectors.ClaseTLS, "TLS")
	}
	return connectors.NuevoFallo(connectors.ClaseDesconocido, "MSSQL")
}

func abrir(cx connectors.Conexion, s *connectors.Secreto) (*sql.DB, *connectors.Vigia, *connectors.Fallo) {
	v := &connectors.Vigia{}
	cfg, err := configuracion(cx, s)
	if err != nil {
		return nil, nil, connectors.NuevoFallo(connectors.ClaseDesconocido, connectors.CodigoNoValida)
	}
	conector := mssql.NewConnectorConfig(cfg)
	conector.Dialer = v
	return sql.OpenDB(conector), v, nil
}

func version(ctx context.Context, c connectors.Consultor) (connectors.InfoServidor, *connectors.Fallo) {
	var v, edicion string
	if err := connectors.Escalar(ctx, c, connectors.SQLServerVersion, &v, &edicion); err != nil {
		return connectors.InfoServidor{}, traducir(ctx, err)
	}
	return connectors.InfoServidor{Motor: connectors.MotorSQLServer, Version: v,
		Admitida: connectors.VersionAdmitida(connectors.MotorSQLServer, v)}, nil
}

// Probar conecta y lee la versión.
func (*Conector) Probar(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto) (connectors.InfoServidor, *connectors.Fallo) {
	db, v, f := abrir(cx, s)
	if f != nil {
		return connectors.InfoServidor{}, f
	}
	var info connectors.InfoServidor
	f = connectors.Sesion(ctx, cx.Tiempos, db, false, traducir, v, func(ctx context.Context, c connectors.Consultor) *connectors.Fallo {
		var fv *connectors.Fallo
		info, fv = version(ctx, c)
		return fv
	})
	return info, f
}

// LeerCatalogo lee el catálogo de la base de la conexión.
func (*Conector) LeerCatalogo(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, filtro connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	db, v, f := abrir(cx, s)
	if f != nil {
		return connectors.Catalogo{}, f
	}
	var cat connectors.Catalogo
	f = connectors.Sesion(ctx, cx.Tiempos, db, false, traducir, v, func(ctx context.Context, c connectors.Consultor) *connectors.Fallo {
		info, fv := version(ctx, c)
		if fv != nil {
			return fv
		}
		if fv := connectors.ComprobarVersion(connectors.MotorSQLServer, info.Version); fv != nil {
			return fv
		}
		a := connectors.NuevoArmador(connectors.MotorSQLServer, info.Version, filtro)
		if err := leer(ctx, c, a); err != nil {
			return traducir(ctx, err)
		}
		cat = a.Catalogo()
		return nil
	})
	return cat, f
}

// tipo compone el tipo declarado a partir de sys.columns.
func tipo(nombre string, longitud, precision, escala int) string {
	switch strings.ToLower(nombre) {
	case "varchar", "char", "varbinary", "binary":
		if longitud < 0 {
			return nombre + "(max)"
		}
		return nombre + "(" + strconv.Itoa(longitud) + ")"
	case "nvarchar", "nchar":
		if longitud < 0 {
			return nombre + "(max)"
		}
		return nombre + "(" + strconv.Itoa(longitud/2) + ")"
	case "decimal", "numeric":
		return nombre + "(" + strconv.Itoa(precision) + "," + strconv.Itoa(escala) + ")"
	case "datetime2", "time", "datetimeoffset":
		return nombre + "(" + strconv.Itoa(escala) + ")"
	}
	return nombre
}

func leer(ctx context.Context, c connectors.Consultor, a *connectors.Armador) error {
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerObjetos, func(f *sql.Rows) error {
		var esquema, nombre, t string
		if err := f.Scan(&esquema, &nombre, &t); err != nil {
			return err
		}
		tipoObjeto := connectors.TipoTabla
		if t == "V" {
			tipoObjeto = connectors.TipoVista
		}
		a.Objeto(esquema, nombre, tipoObjeto)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerColumnas, func(f *sql.Rows) error {
		var esquema, tabla, nombre, nombreTipo string
		var pos, longitud, precision, escala int
		var nula bool
		var def sql.NullString
		if err := f.Scan(&esquema, &tabla, &nombre, &pos, &nombreTipo, &longitud, &precision, &escala, &nula, &def); err != nil {
			return err
		}
		col := connectors.Columna{Nombre: nombre, Posicion: pos, Tipo: tipo(nombreTipo, longitud, precision, escala), Nula: nula}
		if def.Valid {
			v := def.String
			col.Predefinido = &v
		}
		a.Columna(esquema, tabla, col)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerRestricciones, func(f *sql.Rows) error {
		var esquema, tabla, nombre, t, columna string
		var pos int
		if err := f.Scan(&esquema, &tabla, &nombre, &t, &pos, &columna); err != nil {
			return err
		}
		tr := connectors.RestriccionUnica
		if t == "PK" {
			tr = connectors.RestriccionPrimaria
		}
		a.Restriccion(esquema, tabla, nombre, tr, pos, columna, "", "", "", "", "")
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerForaneas, func(f *sql.Rows) error {
		var esquema, tabla, nombre, columna, refEsq, refTabla, refCol, act, bor string
		var pos int
		if err := f.Scan(&esquema, &tabla, &nombre, &pos, &columna, &refEsq, &refTabla, &refCol, &act, &bor); err != nil {
			return err
		}
		a.Restriccion(esquema, tabla, nombre, connectors.RestriccionForanea, pos, columna, refEsq, refTabla, refCol, act, bor)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerIndices, func(f *sql.Rows) error {
		var esquema, tabla, indice, columna string
		var unico bool
		var pos int
		if err := f.Scan(&esquema, &tabla, &indice, &unico, &pos, &columna); err != nil {
			return err
		}
		a.Indice(esquema, tabla, indice, unico, pos, columna)
		return nil
	}); err != nil {
		return err
	}
	return leerAmpliacion(ctx, c, a)
}

// referencia traduce el tipo de sys.objects a la categoría de la referencia.
func referencia(tipo, esquema, nombre string) (connectors.Referencia, bool) {
	r := connectors.Referencia{Esquema: esquema, Nombre: nombre}
	switch tipo {
	case "U":
		r.Categoria = connectors.RefObjeto
	case "V":
		r.Categoria = connectors.RefVista
	case "P", "FN", "IF", "TF":
		r.Categoria = connectors.RefRutina
	case "TR":
		r.Categoria = connectors.RefTrigger
	default:
		return r, false
	}
	return r, true
}

// leerAmpliacion lee definiciones, rutinas, triggers, secuencias y
// dependencias (contracts/consultas.md, ampliación de 013). Un texto nulo
// indica falta de permiso VIEW DEFINITION o un objeto cifrado.
func leerAmpliacion(ctx context.Context, c connectors.Consultor, a *connectors.Armador) error {
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerVistas, func(f *sql.Rows) error {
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
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerRutinas, func(f *sql.Rows) error {
		var esquema, nombre, tipo string
		var def sql.NullString
		if err := f.Scan(&esquema, &nombre, &tipo, &def); err != nil {
			return err
		}
		a.Rutina(connectors.Rutina{Esquema: esquema, Nombre: nombre, Funcion: tipo != "P", Definicion: def.String}, def.Valid)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerTriggers, func(f *sql.Rows) error {
		var esquema, nombre, tabla string
		var def sql.NullString
		if err := f.Scan(&esquema, &nombre, &tabla, &def); err != nil {
			return err
		}
		a.Trigger(connectors.Trigger{Esquema: esquema, Nombre: nombre, Tabla: tabla, Definicion: def.String}, def.Valid)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerSecuencias, func(f *sql.Rows) error {
		var esquema, nombre, tipo, inicio, paso string
		if err := f.Scan(&esquema, &nombre, &tipo, &inicio, &paso); err != nil {
			return err
		}
		a.Secuencia(connectors.Secuencia{Esquema: esquema, Nombre: nombre})
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.SQLServerDependencias, func(f *sql.Rows) error {
		var oe, on, ot, de, dn, dt string
		if err := f.Scan(&oe, &on, &ot, &de, &dn, &dt); err != nil {
			return err
		}
		origen, ok1 := referencia(ot, oe, on)
		destino, ok2 := referencia(dt, de, dn)
		if ok1 && ok2 {
			a.Dependencia(connectors.Dependencia{Origen: origen, Destino: destino})
		}
		return nil
	}); err != nil {
		return err
	}
	// Las vistas indexadas de SQL Server son vistas normales.
	a.NoSoportada(connectors.ParteMaterializadas)
	return nil
}
