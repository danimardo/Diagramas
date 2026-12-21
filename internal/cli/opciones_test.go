package cli

import (
	"errors"
	"strings"
	"testing"
)

// T002: despachador y exclusiones mutuas (D-012-1, `flag` de la biblioteca
// estándar). Cada combinación incompatible devuelve el código 2 antes de leer
// ninguna entrada.
func TestExclusionesMutuas(t *testing.T) {
	casos := []struct {
		nombre string
		args   []string
		quiere string // fragmento del motivo
	}{
		{"fit y tile", []string{"export", "a.dbml", "--out", "o", "--fit", "--tile"}, "--fit"},
		{"fit y scale", []string{"export", "a.dbml", "--out", "o", "--fit", "--scale", "2"}, "--fit"},
		{"strict y allow-partial", []string{"export", "a.dbml", "--out", "o", "--strict", "--allow-partial"}, "--strict"},
		{"dos políticas de destino", []string{"export", "a.dbml", "--out", "o", "--overwrite", "--skip-existing"}, "destino"},
		{"tres políticas de destino", []string{"export", "a.dbml", "--out", "o", "--rename", "--update", "--overwrite"}, "destino"},
		{"on-conflict sin update", []string{"export", "a.dbml", "--out", "o", "--on-conflict", "rename"}, "--on-conflict"},
		{"on-conflict con otra política", []string{"export", "a.dbml", "--out", "o", "--overwrite", "--on-conflict=rename"}, "--on-conflict"},
		{"on-conflict desconocido", []string{"export", "a.dbml", "--out", "o", "--update", "--on-conflict", "borrar"}, "--on-conflict"},
		{"tema actual", []string{"export", "a.dbml", "--out", "o", "--theme", "actual"}, "actual"},
		{"formato desconocido", []string{"export", "a.dbml", "--out", "o", "--format", "png,gif"}, "gif"},
		{"colisión desconocida", []string{"export", "a.dbml", "--out", "o", "--collision", "azar"}, "--collision"},
		{"tamaño de fuente fuera de rango", []string{"export", "a.dbml", "--out", "o", "--min-font-size", "15"}, "--min-font-size"},
		{"sin entradas", []string{"export", "--out", "o"}, "entrada"},
		{"sin destino", []string{"export", "a.dbml"}, "--out"},
		{"opción desconocida", []string{"export", "a.dbml", "--out", "o", "--sudo"}, "--sudo"},
		{"valor no numérico", []string{"export", "a.dbml", "--out", "o", "--dpi", "alto"}, "--dpi"},
		{"group-by desconocido", []string{"export", "a.dbml", "--out", "o", "--group-by", "color"}, "--group-by"},
		{"convert sin --to", []string{"convert", "a.puml", "--out", "o"}, "--to"},
		{"convert con opción de export", []string{"convert", "a.puml", "--to", "mermaid", "--out", "o", "--recursive"}, "--recursive"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			inv, err := Analizar(c.args)
			if err == nil {
				t.Fatalf("debía rechazarse; invocación %+v", inv)
			}
			if _, ok := errors.AsType[*ErrUso](err); !ok {
				t.Fatalf("error %T, quiero *ErrUso: %v", err, err)
			}
			if got := CodigoDeError(err); got != 2 {
				t.Fatalf("código %d, quiero 2", got)
			}
			if !strings.Contains(err.Error(), c.quiere) {
				t.Fatalf("el motivo %q no menciona %q", err, c.quiere)
			}
		})
	}
}

func TestAnalizaExportValido(t *testing.T) {
	inv, err := Analizar([]string{
		"export", "a.dbml", "--out", "salida", "b", "--format", "png,svg", "--recursive",
		"--include", "*.dbml", "--include=*.mmd", "--exclude", "borrador*", "--max-depth", "3",
		"--fit", "--min-font-size", "9", "--update", "--on-conflict", "rename", "--allow-read", "x", "--allow-read=y", "--json",
	})
	if err != nil {
		t.Fatal(err)
	}
	if inv.Orden != "export" || len(inv.Entradas) != 2 || inv.Entradas[0] != "a.dbml" || inv.Entradas[1] != "b" {
		t.Fatalf("entradas: %+v", inv)
	}
	o := inv.Opciones
	if o.Texto("out") != "salida" || !o.Bool("recursive") || !o.Bool("fit") || !o.Bool("json") {
		t.Fatalf("opciones: %+v", o)
	}
	if got := o.Lista("format"); len(got) != 2 || got[0] != "png" || got[1] != "svg" {
		t.Fatalf("format: %v", got)
	}
	if got := o.Lista("include"); len(got) != 2 {
		t.Fatalf("include: %v", got)
	}
	if got := o.Lista("allow-read"); len(got) != 2 {
		t.Fatalf("allow-read: %v", got)
	}
	if n, ok := o.Entero("max-depth"); !ok || n != 3 {
		t.Fatalf("max-depth %d %v", n, ok)
	}
	if o.Establecida("overwrite") || !o.Establecida("update") {
		t.Fatal("Establecida debe distinguir lo que escribió la persona")
	}
}

func TestEntradasDespuesDeDoblesGuiones(t *testing.T) {
	inv, err := Analizar([]string{"export", "--out", "o", "--", "--rara.dbml", "-x.dbml"})
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Entradas) != 2 || inv.Entradas[0] != "--rara.dbml" {
		t.Fatalf("entradas %v", inv.Entradas)
	}
}

func TestOrdenesYSubordenes(t *testing.T) {
	casos := []struct {
		args  []string
		orden string
		sub   string
		ok    bool
	}{
		{[]string{"version"}, "version", "", true},
		{[]string{"help"}, "help", "", true},
		{[]string{"help", "export"}, "help", "", true},
		{[]string{"policy", "check"}, "policy", "check", true},
		{[]string{"policy", "refresh"}, "policy", "refresh", true},
		{[]string{"policy", "import", "p.json"}, "policy", "import", true},
		{[]string{"policy"}, "", "", false},
		{[]string{"policy", "import"}, "", "", false},
		{[]string{"policy", "borrar"}, "", "", false},
		{[]string{"diagnostico", "--out", "d.json"}, "diagnostico", "", true},
		{[]string{"diagnostico"}, "", "", false},
		{[]string{"convert", "a.puml", "--to", "mermaid", "--out", "o.mmd", "--aceptar-perdidas"}, "convert", "", true},
		{[]string{"convert", "a.puml", "b.puml", "--to", "mermaid", "--out", "o", "--fail-fast"}, "convert", "", true},
		{[]string{"convert", "--to", "mermaid", "--out", "o"}, "", "", false},
		{[]string{"inventada"}, "", "", false},
		{nil, "", "", false},
	}
	for _, c := range casos {
		inv, err := Analizar(c.args)
		if (err == nil) != c.ok {
			t.Fatalf("%v: error %v, ok esperado %v", c.args, err, c.ok)
		}
		if err == nil && (inv.Orden != c.orden || inv.Subcomando != c.sub) {
			t.Fatalf("%v: orden %q sub %q", c.args, inv.Orden, inv.Subcomando)
		}
	}
}

// RF-066: db, compare y migrate se rechazan con el código 2 y el mensaje del
// contrato, sea cual sea lo que sigue.
func TestOrdenesReservadas(t *testing.T) {
	for _, args := range [][]string{{"db", "inspect"}, {"compare"}, {"migrate", "--x"}, {"db"}} {
		_, err := Analizar(args)
		if err == nil || CodigoDeError(err) != 2 || !strings.Contains(err.Error(), "Disponible solo en la aplicación de escritorio") {
			t.Fatalf("%v: %v", args, err)
		}
	}
}

// La ayuda se genera de la tabla de órdenes: toda opción documentada existe y
// toda opción registrada está documentada.
func TestAyudaGeneradaDeLaTabla(t *testing.T) {
	general := Ayuda("")
	for _, o := range Ordenes() {
		if !strings.Contains(general, o.Nombre) {
			t.Errorf("la ayuda general no cita %q", o.Nombre)
		}
	}
	export := Ayuda("export")
	for _, op := range OpcionesDe("export") {
		if !strings.Contains(export, "--"+op.Nombre) {
			t.Errorf("la ayuda de export no cita --%s", op.Nombre)
		}
		if _, err := Analizar([]string{"export", "a.dbml", "--out", "o", "--" + op.Nombre + "=1"}); err != nil {
			var uso *ErrUso
			if errors.As(err, &uso) && strings.Contains(err.Error(), "desconocida") {
				t.Errorf("--%s está documentada pero el analizador no la conoce", op.Nombre)
			}
		}
	}
	if Ayuda("inventada") != "" {
		t.Error("una orden desconocida no tiene ayuda")
	}
}
