package bpmn

import (
	"context"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/bpmn/textual"
	"diagramas/internal/xmlsafe"
)

// tiempoSimbolos limita el análisis que pide la búsqueda estructural.
const tiempoSimbolos = 30 * time.Second

// Lenguaje implementa languages.Lenguaje de 004 para BPMN.
type Lenguaje struct {
	an *Analizador
}

// NuevoLenguaje crea el adaptador sobre un analizador; con nil no publica
// símbolos.
func NuevoLenguaje(an *Analizador) *Lenguaje { return &Lenguaje{an: an} }

var _ languages.Lenguaje = (*Lenguaje)(nil)

func nombreOID(nombre, id string) string {
	if nombre != "" {
		return nombre
	}
	return id
}

// Simbolos devuelve las definiciones de procesos, participantes, carriles,
// elementos (por familia) y flujos (por identificador), y las referencias a
// elementos desde los flujos y los carriles. Una fuente rechazada no tiene
// símbolos.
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
		if nombre == "" {
			return
		}
		out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: nombre, Tipo: tipo, Rango: r, Definicion: true})
	}
	nombres := map[string]languages.Simbolo{}
	for _, co := range m.Colaboraciones {
		for _, p := range co.Participantes {
			def(nombreOID(p.Nombre, p.ID), "participante", p.Rango)
		}
	}
	for _, p := range m.Procesos {
		if m.Formato == FormatoXML {
			def(nombreOID(p.Nombre, p.ID), "proceso", p.Rango)
			nombres[p.ID] = languages.Simbolo{Nombre: nombreOID(p.Nombre, p.ID), Tipo: "proceso"}
		}
		for _, c := range p.Carriles {
			def(c.Nombre, "carril", c.Rango)
		}
		for _, e := range p.Elementos {
			n := nombreOID(e.Nombre, e.ID)
			def(n, Familia(e.Tipo), e.Rango)
			nombres[e.ID] = languages.Simbolo{Nombre: n, Tipo: Familia(e.Tipo)}
		}
		for _, fl := range p.Flujos {
			def(fl.ID, "flujo", fl.Rango)
		}
	}
	ref := func(id string, r diagrams.Rango) {
		s, ok := nombres[id]
		if !ok || s.Nombre == "" {
			return
		}
		out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: s.Nombre, Tipo: s.Tipo, Rango: r})
	}
	if m.Formato == FormatoTexto {
		for _, fl := range textual.Analizar(f.Texto).Flujos {
			ref(fl.Origen, rango(fl.RangoOrigen))
			ref(fl.Destino, rango(fl.RangoDestino))
		}
		return out
	}
	doc, err := xmlsafe.Revisar(f.Texto, xmlsafe.TopesPorOmision)
	if err != nil {
		return out
	}
	for i, n := range doc.Nodos {
		if n.Espacio != nsBPMN {
			continue
		}
		if n.Local == "flowNodeRef" {
			if _, ok := nombres[n.Texto]; ok {
				// El texto del nodo es la referencia.
				desde := n.FinApertura
				for desde < len(doc.Fuente) && espacioXML(doc.Fuente[desde]) {
					desde++
				}
				hasta := desde + len(n.Texto)
				if hasta <= n.Hasta && doc.Fuente[desde:hasta] == n.Texto {
					ref(n.Texto, diagrams.Rango{Desde: doc.UTF16(desde), Hasta: doc.UTF16(hasta)})
				}
			}
			continue
		}
		for _, a := range atributosFuente(doc, i) {
			switch a.Nombre {
			case "sourceRef", "targetRef", "processRef", "attachedToRef":
				ref(doc.Fuente[a.ValorDesde:a.ValorHasta], diagrams.Rango{Desde: doc.UTF16(a.ValorDesde), Hasta: doc.UTF16(a.ValorHasta)})
			}
		}
	}
	return out
}

// Reglas: BPMN no publica reglas de calidad configurables; sus
// diagnósticos (rama sin destino, contenido ejecutable, no admitidos) no se
// desactivan.
func (l *Lenguaje) Reglas() []languages.ReglaCalidad { return nil }

// Correcciones: ningún diagnóstico de BPMN tiene una corrección única. Una
// rama sin destino admite cualquier destino.
func (l *Lenguaje) Correcciones(languages.Fuente, []diagrams.Diagnostico) []languages.Correccion {
	return nil
}
