package policy

import (
	"time"

	"diagramas/internal/validation"
)

// Origen de la última política válida (EstadoPolitica.origen).
type Origen string

// Orígenes admitidos.
const (
	OrigenInstalador Origen = "instalador"
	OrigenRed        Origen = "red"
	OrigenImportada  Origen = "importada"
)

// Vigente es la última política válida conocida. Minima es la mayor mínima
// verificada hasta ahora: nunca baja aunque llegue una política posterior con
// una mínima menor (RF-130).
type Vigente struct {
	Emitida    time.Time `json:"emitida"`
	Minima     string    `json:"minima"`
	Avisos     []Aviso   `json:"avisos"`
	Origen     Origen    `json:"origen"`
	Hash       string    `json:"hash"`
	ClaveUsada string    `json:"claveUsada"`
}

// Aceptar decide si una política verificada sustituye a la vigente:
//   - con emitida anterior a la vigente se ignora (POL-ANTERIOR);
//   - con la misma emitida y distinto contenido se rechaza (POL-ANTERIOR, T028);
//   - la misma política no cambia nada;
//   - la mínima resultante es la mayor de las dos.
func Aceptar(actual *Vigente, p Verificada, origen Origen) (Vigente, error) {
	nueva := Vigente{Emitida: p.Emitida, Minima: p.MinVersion, Avisos: p.Avisos, Origen: origen, Hash: p.Hash, ClaveUsada: p.ClaveUsada}
	if actual == nil {
		return nueva, nil
	}
	switch {
	case p.Emitida.Before(actual.Emitida):
		return *actual, validation.Nuevo(CodigoAnterior, nil)
	case p.Emitida.Equal(actual.Emitida):
		if p.Hash != actual.Hash {
			return *actual, validation.Nuevo(CodigoAnterior, nil)
		}
		return *actual, nil
	}
	nueva.Minima = mayor(actual.Minima, p.MinVersion)
	return nueva, nil
}
