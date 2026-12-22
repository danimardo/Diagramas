package editing

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/validation"
)

// almacenPrueba es un doble del puerto hacia 002: documentos en memoria, un
// registro de deshacer y fallos programables.
type almacenPrueba struct {
	mu          sync.Mutex
	docs        map[string]*Documento
	deshacer    []string // grupo|origen|ids
	falloAplica error
	falloDeshac error
	falloGrupo  string
	restaurados int
}

func nuevoAlmacen(docs ...Documento) *almacenPrueba {
	a := &almacenPrueba{docs: map[string]*Documento{}}
	for _, d := range docs {
		a.docs[d.ID] = &d
	}
	return a
}

func (a *almacenPrueba) Leer(id string) (Documento, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	d, ok := a.docs[id]
	if !ok {
		return Documento{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	return *d, nil
}

func (a *almacenPrueba) Aplicar(_, _ string, ss []Solicitud) (map[string]int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.falloAplica != nil {
		return nil, a.falloAplica
	}
	nuevos := map[string]string{}
	for _, s := range ss {
		d := a.docs[s.DocumentoID]
		if d.SoloLectura {
			return nil, validation.Nuevo(documents.CodigoSoloLectura, nil)
		}
		if d.Revision != s.RevisionBase {
			return nil, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
		}
		t, err := AplicarCambios(d.Texto, s.Cambios)
		if err != nil {
			return nil, err
		}
		nuevos[s.DocumentoID] = t
	}
	revs := map[string]int64{}
	for id, t := range nuevos {
		a.docs[id].Texto = t
		a.docs[id].Revision++
		revs[id] = a.docs[id].Revision
	}
	return revs, nil
}

func (a *almacenPrueba) RegistrarDeshacer(grupo, origen, _ string, ids []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.falloDeshac != nil {
		return a.falloDeshac
	}
	if a.falloGrupo != "" && strings.HasSuffix(grupo, a.falloGrupo) {
		return errors.New("historial no disponible para el grupo")
	}
	a.deshacer = append(a.deshacer, grupo+"|"+origen+"|"+strconv.Itoa(len(ids)))
	return nil
}

func (a *almacenPrueba) Restaurar(_ string, textos map[string]string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, t := range textos {
		a.docs[id].Texto = t
		a.docs[id].Revision++
	}
	a.restaurados++
	return nil
}

func (a *almacenPrueba) texto(id string) (string, int64) {
	d, _ := a.Leer(id)
	return d.Texto, d.Revision
}

func (a *almacenPrueba) editar(id, texto string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.docs[id].Texto = texto
	a.docs[id].Revision++
}

func servicioPrueba(t *testing.T, docs ...Documento) (*Servicio, *almacenPrueba) {
	t.Helper()
	r := NuevoRegistro()
	if err := r.Registrar(diagrams.LenguajeDBML, editorPrueba{}); err != nil {
		t.Fatal(err)
	}
	a := nuevoAlmacen(docs...)
	n := 0
	return NuevoServicio(r, a, func() string { n++; return "p" + strconv.Itoa(n) }), a
}

var docA = Documento{ID: "a", Lenguaje: diagrams.LenguajeDBML, Revision: 3, Texto: "xyz // comentario"}

func esCodigo(t *testing.T, err error, codigo string) {
	t.Helper()
	if !validation.Es(err, codigo) {
		t.Fatalf("se esperaba %s: %v", codigo, err)
	}
}

// T004 · Una propuesta no tiene efectos hasta aplicarla; aplicarla crea una
// revisión y un solo paso de deshacer con origen lienzo.
func TestPropuestaSinEfectosHastaAplicar(t *testing.T) {
	s, a := servicioPrueba(t, docA)
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a", Parametros: map[string]string{"nombre": "W"}})
	if err != nil {
		t.Fatal(err)
	}
	if texto, rev := a.texto("a"); texto != docA.Texto || rev != 3 || len(a.deshacer) != 0 {
		t.Fatalf("Proponer cambió la fuente: %q %d", texto, rev)
	}
	if p.RequiereRevision || len(p.Documentos) != 1 || p.Documentos[0].RevisionBase != 3 {
		t.Fatalf("propuesta: %+v", p)
	}
	if d := p.Documentos[0].Diferencias; len(d) != 1 || d[0].Antes != "x" || d[0].Despues != "W" {
		t.Fatalf("diferencias: %+v", d)
	}
	r, err := s.Aplicar(t.Context(), p.ID, Seleccion{})
	if err != nil {
		t.Fatal(err)
	}
	if texto, rev := a.texto("a"); texto != "Wyz // comentario" || rev != 4 || r.Revisiones["a"] != 4 {
		t.Fatalf("aplicada: %q %d %+v", texto, rev, r)
	}
	if len(a.deshacer) != 1 || a.deshacer[0] != p.ID+"|lienzo|1" {
		t.Fatalf("deshacer: %v", a.deshacer)
	}
	// Una propuesta aplicada no se puede aplicar dos veces.
	_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
	esCodigo(t, err, CodigoPropuestaNoExiste)
}

// T004 · La propuesta caduca si cambia la revisión base: no se aplica nada.
func TestPropuestaCaducaSiCambiaLaRevision(t *testing.T) {
	s, a := servicioPrueba(t, docA)
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a", Parametros: map[string]string{"nombre": "W"}})
	if err != nil {
		t.Fatal(err)
	}
	a.editar("a", "editado en el código")
	_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
	esCodigo(t, err, CodigoPropuestaCaducada)
	if texto, _ := a.texto("a"); texto != "editado en el código" || len(a.deshacer) != 0 {
		t.Fatalf("una propuesta caducada no cambia nada: %q", texto)
	}
	// Recuperación: con la revisión vigente se propone y se aplica.
	p, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 4, ElementoID: "tabla:a", Parametros: map[string]string{"nombre": "E"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
		t.Fatal(err)
	}
	if texto, _ := a.texto("a"); texto != "Editado en el código" {
		t.Fatalf("recuperación: %q", texto)
	}
}

// T004 · CA-FUENTE-01: una regeneración se marca con sus diferencias y
// cancelar (Descartar) conserva los bytes originales.
func TestRegeneracionConDiferenciasYCancelar(t *testing.T) {
	s, a := servicioPrueba(t, docA)
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "borrar", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a"})
	if err != nil {
		t.Fatal(err)
	}
	if !p.RequiereRevision || !p.Documentos[0].Regeneracion {
		t.Fatalf("una regeneración pide revisión: %+v", p)
	}
	if d := p.Documentos[0].Diferencias; len(d) != 1 || d[0].Antes != docA.Texto || d[0].Despues != "" {
		t.Fatalf("diferencias: %+v", d)
	}
	s.Descartar(p.ID)
	if texto, rev := a.texto("a"); texto != docA.Texto || rev != 3 {
		t.Fatalf("cancelar debe conservar los bytes: %q %d", texto, rev)
	}
	_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
	esCodigo(t, err, CodigoPropuestaNoExiste)
	s.Descartar("desconocida") // sin efecto
}

// T004 · OperacionGrafica.tipo se valida contra la matriz y
// OperacionGrafica.revision contra la revisión vigente.
func TestOperacionValidadaContraMatrizYRevision(t *testing.T) {
	s, a := servicioPrueba(t, docA)
	_, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "mover-columna", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a"})
	esCodigo(t, err, CodigoNoAdmitida)
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "inventada", DocumentoID: "a", Revision: 3})
	esCodigo(t, err, CodigoNoAdmitida)
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 9, ElementoID: "tabla:a"})
	esCodigo(t, err, documents.CodigoRevisionObsoleta)
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "otro", Revision: 0})
	esCodigo(t, err, documents.CodigoNoEncontrado)
	// Escena de una revisión anterior: solo lo que se vincula sin ambigüedad.
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 2, ElementoID: "tabla:b", Parametros: map[string]string{"nombre": "W"}})
	esCodigo(t, err, CodigoEscenaObsoleta)
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 2, ElementoID: "tabla:a", Parametros: map[string]string{"nombre": "W"}})
	if err != nil || p.Documentos[0].RevisionBase != 3 {
		t.Fatalf("elemento vinculable: %+v %v", p, err)
	}
	if texto, _ := a.texto("a"); texto != docA.Texto {
		t.Fatal("ningún rechazo cambia la fuente")
	}
}

// T004 · Solo complemento: la fuente no cambia al aplicar.
func TestPropuestaSoloComplemento(t *testing.T) {
	s, a := servicioPrueba(t, docA)
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "mover", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a"})
	if err != nil || !p.SoloComplemento || len(p.Documentos) != 0 {
		t.Fatalf("complemento: %+v %v", p, err)
	}
	r, err := s.Aplicar(t.Context(), p.ID, Seleccion{})
	if err != nil || len(r.Revisiones) != 0 {
		t.Fatalf("aplicar complemento: %+v %v", r, err)
	}
	if texto, rev := a.texto("a"); texto != docA.Texto || rev != 3 || len(a.deshacer) != 0 {
		t.Fatalf("la fuente no cambia: %q %d", texto, rev)
	}
}

// T004 · Recuperación: si el deshacer no se registra, el texto se restaura y
// se informa; si 002 rechaza la aplicación, nada cambia.
func TestAplicarRevierteSiFallaElDeshacer(t *testing.T) {
	s, a := servicioPrueba(t, docA)
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a", Parametros: map[string]string{"nombre": "W"}})
	if err != nil {
		t.Fatal(err)
	}
	a.falloDeshac = errors.New("historial no disponible")
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err == nil {
		t.Fatal("se esperaba el fallo")
	}
	if texto, _ := a.texto("a"); texto != docA.Texto || a.restaurados != 1 {
		t.Fatalf("debe restaurarse el texto previo: %q (%d)", texto, a.restaurados)
	}
	a.falloDeshac = nil
	a.falloAplica = validation.Nuevo(documents.CodigoSoloLectura, nil)
	_, rev := a.texto("a")
	p, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar", DocumentoID: "a", Revision: rev, ElementoID: "tabla:a", Parametros: map[string]string{"nombre": "W"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
	esCodigo(t, err, documents.CodigoSoloLectura)
	if texto, _ := a.texto("a"); texto != docA.Texto {
		t.Fatalf("un rechazo de 002 no cambia nada: %q", texto)
	}
}

// Las propuestas pendientes tienen tope: las más antiguas se olvidan.
func TestPropuestasConTope(t *testing.T) {
	s, _ := servicioPrueba(t, docA)
	var primera string
	for i := range MaxPropuestas + 1 {
		p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "mover", DocumentoID: "a", Revision: 3, ElementoID: "tabla:a"})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			primera = p.ID
		}
	}
	_, err := s.Aplicar(t.Context(), primera, Seleccion{})
	esCodigo(t, err, CodigoPropuestaNoExiste)
}
