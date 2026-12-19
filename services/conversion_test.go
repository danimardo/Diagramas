package services

import (
	"encoding/json"
	"testing"

	"diagramas/internal/documents"
	"diagramas/internal/validation"
)

// 007 T016 y T022: Previsualizar devuelve el informe; Crear escribe un
// documento nuevo solo con la huella aceptada y nunca toca la fuente.

const fuentePlantUML = "@startuml\nparticipant A\nparticipant B\n== Inicio ==\nA -> B : hola\n@enduml\n"

func docPlantUML(t *testing.T, e *entorno002, texto string) DocumentoDTO {
	t.Helper()
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "plantuml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, texto, "g")
	doc.Revision++
	doc.Texto = texto
	return doc
}

func TestConversionPrevisualizarYCrearConHuella(t *testing.T) {
	e := nuevo002(t)
	doc := docPlantUML(t, e, fuentePlantUML)
	inf, err := e.c.Conversion.Previsualizar(ConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "mermaid"})
	if err != nil {
		t.Fatal(err)
	}
	if inf.Origen != "plantuml" || inf.Destino != "mermaid" || len(inf.Avisos) != 1 || inf.Avisos[0].Construccion != "divisores-retardos" ||
		inf.Avisos[0].LineaOrigen != 4 || inf.Avisos[0].Estado != "perdida" || inf.Avisos[0].Efecto == "" || inf.Huella == "" || inf.TextoResultado == "" {
		t.Fatalf("informe %+v", inf)
	}
	// Sin la huella aceptada: rechazo y nada creado.
	abiertos := len(e.n.docs.Abiertos())
	_, err = e.c.Conversion.Crear(CrearConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "mermaid"})
	if !validation.Es(err, "CNV-PERDIDAS-SIN-CONFIRMAR") || len(e.n.docs.Abiertos()) != abiertos {
		t.Fatalf("sin huella: %v", err)
	}
	nuevo, err := e.c.Conversion.Crear(CrearConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "mermaid", Huella: inf.Huella})
	if err != nil {
		t.Fatal(err)
	}
	if nuevo.ID == doc.ID || nuevo.Tipo != "mermaid" || nuevo.Texto != inf.TextoResultado {
		t.Fatalf("documento nuevo %+v", nuevo)
	}
	// La fuente queda idéntica byte a byte (CA-108).
	texto, rev := e.n.docs.Texto(doc.ID)
	if texto != fuentePlantUML || rev != doc.Revision {
		t.Fatalf("la fuente cambió: %q rev %d", texto, rev)
	}
}

func TestConversionSinAvisosNoPideHuella(t *testing.T) {
	e := nuevo002(t)
	doc := docPlantUML(t, e, "@startuml\nA -> B : hola\n@enduml\n")
	nuevo, err := e.c.Conversion.Crear(CrearConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "mermaid"})
	if err != nil || nuevo.Tipo != "mermaid" {
		t.Fatalf("%+v %v", nuevo, err)
	}
}

func TestConversionErrores(t *testing.T) {
	e := nuevo002(t)
	doc := docPlantUML(t, e, fuentePlantUML)
	casos := []struct {
		dto    ConversionDTO
		codigo string
	}{
		{ConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision - 1), Destino: "mermaid"}, documents.CodigoRevisionObsoleta},
		{ConversionDTO{DocumentoID: doc.ID, Destino: "mermaid"}, documents.CodigoRevisionObsoleta},
		{ConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "plantuml"}, "SEQ-DESTINO-NO-VALIDO"},
		{ConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "svg"}, "SEQ-DESTINO-NO-VALIDO"},
		{ConversionDTO{DocumentoID: "nadie", Revision: revision(0), Destino: "mermaid"}, documents.CodigoNoEncontrado},
	}
	for _, c := range casos {
		if _, err := e.c.Conversion.Previsualizar(c.dto); !validation.Es(err, c.codigo) {
			t.Errorf("%+v: %v, quiero %s", c.dto, err, c.codigo)
		}
	}
	malo := docPlantUML(t, e, "@startuml\n!include C:/x\nA -> B\n@enduml\n")
	if _, err := e.c.Conversion.Previsualizar(ConversionDTO{DocumentoID: malo.ID, Revision: revision(malo.Revision), Destino: "mermaid"}); !validation.Es(err, "SEQ-ORIGEN-CON-ERRORES") {
		t.Fatalf("origen con errores: %v", err)
	}
	dbml, _ := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if _, err := e.c.Conversion.Previsualizar(ConversionDTO{DocumentoID: dbml.ID, Revision: revision(0), Destino: "mermaid"}); !validation.Es(err, "SEQ-ORIGEN-NO-SECUENCIA") {
		t.Fatalf("dbml: %v", err)
	}
	// Recuperación: tras corregir la fuente, la conversión funciona.
	reemplazarTodo(t, e, malo, "@startuml\nA -> B\n@enduml\n", "g3")
	if _, err := e.c.Conversion.Previsualizar(ConversionDTO{DocumentoID: malo.ID, Revision: revision(malo.Revision + 1), Destino: "mermaid"}); err != nil {
		t.Fatalf("tras corregir: %v", err)
	}
	var x ConversionDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"a","revision":1,"destino":"mermaid","otro":1}`), &x); err == nil {
		t.Fatal("campo desconocido aceptado")
	}
}
