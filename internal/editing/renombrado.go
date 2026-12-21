package editing

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// ClaseOcurrencia clasifica una ocurrencia del renombrado (R-004).
type ClaseOcurrencia string

// Clases de ocurrencia.
const (
	Inequivoca ClaseOcurrencia = "inequivoca"
	Ambigua    ClaseOcurrencia = "ambigua"
	TextoLibre ClaseOcurrencia = "texto-libre"
)

// Motivos de las ocurrencias ambiguas y de texto libre.
const (
	MotivoHomonimo     = "homonimo"
	MotivoOtroSimbolo  = "otro-simbolo"
	MotivoOtroLenguaje = "otro-lenguaje"
	MotivoComentario   = "comentario-o-cadena"
)

// maxContexto acota el contexto de una ocurrencia.
const maxContexto = 200

// Ocurrencia del nombre en un documento (data-model.md). Las ambiguas no se
// pueden seleccionar; solo las inequívocas se seleccionan por defecto.
type Ocurrencia struct {
	DocumentoID  string
	Rango        diagrams.Rango
	Clase        ClaseOcurrencia
	Seleccionada bool
	Motivo       string
	Contexto     string
	// Original es el texto de la ocurrencia en la fuente (con comillas si
	// las lleva) y Sustituto el que la reemplaza.
	Original  string
	Sustituto string
}

// Simbolo identifica lo que se renombra. Clave distingue homónimos (por
// ejemplo, esquema.tabla en DBML).
type Simbolo struct {
	Lenguaje diagrams.Lenguaje
	Tipo     string
	Nombre   string
	Clave    string
}

// Renombrador lo implementa un editor que sabe localizar las ocurrencias de
// un símbolo con su analizador (R-004). Sin él, el lenguaje no admite el
// renombrado con referencias y la interfaz usa la operación de etiqueta.
type Renombrador interface {
	// SimboloDe identifica el símbolo de un elemento de la escena.
	SimboloDe(ctx context.Context, f languages.Fuente, id diagrams.ID) (Simbolo, error)
	// Ocurrencias clasifica las apariciones del nombre en una fuente del
	// mismo lenguaje.
	Ocurrencias(ctx context.Context, f languages.Fuente, s Simbolo) ([]Ocurrencia, error)
	// Existe indica si la fuente ya define el nombre nuevo para ese símbolo.
	Existe(ctx context.Context, f languages.Fuente, s Simbolo, nombre string) (bool, error)
	// Sustituto escribe el nombre nuevo en lugar de una ocurrencia.
	Sustituto(s Simbolo, original, nombre string) string
	// Verificar comprueba que el texto resultante sigue siendo válido.
	Verificar(ctx context.Context, antes Documento, despues string) error
}

// Ambito lo implementa un almacén que conoce los documentos del proyecto de
// un documento. Sin él, el ámbito «proyecto» se reduce al documento.
type Ambito interface {
	// DocumentosDelProyecto devuelve los documentos que Leer puede entregar y
	// los que no se pudieron leer, que la propuesta informa.
	DocumentosDelProyecto(documentoID string) ([]string, []NoLeido, error)
}

// NoLeido es un documento del proyecto que no se pudo revisar: puede tener
// referencias que el renombrado no actualiza.
type NoLeido struct {
	DocumentoID string
	Motivo      string
}

func nombreNuevoValido(n string) bool {
	return n != "" && len(n) <= diagrams.MaxParametro && !strings.ContainsFunc(n, unicode.IsControl)
}

// contexto devuelve la línea de la ocurrencia, recortada.
func contexto(f string, i int) string {
	a := strings.LastIndexByte(f[:i], '\n') + 1
	b := strings.IndexByte(f[i:], '\n')
	if b < 0 {
		b = len(f)
	} else {
		b += i
	}
	l := strings.TrimSpace(f[a:b])
	if len(l) > maxContexto {
		n := maxContexto
		for n > 0 && !utf8RuneStart(l[n]) {
			n--
		}
		l = l[:n]
	}
	return l
}

func utf8RuneStart(b byte) bool { return b&0xC0 != 0x80 }

// palabras devuelve los tramos en bytes donde aparece el nombre como
// palabra completa, distinguiendo mayúsculas.
func palabras(f, nombre string) [][2]int {
	if nombre == "" {
		return nil
	}
	re := regexp.MustCompile(`(?:^|[^\p{L}\p{N}_])(` + regexp.QuoteMeta(nombre) + `)(?:$|[^\p{L}\p{N}_])`)
	var out [][2]int
	desde := 0
	for desde <= len(f) {
		loc := re.FindStringSubmatchIndex(f[desde:])
		if loc == nil {
			break
		}
		out = append(out, [2]int{desde + loc[2], desde + loc[3]})
		desde += loc[3]
	}
	return out
}

// ocurrenciaEn crea una ocurrencia desde un tramo en bytes.
func ocurrenciaEn(f string, i, j int, c ClaseOcurrencia, motivo string) Ocurrencia {
	a, _ := text.UTF16DesdeBytes(f, i)
	b, _ := text.UTF16DesdeBytes(f, j)
	return Ocurrencia{Rango: diagrams.Rango{Desde: a, Hasta: b}, Clase: c, Motivo: motivo, Contexto: contexto(f, i), Original: f[i:j]}
}

// Renombrar propone un renombrado con las ocurrencias clasificadas de los
// documentos del ámbito (RF-049). Comprueba duplicados y no aplica nada.
func (s *Servicio) Renombrar(ctx context.Context, documentoID string, elementoID diagrams.ID, nombre string, proyecto bool) (Propuesta, error) {
	d, err := s.alm.Leer(documentoID)
	if err != nil {
		return Propuesta{}, err
	}
	e, ok := s.reg.Obtener(d.Lenguaje)
	if !ok {
		return Propuesta{}, noAdmitida(MotivoSinEditor)
	}
	rn, ok := e.(Renombrador)
	if !ok {
		return Propuesta{}, noAdmitida("renombrado-no-disponible")
	}
	nombre = strings.TrimSpace(nombre)
	if !nombreNuevoValido(nombre) {
		return Propuesta{}, noValida("nombre")
	}
	sim, err := rn.SimboloDe(ctx, fuenteDe(d), elementoID)
	if err != nil {
		return Propuesta{}, err
	}
	if nombre == sim.Nombre {
		return Propuesta{}, noValida("nombre")
	}
	ids := []string{documentoID}
	var noLeidos []NoLeido
	if a, ok := s.alm.(Ambito); ok && proyecto {
		otros, fuera, errAmbito := a.DocumentosDelProyecto(documentoID)
		if errAmbito != nil {
			return Propuesta{}, errAmbito
		}
		noLeidos = fuera
		for _, id := range otros {
			if id != documentoID {
				ids = append(ids, id)
			}
		}
	}
	p := &Propuesta{Operacion: "renombrar", Origen: OrigenRefactor, NoLeidos: noLeidos, revisiones: map[string]int64{}}
	docs := map[string]Documento{}
	for _, id := range ids {
		x, errLeer := s.alm.Leer(id)
		if errLeer != nil {
			return Propuesta{}, errLeer
		}
		docs[id] = x
		p.revisiones[id] = x.Revision
		occs, errOcc := s.ocurrenciasDe(ctx, rn, sim, x, nombre)
		if errOcc != nil {
			return Propuesta{}, errOcc
		}
		p.Ocurrencias = append(p.Ocurrencias, occs...)
	}
	p.verificar = func(ctx context.Context, d Documento, nuevo string) error {
		if d.Lenguaje != sim.Lenguaje {
			return nil
		}
		return rn.Verificar(ctx, d, nuevo)
	}
	cs, err := cambiosDeOcurrencias(p, nil)
	if err != nil {
		return Propuesta{}, err
	}
	conAmbiguas := slices.ContainsFunc(p.Ocurrencias, func(o Ocurrencia) bool { return o.Clase != Inequivoca })
	p.RequiereRevision = len(cs) > 1 || conAmbiguas || len(noLeidos) > 0
	for _, c := range cs {
		p.Documentos = append(p.Documentos, CambiosPropuestos{DocumentoID: c.DocumentoID, RevisionBase: c.RevisionBase, Cambios: c.Cambios,
			Diferencias: diferencias(docs[c.DocumentoID].Texto, c.Cambios)})
	}
	for _, g := range formarGrupos(cs) {
		s.evaluar(&g)
		p.Grupos = append(p.Grupos, g.GrupoCambios)
	}
	return s.guardar(p), nil
}

// ocurrenciasDe clasifica un documento: con el analizador si es del mismo
// lenguaje (y rechaza un nombre duplicado); si no, toda aparición es ambigua.
func (s *Servicio) ocurrenciasDe(ctx context.Context, rn Renombrador, sim Simbolo, d Documento, nombre string) ([]Ocurrencia, error) {
	var occs []Ocurrencia
	if d.Lenguaje == sim.Lenguaje {
		existe, err := rn.Existe(ctx, fuenteDe(d), sim, nombre)
		if err != nil {
			return nil, err
		}
		if existe {
			return nil, ambiguaDuplicado()
		}
		if occs, err = rn.Ocurrencias(ctx, fuenteDe(d), sim); err != nil {
			return nil, err
		}
	} else {
		for _, w := range palabras(d.Texto, sim.Nombre) {
			occs = append(occs, ocurrenciaEn(d.Texto, w[0], w[1], Ambigua, MotivoOtroLenguaje))
		}
	}
	for i := range occs {
		occs[i].DocumentoID = d.ID
		occs[i].Seleccionada = occs[i].Clase == Inequivoca
		if occs[i].Clase == TextoLibre {
			occs[i].Sustituto = nombre
		} else {
			occs[i].Sustituto = rn.Sustituto(sim, occs[i].Original, nombre)
		}
	}
	return occs, nil
}

// cambiosDeOcurrencias convierte la selección (por índice; vacía, la marcada
// por defecto) en cambios por documento. Los documentos con alguna
// ocurrencia inequívoca dependen entre sí: comparten la clave del símbolo.
func cambiosDeOcurrencias(p *Propuesta, sel []int) ([]CambioMasivo, error) {
	elegidas := map[int]bool{}
	if len(sel) == 0 {
		for i, o := range p.Ocurrencias {
			if o.Seleccionada {
				elegidas[i] = true
			}
		}
	}
	for _, i := range sel {
		if i < 0 || i >= len(p.Ocurrencias) || p.Ocurrencias[i].Clase == Ambigua {
			return nil, noValida("ocurrencias")
		}
		elegidas[i] = true
	}
	por := map[string]*CambioMasivo{}
	var orden []string
	for i, o := range p.Ocurrencias {
		if !elegidas[i] {
			continue
		}
		c, ok := por[o.DocumentoID]
		if !ok {
			c = &CambioMasivo{DocumentoID: o.DocumentoID, RevisionBase: p.revisionDe(o.DocumentoID)}
			por[o.DocumentoID] = c
			orden = append(orden, o.DocumentoID)
		}
		c.Cambios = append(c.Cambios, languages.Cambio{Desde: o.Rango.Desde, Hasta: o.Rango.Hasta, Texto: o.Sustituto})
		if o.Clase == Inequivoca && len(c.Claves) == 0 {
			c.Claves = []string{"simbolo"}
		}
	}
	if len(orden) == 0 {
		return nil, noValida("ocurrencias")
	}
	out := make([]CambioMasivo, 0, len(orden))
	for _, id := range orden {
		out = append(out, *por[id])
	}
	return out, nil
}

func ambiguaDuplicado() error { return validation.Nuevo(CodigoNombreDuplicado, nil) }
