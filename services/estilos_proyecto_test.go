package services

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

const idPedidos = "tabla:ventas.pedidos"

var hechos = EstiloDTO{ID: "e1", Nombre: "Hechos", Propiedades: map[string]string{"relleno": "#3A6FB5"}}

func guardarEstilos(t *testing.T, l *lienzoPrueba, estilos []EstiloDTO, reglas []ReglaEstiloDTO) EstilosDTO {
	t.Helper()
	previo, err := l.comp.Estilos(RefComplementoDTO{DocumentoID: l.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	r, err := l.comp.GuardarEstilos(GuardarEstilosDTO{DocumentoID: l.doc.ID, Huella: previo.Huella, Estilos: estilos, Reglas: reglas})
	if err != nil {
		t.Fatalf("GuardarEstilos: %v", err)
	}
	return r
}

// CA-043b: crear, aplicar, renombrar y borrar un estilo del proyecto sin tocar
// la fuente ni las posiciones; el estilo viaja con la carpeta del proyecto.
func TestEstilosDeProyectoCrearAplicarRenombrarBorrar(t *testing.T) {
	l, fuente, sidecar := escenarioArchivo(t)
	raiz := filepath.Dir(filepath.Dir(fuente))
	antes, _, _ := fuenteYRevision(t, l, fuente)

	r := guardarEstilos(t, l, []EstiloDTO{hechos}, nil)
	if r.Ambito != "proyecto" || len(r.Estilos) != 1 {
		t.Fatalf("estilos: %+v", r)
	}
	archivo := filepath.Join(raiz, "estilos", "estilos.json")
	if _, err := os.Stat(archivo); err != nil {
		t.Fatalf("el estilo no está en el proyecto: %v", err)
	}
	x, y := 10.0, 20.0
	aplicar(t, l, "a", CambioVisualDTO{Tipo: "posicion", ElementoID: idPedidos, X: &x, Y: &y},
		CambioVisualDTO{Tipo: "asignar-estilo", ElementoID: idPedidos, EstiloID: "e1"})
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Valor != "#3A6FB5" || v.Origen != "estilo" || v.Referencia != "e1" {
		t.Fatalf("aplicado: %+v", v)
	}
	renombrado := hechos
	renombrado.Nombre = "Dimensiones"
	if r = guardarEstilos(t, l, []EstiloDTO{renombrado}, nil); r.Estilos[0].Nombre != "Dimensiones" {
		t.Fatalf("renombrar: %+v", r)
	}
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Origen != "estilo" {
		t.Fatalf("renombrar no desasigna: %+v", v)
	}
	// El ajuste manual manda sobre el estilo aplicado.
	aplicar(t, l, "m", CambioVisualDTO{Tipo: "ajuste", ElementoID: idPedidos, Propiedad: "relleno", Valor: "#C0453F"})
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Origen != "manual" {
		t.Fatalf("manual: %+v", v)
	}

	// Portable: otro equipo con la carpeta copiada ve el mismo estilo.
	o, fuenteO, sidecarO := escenarioArchivo(t)
	for desde, hasta := range map[string]string{archivo: filepath.Join(filepath.Dir(filepath.Dir(fuenteO)), "estilos", "estilos.json"), sidecar: sidecarO} {
		datos, err := os.ReadFile(desde)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.MkdirAll(filepath.Dir(hasta), 0o750); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(hasta, datos, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	aplicar(t, o, "q", CambioVisualDTO{Tipo: "quitar-ajuste", ElementoID: idPedidos, Propiedad: "relleno"})
	if v := resolver(t, o, "", idPedidos)["relleno"]; v.Valor != "#3A6FB5" || v.Origen != "estilo" {
		t.Fatalf("en otro equipo: %+v", v)
	}

	guardarEstilos(t, l, nil, nil)
	aplicar(t, l, "q", CambioVisualDTO{Tipo: "quitar-ajuste", ElementoID: idPedidos, Propiedad: "relleno"})
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Origen != "tema" {
		t.Fatalf("borrado: %+v", v)
	}
	c, _ := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if len(c.Elementos) != 1 || c.Elementos[0].X == nil || *c.Elementos[0].X != 10 {
		t.Fatalf("la posición se perdió: %+v", c.Elementos)
	}
	despues, _, _ := fuenteYRevision(t, l, fuente)
	if !bytes.Equal(antes, despues) {
		t.Fatal("la fuente cambió")
	}
}

func TestEstilosDeProyectoRechazosYArchivoHostil(t *testing.T) {
	l, fuente, _ := escenarioArchivo(t)
	ref := RefComplementoDTO{DocumentoID: l.doc.ID}
	archivo := filepath.Join(filepath.Dir(filepath.Dir(fuente)), "estilos", "estilos.json")
	base := guardarEstilos(t, l, []EstiloDTO{hechos}, nil)
	casos := map[string]struct {
		g      GuardarEstilosDTO
		codigo string
	}{
		"huella obsoleta": {GuardarEstilosDTO{Huella: "otra"}, CodigoComplementoRevisionObsoleta},
		"sin contraste":   {GuardarEstilosDTO{Huella: base.Huella, Estilos: []EstiloDTO{{ID: "x", Nombre: "X", Propiedades: map[string]string{"relleno": "#FFFFFF"}}}}, styles.CodigoColorSinContraste},
		"nombre repetido": {GuardarEstilosDTO{Huella: base.Huella, Estilos: []EstiloDTO{hechos, {ID: "e2", Nombre: "hechos"}}}, CodigoComplementoSolicitudNoValida},
		"nombre vacío":    {GuardarEstilosDTO{Huella: base.Huella, Estilos: []EstiloDTO{{ID: "e2"}}}, CodigoComplementoSolicitudNoValida},
		"regla sin estilo": {GuardarEstilosDTO{Huella: base.Huella, Estilos: []EstiloDTO{hechos},
			Reglas: []ReglaEstiloDTO{{Campo: "tipo", Valor: "tabla", Estilo: "nada"}}}, CodigoComplementoSolicitudNoValida},
	}
	for nombre, c := range casos {
		c.g.DocumentoID = l.doc.ID
		if _, err := l.comp.GuardarEstilos(c.g); !validation.Es(err, c.codigo) {
			t.Errorf("%s: se esperaba %s, hay %v", nombre, c.codigo, err)
		}
	}

	// Un valor inyectado a mano no llega al lienzo.
	hostil := `{"formato":"diagramas.estilos","version":1,"estilos":[{"id":"e1","nombre":"H","propiedades":{"relleno":"red;background:url(x)","borde":"token:cat-1"}}],"reglas":[]}`
	if err := os.WriteFile(archivo, []byte(hostil), 0o600); err != nil {
		t.Fatal(err)
	}
	aplicar(t, l, "a", CambioVisualDTO{Tipo: "asignar-estilo", ElementoID: idPedidos, EstiloID: "e1"})
	v := resolver(t, l, "", idPedidos)
	if v["relleno"].Origen != "tema" || v["borde"].Valor != "token:cat-1" {
		t.Fatalf("valor hostil: %+v", v)
	}

	// Un archivo ilegible se avisa, no se pisa y no rompe el lienzo.
	roto := []byte(`{"formato":"diagramas.estilos","version":1,"clave":1}`)
	if err := os.WriteFile(archivo, roto, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.comp.Estilos(ref); !validation.Es(err, CodigoComplementoIlegible) {
		t.Fatalf("ilegible: %v", err)
	}
	if _, err := l.comp.GuardarEstilos(GuardarEstilosDTO{DocumentoID: l.doc.ID}); !validation.Es(err, CodigoComplementoIlegible) {
		t.Fatalf("no debe pisarse: %v", err)
	}
	if quedo, _ := os.ReadFile(archivo); !bytes.Equal(quedo, roto) {
		t.Fatal("el archivo ilegible cambió")
	}
	if resolver(t, l, "", idPedidos)["relleno"].Origen != "tema" {
		t.Fatal("el lienzo debe seguir resolviendo")
	}
	// Recuperación: corregido el archivo, vuelve a funcionar.
	if err := os.Remove(archivo); err != nil {
		t.Fatal(err)
	}
	guardarEstilos(t, l, []EstiloDTO{hechos}, nil)
}

func TestEstilosDeProyectoSinPermisoDeEscritura(t *testing.T) {
	e := nuevo002(t, motorLienzo{})
	p := e.abrirVentas(t, false)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	s := NuevoComplemento(&Dependencias{Nucleo: e.n})
	r, err := s.Estilos(RefComplementoDTO{DocumentoID: doc.ID})
	if err != nil || !r.SoloLectura {
		t.Fatalf("Estilos: %+v %v", r, err)
	}
	_, err = s.GuardarEstilos(GuardarEstilosDTO{DocumentoID: doc.ID, Huella: r.Huella, Estilos: []EstiloDTO{hechos}})
	if !validation.Es(err, CodigoComplementoSoloLectura) {
		t.Fatalf("sin permiso: %v", err)
	}
}

// CA-044b: reglas ordenadas por tipo o «nombre contiene»; gana la primera y el
// ajuste manual manda sobre ellas.
func TestReglasDeProyectoPorTipoYNombreEnOrden(t *testing.T) {
	l, _, _ := escenarioArchivo(t)
	azul := EstiloDTO{ID: "azul", Nombre: "Azul", Propiedades: map[string]string{"relleno": "token:cat-0"}}
	verde := EstiloDTO{ID: "verde", Nombre: "Verde", Propiedades: map[string]string{"relleno": "token:cat-1"}}
	porTipo := ReglaEstiloDTO{Campo: "tipo", Valor: "tabla", Estilo: "azul"}
	porNombre := ReglaEstiloDTO{Campo: "nombre", Valor: "PEDI", Estilo: "verde"}

	guardarEstilos(t, l, []EstiloDTO{azul, verde}, []ReglaEstiloDTO{porTipo, porNombre})
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Valor != "token:cat-0" || v.Origen != "regla" || v.Referencia != "azul" {
		t.Fatalf("primera regla: %+v", v)
	}
	guardarEstilos(t, l, []EstiloDTO{azul, verde}, []ReglaEstiloDTO{porNombre, porTipo})
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Valor != "token:cat-1" || v.Referencia != "verde" {
		t.Fatalf("tras reordenar: %+v", v)
	}
	if v := resolver(t, l, "", "tabla:ventas.clientes")["relleno"]; v.Valor != "token:cat-0" {
		t.Fatalf("el nombre no coincide: %+v", v)
	}
	aplicar(t, l, "m", CambioVisualDTO{Tipo: "ajuste", ElementoID: idPedidos, Propiedad: "relleno", Valor: "token:cat-2"})
	if v := resolver(t, l, "", idPedidos)["relleno"]; v.Valor != "token:cat-2" || v.Origen != "manual" {
		t.Fatalf("manual sobre regla: %+v", v)
	}
	// Un valor vacío coincidiría con todo: se rechaza.
	previo, _ := l.comp.Estilos(RefComplementoDTO{DocumentoID: l.doc.ID})
	_, err := l.comp.GuardarEstilos(GuardarEstilosDTO{DocumentoID: l.doc.ID, Huella: previo.Huella, Estilos: previo.Estilos,
		Reglas: []ReglaEstiloDTO{{Campo: "nombre", Estilo: "azul"}}})
	if !validation.Es(err, CodigoComplementoSolicitudNoValida) {
		t.Fatalf("valor vacío: %v", err)
	}
}
