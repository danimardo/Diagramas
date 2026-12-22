package sequence

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// EstadoClasificacion de una construcción en una dirección (RF-108).
type EstadoClasificacion string

// Estados de clasificación.
const (
	Conservada    EstadoClasificacion = "conservada"
	Degradada     EstadoClasificacion = "degradada"
	Perdida       EstadoClasificacion = "perdida"
	SinClasificar EstadoClasificacion = "sin-clasificar"
)

// Construcciones de la tabla de RF-108, más título y comentarios.
const (
	ConsParticipantes = "participantes"
	ConsMensajes      = "mensajes"
	ConsActivaciones  = "activaciones"
	ConsNotas         = "notas"
	ConsFragmentos    = "fragmentos"
	ConsNumeracion    = "numeracion"
	ConsCajas         = "cajas"
	ConsTipos         = "tipos-participante"
	ConsGrupoRef      = "group-ref"
	ConsDivisores     = "divisores-retardos"
	ConsEstilos       = "estilos"
	ConsTitulo        = "titulo"
	ConsComentarios   = "comentarios"
)

// Construcciones en el orden de la tabla.
func Construcciones() []string {
	return []string{ConsParticipantes, ConsMensajes, ConsActivaciones, ConsNotas, ConsFragmentos, ConsNumeracion,
		ConsCajas, ConsTipos, ConsGrupoRef, ConsDivisores, ConsEstilos, ConsTitulo, ConsComentarios}
}

// Efectos de conversión: códigos estables que la interfaz y la CLI traducen.
const (
	EfectoTituloPerdido      = "SEQ-CNV-TITULO-PERDIDO"
	EfectoNumeracionPerdida  = "SEQ-CNV-NUMERACION-PERDIDA"
	EfectoCajaPerdida        = "SEQ-CNV-CAJA-PERDIDA"
	EfectoEstiloPerdido      = "SEQ-CNV-ESTILO-PERDIDO"
	EfectoTipoAParticipante  = "SEQ-CNV-TIPO-A-PARTICIPANTE"
	EfectoPuntaCambiada      = "SEQ-CNV-PUNTA-CAMBIADA"
	EfectoNotaRecortada      = "SEQ-CNV-NOTA-RECORTADA"
	EfectoRamaPerdida        = "SEQ-CNV-RAMA-PERDIDA"
	EfectoGrupoSinMarco      = "SEQ-CNV-GRUPO-SIN-MARCO"
	EfectoRefANota           = "SEQ-CNV-REF-A-NOTA"
	EfectoDivisorPerdido     = "SEQ-CNV-DIVISOR-PERDIDO"
	EfectoRetardoPerdido     = "SEQ-CNV-RETARDO-PERDIDO"
	EfectoResaltadoSinFondo  = "SEQ-CNV-RESALTADO-SIN-FONDO"
	EfectoActivacionSeparada = "SEQ-CNV-ACTIVACION-SEPARADA"
)

// Aviso de conversión (AvisoConversion de data-model.md).
type Aviso struct {
	Construccion string
	LineaOrigen  int
	Estado       EstadoClasificacion
	Efecto       string
}

// Emisor reúne lo común de los tres emisores: líneas con sangría, avisos y
// nombres válidos en el destino.
type Emisor struct {
	Destino Sintaxis
	S       *Secuencia
	b       strings.Builder
	Avisos  []Aviso
	nombres map[string]string
	valido  func(rune) bool
}

// NuevoEmisor prepara la emisión de s en destino. valido indica qué runas
// admite un nombre de participante en el destino; las demás pasan a «_».
func NuevoEmisor(s *Secuencia, destino Sintaxis, valido func(rune) bool) *Emisor {
	e := &Emisor{Destino: destino, S: s, nombres: map[string]string{}, valido: valido}
	usados := map[string]bool{}
	for _, p := range s.Participantes {
		n := strings.Map(func(r rune) rune {
			if valido(r) {
				return r
			}
			return '_'
		}, strings.TrimSpace(p.Alias))
		if n == "" {
			n = "_"
		}
		base := n
		for i := 2; usados[n]; i++ {
			n = fmt.Sprintf("%s_%d", base, i)
		}
		usados[n] = true
		e.nombres[p.Alias] = n
	}
	return e
}

// MismaSintaxis indica si se emite en la sintaxis de origen: solo entonces
// se conservan los colores en línea.
func (e *Emisor) MismaSintaxis() bool { return e.S.Sintaxis == e.Destino }

// Nombre devuelve el nombre emitido de un participante.
func (e *Emisor) Nombre(alias string) string {
	if n, ok := e.nombres[alias]; ok {
		return n
	}
	return alias
}

// Etiqueta devuelve la etiqueta que hay que declarar: la visible si difiere
// del nombre emitido.
func (e *Emisor) Etiqueta(p *Participante) string {
	if t := p.Texto(); t != e.Nombre(p.Alias) {
		return t
	}
	return ""
}

// Linea escribe una línea con sangría de dos espacios por nivel.
func (e *Emisor) Linea(nivel int, formato string, args ...any) {
	e.b.WriteString(strings.Repeat("  ", nivel))
	e.b.WriteString(strings.TrimRight(fmt.Sprintf(formato, args...), " \t"))
	e.b.WriteByte('\n')
}

// Avisar registra una degradación o pérdida.
func (e *Emisor) Avisar(construccion string, p Pos, estado EstadoClasificacion, efecto string) {
	e.Avisos = append(e.Avisos, Aviso{Construccion: construccion, LineaOrigen: p.Linea, Estado: estado, Efecto: efecto})
}

// Texto devuelve el documento emitido.
func (e *Emisor) Texto() string { return e.b.String() }

// AvisarComunes registra estilos y colores que nunca se trasladan a otra
// sintaxis.
func (e *Emisor) AvisarComunes() {
	for _, x := range e.S.Estilos {
		e.Avisar(ConsEstilos, x.Pos, Perdida, EfectoEstiloPerdido)
	}
	if e.MismaSintaxis() {
		return
	}
	for _, p := range e.S.Participantes {
		if p.Color != "" {
			e.Avisar(ConsEstilos, p.Pos, Perdida, EfectoEstiloPerdido)
		}
	}
	for _, c := range e.S.Cajas {
		if c.Color != "" {
			e.Avisar(ConsEstilos, c.Pos, Perdida, EfectoEstiloPerdido)
		}
	}
	for _, m := range e.S.Mensajes() {
		if m.Color != "" {
			e.Avisar(ConsEstilos, m.Pos, Perdida, EfectoEstiloPerdido)
		}
	}
}

// CajaContigua indica si los participantes de la caja son consecutivos en
// el orden de declaración, condición para emitirla sin reordenar.
func (e *Emisor) CajaContigua(c *Caja) bool {
	if len(c.Participantes) == 0 {
		return false
	}
	ini := -1
	for i, p := range e.S.Participantes {
		if p.Alias == c.Participantes[0] {
			ini = i
		}
	}
	if ini < 0 || ini+len(c.Participantes) > len(e.S.Participantes) {
		return false
	}
	for j, a := range c.Participantes {
		if e.S.Participantes[ini+j].Alias != a {
			return false
		}
	}
	return true
}

// CajaDe devuelve la caja contigua que empieza en p, o nil.
func (e *Emisor) CajaDe(p *Participante) *Caja {
	for _, c := range e.S.Cajas {
		if len(c.Participantes) > 0 && c.Participantes[0] == p.Alias && e.CajaContigua(c) {
			return c
		}
	}
	return nil
}

// AvisarCajasNoContiguas marca las cajas que no se pueden emitir.
func (e *Emisor) AvisarCajasNoContiguas() {
	for _, c := range e.S.Cajas {
		if !e.CajaContigua(c) {
			e.Avisar(ConsCajas, c.Pos, Perdida, EfectoCajaPerdida)
		}
	}
}

// NombreSimple admite letras, dígitos, «_» y «.».
func NombreSimple(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.'
}

// Firma resume cada construcción para comparar origen y destino (CA-108).
// Usa etiquetas visibles, no alias, porque el emisor puede sanear alias.
func Firma(s *Secuencia) map[string]string {
	et := func(alias string) string {
		if p := s.Participante(alias); p != nil {
			return p.Texto()
		}
		return alias
	}
	ets := func(as []string) string {
		var out []string
		for _, a := range as {
			out = append(out, et(a))
		}
		return strings.Join(out, ",")
	}
	f := map[string][]string{}
	add := func(k, v string) { f[k] = append(f[k], v) }
	for _, p := range s.Participantes {
		add(ConsParticipantes, p.Texto())
		add(ConsTipos, string(p.Tipo))
		if p.Color != "" {
			add(ConsEstilos, "color")
		}
	}
	for _, c := range s.Cajas {
		add(ConsCajas, c.Etiqueta+":"+ets(c.Participantes))
		if c.Color != "" {
			add(ConsEstilos, "color")
		}
	}
	for range s.Estilos {
		add(ConsEstilos, "estilo")
	}
	if s.Numeracion {
		add(ConsNumeracion, "si")
	}
	if s.Titulo != "" {
		add(ConsTitulo, s.Titulo)
	}
	for _, a := range s.Activaciones() {
		add(ConsActivaciones, fmt.Sprintf("%s:%d:%d", et(a.Participante), a.Inicio, a.Fin))
	}
	var frag func(pasos []Paso)
	frag = func(pasos []Paso) {
		for _, x := range pasos {
			switch v := x.(type) {
			case *Mensaje:
				add(ConsMensajes, fmt.Sprintf("%s>%s:%s:%s:%s", et(v.Origen), et(v.Destino), v.Texto, v.Trazo, v.Punta))
				if v.Color != "" {
					add(ConsEstilos, "color")
				}
			case *Nota:
				add(ConsNotas, fmt.Sprintf("%s:%s:%s", v.Posicion, ets(v.Participantes), v.Texto))
			case *Divisor:
				add(ConsDivisores, "divisor:"+v.Texto)
			case *Retardo:
				add(ConsDivisores, "retardo:"+v.Texto)
			case *Comentario:
				add(ConsComentarios, v.Texto)
			case *Fragmento:
				switch v.Tipo {
				case FragmentoGroup, FragmentoRef:
					add(ConsGrupoRef, fmt.Sprintf("%s:%s:%s", v.Tipo, v.Condicion, ets(v.Participantes)))
				case FragmentoResaltado:
					add(ConsEstilos, "resaltado")
				default:
					add(ConsFragmentos, fmt.Sprintf("%s(%s)", v.Tipo, v.Condicion))
				}
				frag(v.Pasos)
				for _, r := range v.Ramas {
					if v.Tipo.Valido() && v.Tipo != FragmentoGroup && v.Tipo != FragmentoRef && v.Tipo != FragmentoResaltado {
						add(ConsFragmentos, "rama("+r.Condicion+")")
					} else {
						add(ConsGrupoRef, "rama("+r.Condicion+")")
					}
					frag(r.Pasos)
				}
				if v.Tipo != FragmentoGroup && v.Tipo != FragmentoRef && v.Tipo != FragmentoResaltado {
					add(ConsFragmentos, "fin")
				}
			}
		}
	}
	frag(s.Pasos)
	out := map[string]string{}
	for k, v := range f {
		if k == ConsEstilos {
			slices.Sort(v)
		}
		out[k] = strings.Join(v, "\n")
	}
	return out
}

// PosDe devuelve la posición apuntada o la posición cero.
func PosDe(p *Pos) Pos {
	if p == nil {
		return Pos{}
	}
	return *p
}
