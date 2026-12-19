//go:build windows

package oficial

import (
	"context"

	"diagramas/internal/platform/windows/jobs"
)

// contener mete el proceso en un Job Object con límite de memoria; al
// cancelar el contexto termina el árbol. liberar cierra el trabajo, lo que
// mata cualquier proceso restante (KILL_ON_JOB_CLOSE).
func contener(ctx context.Context, pid int) (func(), error) {
	j, err := jobs.Nuevo(LimiteJob)
	if err != nil {
		return nil, err
	}
	if err = j.Asignar(pid); err != nil {
		_ = j.Cerrar()
		return nil, err
	}
	fin := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = j.Terminar()
		case <-fin:
		}
	}()
	return func() {
		close(fin)
		_ = j.Cerrar()
	}, nil
}
