package editing

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
)

const (
	rnVentas = `// Clientes de la tienda: clientes
Table clientes {
  id int [pk]
  nombre varchar [note: 'nombre de clientes']
}
Table pedidos {
  id int [pk]
  cliente_id int [ref: > clientes.id]
}
Table archivo.clientes {
  id int [pk]
}
Ref: pedidos.id > archivo.clientes.id
`
	rnFacturas = `Table clientes {
  id int [pk]
}
Table facturas {
  id int [pk]
  c int
}
Ref: facturas.c > clientes.id // clientes
`
	rnSecuencia = "participant clientes\n"
	rnColumna   = "Table x {\n  clientes int\n}\n"
)

func (a *almacenPrueba) DocumentosDelProyecto(string) ([]string, []NoLeido, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for id := range a.docs {
		out = append(out, id)
	}
	slices.Sort(out)
	return out, nil, nil
}

func proyectoRenombrado(t *testing.T) (*Servicio, *almacenPrueba) {
	t.Helper()
	return servicioReal(t,
		Documento{ID: "1-ventas", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: rnVentas},
		Documento{ID: "2-facturas", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: rnFacturas},
		Documento{ID: "3-secuencia", Lenguaje: diagrams.LenguajeSecuencias, Revision: 1, Texto: rnSecuencia},
		Documento{ID: "4-columna", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: rnColumna},
	)
}

func clases(p Propuesta, doc string) map[ClaseOcurrencia]int {
	out := map[ClaseOcurrencia]int{}
	for _, o := range p.Ocurrencias {
		if o.DocumentoID == doc {
			out[o.Clase]++
		}
	}
	return out
}

// T009 · RF-049: las ocurrencias se clasifican como inequívocas, ambiguas o
// texto libre; solo las inequívocas se marcan por defecto y las ambiguas
// llevan motivo.
func TestRenombradoClasificaOcurrencias(t *testing.T) {
	s, _ := proyectoRenombrado(t)
	p, err := s.Renombrar(t.Context(), "1-ventas", dbml.IDTabla("public", "clientes"), "compradores", true)
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]map[ClaseOcurrencia]int{
		"1-ventas":    {Inequivoca: 2, Ambigua: 2, TextoLibre: 2},
		"2-facturas":  {Inequivoca: 2, TextoLibre: 1},
		"3-secuencia": {Ambigua: 1},
		"4-columna":   {Ambigua: 1},
	}
	for doc, want := range casos {
		got := clases(p, doc)
		if len(got) != len(want) {
			t.Errorf("%s: %v; se esperaba %v", doc, got, want)
			continue
		}
		for c, n := range want {
			if got[c] != n {
				t.Errorf("%s %s: %d; se esperaban %d", doc, c, got[c], n)
			}
		}
	}
	for _, o := range p.Ocurrencias {
		switch {
		case o.Seleccionada != (o.Clase == Inequivoca):
			t.Errorf("solo las inequívocas se marcan por defecto: %+v", o)
		case o.Clase == Ambigua && o.Motivo == "":
			t.Errorf("una ambigua necesita motivo: %+v", o)
		case o.Contexto == "":
			t.Errorf("sin contexto: %+v", o)
		}
	}
	if !p.RequiereRevision {
		t.Fatal("un renombrado con varios documentos pasa por UI-SCR-008")
	}
}

// T009 · Aplicar lo marcado cambia solo las inequívocas: comentarios,
// cadenas y homónimos no cambian, y todo es un único grupo de deshacer.
func TestRenombradoConservaComentariosYHomonimos(t *testing.T) {
	s, a := proyectoRenombrado(t)
	p, err := s.Renombrar(t.Context(), "1-ventas", dbml.IDTabla("public", "clientes"), "compradores", true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Aplicar(t.Context(), p.ID, Seleccion{})
	if err != nil {
		t.Fatal(err)
	}
	ventas, _ := a.texto("1-ventas")
	want := strings.Replace(strings.Replace(rnVentas, "Table clientes {", "Table compradores {", 1), "[ref: > clientes.id]", "[ref: > compradores.id]", 1)
	if ventas != want {
		t.Fatalf("ventas:\n%s", ventas)
	}
	facturas, _ := a.texto("2-facturas")
	want = strings.Replace(strings.Replace(rnFacturas, "Table clientes {", "Table compradores {", 1), "> clientes.id // clientes", "> compradores.id // clientes", 1)
	if facturas != want {
		t.Fatalf("facturas:\n%s", facturas)
	}
	for _, id := range []string{"3-secuencia", "4-columna"} {
		if d, _ := a.Leer(id); d.Revision != 1 {
			t.Fatalf("%s no debe cambiar", id)
		}
	}
	if len(a.deshacer) != 1 || !strings.HasSuffix(a.deshacer[0], "|refactor|2") || r.OperacionID != p.ID {
		t.Fatalf("un único grupo de deshacer con los dos documentos: %v %+v", a.deshacer, r)
	}
	for _, x := range []string{ventas, facturas} {
		if escenaDe(t, diagrams.LenguajeDBML, x) == nil {
			t.Fatal("el resultado debe compilar: ninguna referencia rota")
		}
	}
}

// T009 · Fallos: las ambiguas no se pueden seleccionar, un nombre duplicado
// se rechaza, un elemento que no es una tabla no se renombra y una selección
// que deja referencias rotas no se aplica.
func TestRenombradoFallos(t *testing.T) {
	s, a := proyectoRenombrado(t)
	_, err := s.Renombrar(t.Context(), "1-ventas", dbml.IDTabla("public", "clientes"), "facturas", true)
	esCodigo(t, err, CodigoNombreDuplicado)
	_, err = s.Renombrar(t.Context(), "1-ventas", dbml.IDColumna("public", "clientes", "id"), "x", false)
	esCodigo(t, err, CodigoNoAdmitida)
	_, err = s.Renombrar(t.Context(), "3-secuencia", "participante:clientes", "x", false)
	esCodigo(t, err, CodigoNoAdmitida)
	p, err := s.Renombrar(t.Context(), "1-ventas", dbml.IDTabla("public", "clientes"), "compradores", true)
	if err != nil {
		t.Fatal(err)
	}
	ambigua := slices.IndexFunc(p.Ocurrencias, func(o Ocurrencia) bool { return o.Clase == Ambigua })
	_, err = s.Aplicar(t.Context(), p.ID, Seleccion{Ocurrencias: []int{ambigua}})
	esCodigo(t, err, CodigoNoValida)
	// Solo la definición, sin su referencia: rompería la fuente.
	p, err = s.Renombrar(t.Context(), "1-ventas", dbml.IDTabla("public", "clientes"), "compradores", false)
	if err != nil {
		t.Fatal(err)
	}
	def := slices.IndexFunc(p.Ocurrencias, func(o Ocurrencia) bool { return o.Clase == Inequivoca })
	r, err := s.Aplicar(t.Context(), p.ID, Seleccion{Ocurrencias: []int{def}})
	esCodigo(t, err, CodigoVerificacionFalla)
	if texto, _ := a.texto("1-ventas"); texto != rnVentas || len(r.Revisiones) != 0 {
		t.Fatal("una selección que rompe la fuente no se aplica")
	}
	// Recuperación: con el ámbito del documento se renombra solo en él.
	p, err = s.Renombrar(t.Context(), "1-ventas", dbml.IDTabla("public", "clientes"), "compradores", false)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(p.Ocurrencias, func(o Ocurrencia) bool { return o.DocumentoID != "1-ventas" }) {
		t.Fatal("ámbito documento: solo ocurrencias del documento")
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
		t.Fatal(err)
	}
	if f, _ := a.texto("2-facturas"); f != rnFacturas {
		t.Fatal("ámbito documento: los demás no cambian")
	}
}
