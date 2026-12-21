// Package compare compara esquemas a tres bandas, entre motores y entre
// vistas, y gestiona las correspondencias y sus conjuntos (015, RF-060 y
// RF-062). Es puro: trabaja con instantáneas ya leídas (internal/schema/diff)
// y las tablas de equivalencias de internal/migrations; no abre conexiones.
package compare

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"diagramas/internal/migrations"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// Orígenes de un cambio en la comparación a tres bandas.
const (
	OrigenLocal  = "local"
	OrigenRemoto = "remoto"
	OrigenAmbos  = "ambos"
)

// Resolucion de un conflicto (data-model.md, Conflicto.resolucion).
type Resolucion string

// Resoluciones.
const (
	Local            Resolucion = "local"
	Remoto           Resolucion = "remoto"
	ResolucionManual Resolucion = "manual"
	Pendiente        Resolucion = "pendiente"
)

// Cambio compatible: solo una parte cambió o las dos cambiaron igual.
type Cambio struct {
	Origen     string
	Diferencia diff.Diferencia
}

// Conflicto: las dos partes cambiaron de forma distinta.
type Conflicto struct {
	ID          string
	Objeto      string
	Aspecto     string
	Base        string
	Local       string
	Remoto      string
	Resolucion  Resolucion
	ValorManual string
}

// Comparacion a tres bandas.
type Comparacion struct {
	Cambios    []Cambio
	Conflictos []Conflicto
	// Alcance es siempre la estructura (RF-062b).
	Alcance string
}

// AlcanceEstructura es el texto fijo del alcance.
const AlcanceEstructura = "estructura"

func descripcion(d diff.Diferencia) string {
	switch d.Tipo {
	case diff.Cambio:
		return d.ValorDespues
	case diff.Renombrado:
		return "renombrado:" + d.Destino
	}
	return string(d.Tipo)
}

func iguales(a, b diff.Diferencia) bool {
	if a.Tipo != b.Tipo || a.Aspecto != b.Aspecto {
		return false
	}
	switch a.Tipo {
	case diff.Alta:
		return maps.Equal(a.Despues.Propiedades, b.Despues.Propiedades)
	case diff.Renombrado:
		return a.Destino == b.Destino
	}
	return a.ValorDespues == b.ValorDespues
}

// TresBandas compara la importación original (base), el modelo local y el
// catálogo actual (remoto). Los cambios compatibles se aplican aunque queden
// conflictos pendientes (RF-060).
func TresBandas(base, local, remoto diff.Instantanea, cob diff.Cobertura) Comparacion {
	c := Comparacion{Alcance: AlcanceEstructura}
	porObjeto := func(r diff.Resultado) map[string][]diff.Diferencia {
		m := map[string][]diff.Diferencia{}
		for _, d := range r.Diferencias {
			m[d.Objeto] = append(m[d.Objeto], d)
		}
		return m
	}
	l, r := porObjeto(diff.Comparar(base, local, cob)), porObjeto(diff.Comparar(base, remoto, cob))
	objetos := slices.Sorted(maps.Keys(func() map[string]bool {
		m := map[string]bool{}
		for k := range l {
			m[k] = true
		}
		for k := range r {
			m[k] = true
		}
		return m
	}()))
	conflicto := func(o, aspecto string, a, b diff.Diferencia) {
		c.Conflictos = append(c.Conflictos, Conflicto{ID: o + "|" + aspecto, Objeto: o, Aspecto: aspecto,
			Base: a.ValorAntes, Local: descripcion(a), Remoto: descripcion(b), Resolucion: Pendiente})
	}
	for _, o := range objetos {
		lo, ro := l[o], r[o]
		switch {
		case len(ro) == 0:
			for _, d := range lo {
				c.Cambios = append(c.Cambios, Cambio{OrigenLocal, d})
			}
		case len(lo) == 0:
			for _, d := range ro {
				c.Cambios = append(c.Cambios, Cambio{OrigenRemoto, d})
			}
		default:
			existencia := func(ds []diff.Diferencia) bool {
				return slices.ContainsFunc(ds, func(d diff.Diferencia) bool { return d.Tipo != diff.Cambio })
			}
			if existencia(lo) || existencia(ro) {
				if len(lo) == 1 && len(ro) == 1 && iguales(lo[0], ro[0]) {
					c.Cambios = append(c.Cambios, Cambio{OrigenAmbos, lo[0]})
				} else {
					conflicto(o, "existencia", lo[0], ro[0])
				}
				continue
			}
			por := func(ds []diff.Diferencia) map[string]diff.Diferencia {
				m := map[string]diff.Diferencia{}
				for _, d := range ds {
					m[d.Aspecto] = d
				}
				return m
			}
			pl, pr := por(lo), por(ro)
			for _, a := range slices.Sorted(maps.Keys(func() map[string]bool {
				m := map[string]bool{}
				for k := range pl {
					m[k] = true
				}
				for k := range pr {
					m[k] = true
				}
				return m
			}())) {
				dl, okl := pl[a]
				dr, okr := pr[a]
				switch {
				case okl && !okr:
					c.Cambios = append(c.Cambios, Cambio{OrigenLocal, dl})
				case okr && !okl:
					c.Cambios = append(c.Cambios, Cambio{OrigenRemoto, dr})
				case iguales(dl, dr):
					c.Cambios = append(c.Cambios, Cambio{OrigenAmbos, dl})
				default:
					conflicto(o, a, dl, dr)
				}
			}
		}
	}
	return c
}

// Resolver fija la resolución de uno o varios conflictos (selección
// múltiple). Un valor manual no puede estar vacío.
func (c *Comparacion) Resolver(ids []string, r Resolucion, manual string) error {
	if !slices.Contains([]Resolucion{Local, Remoto, ResolucionManual, Pendiente}, r) {
		return validation.Nuevo("CMP-RESOLUCION-NO-VALIDA", nil)
	}
	if r == ResolucionManual && strings.TrimSpace(manual) == "" {
		return validation.Nuevo("CMP-RESOLUCION-NO-VALIDA", map[string]string{"campo": "valor"})
	}
	idx := make([]int, 0, len(ids))
	for _, id := range ids {
		i := slices.IndexFunc(c.Conflictos, func(x Conflicto) bool { return x.ID == id })
		if i < 0 {
			return validation.Nuevo("CMP-CONFLICTO-DESCONOCIDO", nil)
		}
		idx = append(idx, i)
	}
	for _, i := range idx {
		c.Conflictos[i].Resolucion = r
		c.Conflictos[i].ValorManual = ""
		if r == ResolucionManual {
			c.Conflictos[i].ValorManual = manual
		}
	}
	return nil
}

// Aplicables devuelve los cambios compatibles y los conflictos resueltos.
func (c Comparacion) Aplicables() ([]Cambio, []Conflicto) {
	var res []Conflicto
	for _, x := range c.Conflictos {
		if x.Resolucion != Pendiente {
			res = append(res, x)
		}
	}
	return c.Cambios, res
}

// Valor es el valor que elige la resolución de un conflicto.
func (c Comparacion) Valor(x Conflicto) string {
	switch x.Resolucion {
	case Local:
		return x.Local
	case Remoto:
		return x.Remoto
	case ResolucionManual:
		return x.ValorManual
	}
	return ""
}

// Clase de la equivalencia entre motores de una columna.
type Clase string

// Clases.
const (
	ClaseEquivalente        Clase = "equivalente"
	ClaseConPerdida         Clase = "con-perdida"
	ClaseSinCorrespondencia Clase = "sin-correspondencia"
	ClaseSinVerificar       Clase = "sin-verificar"
)

// ParTipo es una columna presente en ambos lados y la clase de su tipo.
type ParTipo struct {
	Tabla, Columna string
	TipoOrigen     string
	TipoDestino    string
	Clase          Clase
	Motivo         string
	Ambigua        bool
}

// ResultadoMotores de la comparación entre motores (RF-062).
type ResultadoMotores struct {
	Tipos       []ParTipo
	SoloOrigen  []string
	SoloDestino []string
}

// EntreMotores compara dos instantáneas de motores distintos con las tablas
// de equivalencias: tipos equivalentes, divergencias semánticas y objetos sin
// correspondencia. Solo se emparejan por nombre; las correspondencias
// confirmadas se aplican antes (el llamante renombra).
func EntreMotores(a, b diff.Instantanea, ma, mb migrations.Motor, t *migrations.Tablas) ResultadoMotores {
	var r ResultadoMotores
	ta, tb := mapa(a), mapa(b)
	for _, n := range slices.Sorted(maps.Keys(ta)) {
		pb, ok := tb[n]
		if !ok {
			r.SoloOrigen = append(r.SoloOrigen, n)
			continue
		}
		pa := ta[n]
		for _, c := range slices.Sorted(maps.Keys(pa.cols)) {
			cb, ok := pb.cols[c]
			if !ok {
				r.SoloOrigen = append(r.SoloOrigen, n+"."+c)
				continue
			}
			p := ParTipo{Tabla: n, Columna: c, TipoOrigen: pa.cols[c], TipoDestino: cb}
			tr := t.Traducir(ma, mb, pa.cols[c])
			switch {
			case strings.EqualFold(pa.cols[c], cb) && ma == mb:
				p.Clase = ClaseEquivalente
			case tr.Resultado == migrations.TipoAplicar:
				p.Clase = ClaseEquivalente
			case tr.Resultado == migrations.TipoDecision:
				p.Clase, p.Motivo, p.Ambigua = ClaseConPerdida, tr.Motivo, tr.Ambigua
			case tr.Clase == migrations.ClaseSinCorrespondencia:
				p.Clase, p.Motivo = ClaseSinCorrespondencia, tr.Motivo
			default:
				p.Clase, p.Motivo = ClaseSinVerificar, tr.Motivo
			}
			r.Tipos = append(r.Tipos, p)
		}
		for _, c := range slices.Sorted(maps.Keys(pb.cols)) {
			if _, ok := pa.cols[c]; !ok {
				r.SoloDestino = append(r.SoloDestino, n+"."+c)
			}
		}
	}
	for _, n := range slices.Sorted(maps.Keys(tb)) {
		if _, ok := ta[n]; !ok {
			r.SoloDestino = append(r.SoloDestino, n)
		}
	}
	return r
}

type tablaMapa struct{ cols map[string]string }

func mapa(i diff.Instantanea) map[string]tablaMapa {
	m := map[string]tablaMapa{}
	nombre := map[string]string{}
	for _, e := range i.Elementos {
		if e.Padre == "" && e.Tipo == "tabla" {
			m[e.Nombre] = tablaMapa{cols: map[string]string{}}
			nombre[e.ID] = e.Nombre
		}
	}
	for _, e := range i.Elementos {
		if e.Tipo == "columna" {
			if n, ok := nombre[e.Padre]; ok {
				m[n].cols[e.Nombre] = e.Propiedades["tipo"]
			}
		}
	}
	return m
}

// propiedadesEstructurales son las únicas que cuentan al comparar vistas
// (RF-062b): nada de documentación, comentarios, posiciones, colores,
// agrupaciones, tamaños ni visibilidad.
var propiedadesEstructurales = []string{"tipo", "nula", "predeterminado", "columnas", "unico", "referencia", "alBorrar", "alActualizar", "tabla", "definicion"}

var elementosEstructurales = []string{"tabla", "columna", "clave", "unica", "foranea", "indice"}

// ResultadoVistas de comparar dos vistas del mismo modelo.
type ResultadoVistas struct {
	Diferencias []diff.Diferencia
	Recuento    map[string]int
	Alcance     string
}

func estructural(i diff.Instantanea) diff.Instantanea {
	var r diff.Instantanea
	for _, e := range i.Elementos {
		if !slices.Contains(elementosEstructurales, e.Tipo) {
			continue
		}
		p := map[string]string{}
		for _, k := range propiedadesEstructurales {
			if v, ok := e.Propiedades[k]; ok {
				p[k] = v
			}
		}
		if v, ok := e.Propiedades[diff.PropiedadPosicion]; ok {
			p[diff.PropiedadPosicion] = v
		}
		e.Propiedades = p
		r.Elementos = append(r.Elementos, e)
	}
	return r
}

// Vistas compara solo la estructura de dos vistas guardadas (RF-062a,
// RF-062b). La lista, los recuentos y el informe salen de la misma lista.
func Vistas(a, b diff.Instantanea) ResultadoVistas {
	r := diff.Comparar(estructural(a), estructural(b), diff.Cobertura{})
	v := ResultadoVistas{Diferencias: r.Diferencias, Recuento: map[string]int{}, Alcance: AlcanceEstructura}
	for _, d := range r.Diferencias {
		v.Recuento[string(d.Tipo)]++
	}
	return v
}

// Informe devuelve el informe exportable en texto, con el mismo alcance.
func (v ResultadoVistas) Informe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Alcance: %s\n", v.Alcance)
	for _, t := range []diff.TipoDiferencia{diff.Alta, diff.Cambio, diff.Baja, diff.Renombrado} {
		fmt.Fprintf(&b, "%s: %d\n", t, v.Recuento[string(t)])
	}
	for _, d := range v.Diferencias {
		fmt.Fprintf(&b, "- %s %s %s\n", d.Tipo, d.ElementoTipo, strings.Join(strings.Fields(d.Objeto), " "))
	}
	return b.String()
}
