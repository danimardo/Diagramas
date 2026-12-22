package contratotest

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite" // controlador de 002
)

// CrearSQLite crea un archivo SQLite mínimo para las pruebas.
func CrearSQLite(t *testing.T, ruta string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?mode=rwc")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(t.Context(), "CREATE TABLE t(id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
}
