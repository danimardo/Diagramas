package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"diagramas/internal/validation"
)

// Códigos estables de la simulación y de su vigencia.
const (
	CodigoSimulacionRequerida = "MIG-SIMULACION-REQUERIDA"
	CodigoSimulacionObsoleta  = "MIG-SIMULACION-OBSOLETA"

	CodigoSimTablaExiste            = "SIM-TABLA-EXISTE"
	CodigoSimTablaInexistente       = "SIM-TABLA-INEXISTENTE"
	CodigoSimTablaReferida          = "SIM-TABLA-REFERIDA"
	CodigoSimColumnaExiste          = "SIM-COLUMNA-EXISTE"
	CodigoSimColumnaInexistente     = "SIM-COLUMNA-INEXISTENTE"
	CodigoSimColumnaEnUso           = "SIM-COLUMNA-EN-USO"
	CodigoSimRestriccionInexistente = "SIM-RESTRICCION-INEXISTENTE"
	CodigoSimDestinoExiste          = "SIM-DESTINO-EXISTE"
)

// Modelo es la estructura relacional sobre la que se simula: solo lo
// estructural (RF-062b). Nada visual entra aquí ni en la huella.
type Modelo struct{ Tablas []TablaModelo }

// TablaModelo es una tabla del modelo.
type TablaModelo struct {
	Esquema, Nombre string
	Columnas        []ColumnaDef
	Clave           []string
	Restricciones   []RestriccionModelo
	Foraneas        []ForaneaModelo
}

// RestriccionModelo es un índice o una restricción única.
type RestriccionModelo struct {
	Nombre   string
	Columnas []string
	Unica    bool
	Indice   bool
}

// ForaneaModelo es una clave foránea física.
type ForaneaModelo struct {
	Nombre      string
	Columnas    []string
	RefEsquema  string
	RefTabla    string
	RefColumnas []string
}

// Resumen de tamaño de un modelo.
type Resumen struct{ Tablas, Columnas, Relaciones int }

// Resumir cuenta tablas, columnas y relaciones.
func (m Modelo) Resumir() Resumen {
	var r Resumen
	r.Tablas = len(m.Tablas)
	for _, t := range m.Tablas {
		r.Columnas += len(t.Columnas)
		r.Relaciones += len(t.Foraneas)
	}
	return r
}

func (m Modelo) clonar() Modelo {
	b, _ := json.Marshal(m)
	var c Modelo
	_ = json.Unmarshal(b, &c)
	return c
}

func (m *Modelo) tabla(esq, nombre string) int {
	return slices.IndexFunc(m.Tablas, func(t TablaModelo) bool { return t.Esquema == esq && t.Nombre == nombre })
}

func indiceColumna(t TablaModelo, c string) int {
	return slices.IndexFunc(t.Columnas, func(x ColumnaDef) bool { return x.Nombre == c })
}

// ErrorSim es un error estructural de una operación.
type ErrorSim struct {
	Operacion  string
	Codigo     string
	Parametros map[string]string
}

// Bloqueada es una operación que no se aplicó por depender de una con error.
type Bloqueada struct {
	Operacion string
	// Causa es la operación dependiente directa que falló o quedó bloqueada.
	Causa string
}

// ResultadoSim es el resultado de una simulación.
type ResultadoSim struct {
	Inicial, Final Resumen
	Modelo         Modelo
	Correctas      []string
	Errores        []ErrorSim
	Bloqueadas     []Bloqueada
	// Advertencias son operaciones de compatibilidad desconocida: se
	// aplican sin garantía (RF-063e) y no se simulan.
	Advertencias []string
}

// Simular aplica las operaciones, en el orden dado, a una copia del modelo.
// Una operación con error no se aplica y bloquea a sus dependientes directas
// e indirectas (RF-063n). Se puede cancelar con el contexto: entonces no hay
// resultado. No abre conexiones ni ejecuta SQL.
func Simular(ctx context.Context, m Modelo, ops []Operacion) (ResultadoSim, error) {
	w := m.clonar()
	r := ResultadoSim{Inicial: m.Resumir()}
	fallada := map[string]bool{}
	for _, o := range ops {
		if err := ctx.Err(); err != nil {
			return ResultadoSim{}, err
		}
		if causa := dependeDeFallada(o, fallada); causa != "" {
			fallada[o.ID] = true
			r.Bloqueadas = append(r.Bloqueadas, Bloqueada{Operacion: o.ID, Causa: causa})
			continue
		}
		if e := aplicarSim(&w, o); e != nil {
			fallada[o.ID] = true
			r.Errores = append(r.Errores, *e)
			continue
		}
		r.Correctas = append(r.Correctas, o.ID)
		if o.Riesgo == RiesgoIndeterminado || o.Reversibilidad == ReversibilidadIndeterminada {
			r.Advertencias = append(r.Advertencias, o.ID)
		}
	}
	r.Final, r.Modelo = w.Resumir(), w
	return r, nil
}

func dependeDeFallada(o Operacion, fallada map[string]bool) string {
	for _, d := range o.Dependencias {
		if fallada[d.Operacion] {
			return d.Operacion
		}
	}
	return ""
}

func errSim(o Operacion, codigo string, kv ...string) *ErrorSim {
	p := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		p[kv[i]] = kv[i+1]
	}
	return &ErrorSim{Operacion: o.ID, Codigo: codigo, Parametros: p}
}

func columnasExisten(o Operacion, t TablaModelo, cols []string) *ErrorSim {
	for _, c := range cols {
		if indiceColumna(t, c) < 0 {
			return errSim(o, CodigoSimColumnaInexistente, "tabla", t.Nombre, "columna", c)
		}
	}
	return nil
}

func usaColumna(t TablaModelo, c string) bool {
	if slices.Contains(t.Clave, c) {
		return true
	}
	for _, r := range t.Restricciones {
		if slices.Contains(r.Columnas, c) {
			return true
		}
	}
	for _, f := range t.Foraneas {
		if slices.Contains(f.Columnas, c) {
			return true
		}
	}
	return false
}

func aplicarSim(m *Modelo, o Operacion) *ErrorSim {
	d := o.Detalle
	switch o.Tipo {
	case OpCrearTabla:
		if m.tabla(d.Esquema, d.Tabla) >= 0 {
			return errSim(o, CodigoSimTablaExiste, "tabla", d.Tabla)
		}
		m.Tablas = append(m.Tablas, TablaModelo{Esquema: d.Esquema, Nombre: d.Tabla, Columnas: slices.Clone(d.Definiciones), Clave: slices.Clone(d.Clave)})
		return nil
	case OpCrearVista, OpBorrarVista, OpCrearRutina, OpBorrarRutina, OpCrearDisparador, OpBorrarDisparador, OpCrearSecuencia, OpBorrarSecuencia:
		return nil
	}
	i := m.tabla(d.Esquema, d.Tabla)
	if i < 0 {
		return errSim(o, CodigoSimTablaInexistente, "tabla", d.Tabla)
	}
	t := &m.Tablas[i]
	switch o.Tipo {
	case OpBorrarTabla:
		for _, x := range m.Tablas {
			for _, f := range x.Foraneas {
				if f.RefEsquema == d.Esquema && f.RefTabla == d.Tabla && (x.Esquema != d.Esquema || x.Nombre != d.Tabla) {
					return errSim(o, CodigoSimTablaReferida, "tabla", d.Tabla, "desde", x.Nombre)
				}
			}
		}
		m.Tablas = slices.Delete(m.Tablas, i, i+1)
	case OpRenombrarTabla:
		if m.tabla(d.Esquema, d.Nuevo) >= 0 {
			return errSim(o, CodigoSimDestinoExiste, "tabla", d.Nuevo)
		}
		for x := range m.Tablas {
			for f := range m.Tablas[x].Foraneas {
				if fk := &m.Tablas[x].Foraneas[f]; fk.RefEsquema == d.Esquema && fk.RefTabla == d.Tabla {
					fk.RefTabla = d.Nuevo
				}
			}
		}
		t.Nombre = d.Nuevo
	case OpAnadirColumna:
		if indiceColumna(*t, d.Columna) >= 0 {
			return errSim(o, CodigoSimColumnaExiste, "tabla", d.Tabla, "columna", d.Columna)
		}
		t.Columnas = append(t.Columnas, ColumnaDef{Nombre: d.Columna, Tipo: d.TipoDespues, Nula: d.Nula, Predeterminado: d.Predeterminado})
	case OpBorrarColumna:
		c := indiceColumna(*t, d.Columna)
		if c < 0 {
			return errSim(o, CodigoSimColumnaInexistente, "tabla", d.Tabla, "columna", d.Columna)
		}
		if usaColumna(*t, d.Columna) {
			return errSim(o, CodigoSimColumnaEnUso, "tabla", d.Tabla, "columna", d.Columna)
		}
		t.Columnas = slices.Delete(t.Columnas, c, c+1)
	case OpRenombrarColumna, OpCambiarTipo, OpCambiarNulidad, OpCambiarPredeterm:
		c := indiceColumna(*t, d.Columna)
		if c < 0 {
			return errSim(o, CodigoSimColumnaInexistente, "tabla", d.Tabla, "columna", d.Columna)
		}
		switch o.Tipo {
		case OpRenombrarColumna:
			if indiceColumna(*t, d.Nuevo) >= 0 {
				return errSim(o, CodigoSimDestinoExiste, "columna", d.Nuevo)
			}
			t.Columnas[c].Nombre = d.Nuevo
			renombrarEn(t, d.Columna, d.Nuevo)
			for x := range m.Tablas {
				for f := range m.Tablas[x].Foraneas {
					if fk := &m.Tablas[x].Foraneas[f]; fk.RefEsquema == d.Esquema && fk.RefTabla == d.Tabla {
						for k := range fk.RefColumnas {
							if fk.RefColumnas[k] == d.Columna {
								fk.RefColumnas[k] = d.Nuevo
							}
						}
					}
				}
			}
		case OpCambiarTipo:
			t.Columnas[c].Tipo = d.TipoDespues
		case OpCambiarNulidad:
			t.Columnas[c].Nula = d.Nula
		default:
			t.Columnas[c].Predeterminado = d.Predeterminado
		}
	case OpCrearIndice, OpCrearUnica:
		if e := columnasExisten(o, *t, d.Columnas); e != nil {
			return e
		}
		t.Restricciones = append(t.Restricciones, RestriccionModelo{Nombre: d.Nombre, Columnas: slices.Clone(d.Columnas), Unica: o.Tipo == OpCrearUnica || d.Unico, Indice: o.Tipo == OpCrearIndice})
	case OpBorrarIndice, OpBorrarUnica:
		j := slices.IndexFunc(t.Restricciones, func(r RestriccionModelo) bool { return r.Nombre == d.Nombre })
		if j < 0 {
			return errSim(o, CodigoSimRestriccionInexistente, "tabla", d.Tabla, "nombre", d.Nombre)
		}
		t.Restricciones = slices.Delete(t.Restricciones, j, j+1)
	case OpCrearClavePrim:
		if e := columnasExisten(o, *t, d.Columnas); e != nil {
			return e
		}
		t.Clave = slices.Clone(d.Columnas)
	case OpBorrarClavePrim:
		t.Clave = nil
	case OpCrearForanea:
		if e := columnasExisten(o, *t, d.Columnas); e != nil {
			return e
		}
		j := m.tabla(d.RefEsquema, d.RefTabla)
		if j < 0 {
			return errSim(o, CodigoSimTablaInexistente, "tabla", d.RefTabla)
		}
		if e := columnasExisten(o, m.Tablas[j], d.RefColumnas); e != nil {
			return e
		}
		t.Foraneas = append(t.Foraneas, ForaneaModelo{Nombre: d.Nombre, Columnas: slices.Clone(d.Columnas), RefEsquema: d.RefEsquema, RefTabla: d.RefTabla, RefColumnas: slices.Clone(d.RefColumnas)})
	case OpBorrarForanea:
		j := slices.IndexFunc(t.Foraneas, func(f ForaneaModelo) bool { return f.Nombre == d.Nombre })
		if j < 0 {
			return errSim(o, CodigoSimRestriccionInexistente, "tabla", d.Tabla, "nombre", d.Nombre)
		}
		t.Foraneas = slices.Delete(t.Foraneas, j, j+1)
	}
	return nil
}

func renombrarEn(t *TablaModelo, de, a string) {
	cambiar := func(s []string) {
		for i := range s {
			if s[i] == de {
				s[i] = a
			}
		}
	}
	cambiar(t.Clave)
	for i := range t.Restricciones {
		cambiar(t.Restricciones[i].Columnas)
	}
	for i := range t.Foraneas {
		cambiar(t.Foraneas[i].Columnas)
	}
}

// ConfigHuella es la configuración de la migración que entra en la huella
// (RF-063l): destino, versión, operaciones incluidas, correspondencias y
// estrategia.
type ConfigHuella struct {
	// Objetivo es la estructura deseada (el modelo local): si cambia, la
	// simulación pierde vigencia aunque las operaciones guardadas no cambien.
	Objetivo         Modelo
	Motor            Motor
	Version          string
	Estrategia       Estrategia
	Modalidad        string
	Incluidas        []Operacion
	Correspondencias []string
}

// Huella resume la estructura del modelo y la configuración. Los cambios
// visuales no la alteran porque el Modelo no los contiene; el orden de las
// tablas, columnas de restricciones y operaciones tampoco cuenta como
// cambio, salvo el orden de las columnas de una tabla.
func Huella(m Modelo, c ConfigHuella) string {
	w := m.clonar()
	slices.SortFunc(w.Tablas, func(a, b TablaModelo) int { return strings.Compare(a.Esquema+"."+a.Nombre, b.Esquema+"."+b.Nombre) })
	for i := range w.Tablas {
		t := &w.Tablas[i]
		slices.SortFunc(t.Restricciones, func(a, b RestriccionModelo) int { return strings.Compare(a.Nombre, b.Nombre) })
		slices.SortFunc(t.Foraneas, func(a, b ForaneaModelo) int { return strings.Compare(a.Nombre, b.Nombre) })
	}
	type op struct {
		ID, Tipo string
		Detalle  Detalle
	}
	var ops []op
	for _, o := range c.Incluidas {
		ops = append(ops, op{o.ID, o.Tipo, o.Detalle})
	}
	slices.SortFunc(ops, func(a, b op) int { return strings.Compare(a.ID, b.ID) })
	corr := slices.Clone(c.Correspondencias)
	slices.Sort(corr)
	obj := c.Objetivo.clonar()
	slices.SortFunc(obj.Tablas, func(a, b TablaModelo) int { return strings.Compare(a.Esquema+"."+a.Nombre, b.Esquema+"."+b.Nombre) })
	b, _ := json.Marshal(struct {
		O          Modelo
		M          Modelo
		Motor      Motor
		Version    string
		Estrategia Estrategia
		Modalidad  string
		Ops        []op
		Corr       []string
	}{obj, w, c.Motor, c.Version, c.Estrategia, c.Modalidad, ops, corr})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Simulacion guardada en el proyecto: solo la última (RF-063i, RF-063k).
type Simulacion struct {
	Huella       string
	Resultado    ResultadoSim
	CompletadaEn time.Time
}

// Vigente indica si la simulación corresponde a la huella actual.
func (s Simulacion) Vigente(huellaActual string) bool {
	return s.Huella != "" && s.Huella == huellaActual
}

func exigeSimulacion(o Operacion) bool {
	return o.Destructiva || o.Riesgo == RiesgoAlto || o.Riesgo == RiesgoCritico || o.Riesgo == RiesgoIndeterminado || o.Riesgo == ""
}

// ExigirSimulacion aplica RF-063j, RF-063m y RF-127a antes de generar. Una
// operación destructiva o de riesgo alto, crítico o indeterminado exige una
// simulación vigente. Una simulación desactualizada bloquea incluso un
// riesgo bajo, salvo que se haya descartado expresamente; el descarte no
// exime a las operaciones que la exigen.
func ExigirSimulacion(incluidas []Operacion, sim *Simulacion, huellaActual string, descartada bool) error {
	exigida := slices.ContainsFunc(incluidas, exigeSimulacion)
	switch {
	case sim != nil && sim.Vigente(huellaActual):
		return nil
	case exigida && (sim == nil || descartada):
		return validation.Nuevo(CodigoSimulacionRequerida, nil)
	case sim != nil && !descartada:
		return validation.Nuevo(CodigoSimulacionObsoleta, nil)
	case exigida:
		return validation.Nuevo(CodigoSimulacionRequerida, nil)
	}
	return nil
}

// Modo de recálculo de la simulación (RF-063o).
type Modo string

// Modos y preferencias.
const (
	ModoAutomatico    Modo = "automatico"
	ModoManual        Modo = "manual"
	PreferenciaAuto        = "automatico"
	PreferenciaManual      = "manual"
)

// Tamano mide el modelo y la selección para decidir el modo (RF-063p).
type Tamano struct{ Tablas, Columnas, Relaciones, Operaciones, Profundidad int }

// Limites configurables del recálculo automático.
type Limites struct{ Tablas, Columnas, Relaciones, Operaciones, Profundidad int }

// LimitesPorDefecto son los de RF-063p. Los de operaciones y profundidad no
// los fija la especificación: son una decisión por delegación (D-EJ-05).
func LimitesPorDefecto() Limites {
	return Limites{Tablas: 1000, Columnas: 10000, Relaciones: 3000, Operaciones: 5000, Profundidad: 50}
}

// LimitesPara escala los límites de tamaño a un número máximo de tablas y
// conserva la proporción de RF-063p (10 columnas y 3 relaciones por tabla).
func LimitesPara(tablas int) Limites {
	l := LimitesPorDefecto()
	l.Tablas, l.Columnas, l.Relaciones = tablas, 10*tablas, 3*tablas
	return l
}

// Factores que determinan el modo de recálculo.
const (
	FactorPreferencia = "preferencia"
	FactorTablas      = "tablas"
	FactorColumnas    = "columnas"
	FactorRelaciones  = "relaciones"
	FactorOperaciones = "operaciones"
	FactorProfundidad = "profundidad"
)

// Decision es el modo de recálculo y el factor que lo hizo manual; vacío si
// es automático.
type Decision struct {
	Modo   Modo
	Factor string
}

// DecidirRecalculo aplica RF-063p. Igualar un límite no basta. La duración de
// una simulación anterior no interviene: nunca cambia el modo sin aceptación
// (RF-063q); para eso está OfrecerPasoAManual.
func DecidirRecalculo(t Tamano, l Limites, preferencia string) Decision {
	for _, x := range []struct {
		supera bool
		factor string
	}{
		{preferencia == PreferenciaManual, FactorPreferencia},
		{t.Tablas > l.Tablas, FactorTablas},
		{t.Columnas > l.Columnas, FactorColumnas},
		{t.Relaciones > l.Relaciones, FactorRelaciones},
		{t.Operaciones > l.Operaciones, FactorOperaciones},
		{t.Profundidad > l.Profundidad, FactorProfundidad},
	} {
		if x.supera {
			return Decision{ModoManual, x.factor}
		}
	}
	return Decision{Modo: ModoAutomatico}
}

// OfrecerPasoAManual indica si la interfaz debe ofrecer pasar al modo manual
// porque la simulación anterior superó el umbral (RF-063q). Es solo una oferta:
// el recálculo sigue siendo automático hasta que la persona acepte. No se
// repite si ya eligió expresamente el modo automático, y no tiene sentido si
// el modo ya es manual.
func OfrecerPasoAManual(d Decision, preferencia string, previa time.Duration, umbral int) bool {
	return d.Modo == ModoAutomatico && preferencia != PreferenciaAuto && SuperaUmbral(previa, umbral)
}

// UmbralPorDefecto es el umbral de tiempo en segundos (RF-063q).
const UmbralPorDefecto = 10

// UmbralValido indica si el umbral es uno de los elegibles.
func UmbralValido(segundos int) bool { return slices.Contains([]int{3, 5, 10, 15, 30, 60}, segundos) }

// SuperaUmbral indica si un recálculo ha excedido el umbral; igualarlo no basta.
func SuperaUmbral(transcurrido time.Duration, segundos int) bool {
	return transcurrido > time.Duration(segundos)*time.Second
}

// Profundidad es la profundidad máxima del árbol de dependencias.
func Profundidad(ops []Operacion) int {
	por := make(map[string]Operacion, len(ops))
	for _, o := range ops {
		por[o.ID] = o
	}
	memo := map[string]int{}
	var prof func(id string, visitando map[string]bool) int
	prof = func(id string, visitando map[string]bool) int {
		if v, ok := memo[id]; ok {
			return v
		}
		if visitando[id] {
			return 0
		}
		visitando[id] = true
		m := 0
		for _, d := range por[id].Dependencias {
			if _, ok := por[d.Operacion]; ok {
				m = max(m, prof(d.Operacion, visitando))
			}
		}
		delete(visitando, id)
		memo[id] = m + 1
		return m + 1
	}
	r := 0
	for _, o := range ops {
		r = max(r, prof(o.ID, map[string]bool{}))
	}
	return r
}
