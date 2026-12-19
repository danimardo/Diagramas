package bpmn

import (
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/bpmn/textual"
)

// tiposTexto traduce los tipos de la sintaxis textual (types.ts de v0.0.4).
var tiposTexto = map[string]Tipo{
	"start": TipoEventoInicio, "end": TipoEventoFin, "task": TipoTarea, "user": TipoTareaUsuario,
	"service": TipoTareaServicio, "script": TipoTareaScript, "xor": TipoCompuertaExclusiva,
	"and": TipoCompuertaParalela, "event": TipoEventoIntermedio,
}

// ProcesoTexto es el identificador del único proceso de la sintaxis textual.
const ProcesoTexto = ""

func rango(r textual.Rango) diagrams.Rango { return diagrams.Rango{Desde: r.Desde, Hasta: r.Hasta} }

// IDFlujoTexto compone el identificador estable de un flujo textual:
// «origen->destino», con «.n» a partir del segundo flujo entre los mismos
// nodos.
func IDFlujoTexto(origen, destino string, n int) string {
	id := origen + "->" + destino
	if n > 1 {
		id += "." + strconv.Itoa(n)
	}
	return id
}

// DesdeTexto analiza la sintaxis textual (PAR-007) y la lleva al modelo: un
// proceso sin identificador, un carril por nombre (su ID es el nombre) y
// flujos con identificador IDFlujoTexto. Una tarea `script` es contenido
// ejecutable (RF-113) aunque la sintaxis no lleve guion.
func DesdeTexto(fuente string) (*Modelo, []diagrams.Diagnostico) {
	d := textual.Analizar(fuente)
	m := &Modelo{Formato: FormatoTexto, Formas: map[string]diagrams.Rect{}, Aristas: map[string][]diagrams.Punto{}}
	p := Proceso{ID: ProcesoTexto, Rango: diagrams.Rango{Desde: 0, Hasta: 0}}
	var diags []diagrams.Diagnostico
	for _, c := range d.Carriles {
		ca := Carril{ID: c.Nombre, Nombre: c.Nombre, Rango: rango(c.Rango)}
		for _, n := range d.Nodos {
			if n.EnCarril && n.Carril == c.Nombre {
				ca.Elementos = append(ca.Elementos, n.ID)
			}
		}
		p.Carriles = append(p.Carriles, ca)
	}
	for _, n := range d.Nodos {
		e := ElementoBPMN{ID: n.ID, Tipo: tiposTexto[n.Tipo], Nombre: n.Etiqueta, Rango: rango(n.Rango)}
		if n.EnCarril {
			e.Carril = n.Carril
		}
		if n.Tipo == "script" {
			e.Ejecutable = true
			r := e.Rango
			m.Ejecutables = append(m.Ejecutables, Ejecutable{Elemento: n.ID, Tipo: EjecutableScript, Rango: r})
			diags = append(diags, diagrams.Diagnostico{
				Codigo: CodigoNoSeEjecuta, Gravedad: diagrams.Informacion, Clase: diagrams.Semantica, Rango: &r,
				Parametros: map[string]string{"elemento": recortar(n.ID), "tipo": string(EjecutableScript)},
			})
		}
		p.Elementos = append(p.Elementos, e)
	}
	cuenta := map[string]int{}
	for _, f := range d.Flujos {
		clave := f.Origen + "\x00" + f.Destino
		cuenta[clave]++
		p.Flujos = append(p.Flujos, Flujo{
			ID: IDFlujoTexto(f.Origen, f.Destino, cuenta[clave]), Tipo: FlujoSecuencia, Nombre: f.Etiqueta,
			Origen: f.Origen, Destino: f.Destino, Rango: rango(f.Rango),
		})
	}
	for _, e := range d.Errores {
		r := rango(e.Rango)
		x := diagrams.Diagnostico{Gravedad: diagrams.Error, Rango: &r, Parametros: map[string]string{"linea": strconv.Itoa(e.Linea)}}
		if e.Motivo == textual.MotivoSinDestino {
			x.Codigo, x.Clase = CodigoRamaSinDestino, diagrams.Semantica
			x.Parametros["extremo"] = "destino"
		} else {
			x.Codigo, x.Clase = CodigoTextoNoReconocido, diagrams.Sintaxis
		}
		diags = append(diags, x)
	}
	m.Procesos = []Proceso{p}
	return m, diags
}
