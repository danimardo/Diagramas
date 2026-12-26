package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// 002 T003: esquema interno del historial (`historial.db`), versión 2, desde
// cada versión anterior. Las tablas son las de data-model.md de 002 (Local:
// base interna, esquema 2), con las columnas de deshacer de T030.

var tablas002 = []string{
	"documento", "vista", "contenido", "punto", "deshacer", "operacion", "elemento",
	"sesion", "reciente", "confianza", "vinculo", "copia", "preferencia_proyecto",
}

func comprobarEsquema(t *testing.T, b *Base) {
	t.Helper()
	if b.Version() != 4 || b.SoloLectura() {
		t.Fatalf("versión %d, solo lectura %v", b.Version(), b.SoloLectura())
	}
	for _, tabla := range tablas002 {
		var n int
		err := b.DB().QueryRowContext(t.Context(), `SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?`, tabla).Scan(&n)
		if err != nil || n != 1 {
			t.Fatalf("falta la tabla %s: %v", tabla, err)
		}
	}
}

func TestHistorialDesdeCero(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "historial.db")
	b, err := Abrir(t.Context(), ruta, MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	comprobarEsquema(t, b)
}

func TestHistorialDesdeVersion1(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "historial.db")
	b, err := Abrir(t.Context(), ruta, MigracionesHistorial[:1])
	if err != nil {
		t.Fatal(err)
	}
	if b.Version() != 1 {
		t.Fatalf("versión inicial %d", b.Version())
	}
	b.Cerrar()
	b, err = Abrir(t.Context(), ruta, MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	comprobarEsquema(t, b)
	if _, err := os.Stat(ruta + ".antes-v1"); !os.IsNotExist(err) {
		t.Fatalf("la copia previa debe borrarse tras migrar bien: %v", err)
	}
}

func TestHistorialRestricciones(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "historial.db")
	b, err := Abrir(t.Context(), ruta, MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	db := b.DB()
	ctx := t.Context()
	debe := func(nombre, consulta string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, consulta, args...); err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
	}
	falla := func(nombre, consulta string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, consulta, args...); err == nil {
			t.Fatalf("%s: se esperaba un rechazo", nombre)
		}
	}
	debe("documento", `INSERT INTO documento(id, revision) VALUES ('d1', 0)`)
	debe("contenido", `INSERT INTO contenido(hash, datos, tamano) VALUES ('h1', x'00', 1)`)
	for _, clase := range []string{"automatico", "borrador", "manual", "emergencia"} {
		debe("punto "+clase, `INSERT INTO punto(id, documento_id, contenido_hash, clase, creado) VALUES (?, 'd1', 'h1', ?, '2026-12-19T10:00:00Z')`, "p-"+clase, clase)
	}
	falla("clase desconocida", `INSERT INTO punto(id, documento_id, contenido_hash, clase, creado) VALUES ('px', 'd1', 'h1', 'otra', '2026-12-19T10:00:00Z')`)
	falla("documento inexistente", `INSERT INTO punto(id, documento_id, contenido_hash, clase, creado) VALUES ('py', 'nada', 'h1', 'manual', '2026-12-19T10:00:00Z')`)
	falla("contenido inexistente", `INSERT INTO punto(id, documento_id, contenido_hash, clase, creado) VALUES ('pz', 'd1', 'nada', 'manual', '2026-12-19T10:00:00Z')`)

	debe("deshacer", `INSERT INTO deshacer(documento_id, secuencia, grupo, origen, ambito, contenido_hash, posicion_actual) VALUES ('d1', 1, 'g1', 'codigo', 'documento', 'h1', 1)`)
	falla("deshacer duplicado", `INSERT INTO deshacer(documento_id, secuencia, grupo, origen, ambito, contenido_hash, posicion_actual) VALUES ('d1', 1, 'g2', 'codigo', 'documento', 'h1', 0)`)
	falla("origen desconocido", `INSERT INTO deshacer(documento_id, secuencia, grupo, origen, ambito, contenido_hash, posicion_actual) VALUES ('d1', 2, 'g3', 'otro', 'documento', 'h1', 0)`)
	falla("ámbito desconocido", `INSERT INTO deshacer(documento_id, secuencia, grupo, origen, ambito, contenido_hash, posicion_actual) VALUES ('d1', 3, 'g4', 'lienzo', 'otro', 'h1', 0)`)

	debe("operación", `INSERT INTO operacion(id, tipo, estado, creada) VALUES ('o1', 'guardar-todo', 'preparada', '2026-12-19T10:00:00Z')`)
	falla("estado de operación", `INSERT INTO operacion(id, tipo, estado, creada) VALUES ('o2', 'guardar-todo', 'rara', '2026-12-19T10:00:00Z')`)
	debe("elemento", `INSERT INTO elemento(operacion_id, documento_id, ruta_relativa, hash_final) VALUES ('o1', 'd1', 'a.dbml', 'h1')`)
	falla("elemento duplicado", `INSERT INTO elemento(operacion_id, documento_id, ruta_relativa, hash_final) VALUES ('o1', 'd1', 'a.dbml', 'h1')`)
}

// 002 T037 (R1-17): una migración interrumpida deja `.antes-v<N>`. Al abrir,
// si la base no llegó a migrar (o no se puede leer) se restaura la copia; si
// ya migró, la copia sobra y se borra.

func TestMigracionInterrumpidaSeRestaura(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "historial.db")
	b, err := Abrir(t.Context(), ruta, MigracionesHistorial[:1])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.DB().ExecContext(t.Context(), `CREATE TABLE marca(valor TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err = b.DB().ExecContext(t.Context(), `INSERT INTO marca VALUES ('original')`); err != nil {
		t.Fatal(err)
	}
	if err = copiarArchivo(t.Context(), b.DB(), ruta+".antes-v1"); err != nil {
		t.Fatal(err)
	}
	b.Cerrar()
	// La migración se cortó y dejó la base dañada.
	if err = os.WriteFile(ruta, []byte("SQLite format 3\x00 dañada a medias"), 0o600); err != nil {
		t.Fatal(err)
	}

	b, err = Abrir(context.Background(), ruta, MigracionesHistorial)
	if err != nil {
		t.Fatalf("debe restaurar la copia y migrar: %v", err)
	}
	defer b.Cerrar()
	comprobarEsquema(t, b)
	var v string
	if err := b.DB().QueryRowContext(t.Context(), `SELECT valor FROM marca`).Scan(&v); err != nil || v != "original" {
		t.Fatalf("datos de la copia no restaurados: %v %q", err, v)
	}
	if _, err := os.Stat(ruta + ".antes-v1"); !os.IsNotExist(err) {
		t.Fatalf("la copia debe borrarse tras migrar: %v", err)
	}
}

func TestCopiaSobranteTrasMigrarSeBorra(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "historial.db")
	b, err := Abrir(t.Context(), ruta, MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.DB().ExecContext(t.Context(), `INSERT INTO documento(id, revision) VALUES ('d1', 7)`); err != nil {
		t.Fatal(err)
	}
	b.Cerrar()
	// El proceso murió entre el commit y el borrado de la copia.
	if err = os.WriteFile(ruta+".antes-v1", []byte("copia vieja"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err = Abrir(t.Context(), ruta, MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	var rev int
	if err := b.DB().QueryRowContext(t.Context(), `SELECT revision FROM documento WHERE id='d1'`).Scan(&rev); err != nil || rev != 7 {
		t.Fatalf("la base migrada no debe sustituirse por la copia: %v %d", err, rev)
	}
	if _, err := os.Stat(ruta + ".antes-v1"); !os.IsNotExist(err) {
		t.Fatalf("la copia sobrante debe borrarse: %v", err)
	}
}

// 010 T007: la versión 3 añade descripción e instante al deshacer y conserva
// las filas de la versión 2.
func TestHistorialDesdeVersion2(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "historial.db")
	b, err := Abrir(t.Context(), ruta, MigracionesHistorial[:2])
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO documento(id, revision) VALUES ('d1', 0)`,
		`INSERT INTO contenido(hash, datos, tamano) VALUES ('h1', x'00', 1)`,
		`INSERT INTO deshacer(documento_id, secuencia, grupo, origen, contenido_hash, posicion_actual, usado) VALUES ('d1', 1, 'g1', 'codigo', 'h1', 1, '2026-12-19T10:00:00Z')`,
	} {
		if _, err = b.DB().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	b.Cerrar()
	if b, err = Abrir(t.Context(), ruta, MigracionesHistorial); err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	comprobarEsquema(t, b)
	var descripcion, creado string
	if err = b.DB().QueryRowContext(t.Context(), `SELECT descripcion, creado FROM deshacer WHERE documento_id = 'd1'`).Scan(&descripcion, &creado); err != nil {
		t.Fatal(err)
	}
	if descripcion != "" || creado != "2026-12-19T10:00:00Z" {
		t.Fatalf("fila migrada: %q %q", descripcion, creado)
	}
}
