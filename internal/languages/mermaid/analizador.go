package mermaid

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"maps"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/engines/js/paquetes"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Paquete JS y funciones (motores/js/entradas/mermaid.js).
const (
	paqueteJS  = "mermaid"
	funcionJS  = "renderizarMermaid"
	familiasJS = "familiasMermaid"
	// VersionMermaid es la versión que fija motores/js/package.json.
	VersionMermaid = "13.0.0"
	// MaxFuenteUTF16 es el tope de la fuente en unidades UTF-16; coincide
	// con limits.maxSourceLength del paquete JS (D-003-1, VAL-003).
	MaxFuenteUTF16 = 1 << 20
	// MaxLineas es el tope previo de líneas con contenido, una cota del
	// número de nodos y aristas que se comprueba antes de invocar mermaid
	// (VAL-003); coincide con el tope de elementos de una escena.
	MaxLineas = diagrams.MaxElementos
	// capacidadCache: dibujos recientes que se conservan, para que la
	// escena, los símbolos y la familia de una revisión compartan uno.
	capacidadCache = 4
	maxSalida      = 64 << 20
)

// Dibujo es la salida de mermaid para una fuente: el tipo v12 detectado,
// el SVG determinista y la escena extraída (T009).
type Dibujo struct {
	Tipo     string
	SVG      string
	escena   escenaJS
	simbolos []simboloJS
	pos      posiciones
}

// Analizador ejecuta mermaid en el anfitrión JS de 003 con la
// configuración segura y convierte sus avisos en diagnósticos MMD-. Es
// seguro para uso concurrente; el anfitrión atiende de una en una.
type Analizador struct {
	anf *js.Anfitrion

	mu    sync.Mutex
	cache []entradaCache // la más reciente al final
}

type entradaCache struct {
	huella [sha256.Size]byte
	dibujo *Dibujo
	diags  []diagrams.Diagnostico
}

// NuevoAnalizador registra el paquete Mermaid incrustado en el anfitrión.
// Falla si el anfitrión es nil o si el paquete no se generó
// (paquetes.ErrNoGenerado).
func NuevoAnalizador(anf *js.Anfitrion) (*Analizador, error) {
	if anf == nil {
		return nil, errors.New("mermaid: anfitrión JS nulo")
	}
	codigo, err := paquetes.Leer(paqueteJS)
	if err != nil {
		return nil, err
	}
	if err := anf.Registrar(paqueteJS, codigo); err != nil {
		return nil, err
	}
	return &Analizador{anf: anf}, nil
}

func topeSuperado(campo string, maximo int) error {
	return validation.Nuevo(diagrams.CodigoTopeSuperado, map[string]string{"campo": campo, "maximo": strconv.Itoa(maximo)})
}

func salidaNoValida() error {
	return validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "salida-no-valida"})
}

// TopesPrevios aplica VAL-003 antes de invocar la biblioteca: tamaño de la
// fuente y líneas con contenido.
func TopesPrevios(fuente string) error {
	if len(fuente) > diagrams.MaxFuente || text.LongitudUTF16(fuente) > MaxFuenteUTF16 {
		return topeSuperado("fuente", MaxFuenteUTF16)
	}
	n := 0
	for l := range strings.Lines(fuente) {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if n++; n > MaxLineas {
			return topeSuperado("lineas", MaxLineas)
		}
	}
	return nil
}

// Dibujar aplica los topes previos, ejecuta mermaid y devuelve el dibujo y
// los diagnósticos. Si mermaid rechaza la fuente, el dibujo es nil y los
// diagnósticos dicen por qué (MMD-SINTAXIS, REN-TOPE-SUPERADO o
// MMD-FAMILIA-DESCONOCIDA). No decide si la familia está admitida: eso es
// del Motor. El dibujo devuelto se comparte con la caché y no debe
// modificarse.
func (a *Analizador) Dibujar(ctx context.Context, fuente string) (*Dibujo, []diagrams.Diagnostico, error) {
	if err := TopesPrevios(fuente); err != nil {
		return nil, nil, err
	}
	huella := sha256.Sum256([]byte(fuente))
	if d, ds, ok := a.buscar(huella); ok {
		return d, ds, nil
	}
	entrada, err := json.Marshal(map[string]string{"fuente": fuente})
	if err != nil {
		return nil, nil, salidaNoValida()
	}
	salida, err := a.anf.Ejecutar(ctx, paqueteJS, funcionJS, entrada)
	if err != nil {
		return nil, nil, err
	}
	d, ds, err := convertir(salida, fuente)
	if err != nil {
		return nil, nil, err
	}
	a.guardar(entradaCache{huella: huella, dibujo: d, diags: ds})
	return d, clonarDiags(ds), nil
}

// Familias devuelve el orden de detección del paquete JS (tipo v12 y
// familia), para comprobar la coherencia con los detectores de Go.
func (a *Analizador) Familias(ctx context.Context) ([][2]string, error) {
	salida, err := a.anf.Ejecutar(ctx, paqueteJS, familiasJS, []byte("null"))
	if err != nil {
		return nil, err
	}
	var filas []struct {
		Tipo     string `json:"tipo"`
		Familia  string `json:"familia"`
		Cargador bool   `json:"cargador"`
	}
	if err := validation.DecodificarEstricto(salida, &filas, maxSalida); err != nil {
		return nil, salidaNoValida()
	}
	out := make([][2]string, len(filas))
	for i, f := range filas {
		out[i] = [2]string{f.Tipo, f.Familia}
		if f.Cargador == (f.Familia == "zenuml") {
			return nil, salidaNoValida()
		}
	}
	return out, nil
}

func (a *Analizador) buscar(h [sha256.Size]byte) (*Dibujo, []diagrams.Diagnostico, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, e := range a.cache {
		if e.huella == h {
			return e.dibujo, clonarDiags(e.diags), true
		}
	}
	return nil, nil, false
}

// EnMemoria dice cuántos análisis se conservan (002 T093, RF-088).
func (a *Analizador) EnMemoria() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.cache)
}

// Vaciar descarta los análisis conservados; se rehacen al pedirlos.
func (a *Analizador) Vaciar() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cache = nil
}

func (a *Analizador) guardar(e entradaCache) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.cache) >= capacidadCache {
		a.cache = append(a.cache[:0], a.cache[1:]...)
	}
	a.cache = append(a.cache, e)
}

func clonarDiags(ds []diagrams.Diagnostico) []diagrams.Diagnostico {
	if ds == nil {
		return nil
	}
	out := make([]diagrams.Diagnostico, len(ds))
	for i, d := range ds {
		out[i] = d
		if d.Rango != nil {
			r := *d.Rango
			out[i].Rango = &r
		}
		if d.Parametros != nil {
			out[i].Parametros = maps.Clone(d.Parametros)
		}
	}
	return out
}

// Forma JSON de la salida de renderizarMermaid.
type salidaJS struct {
	Tipo     *string     `json:"tipo"`
	SVG      *string     `json:"svg"`
	Avisos   []avisoJS   `json:"avisos"`
	Error    *errorJS    `json:"error"`
	Escena   *escenaJS   `json:"escena"`
	Simbolos []simboloJS `json:"simbolos"`
}

type simboloJS struct {
	Nombre     string `json:"nombre"`
	Tipo       string `json:"tipo"`
	Rango      []int  `json:"rango"`
	Definicion bool   `json:"definicion"`
}

type avisoJS struct {
	Codigo   string `json:"codigo"`
	Variante string `json:"variante"`
	Clave    string `json:"clave"`
	Rango    []int  `json:"rango"`
}

type errorJS struct {
	Codigo       string `json:"codigo"`
	Diagnosticos []struct {
		Codigo string `json:"codigo"`
		Rango  []int  `json:"rango"`
	} `json:"diagnosticos"`
}

// convertir valida estrictamente la salida del paquete y la traduce.
func convertir(salida []byte, fuente string) (*Dibujo, []diagrams.Diagnostico, error) {
	var s salidaJS
	if err := validation.DecodificarEstricto(salida, &s, maxSalida); err != nil {
		return nil, nil, salidaNoValida()
	}
	doc, _ := Detectar(fuente)
	cab := doc.Cabecera
	pos := nuevasPosiciones(fuente)
	if s.Error != nil {
		ds, err := diagnosticosError(*s.Error, pos, cab)
		return nil, ds, err
	}
	if s.Tipo == nil || s.SVG == nil || *s.SVG == "" || s.Escena == nil {
		return nil, nil, salidaNoValida()
	}
	var ds []diagrams.Diagnostico
	for _, a := range s.Avisos {
		ds = append(ds, traducirAviso(a, pos, cab))
	}
	return &Dibujo{Tipo: *s.Tipo, SVG: *s.SVG, escena: *s.Escena, simbolos: s.Simbolos, pos: pos}, ds, nil
}

// diagnosticosError traduce un MermaidError. SYNTAX y SEMANTIC son
// MMD-SINTAXIS, uno por diagnóstico de mermaid con su código como
// parámetro; LIMIT es REN-TOPE-SUPERADO; UNSUPPORTED_DIAGRAM es
// MMD-FAMILIA-DESCONOCIDA. Los demás (INTERNAL, NOT_LOADED, …) son un
// fallo del motor.
func diagnosticosError(e errorJS, pos posiciones, cab diagrams.Rango) ([]diagrams.Diagnostico, error) {
	switch e.Codigo {
	case "SYNTAX", "SEMANTIC":
		var out []diagrams.Diagnostico
		for _, x := range e.Diagnosticos {
			d := diagrams.Diagnostico{Codigo: CodigoSintaxis, Gravedad: diagrams.Error, Clase: diagrams.Sintaxis, Rango: pos.rangoO(x.Rango, cab)}
			if codigoMermaid(x.Codigo) {
				d.Parametros = map[string]string{"aviso": x.Codigo}
			}
			out = append(out, d)
		}
		if len(out) == 0 {
			r := cab
			out = append(out, diagrams.Diagnostico{Codigo: CodigoSintaxis, Gravedad: diagrams.Error, Clase: diagrams.Sintaxis, Rango: &r})
		}
		return out, nil
	case "LIMIT":
		r := cab
		return []diagrams.Diagnostico{{Codigo: diagrams.CodigoTopeSuperado, Gravedad: diagrams.Error, Clase: diagrams.Semantica, Rango: &r,
			Parametros: map[string]string{"campo": "mermaid"}}}, nil
	case "UNSUPPORTED_DIAGRAM":
		r := cab
		return []diagrams.Diagnostico{*desconocida(&r)}, nil
	}
	return nil, validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": "excepcion"})
}

// posiciones valida posiciones UTF-16 sobre una fuente sin recorrerla en
// cada consulta: una escena grande trae miles de rangos (R-006).
type posiciones struct {
	total     int
	invalidas map[int]bool // entre las dos mitades de un par sustituto
}

func nuevasPosiciones(fuente string) posiciones {
	p := posiciones{}
	for _, r := range fuente {
		n := 1
		if r != utf8.RuneError {
			n = utf16.RuneLen(r)
		}
		if n == 2 {
			if p.invalidas == nil {
				p.invalidas = map[int]bool{}
			}
			p.invalidas[p.total+1] = true
		}
		p.total += n
	}
	return p
}

func (p posiciones) valida(x int) bool { return x >= 0 && x <= p.total && !p.invalidas[x] }

// rango valida un rango [desde, hasta] del paquete; nil si falta o no es
// válido.
func (p posiciones) rango(r []int) *diagrams.Rango {
	if len(r) != 2 || r[1] < r[0] || !p.valida(r[0]) || !p.valida(r[1]) {
		return nil
	}
	return &diagrams.Rango{Desde: r[0], Hasta: r[1]}
}

// rangoO valida un rango del paquete; si falta o no es válido, devuelve el
// de la cabecera.
func (p posiciones) rangoO(r []int, cab diagrams.Rango) *diagrams.Rango {
	if x := p.rango(r); x != nil {
		return x
	}
	c := cab
	return &c
}

func cancelada() error {
	return validation.Nuevo(diagrams.CodigoCancelada, map[string]string{"motivo": "cancelada"})
}
