package services

import (
	"context"
	"os"
	"slices"

	"diagramas/internal/reverse"
	"diagramas/internal/trust"
)

// Referencias de importación en el proyecto (014, decisión del promotor del
// 21-12-2026). La referencia de cada documento importado vive en
// ingenieria/<documento>.json del proyecto, de modo que otra persona que lo
// abra puede comparar. Nunca guarda credenciales, cadena de conexión,
// servidor ni usuario. Las programaciones y los ajustes locales siguen en la
// cuenta (ingenieria.db).
//
// Opción conservadora (D-EJ-16): si el proyecto no está abierto, es de solo
// lectura o es una copia, la referencia se guarda en la cuenta como antes y
// no se modifica el proyecto. Al guardar de nuevo con el proyecto
// escribible, la referencia pasa al proyecto y se retira de la cuenta.

// escribibleDe devuelve el proyecto abierto si admite escritura.
func (di *DependenciasIngenieria) escribibleDe(ctx context.Context, proyecto string) *proyectoAbierto {
	if di == nil || di.nucleo == nil || proyecto == "" {
		return nil
	}
	p, err := di.nucleo.proyecto(proyecto)
	if err != nil || p.soloLectura || p.copia {
		return nil
	}
	di.nucleo.mu.Lock()
	recuperando := di.nucleo.enRecuperacion[p.id]
	di.nucleo.mu.Unlock()
	if recuperando || !di.nucleo.confianza.Permite(ctx, p.id, trust.RecursoProyecto, trust.Escritura) {
		return nil
	}
	return p
}

// referenciasDe lee las referencias guardadas en un proyecto abierto.
func (di *DependenciasIngenieria) referenciasDe(p *proyectoAbierto) ([]reverse.Registro, error) {
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return nil, err
	}
	defer raiz.Close()
	lista, err := reverse.NuevasReferencias(raiz).Listar()
	for i := range lista {
		lista[i].ProyectoID = p.id
	}
	return lista, err
}

// guardarRegistro guarda la referencia en el proyecto si es escribible y, si
// no, en la cuenta. Tras escribir en un paquete .diagramas lo reempaqueta.
func (di *DependenciasIngenieria) guardarRegistro(ctx context.Context, reg reverse.Registro) error {
	p := di.escribibleDe(ctx, reg.ProyectoID)
	if p == nil {
		return di.Almacen.Guardar(ctx, reg)
	}
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return err
	}
	err = reverse.NuevasReferencias(raiz).Guardar(reg)
	_ = raiz.Close()
	if err != nil {
		return err
	}
	if err = di.nucleo.reempaquetar(p); err != nil {
		return err
	}
	// Migra la referencia que pudiera haber quedado en la cuenta.
	if _, ok := di.Almacen.PorDocumento(reg.DocumentoID); ok {
		return di.Almacen.Quitar(ctx, reg.DocumentoID)
	}
	return nil
}

// registroDe busca la referencia de un documento: primero en el proyecto
// al que pertenece o en los abiertos, y después en la cuenta.
func (di *DependenciasIngenieria) registroDe(documento string) (reverse.Registro, bool) {
	if di.nucleo != nil {
		di.nucleo.mu.Lock()
		abiertos := make([]*proyectoAbierto, 0, len(di.nucleo.proyectos))
		for _, p := range di.nucleo.proyectos {
			abiertos = append(abiertos, p)
		}
		di.nucleo.mu.Unlock()
		slices.SortFunc(abiertos, func(a, b *proyectoAbierto) int { return compararTexto(a.id, b.id) })
		for _, p := range abiertos {
			raiz, err := os.OpenRoot(p.raiz)
			if err != nil {
				continue
			}
			reg, ok, errC := reverse.NuevasReferencias(raiz).Cargar(documento)
			_ = raiz.Close()
			if errC == nil && ok {
				reg.ProyectoID = p.id
				return reg, true
			}
		}
	}
	return di.Almacen.PorDocumento(documento)
}

// registrosDe reúne las referencias de un proyecto: las de su carpeta y las
// que siguen en la cuenta. Si un documento está en ambas, vale la del proyecto.
func (di *DependenciasIngenieria) registrosDe(proyecto string) []reverse.Registro {
	var out []reverse.Registro
	vistos := map[string]bool{}
	if di.nucleo != nil {
		if p, err := di.nucleo.proyecto(proyecto); err == nil {
			if regs, errR := di.referenciasDe(p); errR == nil {
				for _, r := range regs {
					out = append(out, r)
					vistos[r.DocumentoID] = true
				}
			}
		}
	}
	for _, r := range di.Almacen.DeProyecto(proyecto) {
		if !vistos[r.DocumentoID] {
			out = append(out, r)
		}
	}
	return out
}

func compararTexto(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
