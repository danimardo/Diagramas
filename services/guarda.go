package services

import "diagramas/internal/policy"

// FijarGuarda conecta GuardaPolitica de 016 a las acciones bloqueables del
// escritorio (T006, RF-130). Sin guarda todo está permitido.
func (n *Nucleo) FijarGuarda(g *policy.Guarda) {
	if n != nil {
		n.guarda.Store(g)
	}
}

// iniciarTrabajo es exigir para un trabajo largo (016 T041, RF-073): la
// guarda lo cuenta como en curso hasta que se llame a fin, así la
// actualización espera y, si la mínima sube, el trabajo puede terminar. Quien
// llama difiere fin: ha de ejecutarse al terminar, fallar o cancelar.
func (n *Nucleo) iniciarTrabajo(op policy.Operacion) (fin func(), err error) {
	if n != nil {
		if g := n.guarda.Load(); g != nil {
			return g.Iniciar(op)
		}
	}
	return func() {}, nil
}

// exigir devuelve POL-RESTRINGIDO si la guarda no admite la operación.
func (n *Nucleo) exigir(op policy.Operacion) error {
	if n == nil {
		return nil
	}
	if g := n.guarda.Load(); g != nil {
		return g.Permitir(op)
	}
	return nil
}
