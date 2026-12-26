package cli

import (
	"errors"
	"path/filepath"
	"strconv"

	"diagramas/internal/identidad"
	"diagramas/internal/profiles"
	"diagramas/internal/validation"
)

// Motivos del perfil de exportación (RF-047, RF-087).
const (
	MotivoPerfilNoEncontrado = "CLI-PERFIL-NO-ENCONTRADO"
	MotivoPerfilExcluido     = "CLI-PERFIL-EXCLUIDO"
	maxPerfilBytes           = 64 << 10
)

// perfilCargado es el perfil de una carpeta de entrada, o el error por el que
// no se pudo leer (un perfil ilegible falla cerrado: nada se exporta con esa
// entrada, para no incluir lo que el perfil excluye).
type perfilCargado struct {
	p      profiles.Perfil
	motivo string
}

// cargadorPerfiles lee perfiles/<nombre>.json de la carpeta de cada entrada,
// solo dentro de las raíces de lectura autorizadas (RF-023).
type cargadorPerfiles struct {
	nombre string
	raices *Raices
	cache  map[string]*perfilCargado
}

func nuevoCargador(nombre string, r *Raices) *cargadorPerfiles {
	if nombre == "" {
		return nil
	}
	return &cargadorPerfiles{nombre: nombre, raices: r, cache: map[string]*perfilCargado{}}
}

func (c *cargadorPerfiles) de(raiz string) *perfilCargado {
	if c == nil {
		return nil
	}
	if p, ok := c.cache[raiz]; ok {
		return p
	}
	pc := &perfilCargado{}
	c.cache[raiz] = pc
	rel, err := profiles.RutaArchivo(c.nombre)
	if err != nil {
		pc.motivo = motivoDeError(err)
		return pc
	}
	datos, err := c.raices.Leer(filepath.Join(raiz, filepath.FromSlash(rel)), maxPerfilBytes)
	if err != nil {
		pc.motivo = MotivoPerfilNoEncontrado
		return pc
	}
	p, err := profiles.Leer(datos)
	if err != nil || p.Nombre != c.nombre {
		pc.motivo = "CLI-PERFIL-NO-VALIDO"
		if v, ok := validationDe(err); ok {
			pc.motivo = v
		}
		return pc
	}
	pc.p = p
	return pc
}

func validationDe(err error) (string, bool) {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo, true
	}
	return "", false
}

// formatosDelPerfil son los formatos del perfil con los nombres de la CLI.
func (pc *perfilCargado) formatos() []string {
	if pc == nil || pc.motivo != "" {
		return nil
	}
	var out []string
	for _, f := range pc.p.Salida.Formatos {
		if f == "md" {
			f = "markdown"
		}
		out = append(out, f)
	}
	return out
}

// identidad es la que el perfil escribe sobre la plantilla, o nil.
func (pc *perfilCargado) identidad() *identidad.Identidad {
	if pc == nil || pc.motivo != "" {
		return nil
	}
	return pc.p.Salida.Identidad
}

// excluye indica si el perfil deja fuera un documento (ruta relativa a la
// carpeta de la entrada, con «/»).
func (pc *perfilCargado) excluye(relativa string) bool {
	if pc == nil || pc.motivo != "" {
		return false
	}
	return pc.p.Excluido(relativa)
}

// aplicar rellena la fuente «perfil» de RF-047 y las exclusiones de RF-087.
func (pc *perfilCargado) aplicar(f *Fuentes) {
	if pc == nil || pc.motivo != "" {
		return
	}
	m := map[string]string{}
	s := pc.p.Salida
	if s.Tema != "" {
		m["theme"] = s.Tema
	}
	if s.Pagina != "" {
		m["page-size"] = s.Pagina
	}
	if s.Escala != nil {
		m["scale"] = strconv.FormatFloat(*s.Escala, 'f', -1, 64)
	}
	if s.UmbralTexto != nil {
		m["min-font-size"] = strconv.FormatFloat(*s.UmbralTexto, 'f', -1, 64)
	}
	if s.Plantilla != "" {
		m["template"] = s.Plantilla
	}
	f.Perfil = m
	if pc.p.ExcluyeFuente() {
		f.Excluidas = append(f.Excluidas, "include-source")
	}
}
