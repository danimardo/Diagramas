package history

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"diagramas/internal/validation"
)

// 002 T010 y T030 (R1-02): deshacer persistente por documento con grupo
// global, origen, ámbito y huella del complemento.

func entrada(doc, grupo, datos string) EntradaDeshacer {
	return EntradaDeshacer{DocumentoID: doc, Grupo: grupo, Origen: "codigo", Ambito: AmbitoDocumento, Datos: []byte(datos)}
}

func TestDeshacerYRehacerPersisten(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	ctx := t.Context()
	if err := h.IniciarDeshacer(ctx, "d1", AmbitoDocumento, []byte("v0")); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if err := h.RegistrarEstado(ctx, entrada("d1", fmt.Sprintf("g%d", i), fmt.Sprintf("v%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	e, err := h.Deshacer(ctx, "d1", AmbitoDocumento)
	if err != nil || string(e.Datos) != "v2" {
		t.Fatalf("deshacer: %q %v", e.Datos, err)
	}
	if e, err = h.Deshacer(ctx, "d1", AmbitoDocumento); err != nil || string(e.Datos) != "v1" {
		t.Fatalf("deshacer dos veces: %q %v", e.Datos, err)
	}
	if e, err = h.Rehacer(ctx, "d1", AmbitoDocumento); err != nil || string(e.Datos) != "v2" {
		t.Fatalf("rehacer: %q %v", e.Datos, err)
	}
	// Una edición nueva tras deshacer descarta la rama de rehacer.
	if err = h.RegistrarEstado(ctx, entrada("d1", "g4", "v2b")); err != nil {
		t.Fatal(err)
	}
	if _, err = h.Rehacer(ctx, "d1", AmbitoDocumento); !validation.Es(err, CodigoSinHistorial) {
		t.Fatalf("sin nada que rehacer: %v", err)
	}
	for range 3 {
		if _, err = h.Deshacer(ctx, "d1", AmbitoDocumento); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = h.Deshacer(ctx, "d1", AmbitoDocumento); !validation.Es(err, CodigoSinHistorial) {
		t.Fatalf("al llegar al principio: %v", err)
	}
}

func TestOrigenYAmbitoValidados(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	e := entrada("d1", "g", "x")
	e.Origen = "otro"
	if err := h.RegistrarEstado(t.Context(), e); !validation.Es(err, CodigoEntradaNoValida) {
		t.Fatalf("origen desconocido: %v", err)
	}
	e = entrada("d1", "g", "x")
	e.Ambito = "otro"
	if err := h.RegistrarEstado(t.Context(), e); !validation.Es(err, CodigoEntradaNoValida) {
		t.Fatalf("ámbito desconocido: %v", err)
	}
}

// Mover 20 tablas en el lienzo es un solo grupo del complemento: se deshace
// de una vez y no toca el deshacer del código.
func TestComplementoSeDeshaceComoUnGrupo(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	ctx := t.Context()
	posiciones := func(desplazamiento int) []byte {
		var b strings.Builder
		b.WriteString(`{"formato":1,"posiciones":{`)
		for i := range 20 {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, `"t%d":{"x":%d,"y":0}`, i, i*100+desplazamiento)
		}
		b.WriteString("}}")
		return []byte(b.String())
	}
	if err := h.IniciarDeshacer(ctx, "d1", AmbitoComplemento, posiciones(0)); err != nil {
		t.Fatal(err)
	}
	if err := h.IniciarDeshacer(ctx, "d1", AmbitoDocumento, []byte("Table t0 {}")); err != nil {
		t.Fatal(err)
	}
	mover := EntradaDeshacer{DocumentoID: "d1", Grupo: "mover-20", Origen: "lienzo", Ambito: AmbitoComplemento,
		HuellaComplemento: "h-despues", Datos: posiciones(50)}
	if err := h.RegistrarEstado(ctx, mover); err != nil {
		t.Fatal(err)
	}
	e, err := h.Deshacer(ctx, "d1", AmbitoComplemento)
	if err != nil || string(e.Datos) != string(posiciones(0)) {
		t.Fatalf("deshacer el movimiento: %v", err)
	}
	if _, err = h.Deshacer(ctx, "d1", AmbitoDocumento); !validation.Es(err, CodigoSinHistorial) {
		t.Fatalf("el deshacer del código es independiente: %v", err)
	}
}

// Un renombrado en tres documentos comparte grupo global: se deshace en los
// tres o en ninguno.
func TestGrupoMultidocumento(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	ctx := t.Context()
	for _, d := range []string{"d1", "d2", "d3"} {
		if err := h.RegistrarDocumento(ctx, d); err != nil {
			t.Fatal(err)
		}
		if err := h.IniciarDeshacer(ctx, d, AmbitoDocumento, []byte(d+":clientes")); err != nil {
			t.Fatal(err)
		}
	}
	var entradas []EntradaDeshacer
	for _, d := range []string{"d1", "d2", "d3"} {
		e := entrada(d, "renombrar-1", d+":customers")
		e.Origen = "refactor"
		entradas = append(entradas, e)
	}
	if err := h.RegistrarGrupo(ctx, entradas); err != nil {
		t.Fatal(err)
	}
	previos, err := h.DeshacerGrupo(ctx, "renombrar-1")
	if err != nil || len(previos) != 3 {
		t.Fatalf("deshacer el grupo: %d %v", len(previos), err)
	}
	for _, p := range previos {
		if string(p.Datos) != p.DocumentoID+":clientes" {
			t.Fatalf("estado previo de %s: %q", p.DocumentoID, p.Datos)
		}
	}
	// Si un documento ya no está en el grupo (se editó después), no se deshace ninguno.
	if err = h.RegistrarGrupo(ctx, entradas); err != nil {
		t.Fatal(err)
	}
	if err = h.RegistrarEstado(ctx, entrada("d2", "otra", "d2:editado")); err != nil {
		t.Fatal(err)
	}
	if _, err = h.DeshacerGrupo(ctx, "renombrar-1"); !validation.Es(err, CodigoGrupoDivergente) {
		t.Fatalf("grupo con un documento editado después: %v", err)
	}
	e, _ := h.Actual(ctx, "d1", AmbitoDocumento)
	if string(e.Datos) != "d1:customers" {
		t.Fatalf("ningún documento debe deshacerse: %q", e.Datos)
	}
}

func TestRetencionDelDeshacer(t *testing.T) {
	l := LimitesIniciales()
	l.GruposDeshacer = 5
	h, reloj, b := nuevo(t, l)
	ctx := t.Context()
	if err := h.IniciarDeshacer(ctx, "d1", AmbitoDocumento, []byte("v0")); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 12; i++ {
		if err := h.RegistrarEstado(ctx, entrada("d1", fmt.Sprintf("g%d", i), fmt.Sprintf("v%d", i))); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.Purgar(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := b.DB().QueryRowContext(ctx, `SELECT count(*) FROM deshacer WHERE documento_id = 'd1'`).Scan(&n); err != nil || n != 6 {
		t.Fatalf("se conservan 5 grupos más el estado de partida: %d %v", n, err)
	}
	reloj.Avanzar(91 * 24 * time.Hour)
	if _, err := h.Purgar(ctx); err != nil {
		t.Fatal(err)
	}
	if err := b.DB().QueryRowContext(ctx, `SELECT count(*) FROM deshacer`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("90 días sin uso vacían el deshacer: %d %v", n, err)
	}
}

// 002 T022: los cambios consecutivos del mismo grupo (escribir una palabra)
// son un solo paso de deshacer.
func TestGrupoConsecutivoSeAgrupa(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	ctx := t.Context()
	if err := h.IniciarDeshacer(ctx, "d1", AmbitoDocumento, []byte("")); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"h", "ho", "hol", "hola"} {
		if err := h.RegistrarEstado(ctx, entrada("d1", "palabra-1", s)); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.RegistrarEstado(ctx, entrada("d1", "palabra-2", "hola m")); err != nil {
		t.Fatal(err)
	}
	e, _ := h.Deshacer(ctx, "d1", AmbitoDocumento)
	if string(e.Datos) != "hola" {
		t.Fatalf("primer deshacer: %q", e.Datos)
	}
	if e, _ = h.Deshacer(ctx, "d1", AmbitoDocumento); string(e.Datos) != "" {
		t.Fatalf("la palabra entera se deshace de una vez: %q", e.Datos)
	}
}

func TestDocumentoPorRutaEstable(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	id1, err := h.DocumentoPorRuta(t.Context(), `C:\a\b.dbml`)
	if err != nil || len(id1) != 36 {
		t.Fatalf("%q %v", id1, err)
	}
	if id2, _ := h.DocumentoPorRuta(t.Context(), `c:\A\b.DBML`); id2 != id1 {
		t.Fatal("la misma ruta sin distinguir mayúsculas da el mismo identificador")
	}
	if id3, _ := h.DocumentoPorRuta(t.Context(), `C:\a\c.dbml`); id3 == id1 {
		t.Fatal("otra ruta, otro identificador")
	}
}
