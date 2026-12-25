package migrations

import (
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/schema/diff"
)

// Contexto de Construir: las dos instantáneas comparadas (la del destino
// actual y la deseada), los motores y las tablas de equivalencias.
type Contexto struct {
	Origen, Destino Motor
	Tablas          *Tablas
	Antes, Despues  diff.Instantanea
	// Confirmados son los renombrados (ID de diferencia) que la persona
	// confirmó; los demás quedan pendientes y no generan operaciones
	// (RF-062c): nunca se infiere una baja.
	Confirmados map[string]bool
}

// Construccion es el resultado de Construir.
type Construccion struct {
	Operaciones []Operacion
	// Pendientes son los renombrados sin confirmar.
	Pendientes []string
}

type constructor struct {
	c       Contexto
	porID   map[string]diff.Elemento
	hijos   map[string][]diff.Elemento
	creada  map[string]string // ID de tabla → ID de su operación de creación
	borrada map[string]bool
	ops     []Operacion
	pend    []string
	// columnas añadidas: tabla ID + "\x00" + columna → operación
	anadidas  map[string]string
	bajasCons map[string][]int // tabla ID → índices en ops de borrados de restricciones
	res       diff.Resultado
}

// Construir convierte las diferencias en operaciones con dependencias,
// riesgo y reversibilidad. Los tipos se traducen con las tablas cuando el
// motor cambia: lo no verificado queda bloqueado y lo ambiguo o con pérdida
// exige una decisión explícita.
func Construir(res diff.Resultado, c Contexto) Construccion {
	b := &constructor{c: c, res: res, porID: map[string]diff.Elemento{}, hijos: map[string][]diff.Elemento{},
		creada: map[string]string{}, borrada: map[string]bool{}, anadidas: map[string]string{}, bajasCons: map[string][]int{}}
	for _, i := range []diff.Instantanea{c.Antes, c.Despues} {
		for _, e := range i.Elementos {
			b.porID[e.ID] = e
		}
	}
	for _, e := range c.Despues.Elementos {
		if e.Padre != "" {
			b.hijos[e.Padre] = append(b.hijos[e.Padre], e)
		}
	}
	for _, d := range res.Diferencias {
		if e := elementoDe(d); e.Padre == "" {
			switch d.Tipo {
			case diff.Alta:
				if e.Tipo == "tabla" {
					b.creada[e.ID] = ""
				}
			case diff.Baja:
				if e.Tipo == "tabla" {
					b.borrada[e.ID] = true
				}
			}
		}
	}
	// Primero las tablas y columnas; después las restricciones, que dependen de ellas.
	for _, fase := range []int{0, 1} {
		for _, d := range res.Diferencias {
			if (esRestriccion(elementoDe(d).Tipo)) == (fase == 1) {
				b.diferencia(d)
			}
		}
	}
	b.restriccionesDeTablasNuevas()
	b.dependenciasDeBaja()
	for i := range b.ops {
		b.ops[i] = Evaluar(b.ops[i])
	}
	return Construccion{Operaciones: b.ops, Pendientes: b.pend}
}

// restriccionesDeTablasNuevas añade las operaciones de los índices, únicas y
// claves foráneas de las tablas nuevas. La comparación solo informa de la
// tabla, no de sus partes, y la clave primaria ya va dentro de CREATE TABLE.
func (b *constructor) restriccionesDeTablasNuevas() {
	informado := map[string]bool{} // elementos que la comparación ya informó por su cuenta
	for _, d := range b.res.Diferencias {
		informado[elementoDe(d).ID] = true
	}
	for _, t := range b.c.Despues.Elementos {
		if t.Padre != "" || t.Tipo != "tabla" {
			continue
		}
		if _, nueva := b.creada[t.ID]; !nueva {
			continue
		}
		for _, h := range b.hijos[t.ID] {
			if esRestriccion(h.Tipo) && h.Tipo != "clave" && !informado[h.ID] {
				b.diferencia(diff.Diferencia{Tipo: diff.Alta, Objeto: h.ID, Despues: &h})
			}
		}
	}
}

func elementoDe(d diff.Diferencia) diff.Elemento {
	if d.Tipo == diff.Renombrado && d.Antes != nil {
		return *d.Antes
	}
	if d.Despues != nil {
		return *d.Despues
	}
	return *d.Antes
}

func esRestriccion(t string) bool {
	return t == "clave" || t == "unica" || t == "foranea" || t == "indice"
}

func (b *constructor) tabla(e diff.Elemento) diff.Elemento {
	if p, ok := b.porID[e.Padre]; ok {
		return p
	}
	return diff.Elemento{}
}

func (b *constructor) anadir(o Operacion) int {
	b.ops = append(b.ops, o)
	return len(b.ops) - 1
}

func dep(ids ...string) []Dependencia {
	var r []Dependencia
	for _, i := range ids {
		if i != "" {
			r = append(r, Dependencia{Operacion: i})
		}
	}
	return r
}

func (b *constructor) traducir(tipo string, o *Operacion) string {
	if b.c.Tablas == nil || b.c.Origen == b.c.Destino {
		return tipo
	}
	t := b.c.Tablas.Traducir(b.c.Origen, b.c.Destino, tipo)
	motivo := func(p string) string { return p + ":" + tipo }
	switch t.Resultado {
	case TipoBloqueado:
		if o.Bloqueo == "" {
			o.Bloqueo = motivo(t.Motivo)
		}
		return tipo
	case TipoAplicar, TipoDecision:
		d, ok := InstanciarTipo(tipo, t.Destino)
		if !ok {
			if o.Bloqueo == "" {
				o.Bloqueo = motivo("destino-no-emitible")
			}
			return tipo
		}
		if t.Resultado == TipoDecision && o.Decision == "" {
			if t.Ambigua {
				o.Decision = motivo("ambigua")
			} else {
				o.Decision = motivo("con-perdida")
			}
		}
		return d
	}
	return tipo
}

func columnas(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func objetoTexto(esq, nombre string) string {
	if esq == "" {
		return nombre
	}
	return esq + "." + nombre
}

func tipoObjeto(cat string, alta bool) string {
	var base string
	switch cat {
	case "vista", "vista-materializada":
		base = "vista"
	case "procedimiento", "funcion":
		base = "rutina"
	case "trigger":
		base = "trigger"
	case "secuencia":
		base = "secuencia"
	default:
		return ""
	}
	if alta {
		return "crear-" + base
	}
	return "borrar-" + base
}

func (b *constructor) diferencia(d diff.Diferencia) {
	e := elementoDe(d)
	if d.Tipo == diff.Renombrado && !b.c.Confirmados[d.ID] {
		b.pend = append(b.pend, d.ID)
		return
	}
	if e.Padre == "" {
		b.objeto(d, e)
		return
	}
	p := b.tabla(e)
	if (d.Tipo == diff.Baja && b.borrada[p.ID]) || (d.Tipo == diff.Alta && e.Tipo == "columna" && b.creadaTabla(p.ID)) || (d.Tipo == diff.Alta && e.Tipo == "clave" && b.creadaTabla(p.ID)) {
		return
	}
	det := Detalle{Esquema: p.Esquema, Tabla: p.Nombre}
	obj := objetoTexto(p.Esquema, p.Nombre) + "." + e.Nombre
	switch e.Tipo {
	case "columna":
		b.columna(d, e, det, obj)
	default:
		b.restriccion(d, e, p, det, obj)
	}
}

func (b *constructor) creadaTabla(id string) bool { _, ok := b.creada[id]; return ok }

func (b *constructor) objeto(d diff.Diferencia, e diff.Elemento) {
	id := string(d.Tipo) + ":" + e.ID
	if e.Tipo == "tabla" {
		switch d.Tipo {
		case diff.Alta:
			o := Operacion{ID: "crear-tabla:" + e.ID, Tipo: OpCrearTabla, Objeto: objetoTexto(e.Esquema, e.Nombre)}
			det := Detalle{Esquema: e.Esquema, Tabla: e.Nombre}
			cols := slices.Clone(b.hijos[e.ID])
			slices.SortStableFunc(cols, func(x, y diff.Elemento) int {
				px, _ := strconv.Atoi(x.Propiedades[diff.PropiedadPosicion])
				py, _ := strconv.Atoi(y.Propiedades[diff.PropiedadPosicion])
				return px - py
			})
			for _, h := range cols {
				switch h.Tipo {
				case "columna":
					det.Definiciones = append(det.Definiciones, ColumnaDef{Nombre: h.Nombre, Tipo: b.traducir(h.Propiedades["tipo"], &o),
						Nula: h.Propiedades["nula"] == "true", Predeterminado: h.Propiedades["predeterminado"]})
				case "clave":
					det.Clave = columnas(h.Propiedades["columnas"])
				}
			}
			o.Detalle = det
			b.creada[e.ID] = o.ID
			b.anadir(o)
		case diff.Baja:
			b.anadir(Operacion{ID: "borrar-tabla:" + e.ID, Tipo: OpBorrarTabla, Objeto: objetoTexto(e.Esquema, e.Nombre), Detalle: Detalle{Esquema: e.Esquema, Tabla: e.Nombre}})
		case diff.Renombrado:
			n := b.porID[d.Destino]
			if d.Despues != nil {
				n = *d.Despues
			}
			b.anadir(Operacion{ID: "renombrar-tabla:" + e.ID, Tipo: OpRenombrarTabla, Objeto: objetoTexto(e.Esquema, e.Nombre), Detalle: Detalle{Esquema: e.Esquema, Tabla: e.Nombre, Nuevo: n.Nombre}})
		}
		return
	}
	if d.Tipo == diff.Cambio && d.Aspecto != "definicion" {
		return
	}
	tipo := tipoObjeto(e.Tipo, d.Tipo != diff.Baja)
	if tipo == "" {
		return
	}
	o := Operacion{ID: id, Tipo: tipo, Objeto: objetoTexto(e.Esquema, e.Nombre), DependenciasDesconocidas: true,
		Detalle: Detalle{Esquema: e.Esquema, Nombre: e.Nombre}}
	b.anadir(o)
}

func (b *constructor) columna(d diff.Diferencia, e diff.Elemento, det Detalle, obj string) {
	det.Columna = e.Nombre
	p := b.tabla(e)
	switch d.Tipo {
	case diff.Alta:
		o := Operacion{ID: "anadir-columna:" + e.ID, Tipo: OpAnadirColumna, Objeto: obj}
		det.TipoDespues, det.Nula, det.Predeterminado = b.traducir(e.Propiedades["tipo"], &o), e.Propiedades["nula"] == "true", e.Propiedades["predeterminado"]
		o.Detalle = det
		b.anadidas[p.ID+"\x00"+e.Nombre] = o.ID
		b.anadir(o)
	case diff.Baja:
		b.anadir(Operacion{ID: "borrar-columna:" + e.ID, Tipo: OpBorrarColumna, Objeto: obj, Detalle: det})
	case diff.Renombrado:
		det.Nuevo = b.porID[d.Destino].Nombre
		if d.Despues != nil {
			det.Nuevo = d.Despues.Nombre
		}
		b.anadir(Operacion{ID: "renombrar-columna:" + e.ID, Tipo: OpRenombrarColumna, Objeto: obj, Detalle: det})
	case diff.Cambio:
		nueva := elementoDe(d)
		det.Nula = nueva.Propiedades["nula"] == "true"
		switch d.Aspecto {
		case "tipo":
			o := Operacion{ID: "cambiar-tipo:" + e.ID, Tipo: OpCambiarTipo, Objeto: obj}
			det.TipoAntes = d.ValorAntes
			det.TipoDespues = b.traducir(d.ValorDespues, &o)
			det.Cambio = ClasificarCambioTipo(det.TipoAntes, det.TipoDespues)
			o.Detalle = det
			b.anadir(o)
		case "nula":
			det.TipoDespues = nueva.Propiedades["tipo"]
			b.anadir(Operacion{ID: "cambiar-nulidad:" + e.ID, Tipo: OpCambiarNulidad, Objeto: obj, Detalle: det})
		case "predeterminado":
			det.Predeterminado = d.ValorDespues
			b.anadir(Operacion{ID: "cambiar-predeterminado:" + e.ID, Tipo: OpCambiarPredeterm, Objeto: obj, Detalle: det})
		}
	}
}

func (b *constructor) restriccion(d diff.Diferencia, e diff.Elemento, p diff.Elemento, det Detalle, obj string) {
	crear, borrar := map[string]string{"clave": OpCrearClavePrim, "unica": OpCrearUnica, "foranea": OpCrearForanea, "indice": OpCrearIndice}[e.Tipo],
		map[string]string{"clave": OpBorrarClavePrim, "unica": OpBorrarUnica, "foranea": OpBorrarForanea, "indice": OpBorrarIndice}[e.Tipo]
	det.Nombre = e.Nombre
	if e.Tipo == "clave" {
		det.Nombre = ""
	}
	det.Columnas = columnas(e.Propiedades["columnas"])
	det.Unico = e.Propiedades["unico"] == "true"
	if e.Tipo == "foranea" {
		det.AlBorrar, det.AlActualizar = e.Propiedades["alBorrar"], e.Propiedades["alActualizar"]
		ref, cols, _ := strings.Cut(e.Propiedades["referencia"], "(")
		det.RefColumnas = columnas(strings.TrimSuffix(cols, ")"))
		if t, ok := b.porID[ref]; ok {
			det.RefEsquema, det.RefTabla = t.Esquema, t.Nombre
		}
	}
	nuevo := func() int {
		o := Operacion{ID: crear + ":" + e.ID, Tipo: crear, Objeto: obj, Detalle: det}
		o.Dependencias = dep(b.creada[p.ID])
		for _, c := range det.Columnas {
			o.Dependencias = append(o.Dependencias, dep(b.anadidas[p.ID+"\x00"+c])...)
		}
		if e.Tipo == "foranea" {
			if id := b.creada[idTabla(e.Propiedades["referencia"])]; id != "" {
				o.Dependencias = append(o.Dependencias, Dependencia{Operacion: id, Diferible: true})
			}
		}
		return b.anadir(o)
	}
	// Varios aspectos del mismo elemento se resuelven con una sola sustitución.
	if d.Tipo == diff.Cambio && slices.ContainsFunc(b.ops, func(o Operacion) bool { return o.ID == borrar+":"+e.ID }) {
		return
	}
	viejo := func(det Detalle) {
		i := b.anadir(Operacion{ID: borrar + ":" + e.ID, Tipo: borrar, Objeto: obj, Detalle: det})
		b.bajasCons[p.ID] = append(b.bajasCons[p.ID], i)
	}
	switch d.Tipo {
	case diff.Alta:
		nuevo()
	case diff.Baja:
		viejo(det)
	case diff.Cambio, diff.Renombrado:
		if d.Tipo == diff.Cambio {
			antes := *d.Antes
			da := det
			da.Columnas = columnas(antes.Propiedades["columnas"])
			da.Unico = antes.Propiedades["unico"] == "true"
			viejo(da)
			i := nuevo()
			b.ops[i].Dependencias = append(b.ops[i].Dependencias, Dependencia{Operacion: borrar + ":" + e.ID})
		}
	}
}

func idTabla(referencia string) string { r, _, _ := strings.Cut(referencia, "("); return r }

// dependenciasDeBaja hace que borrar una columna espere a borrar las
// restricciones que la usan, y borrar una tabla a las claves foráneas que la
// referencian.
func (b *constructor) dependenciasDeBaja() {
	for i := range b.ops {
		o := &b.ops[i]
		switch o.Tipo {
		case OpBorrarColumna:
			for tid, idx := range b.bajasCons {
				if t := b.porID[tid]; t.Nombre != o.Detalle.Tabla || t.Esquema != o.Detalle.Esquema {
					continue
				}
				for _, j := range idx {
					if slices.Contains(b.ops[j].Detalle.Columnas, o.Detalle.Columna) {
						o.Dependencias = append(o.Dependencias, Dependencia{Operacion: b.ops[j].ID})
					}
				}
			}
		case OpBorrarTabla:
			for _, x := range b.ops {
				if x.Tipo == OpBorrarForanea && x.Detalle.RefTabla == o.Detalle.Tabla && x.Detalle.RefEsquema == o.Detalle.Esquema {
					o.Dependencias = append(o.Dependencias, Dependencia{Operacion: x.ID})
				}
			}
		}
	}
}

// ModeloDesde convierte una instantánea estructural en el modelo sobre el
// que se simula: tablas, columnas, clave primaria, índices, únicas y claves
// foráneas. Las vistas y rutinas no se simulan.
func ModeloDesde(i diff.Instantanea) Modelo {
	var m Modelo
	pos := map[string]int{}
	for _, e := range i.Elementos {
		if e.Padre == "" && e.Tipo == "tabla" {
			pos[e.ID] = len(m.Tablas)
			m.Tablas = append(m.Tablas, TablaModelo{Esquema: e.Esquema, Nombre: e.Nombre})
		}
	}
	nombres := map[string]diff.Elemento{}
	for _, e := range i.Elementos {
		nombres[e.ID] = e
	}
	cols := map[string][]diff.Elemento{}
	for _, e := range i.Elementos {
		if e.Tipo == "columna" {
			cols[e.Padre] = append(cols[e.Padre], e)
		}
	}
	for id, ces := range cols {
		slices.SortStableFunc(ces, func(x, y diff.Elemento) int {
			px, _ := strconv.Atoi(x.Propiedades[diff.PropiedadPosicion])
			py, _ := strconv.Atoi(y.Propiedades[diff.PropiedadPosicion])
			return px - py
		})
		if t, ok := pos[id]; ok {
			for _, c := range ces {
				m.Tablas[t].Columnas = append(m.Tablas[t].Columnas, ColumnaDef{Nombre: c.Nombre, Tipo: c.Propiedades["tipo"],
					Nula: c.Propiedades["nula"] == "true", Predeterminado: c.Propiedades["predeterminado"]})
			}
		}
	}
	for _, e := range i.Elementos {
		t, ok := pos[e.Padre]
		if !ok {
			continue
		}
		tb := &m.Tablas[t]
		switch e.Tipo {
		case "clave":
			tb.Clave = columnas(e.Propiedades["columnas"])
		case "unica", "indice":
			tb.Restricciones = append(tb.Restricciones, RestriccionModelo{Nombre: e.Nombre, Columnas: columnas(e.Propiedades["columnas"]),
				Unica: e.Tipo == "unica" || e.Propiedades["unico"] == "true", Indice: e.Tipo == "indice"})
		case "foranea":
			ref, cs, _ := strings.Cut(e.Propiedades["referencia"], "(")
			f := ForaneaModelo{Nombre: e.Nombre, Columnas: columnas(e.Propiedades["columnas"]), RefColumnas: columnas(strings.TrimSuffix(cs, ")"))}
			if r, ok := nombres[ref]; ok {
				f.RefEsquema, f.RefTabla = r.Esquema, r.Nombre
			}
			tb.Foraneas = append(tb.Foraneas, f)
		}
	}
	return m
}
