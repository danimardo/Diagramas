package migrations

import (
	"slices"
	"strings"
)

// Estrategia transaccional (RF-063b).
type Estrategia string

// Estrategias.
const (
	EstrategiaGlobal  Estrategia = "global"
	EstrategiaBloques Estrategia = "bloques"
	EstrategiaNinguna Estrategia = "ninguna"
)

// Motivos de la recomendación (códigos estables; la interfaz los traduce).
const (
	MotivoSinOperaciones          = "sin-operaciones"
	MotivoTodasTransaccionales    = "todas-transaccionales"
	MotivoMotorSinDDL             = "motor-sin-ddl-transaccional"
	MotivoBloquesPorIncompatibles = "bloques-por-incompatibles"
	MotivoCapacidadNoVerificada   = "capacidad-no-verificada"
)

// Avisos de ValidarEstrategia.
const (
	AvisoOperacionIncompatible = "operacion-incompatible-con-transaccion"
	AvisoCapacidadIncierta     = "capacidad-incierta"
)

// palabrasOperacion enlaza el tipo de operación con el texto de la columna
// «operación» de transaccional.csv. La primera fila del motor y la versión
// que contenga alguna palabra es la que vale.
var palabrasOperacion = map[string][]string{
	OpCrearTabla:       {"CREATE TABLE", "CREATE/DROP TABLE", "CREATE/ALTER/DROP TABLE", "ALTER, CREATE y DROP"},
	OpBorrarTabla:      {"DROP TABLE", "CREATE/ALTER/DROP TABLE", "ALTER, CREATE y DROP"},
	OpCrearIndice:      {"CREATE INDEX (sin", "CREATE/ALTER/DROP TABLE, índices", "ALTER, CREATE y DROP"},
	OpBorrarIndice:     {"DROP INDEX (sin", "CREATE/ALTER/DROP TABLE, índices", "CREATE/DROP TABLE", "ALTER, CREATE y DROP"},
	OpCrearVista:       {"vistas", "demás DDL", "ALTER, CREATE y DROP"},
	OpBorrarVista:      {"vistas", "demás DDL", "ALTER, CREATE y DROP"},
	OpCrearRutina:      {"rutinas", "procedimientos", "demás DDL", "ALTER, CREATE y DROP"},
	OpBorrarRutina:     {"rutinas", "procedimientos", "demás DDL", "ALTER, CREATE y DROP"},
	OpCrearDisparador:  {"desencadenantes", "demás DDL", "ALTER, CREATE y DROP"},
	OpBorrarDisparador: {"desencadenantes", "demás DDL", "ALTER, CREATE y DROP"},
	OpCrearSecuencia:   {"secuencias", "demás DDL", "ALTER, CREATE y DROP"},
	OpBorrarSecuencia:  {"secuencias", "demás DDL", "ALTER, CREATE y DROP"},
}

var palabrasAlterar = []string{"ALTER TABLE", "CREATE/ALTER/DROP TABLE", "ALTER, CREATE y DROP"}

// CapacidadOp es la capacidad de un tipo de operación en un motor y versión.
// Capacidad vacía indica que la tabla no la cubre.
type CapacidadOp struct {
	Capacidad  Capacidad
	Verificada bool
	Nota       string
}

// CapacidadOperacion busca la capacidad transaccional de un tipo de
// operación. Sin fila para el motor y la versión devuelve el valor vacío.
func (t *Tablas) CapacidadOperacion(motor Motor, version, tipo string) CapacidadOp {
	palabras, ok := palabrasOperacion[tipo]
	if !ok {
		palabras = palabrasAlterar
	}
	for _, f := range t.Transaccional {
		if f.Motor != motor || !versionCoincide(f.Versiones, version) {
			continue
		}
		for _, p := range palabras {
			if strings.Contains(f.Operacion, p) {
				return CapacidadOp{Capacidad: f.Capacidad, Verificada: f.Verificada, Nota: f.Nota}
			}
		}
	}
	return CapacidadOp{}
}

// Recomendacion de estrategia transaccional con su motivo (RF-063d).
type Recomendacion struct {
	Estrategia Estrategia
	Motivo     string
	// Compatibles son las operaciones con DDL transaccional verificado;
	// Incompatibles, las que la tabla declara que no lo admiten; Inciertas,
	// las demás (parcial, sin verificar o sin fila): no se asume transacción.
	Compatibles   []string
	Incompatibles []string
	Inciertas     []string
}

// Recomendar propone la estrategia según la capacidad del motor y la
// versión de destino y las operaciones incluidas. Una capacidad «sin
// verificar» no se asume transaccional.
func (t *Tablas) Recomendar(motor Motor, version string, ops []Operacion) Recomendacion {
	var r Recomendacion
	for _, o := range ops {
		c := t.CapacidadOperacion(motor, version, o.Tipo)
		switch {
		case c.Capacidad == CapSi && c.Verificada:
			r.Compatibles = append(r.Compatibles, o.ID)
		case c.Capacidad == CapNo:
			r.Incompatibles = append(r.Incompatibles, o.ID)
		default:
			r.Inciertas = append(r.Inciertas, o.ID)
		}
	}
	switch {
	case len(ops) == 0:
		r.Estrategia, r.Motivo = EstrategiaNinguna, MotivoSinOperaciones
	case len(r.Incompatibles) == 0 && len(r.Inciertas) == 0:
		r.Estrategia, r.Motivo = EstrategiaGlobal, MotivoTodasTransaccionales
	case len(r.Compatibles) > 0:
		r.Estrategia, r.Motivo = EstrategiaBloques, MotivoBloquesPorIncompatibles
		if len(r.Incompatibles) == 0 {
			r.Motivo = MotivoCapacidadNoVerificada
		}
	case len(r.Inciertas) > 0:
		r.Estrategia, r.Motivo = EstrategiaNinguna, MotivoCapacidadNoVerificada
	default:
		r.Estrategia, r.Motivo = EstrategiaNinguna, MotivoMotorSinDDL
	}
	return r
}

// Aviso de una estrategia elegida frente a la recomendación.
type Aviso struct {
	Codigo      string
	Operaciones []string
}

// ValidarEstrategia señala qué operaciones impiden la estrategia elegida
// (RF-063c). No cambia la elección: la persona decide.
func ValidarEstrategia(r Recomendacion, elegida Estrategia) []Aviso {
	if elegida == EstrategiaNinguna {
		return nil
	}
	var av []Aviso
	if len(r.Incompatibles) > 0 && elegida == EstrategiaGlobal {
		av = append(av, Aviso{AvisoOperacionIncompatible, slices.Clone(r.Incompatibles)})
	}
	if len(r.Inciertas) > 0 {
		av = append(av, Aviso{AvisoCapacidadIncierta, slices.Clone(r.Inciertas)})
	}
	return av
}
