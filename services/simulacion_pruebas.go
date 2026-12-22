//go:build server

package services

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"diagramas/internal/recovery"
)

// SimularInterrupcion deja en el diario una operación de guardado sin
// completar sobre el primer documento del proyecto abierto en raiz y avisa a
// la interfaz, como si la aplicación se hubiera cortado a mitad (UI-TEST-009).
// Solo existe en la server build de pruebas: la server build no puede cortar
// su propio proceso a mitad de una escritura.
func (n *Nucleo) SimularInterrupcion(ctx context.Context, raiz string) error {
	var p *proyectoAbierto
	n.mu.Lock()
	for _, x := range n.proyectos {
		if strings.EqualFold(filepath.Clean(x.raiz), filepath.Clean(raiz)) {
			p = x
			break
		}
	}
	n.mu.Unlock()
	if p == nil || p.m == nil || len(p.m.Documentos) == 0 {
		return errors.New("proyecto no abierto")
	}
	d := p.m.Documentos[0]
	if _, err := n.diario.Preparar(ctx, recovery.Operacion{ProyectoID: p.id, Raiz: p.raiz, Tipo: "guardar",
		Elementos: []recovery.Elemento{{DocumentoID: d.ID, Ruta: d.Ruta, Datos: []byte("final")}}}); err != nil {
		return err
	}
	n.emitir(EventoRecuperacionPendiente, RecuperacionPendienteEventoDTO{Proyectos: n.refrescarRecuperacion(ctx)})
	return nil
}
