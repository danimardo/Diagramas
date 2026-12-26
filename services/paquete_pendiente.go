package services

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"diagramas/internal/projects"
	"diagramas/internal/recovery"
)

// La carpeta de trabajo de un paquete puede ser el único lugar donde está lo
// guardado si el reempaquetado falló. Junto a ella se anota (el «sello») el
// estado en que coincidía con el paquete; si al reabrir ya no coincide, no se
// borra: se reutiliza si el paquete sigue igual y, si no, se aparta.

type selloPaquete struct {
	Ruta    string `json:"ruta"`    // clave de la ruta del paquete
	Paquete string `json:"paquete"` // huella del paquete
	Carpeta string `json:"carpeta"` // huella del contenido de la carpeta
}

func rutaSello(trabajo string) string { return trabajo + ".sello" }

// huellaCarpeta resume las rutas y el contenido de los archivos.
func huellaCarpeta(raiz string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			return err
		}
		contenido := ""
		if d.Type().IsRegular() {
			contenido = huellaArchivo(ruta)
		}
		_, err = fmt.Fprintf(h, "%q %s\n", filepath.ToSlash(rel), contenido)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

func leerSello(trabajo string) (selloPaquete, bool) {
	var s selloPaquete
	datos, err := os.ReadFile(rutaSello(trabajo))
	return s, err == nil && json.Unmarshal(datos, &s) == nil
}

// sellar anota que la carpeta, con la huella dada, coincide con el paquete. Si
// no se puede anotar, la próxima apertura compara con el contenido del paquete.
func (n *Nucleo) sellar(trabajo, paquete, huellaPaquete, carpeta string) {
	datos, err := json.Marshal(selloPaquete{Ruta: claveDestino(paquete), Paquete: huellaPaquete, Carpeta: carpeta})
	if err == nil {
		err = recovery.EscribirSeguro(rutaSello(trabajo), datos)
	}
	if err != nil {
		_ = os.Remove(rutaSello(trabajo)) // un sello antiguo no vale
	}
}

// sinEmpaquetar dice si la carpeta de trabajo tiene algo que el paquete no:
// ni coincide con su sello ni con el contenido actual del paquete.
func sinEmpaquetar(trabajo, paquete string) (bool, error) {
	if !existe(trabajo) {
		return false, nil
	}
	actual, err := huellaCarpeta(trabajo)
	if err != nil {
		return false, err
	}
	if s, ok := leerSello(trabajo); ok && s.Carpeta == actual {
		return false, nil
	}
	tmp, err := os.MkdirTemp(filepath.Dir(trabajo), ".comparar-*")
	if err != nil {
		return false, err
	}
	defer func() { _ = os.RemoveAll(tmp) }() // temporal propio
	extraido := filepath.Join(tmp, "p")
	if err = projects.ExtraerPaquete(paquete, extraido, projects.TopesIniciales()); err != nil {
		return false, err
	}
	enPaquete, err := huellaCarpeta(extraido)
	return err == nil && enPaquete != actual, err
}

// prepararTrabajo deja en trabajo lo que se va a abrir sin borrar nunca nada
// que no esté en el paquete. Devuelve el aviso, si lo hay.
func (n *Nucleo) prepararTrabajo(trabajo, paquete string) (*SinEmpaquetarDTO, error) {
	pendiente, err := sinEmpaquetar(trabajo, paquete)
	if err != nil {
		return nil, err
	}
	var aviso *SinEmpaquetarDTO
	if pendiente {
		s, ok := leerSello(trabajo)
		if ok && s.Ruta == claveDestino(paquete) && s.Paquete == huellaArchivo(paquete) {
			// El paquete no ha cambiado: la carpeta es la versión más nueva.
			if _, errAbrir := projects.AbrirCarpeta(trabajo); errAbrir == nil {
				return &SinEmpaquetarDTO{Tipo: PendienteRecuperado, Carpeta: trabajo}, nil
			}
		}
		var destino string
		destino, err = n.apartar(trabajo)
		if err != nil {
			return nil, err
		}
		aviso = &SinEmpaquetarDTO{Tipo: PendienteApartado, Carpeta: destino}
	}
	_ = os.Remove(rutaSello(trabajo))            // deja de valer
	if err = os.RemoveAll(trabajo); err != nil { // carpeta propia, ya empaquetada
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(trabajo), 0o750); err != nil {
		return nil, err
	}
	if err = projects.ExtraerPaquete(paquete, trabajo, projects.TopesIniciales()); err != nil {
		return nil, err
	}
	huella, err := huellaCarpeta(trabajo)
	if err != nil {
		return nil, err
	}
	n.sellar(trabajo, paquete, huellaArchivo(paquete), huella)
	return aviso, nil
}

// apartar mueve la carpeta de trabajo fuera de las cachés, a
// <datos>/pendientes, sin pisar otra anterior.
func (n *Nucleo) apartar(trabajo string) (string, error) {
	base := filepath.Join(n.op.Datos, "pendientes")
	if err := os.MkdirAll(base, 0o750); err != nil {
		return "", err
	}
	nombre := filepath.Base(trabajo) + "-" + n.op.Reloj.Ahora().Format("20060102-150405")
	destino := filepath.Join(base, nombre)
	for i := 2; i < 1000; i++ {
		if _, err := os.Lstat(destino); errors.Is(err, fs.ErrNotExist) {
			break
		}
		destino = filepath.Join(base, fmt.Sprintf("%s-%d", nombre, i))
	}
	return destino, os.Rename(trabajo, destino)
}
