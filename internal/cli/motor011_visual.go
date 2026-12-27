package cli

// El complemento del documento y los estilos del proyecto (011 RF-042c). Se
// leen con Solicitud.Leer, que no sale de las raíces autorizadas.

import (
	"path/filepath"

	"diagramas/internal/export"
	"diagramas/internal/projects"
)

const maxVisual = projects.MaxManifiesto

func rutaEstilos(d Documento) string {
	if d.RaizProyecto == "" {
		return ""
	}
	return filepath.Join(d.RaizProyecto, "estilos", "estilos.json")
}

// rutasVisuales son los archivos presentes que cambian la salida: entran en la
// huella de --update.
func rutasVisuales(s Solicitud) []string {
	docs := s.Documentos
	if docs == nil {
		docs = []Documento{s.Documento}
	}
	var out []string
	vistas := map[string]bool{}
	for _, d := range docs {
		for _, r := range []string{projects.RutaComplemento(d.Ruta), rutaEstilos(d)} {
			if d.Ruta == "" || r == "" || vistas[r] || s.Leer == nil {
				continue
			}
			vistas[r] = true
			if _, err := s.Leer(r, maxVisual); err == nil {
				out = append(out, r)
			}
		}
	}
	return out
}

// visualDe devuelve lo guardado de un documento, o nil si no hay nada. Un
// archivo ilegible da su aviso y la colocación automática.
func visualDe(leer func(string, int64) ([]byte, error), d Documento) (*export.Visual, string) {
	if leer == nil || d.Ruta == "" {
		return nil, ""
	}
	complemento, errC := leer(projects.RutaComplemento(d.Ruta), maxVisual)
	var estilos []byte
	if r := rutaEstilos(d); r != "" {
		if b, err := leer(r, maxVisual); err == nil {
			estilos = b
		}
	}
	if errC != nil {
		if estilos == nil {
			return nil, ""
		}
		complemento = []byte(`{"formato":1}`)
	}
	v, err := export.LeerVisual(complemento)
	if err != nil {
		return nil, export.CodigoVisualNoValido
	}
	if estilos != nil && v.AnadirEstilosProyecto(estilos) != nil {
		return &v, export.CodigoVisualNoValido
	}
	return &v, ""
}
