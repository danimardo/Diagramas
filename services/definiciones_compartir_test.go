package services

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/reverse"
)

// 014 T029: al exportar, publicar y convertir la carpeta en paquete, las
// definiciones SQL completas no salen sin pedirlo.

const marcaDefinicion = "SECRETO-DE-LA-DEFINICION"

func guardarReferenciaConDefiniciones(t *testing.T, carpeta string) {
	t.Helper()
	raiz, err := os.OpenRoot(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	defer raiz.Close()
	err = reverse.NuevasReferencias(raiz).Guardar(reverse.Registro{DocumentoID: idVentas, ConexionID: "c1", Importacion: reverse.Importacion{
		ID: "i1", ConexionID: "c1", Instante: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), Motor: "postgresql",
		Objetos:                 []reverse.Objeto{{ID: "vista:public.activos", Categoria: "vista", Esquema: "public", Nombre: "activos"}},
		DefinicionesConservadas: true,
		Definiciones:            map[string]string{"vista:public.activos": "SELECT '" + marcaDefinicion + "'"},
	}})
	if err != nil {
		t.Fatal(err)
	}
}

func contenidoPaquete(t *testing.T, ruta string) map[string]string {
	t.Helper()
	z, err := zip.OpenReader(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	out := map[string]string{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r)
		_ = r.Close()
		out[f.Name] = string(b)
	}
	return out
}

func TestConvertirEnPaqueteSinDefiniciones(t *testing.T) {
	for _, incluir := range []bool{false, true} {
		e := nuevo002(t)
		guardarReferenciaConDefiniciones(t, e.carpeta)
		referencia := filepath.Join(e.carpeta, "ingenieria", idVentas+".json")
		original, err := os.ReadFile(referencia)
		if err != nil {
			t.Fatal(err)
		}
		// Resto de una escritura interrumpida.
		if err = os.WriteFile(filepath.Join(e.carpeta, "ingenieria", "."+idVentas+".abc.tmp"), original, 0o600); err != nil {
			t.Fatal(err)
		}
		p := e.abrirVentas(t, true)
		paquete := filepath.Join(t.TempDir(), "v.diagramas")
		if _, err = e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: paquete, IncluirDefiniciones: incluir}); err != nil {
			t.Fatal(err)
		}
		entradas := contenidoPaquete(t, paquete)
		sale := false
		for _, c := range entradas {
			sale = sale || strings.Contains(c, marcaDefinicion)
		}
		if sale != incluir {
			t.Errorf("incluir=%v: la definición sale=%v", incluir, sale)
		}
		ref := entradas["ingenieria/"+idVentas+".json"]
		if !strings.Contains(ref, `"activos"`) || !strings.Contains(ref, `"definicionesConservadas": `+map[bool]string{true: "true", false: "false"}[incluir]) {
			t.Errorf("incluir=%v: la referencia conserva la estructura: %s", incluir, ref)
		}
		if b, _ := os.ReadFile(referencia); string(b) != string(original) {
			t.Error("el proyecto propio no se modifica")
		}
	}
}

func TestConvertirEnPaqueteConReferenciaIlegibleNoFiltra(t *testing.T) {
	e := nuevo002(t)
	guardarReferenciaConDefiniciones(t, e.carpeta)
	referencia := filepath.Join(e.carpeta, "ingenieria", idVentas+".json")
	if err := os.WriteFile(referencia, []byte(`{"formato": "diagramas.importacion", "`+marcaDefinicion), 0o600); err != nil {
		t.Fatal(err)
	}
	p := e.abrirVentas(t, true)
	paquete := filepath.Join(t.TempDir(), "v.diagramas")
	if _, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: paquete}); err == nil {
		t.Fatal("una referencia que no se puede revisar no se empaqueta")
	}
	if _, err := os.Stat(paquete); err == nil {
		t.Fatal("no debe quedar el paquete")
	}
}

func TestExportarYPublicarSinDefiniciones(t *testing.T) {
	e := nuevoExportacion(t)
	guardarReferenciaConDefiniciones(t, e.carpeta)
	for i, incluir := range []bool{false, true} {
		x := e.solicitud("html", "md")
		x.Consolidado, x.IncluirDefiniciones, x.Titulo = true, incluir, []string{"sin", "con"}[i]
		plan, err := e.s.Planificar(x)
		if err != nil {
			t.Fatal(err)
		}
		tarea, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID, Confirmaciones: ConfirmacionesDTO{Sobrescribir: true}})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range e.esperar(t, tarea.TareaID).Resultados {
			b, err := os.ReadFile(filepath.Join(e.destino, r.Destino))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), marcaDefinicion) != incluir {
				t.Errorf("%s incluir=%v", r.Destino, incluir)
			}
		}
	}
}

// 002 RF-082 (T097): la casilla de Propiedades rige la copia manual.
func TestCopiaConDefinicionesSoloSiSePide(t *testing.T) {
	e := nuevo002(t)
	guardarReferenciaConDefiniciones(t, e.carpeta)
	p := e.abrirVentas(t, true)
	ref := ProyectoRefDTO{ProyectoID: p.ID}
	for _, incluir := range []bool{false, true} {
		if err := e.c.Copias.FijarDefiniciones(FijarDefinicionesDTO{ProyectoID: p.ID, Incluir: incluir}); err != nil {
			t.Fatal(err)
		}
		a, err := e.c.Copias.Ajustes(ref)
		if err != nil || a.IncluirDefiniciones != incluir {
			t.Fatalf("ajustes: %+v %v", a, err)
		}
		c, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		sale := strings.Contains(contenidoPaquete(t, c.Ruta)["ingenieria/"+idVentas+".json"], marcaDefinicion)
		if sale != incluir {
			t.Fatalf("incluir=%v y sale=%v", incluir, sale)
		}
	}
}
