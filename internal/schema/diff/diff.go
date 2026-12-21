// Package diff es el motor de diferencias estructurales entre dos
// instantáneas de un esquema (014 T003, research.md R-003), compartido con
// 015. Compara por identificador estable, propone renombrados por similitud
// estructural con su grado de confianza y nunca infiere bajas en las partes
// que no se pudieron leer (RF-ACL-064). Es puro y determinista: no modifica
// sus entradas ni depende del motor de base de datos ni de Wails.
package diff

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Elemento de una instantánea: un objeto (tabla, vista, rutina…) sin Padre o
// una parte de un objeto (columna, índice, restricción…) con el ID del
// objeto en Padre. Propiedades son valores comparables ya normalizados.
type Elemento struct {
	ID          string
	Tipo        string
	Padre       string
	Esquema     string
	Nombre      string
	Propiedades map[string]string
}

// Instantanea es el conjunto de elementos de una lectura o de un modelo.
type Instantanea struct {
	Elementos []Elemento
}

// Cobertura indica las partes que no se pudieron leer. Cada entrada es el ID
// de un elemento, "esquema:<nombre>" o "categoria:<tipo de elemento>". Un
// elemento cubierto por una entrada, o cuyo objeto lo está, nunca produce
// una baja: conserva su última referencia.
type Cobertura struct {
	NoLeidas []string
}

// TipoDiferencia de data-model.md.
type TipoDiferencia string

// Tipos de diferencia.
const (
	Alta       TipoDiferencia = "alta"
	Cambio     TipoDiferencia = "cambio"
	Baja       TipoDiferencia = "baja"
	Renombrado TipoDiferencia = "renombrado"
)

// Diferencia entre dos instantáneas.
//   - Alta: Despues; Objeto es su ID.
//   - Baja: Antes; Objeto es su ID.
//   - Cambio: Antes y Despues; Aspecto es la propiedad, con sus valores.
//   - Renombrado: Objeto es el ID anterior y Destino el nuevo, con
//     Confianza (0 a 1). Ambigua indica otras candidatas igual de
//     probables, en Alternativas: queda pendiente de confirmar.
type Diferencia struct {
	ID           string
	Tipo         TipoDiferencia
	Objeto       string
	Destino      string
	ElementoTipo string
	Padre        string
	Esquema      string
	Aspecto      string
	ValorAntes   string
	ValorDespues string
	Antes        *Elemento
	Despues      *Elemento
	Confianza    float64
	Ambigua      bool
	Alternativas []string
}

// Resultado de Comparar. Conservados son los ID de la instantánea anterior
// ausentes en la nueva que están en una parte no leída: su referencia se
// mantiene y no se tratan como bajas.
type Resultado struct {
	Diferencias []Diferencia
	Conservados []string
}

// Umbrales de los renombrados propuestos.
const (
	// UmbralObjeto: índice de Jaccard mínimo entre las partes de dos objetos.
	UmbralObjeto = 0.5
	// margenAmbiguo: dos candidatas a menos de esta distancia son igual de
	// probables.
	margenAmbiguo = 0.05
	// umbralParte: las partes solo se proponen con propiedades idénticas.
	umbralParte = 0.8
)

// PropiedadPosicion no cuenta como cambio: el orden se conserva en la
// instantánea pero no es una diferencia estructural.
const PropiedadPosicion = "posicion"

func copiar(e Elemento) *Elemento {
	c := e
	c.Propiedades = maps.Clone(e.Propiedades)
	return &c
}

type indice struct {
	porID  map[string]Elemento
	hijos  map[string][]Elemento
	objeto []Elemento
}

func indexar(i Instantanea) indice {
	x := indice{porID: map[string]Elemento{}, hijos: map[string][]Elemento{}}
	for _, e := range i.Elementos {
		x.porID[e.ID] = e
	}
	for _, e := range i.Elementos {
		if _, ok := x.porID[e.Padre]; e.Padre != "" && ok {
			x.hijos[e.Padre] = append(x.hijos[e.Padre], e)
		} else {
			x.objeto = append(x.objeto, e)
		}
	}
	return x
}

type cobertura map[string]bool

func (c cobertura) cubre(e Elemento, padre *Elemento) bool {
	if c[e.ID] || c["esquema:"+e.Esquema] || c["categoria:"+e.Tipo] {
		return true
	}
	return padre != nil && c.cubre(*padre, nil)
}

type comparador struct {
	antes, despues indice
	cob            cobertura
	vinculos       map[string]string
	r              Resultado
}

// Comparar calcula las diferencias de antes a despues.
func Comparar(antes, despues Instantanea, c Cobertura) Resultado {
	return CompararVinculado(antes, despues, c, nil)
}

// CompararVinculado fija además los vínculos elegidos por la persona (ID
// anterior → ID nuevo): cada uno sale como renombrado con confianza 1 y sus
// partes se comparan entre sí. Un vínculo entre elementos que no son
// hermanos o de distinto tipo no tiene efecto.
func CompararVinculado(antes, despues Instantanea, c Cobertura, vinculos map[string]string) Resultado {
	k := &comparador{antes: indexar(antes), despues: indexar(despues), cob: cobertura{}, vinculos: vinculos}
	for _, n := range c.NoLeidas {
		k.cob[n] = true
	}
	k.comparar(k.antes.objeto, k.despues.objeto, nil, nil, UmbralObjeto, similitudObjeto(k))
	slices.SortFunc(k.r.Diferencias, func(a, b Diferencia) int { return cmp.Compare(a.ID, b.ID) })
	slices.Sort(k.r.Conservados)
	k.r.Conservados = slices.Compact(k.r.Conservados)
	return k.r
}

func clave(e Elemento) string { return e.Tipo + "\x00" + e.Nombre }

func (k *comparador) padreAntes(e Elemento) *Elemento {
	if p, ok := k.antes.porID[e.Padre]; ok {
		return &p
	}
	return nil
}

// comparar empareja dos listas de elementos hermanos. En el nivel de
// objetos se empareja por ID; dentro de un objeto, por tipo y nombre, para
// que los hijos de un objeto renombrado se comparen con los nuevos.
func (k *comparador) comparar(antes, despues []Elemento, pa, pd *Elemento, umbral float64, sim func(a, d Elemento) float64) {
	emparejar := func(e Elemento) string {
		if pa == nil {
			return e.ID
		}
		return clave(e)
	}
	antes, despues = k.fijar(antes, despues)
	nuevos := map[string]Elemento{}
	for _, d := range despues {
		nuevos[emparejar(d)] = d
	}
	vistos := map[string]bool{}
	var bajas []Elemento
	for _, a := range antes {
		d, ok := nuevos[emparejar(a)]
		if !ok {
			if k.cob.cubre(a, k.padreAntes(a)) {
				k.conservar(a)
				continue
			}
			bajas = append(bajas, a)
			continue
		}
		vistos[emparejar(d)] = true
		k.par(a, d)
	}
	var altas []Elemento
	for _, d := range despues {
		if !vistos[emparejar(d)] {
			altas = append(altas, d)
		}
	}
	renombrados := proponer(bajas, altas, umbral, sim)
	usadas := map[string]bool{}
	for _, b := range bajas {
		p, ok := renombrados[b.ID]
		if !ok {
			k.anadir(Diferencia{Tipo: Baja, Objeto: b.ID, Antes: copiar(b)})
			continue
		}
		usadas[p.destino.ID] = true
		k.anadir(Diferencia{Tipo: Renombrado, Objeto: b.ID, Destino: p.destino.ID, Antes: copiar(b), Despues: copiar(p.destino),
			ValorAntes: b.Nombre, ValorDespues: p.destino.Nombre, Confianza: p.confianza, Ambigua: len(p.alternativas) > 0,
			Alternativas: p.alternativas})
		k.par(b, p.destino)
	}
	for _, a := range altas {
		if !usadas[a.ID] {
			k.anadir(Diferencia{Tipo: Alta, Objeto: a.ID, Despues: copiar(a)})
		}
	}
}

// fijar resuelve los vínculos entre dos listas de hermanos y devuelve lo que
// queda por emparejar.
func (k *comparador) fijar(antes, despues []Elemento) (restoAntes, restoDespues []Elemento) {
	if len(k.vinculos) == 0 {
		return antes, despues
	}
	usadas := map[string]bool{}
	for _, a := range antes {
		i := slices.IndexFunc(despues, func(d Elemento) bool {
			return d.ID == k.vinculos[a.ID] && d.Tipo == a.Tipo && !usadas[d.ID]
		})
		if i < 0 {
			restoAntes = append(restoAntes, a)
			continue
		}
		d := despues[i]
		usadas[d.ID] = true
		k.anadir(Diferencia{Tipo: Renombrado, Objeto: a.ID, Destino: d.ID, Antes: copiar(a), Despues: copiar(d),
			ValorAntes: a.Nombre, ValorDespues: d.Nombre, Confianza: 1})
		k.par(a, d)
	}
	for _, d := range despues {
		if !usadas[d.ID] {
			restoDespues = append(restoDespues, d)
		}
	}
	return restoAntes, restoDespues
}

func (k *comparador) conservar(a Elemento) {
	k.r.Conservados = append(k.r.Conservados, a.ID)
	for _, h := range k.antes.hijos[a.ID] {
		k.conservar(h)
	}
}

// par compara las propiedades de dos elementos emparejados y sus hijos.
func (k *comparador) par(a, d Elemento) {
	claves := slices.Sorted(maps.Keys(a.Propiedades))
	for c := range maps.Keys(d.Propiedades) {
		if _, ok := a.Propiedades[c]; !ok {
			claves = append(claves, c)
		}
	}
	slices.Sort(claves)
	for _, c := range claves {
		if c == PropiedadPosicion || a.Propiedades[c] == d.Propiedades[c] {
			continue
		}
		k.anadir(Diferencia{Tipo: Cambio, Objeto: d.ID, Aspecto: c, ValorAntes: a.Propiedades[c],
			ValorDespues: d.Propiedades[c], Antes: copiar(a), Despues: copiar(d)})
	}
	ha, hd := k.antes.hijos[a.ID], k.despues.hijos[d.ID]
	if len(ha) > 0 || len(hd) > 0 {
		k.comparar(ha, hd, &a, &d, umbralParte, similitudParte)
	}
}

func (k *comparador) anadir(d Diferencia) {
	e := d.Despues
	if e == nil {
		e = d.Antes
	}
	d.ElementoTipo, d.Padre, d.Esquema = e.Tipo, e.Padre, e.Esquema
	d.ID = string(d.Tipo) + "|" + d.Objeto
	if d.Aspecto != "" {
		d.ID += "|" + d.Aspecto
	}
	k.r.Diferencias = append(k.r.Diferencias, d)
}

// ---- Renombrados ----

type propuesta struct {
	destino      Elemento
	confianza    float64
	alternativas []string
}

type candidato struct {
	b, a  Elemento
	score float64
}

// proponer empareja bajas y altas del mismo tipo por similitud, de mayor a
// menor, sin reutilizar ninguna.
func proponer(bajas, altas []Elemento, umbral float64, sim func(a, d Elemento) float64) map[string]propuesta {
	var cs []candidato
	for _, b := range bajas {
		for _, a := range altas {
			if a.Tipo != b.Tipo {
				continue
			}
			if s := sim(b, a); s >= umbral && s > 0 {
				cs = append(cs, candidato{b, a, s})
			}
		}
	}
	slices.SortStableFunc(cs, func(x, y candidato) int {
		if c := cmp.Compare(y.score, x.score); c != 0 {
			return c
		}
		return cmp.Compare(x.b.ID+"\x00"+x.a.ID, y.b.ID+"\x00"+y.a.ID)
	})
	r := map[string]propuesta{}
	usadas := map[string]bool{}
	for _, c := range cs {
		if _, ok := r[c.b.ID]; ok || usadas[c.a.ID] {
			continue
		}
		usadas[c.a.ID] = true
		p := propuesta{destino: c.a, confianza: redondear(c.score)}
		for _, o := range cs {
			if o.b.ID == c.b.ID && o.a.ID != c.a.ID && c.score-o.score < margenAmbiguo {
				p.alternativas = append(p.alternativas, o.a.ID)
			}
		}
		r[c.b.ID] = p
	}
	return r
}

func redondear(x float64) float64 { return float64(int(x*1000+0.5)) / 1000 }

func firma(e Elemento) string {
	return e.Tipo + "\x00" + strings.ToLower(e.Nombre) + "\x00" + e.Propiedades["tipo"]
}

// similitudObjeto es el índice de Jaccard entre las partes (tipo, nombre y
// tipo de dato) de dos objetos. Sin partes no hay evidencia.
func similitudObjeto(k *comparador) func(a, d Elemento) float64 {
	return func(a, d Elemento) float64 {
		fa, fd := map[string]bool{}, map[string]bool{}
		for _, h := range k.antes.hijos[a.ID] {
			fa[firma(h)] = true
		}
		for _, h := range k.despues.hijos[d.ID] {
			fd[firma(h)] = true
		}
		if len(fa) == 0 || len(fd) == 0 {
			return 0
		}
		comun := 0
		for f := range fa {
			if fd[f] {
				comun++
			}
		}
		return float64(comun) / float64(len(fa)+len(fd)-comun)
	}
}

// similitudParte vale 1 solo si todas las propiedades salvo la posición
// coinciden (0,8) y sube a 1 con la misma posición; cualquier otra
// diferencia la descarta (0).
func similitudParte(a, d Elemento) float64 {
	for c, v := range a.Propiedades {
		if c != PropiedadPosicion && d.Propiedades[c] != v {
			return 0
		}
	}
	for c := range d.Propiedades {
		if _, ok := a.Propiedades[c]; !ok && c != PropiedadPosicion {
			return 0
		}
	}
	s := 0.8
	if a.Propiedades[PropiedadPosicion] != "" && a.Propiedades[PropiedadPosicion] == d.Propiedades[PropiedadPosicion] {
		s = 1
	}
	return s
}
