package services

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/schema/diff"
	"diagramas/internal/schema/relations"
)

// Comparación con un modelo DBML: su instantánea lleva solo lo escrito. Antes
// de comparar se completa con lo que el otro lado sabe, para que lo no escrito
// no parezca un cambio ni genere operaciones destructivas.

// noComparadosModelo son los aspectos que no se comparan, o solo en parte,
// cuando un lado es un modelo DBML. La interfaz traduce cada código.
func noComparadosModelo() []string {
	return []string{"vistas", "accionesForaneas", "indicesNoEscritos", "unicasNoEscritas", "nulosNoEscritos", "predeterminadosNoEscritos"}
}

func huellaInstantanea(i diff.Instantanea) string {
	datos, err := json.Marshal(i)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}

// completarLados completa los modelos de una comparación. origen es la
// estructura deseada y destino la actual. El destino, si es un modelo, se
// completa con un origen que sea catálogo; entre dos modelos solo se completa
// el origen, de modo que escribir un índice sí es un alta y dejar de
// escribirlo no es una baja. vinculos va de ID del destino a ID del origen.
func completarLados(origen, destino diff.Instantanea, modeloOrigen, modeloDestino bool, vinculos map[string]string) (diff.Instantanea, diff.Instantanea) {
	if modeloDestino {
		var otro diff.Instantanea
		if !modeloOrigen {
			otro = origen
		}
		destino = completar(destino, otro, vinculos)
	}
	if modeloOrigen {
		inverso := map[string]string{}
		for a, b := range vinculos {
			inverso[b] = a
		}
		origen = completar(origen, destino, inverso)
	}
	return origen, destino
}

type partes struct {
	objetos []diff.Elemento
	porID   map[string]diff.Elemento
	hijos   map[string][]diff.Elemento
}

func partesDe(i diff.Instantanea) partes {
	p := partes{porID: map[string]diff.Elemento{}, hijos: map[string][]diff.Elemento{}}
	for _, e := range i.Elementos {
		if e.Padre == "" {
			p.objetos = append(p.objetos, e)
			p.porID[e.ID] = e
		} else {
			p.hijos[e.Padre] = append(p.hijos[e.Padre], e)
		}
	}
	return p
}

func (p partes) de(objeto, tipo string) []diff.Elemento {
	var r []diff.Elemento
	for _, h := range p.hijos[objeto] {
		if h.Tipo == tipo {
			r = append(r, h)
		}
	}
	return r
}

func firmaColumna(e diff.Elemento) string {
	return e.Nombre + "\x00" + strings.ToLower(e.Propiedades["tipo"])
}

// emparejarTablas devuelve ID de tabla del modelo → ID en el otro lado: por
// ID, por vínculo y, para las renombradas, por sus columnas.
func emparejarTablas(m, o partes, vinculos map[string]string) map[string]string {
	r, usadas := map[string]string{}, map[string]bool{}
	par := func(a, b string) { r[a], usadas[b] = b, true }
	for _, t := range m.objetos {
		if _, ok := o.porID[t.ID]; ok {
			par(t.ID, t.ID)
		}
	}
	for otro, propio := range vinculos {
		if _, ok := o.porID[otro]; ok && !usadas[otro] && m.porID[propio].Tipo == "tabla" && r[propio] == "" {
			par(propio, otro)
		}
	}
	for _, t := range m.objetos {
		if r[t.ID] != "" {
			continue
		}
		mias := map[string]bool{}
		for _, c := range m.de(t.ID, "columna") {
			mias[firmaColumna(c)] = true
		}
		mejor, puntos := "", 0.0
		for _, x := range o.objetos {
			if x.Tipo != t.Tipo || usadas[x.ID] || m.porID[x.ID].ID != "" {
				continue
			}
			suyas := o.de(x.ID, "columna")
			comun := 0
			for _, c := range suyas {
				if mias[firmaColumna(c)] {
					comun++
				}
			}
			if n := len(mias) + len(suyas) - comun; n > 0 {
				if s := float64(comun) / float64(n); s >= diff.UmbralObjeto && s > puntos {
					mejor, puntos = x.ID, s
				}
			}
		}
		if mejor != "" {
			par(t.ID, mejor)
		}
	}
	return r
}

// emparejarColumnas devuelve nombre en el modelo → columna del otro lado: por
// nombre, por vínculo y, para las renombradas, por tipo (antes la que ocupa la
// misma posición).
func emparejarColumnas(mias, suyas []diff.Elemento, vinculos map[string]string) map[string]diff.Elemento {
	r, usadas := map[string]diff.Elemento{}, map[string]bool{}
	emparejar := func(sirve func(m, o diff.Elemento) bool) {
		for _, m := range mias {
			if _, ok := r[m.Nombre]; ok {
				continue
			}
			i := slices.IndexFunc(suyas, func(o diff.Elemento) bool { return !usadas[o.ID] && sirve(m, o) })
			if i >= 0 {
				r[m.Nombre], usadas[suyas[i].ID] = suyas[i], true
			}
		}
	}
	tipo := func(m, o diff.Elemento) bool { return strings.EqualFold(m.Propiedades["tipo"], o.Propiedades["tipo"]) }
	emparejar(func(m, o diff.Elemento) bool { return m.Nombre == o.Nombre })
	emparejar(func(m, o diff.Elemento) bool { return vinculos[o.ID] == m.ID })
	emparejar(func(m, o diff.Elemento) bool {
		return tipo(m, o) && m.Propiedades[diff.PropiedadPosicion] == o.Propiedades[diff.PropiedadPosicion]
	})
	emparejar(tipo)
	return r
}

// completar devuelve el modelo con lo que no expresa tomado de otro:
//   - vistas, rutinas y demás objetos que no son tablas;
//   - nulos y predeterminados de las columnas sin ellos escritos;
//   - índices y únicas que no escribe (nunca son una baja);
//   - las acciones de las claves foráneas.
//
// Lo que queda sin fuente admite nulos y no tiene predeterminado.
func completar(modelo, otro diff.Instantanea, vinculos map[string]string) diff.Instantanea {
	m, o := partesDe(modelo), partesDe(otro)
	tablas := emparejarTablas(m, o, vinculos)
	cols := map[string]map[string]diff.Elemento{} // tabla del modelo → columnas emparejadas
	nombres := map[string]map[string]string{}     // tabla del otro → nombre suyo → nombre del modelo
	for propia, ajena := range tablas {
		cols[propia] = emparejarColumnas(m.de(propia, "columna"), o.de(ajena, "columna"), vinculos)
		n := map[string]string{}
		for nombre, c := range cols[propia] {
			n[c.Nombre] = nombre
		}
		nombres[ajena] = n
	}
	// traducir pasa columnas del otro lado a los nombres del modelo; falla si
	// alguna ya no está.
	traducir := func(ajena, lista string) (string, bool) {
		var r []string
		for c := range strings.SplitSeq(lista, ",") {
			n, ok := nombres[ajena][c]
			if !ok {
				return "", false
			}
			r = append(r, n)
		}
		return join(r), true
	}
	var r diff.Instantanea
	for _, x := range o.objetos {
		if _, ok := m.porID[x.ID]; !ok && x.Tipo != "tabla" {
			r.Elementos = append(r.Elementos, x)
			r.Elementos = append(r.Elementos, o.hijos[x.ID]...)
		}
	}
	for _, t := range m.objetos {
		ajena := tablas[t.ID]
		if x, ok := o.porID[ajena]; ok {
			p := maps.Clone(x.Propiedades)
			if p == nil {
				p = map[string]string{}
			}
			maps.Copy(p, t.Propiedades)
			t.Propiedades = p
		}
		r.Elementos = append(r.Elementos, t)
		var clavePropia []string
		for _, k := range m.de(t.ID, "clave") {
			clavePropia = strings.Split(k.Propiedades["columnas"], ",")
		}
		var claveAjena []string
		for _, k := range o.de(ajena, "clave") {
			claveAjena = strings.Split(k.Propiedades["columnas"], ",")
		}
		for _, c := range m.de(t.ID, "columna") {
			p := maps.Clone(c.Propiedades)
			par, hay := cols[t.ID][c.Nombre]
			// Pasar a formar parte de la clave primaria exige no admitir nulos.
			nuevaEnClave := slices.Contains(clavePropia, c.Nombre) && (!hay || !slices.Contains(claveAjena, par.Nombre))
			if _, ok := p["nula"]; !ok {
				v, deOtro := par.Propiedades["nula"]
				switch {
				case nuevaEnClave:
					p["nula"] = "false"
				case deOtro:
					p["nula"] = v
				default:
					p["nula"] = "true"
				}
			}
			suyo, deOtro := par.Propiedades["predeterminado"]
			if v, ok := p["predeterminado"]; !ok {
				p["predeterminado"] = suyo
			} else if deOtro && mismoPredeterminado(v, suyo) {
				p["predeterminado"] = suyo
			}
			c.Propiedades = p
			r.Elementos = append(r.Elementos, c)
		}
		// Clave primaria: la misma salvo renombrados es la misma.
		for _, k := range m.de(t.ID, "clave") {
			for _, x := range o.de(ajena, "clave") {
				if v, ok := traducir(ajena, x.Propiedades["columnas"]); ok && v == k.Propiedades["columnas"] {
					k = x
					k.Padre = t.ID
				}
			}
			r.Elementos = append(r.Elementos, k)
		}
		r.Elementos = append(r.Elementos, foraneas(m.de(t.ID, "foranea"), o.de(ajena, "foranea"), t.ID, ajena, tablas, traducir)...)
		r.Elementos = append(r.Elementos, indices(m, o, t.ID, ajena, traducir)...)
	}
	return r
}

// foraneas reconoce cada clave foránea por lo que une: el modelo no conserva
// el nombre del catálogo ni sus acciones.
func foraneas(mias, suyas []diff.Elemento, propia, ajena string, tablas map[string]string,
	traducir func(string, string) (string, bool)) []diff.Elemento {
	var r []diff.Elemento
	usadas := map[string]bool{}
	for _, f := range mias {
		i := slices.IndexFunc(suyas, func(x diff.Elemento) bool {
			if usadas[x.ID] {
				return false
			}
			cs, ok := traducir(ajena, x.Propiedades["columnas"])
			ref, destino, _ := strings.Cut(x.Propiedades["referencia"], "(")
			mia, mias, _ := strings.Cut(f.Propiedades["referencia"], "(")
			if !ok || cs != f.Propiedades["columnas"] || tablas[mia] != ref {
				return false
			}
			rd, ok := traducir(ref, strings.TrimSuffix(destino, ")"))
			return ok && rd == strings.TrimSuffix(mias, ")")
		})
		if i >= 0 {
			usadas[suyas[i].ID] = true
			f = suyas[i]
			f.Padre = propia
		}
		r = append(r, f)
	}
	return r
}

// indices reúne los índices y las únicas: los del otro lado se conservan
// todos; los escritos en el modelo se añaden si no están o cambian los que
// llevan su nombre. Un índice sobre una columna que ya no existe cae con ella.
func indices(m, o partes, propia, ajena string, traducir func(string, string) (string, bool)) []diff.Elemento {
	type previo struct {
		e    diff.Elemento
		cols string
	}
	var previos []previo
	for _, x := range o.hijos[ajena] {
		if x.Tipo != "unica" && x.Tipo != "indice" {
			continue
		}
		cs, ok := traducir(ajena, x.Propiedades["columnas"])
		// Una columna vacía es una expresión, que el modelo no expresa: el
		// índice se conserva tal cual.
		if !ok && !slices.Contains(strings.Split(x.Propiedades["columnas"], ","), "") {
			continue
		}
		x.Padre = propia
		previos = append(previos, previo{x, cs})
	}
	existe := map[string]bool{}
	for _, c := range m.de(propia, "columna") {
		existe[c.Nombre] = true
	}
	var clave string
	for _, k := range m.de(propia, "clave") {
		clave = k.Propiedades["columnas"]
	}
	var nuevos []diff.Elemento
	for _, x := range m.hijos[propia] {
		if x.Tipo != "unica" && x.Tipo != "indice" {
			continue
		}
		cs := x.Propiedades["columnas"]
		if slices.ContainsFunc(strings.Split(cs, ","), func(c string) bool { return !existe[c] }) {
			continue // expresión: no se compara
		}
		unico := x.Tipo == "unica" || x.Propiedades["unico"] == "true"
		if x.Tipo == "indice" {
			if i := slices.IndexFunc(previos, func(p previo) bool { return p.e.Tipo == "indice" && p.e.Nombre == x.Nombre }); i >= 0 {
				suyo := previos[i].e.Propiedades["unico"] == "true"
				// Sin «unique» escrito no se debilita uno único.
				if previos[i].cols != cs || unico && !suyo {
					p := maps.Clone(previos[i].e.Propiedades)
					p["columnas"], p["unico"] = cs, strconv.FormatBool(unico || suyo)
					previos[i].e.Propiedades, previos[i].cols = p, cs
				}
				continue
			}
		}
		cubierto := cs == clave ||
			slices.ContainsFunc(previos, func(p previo) bool {
				return p.cols == cs && (!unico || p.e.Tipo == "unica" || p.e.Propiedades["unico"] == "true")
			})
		if !cubierto {
			nuevos = append(nuevos, x)
		}
	}
	var r []diff.Elemento
	for _, p := range previos {
		r = append(r, p.e)
	}
	return append(r, nuevos...)
}

var (
	reConversion = regexp.MustCompile(`(?i)\s*::\s*"?[a-z_][a-z0-9_]*"?(\."?[a-z0-9_]+"?)?( [a-z]+)*(\(\s*\d+(\s*,\s*\d+)?\s*\))?( [a-z]+)*(\[\])?$`)
	booleanos    = map[string]bool{"true": true, "1": true, "b'1'": true, "false": false, "0": false, "b'0'": false}
)

// literalSQL quita lo que cada motor añade al guardar un predeterminado:
// paréntesis, conversiones, el prefijo N y las comillas.
func literalSQL(s string) (valor string, citado bool) {
	s = strings.TrimSpace(s)
	for {
		antes := s
		if len(s) > 1 && s[0] == '(' && s[len(s)-1] == ')' && encierra(s) {
			s = strings.TrimSpace(s[1 : len(s)-1])
		}
		s = reConversion.ReplaceAllString(s, "")
		if s == antes {
			break
		}
	}
	if len(s) > 2 && (s[0] == 'N' || s[0] == 'n') && s[1] == '\'' {
		s = s[1:]
	}
	if len(s) > 1 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), true
	}
	return s, false
}

// encierra indica que el primer paréntesis se cierra al final.
func encierra(s string) bool {
	nivel := 0
	for i := range len(s) - 1 {
		switch s[i] {
		case '(':
			nivel++
		case ')':
			nivel--
		}
		if nivel == 0 {
			return false
		}
	}
	return true
}

// mismoPredeterminado compara el escrito en el modelo (SQL) con el del
// catálogo. Lo que no se reconoce como equivalente es un cambio.
func mismoPredeterminado(a, b string) bool {
	x, cx := literalSQL(a)
	y, cy := literalSQL(b)
	// «NULL» es no tener predeterminado.
	nada := func(v string, citado bool) string {
		if !citado && strings.EqualFold(v, "null") {
			return ""
		}
		return v
	}
	x, y = nada(x, cx), nada(y, cy)
	if cx || cy {
		// MySQL devuelve las cadenas sin comillas.
		return x == y && (x != "" || cx == cy)
	}
	sinParentesis := func(v string) string {
		if strings.EqualFold(v, "current_timestamp()") {
			v = v[:len(v)-2]
		}
		return strings.ToLower(v)
	}
	x, y = sinParentesis(x), sinParentesis(y)
	if x == y {
		return true
	}
	bx, okx := booleanos[x]
	by, oky := booleanos[y]
	if okx && oky && cmp.Or(x == "true", x == "false", y == "true", y == "false") {
		return bx == by
	}
	nx, errX := strconv.ParseFloat(x, 64)
	ny, errY := strconv.ParseFloat(y, 64)
	return errX == nil && errY == nil && nx == ny
}

// predeterminadoSQL escribe como SQL el predeterminado de un DBML.
func predeterminadoSQL(p relations.Predeterminado) string {
	switch {
	case p.Tipo == "string":
		return "'" + strings.ReplaceAll(p.Valor, "'", "''") + "'"
	case p.Tipo != "expression" && strings.EqualFold(p.Valor, "null"):
		return ""
	}
	return p.Valor
}
