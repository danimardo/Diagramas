package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/importar"
	"diagramas/internal/validation"
)

// 011 T021: la propuesta no crea nada hasta confirmar; ExportarDDL y
// ExportarDrawio escriben en temporal y renombran.

func corpusIntercambio(t *testing.T, partes ...string) string {
	t.Helper()
	r, err := filepath.Abs(filepath.Join(append([]string{"..", "tests", "corpus", "intercambio"}, partes...)...))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func servicioImportacion(t *testing.T, e *entorno002) *ImportacionService {
	t.Helper()
	return NuevoImportacion(&Dependencias{Nucleo: e.n, ModeloDBML: analizadorDBML(t)})
}

func TestImportacionPropuestaSinEfectosYConfirmar(t *testing.T) {
	e := nuevo002(t)
	s := servicioImportacion(t, e)
	abiertos := len(e.n.docs.Abiertos())
	p, err := s.Analizar(AnalizarImportacionDTO{Ruta: corpusIntercambio(t, "sql", "sqlite.sql")})
	if err != nil {
		t.Fatal(err)
	}
	if p.Origen != "sql" || p.Dialecto != "sqlite" || p.PropuestaID == "" || len(p.Objetos) == 0 || len(p.SentenciasNoInterpretadas) == 0 {
		t.Fatalf("propuesta %+v", p)
	}
	if len(e.n.docs.Abiertos()) != abiertos {
		t.Fatal("Analizar creó documentos")
	}
	doc, err := s.Confirmar(ConfirmarImportacionDTO{PropuestaID: p.PropuestaID})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Tipo != "dbml" || !strings.Contains(doc.Texto, "Table clientes") || len(e.n.docs.Abiertos()) != abiertos+1 {
		t.Fatalf("documento %+v", doc)
	}
	// La propuesta se consume: confirmarla otra vez caduca.
	if _, err := s.Confirmar(ConfirmarImportacionDTO{PropuestaID: p.PropuestaID}); !validation.Es(err, CodigoPropuestaCaducada) {
		t.Errorf("segunda confirmación: %v", err)
	}
	// Errores sin efectos.
	casos := map[string]struct {
		dto    AnalizarImportacionDTO
		codigo string
	}{
		"ambiguo":   {AnalizarImportacionDTO{Ruta: escribirTemporal(t, "a.sql", "CREATE TABLE a (id int);")}, importar.CodigoDialectoAmbiguo},
		"hostil":    {AnalizarImportacionDTO{Ruta: corpusIntercambio(t, "drawio", "hostil-entidades.drawio")}, "IMP-XML-NO-VALIDO"},
		"relativa":  {AnalizarImportacionDTO{Ruta: "a.sql"}, CodigoImportacionRuta},
		"no existe": {AnalizarImportacionDTO{Ruta: filepath.Join(t.TempDir(), "nada.sql")}, CodigoImportacionRuta},
	}
	for nombre, c := range casos {
		if _, err := s.Analizar(c.dto); !validation.Es(err, c.codigo) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if len(e.n.docs.Abiertos()) != abiertos+1 {
		t.Error("un error creó documentos")
	}
	var dto AnalizarImportacionDTO
	if err := json.Unmarshal([]byte(`{"ruta":"x","extra":1}`), &dto); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Errorf("campo desconocido: %v", err)
	}
}

func escribirTemporal(t *testing.T, nombre, texto string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), nombre)
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestImportacionDrawioConSeleccion(t *testing.T) {
	e := nuevo002(t)
	s := servicioImportacion(t, e)
	p, err := s.Analizar(AnalizarImportacionDTO{Ruta: corpusIntercambio(t, "drawio", "comprimido.drawio")})
	if err != nil {
		t.Fatal(err)
	}
	var tabla string
	for _, o := range p.Objetos {
		if o.Tipo == "tabla" && tabla == "" {
			tabla = o.ID
		}
		if o.Tipo == "grafico" && o.Seleccionado {
			t.Errorf("gráfico preseleccionado: %+v", o)
		}
	}
	doc, err := s.Confirmar(ConfirmarImportacionDTO{PropuestaID: p.PropuestaID, Seleccion: []string{tabla}})
	if err != nil || strings.Count(doc.Texto, "Table ") != 1 {
		t.Fatalf("%+v %v", doc, err)
	}
	if _, err := s.Confirmar(ConfirmarImportacionDTO{PropuestaID: "otra"}); !validation.Es(err, CodigoPropuestaCaducada) {
		t.Errorf("propuesta desconocida: %v", err)
	}
}

func TestExportarDDLYDrawio(t *testing.T) {
	e := nuevo002(t)
	s := servicioImportacion(t, e)
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	fuente := "Table clientes {\n  id integer [pk]\n}\nTable pedidos {\n  id integer [pk]\n  cliente_id integer [ref: > clientes.id]\n}\n"
	reemplazarTodo(t, e, doc, fuente, "g")
	dir := t.TempDir()
	destino := filepath.Join(dir, "modelo.sql")
	if err = os.WriteFile(destino, []byte("previo"), 0o600); err != nil {
		t.Fatal(err)
	}
	avisos, err := s.ExportarDDL(ExportarDDLDTO{DocumentoID: doc.ID, Dialecto: "sqlite", Ruta: destino})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(destino)
	if !strings.Contains(string(b), "CREATE TABLE") || !strings.Contains(string(b), "REFERENCES") {
		t.Errorf("DDL:\n%s", b)
	}
	_ = avisos
	// Un dialecto aún sin emisor conserva el destino anterior.
	if _, err := s.ExportarDDL(ExportarDDLDTO{DocumentoID: doc.ID, Dialecto: "postgres", Ruta: destino}); !validation.Es(err, ddl.CodigoDialectoNoAdmitido) {
		t.Errorf("postgres: %v", err)
	}
	if b2, _ := os.ReadFile(destino); string(b2) != string(b) {
		t.Error("el fallo cambió el destino")
	}
	// Draw.io necesita la escena vigente del documento.
	if _, err := s.ExportarDrawio(ExportarDrawioDTO{DocumentoID: doc.ID, Ruta: filepath.Join(dir, "m.drawio")}); !validation.Es(err, CodigoEscenaNoDisponible) {
		t.Errorf("sin escena: %v", err)
	}
	entradas, _ := os.ReadDir(dir)
	for _, x := range entradas {
		if strings.HasSuffix(x.Name(), ".tmp") {
			t.Errorf("temporal abandonado: %s", x.Name())
		}
	}
	if _, err := s.ExportarDDL(ExportarDDLDTO{DocumentoID: doc.ID, Dialecto: "sqlite", Ruta: "relativa.sql"}); !validation.Es(err, CodigoImportacionRuta) {
		t.Errorf("ruta relativa: %v", err)
	}
}

func TestExportarDrawioConEscena(t *testing.T) {
	e := nuevo002(t, motorServicio{})
	s := servicioImportacion(t, e)
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, "Table a {}", "g")
	op, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(1), Lenguaje: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	esperarEscena(t, e, op.OperacionID)
	ruta := filepath.Join(t.TempDir(), "m.drawio")
	perdidas, err := s.ExportarDrawio(ExportarDrawioDTO{DocumentoID: doc.ID, Ruta: ruta})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(ruta)
	if !strings.Contains(string(b), "<mxfile") || len(perdidas) == 0 {
		t.Errorf("drawio %q, pérdidas %v", b, perdidas)
	}
}
