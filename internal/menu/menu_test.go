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
	etiqueta   string
	separador  bool
	habilitada bool
	pulsar     func()
}

func (f *fake) AnadirMenu(etiqueta string) Cuerpo {
	c := &cuerpoFalso{etiqueta: etiqueta}
	f.menus = append(f.menus, c)
	return c
}
func (c *cuerpoFalso) AnadirEntrada(etiqueta string, habilitada bool, pulsar func()) {
	c.entradas = append(c.entradas, entradaFalsa{etiqueta: etiqueta, habilitada: habilitada, pulsar: pulsar})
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

func TestEstructuraTieneArchivoEditarVerYAyuda(t *testing.T) {
	var acciones []Accion
	for _, m := range Estructura() {
		for _, e := range m.Entradas {
			if e.Accion != "" {
				acciones = append(acciones, e.Accion)
			}
		}
	}
	want := []Accion{AccionNuevo, AccionNuevoProyecto, AccionAbrir, AccionAnadirAProyecto, AccionGuardar, AccionGuardarComo, AccionGuardarProyecto, AccionGuardarVentana, AccionGuardarTodo, AccionCerrar, AccionCerrarTodo, AccionSalir, AccionRenombrar, AccionInicio, AccionHistorial, AccionComparar, AccionPreferencias, AccionDiagnostico, AccionAcercaDe}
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
	Construir(f, et, nil, func(a Accion) { pulsadas = append(pulsadas, a) })

	if len(f.menus) != 4 || f.menus[0].etiqueta != "T:menu.archivo" || f.menus[1].etiqueta != "T:menu.editar" || f.menus[2].etiqueta != "T:menu.ver" || f.menus[3].etiqueta != "T:menu.ayuda" {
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
	Construir(f, et, nil, func(Accion) {})
	var preferencias, nuevo string
	for _, c := range f.menus {
		for _, e := range c.entradas {
			if strings.HasPrefix(e.etiqueta, "T:menu.ayuda.preferencias") {
				preferencias = e.etiqueta
			}
			if strings.HasPrefix(e.etiqueta, "T:menu.archivo.nuevo\t") {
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
	Construir(f1, es, nil, func(Accion) {})
	Construir(f2, en, nil, func(Accion) {})
	if f1.menus[0].etiqueta == f2.menus[0].etiqueta || len(f1.menus) != len(f2.menus) {
		t.Fatal("la reconstrucción no cambia las etiquetas conservando la estructura")
	}
}

// La interfaz pide estas mismas claves (features/ventana/menu.ts y su prueba).
func TestClavesCoincidenConLaInterfaz(t *testing.T) {
	want := []string{"menu.archivo", "menu.archivo.nuevo", "menu.archivo.nuevoProyecto", "menu.archivo.abrir", "menu.archivo.anadirAProyecto", "menu.archivo.guardar", "menu.archivo.guardarComo", "menu.archivo.guardarProyecto", "menu.archivo.guardarVentana", "menu.archivo.guardarTodo", "menu.archivo.cerrar", "menu.archivo.cerrarTodo", "menu.archivo.salir", "menu.editar", "menu.editar.renombrar", "menu.ver", "menu.ver.inicio", "menu.ver.historial", "menu.ver.comparar", "menu.ayuda", "menu.ayuda.preferencias", "menu.ayuda.diagnostico", "menu.ayuda.acercaDe"}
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

// 001 T054: Renombrar, Historial y Comparar y migrar solo están habilitadas
// cuando la interfaz dice que proceden; las demás entradas siempre lo están.
func TestConstruirHabilitaLasEntradasCondicionalesSoloSiProceden(t *testing.T) {
	et, _ := Validar(etiquetasDe("T:"))
	estado := func(hab Habilitadas) map[string]bool {
		f := &fake{}
		Construir(f, et, hab, func(Accion) {})
		out := map[string]bool{}
		for _, c := range f.menus {
			for _, e := range c.entradas {
				if !e.separador {
					out[strings.SplitN(e.etiqueta, "\t", 2)[0]] = e.habilitada
				}
			}
		}
		return out
	}
	ninguna := estado(nil)
	for _, k := range []string{"T:menu.editar.renombrar", "T:menu.ver.historial", "T:menu.ver.comparar", "T:menu.archivo.guardarComo", "T:menu.archivo.guardarProyecto", "T:menu.archivo.guardarVentana", "T:menu.archivo.anadirAProyecto"} {
		if ninguna[k] {
			t.Errorf("%s debe estar deshabilitada sin documento ni selección", k)
		}
	}
	for _, k := range []string{"T:menu.archivo.nuevo", "T:menu.archivo.nuevoProyecto", "T:menu.archivo.salir", "T:menu.archivo.guardarTodo", "T:menu.ayuda.preferencias", "T:menu.ayuda.diagnostico", "T:menu.ayuda.acercaDe"} {
		if !ninguna[k] {
			t.Errorf("%s debe estar siempre habilitada", k)
		}
	}
	solo := estado(Habilitadas{AccionRenombrar: true})
	if !solo["T:menu.editar.renombrar"] || solo["T:menu.ver.historial"] || solo["T:menu.ver.comparar"] {
		t.Fatalf("estado %v", solo)
	}
	// Una acción no condicional en el conjunto no cambia nada.
	if !estado(Habilitadas{AccionGuardar: true})["T:menu.archivo.guardar"] {
		t.Fatal("guardar siempre habilitada")
	}
}

// F2 se muestra como texto: la entrada no registra el atajo, de modo que la
// pulsación llega solo a la ventana y no se ejecuta dos veces.
func TestRenombrarMuestraF2SinRegistrarlo(t *testing.T) {
	et, _ := Validar(etiquetasDe("T:"))
	f := &fake{}
	Construir(f, et, Habilitadas{AccionRenombrar: true}, func(Accion) {})
	var visto string
	for _, c := range f.menus {
		for _, e := range c.entradas {
			if strings.HasPrefix(e.etiqueta, "T:menu.editar.renombrar") {
				visto = e.etiqueta
			}
		}
	}
	if visto != "T:menu.editar.renombrar\tF2" {
		t.Fatalf("etiqueta %q", visto)
	}
}

// RF-013: Guardar como no tiene atajo y Guardar todo muestra Ctrl+Shift+S.
func TestGuardarComoSinAtajoYGuardarTodoConAtajo(t *testing.T) {
	atajos := map[Accion]string{}
	for _, m := range Estructura() {
		for _, e := range m.Entradas {
			atajos[e.Accion] = e.Atajo
		}
	}
	if atajos[AccionGuardarComo] != "" || atajos[AccionGuardarTodo] != "Ctrl+Shift+S" {
		t.Fatalf("atajos %q %q", atajos[AccionGuardarComo], atajos[AccionGuardarTodo])
	}
}

func TestValidarHabilitadas(t *testing.T) {
	h, err := ValidarHabilitadas([]string{"renombrar", "comparar"})
	if err != nil || !h[AccionRenombrar] || !h[AccionComparar] || h[AccionHistorial] {
		t.Fatalf("%v %v", h, err)
	}
	if h, err = ValidarHabilitadas(nil); err != nil || len(h) != 0 {
		t.Fatalf("vacío: %v %v", h, err)
	}
	casos := map[string][]string{
		"desconocida":    {"inventada"},
		"no condicional": {"guardar"},
		"repetida":       {"historial", "historial"},
		"demasiadas":     {"renombrar", "historial", "comparar", "guardar-como", "guardar-proyecto", "guardar-ventana", "anadir-a-proyecto", "renombrar"},
		"con control":    {"re\x00nombrar"},
	}
	for nombre, in := range casos {
		if _, err := ValidarHabilitadas(in); !validation.Es(err, CodigoAccionInvalida) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}
