package services

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"diagramas/internal/languages/dbml"
)

// 011 RF-042c y CA-042c: la exportación usa lo guardado en el complemento, y
// el nivel de detalle no cambia las posiciones de la pantalla.
func TestExportacionUsaElComplemento(t *testing.T) {
	an := analizadorDBML(t)
	e := nuevo002(t, dbml.NuevoMotor(an))
	fuente := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	texto := "Table clientes {\n  id int [pk]\n  apellido varchar\n}\nTable pedidos {\n  id int [pk]\n  cliente_id int\n  total int\n}\nRef: pedidos.cliente_id > clientes.id\n"
	if err := os.WriteFile(fuente, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	complemento := `{"formato":1,"posiciones":{"tabla:public.pedidos":{"x":900,"y":500}},
		"estilos":{"tabla:public.clientes":{"manual":{"relleno":"#AA2200"}}}}`
	if err := os.WriteFile(fuente+".diagramas.json", []byte(complemento), 0o600); err != nil {
		t.Fatal(err)
	}
	p := e.abrirVentas(t, true)
	d := &Dependencias{Nucleo: e.n, ModeloDBML: an}
	s := NuevoExportacion(d)
	x := &entornoExportacion{entorno002: e, s: s, p: p, destino: t.TempDir()}
	exportar := func(nivel string) string {
		t.Helper()
		sol := x.solicitud("svg")
		sol.Destino = t.TempDir()
		sol.Opciones.Nivel = nivel
		plan, err := s.Planificar(sol)
		if err != nil {
			t.Fatal(err)
		}
		tarea, err := s.Exportar(ExportarDTO{PlanID: plan.PlanID})
		if err != nil {
			t.Fatal(err)
		}
		fin := x.esperar(t, tarea.TareaID)
		svg, err := os.ReadFile(filepath.Join(sol.Destino, filepath.FromSlash(fin.Resultados[0].Destino)))
		if err != nil {
			t.Fatalf("%v %+v", err, fin.Resultados)
		}
		return string(svg)
	}
	// Posición del nombre «pedidos» (centrado en su tarjeta de 240).
	pedidos := regexp.MustCompile(`<text[^>]*x="([0-9.]+)"[^>]*y="([0-9.]+)"[^>]*>pedidos<`)
	ancho := regexp.MustCompile(`<svg[^>]*width="([0-9.]+)"`)
	completo := exportar("completo")
	if !strings.Contains(strings.ToLower(completo), "#aa2200") {
		t.Error("falta el color manual")
	}
	m := pedidos.FindStringSubmatch(completo)
	a := ancho.FindStringSubmatch(completo)
	if m == nil || a == nil || len(a[1]) < 4 {
		t.Fatalf("la tabla movida no amplía el dibujo: %v %v", m, a)
	}
	claves := exportar("claves")
	if got := pedidos.FindStringSubmatch(claves); got == nil || got[1] != m[1] || got[2] != m[2] {
		t.Errorf("con «claves» la tabla se mueve: %v y %v", got, m)
	}
	if strings.Contains(claves, "apellido") {
		t.Error("«claves» muestra columnas de más")
	}
}
