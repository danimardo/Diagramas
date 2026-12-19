package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

var analizadorCompartido struct {
	once sync.Once
	an   *dbml.Analizador
	err  error
}

// analizadorDBML lanza un anfitrión JS con el Node del PATH y el paquete DBML
// generado. DIAGRAMAS_PRUEBAS_SIN_NODE=1 salta a propósito, como en
// internal/engines/js.
func analizadorDBML(t *testing.T) *dbml.Analizador {
	t.Helper()
	if os.Getenv("DIAGRAMAS_PRUEBAS_SIN_NODE") == "1" {
		t.Skip("saltada a propósito: DIAGRAMAS_PRUEBAS_SIN_NODE=1")
	}
	analizadorCompartido.once.Do(func() {
		node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
		if err != nil {
			analizadorCompartido.err = err
			return
		}
		// El anfitrión vive lo que el proceso de prueba: se cierra al salir.
		analizadorCompartido.an, analizadorCompartido.err = dbml.NuevoAnalizador(js.Nuevo(js.Opciones{Node: node}))
	})
	if analizadorCompartido.err != nil {
		t.Fatalf("analizador DBML: %v (¿Node en el PATH y `wails3 task motores:js`?)", analizadorCompartido.err)
	}
	return analizadorCompartido.an
}

func corpusDBML(t *testing.T, nombre string) string {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "tests", "corpus", "dbml", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(d)
}

// documentoDBML crea un documento con la fuente en la revisión 1 y el
// servicio de modelo sobre el mismo núcleo.
func documentoDBML(t *testing.T, fuente string) (*ModeloService, DocumentoDTO) {
	t.Helper()
	e := nuevo002(t)
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, fuente, "g")
	doc.Revision, doc.Texto = 1, fuente
	return NuevoModelo(&Dependencias{Nucleo: e.n, ModeloDBML: analizadorDBML(t)}), doc
}

func TestModeloSugerencias(t *testing.T) {
	s, doc := documentoDBML(t, corpusDBML(t, "sugerencias.dbml"))
	got, err := s.Sugerencias(DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(1)})
	if err != nil {
		t.Fatal(err)
	}
	var cols []string
	for _, x := range got {
		if x.Estado != "propuesta" || x.Destino.Tabla != "tabla:public.clientes" || x.Motivo == "" {
			t.Fatalf("sugerencia = %+v", x)
		}
		cols = append(cols, x.Origen.Columnas[0])
	}
	if !slices.Equal(cols, []string{"clientes_id", "id_clientes"}) {
		t.Fatalf("columnas = %v", cols)
	}
}

func TestModeloRechazos(t *testing.T) {
	s, doc := documentoDBML(t, corpusDBML(t, "sugerencias.dbml"))
	if _, err := s.Sugerencias(DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(0)}); !validation.Es(err, documents.CodigoRevisionObsoleta) {
		t.Fatalf("revisión obsoleta: %v", err)
	}
	if _, err := s.Sugerencias(DocumentoRevisionDTO{DocumentoID: doc.ID}); !validation.Es(err, documents.CodigoRevisionObsoleta) {
		t.Fatalf("sin revisión: %v", err)
	}
	if _, err := s.DecidirSugerencia(DecisionSugerenciaDTO{DocumentoID: doc.ID, ID: "sugerencia:no-existe", Decision: "aceptar"}); !validation.Es(err, CodigoSugerenciaDesconocida) {
		t.Fatalf("desconocida: %v", err)
	}
	sin := NuevoModelo(&Dependencias{Nucleo: s.n})
	if _, err := sin.Sugerencias(DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(1)}); !validation.Es(err, diagrams.CodigoLenguajeNoAdmitido) {
		t.Fatalf("sin analizador: %v", err)
	}
	var x ExploracionDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"d","revision":1,"origen":"t","profundidad":1,"direccion":"ambas","fuente":"x"}`), &x); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
}

// CA-055: aceptar convierte la sugerencia en relación lógica; ya no se
// propone y la exploración la recorre como lógica. Ninguna clave foránea
// cambia la fuente.
func TestModeloDecidirYExplorar(t *testing.T) {
	s, doc := documentoDBML(t, corpusDBML(t, "sugerencias.dbml"))
	ref := DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(1)}
	sug, err := s.Sugerencias(ref)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.DecidirSugerencia(DecisionSugerenciaDTO{DocumentoID: doc.ID, ID: sug[0].ID, Decision: "borrar"}); !validation.Es(err, relations.CodigoDecisionNoValida) {
		t.Fatalf("decisión no válida: %v", err)
	}
	d, err := s.DecidirSugerencia(DecisionSugerenciaDTO{DocumentoID: doc.ID, ID: sug[0].ID, Decision: "aceptar"})
	if err != nil || d.Estado != "aceptada" {
		t.Fatalf("aceptar: %+v %v", d, err)
	}
	if _, err = s.DecidirSugerencia(DecisionSugerenciaDTO{DocumentoID: doc.ID, ID: sug[1].ID, Decision: "rechazar"}); err != nil {
		t.Fatal(err)
	}
	sug2, err := s.Sugerencias(ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(sug2) != 1 || sug2[0].ID != sug[1].ID || sug2[0].Estado != "rechazada" {
		t.Fatalf("tras decidir = %+v", sug2)
	}
	x := ExploracionDTO{DocumentoID: doc.ID, Revision: revision(1), Origen: "tabla:public.pedidos", Profundidad: 1, Direccion: "ascendente"}
	p, err := s.Explorar(x)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Tablas) != 2 || p.Tablas[1].ID != "tabla:public.clientes" || p.Tablas[1].Nivel != 1 || len(p.Relaciones) != 1 {
		t.Fatalf("exploración = %+v", p)
	}
	x.Tipos = []string{"fisica"}
	if p, err = s.Explorar(x); err != nil || len(p.Tablas) != 1 {
		t.Fatalf("solo físicas = %+v %v", p, err)
	}
	x.Profundidad = relations.MaxProfundidad + 1
	if _, err = s.Explorar(x); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("tope: %v", err)
	}
}

// Una fuente que no compila no tiene sugerencias ni se puede explorar.
func TestModeloFuenteInvalida(t *testing.T) {
	s, doc := documentoDBML(t, corpusDBML(t, filepath.Join("invalidos", "llave-sin-cerrar.dbml")))
	got, err := s.Sugerencias(DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(1)})
	if err != nil || len(got) != 0 {
		t.Fatalf("sugerencias = %+v %v", got, err)
	}
	if _, err := s.Explorar(ExploracionDTO{DocumentoID: doc.ID, Revision: revision(1), Origen: "tabla:public.clientes", Profundidad: 1, Direccion: "ambas"}); !validation.Es(err, relations.CodigoOrigenDesconocido) {
		t.Fatalf("explorar: %v", err)
	}
}
