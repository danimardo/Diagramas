// Package exporting es el caso de uso de exportación que comparten el
// servicio de escritorio (011) y la CLI (012): ejecuta las entradas de un
// plan, escribe cada salida en un temporal junto al destino y lo renombra,
// y asigna los estados de RF-118. Cada salida es atómica por sí sola; el
// lote no lo es (RF-118). No dibuja: recibe el generador del formato.
package exporting

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path"
	"strings"

	"diagramas/internal/validation"
)

// Estado de un resultado (RF-118).
type Estado string

// Estados.
const (
	Completo         Estado = "completo"
	Omitido          Estado = "omitido"
	Incompleto       Estado = "incompleto"
	RequiereDecision Estado = "requiere-decision"
	Conflicto        Estado = "conflicto"
	Fallido          Estado = "fallido"
)

// Códigos y motivos estables.
const (
	CodigoCombinacionInvalida = "EXP-COMBINACION-INVALIDA"
	CodigoDestinoNoValido     = "EXP-DESTINO-NO-VALIDO"
	MotivoExistente           = "EXP-DESTINO-EXISTE"
	MotivoDetenido            = "EXP-LOTE-DETENIDO"
	MotivoCancelado           = "EXP-CANCELADO"
	MotivoEscritura           = "EXP-ESCRITURA"
	MotivoIncompleto          = "EXP-INCOMPLETO"
	MotivoIlegible            = "EXP-TEXTO-ILEGIBLE"
	MotivoConflicto           = "EXP-CONFLICTO"
)

// Entrada del plan. Destino es relativo a la raíz, con «/». Una entrada
// excluida (por perfil) no se genera y su Motivo pasa al resultado.
type Entrada struct {
	Documento string
	Formato   string
	Destino   string
	Excluida  bool
	Motivo    string
}

// Informe del generador sobre la salida que acaba de escribir.
type Informe struct {
	// Incompleto: algún gráfico se sustituyó por una sección de error
	// (RF-033).
	Incompleto bool
	// Ilegible: advertencia de legibilidad de RF-040.
	Ilegible bool
	// RequiereDecision: pérdidas sin aceptar o ambigüedad; no se escribe.
	RequiereDecision bool
	Motivo           string
	Omisiones        []string
	Avisos           []string
}

// Generar escribe la salida de una entrada en w.
type Generar func(ctx context.Context, e Entrada, w io.Writer) (Informe, error)

// Opciones de ejecución.
type Opciones struct {
	Estricto         bool // --strict
	PermitirParcial  bool // --allow-partial o autorización del diálogo
	OmitirExistentes bool // --skip-existing
	DetenerAlFallar  bool // --fail-fast
	// Conflicto indica si el destino no debe sustituirse (RF-027); nil es
	// «nunca».
	Conflicto func(destino string) bool
}

// Resultado de una entrada (data-model.md, ResultadoExportacion).
type Resultado struct {
	Documento string
	Formato   string
	Destino   string
	Estado    Estado
	Motivo    string
	Omisiones []string
	Avisos    []string
}

// Validar rechaza combinaciones incompatibles antes de procesar.
func (o Opciones) Validar() error {
	if o.Estricto && o.PermitirParcial {
		return validation.Nuevo(CodigoCombinacionInvalida, map[string]string{"campos": "estricto,parcial"})
	}
	return nil
}

func destinoValido(s string) bool {
	if s == "" || len(s) > 1024 || strings.ContainsAny(s, "\x00:\\") || strings.HasPrefix(s, "/") {
		return false
	}
	for parte := range strings.SplitSeq(s, "/") {
		if parte == "" || parte == "." || parte == ".." {
			return false
		}
	}
	return true
}

// Ejecutar procesa las entradas en orden. Los errores de parámetros se
// devuelven antes de escribir; los de cada salida van en su resultado.
func Ejecutar(ctx context.Context, raiz *os.Root, es []Entrada, generar Generar, op Opciones) ([]Resultado, error) {
	if err := op.Validar(); err != nil {
		return nil, err
	}
	for _, e := range es {
		if !destinoValido(e.Destino) {
			return nil, validation.Nuevo(CodigoDestinoNoValido, nil)
		}
	}
	rs := make([]Resultado, 0, len(es))
	detenido := false
	for _, e := range es {
		r := Resultado{Documento: e.Documento, Formato: e.Formato, Destino: e.Destino}
		switch {
		case detenido:
			r.Estado, r.Motivo = Omitido, MotivoDetenido
		case ctx.Err() != nil:
			r.Estado, r.Motivo = Fallido, MotivoCancelado
		default:
			r = una(ctx, raiz, e, generar, op, r)
		}
		if op.DetenerAlFallar && (r.Estado == Fallido || r.Estado == Conflicto) {
			detenido = true
		}
		rs = append(rs, r)
	}
	return rs, nil
}

func una(ctx context.Context, raiz *os.Root, e Entrada, generar Generar, op Opciones, r Resultado) Resultado {
	if e.Excluida {
		r.Estado, r.Motivo = Omitido, e.Motivo
		return r
	}
	if op.OmitirExistentes {
		if _, err := raiz.Stat(e.Destino); err == nil {
			r.Estado, r.Motivo = Omitido, MotivoExistente
			return r
		}
	}
	if op.Conflicto != nil && op.Conflicto(e.Destino) {
		r.Estado, r.Motivo = Conflicto, MotivoConflicto
		return r
	}
	dir := path.Dir(e.Destino)
	if err := raiz.MkdirAll(dir, 0o750); err != nil {
		r.Estado, r.Motivo = Fallido, MotivoEscritura
		return r
	}
	var sufijo [6]byte
	_, _ = rand.Read(sufijo[:])
	tmp := path.Join(dir, "."+path.Base(e.Destino)+"."+hex.EncodeToString(sufijo[:])+".tmp")
	f, err := raiz.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		r.Estado, r.Motivo = Fallido, MotivoEscritura
		return r
	}
	inf, err := generar(ctx, e, f)
	if errC := f.Close(); err == nil && errC != nil {
		err = errC
	}
	r.Omisiones, r.Avisos = inf.Omisiones, inf.Avisos
	escribir := false
	switch {
	case err != nil:
		r.Estado, r.Motivo = Fallido, motivo(err)
	case ctx.Err() != nil:
		r.Estado, r.Motivo = Fallido, MotivoCancelado
	case inf.RequiereDecision:
		r.Estado, r.Motivo = RequiereDecision, inf.Motivo
	case op.Estricto && inf.Incompleto:
		r.Estado, r.Motivo = Fallido, MotivoIncompleto
	case op.Estricto && inf.Ilegible:
		r.Estado, r.Motivo = Fallido, MotivoIlegible
	case inf.Incompleto && op.PermitirParcial:
		r.Estado, r.Motivo, escribir = Incompleto, MotivoIncompleto, true
	case inf.Incompleto:
		// RF-033: el documento con secciones de error se escribe y el
		// resultado es un error.
		r.Estado, r.Motivo, escribir = Fallido, MotivoIncompleto, true
	default:
		r.Estado, escribir = Completo, true
	}
	if escribir {
		if err := raiz.Rename(tmp, e.Destino); err != nil {
			r.Estado, r.Motivo = Fallido, MotivoEscritura
		} else {
			return r
		}
	}
	_ = raiz.Remove(tmp)
	return r
}

// motivo devuelve el código de un error de validación o uno genérico, sin
// el texto del error, que puede llevar rutas o contenido.
func motivo(err error) string {
	if e, ok := errors.AsType[*validation.Error](err); ok {
		return e.Codigo
	}
	return MotivoEscritura
}

// CodigoSalida global de RF-118: 0, 1 o 3. El 2 (parámetros) lo decide
// quien recibe el error de Ejecutar; el 4 es de la política de 012.
func CodigoSalida(rs []Resultado) int {
	decision := false
	for _, r := range rs {
		switch r.Estado {
		case Fallido, Incompleto, Conflicto:
			return 1
		case RequiereDecision:
			decision = true
		}
	}
	if decision {
		return 3
	}
	return 0
}
