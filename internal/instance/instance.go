// Package instance valida los argumentos que reenvía una segunda instancia
// del escritorio (VAL-006). Son entrada no confiable: solo se aceptan rutas
// existentes, legibles y de un tipo admitido, y el resto se descarta por
// motivo sin ejecutar acciones.
package instance

import (
	"os"
	"path/filepath"
	"strings"
)

// Topes de la entrada.
const (
	MaxArgumentos     = 64
	MaxBytesArgumento = 32 * 1024
)

// Motivo es un código cerrado de descarte.
type Motivo string

// Motivos de descarte.
const (
	MotivoExceso             Motivo = "exceso"
	MotivoDemasiadoLargo     Motivo = "demasiado-largo"
	MotivoVacio              Motivo = "vacio"
	MotivoOpcion             Motivo = "opcion"
	MotivoDirectorioInvalido Motivo = "directorio-invalido"
	MotivoInexistente        Motivo = "inexistente"
	MotivoNoEsArchivo        Motivo = "no-es-archivo"
	MotivoNoLegible          Motivo = "no-legible"
	MotivoTipoNoAdmitido     Motivo = "tipo-no-admitido"
)

// Descarte describe un argumento descartado sin su ruta.
type Descarte struct {
	Motivo    Motivo
	Extension string
}

// Resultado de la validación.
type Resultado struct {
	Aceptadas   []string
	Descartados map[Motivo]int
	Detalle     []Descarte
}

func (r *Resultado) descartar(m Motivo, ruta string) {
	r.Descartados[m]++
	r.Detalle = append(r.Detalle, Descarte{Motivo: m, Extension: extension(ruta)})
}

// extension devuelve la extensión acotada, sin el nombre ni la ruta.
func extension(ruta string) string {
	if len(ruta) > MaxBytesArgumento {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(ruta))
	if len(ext) > 16 || strings.ContainsAny(ext, `\/:*?"<>| `) {
		return ""
	}
	return ext
}

// Validar comprueba los argumentos recibidos. dir es el directorio de trabajo
// de la segunda instancia y tipos la lista de extensiones admitidas, en
// minúsculas y con el punto. En 001 la lista está vacía.
func Validar(args []string, dir string, tipos []string) Resultado {
	r := Resultado{Descartados: map[Motivo]int{}}
	admitidas := make(map[string]bool, len(tipos))
	for _, t := range tipos {
		admitidas[strings.ToLower(t)] = true
	}
	for i, arg := range args {
		if i >= MaxArgumentos {
			r.descartar(MotivoExceso, "")
			continue
		}
		if len(arg) > MaxBytesArgumento {
			r.descartar(MotivoDemasiadoLargo, "")
			continue
		}
		if strings.TrimSpace(arg) == "" {
			r.descartar(MotivoVacio, "")
			continue
		}
		if strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "/") && !filepath.IsAbs(arg) {
			r.descartar(MotivoOpcion, "")
			continue
		}
		ruta := arg
		if !filepath.IsAbs(ruta) {
			if !filepath.IsAbs(dir) {
				r.descartar(MotivoDirectorioInvalido, arg)
				continue
			}
			ruta = filepath.Join(dir, ruta)
		}
		ruta = filepath.Clean(ruta)
		if !admitidas[strings.ToLower(filepath.Ext(ruta))] {
			r.descartar(MotivoTipoNoAdmitido, ruta)
			continue
		}
		info, err := os.Stat(ruta)
		if err != nil {
			r.descartar(MotivoInexistente, ruta)
			continue
		}
		if !info.Mode().IsRegular() {
			r.descartar(MotivoNoEsArchivo, ruta)
			continue
		}
		f, err := os.Open(ruta)
		if err != nil {
			r.descartar(MotivoNoLegible, ruta)
			continue
		}
		_ = f.Close() // solo se abrió para comprobar que es legible
		r.Aceptadas = append(r.Aceptadas, ruta)
	}
	return r
}
