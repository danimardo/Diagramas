// Package sequence es el modelo común de secuencia de 007 (data-model.md):
// participantes, pasos en el orden de la fuente, cajas y numeración, más la
// escena calculada en Go y la matriz de edición. Los analizadores y emisores
// de Diagrams, Mermaid y PlantUML viven en subpaquetes y producen este modelo.
// No depende de Wails ni de ningún motor externo.
package sequence

import (
	"strings"

	"diagramas/internal/diagrams"
)

// Sintaxis de una fuente de secuencia.
type Sintaxis string

// Sintaxis admitidas (DEC-021).
const (
	SintaxisDiagrams Sintaxis = "diagrams"
	SintaxisMermaid  Sintaxis = "mermaid"
	SintaxisPlantUML Sintaxis = "plantuml"
)

// Todas devuelve las tres sintaxis en orden fijo.
func Todas() []Sintaxis { return []Sintaxis{SintaxisDiagrams, SintaxisMermaid, SintaxisPlantUML} }

// Valida indica si s es una de las tres sintaxis.
func (s Sintaxis) Valida() bool {
	return s == SintaxisDiagrams || s == SintaxisMermaid || s == SintaxisPlantUML
}

// Pos sitúa una construcción en la fuente: rango UTF-16 y línea (desde 1).
type Pos struct {
	Rango diagrams.Rango
	Linea int
}

// TipoParticipante es la forma de un participante.
type TipoParticipante string

// Tipos de participante (unión de las tres sintaxis).
const (
	ParticipanteNormal      TipoParticipante = "participante"
	ParticipanteActor       TipoParticipante = "actor"
	ParticipanteBaseDeDatos TipoParticipante = "base-de-datos"
	ParticipanteCola        TipoParticipante = "cola"
	ParticipanteEntidad     TipoParticipante = "entidad"
	ParticipanteLimite      TipoParticipante = "limite"
	ParticipanteControl     TipoParticipante = "control"
	ParticipanteColecciones TipoParticipante = "colecciones"
)

// Participante de la secuencia. Alias es su identidad en la fuente.
type Participante struct {
	Alias    string
	Etiqueta string // vacía si coincide con el alias
	Tipo     TipoParticipante
	Orden    int
	// Explicito indica que hay una declaración; si no, lo creó su primer uso.
	Explicito bool
	Color     string // color en línea de la fuente, si lo hay
	Pos
}

var escapeID = strings.NewReplacer("%", "%25", " ", "%20", "\t", "%09", "\r", "%0D", "\n", "%0A")

func parteID(s string) string { return escapeID.Replace(s) }

// ID es el identificador estable de la escena: participante:<alias>.
func (p *Participante) ID() diagrams.ID { return diagrams.NuevoID("participante", parteID(p.Alias)) }

// Texto devuelve la etiqueta visible.
func (p *Participante) Texto() string {
	if p.Etiqueta != "" {
		return p.Etiqueta
	}
	return p.Alias
}

// TipoMensaje es la clase semántica de un mensaje.
type TipoMensaje string

// Tipos de mensaje.
const (
	MensajeSincrono  TipoMensaje = "sincrono"
	MensajeAsincrono TipoMensaje = "asincrono"
	MensajeRespuesta TipoMensaje = "respuesta"
)

// Trazo de la línea de un mensaje.
type Trazo string

// Trazos.
const (
	TrazoContinuo    Trazo = "continuo"
	TrazoDiscontinuo Trazo = "discontinuo"
)

// Punta de un mensaje.
type Punta string

// Puntas.
const (
	PuntaLlena   Punta = "llena"
	PuntaAbierta Punta = "abierta"
	PuntaCruz    Punta = "cruz"
	PuntaNinguna Punta = "ninguna"
	PuntaDoble   Punta = "doble"
)

// TipoDe deduce el tipo semántico de un trazo y una punta: el trazo
// discontinuo es respuesta; la punta abierta, asíncrono; el resto, síncrono.
func TipoDe(t Trazo, p Punta) TipoMensaje {
	switch {
	case t == TrazoDiscontinuo:
		return MensajeRespuesta
	case p == PuntaAbierta:
		return MensajeAsincrono
	}
	return MensajeSincrono
}

// Paso es una construcción ordenada de la secuencia.
type Paso interface {
	Lugar() Pos
}

// Lugar devuelve la posición en la fuente.
func (p Pos) Lugar() Pos { return p }

// Mensaje entre dos participantes (o a sí mismo).
type Mensaje struct {
	Origen, Destino string
	Tipo            TipoMensaje
	Trazo           Trazo
	Punta           Punta
	Texto           string
	Activa          bool // activa el destino tras el mensaje
	Desactiva       bool // desactiva el origen tras el mensaje
	Color           string
	Pos
}

// Orden es un activate o deactivate explícito.
type Orden struct {
	Participante string
	Activar      bool
	Pos
}

// PosicionNota respecto a sus participantes.
type PosicionNota string

// Posiciones de nota.
const (
	NotaSobre     PosicionNota = "sobre"
	NotaIzquierda PosicionNota = "izquierda"
	NotaDerecha   PosicionNota = "derecha"
)

// Nota asociada a uno o varios participantes. Sin participantes abarca a
// todos (Diagrams v0.0.4).
type Nota struct {
	Participantes []string
	Posicion      PosicionNota
	Texto         string // saltos de línea como \n reales
	Pos
}

// TipoFragmento de un bloque combinado.
type TipoFragmento string

// Tipos de fragmento. FragmentoElse nombra las ramas (else, and, option).
const (
	FragmentoAlt      TipoFragmento = "alt"
	FragmentoElse     TipoFragmento = "else"
	FragmentoLoop     TipoFragmento = "loop"
	FragmentoOpt      TipoFragmento = "opt"
	FragmentoPar      TipoFragmento = "par"
	FragmentoBreak    TipoFragmento = "break"
	FragmentoCritical TipoFragmento = "critical"
	FragmentoGroup    TipoFragmento = "group"
	FragmentoRef      TipoFragmento = "ref"
	// FragmentoResaltado es el rect de Mermaid: un fondo de color, no un
	// operador de interacción.
	FragmentoResaltado TipoFragmento = "resaltado"
)

// Valido indica si t es un tipo de fragmento con cuerpo.
func (t TipoFragmento) Valido() bool {
	switch t {
	case FragmentoAlt, FragmentoLoop, FragmentoOpt, FragmentoPar, FragmentoBreak, FragmentoCritical, FragmentoGroup, FragmentoRef, FragmentoResaltado:
		return true
	}
	return false
}

// Rama de un fragmento tras else (alt, par, critical…).
type Rama struct {
	Condicion string
	Pasos     []Paso
	Pos
}

// Fragmento combinado. Un ref no tiene pasos y sí participantes.
type Fragmento struct {
	Tipo          TipoFragmento
	Condicion     string
	Pasos         []Paso
	Ramas         []*Rama
	Participantes []string // solo ref
	Color         string   // solo resaltado
	Pos
}

// Divisor de PlantUML (== texto ==).
type Divisor struct {
	Texto string
	Pos
}

// Retardo de PlantUML (... o ...texto...).
type Retardo struct {
	Texto string
	Pos
}

// Comentario de línea.
type Comentario struct {
	Texto string
	Pos
}

// Caja que agrupa participantes.
type Caja struct {
	Etiqueta      string
	Participantes []string
	Color         string
	Pos
}

// Estilo es una construcción de estilo o configuración sin representación en
// el modelo (skinparam, colores en línea…). Se conserva para informar.
type Estilo struct {
	Clave string
	Pos
}

// Secuencia es el modelo completo de una fuente.
type Secuencia struct {
	Sintaxis      Sintaxis
	Titulo        string
	TituloPos     *Pos
	Participantes []*Participante
	Pasos         []Paso
	Cajas         []*Caja
	Numeracion    bool
	NumeracionPos *Pos
	Estilos       []Estilo
	Rango         diagrams.Rango
}

// Participante busca un participante por alias.
func (s *Secuencia) Participante(alias string) *Participante {
	for _, p := range s.Participantes {
		if p.Alias == alias {
			return p
		}
	}
	return nil
}

// Asegurar devuelve el participante con ese alias y lo crea si no existe,
// al final del orden.
func (s *Secuencia) Asegurar(alias string, pos Pos) *Participante {
	if p := s.Participante(alias); p != nil {
		return p
	}
	p := &Participante{Alias: alias, Tipo: ParticipanteNormal, Orden: len(s.Participantes), Pos: pos}
	s.Participantes = append(s.Participantes, p)
	return p
}

// Recorrer visita los pasos en orden de fuente, entrando en fragmentos y
// ramas. Si f devuelve false, no entra en el paso.
func Recorrer(pasos []Paso, f func(Paso) bool) {
	for _, x := range pasos {
		if !f(x) {
			continue
		}
		if fr, ok := x.(*Fragmento); ok {
			Recorrer(fr.Pasos, f)
			for _, r := range fr.Ramas {
				Recorrer(r.Pasos, f)
			}
		}
	}
}

// Mensajes devuelve los mensajes en orden de fuente.
func (s *Secuencia) Mensajes() []*Mensaje {
	var out []*Mensaje
	Recorrer(s.Pasos, func(x Paso) bool {
		if m, ok := x.(*Mensaje); ok {
			out = append(out, m)
		}
		return true
	})
	return out
}

// Activacion de un participante entre dos mensajes. Inicio y Fin son el
// índice del último mensaje anterior o igual al evento (-1 si no hay
// ninguno); Fin es -1 si queda abierta al final.
type Activacion struct {
	Participante string
	Inicio, Fin  int
}

// Activaciones reconstruye las activaciones desde los mensajes (+/-) y las
// órdenes explícitas, en orden de cierre; las abiertas van al final. Una
// desactivación sin activación se ignora.
func (s *Secuencia) Activaciones() []Activacion {
	pilas := map[string][]int{}
	var orden []string
	push := func(p string, i int) {
		if _, ok := pilas[p]; !ok {
			orden = append(orden, p)
		}
		pilas[p] = append(pilas[p], i)
	}
	var out []Activacion
	pop := func(p string, i int) {
		pila := pilas[p]
		if len(pila) == 0 {
			return
		}
		out = append(out, Activacion{Participante: p, Inicio: pila[len(pila)-1], Fin: i})
		pilas[p] = pila[:len(pila)-1]
	}
	m := -1
	Recorrer(s.Pasos, func(x Paso) bool {
		switch v := x.(type) {
		case *Mensaje:
			m++
			if v.Activa {
				push(v.Destino, m)
			}
			if v.Desactiva {
				pop(v.Origen, m)
			}
		case *Orden:
			if v.Activar {
				push(v.Participante, m)
			} else {
				pop(v.Participante, m)
			}
		}
		return true
	})
	for _, p := range orden {
		for _, ini := range pilas[p] {
			out = append(out, Activacion{Participante: p, Inicio: ini, Fin: -1})
		}
	}
	return out
}
