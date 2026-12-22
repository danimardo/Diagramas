package reverse

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

func jsonOrdenado(v any) ([]byte, error) { return json.Marshal(v) }

// Tipos de las partes de un objeto en la instantánea de diff.
const (
	ParteColumna = "columna"
	ParteClave   = "clave"
	ParteUnica   = "unica"
	ParteForanea = "foranea"
	ParteIndice  = "indice"
)

func esObjeto(tipo string) bool { return categoriaValida(Categoria(tipo)) }

func idParte(tipo, objeto, nombre string) string {
	_, resto, _ := strings.Cut(objeto, ":")
	return tipo + ":" + resto + "." + nombre
}

func bool2(b bool) string { return strconv.FormatBool(b) }

func unir(s []string) string { return strings.Join(s, ",") }

func nombreForanea(fk Foranea) string {
	if fk.Nombre != "" {
		return fk.Nombre
	}
	return unir(fk.Columnas)
}

// Instantanea convierte objetos importados en elementos de diff: el objeto y
// sus columnas, clave primaria, únicas, foráneas e índices.
func Instantanea(objetos []Objeto) diff.Instantanea {
	var r diff.Instantanea
	add := func(e diff.Elemento) { r.Elementos = append(r.Elementos, e) }
	for _, o := range objetos {
		props := map[string]string{}
		if o.Tabla != "" {
			props["tabla"] = o.Tabla
		}
		if o.HuellaDefinicion != "" {
			props["definicion"] = o.HuellaDefinicion
		}
		add(diff.Elemento{ID: o.ID, Tipo: string(o.Categoria), Esquema: o.Esquema, Nombre: o.Nombre, Propiedades: props})
		hijo := func(tipo, nombre string, p map[string]string) {
			id := idParte(tipo, o.ID, nombre)
			if tipo == ParteColumna {
				id = IDColumna(o.Esquema, o.Nombre, nombre)
			}
			add(diff.Elemento{ID: id, Tipo: tipo, Padre: o.ID, Esquema: o.Esquema, Nombre: nombre, Propiedades: p})
		}
		for i, c := range o.Columnas {
			pred := ""
			if c.Predeterminado != nil {
				pred = *c.Predeterminado
			}
			hijo(ParteColumna, c.Nombre, map[string]string{"tipo": c.Tipo, "nula": bool2(c.Nula), "predeterminado": pred,
				diff.PropiedadPosicion: strconv.Itoa(i + 1)})
		}
		if len(o.Clave) > 0 {
			hijo(ParteClave, "clave", map[string]string{"columnas": unir(o.Clave)})
		}
		for _, u := range o.Unicas {
			hijo(ParteUnica, unir(u), map[string]string{"columnas": unir(u)})
		}
		for _, fk := range o.Foraneas {
			hijo(ParteForanea, nombreForanea(fk), map[string]string{"columnas": unir(fk.Columnas),
				"referencia": fk.Destino() + "(" + unir(fk.Referidas) + ")", "alBorrar": fk.AlBorrar, "alActualizar": fk.AlActualizar})
		}
		for _, ix := range o.Indices {
			hijo(ParteIndice, ix.Nombre, map[string]string{"columnas": unir(ix.Columnas), "unico": bool2(ix.Unico)})
		}
	}
	return r
}

// Comparacion con la importación anterior.
type Comparacion struct {
	Diferencias []diff.Diferencia
	// NoLeidas es la cobertura aplicada: partes de la lectura que no se
	// leyeron, categorías sin soporte y esquemas desaparecidos por completo.
	NoLeidas    []string
	Conservados []string
	// Pendientes son los objetos de la importación anterior que siguen sin
	// leerse (permisos, esquema desaparecido, categoría sin soporte): la
	// persona puede confirmar su baja a mano (D-EJ-03), nunca se infiere.
	Pendientes []string
	// Seleccion es lo que el perfil de la importación elige en la lectura.
	Seleccion Propuesta
	actual    Importacion
}

// Cobertura devuelve las partes sin cobertura de una lectura respecto a la
// importación anterior. Un esquema que tenía objetos y del que la lectura no
// devuelve ninguno se trata como no leído: los catálogos ocultan sin aviso
// lo que no se puede leer (RF-ACL-064).
func Cobertura(anterior Importacion, f Fuente) []string {
	r := slices.Clone(f.NoLeidas)
	for _, c := range Categorias() {
		if !f.admitida(c) {
			r = append(r, "categoria:"+string(c))
		}
	}
	presentes := map[string]bool{}
	for _, o := range f.Objetos {
		presentes[o.Esquema] = true
	}
	for _, o := range anterior.Objetos {
		if !presentes[o.Esquema] {
			r = append(r, "esquema:"+o.Esquema)
		}
	}
	slices.Sort(r)
	return slices.Compact(r)
}

// Comparar compara una lectura con la importación anterior aplicando antes
// el perfil de esa importación (RF-059m). Nunca infiere bajas en las partes
// sin cobertura.
func Comparar(anterior Importacion, f Fuente) (Comparacion, error) {
	sel, err := Proponer(f, anterior.Perfil)
	if err != nil {
		if v, ok := err.(*validation.Error); !ok || v.Codigo != CodigoSeleccionVacia { //nolint:errorlint // tipo propio sin envolver
			return Comparacion{}, err
		}
		sel = Propuesta{Perfil: anterior.Perfil, Recuento: map[Categoria]int{}}
	}
	actual := Importar(f, sel, OpcionesImportacion{})
	cob := Cobertura(anterior, f)
	r := diff.Comparar(Instantanea(anterior.Objetos), Instantanea(actual.Objetos), diff.Cobertura{NoLeidas: cob})
	var pendientes []string
	for _, o := range anterior.Objetos {
		if slices.Contains(r.Conservados, o.ID) {
			pendientes = append(pendientes, o.ID)
		}
	}
	slices.Sort(pendientes)
	return Comparacion{Diferencias: r.Diferencias, NoLeidas: cob, Conservados: r.Conservados, Pendientes: pendientes,
		Seleccion: sel, actual: actual}, nil
}

// Afectadas devuelve los objetos y columnas cuyas personalizaciones
// (posiciones, estilos, campos ocultos, anotaciones) dependen de la
// selección: los borrados y los renombrados confirmados.
func Afectadas(c Comparacion, seleccion, renombrados []string) []string {
	sel := map[string]bool{}
	for _, s := range seleccion {
		sel[s] = true
	}
	var r []string
	for _, d := range c.Diferencias {
		if !sel[d.ID] {
			continue
		}
		if d.Tipo == diff.Baja || (d.Tipo == diff.Renombrado && slices.Contains(renombrados, d.ID)) {
			if esObjeto(d.ElementoTipo) || d.ElementoTipo == ParteColumna {
				r = append(r, d.Objeto)
			}
		}
	}
	slices.Sort(r)
	return slices.Compact(r)
}

// AfectadasPorBajas devuelve los objetos cuyas personalizaciones se pierden
// al confirmar a mano la baja de objetos no leídos (D-EJ-03).
func AfectadasPorBajas(c Comparacion, confirmadas []string) []string {
	var r []string
	for _, id := range confirmadas {
		if slices.Contains(c.Pendientes, id) {
			r = append(r, id)
		}
	}
	slices.Sort(r)
	return slices.Compact(r)
}

// Aplicar incorpora a la importación anterior solo las diferencias
// seleccionadas. Un renombrado solo se aplica si además está en
// renombrados (confirmado); sin confirmar queda pendiente. Las partes de un
// objeto cuyo renombrado no se confirmó también quedan pendientes.
func Aplicar(anterior Importacion, f Fuente, c Comparacion, seleccion, renombrados []string, o OpcionesImportacion) (Importacion, error) {
	porID := map[string]diff.Diferencia{}
	for _, d := range c.Diferencias {
		porID[d.ID] = d
	}
	var elegidas []diff.Diferencia
	for _, id := range seleccion {
		d, ok := porID[id]
		if !ok {
			return Importacion{}, validation.Nuevo(CodigoDiferenciaDesconocida, nil)
		}
		if d.Tipo == diff.Renombrado && !slices.Contains(renombrados, id) {
			continue
		}
		elegidas = append(elegidas, d)
	}
	for _, id := range renombrados {
		if d, ok := porID[id]; !ok || d.Tipo != diff.Renombrado {
			return Importacion{}, validation.Nuevo(CodigoDiferenciaDesconocida, nil)
		}
	}
	for _, id := range o.BajasConfirmadas {
		if !slices.Contains(c.Pendientes, id) {
			return Importacion{}, validation.Nuevo(CodigoDiferenciaDesconocida, map[string]string{"campo": "bajasConfirmadas"})
		}
	}
	nuevos := map[string]Objeto{}
	for _, x := range c.actual.Objetos {
		nuevos[x.ID] = x
	}
	objs := map[string]Objeto{}
	var orden []string
	for _, x := range anterior.Objetos {
		objs[x.ID] = clonarObjeto(x)
		orden = append(orden, x.ID)
	}
	for _, id := range o.BajasConfirmadas {
		delete(objs, id)
	}
	// Primero los objetos (renombrados, altas y bajas), después las partes.
	slices.SortStableFunc(elegidas, func(a, b diff.Diferencia) int {
		return boolInt(!esObjeto(a.ElementoTipo)) - boolInt(!esObjeto(b.ElementoTipo))
	})
	for _, d := range elegidas {
		if esObjeto(d.ElementoTipo) {
			aplicarObjeto(objs, &orden, nuevos, d)
			continue
		}
		padre, ok := objs[d.Padre]
		if !ok {
			continue // depende de un renombrado sin confirmar
		}
		objs[d.Padre] = aplicarParte(padre, nuevos[d.Padre], d)
	}
	imp := Importacion{ID: o.ID, ConexionID: anterior.ConexionID, Instante: o.Instante.UTC(), Motor: f.Motor, Perfil: anterior.Perfil,
		NoLeidas: slices.Clone(c.NoLeidas), DefinicionesConservadas: anterior.DefinicionesConservadas}
	if o.ConexionID != "" {
		imp.ConexionID = o.ConexionID
	}
	presentes := map[string]bool{}
	slices.Sort(orden)
	for _, id := range slices.Compact(orden) {
		if x, ok := objs[id]; ok {
			imp.Objetos = append(imp.Objetos, x)
			presentes[id] = true
		}
	}
	deps := append(slices.Clone(anterior.Dependencias), c.actual.Dependencias...)
	slices.SortFunc(deps, func(a, b Dependencia) int {
		return strings.Compare(a.Origen+"\x00"+a.Destino, b.Origen+"\x00"+b.Destino)
	})
	for _, d := range slices.Compact(deps) {
		if presentes[d.Origen] && presentes[d.Destino] {
			imp.Dependencias = append(imp.Dependencias, d)
		}
	}
	// El linaje se recalcula con las definiciones de la lectura actual; sin
	// ellas se conserva el anterior del objeto.
	nuevoLinaje := calcularLinaje(f, imp.Objetos, imp.Dependencias)
	recalculados, vivos := map[string]bool{}, map[string]bool{}
	for id := range presentes {
		vivos[claveObjeto(id)] = true
	}
	for _, l := range nuevoLinaje {
		recalculados[claveObjeto(l.Destino)] = true
	}
	for _, l := range anterior.Linaje {
		if d := claveObjeto(l.Destino); vivos[d] && !recalculados[d] {
			nuevoLinaje = append(nuevoLinaje, l)
		}
	}
	imp.Linaje = ordenarLinaje(nuevoLinaje)
	if anterior.DefinicionesConservadas {
		imp.Definiciones = maps.Clone(anterior.Definiciones)
		for id := range presentes {
			if t, ok := f.Definiciones[id]; ok {
				imp.Definiciones[id] = t
			}
		}
		for id := range imp.Definiciones {
			if !presentes[id] {
				delete(imp.Definiciones, id)
			}
		}
	}
	return imp, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func aplicarObjeto(objs map[string]Objeto, orden *[]string, nuevos map[string]Objeto, d diff.Diferencia) {
	switch d.Tipo {
	case diff.Alta:
		if x, ok := nuevos[d.Objeto]; ok {
			objs[d.Objeto] = clonarObjeto(x)
			*orden = append(*orden, d.Objeto)
		}
	case diff.Baja:
		delete(objs, d.Objeto)
	case diff.Renombrado:
		x, ok := objs[d.Objeto]
		if !ok {
			return
		}
		delete(objs, d.Objeto)
		x.ID, x.Nombre = d.Destino, d.Despues.Nombre
		objs[d.Destino] = x
		*orden = append(*orden, d.Destino)
	case diff.Cambio:
		x, ok := objs[d.Objeto]
		if !ok {
			return
		}
		switch d.Aspecto {
		case "definicion":
			x.HuellaDefinicion = d.ValorDespues
		case "tabla":
			x.Tabla = d.ValorDespues
		}
		objs[d.Objeto] = x
	}
}

func indiceColumna(cs []Columna, nombre string) int {
	return slices.IndexFunc(cs, func(c Columna) bool { return c.Nombre == nombre })
}

// aplicarParte modifica una parte del objeto anterior con la versión de la
// lectura actual.
func aplicarParte(x, nuevo Objeto, d diff.Diferencia) Objeto {
	nombreAntes, nombreDespues := "", ""
	if d.Antes != nil {
		nombreAntes = d.Antes.Nombre
	}
	if d.Despues != nil {
		nombreDespues = d.Despues.Nombre
	}
	switch d.ElementoTipo {
	case ParteColumna:
		i := indiceColumna(x.Columnas, nombreAntes)
		j := indiceColumna(nuevo.Columnas, nombreDespues)
		switch d.Tipo {
		case diff.Alta:
			if j >= 0 && indiceColumna(x.Columnas, nombreDespues) < 0 {
				x.Columnas = append(x.Columnas, nuevo.Columnas[j])
			}
		case diff.Baja:
			if i >= 0 {
				x.Columnas = slices.Delete(x.Columnas, i, i+1)
			}
		case diff.Renombrado:
			if i >= 0 {
				x.Columnas[i].Nombre = nombreDespues
			}
		case diff.Cambio:
			if i = indiceColumna(x.Columnas, nombreDespues); i < 0 || j < 0 {
				break
			}
			switch d.Aspecto {
			case "tipo":
				x.Columnas[i].Tipo = nuevo.Columnas[j].Tipo
			case "nula":
				x.Columnas[i].Nula = nuevo.Columnas[j].Nula
			case "predeterminado":
				x.Columnas[i].Predeterminado = nuevo.Columnas[j].Predeterminado
			}
		}
	case ParteClave:
		if d.Tipo == diff.Baja {
			x.Clave = nil
		} else {
			x.Clave = slices.Clone(nuevo.Clave)
		}
	case ParteUnica:
		x.Unicas = slices.DeleteFunc(x.Unicas, func(u []string) bool { return unir(u) == nombreAntes })
		if d.Tipo != diff.Baja {
			for _, u := range nuevo.Unicas {
				if unir(u) == nombreDespues {
					x.Unicas = append(x.Unicas, slices.Clone(u))
				}
			}
		}
	case ParteForanea:
		x.Foraneas = slices.DeleteFunc(x.Foraneas, func(f Foranea) bool { return nombreForanea(f) == nombreAntes })
		if d.Tipo != diff.Baja {
			for _, f := range nuevo.Foraneas {
				if nombreForanea(f) == nombreDespues {
					x.Foraneas = append(x.Foraneas, f)
				}
			}
		}
	case ParteIndice:
		x.Indices = slices.DeleteFunc(x.Indices, func(ix Indice) bool { return ix.Nombre == nombreAntes })
		if d.Tipo != diff.Baja {
			for _, ix := range nuevo.Indices {
				if ix.Nombre == nombreDespues {
					x.Indices = append(x.Indices, ix)
				}
			}
		}
	}
	return x
}
