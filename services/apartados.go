package services

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// Preferencias › Almacenamiento (002 T099, RF-014): las carpetas de cambios
// apartados de <datos>/pendientes. Nada se borra solo; abrir y eliminar actúan
// únicamente sobre una carpeta real situada directamente dentro de pendientes.

// Códigos de los cambios apartados.
const (
	CodigoApartadoNoValido  = "ALM-APARTADO-NO-VALIDO"
	CodigoApartadoEnUso     = "ALM-APARTADO-EN-USO"
	CodigoApartadoFallo     = "ALM-APARTADO-FALLO"
	CodigoAbrirNoDisponible = "ALM-ABRIR-NO-DISPONIBLE"
)

const carpetaApartados = "pendientes"

// ApartadoDTO es una carpeta apartada. Proyecto y Fecha vacíos: no se han
// podido leer.
type ApartadoDTO struct {
	Nombre   string `json:"nombre"`
	Proyecto string `json:"proyecto"`
	Fecha    string `json:"fecha"`
	Bytes    int64  `json:"bytes"`
	Ruta     string `json:"ruta"`
}

// ApartadosDTO es la lista, la más reciente primero.
type ApartadosDTO struct {
	Carpetas []ApartadoDTO `json:"carpetas"`
	// PuedeAbrir: el sistema permite mostrar la carpeta.
	PuedeAbrir bool `json:"puedeAbrir"`
}

// RefApartadoDTO nombra una carpeta de la lista; nunca es una ruta.
type RefApartadoDTO struct {
	Nombre string `json:"nombre"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *RefApartadoDTO) UnmarshalJSON(d []byte) error {
	type alias RefApartadoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = RefApartadoDTO(a)
	return err
}

// reApartado separa la fecha que añade apartar al nombre de la carpeta.
var reApartado = regexp.MustCompile(`-(\d{8}-\d{6})(-\d+)?$`)

func fechaApartado(nombre string) string {
	m := reApartado.FindStringSubmatch(nombre)
	if m == nil {
		return ""
	}
	t, err := time.Parse("20060102-150405", m[1])
	if err != nil {
		return ""
	}
	return clock.FormatoInstante(t)
}

// esCarpetaReal descarta archivos, enlaces simbólicos y uniones.
func esCarpetaReal(ruta string) bool {
	info, err := os.Lstat(ruta)
	return err == nil && info.Mode().Type() == fs.ModeDir
}

// apartado devuelve la ruta de la carpeta nombrada si es una carpeta real
// directamente dentro de pendientes.
func (n *Nucleo) apartado(nombre string) (base, ruta string, err error) {
	base = filepath.Join(n.op.Datos, carpetaApartados)
	ruta = filepath.Join(base, nombre)
	if nombre == "" || nombre == "." || strings.ContainsAny(nombre, `/\:`) || !filepath.IsLocal(nombre) ||
		filepath.Dir(ruta) != base || !esCarpetaReal(base) || !esCarpetaReal(ruta) {
		return "", "", validation.Nuevo(CodigoApartadoNoValido, nil)
	}
	return base, ruta, nil
}

// bytesDe suma los archivos sin seguir enlaces; lo que no se puede leer no
// cuenta.
func bytesDe(raiz string) int64 {
	var total int64
	_ = filepath.WalkDir(raiz, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil //nolint:nilerr // el tamaño es orientativo
		}
		if info, errI := d.Info(); errI == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// CambiosApartados lista las carpetas apartadas.
func (s *HistorialService) CambiosApartados() (ApartadosDTO, error) {
	out := ApartadosDTO{Carpetas: []ApartadoDTO{}, PuedeAbrir: s.d.AbrirCarpetaSistema != nil}
	base := filepath.Join(s.n.op.Datos, carpetaApartados)
	if !esCarpetaReal(base) {
		return out, nil
	}
	entradas, err := os.ReadDir(base)
	if err != nil {
		return out, validation.Nuevo(CodigoApartadoFallo, nil)
	}
	for _, e := range entradas {
		_, ruta, errN := s.n.apartado(e.Name())
		if errN != nil {
			continue
		}
		x := ApartadoDTO{Nombre: e.Name(), Fecha: fechaApartado(e.Name()), Bytes: bytesDe(ruta), Ruta: ruta}
		if p, errP := projects.AbrirCarpeta(ruta); errP == nil {
			x.Proyecto = p.Manifiesto.Proyecto.Nombre
		}
		out.Carpetas = append(out.Carpetas, x)
	}
	slices.SortFunc(out.Carpetas, func(a, b ApartadoDTO) int {
		if c := strings.Compare(b.Fecha, a.Fecha); c != 0 {
			return c
		}
		return strings.Compare(a.Nombre, b.Nombre)
	})
	return out, nil
}

// AbrirApartado muestra la carpeta en el gestor de archivos del sistema.
func (s *HistorialService) AbrirApartado(x RefApartadoDTO) error {
	_, ruta, err := s.n.apartado(x.Nombre)
	if err != nil {
		return err
	}
	if s.d.AbrirCarpetaSistema == nil || s.d.AbrirCarpetaSistema(ruta) != nil {
		return validation.Nuevo(CodigoAbrirNoDisponible, nil)
	}
	return nil
}

// EliminarApartado borra la carpeta y su contenido, sin seguir enlaces. La
// confirmación la pide la interfaz.
func (s *HistorialService) EliminarApartado(x RefApartadoDTO) error {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return err
	}
	base, ruta, err := s.n.apartado(x.Nombre)
	if err != nil {
		return err
	}
	if s.n.abiertoDentro(ruta) {
		return validation.Nuevo(CodigoApartadoEnUso, nil)
	}
	raiz, err := os.OpenRoot(base)
	if err != nil {
		return validation.Nuevo(CodigoApartadoFallo, nil)
	}
	defer func() { _ = raiz.Close() }()
	if err = raiz.RemoveAll(x.Nombre); err != nil {
		return validation.Nuevo(CodigoApartadoFallo, nil)
	}
	return nil
}

// abiertoDentro dice si hay un proyecto o un documento abierto en la carpeta.
func (n *Nucleo) abiertoDentro(carpeta string) bool {
	base := claveDestino(carpeta) + string(filepath.Separator)
	dentro := func(ruta string) bool {
		return ruta != "" && strings.HasPrefix(claveDestino(ruta)+string(filepath.Separator), base)
	}
	n.mu.Lock()
	for _, p := range n.proyectos {
		if dentro(p.raiz) || dentro(p.paquete) {
			n.mu.Unlock()
			return true
		}
	}
	n.mu.Unlock()
	return slices.ContainsFunc(n.docs.Rutas(), dentro)
}
