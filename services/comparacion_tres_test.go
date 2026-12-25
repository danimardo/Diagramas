package services

import (
	"strings"
	"testing"
)

func consecuencia(c ComparacionDTO, objeto string) string {
	var r []string
	for _, x := range c.ResumenMigracion {
		if strings.Contains(x.Objeto, objeto) {
			r = append(r, x.Consecuencia+":"+x.Motivo)
		}
	}
	return strings.Join(r, " ")
}

func (x *tresBandas) preparar(t *testing.T, id string) MigracionDTO {
	t.Helper()
	m, err := x.mig.Preparar(PrepararDTO{ProyectoID: x.proyecto, ComparacionID: id, Motor: "postgres", Version: "16"})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func ops(m MigracionDTO) string {
	var r []string
	for _, o := range m.Operaciones {
		r = append(r, o.Tipo+" "+o.Objeto+" "+o.Estado)
	}
	return strings.Join(r, "\n")
}

// CA-060a: el cambio local genera operación, el remoto solo actualiza el
// modelo y el conflicto pendiente queda fuera.
func TestTresBandasMigraSoloLoLocalYLoResuelto(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `"character varying(80)"`, `"character varying(150)"`)
	x.editar(t, `Ref fk_clientes_pais:`, "Table aviso {\n  id integer [pk]\n}\nRef fk_clientes_pais:")
	x.cambiar = func(m map[string]any) {
		columnaCatalogo(m, "clientes", "nombre")["tipo"] = "character varying(200)"
		columnaCatalogo(m, "lineas", "cantidad")["tipo"] = "bigint"
	}
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if got := consecuencia(r, "aviso"); got != "operacion:" {
		t.Fatalf("local: %q", got)
	}
	if got := consecuencia(r, "cantidad"); got != "solo-modelo:" {
		t.Fatalf("remoto: %q", got)
	}
	if got := consecuencia(r, "clientes.nombre"); got != "pendiente:" {
		t.Fatalf("pendiente: %q", got)
	}
	m := x.preparar(t, r.ID)
	if s := ops(m); !strings.Contains(s, "crear-tabla") || strings.Contains(s, "clientes.nombre") || strings.Contains(s, "cantidad") {
		t.Fatalf("operaciones:\n%s", s)
	}
	for _, o := range m.Operaciones {
		if o.Tipo == "crear-tabla" && o.Estado != "incluida" {
			t.Fatalf("estado: %+v", o)
		}
	}

	// Resolver como local genera el cambio desde el valor de la base de datos.
	r, err = x.cmp.Resolver(ResolverConflictosDTO{ComparacionID: r.ID, Conflictos: []string{r.Conflictos[0].ID}, Resolucion: "local"})
	if err != nil {
		t.Fatal(err)
	}
	if got := consecuencia(r, "clientes.nombre"); got != "operacion:" {
		t.Fatalf("local resuelto: %q", got)
	}
	m = x.preparar(t, r.ID)
	if s := ops(m); !strings.Contains(s, "cambiar-tipo ventas.clientes.nombre") {
		t.Fatalf("operaciones:\n%s", s)
	}

	// Como base de datos no hay operación.
	r, _ = x.cmp.Resolver(ResolverConflictosDTO{ComparacionID: r.ID, Conflictos: []string{r.Conflictos[0].ID}, Resolucion: "remoto"})
	if got := consecuencia(r, "clientes.nombre"); got != "solo-modelo:" {
		t.Fatalf("remoto resuelto: %q", got)
	}
	if s := ops(x.preparar(t, r.ID)); strings.Contains(s, "clientes.nombre") {
		t.Fatalf("operaciones:\n%s", s)
	}
}

// El valor manual genera la operación con ese valor; lo que no es un tipo se
// rechaza sin llegar al SQL.
func TestTresBandasValorManual(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `"character varying(80)"`, `"character varying(150)"`)
	x.cambiar = func(m map[string]any) { columnaCatalogo(m, "clientes", "nombre")["tipo"] = "character varying(200)" }
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	resolver := func(v string) ComparacionDTO {
		c, errR := x.cmp.Resolver(ResolverConflictosDTO{ComparacionID: r.ID, Conflictos: []string{r.Conflictos[0].ID}, Resolucion: "manual", Manual: v})
		if errR != nil {
			t.Fatal(errR)
		}
		return c
	}
	c := resolver("text; DROP TABLE x")
	if got := consecuencia(c, "nombre"); got != "sin-operacion:manual-no-aplicable" {
		t.Fatalf("hostil: %q", got)
	}
	if s := ops(x.preparar(t, r.ID)); s != "" {
		t.Fatalf("operaciones:\n%s", s)
	}
	c = resolver("character varying(300)")
	if got := consecuencia(c, "nombre"); got != "operacion:" {
		t.Fatalf("manual: %q", got)
	}
	m := x.preparar(t, r.ID)
	g, err := x.mig.Generar(GenerarDTO{ProyectoID: x.proyecto, MigracionID: m.ID})
	if err != nil {
		t.Fatal(err)
	}
	var sql strings.Builder
	for _, a := range g.Archivos {
		if a.Tipo == "principal" {
			sql.WriteString(a.Contenido)
		}
	}
	if !strings.Contains(sql.String(), "character varying(300)") {
		t.Fatalf("sql: %s\n%s", sql.String(), ops(m))
	}
}

// Quitar del modelo un índice que venía de la importación no produce ninguna
// operación (RF-062h) y lo destructivo sigue excluido.
func TestTresBandasNoDeduceOperacionesDeLoNoExpresado(t *testing.T) {
	x := nuevoTresBandas(t)
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if m := x.preparar(t, r.ID); len(m.Operaciones) != 0 {
		t.Fatalf("sin cambios: %s", ops(m))
	}
	x.editar(t, `Ref fk_clientes_pais: "ventas"."clientes"."pais" > "maestros"."paises"."codigo" [delete: set null]`, "")
	if r, err = x.pedir("c1"); err != nil {
		t.Fatal(err)
	}
	m := x.preparar(t, r.ID)
	if len(m.Operaciones) != 1 || !strings.HasPrefix(m.Operaciones[0].Tipo, "borrar-") {
		t.Fatalf("operaciones:\n%s", ops(m))
	}
}

// Cambiar el motor de destino reconstruye desde las tres versiones, no desde
// la comparación de dos lados.
func TestTresBandasCambiarMotorConservaLasResoluciones(t *testing.T) {
	x := nuevoTresBandas(t)
	x.cambiar = func(m map[string]any) { columnaCatalogo(m, "lineas", "cantidad")["tipo"] = "bigint" }
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	m := x.preparar(t, r.ID)
	v := "mysql"
	m, err = x.mig.Configurar(ConfigurarDTO{ProyectoID: x.proyecto, MigracionID: m.ID, Motor: &v})
	if err != nil || len(m.Operaciones) != 0 {
		t.Fatalf("operaciones: %s, %v", ops(m), err)
	}
}
