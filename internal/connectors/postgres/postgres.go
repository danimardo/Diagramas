// Package postgres es el conector de PostgreSQL (013 T010) con pgx: sesión
// con `default_transaction_read_only=on`, transacción READ ONLY y solo las
// consultas `postgres/*` de contracts/consultas.md.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"

	"diagramas/internal/connectors"
)

// Conector de PostgreSQL.
type Conector struct{}

// Nuevo crea el conector.
func Nuevo() *Conector { return &Conector{} }

// Motor devuelve postgres.
func (*Conector) Motor() connectors.Motor { return connectors.MotorPostgres }

var clavesAdmitidas = []string{"host", "port", "dbname", "user", "sslmode"}

func citar(v string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), "'", `\'`) + "'"
}

// configuracion construye la configuración sin poner el secreto en
// ninguna cadena. Los parámetros de sesión se fijan al final y sustituyen a
// los que vinieran del entorno (R2-21).
func configuracion(cx connectors.Conexion, s *connectors.Secreto) (*pgx.ConnConfig, error) {
	p := cx.Parametros
	if err := connectors.ValidarParametros(connectors.MotorPostgres, p); err != nil {
		return nil, err
	}
	partes := []string{"host=" + citar(p.Servidor)}
	if p.Puerto > 0 {
		partes = append(partes, "port="+strconv.Itoa(p.Puerto))
	}
	if p.Base != "" {
		partes = append(partes, "dbname="+citar(p.Base))
	}
	if p.Usuario != "" {
		partes = append(partes, "user="+citar(p.Usuario))
	}
	if v := p.Opcion("sslmode"); v != "" {
		partes = append(partes, "sslmode="+v)
	}
	cfg, err := pgx.ParseConfigWithOptions(strings.Join(partes, " "), pgx.ParseConfigOptions{
		ConnStringAllowedKeys: clavesAdmitidas,
	})
	if err != nil {
		return nil, errors.New("configuración no válida")
	}
	cfg.Password = s.Valor()
	cfg.ConnectTimeout = cx.Tiempos.Efectivos().Conectar
	cfg.RuntimeParams = map[string]string{
		"application_name":              "Diagramas",
		"default_transaction_read_only": "on",
	}
	cfg.OnNotice = nil
	cfg.OnNotification = nil
	return cfg, nil
}

var porSQLState = map[string]connectors.Clase{
	"28P01": connectors.ClaseCredencialesRechazadas,
	"28000": connectors.ClaseCuentaBloqueada,
	"42501": connectors.ClasePermisos,
	"3D000": connectors.ClasePermisos,
	"53300": connectors.ClaseConectividad,
	"57P01": connectors.ClaseConectividad,
	"57P02": connectors.ClaseConectividad,
	"57P03": connectors.ClaseConectividad,
	"57014": connectors.ClaseTiempoDeEspera,
	"0A000": connectors.ClaseVersionNoAdmitida,
}

// traducir clasifica un error (research.md R-003) sin su mensaje.
func traducir(ctx context.Context, err error) *connectors.Fallo {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok {
		if c, ok := porSQLState[pe.Code]; ok {
			return connectors.NuevoFallo(c, pe.Code)
		}
		if strings.HasPrefix(pe.Code, "08") {
			return connectors.NuevoFallo(connectors.ClaseConectividad, pe.Code)
		}
		return connectors.NuevoFallo(connectors.ClaseDesconocido, pe.Code)
	}
	if f := connectors.ClasificarComun(ctx, err); f != nil {
		return f
	}
	if err != nil && strings.Contains(err.Error(), "refused TLS") {
		return connectors.NuevoFallo(connectors.ClaseTLS, "TLS-RECHAZADO")
	}
	return connectors.NuevoFallo(connectors.ClaseDesconocido, "PG")
}

func abrir(cx connectors.Conexion, s *connectors.Secreto) (*sql.DB, *connectors.Vigia, *connectors.Fallo) {
	v := &connectors.Vigia{}
	cfg, err := configuracion(cx, s)
	if err != nil {
		return nil, nil, connectors.NuevoFallo(connectors.ClaseDesconocido, connectors.CodigoNoValida)
	}
	cfg.DialFunc = v.DialContext
	return stdlib.OpenDB(*cfg), v, nil
}

func version(ctx context.Context, c connectors.Consultor) (connectors.InfoServidor, *connectors.Fallo) {
	var num, texto string
	if err := connectors.Escalar(ctx, c, connectors.PostgresVersion, &num, &texto); err != nil {
		return connectors.InfoServidor{}, traducir(ctx, err)
	}
	return connectors.InfoServidor{Motor: connectors.MotorPostgres, Version: num,
		Admitida: connectors.VersionAdmitida(connectors.MotorPostgres, num)}, nil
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

// LeerCatalogo lee el catálogo de la base de datos de la conexión.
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
		if fv := connectors.ComprobarVersion(connectors.MotorPostgres, info.Version); fv != nil {
			return fv
		}
		a := connectors.NuevoArmador(connectors.MotorPostgres, info.Version, filtro)
		if err := leer(ctx, c, a); err != nil {
			return traducir(ctx, err)
		}
		cat = a.Catalogo()
		return nil
	})
	return cat, f
}

var acciones = map[string]string{"a": connectors.AccionSinAccion, "r": connectors.AccionRestringir,
	"c": connectors.AccionCascada, "n": connectors.AccionNulo, "d": connectors.AccionPredeterminado}

func leer(ctx context.Context, c connectors.Consultor, a *connectors.Armador) error {
	if err := connectors.Recorrer(ctx, c, connectors.PostgresObjetos, func(f *sql.Rows) error {
		var esquema, nombre, tipo string
		if err := f.Scan(&esquema, &nombre, &tipo); err != nil {
			return err
		}
		t := connectors.TipoTabla
		if tipo == "v" || tipo == "m" {
			t = connectors.TipoVista
		}
		a.Objeto(esquema, nombre, t)
		if tipo == "m" {
			a.Materializada(esquema, nombre)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.PostgresColumnas, func(f *sql.Rows) error {
		var esquema, tabla, nombre, tipo string
		var pos int
		var nula bool
		var def sql.NullString
		if err := f.Scan(&esquema, &tabla, &nombre, &pos, &tipo, &nula, &def); err != nil {
			return err
		}
		col := connectors.Columna{Nombre: nombre, Posicion: pos, Tipo: tipo, Nula: nula}
		if def.Valid {
			v := def.String
			col.Predefinido = &v
		}
		a.Columna(esquema, tabla, col)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.PostgresRestricciones, func(f *sql.Rows) error {
		var esquema, tabla, nombre, tipo, columna, refEsq, refTabla, refCol, act, bor string
		var pos int
		if err := f.Scan(&esquema, &tabla, &nombre, &tipo, &pos, &columna, &refEsq, &refTabla, &refCol, &act, &bor); err != nil {
			return err
		}
		switch tipo {
		case "p":
			a.Restriccion(esquema, tabla, nombre, connectors.RestriccionPrimaria, pos, columna, "", "", "", "", "")
		case "u":
			a.Restriccion(esquema, tabla, nombre, connectors.RestriccionUnica, pos, columna, "", "", "", "", "")
		case "f":
			a.Restriccion(esquema, tabla, nombre, connectors.RestriccionForanea, pos, columna, refEsq, refTabla, refCol,
				acciones[act], acciones[bor])
		}
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.PostgresIndices, func(f *sql.Rows) error {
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

// leerAmpliacion lee definiciones, rutinas, triggers, secuencias y
// dependencias (contracts/consultas.md, ampliación de 013).
func leerAmpliacion(ctx context.Context, c connectors.Consultor, a *connectors.Armador) error {
	if err := connectors.Recorrer(ctx, c, connectors.PostgresVistas, func(f *sql.Rows) error {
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
	if err := connectors.Recorrer(ctx, c, connectors.PostgresRutinas, func(f *sql.Rows) error {
		var esquema, nombre, tipo string
		var def sql.NullString
		if err := f.Scan(&esquema, &nombre, &tipo, &def); err != nil {
			return err
		}
		a.Rutina(connectors.Rutina{Esquema: esquema, Nombre: nombre, Funcion: tipo == "f", Definicion: def.String}, def.Valid)
		return nil
	}); err != nil {
		return err
	}
	if err := connectors.Recorrer(ctx, c, connectors.PostgresTriggers, func(f *sql.Rows) error {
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
	if err := connectors.Recorrer(ctx, c, connectors.PostgresSecuencias, func(f *sql.Rows) error {
		var esquema, nombre, tipo, inicio, paso string
		if err := f.Scan(&esquema, &nombre, &tipo, &inicio, &paso); err != nil {
			return err
		}
		a.Secuencia(connectors.Secuencia{Esquema: esquema, Nombre: nombre})
		return nil
	}); err != nil {
		return err
	}
	return connectors.Recorrer(ctx, c, connectors.PostgresDependencias, func(f *sql.Rows) error {
		var oe, on, de, dn string
		if err := f.Scan(&oe, &on, &de, &dn); err != nil {
			return err
		}
		a.Dependencia(connectors.Dependencia{
			Origen:  connectors.Referencia{Categoria: connectors.RefVista, Esquema: oe, Nombre: on},
			Destino: connectors.Referencia{Categoria: connectors.RefObjeto, Esquema: de, Nombre: dn}})
		return nil
	})
}
