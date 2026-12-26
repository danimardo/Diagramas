package services

import (
	"context"
	"os"
	"path/filepath"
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

// registroDe busca la referencia de un documento. Si no la tiene con su
// identificador y es un documento suelto ya guardado, la busca con el que
// corresponde a su archivo (la referencia sigue al archivo, ver seguir).
func (di *DependenciasIngenieria) registroDe(ctx context.Context, documento string) (reverse.Registro, bool) {
	if reg, ok := di.registroPorID(documento); ok {
		return reg, true
	}
	if otro := di.idDeArchivo(ctx, documento); otro != "" {
		return di.registroPorID(otro)
	}
	return reverse.Registro{}, false
}

// idDeArchivo devuelve el identificador con el que se volverá a abrir el
// archivo de un documento suelto abierto: el del documento del proyecto que
// lo declara o el estable de su ruta. "" si no tiene otro.
func (di *DependenciasIngenieria) idDeArchivo(ctx context.Context, documento string) string {
	n := di.nucleo
	if n == nil || n.proyectoConDocumento(documento) != nil {
		return ""
	}
	inst, err := n.docs.Instantanea(documento)
	if err != nil || inst.Ruta == "" {
		return ""
	}
	id := ""
	if propio, ok := n.documentoDeProyecto(inst.Ruta); ok {
		id = propio.DocumentoID
	} else if id, err = n.hist.DocumentoPorRuta(ctx, filepath.Clean(inst.Ruta)); err != nil {
		n.degradado(err)
		return ""
	}
	if id == documento {
		return ""
	}
	return id
}

// seguir lleva la referencia de un documento al identificador que tendrá su
// archivo a partir de ahora (al guardarlo o incorporarlo a un proyecto). La
// anterior solo se retira si la nueva quedó guardada; la de un proyecto sin
// escritura no se toca.
func (di *DependenciasIngenieria) seguir(ctx context.Context, documento, nuevo string) error {
	reg, ok := di.registroDe(ctx, documento)
	if !ok || nuevo == "" || reg.DocumentoID == nuevo {
		return nil
	}
	anterior := reg.DocumentoID
	reg.DocumentoID = nuevo
	if err := di.guardarRegistro(ctx, reg); err != nil {
		return err
	}
	if p := di.escribibleDe(ctx, reg.ProyectoID); p != nil {
		raiz, err := os.OpenRoot(p.raiz)
		if err != nil {
			return err
		}
		err = reverse.NuevasReferencias(raiz).Quitar(anterior)
		_ = raiz.Close()
		if err != nil {
			return err
		}
		if err = di.nucleo.reempaquetar(p); err != nil {
			return err
		}
	}
	if _, ok := di.Almacen.PorDocumento(anterior); ok {
		return di.Almacen.Quitar(ctx, anterior)
	}
	return nil
}

// referenciaSuelta devuelve el identificador de la referencia que debe seguir
// a un documento suelto al guardarlo como otro archivo. "" si no tiene o si
// pertenece a un modelo de un proyecto, que se queda con ella.
func (n *Nucleo) referenciaSuelta(ctx context.Context, documento string) string {
	di := n.ingenieria.Load()
	if di == nil || di.Almacen == nil || n.proyectoConDocumento(documento) != nil {
		return ""
	}
	reg, ok := di.registroDe(ctx, documento)
	if !ok || n.proyectoConDocumento(reg.DocumentoID) != nil {
		return ""
	}
	return reg.DocumentoID
}

// seguirImportacion aplica seguir si 014 está compuesta. El documento ya está
// escrito: un fallo no deshace nada y la referencia anterior se conserva.
func (n *Nucleo) seguirImportacion(ctx context.Context, documento, nuevo string) {
	if di := n.ingenieria.Load(); di != nil && di.Almacen != nil {
		_ = di.seguir(ctx, documento, nuevo)
	}
}

// registroPorID busca la referencia: primero en el proyecto al que
// pertenece o en los abiertos, y después en la cuenta.
func (di *DependenciasIngenieria) registroPorID(documento string) (reverse.Registro, bool) {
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
