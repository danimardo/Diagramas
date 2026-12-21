package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
)

// MotivoColision es el resultado de un destino compartido que la estrategia
// no pudo resolver (RF-031).
const MotivoColision = "CLI-COLISION-NOMBRE"

// PlantillaPorDefecto de --name-template.
const PlantillaPorDefecto = "{name}"

// EntradaNombre es un documento del lote (RF-030).
type EntradaNombre struct {
	// Indice desde 1 en el orden del lote ({index}).
	Indice int
	// Relativa a la entrada, con «/».
	Relativa string
	// Carpeta que contiene el archivo ({folder}).
	Carpeta  string
	Proyecto string
	// Tipo es el lenguaje del documento ({type}).
	Tipo string
}

// PlanNombres reúne los parámetros de RF-029 a RF-031.
type PlanNombres struct {
	Plantilla         string
	Colision          string
	Aplanar           bool
	AgruparPorFormato bool
	// Ahora en hora local del equipo ({date} y {time}, VAL-004).
	Ahora time.Time
}

// Destino de un par documento y formato. Con Motivo no se escribe.
type Destino struct {
	Entrada  int
	Relativa string
	Formato  string
	// Ruta relativa a la carpeta de salida, con «/».
	Ruta   string
	Motivo string

	dir, nombre, ext string
}

// ExtensionDe devuelve la extensión (con punto) que corresponde a un formato;
// «fuente» conserva la del documento.
func ExtensionDe(formato, original string) string {
	switch formato {
	case "jpeg":
		return ".jpg"
	case "markdown":
		return ".md"
	case "fuente":
		return strings.ToLower(original)
	case "":
		return ""
	}
	return "." + formato
}

var marcas = []string{"name", "project", "folder", "type", "format", "date", "time", "index"}

type pieza struct {
	marca   string
	literal string
}

func analizarPlantilla(p string) ([]pieza, error) {
	var ps []pieza
	for p != "" {
		i := strings.IndexAny(p, "{}")
		switch {
		case i < 0:
			ps = append(ps, pieza{literal: p})
			p = ""
		case p[i] == '}':
			return nil, uso("--name-template: llave de cierre sin abrir")
		default:
			if i > 0 {
				ps = append(ps, pieza{literal: p[:i]})
			}
			j := strings.IndexByte(p[i:], '}')
			if j < 0 {
				return nil, uso("--name-template: falta cerrar una llave")
			}
			m := p[i+1 : i+j]
			if !slices.Contains(marcas, m) {
				return nil, uso("--name-template: la marca {%s} no existe; use %s", m, "{"+strings.Join(marcas, "} {")+"}")
			}
			ps = append(ps, pieza{marca: m})
			p = p[i+j+1:]
		}
	}
	return ps, nil
}

const caracteresNoValidos = `\/:*?"<>|`

// limpiar neutraliza un valor que viene de un documento o proyecto para que
// no pueda formar parte de una ruta (separadores, «..», dispositivos).
func limpiar(v string) string {
	v = strings.Map(func(r rune) rune {
		if strings.ContainsRune(caracteresNoValidos, r) || unicode.IsControl(r) {
			return '_'
		}
		return r
	}, v)
	v = strings.TrimRight(v, ". ")
	if v == "" {
		return "_"
	}
	return v
}

var reservados = map[string]bool{"con": true, "prn": true, "aux": true, "nul": true}

func reservado(componente string) bool {
	base := strings.ToLower(componente)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	base = strings.TrimRight(base, " ")
	if reservados[base] {
		return true
	}
	return len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) && base[3] >= '1' && base[3] <= '9'
}

// validarRuta comprueba cada componente de una ruta relativa de destino.
func validarRuta(r string) error {
	if r == "" || len(r) > 240 || strings.HasPrefix(r, "/") {
		return uso("el nombre de destino no es válido")
	}
	for c := range strings.SplitSeq(r, "/") {
		switch {
		case c == "" || c == "." || c == "..":
			return uso("el nombre de destino contiene un componente vacío, «.» o «..»")
		case strings.ContainsAny(c, `\:*?"<>|`) || strings.IndexFunc(c, unicode.IsControl) >= 0:
			return uso("el nombre de destino contiene caracteres no válidos")
		case strings.HasSuffix(c, ".") || strings.HasSuffix(c, " "):
			return uso("un componente del nombre de destino termina en punto o espacio")
		case reservado(c):
			return uso("el nombre de destino usa un nombre reservado de Windows")
		}
	}
	return nil
}

func (p PlanNombres) plantilla() string {
	if p.Plantilla == "" {
		return PlantillaPorDefecto
	}
	return p.Plantilla
}

func render(ps []pieza, e EntradaNombre, formato string, ahora time.Time) string {
	var b strings.Builder
	for _, p := range ps {
		if p.marca == "" {
			b.WriteString(p.literal)
			continue
		}
		var v string
		switch p.marca {
		case "name":
			base := path.Base(e.Relativa)
			v = strings.TrimSuffix(base, path.Ext(base))
		case "project":
			v = e.Proyecto
		case "folder":
			v = e.Carpeta
		case "type":
			v = e.Tipo
		case "format":
			v = formato
		case "date":
			v = ahora.Format("2006-01-02")
		case "time":
			v = ahora.Format("150405")
		case "index":
			v = fmt.Sprintf("%03d", e.Indice)
		}
		b.WriteString(limpiar(v))
	}
	return b.String()
}

// ResolverNombres calcula todos los destinos del lote antes de escribir y
// detecta las colisiones (RF-030, RF-031). Una plantilla inválida es un
// error de parámetros (código 2). Los destinos que siguen compartidos tras la
// estrategia llevan MotivoColision y no se escriben; nunca dos destinos
// válidos coinciden, sea cual sea la política de destino existente.
func ResolverNombres(es []EntradaNombre, formatos []string, plan PlanNombres) ([]Destino, error) {
	ps, err := analizarPlantilla(plan.plantilla())
	if err != nil {
		return nil, err
	}
	if err := validarRuta(render(ps, EntradaNombre{Indice: 1, Relativa: "x.dbml", Carpeta: "x", Proyecto: "x", Tipo: "x"}, "x", plan.Ahora)); err != nil {
		return nil, uso("--name-template %q: %v", plan.plantilla(), err)
	}
	if plan.Colision != "" && !slices.Contains(Colisiones, plan.Colision) {
		return nil, uso("--collision admite %s", strings.Join(Colisiones, ", "))
	}
	var ds []Destino
	for _, e := range es {
		for _, f := range formatos {
			r := render(ps, e, f, plan.Ahora)
			dir, nombre := path.Split(r)
			d := Destino{Entrada: e.Indice, Relativa: e.Relativa, Formato: f, nombre: nombre, ext: ExtensionDe(f, path.Ext(e.Relativa))}
			var partes []string
			if plan.AgruparPorFormato {
				partes = append(partes, f)
			}
			if !plan.Aplanar {
				if dd := path.Dir(e.Relativa); dd != "." {
					partes = append(partes, dd)
				}
			}
			if dir != "" {
				partes = append(partes, strings.TrimSuffix(dir, "/"))
			}
			d.dir = path.Join(partes...)
			d.componer()
			if err := validarRuta(d.Ruta); err != nil {
				d.Motivo = "CLI-DESTINO-NO-VALIDO"
			}
			ds = append(ds, d)
		}
	}
	resolverColisiones(ds, plan.Colision, es)
	return ds, nil
}

func (d *Destino) componer() { d.Ruta = path.Join(d.dir, d.nombre+d.ext) }

func clave(d Destino) string { return strings.ToLower(d.Ruta) }

func grupos(ds []Destino) map[string][]int {
	g := map[string][]int{}
	for i, d := range ds {
		if d.Motivo == "" {
			g[clave(d)] = append(g[clave(d)], i)
		}
	}
	return g
}

func resolverColisiones(ds []Destino, estrategia string, es []EntradaNombre) {
	carpetas := map[int]string{}
	for _, e := range es {
		carpetas[e.Indice] = limpiar(e.Carpeta)
	}
	for _, idx := range grupos(ds) {
		if len(idx) < 2 {
			continue
		}
		// Orden fijo por ruta relativa de origen: el resultado no depende del
		// orden en que llegaron las entradas.
		slices.SortFunc(idx, func(a, b int) int { return strings.Compare(ds[a].Relativa, ds[b].Relativa) })
		for k, i := range idx {
			switch estrategia {
			case "number":
				ds[i].nombre += fmt.Sprintf("_%03d", k+1)
			case "folder":
				ds[i].nombre = carpetas[ds[i].Entrada] + "_" + ds[i].nombre
			case "hash":
				h := sha256.Sum256([]byte(ds[i].Relativa))
				ds[i].nombre += "_" + hex.EncodeToString(h[:])[:8]
			default:
				ds[i].Motivo = MotivoColision
				continue
			}
			ds[i].componer()
		}
	}
	// Lo que sigue compartido tras la estrategia, también con destinos que no
	// eran parte de ninguna colisión, queda con error.
	for _, idx := range grupos(ds) {
		if len(idx) > 1 {
			for _, i := range idx {
				ds[i].Motivo = MotivoColision
			}
		}
	}
}
