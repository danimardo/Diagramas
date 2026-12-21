package reverse

import (
	"os"
	"strings"
	"testing"

	"diagramas/internal/engines/js"
	"diagramas/internal/languages/dbml"
)

// 014 T005: el DBML emitido compila con el analizador de 006 y conserva los
// identificadores de las tablas y columnas (requiere `wails3 task motores:js`
// y Node; DIAGRAMAS_PRUEBAS_SIN_NODE=1 la salta, como en 006).
func TestDBMLEmitidoCompilaConElAnalizadorDe006(t *testing.T) {
	if os.Getenv("DIAGRAMAS_PRUEBAS_SIN_NODE") == "1" {
		t.Skip("saltada a propósito: DIAGRAMAS_PRUEBAS_SIN_NODE=1")
	}
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Skipf("node no disponible: %v", err)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	t.Cleanup(func() { _ = anf.Cerrar() })
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		t.Skipf("motor DBML no generado (wails3 task motores:js): %v", err)
	}
	imp := importar(t, fuente(t, "v1-completo.json"), Perfil{})
	texto := EmitirDBML(imp, nil)
	modelo, diags, err := an.Analizar(t.Context(), texto)
	if err != nil || modelo == nil {
		t.Fatalf("el DBML emitido no compila: %v %v\n%s", err, diags, texto)
	}
	tablas := map[string]int{}
	for _, tb := range modelo.Tablas {
		tablas[string(tb.ID)] = len(tb.Columnas)
	}
	n := 0
	for _, o := range imp.Objetos {
		if o.Categoria != CategoriaTabla {
			continue
		}
		n++
		if tablas[o.ID] != len(o.Columnas) {
			t.Errorf("%s: %d columnas en el modelo, %d importadas", o.ID, tablas[o.ID], len(o.Columnas))
		}
	}
	if len(modelo.Tablas) != n || n == 0 {
		t.Fatalf("tablas del modelo %d, importadas %d", len(modelo.Tablas), n)
	}
	if len(modelo.Relaciones) == 0 || strings.Contains(texto, "secreto-filtro") {
		t.Fatalf("relaciones %d o texto de filtro presente", len(modelo.Relaciones))
	}
}
