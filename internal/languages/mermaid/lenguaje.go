package mermaid

import (
	"context"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
)

// Lenguaje implementa languages.Lenguaje (004) para Mermaid. Los símbolos
// son los del analizador de cada familia (`symbols` de mermaid), también en
// sequenceDiagram; comparte el dibujo con el motor a través de la caché del
// analizador.
type Lenguaje struct {
	an *Analizador
}

var _ languages.Lenguaje = (*Lenguaje)(nil)

// NuevoLenguaje crea el adaptador Lenguaje sobre un analizador.
func NuevoLenguaje(an *Analizador) *Lenguaje { return &Lenguaje{an: an} }

// Simbolos devuelve las definiciones y referencias de la fuente. Una
// familia excluida o desconocida, una fuente rota o un fallo del motor no
// tienen símbolos.
func (l *Lenguaje) Simbolos(f languages.Fuente) []languages.Simbolo {
	if _, d := Detectar(f.Texto); d != nil {
		return nil
	}
	dib, _, err := l.an.Dibujar(context.Background(), f.Texto)
	if err != nil || dib == nil {
		return nil
	}
	var out []languages.Simbolo
	for _, s := range dib.simbolos {
		r := rangoOpcional(s.Rango, f.Texto)
		if r == nil || s.Nombre == "" {
			continue
		}
		out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: etiqueta(s.Nombre), Tipo: tipoAST(s.Tipo+":", "simbolo"), Rango: *r, Definicion: s.Definicion})
	}
	return out
}

// Reglas: Mermaid no tiene reglas de calidad propias; sus avisos son
// diagnósticos del motor.
func (*Lenguaje) Reglas() []languages.ReglaCalidad { return nil }

// Correcciones: ningún diagnóstico MMD- tiene una corrección determinista
// única (quitar una directiva o un `click` es decisión de la persona).
func (*Lenguaje) Correcciones(languages.Fuente, []diagrams.Diagnostico) []languages.Correccion {
	return nil
}
