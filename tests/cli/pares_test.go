package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	clipkg "diagramas/internal/cli"
)

type entradaRef struct{ nombre, ruta string }

// Un caso de referencia por entrada (CA-119): DBML, las tres sintaxis de
// secuencia, Mermaid y BPMN (UTF-8 e ISO-8859-1).
var entradasReferencia = []entradaRef{
	{"dbml", corpus("dbml", "paridad.dbml")},
	{"secuencia-plantuml", corpus("secuencias", "activaciones.puml")},
	{"secuencia-mermaid", corpus("secuencias", "activaciones.mmd")},
	{"secuencia-diagrams", corpus("secuencias", "activaciones.seq")},
	{"mermaid", corpus("mermaid", "flujo.mmd")},
	{"bpmn", corpus("bpmn", "pedido.bpmn")},
	{"bpmn-iso-8859-1", corpus("bpmn", "latin1.bpmn")},
}

// Formatos que dependen del motor de 011 (pintor y consolidados).
var formatosDelMotorDeImagen = []string{"png", "svg", "pdf", "jpeg", "webp", "markdown", "html"}

func TestParesDeEntradaYSalidaConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	for _, e := range entradasReferencia {
		original, err := os.ReadFile(e.ruta)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(e.nombre+"/fuente+drawio", func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			s := correr(t, exe, p, nil, "export", e.ruta, "--out", out, "--format", "fuente,drawio", "--json")
			inf := informe(t, s)
			if s.codigo != 0 || len(inf.Resultados) != 2 {
				t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
			}
			base := strings.TrimSuffix(filepath.Base(e.ruta), filepath.Ext(e.ruta))
			if got, _ := os.ReadFile(filepath.Join(out, filepath.Base(e.ruta))); string(got) != string(original) {
				t.Error("«fuente» debe ser la misma fuente, byte a byte")
			}
			if d := leer(t, filepath.Join(out, base+".drawio")); !strings.Contains(d, "<mxfile") {
				t.Errorf("Draw.io sin <mxfile>: %.80s", d)
			}
		})
		for _, f := range formatosDelMotorDeImagen {
			t.Run(e.nombre+"/"+f, func(t *testing.T) {
				out := filepath.Join(t.TempDir(), "out")
				s := correr(t, exe, p, nil, "export", e.ruta, "--out", out, "--format", f, "--json")
				inf := informe(t, s)
				if len(inf.Resultados) == 1 && inf.Resultados[0].Motivo == clipkg.MotivoFormatoNoDisponible {
					t.Skipf("NO COMPROBADO: %s necesita el motor de exportación de 011, aún sin conectar", f)
				}
				if s.codigo != 0 || inf.Resultados[0].Estado != "completo" {
					t.Fatalf("%d %s", s.codigo, s.stdout)
				}
			})
		}
	}
}

func TestConvertirSecuenciasEntreSintaxisConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	origenes := map[string]string{"diagrams": corpus("secuencias", "activaciones.seq"), "mermaid": corpus("secuencias", "activaciones.mmd"), "plantuml": corpus("secuencias", "activaciones.puml")}
	for from, ruta := range origenes {
		for to := range origenes {
			if from == to {
				continue
			}
			t.Run(from+"→"+to, func(t *testing.T) {
				out := filepath.Join(t.TempDir(), "salida")
				s := correr(t, exe, p, nil, "convert", ruta, "--to", to, "--out", out, "--json")
				if s.codigo != 0 {
					t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
				}
				if strings.TrimSpace(leer(t, out)) == "" {
					t.Fatal("salida vacía")
				}
			})
		}
	}
}

// RF-ACL-072: con pérdidas, «requiere decisión» (3) y la lista en el JSON;
// con --aceptar-perdidas se convierte y la lista se conserva.
func TestConvertirConPerdidasConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	out := filepath.Join(t.TempDir(), "cajas.seq")
	escribir(t, out, "ANTERIOR")
	s := correr(t, exe, p, nil, "convert", corpus("secuencias", "cajas.mmd"), "--to", "diagrams", "--out", out, "--json")
	inf := informe(t, s)
	if s.codigo != 3 || inf.Resultados[0].Estado != "requiere-decision" || len(inf.Resultados[0].Perdidas) == 0 || leer(t, out) != "ANTERIOR" {
		t.Fatalf("%d %s", s.codigo, s.stdout)
	}
	s = correr(t, exe, p, nil, "convert", corpus("secuencias", "cajas.mmd"), "--to", "diagrams", "--out", out, "--json", "--aceptar-perdidas")
	inf2 := informe(t, s)
	if s.codigo != 0 || len(inf2.Resultados[0].Perdidas) != len(inf.Resultados[0].Perdidas) || leer(t, out) == "ANTERIOR" {
		t.Fatalf("%d %s", s.codigo, s.stdout)
	}
}

// RF-117: SQL desde DBML con el motor real.
func TestConvertirDBMLaDDLConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	out := filepath.Join(t.TempDir(), "esquema.sql")
	s := correr(t, exe, p, nil, "convert", corpus("dbml", "relaciones.dbml"), "--to", "sqlite", "--out", out, "--json")
	if s.codigo != 0 {
		t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
	}
	if sql := leer(t, out); !strings.Contains(sql, "CREATE TABLE") || !strings.Contains(sql, "No se ha ejecutado") {
		t.Fatalf("DDL inesperado: %.200s", sql)
	}
	// Un dialecto sin emisor falla con su motivo, sin escribir.
	out2 := filepath.Join(t.TempDir(), "pg.sql")
	s = correr(t, exe, p, nil, "convert", corpus("dbml", "relaciones.dbml"), "--to", "postgres", "--out", out2, "--json")
	if s.codigo != 1 || informe(t, s).Resultados[0].Motivo != "DDL-DIALECTO-NO-ADMITIDO" {
		t.Fatalf("postgres: %d %s", s.codigo, s.stdout)
	}
	if _, err := os.Stat(out2); err == nil {
		t.Fatal("se escribió un DDL de un dialecto sin emisor")
	}
}

// CA-119: SQL y Draw.io como entrada fallan con un motivo que remite al
// escritorio.
func TestSQLyDrawioDeEntradaConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	sql := escribir(t, filepath.Join(dir, "e.sql"), "create table t(id int);")
	dio := escribir(t, filepath.Join(dir, "d.drawio"), "<mxfile/>")
	s := correr(t, exe, p, nil, "export", sql, dio, "--out", filepath.Join(dir, "out"), "--format", "fuente", "--json")
	inf := informe(t, s)
	if s.codigo != 1 || len(inf.Resultados) != 2 {
		t.Fatalf("%d %s", s.codigo, s.stdout)
	}
	for _, r := range inf.Resultados {
		if r.Estado != "fallido" || r.Motivo != clipkg.MotivoSoloEscritorio {
			t.Fatalf("%+v", r)
		}
	}
	s = correr(t, exe, p, nil, "convert", sql, "--to", "mermaid", "--out", filepath.Join(dir, "x"), "--json")
	if s.codigo != 1 || informe(t, s).Resultados[0].Motivo != clipkg.MotivoSoloEscritorio {
		t.Fatalf("convert: %d %s", s.codigo, s.stdout)
	}
}

// CA-047 y CA-023/CA-028 con el binario: dos perfiles locales distintos dan
// las mismas salidas y las variables de entorno no cambian nada; una unión a
// otra carpeta no se sigue.
func TestReproducibilidadYEnlacesConElBinario(t *testing.T) {
	exe := construir(t, "")
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	escribir(t, filepath.Join(in, "a.dbml"), "Table a { id int }")
	escribir(t, filepath.Join(dir, "fuera", "secreto.dbml"), "Table s { id int }")
	if out, err := exec.CommandContext(context.Background(), "cmd", "/c", "mklink", "/J", filepath.Join(in, "atajo"), filepath.Join(dir, "fuera")).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v %s", err, out)
	}
	var salidas [2]string
	for i, extra := range [][]string{nil, {"DIAGRAMAS_THEME=oscuro", "THEME=oscuro", "DIAGRAMAS_OUT=/tmp/x", "DIAGRAMAS_FORMAT=png"}} {
		out := filepath.Join(dir, "out", string(rune('a'+i)))
		s := correr(t, exe, nuevoPerfil(t), extra, "export", in, "--out", out, "--format", "drawio,fuente", "--recursive", "--json")
		inf := informe(t, s)
		if s.codigo != 0 {
			t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
		}
		enlace := false
		for _, r := range inf.Resultados {
			if r.Estado == "omitido" && r.Motivo == clipkg.MotivoEnlace {
				enlace = true
			}
		}
		if !enlace {
			t.Fatalf("la unión debía informarse como omitida: %s", s.stdout)
		}
		salidas[i] = leer(t, filepath.Join(out, "a.drawio")) + "|" + leer(t, filepath.Join(out, "a.dbml"))
		if _, err := os.Stat(filepath.Join(out, "atajo")); err == nil {
			t.Fatal("se siguió la unión")
		}
		if _, err := os.Stat(filepath.Join(out, "secreto.drawio")); err == nil {
			t.Fatal("se leyó fuera de la raíz")
		}
	}
	if salidas[0] != salidas[1] {
		t.Fatal("dos perfiles y entornos distintos produjeron salidas distintas")
	}
}
