// Package projects lee y escribe proyectos portables en carpeta o en paquete
// `.diagramas` (002, ADR-003, RF-096, RF-097): manifiesto, validación hostil,
// conversión, complemento visual y vínculos locales. No depende de Wails.
package projects

import (
	"strings"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// Códigos de error del contrato del manifiesto.
const (
	CodigoManifiestoIlegible = "PRY-MANIFIESTO-ILEGIBLE"
	CodigoFormatoPosterior   = "PRY-FORMATO-POSTERIOR"
	CodigoRutaNoValida       = "PRY-RUTA-NO-VALIDA"
	CodigoDuplicado          = "PRY-DUPLICADO"
	CodigoTopeSuperado       = "PRY-TOPE-SUPERADO"
	CodigoPaqueteIlegible    = "PRY-PAQUETE-ILEGIBLE"
)

// Topes de apertura de D-002-2 (R-004), a confirmar con la medición de T034.
type Topes struct {
	Entradas     int
	BytesEntrada int64
	BytesTotales int64
	Proporcion   int64
	// UmbralProporcion: la proporción solo se aplica a entradas mayores, para
	// no rechazar archivos pequeños y repetitivos (decidido por delegación).
	UmbralProporcion int64
	Profundidad      int
	LongitudRuta     int
	BytesManifiesto  int64
}

// TopesIniciales devuelve la tabla de R-004.
func TopesIniciales() Topes {
	return Topes{
		Entradas:         20000,
		BytesEntrada:     256 << 20,
		BytesTotales:     2 << 30,
		Proporcion:       100,
		UmbralProporcion: 1 << 20,
		Profundidad:      32,
		LongitudRuta:     240,
		BytesManifiesto:  MaxManifiesto,
	}
}

func rutaNoValida(motivo string) error {
	return validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": motivo})
}

func tope(campo string) error {
	return validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": campo})
}

var reservados = map[string]bool{"con": true, "prn": true, "aux": true, "nul": true, "conin$": true, "conout$": true}

func init() {
	for _, p := range []string{"com", "lpt"} {
		for _, n := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³"} {
			reservados[p+n] = true
		}
	}
}

// ValidarRuta comprueba una ruta relativa del proyecto: separador `/`, sin
// raíz, unidad, `..`, flujos alternativos, nombres reservados de Windows,
// nombres cortos con `~` ni segmentos acabados en punto o espacio (RF-097,
// T036). No aplica los topes de longitud y profundidad.
func ValidarRuta(ruta string) error {
	if ruta == "" || !utf8.ValidString(ruta) {
		return rutaNoValida("vacia")
	}
	for _, r := range ruta {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"|?*\`, r) {
			return rutaNoValida("caracter")
		}
	}
	for s := range strings.SplitSeq(ruta, "/") {
		switch {
		case s == "" || s == "." || s == "..":
			return rutaNoValida("segmento")
		case strings.HasSuffix(s, ".") || strings.HasSuffix(s, " "):
			return rutaNoValida("final")
		case reservados[strings.ToLower(strings.TrimRight(strings.SplitN(s, ".", 2)[0], " "))]:
			return rutaNoValida("reservado")
		case nombreCorto(s):
			return rutaNoValida("nombre-corto")
		}
	}
	return nil
}

// nombreCorto reconoce los nombres 8.3 de Windows, como PROGRA~1.
func nombreCorto(s string) bool {
	i := strings.IndexByte(s, '~')
	return i >= 0 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9'
}

// comprobarTopesRuta aplica longitud en caracteres y profundidad.
func comprobarTopesRuta(ruta string, t Topes) error {
	if utf8.RuneCountInString(ruta) > t.LongitudRuta {
		return tope("longitud-ruta")
	}
	if strings.Count(ruta, "/")+1 > t.Profundidad {
		return tope("profundidad")
	}
	return nil
}

// clave normaliza una ruta para detectar duplicados sin distinguir mayúsculas.
func clave(ruta string) string { return strings.ToLower(ruta) }
