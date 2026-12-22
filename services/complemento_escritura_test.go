package services

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"diagramas/internal/documents"
	"diagramas/internal/validation"
)

// sistemaRetenido hace fallar los primeros `fallos` renombrados, como cuando
// otro proceso de Windows retiene el destino.
type sistemaRetenido struct {
	documents.SistemaOS
	fallo             error
	fallos, renombres int
}

func (s *sistemaRetenido) Renombrar(origen, destino string) error {
	s.renombres++
	if s.fallos > 0 {
		s.fallos--
		return &os.LinkError{Op: "rename", Old: origen, New: destino, Err: s.fallo}
	}
	return s.SistemaOS.Renombrar(origen, destino)
}

func TestEscribirComplementoReintentaSoloErroresTransitorios(t *testing.T) {
	casos := []struct {
		nombre    string
		fallo     error
		fallos    int
		renombres int
		exito     bool
	}{
		{"compartición pasajera", syscall.Errno(32), 2, 3, true},
		{"bloqueo pasajero", syscall.Errno(33), 1, 2, true},
		{"acceso denegado pasajero", fs.ErrPermission, 1, 2, true},
		{"destino retenido sin fin", syscall.Errno(32), 99, 3, false},
		{"error no transitorio", syscall.Errno(112), 99, 1, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			dir := t.TempDir()
			ruta := filepath.Join(dir, "v.dbml.diagramas.json")
			if err := os.WriteFile(ruta, []byte("anterior"), 0o600); err != nil {
				t.Fatal(err)
			}
			s := &sistemaRetenido{fallo: c.fallo, fallos: c.fallos}
			a := nuevoAlmacenVisual()
			a.sistema, a.esperar = s, func(time.Duration) {}

			err := a.escribirComplemento(ruta, []byte("nuevo"))

			quiero := "nuevo"
			if !c.exito {
				quiero = "anterior"
				if !validation.Es(err, CodigoComplementoEscritura) {
					t.Fatalf("error = %v, se esperaba %s", err, CodigoComplementoEscritura)
				}
			} else if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if s.renombres != c.renombres {
				t.Errorf("renombrados = %d, se esperaban %d", s.renombres, c.renombres)
			}
			datos, err := os.ReadFile(ruta)
			if err != nil || string(datos) != quiero {
				t.Errorf("contenido = %q (%v), se esperaba %q", datos, err, quiero)
			}
			entradas, err := os.ReadDir(dir)
			if err != nil || len(entradas) != 1 {
				t.Errorf("quedan temporales: %v (%v)", entradas, err)
			}
		})
	}
}
