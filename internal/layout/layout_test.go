package layout_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/engines/js"
	"diagramas/internal/engines/js/paquetes"
	"diagramas/internal/layout"
	"diagramas/internal/validation"
)

const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

// anfitrion devuelve un anfitrión JS real con el paquete de distribución.
func anfitrion(t *testing.T) *js.Anfitrion {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	ruta, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatalf("Node.js no está disponible (%v): defina %s, añádalo al PATH o defina %s=1", err, js.VariableNode, variableSinNode)
	}
	codigo, err := paquetes.Leer(layout.Paquete)
	if err != nil {
		t.Fatalf("falta el paquete %q: %v", layout.Paquete, err)
	}
	a := js.Nuevo(js.Opciones{Node: ruta})
	t.Cleanup(func() { _ = a.Cerrar() })
	if err := a.Registrar(layout.Paquete, codigo); err != nil {
		t.Fatal(err)
	}
	return a
}

// cruces es una escena de ocho tablas en dos filas con las cuatro relaciones
// cruzadas A→H, B→G, C→F y D→E: seis cruces. Existe una disposición sin
// ninguno (la fila inferior en el orden E, F, G, H).
func cruces() layout.Escena {
	e := layout.Escena{}
	for i, id := range []string{"A", "B", "C", "D"} {
		e.Nodos = append(e.Nodos, layout.Nodo{ID: id, X: float64(i) * 240, Y: 0, Ancho: 160, Alto: 80})
	}
	for i, id := range []string{"E", "F", "G", "H"} {
		e.Nodos = append(e.Nodos, layout.Nodo{ID: id, X: float64(i) * 240, Y: 320, Ancho: 160, Alto: 80})
	}
	e.Aristas = []layout.Arista{{Origen: "A", Destino: "H"}, {Origen: "B", Destino: "G"}, {Origen: "C", Destino: "F"}, {Origen: "D", Destino: "E"}}
	return e
}

func TestMedirCuentaCrucesYDesplazamiento(t *testing.T) {
	e := cruces()
	c, d := layout.Medir(e, nil)
	if c != 6 || d != 0 {
		t.Fatalf("la escena de partida tiene %d cruces y desplazamiento %v, se esperaban 6 y 0", c, d)
	}
	mover := layout.Posiciones{"E": {X: 720, Y: 320}, "H": {X: 0, Y: 320}, "F": {X: 480, Y: 320}, "G": {X: 240, Y: 320}}
	c, _ = layout.Medir(e, mover)
	if c != 0 {
		t.Fatalf("invertir la fila inferior debe dejar 0 cruces, hay %d", c)
	}
}

// CA-107 y CA-LIENZO-01: los fijados no se mueven, el desplazamiento medio es
// menor que con la automática y los cruces se reducen.
func TestInteligenteRespetaFijadosYDesplazaMenosQueLaAutomatica(t *testing.T) {
	d := layout.Nuevo(anfitrion(t))
	e := cruces()
	fijados := []string{"A", "F"}
	auto, err := d.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo, Fijados: fijados})
	if err != nil {
		t.Fatal(err)
	}
	intel, err := d.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Inteligente, Alcance: layout.Todo, Fijados: fijados})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("automática: %+v", auto)
	t.Logf("inteligente: %+v", intel)
	for _, res := range []layout.Resultado{auto, intel} {
		for _, id := range fijados {
			if p, ok := res.Posiciones[id]; ok {
				t.Errorf("el fijado %s no debe figurar entre los movidos: %+v", id, p)
			}
		}
	}
	if intel.DesplazamientoMedio >= auto.DesplazamientoMedio {
		t.Errorf("desplazamiento medio inteligente %.1f, automática %.1f: debe ser menor", intel.DesplazamientoMedio, auto.DesplazamientoMedio)
	}
	if intel.Cruces >= intel.CrucesAntes {
		t.Errorf("la inteligente deja %d cruces y había %d", intel.Cruces, intel.CrucesAntes)
	}
	if intel.CrucesAntes != 6 {
		t.Errorf("cruces previos = %d, se esperaban 6", intel.CrucesAntes)
	}
	// El resultado informado coincide con la medición independiente.
	c, m := layout.Medir(e, intel.Posiciones)
	if c != intel.Cruces || math.Abs(m-intel.DesplazamientoMedio) > 1e-9 {
		t.Errorf("Resultado dice %d y %.3f; Medir dice %d y %.3f", intel.Cruces, intel.DesplazamientoMedio, c, m)
	}
}

// CA-LIENZO-01: en una operación parcial las coordenadas externas no cambian.
func TestSeleccionNoMueveLoQueQuedaFuera(t *testing.T) {
	d := layout.Nuevo(anfitrion(t))
	e := cruces()
	sel := []string{"B", "C", "F", "G"}
	for _, modo := range []layout.Modo{layout.Automatica, layout.Inteligente} {
		res, err := d.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: modo, Alcance: layout.Seleccion, Seleccion: sel})
		if err != nil {
			t.Fatalf("%s: %v", modo, err)
		}
		if len(res.Posiciones) == 0 {
			t.Fatalf("%s: no movió nada", modo)
		}
		for id := range res.Posiciones {
			if !contiene(sel, id) {
				t.Errorf("%s: %s no estaba en la selección y figura entre los movidos", modo, id)
			}
		}
		// Los externos no se solapan con los movidos: nadie pisa a otro.
		aplicada := aplicar(e, res.Posiciones)
		if s := layout.Solapes(aplicada); s != 0 {
			t.Errorf("%s: %d pares de tablas solapadas tras distribuir", modo, s)
		}
	}
}

func TestDistribucionEsDeterminista(t *testing.T) {
	d := layout.Nuevo(anfitrion(t))
	s := layout.SolicitudDistribucion{Modo: layout.Inteligente, Alcance: layout.Todo, Fijados: []string{"D"}}
	a, err := d.Distribuir(t.Context(), cruces(), s)
	if err != nil {
		t.Fatal(err)
	}
	b, err := d.Distribuir(t.Context(), cruces(), s)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("dos ejecuciones difieren:\n%+v\n%+v", a, b)
	}
}

// El motor elk se usa por encima del umbral de los diagramas pequeños.
func TestEscenaGrandeUsaElkYNoSolapa(t *testing.T) {
	d := layout.Nuevo(anfitrion(t))
	e := layout.Escena{}
	for i := range 60 {
		e.Nodos = append(e.Nodos, layout.Nodo{ID: fmt.Sprintf("n%02d", i), X: float64(i%10) * 30, Y: float64(i/10) * 30, Ancho: 120, Alto: 60})
		if i > 0 {
			e.Aristas = append(e.Aristas, layout.Arista{Origen: fmt.Sprintf("n%02d", i/2), Destino: fmt.Sprintf("n%02d", i)})
		}
	}
	res, err := d.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Posiciones) != 60 {
		t.Fatalf("movió %d tablas de 60", len(res.Posiciones))
	}
	if s := layout.Solapes(aplicar(e, res.Posiciones)); s != 0 {
		t.Fatalf("%d solapes", s)
	}
}

// RF-107a: el tope es de 200 tablas.
func TestTopeDe200Tablas(t *testing.T) {
	d := layout.Nuevo(ejecutorFalso{err: errors.New("no debe llamarse")})
	e := layout.Escena{}
	for i := range layout.MaxTablas + 1 {
		e.Nodos = append(e.Nodos, layout.Nodo{ID: fmt.Sprintf("n%d", i), Ancho: 10, Alto: 10})
	}
	_, err := d.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo})
	if !validation.Es(err, layout.CodigoTopeSuperado) {
		t.Fatalf("se esperaba %s, hay %v", layout.CodigoTopeSuperado, err)
	}
	// Con 200 exactas sí se calcula.
	e.Nodos = e.Nodos[:layout.MaxTablas]
	d = layout.Nuevo(ejecutorFalso{salida: posicionesEnFila(e)})
	if _, err = d.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo}); err != nil {
		t.Fatalf("200 tablas deben admitirse: %v", err)
	}
}

func TestSolicitudNoValida(t *testing.T) {
	d := layout.Nuevo(ejecutorFalso{err: errors.New("no debe llamarse")})
	casos := map[string]layout.SolicitudDistribucion{
		"modo":                  {Modo: "magica", Alcance: layout.Todo},
		"alcance":               {Modo: layout.Automatica, Alcance: "nada"},
		"seleccion-vacia":       {Modo: layout.Automatica, Alcance: layout.Seleccion},
		"seleccion-desconocida": {Modo: layout.Automatica, Alcance: layout.Seleccion, Seleccion: []string{"ZZ"}},
		"fijado-desconocido":    {Modo: layout.Inteligente, Alcance: layout.Todo, Fijados: []string{"ZZ"}},
	}
	for nombre, s := range casos {
		if _, err := d.Distribuir(t.Context(), cruces(), s); !validation.Es(err, layout.CodigoSolicitudNoValida) {
			t.Errorf("%s: se esperaba %s, hay %v", nombre, layout.CodigoSolicitudNoValida, err)
		}
	}
}

// Recuperación: un fallo del motor se informa con su código y el distribuidor
// sigue sirviendo la petición siguiente.
func TestFalloDelMotorYRecuperacion(t *testing.T) {
	e := cruces()
	roto := layout.Nuevo(ejecutorFalso{err: validation.Nuevo("REN-MOTOR-FALLO", map[string]string{"motivo": "excepcion"})})
	_, err := roto.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo})
	if !validation.Es(err, "REN-MOTOR-FALLO") {
		t.Fatalf("se esperaba REN-MOTOR-FALLO, hay %v", err)
	}
	// Salida que no cubre todos los nodos: se rechaza en lugar de colocar a medias.
	incompleto := layout.Nuevo(ejecutorFalso{salida: []byte(`{"posiciones":{"A":{"x":0,"y":0}}}`)})
	if _, err = incompleto.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo}); !validation.Es(err, "REN-MOTOR-FALLO") {
		t.Fatalf("una salida incompleta debe ser REN-MOTOR-FALLO, hay %v", err)
	}
	real := layout.Nuevo(anfitrion(t))
	if _, err = real.Distribuir(t.Context(), e, layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo}); err != nil {
		t.Fatalf("tras el fallo debe poder distribuirse: %v", err)
	}
}

// La cancelación del contexto llega al motor.
func TestCancelacion(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	d := layout.Nuevo(ejecutorFalso{respetaContexto: true})
	if _, err := d.Distribuir(ctx, cruces(), layout.SolicitudDistribucion{Modo: layout.Automatica, Alcance: layout.Todo}); err == nil {
		t.Fatal("se esperaba un error por contexto cancelado")
	}
}

// ---- ayudas ----

type ejecutorFalso struct {
	salida          []byte
	err             error
	respetaContexto bool
}

func (f ejecutorFalso) Ejecutar(ctx context.Context, _, _ string, _ []byte) ([]byte, error) {
	if f.respetaContexto {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return f.salida, f.err
}

func posicionesEnFila(e layout.Escena) []byte {
	var b strings.Builder
	b.WriteString(`{"posiciones":{`)
	for i, n := range e.Nodos {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `%q:{"x":%d,"y":0}`, n.ID, i*200)
	}
	b.WriteString("}}")
	return []byte(b.String())
}

func contiene(l []string, v string) bool { return slices.Contains(l, v) }

func aplicar(e layout.Escena, p layout.Posiciones) layout.Escena {
	out := layout.Escena{Aristas: e.Aristas}
	for _, n := range e.Nodos {
		if q, ok := p[n.ID]; ok {
			n.X, n.Y = q.X, q.Y
		}
		out.Nodos = append(out.Nodos, n)
	}
	return out
}
