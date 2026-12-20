package bpmn

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/text"
	"diagramas/internal/xmlsafe"
)

func analizar(t *testing.T, fuente string) (*Modelo, []diagrams.Diagnostico) {
	t.Helper()
	m, d, err := analizadorDePrueba(t).Analizar(t.Context(), fuente)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range d {
		if err := x.Validar(); err != nil {
			t.Fatalf("diagnóstico no válido %+v: %v", x, err)
		}
		if x.Rango != nil && x.Rango.Hasta > text.LongitudUTF16(fuente) {
			t.Fatalf("rango fuera de la fuente: %+v", x)
		}
	}
	return m, d
}

// fragmento devuelve el texto de la fuente en un rango UTF-16.
func fragmento(t *testing.T, fuente string, r diagrams.Rango) string {
	t.Helper()
	i, err := text.BytesDesdeUTF16(fuente, r.Desde)
	if err != nil {
		t.Fatal(err)
	}
	j, err := text.BytesDesdeUTF16(fuente, r.Hasta)
	if err != nil {
		t.Fatal(err)
	}
	return fuente[i:j]
}

func codigos(ds []diagrams.Diagnostico) []string {
	out := []string{}
	for _, d := range ds {
		out = append(out, d.Codigo)
	}
	return out
}

func TestModeloProcesoCarrilesYElementos(t *testing.T) {
	f := corpus(t, "pedido.bpmn")
	m, diags := analizar(t, f)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos: %v", codigos(diags))
	}
	if m.Formato != FormatoXML || len(m.Procesos) != 1 {
		t.Fatalf("modelo: %+v", m)
	}
	p := m.Procesos[0]
	if p.ID != "Proceso_Pedido" || !strings.HasPrefix(fragmento(t, f, p.Rango), `<bpmn:process id="Proceso_Pedido"`) {
		t.Errorf("proceso: %q %q", p.ID, fragmento(t, f, p.Rango))
	}
	if len(p.Carriles) != 2 || p.Carriles[0].ID != "Carril_Ventas" || p.Carriles[0].Nombre != "Ventas" ||
		!slices.Equal(p.Carriles[0].Elementos, []string{"Inicio", "Revisar", "Decision"}) {
		t.Errorf("carriles: %+v", p.Carriles)
	}
	tipos := map[string]Tipo{"Inicio": TipoEventoInicio, "Revisar": TipoTareaUsuario, "Decision": TipoCompuertaExclusiva, "Enviar": TipoTareaServicio, "Fin_Enviado": TipoEventoFin}
	for id, tipo := range tipos {
		e, ok := p.Elemento(id)
		if !ok || e.Tipo != tipo || e.Ejecutable {
			t.Errorf("%s: %+v", id, e)
			continue
		}
		if !strings.Contains(fragmento(t, f, e.Rango), `id="`+id+`"`) {
			t.Errorf("%s: rango %q", id, fragmento(t, f, e.Rango))
		}
	}
	if e, _ := p.Elemento("Decision"); e.Nombre != "¿Hay existencias?" || e.Carril != "Carril_Ventas" || Familia(e.Tipo) != "compuerta" {
		t.Errorf("Decision: %+v", e)
	}
	if e, _ := p.Elemento("Enviar"); e.Carril != "Carril_Almacen" {
		t.Errorf("Enviar: %+v", e)
	}
	if len(p.Flujos) != 5 || p.Flujos[2].ID != "F3" || p.Flujos[2].Origen != "Decision" || p.Flujos[2].Destino != "Enviar" || p.Flujos[2].Nombre != "sí" {
		t.Errorf("flujos: %+v", p.Flujos)
	}
	if len(m.Colaboraciones) != 1 || m.Colaboraciones[0].Participantes[0].Proceso != "Proceso_Pedido" {
		t.Errorf("colaboración: %+v", m.Colaboraciones)
	}
}

func TestModeloRamaSinDestino(t *testing.T) {
	f := corpus(t, "rama-sin-destino.bpmn")
	m, diags := analizar(t, f)
	if m == nil || len(diags) != 1 {
		t.Fatalf("diagnósticos: %v", codigos(diags))
	}
	d := diags[0]
	if d.Codigo != CodigoRamaSinDestino || d.Gravedad != diagrams.Error || d.Clase != diagrams.Semantica || d.Parametros["flujo"] != "F3" {
		t.Fatalf("diagnóstico: %+v", d)
	}
	if got := fragmento(t, f, *d.Rango); !strings.HasPrefix(got, `<bpmn:sequenceFlow id="F3"`) {
		t.Errorf("rango: %q", got)
	}
	fl, ok := m.Procesos[0].Flujo("F3")
	if !ok || fl.Destino != "" || fl.Origen != "Decision" {
		t.Errorf("flujo: %+v", fl)
	}
	// Recuperación: restituir el destino quita el error y conserva el resto.
	arreglada := strings.Replace(f, `sourceRef="Decision" />`, `sourceRef="Decision" targetRef="Fin" />`, 1)
	m2, diags := analizar(t, arreglada)
	if len(diags) != 0 {
		t.Fatalf("tras restituir: %v", codigos(diags))
	}
	if fl, _ := m2.Procesos[0].Flujo("F3"); fl.Destino != "Fin" || len(m2.Procesos[0].Carriles) != 2 {
		t.Errorf("tras restituir: %+v", m2.Procesos[0])
	}
	// Un destino que no existe también es rama sin destino.
	rota := strings.Replace(f, `sourceRef="Decision" />`, `sourceRef="Decision" targetRef="NoExiste" />`, 1)
	if _, diags := analizar(t, rota); !slices.Contains(codigos(diags), CodigoRamaSinDestino) {
		t.Errorf("destino inexistente: %v", codigos(diags))
	}
}

func TestModeloExtensionesYNoAdmitidos(t *testing.T) {
	f := corpus(t, "extensiones.bpmn")
	m, diags := analizar(t, f)
	if len(m.Extensiones) != 2 || m.Extensiones[0].Elemento != "Proceso_Ext" || m.Extensiones[1].Elemento != "Tarea" {
		t.Fatalf("extensiones: %+v", m.Extensiones)
	}
	for _, x := range m.Extensiones {
		if !strings.HasPrefix(fragmento(t, f, x.Rango), "<bpmn:extensionElements>") {
			t.Errorf("extensión: %q", fragmento(t, f, x.Rango))
		}
	}
	if len(diags) != 1 || diags[0].Codigo != CodigoElementoNoAdmitido || diags[0].Gravedad != diagrams.Informacion {
		t.Fatalf("diagnósticos: %+v", diags)
	}
	if got := fragmento(t, f, *diags[0].Rango); got != `<bpmn:elementoInventado id="Raro" />` {
		t.Errorf("rango: %q", got)
	}
	if e, ok := m.Procesos[0].Elemento("Tarea"); !ok || e.Nombre != "Tarea extendida" {
		t.Errorf("Tarea: %+v", e)
	}
}

func TestModeloEjecutable(t *testing.T) {
	f := corpus(t, "ejecutable.bpmn")
	m, diags := analizar(t, f)
	p := m.Procesos[0]
	if e, _ := p.Elemento("Calcular"); !e.Ejecutable || e.Tipo != TipoTareaScript {
		t.Errorf("Calcular: %+v", e)
	}
	if e, _ := p.Elemento("Enlace"); !e.Ejecutable {
		t.Errorf("Enlace: %+v", e)
	}
	if e, _ := p.Elemento("Inicio"); e.Ejecutable {
		t.Errorf("Inicio: %+v", e)
	}
	if fl, _ := p.Flujo("F3"); !fl.Ejecutable || fl.Condicion == nil || fl.Condicion.Lenguaje != "javascript" {
		t.Errorf("F3: %+v", fl)
	}
	var tipos []string
	for _, x := range m.Ejecutables {
		tipos = append(tipos, x.Elemento+":"+string(x.Tipo))
	}
	esperado := []string{"Definiciones_Ejec:importacion", "Calcular:script", "Calcular:script", "Enlace:url-javascript", "F3:expresion"}
	if !slices.Equal(tipos, esperado) {
		t.Errorf("ejecutables: %v", tipos)
	}
	n := 0
	for _, d := range diags {
		if d.Codigo == CodigoNoSeEjecuta {
			n++
			if d.Gravedad != diagrams.Informacion || d.Rango == nil || d.Parametros["tipo"] == "" {
				t.Errorf("diagnóstico: %+v", d)
			}
		}
	}
	if n != len(esperado) || len(diags) != n {
		t.Errorf("diagnósticos: %v", codigos(diags))
	}
	if got := fragmento(t, f, m.Ejecutables[0].Rango); !strings.HasPrefix(got, "<bpmn:import ") {
		t.Errorf("importación: %q", got)
	}
}

func TestModeloColaboracionYSubprocesos(t *testing.T) {
	m, diags := analizar(t, corpus(t, "colaboracion.bpmn"))
	if len(diags) != 0 {
		t.Fatalf("diagnósticos: %v", codigos(diags))
	}
	c := m.Colaboraciones[0]
	if len(c.Participantes) != 2 || len(c.Flujos) != 2 || c.Flujos[1].Destino != "P_Cliente" || c.Flujos[0].Tipo != FlujoMensaje {
		t.Fatalf("colaboración: %+v", c)
	}
	p := m.Procesos[1]
	casos := map[string]struct {
		padre, carril string
		tipo          Tipo
	}{
		"Preparar": {"", "Carril_Atencion", TipoSubproceso},
		"Embalar":  {"Preparar", "", TipoSubproceso},
		"Envolver": {"Embalar", "", TipoTarea},
		"Facturar": {"", "Carril_Caja", TipoTarea},
		"Bifurcar": {"", "Carril_Atencion", TipoCompuertaParalela},
		"Avisar":   {"", "", TipoEventoIntermedio},
		"Retraso":  {"", "", TipoEventoBorde},
	}
	for id, c := range casos {
		e, ok := p.Elemento(id)
		if !ok || e.Padre != c.padre || e.Carril != c.carril || e.Tipo != c.tipo {
			t.Errorf("%s: %+v", id, e)
		}
	}
	if e, _ := p.Elemento("Retraso"); e.Adjunto != "Preparar" || e.Definicion != "TimerEventDefinition" {
		t.Errorf("Retraso: %+v", e)
	}
	if fl, _ := p.Flujo("SF1"); fl.Padre != "Preparar" {
		t.Errorf("SF1: %+v", fl)
	}
	if len(p.Carriles) != 2 || p.Carriles[1].ID != "Carril_Caja" || p.Carriles[1].Padre != "Carril_Atencion" {
		t.Errorf("carriles: %+v", p.Carriles)
	}
}

func TestModeloISO88591(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "corpus", "bpmn", "latin1.bpmn"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := xmlsafe.Decodificar(b)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := analizar(t, s)
	if m.Procesos[0].Nombre != "Almacén y señal" {
		t.Errorf("nombre: %q", m.Procesos[0].Nombre)
	}
}

func TestModeloRechazos(t *testing.T) {
	for n, cod := range map[string]string{"hostil/dtd.bpmn": CodigoDTDRechazada, "hostil/profundidad.bpmn": CodigoTopeSuperado} {
		m, diags := analizar(t, corpus(t, n))
		if m != nil || len(diags) != 1 || diags[0].Codigo != cod {
			t.Errorf("%s: %v", n, codigos(diags))
		}
	}
	// XML bien formado que no es BPMN.
	m, diags := analizar(t, `<otra xmlns="urn:x"/>`)
	if m != nil || len(diags) != 1 || diags[0].Codigo != CodigoXMLNoValido {
		t.Errorf("no BPMN: %v", codigos(diags))
	}
}
