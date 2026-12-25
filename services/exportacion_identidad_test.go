package services

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/identidad"
	"diagramas/internal/validation"
)

// 011 RF-036 y UI-TEST-093: la identidad llega al resultado, se toma del
// perfil y un logotipo no admitido detiene el plan sin escribir.
func TestExportacionConIdentidad(t *testing.T) {
	e := nuevoExportacion(t)
	abierto, _ := e.n.proyecto(e.p.ID)
	if err := os.WriteFile(filepath.Join(abierto.raiz, "logo.svg"), []byte("<svg/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := e.solicitud("html")
	s.Consolidado = true
	s.Opciones.Identidad = &identidad.Identidad{Logotipo: "logo.svg"}
	if _, err := e.s.Planificar(s); !validation.Es(err, identidad.CodigoIdentidadNoValida) {
		t.Fatalf("SVG: %v", err)
	}
	s.Opciones.Identidad = &identidad.Identidad{Logotipo: "no-esta.png"}
	if _, err := e.s.Planificar(s); !validation.Es(err, identidad.CodigoLogotipoNoValido) {
		t.Fatalf("ausente: %v", err)
	}
	id := &identidad.Identidad{Titulo: "Informe de cliente", Descripcion: "Resumen", Autor: "Ana Ruiz", ColorTexto: "#eeeeee"}
	if err := e.s.GuardarPerfil(GuardarPerfilDTO{ProyectoID: e.p.ID, Perfil: PerfilExportacionDTO{Nombre: "cliente", Identidad: id}}); err != nil {
		t.Fatal(err)
	}
	ps, err := e.s.Perfiles(ProyectoRefDTO{ProyectoID: e.p.ID})
	if err != nil || len(ps) != 1 || ps[0].Identidad == nil || *ps[0].Identidad != *id {
		t.Fatalf("perfil %+v %v", ps, err)
	}
	s.Opciones.Identidad = nil
	s.Perfil = "cliente"
	plan, err := e.s.Planificar(s)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(plan.Avisos, func(a IncidenciaImportacionDTO) bool { return a.Codigo == "EXP-CONTRASTE" }) {
		t.Fatalf("falta el aviso de contraste: %+v", plan.Avisos)
	}
	tarea, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID})
	if err != nil {
		t.Fatal(err)
	}
	fin := e.esperar(t, tarea.TareaID)
	b, err := os.ReadFile(filepath.Join(e.destino, filepath.FromSlash(fin.Resultados[0].Destino)))
	if err != nil {
		t.Fatalf("%v %+v", err, fin)
	}
	for _, texto := range []string{"Informe de cliente", "Resumen", "Ana Ruiz", "#eeeeee"} {
		if !strings.Contains(string(b), texto) {
			t.Errorf("falta %q", texto)
		}
	}
}
