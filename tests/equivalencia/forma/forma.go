// Package forma fija lo que compara la prueba de equivalencia de 003 (T016,
// RF-103): la serialización canónica de la escena (internal/diagrams/canonico)
// y los diagnósticos sin texto. El identificador del documento y la revisión
// los asigna cada proceso, así que se sustituyen por valores fijos antes de
// comparar; el resto de la escena se compara byte a byte.
package forma

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/diagrams/canonico"
)

// DocumentoID y Revision fijos de la comparación.
const (
	DocumentoID       = "equivalencia"
	Revision    int64 = 0
)

// lenguajes con motor por extensión. 007 a 009 añaden aquí los suyos cuando
// sus motores existan; hoy solo DBML tiene motor (006).
var lenguajes = map[string]diagrams.Lenguaje{
	".dbml": diagrams.LenguajeDBML,
}

// Lenguaje devuelve el lenguaje de un archivo del corpus, o false si aún no
// tiene motor.
func Lenguaje(ruta string) (diagrams.Lenguaje, bool) {
	l, ok := lenguajes[strings.ToLower(filepath.Ext(ruta))]
	return l, ok
}

// Resultado es lo que se compara de un archivo del corpus.
type Resultado struct {
	Archivo      string          `json:"archivo"`
	Estado       string          `json:"estado"`
	Escena       json.RawMessage `json:"escena,omitempty"`
	Diagnosticos []Diagnostico   `json:"diagnosticos"`
}

// Diagnostico sin el documento, que cada proceso identifica a su manera.
type Diagnostico struct {
	Codigo     string            `json:"codigo"`
	Gravedad   string            `json:"gravedad"`
	Clase      string            `json:"clase"`
	Rango      *diagrams.Rango   `json:"rango,omitempty"`
	Parametros map[string]string `json:"parametros,omitempty"`
}

// Formar normaliza un resultado de escena para compararlo.
func Formar(archivo string, r diagrams.ResultadoEscena) (Resultado, error) {
	out := Resultado{Archivo: filepath.ToSlash(archivo), Estado: string(r.Estado), Diagnosticos: []Diagnostico{}}
	if r.Escena != nil {
		e := *r.Escena
		e.DocumentoID, e.Revision = DocumentoID, Revision
		b, err := canonico.Serializar(e)
		if err != nil {
			return Resultado{}, err
		}
		out.Escena = b
	}
	for _, d := range r.Diagnosticos {
		out.Diagnosticos = append(out.Diagnosticos, Diagnostico{
			Codigo: d.Codigo, Gravedad: string(d.Gravedad), Clase: string(d.Clase), Rango: d.Rango, Parametros: d.Parametros,
		})
	}
	return out, nil
}
