package storage

import (
	"context"
	"database/sql"
)

// MigracionesHistorial son las del historial local, `historial.db` (002 T004,
// R1-05). La versión 1 es la base vacía de 001; la 2 añade las tablas de
// data-model.md de 002 (Local: base interna, esquema 2) con las columnas de
// deshacer de T030. Los instantes se guardan en UTC con RFC 3339 (VAL-004).
var MigracionesHistorial = []Migracion{
	{Version: 1, Aplicar: func(context.Context, *sql.Tx) error { return nil }},
	{Version: 2, Aplicar: ejecutar(esquema002...)},
	{Version: 3, Aplicar: ejecutar(esquema010...)},
	{Version: 4, Aplicar: ejecutar(esquemaComplemento...)},
}

// esquemaComplemento guarda el complemento visual local (005 y 002 RF-045a).
var esquemaComplemento = []string{
	`CREATE TABLE complemento_local(
		clave TEXT PRIMARY KEY,
		documento_id TEXT NOT NULL,
		datos BLOB NOT NULL,
		huella_archivo TEXT NOT NULL DEFAULT '',
		actualizado TEXT NOT NULL
	)`,
	`CREATE INDEX complemento_local_documento ON complemento_local(documento_id)`,
}

func ejecutar(sentencias ...string) func(context.Context, *sql.Tx) error {
	return func(ctx context.Context, tx *sql.Tx) error {
		for _, s := range sentencias {
			if _, err := tx.ExecContext(ctx, s); err != nil {
				return err
			}
		}
		return nil
	}
}

// esquema010 añade lo que muestra el historial del documento (010, RF-011):
// la descripción del grupo y el instante del cambio, porque `usado` cambia al
// deshacer y rehacer.
var esquema010 = []string{
	`ALTER TABLE deshacer ADD COLUMN descripcion TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE deshacer ADD COLUMN creado TEXT NOT NULL DEFAULT ''`,
	`UPDATE deshacer SET creado = usado`,
}

var esquema002 = []string{
	`CREATE TABLE documento(
		id TEXT PRIMARY KEY,
		proyecto_id TEXT,
		ruta_local TEXT,
		revision INTEGER NOT NULL DEFAULT 0 CHECK (revision >= 0),
		huella_base TEXT,
		tamano_base INTEGER,
		modificado_base TEXT
	)`,
	`CREATE TABLE vista(
		id TEXT PRIMARY KEY,
		documento_id TEXT NOT NULL REFERENCES documento(id) ON DELETE CASCADE,
		ventana TEXT NOT NULL,
		estado TEXT NOT NULL DEFAULT '{}'
	)`,
	`CREATE TABLE contenido(
		hash TEXT PRIMARY KEY,
		datos BLOB NOT NULL,
		tamano INTEGER NOT NULL CHECK (tamano >= 0)
	)`,
	`CREATE TABLE punto(
		id TEXT PRIMARY KEY,
		documento_id TEXT NOT NULL REFERENCES documento(id) ON DELETE CASCADE,
		contenido_hash TEXT NOT NULL REFERENCES contenido(hash),
		clase TEXT NOT NULL CHECK (clase IN ('automatico', 'borrador', 'manual', 'emergencia')),
		creado TEXT NOT NULL,
		etiqueta TEXT
	)`,
	`CREATE INDEX punto_documento ON punto(documento_id, creado)`,
	`CREATE TABLE deshacer(
		documento_id TEXT NOT NULL REFERENCES documento(id) ON DELETE CASCADE,
		secuencia INTEGER NOT NULL,
		grupo TEXT NOT NULL,
		origen TEXT NOT NULL CHECK (origen IN ('codigo', 'lienzo', 'refactor')),
		ambito TEXT NOT NULL DEFAULT 'documento' CHECK (ambito IN ('documento', 'complemento')),
		huella_complemento TEXT,
		contenido_hash TEXT NOT NULL REFERENCES contenido(hash),
		posicion_actual INTEGER NOT NULL DEFAULT 0 CHECK (posicion_actual IN (0, 1)),
		usado TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (documento_id, secuencia)
	)`,
	`CREATE INDEX deshacer_grupo ON deshacer(grupo)`,
	`CREATE INDEX deshacer_actual ON deshacer(documento_id, ambito, posicion_actual)`,
	`CREATE TABLE operacion(
		id TEXT PRIMARY KEY,
		proyecto_id TEXT,
		tipo TEXT NOT NULL,
		estado TEXT NOT NULL CHECK (estado IN ('preparada', 'aplicando', 'verificando', 'cerrada', 'revirtiendo', 'manual')),
		raiz TEXT NOT NULL DEFAULT '',
		creada TEXT NOT NULL
	)`,
	`CREATE TABLE elemento(
		operacion_id TEXT NOT NULL REFERENCES operacion(id) ON DELETE CASCADE,
		documento_id TEXT NOT NULL REFERENCES documento(id),
		orden INTEGER NOT NULL DEFAULT 0,
		ruta_relativa TEXT NOT NULL,
		hash_previo TEXT,
		hash_final TEXT NOT NULL,
		respaldo TEXT,
		PRIMARY KEY (operacion_id, documento_id)
	)`,
	`CREATE TABLE sesion(
		ventana TEXT NOT NULL,
		orden INTEGER NOT NULL,
		documento_id TEXT NOT NULL REFERENCES documento(id) ON DELETE CASCADE,
		activo INTEGER NOT NULL DEFAULT 0 CHECK (activo IN (0, 1)),
		disposicion TEXT NOT NULL DEFAULT '{}',
		PRIMARY KEY (ventana, orden)
	)`,
	`CREATE TABLE ventana(
		id TEXT PRIMARY KEY,
		orden INTEGER NOT NULL,
		estado TEXT NOT NULL
	)`,
	`CREATE TABLE distribucion(
		configuracion TEXT PRIMARY KEY,
		ventanas TEXT NOT NULL,
		usada INTEGER NOT NULL
	)`,
	`CREATE TABLE reciente(
		clave TEXT PRIMARY KEY COLLATE NOCASE,
		tipo TEXT NOT NULL,
		nombre TEXT NOT NULL,
		ultimo_uso TEXT NOT NULL
	)`,
	`CREATE TABLE confianza(
		proyecto_id TEXT NOT NULL,
		recurso TEXT NOT NULL,
		lectura INTEGER NOT NULL DEFAULT 0 CHECK (lectura IN (0, 1)),
		escritura INTEGER NOT NULL DEFAULT 0 CHECK (escritura IN (0, 1)),
		concedida TEXT NOT NULL,
		PRIMARY KEY (proyecto_id, recurso)
	)`,
	`CREATE TABLE vinculo(
		documento_id TEXT PRIMARY KEY REFERENCES documento(id) ON DELETE CASCADE,
		ruta_local TEXT NOT NULL
	)`,
	`CREATE TABLE copia(
		id TEXT PRIMARY KEY,
		proyecto_id TEXT NOT NULL,
		destino TEXT NOT NULL,
		creada TEXT NOT NULL,
		huella TEXT NOT NULL,
		estado TEXT NOT NULL CHECK (estado IN ('verificada', 'danada')),
		cifrada INTEGER NOT NULL DEFAULT 0 CHECK (cifrada IN (0, 1))
	)`,
	`CREATE TABLE copia_ajuste(
		proyecto_id TEXT PRIMARY KEY,
		cifrar INTEGER NOT NULL DEFAULT 0 CHECK (cifrar IN (0, 1)),
		referencia TEXT
	)`,
	`CREATE TABLE preferencia_proyecto(
		proyecto_id TEXT NOT NULL,
		clave TEXT NOT NULL,
		valor TEXT NOT NULL,
		PRIMARY KEY (proyecto_id, clave)
	)`,
}
