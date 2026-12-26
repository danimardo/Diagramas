package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/drawio"
	"diagramas/internal/interchange/importar"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/interchange/sql/dbmlcore"
	"diagramas/internal/interchange/sql/sqlite"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// Códigos propios de ImportacionService (011 contracts/servicios.md).
const (
	CodigoPropuestaCaducada  = "IMP-PROPUESTA-CADUCADA"
	CodigoImportacionRuta    = "IMP-RUTA-NO-VALIDA"
	CodigoEscenaNoDisponible = "EXP-ESCENA-NO-DISPONIBLE"
)

const (
	maxImportacionBytes = 16 << 20
	vidaPropuesta       = 30 * time.Minute
	maxPropuestas       = 8
	tiempoExportarDDL   = 30 * time.Second
	tiempoAnalizarSQL   = 2 * time.Minute
)

// AnalizarImportacionDTO: ruta absoluta elegida por la persona y dialecto
// opcional del SQL.
type AnalizarImportacionDTO struct {
	Ruta     string `json:"ruta"`
	Dialecto string `json:"dialecto,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AnalizarImportacionDTO) UnmarshalJSON(d []byte) error {
	type alias AnalizarImportacionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = AnalizarImportacionDTO(a)
	return err
}

// ObjetoImportacionDTO es un objeto de la propuesta.
type ObjetoImportacionDTO struct {
	ID           string   `json:"id"`
	Tipo         string   `json:"tipo"`
	Etiqueta     string   `json:"etiqueta"`
	Seleccionado bool     `json:"seleccionado"`
	Perdidas     []string `json:"perdidas"`
}

// SentenciaNoInterpretadaDTO es una sentencia fuera de alcance.
type SentenciaNoInterpretadaDTO struct {
	Linea int    `json:"linea"`
	Texto string `json:"texto"`
}

// IncidenciaImportacionDTO es un error o aviso sin contenido del usuario.
type IncidenciaImportacionDTO struct {
	Codigo     string            `json:"codigo"`
	Linea      int               `json:"linea,omitempty"`
	Parametros map[string]string `json:"parametros,omitempty"`
}

// ImportacionPropuestaDTO (data-model.md). No crea nada hasta confirmar.
type ImportacionPropuestaDTO struct {
	PropuestaID               string                       `json:"propuestaId"`
	Origen                    string                       `json:"origen"`
	Dialecto                  string                       `json:"dialecto,omitempty"`
	Objetos                   []ObjetoImportacionDTO       `json:"objetos"`
	SentenciasNoInterpretadas []SentenciaNoInterpretadaDTO `json:"sentenciasNoInterpretadas"`
	Errores                   []IncidenciaImportacionDTO   `json:"errores"`
	Avisos                    []IncidenciaImportacionDTO   `json:"avisos"`
}

// ConfirmarImportacionDTO: sin Seleccion se toman los preseleccionados.
// Destino queda reservado: el documento nuevo nace sin ruta, como en la
// conversión de 007, y se guarda con Guardar como.
type ConfirmarImportacionDTO struct {
	PropuestaID string   `json:"propuestaId"`
	Seleccion   []string `json:"seleccion,omitempty"`
	Destino     string   `json:"destino,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConfirmarImportacionDTO) UnmarshalJSON(d []byte) error {
	type alias ConfirmarImportacionDTO
	a, err := decodificar[alias](d, topeCambios)
	*x = ConfirmarImportacionDTO(a)
	return err
}

// ExportarDDLDTO pide el SQL de un documento DBML.
type ExportarDDLDTO struct {
	DocumentoID string `json:"documentoId"`
	Dialecto    string `json:"dialecto"`
	Ruta        string `json:"ruta"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ExportarDDLDTO) UnmarshalJSON(d []byte) error {
	type alias ExportarDDLDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ExportarDDLDTO(a)
	return err
}

// ExportarDrawioDTO pide el Draw.io de la escena vigente de un documento.
type ExportarDrawioDTO struct {
	DocumentoID string `json:"documentoId"`
	Ruta        string `json:"ruta"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ExportarDrawioDTO) UnmarshalJSON(d []byte) error {
	type alias ExportarDrawioDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ExportarDrawioDTO(a)
	return err
}

// AvisoDDLDTO es una construcción sin equivalente.
type AvisoDDLDTO struct {
	Codigo     string            `json:"codigo"`
	Parametros map[string]string `json:"parametros,omitempty"`
}

type propuestaGuardada struct {
	p      *importar.Propuesta
	creada time.Time
}

// ImportacionService adapta el caso de uso de importación y las
// exportaciones a DDL y Draw.io (011). Ninguna operación ejecuta SQL ni
// abre conexiones.
type ImportacionService struct {
	n       *Nucleo
	an      *dbml.Analizador
	motor   *dbmlcore.Motor
	version string

	mu         sync.Mutex
	propuestas map[string]propuestaGuardada
	ahora      func() time.Time
}

// NuevoImportacion crea el servicio.
func NuevoImportacion(d *Dependencias) *ImportacionService {
	s := &ImportacionService{n: nucleo(d), propuestas: map[string]propuestaGuardada{}, ahora: time.Now}
	if d != nil {
		s.an, s.motor, s.version = d.ModeloDBML, d.MotorSQL, d.Version
	}
	return s
}

func rutaImportacion() error { return validation.Nuevo(CodigoImportacionRuta, nil) }

func leerAcotado(ruta string) ([]byte, error) {
	if !filepath.IsAbs(ruta) {
		return nil, rutaImportacion()
	}
	f, err := os.Open(ruta) //nolint:gosec // archivo elegido por la persona en el diálogo nativo
	if err != nil {
		return nil, rutaImportacion()
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, maxImportacionBytes+1))
	if err != nil {
		return nil, rutaImportacion()
	}
	if len(datos) > maxImportacionBytes {
		return nil, validation.Nuevo(drawio.CodigoTopeSuperado, map[string]string{"campo": "bytes", "maximo": "16777216"})
	}
	return datos, nil
}

func incidencias(xs []importar.Incidencia) []IncidenciaImportacionDTO {
	out := make([]IncidenciaImportacionDTO, 0, len(xs))
	for _, x := range xs {
		out = append(out, IncidenciaImportacionDTO{Codigo: x.Codigo, Linea: x.Linea, Parametros: x.Parametros})
	}
	return out
}

// Analizar lee el archivo y devuelve la propuesta sin crear nada.
func (s *ImportacionService) Analizar(x AnalizarImportacionDTO) (ImportacionPropuestaDTO, error) {
	datos, err := leerAcotado(x.Ruta)
	if err != nil {
		return ImportacionPropuestaDTO{}, err
	}
	var mo importar.Motores
	if s.motor != nil && s.an != nil {
		mo = importar.Motores{SQL: s.motor, DBML: s.an}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoAnalizarSQL)
	defer cancelar()
	p, err := importar.AnalizarCon(ctx, filepath.Base(x.Ruta), datos, x.Dialecto, mo)
	if err != nil {
		return ImportacionPropuestaDTO{}, err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return ImportacionPropuestaDTO{}, err
	}
	out := ImportacionPropuestaDTO{PropuestaID: hex.EncodeToString(id[:]), Origen: string(p.Origen), Dialecto: string(p.Dialecto),
		Objetos: make([]ObjetoImportacionDTO, 0, len(p.Objetos)), SentenciasNoInterpretadas: []SentenciaNoInterpretadaDTO{},
		Errores: incidencias(p.Errores), Avisos: incidencias(p.Avisos)}
	for _, o := range p.Objetos {
		perdidas := o.Perdidas
		if perdidas == nil {
			perdidas = []string{}
		}
		out.Objetos = append(out.Objetos, ObjetoImportacionDTO{ID: o.ID, Tipo: o.Tipo, Etiqueta: o.Etiqueta, Seleccionado: o.Seleccionado, Perdidas: perdidas})
	}
	for _, n := range p.NoInterpretadas {
		out.SentenciasNoInterpretadas = append(out.SentenciasNoInterpretadas, SentenciaNoInterpretadaDTO(n))
	}
	s.guardar(out.PropuestaID, p)
	return out, nil
}

func (s *ImportacionService) guardar(id string, p *importar.Propuesta) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ahora := s.ahora()
	for k, v := range s.propuestas {
		if ahora.Sub(v.creada) > vidaPropuesta {
			delete(s.propuestas, k)
		}
	}
	for len(s.propuestas) >= maxPropuestas {
		var antigua string
		for k, v := range s.propuestas {
			if antigua == "" || v.creada.Before(s.propuestas[antigua].creada) {
				antigua = k
			}
		}
		delete(s.propuestas, antigua)
	}
	s.propuestas[id] = propuestaGuardada{p: p, creada: ahora}
}

func (s *ImportacionService) tomar(id string) (*importar.Propuesta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.propuestas[id]
	if !ok || s.ahora().Sub(g.creada) > vidaPropuesta {
		delete(s.propuestas, id)
		return nil, validation.Nuevo(CodigoPropuestaCaducada, nil)
	}
	return g.p, nil
}

// Confirmar crea un documento DBML nuevo, sin ruta, con los objetos
// elegidos. La propuesta se consume.
func (s *ImportacionService) Confirmar(x ConfirmarImportacionDTO) (DocumentoDTO, error) {
	if x.Destino != "" {
		return DocumentoDTO{}, rutaImportacion()
	}
	p, err := s.tomar(x.PropuestaID)
	if err != nil {
		return DocumentoDTO{}, err
	}
	texto, _, err := importar.Confirmar(p, x.Seleccion)
	if err != nil {
		return DocumentoDTO{}, err
	}
	docs := &DocumentosService{n: s.n}
	nuevo, err := docs.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		return DocumentoDTO{}, err
	}
	if _, err = docs.AplicarCambios(CambiosDTO{DocumentoID: nuevo.ID, RevisionBase: nuevo.Revision,
		Cambios: []CambioDTO{{Desde: 0, Hasta: 0, Texto: texto}}, Grupo: "importacion", Origen: string(documents.OrigenCodigo)}); err != nil {
		s.n.docs.Cerrar(nuevo.ID)
		return DocumentoDTO{}, err
	}
	s.mu.Lock()
	delete(s.propuestas, x.PropuestaID)
	s.mu.Unlock()
	i, err := s.n.docs.Instantanea(nuevo.ID)
	if err != nil {
		return DocumentoDTO{}, err
	}
	return docs.dto(i), nil
}

// escribirAtomico escribe en un temporal junto al destino y lo renombra; si
// algo falla, el destino anterior se conserva.
func escribirAtomico(ruta string, datos []byte) error {
	if !filepath.IsAbs(ruta) {
		return rutaImportacion()
	}
	dir := filepath.Dir(ruta)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return rutaImportacion()
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(ruta)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(datos)
	if errC := f.Close(); err == nil {
		err = errC
	}
	if err == nil {
		err = os.Rename(tmp, ruta)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

// emisores devuelve los emisores disponibles: SQLite es propio y el resto
// llega con el motor de @dbml/core.
func (s *ImportacionService) emisores() map[sql.Dialecto]ddl.Emisor {
	m := map[sql.Dialecto]ddl.Emisor{sql.SQLite: sqlite.Emisor{}}
	if s.motor != nil {
		for _, d := range []sql.Dialecto{sql.PostgreSQL, sql.SQLServer, sql.MySQL, sql.MariaDB} {
			m[d] = s.motor.Emisor(d)
		}
	}
	return m
}

// ExportarDDL escribe el SQL del documento DBML.
func (s *ImportacionService) ExportarDDL(x ExportarDDLDTO) ([]AvisoDDLDTO, error) {
	fin, err := s.n.iniciarTrabajo(policy.OpExportarCopia)
	if err != nil {
		return nil, err
	}
	defer fin()
	if !filepath.IsAbs(x.Ruta) {
		return nil, rutaImportacion()
	}
	if s.an == nil {
		return nil, validation.Nuevo(diagrams.CodigoLenguajeNoAdmitido, map[string]string{"lenguaje": string(diagrams.LenguajeDBML)})
	}
	i, err := s.n.docs.Instantanea(x.DocumentoID)
	if err != nil {
		return nil, err
	}
	if i.Tipo != "dbml" {
		return nil, validation.Nuevo(documents.CodigoTipoNoAdmitido, nil)
	}
	emisores := s.emisores()
	if _, ok := emisores[sql.Dialecto(x.Dialecto)]; !ok {
		return nil, validation.Nuevo(ddl.CodigoDialectoNoAdmitido, map[string]string{"dialecto": ddl.Comentario(x.Dialecto)})
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoExportarDDL)
	defer cancelar()
	m, _, err := s.an.Analizar(ctx, i.Texto)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, validation.Nuevo("DBML-SINTAXIS", nil)
	}
	e, avisos := ddl.DesdeModelo(m)
	texto, mas, err := ddl.Exportar(e, sql.Dialecto(x.Dialecto), ddl.Cabecera{Documento: i.Nombre, Version: s.version}, emisores)
	if err != nil {
		return nil, err
	}
	if err := escribirAtomico(x.Ruta, []byte(texto)); err != nil {
		return nil, escrituraError(err)
	}
	out := []AvisoDDLDTO{}
	for _, a := range append(avisos, mas...) {
		out = append(out, AvisoDDLDTO{Codigo: a.Codigo, Parametros: a.Parametros})
	}
	return out, nil
}

func escrituraError(err error) error {
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	if errors.Is(err, fs.ErrPermission) {
		return validation.Nuevo("EXP-ESCRITURA", map[string]string{"motivo": "permiso"})
	}
	return validation.Nuevo("EXP-ESCRITURA", nil)
}

// ExportarDrawio escribe la escena vigente del documento como Draw.io y
// devuelve las pérdidas declaradas.
func (s *ImportacionService) ExportarDrawio(x ExportarDrawioDTO) ([]string, error) {
	fin, err := s.n.iniciarTrabajo(policy.OpExportarCopia)
	if err != nil {
		return nil, err
	}
	defer fin()
	if !filepath.IsAbs(x.Ruta) {
		return nil, rutaImportacion()
	}
	i, err := s.n.docs.Instantanea(x.DocumentoID)
	if err != nil {
		return nil, err
	}
	var e *diagrams.Escena
	if s.n.escenas != nil {
		e = s.n.escenas.Escena(x.DocumentoID)
	}
	if e == nil || e.Revision != i.Revision {
		return nil, validation.Nuevo(CodigoEscenaNoDisponible, nil)
	}
	datos, perdidas, err := drawio.Exportar(*e, drawio.OpcionesExportar{Nombre: i.Nombre})
	if err != nil {
		return nil, err
	}
	if err := escribirAtomico(x.Ruta, datos); err != nil {
		return nil, escrituraError(err)
	}
	if perdidas == nil {
		perdidas = []string{}
	}
	return perdidas, nil
}
