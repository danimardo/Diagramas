package vinculos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/projects"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T014 (RF-021, RF-098): el vínculo vive solo en la base local; en otro
// equipo aparece pendiente de relocalizar.

func TestVinculosLocales(t *testing.T) {
	ctx := t.Context()
	b, err := storage.Abrir(ctx, filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	v := NuevosVinculos(b.DB())

	m, _ := projects.LeerManifiesto(leerVentas(t))
	id, err := m.AgregarDocumento("", "mermaid", true)
	if err != nil {
		t.Fatal(err)
	}
	pend, err := v.Pendientes(ctx, m)
	if err != nil || len(pend) != 1 || pend[0] != id {
		t.Fatalf("sin ruta local, pendiente: %v %v", pend, err)
	}
	// Carpeta con nombre inconfundible: la base de TempDir («002») puede
	// aparecer por azar en los identificadores del manifiesto.
	dirExterno := filepath.Join(t.TempDir(), "carpeta-externa")
	if err = os.Mkdir(dirExterno, 0o700); err != nil {
		t.Fatal(err)
	}
	externo := filepath.Join(dirExterno, "flujo.mmd")
	if err = os.WriteFile(externo, []byte("graph TD"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = v.Fijar(ctx, id, "relativa/flujo.mmd"); !validation.Es(err, projects.CodigoRutaNoValida) {
		t.Fatalf("la ruta local es absoluta: %v", err)
	}
	if err = v.Fijar(ctx, id, externo); err != nil {
		t.Fatal(err)
	}
	if ruta, ok, errRuta := v.Ruta(ctx, id); errRuta != nil || !ok || ruta != externo {
		t.Fatalf("ruta: %q %v %v", ruta, ok, errRuta)
	}
	if pend, _ = v.Pendientes(ctx, m); len(pend) != 0 {
		t.Fatalf("relocalizado: %v", pend)
	}
	salida, _ := m.Serializar()
	if containsFold(string(salida), "carpeta-externa") || containsFold(string(salida), "flujo.mmd") {
		t.Fatal("la ruta del vínculo no entra en el manifiesto")
	}
	_ = os.Remove(externo)
	if pend, _ = v.Pendientes(ctx, m); len(pend) != 1 {
		t.Fatalf("destino roto, pendiente: %v", pend)
	}
	if err = v.Quitar(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := v.Ruta(ctx, id); ok {
		t.Fatal("quitar borra el vínculo")
	}
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

func leerVentas(t *testing.T) []byte {
	t.Helper()
	datos, err := os.ReadFile("../../../tests/fixtures/proyectos/ventas/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	return datos
}
