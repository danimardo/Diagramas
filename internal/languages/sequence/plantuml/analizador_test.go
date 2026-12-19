package plantuml

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	dg "diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
)

func corpus(t *testing.T, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "corpus", "secuencias", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAnalizarCorpus(t *testing.T) {
	t.Parallel()
	casos := map[string]string{
		"participantes.puml": `participante actor C "Cliente"
participante participante W "Tienda web"
participante participante A "A"
participante participante B "B"
mensaje C->W sincrono continuo llena "Confirmar"
mensaje W->B sincrono continuo llena "Implícito"
`,
		"tipos-participante.puml": `participante participante A "A"
participante actor U "U"
participante base-de-datos D "D"
participante cola Q "Q"
participante entidad E "E"
participante limite L "L"
participante control K "K"
participante colecciones S "S"
mensaje U->A sincrono continuo llena "pedir"
mensaje A->D sincrono continuo llena "leer"
mensaje A->Q asincrono continuo abierta "publicar"
mensaje A->E sincrono continuo llena "tocar"
mensaje A->L sincrono continuo llena "límite"
mensaje A->K sincrono continuo llena "control"
mensaje A->S sincrono continuo llena "colección"
`,
		"mensajes.puml": `participante participante A "A"
participante participante B "B"
mensaje A->B sincrono continuo llena "síncrono"
mensaje B->A respuesta discontinuo llena "respuesta"
mensaje A->B asincrono continuo abierta "asíncrono"
mensaje A->B respuesta discontinuo abierta "asíncrono discontinuo"
mensaje A->B sincrono continuo cruz "perdido"
mensaje A->B sincrono continuo doble "doble"
mensaje A->B sincrono continuo llena "invertido"
mensaje A->A sincrono continuo llena "a sí mismo"
mensaje A->B sincrono continuo llena ""
`,
		"activaciones.puml": `participante participante U "U"
participante participante A "A"
mensaje U->A sincrono continuo llena + "entrar"
orden +A
mensaje A->U sincrono continuo llena "anidado"
orden -A
mensaje A->U respuesta discontinuo llena - "salir"
`,
		"notas.puml": `participante participante A "A"
participante participante B "B"
nota sobre A "sobre uno"
nota sobre A,B "sobre dos"
nota izquierda A "a la izquierda"
nota derecha B "varias\nlíneas"
`,
		"opt-par.puml": `participante participante A "A"
participante participante B "B"
participante participante C "C"
fragmento opt "con caché"
  mensaje A->B sincrono continuo llena "leer caché"
fin
fragmento par "en paralelo"
  mensaje A->B sincrono continuo llena "uno"
rama ""
  mensaje A->C sincrono continuo llena "dos"
fin
`,
		"grupo-ref.puml": `participante participante A "A"
participante participante B "B"
fragmento group "Autenticación [OAuth]"
  mensaje A->B sincrono continuo llena "token"
fin
fragmento ref "inicio de sesión" A,B
fin
`,
		"divisor-retardo.puml": `participante participante A "A"
participante participante B "B"
divisor "Inicio"
mensaje A->B sincrono continuo llena "pedir"
retardo ""
mensaje B->A respuesta discontinuo llena "responder"
retardo "5 minutos después"
mensaje A->B sincrono continuo llena "cerrar"
`,
		"numeracion.puml": `numeracion
participante participante A "A"
participante participante B "B"
mensaje A->B sincrono continuo llena "uno"
mensaje B->A respuesta discontinuo llena "dos"
`,
		"cajas.puml": `caja "Interno" A,B
participante participante A "A"
participante participante B "B"
participante participante C "C"
mensaje A->B sincrono continuo llena "dentro"
mensaje B->C sincrono continuo llena "fuera"
`,
		"comentarios.puml": `titulo "Saludo"
participante participante A "A"
participante participante B "B"
comentario "comentario simple"
comentario "comentario\nde bloque"
mensaje A->B sincrono continuo llena "hola"
`,
		"pedido.puml": "",
	}
	for nombre, want := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			r := Analizar(corpus(t, nombre))
			if len(r.Diagnosticos) != 0 {
				t.Fatalf("diagnósticos inesperados: %+v", r.Diagnosticos)
			}
			if got := sequence.Resumen(r.Secuencia); want != "" && got != want {
				t.Fatalf("resumen:\n%s\nquiero:\n%s", got, want)
			}
		})
	}
}

func TestEstilosYColores(t *testing.T) {
	t.Parallel()
	r := Analizar(corpus(t, "estilos.puml"))
	if len(r.Diagnosticos) != 0 {
		t.Fatalf("diagnósticos: %+v", r.Diagnosticos)
	}
	s := r.Secuencia
	if len(s.Estilos) != 1 || s.Estilos[0].Clave != "skinparam" {
		t.Fatalf("estilos = %+v", s.Estilos)
	}
	if s.Participante("A").Color != "#LightBlue" || s.Cajas[0].Color != "#LightGreen" || s.Mensajes()[0].Color != "#red" {
		t.Fatalf("colores no conservados: %+v %+v %+v", *s.Participante("A"), *s.Cajas[0], *s.Mensajes()[0])
	}
}

func TestReturnYAtajos(t *testing.T) {
	t.Parallel()
	r := Analizar("@startuml\nA -> B ++ : x\nreturn ok\nreturn otra\n@enduml\n")
	got := sequence.Resumen(r.Secuencia)
	if !strings.Contains(got, `mensaje B->A respuesta discontinuo llena - "ok"`) {
		t.Fatalf("return:\n%s", got)
	}
	if len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != sequence.CodigoRetornoSinActivacion {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
}

// RF-111 y CA-111: un diagnóstico por directiva, sin ejecutarla, y el resto
// del diagrama se interpreta.
func TestDirectivasHostiles(t *testing.T) {
	t.Parallel()
	casos := []struct {
		archivo    string
		directivas []string
		mensajes   int
	}{
		{"hostil-include.puml", []string{"!include"}, 1},
		{"hostil-includeurl.puml", []string{"!includeurl"}, 1},
		{"hostil-includesub.puml", []string{"!includesub"}, 1},
		{"hostil-import.puml", []string{"!import"}, 1},
		{"hostil-getenv.puml", []string{"%getenv"}, 0},
		{"hostil-load-json.puml", []string{"!$", "%load_json"}, 1},
		{"hostil-theme.puml", []string{"!theme"}, 1},
		{"hostil-imagen.puml", []string{"<img>", "<img>"}, 0},
		{"hostil-otras.puml", []string{"!define", "!$", "%filename", "!pragma", "%date"}, 0},
	}
	for _, c := range casos {
		t.Run(c.archivo, func(t *testing.T) {
			t.Parallel()
			fuente := corpus(t, c.archivo)
			r := Analizar(fuente)
			if d, ok := sequence.ComprobarDiagnosticos(fuente, r.Diagnosticos); !ok {
				t.Fatalf("diagnóstico mal formado: %+v", d)
			}
			var got []string
			for _, d := range r.Diagnosticos {
				if d.Codigo != sequence.CodigoDirectivaRechazada || d.Gravedad != dg.Error || d.Clase != dg.Semantica {
					t.Fatalf("diagnóstico inesperado: %+v", d)
				}
				got = append(got, d.Parametros["directiva"])
			}
			if !slices.Equal(got, c.directivas) {
				t.Fatalf("directivas = %v, quiero %v", got, c.directivas)
			}
			if n := len(r.Secuencia.Mensajes()); n != c.mensajes {
				t.Fatalf("mensajes = %d, quiero %d", n, c.mensajes)
			}
		})
	}
}

// El analizador no puede leer archivos, entorno ni red: solo recibe texto.
func TestSinAccesoARecursos(t *testing.T) {
	t.Parallel()
	prohibidos := []string{"os", "os/exec", "net", "net/http", "syscall", "io/fs", "path/filepath", "plugin", "unsafe"}
	archivos, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fs := token.NewFileSet()
	for _, a := range archivos {
		if strings.HasSuffix(a, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fs, a, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			ruta, _ := strconv.Unquote(imp.Path.Value)
			if slices.Contains(prohibidos, ruta) {
				t.Fatalf("%s importa %s", a, ruta)
			}
		}
	}
}

// RF-112 y CA-112.
func TestTipoNoAdmitido(t *testing.T) {
	t.Parallel()
	for _, archivo := range []string{"tipo-clases.puml", "tipo-actividad.puml"} {
		fuente := corpus(t, archivo)
		copia := strings.Clone(fuente)
		r := Analizar(fuente)
		if r.Secuencia != nil || len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != sequence.CodigoTipoNoAdmitido {
			t.Fatalf("%s: %+v", archivo, r)
		}
		if fuente != copia {
			t.Fatalf("%s: la fuente cambió", archivo)
		}
	}
	r := Analizar("@startmindmap\n* raíz\n@endmindmap\n")
	if r.Secuencia != nil || r.Diagnosticos[0].Codigo != sequence.CodigoTipoNoAdmitido {
		t.Fatalf("mindmap: %+v", r)
	}
}

func TestErroresYRecuperacion(t *testing.T) {
	t.Parallel()
	fuente := corpus(t, "error-linea.puml")
	r := Analizar(fuente)
	if len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != sequence.CodigoLineaNoReconocida {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
	if want := (dg.Rango{Desde: 24, Hasta: 24 + len([]rune("esto no es una construcción"))}); *r.Diagnosticos[0].Rango != want {
		t.Fatalf("rango = %+v, quiero %+v", *r.Diagnosticos[0].Rango, want)
	}
	if len(r.Secuencia.Mensajes()) != 1 {
		t.Fatal("no se recuperó tras el error")
	}
	casos := map[string]string{
		"A -> B : x\n":                             sequence.CodigoFaltaCabecera,
		"@startuml\nA -> B : x\n":                  sequence.CodigoFaltaFin,
		"@startuml\nend\n@enduml":                  sequence.CodigoFinSinBloque,
		"@startuml\nloop x\n@enduml":               sequence.CodigoBloqueSinCerrar,
		"@startuml\nA ->o B : x\n@enduml":          sequence.CodigoFlechaNoAdmitida,
		"@startuml\nnote over A\nsin fin\n@enduml": sequence.CodigoBloqueSinCerrar,
	}
	for fuente, codigo := range casos {
		r := Analizar(fuente)
		if len(r.Diagnosticos) == 0 || r.Diagnosticos[0].Codigo != codigo {
			t.Errorf("%q: %+v, quiero %s", fuente, r.Diagnosticos, codigo)
		}
	}
}

func FuzzAnalizar(f *testing.F) {
	for _, s := range []string{"@startuml\nA -> B : x\n@enduml", "@startuml\n!include x\n%getenv(\"A\")\n@enduml", "@startuml\nnote over A\n😀\nend note\n", "@startuml\n/' x\n'/\nA <-> B\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, fuente string) {
		r := Analizar(fuente)
		if d, ok := sequence.ComprobarDiagnosticos(fuente, r.Diagnosticos); !ok {
			t.Fatalf("diagnóstico mal formado: %+v", d)
		}
		if r.Secuencia == nil && (len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != sequence.CodigoTipoNoAdmitido) {
			t.Fatal("secuencia nil sin SEQ-TIPO-NO-ADMITIDO")
		}
	})
}
