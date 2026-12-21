package services

import (
	"context"
	"sync"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/validation"
)

// 002 y 007 (H-1): `.seq` es el tipo de documento `diagrams`, la sintaxis de
// secuencias propia de Diagramas. Se crea, se abre por extensión, se dibuja
// como secuencias y se convierte en ambos sentidos.

const fuenteDiagrams = "sequenceDiagram\n  participant A\n  participant B\n  A->>B: hola\n"

func docDiagrams(t *testing.T, e *entorno002, texto string) DocumentoDTO {
	t.Helper()
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "diagrams"})
	if err != nil {
		t.Fatalf("Nuevo diagrams: %v", err)
	}
	reemplazarTodo(t, e, doc, texto, "gd")
	doc.Revision++
	doc.Texto = texto
	return doc
}

func TestTipoDiagramsPorExtensionYLenguaje(t *testing.T) {
	for ruta, quiero := range map[string]string{"a.seq": "diagrams", "A.SEQ": "diagrams", "a.puml": "plantuml", "a.mmd": "mermaid", "a.txt": ""} {
		if got := tipoPorExtension(ruta); got != quiero {
			t.Errorf("tipoPorExtension(%q) = %q, quiero %q", ruta, got, quiero)
		}
	}
	if got := lenguajeDeTipo("diagrams"); got != diagrams.LenguajeSecuencias {
		t.Errorf("lenguajeDeTipo(diagrams) = %q", got)
	}
	if !documents.TiposAdmitidos["diagrams"] {
		t.Error("002 no admite el tipo diagrams")
	}
}

func TestConversionDesdeYHaciaDiagrams(t *testing.T) {
	e := nuevo002(t)
	// plantuml → diagrams: antes devolvía DOC-TIPO-NO-ADMITIDO.
	origen := docPlantUML(t, e, "@startuml\nA -> B : hola\n@enduml\n")
	nuevo, err := e.c.Conversion.Crear(CrearConversionDTO{DocumentoID: origen.ID, Revision: revision(origen.Revision), Destino: "diagrams"})
	if err != nil {
		t.Fatalf("plantuml → diagrams: %v", err)
	}
	if nuevo.Tipo != "diagrams" || nuevo.Texto == "" || nuevo.ID == origen.ID {
		t.Fatalf("documento nuevo %+v", nuevo)
	}
	// diagrams → mermaid y diagrams → plantuml.
	doc := docDiagrams(t, e, fuenteDiagrams)
	for destino, tipo := range map[string]string{"mermaid": "mermaid", "plantuml": "plantuml"} {
		inf, err := e.c.Conversion.Previsualizar(ConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: destino})
		if err != nil || inf.Origen != "diagrams" || inf.Destino != destino {
			t.Fatalf("diagrams → %s: %+v %v", destino, inf, err)
		}
		creado, err := e.c.Conversion.Crear(CrearConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: destino, Huella: inf.Huella})
		if err != nil || creado.Tipo != tipo {
			t.Fatalf("crear diagrams → %s: %+v %v", destino, creado, err)
		}
	}
	// La misma sintaxis sigue rechazada, y la fuente no cambia.
	if _, err := e.c.Conversion.Previsualizar(ConversionDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Destino: "diagrams"}); !validation.Es(err, "SEQ-DESTINO-NO-VALIDO") {
		t.Fatalf("misma sintaxis: %v", err)
	}
	if texto, _ := e.n.docs.Texto(doc.ID); texto != fuenteDiagrams {
		t.Fatalf("la fuente cambió: %q", texto)
	}
}

// motorSintaxis anota la sintaxis que llega en cada solicitud de secuencias.
type motorSintaxis struct {
	mu     sync.Mutex
	vistas []string
}

func (*motorSintaxis) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "sintaxis", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeSecuencias}}
}

func (m *motorSintaxis) Renderizar(_ context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	m.mu.Lock()
	m.vistas = append(m.vistas, s.Sintaxis)
	m.mu.Unlock()
	return diagrams.ResultadoEscena{Escena: &diagrams.Escena{Estado: diagrams.Vigente}}, nil
}

// 007 H-1: el servicio de renderizado transmite la sintaxis que fija el tipo del documento.
func TestRenderizadoTransmiteLaSintaxisDelTipo(t *testing.T) {
	m := &motorSintaxis{}
	e := nuevo002(t, m)
	for tipo, quiero := range map[string]string{"plantuml": "plantuml", "diagrams": "diagrams"} {
		doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: tipo})
		if err != nil {
			t.Fatal(err)
		}
		reemplazarTodo(t, e, doc, "A -> B : hola\n", "g"+tipo)
		op, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(1), Lenguaje: "secuencias"})
		if err != nil {
			t.Fatal(err)
		}
		esperarEscena(t, e, op.OperacionID)
		m.mu.Lock()
		ultima := m.vistas[len(m.vistas)-1]
		m.mu.Unlock()
		if ultima != quiero {
			t.Errorf("tipo %s: el motor recibió la sintaxis %q, quiero %q", tipo, ultima, quiero)
		}
	}
}
