package textual

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/text"
)

func corpus(tb testing.TB, nombre string) string {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "corpus", "bpmn", "texto", nombre))
	if err != nil {
		tb.Fatal(err)
	}
	return string(b)
}

func frag(t *testing.T, s string, r Rango) string {
	t.Helper()
	i, err := text.BytesDesdeUTF16(s, r.Desde)
	if err != nil {
		t.Fatal(err)
	}
	j, err := text.BytesDesdeUTF16(s, r.Hasta)
	if err != nil {
		t.Fatal(err)
	}
	return s[i:j]
}

// TestAnalizarPedido sigue la semántica de src/lib/bpmn/parse.ts de
// Diagrams v0.0.4 (PAR-007): carriles en orden de declaración, nodos con tipo
// y etiqueta, flujos con etiqueta opcional.
func TestAnalizarPedido(t *testing.T) {
	f := corpus(t, "pedido.bpmn")
	d := Analizar(f)
	if len(d.Errores) != 0 {
		t.Fatalf("errores: %+v", d.Errores)
	}
	if !slices.Equal(nombresCarril(d), []string{"Cliente", "Ventas"}) {
		t.Errorf("carriles: %v", nombresCarril(d))
	}
	if len(d.Nodos) != 7 || len(d.Flujos) != 6 {
		t.Fatalf("nodos %d, flujos %d", len(d.Nodos), len(d.Flujos))
	}
	gw, _ := d.Nodo("gw")
	if gw.Tipo != "xor" || gw.Etiqueta != "¿Hay existencias?" || gw.Carril != "Ventas" || !gw.EnCarril || !gw.Declarado {
		t.Errorf("gw: %+v", gw)
	}
	if got := frag(t, f, gw.Rango); got != `xor    gw      "¿Hay existencias?"` {
		t.Errorf("rango gw: %q", got)
	}
	if got := frag(t, f, gw.RangoID); got != "gw" {
		t.Errorf("rango id: %q", got)
	}
	fl := d.Flujos[3]
	if fl.Origen != "gw" || fl.Destino != "enviar" || fl.Etiqueta != "sí" || !fl.ConEtiqueta {
		t.Errorf("flujo: %+v", fl)
	}
	if got := frag(t, f, fl.Rango); got != `gw -> enviar : "sí"` {
		t.Errorf("rango flujo: %q", got)
	}
	if got := frag(t, f, fl.RangoDestino); got != "enviar" {
		t.Errorf("rango destino: %q", got)
	}
}

func nombresCarril(d *Documento) []string {
	var out []string
	for _, c := range d.Carriles {
		out = append(out, c.Nombre)
	}
	return out
}

func TestSemanticaDeReferencia(t *testing.T) {
	f := "// comentario\n# otro\na -> b\nTASK b \"Bee\"\nlane 'L1'\nuser a\nfoo bar baz\nlane L1\nend z 'Fin'\n"
	d := Analizar(f)
	// Los extremos de un flujo se crean como tareas sin carril; una
	// declaración posterior cambia tipo, etiqueta y carril.
	a, _ := d.Nodo("a")
	if a.Tipo != "user" || a.Etiqueta != "a" || a.Carril != "L1" || !a.EnCarril {
		t.Errorf("a: %+v", a)
	}
	b, _ := d.Nodo("b")
	if b.Tipo != "task" || b.Etiqueta != "Bee" || b.EnCarril {
		t.Errorf("b: %+v", b)
	}
	// Un carril repetido no se duplica.
	if !slices.Equal(nombresCarril(d), []string{"L1"}) {
		t.Errorf("carriles: %v", nombresCarril(d))
	}
	// «foo» no es un tipo: línea no reconocida, con su rango y su línea.
	if len(d.Errores) != 1 || d.Errores[0].Motivo != MotivoLinea || d.Errores[0].Linea != 7 || frag(t, f, d.Errores[0].Rango) != "foo bar baz" {
		t.Errorf("errores: %+v", d.Errores)
	}
	if z, _ := d.Nodo("z"); z.Etiqueta != "Fin" || z.Tipo != "end" {
		t.Errorf("z: %+v", z)
	}
	// El orden de los nodos es el de su primera aparición.
	var ids []string
	for _, n := range d.Nodos {
		ids = append(ids, n.ID)
	}
	if !slices.Equal(ids, []string{"a", "b", "z"}) {
		t.Errorf("orden: %v", ids)
	}
}

func TestRamaSinDestino(t *testing.T) {
	f := corpus(t, "rama-sin-destino.bpmn")
	d := Analizar(f)
	if len(d.Errores) != 1 || d.Errores[0].Motivo != MotivoSinDestino || frag(t, f, d.Errores[0].Rango) != `gw -> : "no"` {
		t.Fatalf("errores: %+v", d.Errores)
	}
	if len(d.Flujos) != 3 {
		t.Errorf("flujos: %+v", d.Flujos)
	}
	// Recuperación: con el destino restituido no hay errores.
	d = Analizar(strings.Replace(f, `gw -> : "no"`, `gw -> fin : "no"`, 1))
	if len(d.Errores) != 0 || len(d.Flujos) != 4 {
		t.Errorf("tras restituir: %+v", d)
	}
}

func TestRangosUTF16(t *testing.T) {
	f := "lane \"ñ😀\"\n  task t \"😀😀\"\nt -> u\n"
	d := Analizar(f)
	n, _ := d.Nodo("t")
	if frag(t, f, n.Rango) != `task t "😀😀"` || frag(t, f, d.Carriles[0].Rango) != `lane "ñ😀"` {
		t.Errorf("rangos: %+v", n)
	}
	if frag(t, f, d.Flujos[0].RangoOrigen) != "t" {
		t.Errorf("origen: %+v", d.Flujos[0])
	}
}

func TestEmitirIdaYVuelta(t *testing.T) {
	for _, f := range []string{corpus(t, "pedido.bpmn"), "a -> b\nlane \"X Y\"\n  script s \"\"\nb -> s : 'con \"comillas\"'\n"} {
		d := Analizar(f)
		s, err := Emitir(d)
		if err != nil {
			t.Fatal(err)
		}
		e := Analizar(s)
		if len(e.Errores) != 0 || !Equivalentes(d, e) {
			t.Errorf("ida y vuelta:\n%s\n---\n%s", f, s)
		}
		// Emitir es estable.
		s2, _ := Emitir(e)
		if s2 != s {
			t.Errorf("no estable:\n%s\n---\n%s", s, s2)
		}
	}
}

func TestEmitirRechaza(t *testing.T) {
	malos := []*Documento{
		{Nodos: []Nodo{{ID: "con espacio", Tipo: "task"}}},
		{Nodos: []Nodo{{ID: "a", Tipo: "inventado"}}},
		{Nodos: []Nodo{{ID: "a", Tipo: "task", Etiqueta: "x\ny"}}},
		{Flujos: []Flujo{{Origen: "a", Destino: ""}}},
		{Carriles: []Carril{{Nombre: "a\nb"}}},
	}
	for _, d := range malos {
		if _, err := Emitir(d); err == nil {
			t.Errorf("aceptado: %+v", d)
		}
	}
}

// FuzzAnalizarEmitir: el analizador nunca entra en pánico, sus rangos están
// dentro de la fuente y lo que emite se vuelve a leer igual.
func FuzzAnalizarEmitir(f *testing.F) {
	f.Add(corpus(f, "pedido.bpmn"))
	f.Add(corpus(f, "rama-sin-destino.bpmn"))
	f.Add("lane \"\"\nxor x ''\nx -> y : \"\"")
	f.Fuzz(func(t *testing.T, s string) {
		d := Analizar(s)
		n := text.LongitudUTF16(s)
		for _, x := range d.Nodos {
			if x.Rango.Hasta > n || x.Rango.Desde > x.Rango.Hasta {
				t.Fatalf("rango: %+v", x)
			}
		}
		for _, e := range d.Errores {
			if e.Rango.Hasta > n {
				t.Fatalf("rango: %+v", e)
			}
		}
		out, err := Emitir(d)
		if err != nil {
			return
		}
		if e := Analizar(out); len(e.Errores) != 0 || !Equivalentes(d, e) {
			t.Fatalf("ida y vuelta:\n%q\n%q", s, out)
		}
	})
}
