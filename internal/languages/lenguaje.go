// Package languages define la interfaz Lenguaje que implementan los
// adaptadores de 006 a 009 (004 T004, contracts/servicios.md): el índice de
// símbolos para la búsqueda estructural, las reglas de calidad configurables
// y las correcciones deterministas. No depende de Wails ni de ningún motor.
package languages

import (
	"slices"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// Códigos estables del registro y del contrato.
const (
	CodigoDuplicado          = "LEN-DUPLICADO"
	CodigoNoValido           = "LEN-NO-VALIDO"
	CodigoContratoIncumplido = "LEN-CONTRATO-INCUMPLIDO"
)

// Fuente es el texto de una revisión de un documento. Todos los rangos de los
// símbolos, los diagnósticos y las correcciones son unidades UTF-16 sobre ella.
type Fuente struct {
	DocumentoID string
	Revision    int64
	Texto       string
	// Sintaxis es el dialecto que fija el tipo del documento cuando el lenguaje
	// admite varios (secuencias: «diagrams» o «plantuml»). Vacía si no hay tipo.
	Sintaxis string
}

// Simbolo es una definición o una referencia que publica un adaptador
// (data-model.md). El rango procede del adaptador, no de la búsqueda.
type Simbolo struct {
	DocumentoID string
	Nombre      string
	Tipo        string
	Rango       diagrams.Rango
	Definicion  bool
}

// ReglaCalidad es una regla que publica un adaptador. La activación es una
// preferencia, no un dato del adaptador.
type ReglaCalidad struct {
	Lenguaje           string
	Codigo             string
	GravedadPorDefecto diagrams.Gravedad
	Desactivable       bool
}

// Cambio sustituye [Desde, Hasta) de la fuente por Texto.
type Cambio struct {
	Desde int
	Hasta int
	Texto string
}

// Correccion es una lista de cambios con un único texto resultante. Caduca si
// cambia la revisión base.
type Correccion struct {
	ID                string
	DiagnosticoCodigo string
	DocumentoID       string
	RevisionBase      int64
	Cambios           []Cambio
}

// Lenguaje lo implementa cada adaptador. Sus métodos son deterministas, no
// modifican la fuente y pueden llamarse a la vez desde varias gorrutinas.
type Lenguaje interface {
	// Simbolos devuelve las definiciones y referencias de la fuente.
	Simbolos(f Fuente) []Simbolo
	// Reglas devuelve las reglas de calidad del lenguaje.
	Reglas() []ReglaCalidad
	// Correcciones propone solo las correcciones deterministas de los
	// diagnósticos dados; con varias soluciones posibles no propone ninguna.
	Correcciones(f Fuente, diagnosticos []diagrams.Diagnostico) []Correccion
}

// Registro asocia cada lenguaje del producto con su adaptador.
type Registro struct {
	mu   sync.RWMutex
	data map[diagrams.Lenguaje]Lenguaje
}

// NuevoRegistro crea un registro vacío.
func NuevoRegistro() *Registro {
	return &Registro{data: map[diagrams.Lenguaje]Lenguaje{}}
}

// Registrar añade un adaptador. Rechaza un nombre vacío, un adaptador nulo y
// un lenguaje ya registrado, sin cambiar el registro.
func (r *Registro) Registrar(nombre diagrams.Lenguaje, l Lenguaje) error {
	if nombre == "" || l == nil {
		return validation.Nuevo(CodigoNoValido, nil)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[nombre]; ok {
		return validation.Nuevo(CodigoDuplicado, map[string]string{"lenguaje": string(nombre)})
	}
	r.data[nombre] = l
	return nil
}

// Obtener devuelve el adaptador de un lenguaje.
func (r *Registro) Obtener(nombre diagrams.Lenguaje) (Lenguaje, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	l, ok := r.data[nombre]
	return l, ok
}

// Nombres devuelve los lenguajes registrados en orden alfabético.
func (r *Registro) Nombres() []diagrams.Lenguaje {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]diagrams.Lenguaje, 0, len(r.data))
	for n := range r.data {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}
