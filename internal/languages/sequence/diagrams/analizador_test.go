package diagrams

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
		"participantes.seq": `participante actor C "Cliente"
participante participante W "Tienda web"
participante participante A "A"
participante participante B "B"
comentario "Participantes declarados, con etiqueta e implícitos"
mensaje C->W sincrono continuo llena "Confirmar"
mensaje W->B sincrono continuo llena "Implícito"
`,
		"mensajes.seq": `participante participante A "A"
participante participante B "B"
mensaje A->B sincrono continuo llena "síncrono"
mensaje B->A respuesta discontinuo llena "respuesta"
mensaje A->B asincrono continuo abierta "abierto"
mensaje B->A respuesta discontinuo abierta "abierto discontinuo"
mensaje A->B sincrono continuo cruz "cruz"
mensaje A->A sincrono continuo llena "a sí mismo"
mensaje A->B sincrono continuo llena ""
`,
		"activaciones.seq": `participante participante U "U"
participante participante A "A"
mensaje U->A sincrono continuo llena + "entrar"
orden +A
mensaje A->U sincrono continuo llena "anidado"
orden -A
mensaje A->U respuesta discontinuo llena - "salir"
`,
		"notas.seq": `participante participante A "A"
participante participante B "B"
nota sobre A "sobre uno"
nota sobre A,B "sobre dos"
nota izquierda A "a la izquierda"
nota derecha B "línea 1\nlínea 2"
`,
		"opt-par.seq": `participante participante A "A"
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
		"critico-break.seq": `participante participante S "S"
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
			if r.Secuencia.Sintaxis != sequence.SintaxisDiagrams {
				t.Fatalf("sintaxis %q", r.Secuencia.Sintaxis)
			}
		})
	}
}

func TestFragmentosAltLoopYPalabraClaveComoParticipante(t *testing.T) {
	t.Parallel()
	r := Analizar(corpus(t, "fragmentos.seq") + "\nloop->>A: participante llamado loop\n")
	got := sequence.Resumen(r.Secuencia)
	for _, w := range []string{"fragmento alt \"válido\"", "rama \"inválido\"", "fragmento loop \"cada línea\"", "mensaje loop->A"} {
		if !strings.Contains(got, w) {
			t.Fatalf("falta %q en:\n%s", w, got)
		}
	}
}

func TestErroresConRangoYRecuperacion(t *testing.T) {
	t.Parallel()
	fuente := corpus(t, "error-linea.seq")
	r := Analizar(fuente)
	if d, ok := sequence.ComprobarDiagnosticos(fuente, r.Diagnosticos); !ok {
		t.Fatalf("diagnóstico mal formado: %+v", d)
	}
	if len(r.Diagnosticos) != 2 {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
	d := r.Diagnosticos[0]
	if d.Codigo != sequence.CodigoLineaNoReconocida || d.Gravedad != dg.Error || d.Clase != dg.Sintaxis {
		t.Fatalf("primer diagnóstico = %+v", d)
	}
	// «esto no es una construcción» empieza tras «participant A\n» (14 unidades).
	if d.Rango.Desde != 14 || d.Rango.Hasta != 14+len([]rune("esto no es una construcción")) {
		t.Fatalf("rango = %+v", *d.Rango)
	}
	// end suelto: se ignora como en v0.0.4, con advertencia.
	if e := r.Diagnosticos[1]; e.Codigo != sequence.CodigoFinSinBloque || e.Gravedad != dg.Advertencia {
		t.Fatalf("segundo diagnóstico = %+v", e)
	}
	// Recuperación: el mensaje posterior se interpreta.
	if m := r.Secuencia.Mensajes(); len(m) != 1 || m[0].Texto != "sigue" {
		t.Fatalf("mensajes = %+v", m)
	}
	if !r.TieneErrores() {
		t.Fatal("TieneErrores = false")
	}
}

func TestBloqueSinCerrarYDesactivacionSobrante(t *testing.T) {
	t.Parallel()
	r := Analizar("alt x\nA->>B: m\ndeactivate B\n")
	var codigos []string
	for _, d := range r.Diagnosticos {
		codigos = append(codigos, d.Codigo)
	}
	if strings.Join(codigos, " ") != sequence.CodigoDesactivacionSinActivar+" "+sequence.CodigoBloqueSinCerrar {
		t.Fatalf("códigos = %v", codigos)
	}
}

func TestAnidamientoAcotado(t *testing.T) {
	t.Parallel()
	fuente := strings.Repeat("loop x\n", sequence.MaxAnidamiento+5) + "A->>B: m\n"
	r := Analizar(fuente)
	n := 0
	for _, d := range r.Diagnosticos {
		if d.Codigo == dg.CodigoTopeSuperado {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("diagnósticos de tope = %d", n)
	}
}

func FuzzAnalizar(f *testing.F) {
	for _, s := range []string{"participant A\nA->>B: x\n", "alt\nelse\nend\nend", "note over : x", "A-->>-B:+", "€😀->>B: 😀"} {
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
		if sequence.Resumen(Analizar(fuente).Secuencia) != sequence.Resumen(r.Secuencia) {
			t.Fatal("no determinista")
		}
	})
}
