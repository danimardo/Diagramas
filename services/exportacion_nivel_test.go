package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/export"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
)

// CA-042a: «solo títulos», «claves» y «completo» cambian las columnas de la
// salida sin tocar la fuente.
func TestExportacionNivelDeDetalle(t *testing.T) {
	an := analizadorDBML(t)
	e := nuevo002(t, dbml.NuevoMotor(an))
	fuente := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	texto := "Table clientes {\n  id int [pk]\n  apellido varchar\n}\nTable pedidos {\n  id int [pk]\n  cliente_id int\n  total int\n}\nRef: pedidos.cliente_id > clientes.id\n"
	if err := os.WriteFile(fuente, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	p := e.abrirVentas(t, true)
	s := NuevoExportacion(&Dependencias{Nucleo: e.n, ModeloDBML: an})
	x := &entornoExportacion{entorno002: e, s: s, p: p, destino: t.TempDir()}
	casos := map[string]struct{ con, sin []string }{
		"titulos":  {[]string{"clientes", "pedidos"}, []string{"cliente_id", "apellido", "total"}},
		"claves":   {[]string{"cliente_id"}, []string{"apellido", "total"}},
		"completo": {[]string{"cliente_id", "apellido", "total"}, nil},
	}
	for nivel, c := range casos {
		sol := x.solicitud("svg")
		sol.Destino = t.TempDir()
		sol.Opciones.Nivel = nivel
		plan, err := s.Planificar(sol)
		if err != nil {
			t.Fatalf("%s: %v", nivel, err)
		}
		tarea, err := s.Exportar(ExportarDTO{PlanID: plan.PlanID})
		if err != nil {
			t.Fatal(err)
		}
		fin := x.esperar(t, tarea.TareaID)
		svg, err := os.ReadFile(filepath.Join(sol.Destino, filepath.FromSlash(fin.Resultados[0].Destino)))
		if err != nil {
			t.Fatalf("%s: %v %+v", nivel, err, fin.Resultados)
		}
		for _, v := range c.con {
			if !strings.Contains(string(svg), v) {
				t.Errorf("%s: falta %q", nivel, v)
			}
		}
		for _, v := range c.sin {
			if strings.Contains(string(svg), v) {
				t.Errorf("%s: sobra %q", nivel, v)
			}
		}
	}
	sol := x.solicitud("svg")
	sol.Opciones.Nivel = "mucho"
	if _, err := s.Planificar(sol); !validation.Es(err, export.CodigoOpcionNoValida) {
		t.Errorf("nivel desconocido: %v", err)
	}
	if ahora, _ := os.ReadFile(fuente); string(ahora) != texto {
		t.Error("la fuente cambió")
	}
}
