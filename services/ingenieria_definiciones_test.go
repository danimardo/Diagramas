package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// 014 T026 · RF-058, CA-058: las definiciones conservadas se retiran del
// documento sin perder estructura ni linaje, y sin consultar la base.

func (x *entornoInversa) importarConDefiniciones(t *testing.T, proyecto string) DocumentoDTO {
	t.Helper()
	p, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: proyecto, ConexionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := x.ing.Confirmar(ConfirmarInversaDTO{PropuestaID: p.PropuestaID, ConservarDefiniciones: true})
	if err != nil {
		t.Fatal(err)
	}
	return r.Documento
}

func (x *entornoInversa) sinRed() {
	x.dep.Leer = func(context.Context, string, string) (reverse.Fuente, error) {
		return reverse.Fuente{}, errors.New("sin red")
	}
}

func TestRetirarDefinicionesConservaEstructuraYLinajeSinRed(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, true)
	doc := x.importarConDefiniciones(t, p.ID)
	archivo := filepath.Join(x.carpeta, "ingenieria", doc.ID+".json")
	antes, err := os.ReadFile(archivo)
	if err != nil || !strings.Contains(string(antes), "secreto-filtro") {
		t.Fatalf("la referencia no conserva las definiciones: %v", err)
	}
	reg, _ := x.dep.registroDe(t.Context(), doc.ID)
	linaje, objetos := len(reg.Importacion.Linaje), len(reg.Importacion.Objetos)
	x.sinRed()

	ref := RefDocumentoDTO{DocumentoID: doc.ID}
	e, err := x.ing.Definiciones(ref)
	if err != nil || !e.Conservadas || e.Cantidad == 0 {
		t.Fatalf("estado previo: %+v %v", e, err)
	}
	e, err = x.ing.RetirarDefiniciones(ref)
	if err != nil || e.Conservadas || e.Cantidad != 0 {
		t.Fatalf("retirar: %+v %v", e, err)
	}
	despues, err := os.ReadFile(archivo)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"secreto-filtro", "SUM(p.importe)", "c.id = p.cliente_id"} {
		if strings.Contains(string(despues), f) {
			t.Fatalf("la referencia todavía contiene %q", f)
		}
	}
	reg, _ = x.dep.registroDe(t.Context(), doc.ID)
	if linaje == 0 || len(reg.Importacion.Linaje) != linaje || len(reg.Importacion.Objetos) != objetos {
		t.Fatalf("se perdió estructura o linaje: %d/%d", len(reg.Importacion.Linaje), len(reg.Importacion.Objetos))
	}
	// Repetirlo no falla.
	if _, err = x.ing.RetirarDefiniciones(ref); err != nil {
		t.Fatal(err)
	}
}

func TestRetirarDefinicionesDeUnaReferenciaDeLaCuenta(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importarConDefiniciones(t, "p1")
	if _, err := x.ing.RetirarDefiniciones(RefDocumentoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatal(err)
	}
	reg, ok := x.dep.Almacen.PorDocumento(doc.ID)
	if !ok || reg.Importacion.DefinicionesConservadas || reg.Importacion.Definiciones != nil {
		t.Fatalf("la cuenta conserva las definiciones: %+v", reg.Importacion.Definiciones)
	}
}

func TestRetirarDefinicionesEnLecturaFallaSinCambiarYSeRecupera(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, true)
	doc := x.importarConDefiniciones(t, p.ID)
	archivo := filepath.Join(x.carpeta, "ingenieria", doc.ID+".json")
	antes, err := os.ReadFile(archivo)
	if err != nil {
		t.Fatal(err)
	}
	abierto, err := x.n.proyecto(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	abierto.soloLectura = true
	ref := RefDocumentoDTO{DocumentoID: doc.ID}
	if _, err = x.ing.RetirarDefiniciones(ref); !validation.Es(err, CodigoInversaSoloLectura) {
		t.Fatalf("en solo lectura: %v", err)
	}
	if despues, _ := os.ReadFile(archivo); string(despues) != string(antes) {
		t.Fatal("un proyecto en solo lectura se modificó")
	}
	if _, ok := x.dep.Almacen.PorDocumento(doc.ID); ok {
		t.Fatal("no debe crearse una copia en la cuenta que aparente la retirada")
	}
	abierto.soloLectura = false
	if _, err = x.ing.RetirarDefiniciones(ref); err != nil {
		t.Fatal(err)
	}
}

func TestDefinicionesDeUnDocumentoSinImportacion(t *testing.T) {
	x := nuevoInversa(t)
	for _, err := range []error{
		func() error { _, e := x.ing.Definiciones(RefDocumentoDTO{DocumentoID: "nada"}); return e }(),
		func() error { _, e := x.ing.RetirarDefiniciones(RefDocumentoDTO{DocumentoID: "nada"}); return e }(),
	} {
		if !validation.Es(err, CodigoInversaSinImportacion) {
			t.Fatalf("sin importación: %v", err)
		}
	}
}
