package diff

import (
	"reflect"
	"slices"
	"testing"
)

func tabla(esquema, nombre string, cols ...Elemento) []Elemento {
	id := "tabla:" + esquema + "." + nombre
	r := []Elemento{{ID: id, Tipo: "tabla", Esquema: esquema, Nombre: nombre}}
	for i, c := range cols {
		c.ID = "columna:" + esquema + "." + nombre + "." + c.Nombre
		c.Tipo = "columna"
		c.Padre = id
		c.Esquema = esquema
		if c.Propiedades == nil {
			c.Propiedades = map[string]string{}
		}
		c.Propiedades["posicion"] = string(rune('0' + i + 1))
		r = append(r, c)
	}
	return r
}

func col(nombre, tipo string, nula bool) Elemento {
	n := "false"
	if nula {
		n = "true"
	}
	return Elemento{Nombre: nombre, Propiedades: map[string]string{"tipo": tipo, "nula": n}}
}

func inst(grupos ...[]Elemento) Instantanea {
	var i Instantanea
	for _, g := range grupos {
		i.Elementos = append(i.Elementos, g...)
	}
	return i
}

func buscar(r Resultado, tipo TipoDiferencia, objeto string) *Diferencia {
	for i := range r.Diferencias {
		if r.Diferencias[i].Tipo == tipo && r.Diferencias[i].Objeto == objeto {
			return &r.Diferencias[i]
		}
	}
	return nil
}

func TestAltasCambiosYBajasPorIdentificador(t *testing.T) {
	antes := inst(
		tabla("ventas", "pedidos", col("id", "int", false), col("importe", "decimal(10,2)", true), col("viejo", "varchar(5)", true)),
		tabla("ventas", "auditoria", col("id", "int", false), col("cuando", "timestamp", false)),
	)
	despues := inst(
		tabla("ventas", "pedidos", col("id", "int", false), col("importe", "decimal(12,2)", false), col("nota", "text", true)),
		tabla("ventas", "clientes", col("codigo", "uuid", false), col("alta", "date", true), col("pais", "char(2)", true)),
	)
	r := Comparar(antes, despues, Cobertura{})

	if d := buscar(r, Alta, "tabla:ventas.clientes"); d == nil || d.Despues == nil || d.Antes != nil {
		t.Fatalf("falta el alta de clientes: %+v", r.Diferencias)
	}
	if d := buscar(r, Baja, "tabla:ventas.auditoria"); d == nil || d.Antes == nil {
		t.Fatalf("falta la baja de auditoria: %+v", r.Diferencias)
	}
	if d := buscar(r, Alta, "columna:ventas.pedidos.nota"); d == nil {
		t.Fatalf("falta el alta de la columna nota")
	}
	if d := buscar(r, Baja, "columna:ventas.pedidos.viejo"); d == nil {
		t.Fatalf("falta la baja de la columna viejo")
	}
	var aspectos []string
	for _, d := range r.Diferencias {
		if d.Tipo == Cambio && d.Objeto == "columna:ventas.pedidos.importe" {
			aspectos = append(aspectos, d.Aspecto+"="+d.ValorAntes+"→"+d.ValorDespues)
		}
	}
	slices.Sort(aspectos)
	if want := []string{"nula=true→false", "tipo=decimal(10,2)→decimal(12,2)"}; !slices.Equal(aspectos, want) {
		t.Fatalf("cambios de importe = %v, quiero %v", aspectos, want)
	}
	// Las columnas de una tabla nueva o borrada no se repiten como altas o bajas.
	if buscar(r, Alta, "columna:ventas.clientes.codigo") != nil || buscar(r, Baja, "columna:ventas.auditoria.id") != nil {
		t.Fatal("se repiten los hijos de una tabla nueva o borrada")
	}
	// Orden determinista e identificadores únicos.
	ids := map[string]bool{}
	for i, d := range r.Diferencias {
		if ids[d.ID] {
			t.Fatalf("identificador repetido %s", d.ID)
		}
		ids[d.ID] = true
		if i > 0 && r.Diferencias[i-1].ID > d.ID {
			t.Fatal("orden no determinista")
		}
	}
	if !reflect.DeepEqual(Comparar(antes, despues, Cobertura{}).Diferencias, r.Diferencias) {
		t.Fatal("dos comparaciones iguales dan resultados distintos")
	}
}

func TestSinCambiosNoHayDiferencias(t *testing.T) {
	a := inst(tabla("s", "t", col("id", "int", false)))
	if r := Comparar(a, a, Cobertura{}); len(r.Diferencias) != 0 {
		t.Fatalf("diferencias en instantáneas iguales: %+v", r.Diferencias)
	}
}

func TestRenombradoDeTablaPropuestoConConfianza(t *testing.T) {
	antes := inst(tabla("ventas", "pedido", col("id", "int", false), col("cliente_id", "int", false), col("total", "decimal", true)))
	despues := inst(tabla("ventas", "pedidos", col("id", "int", false), col("cliente_id", "int", false), col("total", "decimal", true), col("nota", "text", true)))
	r := Comparar(antes, despues, Cobertura{})
	d := buscar(r, Renombrado, "tabla:ventas.pedido")
	if d == nil {
		t.Fatalf("no se propone el renombrado: %+v", r.Diferencias)
	}
	if d.Destino != "tabla:ventas.pedidos" || d.Confianza < 0.7 || d.Confianza > 1 || d.Ambigua {
		t.Fatalf("renombrado = %+v", *d)
	}
	if buscar(r, Alta, "tabla:ventas.pedidos") != nil || buscar(r, Baja, "tabla:ventas.pedido") != nil {
		t.Fatal("el renombrado se presenta además como alta y baja")
	}
	// Los cambios de los hijos se comparan con el nombre nuevo.
	if buscar(r, Alta, "columna:ventas.pedidos.nota") == nil {
		t.Fatalf("falta el alta de la columna en la tabla renombrada: %+v", r.Diferencias)
	}
	if buscar(r, Baja, "columna:ventas.pedido.id") != nil {
		t.Fatal("columnas de la tabla renombrada como bajas")
	}
}

func TestRenombradoAmbiguoQuedaPendiente(t *testing.T) {
	antes := inst(tabla("s", "a", col("id", "int", false), col("nombre", "text", true)))
	despues := inst(
		tabla("s", "b", col("id", "int", false), col("nombre", "text", true)),
		tabla("s", "c", col("id", "int", false), col("nombre", "text", true)),
	)
	r := Comparar(antes, despues, Cobertura{})
	d := buscar(r, Renombrado, "tabla:s.a")
	if d == nil || !d.Ambigua || len(d.Alternativas) != 1 {
		t.Fatalf("se esperaba un renombrado ambiguo con una alternativa: %+v", r.Diferencias)
	}
}

func TestEstructurasDistintasNoSeProponenComoRenombrado(t *testing.T) {
	antes := inst(tabla("s", "a", col("x", "int", false), col("y", "text", true)))
	despues := inst(tabla("s", "b", col("p", "date", false), col("q", "uuid", true)))
	r := Comparar(antes, despues, Cobertura{})
	if buscar(r, Renombrado, "tabla:s.a") != nil {
		t.Fatal("renombrado sin parecido estructural")
	}
	if buscar(r, Alta, "tabla:s.b") == nil || buscar(r, Baja, "tabla:s.a") == nil {
		t.Fatal("faltan el alta y la baja")
	}
}

func TestRenombradoDeColumna(t *testing.T) {
	antes := inst(tabla("s", "t", col("id", "int", false), col("importe", "decimal(10,2)", true)))
	despues := inst(tabla("s", "t", col("id", "int", false), col("total", "decimal(10,2)", true)))
	r := Comparar(antes, despues, Cobertura{})
	d := buscar(r, Renombrado, "columna:s.t.importe")
	if d == nil || d.Destino != "columna:s.t.total" || d.Confianza <= 0 {
		t.Fatalf("renombrado de columna = %+v", r.Diferencias)
	}
}

func TestParteNoLeidaNuncaProduceBajas(t *testing.T) {
	antes := inst(
		tabla("ventas", "pedidos", col("id", "int", false)),
		tabla("auditoria", "registro", col("id", "int", false)),
	)
	despues := inst(tabla("ventas", "pedidos", col("id", "int", false), col("nueva", "text", true)))

	// Sin cobertura, la desaparición es una baja confirmada.
	if buscar(Comparar(antes, despues, Cobertura{}), Baja, "tabla:auditoria.registro") == nil {
		t.Fatal("caso de control: falta la baja")
	}

	for _, parte := range []string{"esquema:auditoria", "tabla:auditoria.registro", "categoria:tabla"} {
		r := Comparar(antes, despues, Cobertura{NoLeidas: []string{parte}})
		for _, d := range r.Diferencias {
			if d.Tipo == Baja || d.Tipo == Renombrado {
				t.Fatalf("%s: baja inventada en una parte no leída: %+v", parte, d)
			}
		}
		if !slices.Contains(r.Conservados, "tabla:auditoria.registro") {
			t.Fatalf("%s: no se conserva la última referencia: %v", parte, r.Conservados)
		}
		if buscar(r, Alta, "columna:ventas.pedidos.nueva") == nil {
			t.Fatalf("%s: se pierde el cambio confirmado de un objeto independiente", parte)
		}
	}

	// Columnas no leídas de una tabla presente: tampoco hay bajas.
	sinCols := inst([]Elemento{{ID: "tabla:ventas.pedidos", Tipo: "tabla", Esquema: "ventas", Nombre: "pedidos"}})
	r := Comparar(inst(tabla("ventas", "pedidos", col("id", "int", false))), sinCols, Cobertura{NoLeidas: []string{"categoria:columna"}})
	if len(r.Diferencias) != 0 || !slices.Contains(r.Conservados, "columna:ventas.pedidos.id") {
		t.Fatalf("columnas no leídas: %+v %v", r.Diferencias, r.Conservados)
	}
}

func TestRecuperarElAccesoNoProduceBajasFicticias(t *testing.T) {
	v1 := inst(tabla("a", "t", col("id", "int", false)), tabla("b", "u", col("id", "int", false)))
	parcial := inst(tabla("a", "t", col("id", "int", false)))
	r := Comparar(v1, parcial, Cobertura{NoLeidas: []string{"esquema:b"}})
	if len(r.Diferencias) != 0 {
		t.Fatalf("lectura parcial: %+v", r.Diferencias)
	}
	// Con el acceso restaurado se compara contra la referencia conservada.
	if r := Comparar(v1, v1, Cobertura{}); len(r.Diferencias) != 0 {
		t.Fatalf("tras recuperar el acceso: %+v", r.Diferencias)
	}
}

func TestNoModificaLasEntradas(t *testing.T) {
	antes := inst(tabla("s", "t", col("id", "int", false)))
	despues := inst(tabla("s", "t", col("id", "bigint", false)))
	copia := antes.Elementos[1].Propiedades["tipo"]
	Comparar(antes, despues, Cobertura{NoLeidas: []string{"esquema:x"}})
	if antes.Elementos[1].Propiedades["tipo"] != copia {
		t.Fatal("se modificó la entrada")
	}
}

// 014 T019: casos que los mutantes vivos de Gremlins mostraron sin cubrir.

func colsNum(n int) []Elemento {
	var r []Elemento
	for i := range n {
		r = append(r, col("c"+string(rune('a'+i)), "int", false))
	}
	return r
}

func TestConfianzaDelRenombradoEsElIndiceDeJaccardRedondeado(t *testing.T) {
	// 2 partes en común de 3 en total: 0,667. Con el umbral exacto (1 de 2) también se propone.
	antes := inst(tabla("s", "a", colsNum(2)...))
	despues := inst(tabla("s", "b", colsNum(3)...))
	d := buscar(Comparar(antes, despues, Cobertura{}), Renombrado, "tabla:s.a")
	if d == nil || d.Confianza != 0.667 {
		t.Fatalf("confianza = %+v", d)
	}
	limite := buscar(Comparar(inst(tabla("s", "a", colsNum(1)...)), inst(tabla("s", "b", colsNum(2)...)), Cobertura{}), Renombrado, "tabla:s.a")
	if limite == nil || limite.Confianza != UmbralObjeto {
		t.Fatalf("el umbral exacto debe proponer el renombrado: %+v", limite)
	}
	// Por debajo del umbral (1 de 3) no se propone.
	if buscar(Comparar(inst(tabla("s", "a", colsNum(1)...)), inst(tabla("s", "b", colsNum(3)...)), Cobertura{}), Renombrado, "tabla:s.a") != nil {
		t.Fatal("renombrado por debajo del umbral")
	}
}

func TestAmbiguedadDependeDelMargenEntreCandidatas(t *testing.T) {
	antes := inst(tabla("s", "a", colsNum(20)...))
	// 20/21 = 0,952 frente a 1: diferencia 0,048 < 0,05, ambigua.
	cerca := inst(tabla("s", "b", colsNum(20)...), tabla("s", "c", colsNum(21)...))
	if d := buscar(Comparar(antes, cerca, Cobertura{}), Renombrado, "tabla:s.a"); d == nil || !d.Ambigua || !slices.Equal(d.Alternativas, []string{"tabla:s.c"}) {
		t.Fatalf("candidatas cercanas: %+v", d)
	}
	// 20/22 = 0,909: diferencia 0,09, clara.
	lejos := inst(tabla("s", "b", colsNum(20)...), tabla("s", "c", colsNum(22)...))
	if d := buscar(Comparar(antes, lejos, Cobertura{}), Renombrado, "tabla:s.a"); d == nil || d.Ambigua || d.Destino != "tabla:s.b" {
		t.Fatalf("candidatas lejanas: %+v", d)
	}
}

func TestConfianzaDeColumnaDependeDeLaPosicion(t *testing.T) {
	mismo := Comparar(inst(tabla("s", "t", col("viejo", "int", false))), inst(tabla("s", "t", col("nuevo", "int", false))), Cobertura{})
	if d := buscar(mismo, Renombrado, "columna:s.t.viejo"); d == nil || d.Confianza != 1 {
		t.Fatalf("misma posición: %+v", d)
	}
	otra := inst(tabla("s", "t", col("x", "text", false), col("nuevo", "int", false)))
	r := Comparar(inst(tabla("s", "t", col("x", "text", false), col("a", "date", true), col("viejo", "int", false))), otra, Cobertura{})
	if d := buscar(r, Renombrado, "columna:s.t.viejo"); d == nil || d.Confianza != 0.8 {
		t.Fatalf("otra posición: %+v", d)
	}
}

func TestPropiedadesDistintasDescartanElRenombradoDeColumna(t *testing.T) {
	a := col("viejo", "int", false)
	b := col("nuevo", "int", false)
	b.Propiedades["extra"] = "x" // propiedad solo en la columna nueva
	r := Comparar(inst(tabla("s", "t", a)), inst(tabla("s", "t", b)), Cobertura{})
	if buscar(r, Renombrado, "columna:s.t.viejo") != nil || buscar(r, Baja, "columna:s.t.viejo") == nil || buscar(r, Alta, "columna:s.t.nuevo") == nil {
		t.Fatalf("propiedad añadida: %+v", r.Diferencias)
	}
	c := col("viejo", "int", false)
	c.Propiedades["extra"] = "x" // propiedad solo en la columna vieja
	r = Comparar(inst(tabla("s", "t", c)), inst(tabla("s", "t", col("nuevo", "int", false))), Cobertura{})
	if buscar(r, Renombrado, "columna:s.t.viejo") != nil {
		t.Fatalf("propiedad retirada: %+v", r.Diferencias)
	}
}

func TestElementoConPadreInexistenteSeTrataComoObjeto(t *testing.T) {
	huerfano := Elemento{ID: "columna:s.x.c", Tipo: "columna", Nombre: "c", Padre: "tabla:s.x"}
	r := Comparar(inst(), inst([]Elemento{huerfano}), Cobertura{})
	if buscar(r, Alta, "columna:s.x.c") == nil {
		t.Fatalf("el elemento sin padre se pierde: %+v", r.Diferencias)
	}
}

func TestMismoNombreEnEsquemasDistintosNoSeConfunde(t *testing.T) {
	antes := inst(tabla("s1", "t", col("id", "int", false)), tabla("s2", "t", col("id", "int", false)))
	despues := inst(tabla("s1", "t", col("id", "int", false)))
	r := Comparar(antes, despues, Cobertura{})
	if buscar(r, Baja, "tabla:s2.t") == nil || buscar(r, Baja, "tabla:s1.t") != nil {
		t.Fatalf("las tablas homónimas de otro esquema se confunden: %+v", r.Diferencias)
	}
}

func TestIdentificadorDeLaDiferenciaIncluyeElAspecto(t *testing.T) {
	r := Comparar(inst(tabla("s", "t", col("c", "int", false))), inst(tabla("s", "t", col("c", "bigint", true))), Cobertura{})
	var ids []string
	for _, d := range r.Diferencias {
		if d.Tipo == Cambio {
			ids = append(ids, d.ID)
		}
	}
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"cambio|columna:s.t.c|nula", "cambio|columna:s.t.c|tipo"}) {
		t.Fatalf("identificadores: %v", ids)
	}
	if b := buscar(Comparar(inst(tabla("s", "t")), inst(), Cobertura{}), Baja, "tabla:s.t"); b == nil || b.ID != "baja|tabla:s.t" || b.ElementoTipo != "tabla" || b.Esquema != "s" {
		t.Fatalf("baja: %+v", b)
	}
}

// 015 T015: vincular a mano dos tablas sin parecido no pierde los cambios de
// sus columnas; antes la pareja salía como renombrado y nada más.
func TestVinculoFijadoComparaLasPartes(t *testing.T) {
	antes := inst(tabla("s", "viejo", col("x", "integer", true)))
	despues := inst(tabla("s", "nueva", col("id", "text", false)))
	vinculos := map[string]string{"tabla:s.viejo": "tabla:s.nueva"}
	r := CompararVinculado(antes, despues, Cobertura{}, vinculos)
	if d := buscar(r, Renombrado, "tabla:s.viejo"); d == nil || d.Destino != "tabla:s.nueva" || d.Confianza != 1 {
		t.Fatalf("renombrado: %+v", r.Diferencias)
	}
	if buscar(r, Baja, "columna:s.viejo.x") == nil || buscar(r, Alta, "columna:s.nueva.id") == nil {
		t.Fatalf("se perdieron los cambios de columnas: %+v", r.Diferencias)
	}
	vinculos["columna:s.viejo.x"] = "columna:s.nueva.id"
	r = CompararVinculado(antes, despues, Cobertura{}, vinculos)
	if buscar(r, Renombrado, "columna:s.viejo.x") == nil || buscar(r, Baja, "columna:s.viejo.x") != nil || buscar(r, Cambio, "columna:s.nueva.id") == nil {
		t.Fatalf("vínculo de columnas: %+v", r.Diferencias)
	}
	// El vínculo de la persona manda sobre la propuesta por parecido.
	igual := inst(tabla("s", "a", col("id", "integer", false)), tabla("s", "b", col("id", "integer", false)))
	r = CompararVinculado(inst(tabla("s", "z", col("id", "integer", false))), igual, Cobertura{}, map[string]string{"tabla:s.z": "tabla:s.b"})
	if d := buscar(r, Renombrado, "tabla:s.z"); d == nil || d.Destino != "tabla:s.b" || d.Ambigua || buscar(r, Alta, "tabla:s.a") == nil {
		t.Fatalf("vínculo frente a propuesta: %+v", r.Diferencias)
	}
	// Tipos distintos: sin efecto.
	r = CompararVinculado(antes, despues, Cobertura{}, map[string]string{"tabla:s.viejo": "columna:s.nueva.id"})
	if buscar(r, Baja, "tabla:s.viejo") == nil || buscar(r, Alta, "tabla:s.nueva") == nil {
		t.Fatalf("vínculo no válido: %+v", r.Diferencias)
	}
}
