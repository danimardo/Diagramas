package documents

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// 002 T006, T032 y T040: fuente única por documento con varias vistas,
// revisiones, huella base, cambios desde una revisión y texto por revisión.

func nuevoAlmacen(t *testing.T, mod func(*Opciones)) (*Almacen, *[]Evento) {
	t.Helper()
	var eventos []Evento
	op := Opciones{
		Reloj:     clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)),
		Notificar: func(e Evento) { eventos = append(eventos, e) },
		Esperar:   func(time.Duration) {},
	}
	if mod != nil {
		mod(&op)
	}
	return NuevoAlmacen(op), &eventos
}

func escribirArchivo(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "ventas.dbml")
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestAbrirFijaRevisionYHuellaBase(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "Table a {}\n")
	d, err := a.Abrir(ruta, "dbml")
	if err != nil {
		t.Fatal(err)
	}
	if d.Revision != 0 || d.Texto != "Table a {}\n" || d.Estado != Limpio {
		t.Fatalf("instantánea inicial: %+v", d)
	}
	if hb := a.HuellaBase(d.ID); hb.SHA != sha("Table a {}\n") || hb.Tamano != 11 {
		t.Fatalf("huella base: %+v", hb)
	}
	// Abrir la misma ruta otra vez no crea una segunda fuente (RF-016).
	d2, err := a.Abrir(ruta, "dbml")
	if err != nil || d2.ID != d.ID {
		t.Fatalf("la misma ruta debe dar el mismo documento: %v %s %s", err, d2.ID, d.ID)
	}
}

func TestAplicarCambiosIncrementaRevision(t *testing.T) {
	a, eventos := nuevoAlmacen(t, nil)
	d, _ := a.Abrir(escribirArchivo(t, "Table ñandú {}"), "dbml")
	r, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo, Grupo: "g1",
		Cambios: []Cambio{{Desde: 6, Hasta: 11, Texto: "emú"}}})
	if err != nil || r.Revision != 1 {
		t.Fatalf("aplicar: %+v %v", r, err)
	}
	txt, rev := a.Texto(d.ID)
	if txt != "Table emú {}" || rev != 1 {
		t.Fatalf("texto %q revisión %d", txt, rev)
	}
	if a.Estado(d.ID).Estado != Modificado {
		t.Fatalf("estado tras editar: %v", a.Estado(d.ID))
	}
	var revisiones, estados int
	for _, e := range *eventos {
		switch e.Tipo {
		case EventoRevision:
			revisiones++
			if e.Revision != 1 || e.Origen != OrigenCodigo {
				t.Fatalf("evento de revisión: %+v", e)
			}
		case EventoEstado:
			estados++
		}
	}
	if revisiones != 1 || estados != 1 {
		t.Fatalf("eventos: %d revisiones, %d estados", revisiones, estados)
	}
}

func TestDosVistasRebasanSinPerderPulsaciones(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	d, _ := a.Abrir(escribirArchivo(t, "ab"), "dbml")
	// Vista A escribe al final.
	if _, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 2, Hasta: 2, Texto: "c"}}}); err != nil {
		t.Fatal(err)
	}
	// Vista B escribió al principio sobre la revisión 0: se rechaza y recibe lo que le falta.
	r, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 0, Hasta: 0, Texto: "X"}}})
	if !validation.Es(err, CodigoRevisionObsoleta) {
		t.Fatalf("se esperaba %s: %v", CodigoRevisionObsoleta, err)
	}
	if r.Revision != 1 || len(r.CambiosDesde) != 1 || r.CambiosDesde[0].Revision != 1 || r.RequiereTexto {
		t.Fatalf("cambios desde la base: %+v", r)
	}
	// B rebasa: el cambio de A no afecta a la posición 0.
	if _, err = a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 1, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 0, Hasta: 0, Texto: "X"}}}); err != nil {
		t.Fatal(err)
	}
	if txt, rev := a.Texto(d.ID); txt != "Xabc" || rev != 2 {
		t.Fatalf("texto %q revisión %d", txt, rev)
	}
}

func TestCambiosInvalidosNoAplicanNada(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	d, _ := a.Abrir(escribirArchivo(t, "a😀b"), "dbml")
	_, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 0, Hasta: 0, Texto: "ok"}, {Desde: 4, Hasta: 4, Texto: "x"}}})
	if !validation.Es(err, text.CodigoPosicionNoValida) {
		t.Fatalf("posición dentro del par sustituto: %v", err)
	}
	if txt, rev := a.Texto(d.ID); txt != "a😀b" || rev != 0 {
		t.Fatalf("un lote inválido no debe aplicar nada: %q %d", txt, rev)
	}
	muchos := make([]Cambio, MaxCambios+1)
	if _, err = a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo, Cambios: muchos}); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("más de %d cambios: %v", MaxCambios, err)
	}
	enorme := strings.Repeat("x", MaxTexto)
	if _, err = a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 0, Hasta: 0, Texto: enorme}}}); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("texto mayor que el tope: %v", err)
	}
	if _, err = a.AplicarCambios(Solicitud{DocumentoID: "nada", RevisionBase: 0}); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("documento desconocido: %v", err)
	}
	if _, err = a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: Origen("otro")}); !validation.Es(err, CodigoOrigenNoValido) {
		t.Fatalf("origen desconocido: %v", err)
	}
}

func TestCambiosDesdeDemasiadoAntiguosPidenTexto(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	d, _ := a.Abrir(escribirArchivo(t, ""), "dbml")
	for i := range MaxRegistroCambios + 5 {
		if _, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: int64(i), Origen: OrigenCodigo,
			Cambios: []Cambio{{Desde: 0, Hasta: 0, Texto: "x"}}}); err != nil {
			t.Fatal(err)
		}
	}
	r, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 0, Hasta: 0, Texto: "y"}}})
	if !validation.Es(err, CodigoRevisionObsoleta) || !r.RequiereTexto {
		t.Fatalf("una base olvidada debe pedir el texto completo: %+v %v", r, err)
	}
}

func TestTextoDeRevision(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	d, _ := a.Abrir(escribirArchivo(t, "v0"), "dbml")
	if _, err := a.AplicarCambios(Solicitud{DocumentoID: d.ID, RevisionBase: 0, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 1, Hasta: 2, Texto: "1"}}}); err != nil {
		t.Fatal(err)
	}
	if txt, err := a.TextoDeRevision(d.ID, 1); err != nil || txt != "v1" {
		t.Fatalf("revisión vigente: %q %v", txt, err)
	}
	if _, err := a.TextoDeRevision(d.ID, 0); !validation.Es(err, CodigoRevisionDesconocida) {
		t.Fatalf("revisión antigua: %v", err)
	}
}

func TestDocumentoNuevoSinRuta(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	d1, _ := a.Nuevo("dbml")
	d2, _ := a.Nuevo("mermaid")
	if d1.Nombre != "Sin título 1" || d2.Nombre != "Sin título 2" || d1.Ruta != "" {
		t.Fatalf("nombres provisionales: %q %q", d1.Nombre, d2.Nombre)
	}
	if _, err := a.Guardar(t.Context(), d1.ID); !validation.Es(err, CodigoRutaNoValida) {
		t.Fatalf("guardar sin ruta debe pedir ubicación: %v", err)
	}
	destino := filepath.Join(t.TempDir(), "nuevo.dbml")
	if _, err := a.GuardarComo(t.Context(), d1.ID, destino); err != nil {
		t.Fatal(err)
	}
	if a.Estado(d1.ID).Estado != Limpio {
		t.Fatalf("tras Guardar como: %v", a.Estado(d1.ID))
	}
}

// 002 T022: los documentos de un proyecto usan el identificador estable del
// manifiesto; reabrir la misma ruta con otro identificador se rechaza.
func TestAbrirComoConIdentificadorEstable(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "Table a {}")
	id := "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222"
	d, err := a.AbrirComo(id, ruta, "dbml")
	if err != nil || d.ID != id {
		t.Fatalf("abrir como: %+v %v", d, err)
	}
	if d2, err2 := a.AbrirComo(id, ruta, "dbml"); err2 != nil || d2.ID != id {
		t.Fatalf("reabrir: %v", err2)
	}
	if _, err = a.AbrirComo("7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44", ruta, "dbml"); !validation.Es(err, CodigoRutaNoValida) {
		t.Fatalf("misma ruta con otro identificador: %v", err)
	}
	if _, err = a.AbrirComo("no-uuid", escribirArchivo(t, "x"), "dbml"); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("identificador no válido: %v", err)
	}
}

// 002 T022: cerrar libera la fuente en memoria y la ruta.
func TestCerrarLiberaElDocumento(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "x")
	d, _ := a.Abrir(ruta, "dbml")
	a.Cerrar(d.ID)
	if _, err := a.Instantanea(d.ID); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("cerrado: %v", err)
	}
	if d2, _ := a.Abrir(ruta, "dbml"); d2.ID == d.ID {
		t.Fatal("reabrir crea una fuente nueva")
	}
	if len(a.Abiertos()) != 1 {
		t.Fatalf("abiertos: %v", a.Abiertos())
	}
}

// 002 T022: un «Sin título» se recupera de su borrador con el mismo
// identificador, sin ruta y con cambios sin guardar.
func TestRecuperarSinTitulo(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	id := "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222"
	d, err := a.Recuperar(id, "Sin título 3", "mermaid", "graph TD")
	if err != nil || d.ID != id || d.Ruta != "" || d.Estado != Modificado || d.Texto != "graph TD" || d.Nombre != "Sin título 3" {
		t.Fatalf("%+v %v", d, err)
	}
	if n, _ := a.Nuevo("dbml"); n.Nombre != "Sin título 4" {
		t.Fatalf("la numeración sigue a la recuperada: %q", n.Nombre)
	}
	if _, err = a.Recuperar("no-uuid", "x", "dbml", ""); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("id: %v", err)
	}
	if _, err = a.Recuperar(id, "x", "exe", ""); !validation.Es(err, CodigoTipoNoAdmitido) {
		t.Fatalf("tipo: %v", err)
	}
}

// 002 (T-diagrams): `.seq` es el tipo `diagrams`; un tipo desconocido sigue rechazado.
func TestNuevoAdmiteElTipoDiagrams(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	i, err := a.Nuevo("diagrams")
	if err != nil || i.Tipo != "diagrams" {
		t.Fatalf("%+v %v", i, err)
	}
	if _, err := a.Nuevo("seq"); !validation.Es(err, CodigoTipoNoAdmitido) {
		t.Fatalf("tipo desconocido: %v", err)
	}
}
