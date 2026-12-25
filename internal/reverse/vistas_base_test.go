package reverse

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// RF-057a, CA-057a: las vistas importadas se entregan con sus columnas y las
// dependencias ya calculadas, sin definiciones, y no se escriben en el DBML.
func TestVistasDeBaseConColumnasYDependencias(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("..", "..", "tests", "corpus", "ingenieria", "catalogos", "v1-completo.json"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := LeerFuente(datos)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Proponer(f, Perfil{})
	if err != nil {
		t.Fatal(err)
	}
	imp := Importar(f, p, OpcionesImportacion{})
	vs := VistasDeBase(imp)
	if len(vs) != 2 {
		t.Fatalf("vistas: %+v", vs)
	}
	mv, v := vs[0], vs[1]
	if mv.ID != "vista-materializada:ventas.mv_paises" || !mv.Materializada || !slices.Equal(mv.DependeDe, []string{"tabla:ventas.clientes"}) {
		t.Fatalf("materializada: %+v", mv)
	}
	if v.ID != "vista:ventas.resumen_ventas" || v.Materializada || !slices.Equal(v.DependeDe, []string{"tabla:ventas.clientes", "tabla:ventas.pedidos"}) {
		t.Fatalf("vista: %+v", v)
	}
	if len(v.Columnas) == 0 || v.Columnas[0].ID != IDColumna("ventas", "resumen_ventas", v.Columnas[0].Nombre) {
		t.Fatalf("columnas: %+v", v.Columnas)
	}
	// Sin vistas en la importación, lista vacía.
	if x := VistasDeBase(Importacion{}); len(x) != 0 {
		t.Fatalf("vacía: %+v", x)
	}
}
