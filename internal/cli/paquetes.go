package cli

import (
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/projects"
)

// ExtensionPaquete es la de un proyecto empaquetado (RF-119).
const ExtensionPaquete = ".diagramas"

// expandirPaquetes extrae cada entrada .diagramas a una carpeta temporal
// propia, con la validación y los topes de internal/projects (rutas
// peligrosas, zip bombs, formato posterior), y la sustituye por esa carpeta:
// la carpeta lleva el nombre del proyecto. Lo que no se pueda extraer queda
// en fallos con su motivo. limpiar borra lo extraído.
func expandirPaquetes(entradas []string) (nuevas []string, fallos map[string]string, limpiar func()) {
	var temporales []string
	fallos = map[string]string{}
	for _, e := range entradas {
		if !strings.EqualFold(filepath.Ext(e), ExtensionPaquete) {
			nuevas = append(nuevas, e)
			continue
		}
		real, err := rutaSegura(e)
		if err != nil {
			fallos[e] = motivoDeError(err)
			continue
		}
		if st, errS := os.Stat(real); errS != nil || st.IsDir() {
			fallos[e] = MotivoEntradaNoAdmitida
			continue
		}
		tmp, err := os.MkdirTemp("", "diagramas-cli-")
		if err != nil {
			fallos[e] = "CLI-ERROR"
			continue
		}
		temporales = append(temporales, tmp)
		destino := filepath.Join(tmp, strings.TrimSuffix(filepath.Base(e), filepath.Ext(e)))
		if err := projects.ExtraerPaquete(real, destino, projects.TopesIniciales()); err != nil {
			fallos[e] = motivoDeError(err)
			continue
		}
		nuevas = append(nuevas, destino)
	}
	return nuevas, fallos, func() {
		for _, t := range temporales {
			_ = os.RemoveAll(t) // carpeta temporal propia
		}
	}
}
