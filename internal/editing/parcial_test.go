package editing

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
)

func servicioReal(t *testing.T, docs ...Documento) (*Servicio, *almacenPrueba) {
	t.Helper()
	r := reales(t)
	a := nuevoAlmacen(docs...)
	n := 0
	return NuevoServicio(r, a, func() string { n++; return "p" + strconv.Itoa(n) }), a
}

// doscientasTablas genera 200 tablas y una relación inválida al final.
func doscientasTablas() string {
	var b strings.Builder
	b.WriteString("// 200 tablas y una relación inválida (CA-052)\n")
	for i := range 200 {
		fmt.Fprintf(&b, "Table t%03d {\n  id int [pk]\n  nombre varchar // nota %d\n}\n\n", i, i)
	}
	b.WriteString("Ref: t001.id > noexiste.id\n")
	return b.String()
}

// T008 · CA-052: con una relación inválida entre 200 tablas, se edita otra
// tabla sin reescribir el fragmento erróneo; lo que no es aislable se
// rechaza con su motivo.
func TestEdicionParcialConRelacionInvalida(t *testing.T) {
	texto := doscientasTablas()
	s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: texto})
	if escenaDe(t, diagrams.LenguajeDBML, texto) != nil {
		t.Fatal("la fuente de partida no debe compilar")
	}
	col := dbml.IDColumna("public", "t150", "nombre")
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "cambiar-tipo", DocumentoID: "d", Revision: 1, ElementoID: col, Parametros: map[string]string{"tipo": "text"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
		t.Fatal(err)
	}
	nuevo, _ := a.texto("d")
	esperado := strings.Replace(texto, "Table t150 {\n  id int [pk]\n  nombre varchar", "Table t150 {\n  id int [pk]\n  nombre text", 1)
	if nuevo != esperado {
		t.Fatal("solo debe cambiar el tipo de t150.nombre")
	}
	if !strings.HasSuffix(nuevo, "Ref: t001.id > noexiste.id\n") {
		t.Fatal("el fragmento erróneo no se reescribe")
	}
	// Renombrar una columna cuyo nombre aparece fuera de la tabla es ambiguo
	// con la fuente rota: podría haber referencias que no se pueden comprobar.
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar-columna", DocumentoID: "d", Revision: 2, ElementoID: col, Parametros: map[string]string{"nombre": "titulo"}})
	esCodigo(t, err, CodigoAmbigua)
	// Crear una tabla o una relación toca más que un fragmento aislable.
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "crear-tabla", DocumentoID: "d", Revision: 2, Parametros: map[string]string{"nombre": "nueva"}})
	esCodigo(t, err, CodigoNoAdmitida)
	// La tabla con la referencia errónea en su interior no es aislable.
	roto := "Table a {\n  id int [pk]\n  b_id int [ref: > b.id]\n}\nTable c {\n  id int [pk]\n}\n"
	s2, _ := servicioReal(t, Documento{ID: "r", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: roto})
	_, err = s2.Proponer(t.Context(), OperacionGrafica{Tipo: "cambiar-tipo", DocumentoID: "r", Revision: 1, ElementoID: dbml.IDColumna("public", "a", "id"), Parametros: map[string]string{"tipo": "bigint"}})
	esCodigo(t, err, CodigoNoAdmitida)
	if _, err = s2.Proponer(t.Context(), OperacionGrafica{Tipo: "cambiar-tipo", DocumentoID: "r", Revision: 1, ElementoID: dbml.IDColumna("public", "c", "id"), Parametros: map[string]string{"tipo": "bigint"}}); err != nil {
		t.Fatalf("la tabla sana sí se edita: %v", err)
	}
}

// T008 · CA-ACL-075: con un error y un cambio de nombre mientras se ve la
// escena anterior, editar el elemento obsoleto no sobrescribe la fuente; lo
// que se vincula sin ambigüedad sí se edita; al corregir vuelve la edición.
func TestEscenaObsoletaYRecuperacion(t *testing.T) {
	valido := "Table clientes {\n  id int [pk]\n  nombre varchar\n}\nTable pedidos {\n  id int [pk]\n  total int\n}\n"
	s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 5, Texto: valido})
	// En el código: se renombra clientes y se introduce un error.
	roto := strings.Replace(valido, "Table clientes", "Table compradores", 1) + "Ref: pedidos.total > nada.id\n"
	a.editar("d", roto) // revisión 6; la escena visible sigue siendo la 5
	_, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "cambiar-tipo", DocumentoID: "d", Revision: 5,
		ElementoID: dbml.IDColumna("public", "clientes", "nombre"), Parametros: map[string]string{"tipo": "text"}})
	esCodigo(t, err, CodigoEscenaObsoleta)
	if texto, _ := a.texto("d"); texto != roto {
		t.Fatal("editar el elemento obsoleto no debe tocar la fuente")
	}
	// pedidos existe en la revisión vigente y es aislable: se admite.
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "cambiar-tipo", DocumentoID: "d", Revision: 5,
		ElementoID: dbml.IDColumna("public", "pedidos", "id"), Parametros: map[string]string{"tipo": "bigint"}})
	if err != nil || p.Documentos[0].RevisionBase != 6 {
		t.Fatalf("operación vinculable: %+v %v", p, err)
	}
	s.Descartar(p.ID)
	// Mover en el lienzo no toca la fuente, pero con la escena obsoleta solo
	// se admite si el elemento sigue existiendo.
	_, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "mover", DocumentoID: "d", Revision: 5, ElementoID: dbml.IDTabla("public", "clientes")})
	esCodigo(t, err, CodigoEscenaObsoleta)
	// Se corrige el error: vuelve la edición gráfica con la revisión vigente.
	corregido := strings.Replace(roto, "Ref: pedidos.total > nada.id\n", "", 1)
	a.editar("d", corregido) // revisión 7
	p, err = s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar-columna", DocumentoID: "d", Revision: 7,
		ElementoID: dbml.IDColumna("public", "compradores", "nombre"), Parametros: map[string]string{"nombre": "razon_social"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
		t.Fatal(err)
	}
	if texto, _ := a.texto("d"); !strings.Contains(texto, "  razon_social varchar\n") {
		t.Fatalf("recuperación: %q", texto)
	}
}
