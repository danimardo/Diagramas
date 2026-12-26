package sequence

import (
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

func valida(t *testing.T, e diagrams.Escena) {
	t.Helper()
	e.Estado = diagrams.Vigente
	if err := e.Validar(); err != nil {
		t.Fatalf("escena no válida: %v", err)
	}
}

func elemento(e diagrams.Escena, id diagrams.ID) (diagrams.Elemento, bool) {
	for _, el := range e.Elementos {
		if el.ID == id {
			return el, true
		}
	}
	return diagrams.Elemento{}, false
}

func TestEscenaDelModelo(t *testing.T) {
	t.Parallel()
	s := modeloPrueba()
	e, err := EscenaDe(s)
	if err != nil {
		t.Fatal(err)
	}
	valida(t, e)
	u, ok1 := elemento(e, "participante:U")
	a, ok2 := elemento(e, "participante:A")
	if !ok1 || !ok2 || u.Tipo != "participante-actor" || a.Tipo != "participante-participante" || u.Geometria.X >= a.Geometria.X {
		t.Fatalf("participantes: %+v %+v", u, a)
	}
	if _, ok := elemento(e, "linea-de-vida:A"); !ok {
		t.Fatal("falta la línea de vida")
	}
	// Mensajes en orden vertical, de línea de vida a línea de vida.
	if len(e.Relaciones) != 3 {
		t.Fatalf("relaciones = %d", len(e.Relaciones))
	}
	for i, r := range e.Relaciones {
		if i > 0 && r.Puntos[0].Y <= e.Relaciones[i-1].Puntos[0].Y {
			t.Fatalf("mensaje %d fuera de orden", i)
		}
		if r.Origen.Tipo() != "linea-de-vida" || r.Rango == nil {
			t.Fatalf("relación %+v", r)
		}
	}
	if e.Relaciones[2].Tipo != "mensaje-respuesta" || e.Relaciones[2].Estilo != "discontinuo-llena" {
		t.Fatalf("tercer mensaje %+v", e.Relaciones[2])
	}
	if et, ok := elemento(e, "etiqueta-mensaje:1"); !ok || et.Etiqueta != "entrar" {
		t.Fatalf("etiqueta %+v", et)
	}
	n := 0
	for _, el := range e.Elementos {
		if el.Tipo == "activacion" {
			n++
			if el.Padre != "linea-de-vida:A" || el.Geometria.Alto <= 0 {
				t.Fatalf("activación %+v", el)
			}
		}
	}
	if n != 2 {
		t.Fatalf("activaciones = %d", n)
	}
	if nota, ok := elemento(e, "nota:1"); !ok || nota.Tipo != "nota-sobre" || nota.Etiqueta != "n" {
		t.Fatalf("nota %+v", nota)
	}
	if e.Limites.Ancho <= 0 || e.Limites.Alto <= 0 {
		t.Fatalf("límites %+v", e.Limites)
	}
}

// PAR-006 (001): las ramas de alt y la repetición loop se distinguen.
func TestEscenaDistingueAltYLoop(t *testing.T) {
	t.Parallel()
	s := &Secuencia{}
	s.Asegurar("A", Pos{})
	s.Asegurar("B", Pos{})
	s.Pasos = []Paso{
		&Fragmento{Tipo: FragmentoAlt, Condicion: "hay", Pasos: []Paso{&Mensaje{Origen: "A", Destino: "B"}}, Ramas: []*Rama{{Condicion: "no hay", Pasos: []Paso{&Mensaje{Origen: "B", Destino: "A"}}}}},
		&Fragmento{Tipo: FragmentoLoop, Condicion: "cada minuto", Pasos: []Paso{&Mensaje{Origen: "A", Destino: "B"}}},
	}
	e, err := EscenaDe(s)
	if err != nil {
		t.Fatal(err)
	}
	valida(t, e)
	alt, _ := elemento(e, "fragmento:1")
	loop, _ := elemento(e, "fragmento:2")
	if alt.Tipo != "fragmento-alt" || alt.Etiqueta != "hay" || loop.Tipo != "fragmento-loop" || loop.Etiqueta != "cada minuto" {
		t.Fatalf("fragmentos %+v %+v", alt, loop)
	}
	ramas := 0
	for _, el := range e.Elementos {
		if el.Tipo == "rama" {
			ramas++
			if el.Padre != alt.ID || el.Etiqueta != "no hay" {
				t.Fatalf("rama %+v", el)
			}
		}
	}
	if ramas != 1 {
		t.Fatalf("ramas = %d", ramas)
	}
}

// PAR-032 (T023): opt y par se distinguen en la escena.
func TestEscenaDistingueOptYPar(t *testing.T) {
	t.Parallel()
	s := &Secuencia{}
	s.Asegurar("A", Pos{})
	s.Asegurar("B", Pos{})
	s.Pasos = []Paso{
		&Fragmento{Tipo: FragmentoOpt, Condicion: "c", Pasos: []Paso{&Mensaje{Origen: "A", Destino: "B"}}},
		&Fragmento{Tipo: FragmentoPar, Pasos: []Paso{&Mensaje{Origen: "A", Destino: "B"}}, Ramas: []*Rama{{Pasos: []Paso{&Mensaje{Origen: "B", Destino: "A"}}}}},
	}
	e, err := EscenaDe(s)
	if err != nil {
		t.Fatal(err)
	}
	valida(t, e)
	f1, _ := elemento(e, "fragmento:1")
	f2, _ := elemento(e, "fragmento:2")
	if f1.Tipo != "fragmento-opt" || f1.Etiqueta != "c" || f2.Tipo != "fragmento-par" {
		t.Fatalf("fragmentos %+v %+v", f1, f2)
	}
	if r, ok := elemento(e, "rama:2.1"); !ok || r.Padre != "fragmento:2" || r.Geometria.Y <= f2.Geometria.Y {
		t.Fatalf("rama %+v", r)
	}
	if f1.Geometria.Y+f1.Geometria.Alto > f2.Geometria.Y {
		t.Fatal("los fragmentos se solapan")
	}
}

func TestEscenaConstruccionesPlantUMLYVacia(t *testing.T) {
	t.Parallel()
	s := &Secuencia{Titulo: "T", Numeracion: true}
	s.Asegurar("A b", Pos{})
	s.Asegurar("C", Pos{})
	s.Cajas = []*Caja{{Etiqueta: "k", Participantes: []string{"A b", "C"}}}
	s.Pasos = []Paso{
		&Divisor{Texto: "d"}, &Retardo{}, &Comentario{Texto: "x"},
		&Fragmento{Tipo: FragmentoRef, Condicion: "r", Participantes: []string{"C"}},
		&Nota{Posicion: NotaIzquierda, Participantes: []string{"A b"}, Texto: "larga\nnota"},
		&Mensaje{Origen: "C", Destino: "C", Texto: "yo"},
	}
	e, err := EscenaDe(s)
	if err != nil {
		t.Fatal(err)
	}
	valida(t, e)
	for _, id := range []diagrams.ID{"titulo:1", "caja:1", "divisor:1", "retardo:1", "fragmento:1", "participante:A%20b"} {
		if _, ok := elemento(e, id); !ok {
			t.Errorf("falta %s", id)
		}
	}
	if et, _ := elemento(e, "etiqueta-mensaje:1"); !strings.HasPrefix(et.Etiqueta, "1 ") {
		t.Errorf("numeración: %q", et.Etiqueta)
	}
	for _, el := range e.Elementos {
		if el.Geometria.X < 0 {
			t.Errorf("geometría negativa: %+v", el)
		}
	}
	if len(e.Relaciones[0].Puntos) != 4 {
		t.Errorf("mensaje a sí mismo con %d puntos", len(e.Relaciones[0].Puntos))
	}
	vacia, err := EscenaDe(&Secuencia{})
	if err != nil || vacia.Limites.Ancho <= 0 {
		t.Fatalf("vacía: %+v %v", vacia, err)
	}
}

func TestEscenaTope(t *testing.T) {
	t.Parallel()
	s := &Secuencia{}
	for range diagrams.MaxElementos / 2 {
		s.Pasos = append(s.Pasos, &Mensaje{Origen: "A", Destino: "B"})
	}
	s.Asegurar("A", Pos{})
	s.Asegurar("B", Pos{})
	_, err := EscenaDe(s)
	if !validation.Es(err, diagrams.CodigoTopeSuperado) {
		t.Fatalf("err = %v", err)
	}
}
