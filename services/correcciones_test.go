package services

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"diagramas/internal/corrections"
	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// motorDelimitador diagnostica un DBML al que le falta la llave de cierre y
// una tabla sin clave (dos columnas candidatas, ambigua).
type motorDelimitador struct{}

func (motorDelimitador) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "delim", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

func (motorDelimitador) Renderizar(_ context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	var ds []diagrams.Diagnostico
	n := len([]rune(s.Fuente))
	if !strings.HasSuffix(strings.TrimSpace(s.Fuente), "}") {
		ds = append(ds, diagrams.Diagnostico{Codigo: "DBML-DELIMITADOR", Gravedad: diagrams.Error, Clase: diagrams.Sintaxis, Rango: &diagrams.Rango{Desde: n, Hasta: n}, DocumentoID: s.DocumentoID})
	}
	if strings.Contains(s.Fuente, "sinclave") {
		ds = append(ds, diagrams.Diagnostico{Codigo: "DBML-SIN-CLAVE", Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica, Rango: &diagrams.Rango{Desde: 0, Hasta: 5}, DocumentoID: s.DocumentoID})
	}
	return diagrams.ResultadoEscena{Diagnosticos: ds}, nil
}

// lenguajeDelimitador completa la llave; para la clave primaria ofrece dos
// opciones, así que no debe llegar a la interfaz.
type lenguajeDelimitador struct{}

func (lenguajeDelimitador) Simbolos(languages.Fuente) []languages.Simbolo { return nil }
func (lenguajeDelimitador) Reglas() []languages.ReglaCalidad {
	return []languages.ReglaCalidad{
		{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", GravedadPorDefecto: diagrams.Advertencia, Desactivable: true},
		{Lenguaje: "dbml", Codigo: "DBML-DELIMITADOR", GravedadPorDefecto: diagrams.Error, Desactivable: false},
	}
}
func (lenguajeDelimitador) Correcciones(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
	var out []languages.Correccion
	fin := len([]rune(f.Texto))
	for _, d := range ds {
		switch d.Codigo {
		case "DBML-DELIMITADOR":
			out = append(out, languages.Correccion{ID: "cierre", DiagnosticoCodigo: d.Codigo, DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
				Cambios: []languages.Cambio{{Desde: fin, Hasta: fin, Texto: "}"}}})
		case "DBML-SIN-CLAVE":
			for _, id := range []string{"pk-a", "pk-b"} {
				out = append(out, languages.Correccion{ID: id, DiagnosticoCodigo: d.Codigo, DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
					Cambios: []languages.Cambio{{Desde: 5, Hasta: 5, Texto: " [pk " + id + "]"}}})
			}
		}
	}
	return out
}

func entornoCorrecciones(t *testing.T) (*entorno002, *CorreccionesService, DocumentoDTO, *ReglasService) {
	t.Helper()
	e := nuevo002(t, motorDelimitador{})
	reg := languages.NuevoRegistro()
	if err := reg.Registrar(diagrams.LenguajeDBML, lenguajeDelimitador{}); err != nil {
		t.Fatal(err)
	}
	d := &Dependencias{Nucleo: e.n, Lenguajes: reg}
	s := NuevoCorrecciones(d)
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	return e, s, doc, NuevoReglas(d)
}

// T020 · RF-051: se propone solo lo inequívoco, con su diferencia.
func TestCorreccionesProponeLaUnica(t *testing.T) {
	e, s, doc, _ := entornoCorrecciones(t)
	rev := reemplazarTodo(t, e, doc, "Table sinclave {\n  id int\n", "g")
	cs, err := s.Proponer(ProponerDTO{DocumentoID: doc.ID, Revision: rev.Revision})
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].ID != "cierre" || cs[0].RevisionBase != rev.Revision || cs[0].DiagnosticoCodigo != "DBML-DELIMITADOR" {
		t.Fatalf("solo el delimitador es inequívoco; la clave primaria no se inventa (CA-051): %+v", cs)
	}
	if d := cs[0].Diferencias; len(d) != 1 || d[0].Antes != "" || d[0].Despues != "}" {
		t.Fatalf("diferencia: %+v", d)
	}
	// Filtrar por código de diagnóstico.
	if cs, err = s.Proponer(ProponerDTO{DocumentoID: doc.ID, Revision: rev.Revision, Codigos: []string{"DBML-SIN-CLAVE"}}); err != nil || len(cs) != 0 {
		t.Fatalf("filtro por código: %+v %v", cs, err)
	}
}

// Aplicar es un solo paso de deshacer; Ctrl+Z lo revierte entero (CA-051).
func TestCorreccionesAplicaYSeDeshaceEnUnPaso(t *testing.T) {
	e, s, doc, _ := entornoCorrecciones(t)
	rev := reemplazarTodo(t, e, doc, "Table a {\n  id int\n", "g")
	r, err := s.Aplicar(AplicarCorreccionesDTO{DocumentoID: doc.ID, Revision: rev.Revision, Correcciones: []string{"cierre"}})
	if err != nil {
		t.Fatal(err)
	}
	if texto, vigente := e.n.docs.Texto(doc.ID); r.Revision != rev.Revision+1 || vigente != r.Revision || texto != "Table a {\n  id int\n}" {
		t.Fatalf("texto %q revisión %d", texto, r.Revision)
	}
	if _, err = e.c.Documentos.Deshacer(RefDocumentoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatal(err)
	}
	if texto, _ := e.n.docs.Texto(doc.ID); texto != "Table a {\n  id int\n" {
		t.Fatalf("un solo Ctrl+Z debe devolver el texto previo: %q", texto)
	}
}

// Fallo y recuperación: revisión caducada, corrección inexistente y nada aplicado.
func TestCorreccionesCaducanYNoAplicanNada(t *testing.T) {
	e, s, doc, _ := entornoCorrecciones(t)
	rev := reemplazarTodo(t, e, doc, "Table a {\n", "g")
	cuerpo := AplicarCorreccionesDTO{DocumentoID: doc.ID, Revision: rev.Revision, Correcciones: []string{"cierre"}}
	nueva := reemplazarTodo(t, e, DocumentoDTO{ID: doc.ID, Revision: rev.Revision, Texto: "Table a {\n"}, "Table b {\n", "g2")
	if _, err := s.Aplicar(cuerpo); !validation.Es(err, documents.CodigoRevisionObsoleta) {
		t.Fatalf("revisión caducada: %v", err)
	}
	if _, err := s.Proponer(ProponerDTO{DocumentoID: doc.ID, Revision: rev.Revision}); !validation.Es(err, documents.CodigoRevisionObsoleta) {
		t.Fatalf("proponer sobre revisión caducada: %v", err)
	}
	if _, err := s.Aplicar(AplicarCorreccionesDTO{DocumentoID: doc.ID, Revision: nueva.Revision, Correcciones: []string{"pk-a"}}); !validation.Es(err, corrections.CodigoYaNoAplicable) {
		t.Fatalf("corrección que no se propone: %v", err)
	}
	if texto, _ := e.n.docs.Texto(doc.ID); texto != "Table b {\n" {
		t.Fatalf("un fallo no cambia el texto: %q", texto)
	}
	// Recuperación: con la revisión vigente se propone y se aplica.
	if _, err := s.Aplicar(AplicarCorreccionesDTO{DocumentoID: doc.ID, Revision: nueva.Revision, Correcciones: []string{"cierre"}}); err != nil {
		t.Fatal(err)
	}
}

func TestCorreccionesRechazosDeEntrada(t *testing.T) {
	e, s, doc, _ := entornoCorrecciones(t)
	rev := reemplazarTodo(t, e, doc, "Table a {\n", "g")
	if _, err := s.Proponer(ProponerDTO{DocumentoID: "7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44", Revision: 0}); !validation.Es(err, documents.CodigoNoEncontrado) {
		t.Fatalf("documento desconocido: %v", err)
	}
	if _, err := s.Proponer(ProponerDTO{DocumentoID: doc.ID, Revision: rev.Revision, Codigos: make([]string, 65)}); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("tope de códigos: %v", err)
	}
	var x AplicarCorreccionesDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"x","revision":1,"correcciones":["a"],"texto":"y"}`), &x); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	if _, err := s.Aplicar(AplicarCorreccionesDTO{DocumentoID: doc.ID, Revision: rev.Revision}); !validation.Es(err, corrections.CodigoYaNoAplicable) {
		t.Fatalf("sin selección: %v", err)
	}
}

// Una regla desactivada no genera correcciones: sus diagnósticos ya no existen para la persona.
func TestCorreccionesIgnoranReglasDesactivadas(t *testing.T) {
	e, s, doc, reglas := entornoCorrecciones(t)
	rev := reemplazarTodo(t, e, doc, "Table sinclave {}\n", "g")
	if _, err := reglas.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-DELIMITADOR", Activa: false}); !validation.Es(err, CodigoReglaNoDesactivable) {
		t.Fatalf("regla no desactivable: %v", err)
	}
	if _, err := reglas.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", Activa: false}); err != nil {
		t.Fatal(err)
	}
	cs, err := s.Proponer(ProponerDTO{DocumentoID: doc.ID, Revision: rev.Revision})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cs {
		if c.DiagnosticoCodigo == "DBML-SIN-CLAVE" {
			t.Fatalf("regla desactivada: %+v", c)
		}
	}
}
