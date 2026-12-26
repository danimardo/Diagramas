package search_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/search"
	"diagramas/internal/validation"
)

// lenguajeDefs publica como símbolo cada palabra que sigue a «def » (definición)
// o «ref » (referencia) al principio de una línea.
type lenguajeDefs struct{}

func (lenguajeDefs) Simbolos(f languages.Fuente) []languages.Simbolo {
	var out []languages.Simbolo
	pos := 0
	for linea := range strings.SplitSeq(f.Texto, "\n") {
		for _, p := range []struct {
			pre string
			def bool
		}{{"def ", true}, {"ref ", false}} {
			if nombre, ok := strings.CutPrefix(linea, p.pre); ok {
				nombre = strings.TrimSpace(nombre)
				desde := utf16Len(f.Texto[:pos]) + len(p.pre)
				out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: nombre, Tipo: "tabla",
					Rango: diagrams.Rango{Desde: desde, Hasta: desde + utf16Len(nombre)}, Definicion: p.def})
			}
		}
		pos += len(linea) + 1
	}
	return out
}
func (lenguajeDefs) Reglas() []languages.ReglaCalidad { return nil }
func (lenguajeDefs) Correcciones(languages.Fuente, []diagrams.Diagnostico) []languages.Correccion {
	return nil
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func doc(proyecto, id, texto string) search.Documento {
	return search.Documento{Proyecto: proyecto, ID: id, Lenguaje: diagrams.LenguajeDBML, Revision: 1,
		Cargar: func(context.Context) (string, error) { return texto, nil }}
}

func fuentes(docs ...search.Documento) search.Fuentes {
	return func(a search.Ambito, documentoID string) ([]search.Documento, error) {
		if a == search.AmbitoDocumento {
			for _, d := range docs {
				if d.ID == documentoID {
					return []search.Documento{d}, nil
				}
			}
			return nil, nil
		}
		return docs, nil
	}
}

func nuevo(t *testing.T, o search.Opciones, docs ...search.Documento) *search.Buscador {
	t.Helper()
	reg := languages.NuevoRegistro()
	if err := reg.Registrar(diagrams.LenguajeDBML, lenguajeDefs{}); err != nil {
		t.Fatal(err)
	}
	b := search.Nuevo(reg, fuentes(docs...), o)
	t.Cleanup(b.Cerrar)
	return b
}

func buscar(t *testing.T, b *search.Buscador, c search.Consulta) search.Resultado {
	t.Helper()
	id, err := b.Buscar(c)
	if err != nil {
		t.Fatalf("Buscar: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	r, err := b.Esperar(ctx, id)
	if err != nil {
		t.Fatalf("Esperar: %v", err)
	}
	return r
}

func consulta(texto string) search.Consulta {
	return search.Consulta{Texto: texto, Modo: search.ModoTexto, Ambito: search.AmbitoProyecto}
}

func total(r search.Resultado) int {
	n := 0
	for _, g := range r.Grupos {
		n += len(g.Coincidencias)
	}
	return n
}

func codigo(t *testing.T, err error, esperado string) {
	t.Helper()
	if !validation.Es(err, esperado) {
		t.Fatalf("esperaba %s, obtuve %v", esperado, err)
	}
}

func TestAgrupaPorProyectoYDocumento(t *testing.T) {
	b := nuevo(t, search.Opciones{},
		doc("p1", "a", "Table IdCliente {\n  IdCliente int\n}\n"),
		doc("p1", "b", "sin nada\n"),
		doc("p2", "c", "😀 IdCliente aquí\n"),
	)
	r := buscar(t, b, consulta("IdCliente"))
	if r.Estado != search.Completo {
		t.Fatalf("estado %s", r.Estado)
	}
	if len(r.Grupos) != 2 {
		t.Fatalf("grupos %+v", r.Grupos)
	}
	g := r.Grupos[0]
	if g.Proyecto != "p1" || g.DocumentoID != "a" || len(g.Coincidencias) != 2 {
		t.Fatalf("grupo 0: %+v", g)
	}
	if got := g.Coincidencias[0]; got.Rango != (diagrams.Rango{Desde: 6, Hasta: 15}) || got.Contexto != "Table IdCliente {" {
		t.Fatalf("coincidencia 0: %+v", got)
	}
	// Segunda línea: «Table IdCliente {\n» son 18 unidades; la línea sigue con dos espacios.
	if got := g.Coincidencias[1].Rango; got != (diagrams.Rango{Desde: 20, Hasta: 29}) {
		t.Fatalf("rango 1: %+v", got)
	}
	// El emoji ocupa dos unidades UTF-16: «😀 » son 3 unidades.
	if g2 := r.Grupos[1]; g2.Proyecto != "p2" || g2.Coincidencias[0].Rango != (diagrams.Rango{Desde: 3, Hasta: 12}) {
		t.Fatalf("grupo 1: %+v", g2)
	}
}

func TestSinResultados(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", "nada de nada\n"))
	r := buscar(t, b, consulta("IdCliente"))
	if r.Estado != search.Completo || len(r.Grupos) != 0 {
		t.Fatalf("sin resultados: %+v", r)
	}
}

func TestOpcionesDeCoincidencia(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", "Cliente\ncliente\nClientes\nel Cliente_2\nun Cliente.\n"))
	cuenta := func(c search.Consulta) int { return total(buscar(t, b, c)) }
	c := consulta("cliente")
	if n := cuenta(c); n != 5 {
		t.Fatalf("parcial sin mayúsculas: %d", n)
	}
	c.Mayusculas = true
	if n := cuenta(c); n != 1 {
		t.Fatalf("con mayúsculas: %d", n)
	}
	c = consulta("Cliente")
	c.Exacta, c.Mayusculas = true, true
	if n := cuenta(c); n != 2 { // «Cliente» y «un Cliente.»; no «Clientes» ni «Cliente_2»
		t.Fatalf("exacta: %d", n)
	}
	c = consulta(`^C\w+$`)
	c.Regex = true
	c.Mayusculas = true
	if n := cuenta(c); n != 2 {
		t.Fatalf("regex: %d", n)
	}
	c = consulta("a.b") // sin regex el punto es literal
	if n := cuenta(c); n != 0 {
		t.Fatalf("literal: %d", n)
	}
}

func TestContextoRecortado(t *testing.T) {
	larga := strings.Repeat("x", 300) + " IdCliente " + strings.Repeat("y", 300)
	b := nuevo(t, search.Opciones{}, doc("p", "a", larga+"\n"))
	r := buscar(t, b, consulta("IdCliente"))
	ctxt := r.Grupos[0].Coincidencias[0].Contexto
	if n := len([]rune(ctxt)); n > 160 || !strings.Contains(ctxt, "IdCliente") {
		t.Fatalf("contexto de %d caracteres: %q", n, ctxt)
	}
}

func TestExpresionNoValidaSeRechazaEnGoYSeRecupera(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", "abc\n"))
	c := consulta("(abc")
	c.Regex = true
	_, err := b.Buscar(c)
	codigo(t, err, search.CodigoRegexNoValida)
	if e, ok := errors.AsType[*validation.Error](err); ok && len(e.Parametros) != 0 {
		t.Fatalf("el error no debe transportar la expresión: %v", e.Parametros)
	}
	c.Texto = "a(?=b)" // anticipación: válida en JavaScript, no en RE2
	_, err = b.Buscar(c)
	codigo(t, err, search.CodigoRegexNoValida)
	// Recuperación: la siguiente consulta válida funciona.
	c.Texto = "a.c"
	if n := total(buscar(t, b, c)); n != 1 {
		t.Fatalf("tras el rechazo: %d", n)
	}
}

func TestExpresionCatastroficaTerminaEnTiempoLineal(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", strings.Repeat("a", 50000)+"b\n"))
	c := consulta("(a+)+$")
	c.Regex = true
	ini := time.Now()
	r := buscar(t, b, c)
	if r.Estado != search.Completo || time.Since(ini) > 5*time.Second {
		t.Fatalf("estado %s en %v", r.Estado, time.Since(ini))
	}
}

func TestTopeDeResultadosDa10000YParcial(t *testing.T) {
	// Plazo amplio: esta prueba aísla el tope de resultados; con la máquina
	// cargada y -race, el de 2 s podía saltar antes (se midió en integración).
	b := nuevo(t, search.Opciones{Limite: time.Minute}, doc("p", "a", strings.Repeat("x\n", 15000)), doc("p", "b", "x\n"))
	r := buscar(t, b, consulta("x"))
	if r.Estado != search.Parcial || total(r) != 10000 {
		t.Fatalf("estado %s con %d resultados", r.Estado, total(r))
	}
	if search.MaxResultados != 10000 || search.Limite != 2*time.Second {
		t.Fatal("los topes de D-004-2 son 10.000 resultados y 2 s")
	}
}

func TestTopePropioDeOpciones(t *testing.T) {
	b := nuevo(t, search.Opciones{MaxResultados: 3}, doc("p", "a", "x\nx\nx\nx\n"))
	if r := buscar(t, b, consulta("x")); r.Estado != search.Parcial || total(r) != 3 {
		t.Fatalf("%s %d", r.Estado, total(r))
	}
}

// bloqueado es un documento que no termina de cargar hasta que se cancela.
func bloqueado(id string, entra chan<- struct{}) search.Documento {
	return search.Documento{Proyecto: "p", ID: id, Lenguaje: diagrams.LenguajeDBML, Revision: 1,
		Cargar: func(ctx context.Context) (string, error) {
			select {
			case entra <- struct{}{}:
			default:
			}
			<-ctx.Done()
			return "", ctx.Err()
		}}
}

func TestLimiteDeTiempoDaParcialConLoEncontrado(t *testing.T) {
	b := nuevo(t, search.Opciones{Limite: 50 * time.Millisecond}, doc("p", "a", "x\n"), bloqueado("lento", nil))
	r := buscar(t, b, consulta("x"))
	if r.Estado != search.Parcial || total(r) != 1 {
		t.Fatalf("estado %s con %d resultados", r.Estado, total(r))
	}
}

func TestCancelacion(t *testing.T) {
	entra := make(chan struct{}, 1)
	b := nuevo(t, search.Opciones{}, doc("p", "a", "x\n"), bloqueado("lento", entra))
	id, err := b.Buscar(consulta("x"))
	if err != nil {
		t.Fatal(err)
	}
	<-entra
	if _, terminada, _ := b.Resultado(id); terminada {
		t.Fatal("la búsqueda no debería haber terminado")
	}
	b.Cancelar(id)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r, err := b.Esperar(ctx, id)
	if err != nil || r.Estado != search.Cancelado {
		t.Fatalf("cancelada: %+v %v", r, err)
	}
	if total(r) != 1 {
		t.Fatalf("lo encontrado antes de cancelar se conserva: %d", total(r))
	}
	b.Cancelar(id)            // repetir no hace nada
	b.Cancelar("desconocida") // tampoco una desconocida
	// Recuperación: una búsqueda nueva funciona.
	b2 := nuevo(t, search.Opciones{}, doc("p", "a", "x\n"))
	if n := total(buscar(t, b2, consulta("x"))); n != 1 {
		t.Fatalf("tras cancelar: %d", n)
	}
}

func TestUnaBusquedaNuevaCancelaLaAnterior(t *testing.T) {
	entra := make(chan struct{}, 1)
	b := nuevo(t, search.Opciones{}, bloqueado("lento", entra))
	id1, err := b.Buscar(consulta("x"))
	if err != nil {
		t.Fatal(err)
	}
	<-entra
	id2, err := b.Buscar(consulta("y"))
	if err != nil {
		t.Fatal(err)
	}
	if id1 == id2 {
		t.Fatal("los identificadores deben ser distintos")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r, err := b.Esperar(ctx, id1)
	if err != nil || r.Estado != search.Cancelado {
		t.Fatalf("la anterior debía quedar cancelada: %+v %v", r, err)
	}
	b.Cancelar(id2)
}

func TestOperacionDesconocida(t *testing.T) {
	b := nuevo(t, search.Opciones{})
	_, _, err := b.Resultado("nada")
	codigo(t, err, search.CodigoOperacionDesconocida)
}

func TestBusquedaEstructural(t *testing.T) {
	b := nuevo(t, search.Opciones{},
		doc("p", "a", "def Cliente\nref Cliente\nref Cliente\ndef Pedido\nCliente en texto\n"))
	c := consulta("Cliente")
	c.Modo = search.ModoDefinicion
	r := buscar(t, b, c)
	if total(r) != 1 || r.Grupos[0].Coincidencias[0].Rango != (diagrams.Rango{Desde: 4, Hasta: 11}) {
		t.Fatalf("definiciones: %+v", r)
	}
	c.Modo = search.ModoReferencias
	if r = buscar(t, b, c); total(r) != 2 {
		t.Fatalf("referencias: %+v", r)
	}
	// «Pedido» no es una referencia de «Cliente»; la exacta no admite «Cli».
	c.Texto, c.Exacta = "Cli", true
	if r = buscar(t, b, c); total(r) != 0 {
		t.Fatalf("exacta: %+v", r)
	}
	c.Exacta, c.Tipos = false, []string{"columna"}
	if r = buscar(t, b, c); total(r) != 0 {
		t.Fatalf("tipo sin símbolos: %+v", r)
	}
	c.Tipos = []string{"tabla"}
	if r = buscar(t, b, c); total(r) != 2 {
		t.Fatalf("tipo con símbolos: %+v", r)
	}
	// Un lenguaje sin adaptador registrado no aporta símbolos y no falla.
	otro := search.Documento{Proyecto: "p", ID: "z", Lenguaje: diagrams.LenguajeBPMN, Revision: 1,
		Cargar: func(context.Context) (string, error) { return "ref Cliente\n", nil }}
	b2 := nuevo(t, search.Opciones{}, otro)
	if r = buscar(t, b2, c); total(r) != 0 || r.Estado != search.Completo {
		t.Fatalf("sin adaptador: %+v", r)
	}
}

func TestTipoFiltraPorLenguajeEnBusquedaDeTexto(t *testing.T) {
	a := doc("p", "a", "x\n")
	m := doc("p", "m", "x\n")
	m.Lenguaje = diagrams.LenguajeMermaid
	b := nuevo(t, search.Opciones{}, a, m)
	c := consulta("x")
	c.Tipos = []string{"mermaid"}
	r := buscar(t, b, c)
	if len(r.Grupos) != 1 || r.Grupos[0].DocumentoID != "m" {
		t.Fatalf("%+v", r)
	}
}

func TestAmbitoDocumento(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", "x\n"), doc("p", "b", "x\nx\n"))
	c := consulta("x")
	c.Ambito, c.DocumentoID = search.AmbitoDocumento, "b"
	if r := buscar(t, b, c); len(r.Grupos) != 1 || r.Grupos[0].DocumentoID != "b" || total(r) != 2 {
		t.Fatalf("%+v", r)
	}
}

func TestProgresoEsSoloUnAviso(t *testing.T) {
	var mu sync.Mutex
	var ultimo, llamadas int
	var op string
	b := nuevo(t, search.Opciones{Progreso: func(o string, n int) {
		mu.Lock()
		defer mu.Unlock()
		op, ultimo, llamadas = o, n, llamadas+1
	}}, doc("p", "a", "x\nx\nx\n"))
	id, err := b.Buscar(consulta("x"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, err := b.Esperar(ctx, id); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if llamadas == 0 || ultimo != 3 || op != id {
		t.Fatalf("progreso: %d llamadas, último %d, op %q", llamadas, ultimo, op)
	}
}

func TestLecturaConcurrenteDeResultados(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", strings.Repeat("x\n", 5000)))
	id, err := b.Buscar(consulta("x"))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 50 {
				if _, _, err := b.Resultado(id); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
}

// casosConsulta es una fila de tests/validation/casos-004.json (T006, VAL-001).
type casoConsulta struct {
	Nombre       string `json:"nombre"`
	Texto        string `json:"texto"`
	RepetirTexto int    `json:"repetirTexto"`
	Regex        bool   `json:"regex"`
	Modo         string `json:"modo"`
	Ambito       string `json:"ambito"`
	DocumentoID  string `json:"documentoId"`
	Codigo       string `json:"codigo"`
}

func TestCasosCompartidosDeConsulta(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("..", "..", "tests", "validation", "casos-004.json"))
	if err != nil {
		t.Fatal(err)
	}
	var archivo struct {
		Consulta []casoConsulta `json:"consultaBusqueda"`
	}
	if err := json.Unmarshal(datos, &archivo); err != nil {
		t.Fatal(err)
	}
	if len(archivo.Consulta) == 0 {
		t.Fatal("sin casos")
	}
	b := nuevo(t, search.Opciones{}, doc("p", "doc-1", "Cliente\n"))
	for _, c := range archivo.Consulta {
		t.Run(c.Nombre, func(t *testing.T) {
			texto := c.Texto
			if c.RepetirTexto > 0 {
				texto = strings.Repeat("a", c.RepetirTexto)
			}
			id, err := b.Buscar(search.Consulta{Texto: texto, Regex: c.Regex, Modo: search.Modo(c.Modo),
				Ambito: search.Ambito(c.Ambito), DocumentoID: c.DocumentoID})
			if c.Codigo == "" {
				if err != nil {
					t.Fatalf("se esperaba válida, se obtuvo %v", err)
				}
				b.Cancelar(id)
				return
			}
			codigo(t, err, c.Codigo)
		})
	}
}

func TestVariasCoincidenciasEnUnaLinea(t *testing.T) {
	b := nuevo(t, search.Opciones{}, doc("p", "a", "😀ab ab\nab😀ab\n"))
	r := buscar(t, b, consulta("ab"))
	var got []diagrams.Rango
	for _, c := range r.Grupos[0].Coincidencias {
		got = append(got, c.Rango)
	}
	want := []diagrams.Rango{{Desde: 2, Hasta: 4}, {Desde: 5, Hasta: 7}, {Desde: 8, Hasta: 10}, {Desde: 12, Hasta: 14}}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rangos %v, esperaba %v", got, want)
		}
	}
}

// 002 T093 (RF-088, CA-088): el índice de símbolos se descarta y se reconstruye
// en la siguiente búsqueda, con el mismo resultado.
func TestIndicesSeVacianYSeReconstruyenAlBuscar(t *testing.T) {
	d := doc("p", "a", "def clientes\nref clientes\n")
	b := nuevo(t, search.Opciones{}, d)
	c := consulta("clientes")
	c.Modo = search.ModoDefinicion
	antes := total(buscar(t, b, c))
	if antes != 1 || b.Indices() != 1 {
		t.Fatalf("coincidencias %d, índices %d", antes, b.Indices())
	}
	if n := b.VaciarIndices(); n != 1 || b.Indices() != 0 {
		t.Fatalf("vaciados %d, quedan %d", n, b.Indices())
	}
	if despues := total(buscar(t, b, c)); despues != antes || b.Indices() != 1 {
		t.Fatalf("tras regenerar: %d coincidencias, %d índices", despues, b.Indices())
	}
}
