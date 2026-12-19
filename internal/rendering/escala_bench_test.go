package rendering_test

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/rendering"
)

// Banco de escala de D-003-1 (003 T015, RF-104 y RF-104a). Mide el
// renderizado completo con el motor real: planificador, anfitrión Node,
// @dbml/core, conversión al modelo, escena y validación del contrato.
//
//   - BenchmarkEscala: tiempo en régimen por solicitud (go test -bench).
//   - TestEscalaPresupuesto: arranque, mediana y p95 de 20 solicitudes y pico
//     de memoria de Node y de Go, contra el presupuesto (p95 de 2 s y
//     300 MB). El presupuesto se exige dentro del tope de RF-104a (200
//     tablas) y sobre el proceso Node; con 1.000 tablas y para el proceso Go
//     solo se informa. Solo corre con DIAGRAMAS_MEDIR=1: depende de la
//     máquina y no forma parte de las puertas; su resultado se registra en
//     ejecucion.md.
//
// La escala de D-003-1 son 1.000 tablas, 10.000 columnas y 3.000 relaciones;
// 200 es el tope provisional de distribución automática (RF-104a).

const (
	variableMedir   = "DIAGRAMAS_MEDIR"
	variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"
	presupuestoP95  = 2 * time.Second
	presupuestoMB   = 300
	repeticiones    = 20
	esperaMaxima    = 2 * time.Minute
	documentoEscala = "escala"
)

// fuenteEscala genera tablas con 10 columnas y 3 relaciones por tabla, sin
// relaciones repetidas; con 1.000 tablas es el caso de 006 (medicion_test.go).
func fuenteEscala(tablas int) string {
	var b strings.Builder
	for i := range tablas {
		fmt.Fprintf(&b, "Table t%d {\n  id integer [pk]\n", i)
		for c := 1; c < 10; c++ {
			fmt.Fprintf(&b, "  c%d varchar\n", c)
		}
		b.WriteString("}\n")
	}
	for r := range 3 * tablas {
		fmt.Fprintf(&b, "Ref: t%d.c%d > t%d.id\n", (r*7)%tablas, r%9+1, (r*13+1+r/tablas*17)%tablas)
	}
	return b.String()
}

type banco struct {
	anf   *js.Anfitrion
	plan  *rendering.Planificador
	listo chan string
	rev   int64
}

func nuevoBanco(tb testing.TB) *banco {
	tb.Helper()
	if os.Getenv(variableSinNode) == "1" {
		tb.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		tb.Fatalf("Node.js no está disponible (%v): defina %s, añádalo al PATH o defina %s=1", err, js.VariableNode, variableSinNode)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	tb.Cleanup(func() { _ = anf.Cerrar() })
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		tb.Fatalf("analizador DBML: %v (¿falta `wails3 task motores:js`?)", err)
	}
	b := &banco{anf: anf, plan: rendering.Nuevo(dbml.NuevoMotor(an)), listo: make(chan string, 8)}
	b.plan.AlTerminar(func(_ string, _ int64, op string) { b.listo <- op })
	tb.Cleanup(b.plan.Cerrar)
	return b
}

// renderizar pide la escena de una revisión nueva y espera a que se aplique.
// Cada revisión cambia la fuente (espacios finales) para no usar la caché de
// análisis de 006.
func (b *banco) renderizar(tb testing.TB, fuente string) (time.Duration, diagrams.ResultadoEscena) {
	tb.Helper()
	b.rev++
	s := diagrams.SolicitudEscena{DocumentoID: documentoEscala, Revision: b.rev, Lenguaje: diagrams.LenguajeDBML, Fuente: fuente + strings.Repeat(" ", int(b.rev))}
	inicio := time.Now()
	b.plan.FijarRevision(documentoEscala, b.rev)
	id, err := b.plan.Solicitar(s)
	if err != nil {
		tb.Fatalf("Solicitar: %v", err)
	}
	select {
	case op := <-b.listo:
		if op != id {
			tb.Fatalf("aviso de otra operación: %s, se esperaba %s", op, id)
		}
	case <-time.After(esperaMaxima):
		tb.Fatalf("la escena no llegó en %v", esperaMaxima)
	}
	d := time.Since(inicio)
	r, terminada, err := b.plan.Resultado(id)
	if err != nil || !terminada || r.Estado != diagrams.Terminada || r.Escena == nil {
		tb.Fatalf("resultado: terminada=%v estado=%s escena=%v err=%v diagnosticos=%+v", terminada, r.Estado, r.Escena != nil, err, r.Diagnosticos)
	}
	return d, r
}

func BenchmarkEscala(b *testing.B) {
	for _, tablas := range []int{200, 1000} {
		b.Run(fmt.Sprintf("tablas=%d", tablas), func(b *testing.B) {
			bc := nuevoBanco(b)
			fuente := fuenteEscala(tablas)
			bc.renderizar(b, fuente) // arranque de Node y carga del paquete, fuera de la medida
			for b.Loop() {
				bc.renderizar(b, fuente)
			}
		})
	}
}

// percentil devuelve el valor de rango más cercano (p entre 0 y 1).
func percentil(ds []time.Duration, p float64) time.Duration {
	s := slices.Clone(ds)
	slices.Sort(s)
	i := int(p*float64(len(s))+0.999999) - 1
	return s[max(0, min(i, len(s)-1))]
}

func TestEscalaPresupuesto(t *testing.T) {
	if os.Getenv(variableMedir) != "1" {
		t.Skip("medición de escala: " + variableMedir + "=1")
	}
	for _, tablas := range []int{200, 1000} {
		t.Run(fmt.Sprintf("tablas=%d", tablas), func(t *testing.T) {
			bc := nuevoBanco(t)
			fuente := fuenteEscala(tablas)
			arranque, r := bc.renderizar(t, fuente)
			tiempos := make([]time.Duration, 0, repeticiones)
			for range repeticiones {
				d, _ := bc.renderizar(t, fuente)
				tiempos = append(tiempos, d)
			}
			mNode, errNode := picoMemoriaMB(bc.anf.PID())
			mGo, errGo := picoMemoriaMB(0)
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			med, p95 := percentil(tiempos, 0.5), percentil(tiempos, 0.95)
			t.Logf("%d tablas: %d elementos y %d relaciones en la escena; %d diagnósticos", tablas, len(r.Escena.Elementos), len(r.Escena.Relaciones), len(r.Diagnosticos))
			t.Logf("arranque (lanzar Node, cargar el paquete y primera escena): %v", arranque.Round(time.Millisecond))
			t.Logf("régimen, %d solicitudes: mediana %v, p95 %v, mínimo %v, máximo %v", repeticiones,
				med.Round(time.Millisecond), p95.Round(time.Millisecond), slices.Min(tiempos).Round(time.Millisecond), slices.Max(tiempos).Round(time.Millisecond))
			t.Logf("pico del conjunto de trabajo: Node %.0f MB (%v), proceso de prueba Go %.0f MB (%v, acumulado del proceso); montón Go en uso %.0f MB",
				mNode, errNode, mGo, errGo, float64(ms.HeapInuse)/(1<<20))
			// RF-104a: el presupuesto se aplica dentro del tope de distribución
			// automática; por encima solo se informa (modo de rendimiento).
			informar := t.Errorf
			if tablas > dbml.TopeDistribucion {
				informar = t.Logf
			}
			if p95 > presupuestoP95 {
				informar("p95 %v supera el presupuesto de %v (RF-104, %d tablas)", p95.Round(time.Millisecond), presupuestoP95, tablas)
			}
			if errNode == nil && mNode > presupuestoMB {
				informar("pico de Node %.0f MB supera el presupuesto de %d MB (RF-104, %d tablas)", mNode, presupuestoMB, tablas)
			}
		})
	}
}
