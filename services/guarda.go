package services

import "diagramas/internal/policy"

// FijarGuarda conecta GuardaPolitica de 016 a las acciones bloqueables del
// escritorio (T006, RF-130). Sin guarda todo está permitido.
func (n *Nucleo) FijarGuarda(g *policy.Guarda) {
	if n != nil {
		n.guarda.Store(g)
	}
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
