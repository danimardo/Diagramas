package reverse

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"testing"
)

// 014 T009 (RF-061a, RF-061b, D-014-2): agrupación determinista y vistas.

func tabla(esquema, nombre string, refs ...string) Objeto {
	o := Objeto{Categoria: CategoriaTabla, Esquema: esquema, Nombre: nombre, Columnas: []Columna{{Nombre: "id", Tipo: "int"}}, Clave: []string{"id"}}
	for _, r := range refs {
		o.Foraneas = append(o.Foraneas, Foranea{Columnas: []string{"id"}, EsquemaReferido: esquema, TablaReferida: r, Referidas: []string{"id"}})
	}
	o.ID = IDObjeto(CategoriaTabla, esquema, nombre)
	return o
}

func importacionDe(objs ...Objeto) Importacion {
	f := Fuente{Motor: "postgres", Objetos: objs}
	f.Normalizar()
	return Importacion{Objetos: f.Objetos}
}

func TestAgruparComponentesConexosYNombreDelGrupo(t *testing.T) {
	imp := importacionDe(
		tabla("ventas", "cliente"), tabla("ventas", "pedido", "cliente"), tabla("ventas", "linea", "pedido"), tabla("ventas", "nota", "pedido"),
		tabla("rrhh", "empleado"), tabla("rrhh", "puesto", "empleado"),
		tabla("suelta", "a"), tabla("suelta", "b"),
	)
	gs := Agrupar(imp)
	if len(gs) != 3 {
		t.Fatalf("grupos: %+v", gs)
	}
	por := map[string]Grupo{}
	for _, g := range gs {
		por[g.Nombre] = g
	}
	// «pedido» tiene 3 relaciones (con cliente, linea y nota): da nombre al grupo.
	if g, ok := por["ventas.pedido"]; !ok || len(g.Objetos) != 4 {
		t.Fatalf("grupo de ventas: %+v", gs)
	}
	// Empate de relaciones: gana el identificador menor.
	if _, ok := por["rrhh.empleado"]; !ok {
		t.Fatalf("grupo de rrhh: %+v", gs)
	}
	// Las tablas sin relaciones forman un único grupo aparte.
	var sin *Grupo
	for i := range gs {
		if gs[i].SinRelaciones {
			sin = &gs[i]
		}
	}
	if sin == nil || len(sin.Objetos) != 2 {
		t.Fatalf("sin relaciones: %+v", gs)
	}
}

func anillo(esquema string, desde, n int) []Objeto {
	var r []Objeto
	for i := range n {
		var refs []string
		for k := 1; k <= 4; k++ {
			refs = append(refs, fmt.Sprintf("t%03d", desde+(i+k)%n))
		}
		r = append(r, tabla(esquema, fmt.Sprintf("t%03d", desde+i), refs...))
	}
	return r
}

func TestAgruparPorEncimaDe50TablasEsDeterminista(t *testing.T) {
	objs := append(anillo("a", 0, 30), anillo("b", 100, 30)...)
	// Un único puente entre los dos grupos densos.
	objs[0].Foraneas = append(objs[0].Foraneas, Foranea{Columnas: []string{"id"}, EsquemaReferido: "b", TablaReferida: "t100", Referidas: []string{"id"}})
	base := Agrupar(importacionDe(objs...))
	if len(base) < 2 {
		t.Fatalf("un componente de 60 tablas debe dividirse: %d grupos", len(base))
	}
	total := 0
	vistos := map[string]bool{}
	for _, g := range base {
		total += len(g.Objetos)
		for _, id := range g.Objetos {
			if vistos[id] {
				t.Fatalf("%s en dos grupos", id)
			}
			vistos[id] = true
		}
	}
	if total != 60 {
		t.Fatalf("%d tablas agrupadas", total)
	}
	r := rand.New(rand.NewSource(7))
	for range 5 {
		mezcla := slices.Clone(objs)
		r.Shuffle(len(mezcla), func(i, j int) { mezcla[i], mezcla[j] = mezcla[j], mezcla[i] })
		otra := Agrupar(Importacion{Objetos: mezcla})
		if fmt.Sprint(otra) != fmt.Sprint(base) {
			t.Fatalf("la agrupación depende del orden de entrada:\n%v\n%v", base, otra)
		}
	}
}

func TestVistasGeneralYPorEsquemaSinDuplicarEntidades(t *testing.T) {
	vista := Objeto{Categoria: CategoriaVista, Esquema: "ventas", Nombre: "v"}
	imp := importacionDe(tabla("ventas", "cliente"), tabla("ventas", "pedido", "cliente"), tabla("rrhh", "cliente"), vista)
	vs := Vistas(imp)
	porTipo := map[TipoVistaGenerada][]VistaGenerada{}
	for _, v := range vs {
		porTipo[v.Tipo] = append(porTipo[v.Tipo], v)
	}
	if len(porTipo[VistaGeneral]) != 1 || len(porTipo[VistaGeneral][0].Objetos) != 4 {
		t.Fatalf("vista general: %+v", vs)
	}
	if len(porTipo[VistaEsquema]) != 2 {
		t.Fatalf("vistas por esquema: %+v", vs)
	}
	// Las homónimas siguen siendo distintas y cada entidad aparece una vez por vista.
	vistos := map[string]int{}
	for _, v := range porTipo[VistaEsquema] {
		for _, id := range v.Objetos {
			vistos[id]++
		}
	}
	if len(vistos) != 4 || slices.ContainsFunc(slices.Collect(maps.Values(vistos)), func(n int) bool { return n != 1 }) {
		t.Fatalf("las vistas por esquema deben repartir las entidades: %v", vistos)
	}
	if !slices.Equal(slices.Sorted(maps.Keys(vistos)), porTipo[VistaGeneral][0].Objetos) {
		t.Fatalf("la vista general es la unión de las de esquema")
	}
	if len(porTipo[VistaGrupo]) != 2 { // un grupo con relaciones y otro de homónima sin relaciones
		t.Fatalf("vistas por grupo: %+v", porTipo[VistaGrupo])
	}
}
