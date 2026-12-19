package dbml

import (
	"context"
	"strconv"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/text"
)

// tiempoSimbolos limita el análisis que pide la búsqueda estructural, que no
// es cancelable desde la interfaz Lenguaje.
const tiempoSimbolos = 30 * time.Second

// Lenguaje implementa languages.Lenguaje de 004 para DBML.
type Lenguaje struct {
	an *Analizador
}

// NuevoLenguaje crea el adaptador sobre un analizador; con nil solo publica
// sus reglas.
func NuevoLenguaje(an *Analizador) *Lenguaje { return &Lenguaje{an: an} }

var _ languages.Lenguaje = (*Lenguaje)(nil)

// Simbolos devuelve las definiciones de tablas, columnas, enumeraciones,
// grupos y notas, y las referencias a tablas de cada relación. Una fuente que
// no compila no tiene símbolos.
func (l *Lenguaje) Simbolos(f languages.Fuente) []languages.Simbolo {
	if l.an == nil {
		return nil
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoSimbolos)
	defer cancelar()
	m, _, err := l.an.Analizar(ctx, f.Texto)
	if err != nil || m == nil {
		return nil
	}
	var out []languages.Simbolo
	def := func(nombre, tipo string, r diagrams.Rango) {
		out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: nombre, Tipo: tipo, Rango: r, Definicion: true})
	}
	for _, e := range m.Enumeraciones {
		def(e.Nombre, "enumeracion", e.Rango)
	}
	for _, t := range m.Tablas {
		def(t.Nombre, "tabla", t.Rango)
		for _, c := range t.Columnas {
			def(c.Nombre, "columna", c.Rango)
		}
	}
	for _, g := range m.Grupos {
		def(g.Nombre, "grupo", g.Rango)
	}
	for _, n := range m.Notas {
		def(n.Nombre, "nota", n.Rango)
	}
	for _, r := range m.Relaciones {
		for _, e := range []Extremo{r.Origen, r.Destino} {
			t, ok := m.Tabla(e.Tabla)
			if !ok || e.Rango == nil {
				continue
			}
			out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: t.Nombre, Tipo: "tabla", Rango: *e.Rango})
		}
	}
	return out
}

// Reglas publica las reglas de calidad de DBML.
func (l *Lenguaje) Reglas() []languages.ReglaCalidad {
	return []languages.ReglaCalidad{
		{Lenguaje: string(diagrams.LenguajeDBML), Codigo: CodigoTablaSinPK, GravedadPorDefecto: diagrams.Recomendacion, Desactivable: true},
		{Lenguaje: string(diagrams.LenguajeDBML), Codigo: CodigoRelacionTipos, GravedadPorDefecto: diagrams.Advertencia, Desactivable: true},
	}
}

// Correcciones propone solo las deterministas: cerrar una llave que falta.
// Una tabla sin clave primaria o unos tipos incompatibles admiten varias
// soluciones y no tienen corrección.
func (l *Lenguaje) Correcciones(f languages.Fuente, diagnosticos []diagrams.Diagnostico) []languages.Correccion {
	var out []languages.Correccion
	vistos := map[int]bool{}
	for _, d := range diagnosticos {
		if d.Codigo != CodigoLlaveSinCerrar || d.Rango == nil || vistos[d.Rango.Desde] {
			continue
		}
		p := d.Rango.Desde
		b, err := text.BytesDesdeUTF16(f.Texto, p)
		if err != nil {
			continue
		}
		vistos[p] = true
		cierre := "}"
		if b > 0 && f.Texto[b-1] != '\n' {
			cierre = "\n}"
		}
		out = append(out, languages.Correccion{
			ID: "dbml-llave-" + strconv.Itoa(p), DiagnosticoCodigo: d.Codigo, DocumentoID: f.DocumentoID, RevisionBase: f.Revision,
			Cambios: []languages.Cambio{{Desde: p, Hasta: p, Texto: cierre}},
		})
	}
	return out
}
