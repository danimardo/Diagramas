package ddl

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

// Códigos de la validación previa a la emisión por @dbml/core (T020 y T028).
const (
	CodigoTipoNoValido  = "DDL-TIPO-NO-VALIDO"
	CodigoValorNoValido = "DDL-VALOR-NO-VALIDO"
	// CodigoSalidaNoSegura: el SQL generado contiene algo distinto de
	// CREATE, ALTER o COMMENT; no se escribe.
	CodigoSalidaNoSegura = "DDL-SALIDA-NO-SEGURA"
)

var (
	reSimple = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reTipo   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*( [A-Za-z_][A-Za-z0-9_]*)*( ?\(\s*([+-]?\d+|max)\s*(,\s*[+-]?\d+\s*)?\))?( ?(\[\d*\])+)?$`)
	reNumero = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$|^0[xX][0-9a-fA-F]+$`)
)

// TipoSeguro admite solo palabras, un parámetro numérico y corchetes de
// matriz: nada que cierre una comilla o añada una sentencia.
func TipoSeguro(t string) bool { return len(t) <= 128 && reTipo.MatchString(t) }

// NumeroSeguro admite un literal numérico.
func NumeroSeguro(v string) bool { return reNumero.MatchString(v) }

func sinControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == utf8.RuneError {
			return false
		}
	}
	return true
}

func cierreDe(d sql.Dialecto) string {
	switch d {
	case sql.SQLServer:
		return "]"
	case sql.MySQL, sql.MariaDB:
		return "`"
	}
	return `"`
}

// nombreEmitible: el identificador pasa los límites del dialecto, no lleva
// el carácter de cierre de las comillas ni de control. @dbml/core no duplica
// el cierre al entrecomillar, de modo que un nombre así no se puede escribir
// con seguridad.
func nombreEmitible(d sql.Dialecto, s string) error {
	if _, err := Identificador(d, s); err != nil {
		return err
	}
	if strings.Contains(s, cierreDe(d)) || !sinControl(s) {
		return identificadorNoValido("caracter")
	}
	return nil
}

// ValidarEmision comprueba todo el texto del usuario que pasaría a
// @dbml/core: identificadores, tipos, predeterminados, valores de
// enumeración y nombres de índices y claves.
func ValidarEmision(d sql.Dialecto, e Esquema) error {
	for _, t := range e.Tablas {
		for _, n := range []string{t.Nombre} {
			if err := nombreEmitible(d, n); err != nil {
				return err
			}
		}
		if t.Esquema != "" {
			if err := nombreEmitible(d, t.Esquema); err != nil {
				return err
			}
		}
		for _, c := range t.Columnas {
			if err := nombreEmitible(d, c.Nombre); err != nil {
				return err
			}
			if len(c.Enumeracion) == 0 && !TipoSeguro(c.Tipo) {
				return validation.Nuevo(CodigoTipoNoValido, nil)
			}
			if len(c.Enumeracion) > 0 && !reSimple.MatchString(t.Esquema+t.Nombre+"_"+c.Nombre) {
				return identificadorNoValido("enumeracion")
			}
			for _, v := range c.Enumeracion {
				if strings.ContainsAny(v, "'\\") || !sinControl(v) || len(v) > 255 {
					return validation.Nuevo(CodigoValorNoValido, map[string]string{"campo": "enumeracion"})
				}
			}
			if p := c.Predeterminado; p != nil && !predeterminadoSeguro(*p) {
				return validation.Nuevo(CodigoValorNoValido, map[string]string{"campo": "predeterminado"})
			}
		}
		for _, ix := range t.Indices {
			if ix.Nombre != "" {
				if err := nombreEmitible(d, ix.Nombre); err != nil {
					return err
				}
			}
			for _, c := range ix.Columnas {
				if err := nombreEmitible(d, c); err != nil {
					return err
				}
			}
		}
	}
	for _, f := range e.ClavesForaneas {
		if f.Nombre != "" {
			if err := nombreEmitible(d, f.Nombre); err != nil {
				return err
			}
		}
	}
	return nil
}

func predeterminadoSeguro(p Predeterminado) bool {
	switch p.Tipo {
	case "string":
		return !strings.ContainsAny(p.Valor, "'\\") && sinControl(p.Valor) && len(p.Valor) <= 1024
	case "number":
		return NumeroSeguro(p.Valor)
	case "boolean":
		v := strings.ToLower(p.Valor)
		return v == "true" || v == "false"
	case "expression":
		return ExpresionSegura(p.Valor) && sinControl(p.Valor)
	}
	return false
}

// ExpresionSegura admite solo nombres, números, cadenas, paréntesis
// equilibrados, comas, puntos y operadores; nunca «;», comentarios ni
// comillas sin cerrar. Lo demás se avisa y no se escribe.
func ExpresionSegura(s string) bool {
	if strings.TrimSpace(s) == "" || len(s) > 1024 {
		return false
	}
	nivel := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'':
			j := i + 1
			for ; j < len(s); j++ {
				if s[j] == '\'' {
					if j+1 < len(s) && s[j+1] == '\'' {
						j++
						continue
					}
					break
				}
			}
			if j >= len(s) {
				return false
			}
			i = j
		case c == '(':
			nivel++
		case c == ')':
			nivel--
			if nivel < 0 {
				return false
			}
		case c == '-' && i+1 < len(s) && s[i+1] == '-', c == '/' && i+1 < len(s) && s[i+1] == '*':
			return false
		case c == '_' || c == ' ' || c == ',' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
		case strings.IndexByte("+-*/%<>=!|&", c) >= 0:
		default:
			return false
		}
	}
	return nivel == 0
}
