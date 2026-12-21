package cli

import (
	"bytes"
	"context"
	"io"
	"slices"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting"
	"diagramas/internal/interchange/drawio"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

// Motores es lo que la CLI necesita de los motores de lenguaje (003, 006 a
// 009): la escena de una fuente y el modelo DBML. Lo implementa
// internal/composicion; las pruebas usan dobles o la composición real.
type Motores interface {
	Escena(ctx context.Context, l diagrams.Lenguaje, sintaxis, fuente string) (diagrams.ResultadoEscena, error)
	DBML(ctx context.Context, fuente string) (*dbml.Modelo, []diagrams.Diagnostico, error)
}

// Códigos de la exportación propia de la CLI.
const (
	CodigoEscenaNoDisponible = "CLI-ESCENA-NO-DISPONIBLE"
	CodigoMotorNoConectado   = "CLI-MOTOR-NO-CONECTADO"
)

// ExportadorBase añade al motor de imagen y documento de 011 (el puerto
// Siguiente) los formatos que 012 resuelve con lo que ya existe: «fuente»
// (la misma fuente, byte a byte) y «drawio» (la escena del documento). El
// resto (png, svg, pdf, jpeg, webp, markdown y html) los produce Siguiente;
// sin él, esos formatos no están disponibles y cada par queda fallido con
// CLI-FORMATO-NO-DISPONIBLE.
type ExportadorBase struct {
	Motores   Motores
	Siguiente Exportador
}

var propios = []string{"fuente", "drawio"}

// Version identifica a este exportador y al siguiente.
func (b ExportadorBase) Version() string {
	if b.Siguiente == nil {
		return "base-1"
	}
	return "base-1+" + b.Siguiente.Version()
}

// Formatos devuelve los propios y los del siguiente.
func (b ExportadorBase) Formatos() []string {
	fs := slices.Clone(propios)
	if b.Siguiente != nil {
		for _, f := range b.Siguiente.Formatos() {
			if !slices.Contains(fs, f) {
				fs = append(fs, f)
			}
		}
	}
	return fs
}

// Dependencias: los formatos propios no leen recursos vinculados.
func (b ExportadorBase) Dependencias(ctx context.Context, s Solicitud) (Dependencias, error) {
	if slices.Contains(propios, s.Formato) || b.Siguiente == nil {
		return Dependencias{Estilos: []byte("base-1")}, nil
	}
	return b.Siguiente.Dependencias(ctx, s)
}

func lenguajeDe(tipo string) (diagrams.Lenguaje, bool) {
	switch tipo {
	case "dbml":
		return diagrams.LenguajeDBML, true
	case "mermaid":
		return diagrams.LenguajeMermaid, true
	case "plantuml", "diagrams":
		return diagrams.LenguajeSecuencias, true
	case "bpmn":
		return diagrams.LenguajeBPMN, true
	}
	return "", false
}

// textoFuente es el texto con que se abre la fuente: un .bpmn en ISO-8859-1
// se decodifica como hace la capa de documentos (008 T016).
func textoFuente(d Documento) string {
	if d.Tipo != "bpmn" {
		return string(d.Fuente)
	}
	t, err := xmlsafe.Decodificar(d.Fuente)
	if err != nil || bytes.HasPrefix(d.Fuente, []byte{0xEF, 0xBB, 0xBF}) && t == string(d.Fuente[3:]) {
		return string(d.Fuente)
	}
	return t
}

// Generar escribe la salida.
func (b ExportadorBase) Generar(ctx context.Context, s Solicitud, w io.Writer) (exporting.Informe, error) {
	switch s.Formato {
	case "fuente":
		_, err := w.Write(s.Documento.Fuente)
		return exporting.Informe{}, err
	case "drawio":
		if b.Motores == nil {
			return exporting.Informe{}, validation.Nuevo(CodigoMotorNoConectado, nil)
		}
		l, ok := lenguajeDe(s.Documento.Tipo)
		if !ok {
			return exporting.Informe{}, validation.Nuevo(diagrams.CodigoLenguajeNoAdmitido, map[string]string{"lenguaje": s.Documento.Tipo})
		}
		r, err := b.Motores.Escena(ctx, l, diagrams.SintaxisDeTipo(s.Documento.Tipo), textoFuente(s.Documento))
		if err != nil {
			return exporting.Informe{}, err
		}
		if r.Escena == nil {
			return exporting.Informe{}, validation.Nuevo(CodigoEscenaNoDisponible, nil)
		}
		datos, perdidas, err := drawio.Exportar(*r.Escena, drawio.OpcionesExportar{Nombre: s.Documento.Nombre})
		if err != nil {
			return exporting.Informe{}, err
		}
		_, err = w.Write(datos)
		return exporting.Informe{Avisos: perdidas}, err
	}
	if b.Siguiente == nil {
		return exporting.Informe{}, validation.Nuevo(MotivoFormatoNoDisponible, nil)
	}
	return b.Siguiente.Generar(ctx, s, w)
}
