package instance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func preparar(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "modelo.dbml"), []byte("Table a {}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nota.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "carpeta.dbml"), 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestListaVaciaDescartaTodo(t *testing.T) {
	dir := preparar(t)
	r := Validar([]string{"modelo.dbml"}, dir, nil)
	if len(r.Aceptadas) != 0 || r.Descartados[MotivoTipoNoAdmitido] != 1 {
		t.Fatalf("resultado %+v", r)
	}
}

func TestValidarConTipos(t *testing.T) {
	dir := preparar(t)
	tipos := []string{".dbml"}
	args := []string{
		"modelo.dbml",
		filepath.Join(dir, "modelo.dbml"),
		"nota.txt",
		"no-existe.dbml",
		"carpeta.dbml",
		"--abrir-todo",
		"",
		strings.Repeat("a", MaxBytesArgumento+1),
	}
	r := Validar(args, dir, tipos)
	if len(r.Aceptadas) != 2 {
		t.Fatalf("aceptadas %v", r.Aceptadas)
	}
	for _, a := range r.Aceptadas {
		if !filepath.IsAbs(a) {
			t.Fatalf("ruta no absoluta: %s", a)
		}
	}
	esperados := map[Motivo]int{
		MotivoTipoNoAdmitido: 1,
		MotivoInexistente:    1,
		MotivoNoEsArchivo:    1,
		MotivoOpcion:         1,
		MotivoVacio:          1,
		MotivoDemasiadoLargo: 1,
	}
	for m, n := range esperados {
		if r.Descartados[m] != n {
			t.Fatalf("motivo %s: %d, se esperaba %d (%v)", m, r.Descartados[m], n, r.Descartados)
		}
	}
	if len(r.Detalle) != 6 {
		t.Fatalf("detalle %v", r.Detalle)
	}
	for _, d := range r.Detalle {
		if strings.ContainsAny(d.Extension, `\/:`) {
			t.Fatalf("la extensión no debe contener rutas: %q", d.Extension)
		}
	}
}

func TestDemasiadosArgumentos(t *testing.T) {
	dir := preparar(t)
	args := make([]string, MaxArgumentos+5)
	for i := range args {
		args[i] = "modelo.dbml"
	}
	r := Validar(args, dir, []string{".dbml"})
	if len(r.Aceptadas) != MaxArgumentos || r.Descartados[MotivoExceso] != 5 {
		t.Fatalf("aceptadas %d, exceso %d", len(r.Aceptadas), r.Descartados[MotivoExceso])
	}
}

func TestDirectorioDeTrabajoNoAbsoluto(t *testing.T) {
	r := Validar([]string{"modelo.dbml"}, "relativo", []string{".dbml"})
	if len(r.Aceptadas) != 0 || r.Descartados[MotivoDirectorioInvalido] != 1 {
		t.Fatalf("resultado %+v", r)
	}
}

func FuzzValidar(f *testing.F) {
	f.Add("modelo.dbml")
	f.Add("../../x")
	f.Add("C:\\con\\aux.dbml")
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, arg string) {
		r := Validar([]string{arg}, dir, []string{".dbml"})
		total := len(r.Aceptadas)
		for _, n := range r.Descartados {
			total += n
		}
		if total != 1 {
			t.Fatalf("cada argumento debe contarse una vez: %+v", r)
		}
	})
}
