// Orden generar: escribe internal/licenses/generados/terceros.json (que el
// binario incrusta para «Acerca de») y AVISOS-DE-TERCEROS.txt (que acompaña a
// NOTICE en el paquete). Se ejecuta con `wails3 task licencias` desde la raíz.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"diagramas/internal/licenses"
)

func main() {
	if err := ejecutar("."); err != nil {
		fmt.Fprintln(os.Stderr, "licencias:", err)
		os.Exit(1)
	}
}

func ejecutar(raiz string) error {
	inv, err := licenses.Generar(raiz)
	if err != nil {
		return err
	}
	datos, err := licenses.Codificar(inv)
	if err != nil {
		return err
	}
	dir := filepath.Join(raiz, "internal", "licenses", "generados")
	if err := os.WriteFile(filepath.Join(dir, licenses.ArchivoInventario), datos, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "AVISOS-DE-TERCEROS.txt"), []byte(licenses.Avisos(inv)), 0o600); err != nil {
		return err
	}
	fmt.Printf("licencias: %d componentes\n", len(inv.Componentes))
	return nil
}
