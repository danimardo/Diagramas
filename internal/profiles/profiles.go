// Package profiles gestiona los perfiles de exportación del proyecto
// (RF-034, RF-035 y RF-087; research.md R-004): selección manual o
// dinámica, exclusiones que prevalecen sobre los parámetros ordinarios y
// almacenamiento en perfiles/<nombre>.json. Sin credenciales, permisos ni
// rutas absolutas. No depende de Wails ni del formato de salida.
package profiles

import (
	"bytes"
	"encoding/json"
	"math"
	"path"
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/identidad"
	"diagramas/internal/validation"
)

// Códigos estables (contracts/servicios.md).
const (
	// CodigoNoValido: el perfil no cumple su formato. Parámetro campo.
	CodigoNoValido = "EXP-PERFIL-NO-VALIDO"
	// CodigoExcluye: un parámetro ordinario pide lo que el perfil excluye.
	// Parámetro campo (fuente, sql o documentos), nunca el contenido
	// (CA-PERFIL-01).
	CodigoExcluye = "EXP-PERFIL-EXCLUYE"
	// CodigoNoEncontrado: no existe un perfil con ese nombre.
	CodigoNoEncontrado = "EXP-PERFIL-NO-ENCONTRADO"
)

const (
	formato     = "diagramas.perfil"
	version     = 1
	maxBytes    = 64 << 10
	maxLista    = 1000
	maxCadena   = 240
	carpetaBase = "perfiles"
)

// Dinamica: dentro de cada criterio basta una coincidencia; entre
// criterios, todos los no vacíos.
type Dinamica struct {
	Carpetas  []string `json:"carpetas,omitempty"`
	Nombres   []string `json:"nombres,omitempty"`
	Tipos     []string `json:"tipos,omitempty"`
	Etiquetas []string `json:"etiquetas,omitempty"`
}

// Seleccion manual (por omisión) o dinámica.
type Seleccion struct {
	Manual   []string  `json:"manual,omitempty"`
	Dinamica *Dinamica `json:"dinamica,omitempty"`
}

// Exclusiones. Fuente nil equivale a excluida (RF-035).
type Exclusiones struct {
	Documentos []string `json:"documentos,omitempty"`
	Fuente     *bool    `json:"fuente,omitempty"`
	SQL        bool     `json:"sql,omitempty"`
}

// Salida guardada en el perfil.
type Salida struct {
	Formatos  []string `json:"formatos,omitempty"`
	Plantilla string   `json:"plantilla,omitempty"`
	// Identidad escrita sobre la plantilla (RF-036).
	Identidad   *identidad.Identidad `json:"identidad,omitempty"`
	Tema        string               `json:"tema,omitempty"`
	Pagina      string               `json:"pagina,omitempty"`
	Escala      *float64             `json:"escala,omitempty"`
	UmbralTexto *float64             `json:"umbralTexto,omitempty"`
}

// Perfil de exportación (data-model.md, PerfilExportacion).
type Perfil struct {
	Formato     string      `json:"formato"`
	Version     int         `json:"version"`
	Nombre      string      `json:"nombre"`
	Seleccion   Seleccion   `json:"seleccion"`
	Exclusiones Exclusiones `json:"exclusiones"`
	Salida      Salida      `json:"salida"`
}

// Candidato es un documento del proyecto: ruta relativa con «/», tipo y
// etiquetas.
type Candidato struct {
	Ruta      string
	Tipo      string
	Etiquetas []string
}

var (
	reNombre     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	rePlantilla  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	reEtiqueta   = regexp.MustCompile(`^[^\x00-\x1f\x7f]{1,64}$`)
	reCredencial = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://|[^\s:/@]+:[^\s/@]*@[^\s@]+`)
	formatos     = []string{"pdf", "svg", "png", "webp", "html", "md"}
	temas        = []string{"claro", "oscuro", "monocromatico", "personalizado"}
	paginas      = []string{"A0", "A1", "A2", "A3", "A4", "carta", "automatico"}
)

func noValido(campo string) error {
	return validation.Nuevo(CodigoNoValido, map[string]string{"campo": campo})
}

func excluye(campo string) error {
	return validation.Nuevo(CodigoExcluye, map[string]string{"campo": campo})
}

// rutaRelativa: sin unidad, raíz, UNC, esquema, «..», vacíos ni controles.
func rutaRelativa(s string) bool {
	if s == "" || len(s) > maxCadena || strings.ContainsAny(s, "\x00:\\") || strings.HasPrefix(s, "/") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	for parte := range strings.SplitSeq(s, "/") {
		if parte == "" || parte == ".." || parte == "." {
			return false
		}
	}
	return true
}

func patronValido(s string) bool {
	if !rutaRelativa(s) {
		return false
	}
	_, err := path.Match(s, "")
	return err == nil
}

// Leer decodifica y valida un perfil.
func Leer(datos []byte) (Perfil, error) {
	var p Perfil
	if err := validation.DecodificarEstricto(datos, &p, maxBytes); err != nil {
		return Perfil{}, err
	}
	return p, p.Validar()
}

// Codificar devuelve el JSON estable del perfil.
func Codificar(p Perfil) ([]byte, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Validar comprueba el formato, las rutas relativas y la ausencia de
// credenciales.
func (p Perfil) Validar() error {
	switch {
	case p.Formato != formato:
		return noValido("formato")
	case p.Version != version:
		return noValido("version")
	case !reNombre.MatchString(p.Nombre) || reCredencial.MatchString(p.Nombre):
		return noValido("nombre")
	}
	d := p.Seleccion.Dinamica
	if d == nil {
		d = &Dinamica{}
	}
	listas := []struct {
		campo   string
		valores []string
		valida  func(string) bool
	}{
		{"seleccion.manual", p.Seleccion.Manual, rutaRelativa},
		{"seleccion.dinamica.carpetas", d.Carpetas, rutaRelativa},
		{"seleccion.dinamica.nombres", d.Nombres, func(s string) bool { return patronValido(s) && !strings.Contains(s, "/") }},
		{"seleccion.dinamica.tipos", d.Tipos, reNombre.MatchString},
		{"seleccion.dinamica.etiquetas", d.Etiquetas, reEtiqueta.MatchString},
		{"exclusiones.documentos", p.Exclusiones.Documentos, patronValido},
		{"salida.formatos", p.Salida.Formatos, func(s string) bool { return slices.Contains(formatos, s) }},
	}
	for _, l := range listas {
		if len(l.valores) > maxLista {
			return noValido(l.campo)
		}
		for _, v := range l.valores {
			if !l.valida(v) || reCredencial.MatchString(v) {
				return noValido(l.campo)
			}
		}
	}
	s := p.Salida
	if id := s.Identidad; id != nil {
		if id.Validar() != nil || slices.ContainsFunc(id.Textos(), reCredencial.MatchString) {
			return noValido("salida.identidad")
		}
	}
	switch {
	case s.Plantilla != "" && !rePlantilla.MatchString(s.Plantilla):
		return noValido("salida.plantilla")
	case s.Tema != "" && !slices.Contains(temas, s.Tema):
		return noValido("salida.tema")
	case s.Pagina != "" && !slices.Contains(paginas, s.Pagina):
		return noValido("salida.pagina")
	case s.Escala != nil && !(*s.Escala > 0 && *s.Escala <= 100):
		return noValido("salida.escala")
	case s.UmbralTexto != nil && !(*s.UmbralTexto >= 7 && *s.UmbralTexto <= 14) || s.UmbralTexto != nil && math.IsNaN(*s.UmbralTexto):
		return noValido("salida.umbralTexto")
	}
	return nil
}

// ExcluyeFuente indica si la fuente queda fuera (por omisión, sí).
func (p Perfil) ExcluyeFuente() bool {
	return p.Exclusiones.Fuente == nil || *p.Exclusiones.Fuente
}

// Excluido indica si una ruta coincide con alguna exclusión: la misma
// ruta, un patrón o una carpeta.
func (p Perfil) Excluido(ruta string) bool {
	for _, e := range p.Exclusiones.Documentos {
		if ok, _ := path.Match(e, ruta); ok || ruta == e || strings.HasPrefix(ruta, e+"/") {
			return true
		}
		// «carpeta/*» excluye también las subcarpetas.
		if base, ok := strings.CutSuffix(e, "/*"); ok && strings.HasPrefix(ruta, base+"/") {
			return true
		}
	}
	return false
}

func (d Dinamica) coincide(c Candidato) bool {
	if len(d.Carpetas) > 0 && !slices.ContainsFunc(d.Carpetas, func(x string) bool { return strings.HasPrefix(c.Ruta, x+"/") }) {
		return false
	}
	if len(d.Nombres) > 0 && !slices.ContainsFunc(d.Nombres, func(x string) bool { ok, _ := path.Match(x, path.Base(c.Ruta)); return ok }) {
		return false
	}
	if len(d.Tipos) > 0 && !slices.Contains(d.Tipos, c.Tipo) {
		return false
	}
	if len(d.Etiquetas) > 0 && !slices.ContainsFunc(d.Etiquetas, func(x string) bool { return slices.Contains(c.Etiquetas, x) }) {
		return false
	}
	return true
}

// Seleccionar devuelve, en el orden de los candidatos, los documentos que
// elige el perfil, con las exclusiones ya aplicadas.
func (p Perfil) Seleccionar(cs []Candidato) []Candidato {
	var out []Candidato
	for _, c := range cs {
		var elegido bool
		if d := p.Seleccion.Dinamica; d != nil {
			elegido = d.coincide(c)
		} else {
			elegido = slices.Contains(p.Seleccion.Manual, c.Ruta)
		}
		if elegido && !p.Excluido(c.Ruta) {
			out = append(out, c)
		}
	}
	return out
}

// Parametros ordinarios de la CLI o del diálogo.
type Parametros struct {
	Documentos    []string
	IncluirFuente bool
	IncluirSQL    bool
	Tema          string
}

// Efectivo es la configuración resultante.
type Efectivo struct {
	Tema          string
	ExcluirFuente bool
	ExcluirSQL    bool
	Salida        Salida
}

// Aplicar combina el perfil con los parámetros ordinarios. Las exclusiones
// prevalecen: pedir lo excluido es un error que no revela el contenido.
func (p Perfil) Aplicar(par Parametros) (Efectivo, error) {
	ef := Efectivo{Tema: p.Salida.Tema, ExcluirFuente: p.ExcluyeFuente(), ExcluirSQL: p.Exclusiones.SQL, Salida: p.Salida}
	switch {
	case par.IncluirFuente && ef.ExcluirFuente:
		return Efectivo{}, excluye("fuente")
	case par.IncluirSQL && ef.ExcluirSQL:
		return Efectivo{}, excluye("sql")
	case slices.ContainsFunc(par.Documentos, p.Excluido):
		return Efectivo{}, excluye("documentos")
	}
	if par.Tema != "" {
		ef.Tema = par.Tema
	}
	if ef.Tema == "" {
		ef.Tema = "claro"
	}
	return ef, nil
}

// Simulacion es el resultado de --dry-run.
type Simulacion struct {
	Documentos []Candidato
	Efectivo   Efectivo
}

// Simular calcula la selección y la configuración sin escribir nada.
func Simular(p Perfil, cs []Candidato, par Parametros) (Simulacion, error) {
	ef, err := p.Aplicar(par)
	if err != nil {
		return Simulacion{}, err
	}
	return Simulacion{Documentos: p.Seleccionar(cs), Efectivo: ef}, nil
}
