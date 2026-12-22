package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/documents"
	"diagramas/internal/models"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// 006 T012 · vistas guardadas y persistencia de las relaciones lógicas
// (contracts/modelo-proyecto.md). Prueba primero (TST-002).

const modeloVistas = `Table clientes {
  id integer [pk]
}

Table pedidos {
  id integer [pk]
  cliente_id integer [ref: > clientes.id]
}
`

// modeloVistasAmpliado añade una tabla relacionada dentro del filtro del
// esquema por defecto (pagos) y otra fuera de él (archivo.historial).
const modeloVistasAmpliado = modeloVistas + `
Table pagos {
  id integer [pk]
  pedido_id integer [ref: > pedidos.id]
}

Table archivo.historial {
  id integer [pk]
  pedido_id integer [ref: > public.pedidos.id]
}
`

type escenarioVistas struct {
	*entorno002
	m   *ModeloService
	doc DocumentoDTO
	rev int64
}

// abrirVistas abre el proyecto Ventas con escritura y deja el modelo de la
// prueba como revisión vigente.
func abrirVistas(t *testing.T, fuente string) *escenarioVistas {
	t.Helper()
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	r := reemplazarTodo(t, e, doc, fuente, "g")
	doc.Texto = fuente
	doc.Revision = r.Revision
	return &escenarioVistas{entorno002: e, m: NuevoModelo(&Dependencias{Nucleo: e.n, ModeloDBML: analizadorDBML(t)}), doc: doc, rev: r.Revision}
}

func (s *escenarioVistas) ref() DocumentoRevisionDTO {
	return DocumentoRevisionDTO{DocumentoID: s.doc.ID, Revision: revision(s.rev)}
}

func (s *escenarioVistas) vistaRef(id string) VistaRefDTO {
	return VistaRefDTO{DocumentoID: s.doc.ID, Revision: revision(s.rev), VistaID: id}
}

func (s *escenarioVistas) cambiarModelo(t *testing.T, fuente string) {
	t.Helper()
	doc := s.doc
	doc.Revision = s.rev
	doc.Texto = modeloVistas
	r := reemplazarTodo(t, s.entorno002, doc, fuente, "g2")
	s.rev = r.Revision
}

func vistaBase(s *escenarioVistas, modalidad string) VistaGuardadaDTO {
	return VistaGuardadaDTO{
		DocumentoID: s.doc.ID, Revision: revision(s.rev), Nombre: "Pedidos y clientes", Modalidad: modalidad,
		Exploracion:       ExploracionVistaDTO{Origen: "tabla:public.pedidos", Profundidad: 1, Direccion: "ambas", Tipos: []string{"fisica", "logica"}, Esquemas: []string{"public"}},
		Tablas:            []string{"tabla:public.pedidos", "tabla:public.clientes"},
		Distribucion:      map[string]PosicionVistaDTO{"tabla:public.pedidos": {X: 10, Y: 20}},
		Personalizaciones: map[string]PersonalizacionVistaDTO{"tabla:public.pedidos": {Nivel: "completo", Fijada: true}},
	}
}

// CA-055c y escenario 5: la vista estática se guarda en el proyecto, se
// reabre igual y la fuente no cambia.
func TestModeloVistaEstaticaSeGuardaYSeReabre(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	fuente := filepath.Join(s.carpeta, "modelos", "ventas.dbml")
	antes, _ := os.ReadFile(fuente)
	g, err := s.m.GuardarVista(vistaBase(s, "estatica"))
	if err != nil || !validationUUID(g.VistaID) {
		t.Fatalf("guardar: %+v %v", g, err)
	}
	datos, err := os.ReadFile(filepath.Join(s.carpeta, "vistas", g.VistaID+".json"))
	if err != nil {
		t.Fatalf("archivo de la vista: %v", err)
	}
	v, err := models.LeerVista(datos)
	if err != nil || v.Modalidad != models.Estatica || v.Documento != idVentas || !slices.Equal(v.Tablas, []string{"tabla:public.pedidos", "tabla:public.clientes"}) || !v.Personalizaciones["tabla:public.pedidos"].Fijada {
		t.Fatalf("contenido: %+v %v", v, err)
	}
	m, err := os.ReadFile(filepath.Join(s.carpeta, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	man, err := projects.LeerManifiesto(m)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range man.Vistas {
		if x.ID == g.VistaID && x.Documento == idVentas && x.Ruta == "vistas/"+g.VistaID+".json" {
			n++
		}
	}
	if n != 1 || len(man.Vistas) != 2 {
		t.Fatalf("manifiesto: %+v", man.Vistas)
	}
	if despues, _ := os.ReadFile(fuente); !strings.EqualFold(string(antes), string(despues)) || string(antes) != string(despues) {
		t.Fatal("guardar una vista no debe cambiar la fuente")
	}
	lista, err := s.m.Vistas(s.ref())
	if err != nil || len(lista) != 1 || lista[0].ID != g.VistaID || lista[0].Nombre != "Pedidos y clientes" || lista[0].Modalidad != "estatica" || lista[0].Desactualizada || len(lista[0].Tablas) != 2 {
		t.Fatalf("vistas: %+v %v", lista, err)
	}
	ab, err := s.m.AbrirVista(s.vistaRef(g.VistaID))
	if err != nil || ab.Distribucion["tabla:public.pedidos"].X != 10 || ab.Personalizaciones["tabla:public.pedidos"].Nivel != "completo" || ab.Exploracion.Profundidad != 1 {
		t.Fatalf("abrir: %+v %v", ab, err)
	}
}

func validationUUID(s string) bool { return len(s) == 36 && strings.Count(s, "-") == 4 }

// CA-055e: la dinámica anticipa solo la tabla que entra en el filtro; la
// estática conserva su composición aunque el modelo cambie.
func TestModeloVistaDinamicaAnticipaSoloLoQueEntraEnElFiltro(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	din, err := s.m.GuardarVista(vistaBase(s, "dinamica"))
	if err != nil {
		t.Fatal(err)
	}
	est, err := s.m.GuardarVista(vistaBase(s, "estatica"))
	if err != nil {
		t.Fatal(err)
	}
	if d0, err0 := s.m.DiferenciasVista(s.vistaRef(din.VistaID)); err0 != nil || len(d0.Altas) != 0 || len(d0.Bajas) != 0 {
		t.Fatalf("sin cambios: %+v %v", d0, err0)
	}
	s.cambiarModelo(t, modeloVistasAmpliado)
	d, err := s.m.DiferenciasVista(s.vistaRef(din.VistaID))
	if err != nil || !slices.Equal(d.Altas, []string{"tabla:public.pagos"}) || len(d.Bajas) != 0 {
		t.Fatalf("dinámica: %+v %v", d, err)
	}
	if d, err = s.m.DiferenciasVista(s.vistaRef(est.VistaID)); err != nil || len(d.Altas) != 0 || len(d.Bajas) != 0 {
		t.Fatalf("estática: %+v %v", d, err)
	}
	lista, err := s.m.Vistas(s.ref())
	if err != nil || len(lista) != 2 {
		t.Fatalf("vistas: %+v %v", lista, err)
	}
	for _, x := range lista {
		if x.Desactualizada != (x.ID == din.VistaID) {
			t.Fatalf("marca de %s = %v", x.Modalidad, x.Desactualizada)
		}
	}
	if _, err = s.m.AceptarDiferenciasVista(s.vistaRef(est.VistaID)); !validation.Es(err, CodigoVistaEstatica) {
		t.Fatalf("aceptar en estática: %v", err)
	}
	ab, err := s.m.AceptarDiferenciasVista(s.vistaRef(din.VistaID))
	if err != nil || !slices.Contains(ab.Tablas, "tabla:public.pagos") || slices.Contains(ab.Tablas, "tabla:archivo.historial") {
		t.Fatalf("aceptada: %+v %v", ab, err)
	}
	if d, _ = s.m.DiferenciasVista(s.vistaRef(din.VistaID)); len(d.Altas) != 0 {
		t.Fatalf("tras aceptar: %+v", d)
	}
	est2, err := s.m.AbrirVista(s.vistaRef(est.VistaID))
	if err != nil || len(est2.Tablas) != 2 {
		t.Fatalf("la estática conserva su composición: %+v %v", est2, err)
	}
}

func TestModeloVistaConservaLoDesconocidoAlAceptar(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	g, err := s.m.GuardarVista(vistaBase(s, "dinamica"))
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(s.carpeta, "vistas", g.VistaID+".json")
	datos, _ := os.ReadFile(ruta)
	var o map[string]json.RawMessage
	if err = json.Unmarshal(datos, &o); err != nil {
		t.Fatal(err)
	}
	o["futuro"] = json.RawMessage(`{"a":1}`)
	datos, _ = json.Marshal(o)
	if err = os.WriteFile(ruta, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	s.cambiarModelo(t, modeloVistasAmpliado)
	if _, err = s.m.AceptarDiferenciasVista(s.vistaRef(g.VistaID)); err != nil {
		t.Fatal(err)
	}
	if despues, _ := os.ReadFile(ruta); !strings.Contains(string(despues), `"futuro"`) {
		t.Fatalf("se perdió la propiedad desconocida: %s", despues)
	}
}

func TestModeloVistaRechazaEntradasNoValidas(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	casos := map[string]func(v *VistaGuardadaDTO){
		"modalidad": func(v *VistaGuardadaDTO) { v.Modalidad = "otra" },
		"nombre":    func(v *VistaGuardadaDTO) { v.Nombre = strings.Repeat("ñ", 200) },
		"direccion": func(v *VistaGuardadaDTO) { v.Exploracion.Direccion = "diagonal" },
		"nivel": func(v *VistaGuardadaDTO) {
			v.Personalizaciones["tabla:public.pedidos"] = PersonalizacionVistaDTO{Nivel: "enorme"}
		},
		"tablas": func(v *VistaGuardadaDTO) { v.Tablas = nil },
	}
	for nombre, f := range casos {
		v := vistaBase(s, "estatica")
		f(&v)
		if _, err := s.m.GuardarVista(v); !validation.Es(err, models.CodigoVistaIlegible) && !validation.Es(err, models.CodigoTopeSuperado) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	obsoleta := vistaBase(s, "estatica")
	obsoleta.Revision = revision(s.rev + 5)
	if _, err := s.m.GuardarVista(obsoleta); !validation.Es(err, documents.CodigoRevisionObsoleta) {
		t.Errorf("revisión obsoleta: %v", err)
	}
	if _, err := s.m.AbrirVista(s.vistaRef("00000000-0000-4000-8000-000000000000")); !validation.Es(err, CodigoVistaDesconocida) {
		t.Errorf("vista desconocida: %v", err)
	}
	if lista, _ := os.ReadDir(filepath.Join(s.carpeta, "vistas")); len(lista) != 1 {
		t.Errorf("los rechazos no deben dejar archivos: %v", lista)
	}
	var v VistaGuardadaDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"d","nombre":"x","modalidad":"estatica","exploracion":{"origen":"o","profundidad":1,"direccion":"ambas"},"intruso":1}`), &v); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Errorf("campo desconocido: %v", err)
	}
}

func TestModeloVistaSinProyectoNoSeGuarda(t *testing.T) {
	m, doc := documentoDBML(t, modeloVistas)
	v := VistaGuardadaDTO{DocumentoID: doc.ID, Revision: revision(1), Nombre: "x", Modalidad: "estatica", Tablas: []string{"tabla:public.pedidos"},
		Exploracion: ExploracionVistaDTO{Origen: "tabla:public.pedidos", Profundidad: 1, Direccion: "ambas"}}
	if _, err := m.GuardarVista(v); !validation.Es(err, CodigoVistaSinProyecto) {
		t.Fatalf("sin proyecto: %v", err)
	}
}

// RF-055 y CA-055: la relación lógica y las decisiones viven en
// relaciones/<documento>.json y sobreviven a un servicio nuevo (reabrir). La
// lógica nunca cambia la fuente.
func TestModeloRelacionesLogicasPersisten(t *testing.T) {
	s := abrirVistas(t, corpusDBML(t, "sugerencias.dbml"))
	fuente := filepath.Join(s.carpeta, "modelos", "ventas.dbml")
	antes, _ := os.ReadFile(fuente)
	sug, err := s.m.Sugerencias(s.ref())
	if err != nil || len(sug) != 2 {
		t.Fatalf("sugerencias: %+v %v", sug, err)
	}
	if _, err = s.m.DecidirSugerencia(DecisionSugerenciaDTO{DocumentoID: s.doc.ID, ID: sug[0].ID, Decision: "aceptar"}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.m.DecidirSugerencia(DecisionSugerenciaDTO{DocumentoID: s.doc.ID, ID: sug[1].ID, Decision: "rechazar"}); err != nil {
		t.Fatal(err)
	}
	datos, err := os.ReadFile(filepath.Join(s.carpeta, "relaciones", idVentas+".json"))
	if err != nil {
		t.Fatalf("archivo de relaciones: %v", err)
	}
	r, err := models.LeerRelaciones(datos)
	if err != nil || len(r.Logicas) != 1 || len(r.Decisiones) != 2 {
		t.Fatalf("relaciones: %+v %v", r, err)
	}
	if despues, _ := os.ReadFile(fuente); string(despues) != string(antes) {
		t.Fatal("aceptar una sugerencia no debe cambiar la fuente")
	}
	otro := NuevoModelo(&Dependencias{Nucleo: s.n, ModeloDBML: analizadorDBML(t)})
	logicas, err := otro.RelacionesLogicas(s.ref())
	if err != nil || len(logicas) != 1 || logicas[0].Origen.Tabla == "" || logicas[0].Destino.Tabla != "tabla:public.clientes" {
		t.Fatalf("lógicas tras reabrir: %+v %v", logicas, err)
	}
	sug2, err := otro.Sugerencias(s.ref())
	if err != nil || len(sug2) != 1 || sug2[0].Estado != "rechazada" {
		t.Fatalf("la rechazada no se vuelve a proponer como nueva: %+v %v", sug2, err)
	}
}

func TestModeloRelacionesIlegiblesNoSeSobrescriben(t *testing.T) {
	s := abrirVistas(t, corpusDBML(t, "sugerencias.dbml"))
	if err := os.MkdirAll(filepath.Join(s.carpeta, "relaciones"), 0o750); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(s.carpeta, "relaciones", idVentas+".json")
	if err := os.WriteFile(ruta, []byte(`{"formato":9,"documento":"`+idVentas+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.m.Sugerencias(s.ref()); !validation.Es(err, models.CodigoFormatoPosterior) {
		t.Fatalf("formato posterior: %v", err)
	}
	if b, _ := os.ReadFile(ruta); !strings.Contains(string(b), `"formato":9`) {
		t.Fatal("un archivo de formato posterior no se reescribe")
	}
}

// RF-054: los niveles completo y detallado necesitan tipos, nulabilidad,
// valores predeterminados, comentarios e índices, que la escena no lleva.
func TestModeloDetalleDeTablas(t *testing.T) {
	const fuente = `Table clientes {
  id integer [pk, increment]
  nombre varchar(80) [not null, note: 'Nombre legal']
  pais char(2) [default: 'ES']
  correo varchar [unique]
  indexes {
    (nombre, pais) [name: 'ix_nombre']
  }
}
`
	s, doc := documentoDBML(t, fuente)
	got, err := s.DetalleTablas(DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(1)})
	if err != nil || len(got) != 1 {
		t.Fatalf("detalle = %+v %v", got, err)
	}
	c := got[0]
	if c.ID != "tabla:public.clientes" || len(c.Columnas) != 4 || len(c.Indices) != 1 || c.Indices[0].Nombre != "ix_nombre" {
		t.Fatalf("tabla = %+v", c)
	}
	id, nombre, pais, correo := c.Columnas[0], c.Columnas[1], c.Columnas[2], c.Columnas[3]
	if !id.PK || id.Nulable || !id.Incremento || id.Tipo != "integer" {
		t.Errorf("id = %+v", id)
	}
	if nombre.Nulable || nombre.Tipo != "varchar(80)" || nombre.Nota != "Nombre legal" {
		t.Errorf("nombre = %+v", nombre)
	}
	if !pais.Nulable || pais.Predeterminado != "ES" || !correo.Unica {
		t.Errorf("pais/correo = %+v %+v", pais, correo)
	}
	if _, err = s.DetalleTablas(DocumentoRevisionDTO{DocumentoID: doc.ID, Revision: revision(0)}); !validation.Es(err, documents.CodigoRevisionObsoleta) {
		t.Fatalf("revisión obsoleta: %v", err)
	}
}

// 002 T044: el explorador lista las vistas de un documento sin analizar su
// fuente ni exigir una revisión (carga diferida al expandir).
func TestModeloVistasGuardadasListaSinAnalizarElDocumento(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	if lista, err := s.m.VistasGuardadas(DocumentoVistasDTO{DocumentoID: s.doc.ID}); err != nil || len(lista) != 0 {
		t.Fatalf("sin vistas: %+v %v", lista, err)
	}
	g, err := s.m.GuardarVista(vistaBase(s, "dinamica"))
	if err != nil {
		t.Fatal(err)
	}
	// Una vista ilegible no se lista ni rompe el listado.
	lista, err := s.m.VistasGuardadas(DocumentoVistasDTO{DocumentoID: s.doc.ID})
	if err != nil || len(lista) != 1 || lista[0].ID != g.VistaID || lista[0].Nombre != "Pedidos y clientes" || lista[0].Modalidad != "dinamica" {
		t.Fatalf("listado: %+v %v", lista, err)
	}
	if err = os.WriteFile(filepath.Join(s.carpeta, "vistas", g.VistaID+".json"), []byte("{no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if lista, err = s.m.VistasGuardadas(DocumentoVistasDTO{DocumentoID: s.doc.ID}); err != nil || len(lista) != 0 {
		t.Fatalf("ilegible: %+v %v", lista, err)
	}
}

func TestModeloVistasGuardadasDocumentoAjenoOSinProyecto(t *testing.T) {
	s := abrirVistas(t, modeloVistas)
	lista, err := s.m.VistasGuardadas(DocumentoVistasDTO{DocumentoID: "no-existe"})
	if err != nil || len(lista) != 0 {
		t.Fatalf("desconocido: %+v %v", lista, err)
	}
	var d DocumentoVistasDTO
	if err = d.UnmarshalJSON([]byte(`{"documentoId":"x","otro":1}`)); err == nil {
		t.Fatal("debe rechazar campos desconocidos")
	}
}
