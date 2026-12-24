package services

import (
	"slices"
	"testing"

	"diagramas/internal/validation"
)

// RF-034 y RF-035: la selección de un borrador de perfil (filtros del
// diálogo) la calcula Go, sin nombre todavía y sin escribir nada.
func TestExportacionSeleccionDeUnBorrador(t *testing.T) {
	e := nuevoExportacion(t)
	pedir := func(p PerfilExportacionDTO) SeleccionPerfilResultadoDTO {
		t.Helper()
		r, err := e.s.Seleccion(SeleccionPerfilDTO{ProyectoID: e.p.ID, Perfil: p})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := pedir(PerfilExportacionDTO{Dinamica: &DinamicaPerfilDTO{Carpetas: []string{"modelos"}, Tipos: []string{"dbml"}}})
	if !slices.Contains(r.Documentos, idVentas) || len(r.Excluidos) != 0 {
		t.Fatalf("dinámica: %+v", r)
	}
	r = pedir(PerfilExportacionDTO{Manual: []string{"modelos/ventas.dbml"}, Excluidos: []string{"modelos/*"}})
	if len(r.Documentos) != 0 || !slices.Contains(r.Excluidos, idVentas) {
		t.Fatalf("la exclusión prevalece: %+v", r)
	}
	if r = pedir(PerfilExportacionDTO{Dinamica: &DinamicaPerfilDTO{Etiquetas: []string{"x"}}}); len(r.Documentos) != 0 {
		t.Fatalf("sin etiquetas en documentos no hay coincidencias: %+v", r)
	}
	if _, err := e.s.Seleccion(SeleccionPerfilDTO{ProyectoID: e.p.ID, Perfil: PerfilExportacionDTO{Manual: []string{"C:/fuera"}}}); !validation.Es(err, "EXP-PERFIL-NO-VALIDO") {
		t.Fatalf("ruta absoluta: %v", err)
	}
	ps, err := e.s.Perfiles(ProyectoRefDTO{ProyectoID: e.p.ID})
	if err != nil || len(ps) != 0 {
		t.Fatalf("la selección no guarda: %+v %v", ps, err)
	}
}
