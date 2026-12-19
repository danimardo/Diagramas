// Package validation reúne los topes y los errores estables que comparten
// todas las fronteras (VAL-002, VAL-003).
package validation

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Códigos estables comunes.
const (
	CodigoTope             = "VAL-TOPE-SUPERADO"
	CodigoCampoDesconocido = "VAL-CAMPO-DESCONOCIDO"
	CodigoJSONInvalido     = "VAL-JSON-INVALIDO"
)

// Error es un error estable que cruza las fronteras. El frontend traduce el
// código; los parámetros nunca contienen contenido del usuario.
type Error struct {
	Codigo     string            `json:"codigo"`
	Parametros map[string]string `json:"parametros,omitempty"`
	Operacion  string            `json:"operacion,omitempty"`
}

// Nuevo crea un error estable.
func Nuevo(codigo string, parametros map[string]string) *Error {
	return &Error{Codigo: codigo, Parametros: parametros}
}

// ConOperacion asigna la operación al error y lo devuelve.
func (e *Error) ConOperacion(op string) *Error {
	e.Operacion = op
	return e
}

func (e *Error) Error() string {
	if len(e.Parametros) == 0 {
		return e.Codigo
	}
	claves := make([]string, 0, len(e.Parametros))
	for k := range e.Parametros {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	partes := make([]string, 0, len(claves))
	for _, k := range claves {
		partes = append(partes, k+"="+e.Parametros[k])
	}
	return e.Codigo + " (" + strings.Join(partes, ", ") + ")"
}

// Es indica si err es un error estable con el código indicado.
func Es(err error, codigo string) bool {
	var e *Error
	return errors.As(err, &e) && e.Codigo == codigo
}

func tope(campo string, maximo int) *Error {
	return Nuevo(CodigoTope, map[string]string{"campo": campo, "maximo": strconv.Itoa(maximo)})
}

// TextoMax limita un texto a maximo caracteres.
func TextoMax(campo, valor string, maximo int) error {
	if utf8.RuneCountInString(valor) > maximo {
		return tope(campo, maximo)
	}
	return nil
}

// BytesMax limita un texto a maximo bytes.
func BytesMax(campo, valor string, maximo int) error {
	if len(valor) > maximo {
		return tope(campo, maximo)
	}
	return nil
}

// CantidadMax limita un número de elementos.
func CantidadMax(campo string, n, maximo int) error {
	if n > maximo {
		return tope(campo, maximo)
	}
	return nil
}

// DecodificarEstricto decodifica un único valor JSON de hasta maxBytes y
// rechaza los campos desconocidos y los datos sobrantes.
func DecodificarEstricto(datos []byte, destino any, maxBytes int) error {
	if len(datos) > maxBytes {
		return tope("json", maxBytes)
	}
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		if strings.HasPrefix(err.Error(), "json: unknown field ") {
			campo := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return Nuevo(CodigoCampoDesconocido, map[string]string{"campo": acotar(campo)})
		}
		return Nuevo(CodigoJSONInvalido, nil)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Nuevo(CodigoJSONInvalido, nil)
	}
	return nil
}

// acotar limita el nombre de campo devuelto para que el error no transporte
// texto arbitrario largo.
func acotar(s string) string {
	const max = 32
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= max {
			break
		}
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Comprobar devuelve el primer error no nulo.
func Comprobar(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
