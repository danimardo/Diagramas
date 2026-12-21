// Package entorno gestiona la entrada de diagramas-cli en el PATH del usuario
// (016 RF-132). La lógica de texto es pura y portable; el registro de Windows
// está en registro_windows.go. Solo se toca `HKCU\Environment`: nunca el PATH
// del sistema ni con elevación.
package entorno

import (
	"errors"
	"os"
	"regexp"
	"strings"
)

// MaxValorEntorno es el límite de Windows para una variable de entorno
// (32 767 caracteres). Un valor mayor se rechaza antes de escribir: nunca se
// trunca.
const MaxValorEntorno = 32767

var (
	// ErrCarpeta indica una carpeta que no puede ir en el PATH.
	ErrCarpeta = errors.New("la carpeta no es válida para el PATH")
	// ErrDemasiadoLargo indica que el valor resultante superaría el límite.
	ErrDemasiadoLargo = errors.New("el PATH resultante superaría el límite de Windows")
)

var variable = regexp.MustCompile(`%([^%]+)%`)

// normal deja una entrada en una forma comparable: sin espacios ni comillas
// extremas, sin barra final, con las variables %X% expandidas y en minúsculas.
func normal(e string) string {
	e = strings.TrimSpace(e)
	e = strings.Trim(e, `"`)
	e = variable.ReplaceAllStringFunc(e, func(m string) string {
		if v, ok := os.LookupEnv(m[1 : len(m)-1]); ok {
			return v
		}
		return m
	})
	for len(e) > 3 && (strings.HasSuffix(e, `\`) || strings.HasSuffix(e, "/")) {
		e = e[:len(e)-1]
	}
	return strings.ToLower(strings.ReplaceAll(e, "/", `\`))
}

// Contiene dice si el PATH ya tiene la carpeta (sin distinguir mayúsculas,
// barra final ni variables).
func Contiene(actual, carpeta string) bool {
	buscada := normal(carpeta)
	for _, p := range strings.Split(actual, ";") {
		if p != "" && normal(p) == buscada {
			return true
		}
	}
	return false
}

// ValidarCarpeta rechaza lo que rompería el valor: vacío, `;`, caracteres de
// control y comillas. Con valor expandible, tampoco admite `%`.
func ValidarCarpeta(carpeta string, expandible bool) error {
	if strings.TrimSpace(carpeta) == "" || strings.ContainsAny(carpeta, ";\"") {
		return ErrCarpeta
	}
	for _, r := range carpeta {
		if r < 0x20 || r == 0x7f {
			return ErrCarpeta
		}
	}
	if expandible && strings.Contains(carpeta, "%") {
		return ErrCarpeta
	}
	if len(carpeta) < 3 || carpeta[1] != ':' {
		return ErrCarpeta
	}
	return nil
}

// Anadir devuelve el PATH con la carpeta al final. Conserva íntegro lo que
// había (incluidas entradas vacías y el `;` final). Si ya estaba, no cambia.
func Anadir(actual, carpeta string) (nuevo string, anadida bool, err error) {
	if Contiene(actual, carpeta) {
		return actual, false, nil
	}
	switch {
	case actual == "":
		nuevo = carpeta
	case strings.HasSuffix(actual, ";"):
		nuevo = actual + carpeta + ";"
	default:
		nuevo = actual + ";" + carpeta
	}
	if len(nuevo) > MaxValorEntorno {
		return actual, false, ErrDemasiadoLargo
	}
	return nuevo, true, nil
}

// Quitar devuelve el PATH sin las entradas que son exactamente la carpeta;
// el resto no se toca. Es la inversa de Anadir.
func Quitar(actual, carpeta string) (nuevo string, quitada bool) {
	buscada := normal(carpeta)
	partes := strings.Split(actual, ";")
	var resto []string
	for _, p := range partes {
		if p != "" && normal(p) == buscada {
			quitada = true
			continue
		}
		resto = append(resto, p)
	}
	if !quitada {
		return actual, false
	}
	return strings.Join(resto, ";"), true
}
