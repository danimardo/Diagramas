package editing

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

func codigoDe(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return ""
}

// RF-055i · Renombrar una columna usada en expresiones avisa de ellas, exige
// confirmación y no las reescribe.
func TestRenombrarColumnaAvisaDeLasExpresiones(t *testing.T) {
	ea := func(origen, expresion string) ExpresionAfectada {
		return ExpresionAfectada{Origen: origen, Expresion: expresion}
	}
	for _, c := range []struct {
		nombre, fuente, quiere string
		id                     diagrams.ID
		expresiones            []ExpresionAfectada
	}{
		{"check y default de columna",
			"Table a {\n  edad int [check: `edad > 0`]\n  alta int [default: `edad + 1`]\n}\n",
			"Table a {\n  anos int [check: `edad > 0`]\n  alta int [default: `edad + 1`]\n}\n",
			idCol("a", "edad"), []ExpresionAfectada{ea("a", "edad > 0"), ea("a", "edad + 1")}},
		{"bloque checks e índice de expresión, con mención que sí cambia",
			"Table a {\n  edad int\n  checks {\n    `EDAD < 200` [name: 'edad']\n  }\n  indexes {\n    edad\n    `abs(\"edad\")`\n  }\n}\n",
			"Table a {\n  anos int\n  checks {\n    `EDAD < 200` [name: 'edad']\n  }\n  indexes {\n    anos\n    `abs(\"edad\")`\n  }\n}\n",
			idCol("a", "edad"), []ExpresionAfectada{ea("a", "EDAD < 200"), ea("a", `abs("edad")`)}},
		{"definida y usada en un parcial",
			"TablePartial p {\n  edad int [check: `edad > 0`]\n}\nTable a {\n  ~p\n}\n",
			"TablePartial p {\n  anos int [check: `edad > 0`]\n}\nTable a {\n  ~p\n}\n",
			idCol("a", "edad"), []ExpresionAfectada{ea("~p", "edad > 0")}},
		{"parcial que usa una columna de la tabla",
			"TablePartial p {\n  x int [check: `x < edad`]\n}\nTable a {\n  edad int\n  ~p\n}\n",
			"TablePartial p {\n  x int [check: `x < edad`]\n}\nTable a {\n  anos int\n  ~p\n}\n",
			idCol("a", "edad"), []ExpresionAfectada{ea("~p", "x < edad")}},
		{"calificada desde otra tabla y por la propia",
			"Table s.a as al {\n  edad int [check: `a.edad > 0`]\n}\nTable b {\n  x int [check: `x in (select al.edad from al)`]\n  y int [check: `y > s.a.edad`]\n}\n",
			"Table s.a as al {\n  anos int [check: `a.edad > 0`]\n}\nTable b {\n  x int [check: `x in (select al.edad from al)`]\n  y int [check: `y > s.a.edad`]\n}\n",
			"columna:s.a.edad", []ExpresionAfectada{ea("s.a", "a.edad > 0"), ea("b", "x in (select al.edad from al)"), ea("b", "y > s.a.edad")}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s, a, p, err := proponerDBML(t, c.fuente, "renombrar-columna", c.id, map[string]string{"nombre": "anos"})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(p.ExpresionesAfectadas, c.expresiones) || !p.RequiereRevision {
				t.Fatalf("expresiones %+v, revisión %v", p.ExpresionesAfectadas, p.RequiereRevision)
			}
			// Sin confirmar no se aplica nada y la propuesta se conserva.
			if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); codigoDe(err) != CodigoConfirmacionFaltan {
				t.Fatalf("sin confirmar: %v", err)
			}
			if got, _ := a.texto("d"); got != c.fuente {
				t.Fatalf("cambió sin confirmar:\n%s", got)
			}
			if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{ConfirmaAfectadas: true}); err != nil {
				t.Fatal(err)
			}
			if got, _ := a.texto("d"); got != c.quiere {
				t.Errorf("\n%s\nse esperaba\n%s", got, c.quiere)
			}
		})
	}
}

// Lo que se parece al nombre pero no es la columna no provoca el aviso.
func TestRenombrarColumnaSinFalsosPositivosEnExpresiones(t *testing.T) {
	for nombre, expresion := range map[string]string{
		"subcadena":            "edad_min > 0 and miedad > 0",
		"cadena SQL":           "x <> 'edad' and x <> 'la ''edad'' y'",
		"comentario SQL":       "x > 0 /* edad */",
		"función":              "edad (x) > 0",
		"conversión de tipo":   "x::edad is not null and cast(x as edad) is not null",
		"literal con tipo":     "x > edad '2020-01-01'",
		"otra tabla":           "b.edad > 0",
		"comillas y mayúscula": `"Edad" > 0`,
	} {
		t.Run(nombre, func(t *testing.T) {
			fuente := "Table a {\n  edad int\n  x int [check: `" + expresion + "`, note: '`edad`'] // `edad`\n}\nTable b {\n  edad int [check: `edad > 0`]\n}\n"
			_, _, p, err := proponerDBML(t, fuente, "renombrar-columna", idCol("a", "edad"), map[string]string{"nombre": "anos"})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.ExpresionesAfectadas) != 0 || p.RequiereRevision {
				t.Errorf("aviso indebido: %+v", p.ExpresionesAfectadas)
			}
		})
	}
}

// Con errores en otra parte de la fuente el aviso se mantiene; las demás
// operaciones sobre la columna no lo provocan.
func TestExpresionesAfectadasEnFuenteConErroresYOtrasOperaciones(t *testing.T) {
	const tabla = "Table a {\n  edad int [check: `edad > 0`]\n}\n"
	_, _, p, err := proponerDBML(t, tabla+"Table rota {\n  x int [\n}\n", "renombrar-columna", idCol("a", "edad"), map[string]string{"nombre": "anos"})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.ExpresionesAfectadas) != 1 || !p.RequiereRevision {
		t.Errorf("sin aviso con errores: %+v", p)
	}
	_, _, p, err = proponerDBML(t, strings.Clone(tabla), "cambiar-tipo", idCol("a", "edad"), map[string]string{"tipo": "bigint"})
	if err != nil || len(p.ExpresionesAfectadas) != 0 {
		t.Errorf("retipar: %v %+v", err, p.ExpresionesAfectadas)
	}
}
