package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/history"
	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

// ajuste y regla del escenario CA-044: la regla pone fondo y borde azules; el
// ajuste manual pone el fondo rojo.
var (
	estiloAzul = EstiloDTO{ID: "azul", Nombre: "Azul", Propiedades: map[string]string{"relleno": "#3A6FB5", "borde": "#4A7BC0"}}
	reglaAzul  = ReglaDTO{Orden: 1, Condicion: CondicionDTO{Campo: "esquema", Valor: "ventas"}, Estilo: "azul"}
)

// escenarioArchivo abre el documento de un proyecto de prueba, que tiene
// archivo, y devuelve la ruta de su fuente y del complemento.
func escenarioArchivo(t *testing.T) (*lienzoPrueba, string, string) {
	t.Helper()
	e := nuevo002(t, motorLienzo{})
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	fake := &distribuidorFalso{}
	d := &Dependencias{Nucleo: e.n, Distribuidor: fake}
	l := &lienzoPrueba{entorno002: e, comp: NuevoComplemento(d), dist: NuevoDistribucion(d), fake: fake, doc: doc}
	fuente := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	return l, fuente, fuente + ".diagramas.json"
}

func aplicar(t *testing.T, l *lienzoPrueba, grupo string, cambios ...CambioVisualDTO) RevisionVisualDTO {
	t.Helper()
	c, err := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	r, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: c.RevisionVisual, Grupo: grupo, Cambios: cambios})
	if err != nil {
		t.Fatalf("AplicarCambiosVisuales(%s): %v", grupo, err)
	}
	return r
}

func resolver(t *testing.T, l *lienzoPrueba, vista, elemento string) map[string]ValorResueltoDTO {
	t.Helper()
	vs, err := l.comp.ResolverEstilo(ResolverEstiloDTO{DocumentoID: l.doc.ID, VistaID: vista, ElementoID: elemento})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]ValorResueltoDTO{}
	for _, v := range vs {
		out[v.Propiedad] = v
	}
	return out
}

func fuenteYRevision(t *testing.T, l *lienzoPrueba, ruta string) ([]byte, string, int64) {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	i, err := l.n.docs.Instantanea(l.doc.ID)
	if err != nil {
		t.Fatal(err)
	}
	return b, i.Texto, i.Revision
}

// CA-043 y CA-044 (UI-TEST-029): estilos y posiciones no tocan la fuente; el
// fondo manual prevalece y el borde sigue siendo el de la regla; quitar el
// ajuste recupera el fondo de la regla.
func TestComplementoEstilosNoTocanLaFuenteYRespetanLaPrecedencia(t *testing.T) {
	l, fuente, sidecar := escenarioArchivo(t)
	archivo0, texto0, rev0 := fuenteYRevision(t, l, fuente)
	id := "tabla:ventas.pedidos"
	x, y := 120.0, 80.0

	r := aplicar(t, l, "g1",
		CambioVisualDTO{Tipo: "definir-estilo", Estilo: &estiloAzul},
		CambioVisualDTO{Tipo: "definir-regla", Regla: &reglaAzul},
		CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x, Y: &y},
		CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#C0453F"},
	)
	if r.RevisionVisual != 1 {
		t.Fatalf("revisión visual: %+v", r)
	}
	v := resolver(t, l, "", id)
	if v["relleno"].Valor != "#C0453F" || v["relleno"].Origen != "manual" {
		t.Fatalf("fondo: %+v", v["relleno"])
	}
	if v["borde"].Valor != "#4A7BC0" || v["borde"].Origen != "regla" || v["borde"].Referencia != "azul" {
		t.Fatalf("borde: %+v", v["borde"])
	}
	// Un elemento de otro esquema no recibe la regla.
	if o := resolver(t, l, "", "tabla:otro.cosas"); o["borde"].Origen == "regla" {
		t.Fatalf("la regla no coincide con otro esquema: %+v", o["borde"])
	}

	// La fuente, byte a byte y en memoria, no cambió (CA-043).
	archivo1, texto1, rev1 := fuenteYRevision(t, l, fuente)
	if !bytes.Equal(archivo0, archivo1) || texto0 != texto1 || rev0 != rev1 {
		t.Fatalf("la fuente cambió: revisión %d → %d", rev0, rev1)
	}
	// El complemento se escribe junto a la fuente, no dentro.
	crudo, err := os.ReadFile(sidecar)
	if err != nil || !strings.Contains(string(crudo), "tabla:ventas.pedidos") {
		t.Fatalf("complemento %s: %v %q", sidecar, err, crudo)
	}

	// Quitar el ajuste manual recupera el azul de la regla.
	cr, err := l.comp.QuitarAjuste(QuitarAjusteDTO{DocumentoID: l.doc.ID, ElementoID: id, Propiedad: "relleno"})
	if err != nil || cr.RevisionVisual != 2 {
		t.Fatalf("QuitarAjuste: %+v %v", cr, err)
	}
	v = resolver(t, l, "", id)
	if v["relleno"].Valor != "#3A6FB5" || v["relleno"].Origen != "regla" {
		t.Fatalf("tras quitar: %+v", v["relleno"])
	}
	archivo2, _, rev2 := fuenteYRevision(t, l, fuente)
	if !bytes.Equal(archivo0, archivo2) || rev2 != rev0 {
		t.Fatal("la fuente cambió al quitar el ajuste")
	}
}

// UI-TEST-030: un color libre sin contraste se rechaza con explicación y no
// deja rastro; los tokens se aceptan.
func TestComplementoRechazaColorSinContraste(t *testing.T) {
	l, _, sidecar := escenarioArchivo(t)
	id := "tabla:ventas.pedidos"
	c, _ := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	_, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: c.RevisionVisual, Grupo: "g",
		Cambios: []CambioVisualDTO{{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#F0EFEC"}}})
	ve, ok := errors.AsType[*validation.Error](err)
	if !ok || ve.Codigo != styles.CodigoColorSinContraste {
		t.Fatalf("se esperaba %s, hay %v", styles.CodigoColorSinContraste, err)
	}
	if ve.Parametros["relacion"] == "" || ve.Parametros["minimo"] != "3" {
		t.Fatalf("falta la explicación (contraste obtenido y exigido): %v", ve.Parametros)
	}
	after, _ := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if after.RevisionVisual != c.RevisionVisual || len(after.Elementos) != 0 {
		t.Fatalf("un rechazo no deja rastro: %+v", after)
	}
	if _, err = os.Stat(sidecar); err == nil {
		t.Fatal("no debe escribirse el complemento tras un rechazo")
	}
	// Un color mal formado y un estilo con color sin contraste también se rechazan.
	if _, err = l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, Grupo: "g", Cambios: []CambioVisualDTO{{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#GGG"}}}); !validation.Es(err, styles.CodigoColorInvalido) {
		t.Fatalf("color inválido: %v", err)
	}
	malo := EstiloDTO{ID: "claro", Nombre: "Claro", Propiedades: map[string]string{"relleno": "#FFFFFF"}}
	if _, err = l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, Grupo: "g", Cambios: []CambioVisualDTO{{Tipo: "definir-estilo", Estilo: &malo}}}); !validation.Es(err, styles.CodigoColorSinContraste) {
		t.Fatalf("estilo sin contraste: %v", err)
	}
	// Un token de categoría se acepta sin validar.
	aplicar(t, l, "ok", CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "token:cat-1"})
}

func TestComplementoRevisionObsoletaYEntradasNoValidas(t *testing.T) {
	l, _, _ := escenarioArchivo(t)
	id := "tabla:ventas.pedidos"
	x, y := 1.0, 2.0
	aplicar(t, l, "g1", CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x, Y: &y})
	// Con la base antigua (0) se rechaza (CMP-REVISION-OBSOLETA).
	_, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: 0, Grupo: "g2",
		Cambios: []CambioVisualDTO{{Tipo: "posicion", ElementoID: id, X: &x, Y: &y}}})
	if !validation.Es(err, CodigoComplementoRevisionObsoleta) {
		t.Fatalf("revisión antigua: %v", err)
	}
	nan := math.Inf(1)
	casos := map[string]struct {
		cambio CambioVisualDTO
		codigo string
	}{
		"id sin tipo":                {CambioVisualDTO{Tipo: "posicion", ElementoID: "sin-prefijo", X: &x, Y: &y}, CodigoComplementoElementoDesconocido},
		"id vacío":                   {CambioVisualDTO{Tipo: "posicion", X: &x, Y: &y}, CodigoComplementoElementoDesconocido},
		"tipo de cambio":             {CambioVisualDTO{Tipo: "teletransportar", ElementoID: id}, CodigoComplementoSolicitudNoValida},
		"posición sin y":             {CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x}, CodigoComplementoSolicitudNoValida},
		"posición no finita":         {CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &nan, Y: &y}, CodigoComplementoSolicitudNoValida},
		"tamaño no positivo":         {CambioVisualDTO{Tipo: "tamano", ElementoID: id, Ancho: new(0.0), Alto: new(10.0)}, CodigoComplementoSolicitudNoValida},
		"propiedad":                  {CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "Con Espacios", Valor: "1"}, CodigoComplementoSolicitudNoValida},
		"valor demasiado largo":      {CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "texto", Valor: strings.Repeat("a", 500)}, CodigoComplementoSolicitudNoValida},
		"estilo ausente":             {CambioVisualDTO{Tipo: "definir-estilo"}, CodigoComplementoSolicitudNoValida},
		"regla a estilo inexistente": {CambioVisualDTO{Tipo: "definir-regla", Regla: &ReglaDTO{Orden: 1, Condicion: CondicionDTO{Campo: "tipo", Valor: "tabla"}, Estilo: "nada"}}, CodigoComplementoSolicitudNoValida},
		"condición":                  {CambioVisualDTO{Tipo: "definir-regla", Regla: &ReglaDTO{Orden: 1, Condicion: CondicionDTO{Campo: "color", Valor: "x"}, Estilo: "azul"}}, CodigoComplementoSolicitudNoValida},
	}
	for nombre, c := range casos {
		_, errC := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: 1, Grupo: "g", Cambios: []CambioVisualDTO{c.cambio}})
		if !validation.Es(errC, c.codigo) {
			t.Errorf("%s: se esperaba %s, hay %v", nombre, c.codigo, errC)
		}
	}
	// Sin grupo o con demasiados cambios.
	if _, err = l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: 1}); !validation.Es(err, CodigoComplementoSolicitudNoValida) {
		t.Fatalf("sin cambios ni grupo: %v", err)
	}
	muchos := slices.Repeat([]CambioVisualDTO{{Tipo: "fijado", ElementoID: id, Fijado: new(true)}}, maxCambiosVisuales+1)
	if _, err = l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, RevisionVisualBase: 1, Grupo: "g", Cambios: muchos}); !validation.Es(err, CodigoComplementoSolicitudNoValida) {
		t.Fatalf("tope de cambios: %v", err)
	}
	// Documento desconocido.
	if _, err = l.comp.Obtener(RefComplementoDTO{DocumentoID: "no-existe"}); err == nil {
		t.Fatal("un documento desconocido debe fallar")
	}
	// Tras todos los rechazos el estado sigue siendo el de la revisión 1.
	if c, _ := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID}); c.RevisionVisual != 1 {
		t.Fatalf("los rechazos no deben avanzar la revisión: %+v", c)
	}
}

// R-005: un cambio visual se registra en el mismo historial de 002 con
// origen = lienzo y la huella canónica del complemento; deshacer y rehacer
// recorren esos estados.
func TestComplementoHistorialCompartidoDeshacerYRehacer(t *testing.T) {
	l, _, sidecar := escenarioArchivo(t)
	id := "tabla:ventas.pedidos"
	x1, y1, x2, y2 := 10.0, 20.0, 30.0, 40.0
	aplicar(t, l, "mover-1", CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x1, Y: &y1})
	aplicar(t, l, "mover-2", CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x2, Y: &y2})

	e, err := l.n.hist.Actual(t.Context(), l.doc.ID, history.AmbitoComplemento)
	if err != nil {
		t.Fatal(err)
	}
	if e.Origen != "lienzo" || e.Grupo != "mover-2" || e.HuellaComplemento == "" || e.Ambito != history.AmbitoComplemento {
		t.Fatalf("entrada del historial: %+v", e)
	}
	// Los datos del paso son el complemento serializado.
	if !bytes.Equal(bytes.TrimSpace(e.Datos), bytes.TrimSpace(mustLeer(t, sidecar))) {
		t.Fatalf("los datos del historial no coinciden con el complemento escrito:\n%s\n%s", e.Datos, mustLeer(t, sidecar))
	}

	r, err := l.comp.Deshacer(RefComplementoDTO{DocumentoID: l.doc.ID})
	if err != nil || r.RevisionVisual != 3 {
		t.Fatalf("Deshacer: %+v %v", r, err)
	}
	if p := l.posiciones(t)[id]; p.X != x1 || p.Y != y1 {
		t.Fatalf("tras deshacer: %+v", p)
	}
	if _, err = l.comp.Deshacer(RefComplementoDTO{DocumentoID: l.doc.ID}); err != nil {
		t.Fatal(err)
	}
	if len(l.posiciones(t)) != 0 {
		t.Fatalf("tras deshacer dos veces no queda posición: %v", l.posiciones(t))
	}
	if _, err = l.comp.Deshacer(RefComplementoDTO{DocumentoID: l.doc.ID}); !validation.Es(err, history.CodigoSinHistorial) {
		t.Fatalf("sin más pasos: %v", err)
	}
	if _, err = l.comp.Rehacer(RefComplementoDTO{DocumentoID: l.doc.ID}); err != nil {
		t.Fatal(err)
	}
	if p := l.posiciones(t)[id]; p.X != x1 || p.Y != y1 {
		t.Fatalf("tras rehacer: %+v", p)
	}
	// El archivo en disco sigue al estado vigente.
	if !strings.Contains(string(mustLeer(t, sidecar)), `"x": 10`) {
		t.Fatalf("el complemento no sigue al estado: %s", mustLeer(t, sidecar))
	}
}

func mustLeer(t *testing.T, ruta string) []byte {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// CA-LIENZO-01: al reabrir se recuperan posiciones y estilos; lo que el
// producto no conoce se conserva.
func TestComplementoPersisteYConservaLoDesconocido(t *testing.T) {
	l, _, sidecar := escenarioArchivo(t)
	inicial := `{"formato":1,"posiciones":{"tabla:ventas.clientes":{"x":5,"y":6,"nota":"conservar"}},"estilos":{"tabla:ventas.clientes":{"futuro":true}},"extra":{"a":1}}`
	if err := os.WriteFile(sidecar, []byte(inicial), 0o600); err != nil {
		t.Fatal(err)
	}
	id := "tabla:ventas.pedidos"
	x, y := 7.0, 9.0
	aplicar(t, l, "g1",
		CambioVisualDTO{Tipo: "definir-estilo", Estilo: &estiloAzul},
		CambioVisualDTO{Tipo: "posicion", ElementoID: id, X: &x, Y: &y},
		CambioVisualDTO{Tipo: "tamano", ElementoID: id, Ancho: new(300.0), Alto: new(120.0)},
		CambioVisualDTO{Tipo: "fijado", ElementoID: id, Fijado: new(true)},
		CambioVisualDTO{Tipo: "asignar-estilo", ElementoID: id, EstiloID: "azul"},
	)
	// Reabrir: un servicio nuevo lee el archivo.
	d := &Dependencias{Nucleo: l.n, Distribuidor: l.fake}
	otro := NuevoComplemento(d)
	c, err := otro.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	porID := map[string]ElementoVisualDTO{}
	for _, e := range c.Elementos {
		porID[e.ID] = e
	}
	p := porID[id]
	if p.X == nil || *p.X != 7 || *p.Y != 9 || *p.Ancho != 300 || *p.Alto != 120 || !p.Fijado || p.Estilo != "azul" {
		t.Fatalf("elemento reabierto: %+v", p)
	}
	if cl := porID["tabla:ventas.clientes"]; cl.X == nil || *cl.X != 5 {
		t.Fatalf("lo anterior debe seguir ahí: %+v", cl)
	}
	if len(c.Estilos) != 1 || c.Estilos[0].ID != "azul" {
		t.Fatalf("estilos: %+v", c.Estilos)
	}
	var doc map[string]json.RawMessage
	if err = json.Unmarshal(mustLeer(t, sidecar), &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["extra"]; !ok {
		t.Fatalf("se perdió la clave desconocida de la raíz: %s", mustLeer(t, sidecar))
	}
	if !strings.Contains(string(mustLeer(t, sidecar)), `"nota": "conservar"`) || !strings.Contains(string(mustLeer(t, sidecar)), `"futuro": true`) {
		t.Fatalf("se perdieron propiedades desconocidas: %s", mustLeer(t, sidecar))
	}
}

// Un complemento ilegible se informa y no se sobrescribe.
func TestComplementoIlegibleNoSeSobrescribe(t *testing.T) {
	l, _, sidecar := escenarioArchivo(t)
	if err := os.WriteFile(sidecar, []byte(`{"formato":1,"posiciones":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID}); !validation.Es(err, CodigoComplementoIlegible) {
		t.Fatalf("Obtener: %v", err)
	}
	x, y := 1.0, 1.0
	_, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, Grupo: "g", Cambios: []CambioVisualDTO{{Tipo: "posicion", ElementoID: "tabla:a.b", X: &x, Y: &y}}})
	if !validation.Es(err, CodigoComplementoIlegible) {
		t.Fatalf("Aplicar: %v", err)
	}
	if string(mustLeer(t, sidecar)) != `{"formato":1,"posiciones":` {
		t.Fatal("el complemento ilegible no debe sobrescribirse")
	}
	// Un formato posterior tampoco se reescribe.
	if err = os.WriteFile(sidecar, []byte(`{"formato":9,"posiciones":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	l2 := NuevoComplemento(&Dependencias{Nucleo: l.n})
	if _, err = l2.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, Grupo: "g", Cambios: []CambioVisualDTO{{Tipo: "posicion", ElementoID: "tabla:a.b", X: &x, Y: &y}}}); err == nil {
		t.Fatal("un formato posterior no debe reescribirse")
	}
	if string(mustLeer(t, sidecar)) != `{"formato":9,"posiciones":{}}` {
		t.Fatal("el formato posterior no debe sobrescribirse")
	}
}

// CA-044a: el ajuste manual de una vista precede al del modelo y no cambia
// el de las demás; quitarlo recupera el valor vigente.
func TestComplementoAjusteDeVista(t *testing.T) {
	l, _, _ := escenarioArchivo(t)
	id := "tabla:ventas.pedidos"
	aplicar(t, l, "base",
		CambioVisualDTO{Tipo: "definir-estilo", Estilo: &estiloAzul},
		CambioVisualDTO{Tipo: "asignar-estilo", ElementoID: id, EstiloID: "azul"},
	)
	c, _ := l.comp.Obtener(RefComplementoDTO{DocumentoID: l.doc.ID})
	if _, err := l.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: l.doc.ID, VistaID: "resumen", RevisionVisualBase: c.RevisionVisual, Grupo: "vista",
		Cambios: []CambioVisualDTO{{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#C0453F"}}}); err != nil {
		t.Fatal(err)
	}
	if v := resolver(t, l, "resumen", id)["relleno"]; v.Valor != "#C0453F" || v.Origen != "vista" {
		t.Fatalf("en la vista: %+v", v)
	}
	if v := resolver(t, l, "", id)["relleno"]; v.Valor != "#3A6FB5" || v.Origen != "estilo" {
		t.Fatalf("fuera de la vista: %+v", v)
	}
	// Cambiar el estilo del modelo: la vista conserva el suyo y la otra muestra el nuevo.
	nuevo := EstiloDTO{ID: "azul", Nombre: "Azul", Propiedades: map[string]string{"relleno": "#2E7A4C"}}
	aplicar(t, l, "cambio", CambioVisualDTO{Tipo: "definir-estilo", Estilo: &nuevo})
	if v := resolver(t, l, "resumen", id)["relleno"]; v.Valor != "#C0453F" {
		t.Fatalf("la vista personalizada conserva su color: %+v", v)
	}
	if v := resolver(t, l, "", id)["relleno"]; v.Valor != "#2E7A4C" {
		t.Fatalf("el modelo muestra el nuevo: %+v", v)
	}
	// Un ajuste manual del modelo no gana a la vista; quitar el de la vista deja el del modelo.
	aplicar(t, l, "manual", CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#A855A0"})
	if v := resolver(t, l, "resumen", id)["relleno"]; v.Origen != "vista" {
		t.Fatalf("la vista precede al manual del modelo: %+v", v)
	}
	if _, err := l.comp.QuitarAjuste(QuitarAjusteDTO{DocumentoID: l.doc.ID, VistaID: "resumen", ElementoID: id, Propiedad: "relleno"}); err != nil {
		t.Fatal(err)
	}
	if v := resolver(t, l, "resumen", id)["relleno"]; v.Valor != "#A855A0" || v.Origen != "manual" {
		t.Fatalf("tras quitar el de la vista: %+v", v)
	}
}

// Restablecer formato quita todos los ajustes manuales del elemento y se deshace.
func TestComplementoRestablecerFormato(t *testing.T) {
	l, _, _ := escenarioArchivo(t)
	id := "tabla:ventas.pedidos"
	aplicar(t, l, "a",
		CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#C0453F"},
		CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "borde", Valor: "#3A6FB5"},
	)
	aplicar(t, l, "b", CambioVisualDTO{Tipo: "restablecer", ElementoID: id})
	if v := resolver(t, l, "", id); v["relleno"].Origen == "manual" || v["borde"].Origen == "manual" {
		t.Fatalf("quedan ajustes: %+v", v)
	}
	if _, err := l.comp.Deshacer(RefComplementoDTO{DocumentoID: l.doc.ID}); err != nil {
		t.Fatal(err)
	}
	if v := resolver(t, l, "", id); v["relleno"].Origen != "manual" || v["borde"].Origen != "manual" {
		t.Fatalf("deshacer devuelve los ajustes: %+v", v)
	}
}

func TestComplementoRechazaCamposDesconocidosYDocumentosDeSoloLectura(t *testing.T) {
	var a AplicarCambiosVisualesDTO
	if err := a.UnmarshalJSON([]byte(`{"documentoId":"d","grupo":"g","cambios":[{"tipo":"fijado","elementoId":"tabla:a.b","fijado":true,"x2":1}]}`)); err == nil {
		t.Fatal("un campo desconocido anidado debe rechazarse (VAL-002)")
	}
	if err := a.UnmarshalJSON([]byte(`{"documentoId":"d","grupo":"g","revisionVisualBase":2,"cambios":[{"tipo":"fijado","elementoId":"tabla:a.b","fijado":true}]}`)); err != nil || a.RevisionVisualBase != 2 {
		t.Fatalf("entrada válida: %+v %v", a, err)
	}
	for _, d := range []interface{ UnmarshalJSON([]byte) error }{&RefComplementoDTO{}, &ResolverEstiloDTO{}, &QuitarAjusteDTO{}} {
		if err := d.UnmarshalJSON([]byte(`{"documentoId":"d","desconocido":1}`)); err == nil {
			t.Errorf("%T acepta campos desconocidos", d)
		}
	}
	// Un documento de solo lectura no admite cambios visuales.
	e := nuevo002(t, motorLienzo{})
	p := e.abrirVentas(t, false)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil || !doc.SoloLectura {
		t.Fatalf("debía abrirse restringido: %+v %v", doc, err)
	}
	s := NuevoComplemento(&Dependencias{Nucleo: e.n})
	x, y := 1.0, 1.0
	if _, err = s.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: doc.ID, Grupo: "g", Cambios: []CambioVisualDTO{{Tipo: "posicion", ElementoID: "tabla:a.b", X: &x, Y: &y}}}); !validation.Es(err, CodigoComplementoSoloLectura) {
		t.Fatalf("solo lectura: %v", err)
	}
	if _, err = s.Obtener(RefComplementoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatalf("leer en solo lectura sí se puede: %v", err)
	}
}

// 010 T023 · «quitar-geometria» retira posición y tamaño y deja el resto.
func TestComplementoQuitarGeometria(t *testing.T) {
	var e estadoVisual
	e.elementos = map[string]*elementoVisual{}
	x, y := 1.0, 2.0
	e.elementos["nodo:A"] = &elementoVisual{x: &x, y: &y, ancho: &x, alto: &y, fijado: true}
	if err := e.aplicarCambio("", CambioVisualDTO{Tipo: "quitar-geometria", ElementoID: "nodo:A"}); err != nil {
		t.Fatal(err)
	}
	el := e.elementos["nodo:A"]
	if el.x != nil || el.y != nil || el.ancho != nil || el.alto != nil || !el.fijado {
		t.Errorf("%+v", el)
	}
}

// 005 RF-154a: con un fondo propio y sin color de texto, Go da la tinta que se
// lee; con texto fijado por la persona, no.
func TestResolverEstiloDaTintaSobreUnFondoPropio(t *testing.T) {
	l, _, _ := escenarioArchivo(t)
	id := "tabla:ventas.pedidos"
	if v := resolver(t, l, "", id); v["tinta"].Valor != "" {
		t.Fatalf("sin ajuste: %+v", v["tinta"])
	}
	aplicar(t, l, "g1", CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "#E000E0"})
	if v := resolver(t, l, "", id); v["tinta"].Valor != "#000000" {
		t.Fatalf("magenta: %+v", v["tinta"])
	}
	aplicar(t, l, "g2", CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "relleno", Valor: "token:cat-0"})
	if v := resolver(t, l, "", id); v["tinta"].Valor != "#FFFFFF|#000000" {
		t.Fatalf("categoría: %+v", v["tinta"])
	}
	aplicar(t, l, "g3", CambioVisualDTO{Tipo: "ajuste", ElementoID: id, Propiedad: "texto", Valor: "#777777"})
	if v := resolver(t, l, "", id); v["tinta"].Valor != "" {
		t.Fatalf("con texto propio: %+v", v["tinta"])
	}
}
