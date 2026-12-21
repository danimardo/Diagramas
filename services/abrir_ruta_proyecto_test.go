package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 017 T011: un archivo que pertenece a un proyecto abierto conserva su única
// identidad (CA-019) aunque llegue por su ruta, por ejemplo con un doble clic.
func TestAbrirPorRutaUnDocumentoDeProyectoAbierto(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	ruta := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	for _, r := range []string{ruta, strings.ToUpper(ruta)} {
		d, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: r})
		if err != nil {
			t.Fatalf("%s: %v", r, err)
		}
		if d.ID != idVentas || d.ProyectoID != p.ID {
			t.Errorf("%s: documento %q de proyecto %q, quiere %q de %q", r, d.ID, d.ProyectoID, idVentas, p.ID)
		}
	}
	// Un archivo de la misma carpeta que el proyecto no declara sigue suelto.
	otro := filepath.Join(e.carpeta, "modelos", "suelto.dbml")
	if err := os.WriteFile(otro, []byte("Table s {\n  id int\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if d, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: otro}); err != nil || d.ProyectoID != "" {
		t.Errorf("suelto: %+v %v", d, err)
	}
}

func TestAbrirPorRutaConservaElSueltoYaAbierto(t *testing.T) {
	e := nuevo002(t)
	ruta := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
	antes, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: ruta})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: e.carpeta}); err != nil {
		t.Fatal(err)
	}
	if d, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: ruta}); err != nil || d.ID != antes.ID {
		t.Errorf("suelto ya abierto: %+v %v", d, err)
	}
}
