package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	clipkg "diagramas/internal/cli"
	"diagramas/internal/exporting"
)

// motorSimulado es un Exportador de prueba que fija el estado de cada
// documento por su nombre: el lote con un resultado de cada estado necesita
// que el motor declare «incompleto» o «requiere decisión», lo que solo el
// motor de 011 sabrá hacer con documentos reales.
type motorSimulado struct{}

func (motorSimulado) Version() string { return "simulado-1" }
func (motorSimulado) Formatos() []string {
	return clipkg.FormatosExport
}
func (motorSimulado) Dependencias(context.Context, clipkg.Solicitud) (clipkg.Dependencias, error) {
	return clipkg.Dependencias{}, nil
}
func (motorSimulado) Generar(_ context.Context, s clipkg.Solicitud, w io.Writer) (exporting.Informe, error) {
	_, _ = fmt.Fprintf(w, "%s:%s", s.Formato, s.Documento.Nombre)
	switch {
	case strings.HasPrefix(s.Documento.Nombre, "fallido"):
		return exporting.Informe{}, os.ErrInvalid
	case strings.HasPrefix(s.Documento.Nombre, "parcial"):
		return exporting.Informe{Incompleto: true, Omisiones: []string{"grafico-3"}}, nil
	case strings.HasPrefix(s.Documento.Nombre, "decision"):
		return exporting.Informe{RequiereDecision: true, Motivo: "SEQ-PERDIDAS", Omisiones: []string{"caja"}}, nil
	}
	return exporting.Informe{}, nil
}

func ejecutarEnProceso(t *testing.T, args ...string) (int, clipkg.InformeLote, string) {
	t.Helper()
	var o, e strings.Builder
	c := clipkg.Ejecutar(context.Background(), args, clipkg.Entorno{Stdout: &o, Stderr: &e, Version: "1.0.0", Exportador: motorSimulado{}})
	var inf clipkg.InformeLote
	if o.Len() > 0 {
		if err := json.Unmarshal([]byte(o.String()), &inf); err != nil {
			t.Fatalf("salida no JSON: %v\n%s", err, o.String())
		}
	}
	return c, inf, e.String()
}

// CA-118 · EV-118 y CA-ACL-071: un resultado de cada estado, código 1; sin el
// fallido, el incompleto y el conflicto, 3; sin el que requiere decisión, 0;
// --strict con --allow-partial, 2 sin escribir nada.
func TestLoteConUnResultadoDeCadaEstado(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	for _, n := range []string{"completo", "fallido", "parcial", "decision", "omitido", "conflicto-a", "conflicto-b"} {
		escribir(t, filepath.Join(in, n+".dbml"), "Table t { id int }")
	}
	// Omitido: el destino ya existe y se pide --skip-existing.
	escribir(t, filepath.Join(dir, "out", "omitido.svg"), "previo")
	// Conflicto: dos documentos que dan el mismo destino.
	escribir(t, filepath.Join(in, "sub", "conflicto-a.dbml"), "Table t { id int }")
	args := func(extra ...string) []string {
		base := []string{"export", in, "--out", filepath.Join(dir, "out"), "--format", "svg", "--json", "--recursive", "--flatten", "--allow-partial"}
		return append(base, extra...)
	}
	c, inf, e := ejecutarEnProceso(t, args("--skip-existing")...)
	estados := map[string]string{}
	for _, r := range inf.Resultados {
		estados[r.Entrada] = r.Estado
	}
	// «conflicto-a» está dos veces (raíz y sub): con --flatten colisionan.
	for entrada, estado := range map[string]string{"completo.dbml": "completo", "fallido.dbml": "fallido", "parcial.dbml": "incompleto", "decision.dbml": "requiere-decision", "omitido.dbml": "omitido"} {
		if estados[entrada] != estado {
			t.Errorf("%s: %q, quiero %q (todos: %v)", entrada, estados[entrada], estado, estados)
		}
	}
	nconf := 0
	for _, r := range inf.Resultados {
		if r.Estado == "conflicto" {
			nconf++
		}
	}
	if c != 1 || inf.Codigo != 1 || nconf != 2 {
		t.Fatalf("código %d, %d conflictos, stderr %q", c, nconf, e)
	}
	// El que requiere decisión lleva su lista de pérdidas.
	for _, r := range inf.Resultados {
		if r.Estado == "requiere-decision" && (len(r.Perdidas) != 1 || r.Perdidas[0] != "caja") {
			t.Fatalf("pérdidas %+v", r)
		}
	}

	// Se retiran el fallido, el incompleto y los conflictos: queda decidir → 3.
	for _, n := range []string{"fallido", "parcial"} {
		_ = os.Remove(filepath.Join(in, n+".dbml"))
	}
	_ = os.RemoveAll(filepath.Join(in, "sub"))
	c, inf, _ = ejecutarEnProceso(t, args("--overwrite")...)
	if c != 3 || inf.Codigo != 3 {
		t.Fatalf("solo decisión: %d %v", c, inf.Resumen)
	}
	// Y sin el que requiere decisión → 0.
	_ = os.Remove(filepath.Join(in, "decision.dbml"))
	if c, inf, _ = ejecutarEnProceso(t, args("--overwrite")...); c != 0 || inf.Codigo != 0 {
		t.Fatalf("limpio: %d %v", c, inf.Resumen)
	}

	// --strict con --allow-partial: 2 sin escribir nada.
	out2 := filepath.Join(dir, "out2")
	c, _, _ = ejecutarEnProceso(t, "export", in, "--out", out2, "--strict", "--allow-partial")
	if c != 2 {
		t.Fatalf("strict con allow-partial: %d", c)
	}
	if _, err := os.Stat(out2); err == nil {
		t.Fatal("se creó la salida")
	}
}

func TestOrdenesReservadasConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	for _, args := range [][]string{{"db", "inspect"}, {"compare", "a", "b"}, {"migrate"}} {
		s := correr(t, exe, p, nil, args...)
		if s.codigo != 2 || s.stdout != "" || !strings.Contains(s.stderr, clipkg.MensajeEscritorio) {
			t.Fatalf("%v: %+v", args, s)
		}
	}
}
