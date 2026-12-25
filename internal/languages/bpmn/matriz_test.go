package bpmn

import (
	"math"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// aplicar aplica los cambios (sin solapes) de atrás adelante.
func aplicar(t *testing.T, fuente string, cs []languages.Cambio) string {
	t.Helper()
	orden := slices.Clone(cs)
	slices.SortFunc(orden, func(a, b languages.Cambio) int { return b.Desde - a.Desde })
	fin := 1 << 62
	for _, c := range orden {
		if c.Hasta > fin {
			t.Fatalf("cambios solapados: %+v", cs)
		}
		fin = c.Desde
		var err error
		fuente, err = text.Reemplazar(fuente, c.Desde, c.Hasta, c.Texto)
		if err != nil {
			t.Fatal(err)
		}
	}
	return fuente
}

// fueraIgual comprueba que el texto fuera de los cambios no varía (CA-116):
// lo anterior al primer cambio y lo posterior al último son idénticos.
func fueraIgual(t *testing.T, antes, despues string, cs []languages.Cambio) {
	t.Helper()
	if len(cs) == 0 {
		if antes != despues {
			t.Fatal("sin cambios, la fuente cambió")
		}
		return
	}
	desde, hasta := cs[0].Desde, cs[0].Hasta
	delta := 0
	for _, c := range cs {
		desde, hasta = min(desde, c.Desde), max(hasta, c.Hasta)
		delta += text.LongitudUTF16(c.Texto) - (c.Hasta - c.Desde)
	}
	i, _ := text.BytesDesdeUTF16(antes, desde)
	j, _ := text.BytesDesdeUTF16(antes, hasta)
	k, _ := text.BytesDesdeUTF16(despues, hasta+delta)
	if antes[:i] != despues[:i] || antes[j:] != despues[k:] {
		t.Errorf("el texto fuera de los cambios varió")
	}
}

func editar(t *testing.T, fuente string, op Edicion) (string, Resultado) {
	t.Helper()
	m, _ := analizar(t, fuente)
	r, err := Editar(fuente, m, op)
	if err != nil {
		t.Fatalf("%s: %v", op.Operacion, err)
	}
	nueva := aplicar(t, fuente, r.Cambios)
	fueraIgual(t, fuente, nueva, r.Cambios)
	return nueva, r
}

func TestMatrizPublicada(t *testing.T) {
	m := Matriz()
	estado := map[Operacion]Capacidad{}
	for _, c := range m {
		estado[c.Operacion] = c
	}
	casos := map[Operacion]EstadoOperacion{
		OpMover: Admitida, OpRedimensionar: Admitida, OpEstilo: Admitida, OpRenombrar: Admitida,
		OpCrearTarea: Admitida, OpCrearEvento: Admitida, OpCrearCompuerta: Admitida, OpCrearFlujo: Admitida,
		OpBorrar: AdmitidaConDiferencias, OpEditarEjecutable: NoAdmitida,
	}
	for op, e := range casos {
		if estado[op].Estado != e {
			t.Errorf("%s: %+v", op, estado[op])
		}
	}
	if estado[OpEditarEjecutable].Motivo != "contenido-ejecutable" || len(m) != len(casos) {
		t.Errorf("matriz: %+v", m)
	}
}

const fuenteEdicion = `<?xml version="1.0" encoding="UTF-8"?>
<!-- comentario ñ😀 que debe quedar intacto -->
<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI" xmlns:dc="http://www.omg.org/spec/DD/20100524/DC" xmlns:di="http://www.omg.org/spec/DD/20100524/DI" id="D" targetNamespace="urn:x">
  <bpmn:process id="P" isExecutable="false">
    <bpmn:laneSet id="LS">
      <bpmn:lane id="L1" name="Uno">
        <bpmn:flowNodeRef>A</bpmn:flowNodeRef>
        <bpmn:flowNodeRef>B</bpmn:flowNodeRef>
      </bpmn:lane>
      <bpmn:lane id="L2" name="Dos" />
    </bpmn:laneSet>
    <bpmn:startEvent id="A" name="Inicio" />
    <bpmn:task id="B">
      <bpmn:documentation>Sin nombre</bpmn:documentation>
    </bpmn:task>
    <bpmn:scriptTask id="S" name="Guion" scriptFormat="javascript">
      <bpmn:script>1 + 1</bpmn:script>
    </bpmn:scriptTask>
    <bpmn:sequenceFlow id="F1" sourceRef="A" targetRef="B" />
    <bpmn:sequenceFlow id="F2" sourceRef="B" targetRef="S" />
  </bpmn:process>
  <bpmndi:BPMNDiagram id="Dg">
    <bpmndi:BPMNPlane id="Pl" bpmnElement="P">
      <bpmndi:BPMNShape id="A_di" bpmnElement="A">
        <dc:Bounds x="10" y="20" width="36" height="36" />
      </bpmndi:BPMNShape>
      <bpmndi:BPMNShape id="B_di" bpmnElement="B">
        <dc:Bounds x="100" y="10" width="100" height="80" />
      </bpmndi:BPMNShape>
      <bpmndi:BPMNEdge id="F1_di" bpmnElement="F1">
        <di:waypoint x="46" y="38" />
        <di:waypoint x="100" y="50" />
      </bpmndi:BPMNEdge>
    </bpmndi:BPMNPlane>
  </bpmndi:BPMNDiagram>
</bpmn:definitions>
`

func TestMatrizRenombrar(t *testing.T) {
	nueva, r := editar(t, fuenteEdicion, Edicion{Operacion: OpRenombrar, Elemento: "A", Nombre: `Ya "empezó" & <ok>`})
	if r.RequiereConfirmacion || r.SoloComplemento || len(r.Cambios) != 1 {
		t.Fatalf("resultado: %+v", r)
	}
	m, _ := analizar(t, nueva)
	if e, _ := m.Procesos[0].Elemento("A"); e.Nombre != `Ya "empezó" & <ok>` {
		t.Errorf("nombre: %q", e.Nombre)
	}
	// Un elemento sin atributo name lo recibe.
	nueva, _ = editar(t, fuenteEdicion, Edicion{Operacion: OpRenombrar, Elemento: "B", Nombre: "Bé"})
	m, _ = analizar(t, nueva)
	if e, _ := m.Procesos[0].Elemento("B"); e.Nombre != "Bé" {
		t.Errorf("nombre: %q", e.Nombre)
	}
	// Carril y flujo también se renombran.
	nueva, _ = editar(t, fuenteEdicion, Edicion{Operacion: OpRenombrar, Elemento: "L2", Nombre: "Otro"})
	m, _ = analizar(t, nueva)
	if m.Procesos[0].Carriles[1].Nombre != "Otro" {
		t.Errorf("carril: %+v", m.Procesos[0].Carriles)
	}
}

func TestMatrizMoverConYSinDI(t *testing.T) {
	g := diagrams.Rect{X: 300, Y: 40.5, Ancho: 120, Alto: 90}
	nueva, r := editar(t, fuenteEdicion, Edicion{Operacion: OpMover, Elemento: "B", Geometria: &g})
	if !r.RequiereConfirmacion || r.SoloComplemento {
		t.Fatalf("con DI se escribe en la fuente tras confirmar: %+v", r)
	}
	m, _ := analizar(t, nueva)
	if m.Formas["B"] != g || m.Formas["A"] != (diagrams.Rect{X: 10, Y: 20, Ancho: 36, Alto: 36}) {
		t.Errorf("formas: %+v", m.Formas)
	}
	// S no tiene forma en el DI: solo complemento.
	_, r = editar(t, fuenteEdicion, Edicion{Operacion: OpMover, Elemento: "S", Geometria: &g})
	if !r.SoloComplemento || len(r.Cambios) != 0 {
		t.Errorf("sin DI: %+v", r)
	}
	_, r = editar(t, fuenteEdicion, Edicion{Operacion: OpEstilo, Elemento: "B"})
	if !r.SoloComplemento || len(r.Cambios) != 0 {
		t.Errorf("estilo: %+v", r)
	}
}

func TestMatrizCrear(t *testing.T) {
	nueva, r := editar(t, fuenteEdicion, Edicion{Operacion: OpCrearTarea, ID: "C", Nombre: "Nueva", Tipo: TipoTareaUsuario, Proceso: "P", Carril: "L2"})
	if r.RequiereConfirmacion {
		t.Fatalf("resultado: %+v", r)
	}
	m, diags := analizar(t, nueva)
	if e, ok := m.Procesos[0].Elemento("C"); !ok || e.Tipo != TipoTareaUsuario || e.Nombre != "Nueva" || e.Carril != "L2" {
		t.Errorf("C: %+v (%v)", e, codigos(diags))
	}
	nueva, _ = editar(t, nueva, Edicion{Operacion: OpCrearEvento, ID: "Z", Tipo: TipoEventoFin, Proceso: "P"})
	nueva, _ = editar(t, nueva, Edicion{Operacion: OpCrearCompuerta, ID: "G", Tipo: TipoCompuertaParalela, Proceso: "P", Carril: "L1"})
	nueva, _ = editar(t, nueva, Edicion{Operacion: OpCrearFlujo, ID: "F9", Nombre: "sí", Origen: "G", Destino: "Z"})
	m, diags = analizar(t, nueva)
	p := m.Procesos[0]
	if e, _ := p.Elemento("Z"); e.Tipo != TipoEventoFin || e.Carril != "" {
		t.Errorf("Z: %+v", e)
	}
	if e, _ := p.Elemento("G"); e.Carril != "L1" {
		t.Errorf("G: %+v", e)
	}
	if f, ok := p.Flujo("F9"); !ok || f.Origen != "G" || f.Destino != "Z" || f.Nombre != "sí" {
		t.Errorf("F9: %+v", f)
	}
	if slices.Contains(codigos(diags), CodigoRamaSinDestino) || slices.Contains(codigos(diags), CodigoXMLNoValido) {
		t.Errorf("diagnósticos: %v", codigos(diags))
	}
}

func TestMatrizBorrar(t *testing.T) {
	nueva, r := editar(t, fuenteEdicion, Edicion{Operacion: OpBorrar, Elemento: "B"})
	if !r.RequiereConfirmacion {
		t.Fatal("el borrado exige confirmar con diferencias")
	}
	m, diags := analizar(t, nueva)
	p := m.Procesos[0]
	if _, ok := p.Elemento("B"); ok {
		t.Error("B sigue")
	}
	// Se borran también sus flujos, su referencia en el carril y su DI.
	if len(p.Flujos) != 0 || slices.Contains(p.Carriles[0].Elementos, "B") || strings.Contains(nueva, `"B_di"`) || strings.Contains(nueva, `"F1_di"`) {
		t.Errorf("restos: %+v\n%s", p, nueva)
	}
	if len(diags) != 1 || diags[0].Codigo != CodigoNoSeEjecuta {
		t.Errorf("diagnósticos: %v", codigos(diags))
	}
	if !strings.Contains(nueva, "<!-- comentario ñ😀 que debe quedar intacto -->") {
		t.Error("se perdió el comentario")
	}
	// Borrar un flujo.
	nueva, _ = editar(t, fuenteEdicion, Edicion{Operacion: OpBorrar, Elemento: "F2"})
	m, _ = analizar(t, nueva)
	if _, ok := m.Procesos[0].Flujo("F2"); ok || len(m.Procesos[0].Flujos) != 1 {
		t.Errorf("flujos: %+v", m.Procesos[0].Flujos)
	}
}

func TestMatrizRechazos(t *testing.T) {
	m, _ := analizar(t, fuenteEdicion)
	casos := []struct {
		op     Edicion
		codigo string
	}{
		{Edicion{Operacion: OpEditarEjecutable, Elemento: "S"}, CodigoEdicionNoAdmitida},
		{Edicion{Operacion: OpRenombrar, Elemento: "NoExiste", Nombre: "x"}, CodigoEdicionNoValida},
		{Edicion{Operacion: OpCrearTarea, ID: "A", Proceso: "P", Tipo: TipoTarea}, CodigoEdicionNoValida},
		{Edicion{Operacion: OpCrearTarea, ID: "con espacio", Proceso: "P", Tipo: TipoTarea}, CodigoEdicionNoValida},
		{Edicion{Operacion: OpCrearTarea, ID: "X", Proceso: "P", Tipo: TipoTareaScript}, CodigoEdicionNoAdmitida},
		{Edicion{Operacion: OpCrearEvento, ID: "X", Proceso: "P", Tipo: TipoTarea}, CodigoEdicionNoValida},
		{Edicion{Operacion: OpCrearTarea, ID: "X", Proceso: "NoExiste", Tipo: TipoTarea}, CodigoEdicionNoValida},
		{Edicion{Operacion: OpCrearFlujo, ID: "F9", Origen: "A", Destino: "NoExiste"}, CodigoEdicionNoValida},
		{Edicion{Operacion: OpMover, Elemento: "A"}, CodigoEdicionNoValida},
		{Edicion{Operacion: "inventada"}, CodigoEdicionNoAdmitida},
	}
	for _, c := range casos {
		if _, err := Editar(fuenteEdicion, m, c.op); !validation.Es(err, c.codigo) {
			t.Errorf("%+v: error = %v", c.op, err)
		}
	}
	// Una fuente rechazada o cambiada respecto del modelo no se edita.
	if _, err := Editar(fuenteEdicion, nil, Edicion{Operacion: OpRenombrar, Elemento: "A", Nombre: "x"}); !validation.Es(err, CodigoEdicionNoValida) {
		t.Errorf("sin modelo: %v", err)
	}
}

func TestMatrizTextual(t *testing.T) {
	f := corpus(t, "texto/pedido.bpmn")
	nueva, _ := editar(t, f, Edicion{Operacion: OpRenombrar, Elemento: "gw", Nombre: "¿Queda?"})
	m, _ := analizar(t, nueva)
	if e, _ := m.Procesos[0].Elemento("gw"); e.Nombre != "¿Queda?" || e.Carril != "Ventas" {
		t.Errorf("gw: %+v", e)
	}
	nueva, _ = editar(t, f, Edicion{Operacion: OpCrearTarea, ID: "cobrar", Nombre: "Cobrar", Tipo: TipoTareaServicio, Carril: "Cliente"})
	nueva, _ = editar(t, nueva, Edicion{Operacion: OpCrearEvento, ID: "suelto", Tipo: TipoEventoInicio})
	nueva, _ = editar(t, nueva, Edicion{Operacion: OpCrearFlujo, Origen: "pagar", Destino: "cobrar", Nombre: "ok"})
	m, diags := analizar(t, nueva)
	p := m.Procesos[0]
	if e, _ := p.Elemento("cobrar"); e.Tipo != TipoTareaServicio || e.Carril != "Cliente" {
		t.Errorf("cobrar: %+v", e)
	}
	if e, _ := p.Elemento("suelto"); e.Tipo != TipoEventoInicio || e.Carril != "" {
		t.Errorf("suelto: %+v", e)
	}
	if fl, ok := p.Flujo("pagar->cobrar"); !ok || fl.Nombre != "ok" {
		t.Errorf("flujo: %+v", p.Flujos)
	}
	if len(diags) != 0 {
		t.Errorf("diagnósticos: %v", codigos(diags))
	}
	nueva, r := editar(t, f, Edicion{Operacion: OpBorrar, Elemento: "gw"})
	m, _ = analizar(t, nueva)
	if !r.RequiereConfirmacion || strings.Contains(nueva, "gw") || len(m.Procesos[0].Flujos) != 3 {
		t.Errorf("borrar:\n%s", nueva)
	}
	nueva, _ = editar(t, f, Edicion{Operacion: OpBorrar, Elemento: "gw->enviar"})
	if strings.Contains(nueva, "gw -> enviar") || !strings.Contains(nueva, "gw -> agotado") {
		t.Errorf("borrar flujo:\n%s", nueva)
	}
	_, r = editar(t, f, Edicion{Operacion: OpMover, Elemento: "gw", Geometria: &diagrams.Rect{}})
	if !r.SoloComplemento {
		t.Errorf("mover textual: %+v", r)
	}
}

// 010 T023 · Varias formas a la vez: se escriben sus Bounds, el extremo de las
// aristas que las tocan y su etiqueta; nada más cambia.
func TestEditarGeometria(t *testing.T) {
	m, _ := analizar(t, fuenteEdicion)
	a := diagrams.Rect{X: 30, Y: 60, Ancho: 72, Alto: 72}
	b := diagrams.Rect{X: 300, Y: 10, Ancho: 100, Alto: 80}
	r, sin, err := EditarGeometria(fuenteEdicion, m, []GeometriaForma{{"A", a}, {"B", b}, {"S", b}})
	if err != nil {
		t.Fatal(err)
	}
	if !r.RequiereConfirmacion || r.SoloComplemento || !slices.Equal(sin, []string{"S"}) {
		t.Fatalf("resultado %+v, sin forma %v", r, sin)
	}
	nueva := aplicar(t, fuenteEdicion, r.Cambios)
	want := strings.NewReplacer(
		`<dc:Bounds x="10" y="20" width="36" height="36" />`, `<dc:Bounds x="30" y="60" width="72" height="72" />`,
		`<dc:Bounds x="100" y="10" width="100" height="80" />`, `<dc:Bounds x="300" y="10" width="100" height="80" />`,
		// A escala al doble: (46,38) era el centro del lado derecho; B se desplaza 200.
		`<di:waypoint x="46" y="38" />`, `<di:waypoint x="102" y="96" />`,
		`<di:waypoint x="100" y="50" />`, `<di:waypoint x="300" y="50" />`,
	).Replace(fuenteEdicion)
	if nueva != want {
		t.Errorf("fuente:\n%s", nueva)
	}
	// Sin cambios de geometría no se toca la fuente.
	r, _, err = EditarGeometria(fuenteEdicion, m, []GeometriaForma{{"A", diagrams.Rect{X: 10, Y: 20, Ancho: 36, Alto: 36}}})
	if err != nil || !r.SoloComplemento || len(r.Cambios) != 0 {
		t.Errorf("sin cambios: %+v %v", r, err)
	}
	// Una geometría no válida o un elemento desconocido fallan sin cambios.
	for _, g := range []GeometriaForma{{"A", diagrams.Rect{X: math.NaN()}}, {"A", diagrams.Rect{Ancho: -1}}, {"Z", a}} {
		if r, _, err = EditarGeometria(fuenteEdicion, m, []GeometriaForma{g}); err == nil || len(r.Cambios) != 0 {
			t.Errorf("%+v: %+v %v", g, r, err)
		}
	}
}
