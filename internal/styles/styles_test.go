package styles_test

import (
	"errors"
	"testing"

	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

// contexto devuelve un contexto con las seis capas pobladas para "relleno".
func contexto() styles.Contexto {
	return styles.Contexto{
		Tema:    map[string]string{"relleno": "token:tema", "grosor": "1"},
		PorTipo: map[string]map[string]string{"tabla": {"relleno": "token:tipo", "grosor": "2"}},
		Estilos: map[string]styles.Estilo{
			"e1": {ID: "e1", Nombre: "Crítico", Propiedades: map[string]string{"relleno": "token:estilo", "borde": "token:estilo-borde"}},
			"r1": {ID: "r1", Nombre: "Regla uno", Propiedades: map[string]string{"relleno": "token:regla1"}},
			"r2": {ID: "r2", Nombre: "Regla dos", Propiedades: map[string]string{"relleno": "token:regla2"}},
		},
		Reglas: []styles.Regla{
			{Orden: 2, Condicion: styles.Condicion{Campo: styles.CampoTipo, Valor: "tabla"}, Estilo: "r2"},
			{Orden: 1, Condicion: styles.Condicion{Campo: styles.CampoTipo, Valor: "tabla"}, Estilo: "r1"},
		},
	}
}

func buscar(t *testing.T, vs []styles.ValorResuelto, prop string) styles.ValorResuelto {
	t.Helper()
	for _, v := range vs {
		if v.Propiedad == prop {
			return v
		}
	}
	t.Fatalf("falta la propiedad %q en %+v", prop, vs)
	return styles.ValorResuelto{}
}

func TestPrecedenciaCapaPorCapa(t *testing.T) {
	el := styles.Elemento{
		ID: "t1", Tipo: "tabla", Estilo: "e1",
		Manual: map[string]string{"relleno": "#202020"},
		Vista:  map[string]string{"relleno": "token:vista"},
	}
	casos := []struct {
		nombre string
		quitar func(*styles.Elemento, *styles.Contexto)
		valor  string
		origen styles.Origen
		ref    string
	}{
		{"vista gana a todo", func(*styles.Elemento, *styles.Contexto) {}, "token:vista", styles.OrigenVista, ""},
		{"manual sin vista", func(e *styles.Elemento, _ *styles.Contexto) { e.Vista = nil }, "#202020", styles.OrigenManual, ""},
		{"regla sin manual", func(e *styles.Elemento, _ *styles.Contexto) { e.Vista, e.Manual = nil, nil }, "token:regla1", styles.OrigenRegla, "r1"},
		{"estilo sin regla", func(e *styles.Elemento, c *styles.Contexto) { e.Vista, e.Manual, c.Reglas = nil, nil, nil }, "token:estilo", styles.OrigenEstilo, "e1"},
		{"tipo sin estilo", func(e *styles.Elemento, c *styles.Contexto) {
			e.Vista, e.Manual, e.Estilo, c.Reglas = nil, nil, "", nil
		}, "token:tipo", styles.OrigenTipo, "tabla"},
		{"tema sin tipo", func(e *styles.Elemento, c *styles.Contexto) {
			e.Vista, e.Manual, e.Estilo, c.Reglas, c.PorTipo = nil, nil, "", nil, nil
		}, "token:tema", styles.OrigenTema, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ctx, e := contexto(), el
			c.quitar(&e, &ctx)
			v := buscar(t, styles.Resolver(ctx, e), "relleno")
			if v.Valor != c.valor || v.Origen != c.origen || v.Referencia != c.ref {
				t.Fatalf("obtenido %+v; esperado valor=%q origen=%q ref=%q", v, c.valor, c.origen, c.ref)
			}
		})
	}
}

func TestOrigenPorPropiedadIndependiente(t *testing.T) {
	el := styles.Elemento{ID: "t1", Tipo: "tabla", Estilo: "e1", Manual: map[string]string{"grosor": "4"}}
	vs := styles.Resolver(contexto(), el)
	if v := buscar(t, vs, "grosor"); v.Valor != "4" || v.Origen != styles.OrigenManual {
		t.Fatalf("grosor: %+v", v)
	}
	if v := buscar(t, vs, "borde"); v.Valor != "token:estilo-borde" || v.Origen != styles.OrigenEstilo || v.Referencia != "e1" {
		t.Fatalf("borde: %+v", v)
	}
	if v := buscar(t, vs, "relleno"); v.Origen != styles.OrigenRegla {
		t.Fatalf("relleno: %+v", v)
	}
}

func TestReglaGanaLaPrimeraPorOrden(t *testing.T) {
	// En el contexto las reglas están desordenadas: gana Orden 1, no la primera de la lista.
	v := buscar(t, styles.Resolver(contexto(), styles.Elemento{ID: "x", Tipo: "tabla"}), "relleno")
	if v.Valor != "token:regla1" || v.Referencia != "r1" {
		t.Fatalf("debía ganar la regla de orden 1: %+v", v)
	}
}

func TestReglaQueNoCoincideSeOmite(t *testing.T) {
	ctx := contexto()
	ctx.Reglas = []styles.Regla{
		{Orden: 1, Condicion: styles.Condicion{Campo: styles.CampoEtiqueta, Valor: "pagos"}, Estilo: "r1"},
		{Orden: 2, Condicion: styles.Condicion{Campo: styles.CampoEsquema, Valor: "ventas"}, Estilo: "r2"},
		{Orden: 3, Condicion: styles.Condicion{Campo: styles.CampoPropiedad, Nombre: "critica", Valor: "si"}, Estilo: "e1"},
	}
	casos := []struct {
		el  styles.Elemento
		ref string
	}{
		{styles.Elemento{Tipo: "tabla", Etiqueta: "pagos"}, "r1"},
		{styles.Elemento{Tipo: "tabla", Esquema: "ventas"}, "r2"},
		{styles.Elemento{Tipo: "tabla", Propiedades: map[string]string{"critica": "si"}}, "e1"},
		{styles.Elemento{Tipo: "tabla", Esquema: "otro"}, "tabla"}, // ninguna regla: cae al tipo
	}
	for _, c := range casos {
		v := buscar(t, styles.Resolver(ctx, c.el), "relleno")
		if v.Referencia != c.ref {
			t.Errorf("%+v: referencia %q, esperada %q (%+v)", c.el, v.Referencia, c.ref, v)
		}
	}
}

func TestReglaConEstiloInexistenteSeIgnora(t *testing.T) {
	ctx := contexto()
	ctx.Reglas = []styles.Regla{{Orden: 1, Condicion: styles.Condicion{Campo: styles.CampoTipo, Valor: "tabla"}, Estilo: "no-existe"}}
	v := buscar(t, styles.Resolver(ctx, styles.Elemento{Tipo: "tabla"}), "relleno")
	if v.Origen != styles.OrigenTipo {
		t.Fatalf("una regla con estilo inexistente no debe aportar valores: %+v", v)
	}
}

func TestResolverEsDeterministaYOrdenado(t *testing.T) {
	el := styles.Elemento{Tipo: "tabla", Estilo: "e1", Manual: map[string]string{"z": "1", "a": "2"}}
	a := styles.Resolver(contexto(), el)
	for range 20 {
		b := styles.Resolver(contexto(), el)
		if len(a) != len(b) {
			t.Fatal("longitud distinta")
		}
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("orden no determinista: %+v vs %+v", a, b)
			}
		}
	}
	for i := 1; i < len(a); i++ {
		if a[i-1].Propiedad >= a[i].Propiedad {
			t.Fatalf("no ordenado por propiedad: %+v", a)
		}
	}
}

func TestResolverNoModificaLasEntradas(t *testing.T) {
	ctx, el := contexto(), styles.Elemento{Tipo: "tabla", Manual: map[string]string{"relleno": "#101010"}}
	_ = styles.Resolver(ctx, el)
	if len(ctx.Reglas) != 2 || ctx.Reglas[0].Orden != 2 {
		t.Fatalf("Resolver reordenó las reglas del llamador: %+v", ctx.Reglas)
	}
}

func TestColorLibreExigeContraste(t *testing.T) {
	casos := []struct {
		nombre string
		valor  string
		ok     bool
	}{
		{"token se acepta", "token:categoria-1", true},
		{"gris medio con 3:1 en ambos temas", "#767676", true}, // ~4.5 sobre blanco y ~3.9 sobre #15171A
		{"casi blanco falla en tema claro", "#F0F0F0", false},
		{"casi negro falla en tema oscuro", "#101010", false},
		{"abreviado válido de contraste", "#777", true},
		{"mayúsculas", "#767676", true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := styles.ValidarAjuste(styles.Ajuste{Propiedad: "relleno", Valor: c.valor})
			if c.ok && err != nil {
				t.Fatalf("esperaba aceptar: %v", err)
			}
			if !c.ok && !validation.Es(err, styles.CodigoColorSinContraste) {
				t.Fatalf("esperaba %s, obtenido %v", styles.CodigoColorSinContraste, err)
			}
		})
	}
}

func TestContrasteIndicaTemaYRelacion(t *testing.T) {
	err := styles.ValidarAjuste(styles.Ajuste{Propiedad: "borde", Valor: "#F0F0F0"})
	var e *validation.Error
	if !errors.As(err, &e) {
		t.Fatalf("tipo de error inesperado: %T", err)
	}
	if e.Parametros["tema"] != "claro" || e.Parametros["minimo"] != "3" || e.Parametros["relacion"] == "" {
		t.Fatalf("parámetros: %+v", e.Parametros)
	}
}

func TestColorMalformadoYValoresNoColor(t *testing.T) {
	for _, malo := range []string{"#12", "#GGGGGG", "#12345678", "#"} {
		if err := styles.ValidarAjuste(styles.Ajuste{Propiedad: "relleno", Valor: malo}); !validation.Es(err, styles.CodigoColorInvalido) {
			t.Errorf("%q: esperaba %s, obtenido %v", malo, styles.CodigoColorInvalido, err)
		}
	}
	// Un valor que no es color (tamaño, tipografía) no se valida por contraste.
	for _, ok := range []string{"12", "Inter", "token:borde-fino"} {
		if err := styles.ValidarAjuste(styles.Ajuste{Propiedad: "grosor", Valor: ok}); err != nil {
			t.Errorf("%q no es color y debía aceptarse: %v", ok, err)
		}
	}
}

func TestValidarContextoRechazaColoresSinContraste(t *testing.T) {
	ctx := contexto()
	ctx.Estilos["e1"] = styles.Estilo{ID: "e1", Propiedades: map[string]string{"relleno": "#FFFFFF"}}
	if err := styles.ValidarEstilo(ctx.Estilos["e1"]); !validation.Es(err, styles.CodigoColorSinContraste) {
		t.Fatalf("un estilo reutilizable con color libre sin contraste debe rechazarse: %v", err)
	}
	if err := styles.ValidarEstilo(styles.Estilo{ID: "ok", Propiedades: map[string]string{"relleno": "#767676", "grosor": "2"}}); err != nil {
		t.Fatalf("estilo válido rechazado: %v", err)
	}
}
