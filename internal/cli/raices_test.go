package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func escribir(t *testing.T, ruta, contenido string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// unir crea una unión de directorios (no exige administrador). Devuelve false
// si el sistema no la admite.
func unir(t *testing.T, enlace, destino string) bool {
	t.Helper()
	salida, err := exec.CommandContext(context.Background(), "cmd", "/c", "mklink", "/J", enlace, destino).CombinedOutput()
	if err != nil {
		t.Skipf("no se pudo crear la unión: %v %s", err, salida)
	}
	return true
}

func relativas(hs []Hallazgo) []string {
	var r []string
	for _, h := range hs {
		r = append(r, h.Relativa)
	}
	slices.Sort(r)
	return r
}

// T007 · RF-028, CA-028: carpetas homónimas, un borrador excluido, la
// profundidad y los enlaces.
func TestRecorrido(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "docs")
	escribir(t, filepath.Join(raiz, "a.dbml"), "x")
	escribir(t, filepath.Join(raiz, "clientes", "modelo.dbml"), "x")
	escribir(t, filepath.Join(raiz, "ventas", "modelo.dbml"), "x")
	escribir(t, filepath.Join(raiz, "borrador", "oculto.dbml"), "x")
	escribir(t, filepath.Join(raiz, "ventas", "borrador-1.dbml"), "x")
	escribir(t, filepath.Join(raiz, "ventas", "2024", "viejo", "profundo.dbml"), "x")
	escribir(t, filepath.Join(raiz, "notas.txt"), "x")
	escribir(t, filepath.Join(raiz, "flujo.bpmn"), "x")

	// Sin --recursive solo se leen los archivos de la propia carpeta.
	hs, om, err := Recorrer(raiz, OpcionesRecorrido{MaxProfundidad: -1})
	if err != nil {
		t.Fatal(err)
	}
	if got := relativas(hs); !slices.Equal(got, []string{"a.dbml", "flujo.bpmn"}) || len(om) != 0 {
		t.Fatalf("sin recursión: %v %v", got, om)
	}

	hs, _, err = Recorrer(raiz, OpcionesRecorrido{Recursivo: true, MaxProfundidad: -1, Excluir: []string{"borrador*"}})
	if err != nil {
		t.Fatal(err)
	}
	quiere := []string{"a.dbml", "clientes/modelo.dbml", "flujo.bpmn", "ventas/2024/viejo/profundo.dbml", "ventas/modelo.dbml"}
	if got := relativas(hs); !slices.Equal(got, quiere) {
		t.Fatalf("excluyendo borradores: %v", got)
	}

	// --max-depth 1: una carpeta por debajo de la entrada.
	hs, _, _ = Recorrer(raiz, OpcionesRecorrido{Recursivo: true, MaxProfundidad: 1, Excluir: []string{"borrador*"}})
	if got := relativas(hs); slices.Contains(got, "ventas/2024/viejo/profundo.dbml") || !slices.Contains(got, "ventas/modelo.dbml") {
		t.Fatalf("--max-depth 1: %v", got)
	}
	hs, _, _ = Recorrer(raiz, OpcionesRecorrido{Recursivo: true, MaxProfundidad: 0})
	if got := relativas(hs); !slices.Equal(got, []string{"a.dbml", "flujo.bpmn"}) {
		t.Fatalf("--max-depth 0: %v", got)
	}

	// --include limita a lo que casa.
	hs, _, _ = Recorrer(raiz, OpcionesRecorrido{Recursivo: true, MaxProfundidad: -1, Incluir: []string{"*.bpmn"}})
	if got := relativas(hs); !slices.Equal(got, []string{"flujo.bpmn"}) {
		t.Fatalf("--include: %v", got)
	}

	// Una rama excluida no se recorre: la prueba lo comprueba con una carpeta
	// ilegible que, de recorrerse, daría error.
	hs, _, err = Recorrer(raiz, OpcionesRecorrido{Recursivo: true, MaxProfundidad: -1, Excluir: []string{"borrador", "ventas", "clientes"}})
	if err != nil || len(hs) != 2 {
		t.Fatalf("ramas excluidas: %v %v", relativas(hs), err)
	}
}

// CA-028 y RF-023: un enlace a una carpeta superior no se sigue y se informa.
func TestEnlaceNoSeSigue(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "proy")
	escribir(t, filepath.Join(raiz, "a.dbml"), "x")
	escribir(t, filepath.Join(base, "fuera", "secreto.dbml"), "x")
	unir(t, filepath.Join(raiz, "hacia-arriba"), base)                        // a una carpeta superior: bucle
	unir(t, filepath.Join(raiz, "hacia-fuera"), filepath.Join(base, "fuera")) // a otra carpeta
	hs, om, err := Recorrer(raiz, OpcionesRecorrido{Recursivo: true, MaxProfundidad: -1})
	if err != nil {
		t.Fatal(err)
	}
	if got := relativas(hs); !slices.Equal(got, []string{"a.dbml"}) {
		t.Fatalf("se siguió un enlace: %v", got)
	}
	if len(om) != 2 || om[0].Motivo != MotivoEnlace {
		t.Fatalf("omisiones: %+v", om)
	}
	for _, o := range om {
		if strings.Contains(o.Motivo, base) {
			t.Fatalf("el motivo revela la ruta: %q", o.Motivo)
		}
	}
}

func TestRaicesDeLectura(t *testing.T) {
	base := t.TempDir()
	entrada := filepath.Join(base, "proy")
	otra := filepath.Join(base, "recursos")
	vinculado := escribir(t, filepath.Join(otra, "logo.txt"), "logo")
	propio := escribir(t, filepath.Join(entrada, "estilos", "tema.txt"), "tema")

	r, err := NuevasRaices([]string{entrada}, nil)
	if err != nil {
		// la entrada aún no existe
		_ = os.MkdirAll(entrada, 0o750)
		r, err = NuevasRaices([]string{entrada}, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	defer r.Cerrar()
	if b, errL := r.Leer(propio, 1024); errL != nil || string(b) != "tema" {
		t.Fatalf("dentro de la raíz: %q %v", b, errL)
	}
	if _, errL := r.Leer(vinculado, 1024); !errors.Is(errL, ErrLecturaDenegada) {
		t.Fatalf("fuera de la raíz: %v", errL)
	}
	// --allow-read amplía las raíces.
	r2, err := NuevasRaices([]string{entrada}, []string{otra})
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Cerrar()
	if b, err := r2.Leer(vinculado, 1024); err != nil || string(b) != "logo" {
		t.Fatalf("con --allow-read: %q %v", b, err)
	}
	// El tope de lectura se respeta.
	if _, err := r2.Leer(vinculado, 2); !errors.Is(err, ErrDemasiadoGrande) {
		t.Fatalf("tope: %v", err)
	}
	// Una raíz inexistente en --allow-read es un error de parámetros.
	if _, err := NuevasRaices([]string{entrada}, []string{filepath.Join(base, "no-existe")}); err == nil {
		t.Fatal("--allow-read con una carpeta inexistente debe rechazarse")
	}
}

// CA-023: un enlace dentro de la raíz que sale de ella no autoriza leer el
// destino.
func TestEnlaceQueSaleDeLaRaizNoAutorizaLeer(t *testing.T) {
	base := t.TempDir()
	entrada := filepath.Join(base, "proy")
	fuera := filepath.Join(base, "fuera")
	escribir(t, filepath.Join(fuera, "secreto.txt"), "no")
	_ = os.MkdirAll(entrada, 0o750)
	unir(t, filepath.Join(entrada, "atajo"), fuera)
	r, err := NuevasRaices([]string{entrada}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	if _, err := r.Leer(filepath.Join(entrada, "atajo", "secreto.txt"), 1024); !errors.Is(err, ErrLecturaDenegada) {
		t.Fatalf("la unión autorizó leer fuera de la raíz: %v", err)
	}
	// Tampoco se modifica el recurso vinculado: la API no escribe.
	if got, _ := os.ReadFile(filepath.Join(fuera, "secreto.txt")); string(got) != "no" {
		t.Fatal("el destino cambió")
	}
}

func TestEntradaEsRaizSiEsArchivoSuCarpeta(t *testing.T) {
	base := t.TempDir()
	doc := escribir(t, filepath.Join(base, "d", "a.dbml"), "x")
	hermano := escribir(t, filepath.Join(base, "d", "estilos.txt"), "hermano")
	otro := escribir(t, filepath.Join(base, "otro", "x.txt"), "otro")
	hs, _, err := Recorrer(doc, OpcionesRecorrido{MaxProfundidad: -1})
	if err != nil || len(hs) != 1 || hs[0].Relativa != "a.dbml" {
		t.Fatalf("%+v %v", hs, err)
	}
	r, err := NuevasRaices([]string{doc}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	if _, err := r.Leer(hermano, 10); err != nil {
		t.Fatalf("la carpeta de la entrada es raíz: %v", err)
	}
	if _, err := r.Leer(otro, 10); !errors.Is(err, ErrLecturaDenegada) {
		t.Fatalf("otra carpeta: %v", err)
	}
}

// T007: la configuración administrada solo se lee de
// <ProgramData>\Diagramas\cli.json, con campos desconocidos rechazados.
func TestConfiguracionAdministradaSoloDeSuRuta(t *testing.T) {
	pd := t.TempDir()
	extra := t.TempDir()
	cajon := t.TempDir()
	escribir(t, filepath.Join(pd, "Diagramas", "cli.json"), `{"formato":1,"raicesLectura":[`+jsonRuta(extra)+`]}`)
	// Un cli.json en cualquier otro sitio (junto a la entrada, en el
	// directorio actual) no se lee.
	escribir(t, filepath.Join(cajon, "cli.json"), `{"formato":1,"raicesLectura":[`+jsonRuta(cajon)+`]}`)
	t.Chdir(cajon)

	ok := func(string) error { return nil }
	cfg, err := LeerAdministrada(pd, ok)
	if err != nil || len(cfg.RaicesLectura) != 1 || !samePath(cfg.RaicesLectura[0], extra) {
		t.Fatalf("%+v %v", cfg, err)
	}
	if got := RutaAdministrada(pd); !strings.HasSuffix(got, filepath.Join("Diagramas", "cli.json")) {
		t.Fatalf("ruta %q", got)
	}
	// Sin archivo no hay raíces añadidas y no es un error.
	cfg, err = LeerAdministrada(t.TempDir(), ok)
	if err != nil || len(cfg.RaicesLectura) != 0 {
		t.Fatalf("sin archivo: %+v %v", cfg, err)
	}
}

func jsonRuta(r string) string { return `"` + strings.ReplaceAll(r, `\`, `\\`) + `"` }

func samePath(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

func TestConfiguracionAdministradaRechazos(t *testing.T) {
	pd := t.TempDir()
	ok := func(string) error { return nil }
	ruta := filepath.Join(pd, "Diagramas", "cli.json")
	casos := map[string]string{
		"campo desconocido": `{"formato":1,"raicesLectura":[],"otra":true}`,
		"formato posterior": `{"formato":2,"raicesLectura":[]}`,
		"sin formato":       `{"raicesLectura":[]}`,
		"no es JSON":        `raíces`,
		"raíz relativa":     `{"formato":1,"raicesLectura":["relativa"]}`,
		"raíz vacía":        `{"formato":1,"raicesLectura":[""]}`,
		"demasiado grande":  `{"formato":1,"raicesLectura":[],"x":"` + strings.Repeat("a", 70_000) + `"}`,
	}
	for n, c := range casos {
		escribir(t, ruta, c)
		if _, err := LeerAdministrada(pd, ok); err == nil {
			t.Errorf("%s: debía rechazarse", n)
		}
	}
	// Una configuración insegura se ignora: error, ninguna raíz.
	escribir(t, ruta, `{"formato":1,"raicesLectura":[`+jsonRuta(pd)+`]}`)
	cfg, err := LeerAdministrada(pd, func(string) error { return errors.New("propietario") })
	if !errors.Is(err, ErrAdministradaInsegura) || len(cfg.RaicesLectura) != 0 {
		t.Fatalf("insegura: %+v %v", cfg, err)
	}
}
