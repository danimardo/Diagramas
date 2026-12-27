package services

import (
	"os"
	"slices"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/export"
	"diagramas/internal/models"
)

// Lo que la pantalla añade a la escena del motor y la exportación también
// dibuja (011 RF-042c).

// visual lee lo guardado del documento: el estado de la sesión si el lienzo lo
// tiene, o el complemento sin abrirle historial. Si no se puede leer, se avisa
// y se exporta la colocación automática.
func (s *ExportacionService) visual(p *proyectoAbierto, inst documents.Instantanea) (*export.Visual, string) {
	datos, err := s.complemento(inst)
	if err != nil {
		return nil, export.CodigoVisualNoValido
	}
	if datos == nil {
		datos = []byte(`{"formato":1}`)
	}
	v, err := export.LeerVisual(datos)
	if err != nil {
		return nil, export.CodigoVisualNoValido
	}
	c, err := leerEstilosProyecto(p.raiz)
	if err != nil {
		return &v, export.CodigoVisualNoValido
	}
	estilos, err := c.json()
	if err == nil {
		err = v.AnadirEstilosProyecto(estilos)
	}
	if err != nil {
		return &v, export.CodigoVisualNoValido
	}
	return &v, ""
}

func (s *ExportacionService) complemento(inst documents.Instantanea) ([]byte, error) {
	s.visuales.mu.Lock()
	defer s.visuales.mu.Unlock()
	if dv := s.visuales.docs[inst.ID]; dv != nil {
		return dv.estado.componerSobreBase()
	}
	o, err := s.n.conciliar(inst.ID, s.n.ubicacion(inst.ID, inst))
	return o.datos, err
}

// anadirLogicas suma las relaciones lógicas aceptadas, que no están en la
// fuente y la pantalla dibuja con trazo discontinuo (006 RF-055). Un archivo
// de relaciones ilegible no impide exportar: la interfaz ya lo señala.
func (s *ExportacionService) anadirLogicas(p *proyectoAbierto, d export.Documento, c *export.Contenido) {
	if d.Tipo != "dbml" || c.Escena == nil {
		return
	}
	datos, err := os.ReadFile(rutaRelaciones(p, d.ID))
	if err != nil {
		return
	}
	r, err := models.LeerRelaciones(datos)
	if err != nil {
		return
	}
	presentes := map[diagrams.ID]bool{}
	for _, el := range c.Escena.Elementos {
		presentes[el.ID] = true
	}
	e := *c.Escena
	e.Relaciones = slices.Clone(e.Relaciones)
	for _, l := range r.Logicas {
		o, dst := diagrams.ID(l.Origen.Tabla), diagrams.ID(l.Destino.Tabla)
		if presentes[o] && presentes[dst] {
			e.Relaciones = append(e.Relaciones, diagrams.Relacion{ID: diagrams.ID(l.ID), Tipo: "logica", Estilo: "relacion-logica", Origen: o, Destino: dst})
		}
	}
	c.Escena = &e
}
