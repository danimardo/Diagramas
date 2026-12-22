package storage

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

var migracionesPrueba = []Migracion{
	{Version: 1, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE ejemplo(clave TEXT PRIMARY KEY, valor TEXT NOT NULL)`)
		return err
	}},
}

func TestAbrirCreaEsquemaVersion1(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	b, err := Abrir(context.Background(), ruta, migracionesPrueba)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	if b.Version() != 1 || b.SoloLectura() {
		t.Fatalf("versión %d, solo lectura %v", b.Version(), b.SoloLectura())
	}
	if _, err = b.DB().ExecContext(t.Context(), `INSERT INTO ejemplo VALUES ('a','b')`); err != nil {
		t.Fatalf("la tabla migrada debe existir: %v", err)
	}
}

func TestReabrirNoRepiteMigraciones(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	b, err := Abrir(context.Background(), ruta, migracionesPrueba)
	if err != nil {
		t.Fatal(err)
	}
	b.Cerrar()
	b, err = Abrir(context.Background(), ruta, migracionesPrueba)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	defer b.Cerrar()
	if b.Version() != 1 {
		t.Fatalf("versión %d", b.Version())
	}
}

func TestVersionMayorAbreSoloLectura(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	dos := append(append([]Migracion{}, migracionesPrueba...), Migracion{Version: 2, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE otra(x INTEGER)`)
		return err
	}})
	b, err := Abrir(context.Background(), ruta, dos)
	if err != nil {
		t.Fatal(err)
	}
	b.Cerrar()
	b, err = Abrir(context.Background(), ruta, migracionesPrueba)
	if err != nil {
		t.Fatalf("debe abrir en solo lectura: %v", err)
	}
	defer b.Cerrar()
	if !b.SoloLectura() || b.Version() != 2 {
		t.Fatalf("solo lectura %v, versión %d", b.SoloLectura(), b.Version())
	}
	if _, err = b.DB().ExecContext(t.Context(), `INSERT INTO ejemplo VALUES ('a','b')`); err == nil {
		t.Fatal("una base en solo lectura no debe aceptar escrituras")
	}
}

func TestArchivoIlegible(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	if err := os.WriteFile(ruta, []byte("esto no es una base SQLite, es basura suficiente para el encabezado"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Abrir(context.Background(), ruta, migracionesPrueba)
	if !errors.Is(err, ErrIlegible) {
		t.Fatalf("se esperaba ErrIlegible: %v", err)
	}
	datos, _ := os.ReadFile(ruta)
	if string(datos[:4]) != "esto" {
		t.Fatal("el archivo ilegible no debe modificarse")
	}
}

func TestMigracionFallidaRestauraCopia(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	b, err := Abrir(context.Background(), ruta, migracionesPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.DB().ExecContext(t.Context(), `INSERT INTO ejemplo VALUES ('k','v')`); err != nil {
		t.Fatal(err)
	}
	b.Cerrar()
	rota := append(append([]Migracion{}, migracionesPrueba...), Migracion{Version: 2, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
		return errors.New("fallo simulado")
	}})
	if _, err = Abrir(context.Background(), ruta, rota); err == nil {
		t.Fatal("la migración rota debe fallar")
	}
	b, err = Abrir(context.Background(), ruta, migracionesPrueba)
	if err != nil {
		t.Fatalf("la base debe seguir abriendo: %v", err)
	}
	defer b.Cerrar()
	var v string
	if err := b.DB().QueryRowContext(t.Context(), `SELECT valor FROM ejemplo WHERE clave='k'`).Scan(&v); err != nil || v != "v" {
		t.Fatalf("datos perdidos: %v %q", err, v)
	}
	if b.Version() != 1 {
		t.Fatalf("versión %d tras fallo", b.Version())
	}
}

func TestMigracionesDebenSerConsecutivas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "prueba.db")
	_, err := Abrir(context.Background(), ruta, []Migracion{{Version: 2}})
	if err == nil {
		t.Fatal("migraciones no consecutivas deben rechazarse")
	}
}
