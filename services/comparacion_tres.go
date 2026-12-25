package services

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/compare"
	"diagramas/internal/schema/diff"
)

// Migración desde tres versiones (RF-060a): el objetivo es la base de datos
// actual (remoto) más los cambios locales y los conflictos resueltos como
// local o manual. Lo demás no genera operaciones.

// Consecuencias y motivos (contracts/servicios.md).
const (
	consecuenciaOperacion    = "operacion"
	consecuenciaSoloModelo   = "solo-modelo"
	consecuenciaPendiente    = "pendiente"
	consecuenciaSinOperacion = "sin-operacion"

	motivoYaCoincide  = "ya-coincide"
	motivoNoEscrita   = "indice-o-unica-no-escrita"
	motivoRenombrado  = "renombrado-sin-confirmar"
	motivoNoEsta      = "no-esta-en-la-base"
	motivoNoAplicable = "manual-no-aplicable"
)

// El valor manual acaba en el SQL que se revisa: solo se admite lo que tiene
// forma de tipo, de nulidad o de predeterminado sin sentencias ni comentarios.
var (
	reTipoManual = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*( [A-Za-z]+)*( ?\( ?([0-9]+|max)( ?, ?[0-9]+)? ?\))?( [A-Za-z]+)*(\[\])?$`)
)

func valorManual(aspecto, valor string) (string, bool) {
	v := strings.TrimSpace(valor)
	switch aspecto {
	case "tipo":
		return v, reTipoManual.MatchString(v)
	case "nula":
		v = strings.ToLower(v)
		return v, v == "true" || v == "false"
	case "predeterminado":
		return v, !strings.ContainsAny(v, ";\r\n\x00") && !strings.Contains(v, "--") && !strings.Contains(v, "/*") && strings.Count(v, "'")%2 == 0
	}
	return "", false
}

type objetivoTres struct {
	elementos []diff.Elemento
	local     map[string]diff.Elemento
	hijos     map[string][]diff.Elemento // del lado local
}

func (o *objetivoTres) indice(id string) int {
	return slices.IndexFunc(o.elementos, func(e diff.Elemento) bool { return e.ID == id })
}

func (o *objetivoTres) quitar(id string) {
	o.elementos = slices.DeleteFunc(o.elementos, func(e diff.Elemento) bool { return e.ID == id || e.Padre == id })
}

// poner lleva un elemento local al objetivo. Devuelve si lo cambió.
func (o *objetivoTres) poner(e diff.Elemento) bool {
	i := o.indice(e.ID)
	p := map[string]string{}
	if i >= 0 {
		maps.Copy(p, o.elementos[i].Propiedades)
	}
	maps.Copy(p, e.Propiedades)
	e.Propiedades = p
	if i < 0 {
		o.elementos = append(o.elementos, e)
		return true
	}
	cambia := !maps.Equal(o.elementos[i].Propiedades, p)
	o.elementos[i] = e
	return cambia
}

// local aplica lo que el modelo hizo con un elemento: añadirlo, cambiarlo
// entero o quitarlo. Devuelve el motivo si no produce operaciones.
func (o *objetivoTres) aplicar(id string) string {
	e, hay := o.local[id]
	i := o.indice(id)
	if !hay {
		switch {
		case i < 0:
			return motivoYaCoincide
		case o.elementos[i].Tipo == "indice" || o.elementos[i].Tipo == "unica":
			return motivoNoEscrita
		}
		o.quitar(id)
		return ""
	}
	if e.Padre != "" && o.indice(e.Padre) < 0 {
		return motivoNoEsta
	}
	cambia := o.poner(e)
	if e.Padre == "" {
		escritos := map[string]bool{}
		var clave []string
		for _, h := range o.hijos[id] {
			escritos[h.ID] = true
			if h.Tipo == "clave" {
				clave = strings.Split(h.Propiedades["columnas"], ",")
			}
		}
		// Lo que el modelo no escribe (índices y únicas) nunca se borra.
		o.elementos = slices.DeleteFunc(o.elementos, func(x diff.Elemento) bool {
			borrar := x.Padre == id && !escritos[x.ID] && x.Tipo != "indice" && x.Tipo != "unica"
			cambia = cambia || borrar
			return borrar
		})
		for _, h := range o.hijos[id] {
			// Una columna nueva de la clave primaria no admite nulos.
			if h.Tipo == "columna" && slices.Contains(clave, h.Nombre) && o.indice(h.ID) < 0 {
				h.Propiedades = maps.Clone(h.Propiedades)
				h.Propiedades["nula"] = "false"
			}
			cambia = o.poner(h) || cambia
		}
	}
	if !cambia {
		return motivoYaCoincide
	}
	return ""
}

func (o *objetivoTres) propiedad(id, aspecto, valor string) string {
	i := o.indice(id)
	switch {
	case i < 0:
		return motivoNoEsta
	case o.elementos[i].Propiedades[aspecto] == valor:
		return motivoYaCoincide
	}
	p := maps.Clone(o.elementos[i].Propiedades)
	p[aspecto] = valor
	o.elementos[i].Propiedades = p
	return ""
}

// objetivo devuelve la estructura que debe quedar en la base de datos y lo que
// se hará con cada cambio. Con la comparación compartida, requiere dm.mu.
func (c *comparacionViva) objetivo() (diff.Instantanea, []ConsecuenciaDTO) {
	o := &objetivoTres{elementos: slices.Clone(c.Remoto.Elementos), local: map[string]diff.Elemento{}, hijos: map[string][]diff.Elemento{}}
	for _, e := range c.Local.Elementos {
		o.local[e.ID] = e
		if e.Padre != "" {
			o.hijos[e.Padre] = append(o.hijos[e.Padre], e)
		}
	}
	resumen := []ConsecuenciaDTO{}
	anotar := func(id, objeto, aspecto, consecuencia, motivo string) {
		resumen = append(resumen, ConsecuenciaDTO{ID: id, Objeto: objeto, Aspecto: aspecto, Consecuencia: consecuencia, Motivo: motivo})
	}
	operar := func(id, objeto, aspecto, motivo string) {
		if motivo == "" {
			anotar(id, objeto, aspecto, consecuenciaOperacion, "")
		} else {
			anotar(id, objeto, aspecto, consecuenciaSinOperacion, motivo)
		}
	}
	for _, x := range c.Tres.Cambios {
		d := x.Diferencia
		switch {
		case x.Origen == compare.OrigenRemoto:
			anotar(d.ID, d.Objeto, d.Aspecto, consecuenciaSoloModelo, "")
		case x.Origen == compare.OrigenAmbos:
			anotar(d.ID, d.Objeto, d.Aspecto, consecuenciaSinOperacion, motivoYaCoincide)
		case d.Tipo == diff.Renombrado:
			anotar(d.ID, d.Objeto, d.Aspecto, consecuenciaPendiente, motivoRenombrado)
		case d.Tipo == diff.Cambio:
			operar(d.ID, d.Objeto, d.Aspecto, o.propiedad(d.Objeto, d.Aspecto, d.ValorDespues))
		default:
			operar(d.ID, d.Objeto, d.Aspecto, o.aplicar(d.Objeto))
		}
	}
	for _, x := range c.Tres.Conflictos {
		poner := func(motivo string) { operar(x.ID, x.Objeto, x.Aspecto, motivo) }
		switch {
		case x.Resolucion == compare.Pendiente:
			anotar(x.ID, x.Objeto, x.Aspecto, consecuenciaPendiente, "")
		case x.Resolucion == compare.Remoto:
			anotar(x.ID, x.Objeto, x.Aspecto, consecuenciaSoloModelo, "")
		case x.Resolucion == compare.ResolucionManual:
			if v, ok := valorManual(x.Aspecto, x.ValorManual); ok {
				poner(o.propiedad(x.Objeto, x.Aspecto, v))
			} else {
				poner(motivoNoAplicable)
			}
		case strings.HasPrefix(x.Local, "renombrado:"):
			anotar(x.ID, x.Objeto, x.Aspecto, consecuenciaPendiente, motivoRenombrado)
		case x.Aspecto == "existencia":
			poner(o.aplicar(x.Objeto))
		default:
			poner(o.propiedad(x.Objeto, x.Aspecto, x.Local))
		}
	}
	return diff.Instantanea{Elementos: o.elementos}, resumen
}

// paraMigrar convierte una comparación a tres bandas en la de dos lados que
// lleva la base de datos al estado resuelto. Las huellas siguen siendo las de
// lo leído, así que un cambio posterior del modelo deja desfasada la migración.
// Requiere dm.mu.
func (c *comparacionViva) paraMigrar() *comparacionViva {
	r := *c
	r.ModoTres = false
	r.Origen.Instantanea, _ = c.objetivo()
	r.Destino.Instantanea = c.Remoto
	r.Res = diff.Comparar(c.Remoto, r.Origen.Instantanea, c.Cob)
	r.Confirmados, r.Vinculos = map[string]bool{}, map[string]string{}
	return &r
}
