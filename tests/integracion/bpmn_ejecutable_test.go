// Package integracion reúne pruebas de integración entre paquetes que
// necesitan componentes reales (anfitrión JS de 003 con Node).
package integracion

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages"
	"diagramas/internal/languages/bpmn"
	"diagramas/internal/text"
)

// variableSinNode salta a propósito las pruebas que necesitan Node.
const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

// monitorRed escucha en un puerto local y cuenta las conexiones: cualquier
// carga de la importación remota o ejecución de los guiones del documento
// (que apuntan a este puerto) la incrementaría.
type monitorRed struct {
	ln       net.Listener
	conexion atomic.Int64
}

func nuevoMonitor(t *testing.T) *monitorRed {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	m := &monitorRed{ln: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			m.conexion.Add(1)
			_ = c.Close()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return m
}

// TestBPMNEjecutableNoSeEjecutaNiSeCarga (008 T009, CA-113 y RF-113): un
// BPMN con scriptTask, guion de oyente, condición en JavaScript, importación
// remota y URL javascript:, todos apuntando al monitor de red. Al abrirlo,
// buscar símbolos y editarlo no se produce ningún acceso a red, y al
// guardar (la fuente editada) el contenido ejecutable se conserva intacto.
func TestBPMNEjecutableNoSeEjecutaNiSeCarga(t *testing.T) {
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	red := nuevoMonitor(t)
	// Control positivo: el monitor cuenta una conexión real.
	c, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", red.ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	for i := 0; red.conexion.Load() == 0 && i < 100; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if red.conexion.Load() != 1 {
		t.Fatal("el monitor de red no detecta conexiones")
	}
	b, err := os.ReadFile(filepath.Join("..", "corpus", "bpmn", "ejecutable.bpmn"))
	if err != nil {
		t.Fatal(err)
	}
	fuente := strings.ReplaceAll(string(b), "127.0.0.1:9", red.ln.Addr().String())
	if !strings.Contains(fuente, red.ln.Addr().String()+"/remoto.xsd") {
		t.Fatal("el documento no apunta al monitor")
	}

	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatalf("node no disponible: %v (defina %s=1 para saltar)", err, variableSinNode)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	defer func() { _ = anf.Cerrar() }()
	an, err := bpmn.NuevoAnalizador(anf)
	if err != nil {
		t.Fatalf("analizador: %v (¿falta `wails3 task motores:js`?)", err)
	}

	// Abrir: escena y diagnósticos informativos, sin ejecutar nada.
	motor := bpmn.NuevoMotor(an)
	r, err := motor.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "d", Revision: 1, Lenguaje: diagrams.LenguajeBPMN, Fuente: fuente, OperacionID: "o"})
	if err != nil || r.Escena == nil {
		t.Fatalf("renderizar: %v %+v", err, r)
	}
	tipos := map[string]int{}
	for _, d := range r.Diagnosticos {
		if d.Codigo != bpmn.CodigoNoSeEjecuta || d.Gravedad != diagrams.Informacion {
			t.Errorf("diagnóstico inesperado: %+v", d)
		}
		tipos[d.Parametros["tipo"]]++
	}
	if tipos["script"] != 2 || tipos["expresion"] != 1 || tipos["importacion"] != 1 || tipos["url-javascript"] != 1 {
		t.Errorf("ejecutables marcados: %v", tipos)
	}
	_ = bpmn.NuevoLenguaje(an).Simbolos(languages.Fuente{DocumentoID: "d", Texto: fuente})

	// Editar y guardar: renombrar la tarea de guion es una edición mínima del
	// atributo name; el guion, la condición, la importación y la URL quedan
	// byte a byte.
	m, _, err := an.Analizar(t.Context(), fuente)
	if err != nil {
		t.Fatal(err)
	}
	res, err := bpmn.Editar(fuente, m, bpmn.Edicion{Operacion: bpmn.OpRenombrar, Elemento: "Calcular", Nombre: "Calcular total"})
	if err != nil {
		t.Fatal(err)
	}
	guardada := fuente
	for _, c := range res.Cambios {
		if guardada, err = text.Reemplazar(guardada, c.Desde, c.Hasta, c.Texto); err != nil {
			t.Fatal(err)
		}
	}
	for _, trozo := range []string{
		`<bpmn:script>globalThis.marcaEjecutada = true; fetch("http://` + red.ln.Addr().String() + `/fuga");</bpmn:script>`,
		`<ext:script>globalThis.marcaEjecutada = true;</ext:script>`,
		`language="javascript">globalThis.marcaEjecutada = true; true</bpmn:conditionExpression>`,
		`location="http://` + red.ln.Addr().String() + `/remoto.xsd"`,
		`ext:ayuda="javascript:globalThis.marcaEjecutada=true"`,
	} {
		if !strings.Contains(guardada, trozo) {
			t.Errorf("no se conserva: %s", trozo)
		}
	}
	if !strings.Contains(guardada, `name="Calcular total"`) {
		t.Error("no se aplicó el cambio de nombre")
	}
	if _, errEditar := bpmn.Editar(fuente, m, bpmn.Edicion{Operacion: bpmn.OpEditarEjecutable, Elemento: "Calcular"}); errEditar == nil {
		t.Error("editar el guion gráficamente debe estar no admitido")
	}
	r, err = motor.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "d", Revision: 2, Lenguaje: diagrams.LenguajeBPMN, Fuente: guardada, OperacionID: "o2"})
	if err != nil || r.Escena == nil || len(r.Diagnosticos) != 5 {
		t.Fatalf("reabrir: %v %+v", err, r.Diagnosticos)
	}

	// Margen para que una conexión tardía llegue al monitor.
	time.Sleep(500 * time.Millisecond)
	if n := red.conexion.Load() - 1; n != 0 {
		t.Fatalf("se produjeron %d accesos a red", n)
	}
}
