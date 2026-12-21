package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var corpusSecuencias = filepath.Join("..", "..", "tests", "corpus", "secuencias")

func copiarCorpus(t *testing.T, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(corpusSecuencias, nombre))
	if err != nil {
		t.Fatal(err)
	}
	return escribir(t, filepath.Join(t.TempDir(), nombre), string(b))
}

func informeConvert(t *testing.T, o string) ResultadoJSON {
	t.Helper()
	inf := informe(t, o)
	if len(inf.Resultados) != 1 {
		t.Fatalf("un resultado: %+v", inf)
	}
	return inf.Resultados[0]
}

// T014 · CA-ACL-072: una conversión con pérdidas exige --aceptar-perdidas;
// sin él, «requiere decisión», sin escribir, con la lista en el JSON.
func TestConvertirSecuenciaConPerdidas(t *testing.T) {
	entrada := copiarCorpus(t, "cajas.mmd") // mermaid → diagrams pierde las cajas
	out := filepath.Join(t.TempDir(), "cajas.seq")
	previo := escribir(t, out, "DESTINO ANTERIOR")

	c, o, e := ejecutar(t, Entorno{}, "convert", entrada, "--to", "diagrams", "--out", out, "--json")
	r := informeConvert(t, o)
	if c != 3 || r.Estado != "requiere-decision" || len(r.Perdidas) == 0 || leerArchivo(t, previo) != "DESTINO ANTERIOR" {
		t.Fatalf("sin aceptar: %d %+v %q", c, r, e)
	}
	if !strings.Contains(strings.Join(r.Perdidas, "|"), "SEQ-CNV-CAJA-PERDIDA") {
		t.Fatalf("pérdidas: %v", r.Perdidas)
	}
	// Con --aceptar-perdidas se convierte y el JSON conserva la lista.
	c, o, _ = ejecutar(t, Entorno{}, "convert", entrada, "--to", "diagrams", "--out", out, "--json", "--aceptar-perdidas")
	r2 := informeConvert(t, o)
	if c != 0 || r2.Estado != "completo" || strings.Join(r2.Perdidas, "|") != strings.Join(r.Perdidas, "|") {
		t.Fatalf("aceptando: %d %+v", c, r2)
	}
	if leerArchivo(t, out) == "DESTINO ANTERIOR" || !strings.Contains(leerArchivo(t, out), "participant") && !strings.Contains(leerArchivo(t, out), "->") {
		t.Fatalf("destino: %q", leerArchivo(t, out))
	}
}

func TestConvertirSecuenciaSinPerdidas(t *testing.T) {
	entrada := copiarCorpus(t, "activaciones.puml")
	out := filepath.Join(t.TempDir(), "sub", "a.mmd")
	c, o, e := ejecutar(t, Entorno{}, "convert", entrada, "--to", "mermaid", "--out", out, "--json")
	r := informeConvert(t, o)
	if c != 0 || r.Estado != "completo" || len(r.Perdidas) != 0 || !strings.Contains(leerArchivo(t, out), "sequenceDiagram") {
		t.Fatalf("%d %+v %q", c, r, e)
	}
	if r.Formato != "mermaid" || r.Destino == "" {
		t.Fatalf("%+v", r)
	}
	// Ningún archivo temporal queda al lado del destino.
	if got := listar(t, filepath.Dir(out)); len(got) != 1 {
		t.Fatalf("restos: %v", got)
	}
}

func TestConvertirRechazos(t *testing.T) {
	dir := t.TempDir()
	sql := escribir(t, filepath.Join(dir, "e.sql"), "create table t(id int);")
	dio := escribir(t, filepath.Join(dir, "d.drawio"), "<mxfile/>")
	roto := copiarCorpus(t, "error-linea.puml")
	dbml := escribir(t, filepath.Join(dir, "m.dbml"), "Table t { id int }")
	puml := copiarCorpus(t, "activaciones.puml")
	casos := []struct {
		nombre string
		args   []string
		codigo int
		motivo string
	}{
		{"SQL de entrada", []string{"convert", sql, "--to", "mermaid", "--out", filepath.Join(dir, "x1")}, 1, MotivoSoloEscritorio},
		{"Draw.io de entrada", []string{"convert", dio, "--to", "mermaid", "--out", filepath.Join(dir, "x2")}, 1, MotivoSoloEscritorio},
		{"secuencia con errores", []string{"convert", roto, "--to", "mermaid", "--out", filepath.Join(dir, "x3")}, 1, "SEQ-ORIGEN-CON-ERRORES"},
		{"DBML a una sintaxis de secuencia", []string{"convert", dbml, "--to", "mermaid", "--out", filepath.Join(dir, "x4")}, 1, MotivoConversionNoAdmitida},
		{"secuencia a SQL", []string{"convert", puml, "--to", "sqlite", "--out", filepath.Join(dir, "x5")}, 1, MotivoConversionNoAdmitida},
		{"misma sintaxis", []string{"convert", puml, "--to", "plantuml", "--out", filepath.Join(dir, "x6")}, 1, "SEQ-DESTINO-NO-VALIDO"},
		{"entrada inexistente", []string{"convert", filepath.Join(dir, "no.puml"), "--to", "mermaid", "--out", filepath.Join(dir, "x7")}, 1, CodigoRutaNoValida},
		{"extensión desconocida", []string{"convert", escribir(t, filepath.Join(dir, "r.xyz"), "?"), "--to", "mermaid", "--out", filepath.Join(dir, "x8")}, 1, MotivoEntradaNoAdmitida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			cod, o, _ := ejecutar(t, Entorno{}, append(c.args, "--json")...)
			r := informeConvert(t, o)
			if cod != c.codigo || r.Estado != "fallido" || r.Motivo != c.motivo {
				t.Fatalf("%d %+v", cod, r)
			}
			if _, err := os.Stat(c.args[len(c.args)-3]); err == nil {
				t.Fatal("se escribió una salida")
			}
		})
	}
	// --to desconocido: código 2 antes de leer nada.
	if c, _, e := ejecutar(t, Entorno{}, "convert", puml, "--to", "klingon", "--out", filepath.Join(dir, "y")); c != 2 || !strings.Contains(e, "klingon") {
		t.Fatalf("--to desconocido: %d %q", c, e)
	}
}

// RF-025 aplicado a la conversión de un archivo: se reemplaza de forma
// atómica y, si falla, se conserva el anterior (cubierto por los rechazos);
// no se admite escribir sobre la propia entrada.
func TestConvertirNoSobrescribeLaEntrada(t *testing.T) {
	entrada := copiarCorpus(t, "activaciones.puml")
	antes := leerArchivo(t, entrada)
	c, o, _ := ejecutar(t, Entorno{}, "convert", entrada, "--to", "mermaid", "--out", entrada, "--json")
	r := informeConvert(t, o)
	if c != 1 || r.Estado != "fallido" || leerArchivo(t, entrada) != antes {
		t.Fatalf("%d %+v", c, r)
	}
}

// CA-ACL-072 (decisión del promotor, 21-12-2026): varias entradas con una
// carpeta de salida. La que exige decisión conserva su destino anterior y la
// válida se procesa; con --aceptar-perdidas se convierten las dos.
func TestConvertirVariasEntradasConCarpetaDeSalida(t *testing.T) {
	cajas := copiarCorpus(t, "cajas.mmd")
	buena := copiarCorpus(t, "activaciones.puml")
	roto := escribir(t, filepath.Join(t.TempDir(), "roto.puml"), "esto no es una secuencia @@@")
	out := filepath.Join(t.TempDir(), "salida")
	previo := escribir(t, filepath.Join(out, "cajas.seq"), "DESTINO ANTERIOR")

	c, o, e := ejecutar(t, Entorno{}, "convert", cajas, buena, roto, "--to", "diagrams", "--out", out, "--json")
	inf := informe(t, o)
	if len(inf.Resultados) != 3 || c != 1 {
		t.Fatalf("%d %s %s", c, o, e)
	}
	porEntrada := map[string]ResultadoJSON{}
	for _, r := range inf.Resultados {
		porEntrada[r.Entrada] = r
	}
	if r := porEntrada["cajas.mmd"]; r.Estado != "requiere-decision" || len(r.Perdidas) == 0 || leerArchivo(t, previo) != "DESTINO ANTERIOR" {
		t.Fatalf("cajas: %+v", r)
	}
	if r := porEntrada["activaciones.puml"]; r.Estado != "completo" || r.Destino != "activaciones.seq" {
		t.Fatalf("válida: %+v", r)
	}
	if r := porEntrada["roto.puml"]; r.Estado != "fallido" {
		t.Fatalf("rota: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(out, "activaciones.seq")); err != nil {
		t.Fatal("la válida debía escribirse:", err)
	}
	// Con --aceptar-perdidas, las dos convertibles se convierten.
	c, o, _ = ejecutar(t, Entorno{}, "convert", cajas, buena, "--to", "diagrams", "--out", out, "--json", "--aceptar-perdidas")
	inf = informe(t, o)
	if c != 0 || contar(inf)["completo"] != 2 || len(inf.Resultados[0].Perdidas) == 0 || leerArchivo(t, previo) == "DESTINO ANTERIOR" {
		t.Fatalf("aceptando: %d %s", c, o)
	}
	// --fail-fast: tras el primer no completo se omite el resto.
	out2 := filepath.Join(t.TempDir(), "s2")
	c, o, _ = ejecutar(t, Entorno{}, "convert", cajas, buena, "--to", "diagrams", "--out", out2, "--json", "--fail-fast")
	inf = informe(t, o)
	if c != 3 || inf.Resultados[1].Estado != "omitido" || inf.Resultados[1].Motivo != "EXP-LOTE-DETENIDO" {
		t.Fatalf("fail-fast: %d %s", c, o)
	}
	// Dos entradas que darían el mismo destino no se pisan.
	otra := escribir(t, filepath.Join(t.TempDir(), "activaciones.puml"), "@startuml\nA -> B: hola\n@enduml\n")
	c, o, _ = ejecutar(t, Entorno{}, "convert", buena, otra, "--to", "mermaid", "--out", filepath.Join(t.TempDir(), "s3"), "--json")
	inf = informe(t, o)
	if c != 1 || inf.Resultados[0].Estado != "completo" || inf.Resultados[1].Estado != "conflicto" {
		t.Fatalf("duplicado: %d %s", c, o)
	}
}
