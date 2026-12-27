package bpmn

import "testing"

// 008 RF-113a · Color de eventos y compuertas, y un tono por carril que
// toman sus tareas; los tipos no cambian.
func TestEscenaColorPorFamiliaYCarril(t *testing.T) {
	e := escenaDe(t, corpus(t, "pedido.bpmn"))
	ventas := elementoDe(t, e, "carril:Carril_Ventas")
	almacen := elementoDe(t, e, "carril:Carril_Almacen")
	if ventas.Color == "" || almacen.Color == "" || ventas.Color == almacen.Color {
		t.Fatalf("carriles: %q %q", ventas.Color, almacen.Color)
	}
	if p := elementoDe(t, e, "participante:Participante_Tienda"); p.Color != "" {
		t.Errorf("participante con carriles: %q", p.Color)
	}
	vistos := map[string]bool{}
	for _, el := range e.Elementos {
		var quiero string
		switch {
		case el.Tipo == "evento-inicio":
			quiero = "cat-1"
		case el.Tipo == "evento-fin":
			quiero = "cat-3"
		case el.Tipo == "evento-intermedio" || el.Tipo == "evento-borde":
			quiero = "cat-4"
		case Familia(Tipo(el.Tipo)) == "compuerta":
			quiero = "cat-2"
		case el.Padre == ventas.ID:
			quiero = ventas.Color
		case el.Padre == almacen.ID:
			quiero = almacen.Color
		default:
			continue
		}
		vistos[quiero] = true
		if el.Color != quiero {
			t.Errorf("%s (%s): %q, quiero %q", el.ID, el.Tipo, el.Color, quiero)
		}
	}
	if len(vistos) < 4 {
		t.Errorf("casos vistos: %v", vistos)
	}
}
