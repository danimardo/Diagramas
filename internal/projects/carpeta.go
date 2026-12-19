package projects

import (
	"io"
	"os"
	"path/filepath"
)

// ProyectoAbierto es un proyecto en carpeta leído del disco.
type ProyectoAbierto struct {
	Raiz       string
	Manifiesto *Manifiesto
	// SoloLectura con un formato posterior legible (RF-080).
	SoloLectura bool
	// Faltan son los documentos no vinculados cuyo archivo no está.
	Faltan []string
}

// AbrirCarpeta lee el manifiesto de una carpeta de proyecto.
func AbrirCarpeta(raiz string) (*ProyectoAbierto, error) {
	f, err := os.Open(filepath.Join(raiz, "manifest.json")) //nolint:gosec // carpeta elegida por el usuario
	if err != nil {
		return nil, ilegible("sin-manifiesto")
	}
	datos, err := io.ReadAll(io.LimitReader(f, MaxManifiesto+1))
	_ = f.Close() // lectura
	if err != nil {
		return nil, ilegible("lectura")
	}
	m, err := LeerManifiesto(datos)
	if err != nil {
		return nil, err
	}
	p := &ProyectoAbierto{Raiz: raiz, Manifiesto: m, SoloLectura: m.Posterior()}
	for _, d := range m.Documentos {
		if d.Vinculado {
			continue
		}
		info, err := os.Lstat(filepath.Join(raiz, filepath.FromSlash(d.Ruta)))
		if err != nil || !info.Mode().IsRegular() {
			p.Faltan = append(p.Faltan, d.ID)
		}
	}
	return p, nil
}

// RutaDocumento devuelve la ruta absoluta de un documento no vinculado.
func (p *ProyectoAbierto) RutaDocumento(d Documento) string {
	return filepath.Join(p.Raiz, filepath.FromSlash(d.Ruta))
}
