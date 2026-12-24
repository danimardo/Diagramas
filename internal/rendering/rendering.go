// Package rendering planifica las escenas de cada documento (003, R-003):
// valida la solicitud antes de invocar un motor, mantiene una sola operación
// activa por documento, aplica solo el resultado de la revisión vigente y,
// sin interpretación válida, conserva la última escena válida como obsoleta
// (RF-102). No depende de Wails ni de ningún motor concreto.
package rendering

import (
	"context"
	"os"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// maxOperaciones terminadas que se conservan para consultar su resultado.
const maxOperaciones = 256

type claveTemporal struct{}

// Temporal devuelve la carpeta temporal de la operación en curso. El
// planificador la borra al terminar, también al cancelar. Vacía fuera de una
// operación.
func Temporal(ctx context.Context) string {
	d, _ := ctx.Value(claveTemporal{}).(string)
	return d
}

type operacion struct {
	id        string
	doc       string
	rev       int64
	cancelar  context.CancelFunc
	terminada bool
	resultado diagrams.ResultadoEscena
}

type documento struct {
	vigente      int64
	conVigente   bool
	activa       *operacion
	escena       *diagrams.Escena
	ultimaValida *diagrams.Escena
	// codigoError es el primer diagnóstico de error de la escena vigente.
	codigoError string
}

// Planificador de escenas.
type Planificador struct {
	mu         sync.Mutex
	motores    map[diagrams.Lenguaje]diagrams.Motor
	admitidos  []diagrams.Lenguaje
	ops        map[string]*operacion
	terminadas []string
	docs       map[string]*documento
	alTerminar func(documentoID string, revision int64, operacionID string)
	wg         sync.WaitGroup
}

// Nuevo crea un planificador con los motores dados; cada lenguaje lo atiende
// el primer motor que lo declara.
func Nuevo(motores ...diagrams.Motor) *Planificador {
	p := &Planificador{motores: map[diagrams.Lenguaje]diagrams.Motor{}, ops: map[string]*operacion{}, docs: map[string]*documento{}}
	for _, m := range motores {
		for _, l := range m.Capacidades().Lenguajes {
			if _, ok := p.motores[l]; !ok {
				p.motores[l] = m
				p.admitidos = append(p.admitidos, l)
			}
		}
	}
	return p
}

// AlTerminar fija el aviso de escena lista (evento escena:lista). Solo avisa
// de resultados aplicados a la revisión vigente.
func (p *Planificador) AlTerminar(f func(documentoID string, revision int64, operacionID string)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.alTerminar = f
}

// Admitidos devuelve los lenguajes con motor.
func (p *Planificador) Admitidos() []diagrams.Lenguaje { return p.admitidos }

func (p *Planificador) doc(id string) *documento {
	d := p.docs[id]
	if d == nil {
		d = &documento{}
		p.docs[id] = d
	}
	return d
}

// FijarRevision publica la revisión vigente del documento (documento:revision
// de 002) y cancela la operación activa de una revisión anterior.
func (p *Planificador) FijarRevision(documentoID string, revision int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	d := p.doc(documentoID)
	d.vigente, d.conVigente = revision, true
	if d.activa != nil && d.activa.rev != revision {
		d.activa.cancelar()
	}
}

// Solicitar acepta la solicitud y devuelve el identificador de operación.
// Aceptada no es terminada: el resultado se consulta con Resultado.
func (p *Planificador) Solicitar(s diagrams.SolicitudEscena) (string, error) {
	if err := s.Validar(p.admitidos); err != nil {
		return "", err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.solicitar(s)
}

// Compartir es Solicitar para quien solo necesita la escena de esa revisión:
// si ya hay una operación en curso, devuelve la suya en vez de cancelarla (una
// operación cancelada no avisa y quien la pidió se quedaría esperando). propia
// indica que la creó esta llamada y que puede cancelarla.
func (p *Planificador) Compartir(s diagrams.SolicitudEscena) (string, bool, error) {
	if err := s.Validar(p.admitidos); err != nil {
		return "", false, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if d := p.docs[s.DocumentoID]; d != nil && d.activa != nil && d.activa.rev == s.Revision {
		return d.activa.id, false, nil
	}
	id, err := p.solicitar(s)
	return id, err == nil, err
}

// solicitar crea la operación; requiere p.mu.
func (p *Planificador) solicitar(s diagrams.SolicitudEscena) (string, error) {
	d := p.doc(s.DocumentoID)
	switch {
	case d.conVigente && s.Revision < d.vigente:
		return "", validation.Nuevo(diagrams.CodigoRevisionDesconocida, nil)
	case !d.conVigente || s.Revision > d.vigente:
		d.vigente, d.conVigente = s.Revision, true
	}
	if d.activa != nil {
		d.activa.cancelar()
	}
	ctx, cancelar := context.WithCancel(context.Background())
	op := &operacion{id: ids.Nuevo(), doc: s.DocumentoID, rev: s.Revision, cancelar: cancelar}
	s.OperacionID = op.id
	p.ops[op.id] = op
	d.activa = op
	p.wg.Go(func() { p.ejecutar(ctx, op, p.motores[s.Lenguaje], s) })
	return op.id, nil
}

func (p *Planificador) ejecutar(ctx context.Context, op *operacion, m diagrams.Motor, s diagrams.SolicitudEscena) {
	defer op.cancelar()
	dir, err := os.MkdirTemp("", "diagramas-escena-*")
	if err == nil {
		ctx = context.WithValue(ctx, claveTemporal{}, dir)
	}
	r, errMotor := m.Renderizar(ctx, s)
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
	p.finalizar(op, s, r, errMotor, ctx.Err())
}

func obsoleta(e *diagrams.Escena) *diagrams.Escena {
	if e == nil {
		return nil
	}
	c := *e
	c.Estado = diagrams.Obsoleta
	return &c
}

func cancelada(op *operacion, motivo string) diagrams.ResultadoEscena {
	return diagrams.ResultadoEscena{OperacionID: op.id, Estado: diagrams.Cancelada, Diagnosticos: []diagrams.Diagnostico{{
		Codigo: diagrams.CodigoCancelada, Gravedad: diagrams.Informacion, Clase: diagrams.Semantica,
		Parametros: map[string]string{"motivo": motivo}, DocumentoID: op.doc,
	}}}
}

func (p *Planificador) finalizar(op *operacion, s diagrams.SolicitudEscena, r diagrams.ResultadoEscena, errMotor, errCtx error) {
	p.mu.Lock()
	d := p.doc(op.doc)
	activa := d.activa == op
	if activa {
		d.activa = nil
	}
	var res diagrams.ResultadoEscena
	aviso := p.alTerminar
	switch {
	case errCtx != nil || !activa:
		res, aviso = cancelada(op, "cancelada"), nil
	case d.vigente != op.rev:
		res, aviso = cancelada(op, "revision-superada"), nil
	default:
		res = p.componer(d, op, s, r, errMotor)
	}
	op.resultado, op.terminada = res, true
	p.terminadas = append(p.terminadas, op.id)
	if len(p.terminadas) > maxOperaciones {
		delete(p.ops, p.terminadas[0])
		p.terminadas = p.terminadas[1:]
	}
	p.mu.Unlock()
	if aviso != nil {
		aviso(op.doc, op.rev, op.id)
	}
}

// componer valida la salida del motor y decide la escena del documento.
func (p *Planificador) componer(d *documento, op *operacion, s diagrams.SolicitudEscena, r diagrams.ResultadoEscena, errMotor error) diagrams.ResultadoEscena {
	fallo := func(err error) diagrams.ResultadoEscena {
		d.escena = obsoleta(d.ultimaValida)
		return diagrams.ResultadoEscena{OperacionID: op.id, Estado: diagrams.Fallida, Escena: d.escena, Diagnosticos: []diagrams.Diagnostico{diagrams.DesdeError(err, op.doc)}}
	}
	if errMotor != nil {
		return fallo(errMotor)
	}
	diags := make([]diagrams.Diagnostico, 0, len(r.Diagnosticos))
	for _, x := range r.Diagnosticos {
		x.DocumentoID = op.doc
		if err := x.Validar(); err != nil {
			return fallo(err)
		}
		diags = append(diags, x)
	}
	if r.Escena == nil {
		// Sin interpretación válida: la última escena válida, obsoleta (RF-052).
		d.escena = obsoleta(d.ultimaValida)
		return diagrams.ResultadoEscena{OperacionID: op.id, Estado: diagrams.Terminada, Escena: d.escena, Diagnosticos: diags}
	}
	e := *r.Escena
	e.DocumentoID, e.Revision, e.Estado = s.DocumentoID, s.Revision, diagrams.Vigente
	if err := e.Validar(); err != nil {
		return fallo(err)
	}
	d.ultimaValida, d.escena = &e, &e
	d.codigoError = ""
	for _, x := range diags {
		if x.Gravedad == diagrams.Error {
			d.codigoError = x.Codigo
			break
		}
	}
	return diagrams.ResultadoEscena{OperacionID: op.id, Estado: diagrams.Terminada, Escena: &e, Diagnosticos: diags}
}

// Resultado devuelve el resultado de una operación y si ha terminado.
func (p *Planificador) Resultado(operacionID string) (diagrams.ResultadoEscena, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	op := p.ops[operacionID]
	if op == nil {
		return diagrams.ResultadoEscena{}, false, validation.Nuevo(diagrams.CodigoOperacionDesconocida, nil)
	}
	if !op.terminada {
		return diagrams.ResultadoEscena{OperacionID: op.id}, false, nil
	}
	return op.resultado, true, nil
}

// Cancelar pide cancelar una operación; desconocida o terminada no hace nada.
func (p *Planificador) Cancelar(operacionID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if op := p.ops[operacionID]; op != nil && !op.terminada {
		op.cancelar()
	}
}

// Escena devuelve la escena aplicada al documento: vigente u obsoleta.
func (p *Planificador) Escena(documentoID string) *diagrams.Escena {
	p.mu.Lock()
	defer p.mu.Unlock()
	if d := p.docs[documentoID]; d != nil && d.escena != nil {
		c := *d.escena
		return &c
	}
	return nil
}

// CodigoError devuelve el código del primer diagnóstico de error de la escena
// de esa revisión, o "" si se produjo sin errores. Un motor puede dibujar una
// escena parcial y avisar de lo que falta (RF-053).
func (p *Planificador) CodigoError(documentoID string, revision int64) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	d := p.docs[documentoID]
	if d == nil || d.escena == nil || d.escena.Revision != revision {
		return ""
	}
	return d.codigoError
}

// Cerrar cancela las operaciones en curso y espera a que terminen.
func (p *Planificador) Cerrar() {
	p.mu.Lock()
	for _, op := range p.ops {
		if !op.terminada {
			op.cancelar()
		}
	}
	p.mu.Unlock()
	p.wg.Wait()
}
