package documents

import (
	"sort"
	"strconv"

	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// calcular valida una solicitud y devuelve el texto resultante sin aplicarlo.
// Requiere d.mu.
func (d *documento) calcular(s Solicitud) (string, Resultado, error) {
	if d.soloLectura {
		return "", Resultado{}, validation.Nuevo(CodigoSoloLectura, nil)
	}
	if s.RevisionBase != d.revision {
		r := Resultado{Revision: d.revision}
		r.CambiosDesde, r.RequiereTexto = d.cambiosDesde(s.RevisionBase)
		return "", r, validation.Nuevo(CodigoRevisionObsoleta, nil)
	}
	nuevo := d.texto
	var err error
	for _, c := range s.Cambios {
		if nuevo, err = text.Reemplazar(nuevo, c.Desde, c.Hasta, c.Texto); err != nil {
			return "", Resultado{}, err
		}
		if len(nuevo) > MaxTexto {
			return "", Resultado{}, validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "texto", "maximo": strconv.Itoa(MaxTexto)})
		}
	}
	return nuevo, Resultado{Revision: d.revision + 1}, nil
}

// confirmar aplica un texto ya validado como nueva revisión y devuelve los
// eventos. Requiere d.mu.
func (d *documento) confirmar(nuevo string, cambios []Cambio, origen Origen) []Evento {
	d.texto = nuevo
	d.revision++
	d.registro = append(d.registro, RegistroCambio{Revision: d.revision, Cambios: cambios, Origen: origen})
	if len(d.registro) > MaxRegistroCambios {
		d.registro = d.registro[len(d.registro)-MaxRegistroCambios:]
	}
	evs := []Evento{{Tipo: EventoRevision, DocumentoID: d.id, Revision: d.revision, Origen: origen}}
	if d.estado == Limpio || d.estado == FalloAlGuardar {
		d.estado = Modificado
		evs = append(evs, d.eventoEstado())
	}
	return evs
}

// bloquearVarios obtiene los documentos y los bloquea en orden de id para no
// interbloquearse con otra operación de grupo.
func (a *Almacen) bloquearVarios(ids []string) ([]*documento, func(), error) {
	unicos := deduplicar(ids)
	sort.Strings(unicos)
	docs := make([]*documento, 0, len(unicos))
	for _, id := range unicos {
		d, err := a.doc(id)
		if err != nil {
			return nil, nil, err
		}
		docs = append(docs, d)
	}
	for _, d := range docs {
		d.mu.Lock()
	}
	return docs, func() {
		for _, d := range docs {
			d.mu.Unlock()
		}
	}, nil
}

// AplicarGrupo aplica las solicitudes de varios documentos como una sola
// operación (T030): o se aplican todas o ninguna.
func (a *Almacen) AplicarGrupo(solicitudes []Solicitud) ([]Resultado, error) {
	ids := make([]string, 0, len(solicitudes))
	for _, s := range solicitudes {
		if !origenValido(s.Origen) {
			return nil, validation.Nuevo(CodigoOrigenNoValido, nil)
		}
		if len(s.Cambios) > MaxCambios {
			return nil, validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "cambios", "maximo": strconv.Itoa(MaxCambios)})
		}
		ids = append(ids, s.DocumentoID)
	}
	if len(deduplicar(ids)) != len(ids) {
		return nil, validation.Nuevo(CodigoAccionNoValida, map[string]string{"motivo": "documento-repetido"})
	}
	docs, soltar, err := a.bloquearVarios(ids)
	if err != nil {
		return nil, err
	}
	porID := map[string]*documento{}
	for _, d := range docs {
		porID[d.id] = d
	}
	nuevos := make([]string, len(solicitudes))
	resultados := make([]Resultado, len(solicitudes))
	for i, s := range solicitudes {
		if nuevos[i], resultados[i], err = porID[s.DocumentoID].calcular(s); err != nil {
			soltar()
			return []Resultado{resultados[i]}, err
		}
	}
	var eventos []Evento
	for i, s := range solicitudes {
		eventos = append(eventos, porID[s.DocumentoID].confirmar(nuevos[i], s.Cambios, s.Origen)...)
	}
	soltar()
	a.notificar(eventos...)
	return resultados, nil
}

// RestaurarGrupo sustituye el texto de varios documentos a la vez, por
// ejemplo con los estados previos que devuelve history.DeshacerGrupo. Todos
// o ninguno.
func (a *Almacen) RestaurarGrupo(textos map[string]string, grupo string, origen Origen) error {
	if !origenValido(origen) || grupo == "" {
		return validation.Nuevo(CodigoOrigenNoValido, nil)
	}
	ids := make([]string, 0, len(textos))
	for id, t := range textos {
		if len(t) > MaxTexto {
			return validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "texto", "maximo": strconv.Itoa(MaxTexto)})
		}
		ids = append(ids, id)
	}
	docs, soltar, err := a.bloquearVarios(ids)
	if err != nil {
		return err
	}
	for _, d := range docs {
		if d.soloLectura {
			soltar()
			return validation.Nuevo(CodigoSoloLectura, nil)
		}
	}
	var eventos []Evento
	for _, d := range docs {
		c := Cambio{Desde: 0, Hasta: text.LongitudUTF16(d.texto), Texto: textos[d.id]}
		eventos = append(eventos, d.confirmar(textos[d.id], []Cambio{c}, origen)...)
	}
	soltar()
	a.notificar(eventos...)
	return nil
}
