package compare

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/migrations"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

func el(id, tipo, padre, nombre string, p ...string) diff.Elemento {
	m := map[string]string{}
	for i := 0; i+1 < len(p); i += 2 {
		m[p[i]] = p[i+1]
	}
	return diff.Elemento{ID: id, Tipo: tipo, Padre: padre, Esquema: "s", Nombre: nombre, Propiedades: m}
}

func snap(tipoA, tipoB string, extra ...diff.Elemento) diff.Instantanea {
	e := []diff.Elemento{
		el("t1", "tabla", "", "t1"),
		el("t1.a", "columna", "t1", "a", "tipo", tipoA, "nula", "true"),
		el("t1.b", "columna", "t1", "b", "tipo", tipoB, "nula", "true"),
	}
	return diff.Instantanea{Elementos: append(e, extra...)}
}

func TestTresBandasClasificaCambios(t *testing.T) {
	base := snap("int", "int")
	local := snap("bigint", "int")  // solo cambia a en local
	remoto := snap("int", "bigint") // solo cambia b en remoto
	c := TresBandas(base, local, remoto, diff.Cobertura{})
	if len(c.Conflictos) != 0 || len(c.Cambios) != 2 {
		t.Fatalf("comparación = %+v", c)
	}
	origenes := map[string]string{}
	for _, x := range c.Cambios {
		origenes[x.Diferencia.Objeto] = x.Origen
	}
	if origenes["t1.a"] != OrigenLocal || origenes["t1.b"] != OrigenRemoto {
		t.Fatalf("orígenes = %v", origenes)
	}
}

func TestTresBandasMismoCambioNoEsConflicto(t *testing.T) {
	c := TresBandas(snap("int", "int"), snap("bigint", "int"), snap("bigint", "int"), diff.Cobertura{})
	if len(c.Conflictos) != 0 || len(c.Cambios) != 1 || c.Cambios[0].Origen != OrigenAmbos {
		t.Fatalf("las dos partes cambiaron igual: %+v", c)
	}
}

func TestTresBandasConflictoYResolucion(t *testing.T) {
	c := TresBandas(snap("int", "int"), snap("bigint", "int"), snap("smallint", "bigint"), diff.Cobertura{})
	if len(c.Conflictos) != 1 || c.Conflictos[0].Base != "int" || c.Conflictos[0].Local != "bigint" || c.Conflictos[0].Remoto != "smallint" || c.Conflictos[0].Resolucion != Pendiente {
		t.Fatalf("conflictos = %+v", c.Conflictos)
	}
	// Los compatibles se aplican aunque queden conflictos pendientes.
	compat, resueltos := c.Aplicables()
	if len(compat) != 1 || compat[0].Diferencia.Objeto != "t1.b" || len(resueltos) != 0 {
		t.Fatalf("aplicables = %+v, %+v", compat, resueltos)
	}
	id := c.Conflictos[0].ID
	if err := c.Resolver([]string{id}, ResolucionManual, ""); err == nil {
		t.Fatal("un valor manual no puede estar vacío")
	}
	if err := c.Resolver([]string{"inventado"}, Local, ""); err == nil {
		t.Fatal("un conflicto desconocido debe rechazarse")
	}
	if err := c.Resolver([]string{id}, Local, ""); err != nil {
		t.Fatal(err)
	}
	if _, res := c.Aplicables(); len(res) != 1 || c.Valor(res[0]) != "bigint" {
		t.Fatalf("resueltos = %+v", res)
	}
	_ = c.Resolver([]string{id}, ResolucionManual, "varchar(5)")
	if _, res := c.Aplicables(); c.Valor(res[0]) != "varchar(5)" {
		t.Fatal("el valor manual manda")
	}
	_ = c.Resolver([]string{id}, Pendiente, "")
	if _, res := c.Aplicables(); len(res) != 0 {
		t.Fatal("pendiente no se aplica")
	}
}

func TestTresBandasSeleccionMultiple(t *testing.T) {
	c := TresBandas(snap("int", "int"), snap("bigint", "smallint"), snap("smallint", "bigint"), diff.Cobertura{})
	if len(c.Conflictos) != 2 {
		t.Fatalf("conflictos = %d", len(c.Conflictos))
	}
	ids := []string{c.Conflictos[0].ID, c.Conflictos[1].ID}
	if err := c.Resolver(ids, Remoto, ""); err != nil {
		t.Fatal(err)
	}
	if _, res := c.Aplicables(); len(res) != 2 {
		t.Fatalf("resueltos = %d", len(res))
	}
}

func TestTresBandasBajaFrenteACambioEsConflicto(t *testing.T) {
	local := diff.Instantanea{Elementos: slices.Clone(snap("int", "int").Elementos[:2])} // sin b
	c := TresBandas(snap("int", "int"), local, snap("int", "bigint"), diff.Cobertura{})
	if len(c.Conflictos) != 1 || c.Conflictos[0].Objeto != "t1.b" {
		t.Fatalf("conflictos = %+v", c.Conflictos)
	}
}

func TestEntreMotoresClasificaTipos(t *testing.T) {
	tb, err := migrations.CargarTablas()
	if err != nil {
		t.Fatal(err)
	}
	a := snap("bigint", "datetimeoffset(7)", el("t1.c", "columna", "t1", "c", "tipo", "tinyint"), el("t2", "tabla", "", "t2"))
	b := snap("bigint", "timestamptz(6)", el("t1.c", "columna", "t1", "c", "tipo", "smallint"), el("t3", "tabla", "", "t3"))
	r := EntreMotores(a, b, sql.SQLServer, sql.PostgreSQL, tb)
	clase := map[string]Clase{}
	for _, p := range r.Tipos {
		clase[p.Columna] = p.Clase
	}
	if clase["a"] != ClaseEquivalente || clase["b"] != ClaseConPerdida || clase["c"] != ClaseSinVerificar {
		t.Fatalf("clases = %v", clase)
	}
	if !slices.Equal(r.SoloOrigen, []string{"t2"}) || !slices.Equal(r.SoloDestino, []string{"t3"}) {
		t.Fatalf("sin correspondencia: %+v %+v", r.SoloOrigen, r.SoloDestino)
	}
}

func TestVistasSoloEstructura(t *testing.T) {
	a := snap("int", "int")
	b := snap("int", "int")
	for i := range b.Elementos {
		b.Elementos[i].Propiedades["color"] = "#fff"
		b.Elementos[i].Propiedades["comentario"] = "nuevo"
		b.Elementos[i].Propiedades["x"] = "10"
	}
	b.Elementos = append(b.Elementos, el("t1.c", "columna", "t1", "c", "tipo", "int", "nula", "false"))
	r := Vistas(a, b)
	if len(r.Diferencias) != 1 || r.Diferencias[0].Tipo != diff.Alta || r.Diferencias[0].Objeto != "t1.c" {
		t.Fatalf("solo cuenta la estructura: %+v", r.Diferencias)
	}
	if r.Recuento[string(diff.Alta)] != 1 || r.Alcance == "" {
		t.Fatalf("recuento = %+v", r)
	}
	if !strings.Contains(r.Informe(), "t1.c") {
		t.Fatal("el informe usa el mismo alcance que la lista")
	}
}

func TestUmbralesDeConfianza(t *testing.T) {
	casos := []struct {
		c                float64
		estado           EstadoCorrespondencia
		marcada, propone bool
	}{
		{0.85, EstadoPropuesta, true, true},
		{0.8499, EstadoPropuesta, false, true},
		{0.60, EstadoPropuesta, false, true},
		{0.5999, EstadoPendiente, false, false},
		{1, EstadoPropuesta, true, true},
	}
	for _, c := range casos {
		p := Proponer(c.c)
		if p.Propuesta != c.propone || p.Marcada != c.marcada || (p.Propuesta && p.Estado != c.estado) {
			t.Errorf("Proponer(%v) = %+v", c.c, p)
		}
	}
	if Nivel(0.9) != "alta" || Nivel(0.7) != "media" || Nivel(0.3) != "baja" {
		t.Fatal("la confianza se muestra como texto")
	}
}

func TestConjuntoVinculadoConExcepcionYConflicto(t *testing.T) {
	ext := func(n, h string) Extremo { return Extremo{Nombre: n, Huella: h} }
	biblio := Conjunto{ID: "b1", Nombre: "Ventas", Ubicacion: UbicacionBiblioteca, Version: 1,
		Correspondencias: []Correspondencia{{Origen: ext("A", "h"), Destino: ext("B", "h"), Estado: EstadoConfirmada}}}
	proy := Vincular(biblio)
	if proy.Modo != ModoVinculo || proy.Ubicacion != UbicacionProyecto || len(proy.Correspondencias) != 1 {
		t.Fatalf("vínculo = %+v", proy)
	}
	// Excepción local: A→C sin romper el vínculo.
	proy.Excepcionar(Correspondencia{Origen: ext("A", "h"), Destino: ext("C", "h"), Estado: EstadoConfirmada})
	if e := proy.Efectivas(); len(e) != 1 || e[0].Destino.Nombre != "C" {
		t.Fatalf("efectivas = %+v", e)
	}
	if proy.Modo != ModoVinculo || biblio.Correspondencias[0].Destino.Nombre != "B" {
		t.Fatal("la excepción no cambia la biblioteca ni rompe el vínculo")
	}
	// La biblioteca no cambia: sin conflicto. Publicada la excepción, hay aviso.
	if cs := Diferencias(proy, biblio); len(cs) != 0 {
		t.Fatalf("sin cambios en la biblioteca: %+v", cs)
	}
	biblio2 := biblio
	biblio2.Version = 2
	biblio2.Correspondencias = []Correspondencia{{Origen: ext("A", "h"), Destino: ext("D", "h"), Estado: EstadoConfirmada}}
	cs := Diferencias(proy, biblio2)
	if len(cs) != 1 || !cs[0].Conflicto {
		t.Fatalf("biblioteca y proyecto modifican lo mismo de forma incompatible: %+v", cs)
	}
	if err := Aceptar(&proy, biblio2, nil); !validation.Es(err, CodigoConjuntoConflicto) {
		t.Fatalf("aceptar un conflicto sin decidir debe fallar: %v", err)
	}
	if err := Aceptar(&proy, biblio2, []string{"A"}); err != nil {
		t.Fatal(err)
	}
	if e := proy.Efectivas(); e[0].Destino.Nombre != "D" || len(proy.Excepciones) != 0 {
		t.Fatalf("elegir la biblioteca descarta la excepción: %+v", proy)
	}
}

func TestExportarImportarSinCredenciales(t *testing.T) {
	c := Conjunto{ID: "x", Nombre: "n", Ubicacion: UbicacionBiblioteca, Modo: ModoCopia, Version: 3,
		Correspondencias: []Correspondencia{{Origen: Extremo{"s.a", "h1"}, Destino: Extremo{"s.b", "h2"}, Estado: EstadoConfirmada, Confianza: 0.9}}}
	datos, err := Exportar(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, prohibido := range []string{"password", "contraseña", "cadena", "usuario", "servidor"} {
		if strings.Contains(strings.ToLower(string(datos)), prohibido) {
			t.Fatalf("el conjunto exportado no debe contener %q", prohibido)
		}
	}
	// Mismo nombre y huella: se reconoce. Mismo nombre y otra estructura: pendiente.
	actual := map[string][]string{"s.a": {"h1"}, "s.b": {"OTRA"}}
	r, err := Importar(datos, actual)
	if err != nil {
		t.Fatal(err)
	}
	if r.Correspondencias[0].Estado != EstadoPendiente {
		t.Fatalf("destino con otra estructura queda pendiente: %+v", r.Correspondencias[0])
	}
	actual["s.b"] = []string{"OTRA", "h2"}
	r, _ = Importar(datos, actual)
	if r.Correspondencias[0].Estado != EstadoConfirmada {
		t.Fatalf("extremos iguales se reconocen: %+v", r.Correspondencias[0])
	}
	if _, err = Importar([]byte(`{"id":"x","extra":1}`), actual); err == nil {
		t.Fatal("un campo desconocido debe rechazarse")
	}
}

// El identificador da nombre al archivo: uno manipulado no puede salir de la
// carpeta de conjuntos.
func TestImportarRechazaIdentificadoresPeligrosos(t *testing.T) {
	base := `"nombre":"n","ubicacion":"biblioteca","modo":"copia","version":1,"correspondencias":[]`
	for _, id := range []string{"", "../fuera", `..\\fuera`, "a/b", "C:x", "nul.txt", strings.Repeat("a", 81)} {
		if _, err := Importar([]byte(`{"id":"`+id+`",`+base+`}`), nil); !validation.Es(err, CodigoConjuntoNoVale) {
			t.Errorf("id %q: %v", id, err)
		}
	}
	if _, err := Importar([]byte(`{"id":"cj-1",`+base+`,"biblioteca":"../x"}`), nil); !validation.Es(err, CodigoConjuntoNoVale) {
		t.Errorf("biblioteca: %v", err)
	}
}

// Un conjunto vinculado se exporta con lo que vale en su proyecto.
func TestImportarCombinaLasExcepciones(t *testing.T) {
	k := func(d string) Correspondencia {
		return Correspondencia{Origen: Extremo{"s.a", "h"}, Destino: Extremo{d, "h"}, Confianza: 1, Estado: EstadoConfirmada}
	}
	datos, _ := Exportar(Conjunto{ID: "v-1", Nombre: "n", Modo: ModoVinculo, Biblioteca: "b-1", Correspondencias: []Correspondencia{k("s.b")}, Excepciones: []Correspondencia{k("s.c")}})
	c, err := Importar(datos, map[string][]string{"s.a": {"h"}, "s.b": {"h"}, "s.c": {"h"}})
	if err != nil || c.Biblioteca != "" || c.Modo != ModoCopia || len(c.Excepciones) != 0 || len(c.Efectivas()) != 1 || c.Efectivas()[0].Destino.Nombre != "s.c" {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestPendienteNoGeneraEliminacion(t *testing.T) {
	c := Conjunto{Correspondencias: []Correspondencia{{Origen: Extremo{"A", "h"}, Destino: Extremo{"B", "h"}, Estado: EstadoPendiente}}}
	if len(c.Efectivas()) != 0 {
		t.Fatal("una correspondencia pendiente no se aplica ni se trata como baja")
	}
}
