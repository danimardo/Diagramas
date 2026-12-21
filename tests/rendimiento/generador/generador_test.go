package generador

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func mustGenerar(t *testing.T, e Escenario, semilla uint64) []byte {
	t.Helper()
	b, err := Generar(e, semilla)
	if err != nil {
		t.Fatalf("Generar(%s): %v", e.ID, err)
	}
	return b
}

// TestEscenariosDeReferencia fija los tamaños de RNF-071, CA-072 y D-017-1.
func TestEscenariosDeReferencia(t *testing.T) {
	quiero := map[string]Tamanos{
		"dbml":        {Tablas: 1000, Columnas: 10000, Relaciones: 3000},
		"dbml-estres": {Tablas: 5000, Columnas: 50000, Relaciones: 15000},
		"secuencias":  {Participantes: 100, Mensajes: 2000, Fragmentos: 200},
		"bpmn":        {Carriles: 20, Elementos: 1000, Flujos: 1500},
		"mermaid":     {Nodos: 1000, Aristas: 3000},
	}
	esc := Escenarios()
	if len(esc) != len(quiero) {
		t.Fatalf("hay %d escenarios, se esperaban %d", len(esc), len(quiero))
	}
	for _, e := range esc {
		q, ok := quiero[e.ID]
		if !ok {
			t.Fatalf("escenario inesperado %q", e.ID)
		}
		if e.Tamanos != q {
			t.Errorf("%s: tamaños %+v, se esperaban %+v", e.ID, e.Tamanos, q)
		}
		if e.Semilla == 0 {
			t.Errorf("%s: la semilla fija no puede ser 0", e.ID)
		}
	}
}

// TestDeterminismo: la misma semilla produce el mismo modelo; otra semilla, otro.
func TestDeterminismo(t *testing.T) {
	for _, e := range Escenarios() {
		t.Run(e.ID, func(t *testing.T) {
			a := mustGenerar(t, e, e.Semilla)
			b := mustGenerar(t, e, e.Semilla)
			if !bytes.Equal(a, b) {
				t.Fatal("la misma semilla produjo modelos distintos")
			}
			if bytes.Equal(a, mustGenerar(t, e, e.Semilla+1)) {
				t.Fatal("una semilla distinta produjo el mismo modelo")
			}
		})
	}
}

// TestDeterminismoConcurrente: el generador no comparte estado entre llamadas.
func TestDeterminismoConcurrente(t *testing.T) {
	e := Escenarios()[0]
	e.Tamanos = Tamanos{Tablas: 50, Columnas: 300, Relaciones: 80}
	ref := mustGenerar(t, e, 7)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if got, err := Generar(e, 7); err != nil || !bytes.Equal(got, ref) {
				t.Errorf("resultado distinto en una llamada concurrente (err=%v)", err)
			}
		})
	}
	wg.Wait()
}

func porID(t *testing.T, id string) Escenario {
	t.Helper()
	for _, e := range Escenarios() {
		if e.ID == id {
			return e
		}
	}
	t.Fatalf("no hay escenario %q", id)
	return Escenario{}
}

func TestDBMLTamanos(t *testing.T) {
	for _, id := range []string{"dbml", "dbml-estres"} {
		e := porID(t, id)
		texto := string(mustGenerar(t, e, e.Semilla))
		var tablas, columnas, refs int
		nombres := map[string]bool{}
		pares := map[string]bool{}
		tablaActual := ""
		reTabla := regexp.MustCompile(`^Table (\w+) \{$`)
		reRef := regexp.MustCompile(`^Ref: (\w+)\.(\w+) > (\w+)\.(\w+)$`)
		for linea := range strings.SplitSeq(texto, "\n") {
			switch {
			case reTabla.MatchString(linea):
				tablaActual = reTabla.FindStringSubmatch(linea)[1]
				if nombres[tablaActual] {
					t.Fatalf("%s: tabla repetida %s", id, tablaActual)
				}
				nombres[tablaActual] = true
				tablas++
			case strings.HasPrefix(linea, "  "):
				columnas++
			case reRef.MatchString(linea):
				m := reRef.FindStringSubmatch(linea)
				if m[1] == m[3] {
					t.Fatalf("%s: relación de una tabla consigo misma: %s", id, linea)
				}
				clave := m[1] + ">" + m[3]
				if pares[clave] {
					t.Fatalf("%s: relación repetida %s", id, clave)
				}
				pares[clave] = true
				refs++
			}
		}
		if tablas != e.Tablas || columnas != e.Columnas || refs != e.Relaciones {
			t.Errorf("%s: %d tablas, %d columnas y %d relaciones; se esperaban %d, %d y %d", id, tablas, columnas, refs, e.Tablas, e.Columnas, e.Relaciones)
		}
	}
}

func TestSecuenciasTamanos(t *testing.T) {
	e := porID(t, "secuencias")
	texto := string(mustGenerar(t, e, e.Semilla))
	lineas := strings.Split(strings.TrimRight(texto, "\n"), "\n")
	if lineas[0] != "sequenceDiagram" {
		t.Fatalf("primera línea %q", lineas[0])
	}
	var parts, msgs, frags, fines, nivel int
	for _, l := range lineas[1:] {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "participant "):
			parts++
		case strings.Contains(l, "->>"):
			msgs++
		case strings.HasPrefix(l, "alt ") || strings.HasPrefix(l, "loop ") || strings.HasPrefix(l, "opt "):
			frags++
			nivel++
			if nivel > 1 {
				t.Fatal("fragmentos anidados: la regla de D-017-1 son 200 fragmentos planos")
			}
		case l == "end":
			fines++
			nivel--
		}
	}
	if parts != e.Participantes || msgs != e.Mensajes || frags != e.Fragmentos || fines != e.Fragmentos || nivel != 0 {
		t.Errorf("participantes %d, mensajes %d, fragmentos %d, cierres %d, nivel %d", parts, msgs, frags, fines, nivel)
	}
}

func TestBPMNTamanos(t *testing.T) {
	e := porID(t, "bpmn")
	dec := xml.NewDecoder(bytes.NewReader(mustGenerar(t, e, e.Semilla)))
	ids := map[string]bool{}
	var carriles, elementos, flujos int
	var refs []string
	var origen, destino []string
	nodos := map[string]bool{"startEvent": true, "endEvent": true, "task": true, "exclusiveGateway": true}
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("XML mal formado: %v", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		for _, a := range se.Attr {
			if a.Name.Local == "id" {
				if ids[a.Value] {
					t.Fatalf("identificador repetido %s", a.Value)
				}
				ids[a.Value] = true
			}
			if a.Name.Local == "sourceRef" {
				origen = append(origen, a.Value)
			}
			if a.Name.Local == "targetRef" {
				destino = append(destino, a.Value)
			}
		}
		switch {
		case se.Name.Local == "lane":
			carriles++
		case nodos[se.Name.Local]:
			elementos++
		case se.Name.Local == "sequenceFlow":
			flujos++
		case se.Name.Local == "flowNodeRef":
			var s string
			if err := dec.DecodeElement(&s, &se); err != nil {
				t.Fatal(err)
			}
			refs = append(refs, s)
		}
	}
	if carriles != e.Carriles || elementos != e.Elementos || flujos != e.Flujos || len(refs) != e.Elementos {
		t.Errorf("carriles %d, elementos %d, flujos %d, referencias %d", carriles, elementos, flujos, len(refs))
	}
	for _, r := range append(append(refs, origen...), destino...) {
		if !ids[r] {
			t.Fatalf("referencia a un identificador inexistente: %s", r)
		}
	}
}

func TestMermaidTamanos(t *testing.T) {
	e := porID(t, "mermaid")
	lineas := strings.Split(strings.TrimRight(string(mustGenerar(t, e, e.Semilla)), "\n"), "\n")
	if !strings.HasPrefix(lineas[0], "flowchart ") {
		t.Fatalf("primera línea %q", lineas[0])
	}
	nodos := map[string]bool{}
	aristas := map[string]bool{}
	reNodo := regexp.MustCompile(`^  (n\d+)\[[^\]]+\]$`)
	reArista := regexp.MustCompile(`^  (n\d+) --> (n\d+)$`)
	for _, l := range lineas[1:] {
		if m := reNodo.FindStringSubmatch(l); m != nil {
			nodos[m[1]] = true
		} else if m := reArista.FindStringSubmatch(l); m != nil {
			if m[1] == m[2] || !nodos[m[1]] || !nodos[m[2]] || aristas[m[1]+">"+m[2]] {
				t.Fatalf("arista no válida o repetida: %s", l)
			}
			aristas[m[1]+">"+m[2]] = true
		} else {
			t.Fatalf("línea inesperada %q", l)
		}
	}
	if len(nodos) != e.Nodos || len(aristas) != e.Aristas {
		t.Errorf("%d nodos y %d aristas; se esperaban %d y %d", len(nodos), len(aristas), e.Nodos, e.Aristas)
	}
}

func TestTamanosNoValidos(t *testing.T) {
	casos := map[string]Escenario{
		"dbml sin tablas":                {Lenguaje: "dbml", Tablas: 0, Columnas: 5, Relaciones: 0},
		"dbml con menos columnas":        {Lenguaje: "dbml", Tablas: 5, Columnas: 4, Relaciones: 0},
		"dbml con relaciones imposibles": {Lenguaje: "dbml", Tablas: 2, Columnas: 4, Relaciones: 3},
		"secuencias con un participante": {Lenguaje: "secuencias", Participantes: 1, Mensajes: 1},
		"secuencias con más fragmentos":  {ID: "secuencias", Participantes: 2, Mensajes: 2, Fragmentos: 3},
		"bpmn con pocos flujos":          {Lenguaje: "bpmn", Carriles: 1, Elementos: 10, Flujos: 3},
		"bpmn con más carriles":          {ID: "bpmn", Carriles: 11, Elementos: 10, Flujos: 9},
		"mermaid con aristas imposibles": {Lenguaje: "mermaid", Nodos: 3, Aristas: 7},
		"negativo":                       {Lenguaje: "mermaid", Nodos: -1, Aristas: 0},
		"lenguaje desconocido":           {Lenguaje: "otro", Nodos: 3, Aristas: 1},
	}
	for nombre, e := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Generar(e, 1); !errors.Is(err, ErrEscenario) {
				t.Fatalf("err = %v, se esperaba ErrEscenario", err)
			}
		})
	}
}

// TestEstabilidadDelGenerador fija el contenido de escenarios pequeños: un
// cambio accidental del generador (o de math/rand/v2) invalidaría las series
// de medida ya guardadas, así que debe ser una decisión explícita.
func TestEstabilidadDelGenerador(t *testing.T) {
	casos := []struct {
		e    Escenario
		hash string
	}{
		{Escenario{Lenguaje: "dbml", Tablas: 5, Columnas: 17, Relaciones: 6}, "6c159678ba6c376fb28f0fc59409837c9d2d113a9722a6779948447a873d326e"},
		{Escenario{Lenguaje: "secuencias", Participantes: 4, Mensajes: 12, Fragmentos: 3}, "fc0f377c44258b326a130394f34329db95c9bee702fe63e241949985396ea7e3"},
		{Escenario{Lenguaje: "bpmn", Carriles: 3, Elementos: 12, Flujos: 16}, "106c8a08baa24c78d8fd17590bf5418d54a3268e53aff3580d7ec9ec93388a40"},
		{Escenario{Lenguaje: "mermaid", Nodos: 8, Aristas: 14}, "86a1fb64210210642eea948af8c16557e674479c6eb119395160e99c232f71d0"},
	}
	for _, c := range casos {
		t.Run(c.e.Lenguaje, func(t *testing.T) {
			got := fmt.Sprintf("%x", sha256.Sum256(mustGenerar(t, c.e, 42)))
			if got != c.hash {
				t.Fatalf("huella %s, se esperaba %s", got, c.hash)
			}
		})
	}
}
