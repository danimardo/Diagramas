package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"diagramas/internal/compare"
	"diagramas/internal/editing"
	"diagramas/internal/ids"
	"diagramas/internal/migrations"
	"diagramas/internal/policy"
	"diagramas/internal/recovery"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// ---- DTO ----

// CompararDTO pide una comparación. Con Base es a tres bandas: la
// importación original (base), el modelo local (Origen) y el catálogo actual
// (Destino).
type CompararDTO struct {
	ProyectoID string     `json:"proyectoId"`
	Origen     OrigenDTO  `json:"origen"`
	Destino    OrigenDTO  `json:"destino"`
	Base       *OrigenDTO `json:"base,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CompararDTO) UnmarshalJSON(d []byte) error {
	type alias CompararDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CompararDTO(a)
	return err
}

// DiferenciaCmpDTO es una diferencia estructural.
type DiferenciaCmpDTO struct {
	ID           string  `json:"id"`
	Tipo         string  `json:"tipo"`
	ElementoTipo string  `json:"elementoTipo"`
	Objeto       string  `json:"objeto"`
	Nombre       string  `json:"nombre"`
	Tabla        string  `json:"tabla,omitempty"`
	Aspecto      string  `json:"aspecto,omitempty"`
	ValorAntes   string  `json:"valorAntes,omitempty"`
	ValorDespues string  `json:"valorDespues,omitempty"`
	Destino      string  `json:"destino,omitempty"`
	Confianza    float64 `json:"confianza,omitempty"`
	Nivel        string  `json:"nivel,omitempty"`
	Estado       string  `json:"estado,omitempty"`
	Origen       string  `json:"origen,omitempty"`
	// AntesID es el identificador en el estado actual, si no es Objeto.
	AntesID string `json:"antesId,omitempty"`
}

// ConflictoDTO es un conflicto a tres bandas.
type ConflictoDTO struct {
	ID         string `json:"id"`
	Objeto     string `json:"objeto"`
	Aspecto    string `json:"aspecto"`
	Base       string `json:"base"`
	Local      string `json:"local"`
	Remoto     string `json:"remoto"`
	Resolucion string `json:"resolucion"`
	Manual     string `json:"manual,omitempty"`
}

// ParTipoDTO es la clase de un tipo entre motores.
type ParTipoDTO struct {
	Tabla       string `json:"tabla"`
	Columna     string `json:"columna"`
	TipoOrigen  string `json:"tipoOrigen"`
	TipoDestino string `json:"tipoDestino"`
	Clase       string `json:"clase"`
	Motivo      string `json:"motivo,omitempty"`
	Ambigua     bool   `json:"ambigua,omitempty"`
}

// ResumenOrigenDTO describe un origen comparado.
type ResumenOrigenDTO struct {
	Etiqueta    string `json:"etiqueta"`
	Motor       string `json:"motor,omitempty"`
	Version     string `json:"version,omitempty"`
	Instantanea string `json:"instantanea,omitempty"`
}

// ComparacionDTO es el resultado de comparar. El alcance es siempre la
// estructura (RF-062b).
type ComparacionDTO struct {
	ID             string             `json:"id"`
	Origen         ResumenOrigenDTO   `json:"origen"`
	Destino        ResumenOrigenDTO   `json:"destino"`
	Alcance        string             `json:"alcance"`
	Diferencias    []DiferenciaCmpDTO `json:"diferencias"`
	Conflictos     []ConflictoDTO     `json:"conflictos"`
	Tipos          []ParTipoDTO       `json:"tipos"`
	SoloOrigen     []string           `json:"soloOrigen"`
	SoloDestino    []string           `json:"soloDestino"`
	Recuento       map[string]int     `json:"recuento"`
	SinDiferencias bool               `json:"sinDiferencias"`
	Informe        string             `json:"informe,omitempty"`
	// Solo al comparar vistas: tablas que un filtro deja fuera de una de las
	// dos (no son altas ni bajas) y tablas que una vista nombra y el modelo ya
	// no tiene, de las que no se puede confirmar la causa (RF-062a, CA-062b).
	FueraDeVista []string `json:"fueraDeVista,omitempty"`
	SinConfirmar []string `json:"sinConfirmar,omitempty"`
	// NoComparados: aspectos que no se compararon porque un lado es un modelo
	// DBML; ninguna operación se deriva de ellos.
	NoComparados []string `json:"noComparados,omitempty"`
	// ResumenMigracion: a tres bandas, qué hará la migración con cada cambio.
	ResumenMigracion []ConsecuenciaDTO `json:"resumenMigracion,omitempty"`
	// Estructura comparada de cada lado (RF-062i).
	Estructura EstructuraDTO `json:"estructura"`
}

// ConsecuenciaDTO es lo que hará la migración con un cambio (RF-060a).
type ConsecuenciaDTO struct {
	ID           string `json:"id"`
	Objeto       string `json:"objeto"`
	Aspecto      string `json:"aspecto,omitempty"`
	Consecuencia string `json:"consecuencia"` // operacion, solo-modelo, pendiente o sin-operacion
	Motivo       string `json:"motivo,omitempty"`
}

// ResolverConflictosDTO resuelve conflictos, uno o varios (selección múltiple).
type ResolverConflictosDTO struct {
	ComparacionID string   `json:"comparacionId"`
	Conflictos    []string `json:"conflictos"`
	Resolucion    string   `json:"resolucion"`
	Manual        string   `json:"manual,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ResolverConflictosDTO) UnmarshalJSON(d []byte) error {
	type alias ResolverConflictosDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ResolverConflictosDTO(a)
	return err
}

// VistasDTO compara dos vistas del mismo modelo (RF-062a).
type VistasDTO struct {
	ProyectoID  string `json:"proyectoId"`
	DocumentoID string `json:"documentoId"`
	VistaA      string `json:"vistaA"`
	VistaB      string `json:"vistaB"`
	// Ruta, si se indica, recibe el informe comparativo.
	Ruta string `json:"ruta,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *VistasDTO) UnmarshalJSON(d []byte) error {
	type alias VistasDTO
	a, err := decodificar[alias](d, topeRef)
	*x = VistasDTO(a)
	return err
}

// CorrespondenciasDTO opera sobre las correspondencias de una comparación.
// Acciones: listar, confirmar, pendiente, enlazar (origen y destino) y
// excepcion (conjunto, origen y destino).
type CorrespondenciasDTO struct {
	ProyectoID    string `json:"proyectoId"`
	ComparacionID string `json:"comparacionId"`
	Accion        string `json:"accion"`
	DiferenciaID  string `json:"diferenciaId,omitempty"`
	Origen        string `json:"origen,omitempty"`
	Destino       string `json:"destino,omitempty"`
	ConjuntoID    string `json:"conjuntoId,omitempty"`
	// Nombre y Ubicacion (proyecto o biblioteca), con «guardar».
	Nombre    string `json:"nombre,omitempty"`
	Ubicacion string `json:"ubicacion,omitempty"`
	// Origenes en conflicto que la persona acepta cambiar, con «aplicar»;
	// Simular muestra el efecto sin cambiar nada.
	Origenes []string `json:"origenes,omitempty"`
	Simular  bool     `json:"simular,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CorrespondenciasDTO) UnmarshalJSON(d []byte) error {
	type alias CorrespondenciasDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CorrespondenciasDTO(a)
	return err
}

// ExtremoCorrDTO es un extremo de una correspondencia.
type ExtremoCorrDTO struct {
	Nombre string `json:"nombre"`
	Huella string `json:"huella"`
}

// CorrespondenciaDTO es una correspondencia.
type CorrespondenciaDTO struct {
	DiferenciaID string         `json:"diferenciaId,omitempty"`
	Origen       ExtremoCorrDTO `json:"origen"`
	Destino      ExtremoCorrDTO `json:"destino"`
	Confianza    float64        `json:"confianza"`
	Nivel        string         `json:"nivel"`
	Estado       string         `json:"estado"`
	// Marcada: se propone ya marcada (desde 0,85).
	Marcada bool `json:"marcada,omitempty"`
}

// ConjuntoDTO es un conjunto de correspondencias.
type ConjuntoDTO struct {
	ID               string               `json:"id"`
	Nombre           string               `json:"nombre"`
	Ubicacion        string               `json:"ubicacion"`
	Modo             string               `json:"modo"`
	Version          int                  `json:"version"`
	Correspondencias []CorrespondenciaDTO `json:"correspondencias"`
	Excepciones      []CorrespondenciaDTO `json:"excepciones"`
	Cambios          []CambioConjuntoDTO  `json:"cambios"`
}

// CambioConjuntoDTO es un cambio disponible de la biblioteca.
type CambioConjuntoDTO struct {
	Origen    string `json:"origen"`
	Actual    string `json:"actual,omitempty"`
	Nuevo     string `json:"nuevo,omitempty"`
	Conflicto bool   `json:"conflicto"`
}

// CorrespondenciasResultadoDTO es el resultado de Correspondencias.
type CorrespondenciasResultadoDTO struct {
	Propuestas []CorrespondenciaDTO `json:"propuestas"`
	Conjuntos  []ConjuntoDTO        `json:"conjuntos"`
	// Aplicacion solo viene con la acción «aplicar».
	Aplicacion *AplicacionConjuntoDTO `json:"aplicacion,omitempty"`
}

// VincularDTO incorpora un conjunto de la biblioteca (copia o vínculo) o
// acepta los cambios elegidos de un vínculo.
type VincularDTO struct {
	ProyectoID string   `json:"proyectoId"`
	ConjuntoID string   `json:"conjuntoId"`
	Modo       string   `json:"modo"` // copia, vinculo o aceptar
	Origenes   []string `json:"origenes,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *VincularDTO) UnmarshalJSON(d []byte) error {
	type alias VincularDTO
	a, err := decodificar[alias](d, topeRef)
	*x = VincularDTO(a)
	return err
}

// PublicarDTO publica una excepción del proyecto en la biblioteca.
type PublicarDTO struct {
	ProyectoID string `json:"proyectoId"`
	ConjuntoID string `json:"conjuntoId"`
	Origen     string `json:"origen"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *PublicarDTO) UnmarshalJSON(d []byte) error {
	type alias PublicarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = PublicarDTO(a)
	return err
}

// ExportarConjuntoDTO exporta un conjunto sin credenciales.
type ExportarConjuntoDTO struct {
	ProyectoID string `json:"proyectoId"`
	ConjuntoID string `json:"conjuntoId"`
	Ruta       string `json:"ruta"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ExportarConjuntoDTO) UnmarshalJSON(d []byte) error {
	type alias ExportarConjuntoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ExportarConjuntoDTO(a)
	return err
}

// ImportarConjuntoDTO importa un conjunto y lo contrasta con una comparación.
type ImportarConjuntoDTO struct {
	ProyectoID    string `json:"proyectoId"`
	ComparacionID string `json:"comparacionId,omitempty"`
	Ruta          string `json:"ruta"`
	Ubicacion     string `json:"ubicacion"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ImportarConjuntoDTO) UnmarshalJSON(d []byte) error {
	type alias ImportarConjuntoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ImportarConjuntoDTO(a)
	return err
}

// ---- servicio ----

// ComparacionService compara esquemas y gestiona las correspondencias (015).
type ComparacionService struct {
	n *Nucleo
	d *Dependencias
	// ed propone, aplica y bloquea los cambios del modelo (RF-060b).
	ed *editing.Servicio
}

// NuevoComparacion crea el servicio.
func NuevoComparacion(d *Dependencias) *ComparacionService {
	n := nucleo(d)
	return &ComparacionService{n: n, d: d, ed: editing.NuevoServicio(editing.NuevoRegistro(), &almacenEdicion{n: n}, ids.Nuevo)}
}

func (s *ComparacionService) dep() (*DependenciasMigraciones, error) { return migracionesDe(s.d) }

func resumen(o OrigenLeido) ResumenOrigenDTO {
	r := ResumenOrigenDTO{Etiqueta: o.Etiqueta, Motor: string(o.Motor), Version: o.Version}
	if !o.Instante.IsZero() {
		r.Instantanea = o.Instante.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	return r
}

func (c *comparacionViva) dto(dm *DependenciasMigraciones) ComparacionDTO {
	r := ComparacionDTO{ID: c.ID, Origen: resumen(c.Origen), Destino: resumen(c.Destino), Alcance: compare.AlcanceEstructura,
		Diferencias: []DiferenciaCmpDTO{}, Conflictos: []ConflictoDTO{}, Tipos: []ParTipoDTO{}, SoloOrigen: []string{}, SoloDestino: []string{}, Recuento: map[string]int{}}
	if c.ModoTres {
		for _, x := range c.Tres.Cambios {
			dd := diferenciaCmpDTO(x.Diferencia)
			dd.Origen = x.Origen
			r.Diferencias = append(r.Diferencias, dd)
		}
		for _, x := range c.Tres.Conflictos {
			r.Conflictos = append(r.Conflictos, ConflictoDTO{ID: x.ID, Objeto: x.Objeto, Aspecto: x.Aspecto, Base: x.Base, Local: x.Local, Remoto: x.Remoto,
				Resolucion: string(x.Resolucion), Manual: x.ValorManual})
		}
		_, r.ResumenMigracion = c.objetivo()
		r.Estructura = EstructuraDTO{Antes: graficoDe(c.Remoto), Despues: graficoDe(c.Local)}
	} else {
		r.Estructura = EstructuraDTO{Antes: graficoDe(c.Destino.Instantanea), Despues: graficoDe(c.Origen.Instantanea)}
		for _, d := range c.Res.Diferencias {
			dd := diferenciaCmpDTO(d)
			if d.Tipo == diff.Renombrado {
				if c.Confirmados[d.ID] {
					dd.Estado = string(compare.EstadoConfirmada)
				} else {
					dd.Estado = string(compare.EstadoPendiente)
				}
			}
			r.Diferencias = append(r.Diferencias, dd)
		}
	}
	for _, d := range r.Diferencias {
		r.Recuento[d.Tipo]++
	}
	if c.Origen.Motor != "" && c.Destino.Motor != "" && c.Origen.Motor != c.Destino.Motor {
		if t, err := dm.tablas(); err == nil {
			m := compare.EntreMotores(c.Destino.Instantanea, c.Origen.Instantanea, c.Destino.Motor, c.Origen.Motor, t)
			for _, p := range m.Tipos {
				r.Tipos = append(r.Tipos, ParTipoDTO{Tabla: p.Tabla, Columna: p.Columna, TipoOrigen: p.TipoOrigen, TipoDestino: p.TipoDestino, Clase: string(p.Clase), Motivo: p.Motivo, Ambigua: p.Ambigua})
			}
			r.SoloOrigen, r.SoloDestino = append(r.SoloOrigen, m.SoloOrigen...), append(r.SoloDestino, m.SoloDestino...)
		}
	}
	if c.Origen.Modelo || c.Destino.Modelo {
		r.NoComparados = noComparadosModelo()
	}
	if v := c.Vistas; v != nil {
		// Las dos vistas salen del mismo modelo: no hay nada que advertir.
		r.NoComparados = nil
		r.Informe, r.FueraDeVista, r.SinConfirmar = v.Informe, v.Fuera, v.SinConfirmar
	}
	r.SinDiferencias = len(r.Diferencias) == 0 && len(r.Conflictos) == 0
	return r
}

func diferenciaCmpDTO(d diff.Diferencia) DiferenciaCmpDTO {
	e := d.Despues
	if e == nil {
		e = d.Antes
	}
	x := DiferenciaCmpDTO{ID: d.ID, Tipo: string(d.Tipo), ElementoTipo: d.ElementoTipo, Objeto: d.Objeto, Aspecto: d.Aspecto,
		ValorAntes: d.ValorAntes, ValorDespues: d.ValorDespues, Destino: d.Destino, Confianza: d.Confianza}
	if e != nil {
		x.Nombre, x.Tabla = e.Nombre, e.Padre
	}
	if d.Antes != nil && d.Antes.ID != d.Objeto {
		x.AntesID = d.Antes.ID
	}
	if d.Tipo == diff.Renombrado {
		x.Nivel = compare.Nivel(d.Confianza)
	}
	return x
}

// Comparar compara dos orígenes sobre el modelo común. Solo lee: nunca
// ejecuta SQL de migración (RF-062, RF-062b).
func (s *ComparacionService) Comparar(x CompararDTO) (ComparacionDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return ComparacionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ComparacionDTO{}, err
	}
	deImportacion := x.Base != nil && x.Base.Tipo == "importacion"
	if deImportacion {
		if err = comparableConImportacion(x); err != nil {
			return ComparacionDTO{}, err
		}
	}
	ctx := context.Background()
	o, err := dm.Origen(ctx, x.ProyectoID, x.Origen)
	if err != nil {
		return ComparacionDTO{}, err
	}
	d, err := dm.Origen(ctx, x.ProyectoID, x.Destino)
	if err != nil {
		return ComparacionDTO{}, err
	}
	for _, m := range []migrations.Motor{o.Motor, d.Motor} {
		if m != "" && !slices.Contains(sqlDialectos(), m) {
			return ComparacionDTO{}, validation.Nuevo(CodigoCmpMotorNoAdmitido, map[string]string{"motor": string(m)})
		}
	}
	c := &comparacionViva{ID: nuevoIDMig("cmp"), ProyectoID: x.ProyectoID, Origen: o, Destino: d, OrigenRef: x.Origen, DestinoRef: x.Destino,
		CrudoOrigen: o.Instantanea, CrudoDestino: d.Instantanea,
		Confirmados: map[string]bool{}, Vinculos: map[string]string{}, Creada: dm.ahora()}
	cob := diff.Cobertura{NoLeidas: append(slices.Clone(o.Cobertura.NoLeidas), d.Cobertura.NoLeidas...)}
	c.Cob = cob
	c.recalcular()
	if x.Base != nil {
		b, errB := dm.Origen(ctx, x.ProyectoID, *x.Base)
		if errB != nil {
			return ComparacionDTO{}, errB
		}
		// El «catálogo actual» es el de la conexión que se importó; comparar
		// con otra presentaría su estructura entera como cambios.
		local, remoto := o.Instantanea, c.Destino.Instantanea
		if deImportacion {
			if x.Destino.ConexionID != b.ConexionID {
				return ComparacionDTO{}, validation.Nuevo(CodigoCmpSinImportacion, nil)
			}
			if local, remoto, cob, err = s.ladosDeImportacion(ctx, b, o, d); err != nil {
				return ComparacionDTO{}, err
			}
		}
		c.ModoTres, c.Local, c.Remoto, c.Cob = true, local, remoto, cob
		c.Tres = compare.TresBandas(b.Instantanea, local, remoto, cob)
		// «Actualizar el modelo» solo vale sobre el texto que se ha comparado.
		if x.Origen.Tipo == "documento" {
			if texto, _, errT := textoComparable(ctx, s.n, x.ProyectoID, x.Origen); errT == nil {
				c.HuellaModelo = huellaTexto(texto)
			}
		}
	}
	dm.mu.Lock()
	dm.comparaciones[c.ID] = c
	dm.mu.Unlock()
	return c.dto(dm), nil
}

func sqlDialectos() []migrations.Motor {
	return []migrations.Motor{"postgres", "mssql", "mysql", "mariadb", "sqlite"}
}

func (s *ComparacionService) viva(dm *DependenciasMigraciones, id string) (*comparacionViva, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	c, ok := dm.comparaciones[id]
	if !ok {
		return nil, validation.Nuevo(CodigoCmpNoEncontrada, nil)
	}
	return c, nil
}

// Resolver fija la resolución de uno o varios conflictos a tres bandas.
func (s *ComparacionService) Resolver(x ResolverConflictosDTO) (ComparacionDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return ComparacionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ComparacionDTO{}, err
	}
	c, err := s.viva(dm, x.ComparacionID)
	if err != nil {
		return ComparacionDTO{}, err
	}
	dm.mu.Lock()
	err = c.Tres.Resolver(x.Conflictos, compare.Resolucion(x.Resolucion), x.Manual)
	dm.mu.Unlock()
	if err != nil {
		return ComparacionDTO{}, err
	}
	return c.dto(dm), nil
}

// CompararVistas compara solo la estructura de dos vistas guardadas del
// mismo modelo (RF-062a, RF-062b).
func (s *ComparacionService) CompararVistas(x VistasDTO) (ComparacionDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return ComparacionDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ComparacionDTO{}, err
	}
	ctx := context.Background()
	a, err := dm.Origen(ctx, x.ProyectoID, OrigenDTO{Tipo: "vista", DocumentoID: x.DocumentoID, VistaID: x.VistaA})
	if err != nil {
		return ComparacionDTO{}, err
	}
	b, err := dm.Origen(ctx, x.ProyectoID, OrigenDTO{Tipo: "vista", DocumentoID: x.DocumentoID, VistaID: x.VistaB})
	if err != nil {
		return ComparacionDTO{}, err
	}
	completo, err := dm.Origen(ctx, x.ProyectoID, OrigenDTO{Tipo: "documento", DocumentoID: x.DocumentoID})
	if err != nil {
		return ComparacionDTO{}, err
	}
	comunes, fuera, sinConfirmar := repartirTablas(completo.Instantanea, a.TablasVista, b.TablasVista)
	a.Instantanea, b.Instantanea = soloTablas(a.Instantanea, comunes), soloTablas(b.Instantanea, comunes)
	crudoA, crudoB := a.Instantanea, b.Instantanea
	b.Instantanea, a.Instantanea = completarLados(b.Instantanea, a.Instantanea, b.Modelo, a.Modelo, nil)
	v := compare.Vistas(a.Instantanea, b.Instantanea)
	c := &comparacionViva{CrudoOrigen: crudoB, CrudoDestino: crudoA, ID: nuevoIDMig("cmp"), ProyectoID: x.ProyectoID, Origen: b, Destino: a, Res: diff.Resultado{Diferencias: v.Diferencias},
		Confirmados: map[string]bool{}, Vinculos: map[string]string{}, Creada: dm.ahora()}
	c.Vistas = &datosVistas{Informe: v.Informe(), Fuera: fuera, SinConfirmar: sinConfirmar}
	for _, n := range fuera {
		c.Vistas.Informe += "- fuera-de-vista tabla " + n + "\n"
	}
	for _, n := range sinConfirmar {
		c.Vistas.Informe += "- sin-confirmar tabla " + n + "\n"
	}
	dm.mu.Lock()
	dm.comparaciones[c.ID] = c
	dm.mu.Unlock()
	r := c.dto(dm)
	if x.Ruta != "" {
		if err = s.n.exigir(policy.OpExportarCopia); err != nil {
			return ComparacionDTO{}, err
		}
		if !filepath.IsAbs(x.Ruta) {
			return ComparacionDTO{}, validation.Nuevo(CodigoMigRutaNoValida, nil)
		}
		if err = recovery.EscribirSeguro(x.Ruta, []byte(r.Informe)); err != nil {
			return ComparacionDTO{}, err
		}
	}
	return r, nil
}

// Correspondencias lista y decide las correspondencias de una comparación.
func (s *ComparacionService) Correspondencias(x CorrespondenciasDTO) (CorrespondenciasResultadoDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return CorrespondenciasResultadoDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return CorrespondenciasResultadoDTO{}, err
	}
	fallo := func(err error) (CorrespondenciasResultadoDTO, error) { return CorrespondenciasResultadoDTO{}, err }
	c, err := s.viva(dm, x.ComparacionID)
	if err != nil {
		return fallo(err)
	}
	r := CorrespondenciasResultadoDTO{Conjuntos: []ConjuntoDTO{}}
	switch x.Accion {
	case "listar":
	case "eliminar":
		err = s.eliminar(dm, x.ProyectoID, x.ConjuntoID)
	case "excepcionar":
		err = s.excepcionar(dm, x, c)
	case "guardar":
		dm.mu.Lock()
		cs := c.confirmadas()
		dm.mu.Unlock()
		err = s.guardar(dm, x, cs)
	case "aplicar":
		k, ok := s.buscar(dm, x.ProyectoID, x.ConjuntoID)
		if !ok {
			return fallo(validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "conjunto"}))
		}
		dm.mu.Lock()
		a := c.aplicar(k, x.Origenes, x.Simular)
		dm.mu.Unlock()
		r.Aplicacion = &a
	case "confirmar", "pendiente", "enlazar":
		dm.mu.Lock()
		err = decidir(c, x)
		dm.mu.Unlock()
	default:
		err = validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"campo": "accion"})
	}
	if err != nil {
		return fallo(err)
	}
	dm.mu.Lock()
	r.Propuestas = propuestas(c)
	dm.mu.Unlock()
	if cs, errC := s.conjuntos(dm, x.ProyectoID); errC == nil {
		r.Conjuntos = cs
	}
	return r, nil
}

// decidir confirma, deja pendiente o vincula. Requiere dm.mu tomado.
func decidir(c *comparacionViva, x CorrespondenciasDTO) error {
	if x.Accion == "enlazar" {
		return enlazar(c, x.Origen, x.Destino)
	}
	if !slices.ContainsFunc(c.Res.Diferencias, func(d diff.Diferencia) bool { return d.ID == x.DiferenciaID && d.Tipo == diff.Renombrado }) {
		return validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "diferencia"})
	}
	if x.Accion == "confirmar" {
		c.Confirmados[x.DiferenciaID] = true
	} else {
		desenlazar(c, x.DiferenciaID)
	}
	return nil
}

func propuestas(c *comparacionViva) []CorrespondenciaDTO {
	r := []CorrespondenciaDTO{}
	antes, despues := extremosDe(c.Destino.Instantanea), extremosDe(c.Origen.Instantanea)
	for _, d := range c.Res.Diferencias {
		if d.Tipo != diff.Renombrado {
			continue
		}
		estado := compare.EstadoPendiente
		if c.Confirmados[d.ID] {
			estado = compare.EstadoConfirmada
		} else if p := compare.Proponer(d.Confianza); p.Propuesta && !d.Ambigua {
			estado = compare.EstadoPropuesta
		}
		x := CorrespondenciaDTO{DiferenciaID: d.ID, Confianza: d.Confianza, Nivel: compare.Nivel(d.Confianza), Estado: string(estado),
			Marcada: compare.Proponer(d.Confianza).Marcada && !d.Ambigua}
		if d.Antes != nil {
			x.Origen = ExtremoCorrDTO(antes.extremo(*d.Antes))
		}
		if d.Despues != nil {
			x.Destino = ExtremoCorrDTO(despues.extremo(*d.Despues))
		}
		r = append(r, x)
	}
	return r
}

func huellaElemento(e diff.Elemento) string {
	claves := make([]string, 0, len(e.Propiedades))
	for k := range e.Propiedades {
		if k != diff.PropiedadPosicion {
			claves = append(claves, k)
		}
	}
	slices.Sort(claves)
	var b strings.Builder
	b.WriteString(e.Tipo)
	for _, k := range claves {
		b.WriteString("|" + k + "=" + e.Propiedades[k])
	}
	return b.String()
}

// ---- conjuntos de correspondencias ----

const carpetaConjuntos = "correspondencias"

func (s *ComparacionService) rutaBiblioteca(dm *DependenciasMigraciones, id string) string {
	return filepath.Join(dm.DirBiblioteca, id+".json")
}

func (s *ComparacionService) leerBiblioteca(dm *DependenciasMigraciones) []compare.Conjunto {
	var r []compare.Conjunto
	if dm.DirBiblioteca == "" {
		return r
	}
	ents, _ := os.ReadDir(dm.DirBiblioteca)
	for _, e := range ents {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		if datos, err := os.ReadFile(filepath.Join(dm.DirBiblioteca, e.Name())); err == nil {
			var c compare.Conjunto
			if validation.DecodificarEstricto(datos, &c, 4<<20) == nil && c.Validar() == nil && c.ID+".json" == e.Name() {
				r = append(r, c)
			}
		}
	}
	return r
}

func (s *ComparacionService) leerProyecto(proyectoID string) []compare.Conjunto {
	var r []compare.Conjunto
	p, err := s.n.proyecto(proyectoID)
	if err != nil {
		return r
	}
	ents, _ := os.ReadDir(filepath.Join(p.raiz, carpetaConjuntos))
	for _, e := range ents {
		if datos, err := os.ReadFile(filepath.Join(p.raiz, carpetaConjuntos, e.Name())); err == nil && filepath.Ext(e.Name()) == ".json" {
			var c compare.Conjunto
			if validation.DecodificarEstricto(datos, &c, 4<<20) == nil && c.Validar() == nil && c.ID+".json" == e.Name() {
				r = append(r, c)
			}
		}
	}
	return r
}

func (s *ComparacionService) conjuntos(dm *DependenciasMigraciones, proyectoID string) ([]ConjuntoDTO, error) {
	bib := s.leerBiblioteca(dm)
	r := []ConjuntoDTO{}
	for _, c := range s.leerProyecto(proyectoID) {
		x := conjuntoDTO(c)
		if c.Modo == compare.ModoVinculo {
			if i := slices.IndexFunc(bib, func(b compare.Conjunto) bool { return b.ID == c.Biblioteca }); i >= 0 {
				for _, cc := range compare.Diferencias(c, bib[i]) {
					cd := CambioConjuntoDTO{Origen: cc.Origen, Conflicto: cc.Conflicto}
					if cc.Actual != nil {
						cd.Actual = cc.Actual.Destino.Nombre
					}
					if cc.Nueva != nil {
						cd.Nuevo = cc.Nueva.Destino.Nombre
					}
					x.Cambios = append(x.Cambios, cd)
				}
			}
		}
		r = append(r, x)
	}
	for _, c := range bib {
		r = append(r, conjuntoDTO(c))
	}
	return r, nil
}

func corrDTO(c compare.Correspondencia) CorrespondenciaDTO {
	return CorrespondenciaDTO{Origen: ExtremoCorrDTO(c.Origen), Destino: ExtremoCorrDTO(c.Destino), Confianza: c.Confianza, Nivel: compare.Nivel(c.Confianza), Estado: string(c.Estado)}
}

func conjuntoDTO(c compare.Conjunto) ConjuntoDTO {
	x := ConjuntoDTO{ID: c.ID, Nombre: c.Nombre, Ubicacion: c.Ubicacion, Modo: c.Modo, Version: c.Version,
		Correspondencias: []CorrespondenciaDTO{}, Excepciones: []CorrespondenciaDTO{}, Cambios: []CambioConjuntoDTO{}}
	for _, k := range c.Correspondencias {
		x.Correspondencias = append(x.Correspondencias, corrDTO(k))
	}
	for _, k := range c.Excepciones {
		x.Excepciones = append(x.Excepciones, corrDTO(k))
	}
	return x
}

func (s *ComparacionService) guardarConjunto(dm *DependenciasMigraciones, proyectoID string, c compare.Conjunto) error {
	if err := c.Validar(); err != nil {
		return err
	}
	if c.Ubicacion == compare.UbicacionBiblioteca {
		if dm.DirBiblioteca == "" {
			return validation.Nuevo(CodigoCmpNoDisponible, map[string]string{"campo": "biblioteca"})
		}
		datos, _ := json.MarshalIndent(c, "", "  ")
		return recovery.EscribirSeguro(s.rutaBiblioteca(dm, c.ID), datos)
	}
	return s.n.guardarJSON(proyectoID, carpetaConjuntos, c.ID, c)
}

func (s *ComparacionService) buscar(dm *DependenciasMigraciones, proyectoID, id string) (compare.Conjunto, bool) {
	for _, c := range append(s.leerProyecto(proyectoID), s.leerBiblioteca(dm)...) {
		if c.ID == id {
			return c, true
		}
	}
	return compare.Conjunto{}, false
}

// Vincular incorpora un conjunto de la biblioteca como copia o como vínculo,
// o acepta cambios elegidos de un vínculo (modo «aceptar», RF-062f). Un
// conflicto con una excepción local exige elegir el origen expresamente.
func (s *ComparacionService) Vincular(x VincularDTO) (ConjuntoDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return ConjuntoDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ConjuntoDTO{}, err
	}
	c, ok := s.buscar(dm, x.ProyectoID, x.ConjuntoID)
	if !ok {
		return ConjuntoDTO{}, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "conjunto"})
	}
	var r compare.Conjunto
	switch x.Modo {
	case compare.ModoCopia:
		r = compare.Copiar(c)
	case compare.ModoVinculo:
		r = compare.Vincular(c)
	case "aceptar":
		bib, ok := s.buscar(dm, x.ProyectoID, c.Biblioteca)
		if !ok {
			return ConjuntoDTO{}, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "biblioteca"})
		}
		if err = compare.Aceptar(&c, bib, x.Origenes); err != nil {
			return ConjuntoDTO{}, err
		}
		r = c
	default:
		return ConjuntoDTO{}, validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"campo": "modo"})
	}
	if err = s.guardarConjunto(dm, x.ProyectoID, r); err != nil {
		return ConjuntoDTO{}, err
	}
	return conjuntoDTO(r), nil
}

// Publicar lleva una excepción del proyecto a la biblioteca: una acción
// separada que nunca ocurre sola (RF-ACL-068).
func (s *ComparacionService) Publicar(x PublicarDTO) (ConjuntoDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return ConjuntoDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ConjuntoDTO{}, err
	}
	p, ok := s.buscar(dm, x.ProyectoID, x.ConjuntoID)
	if !ok || p.Biblioteca == "" {
		return ConjuntoDTO{}, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "conjunto"})
	}
	b, ok := s.buscar(dm, x.ProyectoID, p.Biblioteca)
	i := slices.IndexFunc(p.Excepciones, func(e compare.Correspondencia) bool { return e.Origen.Nombre == x.Origen })
	if !ok || i < 0 {
		return ConjuntoDTO{}, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "excepcion"})
	}
	compare.Publicar(&b, p.Excepciones[i])
	if err = s.guardarConjunto(dm, x.ProyectoID, b); err != nil {
		return ConjuntoDTO{}, err
	}
	return conjuntoDTO(b), nil
}

// Exportar escribe un conjunto, sin credenciales ni datos de conexión.
func (s *ComparacionService) Exportar(x ExportarConjuntoDTO) error {
	fin, err := s.n.iniciarTrabajo(policy.OpExportarCopia)
	if err != nil {
		return err
	}
	defer fin()
	dm, err := s.dep()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(x.Ruta) {
		return validation.Nuevo(CodigoMigRutaNoValida, nil)
	}
	c, ok := s.buscar(dm, x.ProyectoID, x.ConjuntoID)
	if !ok {
		return validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "conjunto"})
	}
	datos, err := compare.Exportar(c)
	if err != nil {
		return err
	}
	return recovery.EscribirSeguro(x.Ruta, datos)
}

// Importar lee un conjunto exportado. Los extremos con el mismo nombre y la
// misma huella que en la comparación se reconocen; los demás quedan
// pendientes y no se aplican (CA-129).
func (s *ComparacionService) Importar(x ImportarConjuntoDTO) (ConjuntoDTO, error) {
	if err := s.n.exigir(policy.OpComparar); err != nil {
		return ConjuntoDTO{}, err
	}
	dm, err := s.dep()
	if err != nil {
		return ConjuntoDTO{}, err
	}
	if !filepath.IsAbs(x.Ruta) {
		return ConjuntoDTO{}, validation.Nuevo(CodigoMigRutaNoValida, nil)
	}
	datos, err := os.ReadFile(x.Ruta)
	if err != nil {
		return ConjuntoDTO{}, validation.Nuevo(CodigoMigRutaNoValida, nil)
	}
	actuales := map[string][]string{}
	if x.ComparacionID != "" {
		if c, errC := s.viva(dm, x.ComparacionID); errC == nil {
			for _, o := range []OrigenLeido{c.Origen, c.Destino} {
				xs := extremosDe(o.Instantanea)
				for nombre, e := range xs.porNombre {
					actuales[nombre] = append(actuales[nombre], xs.huella(e))
				}
			}
		}
	}
	c, err := compare.Importar(datos, actuales)
	if err != nil {
		return ConjuntoDTO{}, err
	}
	if x.Ubicacion == compare.UbicacionProyecto {
		c.Ubicacion = compare.UbicacionProyecto
	}
	// Nunca sustituye en silencio un conjunto que ya existe.
	if _, existe := s.buscar(dm, x.ProyectoID, c.ID); existe {
		c.ID = nuevoIDMig("cj")
	}
	if err = s.guardarConjunto(dm, x.ProyectoID, c); err != nil {
		return ConjuntoDTO{}, err
	}
	return conjuntoDTO(c), nil
}
