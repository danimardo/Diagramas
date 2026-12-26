package backups

import (
	"path/filepath"
	"strings"
	"testing"
)

// 002 (RF-081, CA-081a, T096): detección de una carpeta de copias dentro de
// OneDrive por sus variables de entorno.
func TestEnOneDrive(t *testing.T) {
	base := t.TempDir()
	personal, trabajo := filepath.Join(base, "OneDrive"), filepath.Join(base, "OneDrive - Empresa")
	for _, variable := range []string{"OneDrive", "OneDriveConsumer", "OneDriveCommercial"} {
		entorno := func(n string) string { return map[string]string{variable: personal + string(filepath.Separator)}[n] }
		for ruta, dentro := range map[string]bool{
			personal: true,
			filepath.Join(personal, "Documentos", "Copias"):    true,
			strings.ToUpper(filepath.Join(personal, "copias")): true,
			strings.ToLower(filepath.Join(personal, "copias")): true,
			filepath.Join(personal, "..", "fuera"):             false,
			personal + "-otra":                                 false,
			filepath.Join(trabajo, "c"):                        false,
			base:                                               false,
			"":                                                 false,
		} {
			if got := EnOneDrive(ruta, entorno); got != dentro {
				t.Errorf("%s: %q = %v, se esperaba %v", variable, ruta, got, dentro)
			}
		}
	}
	// Sin variables, o con una relativa, no se afirma nada.
	for _, valor := range []string{"", "OneDrive", "."} {
		if EnOneDrive(filepath.Join(personal, "c"), func(string) string { return valor }) {
			t.Errorf("con %q se detectó", valor)
		}
	}
}
