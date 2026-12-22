// Package canonico serializa una escena en su forma canónica (RF-103,
// contracts/escena.md): JSON UTF-8 con claves en orden fijo, números con un
// máximo de 3 decimales y sin -0, elementos y relaciones ordenados por id y
// sin campos vacíos. Es lo que comparan el escritorio y la CLI.
package canonico

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strconv"

	"diagramas/internal/diagrams"
)

// ErrNoFinito indica una coordenada NaN o infinita, sin forma canónica.
var ErrNoFinito = errors.New("número no finito en la escena")

// num es un número con como mucho 3 decimales y sin -0.
type num float64

func (n num) MarshalJSON() ([]byte, error) {
	v := float64(n)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, ErrNoFinito
	}
	v = math.Round(v*1000) / 1000
	if v == 0 {
		v = 0 // sin -0
	}
	return strconv.AppendFloat(nil, v, 'f', -1, 64), nil
}

// Los tipos siguientes fijan el orden de las claves y omiten lo vacío.
type rect struct {
	X     num `json:"x"`
	Y     num `json:"y"`
	Ancho num `json:"ancho"`
	Alto  num `json:"alto"`
}

type punto struct {
	X num `json:"x"`
	Y num `json:"y"`
}

type rango struct {
	Desde int `json:"desde"`
	Hasta int `json:"hasta"`
}

type motor struct {
	Nombre  string `json:"nombre"`
	Version string `json:"version"`
}

type elemento struct {
	ID        string `json:"id"`
	Tipo      string `json:"tipo"`
	Geometria rect   `json:"geometria"`
	Estilo    string `json:"estilo,omitempty"`
	Etiqueta  string `json:"etiqueta,omitempty"`
	Rango     *rango `json:"rango,omitempty"`
	Padre     string `json:"padre,omitempty"`
}

type relacion struct {
	ID           string  `json:"id"`
	Tipo         string  `json:"tipo"`
	Origen       string  `json:"origen"`
	Destino      string  `json:"destino"`
	Puntos       []punto `json:"puntos,omitempty"`
	Estilo       string  `json:"estilo,omitempty"`
	Cardinalidad string  `json:"cardinalidad,omitempty"`
	Rango        *rango  `json:"rango,omitempty"`
}

type escena struct {
	DocumentoID string     `json:"documentoId"`
	Revision    int64      `json:"revision"`
	Estado      string     `json:"estado"`
	Motor       motor      `json:"motor"`
	Elementos   []elemento `json:"elementos,omitempty"`
	Relaciones  []relacion `json:"relaciones,omitempty"`
	Limites     rect       `json:"limites"`
}

func aRect(r diagrams.Rect) rect { return rect{num(r.X), num(r.Y), num(r.Ancho), num(r.Alto)} }

func aRango(r *diagrams.Rango) *rango {
	if r == nil {
		return nil
	}
	return &rango{r.Desde, r.Hasta}
}

// Serializar devuelve la forma canónica de e sin modificarla.
func Serializar(e diagrams.Escena) ([]byte, error) {
	c := escena{
		DocumentoID: e.DocumentoID, Revision: e.Revision, Estado: string(e.Estado),
		Motor:   motor{e.Motor.Nombre, e.Motor.Version},
		Limites: aRect(e.Limites),
	}
	for _, el := range e.Elementos {
		c.Elementos = append(c.Elementos, elemento{
			ID: string(el.ID), Tipo: el.Tipo, Geometria: aRect(el.Geometria), Estilo: el.Estilo,
			Etiqueta: el.Etiqueta, Rango: aRango(el.Rango), Padre: string(el.Padre),
		})
	}
	for _, r := range e.Relaciones {
		x := relacion{
			ID: string(r.ID), Tipo: r.Tipo, Origen: string(r.Origen), Destino: string(r.Destino),
			Estilo: r.Estilo, Cardinalidad: r.Cardinalidad, Rango: aRango(r.Rango),
		}
		for _, p := range r.Puntos {
			x.Puntos = append(x.Puntos, punto{num(p.X), num(p.Y)})
		}
		c.Relaciones = append(c.Relaciones, x)
	}
	slices.SortFunc(c.Elementos, func(a, b elemento) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(c.Relaciones, func(a, b relacion) int { return cmp.Compare(a.ID, b.ID) })

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(c); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}
