package main

import (
	"os"
	"path/filepath"
)

// probarPaquetes ejecuta cada paquete de una carpeta (PILOTO_PAQUETES).
func probarPaquetes(dir string) {
	archivos, _ := filepath.Glob(filepath.Join(dir, "*.js"))
	for _, a := range archivos {
		b, _ := os.ReadFile(a) //nolint:gosec // piloto local
		probar(filepath.Base(a), string(b)+"\n;piloto()")
	}
}
