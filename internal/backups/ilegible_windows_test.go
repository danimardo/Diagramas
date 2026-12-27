package backups

import (
	"path/filepath"
	"syscall"
	"testing"
)

// 002 T098: una referencia que no se puede abrir tampoco detiene la copia
// automática.
func TestCopiaAutomaticaConReferenciaSinAcceso(t *testing.T) {
	p, origen := nuevoPerfil(t), conReferencia(t)
	rel := "ingenieria/" + docReferencia + ".json"
	var hecha Copia
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen, Documentos: t.TempDir(), AlCopiada: func(c Copia) { hecha = c }}
	if _, err := p.copias.Automatica(t.Context(), pa); err != nil {
		t.Fatal(err)
	}
	modificar(t, origen, "Table a {\n id int\n}\n")
	ruta, err := syscall.UTF16PtrFromString(filepath.Join(origen, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	// Sin compartir: nadie más puede abrir el archivo mientras tanto.
	h, err := syscall.CreateFile(ruta, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.CloseHandle(h) }()
	if ok, err := p.copias.Automatica(t.Context(), pa); err != nil || !ok {
		t.Fatalf("automática: %v %v", ok, err)
	}
	if o := hecha.Informe.Omitidas(); len(o) != 1 || o[0] != (Entrada{Ruta: rel, Motivo: "sin-acceso"}) {
		t.Fatalf("omitidas: %+v", o)
	}
}
