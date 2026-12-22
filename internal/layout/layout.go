// Package layout calcula la distribución del lienzo (005 T007, RF-107).
//
// Distingue tres modos. El manual es de la persona y no pasa por aquí. La
// automática recoloca el alcance sin tener en cuenta la disposición anterior.
// La inteligente reduce cruces, respeta los elementos fijados y minimiza el
// desplazamiento respecto a la disposición anterior.
//
// El cálculo geométrico (dagre para grafos pequeños y elkjs para el resto)
// corre en el anfitrión JavaScript de 003 (D-005-1), de modo que el escritorio
// y la CLI obtienen las mismas posiciones. Este paquete valida la solicitud,
// elige el algoritmo, alinea el resultado con la disposición anterior, aparta
// los solapes, mide y fija lo que no debe moverse. Es lógica pura: no importa
// Wails ni el anfitrión (recibe un Ejecutor).
package layout

import (
	"context"
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// Paquete y función del anfitrión JS que calculan la disposición.
const (
	Paquete = "distribucion"
	Funcion = "distribuir"
)

// MaxTablas es el tope de elementos que se distribuyen a la vez (RF-107a,
// D-003-1): el cálculo con 1.000 tablas tarda de 3,2 a 4,6 s y usa de 370 a
// 490 MB en Node. Por encima se aplica el modo de rendimiento de 017.
const MaxTablas = 200

// umbralDagre es el número de elementos hasta el que se usa dagre; por encima,
// elkjs, que escala mejor.
const umbralDagre = 40

// Códigos de error.
const (
	CodigoTopeSuperado      = diagrams.CodigoTopeSuperado
	CodigoMotorFallo        = diagrams.CodigoMotorFallo
	CodigoSolicitudNoValida = "DIS-SOLICITUD-NO-VALIDA"
)

const (
	margenSolape    = 16.0
	maxSalidaJS     = 8 << 20
	maxPasadasHueco = 200
)

// Modo de distribución.
type Modo string

// Modos que calcula este paquete.
const (
	Automatica  Modo = "automatica"
	Inteligente Modo = "inteligente"
)

// Alcance de la distribución.
type Alcance string

// Alcances.
const (
	Todo      Alcance = "todo"
	Seleccion Alcance = "seleccion"
)

// Punto es una esquina superior izquierda en unidades de la escena.
type Punto struct{ X, Y float64 }

// Posiciones son las nuevas esquinas por identificador de elemento.
type Posiciones map[string]Punto

// Nodo es un elemento con su posición actual y su tamaño.
type Nodo struct {
	ID                string
	X, Y, Ancho, Alto float64
}

// Arista une dos nodos.
type Arista struct{ Origen, Destino string }

// Escena es lo que se distribuye: la disposición de partida.
type Escena struct {
	Nodos   []Nodo
	Aristas []Arista
}

// SolicitudDistribucion (data-model.md). Fijados nunca se mueven.
type SolicitudDistribucion struct {
	Modo      Modo
	Alcance   Alcance
	Seleccion []string
	Fijados   []string
}

// Resultado de una distribución. Posiciones lleva los elementos del alcance
// que no están fijados, también los que se quedan donde estaban.
type Resultado struct {
	Posiciones          Posiciones
	DesplazamientoMedio float64
	Cruces              int
	CrucesAntes         int
}

// Distribuidor es el contrato interno de contracts/servicios.md.
type Distribuidor interface {
	Distribuir(ctx context.Context, e Escena, s SolicitudDistribucion) (Resultado, error)
}

// Ejecutor es lo que el motor necesita del anfitrión JS; lo cumple
// *js.Anfitrion.
type Ejecutor interface {
	Ejecutar(ctx context.Context, paquete, funcion string, entrada []byte) ([]byte, error)
}

// Motor implementa Distribuidor sobre un Ejecutor.
type Motor struct{ ej Ejecutor }

// Nuevo crea el motor. El paquete JS debe estar registrado en el ejecutor.
func Nuevo(ej Ejecutor) *Motor { return &Motor{ej: ej} }

var _ Distribuidor = (*Motor)(nil)

func solicitudNoValida(campo string) error {
	return validation.Nuevo(CodigoSolicitudNoValida, map[string]string{"campo": campo})
}

func motorFallo(motivo string) error {
	return validation.Nuevo(CodigoMotorFallo, map[string]string{"motivo": motivo})
}

type entradaJS struct {
	Algoritmo       string     `json:"algoritmo"`
	Direccion       string     `json:"direccion"`
	SeparacionNodos int        `json:"separacionNodos"`
	SeparacionCapas int        `json:"separacionCapas"`
	Nodos           []nodoJS   `json:"nodos"`
	Aristas         []aristaJS `json:"aristas"`
}

type nodoJS struct {
	ID    string  `json:"id"`
	Ancho float64 `json:"ancho"`
	Alto  float64 `json:"alto"`
}

type aristaJS struct {
	Origen  string `json:"origen"`
	Destino string `json:"destino"`
}

type salidaJS struct {
	Posiciones map[string]struct {
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
	} `json:"posiciones"`
}

// Distribuir calcula las posiciones nuevas. No modifica la escena.
func (m *Motor) Distribuir(ctx context.Context, e Escena, s SolicitudDistribucion) (Resultado, error) {
	indice, err := validar(e, s)
	if err != nil {
		return Resultado{}, err
	}
	ambito := ambitoDe(e, s, indice)
	if len(ambito) > MaxTablas {
		return Resultado{}, validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "distribucion", "maximo": strconv.Itoa(MaxTablas)})
	}
	fijos := map[string]bool{}
	for _, id := range s.Fijados {
		fijos[id] = true
	}
	antes, _ := Medir(e, nil)
	res := Resultado{Posiciones: Posiciones{}, CrucesAntes: antes, Cruces: antes}
	movibles := make([]string, 0, len(ambito))
	for _, id := range ambito {
		if !fijos[id] {
			movibles = append(movibles, id)
		}
	}
	if len(movibles) == 0 {
		return res, nil
	}

	sub := subEscena(e, ambito, indice)
	direcciones := []string{"abajo"}
	if s.Modo == Inteligente {
		direcciones = append(direcciones, "derecha")
	}
	var mejor Posiciones
	var mejorC int
	var mejorD float64
	for i, dir := range direcciones {
		crudo, err := m.calcular(ctx, sub, dir)
		if err != nil {
			return Resultado{}, err
		}
		p := colocar(e, sub, crudo, fijos, movibles, indice, s.Modo)
		c, d := Medir(e, p)
		if i == 0 || c < mejorC || (c == mejorC && d < mejorD) {
			mejor, mejorC, mejorD = p, c, d
		}
	}
	if s.Modo == Inteligente {
		acercar(e, mejor, movibles, indice)
	}
	res.Posiciones = mejor
	res.Cruces, res.DesplazamientoMedio = Medir(e, mejor)
	return res, nil
}

// validar comprueba la solicitud y la escena y devuelve el índice por id.
func validar(e Escena, s SolicitudDistribucion) (map[string]int, error) {
	if s.Modo != Automatica && s.Modo != Inteligente {
		return nil, solicitudNoValida("modo")
	}
	if s.Alcance != Todo && s.Alcance != Seleccion {
		return nil, solicitudNoValida("alcance")
	}
	indice := make(map[string]int, len(e.Nodos))
	for i, n := range e.Nodos {
		if n.ID == "" || !(n.Ancho > 0) || !(n.Alto > 0) || !finitos(n.X, n.Y, n.Ancho, n.Alto) {
			return nil, solicitudNoValida("nodo")
		}
		if _, dup := indice[n.ID]; dup {
			return nil, solicitudNoValida("nodo")
		}
		indice[n.ID] = i
	}
	if s.Alcance == Seleccion && len(s.Seleccion) == 0 {
		return nil, solicitudNoValida("seleccion")
	}
	for _, id := range s.Seleccion {
		if _, ok := indice[id]; !ok {
			return nil, solicitudNoValida("seleccion")
		}
	}
	for _, id := range s.Fijados {
		if _, ok := indice[id]; !ok {
			return nil, solicitudNoValida("fijados")
		}
	}
	return indice, nil
}

func finitos(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// ambitoDe devuelve los ids del alcance en el orden de la escena.
func ambitoDe(e Escena, s SolicitudDistribucion, indice map[string]int) []string {
	if s.Alcance == Todo {
		out := make([]string, len(e.Nodos))
		for i, n := range e.Nodos {
			out[i] = n.ID
		}
		return out
	}
	en := map[string]bool{}
	for _, id := range s.Seleccion {
		en[id] = true
	}
	out := make([]string, 0, len(en))
	for _, n := range e.Nodos {
		if en[n.ID] {
			out = append(out, n.ID)
		}
	}
	_ = indice
	return out
}

func subEscena(e Escena, ambito []string, indice map[string]int) Escena {
	en := make(map[string]bool, len(ambito))
	sub := Escena{Nodos: make([]Nodo, 0, len(ambito))}
	for _, id := range ambito {
		en[id] = true
		sub.Nodos = append(sub.Nodos, e.Nodos[indice[id]])
	}
	for _, a := range e.Aristas {
		if en[a.Origen] && en[a.Destino] {
			sub.Aristas = append(sub.Aristas, a)
		}
	}
	return sub
}

// calcular pide la disposición cruda al anfitrión JS.
func (m *Motor) calcular(ctx context.Context, sub Escena, direccion string) (Posiciones, error) {
	algoritmo := "dagre"
	if len(sub.Nodos) > umbralDagre {
		algoritmo = "elk"
	}
	in := entradaJS{Algoritmo: algoritmo, Direccion: direccion, SeparacionNodos: 48, SeparacionCapas: 96,
		Nodos: make([]nodoJS, len(sub.Nodos)), Aristas: make([]aristaJS, len(sub.Aristas))}
	for i, n := range sub.Nodos {
		in.Nodos[i] = nodoJS{ID: n.ID, Ancho: n.Ancho, Alto: n.Alto}
	}
	for i, a := range sub.Aristas {
		in.Aristas[i] = aristaJS(a)
	}
	entrada, err := json.Marshal(in)
	if err != nil {
		return nil, motorFallo("entrada-no-valida")
	}
	datos, err := m.ej.Ejecutar(ctx, Paquete, Funcion, entrada)
	if err != nil {
		return nil, err
	}
	var sal salidaJS
	if err := validation.DecodificarEstricto(datos, &sal, maxSalidaJS); err != nil {
		return nil, motorFallo("salida-no-valida")
	}
	out := make(Posiciones, len(sub.Nodos))
	for _, n := range sub.Nodos {
		p, ok := sal.Posiciones[n.ID]
		if !ok || p.X == nil || p.Y == nil || !finitos(*p.X, *p.Y) {
			return nil, motorFallo("salida-no-valida")
		}
		out[n.ID] = Punto{X: *p.X, Y: *p.Y}
	}
	return out, nil
}

// colocar traslada la disposición cruda, devuelve los fijados a su sitio y
// aparta los solapes. Solo devuelve los movibles.
func colocar(e Escena, sub Escena, crudo Posiciones, fijos map[string]bool, movibles []string, indice map[string]int, modo Modo) Posiciones {
	var dx, dy float64
	if modo == Inteligente {
		// Ancla: los fijados si los hay, y si no todo el alcance. La mediana
		// por eje minimiza la suma de desplazamientos.
		var xs, ys []float64
		for _, n := range sub.Nodos {
			if len(fijos) > 0 && !fijos[n.ID] {
				continue
			}
			xs = append(xs, n.X-crudo[n.ID].X)
			ys = append(ys, n.Y-crudo[n.ID].Y)
		}
		dx, dy = mediana(xs), mediana(ys)
	} else {
		// La automática no mira la disposición anterior: solo conserva la
		// esquina superior izquierda del bloque para no mandarlo lejos.
		minX, minY := math.Inf(1), math.Inf(1)
		cminX, cminY := math.Inf(1), math.Inf(1)
		for _, n := range sub.Nodos {
			minX, minY = math.Min(minX, n.X), math.Min(minY, n.Y)
			cminX, cminY = math.Min(cminX, crudo[n.ID].X), math.Min(cminY, crudo[n.ID].Y)
		}
		dx, dy = minX-cminX, minY-cminY
	}
	p := make(Posiciones, len(movibles))
	for _, id := range movibles {
		c := crudo[id]
		p[id] = Punto{X: math.Round(c.X + dx), Y: math.Round(c.Y + dy)}
	}
	apartarSolapes(e, p, movibles, indice)
	return p
}

func mediana(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := slices.Clone(v)
	slices.Sort(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// vigente devuelve el nodo con las posiciones aplicadas.
func vigente(e Escena, p Posiciones, i int) Nodo {
	n := e.Nodos[i]
	if q, ok := p[n.ID]; ok {
		n.X, n.Y = q.X, q.Y
	}
	return n
}

func solapan(a, b Nodo, margen float64) bool {
	return a.X < b.X+b.Ancho+margen && b.X < a.X+a.Ancho+margen &&
		a.Y < b.Y+b.Alto+margen && b.Y < a.Y+a.Alto+margen
}

// apartarSolapes desplaza los movibles lo mínimo para que ninguno pise a otro
// elemento (fijo, externo o movible), con un margen. Es determinista.
func apartarSolapes(e Escena, p Posiciones, movibles []string, indice map[string]int) {
	orden := slices.Clone(movibles)
	slices.Sort(orden)
	for range maxPasadasHueco {
		cambio := false
		for _, id := range orden {
			yo := vigente(e, p, indice[id])
			for j := range e.Nodos {
				otro := vigente(e, p, j)
				if otro.ID == id || !solapan(yo, otro, margenSolape) {
					continue
				}
				cands := [4]Punto{
					{X: otro.X + otro.Ancho + margenSolape, Y: yo.Y},
					{X: otro.X - yo.Ancho - margenSolape, Y: yo.Y},
					{X: yo.X, Y: otro.Y + otro.Alto + margenSolape},
					{X: yo.X, Y: otro.Y - yo.Alto - margenSolape},
				}
				mejor := cands[0]
				for _, c := range cands[1:] {
					if math.Abs(c.X-yo.X)+math.Abs(c.Y-yo.Y) < math.Abs(mejor.X-yo.X)+math.Abs(mejor.Y-yo.Y) {
						mejor = c
					}
				}
				p[id] = Punto{X: math.Round(mejor.X), Y: math.Round(mejor.Y)}
				yo = vigente(e, p, indice[id])
				cambio = true
			}
		}
		if !cambio {
			return
		}
	}
}

// Solapes cuenta los pares de elementos que se pisan (sin margen).
func Solapes(e Escena) int {
	n := 0
	for i := range e.Nodos {
		for j := i + 1; j < len(e.Nodos); j++ {
			if solapan(e.Nodos[i], e.Nodos[j], 0) {
				n++
			}
		}
	}
	return n
}

// acercar es el paso propio de la distribución inteligente: devuelve cada
// elemento movible hacia donde estaba mientras no aumente los cruces ni pise
// a otro. Reduce el desplazamiento medio sin deshacer lo ganado.
func acercar(e Escena, p Posiciones, movibles []string, indice map[string]int) {
	incidentes := map[string][]int{}
	for i, a := range e.Aristas {
		incidentes[a.Origen] = append(incidentes[a.Origen], i)
		incidentes[a.Destino] = append(incidentes[a.Destino], i)
	}
	fracciones := [...]float64{0, 0.25, 0.5, 0.75}
	for range 3 {
		orden := slices.Clone(movibles)
		slices.SortStableFunc(orden, func(a, b string) int {
			da, db := desplazamiento(e, p, a, indice), desplazamiento(e, p, b, indice)
			switch {
			case da > db:
				return -1
			case da < db:
				return 1
			}
			return compareStr(a, b)
		})
		cambio := false
		for _, id := range orden {
			orig := e.Nodos[indice[id]]
			actual := p[id]
			if actual.X == orig.X && actual.Y == orig.Y {
				continue
			}
			base := crucesDe(e, p, incidentes[id])
			for _, f := range fracciones {
				c := Punto{X: math.Round(orig.X + (actual.X-orig.X)*f), Y: math.Round(orig.Y + (actual.Y-orig.Y)*f)}
				if c == actual {
					break
				}
				p[id] = c
				if !pisa(e, p, id, indice) && crucesDe(e, p, incidentes[id]) <= base {
					cambio = true
					break
				}
				p[id] = actual
			}
		}
		if !cambio {
			return
		}
	}
}

func compareStr(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func desplazamiento(e Escena, p Posiciones, id string, indice map[string]int) float64 {
	n := e.Nodos[indice[id]]
	return math.Hypot(p[id].X-n.X, p[id].Y-n.Y)
}

func pisa(e Escena, p Posiciones, id string, indice map[string]int) bool {
	yo := vigente(e, p, indice[id])
	for j := range e.Nodos {
		otro := vigente(e, p, j)
		if otro.ID != id && solapan(yo, otro, margenSolape) {
			return true
		}
	}
	return false
}

// segmento de una arista entre los centros de sus extremos.
type segmento struct {
	a, b     Punto
	ori, des string
}

func segmentos(e Escena, p Posiciones) []segmento {
	centro := make(map[string]Punto, len(e.Nodos))
	for i := range e.Nodos {
		n := vigente(e, p, i)
		centro[n.ID] = Punto{X: n.X + n.Ancho/2, Y: n.Y + n.Alto/2}
	}
	out := make([]segmento, 0, len(e.Aristas))
	for _, a := range e.Aristas {
		o, ok1 := centro[a.Origen]
		d, ok2 := centro[a.Destino]
		if !ok1 || !ok2 || a.Origen == a.Destino {
			out = append(out, segmento{})
			continue
		}
		out = append(out, segmento{a: o, b: d, ori: a.Origen, des: a.Destino})
	}
	return out
}

func orientacion(a, b, c Punto) float64 { return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X) }

func seCruzan(s, t segmento) bool {
	if s.ori == "" || t.ori == "" {
		return false
	}
	if s.ori == t.ori || s.ori == t.des || s.des == t.ori || s.des == t.des {
		return false
	}
	o1, o2 := orientacion(s.a, s.b, t.a), orientacion(s.a, s.b, t.b)
	o3, o4 := orientacion(t.a, t.b, s.a), orientacion(t.a, t.b, s.b)
	return ((o1 > 0 && o2 < 0) || (o1 < 0 && o2 > 0)) && ((o3 > 0 && o4 < 0) || (o3 < 0 && o4 > 0))
}

// crucesDe cuenta los cruces en los que participa alguna de las aristas dadas.
func crucesDe(e Escena, p Posiciones, aristas []int) int {
	seg := segmentos(e, p)
	en := make(map[int]bool, len(aristas))
	for _, i := range aristas {
		en[i] = true
	}
	n := 0
	for i := range aristas {
		a := aristas[i]
		for j := range seg {
			if j == a || (en[j] && j < a) {
				continue
			}
			if seCruzan(seg[a], seg[j]) {
				n++
			}
		}
	}
	return n
}

// Medir devuelve los cruces de toda la escena, con las aristas como rectas
// entre los centros de sus extremos, y el desplazamiento medio de los
// elementos de p respecto a su posición en e. Sin p, el desplazamiento es 0.
func Medir(e Escena, p Posiciones) (cruces int, desplazamientoMedio float64) {
	seg := segmentos(e, p)
	for i := range seg {
		for j := i + 1; j < len(seg); j++ {
			if seCruzan(seg[i], seg[j]) {
				cruces++
			}
		}
	}
	if len(p) == 0 {
		return cruces, 0
	}
	var suma float64
	var n int
	for _, nodo := range e.Nodos {
		if q, ok := p[nodo.ID]; ok {
			suma += math.Hypot(q.X-nodo.X, q.Y-nodo.Y)
			n++
		}
	}
	if n == 0 {
		return cruces, 0
	}
	return cruces, suma / float64(n)
}
