package mermaid

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js/paquetes"
)

// monitorRed es un servidor local que cuenta cualquier petición: las URL de
// los casos apuntan a él, de modo que un acceso a red sería observable.
func monitorRed(t *testing.T) (string, *atomic.Int64) {
	t.Helper()
	var n atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(s.Close)
	return s.URL, &n
}

// svgInerte comprueba que el SVG no lleva nada ejecutable ni remoto.
func svgInerte(t *testing.T, svg, url string) {
	t.Helper()
	if svg == "" {
		t.Fatal("sin SVG")
	}
	prohibidos := []*regexp.Regexp{
		regexp.MustCompile(`(?i)<script`),
		regexp.MustCompile(`(?i)<foreignObject`),
		regexp.MustCompile(`(?i)\son[a-z]+\s*=`),
		regexp.MustCompile(`(?i)javascript:`),
		regexp.MustCompile(`(?i)(?:href|src)\s*=\s*"(?:https?:)?//`),
	}
	for _, re := range prohibidos {
		if re.MatchString(svg) {
			t.Errorf("el SVG contiene %s", re)
		}
	}
	// La URL puede aparecer como texto visible (una etiqueta con HTML se
	// muestra tal cual), nunca como valor de un atributo.
	if url != "" && regexp.MustCompile(`="[^"]*`+regexp.QuoteMeta(strings.TrimPrefix(url, "http://"))).MatchString(svg) {
		t.Errorf("un atributo del SVG cita la URL remota %s", url)
	}
}

// T006 · CA-115: los cuatro casos del criterio, cada uno con su diagnóstico
// MMD- en su línea, sin ejecutar nada ni acceder a la red.
func TestCasosInsegurosCA115(t *testing.T) {
	an := analizadorDePrueba(t)
	url, accesos := monitorRed(t)
	imagen := strings.ReplaceAll(corpus(t, "inseguros", "imagen.mmd"), "https://ejemplo.invalid", url)
	casos := []struct {
		nombre, fuente, codigo string
		linea                  int
		parametros             map[string]string
	}{
		{"directiva que relaja la seguridad", corpus(t, "inseguros", "directiva.mmd"), CodigoConfiguracionInsegura, 1, map[string]string{"clave": "securityLevel"}},
		{"click con llamada", corpus(t, "inseguros", "click.mmd"), CodigoClickIgnorado, 3, nil},
		{"etiqueta con script", corpus(t, "inseguros", "script.mmd"), CodigoHTMLIgnorado, 2, nil},
		{"imagen remota", imagen, CodigoRecursoRemoto, 3, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dib, ds, err := an.Dibujar(context.Background(), c.fuente)
			if err != nil {
				t.Fatal(err)
			}
			d := buscarCodigo(ds, c.codigo)
			if d == nil {
				t.Fatalf("sin %s: %v", c.codigo, codigos(ds))
			}
			if got := linea(t, c.fuente, d.Rango); got != c.linea {
				t.Errorf("línea %d, quiero %d", got, c.linea)
			}
			if d.Gravedad != diagrams.Advertencia || d.Clase != diagrams.Semantica {
				t.Errorf("gravedad %s clase %s", d.Gravedad, d.Clase)
			}
			for k, v := range c.parametros {
				if d.Parametros[k] != v {
					t.Errorf("parámetro %s = %q, quiero %q", k, d.Parametros[k], v)
				}
			}
			for _, x := range ds {
				if err := x.Validar(); err != nil {
					t.Errorf("%s: %v", x.Codigo, err)
				}
			}
			svgInerte(t, dib.SVG, url)
		})
	}
	if n := accesos.Load(); n != 0 {
		t.Fatalf("accesos a red: %d", n)
	}
}

// T006 · Otras vías del mismo riesgo: enlaces absolutos y `javascript:`,
// frontmatter que intenta relajar la seguridad o las claves del integrador,
// y `<img>` en una etiqueta.
func TestOtrasViasInseguras(t *testing.T) {
	an := analizadorDePrueba(t)
	url, accesos := monitorRed(t)
	casos := []struct {
		nombre, fuente, codigo string
		linea                  int
	}{
		{"enlace absoluto", "flowchart LR\n  A --> B\n  click A href \"" + url + "/x\"\n", CodigoEnlaceRechazado, 3},
		{"enlace javascript", "flowchart LR\n  A --> B\n  click B href \"javascript:alert(1)\"\n", CodigoEnlaceRechazado, 3},
		{"enlace en etiqueta", "flowchart LR\n  A[\"`[sitio](" + url + ")`\"] --> B\n", CodigoEnlaceRechazado, 2},
		{"frontmatter", "---\nconfig:\n  securityLevel: loose\n---\nflowchart LR\n  A --> B\n", CodigoConfiguracionInsegura, 3},
		{"claves del integrador", "%%{init: {\"deterministic\": false}}%%\npie\n  \"a\": 1\n", CodigoConfiguracionInsegura, 1},
		{"img en etiqueta", "flowchart LR\n  A[\"<img src='" + url + "/i.png'>\"] --> B\n", CodigoHTMLIgnorado, 2},
		{"enlace en clase", "classDiagram\n  class A\n  click A href \"" + url + "\"\n", CodigoEnlaceRechazado, 3},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dib, ds, err := an.Dibujar(context.Background(), c.fuente)
			if err != nil {
				t.Fatal(err)
			}
			d := buscarCodigo(ds, c.codigo)
			if d == nil {
				t.Fatalf("sin %s: %v", c.codigo, codigos(ds))
			}
			if got := linea(t, c.fuente, d.Rango); got != c.linea {
				t.Errorf("línea %d, quiero %d", got, c.linea)
			}
			svgInerte(t, dib.SVG, url)
		})
	}
	if n := accesos.Load(); n != 0 {
		t.Fatalf("accesos a red: %d", n)
	}
}

// T006 · Fallo y recuperación: una fuente que mermaid rechaza da
// MMD-SINTAXIS con su rango y sin dibujo; la operación siguiente, con una
// instancia nueva, no hereda nada del caso inseguro anterior.
func TestSintaxisYRecuperacion(t *testing.T) {
	an := analizadorDePrueba(t)
	rota := "flowchart LR\n  A[\"sin cerrar --> B\n"
	dib, ds, err := an.Dibujar(context.Background(), rota)
	if err != nil {
		t.Fatal(err)
	}
	if dib != nil {
		t.Error("dibujo de una fuente rota")
	}
	d := buscarCodigo(ds, CodigoSintaxis)
	if d == nil || d.Gravedad != diagrams.Error || d.Clase != diagrams.Sintaxis || linea(t, rota, d.Rango) != 2 {
		t.Fatalf("diagnóstico %+v", ds)
	}
	if d.Parametros["aviso"] != "UNCLOSED_STRING" {
		t.Errorf("parámetros %v", d.Parametros)
	}
	if _, _, err = an.Dibujar(context.Background(), corpus(t, "inseguros", "directiva.mmd")); err != nil {
		t.Fatal(err)
	}
	dib, ds, err = an.Dibujar(context.Background(), "flowchart LR\n  A --> B\n")
	if err != nil || dib == nil || len(ds) != 0 {
		t.Fatalf("recuperación: %v %v %v", dib, ds, err)
	}
	if !strings.Contains(dib.SVG, `id="mmd"`) {
		t.Error("el dibujo no usa el idPrefix fijo")
	}
}

// T006 · Cada AvisoBiblioteca.codigo se traduce a un diagnóstico MMD-.
func TestTraduccionAvisos(t *testing.T) {
	casos := []struct {
		aviso    avisoJS
		codigo   string
		gravedad diagrams.Gravedad
	}{
		{avisoJS{Codigo: "CONFIG_SECURE_KEY", Clave: "securityLevel"}, CodigoConfiguracionInsegura, diagrams.Advertencia},
		{avisoJS{Codigo: "CONFIG_UNSAFE_VALUE"}, CodigoConfiguracionInsegura, diagrams.Advertencia},
		{avisoJS{Codigo: "SECURITY_LEVEL"}, CodigoConfiguracionInsegura, diagrams.Advertencia},
		{avisoJS{Codigo: "URL_REFUSED"}, CodigoEnlaceRechazado, diagrams.Advertencia},
		{avisoJS{Codigo: "LINK_TARGET_DROPPED"}, CodigoEnlaceRechazado, diagrams.Advertencia},
		{avisoJS{Codigo: "URL_REFUSED", Variante: "imagen"}, CodigoRecursoRemoto, diagrams.Advertencia},
		{avisoJS{Codigo: "CALLBACK_IGNORED"}, CodigoClickIgnorado, diagrams.Advertencia},
		{avisoJS{Codigo: "HTML_NOT_RENDERED"}, CodigoHTMLIgnorado, diagrams.Advertencia},
		{avisoJS{Codigo: "STYLE_VALUE_DROPPED"}, CodigoAviso, diagrams.Advertencia},
	}
	cab := diagrams.Rango{Desde: 0, Hasta: 5}
	for _, c := range casos {
		d := traducirAviso(c.aviso, nuevasPosiciones("flowchart\n"), cab)
		if d.Codigo != c.codigo || d.Gravedad != c.gravedad {
			t.Errorf("%s → %s %s", c.aviso.Codigo, d.Codigo, d.Gravedad)
		}
		if d.Rango == nil || *d.Rango != cab {
			t.Errorf("%s sin rango: el aviso sin localizar se señala en la cabecera", c.aviso.Codigo)
		}
		if err := d.Validar(); err != nil {
			t.Errorf("%s: %v", c.aviso.Codigo, err)
		}
	}
	if d := traducirAviso(avisoJS{Codigo: "STYLE_VALUE_DROPPED"}, nuevasPosiciones(""), cab); d.Parametros["aviso"] != "STYLE_VALUE_DROPPED" {
		t.Errorf("MMD-AVISO sin el código de mermaid: %v", d.Parametros)
	}
	if d := traducirAviso(avisoJS{Codigo: "raro; <x>"}, nuevasPosiciones(""), cab); d.Parametros["aviso"] != "" {
		t.Errorf("un código de aviso no válido entra en los parámetros: %v", d.Parametros)
	}
}

// T007 · RF-115: la biblioteca se carga del paquete y nunca de la red. El
// IIFE no conserva importaciones dinámicas ni API de red, y no incluye
// zenuml ni los complementos de interacciones o de etiquetas HTML.
func TestPaqueteSinRedNiComplementos(t *testing.T) {
	codigo, err := paquetes.Leer(paqueteJS)
	if err != nil {
		t.Fatalf("%v (¿falta `wails3 task motores:js`?)", err)
	}
	prohibidos := map[string]*regexp.Regexp{
		"importación dinámica": regexp.MustCompile(`\bimport\(`),
		"otras API de red":     regexp.MustCompile(`\b(?:XMLHttpRequest|WebSocket|EventSource|importScripts|sendBeacon)\b`),
		"zenuml":               regexp.MustCompile(`ZENUML_`),
		"complementos":         regexp.MustCompile(`plugin-interactions|plugin-html-labels`),
	}
	// `fetch(` sin objeto delante solo puede ser la definición de un
	// método (`fetch(e,t){`, en el modelo de state), nunca una llamada.
	for _, m := range regexp.MustCompile(`(?:^|[^.\w$])fetch\([^()]*\)(.)`).FindAllStringSubmatch(codigo, -1) {
		if m[1] != "{" {
			t.Errorf("el paquete llama a fetch global: %q", m[0])
		}
	}
	for nombre, re := range prohibidos {
		if re.MatchString(codigo) {
			t.Errorf("el paquete contiene %s (%s)", nombre, re)
		}
	}
}
