package services

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"diagramas/internal/policy"
	"diagramas/internal/styles"
	"diagramas/internal/validation"
)

// Estilos con nombre y reglas del proyecto (005 RF-043a y RF-044a). Viven en
// estilos/estilos.json, dentro del proyecto, para viajar con la carpeta o el
// paquete. Un documento sin proyecto usa los de su complemento (RF-045).
const (
	carpetaEstilos  = "estilos"
	archivoEstilos  = "estilos.json"
	formatoEstilos  = "diagramas.estilos"
	maxBytesEstilos = 256 << 10
	// Las reglas del proyecto van detrás de las del documento.
	ordenReglasProyecto = 1 << 20
)

// ReglaEstiloDTO es una regla del conjunto de estilos; su posición en la
// lista es su precedencia.
type ReglaEstiloDTO struct {
	Campo  string `json:"campo"`
	Nombre string `json:"nombre,omitempty"`
	Valor  string `json:"valor"`
	Estilo string `json:"estilo"`
}

// EstilosDTO es el conjunto editable de estilos y reglas de un documento:
// el del proyecto o, sin proyecto, el de su complemento.
type EstilosDTO struct {
	Ambito      string           `json:"ambito"`
	Huella      string           `json:"huella"`
	SoloLectura bool             `json:"soloLectura"`
	Estilos     []EstiloDTO      `json:"estilos"`
	Reglas      []ReglaEstiloDTO `json:"reglas"`
}

// GuardarEstilosDTO sustituye el conjunto entero.
type GuardarEstilosDTO struct {
	DocumentoID string           `json:"documentoId"`
	Huella      string           `json:"huella"`
	Estilos     []EstiloDTO      `json:"estilos"`
	Reglas      []ReglaEstiloDTO `json:"reglas"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *GuardarEstilosDTO) UnmarshalJSON(d []byte) error {
	type alias GuardarEstilosDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = GuardarEstilosDTO(a)
	return err
}

type conjuntoEstilos struct {
	estilos []EstiloDTO
	reglas  []ReglaEstiloDTO
}

type conjuntoJSON struct {
	Formato string           `json:"formato"`
	Version int              `json:"version"`
	Estilos []EstiloDTO      `json:"estilos"`
	Reglas  []ReglaEstiloDTO `json:"reglas"`
}

func (c conjuntoEstilos) json() ([]byte, error) {
	v := conjuntoJSON{Formato: formatoEstilos, Version: 1, Estilos: c.estilos, Reglas: c.reglas}
	if v.Estilos == nil {
		v.Estilos = []EstiloDTO{}
	}
	if v.Reglas == nil {
		v.Reglas = []ReglaEstiloDTO{}
	}
	return json.MarshalIndent(v, "", "  ")
}

func (c conjuntoEstilos) huella() string {
	d, err := c.json()
	if err != nil {
		return ""
	}
	s := sha256.Sum256(d)
	return hex.EncodeToString(s[:])
}

// leerConjunto decodifica el archivo del proyecto, que no es de fiar: campos
// estrictos y topes. Los valores se filtran además al resolver.
func leerConjunto(datos []byte) (conjuntoEstilos, error) {
	var v conjuntoJSON
	d := json.NewDecoder(bytes.NewReader(datos))
	d.DisallowUnknownFields()
	if d.Decode(&v) != nil || d.Decode(&struct{}{}) != io.EOF || v.Formato != formatoEstilos || v.Version != 1 {
		return conjuntoEstilos{}, ilegible("estilos")
	}
	c := conjuntoEstilos{estilos: v.Estilos, reglas: v.Reglas}
	if len(c.estilos) > maxEstilosVisuales || len(c.reglas) > maxReglasVisuales {
		return conjuntoEstilos{}, ilegible("estilos")
	}
	for _, s := range c.estilos {
		if !reIDEstilo.MatchString(s.ID) || !textoVisual(s.Nombre, maxNombreEstilo) || len(s.Propiedades) > maxPropiedades {
			return conjuntoEstilos{}, ilegible("estilos")
		}
	}
	return c, nil
}

// validar comprueba un conjunto que llega de la interfaz.
func (c conjuntoEstilos) validar() error {
	if len(c.estilos) > maxEstilosVisuales {
		return solicitudVisualNoValida("estilos")
	}
	if len(c.reglas) > maxReglasVisuales {
		return solicitudVisualNoValida("reglas")
	}
	ids, nombres := map[string]bool{}, map[string]bool{}
	for i := range c.estilos {
		s := &c.estilos[i]
		if _, err := estiloVisual(s); err != nil {
			return err
		}
		nombre := strings.ToLower(strings.TrimSpace(s.Nombre))
		if nombre == "" || nombres[nombre] || ids[s.ID] {
			return solicitudVisualNoValida("nombre")
		}
		for _, p := range sortedKeys(s.Propiedades) {
			if !styles.ValorSeguro(p, s.Propiedades[p]) {
				return solicitudVisualNoValida("valor")
			}
		}
		ids[s.ID], nombres[nombre] = true, true
	}
	for _, r := range c.reglas {
		if !reglaValida(r) || !ids[r.Estilo] {
			return solicitudVisualNoValida("regla")
		}
	}
	return nil
}

func reglaValida(r ReglaEstiloDTO) bool {
	if !slices.Contains(camposRegla, r.Campo) || r.Valor == "" || !textoVisual(r.Valor, maxValorVisual) || !textoVisual(r.Nombre, maxValorVisual) {
		return false
	}
	return r.Campo != styles.CampoPropiedad || propiedadVisual(r.Nombre) == nil
}

// leerEstilosProyecto lee estilos/estilos.json sin salir de la raíz. Sin
// archivo, el conjunto está vacío.
func leerEstilosProyecto(raizProyecto string) (conjuntoEstilos, error) {
	raiz, err := os.OpenRoot(raizProyecto)
	if err != nil {
		return conjuntoEstilos{}, ilegible("estilos")
	}
	defer func() { _ = raiz.Close() }()
	ruta := carpetaEstilos + "/" + archivoEstilos
	st, err := raiz.Lstat(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return conjuntoEstilos{}, nil
	}
	if err != nil || !st.Mode().IsRegular() || st.Size() > maxBytesEstilos {
		return conjuntoEstilos{}, ilegible("estilos")
	}
	datos, err := raiz.ReadFile(ruta)
	if err != nil {
		return conjuntoEstilos{}, ilegible("estilos")
	}
	return leerConjunto(datos)
}

// combinar añade a las capas del documento los estilos y reglas del proyecto.
// Las reglas del documento preceden a las del proyecto.
func combinar(e *estadoVisual, p conjuntoEstilos) styles.Contexto {
	estilos := maps.Clone(e.estilos)
	if estilos == nil {
		estilos = map[string]styles.Estilo{}
	}
	for _, s := range p.estilos {
		estilos[s.ID] = styles.Estilo{ID: s.ID, Nombre: s.Nombre, Propiedades: s.Propiedades}
	}
	reglas := slices.Clone(e.reglas)
	sort.SliceStable(reglas, func(i, j int) bool { return reglas[i].Orden < reglas[j].Orden })
	for i := range reglas {
		reglas[i].Orden = i
	}
	for i, r := range p.reglas {
		reglas = append(reglas, styles.Regla{Orden: ordenReglasProyecto + i,
			Condicion: styles.Condicion{Campo: r.Campo, Nombre: r.Nombre, Valor: r.Valor}, Estilo: r.Estilo})
	}
	return styles.Contexto{Reglas: reglas, Estilos: estilos, Tema: temaBase}
}

// delDocumento es el conjunto guardado en el complemento de un documento.
func delDocumento(e *estadoVisual) conjuntoEstilos {
	var c conjuntoEstilos
	for _, id := range sortedKeys(e.estilos) {
		s := e.estilos[id]
		c.estilos = append(c.estilos, EstiloDTO{ID: s.ID, Nombre: s.Nombre, Propiedades: maps.Clone(s.Propiedades)})
	}
	reglas := slices.Clone(e.reglas)
	sort.SliceStable(reglas, func(i, j int) bool { return reglas[i].Orden < reglas[j].Orden })
	for _, r := range reglas {
		c.reglas = append(c.reglas, ReglaEstiloDTO{Campo: r.Condicion.Campo, Nombre: r.Condicion.Nombre, Valor: r.Condicion.Valor, Estilo: r.Estilo})
	}
	return c
}

func estilosDTO(ambito string, c conjuntoEstilos) EstilosDTO {
	out := EstilosDTO{Ambito: ambito, Huella: c.huella(), Estilos: []EstiloDTO{}, Reglas: []ReglaEstiloDTO{}}
	out.Estilos = append(out.Estilos, c.estilos...)
	out.Reglas = append(out.Reglas, c.reglas...)
	return out
}

// Estilos devuelve el conjunto de estilos y reglas que rige el documento.
func (s *ComplementoService) Estilos(r RefComplementoDTO) (EstilosDTO, error) {
	s.a.mu.Lock()
	defer s.a.mu.Unlock()
	dv, err := s.n.visualDocumento(s.a, r.DocumentoID)
	if err != nil {
		return EstilosDTO{}, err
	}
	var out EstilosDTO
	if p := s.n.proyectoDe(r.DocumentoID); p != nil {
		c, err := leerEstilosProyecto(p.raiz)
		if err != nil {
			return EstilosDTO{}, err
		}
		out = estilosDTO("proyecto", c)
	} else {
		out = estilosDTO("documento", delDocumento(dv.estado))
	}
	out.SoloLectura = s.n.editable(r.DocumentoID) != nil
	return out, nil
}

// GuardarEstilos sustituye el conjunto entero: crear, renombrar, borrar y
// reordenar son el mismo camino. La huella evita pisar un cambio ajeno.
func (s *ComplementoService) GuardarEstilos(x GuardarEstilosDTO) (EstilosDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return EstilosDTO{}, err
	}
	s.a.mu.Lock()
	defer s.a.mu.Unlock()
	dv, err := s.n.visualDocumento(s.a, x.DocumentoID)
	if err != nil {
		return EstilosDTO{}, err
	}
	if err = s.n.editable(x.DocumentoID); err != nil {
		return EstilosDTO{}, err
	}
	p := s.n.proyectoDe(x.DocumentoID)
	var vigente conjuntoEstilos
	if p != nil {
		if vigente, err = leerEstilosProyecto(p.raiz); err != nil {
			return EstilosDTO{}, err
		}
	} else {
		vigente = delDocumento(dv.estado)
	}
	if x.Huella != vigente.huella() {
		return EstilosDTO{}, validation.Nuevo(CodigoComplementoRevisionObsoleta, nil)
	}
	nuevo := conjuntoEstilos{estilos: x.Estilos, reglas: x.Reglas}
	if err = nuevo.validar(); err != nil {
		return EstilosDTO{}, err
	}
	if p == nil {
		return s.guardarEnDocumento(x.DocumentoID, dv, nuevo)
	}
	if err = s.escribirEstilos(p, nuevo); err != nil {
		return EstilosDTO{}, err
	}
	// Los lienzos abiertos del proyecto vuelven a resolver sus estilos.
	for id, otro := range s.a.docs {
		if s.n.proyectoDe(id) == p {
			otro.estado.revision++
			s.n.emitir(EventoComplementoCambio, ComplementoCambioDTO{DocumentoID: id, RevisionVisual: otro.estado.revision})
		}
	}
	return estilosDTO("proyecto", nuevo), nil
}

func (s *ComplementoService) escribirEstilos(p *proyectoAbierto, c conjuntoEstilos) error {
	datos, err := c.json()
	if err != nil || len(datos) > maxBytesEstilos {
		return solicitudVisualNoValida("estilos")
	}
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return validation.Nuevo(CodigoComplementoEscritura, nil)
	}
	defer func() { _ = raiz.Close() }()
	if err = raiz.Mkdir(carpetaEstilos, 0o750); err != nil && !errors.Is(err, os.ErrExist) {
		return validation.Nuevo(CodigoComplementoEscritura, nil)
	}
	// Ni la carpeta puede ser un enlace que saque la escritura del proyecto.
	if st, errL := raiz.Lstat(carpetaEstilos); errL != nil || !st.IsDir() {
		return validation.Nuevo(CodigoComplementoEscritura, nil)
	}
	if err = s.a.escribirComplemento(filepath.Join(p.raiz, carpetaEstilos, archivoEstilos), datos); err != nil {
		return err
	}
	return s.n.reempaquetar(p)
}

func (s *ComplementoService) guardarEnDocumento(docID string, dv *documentoVisual, c conjuntoEstilos) (EstilosDTO, error) {
	trabajo, err := dv.estado.copia()
	if err != nil {
		return EstilosDTO{}, err
	}
	trabajo.estilos = map[string]styles.Estilo{}
	for _, e := range c.estilos {
		trabajo.estilos[e.ID] = styles.Estilo{ID: e.ID, Nombre: e.Nombre, Propiedades: maps.Clone(e.Propiedades)}
	}
	trabajo.reglas = nil
	for i, r := range c.reglas {
		trabajo.reglas = append(trabajo.reglas, styles.Regla{Orden: i + 1, Condicion: styles.Condicion{Campo: r.Campo, Nombre: r.Nombre, Valor: r.Valor}, Estilo: r.Estilo})
	}
	for _, el := range trabajo.elementos {
		if _, ok := trabajo.estilos[el.estilo]; !ok {
			el.estilo = ""
		}
	}
	if _, err = s.a.confirmar(s.n, docID, dv, trabajo, "estilos"); err != nil {
		return EstilosDTO{}, err
	}
	return estilosDTO("documento", delDocumento(dv.estado)), nil
}
