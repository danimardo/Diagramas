package menu

import (
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// fake registra la estructura que Construir pide al constructor nativo.
type fake struct{ menus []*cuerpoFalso }

type cuerpoFalso struct {
	etiqueta string
	entradas []entradaFalsa
}

type entradaFalsa struct {
	etiqueta  string
	separador bool
	pulsar    func()
}

func (f *fake) AnadirMenu(etiqueta string) Cuerpo {
	c := &cuerpoFalso{etiqueta: etiqueta}
	f.menus = append(f.menus, c)
	return c
}
func (c *cuerpoFalso) AnadirEntrada(etiqueta string, pulsar func()) {
	c.entradas = append(c.entradas, entradaFalsa{etiqueta: etiqueta, pulsar: pulsar})
}
func (c *cuerpoFalso) AnadirSeparador() {
	c.entradas = append(c.entradas, entradaFalsa{separador: true})
}

// etiquetasDe devuelve un juego completo cuyo texto es la clave con un prefijo.
func etiquetasDe(prefijo string) map[string]string {
	m := map[string]string{}
	for _, k := range Claves() {
		m[k] = prefijo + k
	}
	return m
}

func TestEstructuraTieneArchivoYAyuda(t *testing.T) {
	var acciones []Accion
	for _, m := range Estructura() {
		for _, e := range m.Entradas {
			if e.Accion != "" {
				acciones = append(acciones, e.Accion)
			}
		}
	}
	want := []Accion{AccionNuevo, AccionAbrir, AccionGuardar, AccionSalir, AccionPreferencias, AccionAcercaDe}
	if len(acciones) != len(want) {
		t.Fatalf("acciones %v, esperadas %v", acciones, want)
	}
	for i := range want {
		if acciones[i] != want[i] {
			t.Fatalf("acciones %v, esperadas %v", acciones, want)
		}
	}
}

func TestValidarAceptaElJuegoCompleto(t *testing.T) {
	if _, err := Validar(etiquetasDe("x ")); err != nil {
		t.Fatalf("juego completo rechazado: %v", err)
	}
}

func TestValidarRechazaFaltantesSobrantesYHostiles(t *testing.T) {
	casos := map[string]func(m map[string]string){
		"falta una clave": func(m map[string]string) { delete(m, Claves()[0]) },
		"clave sobrante":  func(m map[string]string) { m["menu.inventada"] = "x" },
		"etiqueta vacía":  func(m map[string]string) { m[Claves()[1]] = "   " },
		"demasiado larga": func(m map[string]string) { m[Claves()[1]] = strings.Repeat("a", 65) },
		"con tabulación":  func(m map[string]string) { m[Claves()[1]] = "a\tb" },
		"con control":     func(m map[string]string) { m[Claves()[1]] = "a\x00b" },
		"con salto":       func(m map[string]string) { m[Claves()[1]] = "a\nb" },
	}
	for nombre, mutar := range casos {
		t.Run(nombre, func(t *testing.T) {
			m := etiquetasDe("")
			mutar(m)
			_, err := Validar(m)
			if !validation.Es(err, CodigoEtiquetasInvalidas) {
				t.Fatalf("esperaba %s, obtuve %v", CodigoEtiquetasInvalidas, err)
			}
		})
	}
}

func TestConstruirTraduceYConectaCadaEntrada(t *testing.T) {
	et, err := Validar(etiquetasDe("T:"))
	if err != nil {
		t.Fatal(err)
	}
	f := &fake{}
	var pulsadas []Accion
	Construir(f, et, func(a Accion) { pulsadas = append(pulsadas, a) })

	if len(f.menus) != 2 || f.menus[0].etiqueta != "T:menu.archivo" || f.menus[1].etiqueta != "T:menu.ayuda" {
		t.Fatalf("menús inesperados: %+v", f.menus)
	}
	var esperadas []Accion
	for _, m := range Estructura() {
		for _, e := range m.Entradas {
			if e.Accion != "" {
				esperadas = append(esperadas, e.Accion)
			}
		}
	}
	for _, c := range f.menus {
		for _, e := range c.entradas {
			if e.separador {
				continue
			}
			if !strings.HasPrefix(e.etiqueta, "T:") {
				t.Fatalf("entrada sin traducir: %q", e.etiqueta)
			}
			e.pulsar()
		}
	}
	if len(pulsadas) != len(esperadas) {
		t.Fatalf("pulsadas %v, esperadas %v", pulsadas, esperadas)
	}
	for i := range esperadas {
		if pulsadas[i] != esperadas[i] {
			t.Fatalf("pulsadas %v, esperadas %v", pulsadas, esperadas)
		}
	}
}

func TestConstruirMuestraElAtajoSinRegistrarlo(t *testing.T) {
	et, _ := Validar(etiquetasDe("T:"))
	f := &fake{}
	Construir(f, et, func(Accion) {})
	var preferencias, nuevo string
	for _, c := range f.menus {
		for _, e := range c.entradas {
			if strings.HasPrefix(e.etiqueta, "T:menu.ayuda.preferencias") {
				preferencias = e.etiqueta
			}
			if strings.HasPrefix(e.etiqueta, "T:menu.archivo.nuevo") {
				nuevo = e.etiqueta
			}
		}
	}
	if preferencias != "T:menu.ayuda.preferencias\tCtrl+," || nuevo != "T:menu.archivo.nuevo\tCtrl+N" {
		t.Fatalf("atajos mostrados: %q y %q", preferencias, nuevo)
	}
}

func TestReconstruirConOtroIdiomaCambiaLasEtiquetas(t *testing.T) {
	es, _ := Validar(etiquetasDe("es:"))
	en, _ := Validar(etiquetasDe("en:"))
	f1, f2 := &fake{}, &fake{}
	Construir(f1, es, func(Accion) {})
	Construir(f2, en, func(Accion) {})
	if f1.menus[0].etiqueta == f2.menus[0].etiqueta || len(f1.menus) != len(f2.menus) {
		t.Fatal("la reconstrucción no cambia las etiquetas conservando la estructura")
	}
}

// La interfaz pide estas mismas claves (features/ventana/menu.ts y su prueba).
func TestClavesCoincidenConLaInterfaz(t *testing.T) {
	want := []string{"menu.archivo", "menu.archivo.nuevo", "menu.archivo.abrir", "menu.archivo.guardar", "menu.archivo.salir", "menu.ayuda", "menu.ayuda.preferencias", "menu.ayuda.acercaDe"}
	got := Claves()
	if len(got) != len(want) {
		t.Fatalf("claves %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("claves %v, esperadas %v", got, want)
		}
	}
}
