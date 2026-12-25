package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/projects"
	"diagramas/internal/projects/complementos"
)

// Dónde vive el complemento visual (RF-045 y RF-045a). Los documentos de un
// proyecto lo llevan dentro del proyecto. Los sueltos lo guardan en la base
// local y, con la preferencia «compartido», además junto a la fuente.
const complementoCompartido = "compartido"

func (n *Nucleo) compartirComplemento() bool {
	if n.op.Preferencias == nil {
		return false
	}
	p, err := n.op.Preferencias.Obtener()
	return err == nil && p.ComplementoVisual == complementoCompartido
}

func (n *Nucleo) complementosLocales() *complementos.Almacen {
	if n.op.Base == nil {
		return nil
	}
	return complementos.Nuevo(n.op.Base)
}

func huellaDatos(d []byte) string {
	s := sha256.Sum256(d)
	return hex.EncodeToString(s[:])
}

// ubicacion rellena dónde se guarda el complemento del documento.
func (n *Nucleo) ubicacion(docID string, inst documents.Instantanea) documentoVisual {
	dv := documentoVisual{clave: "doc:" + docID, proyecto: n.proyectoDe(docID) != nil}
	if inst.Ruta != "" && filepath.IsAbs(inst.Ruta) {
		dv.ruta = projects.RutaComplemento(inst.Ruta)
		dv.clave = claveDestino(inst.Ruta)
	}
	return dv
}

// origenVisual es el resultado de conciliar el archivo y el registro local.
type origenVisual struct {
	datos []byte // nil: no hay nada guardado
	// previo es el estado local que el archivo, cambiado por fuera, sustituye.
	previo []byte
	huella string // la del archivo visto
	// escribir pide poner al día el archivo compartible.
	escribir bool
	local    bool // había registro local
}

// conciliar decide qué manda. Nunca destruye: lo que no manda sigue en su
// sitio o queda como paso de deshacer.
func (n *Nucleo) conciliar(docID string, dv documentoVisual) (origenVisual, error) {
	var o origenVisual
	archivo, errArchivo := leerLimitado(dv.ruta)
	hay := errArchivo == nil
	roto := errArchivo != nil && !errors.Is(errArchivo, os.ErrNotExist)
	if hay {
		o.huella = huellaDatos(archivo)
	}
	var reg complementos.Registro
	if locales := n.complementosLocales(); locales != nil {
		var err error
		if reg, o.local, err = locales.Leer(context.Background(), dv.clave, docID); err != nil {
			n.degradado(err)
		}
	}
	compartido := dv.proyecto || n.compartirComplemento()
	switch {
	case roto && (!o.local || compartido):
		return o, ilegible("lectura")
	case !o.local:
		if hay {
			o.datos = archivo
		}
	case roto:
		o.datos, o.huella = reg.Datos, reg.Huella
	case !hay:
		o.datos, o.escribir = reg.Datos, compartido
	case bytes.Equal(archivo, reg.Datos):
		o.datos = archivo
	case o.huella == reg.Huella: // solo cambió lo local
		o.datos, o.escribir = reg.Datos, compartido
	case compartido: // el archivo cambió por fuera
		if _, err := desdeBytes(archivo); err != nil {
			return o, err
		}
		o.datos, o.previo = archivo, reg.Datos
	default: // en local manda lo local y el archivo no se toca (CA-046)
		o.datos, o.huella = reg.Datos, reg.Huella
	}
	return o, nil
}

// cargarVisual construye el estado de un documento. Debe llamarse con el
// almacén bloqueado.
func (a *almacenVisual) cargarVisual(n *Nucleo, docID string, inst documents.Instantanea) (*documentoVisual, error) {
	dv := n.ubicacion(docID, inst)
	o, err := n.conciliar(docID, dv)
	if err != nil {
		return nil, err
	}
	dv.huella = o.huella
	if o.datos == nil {
		dv.estado, err = vacioEstado()
	} else {
		dv.estado, err = desdeBytes(o.datos)
	}
	if err != nil {
		return nil, err
	}
	actual, err := componerCopia(dv.estado)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	inicial := actual
	if o.previo != nil {
		inicial = o.previo
	}
	n.degradado(n.hist.IniciarDeshacer(ctx, docID, history.AmbitoComplemento, inicial))
	if o.previo != nil {
		n.degradado(n.hist.RegistrarEstado(ctx, history.EntradaDeshacer{DocumentoID: docID, Grupo: "complemento-externo", Origen: "lienzo",
			Ambito: history.AmbitoComplemento, HuellaComplemento: dv.estado.base.Huella(), Datos: actual}))
	}
	locales := n.complementosLocales()
	if locales == nil || !o.local || inst.SoloLectura || dv.estado.base.Posterior() {
		return &dv, nil
	}
	switch {
	case dv.proyecto:
		// Un suelto que pasó a un proyecto: el proyecto se queda con lo suyo.
		if o.escribir {
			if err = a.escribirComplemento(dv.ruta, o.datos); err != nil {
				n.degradado(err)
				return &dv, nil
			}
		}
		n.degradado(locales.Borrar(ctx, dv.clave))
	case o.escribir || o.previo != nil:
		n.degradado(a.persistir(n, docID, &dv, o.datos))
	}
	return &dv, nil
}

// componerCopia serializa el estado aunque su formato sea posterior.
func componerCopia(e *estadoVisual) ([]byte, error) {
	c, err := e.copia()
	if err != nil {
		return nil, err
	}
	return c.componerSobreBase()
}

// persistir guarda el estado donde toca: el proyecto, o la base local y, si se
// comparte, el archivo junto a la fuente.
func (a *almacenVisual) persistir(n *Nucleo, docID string, dv *documentoVisual, datos []byte) error {
	locales := n.complementosLocales()
	if dv.proyecto || locales == nil {
		return a.escribirComplemento(dv.ruta, datos)
	}
	huella := dv.huella
	if dv.ruta != "" && n.compartirComplemento() {
		if err := a.escribirComplemento(dv.ruta, datos); err != nil {
			return err
		}
		huella = huellaDatos(datos)
	}
	if err := locales.Guardar(context.Background(), dv.clave, docID, complementos.Registro{Datos: datos, Huella: huella}); err != nil {
		n.degradado(err)
		return validacionEscritura()
	}
	dv.huella = huella
	return nil
}

// reubicar sigue a un documento que cambió de ruta (primer guardado, Guardar
// como): lo suyo se escribe en el sitio nuevo.
func (a *almacenVisual) reubicar(n *Nucleo, docID string, dv *documentoVisual, inst documents.Instantanea) error {
	nueva := n.ubicacion(docID, inst)
	if nueva.clave == dv.clave && nueva.proyecto == dv.proyecto {
		return nil
	}
	dv.ruta, dv.clave, dv.proyecto, dv.huella = nueva.ruta, nueva.clave, nueva.proyecto, ""
	if archivo, err := leerLimitado(dv.ruta); err == nil {
		dv.huella = huellaDatos(archivo)
	}
	if inst.SoloLectura || dv.estado.base.Posterior() {
		return nil
	}
	datos, err := componerCopia(dv.estado)
	if err != nil {
		return err
	}
	return a.persistir(n, docID, dv, datos)
}

// recargarSueltos aplica un cambio de la preferencia a los documentos sueltos
// ya cargados, sin esperar a que se vuelvan a abrir.
func (a *almacenVisual) recargarSueltos(n *Nucleo) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, dv := range a.docs {
		inst, err := n.docs.Instantanea(id)
		if err != nil || n.proyectoDe(id) != nil {
			continue
		}
		nuevo, err := a.cargarVisual(n, id, inst)
		if err != nil {
			n.degradado(err)
			continue
		}
		nuevo.estado.revision = dv.estado.revision + 1
		a.docs[id] = nuevo
		n.emitir(EventoComplementoCambio, ComplementoCambioDTO{DocumentoID: id, RevisionVisual: nuevo.estado.revision})
	}
}

// complementoParaIncorporar es lo que un documento suelto lleva al proyecto
// (RF-045); nil si no tiene nada.
func (n *Nucleo) complementoParaIncorporar(docID string) []byte {
	inst, err := n.docs.Instantanea(docID)
	if err != nil {
		return nil
	}
	o, err := n.conciliar(docID, n.ubicacion(docID, inst))
	if err != nil {
		return nil // ilegible: el original se queda donde está
	}
	return o.datos
}
