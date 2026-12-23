package services

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// CA-062b: dos vistas de la misma revisión con filtros distintos. Una tabla
// ausente por filtrado no es una baja; si no se puede saber la causa, se dice.
func TestCompararVistasFiltradasNoDeducenBajas(t *testing.T) {
	s := abrirVistas(t, modeloVistasAmpliado)
	guardar := func(tablas ...string) string {
		v := vistaBase(s, "estatica")
		v.Tablas, v.Distribucion, v.Personalizaciones = tablas, nil, nil
		g, err := s.m.GuardarVista(v)
		if err != nil {
			t.Fatal(err)
		}
		return g.VistaID
	}
	a := guardar("tabla:public.pedidos", "tabla:public.clientes")
	b := guardar("tabla:public.pedidos", "tabla:public.pagos")
	d := &Dependencias{Nucleo: s.n, ModeloDBML: analizadorDBML(t)}
	d.Migraciones = &DependenciasMigraciones{Origen: OrigenesMigraciones(d)}
	cmp := NuevoComparacion(d)
	proyecto := s.n.proyectoConDocumento(s.doc.ID).id
	pedir := VistasDTO{ProyectoID: proyecto, DocumentoID: s.doc.ID, VistaA: a, VistaB: b}

	r, err := cmp.CompararVistas(pedir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Diferencias) != 0 || !slices.Equal(r.FueraDeVista, []string{"public.clientes", "public.pagos"}) || len(r.SinConfirmar) != 0 {
		t.Fatalf("diferencias %+v, fuera %v, sin confirmar %v", r.Diferencias, r.FueraDeVista, r.SinConfirmar)
	}

	// El modelo deja de tener «pagos»: la vista la sigue nombrando y no se
	// puede saber por qué falta.
	doc := s.doc
	doc.Revision = s.rev
	s.rev = reemplazarTodo(t, s.entorno002, doc, modeloVistas, "g3").Revision
	destino := filepath.Join(t.TempDir(), "informe.txt")
	pedir.Ruta = destino
	r, err = cmp.CompararVistas(pedir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Diferencias) != 0 || !slices.Equal(r.SinConfirmar, []string{"public.pagos"}) {
		t.Fatalf("diferencias %+v, sin confirmar %v", r.Diferencias, r.SinConfirmar)
	}
	informe, err := os.ReadFile(destino)
	if err != nil || string(informe) != r.Informe || !strings.Contains(r.Informe, "public.pagos") || !strings.Contains(r.Informe, "public.clientes") {
		t.Fatalf("informe: %q %v", informe, err)
	}

	pedir.Ruta = "relativa.txt"
	if _, err = cmp.CompararVistas(pedir); !validation.Es(err, CodigoMigRutaNoValida) {
		t.Fatalf("ruta relativa: %v", err)
	}
	pedir.Ruta, pedir.VistaB = "", "no-existe"
	if _, err = cmp.CompararVistas(pedir); !validation.Es(err, CodigoCmpNoEncontrada) {
		t.Fatalf("vista inexistente: %v", err)
	}
}
