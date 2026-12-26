package services

// «Actualizar el modelo» (015 RF-060b): escribe en el DBML lo que la
// comparación a tres versiones resolvió con el valor de la base de datos. Las
// reglas viven en internal/editing; aquí se valida la frontera y se usa la
// propuesta, la aplicación y el deshacer de 010. No conecta ni ejecuta SQL.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"diagramas/internal/compare"
	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/editing"
	"diagramas/internal/policy"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// Códigos propios de «Actualizar el modelo».
const (
	CodigoCmpModeloCambiado = "CMP-MODELO-CAMBIADO"
	CodigoCmpModeloCerrado  = "CMP-MODELO-CERRADO"
)

// operacionActualizarModelo describe la entrada del historial.
const operacionActualizarModelo = "actualizar-modelo"

// ProponerModeloDTO pide la propuesta de actualización.
type ProponerModeloDTO struct {
	ComparacionID string `json:"comparacionId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ProponerModeloDTO) UnmarshalJSON(d []byte) error {
	type alias ProponerModeloDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ProponerModeloDTO(a)
	return err
}

// CambioModeloDTO es un cambio que se escribirá, con su antes y después.
type CambioModeloDTO struct {
	ID      string `json:"id"`
	Objeto  string `json:"objeto"`
	Aspecto string `json:"aspecto,omitempty"`
	Antes   string `json:"antes"`
	Despues string `json:"despues"`
}

// ManualModeloDTO es un cambio que hay que hacer a mano.
type ManualModeloDTO struct {
	ID      string `json:"id"`
	Objeto  string `json:"objeto"`
	Aspecto string `json:"aspecto,omitempty"`
	Motivo  string `json:"motivo"`
}

// PropuestaModeloDTO es lo que haría «Actualizar el modelo», sin efectos.
type PropuestaModeloDTO struct {
	PropuestaID string            `json:"propuestaId,omitempty"`
	Cambios     []CambioModeloDTO `json:"cambios"`
	Manuales    []ManualModeloDTO `json:"manuales"`
}

// ActualizacionModeloDTO identifica la operación de deshacer.
type ActualizacionModeloDTO struct {
	OperacionID string `json:"operacionId"`
}

// comparacionDeModelo devuelve la comparación a tres versiones pedida y sus
// cambios resueltos con el valor de la base de datos.
func (s *ComparacionService) comparacionDeModelo(id string) (documento string, huella string, cs []editing.CambioCatalogo, err error) {
	dm, err := s.dep()
	if err != nil {
		return "", "", nil, err
	}
	c, err := s.viva(dm, id)
	if err != nil {
		return "", "", nil, err
	}
	dm.mu.Lock()
	defer dm.mu.Unlock()
	if !c.ModoTres {
		return "", "", nil, validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"tipo": "dos-versiones"})
	}
	return c.OrigenRef.DocumentoID, c.HuellaModelo, c.delCatalogo(), nil
}

// delCatalogo traduce lo que el resumen marca como «solo actualiza el modelo»:
// los cambios remotos y los conflictos resueltos como remoto. Requiere dm.mu.
func (c *comparacionViva) delCatalogo() []editing.CambioCatalogo {
	indice := func(i diff.Instantanea) map[string]diff.Elemento {
		m := map[string]diff.Elemento{}
		for _, e := range i.Elementos {
			m[e.ID] = e
		}
		return m
	}
	remoto, local := indice(c.Remoto), indice(c.Local)
	buscar := func(id string) diff.Elemento {
		if e, ok := remoto[id]; ok {
			return e
		}
		return local[id]
	}
	partes := func(i diff.Instantanea, padre string) []diff.Elemento {
		var r []diff.Elemento
		for _, e := range i.Elementos {
			if e.Padre == padre {
				r = append(r, e)
			}
		}
		return r
	}
	completar := func(x editing.CambioCatalogo) editing.CambioCatalogo {
		e := x.Elemento
		x.Tabla = buscar(e.Padre)
		ref, _, _ := strings.Cut(e.Propiedades["referencia"], "(")
		x.Referida = buscar(ref)
		if e.Tipo == "tabla" {
			lado := c.Remoto
			if x.Tipo == diff.Baja {
				lado = c.Local
			}
			x.Partes = partes(lado, e.ID)
			x.Referidas = map[string]diff.Elemento{}
			for _, p := range x.Partes {
				if r, _, ok := strings.Cut(p.Propiedades["referencia"], "("); ok {
					x.Referidas[r] = buscar(r)
				}
			}
		}
		return x
	}
	var cs []editing.CambioCatalogo
	for _, y := range c.Tres.Cambios {
		d := y.Diferencia
		if y.Origen != compare.OrigenRemoto {
			continue
		}
		e := d.Despues
		if d.Tipo == diff.Baja || e == nil {
			e = d.Antes
		}
		cs = append(cs, completar(editing.CambioCatalogo{ID: d.ID, Objeto: d.Objeto, Aspecto: d.Aspecto, Tipo: d.Tipo, Elemento: *e, Valor: d.ValorDespues}))
	}
	for _, y := range c.Tres.Conflictos {
		if y.Resolucion != compare.Remoto {
			continue
		}
		r, enRemoto := remoto[y.Objeto]
		l, enLocal := local[y.Objeto]
		nuevo := func(tipo diff.TipoDiferencia, aspecto string, e diff.Elemento, valor string) {
			cs = append(cs, completar(editing.CambioCatalogo{ID: y.ID, Objeto: y.Objeto, Aspecto: aspecto, Tipo: tipo, Elemento: e, Valor: valor}))
		}
		switch {
		case strings.HasPrefix(y.Remoto, "renombrado:") || strings.HasPrefix(y.Local, "renombrado:"):
			nuevo(diff.Renombrado, y.Aspecto, buscar(y.Objeto), "")
		case y.Aspecto != "existencia":
			nuevo(diff.Cambio, y.Aspecto, r, r.Propiedades[y.Aspecto])
		case enRemoto && !enLocal:
			nuevo(diff.Alta, "", r, "")
		case !enRemoto && enLocal:
			nuevo(diff.Baja, "", l, "")
		case enRemoto && r.Tipo == "columna":
			for _, a := range []string{"tipo", "nula", "predeterminado"} {
				if r.Propiedades[a] != l.Propiedades[a] {
					nuevo(diff.Cambio, a, r, r.Propiedades[a])
				}
			}
		case enRemoto:
			nuevo(diff.Cambio, y.Aspecto, r, "")
		}
	}
	return cs
}

// documentoDelModelo exige el modelo abierto, sin cambios desde la comparación.
func (s *ComparacionService) documentoDelModelo(id, huella string) (editing.Documento, error) {
	d, err := (&almacenEdicion{n: s.n}).Leer(id)
	if validation.Es(err, documents.CodigoNoEncontrado) {
		return d, validation.Nuevo(CodigoCmpModeloCerrado, nil)
	}
	if err == nil && huellaTexto(d.Texto) != huella {
		err = validation.Nuevo(CodigoCmpModeloCambiado, nil)
	}
	return d, err
}

func huellaTexto(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// ProponerModelo calcula los cambios del DBML sin escribir nada.
func (s *ComparacionService) ProponerModelo(x ProponerModeloDTO) (PropuestaModeloDTO, error) {
	out := PropuestaModeloDTO{Cambios: []CambioModeloDTO{}, Manuales: []ManualModeloDTO{}}
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return out, err
	}
	id, huella, cs, err := s.comparacionDeModelo(x.ComparacionID)
	if err != nil {
		return out, err
	}
	d, err := s.documentoDelModelo(id, huella)
	if err != nil {
		return out, err
	}
	if s.d.ModeloDBML == nil {
		return out, validation.Nuevo(CodigoCmpNoDisponible, nil)
	}
	r, err := editing.NuevoEditorDBML(s.d.ModeloDBML).ActualizarModelo(context.Background(), d.Texto, cs)
	if err != nil {
		return out, err
	}
	for _, c := range r.Aplicados {
		out.Cambios = append(out.Cambios, CambioModeloDTO{ID: c.ID, Objeto: c.Objeto, Aspecto: c.Aspecto, Antes: c.Antes, Despues: c.Despues})
	}
	for _, c := range r.Manuales {
		out.Manuales = append(out.Manuales, ManualModeloDTO{ID: c.ID, Objeto: c.Objeto, Aspecto: c.Aspecto, Motivo: c.Motivo})
	}
	if len(r.Cambios) == 0 {
		return out, nil
	}
	p, err := s.ed.ProponerTexto(operacionActualizarModelo, d.ID, d.Revision, r.Cambios)
	if err != nil {
		return out, err
	}
	out.PropuestaID = p.ID
	return out, nil
}

// AplicarModelo escribe una propuesta vigente como una sola operación.
func (s *ComparacionService) AplicarModelo(x PropuestaRefDTO) (ActualizacionModeloDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return ActualizacionModeloDTO{}, err
	}
	r, err := s.ed.Aplicar(context.Background(), x.PropuestaID, editing.Seleccion{})
	if err != nil {
		return ActualizacionModeloDTO{}, err
	}
	return ActualizacionModeloDTO{OperacionID: r.OperacionID}, nil
}

// DescartarModelo olvida una propuesta; el DBML conserva sus bytes.
func (s *ComparacionService) DescartarModelo(x PropuestaRefDTO) error {
	s.ed.Descartar(x.PropuestaID)
	return nil
}

// DeshacerModelo devuelve el documento a como estaba antes de actualizarlo.
func (s *ComparacionService) DeshacerModelo(x OperacionDTO) error {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return err
	}
	if err := validation.TextoMax("operacionId", x.OperacionID, diagrams.MaxID); err != nil {
		return err
	}
	_, err := s.n.deshacerOperacion(context.Background(), x.OperacionID)
	return err
}
