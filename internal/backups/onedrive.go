package backups

import (
	"context"
	"path/filepath"
	"strings"

	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// claveAvisoNube recuerda que el aviso de OneDrive ya se atendió (RF-081).
const claveAvisoNube = "copias.avisoNube"

// variablesOneDrive son las carpetas que publica OneDrive en Windows. No se
// detecta ningún otro sincronizador.
var variablesOneDrive = []string{"OneDrive", "OneDriveConsumer", "OneDriveCommercial"}

// EnOneDrive indica si carpeta es, o está dentro de, una carpeta de OneDrive
// según las variables de entorno. Compara las rutas sin distinguir
// mayúsculas; no sigue enlaces.
func EnOneDrive(carpeta string, entorno func(string) string) bool {
	if !filepath.IsAbs(carpeta) {
		return false
	}
	ruta := conSeparador(carpeta)
	for _, variable := range variablesOneDrive {
		if base := entorno(variable); filepath.IsAbs(base) && strings.HasPrefix(ruta, conSeparador(base)) {
			return true
		}
	}
	return false
}

func conSeparador(ruta string) string {
	return strings.TrimRight(strings.ToLower(filepath.Clean(ruta)), string(filepath.Separator)) + string(filepath.Separator)
}

// AvisoNubeAtendido dice si la persona ya atendió el aviso de OneDrive.
func (c *Copias) AvisoNubeAtendido(ctx context.Context, proyectoID string) (bool, error) {
	_, atendido, err := c.preferencia(ctx, proyectoID, claveAvisoNube)
	return atendido, err
}

// AtenderAvisoNube evita que el aviso de OneDrive del proyecto vuelva.
func (c *Copias) AtenderAvisoNube(ctx context.Context, proyectoID string) error {
	if !ids.Valido(proyectoID) {
		return validation.Nuevo(CodigoCopiaDesconocida, nil)
	}
	return c.fijarPreferencia(ctx, proyectoID, claveAvisoNube, "visto")
}
