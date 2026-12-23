package services

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/layout"
	"diagramas/internal/performance"
	"diagramas/internal/validation"
)

// ---- ayudas de 005 compartidas con complemento_test.go ----

// motorLienzo dibuja N tablas en una fila (la fuente es «tablas=N») con una
// relación de cada una a la siguiente salvo un salto.
type motorLienzo struct{}

func (motorLienzo) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "lienzo", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

func (motorLienzo) Renderizar(_ context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	n, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(s.Fuente), "tablas="))
	e := &diagrams.Escena{Estado: diagrams.Vigente}
	for i := range n {
		e.Elementos = append(e.Elementos, diagrams.Elemento{ID: diagrams.ID(fmt.Sprintf("tabla:ventas.t%03d", i)), Tipo: "tabla",
			Geometria: diagrams.Rect{X: float64(i) * 200, Y: 0, Ancho: 160, Alto: 80}, Etiqueta: fmt.Sprintf("t%03d", i)})
	}
	for i := 0; i+2 < n; i++ {
		e.Relaciones = append(e.Relaciones, diagrams.Relacion{ID: diagrams.ID(fmt.Sprintf("relacion:r%03d", i)), Tipo: "fk",
			Origen: e.Elementos[i].ID, Destino: e.Elementos[i+2].ID, Cardinalidad: "muchos-a-uno"})
	}
	return diagrams.ResultadoEscena{Escena: e}, nil
}

func idT(i int) string { return fmt.Sprintf("tabla:ventas.t%03d", i) }

// distribuidorFalso mueve cada elemento movible 1000 a la derecha y 500
// abajo. Respeta fijados y alcance como el motor real y registra la solicitud.
type distribuidorFalso struct {
	mu        sync.Mutex
	solicitud layout.SolicitudDistribucion
	nodos     int
	espera    chan struct{} // si no es nil, bloquea hasta cerrarse o cancelar el contexto
	err       error
}

func (f *distribuidorFalso) Distribuir(ctx context.Context, e layout.Escena, s layout.SolicitudDistribucion) (layout.Resultado, error) {
	f.mu.Lock()
	f.solicitud, f.nodos = s, len(e.Nodos)
	f.mu.Unlock()
	if f.espera != nil {
		select {
		case <-f.espera:
		case <-ctx.Done():
			return layout.Resultado{}, ctx.Err()
		}
	}
	if f.err != nil {
		return layout.Resultado{}, f.err
	}
	fijos := map[string]bool{}
	for _, id := range s.Fijados {
		fijos[id] = true
	}
	sel := map[string]bool{}
	for _, id := range s.Seleccion {
		sel[id] = true
	}
	res := layout.Resultado{Posiciones: layout.Posiciones{}}
	var suma float64
	for _, n := range e.Nodos {
		if fijos[n.ID] || (s.Alcance == layout.Seleccion && !sel[n.ID]) {
			continue
		}
		res.Posiciones[n.ID] = layout.Punto{X: n.X + 1000, Y: n.Y + 500}
		suma += math.Hypot(1000, 500)
	}
	if len(res.Posiciones) > 0 {
		res.DesplazamientoMedio = suma / float64(len(res.Posiciones))
	}
	return res, nil
}

func (f *distribuidorFalso) ultima() (layout.SolicitudDistribucion, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.solicitud, f.nodos
}

type lienzoPrueba struct {
	*entorno002
	comp *ComplementoService
	dist *DistribucionService
	fake *distribuidorFalso
	doc  DocumentoDTO
	rev  int64
}

// nuevoLienzo abre un documento nuevo con N tablas y calcula su escena.
func nuevoLienzo(t *testing.T, tablas int) *lienzoPrueba {
	t.Helper()
	e := nuevo002(t, motorLienzo{})
	fake := &distribuidorFalso{}
	d := &Dependencias{Nucleo: e.n, Distribuidor: fake}
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	texto := "tablas=" + strconv.Itoa(tablas)
	r := reemplazarTodo(t, e, doc, texto, "g")
	doc.Revision, doc.Texto = r.Revision, texto
	l := &lienzoPrueba{entorno002: e, comp: NuevoComplemento(d), dist: NuevoDistribucion(d), fake: fake, doc: doc, rev: r.Revision}
	l.pedirEscena(t)
	return l
}

func (l *lienzoPrueba) pedirEscena(t *testing.T) {
	t.Helper()
	op, err := l.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: l.doc.ID, Revision: revision(l.rev), Lenguaje: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	if r := esperarEscena(t, l.entorno002, op.OperacionID); r.Escena == nil {
		t.Fatalf("sin escena: %+v", r)
	}
}

func (l *lienzoPrueba) esperarDistribucion(t *testing.T, op OperacionDTO) ResultadoDistribucionDTO {
	t.Helper()
	for range 300 {
		r, err := l.dist.Resultado(op)
		if err != nil {
			t.Fatal(err)
		}
		if r.Terminada {
			return r
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("la distribución no terminó")
	return ResultadoDistribucionDTO{}
}

func (l *lienzoPrueba) solicitar(t *testing.T, s SolicitudDistribucionDTO) OperacionDTO {
	t.Helper()
	if s.DocumentoID == "" {
		s.DocumentoID = l.doc.ID
	}
	if s.Revision == nil {
		s.Revision = revision(l.rev)
	}
	op, err := l.dist.Distribuir(s)
	if err != nil {
		t.Fatalf("Distribuir: %v", err)
	}
	return op
}

func (l *lienzoPrueba) posiciones(t *testing.T) map[string]PosicionDTO {
	t.Helper()
	c, err := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]PosicionDTO{}
	for _, e := range c.Elementos {
		if e.X != nil && e.Y != nil {
			out[e.ID] = PosicionDTO{X: *e.X, Y: *e.Y}
		}
	}
	return out
}

// ---- T018: superficie y contrato de DistribucionService ----

// La superficie es la de contracts/servicios.md: la comprueba también
// TestSuperficieIgualAlContrato; aquí se fija la de DistribucionService.
func TestDistribucionSuperficie(t *testing.T) {
	got := metodos(NuevoDistribucion(&Dependencias{}))
	if want := []string{"Aplicar", "Cancelar", "Distribuir", "Resultado"}; !slices.Equal(got, want) {
		t.Fatalf("DistribucionService expone %v, el contrato dice %v", got, want)
	}
}

// CA-107: distribuir, consultar el resultado, aplicar y deshacer en un paso.
func TestDistribucionCicloCompletoYDeshacerEnUnPaso(t *testing.T) {
	l := nuevoLienzo(t, 6)
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "inteligente", Alcance: "todo", Fijados: []string{idT(0), idT(1)}})
	r := l.esperarDistribucion(t, op)
	if r.Estado != "terminada" || len(r.Posiciones) != 4 {
		t.Fatalf("resultado: %+v", r)
	}
	for _, id := range []string{idT(0), idT(1)} {
		if _, ok := r.Posiciones[id]; ok {
			t.Errorf("el fijado %s no debe moverse", id)
		}
	}
	if s, n := l.fake.ultima(); s.Modo != layout.Inteligente || n != 6 || !slices.Equal(s.Fijados, []string{idT(0), idT(1)}) {
		t.Fatalf("solicitud al motor: %+v con %d nodos", s, n)
	}
	// Distribuir no toca nada hasta aplicar.
	if len(l.posiciones(t)) != 0 {
		t.Fatalf("posiciones antes de aplicar: %v", l.posiciones(t))
	}
	antes, err := l.e2eVersiones(t)
	if err != nil {
		t.Fatal(err)
	}
	ap, err := l.dist.Aplicar(op)
	if err != nil {
		t.Fatalf("Aplicar: %v", err)
	}
	if ap.RevisionVisual != 1 {
		t.Fatalf("revisión visual %d", ap.RevisionVisual)
	}
	pos := l.posiciones(t)
	if len(pos) != 4 || pos[idT(2)].X != 2*200+1000 || pos[idT(2)].Y != 500 {
		t.Fatalf("posiciones aplicadas: %v", pos)
	}
	// La reorganización completa crea antes una versión (RF-010).
	despues, _ := l.e2eVersiones(t)
	if despues != antes+1 {
		t.Fatalf("versiones antes %d y después %d: debe crearse una", antes, despues)
	}
	// Un solo deshacer vuelve todo al estado anterior.
	rev, err := l.comp.Deshacer(RefComplementoDTO{DocumentoID: l.doc.ID})
	if err != nil {
		t.Fatalf("Deshacer: %v", err)
	}
	if rev.RevisionVisual != 2 || len(l.posiciones(t)) != 0 {
		t.Fatalf("tras deshacer: %+v %v", rev, l.posiciones(t))
	}
}

func (l *lienzoPrueba) e2eVersiones(t *testing.T) (int, error) {
	t.Helper()
	ps, err := l.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: l.doc.ID})
	return len(ps), err
}

// CA-LIENZO-01: una operación parcial no toca lo que queda fuera y no crea versión.
func TestDistribucionSeleccionNoMueveLoExterno(t *testing.T) {
	l := nuevoLienzo(t, 5)
	antes, _ := l.e2eVersiones(t)
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "seleccion", Seleccion: []string{idT(1), idT(2)}})
	r := l.esperarDistribucion(t, op)
	if len(r.Posiciones) != 2 {
		t.Fatalf("resultado: %+v", r)
	}
	if _, err := l.dist.Aplicar(op); err != nil {
		t.Fatal(err)
	}
	pos := l.posiciones(t)
	if len(pos) != 2 {
		t.Fatalf("solo la selección cambia: %v", pos)
	}
	if despues, _ := l.e2eVersiones(t); despues != antes {
		t.Fatalf("una distribución parcial no crea versión (%d → %d)", antes, despues)
	}
}

// Una posición ya guardada y los fijados del complemento entran en la solicitud.
func TestDistribucionUsaFijadosYPosicionesDelComplemento(t *testing.T) {
	l := nuevoLienzo(t, 4)
	x, y := 55.0, 66.0
	_, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, Grupo: "g1", Cambios: []CambioVisualDTO{
		{Tipo: "posicion", ElementoID: idT(3), X: &x, Y: &y},
		{Tipo: "fijado", ElementoID: idT(0), Fijado: new(true)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	r := l.esperarDistribucion(t, op)
	if _, ok := r.Posiciones[idT(0)]; ok {
		t.Fatal("el fijado del complemento no debe moverse")
	}
	if p := r.Posiciones[idT(3)]; p.X != x+1000 || p.Y != y+500 {
		t.Fatalf("el motor debe partir de la posición guardada: %+v", p)
	}
}

func TestDistribucionErroresDelContrato(t *testing.T) {
	l := nuevoLienzo(t, 3)
	// DIS-REVISION-OBSOLETA: la revisión pedida no es la vigente.
	if _, err := l.dist.Distribuir(SolicitudDistribucionDTO{DocumentoID: l.doc.ID, Revision: revision(l.rev - 1), Modo: "automatica", Alcance: "todo"}); !validation.Es(err, CodigoDistribucionRevisionObsoleta) {
		t.Fatalf("revisión antigua: %v", err)
	}
	if _, err := l.dist.Distribuir(SolicitudDistribucionDTO{DocumentoID: l.doc.ID, Modo: "automatica", Alcance: "todo"}); !validation.Es(err, CodigoDistribucionRevisionObsoleta) {
		t.Fatalf("sin revisión: %v", err)
	}
	// Entradas manipuladas (VAL-001, VAL-003).
	casos := map[string]SolicitudDistribucionDTO{
		"modo":      {Modo: "magica", Alcance: "todo"},
		"alcance":   {Modo: "automatica", Alcance: "nada"},
		"seleccion": {Modo: "automatica", Alcance: "seleccion"},
		"elemento":  {Modo: "automatica", Alcance: "seleccion", Seleccion: []string{"no-es-un-id"}},
		"fijado":    {Modo: "inteligente", Alcance: "todo", Fijados: []string{"tabla:no.existe"}},
		"tope":      {Modo: "automatica", Alcance: "seleccion", Seleccion: slices.Repeat([]string{idT(0)}, maxSeleccionVisual+1)},
	}
	for nombre, s := range casos {
		s.DocumentoID, s.Revision = l.doc.ID, revision(l.rev)
		if _, err := l.dist.Distribuir(s); !validation.Es(err, CodigoDistribucionSolicitudNoValida) {
			t.Errorf("%s: se esperaba %s, hay %v", nombre, CodigoDistribucionSolicitudNoValida, err)
		}
	}
	if _, err := l.dist.Resultado(OperacionDTO{OperacionID: "inexistente"}); !validation.Es(err, diagrams.CodigoOperacionDesconocida) {
		t.Fatalf("operación desconocida: %v", err)
	}
	if _, err := l.dist.Aplicar(OperacionDTO{OperacionID: "inexistente"}); !validation.Es(err, diagrams.CodigoOperacionDesconocida) {
		t.Fatalf("aplicar desconocida: %v", err)
	}
}

// RF-107a: por encima de 200 tablas se rechaza antes de calcular.
func TestDistribucionTopeDe200Tablas(t *testing.T) {
	l := nuevoLienzo(t, layout.MaxTablas+1)
	// Se olvida lo que informó la escena para ver el aviso del rechazo (RNF-072a).
	OlvidarRendimiento(l.c.Rendimiento, l.doc.ID)
	_, err := l.dist.Distribuir(SolicitudDistribucionDTO{DocumentoID: l.doc.ID, Revision: revision(l.rev), Modo: "automatica", Alcance: "todo"})
	if !validation.Es(err, diagrams.CodigoTopeSuperado) {
		t.Fatalf("se esperaba %s, hay %v", diagrams.CodigoTopeSuperado, err)
	}
	if _, n := l.fake.ultima(); n != 0 {
		t.Fatalf("no debía llegar al motor, recibió %d nodos", n)
	}
	if m, errM := l.c.Rendimiento.Estado(l.doc.ID); errM != nil || !m.Activo || m.Motivo != string(performance.MotivoTamano) {
		t.Fatalf("el rechazo por tope activa el modo de rendimiento: %+v %v", m, errM)
	}
	// Con una selección dentro del tope sí se distribuye.
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "seleccion", Seleccion: []string{idT(0), idT(1)}})
	if r := l.esperarDistribucion(t, op); r.Estado != "terminada" {
		t.Fatalf("%+v", r)
	}
}

// DIS-YA-NO-APLICABLE: el resultado caduca si el documento o el complemento
// cambian, si se aplica dos veces o si se canceló.
func TestDistribucionYaNoAplicable(t *testing.T) {
	l := nuevoLienzo(t, 4)
	// 1. Aplicar dos veces.
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	l.esperarDistribucion(t, op)
	if _, err := l.dist.Aplicar(op); err != nil {
		t.Fatal(err)
	}
	if _, err := l.dist.Aplicar(op); !validation.Es(err, CodigoDistribucionYaNoAplicable) {
		t.Fatalf("segunda aplicación: %v", err)
	}
	// 2. El complemento cambió después de calcular.
	op = l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	l.esperarDistribucion(t, op)
	c, _ := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if _, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: c.RevisionVisual, Grupo: "g2",
		Cambios: []CambioVisualDTO{{Tipo: "fijado", ElementoID: idT(1), Fijado: new(true)}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.dist.Aplicar(op); !validation.Es(err, CodigoDistribucionYaNoAplicable) {
		t.Fatalf("complemento cambiado: %v", err)
	}
	// 3. El texto cambió: la escena ya no corresponde.
	op = l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	l.esperarDistribucion(t, op)
	doc := l.doc
	doc.Revision, doc.Texto = l.rev, "tablas=4"
	reemplazarTodo(t, l.entorno002, doc, "tablas=4 ", "g3")
	if _, err := l.dist.Aplicar(op); !validation.Es(err, CodigoDistribucionYaNoAplicable) {
		t.Fatalf("texto cambiado: %v", err)
	}
}

// Cancelar detiene el cálculo y deja la operación no aplicable; una operación
// terminada no se cancela. Tras un fallo del motor se informa el código y se
// puede volver a distribuir.
func TestDistribucionCancelarYFalloDelMotor(t *testing.T) {
	l := nuevoLienzo(t, 3)
	l.fake.espera = make(chan struct{})
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	if r, _ := l.dist.Resultado(op); r.Terminada {
		t.Fatalf("aceptada no es terminada: %+v", r)
	}
	if err := l.dist.Cancelar(op); err != nil {
		t.Fatal(err)
	}
	r := l.esperarDistribucion(t, op)
	if r.Estado != "cancelada" {
		t.Fatalf("estado: %+v", r)
	}
	if _, err := l.dist.Aplicar(op); !validation.Es(err, CodigoDistribucionYaNoAplicable) {
		t.Fatalf("aplicar cancelada: %v", err)
	}
	if err := l.dist.Cancelar(OperacionDTO{OperacionID: "inexistente"}); err != nil {
		t.Fatalf("cancelar una desconocida no hace nada: %v", err)
	}

	l.fake.espera = nil
	l.fake.err = validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "excepcion"})
	op = l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	r = l.esperarDistribucion(t, op)
	if r.Estado != "fallida" || r.Codigo != diagrams.CodigoMotorFallo {
		t.Fatalf("fallo: %+v", r)
	}
	if _, err := l.dist.Aplicar(op); !validation.Es(err, CodigoDistribucionYaNoAplicable) {
		t.Fatalf("aplicar fallida: %v", err)
	}
	// Recuperación.
	l.fake.err = nil
	op = l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	if r = l.esperarDistribucion(t, op); r.Estado != "terminada" {
		t.Fatalf("recuperación: %+v", r)
	}
}

func TestDistribucionRechazaCamposDesconocidos(t *testing.T) {
	var s SolicitudDistribucionDTO
	if err := s.UnmarshalJSON([]byte(`{"documentoId":"a","modo":"automatica","alcance":"todo","extra":1}`)); err == nil {
		t.Fatal("un campo desconocido debe rechazarse (VAL-002)")
	}
	if err := s.UnmarshalJSON([]byte(`{"documentoId":"a","revision":3,"modo":"automatica","alcance":"todo"}`)); err != nil || s.Revision == nil || *s.Revision != 3 {
		t.Fatalf("entrada válida: %+v %v", s, err)
	}
}

// motorContenedor dibuja un carril con dos tareas dentro (008: carriles como
// contenedores) y una tabla suelta.
type motorContenedor struct{ motorLienzo }

func (motorContenedor) Renderizar(_ context.Context, _ diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	return diagrams.ResultadoEscena{Escena: &diagrams.Escena{Estado: diagrams.Vigente, Elementos: []diagrams.Elemento{
		{ID: "carril:c1", Tipo: "carril", Geometria: diagrams.Rect{X: 0, Y: 0, Ancho: 400, Alto: 200}},
		{ID: "tarea:a", Tipo: "tarea", Geometria: diagrams.Rect{X: 10, Y: 20, Ancho: 100, Alto: 50}, Padre: "carril:c1"},
		{ID: "tarea:b", Tipo: "tarea", Geometria: diagrams.Rect{X: 200, Y: 20, Ancho: 100, Alto: 50}, Padre: "carril:c1"},
		{ID: "tabla:x.t", Tipo: "tabla", Geometria: diagrams.Rect{X: 600, Y: 0, Ancho: 100, Alto: 50}},
	}}}, nil
}

// Los hijos de un contenedor no se distribuyen: viajan con él.
func TestDistribucionMueveLosHijosConSuContenedor(t *testing.T) {
	e := nuevo002(t, motorContenedor{})
	fake := &distribuidorFalso{}
	d := &Dependencias{Nucleo: e.n, Distribuidor: fake}
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	r := reemplazarTodo(t, e, doc, "x", "g")
	l := &lienzoPrueba{entorno002: e, comp: NuevoComplemento(d), dist: NuevoDistribucion(d), fake: fake, doc: doc, rev: r.Revision}
	l.pedirEscena(t)
	op := l.solicitar(t, SolicitudDistribucionDTO{Modo: "automatica", Alcance: "todo"})
	res := l.esperarDistribucion(t, op)
	if len(res.Posiciones) != 2 {
		t.Fatalf("solo el carril y la tabla se distribuyen: %v", res.Posiciones)
	}
	if _, err = l.dist.Aplicar(op); err != nil {
		t.Fatal(err)
	}
	pos := l.posiciones(t)
	if p := pos["tarea:a"]; p.X != 1010 || p.Y != 520 {
		t.Fatalf("la tarea viaja con su carril: %+v", pos)
	}
	if p := pos["tarea:b"]; p.X != 1200 || p.Y != 520 {
		t.Fatalf("la tarea viaja con su carril: %+v", pos)
	}
}
