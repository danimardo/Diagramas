package desinstalacion

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	_ "modernc.org/sqlite"

	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 016 T033 (R2-10, RF-079, CA-079): la desinstalación selectiva exporta los
// borradores, borra solo lo elegido y nunca toca proyectos, originales ni
// exportaciones.

type entorno struct {
	raiz, datos, registros, proyecto string
	olvidadas                        []string
	env                              Entorno
}

func nuevo(t *testing.T) *entorno {
	t.Helper()
	raiz := t.TempDir()
	e := &entorno{raiz: raiz, datos: filepath.Join(raiz, "Roaming", "Diagramas"), registros: filepath.Join(raiz, "Local", "Diagramas", "Registros"), proyecto: filepath.Join(raiz, "Documentos", "ventas")}
	for _, d := range []string{e.datos, e.registros, e.proyecto, filepath.Join(e.datos, "trabajo", "x"), filepath.Join(e.datos, "Politica")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for ruta, texto := range map[string]string{
		filepath.Join(e.proyecto, "modelo.dbml"):          "Table clientes { id int }",
		filepath.Join(e.datos, "preferencias.db"):         "x",
		filepath.Join(e.datos, "actualizacion.json"):      "{}",
		filepath.Join(e.datos, "ingenieria.db"):           "x",
		filepath.Join(e.datos, "avisos.db"):               "x",
		filepath.Join(e.datos, "trabajo", "x", "t.tmp"):   "x",
		filepath.Join(e.datos, "Politica", "estado.json"): "{}",
		filepath.Join(e.registros, "diagramas.log"):       "registro",
		filepath.Join(e.datos, "motor-plantuml.json"):     "{}",
	} {
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e.historial(t)
	e.conexiones(t)
	e.env = Entorno{Datos: e.datos, Registros: e.registros, Olvidar: func(ref string) error { e.olvidadas = append(e.olvidadas, ref); return nil }}
	return e
}

func (e *entorno) historial(t *testing.T) {
	t.Helper()
	b, err := storage.Abrir(t.Context(), filepath.Join(e.datos, "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	for _, q := range []string{
		`INSERT INTO documento(id, ruta_local) VALUES ('d1', '` + filepath.ToSlash(filepath.Join(e.proyecto, "modelo.dbml")) + `'), ('d2', NULL)`,
		`INSERT INTO contenido(hash, datos, tamano) VALUES ('h1', 'Table borrador { id int }', 24), ('h2', 'Table manual { id int }', 22), ('h3', 'Table otro { id int }', 21)`,
		`INSERT INTO punto(id, documento_id, contenido_hash, clase, creado) VALUES ('p1','d1','h1','borrador','2026-12-20T10:00:00Z'), ('p2','d1','h2','manual','2026-12-20T11:00:00Z'), ('p3','d2','h3','borrador','2026-12-20T12:00:00Z')`,
		`INSERT INTO reciente(clave, tipo, nombre, ultimo_uso) VALUES ('a','proyecto','ventas','2026-12-20')`,
		`INSERT INTO confianza(proyecto_id, recurso, lectura, escritura, concedida) VALUES ('p','r',1,0,'2026-12-20')`,
		`INSERT INTO copia_ajuste(proyecto_id, cifrar, referencia) VALUES ('p', 1, 'ref-copia'), ('q', 0, NULL)`,
	} {
		if _, err = b.DB().ExecContext(t.Context(), q); err != nil {
			t.Fatal(q, err)
		}
	}
}

func (e *entorno) conexiones(t *testing.T) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(e.datos, "conexiones.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err = db.ExecContext(t.Context(), `CREATE TABLE conexiones(id TEXT PRIMARY KEY, datos TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for id, ref := range map[string]string{"c1": "ref-uno", "c2": "ref-dos", "c3": ""} {
		d, _ := json.Marshal(map[string]string{"credencialRef": ref})
		if _, err = db.ExecContext(t.Context(), `INSERT INTO conexiones(id, datos) VALUES (?, ?)`, id, string(d)); err != nil {
			t.Fatal(err)
		}
	}
}

func existe(ruta string) bool { _, err := os.Stat(ruta); return err == nil }

func contar(t *testing.T, ruta, q string) int {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err = db.QueryRowContext(t.Context(), q).Scan(&n); err != nil {
		t.Fatal(q, err)
	}
	return n
}

func TestSinConfirmarNoSeBorraNada(t *testing.T) {
	e := nuevo(t)
	_, err := Ejecutar(t.Context(), e.env, Peticion{Borrar: Todas})
	if !validation.Es(err, CodigoNoConfirmado) {
		t.Fatalf("%v", err)
	}
	if !existe(filepath.Join(e.datos, "preferencias.db")) || len(e.olvidadas) != 0 {
		t.Fatal("sin confirmación no debe borrarse nada")
	}
	if _, err = Ejecutar(t.Context(), e.env, Peticion{Borrar: []Categoria{"todo"}, Confirmado: true}); !validation.Es(err, CodigoCategoria) {
		t.Fatalf("categoría desconocida: %v", err)
	}
}

func TestBorradoresSeExportanAntesDeBorrar(t *testing.T) {
	e := nuevo(t)
	// Sin carpeta de exportación y sin renunciar a ella, no se borran.
	if _, err := Ejecutar(t.Context(), e.env, Peticion{Borrar: []Categoria{Borradores}, Confirmado: true}); !validation.Es(err, CodigoBorradoresSinExportar) {
		t.Fatalf("%v", err)
	}
	if contar(t, filepath.Join(e.datos, "historial.db"), `SELECT COUNT(*) FROM punto WHERE clase='borrador'`) != 2 {
		t.Fatal("los borradores no debían tocarse")
	}
	destino := filepath.Join(e.raiz, "Documentos", "borradores-exportados")
	inf, err := Ejecutar(t.Context(), e.env, Peticion{Borrar: []Categoria{Borradores}, ExportarBorradores: destino, Confirmado: true})
	if err != nil || inf.Borradores != 2 || inf.Exportados != 2 {
		t.Fatalf("%+v %v", inf, err)
	}
	archivos, _ := filepath.Glob(filepath.Join(destino, "*"))
	if len(archivos) != 2 {
		t.Fatalf("exportados: %v", archivos)
	}
	var textos []string
	for _, a := range archivos {
		b, _ := os.ReadFile(a)
		textos = append(textos, string(b))
	}
	slices.Sort(textos)
	if textos[0] != "Table borrador { id int }" || textos[1] != "Table otro { id int }" {
		t.Fatalf("contenido exportado: %q", textos)
	}
	h := filepath.Join(e.datos, "historial.db")
	if contar(t, h, `SELECT COUNT(*) FROM punto WHERE clase='borrador'`) != 0 || contar(t, h, `SELECT COUNT(*) FROM punto WHERE clase='manual'`) != 1 {
		t.Fatal("solo debían borrarse los borradores")
	}
	// El contenido de los borradores deja de quedar en la base.
	if contar(t, h, `SELECT COUNT(*) FROM contenido WHERE hash IN ('h1','h3')`) != 0 || contar(t, h, `SELECT COUNT(*) FROM contenido WHERE hash='h2'`) != 1 {
		t.Fatal("contenido huérfano")
	}
	// Renunciar a la exportación es una decisión explícita.
	e2 := nuevo(t)
	if inf, err = Ejecutar(t.Context(), e2.env, Peticion{Borrar: []Categoria{Borradores}, SinExportar: true, Confirmado: true}); err != nil || inf.Exportados != 0 {
		t.Fatalf("%+v %v", inf, err)
	}
	// Una carpeta de exportación con contenido no se pisa.
	e3 := nuevo(t)
	ocupada := filepath.Join(e3.raiz, "ocupada")
	_ = os.MkdirAll(ocupada, 0o750)
	_ = os.WriteFile(filepath.Join(ocupada, "algo.txt"), []byte("x"), 0o600)
	if _, err = Ejecutar(t.Context(), e3.env, Peticion{Borrar: []Categoria{Borradores}, ExportarBorradores: ocupada, Confirmado: true}); !validation.Es(err, CodigoDestinoExportacion) {
		t.Fatalf("%v", err)
	}
	if contar(t, filepath.Join(e3.datos, "historial.db"), `SELECT COUNT(*) FROM punto WHERE clase='borrador'`) != 2 {
		t.Fatal("si la exportación falla, no se borra")
	}
}

func TestBorradoSelectivoRespetaLoNoElegidoYLoQueNuncaSeBorra(t *testing.T) {
	e := nuevo(t)
	inf, err := Ejecutar(t.Context(), e.env, Peticion{Borrar: []Categoria{Preferencias, Confianza, Credenciales, Caches, Registros}, Confirmado: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"preferencias.db", "actualizacion.json", "ingenieria.db", "avisos.db", "trabajo", "motor-plantuml.json"} {
		if existe(filepath.Join(e.datos, f)) {
			t.Errorf("%s debía borrarse", f)
		}
	}
	if existe(filepath.Join(e.registros, "diagramas.log")) {
		t.Error("los registros debían borrarse")
	}
	h := filepath.Join(e.datos, "historial.db")
	if contar(t, h, `SELECT COUNT(*) FROM confianza`) != 0 || contar(t, h, `SELECT COUNT(*) FROM punto`) != 3 || contar(t, h, `SELECT COUNT(*) FROM reciente`) != 1 {
		t.Error("solo debía borrarse la confianza")
	}
	if !existe(filepath.Join(e.datos, "conexiones.db")) {
		t.Error("las conexiones no se eligieron")
	}
	slices.Sort(e.olvidadas)
	if !slices.Equal(e.olvidadas, []string{"ref-copia", "ref-dos", "ref-uno"}) || inf.Credenciales != 3 {
		t.Errorf("credenciales olvidadas: %v (%d)", e.olvidadas, inf.Credenciales)
	}
	// Lo que nunca se borra.
	for _, f := range []string{filepath.Join(e.proyecto, "modelo.dbml"), filepath.Join(e.datos, "Politica", "estado.json")} {
		if !existe(f) {
			t.Errorf("%s no debía borrarse nunca", f)
		}
	}
}

func TestBorradoCompletoYConexiones(t *testing.T) {
	e := nuevo(t)
	destino := filepath.Join(e.raiz, "Documentos", "copia-borradores")
	_, err := Ejecutar(t.Context(), e.env, Peticion{Borrar: Todas, ExportarBorradores: destino, Confirmado: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"conexiones.db", "preferencias.db", "historial.db"} {
		if f == "historial.db" {
			h := filepath.Join(e.datos, f)
			if contar(t, h, `SELECT COUNT(*) FROM punto`)+contar(t, h, `SELECT COUNT(*) FROM reciente`)+contar(t, h, `SELECT COUNT(*) FROM confianza`) != 0 {
				t.Error("el historial debía quedar vacío")
			}
			continue
		}
		if existe(filepath.Join(e.datos, f)) {
			t.Errorf("%s debía borrarse", f)
		}
	}
	if !existe(filepath.Join(e.proyecto, "modelo.dbml")) || !existe(filepath.Join(e.datos, "Politica", "estado.json")) {
		t.Fatal("proyectos y política se conservan siempre")
	}
	// Las de conexiones y la de las copias cifradas (002 RF-083).
	if n := len(e.olvidadas); n != 3 || !slices.Contains(e.olvidadas, "ref-copia") {
		t.Fatalf("credenciales: %v", e.olvidadas)
	}
}

func TestRutasPeligrosasSeRechazan(t *testing.T) {
	e := nuevo(t)
	for nombre, env := range map[string]Entorno{
		"datos con otro nombre":          {Datos: filepath.Join(e.raiz, "Documentos"), Registros: e.registros},
		"datos relativos":                {Datos: "Diagramas", Registros: e.registros},
		"registros fuera":                {Datos: e.datos, Registros: filepath.Join(e.raiz, "Documentos")},
		"datos es la raíz de una unidad": {Datos: filepath.VolumeName(e.raiz) + `\`, Registros: e.registros},
	} {
		if _, err := Ejecutar(t.Context(), env, Peticion{Borrar: Todas, Confirmado: true, SinExportar: true}); !validation.Es(err, CodigoRuta) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if !existe(filepath.Join(e.proyecto, "modelo.dbml")) {
		t.Fatal("no debía tocarse nada")
	}
}
