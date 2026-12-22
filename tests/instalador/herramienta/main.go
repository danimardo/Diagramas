// Herramienta de la prueba real del instalador (016 T019). Siembra datos
// sintéticos en la carpeta de datos de Diagramas y cuenta lo que hay, para que
// el guion compruebe que la desinstalación y la reinstalación conservan o
// borran lo que toca. Solo trabaja con datos de prueba; nunca borra nada.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // controlador SQLite sin CGO

	"diagramas/internal/storage"
)

func main() { os.Exit(ejecutar(context.Background(), os.Args[1:], os.Stdout, os.Stderr)) }

func ejecutar(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (args[0] != "sembrar" && args[0] != "contar") {
		fmt.Fprintln(stderr, "uso: herramienta sembrar --datos <…\\Diagramas> --proyecto <carpeta> | contar --datos <…\\Diagramas>")
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	datos := fs.String("datos", "", "")
	proyecto := fs.String("proyecto", "", "")
	if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || !filepath.IsAbs(*datos) || !strings.EqualFold(filepath.Base(*datos), "Diagramas") {
		fmt.Fprintln(stderr, "--datos debe ser una ruta absoluta que termine en «Diagramas»")
		return 2
	}
	var err error
	switch args[0] {
	case "sembrar":
		if !filepath.IsAbs(*proyecto) {
			fmt.Fprintln(stderr, "--proyecto debe ser una ruta absoluta")
			return 2
		}
		err = sembrar(ctx, *datos, *proyecto)
		if err == nil {
			fmt.Fprintln(stdout, "sembrado")
		}
	case "contar":
		var c Cuenta
		if c, err = contar(ctx, *datos); err == nil {
			_ = json.NewEncoder(stdout).Encode(c)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
}

// Cuenta de lo que hay en el historial local.
type Cuenta struct {
	Existe     bool `json:"existe"`
	Borradores int  `json:"borradores"`
	Manuales   int  `json:"manuales"`
}

// sembrar crea un proyecto original y un historial con dos borradores y un
// punto manual, todo sintético.
func sembrar(ctx context.Context, datos, proyecto string) error {
	if err := os.MkdirAll(proyecto, 0o750); err != nil { //nolint:gosec // ruta absoluta validada en main
		return err
	}
	original := filepath.Join(proyecto, "modelo.dbml")
	if err := os.WriteFile(original, []byte("Table clientes_de_prueba { id int }\n"), 0o600); err != nil { //nolint:gosec // ruta absoluta validada en main
		return err
	}
	if err := os.MkdirAll(datos, 0o750); err != nil { //nolint:gosec // ruta absoluta validada en main
		return err
	}
	b, err := storage.Abrir(ctx, filepath.Join(datos, "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		return err
	}
	defer func() { _ = b.Cerrar() }()
	for _, q := range []string{
		`INSERT INTO documento(id, ruta_local) VALUES ('d1', '` + filepath.ToSlash(original) + `'), ('d2', NULL)`,
		`INSERT INTO contenido(hash, datos, tamano) VALUES ('h1', 'Table borrador_de_prueba { id int }', 34), ('h2', 'Table manual_de_prueba { id int }', 32), ('h3', 'Table otro_borrador_de_prueba { id int }', 39)`,
		`INSERT INTO punto(id, documento_id, contenido_hash, clase, creado) VALUES ('p1','d1','h1','borrador','2026-12-20T10:00:00Z'), ('p2','d1','h2','manual','2026-12-20T11:00:00Z'), ('p3','d2','h3','borrador','2026-12-20T12:00:00Z')`,
	} {
		if _, err = b.DB().ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func contar(ctx context.Context, datos string) (Cuenta, error) {
	ruta := filepath.Join(datos, "historial.db")
	if st, err := os.Stat(ruta); err != nil || !st.Mode().IsRegular() { //nolint:gosec // ruta absoluta validada en main
		return Cuenta{}, nil
	}
	b, err := storage.Abrir(ctx, ruta, storage.MigracionesHistorial)
	if err != nil {
		return Cuenta{}, err
	}
	defer func() { _ = b.Cerrar() }()
	c := Cuenta{Existe: true}
	if err = b.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM punto WHERE clase = 'borrador'`).Scan(&c.Borradores); err != nil {
		return c, err
	}
	err = b.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM punto WHERE clase = 'manual'`).Scan(&c.Manuales)
	return c, err
}
