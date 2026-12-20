package updates

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"diagramas/internal/validation"
)

// AlmacenPreferencias guarda PreferenciasActualizacion en un JSON propio
// junto a los datos del usuario. Decidido por delegación (016): las
// preferencias de 001 tienen claves fijas fuera de la zona de 016; el
// traspaso a internal/preferences queda anotado en ejecucion.md.
type AlmacenPreferencias struct {
	mu   sync.Mutex
	ruta string
}

type preferenciasArchivo struct {
	Canal      string `json:"canal"`
	Automatica bool   `json:"automatica"`
}

// NuevoAlmacenPreferencias crea el almacén sobre ruta.
func NuevoAlmacenPreferencias(ruta string) *AlmacenPreferencias {
	return &AlmacenPreferencias{ruta: ruta}
}

// Obtener devuelve las preferencias; un archivo ausente o ilegible vale lo
// inicial: canal estable e instalación no automática.
func (a *AlmacenPreferencias) Obtener() Preferencias {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := Preferencias{Canal: CanalEstable}
	datos, err := os.ReadFile(a.ruta)
	if err != nil || len(datos) > 4096 {
		return p
	}
	var x preferenciasArchivo
	if json.Unmarshal(datos, &x) != nil {
		return p
	}
	if Canal(x.Canal) == CanalPreliminar {
		p.Canal = CanalPreliminar
	}
	p.Automatica = x.Automatica
	return p
}

// Fijar valida y guarda.
func (a *AlmacenPreferencias) Fijar(p Preferencias) error {
	if p.Canal != CanalEstable && p.Canal != CanalPreliminar {
		return validation.Nuevo("ACT-PREFERENCIA-NO-ADMITIDA", map[string]string{"clave": "canal"})
	}
	datos, err := json.Marshal(preferenciasArchivo{Canal: string(p.Canal), Automatica: p.Automatica})
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(a.ruta), 0o700); err != nil {
		return err
	}
	tmp := a.ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.ruta)
}
