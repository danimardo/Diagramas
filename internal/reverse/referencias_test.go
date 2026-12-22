package reverse_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// 014 (decisión del 21-12-2026): la referencia de importación vive en el
// proyecto, con nombres y definiciones, y nunca con credenciales, cadena de
// conexión, servidor ni usuario.

func registroDePrueba() reverse.Registro {
	return reverse.Registro{DocumentoID: "d1", ProyectoID: "p1", ConexionID: "c1", Importacion: reverse.Importacion{ID: "i1", ConexionID: "c1", Motor: "postgres",
		Instante: time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC), Objetos: []reverse.Objeto{{ID: "tabla:ventas.clientes", Categoria: reverse.CategoriaTabla, Esquema: "ventas", Nombre: "clientes",
			Columnas: []reverse.Columna{{Nombre: "id", Tipo: "integer"}}}}}}
}

func raizTemporal(t *testing.T) (*os.Root, string) {
	t.Helper()
	dir := t.TempDir()
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, dir
}

func TestReferenciaEnElProyectoSeGuardaYSeLee(t *testing.T) {
	raiz, dir := raizTemporal(t)
	ref := reverse.NuevasReferencias(raiz)
	if err := ref.Guardar(registroDePrueba()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ingenieria", "d1.json")); err != nil {
		t.Fatalf("no está en el proyecto: %v", err)
	}
	got, ok, err := ref.Cargar("d1")
	if err != nil || !ok || got.ConexionID != "c1" || got.Importacion.ID != "i1" || len(got.Importacion.Objetos) != 1 {
		t.Fatalf("cargar: %+v %v %v", got, ok, err)
	}
	// El identificador del proyecto no se guarda: lo pone quien carga.
	if got.ProyectoID != "" {
		t.Fatalf("proyecto guardado en el archivo: %q", got.ProyectoID)
	}
	if _, ok, err = ref.Cargar("ajeno"); ok || err != nil {
		t.Fatalf("documento ajeno: %v %v", ok, err)
	}
	lista, err := ref.Listar()
	if err != nil || len(lista) != 1 || lista[0].DocumentoID != "d1" {
		t.Fatalf("listar: %+v %v", lista, err)
	}
	// Guardar de nuevo sustituye y no deja temporales.
	r := registroDePrueba()
	r.Importacion.ID = "i2"
	if err = ref.Guardar(r); err != nil {
		t.Fatal(err)
	}
	if got, _, _ = ref.Cargar("d1"); got.Importacion.ID != "i2" {
		t.Fatalf("sustituida: %+v", got)
	}
	entradas, _ := os.ReadDir(filepath.Join(dir, "ingenieria"))
	if len(entradas) != 1 {
		t.Fatalf("restos de escritura: %v", entradas)
	}
}

func TestReferenciaNoContieneCredencialesNiDatosDeConexion(t *testing.T) {
	const (
		servidor = "db-secreta.interno.example"
		usuario  = "svc_lector_ventas"
		clave    = "S3creto-Ref!2026"
	)
	raiz, dir := raizTemporal(t)
	ref := reverse.NuevasReferencias(raiz)
	// La conexión real (servidor, usuario y contraseña) no forma parte de la
	// importación: solo su identificador. Se siembra en el entorno de la prueba.
	reg := registroDePrueba()
	reg.Importacion.Definiciones = map[string]string{"vista:ventas.v": "SELECT id FROM ventas.clientes"}
	reg.Importacion.DefinicionesConservadas = true
	if err := ref.Guardar(reg); err != nil {
		t.Fatal(err)
	}
	bytesGuardados, err := os.ReadFile(filepath.Join(dir, "ingenieria", "d1.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, prohibido := range []string{servidor, usuario, clave, "Password=", "password=", "PWD=", "Server=", "User Id=", "postgres://", "host="} {
		if bytes.Contains(bytes.ToLower(bytesGuardados), bytes.ToLower([]byte(prohibido))) {
			t.Fatalf("el archivo del proyecto contiene %q", prohibido)
		}
	}
	// Sí contiene nombres y definiciones.
	for _, esperado := range []string{"ventas", "clientes", "SELECT id FROM ventas.clientes"} {
		if !strings.Contains(string(bytesGuardados), esperado) {
			t.Fatalf("falta %q en la referencia", esperado)
		}
	}
}

func TestReferenciaRechazaIdentificadoresQueSalenDelProyecto(t *testing.T) {
	raiz, dir := raizTemporal(t)
	ref := reverse.NuevasReferencias(raiz)
	for _, id := range []string{"", "../fuera", "a/b", `a\b`, "d1.json", strings.Repeat("x", 200)} {
		r := registroDePrueba()
		r.DocumentoID = id
		if err := ref.Guardar(r); !validation.Es(err, reverse.CodigoReferenciaNoValida) {
			t.Errorf("%q: %v", id, err)
		}
		if _, _, err := ref.Cargar(id); !validation.Es(err, reverse.CodigoReferenciaNoValida) {
			t.Errorf("cargar %q: %v", id, err)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "fuera.json")); err == nil {
		t.Fatal("escribió fuera de la raíz")
	}
}

func TestReferenciaDanadaOPosteriorSeInformaSinModificarla(t *testing.T) {
	raiz, dir := raizTemporal(t)
	ref := reverse.NuevasReferencias(raiz)
	carpeta := filepath.Join(dir, "ingenieria")
	if err := os.MkdirAll(carpeta, 0o750); err != nil {
		t.Fatal(err)
	}
	for nombre, contenido := range map[string]string{
		"roto.json":      `{no es json`,
		"posterior.json": `{"formato":"diagramas.importacion","version":99,"registro":{"documentoId":"posterior"}}`,
		"otro.json":      `{"formato":"otra.cosa","version":1}`,
	} {
		if err := os.WriteFile(filepath.Join(carpeta, nombre), []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"roto", "otro"} {
		if _, _, err := ref.Cargar(id); !validation.Es(err, reverse.CodigoReferenciaIlegible) {
			t.Errorf("%s: %v", id, err)
		}
	}
	if _, _, err := ref.Cargar("posterior"); !validation.Es(err, reverse.CodigoReferenciaPosterior) {
		t.Errorf("posterior: %v", err)
	}
	// Una dañada no impide listar las demás ni se reescribe.
	if err := ref.Guardar(registroDePrueba()); err != nil {
		t.Fatal(err)
	}
	lista, err := ref.Listar()
	if err != nil || len(lista) != 1 {
		t.Fatalf("listar con dañadas: %+v %v", lista, err)
	}
	if b, _ := os.ReadFile(filepath.Join(carpeta, "roto.json")); string(b) != `{no es json` {
		t.Fatal("se modificó una referencia dañada")
	}
	// Guardar sobre una de formato posterior no la pisa.
	r := registroDePrueba()
	r.DocumentoID = "posterior"
	if err := ref.Guardar(r); !validation.Es(err, reverse.CodigoReferenciaPosterior) {
		t.Fatalf("pisar posterior: %v", err)
	}
}
