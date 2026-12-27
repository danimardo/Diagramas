package bpmn

import (
	"bytes"
	"slices"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/diagrams/canonico"
)

func escenaDe(t *testing.T, fuente string) diagrams.Escena {
	t.Helper()
	m, _ := analizar(t, fuente)
	if m == nil {
		t.Fatal("sin modelo")
	}
	e := Escena(m)
	e.Estado = diagrams.Vigente
	if err := e.Validar(); err != nil {
		t.Fatalf("escena no válida: %v", err)
	}
	return e
}

func elementoDe(t *testing.T, e diagrams.Escena, id diagrams.ID) diagrams.Elemento {
	t.Helper()
	for _, x := range e.Elementos {
		if x.ID == id {
			return x
		}
	}
	t.Fatalf("falta %s", id)
	return diagrams.Elemento{}
}

func relacionDe(e diagrams.Escena, id diagrams.ID) (diagrams.Relacion, bool) {
	for _, r := range e.Relaciones {
		if r.ID == id {
			return r, true
		}
	}
	return diagrams.Relacion{}, false
}

func dentro(a, b diagrams.Rect) bool {
	return a.X >= b.X && a.Y >= b.Y && a.X+a.Ancho <= b.X+b.Ancho && a.Y+a.Alto <= b.Y+b.Alto
}

func TestEscenaCarrilesComoContenedores(t *testing.T) {
	e := escenaDe(t, corpus(t, "pedido.bpmn"))
	part := elementoDe(t, e, "participante:Participante_Tienda")
	ventas := elementoDe(t, e, "carril:Carril_Ventas")
	almacen := elementoDe(t, e, "carril:Carril_Almacen")
	if part.Tipo != "participante" || part.Etiqueta != "Tienda" || ventas.Padre != part.ID || almacen.Padre != part.ID || ventas.Tipo != "carril" {
		t.Errorf("contenedores: %+v %+v", part, ventas)
	}
	// Un proceso con participante no tiene contenedor propio.
	for _, x := range e.Elementos {
		if x.ID.Tipo() == "proceso" {
			t.Errorf("contenedor de proceso sobrante: %s", x.ID)
		}
	}
	if ventas.Geometria.Y >= almacen.Geometria.Y {
		t.Error("los carriles no siguen el orden de declaración")
	}
	for id, carril := range map[diagrams.ID]diagrams.Elemento{"nodo:Inicio": ventas, "nodo:Decision": ventas, "nodo:Enviar": almacen} {
		n := elementoDe(t, e, id)
		if n.Padre != carril.ID || !dentro(n.Geometria, carril.Geometria) || !dentro(carril.Geometria, part.Geometria) {
			t.Errorf("%s: %+v fuera de %+v", id, n, carril)
		}
	}
	d := elementoDe(t, e, "nodo:Decision")
	if d.Tipo != string(TipoCompuertaExclusiva) || d.Etiqueta != "¿Hay existencias?" || d.Rango == nil {
		t.Errorf("compuerta: %+v", d)
	}
	r, ok := relacionDe(e, "flujo:F3")
	if !ok || r.Origen != "nodo:Decision" || r.Destino != "nodo:Enviar" || r.Tipo != "flujo-secuencia" || len(r.Puntos) != 0 || r.Rango == nil {
		t.Errorf("flujo: %+v", r)
	}
	// Las ramas van de izquierda a derecha.
	if elementoDe(t, e, "nodo:Inicio").Geometria.X >= d.Geometria.X || d.Geometria.X >= elementoDe(t, e, "nodo:Enviar").Geometria.X {
		t.Error("la distribución no sigue los flujos")
	}
}

func TestEscenaGeometriaDI(t *testing.T) {
	e := escenaDe(t, corpus(t, "di.bpmn"))
	if g := elementoDe(t, e, "nodo:Tarea").Geometria; g != (diagrams.Rect{X: 240, Y: 80, Ancho: 100, Alto: 80}) {
		t.Errorf("geometría: %+v", g)
	}
	r, _ := relacionDe(e, "flujo:F1")
	if !slices.Equal(r.Puntos, []diagrams.Punto{{X: 188, Y: 120}, {X: 240, Y: 120}}) {
		t.Errorf("puntos: %+v", r.Puntos)
	}
	p := elementoDe(t, e, "proceso:Proceso_DI")
	for _, id := range []diagrams.ID{"nodo:Inicio", "nodo:Tarea", "nodo:Fin"} {
		if n := elementoDe(t, e, id); n.Padre != p.ID || !dentro(n.Geometria, p.Geometria) {
			t.Errorf("%s fuera del proceso", id)
		}
	}
}

func TestEscenaRamaSinDestinoNoSeDibuja(t *testing.T) {
	e := escenaDe(t, corpus(t, "rama-sin-destino.bpmn"))
	if _, ok := relacionDe(e, "flujo:F3"); ok {
		t.Error("la rama sin destino no debe ser relación")
	}
	if _, ok := relacionDe(e, "flujo:F2"); !ok {
		t.Error("se perdió F2")
	}
	elementoDe(t, e, "carril:Carril_B")
}

func TestEscenaColaboracionYSubprocesos(t *testing.T) {
	e := escenaDe(t, corpus(t, "colaboracion.bpmn"))
	env, emb, prep := elementoDe(t, e, "nodo:Envolver"), elementoDe(t, e, "nodo:Embalar"), elementoDe(t, e, "nodo:Preparar")
	if env.Padre != emb.ID || emb.Padre != prep.ID || !dentro(env.Geometria, emb.Geometria) || !dentro(emb.Geometria, prep.Geometria) {
		t.Errorf("subprocesos: %+v %+v %+v", env, emb, prep)
	}
	caja := elementoDe(t, e, "carril:Carril_Caja")
	if caja.Padre != "carril:Carril_Atencion" || elementoDe(t, e, "nodo:Facturar").Padre != caja.ID {
		t.Errorf("carril anidado: %+v", caja)
	}
	if !dentro(caja.Geometria, elementoDe(t, e, "carril:Carril_Atencion").Geometria) {
		t.Error("el carril hijo no está dentro del padre")
	}
	m2, ok := relacionDe(e, "flujo:M2")
	if !ok || m2.Tipo != "flujo-mensaje" || m2.Destino != "participante:P_Cliente" {
		t.Errorf("mensaje: %+v", m2)
	}
	if elementoDe(t, e, "nodo:Enviar_Pedido").Padre != "participante:P_Cliente" {
		t.Error("el nodo sin carril cuelga del participante")
	}
}

func TestEscenaTextual(t *testing.T) {
	e := escenaDe(t, corpus(t, "texto/pedido.bpmn"))
	if p := elementoDe(t, e, "proceso:principal"); p.Tipo != "proceso" {
		t.Errorf("proceso: %+v", p)
	}
	if gw := elementoDe(t, e, "nodo:gw"); gw.Padre != "carril:Ventas" || gw.Tipo != string(TipoCompuertaExclusiva) {
		t.Errorf("gw: %+v", gw)
	}
	if r, ok := relacionDe(e, "flujo:gw->enviar"); !ok || r.Origen != "nodo:gw" {
		t.Errorf("flujo: %+v", r)
	}
	// Nombre de carril con espacio: identificador sin espacios.
	e = escenaDe(t, "lane \"Mi carril\"\n task a\n")
	elementoDe(t, e, "carril:Mi%20carril")
}

func TestEscenaDeterminista(t *testing.T) {
	for _, n := range []string{"pedido.bpmn", "colaboracion.bpmn", "di.bpmn", "texto/pedido.bpmn"} {
		f := corpus(t, n)
		a, _ := canonico.Serializar(escenaDe(t, f))
		b, _ := canonico.Serializar(escenaDe(t, f))
		if !bytes.Equal(a, b) {
			t.Errorf("%s: escena no determinista", n)
		}
	}
}

func TestIDEscenaLargo(t *testing.T) {
	largo := make([]byte, 400)
	for i := range largo {
		largo[i] = 'a'
	}
	a, b := idEscena("nodo", string(largo)), idEscena("nodo", string(largo)+"b")
	if !a.Valido() || !b.Valido() || a == b {
		t.Errorf("ids: %s %s", a, b)
	}
}
