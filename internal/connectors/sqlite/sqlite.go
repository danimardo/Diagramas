// Package sqlite es el conector de archivos SQLite externos (013 T009). Abre
// el archivo en solo lectura sin crear ni modificar archivos auxiliares; si
// no puede abrirlo así, no lo abre (RF-121, R2-22).
package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	_ "modernc.org/sqlite" // controlador de 002

	"diagramas/internal/connectors"
)

// Códigos del controlador propios de este conector.
const (
	CodigoNoSoloLectura = "SQLITE-NO-SOLO-LECTURA"
	CodigoNoEncontrado  = "SQLITE-NO-ENCONTRADO"
	CodigoFormato       = "SQLITE-FORMATO"
	CodigoParametros    = "SQLITE-PARAMETROS"
)

const esquema = "main"

var cabecera = []byte("SQLite format 3\x00")

// Conector lee catálogos SQLite.
type Conector struct{}

// Nuevo crea el conector.
func Nuevo() *Conector { return &Conector{} }

// Motor devuelve sqlite.
func (*Conector) Motor() connectors.Motor { return connectors.MotorSQLite }

// modoApertura decide cómo abrir sin escribir: `mode=ro` en diario clásico
// e `immutable=1` en WAL sin `-wal`. Un diario en caliente o un `-wal` vivo
// exigirían escribir para leer de forma coherente: no se abre.
func modoApertura(ruta string) (string, *connectors.Fallo) {
	f, err := os.Open(ruta) //nolint:gosec // ruta absoluta validada por ValidarParametros
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", connectors.NuevoFallo(connectors.ClaseConectividad, CodigoNoEncontrado)
		}
		if errors.Is(err, fs.ErrPermission) {
			return "", connectors.NuevoFallo(connectors.ClasePermisos, "SQLITE-ACCESO")
		}
		return "", connectors.NuevoFallo(connectors.ClaseConectividad, "SQLITE-ABRIR")
	}
	defer f.Close()
	h := make([]byte, 100)
	if _, err := io.ReadFull(f, h); err != nil || !bytes.Equal(h[:16], cabecera) {
		return "", connectors.NuevoFallo(connectors.ClaseControlador, CodigoFormato)
	}
	if info, err := os.Stat(ruta + "-journal"); err == nil && info.Size() > 0 {
		return "", connectors.NuevoFallo(connectors.ClasePermisos, CodigoNoSoloLectura).ConParametro("auxiliar", "journal")
	}
	wal := h[18] == 2 || h[19] == 2
	if !wal {
		return "mode=ro", nil
	}
	if _, err := os.Stat(ruta + "-wal"); err == nil {
		return "", connectors.NuevoFallo(connectors.ClasePermisos, CodigoNoSoloLectura).ConParametro("auxiliar", "wal")
	}
	return "mode=ro&immutable=1", nil
}

// abrir abre la base en solo lectura con `query_only` activado.
func abrir(ruta string) (*sql.DB, *connectors.Fallo) {
	modo, fallo := modoApertura(ruta)
	if fallo != nil {
		return nil, fallo
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?"+modo+"&_pragma=query_only(1)")
	if err != nil {
		return nil, connectors.NuevoFallo(connectors.ClaseControlador, "SQLITE-CONTROLADOR")
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func validar(c connectors.Conexion) *connectors.Fallo {
	if err := connectors.ValidarParametros(connectors.MotorSQLite, c.Parametros); err != nil {
		return connectors.NuevoFallo(connectors.ClaseDesconocido, CodigoParametros)
	}
	return nil
}

// traducir clasifica un error del controlador (RF-123) sin su mensaje.
func traducir(ctx context.Context, err error) *connectors.Fallo {
	if ctx.Err() != nil {
		return connectors.FalloDeContexto(ctx.Err())
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return connectors.FalloDeContexto(err)
	}
	var conCodigo interface{ Code() int }
	if !errors.As(err, &conCodigo) {
		return connectors.NuevoFallo(connectors.ClaseDesconocido, "SQLITE")
	}
	codigo := conCodigo.Code()
	base := "SQLITE-" + strconv.Itoa(codigo)
	switch codigo & 0xff {
	case 5, 6, 14, 10: // BUSY, LOCKED, CANTOPEN, IOERR
		return connectors.NuevoFallo(connectors.ClaseConectividad, base)
	case 26, 11: // NOTADB, CORRUPT
		return connectors.NuevoFallo(connectors.ClaseControlador, base)
	case 3, 8, 23: // PERM, READONLY, AUTH
		return connectors.NuevoFallo(connectors.ClasePermisos, base)
	}
	return connectors.NuevoFallo(connectors.ClaseDesconocido, base)
}

// Probar abre el archivo y lee la versión de la biblioteca.
func (c *Conector) Probar(ctx context.Context, cx connectors.Conexion, _ *connectors.Secreto) (connectors.InfoServidor, *connectors.Fallo) {
	if f := validar(cx); f != nil {
		return connectors.InfoServidor{}, f
	}
	ctx, cancelar := context.WithTimeout(ctx, cx.Tiempos.Efectivos().Conectar)
	defer cancelar()
	db, fallo := abrir(cx.Parametros.Ruta)
	if fallo != nil {
		return connectors.InfoServidor{}, fallo
	}
	defer db.Close()
	return version(ctx, db)
}

func version(ctx context.Context, db connectors.Consultor) (connectors.InfoServidor, *connectors.Fallo) {
	filas, err := connectors.Consultar(ctx, db, connectors.SQLiteVersion)
	if err != nil {
		return connectors.InfoServidor{}, traducir(ctx, err)
	}
	defer filas.Close()
	var v string
	if !filas.Next() {
		if err := filas.Err(); err != nil {
			return connectors.InfoServidor{}, traducir(ctx, err)
		}
		return connectors.InfoServidor{}, connectors.NuevoFallo(connectors.ClaseDesconocido, "SQLITE-VERSION")
	}
	if err := filas.Scan(&v); err != nil {
		return connectors.InfoServidor{}, traducir(ctx, err)
	}
	if err := filas.Err(); err != nil {
		return connectors.InfoServidor{}, traducir(ctx, err)
	}
	return connectors.InfoServidor{Motor: connectors.MotorSQLite, Version: v,
		Admitida: connectors.VersionAdmitida(connectors.MotorSQLite, v)}, nil
}

// LeerCatalogo lee tablas, vistas, columnas, claves e índices.
func (c *Conector) LeerCatalogo(ctx context.Context, cx connectors.Conexion, _ *connectors.Secreto, filtro connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	if f := validar(cx); f != nil {
		return connectors.Catalogo{}, f
	}
	if err := ctx.Err(); err != nil {
		return connectors.Catalogo{}, connectors.FalloDeContexto(err)
	}
	ctx, cancelar := context.WithTimeout(ctx, cx.Tiempos.Efectivos().Catalogo)
	defer cancelar()
	db, fallo := abrir(cx.Parametros.Ruta)
	if fallo != nil {
		return connectors.Catalogo{}, fallo
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return connectors.Catalogo{}, traducir(ctx, err)
	}
	defer func() { _ = tx.Rollback() }()

	info, fallo := version(ctx, tx)
	if fallo != nil {
		return connectors.Catalogo{}, fallo
	}
	a := connectors.NuevoArmador(connectors.MotorSQLite, info.Version, filtro)
	pasos := []struct {
		id   connectors.IDConsulta
		leer func(*sql.Rows) error
	}{
		{connectors.SQLiteObjetos, func(f *sql.Rows) error {
			var tipo, nombre string
			if err := f.Scan(&tipo, &nombre); err != nil {
				return err
			}
			t := connectors.TipoTabla
			if tipo == "view" {
				t = connectors.TipoVista
			}
			a.Objeto(esquema, nombre, t)
			return nil
		}},
		{connectors.SQLiteColumnas, func(f *sql.Rows) error {
			var tabla, nombre, tipo string
			var cid, notNull, pk, oculta int
			var def sql.NullString
			if err := f.Scan(&tabla, &cid, &nombre, &tipo, &notNull, &def, &pk, &oculta); err != nil {
				return err
			}
			if oculta == 1 {
				return nil
			}
			col := connectors.Columna{Nombre: nombre, Posicion: cid + 1, Tipo: tipo, Nula: notNull == 0 && pk == 0}
			if def.Valid {
				v := def.String
				col.Predefinido = &v
			}
			a.Columna(esquema, tabla, col)
			if pk > 0 {
				a.Restriccion(esquema, tabla, "primaria", connectors.RestriccionPrimaria, pk, nombre, "", "", "", "", "")
			}
			return nil
		}},
		{connectors.SQLiteForaneas, func(f *sql.Rows) error {
			var tabla, ref, desde, hacia, alAct, alBor string
			var id, seq int
			if err := f.Scan(&tabla, &id, &seq, &ref, &desde, &hacia, &alAct, &alBor); err != nil {
				return err
			}
			a.Restriccion(esquema, tabla, "fk_"+strconv.Itoa(id), connectors.RestriccionForanea, seq+1, desde,
				esquema, ref, hacia, alAct, alBor)
			return nil
		}},
		{connectors.SQLiteVistas, func(f *sql.Rows) error {
			var nombre string
			var def sql.NullString
			if err := f.Scan(&nombre, &def); err != nil {
				return err
			}
			a.Definicion(esquema, nombre, def.String, def.Valid)
			return nil
		}},
		{connectors.SQLiteTriggers, func(f *sql.Rows) error {
			var nombre, tabla string
			var def sql.NullString
			if err := f.Scan(&nombre, &tabla, &def); err != nil {
				return err
			}
			a.Trigger(connectors.Trigger{Esquema: esquema, Nombre: nombre, Tabla: tabla, Definicion: def.String}, def.Valid)
			return nil
		}},
		{connectors.SQLiteIndices, func(f *sql.Rows) error {
			var tabla, indice, origen, columna string
			var unico, seq int
			if err := f.Scan(&tabla, &indice, &unico, &origen, &seq, &columna); err != nil {
				return err
			}
			switch origen {
			case "pk":
				return nil
			case "u":
				a.Restriccion(esquema, tabla, indice, connectors.RestriccionUnica, seq+1, columna, "", "", "", "", "")
			}
			a.Indice(esquema, tabla, indice, unico == 1, seq+1, columna)
			return nil
		}},
	}
	for _, p := range pasos {
		if f := recorrer(ctx, tx, p.id, p.leer); f != nil {
			return connectors.Catalogo{}, f
		}
	}
	// SQLite no tiene rutinas, secuencias independientes, vistas
	// materializadas ni catálogo de dependencias (contracts/consultas.md).
	for _, parte := range []string{connectors.ParteRutinas, connectors.ParteSecuencias,
		connectors.ParteMaterializadas, connectors.ParteDependencias} {
		a.NoSoportada(parte)
	}
	return a.Catalogo(), nil
}

func recorrer(ctx context.Context, c connectors.Consultor, id connectors.IDConsulta, leer func(*sql.Rows) error) *connectors.Fallo {
	if err := connectors.Recorrer(ctx, c, id, leer); err != nil {
		return traducir(ctx, err)
	}
	return nil
}
