// Package desinstalacion implementa el borrado selectivo de los datos locales
// de la desinstalación (016 T033, RF-079, R2-10): el desinstalador NSIS invoca
// `Diagramas.exe --desinstalar` con las categorías elegidas. Conserva por
// defecto, exporta los borradores antes de borrarlos y no toca nunca
// proyectos, originales, exportaciones ni la política firmada. No importa
// Wails.
package desinstalacion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	_ "modernc.org/sqlite" // controlador SQLite sin CGO

	"diagramas/internal/validation"
)

// Códigos estables.
const (
	CodigoNoConfirmado          = "DES-NO-CONFIRMADO"
	CodigoCategoria             = "DES-CATEGORIA-NO-VALIDA"
	CodigoRuta                  = "DES-RUTA-NO-VALIDA"
	CodigoBorradoresSinExportar = "DES-BORRADORES-SIN-EXPORTAR"
	CodigoDestinoExportacion    = "DES-EXPORTACION-DESTINO"
	CodigoParcial               = "DES-PARCIAL"
)

// Categoria de datos locales (RF-079).
type Categoria string

// Categorías.
const (
	Preferencias Categoria = "preferencias"
	Historial    Categoria = "historial"
	Borradores   Categoria = "borradores"
	Puntos       Categoria = "puntos"
	Conexiones   Categoria = "conexiones"
	Credenciales Categoria = "credenciales"
	Confianza    Categoria = "confianza"
	Caches       Categoria = "caches"
	Registros    Categoria = "registros"
)

// Todas son las categorías del borrado completo.
var Todas = []Categoria{Preferencias, Historial, Borradores, Puntos, Conexiones, Credenciales, Confianza, Caches, Registros}

// Entorno son las carpetas del usuario y el olvido de credenciales. Las
// rutas salen de la plataforma, nunca de los argumentos.
type Entorno struct {
	// Datos es %APPDATA%\Diagramas y Registros %LOCALAPPDATA%\Diagramas\Registros.
	Datos, Registros string
	// Olvidar elimina un secreto del almacén del sistema.
	Olvidar func(referencia string) error
}

// Peticion de borrado.
type Peticion struct {
	Borrar []Categoria
	// ExportarBorradores es la carpeta (nueva o vacía) donde copiar los
	// borradores antes de borrarlos.
	ExportarBorradores string
	// SinExportar es la decisión explícita de borrar los borradores sin
	// exportarlos.
	SinExportar bool
	// Confirmado: sin él no se borra nada.
	Confirmado bool
}

// Informe de lo hecho.
type Informe struct {
	Borrado      []Categoria
	Borradores   int
	Exportados   int
	Credenciales int
	// Fallos son los motivos (códigos) de lo que no se pudo borrar.
	Fallos []string
}

var reNombre = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func rutaNoValida(motivo string) error {
	return validation.Nuevo(CodigoRuta, map[string]string{"motivo": motivo})
}

func (e Entorno) validar() error {
	if !filepath.IsAbs(e.Datos) || !strings.EqualFold(filepath.Base(e.Datos), "Diagramas") {
		return rutaNoValida("datos")
	}
	if !filepath.IsAbs(e.Registros) || !strings.EqualFold(filepath.Base(e.Registros), "Registros") ||
		!strings.EqualFold(filepath.Base(filepath.Dir(e.Registros)), "Diagramas") {
		return rutaNoValida("registros")
	}
	return nil
}

func validarPeticion(p Peticion) error {
	if !p.Confirmado {
		return validation.Nuevo(CodigoNoConfirmado, nil)
	}
	for _, c := range p.Borrar {
		if !slices.Contains(Todas, c) {
			return validation.Nuevo(CodigoCategoria, map[string]string{"categoria": reNombre.ReplaceAllString(string(c), "?")})
		}
	}
	return nil
}

func sidecars(nombre string) []string {
	return []string{nombre, nombre + "-wal", nombre + "-shm", nombre + "-journal"}
}

func abrirBase(ruta string, soloLectura bool) (*sql.DB, error) {
	modo := "rw"
	if soloLectura {
		modo = "ro"
	}
	return sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?mode="+modo+"&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
}

func tablas(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	filas, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table'`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	m := map[string]bool{}
	for filas.Next() {
		var n string
		if err = filas.Scan(&n); err != nil {
			return nil, err
		}
		m[n] = true
	}
	return m, filas.Err()
}

// Ejecutar valida la petición y borra lo elegido. Si la exportación de los
// borradores falla, no se borra nada.
func Ejecutar(ctx context.Context, env Entorno, p Peticion) (Informe, error) {
	var inf Informe
	if err := validarPeticion(p); err != nil {
		return inf, err
	}
	if err := env.validar(); err != nil {
		return inf, err
	}
	elegida := func(c Categoria) bool { return slices.Contains(p.Borrar, c) }
	historial := filepath.Join(env.Datos, "historial.db")

	// 1. Exportar los borradores (antes de borrar nada).
	hayHistorial := fichero(historial)
	if hayHistorial && (p.ExportarBorradores != "" || elegida(Borradores)) {
		n, err := contarBorradores(ctx, historial)
		if err != nil {
			return inf, err
		}
		inf.Borradores = n
		if n > 0 && elegida(Borradores) && p.ExportarBorradores == "" && !p.SinExportar {
			return inf, validation.Nuevo(CodigoBorradoresSinExportar, map[string]string{"borradores": strconv.Itoa(n)})
		}
		if n > 0 && p.ExportarBorradores != "" {
			if inf.Exportados, err = exportarBorradores(ctx, env.Datos, historial, p.ExportarBorradores); err != nil {
				return inf, err
			}
		}
	}

	raiz, err := os.OpenRoot(env.Datos)
	if err != nil {
		return inf, rutaNoValida("datos")
	}
	defer func() { _ = raiz.Close() }()
	falla := func(c Categoria, err error) {
		inf.Fallos = append(inf.Fallos, string(c)+":"+codigo(err))
	}
	// 2. Credenciales: antes de las conexiones, que guardan las referencias.
	if elegida(Credenciales) {
		n, err := olvidarCredenciales(ctx, env, filepath.Join(env.Datos, "conexiones.db"), `SELECT datos FROM conexiones`)
		// Y las contraseñas de copias cifradas guardadas en el llavero.
		m, errCopias := olvidarCredenciales(ctx, env, historial,
			`SELECT json_object('credencialRef', referencia) FROM copia_ajuste WHERE referencia IS NOT NULL`)
		inf.Credenciales = n + m
		if err = errors.Join(err, errCopias); err != nil {
			falla(Credenciales, err)
		} else {
			inf.Borrado = append(inf.Borrado, Credenciales)
		}
	}
	quitar := func(c Categoria, nombres ...string) {
		var errs []error
		for _, n := range nombres {
			if err := raiz.RemoveAll(n); err != nil && !errors.Is(err, fs.ErrNotExist) {
				errs = append(errs, err)
			}
		}
		if err := errors.Join(errs...); err != nil {
			falla(c, err)
			return
		}
		inf.Borrado = append(inf.Borrado, c)
	}
	if elegida(Preferencias) {
		quitar(Preferencias, append(sidecars("preferencias.db"), "actualizacion.json")...)
	}
	if elegida(Conexiones) {
		quitar(Conexiones, sidecars("conexiones.db")...)
	}
	if elegida(Caches) {
		quitar(Caches, append(append(sidecars("ingenieria.db"), sidecars("avisos.db")...), "trabajo", "motor-plantuml.json")...)
	}
	// 3. Tablas del historial local.
	if hayHistorial {
		for _, c := range []Categoria{Borradores, Puntos, Confianza, Historial} {
			if !elegida(c) {
				continue
			}
			if err := borrarDelHistorial(ctx, historial, c); err != nil {
				falla(c, err)
			} else {
				inf.Borrado = append(inf.Borrado, c)
			}
		}
		if elegida(Borradores) || elegida(Puntos) || elegida(Historial) {
			_ = limpiarHuerfanos(ctx, historial)
		}
	} else {
		for _, c := range []Categoria{Borradores, Puntos, Confianza, Historial} {
			if elegida(c) {
				inf.Borrado = append(inf.Borrado, c)
			}
		}
	}
	// 4. Registros.
	if elegida(Registros) {
		if err := vaciarRegistros(env.Registros); err != nil {
			falla(Registros, err)
		} else {
			inf.Borrado = append(inf.Borrado, Registros)
		}
	}
	if len(inf.Fallos) > 0 {
		return inf, validation.Nuevo(CodigoParcial, map[string]string{"fallos": strings.Join(inf.Fallos, ",")})
	}
	return inf, nil
}

func codigo(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return "error"
}

func fichero(ruta string) bool {
	st, err := os.Stat(ruta)
	return err == nil && st.Mode().IsRegular()
}

func vaciarRegistros(dir string) error {
	raiz, err := os.OpenRoot(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = raiz.Close() }()
	entradas, err := fs.ReadDir(raiz.FS(), ".")
	if err != nil {
		return err
	}
	var errs []error
	for _, e := range entradas {
		if err := raiz.RemoveAll(e.Name()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// olvidarCredenciales olvida las referencias que devuelve consulta, una fila
// JSON con credencialRef por cada una.
func olvidarCredenciales(ctx context.Context, env Entorno, ruta, consulta string) (int, error) {
	if !fichero(ruta) || env.Olvidar == nil {
		return 0, nil
	}
	db, err := abrirBase(ruta, true)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	filas, err := db.QueryContext(ctx, consulta)
	if err != nil {
		return 0, nil
	}
	var refs []string
	for filas.Next() {
		var d string
		var x struct {
			Ref string `json:"credencialRef"`
		}
		if filas.Scan(&d) == nil && json.Unmarshal([]byte(d), &x) == nil && x.Ref != "" && !slices.Contains(refs, x.Ref) {
			refs = append(refs, x.Ref)
		}
	}
	errF := filas.Err()
	_ = filas.Close()
	if errF != nil {
		return 0, errF
	}
	var errs []error
	n := 0
	for _, r := range refs {
		if err := env.Olvidar(r); err != nil {
			errs = append(errs, err)
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}

func contarBorradores(ctx context.Context, ruta string) (int, error) {
	db, err := abrirBase(ruta, true)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	var n int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM punto WHERE clase = 'borrador'`).Scan(&n); err != nil {
		return 0, nil
	}
	return n, nil
}

func destinoExportacion(datos, destino string) error {
	if !filepath.IsAbs(destino) {
		return validation.Nuevo(CodigoDestinoExportacion, map[string]string{"motivo": "relativa"})
	}
	if rel, err := filepath.Rel(datos, destino); err == nil && !strings.HasPrefix(rel, "..") {
		return validation.Nuevo(CodigoDestinoExportacion, map[string]string{"motivo": "dentro-de-datos"})
	}
	entradas, err := os.ReadDir(destino)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil || len(entradas) > 0:
		return validation.Nuevo(CodigoDestinoExportacion, map[string]string{"motivo": "no-vacia"})
	}
	return nil
}

// exportarBorradores copia cada borrador a un archivo nuevo de destino.
func exportarBorradores(ctx context.Context, datos, historial, destino string) (int, error) {
	if err := destinoExportacion(datos, destino); err != nil {
		return 0, err
	}
	db, err := abrirBase(historial, true)
	if err != nil {
		return 0, err
	}
	defer func() { _ = db.Close() }()
	filas, err := db.QueryContext(ctx, `SELECT p.id, COALESCE(d.ruta_local, ''), c.datos FROM punto p
		JOIN contenido c ON c.hash = p.contenido_hash LEFT JOIN documento d ON d.id = p.documento_id
		WHERE p.clase = 'borrador' ORDER BY p.creado, p.id`)
	if err != nil {
		return 0, err
	}
	defer func() { _ = filas.Close() }()
	if err = os.MkdirAll(destino, 0o750); err != nil {
		return 0, validation.Nuevo(CodigoDestinoExportacion, map[string]string{"motivo": "crear"})
	}
	n := 0
	for filas.Next() {
		var id, ruta string
		var datosB []byte
		if err = filas.Scan(&id, &ruta, &datosB); err != nil {
			return n, err
		}
		n++
		base, ext := "sin-nombre", ".txt"
		if ruta != "" {
			nombre := filepath.Base(filepath.FromSlash(ruta))
			ext = filepath.Ext(nombre)
			base = reNombre.ReplaceAllString(strings.TrimSuffix(nombre, ext), "_")
			ext = reNombre.ReplaceAllString(ext, "")
			if ext != "" {
				ext = "." + strings.TrimPrefix(ext, ".")
			}
		}
		if len(base) > 80 {
			base = base[:80]
		}
		archivo := filepath.Join(destino, fmt.Sprintf("%s-borrador-%03d%s", base, n, ext))
		f, errF := os.OpenFile(archivo, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // carpeta de exportación validada y nombre saneado
		if errF != nil {
			return n - 1, validation.Nuevo(CodigoDestinoExportacion, map[string]string{"motivo": "escritura"})
		}
		_, errW := f.Write(datosB)
		if errW = errors.Join(errW, f.Close()); errW != nil {
			return n - 1, validation.Nuevo(CodigoDestinoExportacion, map[string]string{"motivo": "escritura"})
		}
	}
	return n, filas.Err()
}

func borrarDelHistorial(ctx context.Context, ruta string, c Categoria) error {
	db, err := abrirBase(ruta, false)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	existentes, err := tablas(ctx, db)
	if err != nil {
		return err
	}
	var consultas []string
	switch c {
	case Borradores:
		consultas = []string{`DELETE FROM punto WHERE clase = 'borrador'`}
	case Puntos:
		consultas = []string{`DELETE FROM punto WHERE clase <> 'borrador'`}
	case Confianza:
		consultas = []string{`DELETE FROM confianza`}
	case Historial:
		// Hijos antes que padres.
		for _, t := range []string{"deshacer", "elemento", "operacion", "sesion", "ventana", "distribucion", "reciente", "vista", "copia_ajuste", "copia", "preferencia_proyecto"} {
			consultas = append(consultas, `DELETE FROM `+t)
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	for _, q := range consultas {
		if !existentes[tablaDe(q)] {
			continue
		}
		if _, err = tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func tablaDe(q string) string {
	f := strings.Fields(q)
	for i, p := range f {
		if p == "FROM" && i+1 < len(f) {
			return f[i+1]
		}
	}
	return ""
}

// limpiarHuerfanos borra el contenido que ya nada referencia (los borradores
// borrados no deben quedar en la base) y los documentos sin ningún vínculo, y
// compacta el archivo.
func limpiarHuerfanos(ctx context.Context, ruta string) error {
	db, err := abrirBase(ruta, false)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	existentes, err := tablas(ctx, db)
	if err != nil {
		return err
	}
	noExiste := func(tabla, q string) string {
		if existentes[tabla] {
			return q
		}
		return ""
	}
	if existentes["contenido"] {
		cond := []string{noExiste("punto", ` AND hash NOT IN (SELECT contenido_hash FROM punto)`), noExiste("deshacer", ` AND hash NOT IN (SELECT contenido_hash FROM deshacer)`)}
		if _, err = db.ExecContext(ctx, `DELETE FROM contenido WHERE 1=1`+strings.Join(cond, "")); err != nil { //nolint:gosec // fragmentos fijos
			return err
		}
	}
	if existentes["documento"] {
		clausulas := map[string]string{
			"punto":    `id NOT IN (SELECT documento_id FROM punto)`,
			"deshacer": `id NOT IN (SELECT documento_id FROM deshacer)`,
			"sesion":   `id NOT IN (SELECT documento_id FROM sesion)`,
			"vista":    `id NOT IN (SELECT documento_id FROM vista)`,
			"vinculo":  `id NOT IN (SELECT documento_id FROM vinculo)`,
			"elemento": `id NOT IN (SELECT documento_id FROM elemento)`,
		}
		cond := []string{"1=1"}
		for _, t := range []string{"punto", "deshacer", "sesion", "vista", "vinculo", "elemento"} {
			if existentes[t] {
				cond = append(cond, clausulas[t])
			}
		}
		if _, err = db.ExecContext(ctx, `DELETE FROM documento WHERE `+strings.Join(cond, ` AND `)); err != nil { //nolint:gosec // fragmentos fijos
			return err
		}
	}
	_, err = db.ExecContext(ctx, `VACUUM`)
	return err
}
