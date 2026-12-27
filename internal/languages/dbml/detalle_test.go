package dbml

import (
	"slices"
	"testing"

	"diagramas/internal/diagrams"
)

// 011 RF-042a: «solo títulos» sin columnas, «claves» solo PK y FK y
// «completo» con todas; las relaciones siguen unidas a elementos presentes.
func TestEscenaPorNivelDeDetalle(t *testing.T) {
	col := func(tabla, nombre string, pk bool) Columna {
		return Columna{ID: IDColumna("public", tabla, nombre), Nombre: nombre, PK: pk}
	}
	clientes := Tabla{ID: IDTabla("public", "clientes"), Esquema: "public", Nombre: "clientes",
		Columnas: []Columna{col("clientes", "id", true), col("clientes", "nombre", false)}}
	pedidos := Tabla{ID: IDTabla("public", "pedidos"), Esquema: "public", Nombre: "pedidos",
		Columnas: []Columna{col("pedidos", "id", true), col("pedidos", "cliente_id", false), col("pedidos", "total", false)}}
	m := &Modelo{Tablas: []Tabla{clientes, pedidos}, Relaciones: []Relacion{{ID: "relacion:r", Tipo: Fisica,
		Origen:  Extremo{Tabla: pedidos.ID, Columnas: []string{"cliente_id"}},
		Destino: Extremo{Tabla: clientes.ID, Columnas: []string{"id"}}}}}
	casos := map[string][]string{
		diagrams.DetalleResumen: nil,
		DetalleClaves:           {"cliente_id", "id", "id"},
		"":                      {"cliente_id", "id", "id", "nombre", "total"},
	}
	for detalle, esperadas := range casos {
		e := Escena(m, detalle)
		presentes := map[diagrams.ID]bool{}
		var columnas []string
		for _, x := range e.Elementos {
			presentes[x.ID] = true
			if x.Tipo == "columna" {
				columnas = append(columnas, x.Etiqueta)
			}
		}
		slices.Sort(columnas)
		if !slices.Equal(columnas, esperadas) {
			t.Errorf("%q: columnas %v, se esperaban %v", detalle, columnas, esperadas)
		}
		if len(e.Relaciones) != 1 || !presentes[e.Relaciones[0].Origen] || !presentes[e.Relaciones[0].Destino] {
			t.Errorf("%q: relaciones %+v", detalle, e.Relaciones)
		}
	}
}

// 006 RF-054g y RF-054d: la enumeración lleva color y sus valores se ven en
// todos los niveles salvo el esquemático; «compacto» no lleva tipos.
func TestEnumeracionYCompacto(t *testing.T) {
	m := &Modelo{
		Tablas: []Tabla{{ID: IDTabla("public", "t"), Esquema: "public", Nombre: "t",
			Columnas: []Columna{{ID: IDColumna("public", "t", "n"), Nombre: "n", Tipo: "int", Nulable: true, Unica: true}}}},
		Enumeraciones: []Enumeracion{{ID: "enum:public.e", Nombre: "e", Valores: []ValorEnum{{ID: "valor:public.e.a", Nombre: "a"}}}},
	}
	for _, detalle := range []string{"", DetalleCompacto, DetalleClaves, diagrams.DetalleResumen} {
		e := Escena(m, detalle)
		valores, columnas := 0, 0
		for _, x := range e.Elementos {
			switch x.Tipo {
			case "enumeracion":
				if x.Color != "cat-6" {
					t.Errorf("%q: color %q", detalle, x.Color)
				}
			case "valor-enumeracion":
				valores++
			case "columna":
				columnas++
				if detalle == DetalleCompacto && (x.Campo.Tipo != "" || x.Campo.Nulable || x.Campo.Unico) {
					t.Errorf("compacto: %+v", x.Campo)
				}
			}
		}
		if (valores == 0) != (detalle == diagrams.DetalleResumen) {
			t.Errorf("%q: %d valores", detalle, valores)
		}
		if detalle == DetalleCompacto && columnas != 1 {
			t.Errorf("compacto: %d columnas", columnas)
		}
	}
}
