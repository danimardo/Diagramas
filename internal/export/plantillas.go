package export

import (
	"embed"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/validation"
)

// Plantillas incluidas en el paquete (RF-036): formato de datos validado,
// sin editor ni intercambio en la primera versión (VAL-002).

// CodigoPlantillaNoValida: una plantilla no cumple su formato. Parámetro
// campo.
const CodigoPlantillaNoValida = "EXP-PLANTILLA-NO-VALIDA"

const (
	formatoPlantilla = "diagramas.plantilla"
	versionPlantilla = 1
	maxPlantillaB    = 64 << 10
	maxTextoPie      = 200
	maxAutor         = 120
	maxNombre        = 80
)

//go:embed plantillas/*.json
var plantillasFS embed.FS

// Colores de una plantilla, en hexadecimal #rrggbb.
type Colores struct {
	Primario string `json:"primario"`
	Acento   string `json:"acento"`
	Texto    string `json:"texto"`
	Fondo    string `json:"fondo"`
}

// Tipografia: solo las fuentes incrustadas (DS-003).
type Tipografia struct {
	Titulos string `json:"titulos"`
	Texto   string `json:"texto"`
	Codigo  string `json:"codigo"`
}

// Banda de encabezado o pie con marcadores {titulo}, {descripcion},
// {autor}, {fecha}, {pagina} y {paginas}.
type Banda struct {
	Izquierda string `json:"izquierda"`
	Centro    string `json:"centro"`
	Derecha   string `json:"derecha"`
}

// Plantilla (data-model.md). Logotipo es una ruta relativa al proyecto;
// Autor lo escribe la persona y nunca se toma del sistema.
type Plantilla struct {
	Formato    string     `json:"formato"`
	Version    int        `json:"version"`
	ID         string     `json:"id"`
	Nombre     string     `json:"nombre"`
	Logotipo   string     `json:"logotipo,omitempty"`
	Colores    Colores    `json:"colores"`
	Tipografia Tipografia `json:"tipografia"`
	Encabezado Banda      `json:"encabezado"`
	Pie        Banda      `json:"pie"`
	Autor      string     `json:"autor,omitempty"`
}

var (
	reColor     = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	reID        = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	reMarcador  = regexp.MustCompile(`\{[^{}]*\}`)
	marcadores  = []string{"{titulo}", "{descripcion}", "{autor}", "{fecha}", "{pagina}", "{paginas}"}
	fuentes     = []string{"Inter", "JetBrains Mono"}
	extensiones = []string{".png", ".jpg", ".jpeg"}
)

func plantillaNoValida(campo string) error {
	return validation.Nuevo(CodigoPlantillaNoValida, map[string]string{"campo": campo})
}

// RutaRelativaValida indica si s es una ruta relativa dentro del proyecto:
// sin unidad, raíz, UNC, esquema de URL, «..» ni caracteres de control.
func RutaRelativaValida(s string) bool {
	if s == "" || len(s) > 240 || strings.ContainsAny(s, "\x00:\\") || strings.HasPrefix(s, "/") {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	for parte := range strings.SplitSeq(s, "/") {
		if parte == ".." || parte == "" {
			return false
		}
	}
	return path.Clean(s) == s
}

// LeerPlantilla decodifica y valida una plantilla.
func LeerPlantilla(datos []byte) (Plantilla, error) {
	var p Plantilla
	if err := validation.DecodificarEstricto(datos, &p, maxPlantillaB); err != nil {
		return Plantilla{}, err
	}
	return p, p.Validar()
}

// Validar comprueba el formato de la plantilla.
func (p Plantilla) Validar() error {
	switch {
	case p.Formato != formatoPlantilla:
		return plantillaNoValida("formato")
	case p.Version != versionPlantilla:
		return plantillaNoValida("version")
	case !reID.MatchString(p.ID):
		return plantillaNoValida("id")
	case strings.TrimSpace(p.Nombre) == "":
		return plantillaNoValida("nombre")
	}
	if err := validation.Comprobar(
		validation.TextoMax("nombre", p.Nombre, maxNombre),
		validation.TextoMax("autor", p.Autor, maxAutor),
	); err != nil {
		return err
	}
	if p.Logotipo != "" && (!RutaRelativaValida(p.Logotipo) || !slices.Contains(extensiones, strings.ToLower(path.Ext(p.Logotipo)))) {
		return plantillaNoValida("logotipo")
	}
	for i, c := range []string{p.Colores.Primario, p.Colores.Acento, p.Colores.Texto, p.Colores.Fondo} {
		if !reColor.MatchString(c) {
			return plantillaNoValida("colores." + strconv.Itoa(i))
		}
	}
	for _, f := range []string{p.Tipografia.Titulos, p.Tipografia.Texto, p.Tipografia.Codigo} {
		if !slices.Contains(fuentes, f) {
			return plantillaNoValida("tipografia")
		}
	}
	for _, b := range []Banda{p.Encabezado, p.Pie} {
		for _, t := range []string{b.Izquierda, b.Centro, b.Derecha} {
			if err := validation.TextoMax("banda", t, maxTextoPie); err != nil {
				return err
			}
			for _, m := range reMarcador.FindAllString(t, -1) {
				if !slices.Contains(marcadores, m) {
					return plantillaNoValida("marcador")
				}
			}
		}
	}
	return nil
}

// Plantillas devuelve las plantillas incluidas, ordenadas por id.
func Plantillas() ([]Plantilla, error) {
	entradas, err := plantillasFS.ReadDir("plantillas")
	if err != nil {
		return nil, err
	}
	var ps []Plantilla
	for _, e := range entradas {
		b, err := plantillasFS.ReadFile("plantillas/" + e.Name())
		if err != nil {
			return nil, err
		}
		p, err := LeerPlantilla(b)
		if err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	slices.SortFunc(ps, func(a, b Plantilla) int { return strings.Compare(a.ID, b.ID) })
	return ps, nil
}

// PlantillaPorID busca una plantilla incluida.
func PlantillaPorID(id string) (Plantilla, bool) {
	if !reID.MatchString(id) {
		return Plantilla{}, false
	}
	ps, err := Plantillas()
	if err != nil {
		return Plantilla{}, false
	}
	i := slices.IndexFunc(ps, func(p Plantilla) bool { return p.ID == id })
	if i < 0 {
		return Plantilla{}, false
	}
	return ps[i], true
}

// Valores de los marcadores.
type Valores struct {
	Titulo, Descripcion, Autor, Fecha string
	Pagina, Paginas                   int
}

// Componer sustituye los marcadores de la banda.
func (b Banda) Componer(v Valores) [3]string {
	r := strings.NewReplacer(
		"{titulo}", v.Titulo, "{descripcion}", v.Descripcion, "{autor}", v.Autor, "{fecha}", v.Fecha,
		"{pagina}", strconv.Itoa(v.Pagina), "{paginas}", strconv.Itoa(v.Paginas),
	)
	return [3]string{r.Replace(b.Izquierda), r.Replace(b.Centro), r.Replace(b.Derecha)}
}
