package services

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/export"
	"diagramas/internal/exporting"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
)

// 011 T014: el plan se calcula sin escribir; Exportar escribe en segundo
// plano con eventos y estados de RF-118; el perfil excluye lo que dice.

type entornoExportacion struct {
	*entorno002
	s       *ExportacionService
	p       ProyectoDTO
	destino string
}

func nuevoExportacion(t *testing.T) *entornoExportacion {
	t.Helper()
	an := analizadorDBML(t)
	e := nuevo002(t, dbml.NuevoMotor(an))
	p := e.abrirVentas(t, true)
	return &entornoExportacion{entorno002: e, s: NuevoExportacion(&Dependencias{Nucleo: e.n}), p: p, destino: t.TempDir()}
}

func (e *entornoExportacion) solicitud(formatos ...string) SolicitudExportacionDTO {
	return SolicitudExportacionDTO{ProyectoID: e.p.ID, Documentos: []string{idVentas}, Formatos: formatos, Destino: e.destino}
}

func (e *entornoExportacion) esperar(t *testing.T, tarea string) ProgresoExportacionDTO {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		e.em.mu.Lock()
		for i := range slices.Backward(e.em.eventos) {
			if p, ok := e.em.datos[i].(ProgresoExportacionDTO); ok && p.TareaID == tarea && p.Terminada {
				e.em.mu.Unlock()
				return p
			}
		}
		e.em.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("la exportación no terminó")
	return ProgresoExportacionDTO{}
}

func TestExportacionPlanNoEscribeYExportaConEventos(t *testing.T) {
	e := nuevoExportacion(t)
	plan, err := e.s.Planificar(e.solicitud("pdf", "svg", "png"))
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Entradas) != 3 || plan.PlanID == "" || plan.Entradas[0].Destino != "modelos/ventas.pdf" || plan.Entradas[0].Paginas < 1 {
		t.Fatalf("plan %+v", plan)
	}
	if ls, _ := os.ReadDir(e.destino); len(ls) != 0 {
		t.Fatal("Planificar escribió")
	}
	tarea, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID})
	if err != nil {
		t.Fatal(err)
	}
	fin := e.esperar(t, tarea.TareaID)
	if len(fin.Resultados) != 3 || fin.Total != 3 {
		t.Fatalf("progreso %+v", fin)
	}
	firmas := map[string]string{"pdf": "%PDF-", "svg": "<?xml", "png": "\x89PNG"}
	for _, r := range fin.Resultados {
		if r.Estado != string(exporting.Completo) {
			t.Errorf("%s: %+v", r.Formato, r)
		}
		b, err := os.ReadFile(filepath.Join(e.destino, filepath.FromSlash(r.Destino)))
		if err != nil || !strings.HasPrefix(string(b), firmas[r.Formato]) {
			t.Errorf("%s: %v %q", r.Formato, err, b[:min(len(b), 8)])
		}
	}
	// Un plan solo se ejecuta una vez.
	if _, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID}); !validation.Es(err, CodigoPlanCaducado) {
		t.Errorf("segundo uso del plan: %v", err)
	}
	// Los destinos existentes no se sustituyen sin confirmar.
	plan, _ = e.s.Planificar(e.solicitud("pdf"))
	if !plan.Entradas[0].Existe {
		t.Error("el plan debe avisar de que el destino existe")
	}
	tarea, _ = e.s.Exportar(ExportarDTO{PlanID: plan.PlanID})
	if r := e.esperar(t, tarea.TareaID).Resultados[0]; r.Estado != string(exporting.Conflicto) {
		t.Errorf("sin sobrescribir: %+v", r)
	}
	plan, _ = e.s.Planificar(e.solicitud("pdf"))
	tarea, _ = e.s.Exportar(ExportarDTO{PlanID: plan.PlanID, Confirmaciones: ConfirmacionesDTO{Sobrescribir: true}})
	if r := e.esperar(t, tarea.TareaID).Resultados[0]; r.Estado != string(exporting.Completo) {
		t.Errorf("sobrescribiendo: %+v", r)
	}
}

func TestExportacionPlanCaduca(t *testing.T) {
	e := nuevoExportacion(t)
	plan, err := e.s.Planificar(e.solicitud("svg"))
	if err != nil {
		t.Fatal(err)
	}
	e.s.ahora = func() time.Time { return time.Now().Add(vidaPlan + time.Minute) }
	if _, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID}); !validation.Es(err, CodigoPlanCaducado) {
		t.Errorf("plan caducado: %v", err)
	}
}

func TestExportacionEntradasNoValidasNoEscriben(t *testing.T) {
	e := nuevoExportacion(t)
	casos := map[string]func(*SolicitudExportacionDTO) string{
		"formato desconocido": func(x *SolicitudExportacionDTO) string {
			x.Formatos = []string{"bmp"}
			return export.CodigoCombinacionInvalida
		},
		"consolidado en svg": func(x *SolicitudExportacionDTO) string {
			x.Consolidado, x.Formatos = true, []string{"svg"}
			return export.CodigoCombinacionInvalida
		},
		"sin documentos": func(x *SolicitudExportacionDTO) string { x.Documentos = nil; return export.CodigoCombinacionInvalida },
		"fit con scale": func(x *SolicitudExportacionDTO) string {
			x.Opciones.Modo = "ajuste"
			v := 2.0
			x.Opciones.Escala = &v
			return export.CodigoCombinacionInvalida
		},
		"tema desconocido": func(x *SolicitudExportacionDTO) string { x.Opciones.Tema = "neón"; return export.CodigoTemaNoValido },
		"destino relativo": func(x *SolicitudExportacionDTO) string { x.Destino = "salida"; return CodigoDestinoExportacion },
		"destino inexistente": func(x *SolicitudExportacionDTO) string {
			x.Destino = filepath.Join(x.Destino, "no")
			return CodigoDestinoExportacion
		},
		"documento ajeno al proyecto": func(x *SolicitudExportacionDTO) string { x.Documentos = []string{"otro"}; return "DOC-NO-ENCONTRADO" },
	}
	for nombre, f := range casos {
		x := e.solicitud("pdf")
		quiere := f(&x)
		if _, err := e.s.Planificar(x); !validation.Es(err, quiere) {
			t.Errorf("%s: %v, quiere %s", nombre, err, quiere)
		}
	}
	if ls, _ := os.ReadDir(e.destino); len(ls) != 0 {
		t.Fatal("una solicitud no válida escribió")
	}
	var x SolicitudExportacionDTO
	if err := x.UnmarshalJSON([]byte(`{"proyectoId":"a","raro":1}`)); err == nil {
		t.Error("los campos desconocidos se rechazan")
	}
}

func TestExportacionConsolidadoYHTMLSinFuenteUnaVez(t *testing.T) {
	e := nuevoExportacion(t)
	x := e.solicitud("html", "md", "pdf")
	x.Consolidado, x.Titulo, x.Descripcion = true, "Ventas", "Resumen"
	plan, err := e.s.Planificar(x)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Entradas) != 3 || plan.Entradas[0].Destino != "ventas.html" {
		t.Fatalf("plan %+v", plan.Entradas)
	}
	tarea, _ := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID})
	for _, r := range e.esperar(t, tarea.TareaID).Resultados {
		if r.Estado != string(exporting.Completo) {
			t.Errorf("%+v", r)
		}
	}
	html, _ := os.ReadFile(filepath.Join(e.destino, "ventas.html"))
	if !bytes.Contains(html, []byte("<svg ")) || bytes.Contains(html, []byte("Table clientes")) {
		t.Error("el HTML lleva el gráfico y no la fuente")
	}
	if ims, _ := filepath.Glob(filepath.Join(e.destino, "ventas-imagenes", "*.png")); len(ims) != 1 {
		t.Errorf("imágenes del Markdown: %v", ims)
	}
}

func TestExportacionPerfilExcluyeYSeAplica(t *testing.T) {
	e := nuevoExportacion(t)
	excluida := true
	perfil := PerfilExportacionDTO{Nombre: "publico", Manual: []string{"modelos/ventas.dbml"}, Fuente: &excluida, Formatos: []string{"svg"}, Tema: "oscuro"}
	if err := e.s.GuardarPerfil(GuardarPerfilDTO{ProyectoID: e.p.ID, Perfil: perfil}); err != nil {
		t.Fatal(err)
	}
	ps, err := e.s.Perfiles(ProyectoRefDTO{ProyectoID: e.p.ID})
	if err != nil || len(ps) != 1 || ps[0].Nombre != "publico" {
		t.Fatalf("perfiles %+v %v", ps, err)
	}
	x := SolicitudExportacionDTO{ProyectoID: e.p.ID, Perfil: "publico", Destino: e.destino}
	plan, err := e.s.Planificar(x)
	if err != nil || len(plan.Entradas) != 1 || plan.Entradas[0].Formato != "svg" {
		t.Fatalf("plan con perfil %+v %v", plan, err)
	}
	x.IncluirFuente = true
	if _, err = e.s.Planificar(x); !validation.Es(err, "EXP-PERFIL-EXCLUYE") {
		t.Errorf("pedir la fuente que el perfil excluye: %v", err)
	}
	if err = e.s.BorrarPerfil(BorrarPerfilDTO{ProyectoID: e.p.ID, Nombre: "publico"}); err != nil {
		t.Fatal(err)
	}
	if err = e.s.GuardarPerfil(GuardarPerfilDTO{ProyectoID: e.p.ID, Perfil: PerfilExportacionDTO{Nombre: "../fuera"}}); !validation.Es(err, "EXP-PERFIL-NO-VALIDO") {
		t.Errorf("nombre de perfil con ruta: %v", err)
	}
}

func TestExportacionPrevisualizaYListaPlantillas(t *testing.T) {
	e := nuevoExportacion(t)
	r, err := e.s.Previsualizar(PrevisualizarDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Pagina: 0, Ancho: 300})
	if err != nil || r.Paginas < 1 || len(r.PNG) < 100 {
		t.Fatalf("previa %v %d", err, r.Paginas)
	}
	if _, err = e.s.Previsualizar(PrevisualizarDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Pagina: 99, Ancho: 300}); !validation.Es(err, export.CodigoOpcionNoValida) {
		t.Errorf("página fuera de rango: %v", err)
	}
	pl, err := e.s.Plantillas()
	if err != nil || len(pl) < 3 {
		t.Fatalf("plantillas %v %v", pl, err)
	}
}
