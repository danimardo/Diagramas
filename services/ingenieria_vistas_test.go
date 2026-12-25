package services

import (
	"slices"
	"strings"
	"testing"
)

// 014 T031 (RF-057a): el servicio entrega las vistas de la importación sin
// consultar la base ni escribirlas en la fuente.
func TestVistasBaseDeLaImportacion(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importar(t)
	if strings.Contains(doc.Texto, "resumen_ventas") || strings.Contains(doc.Texto, "mv_paises") {
		t.Fatalf("la fuente contiene vistas:\n%s", doc.Texto)
	}
	x.catalog = "no-existe.json" // leer la base fallaría
	vs, err := x.ing.VistasBase(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, v := range vs {
		ids = append(ids, v.ID)
	}
	if !slices.Contains(ids, "vista:ventas.resumen_ventas") || len(vs) != 2 {
		t.Fatalf("vistas: %v", ids)
	}
	// Un documento sin importación no tiene vistas, y no es un error.
	vs, err = x.ing.VistasBase(RefDocumentoDTO{DocumentoID: "00000000-0000-4000-8000-000000000000"})
	if err != nil || vs == nil || len(vs) != 0 {
		t.Fatalf("sin importación: %v %v", vs, err)
	}
}
