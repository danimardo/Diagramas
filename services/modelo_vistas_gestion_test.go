package services

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/documents"
	"diagramas/internal/models"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// 014 T023 (RF-061c, CA-061g y CA-061h): renombrar y borrar vistas guardadas.
// Prueba primero (TST-002).

// dosVistas guarda dos vistas del mismo documento.
func dosVistas(t *testing.T) (*escenarioVistas, string, string) {
	t.Helper()
	s := abrirVistas(t, modeloVistas)
	a, err := s.m.GuardarVista(vistaBase(s, "estatica"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.m.GuardarVista(vistaBase(s, "dinamica"))
	if err != nil {
		t.Fatal(err)
	}
	return s, a.VistaID, b.VistaID
}

func (s *escenarioVistas) leer(t *testing.T, partes ...string) []byte {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(append([]string{s.carpeta}, partes...)...))
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func (s *escenarioVistas) nombres(t *testing.T) map[string]string {
	t.Helper()
	lista, err := s.m.VistasGuardadas(DocumentoVistasDTO{DocumentoID: s.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, v := range lista {
		out[v.ID] = v.Nombre
	}
	return out
}

func TestModeloVistaRenombrarSoloCambiaElNombre(t *testing.T) {
	s, a, b := dosVistas(t)
	// Un campo desconocido de la vista se conserva (VAL-002).
	ruta := filepath.Join(s.carpeta, "vistas", a+".json")
	conExtra := bytes.Replace(s.leer(t, "vistas", a+".json"), []byte("{"), []byte("{\n  \"futuro\": 7,"), 1)
	if err := os.WriteFile(ruta, conExtra, 0o600); err != nil {
		t.Fatal(err)
	}
	otra, manifiesto, fuente := s.leer(t, "vistas", b+".json"), s.leer(t, "manifest.json"), s.leer(t, "modelos", "ventas.dbml")

	if err := s.m.RenombrarVista(RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: "  Facturación  "}); err != nil {
		t.Fatal(err)
	}
	v, err := models.LeerVista(s.leer(t, "vistas", a+".json"))
	if err != nil || v.Nombre != "Facturación" || v.ID != a || v.Modalidad != models.Estatica || len(v.Tablas) != 2 || v.Distribucion["tabla:public.pedidos"].X != 10 {
		t.Fatalf("renombrada: %+v %v", v, err)
	}
	if !bytes.Contains(s.leer(t, "vistas", a+".json"), []byte(`"futuro": 7`)) {
		t.Error("se perdió un campo desconocido")
	}
	if !bytes.Equal(otra, s.leer(t, "vistas", b+".json")) || !bytes.Equal(manifiesto, s.leer(t, "manifest.json")) || !bytes.Equal(fuente, s.leer(t, "modelos", "ventas.dbml")) {
		t.Error("renombrar no debe tocar otras vistas, el manifiesto ni la fuente")
	}
	// Como al crear, los nombres repetidos se admiten: cada vista tiene su identificador.
	if err := s.m.RenombrarVista(RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: b, Nombre: "Facturación"}); err != nil {
		t.Fatalf("repetido: %v", err)
	}
	if n := s.nombres(t); n[a] != "Facturación" || n[b] != "Facturación" {
		t.Fatalf("listado: %v", n)
	}
}

func TestModeloVistaRenombrarRechazaEntradasNoValidas(t *testing.T) {
	s, a, _ := dosVistas(t)
	antes := s.leer(t, "vistas", a+".json")
	casos := map[string]struct {
		x      RenombrarVistaDTO
		codigo []string
	}{
		"vacío":       {RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: "   "}, []string{CodigoVistaNombreVacio}},
		"largo":       {RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: strings.Repeat("ñ", 200)}, []string{models.CodigoVistaIlegible, models.CodigoTopeSuperado}},
		"desconocida": {RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: "00000000-0000-4000-8000-000000000000", Nombre: "x"}, []string{CodigoVistaDesconocida}},
		"otro doc":    {RenombrarVistaDTO{DocumentoID: "no-existe", VistaID: a, Nombre: "x"}, []string{CodigoVistaSinProyecto}},
	}
	for nombre, c := range casos {
		err := s.m.RenombrarVista(c.x)
		ok := false
		for _, k := range c.codigo {
			ok = ok || validation.Es(err, k)
		}
		if !ok {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if !bytes.Equal(antes, s.leer(t, "vistas", a+".json")) {
		t.Error("un rechazo no debe cambiar el archivo")
	}
	var x RenombrarVistaDTO
	if err := x.UnmarshalJSON([]byte(`{"documentoId":"d","vistaId":"v","nombre":"n","otro":1}`)); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Errorf("campo desconocido: %v", err)
	}
}

func TestModeloVistaBorrarNoTocaElModeloNiLasDemas(t *testing.T) {
	s, a, b := dosVistas(t)
	otra, fuente := s.leer(t, "vistas", b+".json"), s.leer(t, "modelos", "ventas.dbml")
	if err := s.m.BorrarVista(VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: a}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.carpeta, "vistas", a+".json")); !os.IsNotExist(err) {
		t.Errorf("el archivo sigue: %v", err)
	}
	man, err := projects.LeerManifiesto(s.leer(t, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	quedaB := false
	for _, v := range man.Vistas {
		if v.ID == a {
			t.Error("la vista borrada sigue en el manifiesto")
		}
		quedaB = quedaB || v.ID == b
	}
	if !quedaB || len(man.Vistas) != 2 { // la del proyecto de ejemplo y b
		t.Errorf("manifiesto: %+v", man.Vistas)
	}
	if !bytes.Equal(otra, s.leer(t, "vistas", b+".json")) || !bytes.Equal(fuente, s.leer(t, "modelos", "ventas.dbml")) {
		t.Error("borrar no debe tocar otras vistas ni la fuente")
	}
	if n := s.nombres(t); len(n) != 1 || n[b] == "" {
		t.Errorf("listado: %v", n)
	}
	if err := s.m.BorrarVista(VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: a}); !validation.Es(err, CodigoVistaDesconocida) {
		t.Errorf("segundo borrado: %v", err)
	}
	var x VistaExploradorDTO
	if err := x.UnmarshalJSON([]byte(`{"documentoId":"d","vistaId":"v","otro":1}`)); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Errorf("campo desconocido: %v", err)
	}
}

// Si no se puede escribir el manifiesto, la vista sigue entera; al recuperarse,
// el borrado funciona.
func TestModeloVistaBorrarSeRecuperaDeUnFalloDeEscritura(t *testing.T) {
	s, a, _ := dosVistas(t)
	antes := s.leer(t, "vistas", a+".json")
	man, guardado := filepath.Join(s.carpeta, "manifest.json"), filepath.Join(s.carpeta, "manifest.guardado")
	if err := os.Rename(man, guardado); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(man, "ocupado"), 0o750); err != nil {
		t.Fatal(err)
	}
	ref := VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: a}
	if err := s.m.BorrarVista(ref); err == nil {
		t.Fatal("debía fallar")
	}
	if !bytes.Equal(antes, s.leer(t, "vistas", a+".json")) || s.nombres(t)[a] == "" {
		t.Fatal("el fallo no debe perder la vista")
	}
	if err := os.RemoveAll(man); err != nil { // carpeta creada por la prueba
		t.Fatal(err)
	}
	if err := os.Rename(guardado, man); err != nil {
		t.Fatal(err)
	}
	if err := s.m.BorrarVista(ref); err != nil {
		t.Fatalf("reintento: %v", err)
	}
}

// Sin abrir el documento, el explorador puede renombrar y borrar.
func TestModeloVistaGestionConElDocumentoCerrado(t *testing.T) {
	s, a, b := dosVistas(t)
	if _, err := s.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{s.doc.ID}, Decision: "guardar"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.n.docs.Instantanea(s.doc.ID); err == nil {
		t.Fatal("la prueba necesita el documento cerrado")
	}
	if err := s.m.RenombrarVista(RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: "Cerrado"}); err != nil {
		t.Fatal(err)
	}
	if err := s.m.BorrarVista(VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: b}); err != nil {
		t.Fatal(err)
	}
	if n := s.nombres(t); len(n) != 1 || n[a] != "Cerrado" {
		t.Fatalf("listado: %v", n)
	}
}

// Solo lectura y modo restringido rechazan ambas acciones sin tocar nada.
func TestModeloVistaGestionRespetaSoloLecturaYModoRestringido(t *testing.T) {
	s, a, _ := dosVistas(t)
	antes, man := s.leer(t, "vistas", a+".json"), s.leer(t, "manifest.json")
	rechaza := func(t *testing.T, codigo string) {
		t.Helper()
		if err := s.m.RenombrarVista(RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: "x"}); !validation.Es(err, codigo) {
			t.Errorf("renombrar: %v", err)
		}
		if err := s.m.BorrarVista(VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: a}); !validation.Es(err, codigo) {
			t.Errorf("borrar: %v", err)
		}
		if !bytes.Equal(antes, s.leer(t, "vistas", a+".json")) || !bytes.Equal(man, s.leer(t, "manifest.json")) {
			t.Error("un rechazo no debe cambiar archivos")
		}
	}
	p := s.n.proyectoDe(s.doc.ID)
	p.copia = true
	t.Run("copia duplicada, documento abierto", func(t *testing.T) { rechaza(t, documents.CodigoSoloLectura) })
	if _, err := s.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{s.doc.ID}, Decision: "guardar"}); err != nil {
		t.Fatal(err)
	}
	t.Run("copia duplicada, documento cerrado", func(t *testing.T) { rechaza(t, documents.CodigoSoloLectura) })
	p.copia, p.soloLectura = false, true
	t.Run("formato posterior", func(t *testing.T) { rechaza(t, documents.CodigoSoloLectura) })
	p.soloLectura = false
	g := policy.NuevaGuarda("1.0.0")
	g.FijarMinima("1.1.0")
	s.n.FijarGuarda(g)
	t.Run("modo restringido", func(t *testing.T) { rechaza(t, policy.CodigoRestringido) })
}

// Un proyecto ajeno (sin escritura concedida) tampoco permite gestionar.
func TestModeloVistaGestionEnProyectoAjeno(t *testing.T) {
	e := nuevo002(t)
	e.abrirVentas(t, false)
	m := NuevoModelo(&Dependencias{Nucleo: e.n})
	err := m.BorrarVista(VistaExploradorDTO{DocumentoID: idVentas, VistaID: "00000000-0000-4000-8000-000000000000"})
	if !validation.Es(err, documents.CodigoSoloLectura) {
		t.Fatalf("ajeno: %v", err)
	}
}

// El contrato de VistasGuardadas dice que sirve también para un documento sin
// abrir: el explorador lista, renombra y borra sin abrir la fuente.
func TestModeloVistasGuardadasDeUnDocumentoNuncaAbierto(t *testing.T) {
	s, a, b := dosVistas(t)
	e := s.entorno002
	if _, err := s.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{s.doc.ID}, Decision: "guardar"}); err != nil {
		t.Fatal(err)
	}
	if e.n.proyectoDe(s.doc.ID) != nil {
		t.Fatal("la prueba necesita el documento sin registrar como abierto")
	}
	if n := s.nombres(t); len(n) != 2 || n[a] == "" || n[b] == "" {
		t.Fatalf("listado: %v", n)
	}
}

// RF-061c con el lienzo en otra ventana (005 RF-017): renombrar y borrar avisan
// a las demás vistas de la interfaz; un rechazo no avisa.
func TestModeloVistaRenombrarYBorrarAvisan(t *testing.T) {
	s, a, _ := dosVistas(t)
	antes := s.em.cuenta(EventoVistaCambio)
	if err := s.m.RenombrarVista(RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: " "}); err == nil {
		t.Fatal("debía rechazarse")
	}
	if n := s.em.cuenta(EventoVistaCambio); n != antes {
		t.Fatalf("un rechazo no avisa: %d", n-antes)
	}
	if err := s.m.RenombrarVista(RenombrarVistaDTO{DocumentoID: s.doc.ID, VistaID: a, Nombre: "Otra"}); err != nil {
		t.Fatal(err)
	}
	if got := s.em.ultimo(EventoVistaCambio); got != (VistaCambioDTO{DocumentoID: s.doc.ID, VistaID: a}) {
		t.Errorf("renombrar: %+v", got)
	}
	if err := s.m.BorrarVista(VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: a}); err != nil {
		t.Fatal(err)
	}
	if got := s.em.ultimo(EventoVistaCambio); got != (VistaCambioDTO{DocumentoID: s.doc.ID, VistaID: a, Borrada: true}) {
		t.Errorf("borrar: %+v", got)
	}
	antes = s.em.cuenta(EventoVistaCambio)
	if err := s.m.BorrarVista(VistaExploradorDTO{DocumentoID: s.doc.ID, VistaID: a}); err == nil {
		t.Fatal("ya estaba borrada")
	}
	if n := s.em.cuenta(EventoVistaCambio); n != antes {
		t.Errorf("un borrado fallido no avisa: %d", n-antes)
	}
}

// Guardar avisa igual que renombrar y borrar: la vista puede crearse en la
// ventana separada del lienzo y el explorador está en la principal.
func TestModeloVistaGuardarAvisa(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	antes := s.em.cuenta(EventoVistaCambio)
	man, guardado := filepath.Join(s.carpeta, "manifest.json"), filepath.Join(s.carpeta, "manifest.guardado")
	if err := os.Rename(man, guardado); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(man, "ocupado"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := s.m.GuardarVista(vistaBase(s, "estatica")); err == nil {
		t.Fatal("debía fallar")
	}
	if n := s.em.cuenta(EventoVistaCambio); n != antes {
		t.Fatalf("un guardado fallido no avisa: %d", n-antes)
	}
	if err := os.RemoveAll(man); err != nil { // carpeta creada por la prueba
		t.Fatal(err)
	}
	if err := os.Rename(guardado, man); err != nil {
		t.Fatal(err)
	}
	r, err := s.m.GuardarVista(vistaBase(s, "estatica"))
	if err != nil {
		t.Fatalf("reintento: %v", err)
	}
	if got := s.em.ultimo(EventoVistaCambio); got != (VistaCambioDTO{DocumentoID: s.doc.ID, VistaID: r.VistaID}) {
		t.Errorf("guardar: %+v", got)
	}
	if n := s.em.cuenta(EventoVistaCambio); n != antes+1 {
		t.Errorf("un solo aviso: %d", n-antes)
	}
}

func (e *emisorEventos) ultimo(nombre string) any {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, x := range slices.Backward(e.eventos) {
		if x == nombre {
			return e.datos[i]
		}
	}
	return nil
}
