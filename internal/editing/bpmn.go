package editing

import (
	"context"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/bpmn"
)

// EditorBPMN aplica la matriz de D-008-1 (008 T011) con bpmn.Editar, en XML
// y en la sintaxis textual, y verifica cada propuesta volviendo a analizar.
type EditorBPMN struct{ an *bpmn.Analizador }

// NuevoEditorBPMN crea el editor sobre el analizador de 008.
func NuevoEditorBPMN(an *bpmn.Analizador) *EditorBPMN { return &EditorBPMN{an: an} }

var _ Editor = (*EditorBPMN)(nil)

// Capacidades publica la matriz de D-008-1.
func (*EditorBPMN) Capacidades() []Capacidad {
	var out []Capacidad
	for _, c := range bpmn.Matriz() {
		out = append(out, Capacidad{Lenguaje: diagrams.LenguajeBPMN, Operacion: string(c.Operacion), Estado: estadoDe(string(c.Estado)), Motivo: c.Motivo})
	}
	return out
}

// conRango reúne lo que tiene identificador BPMN y rango en la fuente.
type conRango struct {
	id     string
	nombre string
	rango  diagrams.Rango
}

func identificablesBPMN(m *bpmn.Modelo) []conRango {
	var out []conRango
	for _, c := range m.Colaboraciones {
		for _, p := range c.Participantes {
			out = append(out, conRango{p.ID, p.Nombre, p.Rango})
		}
		for _, f := range c.Flujos {
			out = append(out, conRango{f.ID, f.Nombre, f.Rango})
		}
	}
	for _, p := range m.Procesos {
		for _, l := range p.Carriles {
			out = append(out, conRango{l.ID, l.Nombre, l.Rango})
		}
		for _, e := range p.Elementos {
			out = append(out, conRango{e.ID, e.Nombre, e.Rango})
		}
		for _, f := range p.Flujos {
			out = append(out, conRango{f.ID, f.Nombre, f.Rango})
		}
	}
	return out
}

// proponerGeometrias escribe en BPMN DI la geometría de varios elementos.
func (e *EditorBPMN) proponerGeometrias(ctx context.Context, f languages.Fuente, m *bpmn.Modelo, diags []diagrams.Diagnostico, op OperacionGrafica) (CambiosDocumento, error) {
	if op.Tipo != string(bpmn.OpMover) && op.Tipo != string(bpmn.OpRedimensionar) {
		return CambiosDocumento{}, noValida("geometrias")
	}
	var geos []bpmn.GeometriaForma
	escena := map[string]diagrams.ID{}
	for _, g := range op.Geometrias {
		x, ok := idBPMN(m, g.ElementoID)
		if !ok {
			return CambiosDocumento{}, noValida("elemento")
		}
		escena[x.id] = g.ElementoID
		geos = append(geos, bpmn.GeometriaForma{Elemento: x.id, Geometria: g.Rect})
	}
	r, sin, err := bpmn.EditarGeometria(f.Texto, m, geos)
	if err != nil {
		return CambiosDocumento{}, traducirError(err)
	}
	cd := CambiosDocumento{SoloComplemento: r.SoloComplemento, Cambios: r.Cambios, Regeneracion: r.RequiereConfirmacion}
	for _, id := range sin {
		cd.SinForma = append(cd.SinForma, escena[id])
	}
	if r.SoloComplemento {
		return cd, nil
	}
	nuevo, err := AplicarCambios(f.Texto, r.Cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	m2, diags2, err := e.an.Analizar(ctx, nuevo)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m2 == nil || !sinErroresNuevos(diags, diags2) {
		return CambiosDocumento{}, verificacionFallida("fuente-no-valida")
	}
	if len(identificablesBPMN(m)) != len(identificablesBPMN(m2)) || len(m.Formas) != len(m2.Formas) {
		return CambiosDocumento{}, verificacionFallida("escena-distinta")
	}
	return cd, nil
}

// idBPMN traduce un identificador de la escena al atributo id de BPMN: el
// elemento de la escena y el del modelo comparten rango sobre la revisión.
func idBPMN(m *bpmn.Modelo, id diagrams.ID) (conRango, bool) {
	if id == "" {
		return conRango{}, false
	}
	e := bpmn.Escena(m)
	var r *diagrams.Rango
	for _, el := range e.Elementos {
		if el.ID == id {
			r = el.Rango
		}
	}
	for _, rel := range e.Relaciones {
		if rel.ID == id {
			r = rel.Rango
		}
	}
	if r == nil {
		return conRango{}, false
	}
	var hallado conRango
	n := 0
	for _, x := range identificablesBPMN(m) {
		if x.rango == *r {
			hallado = x
			n++
		}
	}
	return hallado, n == 1
}

func numeroParam(op OperacionGrafica, clave string) (float64, bool) {
	v, err := strconv.ParseFloat(parametro(op, clave), 64)
	return v, err == nil
}

// edicionBPMN traduce la operación gráfica a la edición de 008.
func edicionBPMN(m *bpmn.Modelo, op OperacionGrafica) (bpmn.Edicion, error) {
	ed := bpmn.Edicion{Operacion: bpmn.Operacion(op.Tipo), Nombre: parametro(op, "nombre"), ID: parametro(op, "id"),
		Tipo: bpmn.Tipo(parametro(op, "tipo")), Proceso: parametro(op, "proceso"), Carril: parametro(op, "carril")}
	switch ed.Operacion {
	case bpmn.OpCrearTarea, bpmn.OpCrearEvento, bpmn.OpCrearCompuerta, bpmn.OpEditarEjecutable:
		return ed, nil
	case bpmn.OpCrearFlujo:
		o, ok1 := idBPMN(m, diagrams.ID(parametro(op, "origen")))
		d, ok2 := idBPMN(m, diagrams.ID(parametro(op, "destino")))
		if !ok1 || !ok2 {
			return ed, noValida("extremo")
		}
		ed.Origen, ed.Destino = o.id, d.id
		return ed, nil
	}
	x, ok := idBPMN(m, op.ElementoID)
	if !ok {
		return ed, noValida("elemento")
	}
	ed.Elemento = x.id
	if ed.Operacion == bpmn.OpMover || ed.Operacion == bpmn.OpRedimensionar {
		var g diagrams.Rect
		var ok1, ok2, ok3, ok4 bool
		g.X, ok1 = numeroParam(op, "x")
		g.Y, ok2 = numeroParam(op, "y")
		g.Ancho, ok3 = numeroParam(op, "ancho")
		g.Alto, ok4 = numeroParam(op, "alto")
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return ed, noValida("geometria")
		}
		ed.Geometria = &g
	}
	return ed, nil
}

// Proponer calcula los cambios mínimos de la operación.
func (e *EditorBPMN) Proponer(ctx context.Context, f languages.Fuente, _ *diagrams.Escena, op OperacionGrafica) (CambiosDocumento, error) {
	if e.an == nil {
		return CambiosDocumento{}, noAdmitida(MotivoSinEditor)
	}
	if _, err := Validar(e.Capacidades(), op.Tipo); err != nil {
		return CambiosDocumento{}, err
	}
	m, diags, err := e.an.Analizar(ctx, f.Texto)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m == nil {
		return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
	}
	if len(op.Geometrias) > 0 {
		return e.proponerGeometrias(ctx, f, m, diags, op)
	}
	ed, err := edicionBPMN(m, op)
	if err != nil {
		return CambiosDocumento{}, err
	}
	r, err := bpmn.Editar(f.Texto, m, ed)
	if err != nil {
		return CambiosDocumento{}, traducirError(err)
	}
	if r.SoloComplemento {
		return CambiosDocumento{SoloComplemento: true}, nil
	}
	nuevo, err := AplicarCambios(f.Texto, r.Cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	m2, diags2, err := e.an.Analizar(ctx, nuevo)
	if err != nil {
		return CambiosDocumento{}, err
	}
	if m2 == nil || !sinErroresNuevos(diags, diags2) {
		return CambiosDocumento{}, verificacionFallida("fuente-no-valida")
	}
	if !comprobarBPMN(m, m2, ed) {
		return CambiosDocumento{}, verificacionFallida("escena-distinta")
	}
	return CambiosDocumento{Cambios: r.Cambios, Regeneracion: r.RequiereConfirmacion}, nil
}

func buscarBPMN(m *bpmn.Modelo, id string) (conRango, bool) {
	for _, x := range identificablesBPMN(m) {
		if x.id == id {
			return x, true
		}
	}
	return conRango{}, false
}

// comprobarBPMN coteja el modelo resultante con la operación pedida.
func comprobarBPMN(antes, despues *bpmn.Modelo, ed bpmn.Edicion) bool {
	na, nd := len(identificablesBPMN(antes)), len(identificablesBPMN(despues))
	switch ed.Operacion {
	case bpmn.OpRenombrar:
		x, ok := buscarBPMN(despues, ed.Elemento)
		return ok && x.nombre == ed.Nombre && na == nd
	case bpmn.OpCrearTarea, bpmn.OpCrearEvento, bpmn.OpCrearCompuerta, bpmn.OpCrearFlujo:
		_, ok := buscarBPMN(despues, ed.ID)
		return ok && nd > na
	case bpmn.OpBorrar:
		_, ok := buscarBPMN(despues, ed.Elemento)
		return !ok && nd < na
	}
	return na == nd
}

// Fragmentos devuelve los elementos con identificador de una fuente que
// compila. Con errores, 008 no tiene modelo y no hay fragmentos aislables.
func (e *EditorBPMN) Fragmentos(ctx context.Context, f languages.Fuente) ([]Fragmento, error) {
	if e.an == nil {
		return nil, nil
	}
	m, _, err := e.an.Analizar(ctx, f.Texto)
	if err != nil || m == nil {
		return nil, err
	}
	esc := bpmn.Escena(m)
	var out []Fragmento
	for _, el := range esc.Elementos {
		if el.Rango != nil {
			out = append(out, Fragmento{ElementoID: el.ID, Rango: *el.Rango})
		}
	}
	for _, r := range esc.Relaciones {
		if r.Rango != nil {
			out = append(out, Fragmento{ElementoID: r.ID, Rango: *r.Rango})
		}
	}
	return out, nil
}
