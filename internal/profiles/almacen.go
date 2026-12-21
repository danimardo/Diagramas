package profiles

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"diagramas/internal/validation"
)

// Almacen guarda los perfiles en perfiles/<nombre>.json dentro de la raíz
// del proyecto. os.Root impide salir de ella.
type Almacen struct {
	raiz *os.Root
}

// NuevoAlmacen usa la raíz del proyecto.
func NuevoAlmacen(raiz *os.Root) *Almacen { return &Almacen{raiz: raiz} }

// RutaArchivo es la ruta relativa de un perfil dentro de la raíz del
// proyecto (perfiles/<nombre>.json); rechaza los nombres no válidos.
func RutaArchivo(nombre string) (string, error) { return ruta(nombre) }

func ruta(nombre string) (string, error) {
	if !reNombre.MatchString(nombre) {
		return "", noValido("nombre")
	}
	return carpetaBase + "/" + nombre + ".json", nil
}

// Listar devuelve los nombres de los perfiles válidos, ordenados; los
// dañados se omiten sin modificarlos.
func (a *Almacen) Listar() ([]string, error) {
	entradas, err := fs.ReadDir(a.raiz.FS(), carpetaBase)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entradas {
		nombre, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() {
			continue
		}
		if p, err := a.Cargar(nombre); err == nil && p.Nombre == nombre {
			out = append(out, nombre)
		}
	}
	slices.Sort(out)
	return out, nil
}

// Cargar lee y valida un perfil.
func (a *Almacen) Cargar(nombre string) (Perfil, error) {
	r, err := ruta(nombre)
	if err != nil {
		return Perfil{}, err
	}
	f, err := a.raiz.Open(r)
	if errors.Is(err, fs.ErrNotExist) {
		return Perfil{}, validation.Nuevo(CodigoNoEncontrado, nil)
	}
	if err != nil {
		return Perfil{}, err
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return Perfil{}, err
	}
	return Leer(datos)
}

// Guardar escribe el perfil en un temporal y lo renombra.
func (a *Almacen) Guardar(p Perfil) error {
	datos, err := Codificar(p)
	if err != nil {
		return err
	}
	r, err := ruta(p.Nombre)
	if err != nil {
		return err
	}
	if err := a.raiz.MkdirAll(carpetaBase, 0o750); err != nil {
		return err
	}
	var sufijo [6]byte
	if _, err := rand.Read(sufijo[:]); err != nil {
		return err
	}
	tmp := carpetaBase + "/." + p.Nombre + "." + hex.EncodeToString(sufijo[:]) + ".tmp"
	if err := a.raiz.WriteFile(tmp, datos, 0o600); err != nil {
		return err
	}
	if err := a.raiz.Rename(tmp, r); err != nil {
		_ = a.raiz.Remove(tmp)
		return err
	}
	return nil
}

// Borrar elimina un perfil.
func (a *Almacen) Borrar(nombre string) error {
	r, err := ruta(nombre)
	if err != nil {
		return err
	}
	if err := a.raiz.Remove(r); errors.Is(err, fs.ErrNotExist) {
		return validation.Nuevo(CodigoNoEncontrado, nil)
	} else if err != nil {
		return err
	}
	return nil
}
