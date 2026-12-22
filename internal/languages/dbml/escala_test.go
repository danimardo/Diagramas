package dbml

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Los índices de motores/js/entradas/indices-dbml.js sustituyen comprobaciones
// lineales de @dbml/core: los rechazos deben ser los mismos.
func TestDuplicadosDBML(t *testing.T) {
	const tablas = "Table a {\n id int [pk]\n b_id int\n}\nTable b {\n id int [pk]\n x int\n}\n"
	for _, c := range []struct {
		nombre, extra string
		error         bool
	}{
		{"referencia repetida", "Ref: a.b_id > b.id\nRef: a.b_id > b.id\n", true},
		{"referencia repetida al revés", "Ref: a.b_id > b.id\nRef: b.id < a.b_id\n", true},
		{"compuesta en otro orden", "Ref: a.(id, b_id) > b.(id, x)\nRef: a.(b_id, id) > b.(x, id)\n", true},
		{"otra columna", "Ref: a.b_id > b.id\nRef: a.b_id > b.x\n", false},
		{"tabla repetida", "Table a {\n id int\n}\n", true},
		{"misma tabla en otro esquema", "Table otro.a {\n id int\n}\nRef: otro.a.id > a.id\n", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			r := renderizar(t, tablas+c.extra, "")
			if got := r.Escena == nil; got != c.error {
				t.Fatalf("error=%v, se esperaba %v: %+v", got, c.error, r.Diagnosticos)
			}
			for _, d := range r.Diagnosticos {
				t.Logf("%s %+v %v", d.Codigo, d.Rango, d.Parametros)
			}
		})
	}
}

// CA-072: el modelo de estrés cabe con margen en el plazo del motor (30 s).
// Con las comprobaciones cuadráticas tardaba más de 50 s en un equipo cargado.
func TestModeloDeEstres(t *testing.T) {
	if testing.Short() {
		t.Skip("modelo grande")
	}
	const n = 5000
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "Table t%04d {\n  id integer [pk]\n}\n", i)
	}
	for k := 1; k <= 3; k++ {
		for i := range n {
			fmt.Fprintf(&b, "Ref: t%04d.id > t%04d.id\n", i, (i+k)%n)
		}
	}
	ini := time.Now()
	r := renderizar(t, b.String(), "")
	if r.Escena == nil || len(r.Escena.Relaciones) != 3*n {
		t.Fatalf("sin escena completa: %+v", r.Diagnosticos)
	}
	t.Logf("%v", time.Since(ini))
}
