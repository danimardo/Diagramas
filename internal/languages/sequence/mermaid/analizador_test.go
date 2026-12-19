package mermaid

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	dg "diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
)

func corpus(t *testing.T, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "corpus", "secuencias", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAnalizarCorpus(t *testing.T) {
	t.Parallel()
	casos := map[string]string{
		"participantes.mmd": `participante actor C "Cliente"
participante participante W "Tienda web"
participante participante A "A"
participante participante B "B"
mensaje C->W sincrono continuo llena "Confirmar"
mensaje W->B sincrono continuo llena "Implícito"
`,
		"tipos-participante.mmd": `participante participante A "A"
participante actor U "U"
participante base-de-datos D "D"
participante cola Q "Q"
participante entidad E "E"
mensaje U->A sincrono continuo llena "pedir"
mensaje A->D sincrono continuo llena "leer"
mensaje A->Q asincrono continuo abierta "publicar"
mensaje A->E sincrono continuo llena "tocar"
`,
		"mensajes.mmd": `participante participante A "A"
participante participante B "B"
mensaje A->B sincrono continuo llena "síncrono"
mensaje B->A respuesta discontinuo llena "respuesta"
mensaje A->B asincrono continuo abierta "asíncrono"
mensaje A->B respuesta discontinuo abierta "asíncrono discontinuo"
mensaje A->B sincrono continuo ninguna "sin punta"
mensaje A->B respuesta discontinuo ninguna "sin punta discontinuo"
mensaje A->B sincrono continuo cruz "cruz"
mensaje A->B respuesta discontinuo cruz "cruz discontinua"
mensaje A->B sincrono continuo doble "doble"
mensaje A->A sincrono continuo llena "a sí mismo"
`,
		"activaciones.mmd": `participante participante U "U"
participante participante A "A"
mensaje U->A sincrono continuo llena + "entrar"
orden +A
mensaje A->U sincrono continuo llena "anidado"
orden -A
mensaje A->U respuesta discontinuo llena - "salir"
`,
		"notas.mmd": `participante participante A "A"
participante participante B "B"
nota sobre A "sobre uno"
nota sobre A,B "sobre dos"
nota izquierda A "a la izquierda"
nota derecha B "a la derecha"
`,
		"opt-par.mmd": `participante participante A "A"
participante participante B "B"
participante participante C "C"
fragmento opt "con caché"
  mensaje A->B sincrono continuo llena "leer caché"
fin
fragmento par "en paralelo"
  mensaje A->B sincrono continuo llena "uno"
rama ""
  mensaje A->C sincrono continuo llena "dos"
fin
`,
		"critico-break.mmd": `participante participante S "S"
participante participante D "D"
fragmento critical "conectar"
  mensaje S->D sincrono continuo llena "abrir"
rama "tiempo agotado"
  mensaje S->S sincrono continuo llena "registrar"
fin
fragmento break "fallo"
  mensaje S->D respuesta discontinuo llena "cancelar"
fin
`,
		"numeracion.mmd": `numeracion
participante participante A "A"
participante participante B "B"
mensaje A->B sincrono continuo llena "uno"
mensaje B->A respuesta discontinuo llena "dos"
`,
		"cajas.mmd": `caja "Interno" A,B
participante participante A "A"
participante participante B "B"
participante participante C "C"
mensaje A->B sincrono continuo llena "dentro"
mensaje B->C sincrono continuo llena "fuera"
`,
		"estilos.mmd": `caja "Coloreada" C
participante participante A "A"
participante participante B "B"
participante participante C "C"
fragmento resaltado ""
  mensaje A->B sincrono continuo llena "resaltado"
fin
mensaje B->C sincrono continuo llena "sigue"
`,
		"comentarios.mmd": `titulo "Saludo"
participante participante A "A"
participante participante B "B"
comentario "comentario"
mensaje A->B sincrono continuo llena "hola"
`,
	}
	for nombre, want := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			r := Analizar(corpus(t, nombre))
			if len(r.Diagnosticos) != 0 {
				t.Fatalf("diagnósticos inesperados: %+v", r.Diagnosticos)
			}
			if got := sequence.Resumen(r.Secuencia); got != want {
				t.Fatalf("resumen:\n%s\nquiero:\n%s", got, want)
			}
		})
	}
}

func TestColoresSeConservanEnElModelo(t *testing.T) {
	t.Parallel()
	r := Analizar(corpus(t, "estilos.mmd"))
	f, ok := r.Secuencia.Pasos[0].(*sequence.Fragmento)
	if !ok || f.Color != "rgb(200, 220, 255)" {
		t.Fatalf("rect = %+v", r.Secuencia.Pasos[0])
	}
	if c := r.Secuencia.Cajas[0]; c.Color != "rgba(147, 112, 219, 0.2)" {
		t.Fatalf("caja = %+v", *c)
	}
}

func TestNotaMultilineaYActivacionConEspacios(t *testing.T) {
	t.Parallel()
	r := Analizar("sequenceDiagram\nA ->> + B: x\nNote over A: uno<br>dos<br/>tres\nB -->> - A: y\n")
	got := sequence.Resumen(r.Secuencia)
	for _, w := range []string{`mensaje A->B sincrono continuo llena + "x"`, `nota sobre A "uno\ndos\ntres"`, `mensaje B->A respuesta discontinuo llena - "y"`} {
		if !strings.Contains(got, w) {
			t.Fatalf("falta %q en:\n%s", w, got)
		}
	}
}

func TestErrores(t *testing.T) {
	t.Parallel()
	fuente := corpus(t, "error-linea.mmd")
	r := Analizar(fuente)
	if d, ok := sequence.ComprobarDiagnosticos(fuente, r.Diagnosticos); !ok {
		t.Fatalf("diagnóstico mal formado: %+v", d)
	}
	if len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != sequence.CodigoLineaNoReconocida || r.Diagnosticos[0].Gravedad != dg.Error {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
	if m := r.Secuencia.Mensajes(); len(m) != 1 {
		t.Fatalf("no se recuperó tras el error: %+v", m)
	}
	casos := map[string]string{
		"participant A\nA->>B: x\n":         sequence.CodigoFaltaCabecera,
		"sequenceDiagram\nend\n":             sequence.CodigoFinSinBloque,
		"sequenceDiagram\nelse x\n":          sequence.CodigoRamaSinBloque,
		"sequenceDiagram\nloop x\n":          sequence.CodigoBloqueSinCerrar,
		"sequenceDiagram\nA->>B\n":           sequence.CodigoSinTexto,
		"sequenceDiagram\ndeactivate A\n":    sequence.CodigoDesactivacionSinActivar,
		"sequenceDiagram\nA-|\\B: medio\n":   sequence.CodigoFlechaNoAdmitida,
	}
	for fuente, codigo := range casos {
		r := Analizar(fuente)
		if len(r.Diagnosticos) == 0 || r.Diagnosticos[0].Codigo != codigo {
			t.Errorf("%q: diagnósticos = %+v, quiero %s", fuente, r.Diagnosticos, codigo)
		}
	}
}

func TestActivacionTrasFlechaNoEsCruz(t *testing.T) {
	t.Parallel()
	// mermaid 13 (MIGRATION, D875): «-» tras la flecha es el atajo.
	r := Analizar("sequenceDiagram\nJohn->>+John: a\nJohn-->>-xAlice: hi\n")
	m := r.Secuencia.Mensajes()
	if len(m) != 2 || m[1].Destino != "xAlice" || !m[1].Desactiva || m[1].Punta != sequence.PuntaLlena {
		t.Fatalf("mensajes = %+v", m)
	}
}

func FuzzAnalizar(f *testing.F) {
	for _, s := range []string{"sequenceDiagram\nA->>B: x\n", "sequenceDiagram\nbox x\nparticipant A\nend\n", "sequenceDiagram\nparticipant A@{ \"type\": \"queue\" }\n", "sequenceDiagram\nA<<-->>B:😀"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, fuente string) {
		r := Analizar(fuente)
		if r.Secuencia == nil {
			t.Fatal("secuencia nil")
		}
		if d, ok := sequence.ComprobarDiagnosticos(fuente, r.Diagnosticos); !ok {
			t.Fatalf("diagnóstico mal formado: %+v", d)
		}
	})
}
