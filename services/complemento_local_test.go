package services

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/preferences"
)

type sueltoPrueba struct {
	*entorno002
	comp  *ComplementoService
	prefs *PreferenciasService
	ruta  string
	doc   DocumentoDTO
}

// escenarioSuelto abre un documento sin proyecto con preferencias reales.
func escenarioSuelto(t *testing.T) *sueltoPrueba {
	t.Helper()
	e := nuevo002(t, motorLienzo{})
	pref, err := preferences.Abrir(context.Background(), filepath.Join(t.TempDir(), "preferencias.db"), e.reloj)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pref.Cerrar() })
	e.n.op.Preferencias = pref
	ruta := filepath.Join(t.TempDir(), "suelto.dbml")
	if err = os.WriteFile(ruta, []byte("Table pedidos {\n  id int\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &Dependencias{Nucleo: e.n, Preferencias: pref}
	s := &sueltoPrueba{entorno002: e, comp: NuevoComplemento(d), prefs: NuevoPreferencias(d), ruta: ruta}
	s.abrir(t)
	return s
}

func (s *sueltoPrueba) abrir(t *testing.T) {
	t.Helper()
	doc, err := s.c.Documentos.Abrir(AbrirDTO{RutaLocal: s.ruta})
	if err != nil {
		t.Fatal(err)
	}
	s.doc = doc
}

// reiniciar olvida el estado en memoria, como al volver a arrancar.
func (s *sueltoPrueba) reiniciar() {
	d := &Dependencias{Nucleo: s.n, Preferencias: s.n.op.Preferencias}
	s.comp, s.prefs = NuevoComplemento(d), NuevoPreferencias(d)
}

func (s *sueltoPrueba) lateral() string { return s.ruta + ".diagramas.json" }

func (s *sueltoPrueba) cambiar(t *testing.T, cambios ...CambioVisualDTO) {
	t.Helper()
	c, err := s.comp.Obtener(RefComplementoDTO{DocumentoID: s.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.comp.AplicarCambiosVisuales(AplicarCambiosVisualesDTO{DocumentoID: s.doc.ID, RevisionVisualBase: c.RevisionVisual, Grupo: "g", Cambios: cambios}); err != nil {
		t.Fatal(err)
	}
}

func (s *sueltoPrueba) esperar(t *testing.T, x float64, estilo string) {
	t.Helper()
	c, err := s.comp.Obtener(RefComplementoDTO{DocumentoID: s.doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Elementos) != 1 || c.Elementos[0].X == nil || *c.Elementos[0].X != x || c.Elementos[0].Ajustes["relleno"] != estilo {
		t.Fatalf("complemento: %+v", c.Elementos)
	}
}

func (s *sueltoPrueba) modo(t *testing.T, v string) {
	t.Helper()
	if _, err := s.prefs.Actualizar(CambioPreferenciaDTO{Clave: "complementoVisual", Valor: v}); err != nil {
		t.Fatal(err)
	}
}

func mover(x float64) CambioVisualDTO {
	y := 5.0
	return CambioVisualDTO{Tipo: "posicion", ElementoID: "tabla:pedidos", X: &x, Y: &y}
}

var pintar = CambioVisualDTO{Tipo: "ajuste", ElementoID: "tabla:pedidos", Propiedad: "relleno", Valor: "token:cat-1"}

// CA-045a: local por omisión sin archivo; compartible lo escribe; volver a
// local y reiniciar no pierde nada.
func TestComplementoLocalPorOmisionYCambioDeModoSinPerdida(t *testing.T) {
	s := escenarioSuelto(t)
	s.cambiar(t, mover(10), pintar)
	if _, err := os.Stat(s.lateral()); !os.IsNotExist(err) {
		t.Fatalf("en local no debe haber archivo: %v", err)
	}
	s.reiniciar()
	s.esperar(t, 10, "token:cat-1")

	s.modo(t, "compartido")
	b, err := os.ReadFile(s.lateral())
	if err != nil || !bytes.Contains(b, []byte("token:cat-1")) {
		t.Fatalf("compartible: %v %s", err, b)
	}
	s.cambiar(t, mover(20))
	s.modo(t, "local")
	antes, _ := os.ReadFile(s.lateral())
	s.cambiar(t, mover(30))
	if despues, _ := os.ReadFile(s.lateral()); !bytes.Equal(antes, despues) {
		t.Fatal("en local el archivo no se toca")
	}
	s.reiniciar()
	s.esperar(t, 30, "token:cat-1")
	// Al volver a compartible con la aplicación cerrada, se pone al día.
	s.modo(t, "compartido")
	s.reiniciar()
	s.esperar(t, 30, "token:cat-1")
	if b, _ = os.ReadFile(s.lateral()); !bytes.Contains(b, []byte(`"x": 30`)) {
		t.Fatalf("archivo atrasado: %s", b)
	}
}

// Un archivo recibido se reconoce; si cambia por fuera, en local manda lo
// local y en compartible manda el archivo, con lo local recuperable.
func TestComplementoArchivoAjeno(t *testing.T) {
	s := escenarioSuelto(t)
	ajeno := func(x string) {
		t.Helper()
		datos := `{"formato":1,"posiciones":{"tabla:pedidos":{"x":` + x + `,"y":5}},"estilos":{}}`
		if err := os.WriteFile(s.lateral(), []byte(datos), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ajeno("7")
	c, err := s.comp.Obtener(RefComplementoDTO{DocumentoID: s.doc.ID})
	if err != nil || len(c.Elementos) != 1 || *c.Elementos[0].X != 7 {
		t.Fatalf("reconocimiento: %+v %v", c, err)
	}
	s.cambiar(t, mover(10), pintar)
	ajeno("99")
	s.reiniciar()
	s.esperar(t, 10, "token:cat-1")

	// Pasar a compartible adopta el archivo y deja lo local en el deshacer.
	s.modo(t, "compartido")
	c, err = s.comp.Obtener(RefComplementoDTO{DocumentoID: s.doc.ID})
	if err != nil || *c.Elementos[0].X != 99 {
		t.Fatalf("manda el archivo: %+v %v", c, err)
	}
	if _, err = s.comp.Deshacer(RefComplementoDTO{DocumentoID: s.doc.ID}); err != nil {
		t.Fatal(err)
	}
	s.esperar(t, 10, "token:cat-1")

	// Un archivo dañado no se pisa y en local no impide trabajar.
	roto := []byte("{")
	if err = os.WriteFile(s.lateral(), roto, 0o600); err != nil {
		t.Fatal(err)
	}
	s.modo(t, "local")
	s.reiniciar()
	s.cambiar(t, mover(11))
	if b, _ := os.ReadFile(s.lateral()); !bytes.Equal(b, roto) {
		t.Fatal("el archivo dañado cambió")
	}
}

// «Integrar propiedades al incorporar a proyecto» (RF-045): lo local acompaña
// al documento dentro del proyecto.
func TestComplementoLocalSeIncorporaAlProyecto(t *testing.T) {
	s := escenarioSuelto(t)
	s.cambiar(t, mover(10), pintar)
	p := s.abrirVentas(t, true)
	r, err := s.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{{DocumentoID: s.doc.ID, Ruta: "modelos/suelto.dbml"}}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.carpeta, "modelos", "suelto.dbml.diagramas.json"))
	if err != nil || !bytes.Contains(b, []byte("token:cat-1")) {
		t.Fatalf("complemento en el proyecto: %v %s", err, b)
	}
	s.doc = r.Documentos[0].Documento
	s.esperar(t, 10, "token:cat-1")
}

// Un borrador sin archivo conserva lo suyo al guardarse por primera vez.
func TestComplementoDeBorradorSigueAlGuardarComo(t *testing.T) {
	s := escenarioSuelto(t)
	doc, err := s.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	s.doc = doc
	s.cambiar(t, mover(10), pintar)
	destino := filepath.Join(t.TempDir(), "nuevo.dbml")
	if _, err = s.c.Documentos.GuardarComo(GuardarComoDTO{DocumentoID: doc.ID, Destino: destino}); err != nil {
		t.Fatal(err)
	}
	s.esperar(t, 10, "token:cat-1")
	s.reiniciar()
	s.esperar(t, 10, "token:cat-1")
	if _, err = os.Stat(destino + ".diagramas.json"); !os.IsNotExist(err) {
		t.Fatalf("en local no debe haber archivo: %v", err)
	}
}
