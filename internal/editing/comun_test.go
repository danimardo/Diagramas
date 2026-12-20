package editing

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages"
	"diagramas/internal/languages/bpmn"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/languages/sequence/adaptador"
)

// variableSinNode salta las pruebas que necesitan el anfitrión JS, como en
// los paquetes de 006, 008 y 009.
const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

var compartido struct {
	once  sync.Once
	anf   *js.Anfitrion
	dbml  *dbml.Analizador
	bpmn  *bpmn.Analizador
	mmd   *mermaid.Analizador
	err   error
	motor map[diagrams.Lenguaje]diagrams.Motor
}

func TestMain(m *testing.M) {
	codigo := m.Run()
	if compartido.anf != nil {
		_ = compartido.anf.Cerrar()
	}
	os.Exit(codigo)
}

// reales comparte un anfitrión con los paquetes de DBML, BPMN y Mermaid
// cargados entre todas las pruebas del paquete.
func reales(t *testing.T) *Registro {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	compartido.once.Do(func() {
		node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
		if err != nil {
			compartido.err = fmt.Errorf("node no disponible (%w)", err)
			return
		}
		compartido.anf = js.Nuevo(js.Opciones{Node: node})
		if compartido.dbml, err = dbml.NuevoAnalizador(compartido.anf); err != nil {
			compartido.err = err
			return
		}
		if compartido.bpmn, err = bpmn.NuevoAnalizador(compartido.anf); err != nil {
			compartido.err = err
			return
		}
		compartido.mmd, compartido.err = mermaid.NuevoAnalizador(compartido.anf)
		compartido.motor = map[diagrams.Lenguaje]diagrams.Motor{
			diagrams.LenguajeDBML: dbml.NuevoMotor(compartido.dbml), diagrams.LenguajeBPMN: bpmn.NuevoMotor(compartido.bpmn),
			diagrams.LenguajeMermaid: mermaid.NuevoMotor(compartido.mmd), diagrams.LenguajeSecuencias: adaptador.NuevoMotor(),
		}
	})
	if compartido.err != nil {
		t.Fatalf("anfitrión: %v (¿falta `wails3 task motores:js`?)", compartido.err)
	}
	r := NuevoRegistro()
	for l, e := range map[diagrams.Lenguaje]Editor{
		diagrams.LenguajeDBML: NuevoEditorDBML(compartido.dbml), diagrams.LenguajeSecuencias: NuevoEditorSecuencias(),
		diagrams.LenguajeBPMN: NuevoEditorBPMN(compartido.bpmn), diagrams.LenguajeMermaid: NuevoEditorMermaid(compartido.mmd),
	} {
		if err := r.Registrar(l, e); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func corpus(t *testing.T, nombre string) string {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "tests", "corpus", "edicion", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(d), "\r\n", "\n")
}

// escenaDe dibuja la fuente con el motor real del lenguaje.
func escenaDe(t *testing.T, l diagrams.Lenguaje, fuente string) *diagrams.Escena {
	t.Helper()
	r, err := compartido.motor[l].Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "doc", Lenguaje: l, Fuente: fuente})
	if err != nil {
		t.Fatal(err)
	}
	return r.Escena
}

// idPorEtiqueta busca un elemento de la escena por su etiqueta visible.
func idPorEtiqueta(t *testing.T, l diagrams.Lenguaje, fuente, etiqueta string) diagrams.ID {
	t.Helper()
	e := escenaDe(t, l, fuente)
	if e == nil {
		t.Fatal("la fuente no tiene escena")
	}
	for _, el := range e.Elementos {
		if strings.TrimSpace(el.Etiqueta) == etiqueta {
			return el.ID
		}
	}
	t.Fatalf("no hay elemento con etiqueta %q", etiqueta)
	return ""
}

// lineasDeComentario devuelve las líneas con un marcador de comentario.
func lineasDeComentario(s string) []string {
	var out []string
	for l := range strings.SplitSeq(s, "\n") {
		for _, m := range []string{"//", "/*", "*/", "%%", "<!--", "#"} {
			if strings.Contains(l, m) {
				out = append(out, l)
				break
			}
		}
	}
	return out
}

// comprobarPreservacion exige que las líneas de comentario sigan intactas y
// que ningún cambio sustituya texto con saltos de línea (CA-FUENTE-01).
func comprobarPreservacion(t *testing.T, antes string, c CambiosDocumento) string {
	t.Helper()
	despues, err := AplicarCambios(antes, c.Cambios)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lineasDeComentario(antes) {
		if !strings.Contains(despues, l) {
			t.Errorf("se perdió el comentario %q", l)
		}
	}
	for _, x := range c.Cambios {
		viejo := subcadena(antes, x.Desde, x.Hasta)
		if strings.Contains(viejo, "\n") {
			t.Errorf("el cambio %+v sustituye varias líneas: %q", x, viejo)
		}
	}
	return despues
}

func subcadena(s string, desde, hasta int) string {
	u := []rune{}
	n := 0
	for _, r := range s {
		w := 1
		if r > 0xFFFF {
			w = 2
		}
		if n >= desde && n < hasta {
			u = append(u, r)
		}
		n += w
	}
	return string(u)
}

func fuente(texto string) languages.Fuente {
	return languages.Fuente{DocumentoID: "doc", Revision: 1, Texto: texto}
}
