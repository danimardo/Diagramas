package notices

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Importancia de un aviso (RF-059f, M-9).
type Importancia string

// Importancias, de mayor a menor.
const (
	Alta         Importancia = "alta"
	Media        Importancia = "media"
	Baja         Importancia = "baja"
	Informativa  Importancia = "informativa"
	ordenInvalid             = -1
)

// Importancias devuelve las importancias de mayor a menor.
func Importancias() []Importancia { return []Importancia{Alta, Media, Baja, Informativa} }

func (i Importancia) orden() int {
	switch i {
	case Alta:
		return 3
	case Media:
		return 2
	case Baja:
		return 1
	case Informativa:
		return 0
	}
	return ordenInvalid
}

func (i Importancia) valida() bool { return i.orden() != ordenInvalid }

// subir sube un nivel sin superar alta.
func (i Importancia) subir() Importancia {
	switch i {
	case Informativa:
		return Baja
	case Baja:
		return Media
	case Media:
		return Alta
	}
	return i
}

// Tipos de cambio de una detección (los de internal/schema/diff).
const (
	CambioAlta       = "alta"
	CambioCambio     = "cambio"
	CambioBaja       = "baja"
	CambioRenombrado = "renombrado"
)

func tipoCambioValido(t string) bool {
	return t == CambioAlta || t == CambioCambio || t == CambioBaja || t == CambioRenombrado
}

// Deteccion es un cambio estructural detectado en una comparación. No lleva
// credenciales ni datos de conexión. Antes y Despues son valores
// estructurales (tipos, nulabilidad, columnas) y nunca texto de definiciones.
type Deteccion struct {
	ProyectoID   string
	ConexionID   string
	Objeto       string
	Tabla        string
	Esquema      string
	ElementoTipo string
	Tipo         string
	Aspecto      string
	Antes        string
	Despues      string
	// Unico y Nula describen la parte detectada (índice único; columna que admite nulos).
	Unico bool
	Nula  bool
	// Dependientes cuenta los objetos que dependen del afectado;
	// DependenciasDesconocidas indica cobertura parcial: no se puede
	// afirmar que no haya dependencias (CA-059i).
	Dependientes             int
	DependenciasDesconocidas bool
}

// Huella identifica el mismo cambio: proyecto, conexión, objeto, tipo de
// cambio y valores anterior y posterior (RF-059h, L-11).
func (d Deteccion) Huella() string {
	h := sha256.New()
	for _, c := range []string{d.ProyectoID, d.ConexionID, d.Objeto, d.Tipo, d.Aspecto, d.Antes, d.Despues} {
		h.Write([]byte(c))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

var objetosInformativos = []string{"vista", "vista-materializada", "procedimiento", "funcion", "trigger", "secuencia"}

// Predeterminada es la clasificación de D-014-3 cuando ninguna regla de la
// persona se aplica. Lo que la tabla no cita se clasifica por su efecto
// más probable: lo que no es alta ni baja segura queda en media.
func Predeterminada(d Deteccion) Importancia {
	if slices.Contains(objetosInformativos, d.ElementoTipo) {
		return Informativa
	}
	switch d.ElementoTipo {
	case "tabla":
		switch d.Tipo {
		case CambioBaja:
			return Alta
		case CambioAlta:
			return Baja
		}
		return Media
	case "columna":
		switch d.Tipo {
		case CambioBaja:
			return Alta
		case CambioAlta:
			if d.Nula {
				return Baja
			}
			return Media
		case CambioCambio:
			switch d.Aspecto {
			case "tipo":
				if PerdidaDeTipo(d.Antes, d.Despues) {
					return Alta
				}
				return Media
			case "nula":
				return Media
			}
			return Baja
		}
		return Media
	case "clave", "foranea":
		switch d.Tipo {
		case CambioBaja:
			return Alta
		case CambioAlta:
			return Baja
		}
		return Media
	case "unica":
		return Media
	case "indice":
		if d.Unico {
			return Media
		}
		return Baja
	}
	return Media
}

var patronTipo = regexp.MustCompile(`^([a-z][a-z0-9 ]*?)\s*(?:\(\s*([0-9]+)\s*(?:,\s*([0-9]+)\s*)?\))?$`)

type tipoSQL struct {
	base     string
	n, m     int
	tieneArg bool
}

func analizarTipo(s string) tipoSQL {
	s = strings.ToLower(strings.TrimSpace(s))
	g := patronTipo.FindStringSubmatch(s)
	if g == nil {
		return tipoSQL{base: s}
	}
	t := tipoSQL{base: g[1]}
	if g[2] != "" {
		t.n, _ = strconv.Atoi(g[2])
		t.tieneArg = true
	}
	if g[3] != "" {
		t.m, _ = strconv.Atoi(g[3])
	}
	return t
}

func familiaEntera(b string) int {
	switch b {
	case "smallint", "int2", "tinyint":
		return 1
	case "int", "integer", "int4", "mediumint":
		return 2
	case "bigint", "int8":
		return 3
	}
	return 0
}

func esTexto(b string) bool {
	switch b {
	case "varchar", "character varying", "char", "character", "nvarchar", "nchar", "bpchar":
		return true
	}
	return false
}

func esNumerico(b string) bool { return b == "numeric" || b == "decimal" }

func esMarcaDeTiempo(b string) bool {
	return strings.HasPrefix(b, "timestamp") || strings.HasPrefix(b, "datetime")
}

// PerdidaDeTipo indica si pasar de un tipo a otro puede perder datos. Es
// conservadora: un cambio de familia que no es un ensanche conocido cuenta
// como posible pérdida (D-014-3).
func PerdidaDeTipo(antes, despues string) bool {
	a, d := analizarTipo(antes), analizarTipo(despues)
	if a == d {
		return false
	}
	switch {
	case familiaEntera(a.base) > 0 && familiaEntera(d.base) > 0:
		return familiaEntera(d.base) < familiaEntera(a.base)
	case esNumerico(a.base) && esNumerico(d.base):
		if !a.tieneArg {
			return d.tieneArg
		}
		if !d.tieneArg {
			return false
		}
		return d.m < a.m || d.n-d.m < a.n-a.m
	case esTexto(a.base) && esTexto(d.base):
		return a.tieneArg && (!d.tieneArg || d.n < a.n)
	case esTexto(a.base) && d.base == "text":
		return false
	case a.base == "text" && esTexto(d.base):
		return true
	case a.base == "date" && esMarcaDeTiempo(d.base):
		return false
	}
	return true
}

// Regla de importancia (RF-059f, RF-059g): por proyecto, esquema o tabla y,
// opcionalmente, un tipo de cambio.
type Regla struct {
	ID          string      `json:"id"`
	ProyectoID  string      `json:"proyectoId"`
	Ambito      string      `json:"ambito"`
	Objetivo    string      `json:"objetivo,omitempty"`
	TipoCambio  string      `json:"tipoCambio,omitempty"`
	Importancia Importancia `json:"importancia"`
	Prioridad   int         `json:"prioridad,omitempty"`
}

// Ámbitos de una regla.
const (
	AmbitoProyecto = "proyecto"
	AmbitoEsquema  = "esquema"
	AmbitoTabla    = "tabla"
)

func rangoAmbito(a string) int {
	switch a {
	case AmbitoTabla:
		return 3
	case AmbitoEsquema:
		return 2
	}
	return 1
}

func (r Regla) aplica(d Deteccion) bool {
	if r.ProyectoID != d.ProyectoID {
		return false
	}
	if r.TipoCambio != "" && r.TipoCambio != d.Tipo {
		return false
	}
	switch r.Ambito {
	case AmbitoProyecto:
		return true
	case AmbitoEsquema:
		return d.Esquema != "" && d.Esquema == r.Objetivo
	case AmbitoTabla:
		return r.Objetivo != "" && (d.Tabla == r.Objetivo || d.Objeto == r.Objetivo)
	}
	return false
}

// Clasificacion es el resultado de clasificar una detección: la importancia
// y las reglas que la sustentan, para mostrarlas en el aviso (RF-ACL-065).
type Clasificacion struct {
	Importancia    Importancia
	Reglas         []string
	Predeterminada bool
}

// clasificar aplica la precedencia: prioridad explícita, después ámbito
// (tabla, esquema, proyecto) y después la restricción por tipo de cambio;
// con igual precedencia gana la mayor importancia y se muestran todas las
// reglas empatadas en ella.
func clasificar(d Deteccion, reglas []Regla) Clasificacion {
	type clave struct{ prioridad, ambito, tipo int }
	key := func(r Regla) clave {
		t := 0
		if r.TipoCambio != "" {
			t = 1
		}
		return clave{r.Prioridad, rangoAmbito(r.Ambito), t}
	}
	mayor := func(a, b clave) bool {
		if a.prioridad != b.prioridad {
			return a.prioridad > b.prioridad
		}
		if a.ambito != b.ambito {
			return a.ambito > b.ambito
		}
		return a.tipo > b.tipo
	}
	var mejores []Regla
	for _, r := range reglas {
		if !r.aplica(d) {
			continue
		}
		switch {
		case len(mejores) == 0 || mayor(key(r), key(mejores[0])):
			mejores = []Regla{r}
		case key(r) == key(mejores[0]):
			mejores = append(mejores, r)
		}
	}
	if len(mejores) == 0 {
		imp := Predeterminada(d)
		if d.Dependientes > 0 {
			imp = imp.subir()
		}
		return Clasificacion{Importancia: imp, Predeterminada: true}
	}
	imp := mejores[0].Importancia
	for _, r := range mejores {
		if r.Importancia.orden() > imp.orden() {
			imp = r.Importancia
		}
	}
	var ids []string
	for _, r := range mejores {
		if r.Importancia == imp {
			ids = append(ids, r.ID)
		}
	}
	slices.Sort(ids)
	return Clasificacion{Importancia: imp, Reglas: ids}
}

// ahoraUTC normaliza un instante.
func ahoraUTC(t time.Time) time.Time { return t.UTC() }
