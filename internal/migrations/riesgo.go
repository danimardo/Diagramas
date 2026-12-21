package migrations

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Riesgo de una operación (RF-064, D-015-3).
type Riesgo string

// Niveles de riesgo.
const (
	RiesgoBajo          Riesgo = "bajo"
	RiesgoMedio         Riesgo = "medio"
	RiesgoAlto          Riesgo = "alto"
	RiesgoCritico       Riesgo = "critico"
	RiesgoIndeterminado Riesgo = "indeterminado"
)

// Reversibilidad de una operación (RF-065).
type Reversibilidad string

// Niveles de reversibilidad.
const (
	ReversibilidadEstructural      Reversibilidad = "estructural"
	ReversibilidadCondicionada     Reversibilidad = "condicionada"
	ReversibilidadDependienteCopia Reversibilidad = "dependiente-de-copia"
	ReversibilidadIndeterminada    Reversibilidad = "indeterminada"
)

// Evaluar fija el riesgo, la reversibilidad y si es destructiva según la
// tabla de D-015-3. Toda operación sin regla, y las rutinas, triggers, vistas
// con dependencias desconocidas y cambios de tipo sin clasificar, son
// indeterminadas. No modifica la entrada.
func Evaluar(o Operacion) Operacion {
	r, v := RiesgoIndeterminado, ReversibilidadIndeterminada
	switch o.Tipo {
	case OpCrearTabla:
		r, v = RiesgoBajo, ReversibilidadEstructural
	case OpAnadirColumna:
		if o.Detalle.Nula {
			r, v = RiesgoBajo, ReversibilidadEstructural
		}
	case OpCrearIndice:
		r, v = RiesgoBajo, ReversibilidadEstructural
		if o.Detalle.Unico {
			r = RiesgoMedio
		}
	case OpCrearUnica, OpCrearForanea:
		r, v = RiesgoMedio, ReversibilidadEstructural
	case OpCambiarTipo:
		switch o.Detalle.Cambio {
		case CambioAmplia:
			r, v = RiesgoMedio, ReversibilidadCondicionada
		case CambioReduce:
			r, v = RiesgoAlto, ReversibilidadDependienteCopia
		case CambioPerdida:
			r, v = RiesgoCritico, ReversibilidadDependienteCopia
		}
	case OpCambiarNulidad:
		if !o.Detalle.Nula {
			r, v = RiesgoAlto, ReversibilidadCondicionada
		}
	case OpRenombrarTabla, OpRenombrarColumna:
		r, v = RiesgoAlto, ReversibilidadCondicionada
	case OpBorrarTabla, OpBorrarColumna:
		r, v = RiesgoCritico, ReversibilidadDependienteCopia
	case OpCrearVista:
		if !o.DependenciasDesconocidas {
			// Una vista sin dependencias desconocidas sigue sin regla en D-015-3.
			r, v = RiesgoIndeterminado, ReversibilidadIndeterminada
		}
	}
	o.Riesgo, o.Reversibilidad = r, v
	o.Destructiva = r == RiesgoCritico
	return o
}

var (
	reTipoParam = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z_ ]*?)\s*(?:\(\s*([^)]*)\))?\s*$`)
	rangoEntero = map[string]int{"tinyint": 1, "smallint": 2, "int": 3, "integer": 3, "bigint": 4}
)

func familiaTipo(base string) string {
	switch base {
	case "tinyint", "smallint", "int", "integer", "bigint":
		return "entero"
	case "decimal", "numeric":
		return "decimal"
	}
	return base
}

func parametrosTipo(s string) []int {
	var r []int
	for p := range strings.SplitSeq(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil
		}
		r = append(r, n)
	}
	return r
}

// ClasificarCambioTipo decide si un cambio de tipo amplía, reduce o pierde
// información. Un cambio que no se puede clasificar, o la ausencia de cambio,
// devuelve CambioIndeterminado.
func ClasificarCambioTipo(antes, despues string) CambioTipo {
	a, d := reTipoParam.FindStringSubmatch(strings.ToLower(antes)), reTipoParam.FindStringSubmatch(strings.ToLower(despues))
	if a == nil || d == nil {
		return CambioIndeterminado
	}
	ba, bd := strings.Join(strings.Fields(a[1]), " "), strings.Join(strings.Fields(d[1]), " ")
	fa, fd := familiaTipo(ba), familiaTipo(bd)
	if fa != fd {
		return CambioPerdida
	}
	pa, pd := parametrosTipo(a[2]), parametrosTipo(d[2])
	switch {
	case fa == "entero":
		switch {
		case rangoEntero[bd] > rangoEntero[ba]:
			return CambioAmplia
		case rangoEntero[bd] < rangoEntero[ba]:
			return CambioReduce
		}
	case fa == "decimal":
		if len(pa) == 2 && len(pd) == 2 {
			switch {
			case pd[1] < pa[1]:
				return CambioPerdida
			case pd[0] > pa[0] && pd[1] >= pa[1], pd[0] == pa[0] && pd[1] > pa[1]:
				return CambioAmplia
			case pd[0] < pa[0]:
				return CambioReduce
			}
		}
	case len(pa) == 1 && len(pd) == 1:
		switch {
		case pd[0] > pa[0]:
			return CambioAmplia
		case pd[0] < pa[0]:
			return CambioReduce
		}
	}
	return CambioIndeterminado
}

// Estado de una operación tras aplicar las reglas de selección.
type Estado string

// Estados.
const (
	EstadoIncluida Estado = "incluida"
	EstadoExcluida Estado = "excluida"
	EstadoRevision Estado = "revision-manual"
)

// Accion registrada en el informe (RF-064).
type Accion string

// Acciones del registro.
const (
	AccionIncluida           Accion = "incluida"
	AccionExcluida           Accion = "excluida"
	AccionPendiente          Accion = "pendiente"
	AccionAutorizada         Accion = "autorizada"
	AccionConfirmadaRevision Accion = "confirmada-revision"
	AccionDecidida           Accion = "decidida"
)

// Autorizacion selectiva de la persona, por identificador de operación.
// Nada es global: autorizar una destructiva no autoriza otra.
type Autorizacion struct {
	// Destructivas incluidas expresamente (RF-064).
	Destructivas []string
	// Revision: operaciones indeterminadas que se confirman para el SQL
	// principal (RF-063e).
	Revision []string
	// Decisiones explícitas sobre tipos con pérdida o ambiguos.
	Decisiones []string
	// Excluidas son las operaciones que la persona saca expresamente; sus
	// dependientes pasan a revisión manual (RF-063f).
	Excluidas []string
}

// Entrada es el estado de una operación con su motivo.
type Entrada struct {
	Operacion Operacion
	Estado    Estado
	Motivo    string
}

// Registro de una decisión, para el informe.
type Registro struct {
	Operacion string
	Accion    Accion
	Motivo    string
}

// Seleccion es el resultado de Seleccionar, en el orden de entrada.
type Seleccion struct {
	Entradas []Entrada
	Registro []Registro
}

// Incluidas devuelve las operaciones del SQL principal.
func (s Seleccion) Incluidas() []Operacion {
	var r []Operacion
	for _, e := range s.Entradas {
		if e.Estado == EstadoIncluida {
			r = append(r, e.Operacion)
		}
	}
	return r
}

// Seleccionar decide qué operaciones entran en el SQL principal (RF-063e,
// RF-063f, RF-064). Una operación bloqueada nunca se incluye. Las
// destructivas se excluyen salvo autorización selectiva. Las de riesgo o
// reversibilidad indeterminados y las que esperan una decisión van a revisión
// manual salvo confirmación expresa. Lo que depende de una operación no
// incluida pasa a revisión manual con el motivo «depende-de:<id>». No
// modifica la entrada.
func Seleccionar(ops []Operacion, a Autorizacion) Seleccion {
	var s Seleccion
	est := make(map[string]Estado, len(ops))
	motivo := make(map[string]string, len(ops))
	reg := func(id string, ac Accion, m string) { s.Registro = append(s.Registro, Registro{id, ac, m}) }
	for _, o := range ops {
		st, m := EstadoIncluida, ""
		switch {
		case slices.Contains(a.Excluidas, o.ID):
			st, m = EstadoExcluida, "excluida-por-la-persona"
		case o.Bloqueo != "":
			st, m = EstadoRevision, o.Bloqueo
		case o.Destructiva && !slices.Contains(a.Destructivas, o.ID):
			st, m = EstadoExcluida, "destructiva"
		case o.Decision != "" && !slices.Contains(a.Decisiones, o.ID):
			st, m = EstadoRevision, "decision-pendiente:"+o.Decision
		case (o.Riesgo == RiesgoIndeterminado || o.Reversibilidad == ReversibilidadIndeterminada || o.Riesgo == "") && !slices.Contains(a.Revision, o.ID):
			st, m = EstadoRevision, "indeterminada"
		}
		est[o.ID], motivo[o.ID] = st, m
	}
	// Propagación a los dependientes hasta que no cambie nada.
	for cambio := true; cambio; {
		cambio = false
		for _, o := range ops {
			if est[o.ID] != EstadoIncluida {
				continue
			}
			for _, d := range o.Dependencias {
				if e, ok := est[d.Operacion]; ok && e != EstadoIncluida {
					est[o.ID], motivo[o.ID] = EstadoRevision, "depende-de:"+d.Operacion
					cambio = true
					break
				}
			}
		}
	}
	for _, o := range ops {
		s.Entradas = append(s.Entradas, Entrada{Operacion: o, Estado: est[o.ID], Motivo: motivo[o.ID]})
		switch est[o.ID] {
		case EstadoIncluida:
			switch {
			case o.Destructiva:
				reg(o.ID, AccionAutorizada, "destructiva")
			case slices.Contains(a.Revision, o.ID) && (o.Riesgo == RiesgoIndeterminado || o.Reversibilidad == ReversibilidadIndeterminada):
				reg(o.ID, AccionConfirmadaRevision, "indeterminada")
			case o.Decision != "":
				reg(o.ID, AccionDecidida, o.Decision)
			default:
				reg(o.ID, AccionIncluida, "")
			}
		case EstadoExcluida:
			reg(o.ID, AccionExcluida, motivo[o.ID])
		default:
			reg(o.ID, AccionPendiente, motivo[o.ID])
		}
	}
	return s
}

// Rama del árbol de dependencias afectadas al excluir una operación
// (RF-063f). Requisito es la operación que falta en esa rama.
type Rama struct {
	Operacion string
	Requisito string
	Ramas     []Rama
}

// Arbol de dependencias afectadas.
type Arbol struct {
	Raiz  string
	Ramas []Rama
}

// Afectadas devuelve los identificadores del árbol en anchura.
func (a Arbol) Afectadas() []string {
	var r []string
	cola := a.Ramas
	for len(cola) > 0 {
		var sig []Rama
		for _, x := range cola {
			r = append(r, x.Operacion)
			sig = append(sig, x.Ramas...)
		}
		cola = sig
	}
	return r
}

// ArbolExclusion calcula las dependencias directas e indirectas de una
// operación excluida, con el requisito que falta en cada rama.
func ArbolExclusion(ops []Operacion, excluida string) Arbol {
	hijos := map[string][]string{}
	for _, o := range ops {
		for _, d := range o.Dependencias {
			hijos[d.Operacion] = append(hijos[d.Operacion], o.ID)
		}
	}
	vistos := map[string]bool{excluida: true}
	var rec func(id string) []Rama
	rec = func(id string) []Rama {
		var r []Rama
		for _, h := range hijos[id] {
			if vistos[h] {
				continue
			}
			vistos[h] = true
			r = append(r, Rama{Operacion: h, Requisito: id, Ramas: rec(h)})
		}
		return r
	}
	return Arbol{Raiz: excluida, Ramas: rec(excluida)}
}
