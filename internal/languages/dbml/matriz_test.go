package dbml

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// D-006-2 (R-005): la matriz publica cada operación con su estado.
func TestMatrizPublicada(t *testing.T) {
	m := Matriz()
	estados := map[Operacion]EstadoOperacion{}
	for _, c := range m {
		estados[c.Operacion] = c.Estado
		if c.Estado == NoAdmitida && c.Motivo == "" {
			t.Errorf("%s no admitida sin motivo", c.Operacion)
		}
	}
	want := map[Operacion]EstadoOperacion{
		OpMover: Admitida, OpRedimensionar: Admitida, OpEstilo: Admitida,
		OpRenombrarTabla: Admitida, OpRenombrarColumna: Admitida,
		OpCambiarTipo: Admitida, OpCambiarNulabilidad: Admitida, OpCambiarNota: Admitida,
		OpCrearTabla: Admitida, OpCrearColumna: Admitida, OpCrearRelacion: Admitida,
		OpBorrarTabla: AdmitidaConDiferencias, OpBorrarColumna: AdmitidaConDiferencias, OpBorrarRelacion: AdmitidaConDiferencias,
		OpMoverColumna: NoAdmitida,
	}
	if len(estados) != len(want) {
		t.Fatalf("matriz = %+v", m)
	}
	for op, e := range want {
		if estados[op] != e {
			t.Errorf("%s = %s; se esperaba %s", op, estados[op], e)
		}
	}
}

const fuenteMatriz = `// Comentario que debe conservarse: ñ😀
Table ventas.clientes {
  id integer [pk]
  nombre varchar [note: 'Nombre, completo']
}

Table pedidos {
  id int [pk]
  cliente_id integer [not null, ref: > ventas.clientes.id]
  total decimal(10,2)
}

Ref: pedidos.total > ventas.clientes.id
`

// editarYAnalizar aplica la edición, comprueba que la fuente solo cambia en
// los rangos de los cambios y devuelve el nuevo texto y su modelo.
func editarYAnalizar(t *testing.T, fuente string, op Edicion) (string, *Modelo, Resultado) {
	t.Helper()
	an := analizadorDePrueba(t)
	m, _, err := an.Analizar(t.Context(), fuente)
	if err != nil || m == nil {
		t.Fatalf("modelo de partida: %v", err)
	}
	r, err := Editar(fuente, m, op)
	if err != nil {
		t.Fatalf("Editar(%s): %v", op.Operacion, err)
	}
	nuevo := fuente
	orden := slices.Clone(r.Cambios)
	slices.SortFunc(orden, func(a, b Cambio) int { return b.Desde - a.Desde })
	for _, c := range orden {
		if nuevo, err = text.Reemplazar(nuevo, c.Desde, c.Hasta, c.Texto); err != nil {
			t.Fatal(err)
		}
	}
	// Fuera del primer y del último cambio, el texto es idéntico.
	if len(r.Cambios) > 0 {
		primero, ultimo := orden[len(orden)-1], orden[0]
		if subcadenaUTF16(fuente, 0, primero.Desde) != subcadenaUTF16(nuevo, 0, primero.Desde) {
			t.Fatal("cambió el texto anterior al primer cambio")
		}
		finViejo := text.LongitudUTF16(fuente) - ultimo.Hasta
		if !strings.HasSuffix(nuevo, subcadenaUTF16(fuente, ultimo.Hasta, ultimo.Hasta+finViejo)) {
			t.Fatal("cambió el texto posterior al último cambio")
		}
	}
	m2, diags, err := an.Analizar(t.Context(), nuevo)
	if err != nil || m2 == nil {
		t.Fatalf("la fuente editada no compila: %v %+v\n%s", err, diags, nuevo)
	}
	if !strings.Contains(nuevo, "// Comentario que debe conservarse: ñ😀") {
		t.Fatal("se perdió el comentario")
	}
	return nuevo, m2, r
}

func columnaDe(t *testing.T, m *Modelo, tabla diagrams.ID, nombre string) Columna {
	t.Helper()
	tb, ok := m.Tabla(tabla)
	if !ok {
		t.Fatalf("falta %s", tabla)
	}
	for _, c := range tb.Columnas {
		if c.Nombre == nombre {
			return c
		}
	}
	t.Fatalf("falta la columna %s.%s", tabla, nombre)
	return Columna{}
}

// Escenario 7 de la guía: las operaciones admitidas cambian solo su rango.
func TestEditarAdmitidas(t *testing.T) {
	falso, verdadero := false, true
	// Renombrar una tabla no actualiza sus referencias (eso es de 010): se
	// prueba con una tabla sin referencias.
	t.Run("renombrar-tabla", func(t *testing.T) {
		fuente := "// Comentario que debe conservarse: ñ😀\nTable ventas.clientes {\n  id integer [pk]\n}\n"
		nuevo, m, _ := editarYAnalizar(t, fuente, Edicion{Operacion: OpRenombrarTabla, Tabla: "tabla:ventas.clientes", Nombre: "órdenes de compra"})
		if _, ok := m.Tabla("tabla:ventas.órdenes%20de%20compra"); !ok || !strings.Contains(nuevo, `Table ventas."órdenes de compra" {`) {
			t.Fatalf("%s", nuevo)
		}
	})
	t.Run("renombrar-columna", func(t *testing.T) {
		_, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpRenombrarColumna, Tabla: "tabla:ventas.clientes", Columna: "nombre", Nombre: "razón social"})
		if c := columnaDe(t, m, "tabla:ventas.clientes", "razón social"); c.Tipo != "varchar" || c.Nota == nil {
			t.Fatal("se perdieron el tipo o la nota")
		}
	})
	t.Run("cambiar-tipo", func(t *testing.T) {
		_, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCambiarTipo, Tabla: "tabla:public.pedidos", Columna: "total", TipoDato: "numeric(12,2)"})
		if columnaDe(t, m, "tabla:public.pedidos", "total").Tipo != "numeric(12,2)" {
			t.Fatal("tipo sin cambiar")
		}
	})
	t.Run("no-nulable-sin-ajustes", func(t *testing.T) {
		nuevo, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCambiarNulabilidad, Tabla: "tabla:public.pedidos", Columna: "total", Nulable: &falso})
		if columnaDe(t, m, "tabla:public.pedidos", "total").Nulable || !strings.Contains(nuevo, "total decimal(10,2) [not null]") {
			t.Fatalf("%s", nuevo)
		}
	})
	t.Run("nulable-con-ajustes", func(t *testing.T) {
		nuevo, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCambiarNulabilidad, Tabla: "tabla:public.pedidos", Columna: "cliente_id", Nulable: &verdadero})
		if !columnaDe(t, m, "tabla:public.pedidos", "cliente_id").Nulable || !strings.Contains(nuevo, "cliente_id integer [ref: > ventas.clientes.id]") {
			t.Fatalf("%s", nuevo)
		}
	})
	t.Run("nota-con-coma", func(t *testing.T) {
		nuevo, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCambiarNota, Tabla: "tabla:ventas.clientes", Columna: "nombre", Nota: "Nombre y 'apellidos'"})
		c := columnaDe(t, m, "tabla:ventas.clientes", "nombre")
		if c.Nota == nil || *c.Nota != "Nombre y 'apellidos'" {
			t.Fatalf("nota = %v\n%s", c.Nota, nuevo)
		}
	})
	t.Run("crear-columna", func(t *testing.T) {
		nuevo, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCrearColumna, Tabla: "tabla:public.pedidos", Nombre: "fecha", TipoDato: "date"})
		tb, _ := m.Tabla("tabla:public.pedidos")
		if tb.Columnas[len(tb.Columnas)-1].Nombre != "fecha" || !strings.Contains(nuevo, "  total decimal(10,2)\n  fecha date\n}") {
			t.Fatalf("%s", nuevo)
		}
	})
	t.Run("crear-tabla", func(t *testing.T) {
		_, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCrearTabla, Esquema: "ventas", Nombre: "facturas", Columnas: []ColumnaNueva{{Nombre: "id", TipoDato: "integer", PK: true}}})
		if c := columnaDe(t, m, "tabla:ventas.facturas", "id"); !c.PK {
			t.Fatal("sin pk")
		}
	})
	t.Run("crear-relacion", func(t *testing.T) {
		_, m, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpCrearRelacion, Origen: Extremo{Tabla: "tabla:public.pedidos", Columnas: []string{"id"}}, Destino: Extremo{Tabla: "tabla:ventas.clientes", Columnas: []string{"id"}}, Cardinalidad: "1:1"})
		if len(m.Relaciones) != 3 {
			t.Fatalf("relaciones = %+v", m.Relaciones)
		}
	})
}

// Borrar: admitida con diferencias; pide confirmación (CA-FUENTE-01).
func TestEditarBorrados(t *testing.T) {
	t.Run("columna", func(t *testing.T) {
		nuevo, m, r := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpBorrarColumna, Tabla: "tabla:public.pedidos", Columna: "total"})
		tb, _ := m.Tabla("tabla:public.pedidos")
		if !r.RequiereConfirmacion || len(tb.Columnas) != 2 || strings.Contains(nuevo, "total decimal") {
			t.Fatalf("%v\n%s", r.RequiereConfirmacion, nuevo)
		}
	})
	t.Run("relacion-explicita", func(t *testing.T) {
		an := analizadorDePrueba(t)
		m, _, _ := an.Analizar(t.Context(), fuenteMatriz)
		i := slices.IndexFunc(m.Relaciones, func(r Relacion) bool { return len(r.Origen.Columnas) == 1 && r.Origen.Columnas[0] == "total" })
		nuevo, m2, r := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpBorrarRelacion, Relacion: m.Relaciones[i].ID})
		if !r.RequiereConfirmacion || len(m2.Relaciones) != 1 || strings.Contains(nuevo, "Ref: pedidos.total") {
			t.Fatalf("%s", nuevo)
		}
	})
	t.Run("relacion-en-linea", func(t *testing.T) {
		an := analizadorDePrueba(t)
		m, _, _ := an.Analizar(t.Context(), fuenteMatriz)
		i := slices.IndexFunc(m.Relaciones, func(r Relacion) bool { return r.Origen.Columnas[0] == "cliente_id" })
		nuevo, m2, _ := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpBorrarRelacion, Relacion: m.Relaciones[i].ID})
		if len(m2.Relaciones) != 1 || !strings.Contains(nuevo, "cliente_id integer [not null]\n") {
			t.Fatalf("%s", nuevo)
		}
	})
	t.Run("tabla", func(t *testing.T) {
		// Borrar pedidos se lleva sus columnas; la Ref explícita que la
		// nombra se borra también para que la fuente siga compilando.
		nuevo, m, r := editarYAnalizar(t, fuenteMatriz, Edicion{Operacion: OpBorrarTabla, Tabla: "tabla:public.pedidos"})
		if !r.RequiereConfirmacion || len(m.Tablas) != 1 || strings.Contains(nuevo, "pedidos") {
			t.Fatalf("%s", nuevo)
		}
	})
}

// Operaciones de presentación: sin cambios en la fuente.
func TestEditarPresentacion(t *testing.T) {
	m := modeloBase(t)
	for _, op := range []Operacion{OpMover, OpRedimensionar, OpEstilo} {
		r, err := Editar(fuenteBase, m, Edicion{Operacion: op, Tabla: "tabla:public.pedidos"})
		if err != nil || len(r.Cambios) != 0 || !r.SoloComplemento {
			t.Errorf("%s = %+v, %v", op, r, err)
		}
	}
}

// Fallo: no admitida, destino inexistente o datos no válidos.
func TestEditarRechazos(t *testing.T) {
	m := modeloBase(t)
	casos := map[string]struct {
		e      Edicion
		codigo string
	}{
		"mover-columna":    {Edicion{Operacion: OpMoverColumna, Tabla: "tabla:public.pedidos", Columna: "id"}, CodigoEdicionNoAdmitida},
		"desconocida":      {Edicion{Operacion: "teletransportar"}, CodigoEdicionNoValida},
		"tabla-ajena":      {Edicion{Operacion: OpRenombrarTabla, Tabla: "tabla:public.z", Nombre: "x"}, CodigoEdicionNoValida},
		"columna-ajena":    {Edicion{Operacion: OpCambiarTipo, Tabla: "tabla:public.pedidos", Columna: "z", TipoDato: "int"}, CodigoEdicionNoValida},
		"nombre-vacio":     {Edicion{Operacion: OpRenombrarColumna, Tabla: "tabla:public.pedidos", Columna: "id", Nombre: ""}, CodigoEdicionNoValida},
		"tipo-con-espacio": {Edicion{Operacion: OpCambiarTipo, Tabla: "tabla:public.pedidos", Columna: "id", TipoDato: "int ]"}, CodigoEdicionNoValida},
		"tabla-sin-cols":   {Edicion{Operacion: OpCrearTabla, Nombre: "vacia"}, CodigoEdicionNoValida},
		"nulable-nil":      {Edicion{Operacion: OpCambiarNulabilidad, Tabla: "tabla:public.pedidos", Columna: "id"}, CodigoEdicionNoValida},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Editar(fuenteBase, m, c.e); !validation.Es(err, c.codigo) {
				t.Fatalf("error = %v; se esperaba %s", err, c.codigo)
			}
		})
	}
}

// FuzzEditar: ningún dato de entrada hace entrar en pánico a la edición ni
// produce cambios fuera de la fuente.
func FuzzEditar(f *testing.F) {
	f.Add("renombrar-columna", "cliente_id", "nuevo", "int", "nota")
	f.Add("cambiar-nota", "id", "", "", "a'b\\")
	f.Add("crear-columna", "", "x y", "decimal(10,2)", "")
	f.Fuzz(func(t *testing.T, op, columna, nombre, tipo, nota string) {
		m := modeloBase(t)
		falso := false
		r, err := Editar(fuenteBase, m, Edicion{Operacion: Operacion(op), Tabla: "tabla:public.pedidos", Columna: columna, Nombre: nombre, TipoDato: tipo, Nota: nota, Nulable: &falso,
			Columnas: []ColumnaNueva{{Nombre: nombre, TipoDato: tipo}}})
		if err != nil {
			return
		}
		n := text.LongitudUTF16(fuenteBase)
		for _, c := range r.Cambios {
			if c.Desde < 0 || c.Hasta < c.Desde || c.Hasta > n {
				t.Fatalf("cambio fuera de la fuente: %+v", c)
			}
		}
	})
}
