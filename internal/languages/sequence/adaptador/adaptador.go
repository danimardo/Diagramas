// Package adaptador une los tres analizadores y emisores de secuencias con
// los contratos del producto: el Motor de 003 y el Lenguaje de 004. Vive en
// un subpaquete para que el modelo (internal/languages/sequence) no dependa
// de las sintaxis que lo producen.
package adaptador

import (
	"context"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/sequence"
	seqdiagrams "diagramas/internal/languages/sequence/diagrams"
	"diagramas/internal/languages/sequence/mermaid"
	"diagramas/internal/languages/sequence/plantuml"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// CodigoSintaxisNoValida: sintaxis distinta de diagrams, mermaid y plantuml.
const CodigoSintaxisNoValida = "SEQ-SINTAXIS-NO-VALIDA"

// Info identifica el motor de secuencias (RF-103).
var Info = diagrams.MotorInfo{Nombre: "secuencias-go", Version: "1"}

// Analizar interpreta una fuente en la sintaxis dada.
func Analizar(fuente string, s sequence.Sintaxis) sequence.Resultado {
	switch s {
	case sequence.SintaxisMermaid:
		return mermaid.Analizar(fuente)
	case sequence.SintaxisPlantUML:
		return plantuml.Analizar(fuente)
	}
	return seqdiagrams.Analizar(fuente)
}

// Emitir escribe una secuencia en la sintaxis dada con sus avisos.
func Emitir(s *sequence.Secuencia, destino sequence.Sintaxis) (string, []sequence.Aviso) {
	switch destino {
	case sequence.SintaxisMermaid:
		return mermaid.Emitir(s)
	case sequence.SintaxisPlantUML:
		return plantuml.Emitir(s)
	}
	return seqdiagrams.Emitir(s)
}

// Detectar decide la sintaxis de un documento del lenguaje «secuencias»: un
// @start… al principio es PlantUML; el resto es la sintaxis de Diagrams,
// que admite la cabecera sequenceDiagram (R-007, H-1). Mermaid llega por el
// lenguaje «mermaid» de 009, que llama a RenderizarSintaxis.
func Detectar(fuente string) sequence.Sintaxis {
	for _, l := range sequence.Lineas(fuente) {
		if l.Texto == "" || strings.HasPrefix(l.Texto, "'") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(l.Texto), "@start") {
			return sequence.SintaxisPlantUML
		}
		return sequence.SintaxisDiagrams
	}
	return sequence.SintaxisDiagrams
}

// SintaxisDe devuelve la sintaxis que fija el tipo del documento («diagrams»
// o «plantuml»); sin tipo, la detecta por el contenido. Así un .puml sin
// @startuml sigue siendo PlantUML (con su diagnóstico) y un .seq que empieza
// por @start sigue siendo Diagrams.
func SintaxisDe(declarada, fuente string) sequence.Sintaxis {
	if d := sequence.Sintaxis(declarada); d == sequence.SintaxisDiagrams || d == sequence.SintaxisPlantUML {
		return d
	}
	return Detectar(fuente)
}

// Motor implementa diagrams.Motor para el lenguaje «secuencias».
type Motor struct{}

// NuevoMotor crea el motor de secuencias.
func NuevoMotor() *Motor { return &Motor{} }

// Capacidades devuelve el motor y su lenguaje.
func (*Motor) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: Info, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeSecuencias}}
}

// Renderizar analiza la fuente y calcula la escena.
func (*Motor) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	return RenderizarSintaxis(ctx, s, SintaxisDe(s.Sintaxis, s.Fuente))
}

// RenderizarSintaxis calcula la escena en una sintaxis concreta. Con un
// error de sintaxis o un tipo no admitido no hay escena: el planificador
// conserva la última válida (RF-052). Una directiva rechazada no impide la
// escena del resto (RF-111).
func RenderizarSintaxis(ctx context.Context, s diagrams.SolicitudEscena, sintaxis sequence.Sintaxis) (diagrams.ResultadoEscena, error) {
	if err := ctx.Err(); err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	if !sintaxis.Valida() {
		return diagrams.ResultadoEscena{}, validation.Nuevo(CodigoSintaxisNoValida, nil)
	}
	r := Analizar(s.Fuente, sintaxis)
	out := diagrams.ResultadoEscena{OperacionID: s.OperacionID, Estado: diagrams.Terminada}
	sintaxisRota := false
	for _, d := range r.Diagnosticos {
		d.DocumentoID = s.DocumentoID
		out.Diagnosticos = append(out.Diagnosticos, d)
		sintaxisRota = sintaxisRota || d.SuspendeGuardado()
	}
	if r.Secuencia == nil || sintaxisRota {
		return out, nil
	}
	if err := ctx.Err(); err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	e, err := sequence.EscenaDe(r.Secuencia)
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	e.DocumentoID, e.Revision, e.Estado, e.Motor = s.DocumentoID, s.Revision, diagrams.Vigente, Info
	out.Escena = &e
	return out, nil
}

// Lenguaje implementa languages.Lenguaje para «secuencias».
type Lenguaje struct{}

var _ languages.Lenguaje = Lenguaje{}

// Simbolos publica cada participante como definición (su declaración o su
// primer uso) y cada mensaje, nota o activación que lo cita como
// referencia. El rango es el de la línea.
func (Lenguaje) Simbolos(f languages.Fuente) []languages.Simbolo {
	r := Analizar(f.Texto, SintaxisDe(f.Sintaxis, f.Texto))
	if r.Secuencia == nil {
		return nil
	}
	var out []languages.Simbolo
	for _, p := range r.Secuencia.Participantes {
		out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: p.Alias, Tipo: "participante", Rango: p.Rango, Definicion: true})
	}
	ref := func(nombre string, p sequence.Pos) {
		out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: nombre, Tipo: "participante", Rango: p.Rango})
	}
	sequence.Recorrer(r.Secuencia.Pasos, func(x sequence.Paso) bool {
		switch v := x.(type) {
		case *sequence.Mensaje:
			ref(v.Origen, v.Pos)
			if v.Destino != v.Origen {
				ref(v.Destino, v.Pos)
			}
		case *sequence.Orden:
			ref(v.Participante, v.Pos)
		case *sequence.Nota:
			for _, a := range v.Participantes {
				ref(a, v.Pos)
			}
		}
		return true
	})
	return out
}

// Reglas: advertencias desactivables del lenguaje.
func (Lenguaje) Reglas() []languages.ReglaCalidad {
	return []languages.ReglaCalidad{
		{Lenguaje: string(diagrams.LenguajeSecuencias), Codigo: sequence.CodigoDesactivacionSinActivar, GravedadPorDefecto: diagrams.Advertencia, Desactivable: true},
		{Lenguaje: string(diagrams.LenguajeSecuencias), Codigo: sequence.CodigoFlechaNoAdmitida, GravedadPorDefecto: diagrams.Advertencia, Desactivable: true},
		{Lenguaje: string(diagrams.LenguajeSecuencias), Codigo: sequence.CodigoRetornoSinActivacion, GravedadPorDefecto: diagrams.Advertencia, Desactivable: true},
	}
}

// Correcciones: solo la determinista de SEQ-FALTA-FIN (añadir @enduml).
func (Lenguaje) Correcciones(f languages.Fuente, ds []diagrams.Diagnostico) []languages.Correccion {
	if !slices.ContainsFunc(ds, func(d diagrams.Diagnostico) bool { return d.Codigo == sequence.CodigoFaltaFin }) {
		return nil
	}
	fin := text.LongitudUTF16(f.Texto)
	nuevo := "@enduml\n"
	if f.Texto != "" && !strings.HasSuffix(f.Texto, "\n") {
		nuevo = "\n" + nuevo
	}
	return []languages.Correccion{{ID: "seq-falta-fin", DiagnosticoCodigo: sequence.CodigoFaltaFin, DocumentoID: f.DocumentoID,
		RevisionBase: f.Revision, Cambios: []languages.Cambio{{Desde: fin, Hasta: fin, Texto: nuevo}}}}
}
