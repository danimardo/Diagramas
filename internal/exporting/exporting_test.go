package exporting_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/exporting"
	"diagramas/internal/validation"
)

func raiz(t *testing.T) (*os.Root, string) {
	t.Helper()
	dir := t.TempDir()
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r, dir
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		return "<no existe>"
	}
	return string(b)
}

// generador de prueba: el documento decide el comportamiento.
func generar(_ context.Context, e exporting.Entrada, w io.Writer) (exporting.Informe, error) {
	switch {
	case strings.HasPrefix(e.Documento, "falla"):
		_, _ = io.WriteString(w, "a medias")
		return exporting.Informe{}, validation.Nuevo("EXP-PINTOR", nil)
	case strings.HasPrefix(e.Documento, "incompleto"):
		_, _ = io.WriteString(w, "nuevo con secciones de error")
		return exporting.Informe{Incompleto: true, Omisiones: []string{"diagrama-3"}}, nil
	case strings.HasPrefix(e.Documento, "ilegible"):
		_, _ = io.WriteString(w, "nuevo ilegible")
		return exporting.Informe{Avisos: []string{"EXP-TEXTO-ILEGIBLE"}, Ilegible: true}, nil
	case strings.HasPrefix(e.Documento, "decision"):
		_, _ = io.WriteString(w, "nuevo con pérdidas")
		return exporting.Informe{RequiereDecision: true, Motivo: "DRAWIO-PERDIDAS"}, nil
	}
	_, _ = io.WriteString(w, "nuevo")
	return exporting.Informe{}, nil
}

func entradas(docs ...string) []exporting.Entrada {
	var es []exporting.Entrada
	for _, d := range docs {
		es = append(es, exporting.Entrada{Documento: d, Formato: "pdf", Destino: "salida/" + d + ".pdf"})
	}
	return es
}

func previo(t *testing.T, dir string, docs ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "salida"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		if err := os.WriteFile(filepath.Join(dir, "salida", d+".pdf"), []byte("previo"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func estados(rs []exporting.Resultado) string {
	var s []string
	for _, r := range rs {
		s = append(s, string(r.Estado))
	}
	return strings.Join(s, ",")
}

func sinTemporales(t *testing.T, dir string) {
	t.Helper()
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".tmp") {
			t.Errorf("temporal abandonado: %s", p)
		}
		return nil
	})
}

func TestUnResultadoDeCadaEstado(t *testing.T) {
	r, dir := raiz(t)
	previo(t, dir, "falla", "conflicto")
	es := entradas("bien", "excluido", "incompleto", "decision", "conflicto", "falla")
	es[1].Excluida, es[1].Motivo = true, "EXP-PERFIL-EXCLUYE"
	op := exporting.Opciones{
		PermitirParcial: true,
		Conflicto:       func(destino string) bool { return strings.Contains(destino, "conflicto") },
	}
	rs, err := exporting.Ejecutar(context.Background(), r, es, generar, op)
	if err != nil {
		t.Fatal(err)
	}
	if got := estados(rs); got != "completo,omitido,incompleto,requiere-decision,conflicto,fallido" {
		t.Fatalf("estados = %s", got)
	}
	if exporting.CodigoSalida(rs) != 1 {
		t.Errorf("código = %d, quiere 1", exporting.CodigoSalida(rs))
	}
	if rs[5].Motivo != "EXP-PINTOR" || rs[1].Motivo != "EXP-PERFIL-EXCLUYE" || rs[2].Omisiones[0] != "diagrama-3" {
		t.Errorf("motivos u omisiones: %+v", rs)
	}
	// Destinos: el fallido y el conflicto conservan lo anterior; el que
	// requiere decisión y el excluido no escriben.
	quiere := map[string]string{"bien": "nuevo", "excluido": "<no existe>", "incompleto": "nuevo con secciones de error", "decision": "<no existe>", "conflicto": "previo", "falla": "previo"}
	for d, q := range quiere {
		if got := leer(t, filepath.Join(dir, "salida", d+".pdf")); got != q {
			t.Errorf("%s: destino = %q, quiere %q", d, got, q)
		}
	}
	sinTemporales(t, dir)
	// CA-118: sin fallido, incompleto ni conflicto, código 3; sin decisión, 0.
	if c := exporting.CodigoSalida(rs[:4]); c != 1 {
		t.Errorf("con incompleto: %d", c)
	}
	if c := exporting.CodigoSalida([]exporting.Resultado{rs[0], rs[1], rs[3]}); c != 3 {
		t.Errorf("con decisión: %d, quiere 3", c)
	}
	if c := exporting.CodigoSalida(rs[:2]); c != 0 {
		t.Errorf("completos y omitidos: %d, quiere 0", c)
	}
}

func TestStrictConservaElDestinoPorSalida(t *testing.T) {
	r, dir := raiz(t)
	previo(t, dir, "incompleto", "ilegible", "bien")
	rs, err := exporting.Ejecutar(context.Background(), r, entradas("incompleto", "ilegible", "bien"), generar, exporting.Opciones{Estricto: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := estados(rs); got != "fallido,fallido,completo" {
		t.Errorf("estados = %s", got)
	}
	for d, q := range map[string]string{"incompleto": "previo", "ilegible": "previo", "bien": "nuevo"} {
		if got := leer(t, filepath.Join(dir, "salida", d+".pdf")); got != q {
			t.Errorf("%s: %q, quiere %q", d, got, q)
		}
	}
	sinTemporales(t, dir)
}

func TestSinStrictElIncompletoSeEscribeYFalla(t *testing.T) {
	r, dir := raiz(t)
	previo(t, dir, "incompleto")
	rs, _ := exporting.Ejecutar(context.Background(), r, entradas("incompleto", "ilegible"), generar, exporting.Opciones{})
	if got := estados(rs); got != "fallido,completo" {
		t.Errorf("estados = %s", got)
	}
	if got := leer(t, filepath.Join(dir, "salida", "incompleto.pdf")); got != "nuevo con secciones de error" {
		t.Errorf("RF-033 escribe el documento con secciones de error: %q", got)
	}
	if len(rs[1].Avisos) != 1 {
		t.Errorf("aviso de legibilidad perdido: %+v", rs[1])
	}
}

func TestCombinacionesRechazadasSinEscribir(t *testing.T) {
	r, dir := raiz(t)
	_, err := exporting.Ejecutar(context.Background(), r, entradas("bien"), generar, exporting.Opciones{Estricto: true, PermitirParcial: true})
	if !validation.Es(err, exporting.CodigoCombinacionInvalida) {
		t.Fatalf("err = %v", err)
	}
	if got := leer(t, filepath.Join(dir, "salida", "bien.pdf")); got != "<no existe>" {
		t.Error("escribió con parámetros incompatibles")
	}
	for _, d := range []string{"../fuera", "/abs", "C:/x.pdf", ""} {
		es := entradas("bien")
		es[0].Destino = d
		if _, err := exporting.Ejecutar(context.Background(), r, es, generar, exporting.Opciones{}); !validation.Es(err, exporting.CodigoDestinoNoValido) {
			t.Errorf("destino %q: err = %v", d, err)
		}
	}
}

func TestOmitirExistentesYDetenerseAlPrimerFallo(t *testing.T) {
	r, dir := raiz(t)
	previo(t, dir, "bien")
	rs, _ := exporting.Ejecutar(context.Background(), r, entradas("bien", "falla", "otro"), generar, exporting.Opciones{OmitirExistentes: true, DetenerAlFallar: true})
	if got := estados(rs); got != "omitido,fallido,omitido" {
		t.Errorf("estados = %s", got)
	}
	if rs[2].Motivo != exporting.MotivoDetenido || rs[0].Motivo != exporting.MotivoExistente {
		t.Errorf("motivos: %+v", rs)
	}
	if got := leer(t, filepath.Join(dir, "salida", "otro.pdf")); got != "<no existe>" {
		t.Error("siguió tras el primer fallo")
	}
}

func TestCancelacionYErrorDeEscritura(t *testing.T) {
	r, dir := raiz(t)
	previo(t, dir, "bien")
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	rs, _ := exporting.Ejecutar(ctx, r, entradas("bien"), generar, exporting.Opciones{})
	if rs[0].Estado != exporting.Fallido || rs[0].Motivo != exporting.MotivoCancelado {
		t.Errorf("cancelado: %+v", rs[0])
	}
	// Un generador que devuelve un error sin código no filtra su texto.
	roto := func(context.Context, exporting.Entrada, io.Writer) (exporting.Informe, error) {
		return exporting.Informe{}, errors.New("C:/Users/ana/secreto.dbml: permiso denegado")
	}
	rs, _ = exporting.Ejecutar(context.Background(), r, entradas("bien"), roto, exporting.Opciones{})
	if rs[0].Estado != exporting.Fallido || rs[0].Motivo != exporting.MotivoEscritura {
		t.Errorf("error sin código: %+v", rs[0])
	}
	if got := leer(t, filepath.Join(dir, "salida", "bien.pdf")); got != "previo" {
		t.Errorf("destino tras fallo: %q", got)
	}
	sinTemporales(t, dir)
}
