// Package search implementa la búsqueda de texto y de estructura de 004
// (RF-048, R-004): agrupa por proyecto y documento, valida las expresiones
// con RE2, aplica los topes de D-004-2 (10.000 resultados y 2 s) y admite
// cancelación. No depende de Wails y no sale del conjunto de documentos que
// le entrega el llamador.
package search

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/ids"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// Códigos estables de la búsqueda (contracts/servicios.md).
const (
	CodigoRegexNoValida        = "BUS-REGEX-NO-VALIDA"
	CodigoOperacionDesconocida = "BUS-OPERACION-DESCONOCIDA"
	// CodigoConsultaNoValida cubre una consulta vacía, un modo o un ámbito
	// desconocidos o un ámbito de documento sin documento. Añadido por
	// delegación: el contrato no nombra un error para ellos.
	CodigoConsultaNoValida = "BUS-CONSULTA-NO-VALIDA"
)

// Topes de D-004-2 y del modelo de datos.
const (
	MaxResultados = 10000
	Limite        = 2 * time.Second
	MaxTexto      = 1024
	MaxContexto   = 160
	// retenidas son las operaciones terminadas cuyo resultado se conserva.
	retenidas  = 64
	maxIndices = 256
	pasoAviso  = 100 * time.Millisecond
)

// Modo de la búsqueda.
type Modo string

// Modos.
const (
	ModoTexto       Modo = "texto"
	ModoDefinicion  Modo = "definicion"
	ModoReferencias Modo = "referencias"
)

// Ambito de la búsqueda.
type Ambito string

// Ámbitos.
const (
	AmbitoDocumento Ambito = "documento"
	AmbitoAbiertos  Ambito = "abiertos"
	AmbitoProyecto  Ambito = "proyecto"
)

// Estado de un resultado.
type Estado string

// Estados.
const (
	Completo  Estado = "completo"
	Parcial   Estado = "parcial"
	Cancelado Estado = "cancelado"
)

// Consulta es ConsultaBusqueda de data-model.md. DocumentoID identifica el
// documento del ámbito «documento».
type Consulta struct {
	Texto       string
	Modo        Modo
	Ambito      Ambito
	DocumentoID string
	Exacta      bool
	Mayusculas  bool
	Regex       bool
	// Tipos filtra por lenguaje del documento en la búsqueda de texto y por
	// tipo de símbolo en las estructurales (UI-DEC-007, «tipo de elemento»).
	Tipos []string
}

// Coincidencia de un documento. ElementoID lo completa quien conozca la
// escena (CA-048); la búsqueda no lo calcula.
type Coincidencia struct {
	Rango      diagrams.Rango
	Contexto   string
	ElementoID string
}

// Grupo reúne las coincidencias de un documento de un proyecto.
type Grupo struct {
	Proyecto      string
	DocumentoID   string
	Coincidencias []Coincidencia
}

// Resultado de una operación. Estado queda vacío mientras no termina.
type Resultado struct {
	OperacionID string
	Estado      Estado
	Grupos      []Grupo
}

// Documento es lo que el llamador pone al alcance de la búsqueda. Cargar se
// invoca solo cuando el documento llega a examinarse y debe respetar ctx.
// Revision negativa desactiva el índice de símbolos en caché.
type Documento struct {
	Proyecto string
	ID       string
	Lenguaje diagrams.Lenguaje
	// Sintaxis es el dialecto que fija el tipo del documento (secuencias).
	Sintaxis string
	Revision int64
	Cargar   func(ctx context.Context) (string, error)
}

// Fuentes devuelve los documentos de un ámbito. documentoID solo se usa en el
// ámbito «documento».
type Fuentes func(a Ambito, documentoID string) ([]Documento, error)

// Opciones del buscador; los ceros usan los topes de D-004-2.
type Opciones struct {
	MaxResultados int
	Limite        time.Duration
	// Progreso avisa de cuántas coincidencias van; solo es un aviso.
	Progreso func(operacionID string, encontrados int)
}

type operacion struct {
	id       string
	cancel   context.CancelFunc
	usuario  atomic.Bool // cancelada por el usuario o por una búsqueda nueva
	hecha    chan struct{}
	mu       sync.Mutex
	estado   Estado
	grupos   []Grupo
	cantidad int
}

type claveIndice struct {
	lenguaje diagrams.Lenguaje
	sintaxis string
	doc      string
	revision int64
}

// Buscador ejecuta las búsquedas.
type Buscador struct {
	reg     *languages.Registro
	fuentes Fuentes
	o       Opciones
	wg      sync.WaitGroup

	mu         sync.Mutex
	ops        map[string]*operacion
	terminadas []string
	activa     *operacion

	imu     sync.Mutex
	indices map[claveIndice][]languages.Simbolo
}

// Nuevo crea un buscador. reg aporta los símbolos de la búsqueda estructural.
func Nuevo(reg *languages.Registro, f Fuentes, o Opciones) *Buscador {
	if o.MaxResultados <= 0 {
		o.MaxResultados = MaxResultados
	}
	if o.Limite <= 0 {
		o.Limite = Limite
	}
	return &Buscador{reg: reg, fuentes: f, o: o, ops: map[string]*operacion{}, indices: map[claveIndice][]languages.Simbolo{}}
}

func noValida(motivo string) error {
	return validation.Nuevo(CodigoConsultaNoValida, map[string]string{"motivo": motivo})
}

// emparejador aplica la consulta a un texto.
type emparejador struct {
	re     *regexp.Regexp
	exacta bool
	tipos  []string
	modo   Modo
}

func compilar(c Consulta) (*emparejador, error) {
	if err := validation.TextoMax("texto", c.Texto, MaxTexto); err != nil {
		return nil, err
	}
	if c.Texto == "" {
		return nil, noValida("texto")
	}
	if !slices.Contains([]Modo{ModoTexto, ModoDefinicion, ModoReferencias}, c.Modo) {
		return nil, noValida("modo")
	}
	if !slices.Contains([]Ambito{AmbitoDocumento, AmbitoAbiertos, AmbitoProyecto}, c.Ambito) {
		return nil, noValida("ambito")
	}
	if c.Ambito == AmbitoDocumento && c.DocumentoID == "" {
		return nil, noValida("documento")
	}
	patron := c.Texto
	if !c.Regex {
		patron = regexp.QuoteMeta(patron)
	}
	if !c.Mayusculas {
		patron = "(?i)" + patron
	}
	re, err := regexp.Compile(patron)
	if err != nil {
		return nil, validation.Nuevo(CodigoRegexNoValida, nil)
	}
	return &emparejador{re: re, exacta: c.Exacta, tipos: c.Tipos, modo: c.Modo}, nil
}

func palabra(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// enLinea devuelve los rangos de bytes de las coincidencias de una línea.
func (m *emparejador) enLinea(linea string) [][]int {
	var out [][]int
	for _, p := range m.re.FindAllStringIndex(linea, -1) {
		if p[0] == p[1] {
			continue
		}
		if m.exacta {
			if a, _ := utf8.DecodeLastRuneInString(linea[:p[0]]); p[0] > 0 && palabra(a) {
				continue
			}
			if b, _ := utf8.DecodeRuneInString(linea[p[1]:]); p[1] < len(linea) && palabra(b) {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// nombre indica si el nombre de un símbolo cumple la consulta; con
// coincidencia exacta debe coincidir el nombre entero.
func (m *emparejador) nombre(n string) bool {
	for _, p := range m.re.FindAllStringIndex(n, -1) {
		if p[0] == p[1] {
			continue
		}
		if !m.exacta || (p[0] == 0 && p[1] == len(n)) {
			return true
		}
	}
	return false
}

func contexto(linea string, ini int) string {
	linea = strings.TrimRight(linea, "\r")
	if utf8.RuneCountInString(linea) <= MaxContexto {
		return linea
	}
	r := []rune(linea)
	desde := max(0, utf8.RuneCountInString(linea[:min(ini, len(linea))])-40)
	desde = min(desde, len(r)-MaxContexto)
	return string(r[desde : desde+MaxContexto])
}

// Buscar valida la consulta y arranca la operación. Una búsqueda nueva cancela
// la anterior (una operación por actividad, contracts/servicios.md).
func (b *Buscador) Buscar(c Consulta) (string, error) {
	m, err := compilar(c)
	if err != nil {
		return "", err
	}
	docs, err := b.fuentes(c.Ambito, c.DocumentoID)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), b.o.Limite)
	op := &operacion{id: ids.Nuevo(), cancel: cancel, hecha: make(chan struct{})}
	b.mu.Lock()
	if prev := b.activa; prev != nil {
		prev.usuario.Store(true)
		prev.cancel()
	}
	b.activa = op
	b.ops[op.id] = op
	b.mu.Unlock()
	b.wg.Go(func() { b.ejecutar(ctx, op, m, docs) })
	return op.id, nil
}

// Cancelar pide cancelar una operación; una desconocida o terminada no hace
// nada.
func (b *Buscador) Cancelar(id string) {
	b.mu.Lock()
	op := b.ops[id]
	b.mu.Unlock()
	if op != nil {
		op.usuario.Store(true)
		op.cancel()
	}
}

// Cerrar cancela las operaciones en curso y espera a que terminen.
func (b *Buscador) Cerrar() {
	b.mu.Lock()
	for _, op := range b.ops {
		op.usuario.Store(true)
		op.cancel()
	}
	b.mu.Unlock()
	b.wg.Wait()
}

func (b *Buscador) operacion(id string) (*operacion, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	op, ok := b.ops[id]
	if !ok {
		return nil, validation.Nuevo(CodigoOperacionDesconocida, nil)
	}
	return op, nil
}

func (op *operacion) instantanea() (Resultado, bool) {
	op.mu.Lock()
	defer op.mu.Unlock()
	r := Resultado{OperacionID: op.id, Estado: op.estado, Grupos: make([]Grupo, len(op.grupos))}
	for i, g := range op.grupos {
		g.Coincidencias = slices.Clone(g.Coincidencias)
		r.Grupos[i] = g
	}
	return r, op.estado != ""
}

// Resultado devuelve lo encontrado hasta ahora y si la operación terminó.
func (b *Buscador) Resultado(id string) (Resultado, bool, error) {
	op, err := b.operacion(id)
	if err != nil {
		return Resultado{}, false, err
	}
	r, terminada := op.instantanea()
	return r, terminada, nil
}

// Esperar bloquea hasta que la operación termina o ctx se cancela.
func (b *Buscador) Esperar(ctx context.Context, id string) (Resultado, error) {
	op, err := b.operacion(id)
	if err != nil {
		return Resultado{}, err
	}
	select {
	case <-op.hecha:
	case <-ctx.Done():
		return Resultado{}, ctx.Err()
	}
	r, _ := op.instantanea()
	return r, nil
}

// errTope detiene el recorrido al alcanzar el tope de resultados.
var errTope = errors.New("tope de resultados")

func (b *Buscador) ejecutar(ctx context.Context, op *operacion, m *emparejador, docs []Documento) {
	parcial := false
	defer func() {
		if recover() != nil { // un adaptador defectuoso no tumba la aplicación
			parcial = true
		}
		b.terminar(ctx, op, parcial)
	}()
	ultimo := time.Now()
	avisar := func(forzar bool) {
		if b.o.Progreso == nil || (!forzar && time.Since(ultimo) < pasoAviso) {
			return
		}
		ultimo = time.Now()
		op.mu.Lock()
		n := op.cantidad
		op.mu.Unlock()
		b.o.Progreso(op.id, n)
	}
	defer avisar(true)
	for _, d := range docs {
		if ctx.Err() != nil {
			return
		}
		if m.modo == ModoTexto && len(m.tipos) > 0 && !slices.Contains(m.tipos, string(d.Lenguaje)) {
			continue
		}
		texto, err := d.Cargar(ctx)
		if err != nil {
			continue // un documento ilegible no detiene la búsqueda; ctx se comprueba arriba
		}
		var coincidencias []Coincidencia
		var errDoc error
		anadir := func(c Coincidencia) error {
			if len(coincidencias) >= b.o.MaxResultados || b.cantidad(op)+len(coincidencias) >= b.o.MaxResultados {
				return errTope
			}
			coincidencias = append(coincidencias, c)
			return nil
		}
		if m.modo == ModoTexto {
			errDoc = recorrerTexto(ctx, m, texto, anadir)
		} else {
			errDoc = b.recorrerSimbolos(ctx, m, d, texto, anadir)
		}
		b.agregar(op, d, coincidencias)
		avisar(false)
		if errDoc != nil {
			parcial = errors.Is(errDoc, errTope)
			return
		}
	}
}

func (b *Buscador) cantidad(op *operacion) int {
	op.mu.Lock()
	defer op.mu.Unlock()
	return op.cantidad
}

func (b *Buscador) agregar(op *operacion, d Documento, cs []Coincidencia) {
	if len(cs) == 0 {
		return
	}
	op.mu.Lock()
	op.grupos = append(op.grupos, Grupo{Proyecto: d.Proyecto, DocumentoID: d.ID, Coincidencias: cs})
	op.cantidad += len(cs)
	op.mu.Unlock()
}

func (b *Buscador) terminar(ctx context.Context, op *operacion, parcial bool) {
	estado := Completo
	switch {
	case op.usuario.Load():
		estado = Cancelado
	case parcial || ctx.Err() != nil:
		estado = Parcial
	}
	op.cancel()
	op.mu.Lock()
	op.estado = estado
	op.mu.Unlock()
	b.mu.Lock()
	if b.activa == op {
		b.activa = nil
	}
	b.terminadas = append(b.terminadas, op.id)
	for len(b.terminadas) > retenidas {
		delete(b.ops, b.terminadas[0])
		b.terminadas = b.terminadas[1:]
	}
	b.mu.Unlock()
	close(op.hecha)
}

// recorrerTexto busca línea a línea; las expresiones no cruzan saltos de línea.
func recorrerTexto(ctx context.Context, m *emparejador, texto string, anadir func(Coincidencia) error) error {
	base := 0 // unidades UTF-16 hasta el inicio de la línea
	for n := 0; len(texto) > 0; n++ {
		if n%1024 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		linea, resto, _ := strings.Cut(texto, "\n")
		bytesPrevios, unidadesPrevias := 0, 0
		for _, p := range m.enLinea(linea) {
			unidadesPrevias += text.LongitudUTF16(linea[bytesPrevios:p[0]])
			desde := base + unidadesPrevias
			hasta := desde + text.LongitudUTF16(linea[p[0]:p[1]])
			if err := anadir(Coincidencia{Rango: diagrams.Rango{Desde: desde, Hasta: hasta}, Contexto: contexto(linea, p[0])}); err != nil {
				return err
			}
			bytesPrevios, unidadesPrevias = p[1], hasta-base
		}
		base += text.LongitudUTF16(linea) + 1
		texto = resto
	}
	return nil
}

// Indices dice cuántos índices de símbolos hay en memoria (002 T093, RF-088).
func (b *Buscador) Indices() int {
	b.imu.Lock()
	defer b.imu.Unlock()
	return len(b.indices)
}

// VaciarIndices los descarta y dice cuántos eran; la siguiente búsqueda los
// reconstruye.
func (b *Buscador) VaciarIndices() int {
	b.imu.Lock()
	defer b.imu.Unlock()
	n := len(b.indices)
	clear(b.indices)
	return n
}

func (b *Buscador) simbolos(d Documento, texto string, l languages.Lenguaje) []languages.Simbolo {
	k := claveIndice{d.Lenguaje, d.Sintaxis, d.ID, d.Revision}
	if d.Revision >= 0 && d.ID != "" {
		b.imu.Lock()
		s, ok := b.indices[k]
		b.imu.Unlock()
		if ok {
			return s
		}
	}
	s := slices.Clone(l.Simbolos(languages.Fuente{DocumentoID: d.ID, Revision: d.Revision, Texto: texto, Sintaxis: d.Sintaxis}))
	slices.SortStableFunc(s, func(a, c languages.Simbolo) int { return a.Rango.Desde - c.Rango.Desde })
	if d.Revision >= 0 && d.ID != "" {
		b.imu.Lock()
		if len(b.indices) >= maxIndices {
			clear(b.indices)
		}
		b.indices[k] = s
		b.imu.Unlock()
	}
	return s
}

func (b *Buscador) recorrerSimbolos(ctx context.Context, m *emparejador, d Documento, texto string, anadir func(Coincidencia) error) error {
	l, ok := b.reg.Obtener(d.Lenguaje)
	if !ok {
		return nil
	}
	for i, s := range b.simbolos(d, texto, l) {
		if i%1024 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		if s.Definicion != (m.modo == ModoDefinicion) || (len(m.tipos) > 0 && !slices.Contains(m.tipos, s.Tipo)) || !m.nombre(s.Nombre) {
			continue
		}
		linea, ini := lineaDe(texto, s.Rango.Desde)
		if err := anadir(Coincidencia{Rango: s.Rango, Contexto: contexto(linea, ini)}); err != nil {
			return err
		}
	}
	return nil
}

// lineaDe devuelve la línea que contiene la posición UTF-16 y el desplazamiento
// en bytes de la posición dentro de ella.
func lineaDe(texto string, pos int) (string, int) {
	byt, err := text.BytesDesdeUTF16(texto, pos)
	if err != nil {
		return "", 0
	}
	ini := strings.LastIndexByte(texto[:byt], '\n') + 1
	fin := strings.IndexByte(texto[byt:], '\n')
	if fin < 0 {
		fin = len(texto)
	} else {
		fin += byt
	}
	return texto[ini:fin], byt - ini
}
