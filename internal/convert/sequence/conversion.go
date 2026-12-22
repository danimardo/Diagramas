// Package sequence convierte secuencias entre Diagrams, Mermaid y PlantUML a
// través del modelo común (RF-108) y produce el informe de degradaciones y
// pérdidas que comparten el escritorio y la CLI (RF-108a). Nunca escribe:
// devuelve el texto del documento nuevo.
package sequence

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"

	modelo "diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/adaptador"
	"diagramas/internal/validation"
)

// Códigos de la conversión (contracts/servicios.md, T022).
const (
	CodigoOrigenConErrores     = "SEQ-ORIGEN-CON-ERRORES"
	CodigoDestinoNoValido      = "SEQ-DESTINO-NO-VALIDO"
	CodigoEmisionNoValida      = "SEQ-EMISION-NO-VALIDA"
	CodigoPerdidasSinConfirmar = "CNV-PERDIDAS-SIN-CONFIRMAR"
)

// InformeConversion (data-model.md): avisos en orden de origen, texto del
// documento nuevo y huella que identifica exactamente este informe.
type InformeConversion struct {
	Origen  modelo.Sintaxis
	Destino modelo.Sintaxis
	Avisos  []modelo.Aviso
	Texto   string
	Huella  string
}

// Convertir analiza la fuente en su sintaxis y la emite en el destino. Un
// origen con errores (incluidas directivas rechazadas) no se convierte.
func Convertir(fuente string, origen, destino modelo.Sintaxis) (InformeConversion, error) {
	if !origen.Valida() || !destino.Valida() || origen == destino {
		return InformeConversion{}, validation.Nuevo(CodigoDestinoNoValido, map[string]string{"destino": modelo.Recorte(string(destino))})
	}
	r := adaptador.Analizar(fuente, origen)
	if r.Secuencia == nil || r.TieneErrores() {
		return InformeConversion{}, validation.Nuevo(CodigoOrigenConErrores, nil)
	}
	texto, avisos := adaptador.Emitir(r.Secuencia, destino)
	// Defensa: el resultado debe analizarse sin errores en el destino.
	if comprobado := adaptador.Analizar(texto, destino); comprobado.Secuencia == nil || comprobado.TieneErrores() {
		return InformeConversion{}, validation.Nuevo(CodigoEmisionNoValida, map[string]string{"destino": string(destino)})
	}
	inf := InformeConversion{Origen: origen, Destino: destino, Avisos: avisos, Texto: texto}
	inf.Huella = huella(fuente, inf)
	return inf, nil
}

func huella(fuente string, inf InformeConversion) string {
	h := sha256.New()
	escribir := func(s string) {
		_, _ = fmt.Fprintf(h, "%d:", len(s))
		_, _ = io.WriteString(h, s)
	}
	escribir(string(inf.Origen))
	escribir(string(inf.Destino))
	escribir(fuente)
	escribir(inf.Texto)
	for _, a := range inf.Avisos {
		escribir(fmt.Sprintf("%s|%d|%s|%s", a.Construccion, a.LineaOrigen, a.Estado, a.Efecto))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ComprobarConfirmacion exige, si hay avisos, la huella del informe que la
// persona aceptó (T022, R1-13). Sin avisos no hace falta confirmación.
func ComprobarConfirmacion(inf InformeConversion, aceptada string) error {
	if len(inf.Avisos) > 0 && aceptada != inf.Huella {
		return validation.Nuevo(CodigoPerdidasSinConfirmar, map[string]string{"avisos": strconv.Itoa(len(inf.Avisos))})
	}
	return nil
}
