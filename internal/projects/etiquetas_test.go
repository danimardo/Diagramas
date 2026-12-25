package projects

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// 011 RF-034: etiquetas por documento, portables en el manifiesto.
func TestEtiquetasDelDocumentoEnElManifiesto(t *testing.T) {
	m, err := NuevoManifiesto("Comercio")
	if err != nil {
		t.Fatal(err)
	}
	id, err := m.AgregarDocumento("modelos/ventas.dbml", "dbml", false)
	if err != nil {
		t.Fatal(err)
	}
	if err = m.Etiquetar(id, []string{" cliente ", "Cliente", "", "facturación"}); err != nil {
		t.Fatal(err)
	}
	datos, err := m.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	leido, err := LeerManifiesto(datos)
	if err != nil {
		t.Fatal(err)
	}
	if got := leido.Documentos[0].Etiquetas; !slices.Equal(got, []string{"cliente", "facturación"}) {
		t.Fatalf("etiquetas = %q", got)
	}
	// Vaciarlas retira la propiedad del archivo.
	if err = leido.Etiquetar(id, nil); err != nil {
		t.Fatal(err)
	}
	if datos, err = leido.Serializar(); err != nil || strings.Contains(string(datos), "etiquetas") {
		t.Fatalf("%v %s", err, datos)
	}
}

func TestEtiquetasNoValidas(t *testing.T) {
	m, _ := NuevoManifiesto("Comercio")
	id, _ := m.AgregarDocumento("a.dbml", "dbml", false)
	if err := m.Etiquetar(id, []string{"previa"}); err != nil {
		t.Fatal(err)
	}
	muchas := make([]string, 21)
	for i := range muchas {
		muchas[i] = strings.Repeat("x", i+1)
	}
	for nombre, malas := range map[string][]string{"coma": {"a,b"}, "control": {"a\nb"}, "larga": {strings.Repeat("a", 65)}, "muchas": muchas} {
		if err := m.Etiquetar(id, malas); !validation.Es(err, CodigoEtiquetaNoValida) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if !slices.Equal(m.Documentos[0].Etiquetas, []string{"previa"}) {
		t.Fatalf("un rechazo no cambia nada: %q", m.Documentos[0].Etiquetas)
	}
	if _, err := LeerManifiesto([]byte(`{"formato":1,"proyecto":{"id":"` + m.Proyecto.ID + `","nombre":"x"},"documentos":[{"id":"` + id + `","ruta":"a.dbml","tipo":"dbml","etiquetas":["a,b"]}]}`)); err == nil {
		t.Fatal("un manifiesto con etiquetas no válidas se rechaza")
	}
}
