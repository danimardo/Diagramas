package services

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"diagramas/internal/documents"
	"diagramas/internal/ids"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/recovery"
	"diagramas/internal/trust"
	"diagramas/internal/validation"
)

// Crear y ampliar proyectos (002, RF-020a a RF-020c).

const (
	topeLista        = 8 << 20
	maxIncorporados  = 500
	topeIncorporados = 1 << 20
)

// CrearProyectoDTO pide un proyecto nuevo en una carpeta vacía o inexistente.
type CrearProyectoDTO struct {
	Ruta   string `json:"ruta"`
	Nombre string `json:"nombre"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CrearProyectoDTO) UnmarshalJSON(d []byte) error {
	type alias CrearProyectoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CrearProyectoDTO(a)
	return err
}

// CandidatoDTO es un diagrama de una carpeta sin manifiesto.
type CandidatoDTO struct {
	Ruta string `json:"ruta"`
	Tipo string `json:"tipo"`
}

// OmitidoDTO es una entrada que no se incluirá y su motivo.
type OmitidoDTO struct {
	Ruta   string `json:"ruta"`
	Motivo string `json:"motivo"`
}

// InventarioDTO es lo que se mostraría antes de convertir una carpeta.
type InventarioDTO struct {
	Nombre     string         `json:"nombre"`
	Documentos []CandidatoDTO `json:"documentos"`
	Omitidos   []OmitidoDTO   `json:"omitidos"`
}

// CrearDesdeCarpetaDTO confirma la conversión con las rutas que se mostraron.
type CrearDesdeCarpetaDTO struct {
	Ruta       string   `json:"ruta"`
	Nombre     string   `json:"nombre"`
	Documentos []string `json:"documentos"`
	// Concesiones que la persona marcó; por omisión ninguna (RF-022).
	ConcederLectura   bool `json:"concederLectura,omitempty"`
	ConcederEscritura bool `json:"concederEscritura,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CrearDesdeCarpetaDTO) UnmarshalJSON(d []byte) error {
	type alias CrearDesdeCarpetaDTO
	a, err := decodificar[alias](d, topeLista)
	*x = CrearDesdeCarpetaDTO(a)
	return err
}

// IncorporadoDTO es un documento suelto y su ruta relativa en el proyecto.
type IncorporadoDTO struct {
	DocumentoID string `json:"documentoId"`
	Ruta        string `json:"ruta"`
	// Sobrescribir confirma pisar un archivo que no está en el manifiesto.
	Sobrescribir bool `json:"sobrescribir,omitempty"`
}

// IncorporarDTO añade documentos sueltos a un proyecto abierto.
type IncorporarDTO struct {
	ProyectoID string           `json:"proyectoId"`
	Documentos []IncorporadoDTO `json:"documentos"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *IncorporarDTO) UnmarshalJSON(d []byte) error {
	type alias IncorporarDTO
	a, err := decodificar[alias](d, topeIncorporados)
	*x = IncorporarDTO(a)
	return err
}

// SustitucionDTO dice qué documento del proyecto sustituye a cada suelto.
type SustitucionDTO struct {
	Anterior  string       `json:"anterior"`
	Documento DocumentoDTO `json:"documento"`
}

// IncorporacionDTO es el proyecto ampliado.
type IncorporacionDTO struct {
	Proyecto   ProyectoDTO      `json:"proyecto"`
	Documentos []SustitucionDTO `json:"documentos"`
}

// escribirManifiestoNuevo añade el manifiesto sin pisar uno existente.
func escribirManifiestoNuevo(raiz string, m *projects.Manifiesto) error {
	datos, err := m.Serializar()
	if err != nil {
		return err
	}
	ruta := filepath.Join(raiz, projects.ArchivoManifiesto)
	if _, err = os.Lstat(ruta); err == nil {
		return validation.Nuevo(projects.CodigoYaEsProyecto, nil)
	}
	if err = recovery.EscribirSeguro(ruta, datos); err != nil {
		return validation.Nuevo(documents.CodigoSinPermiso, map[string]string{"motivo": "escritura"})
	}
	return nil
}

// abrirPropio abre un proyecto vacío que la persona acaba de crear: no tiene
// contenido de terceros y queda con lectura y escritura (RF-022). Una carpeta
// convertida no pasa por aquí.
func (s *ProyectosService) abrirPropio(ctx context.Context, m *projects.Manifiesto, raiz string) (ProyectoDTO, error) {
	if err := s.n.confianza.Conceder(ctx, m.Proyecto.ID, trust.RecursoProyecto, trust.Permisos{Lectura: true, Escritura: true}); err != nil {
		s.n.degradado(err)
	}
	p, err := s.n.abrirCarpeta(ctx, raiz, abrirAvisando)
	if err != nil {
		return ProyectoDTO{}, err
	}
	return s.n.proyectoDTO(ctx, p)
}

// CrearProyecto crea el manifiesto en una carpeta vacía, o en una nueva dentro
// de una existente, y abre el proyecto.
func (s *ProyectosService) CrearProyecto(c CrearProyectoDTO) (ProyectoDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return ProyectoDTO{}, err
	}
	m, err := projects.NuevoManifiesto(c.Nombre)
	if err != nil {
		return ProyectoDTO{}, err
	}
	noValida := func(motivo string) (ProyectoDTO, error) {
		return ProyectoDTO{}, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": motivo})
	}
	if !filepath.IsAbs(c.Ruta) {
		return noValida("relativa")
	}
	raiz := filepath.Clean(c.Ruta)
	creada := false
	info, err := os.Stat(raiz)
	switch {
	case os.IsNotExist(err):
		if err = os.Mkdir(raiz, 0o750); err != nil {
			return noValida("carpeta")
		}
		creada = true
	case err != nil || !info.IsDir():
		return noValida("carpeta")
	default:
		lista, errLista := os.ReadDir(raiz)
		if errLista != nil {
			return noValida("lectura")
		}
		if len(lista) > 0 {
			return ProyectoDTO{}, validation.Nuevo(projects.CodigoCarpetaNoVacia, nil)
		}
	}
	if err = escribirManifiestoNuevo(raiz, m); err != nil {
		if creada {
			_ = os.Remove(raiz) // carpeta vacía que se acaba de crear
		}
		return ProyectoDTO{}, err
	}
	return s.abrirPropio(context.Background(), m, raiz)
}

// ExplorarCarpeta lista lo que incluiría la conversión. No escribe nada.
func (s *ProyectosService) ExplorarCarpeta(r RutaDTO) (InventarioDTO, error) {
	inv, err := projects.Inventariar(r.Ruta, tipoPorExtension, projects.TopesIniciales())
	if err != nil {
		return InventarioDTO{}, err
	}
	out := InventarioDTO{Nombre: filepath.Base(filepath.Clean(r.Ruta)), Documentos: []CandidatoDTO{}, Omitidos: []OmitidoDTO{}}
	for _, d := range inv.Documentos {
		out.Documentos = append(out.Documentos, CandidatoDTO{Ruta: d.Ruta, Tipo: d.Tipo})
	}
	for _, o := range inv.Omitidos {
		out.Omitidos = append(out.Omitidos, OmitidoDTO{Ruta: o.Ruta, Motivo: o.Motivo})
	}
	return out, nil
}

// CrearDesdeCarpeta convierte la carpeta en proyecto añadiendo solo el
// manifiesto, con las rutas que la persona vio y que siguen en el inventario.
// Su contenido puede ser de un tercero: se abre sin permisos, salvo los que
// la persona marque en el diálogo (RF-020b, RF-022).
func (s *ProyectosService) CrearDesdeCarpeta(c CrearDesdeCarpetaDTO) (ProyectoDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return ProyectoDTO{}, err
	}
	if c.ConcederEscritura && !c.ConcederLectura {
		return ProyectoDTO{}, validation.Nuevo(trust.CodigoPermisoNoValido, nil)
	}
	m, err := projects.NuevoManifiesto(c.Nombre)
	if err != nil {
		return ProyectoDTO{}, err
	}
	inv, err := projects.Inventariar(c.Ruta, tipoPorExtension, projects.TopesIniciales())
	if err != nil {
		return ProyectoDTO{}, err
	}
	cambiado := validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "cambiado"})
	tipos := make(map[string]string, len(inv.Documentos))
	for _, d := range inv.Documentos {
		tipos[d.Ruta] = d.Tipo
	}
	if len(c.Documentos) == 0 || len(c.Documentos) > len(tipos) {
		return ProyectoDTO{}, cambiado
	}
	for _, ruta := range c.Documentos {
		tipo, ok := tipos[ruta]
		if !ok {
			return ProyectoDTO{}, cambiado
		}
		delete(tipos, ruta) // una repetida ya no está
		m.Documentos = append(m.Documentos, projects.Documento{ID: ids.Nuevo(), Ruta: ruta, Tipo: tipo})
	}
	raiz := filepath.Clean(c.Ruta)
	if err = escribirManifiestoNuevo(raiz, m); err != nil {
		return ProyectoDTO{}, err
	}
	if c.ConcederLectura {
		permisos := trust.Permisos{Lectura: true, Escritura: c.ConcederEscritura}
		if err = s.n.confianza.Conceder(context.Background(), m.Proyecto.ID, trust.RecursoProyecto, permisos); err != nil {
			s.n.degradado(err) // se abre restringido; la persona puede revisar el acceso
		}
	}
	return s.AbrirCarpeta(RutaDTO{Ruta: raiz})
}

// escrito es un archivo que la incorporación ha tocado, para deshacerlo.
type escrito struct {
	ruta   string
	previo []byte // nil si no existía
}

func deshacerEscritos(lista []escrito) {
	for _, e := range slices.Backward(lista) {
		if e.previo == nil {
			_ = os.Remove(e.ruta) // creado por esta operación
		} else {
			_ = recovery.EscribirSeguro(e.ruta, e.previo)
		}
	}
}

func contenidoPrevio(ruta string) ([]byte, error) {
	f, err := os.Open(ruta) //nolint:gosec // destino validado dentro del proyecto
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // lectura
	tope := projects.TopesIniciales().BytesEntrada
	datos, err := io.ReadAll(io.LimitReader(f, tope+1))
	if err != nil || int64(len(datos)) > tope {
		return nil, validation.Nuevo(projects.CodigoTopeSuperado, map[string]string{"campo": "bytes-entrada"})
	}
	if datos == nil {
		datos = []byte{}
	}
	return datos, nil
}

type incorporacion struct {
	anterior, nuevo, destino string
	datos, previo            []byte
	enSitio                  bool // el suelto ya es el archivo de destino
}

// IncorporarDocumentos copia documentos sueltos (con o sin ruta) en un
// proyecto abierto y con escritura, y los sustituye por documentos del
// proyecto. Lo valida todo antes de escribir; el archivo original no cambia y
// no se pisa otro sin confirmación.
func (s *ProyectosService) IncorporarDocumentos(c IncorporarDTO) (IncorporacionDTO, error) {
	var out IncorporacionDTO
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return out, err
	}
	ctx := context.Background()
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return out, err
	}
	if motivo := s.n.motivoRestriccion(ctx, p); motivo != "" {
		return out, validation.Nuevo(documents.CodigoSoloLectura, map[string]string{"motivo": motivo})
	}
	if len(c.Documentos) == 0 || len(c.Documentos) > maxIncorporados {
		return out, validation.Nuevo(projects.CodigoTopeSuperado, map[string]string{"campo": "documentos"})
	}
	s.n.guardando.Lock()
	defer s.n.guardando.Unlock()
	if p.paquete != "" && huellaArchivo(p.paquete) != p.huellaPaquete {
		return out, validation.Nuevo(documents.CodigoConflicto, map[string]string{"motivo": "paquete"})
	}
	planes, m, err := s.n.planIncorporacion(p, c.Documentos)
	if err != nil {
		return out, err
	}
	datos, err := m.Serializar()
	if err != nil {
		return out, err
	}
	rutaManifiesto := filepath.Join(p.raiz, projects.ArchivoManifiesto)
	previo, err := contenidoPrevio(rutaManifiesto)
	if err != nil {
		return out, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	var hechos []escrito
	fallar := func(err error) (IncorporacionDTO, error) {
		deshacerEscritos(hechos)
		if _, ok := err.(*validation.Error); !ok { //nolint:errorlint // errores propios sin envolver
			err = validation.Nuevo(documents.CodigoSinPermiso, map[string]string{"motivo": "escritura"})
		}
		return IncorporacionDTO{}, err
	}
	for _, x := range planes {
		if x.enSitio {
			continue
		}
		if err = recovery.EscribirSeguro(x.destino, x.datos); err != nil {
			return fallar(err)
		}
		hechos = append(hechos, escrito{x.destino, x.previo})
	}
	// Las propiedades visuales acompañan al documento (RF-045).
	for _, x := range planes {
		visual := s.n.complementoParaIncorporar(x.anterior)
		if visual == nil {
			continue
		}
		lateral := projects.RutaComplemento(x.destino)
		antes, errPrevio := contenidoPrevio(lateral)
		if errPrevio != nil && !errors.Is(errPrevio, os.ErrNotExist) {
			return fallar(errPrevio)
		}
		if err = recovery.EscribirSeguro(lateral, visual); err != nil {
			return fallar(err)
		}
		hechos = append(hechos, escrito{lateral, antes})
	}
	if err = recovery.EscribirSeguro(rutaManifiesto, datos); err != nil {
		return fallar(err)
	}
	hechos = append(hechos, escrito{rutaManifiesto, previo})
	if err = s.n.reempaquetar(p); err != nil {
		return fallar(err)
	}
	s.n.mu.Lock()
	p.m = m
	s.n.mu.Unlock()

	// La referencia de importación acompaña al documento (014), antes de
	// cerrar el anterior.
	for _, x := range planes {
		s.n.seguirImportacion(ctx, x.anterior, x.nuevo)
	}
	for _, x := range planes {
		s.n.cerrar(x.anterior)
	}
	for _, x := range planes {
		inst, errAbrir := s.n.abrirDocumento(ctx, AbrirDTO{ProyectoID: p.id, DocumentoID: x.nuevo})
		if errAbrir != nil {
			return out, errAbrir
		}
		out.Documentos = append(out.Documentos, SustitucionDTO{Anterior: x.anterior, Documento: documentoDTO(inst, p.id)})
	}
	out.Proyecto, err = s.n.proyectoDTO(ctx, p)
	return out, err
}

// planIncorporacion valida la petición completa sin escribir y devuelve el
// manifiesto resultante.
func (n *Nucleo) planIncorporacion(p *proyectoAbierto, pedidos []IncorporadoDTO) ([]incorporacion, *projects.Manifiesto, error) {
	abiertos := map[string]string{} // ruta normalizada → documento
	for _, id := range n.docs.Abiertos() {
		if i, err := n.docs.Instantanea(id); err == nil && i.Ruta != "" {
			abiertos[claveDestino(i.Ruta)] = id
		}
	}
	copia := *p.m
	copia.Documentos = slices.Clone(p.m.Documentos)
	planes := make([]incorporacion, 0, len(pedidos))
	vistos := map[string]bool{}
	var existentes []string
	for _, d := range pedidos {
		inst, err := n.docs.Instantanea(d.DocumentoID)
		if err != nil {
			return nil, nil, err
		}
		if vistos[d.DocumentoID] || n.proyectoDe(d.DocumentoID) != nil {
			return nil, nil, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "ya-en-proyecto"})
		}
		vistos[d.DocumentoID] = true
		destino, existe, err := projects.Destino(p.raiz, d.Ruta, projects.TopesIniciales())
		if err != nil {
			return nil, nil, err
		}
		if tipoPorExtension(d.Ruta) != inst.Tipo {
			return nil, nil, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "extension"})
		}
		x := incorporacion{anterior: d.DocumentoID, destino: destino,
			enSitio: inst.Ruta != "" && claveDestino(inst.Ruta) == claveDestino(destino)}
		// Antes que el archivo abierto: una ruta del manifiesto responde PRY-DUPLICADO.
		if x.nuevo, err = copia.AgregarDocumento(d.Ruta, inst.Tipo, false); err != nil {
			return nil, nil, err
		}
		if otro, ok := abiertos[claveDestino(destino)]; ok && otro != d.DocumentoID {
			return nil, nil, validation.Nuevo(projects.CodigoRutaNoValida, map[string]string{"motivo": "abierto"})
		}
		switch {
		case x.enSitio:
			if inst.Estado != documents.Limpio || !existe {
				return nil, nil, validation.Nuevo(CodigoProyectoConCambios, nil)
			}
		default:
			if existe {
				if !d.Sobrescribir {
					existentes = append(existentes, d.Ruta)
					continue
				}
				if x.previo, err = contenidoPrevio(destino); err != nil {
					return nil, nil, err
				}
			}
			if x.datos, err = documents.BytesDeArchivo(inst.Tipo, inst.Texto); err != nil {
				return nil, nil, err
			}
		}
		planes = append(planes, x)
	}
	if len(existentes) > 0 {
		return nil, nil, validation.Nuevo(projects.CodigoDestinoExiste, map[string]string{"rutas": strings.Join(existentes, "|")})
	}
	return planes, &copia, nil
}
