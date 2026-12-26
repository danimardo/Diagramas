package services

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// 011 RF-034: las etiquetas se editan desde el explorador, viajan en el
// manifiesto y filtran la selección de los perfiles.
func TestEtiquetarDocumentoGuardaYFiltra(t *testing.T) {
	e := nuevoExportacion(t)
	ps := &ProyectosService{n: e.n}
	p, err := ps.EtiquetarDocumento(EtiquetarDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Etiquetas: []string{" cliente ", "cliente"}})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(p.Documentos, func(d DocumentoProyectoDTO) bool { return d.ID == idVentas })
	if i < 0 || !slices.Equal(p.Documentos[i].Etiquetas, []string{"cliente"}) {
		t.Fatalf("DTO %+v", p.Documentos)
	}
	abierto, _ := e.n.proyecto(e.p.ID)
	datos, err := os.ReadFile(filepath.Join(abierto.raiz, projects.ArchivoManifiesto))
	if err != nil || !strings.Contains(string(datos), `"cliente"`) {
		t.Fatalf("manifiesto sin etiqueta: %v %s", err, datos)
	}
	r, err := e.s.Seleccion(SeleccionPerfilDTO{ProyectoID: e.p.ID, Perfil: PerfilExportacionDTO{Dinamica: &DinamicaPerfilDTO{Etiquetas: []string{"cliente"}}}})
	if err != nil || !slices.Equal(r.Documentos, []string{idVentas}) {
		t.Fatalf("selección por etiqueta: %+v %v", r, err)
	}
	if _, err = ps.EtiquetarDocumento(EtiquetarDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Etiquetas: []string{"a,b"}}); !validation.Es(err, projects.CodigoEtiquetaNoValida) {
		t.Fatalf("etiqueta no válida: %v", err)
	}
	if _, err = ps.EtiquetarDocumento(EtiquetarDTO{ProyectoID: e.p.ID, DocumentoID: "no-existe", Etiquetas: nil}); err == nil {
		t.Fatal("documento desconocido")
	}
}

func TestEtiquetarDocumentoEnSoloLectura(t *testing.T) {
	e := nuevoExportacion(t)
	abierto, _ := e.n.proyecto(e.p.ID)
	antes, _ := os.ReadFile(filepath.Join(abierto.raiz, projects.ArchivoManifiesto))
	abierto.soloLectura = true
	_, err := (&ProyectosService{n: e.n}).EtiquetarDocumento(EtiquetarDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Etiquetas: []string{"x"}})
	despues, _ := os.ReadFile(filepath.Join(abierto.raiz, projects.ArchivoManifiesto))
	if err == nil || string(antes) != string(despues) {
		t.Fatalf("solo lectura: %v", err)
	}
}
