package canonico

import (
	"math"
	"testing"

	"diagramas/internal/diagrams"
)

func escenaDePrueba(orden bool, cero float64, x float64) diagrams.Escena {
	a := diagrams.Elemento{ID: "tabla:a", Tipo: "tabla", Geometria: diagrams.Rect{X: cero, Y: 0, Ancho: x, Alto: 40}, Estilo: "superficie", Etiqueta: "a<b>", Rango: &diagrams.Rango{Desde: 0, Hasta: 10}}
	b := diagrams.Elemento{ID: "tabla:b", Tipo: "tabla", Geometria: diagrams.Rect{X: 200, Ancho: 100, Alto: 40}, Estilo: "superficie"}
	els := []diagrams.Elemento{a, b}
	if !orden {
		els = []diagrams.Elemento{b, a}
	}
	return diagrams.Escena{
		DocumentoID: "d1", Revision: 3, Estado: diagrams.Vigente,
		Motor:     diagrams.MotorInfo{Nombre: "prueba", Version: "1.0.0"},
		Elementos: els,
		Relaciones: []diagrams.Relacion{
			{ID: "ref:a-b", Tipo: "referencia", Origen: "tabla:a", Destino: "tabla:b", Puntos: []diagrams.Punto{{X: 100, Y: 20}, {X: 200, Y: 20}}, Estilo: "borde"},
		},
		Limites: diagrams.Rect{Ancho: 300, Alto: 40},
	}
}

// T006, RF-103: dos renderizados iguales dan bytes idénticos aunque cambie el
// orden de producción, el signo del cero o decimales por debajo de 0,001.
func TestDosRenderizadosIgualesDanBytesIdenticos(t *testing.T) {
	a, err := Serializar(escenaDePrueba(true, 0, 100.0001))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Serializar(escenaDePrueba(false, math.Copysign(0, -1), 100.0004))
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatalf("distintos:\n%s\n%s", a, b)
	}
	esperado := `{"documentoId":"d1","revision":3,"estado":"vigente","motor":{"nombre":"prueba","version":"1.0.0"},` +
		`"elementos":[{"id":"tabla:a","tipo":"tabla","geometria":{"x":0,"y":0,"ancho":100,"alto":40},"estilo":"superficie","etiqueta":"a<b>","rango":{"desde":0,"hasta":10}},` +
		`{"id":"tabla:b","tipo":"tabla","geometria":{"x":200,"y":0,"ancho":100,"alto":40},"estilo":"superficie"}],` +
		`"relaciones":[{"id":"ref:a-b","tipo":"referencia","origen":"tabla:a","destino":"tabla:b","puntos":[{"x":100,"y":20},{"x":200,"y":20}],"estilo":"borde"}],` +
		`"limites":{"x":0,"y":0,"ancho":300,"alto":40}}`
	if string(a) != esperado {
		t.Fatalf("forma canónica:\n%s\n%s", a, esperado)
	}
}

func TestRedondeoATresDecimales(t *testing.T) {
	e := escenaDePrueba(true, 0, 12.34567)
	e.Elementos[0].Geometria.Y = -0.0001
	got, err := Serializar(e)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"ancho":12.346`, `"y":0,`} {
		if !contiene(string(got), s) {
			t.Fatalf("falta %s en %s", s, got)
		}
	}
}

func TestRechazaNoFinitos(t *testing.T) {
	e := escenaDePrueba(true, 0, math.NaN())
	if _, err := Serializar(e); err == nil {
		t.Fatal("NaN no tiene forma canónica")
	}
	e = escenaDePrueba(true, 0, math.Inf(1))
	if _, err := Serializar(e); err == nil {
		t.Fatal("Inf no tiene forma canónica")
	}
}

func TestNoModificaLaEscena(t *testing.T) {
	e := escenaDePrueba(false, 0, 100)
	if _, err := Serializar(e); err != nil {
		t.Fatal(err)
	}
	if e.Elementos[0].ID != "tabla:b" {
		t.Fatal("ordenar no debe cambiar la escena de quien llama")
	}
}

func contiene(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
