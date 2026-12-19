package sequence

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	modelo "diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/adaptador"
	"diagramas/internal/validation"
)

var actualizar = flag.Bool("actualizar", false, "reescribe tests/corpus/secuencias/clasificacion.md")

var dirCorpus = filepath.Join("..", "..", "..", "tests", "corpus", "secuencias")

var extensiones = map[string]modelo.Sintaxis{".seq": modelo.SintaxisDiagrams, ".mmd": modelo.SintaxisMermaid, ".puml": modelo.SintaxisPlantUML}

type caso struct {
	archivo string
	origen  modelo.Sintaxis
	fuente  string
}

func casos(t *testing.T) []caso {
	t.Helper()
	entradas, err := os.ReadDir(dirCorpus)
	if err != nil {
		t.Fatal(err)
	}
	var out []caso
	for _, e := range entradas {
		s, ok := extensiones[filepath.Ext(e.Name())]
		if !ok || strings.HasPrefix(e.Name(), "hostil-") || strings.HasPrefix(e.Name(), "tipo-") || strings.HasPrefix(e.Name(), "error-") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dirCorpus, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, caso{archivo: e.Name(), origen: s, fuente: string(b)})
	}
	return out
}

// celda de la matriz: estado observado y caso que lo demuestra.
type celda struct {
	estado  modelo.EstadoClasificacion
	caso    string
	efectos []string
}

var (
	muMatriz sync.Mutex
	matriz   = map[[3]string]celda{} // construcción, origen, destino
)

func registrar(cons string, o, d modelo.Sintaxis, estado modelo.EstadoClasificacion, archivo string, efectos []string) {
	muMatriz.Lock()
	defer muMatriz.Unlock()
	k := [3]string{cons, string(o), string(d)}
	prev, ok := matriz[k]
	rango := map[modelo.EstadoClasificacion]int{modelo.Conservada: 0, modelo.Degradada: 1, modelo.Perdida: 2}
	todos := prev.efectos
	for _, e := range efectos {
		if !slices.Contains(todos, e) {
			todos = append(todos, e)
		}
	}
	slices.Sort(todos)
	if !ok || rango[estado] > rango[prev.estado] || rango[estado] == rango[prev.estado] && archivo < prev.caso {
		prev = celda{estado: estado, caso: archivo}
	}
	prev.efectos = todos
	matriz[k] = prev
}

// CA-108: seis direcciones sobre el corpus. Participantes y orden de los
// mensajes coinciden; cada construcción que cambia figura en el informe.
func TestSeisDirecciones(t *testing.T) {
	for _, c := range casos(t) {
		for _, destino := range modelo.Todas() {
			if destino == c.origen {
				continue
			}
			t.Run(c.archivo+"→"+string(destino), func(t *testing.T) {
				inf, err := Convertir(c.fuente, c.origen, destino)
				if err != nil {
					t.Fatalf("Convertir: %v", err)
				}
				if inf.Origen != c.origen || inf.Destino != destino || inf.Huella == "" {
					t.Fatalf("informe %+v", inf)
				}
				antes := adaptador.Analizar(c.fuente, c.origen)
				despues := adaptador.Analizar(inf.Texto, destino)
				if despues.TieneErrores() {
					t.Fatalf("el resultado no se analiza:\n%s\n%+v", inf.Texto, despues.Diagnosticos)
				}
				fa, fd := modelo.Firma(antes.Secuencia), modelo.Firma(despues.Secuencia)
				if fa[modelo.ConsParticipantes] != fd[modelo.ConsParticipantes] {
					t.Fatalf("participantes:\n%s\n≠\n%s", fa[modelo.ConsParticipantes], fd[modelo.ConsParticipantes])
				}
				avisados := map[string]modelo.EstadoClasificacion{}
				efectos := map[string][]string{}
				for _, a := range inf.Avisos {
					efectos[a.Construccion] = append(efectos[a.Construccion], a.Efecto)
					if a.Estado != modelo.Degradada && a.Estado != modelo.Perdida || a.Efecto == "" || a.LineaOrigen <= 0 {
						t.Fatalf("aviso mal formado %+v", a)
					}
					if a.Estado == modelo.Perdida || avisados[a.Construccion] == "" {
						avisados[a.Construccion] = a.Estado
					}
				}
				for _, cons := range modelo.Construcciones() {
					if fa[cons] == "" {
						continue
					}
					estado, avisado := avisados[cons]
					if !avisado {
						if fa[cons] != fd[cons] {
							t.Fatalf("%s cambió sin aviso:\n%s\n≠\n%s\n%s", cons, fa[cons], fd[cons], inf.Texto)
						}
						estado = modelo.Conservada
					}
					registrar(cons, c.origen, destino, estado, c.archivo, efectos[cons])
				}
				// El orden de los mensajes se conserva siempre (OUT-003).
				if !avisoEn(inf.Avisos, modelo.ConsMensajes) && fa[modelo.ConsMensajes] != fd[modelo.ConsMensajes] {
					t.Fatal("mensajes cambiados sin aviso")
				}
			})
		}
	}
	comprobarMatriz(t)
}

func avisoEn(as []modelo.Aviso, cons string) bool {
	return slices.ContainsFunc(as, func(a modelo.Aviso) bool { return a.Construccion == cons })
}

// CA-109 y T014: la matriz no tiene celdas «a confirmar» y cada una enlaza
// su caso. Se regenera con -actualizar.
func comprobarMatriz(t *testing.T) {
	t.Helper()
	var b strings.Builder
	b.WriteString("# Clasificación de conversiones de secuencias\n\n")
	b.WriteString("Generada por `TestSeisDirecciones` de `internal/convert/sequence` (T014, CA-109). No editar a mano: `go test ./internal/convert/sequence -run TestSeisDirecciones -actualizar`.\n\n")
	b.WriteString("Cada celda indica el estado observado y el caso del corpus que lo demuestra. «—»: la sintaxis de origen no tiene la construcción.\n\n")
	dirs := [][2]modelo.Sintaxis{}
	for _, o := range modelo.Todas() {
		for _, d := range modelo.Todas() {
			if o != d {
				dirs = append(dirs, [2]modelo.Sintaxis{o, d})
			}
		}
	}
	b.WriteString("| Construcción |")
	for _, d := range dirs {
		fmt.Fprintf(&b, " %s → %s |", d[0], d[1])
	}
	b.WriteString("\n|---|" + strings.Repeat("---|", len(dirs)) + "\n")
	for _, cons := range modelo.Construcciones() {
		fmt.Fprintf(&b, "| %s |", cons)
		for _, d := range dirs {
			c, ok := matriz[[3]string{cons, string(d[0]), string(d[1])}]
			if !ok {
				b.WriteString(" — |")
				continue
			}
			ef := ""
			if len(c.efectos) > 0 {
				ef = ": `" + strings.Join(c.efectos, "`, `") + "`"
			}
			fmt.Fprintf(&b, " %s%s ([%s](%s)) |", c.estado, ef, c.caso, c.caso)
		}
		b.WriteString("\n")
	}
	ruta := filepath.Join(dirCorpus, "clasificacion.md")
	if *actualizar {
		if err := os.WriteFile(ruta, []byte(b.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	actual, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("falta %s: ejecute con -actualizar (%v)", ruta, err)
	}
	if string(actual) != b.String() {
		t.Fatalf("clasificacion.md desactualizada; regenérela con -actualizar:\n%s", b.String())
	}
}

func TestErroresDeConversion(t *testing.T) {
	t.Parallel()
	if _, err := Convertir("participant A\nesto no\n", modelo.SintaxisDiagrams, modelo.SintaxisMermaid); !validation.Es(err, CodigoOrigenConErrores) {
		t.Fatalf("origen con errores: %v", err)
	}
	if _, err := Convertir("@startuml\n!include x\nA -> B\n@enduml\n", modelo.SintaxisPlantUML, modelo.SintaxisMermaid); !validation.Es(err, CodigoOrigenConErrores) {
		t.Fatalf("directiva hostil: %v", err)
	}
	if _, err := Convertir("A->>B: x", modelo.SintaxisDiagrams, modelo.SintaxisDiagrams); !validation.Es(err, CodigoDestinoNoValido) {
		t.Fatalf("misma sintaxis: %v", err)
	}
	if _, err := Convertir("A->>B: x", modelo.SintaxisDiagrams, "svg"); !validation.Es(err, CodigoDestinoNoValido) {
		t.Fatalf("destino desconocido: %v", err)
	}
}

func TestHuellaEstableYSensible(t *testing.T) {
	t.Parallel()
	f := "@startuml\n== x ==\nA -> B : m\n@enduml\n"
	a, err := Convertir(f, modelo.SintaxisPlantUML, modelo.SintaxisMermaid)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Convertir(f, modelo.SintaxisPlantUML, modelo.SintaxisMermaid)
	c, _ := Convertir(f+"' otro\n", modelo.SintaxisPlantUML, modelo.SintaxisMermaid)
	if a.Huella != b.Huella || a.Huella == c.Huella || len(a.Avisos) != 1 {
		t.Fatalf("huellas %s %s %s, avisos %+v", a.Huella, b.Huella, c.Huella, a.Avisos)
	}
	if err := ComprobarConfirmacion(a, a.Huella); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarConfirmacion(a, ""); !validation.Es(err, CodigoPerdidasSinConfirmar) {
		t.Fatalf("sin huella: %v", err)
	}
	if err := ComprobarConfirmacion(a, c.Huella); !validation.Es(err, CodigoPerdidasSinConfirmar) {
		t.Fatalf("huella ajena: %v", err)
	}
	sin, _ := Convertir("A->>B: x", modelo.SintaxisDiagrams, modelo.SintaxisMermaid)
	if len(sin.Avisos) != 0 || ComprobarConfirmacion(sin, "") != nil {
		t.Fatalf("sin avisos: %+v", sin.Avisos)
	}
}
