// Package forma fija lo que compara la prueba de equivalencia de 003 (T016,
// RF-103): la serialización canónica de la escena (internal/diagrams/canonico)
// y los diagnósticos sin texto. El identificador del documento y la revisión
// los asigna cada proceso, así que se sustituyen por valores fijos antes de
// comparar; el resto de la escena se compara byte a byte.
package forma

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/diagrams/canonico"
	"diagramas/internal/xmlsafe"
)

// DocumentoID y Revision fijos de la comparación.
const (
	DocumentoID       = "equivalencia"
	Revision    int64 = 0
)

// lenguajes con motor por extensión, como los tipos de documento de 002
// (nucleo.tipoPorExtension) y el lenguaje que pide la vista: DBML (006),
// secuencias en PlantUML y en la sintaxis de Diagrams (007, tipo «diagrams»
// de 002 para «.seq»), Mermaid (009; sequenceDiagram lo delega en 007) y BPMN,
// en XML y en sintaxis textual (008).
var lenguajes = map[string]diagrams.Lenguaje{
	".dbml":     diagrams.LenguajeDBML,
	".mmd":      diagrams.LenguajeMermaid,
	".mermaid":  diagrams.LenguajeMermaid,
	".puml":     diagrams.LenguajeSecuencias,
	".plantuml": diagrams.LenguajeSecuencias,
	".seq":      diagrams.LenguajeSecuencias,
	".bpmn":     diagrams.LenguajeBPMN,
}

// Texto es el texto con que la capa de documentos abre los bytes de un
// archivo: un .bpmn se decodifica con xmlsafe.Decodificar (ISO-8859-1) salvo
// que no se pueda o solo haya un BOM de UTF-8; el resto, tal cual. Refleja
// documents.textoDeArchivo (008 T016) y la prueba comprueba que coinciden.
func Texto(ruta string, datos []byte) string {
	if strings.ToLower(filepath.Ext(ruta)) != ".bpmn" {
		return string(datos)
	}
	t, err := xmlsafe.Decodificar(datos)
	if err != nil || bytes.HasPrefix(datos, []byte{0xEF, 0xBB, 0xBF}) && t == string(datos[3:]) {
		return string(datos)
	}
	return t
}

// Lenguaje devuelve el lenguaje de un archivo del corpus, o false si aún no
// tiene motor.
func Lenguaje(ruta string) (diagrams.Lenguaje, bool) {
	l, ok := lenguajes[strings.ToLower(filepath.Ext(ruta))]
	return l, ok
}

// Sintaxis es la que fija el tipo del documento de un archivo de secuencias
// (007 H-1): «plantuml» para .puml y .plantuml, «diagrams» para .seq; vacía en
// el resto de lenguajes.
func Sintaxis(ruta string) string {
	switch strings.ToLower(filepath.Ext(ruta)) {
	case ".puml", ".plantuml":
		return "plantuml"
	case ".seq":
		return "diagrams"
	}
	return ""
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
