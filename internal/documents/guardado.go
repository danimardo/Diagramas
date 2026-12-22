package documents

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

// Sistema es el acceso a archivos que usa el guardado, sustituible en las
// pruebas para simular disco lleno, cambios externos y destinos bloqueados.
type Sistema interface {
	LeerArchivo(ruta string) ([]byte, error)
	Info(ruta string) (fs.FileInfo, error)
	// EscribirTemporal crea un temporal en dir, escribe datos, lo fuerza a
	// disco y lo cierra. Si falla, no deja el temporal.
	EscribirTemporal(dir, patron string, datos []byte) (string, error)
	Renombrar(origen, destino string) error
	Borrar(ruta string) error
}

// SistemaOS usa el sistema de archivos real.
type SistemaOS struct{}

// LeerArchivo lee un archivo completo.
func (SistemaOS) LeerArchivo(ruta string) ([]byte, error) { return os.ReadFile(ruta) } //nolint:gosec // ruta elegida por el usuario

// Info devuelve los metadatos de un archivo.
func (SistemaOS) Info(ruta string) (fs.FileInfo, error) { return os.Stat(ruta) }

// EscribirTemporal escribe un temporal forzado a disco.
func (SistemaOS) EscribirTemporal(dir, patron string, datos []byte) (string, error) {
	f, err := os.CreateTemp(dir, patron)
	if err != nil {
		return "", err
	}
	nombre := f.Name()
	if _, err = f.Write(datos); err == nil {
		err = f.Sync()
	}
	if errCerrar := f.Close(); err == nil {
		err = errCerrar
	}
	if err != nil {
		_ = os.Remove(nombre) // el temporal incompleto no sirve para recuperar
		return "", err
	}
	return nombre, nil
}

// Renombrar sustituye destino por origen; en Windows reemplaza el destino.
func (SistemaOS) Renombrar(origen, destino string) error { return os.Rename(origen, destino) }

// Borrar elimina un archivo.
func (SistemaOS) Borrar(ruta string) error { return os.Remove(ruta) }

// Códigos de Windows que interesan al guardado. Son números del sistema, no
// llamadas a su API, así que se mantienen aquí junto al único consumidor.
const (
	errorSharingViolation = syscall.Errno(32)
	errorLockViolation    = syscall.Errno(33)
	errorHandleDiskFull   = syscall.Errno(39)
	errorDiskFull         = syscall.Errno(112)
)

func sinEspacio(err error) bool {
	return errors.Is(err, errorDiskFull) || errors.Is(err, errorHandleDiskFull) || errors.Is(err, syscall.ENOSPC)
}

func bloqueado(err error) bool {
	return errors.Is(err, errorSharingViolation) || errors.Is(err, errorLockViolation) || errors.Is(err, fs.ErrPermission)
}

// Reintentos de un destino bloqueado (T033): tres intentos en menos de 1 s.
const (
	intentosRenombrar = 3
	esperaRenombrar   = 300 * time.Millisecond
)

// RenombrarConReintento sustituye destino por origen y reintenta, con el tope
// de T033, solo mientras el fallo sea transitorio (compartición, bloqueo o
// acceso denegado). Devuelve el último error; el temporal es del llamador.
func RenombrarConReintento(s Sistema, esperar func(time.Duration), origen, destino string) error {
	var err error
	for i := range intentosRenombrar {
		if err = s.Renombrar(origen, destino); err == nil || !bloqueado(err) {
			break
		}
		if i < intentosRenombrar-1 {
			esperar(esperaRenombrar)
		}
	}
	return err
}

func errorDeEscritura(err error) error {
	switch {
	case sinEspacio(err):
		return validation.Nuevo(CodigoSinEspacio, nil)
	case errors.Is(err, fs.ErrPermission):
		return validation.Nuevo(CodigoSinPermiso, map[string]string{"motivo": "sin-permiso"})
	default:
		return validation.Nuevo(CodigoSinPermiso, map[string]string{"motivo": "escritura"})
	}
}

// leerHuella lee el archivo y su huella.
func (a *Almacen) leerHuella(ruta string) (Huella, []byte, error) {
	info, err := a.op.Sistema.Info(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return Huella{}, nil, validation.Nuevo(CodigoNoEncontrado, nil)
	}
	if err != nil {
		return Huella{}, nil, validation.Nuevo(CodigoSinPermiso, map[string]string{"motivo": "lectura"})
	}
	if info.Size() > MaxTexto {
		return Huella{}, nil, validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "texto"})
	}
	datos, err := a.op.Sistema.LeerArchivo(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return Huella{}, nil, validation.Nuevo(CodigoNoEncontrado, nil)
	}
	if err != nil {
		return Huella{}, nil, validation.Nuevo(CodigoSinPermiso, map[string]string{"motivo": "lectura"})
	}
	return Huella{SHA: huellaDe(datos), Tamano: int64(len(datos)), Modificado: info.ModTime().UTC()}, datos, nil
}

// cambiado indica si el archivo ya no es el esperado. Un archivo borrado
// también cuenta como cambio.
func (a *Almacen) cambiado(ruta string, esperada Huella) (Huella, bool) {
	actual, _, err := a.leerHuella(ruta)
	if err != nil {
		return Huella{}, true
	}
	return actual, actual.SHA != esperada.SHA
}

// ResultadoGuardado es el resultado real de un guardado (RF-014).
type ResultadoGuardado struct {
	DocumentoID string
	Revision    int64
	Ruta        string
}

// Guardar escribe el documento en su ruta con el procedimiento de R-005. No
// responde hasta sustituir el archivo o fallar.
func (a *Almacen) Guardar(ctx context.Context, id string) (ResultadoGuardado, error) {
	d, err := a.doc(id)
	if err != nil {
		return ResultadoGuardado{}, err
	}
	d.guardar.Lock()
	defer d.guardar.Unlock()
	d.mu.Lock()
	switch {
	case d.soloLectura:
		d.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoSoloLectura, nil)
	case d.estado == EnConflicto:
		d.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoConflicto, nil)
	case d.ruta == "":
		d.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoRutaNoValida, nil)
	}
	base, texto, rev := d.base, d.texto, d.revision
	d.mu.Unlock()
	return a.escribir(ctx, d, d.ruta, &base, texto, rev)
}

// GuardarInstantanea escribe el texto de una revisión ya tomada, como hace el
// guardado múltiple con diario (R-005). Si el documento cambió después,
// queda modificado.
func (a *Almacen) GuardarInstantanea(ctx context.Context, id, texto string, revision int64) (ResultadoGuardado, error) {
	d, err := a.doc(id)
	if err != nil {
		return ResultadoGuardado{}, err
	}
	d.guardar.Lock()
	defer d.guardar.Unlock()
	d.mu.Lock()
	switch {
	case d.soloLectura:
		d.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoSoloLectura, nil)
	case d.estado == EnConflicto:
		d.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoConflicto, nil)
	case d.ruta == "" || revision > d.revision:
		d.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoRutaNoValida, nil)
	}
	base := d.base
	d.mu.Unlock()
	return a.escribir(ctx, d, d.ruta, &base, texto, revision)
}

// GuardarComo escribe en destino y lo convierte en la ruta del documento.
func (a *Almacen) GuardarComo(ctx context.Context, id, destino string) (ResultadoGuardado, error) {
	if !filepath.IsAbs(destino) {
		return ResultadoGuardado{}, validation.Nuevo(CodigoRutaNoValida, nil)
	}
	d, err := a.doc(id)
	if err != nil {
		return ResultadoGuardado{}, err
	}
	d.guardar.Lock()
	defer d.guardar.Unlock()
	a.mu.Lock()
	if otro, ok := a.porRuta[claveRuta(destino)]; ok && otro != id {
		a.mu.Unlock()
		return ResultadoGuardado{}, validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "abierto"})
	}
	a.mu.Unlock()
	d.mu.Lock()
	texto, rev := d.texto, d.revision
	d.mu.Unlock()
	res, err := a.escribir(ctx, d, destino, nil, texto, rev)
	if err != nil {
		return res, err
	}
	a.mu.Lock()
	d.mu.Lock()
	if d.ruta != "" {
		delete(a.porRuta, claveRuta(d.ruta))
	}
	d.ruta, d.nombre = destino, filepath.Base(destino)
	a.porRuta[claveRuta(destino)] = d.id
	d.mu.Unlock()
	a.mu.Unlock()
	return res, nil
}

// escribir sigue R-005: comprueba el destino, escribe un temporal forzado a
// disco, vuelve a comprobar y sustituye. Con esperada nil no compara (Guardar
// como hacia un destino nuevo). Requiere d.guardar.
func (a *Almacen) escribir(ctx context.Context, d *documento, ruta string, esperada *Huella, texto string, rev int64) (ResultadoGuardado, error) {
	d.mu.Lock()
	d.estado = Guardando
	ev := d.eventoEstado()
	d.mu.Unlock()
	a.notificar(ev)

	conflicto := func(actual Huella) (ResultadoGuardado, error) {
		d.mu.Lock()
		d.estado, d.conflicto = EnConflicto, actual
		evConflicto := d.eventoEstado()
		d.mu.Unlock()
		a.notificar(evConflicto)
		return ResultadoGuardado{}, validation.Nuevo(CodigoConflicto, nil)
	}
	fallo := func(err error) (ResultadoGuardado, error) {
		d.mu.Lock()
		d.estado = FalloAlGuardar
		evFallo := d.eventoEstado()
		d.mu.Unlock()
		a.notificar(evFallo)
		return ResultadoGuardado{}, err
	}

	if err := ctx.Err(); err != nil {
		return fallo(err)
	}
	if esperada != nil {
		if actual, cambio := a.cambiado(ruta, *esperada); cambio {
			return conflicto(actual)
		}
	}
	datos, err := BytesDeArchivo(d.tipo, texto)
	if err != nil {
		return fallo(err)
	}
	tmp, err := a.op.Sistema.EscribirTemporal(filepath.Dir(ruta), "."+filepath.Base(ruta)+"-*.tmp", datos)
	if err != nil {
		return fallo(errorDeEscritura(err))
	}
	if esperada != nil {
		if actual, cambio := a.cambiado(ruta, *esperada); cambio {
			_ = a.op.Sistema.Borrar(tmp) // el temporal descartado no contiene nada que no esté en memoria
			return conflicto(actual)
		}
	}
	if err = RenombrarConReintento(a.op.Sistema, a.op.Esperar, tmp, ruta); err != nil {
		// Se conservan el temporal y el original para recuperar (T033).
		if bloqueado(err) {
			return fallo(validation.Nuevo(CodigoSinPermiso, map[string]string{"motivo": "destino-bloqueado"}))
		}
		return fallo(errorDeEscritura(err))
	}
	nueva := Huella{SHA: huellaDe(datos), Tamano: int64(len(datos)), Modificado: a.op.Reloj.Ahora()}
	if info, errInfo := a.op.Sistema.Info(ruta); errInfo == nil {
		nueva.Modificado = info.ModTime().UTC()
	}
	d.mu.Lock()
	d.base, d.conflicto = nueva, Huella{}
	if d.revision == rev {
		d.estado = Limpio
	} else {
		d.estado = Modificado
	}
	ev = d.eventoEstado()
	d.mu.Unlock()
	a.notificar(ev)
	return ResultadoGuardado{DocumentoID: d.id, Revision: rev, Ruta: ruta}, nil
}

// Accion de resolución de un conflicto (RF-005).
type Accion string

// Acciones de ResolverConflicto. «Guardar como» usa GuardarComo.
const (
	Recargar     Accion = "recargar"
	Sobrescribir Accion = "sobrescribir"
	MasTarde     Accion = "mas-tarde"
)

// ResolverConflicto resuelve el conflicto del documento una sola vez: si ya
// no hay conflicto devuelve el estado sin repetir nada (RF-ACL-074).
func (a *Almacen) ResolverConflicto(ctx context.Context, id string, accion Accion) (Instantanea, error) {
	d, err := a.doc(id)
	if err != nil {
		return Instantanea{}, err
	}
	d.guardar.Lock()
	defer d.guardar.Unlock()
	d.mu.Lock()
	if d.estado != EnConflicto {
		inst := d.instantanea()
		d.mu.Unlock()
		return inst, nil
	}
	switch accion {
	case MasTarde:
		inst := d.instantanea()
		d.mu.Unlock()
		return inst, nil
	case Recargar:
		ruta := d.ruta
		d.mu.Unlock()
		h, datos, err := a.leerHuella(ruta)
		if err != nil {
			return Instantanea{}, err
		}
		d.mu.Lock()
		d.reemplazarTexto(textoDeArchivo(d.tipo, datos), OrigenCodigo)
		d.base, d.conflicto, d.estado = h, Huella{}, Limpio
		inst := d.instantanea()
		evs := []Evento{{Tipo: EventoRevision, DocumentoID: d.id, Revision: d.revision, Origen: OrigenCodigo}, d.eventoEstado()}
		d.mu.Unlock()
		a.notificar(evs...)
		return inst, nil
	case Sobrescribir:
		esperada := d.conflicto
		ruta := d.ruta
		d.mu.Unlock()
		d.mu.Lock()
		texto, rev := d.texto, d.revision
		d.mu.Unlock()
		if _, err := a.escribir(ctx, d, ruta, &esperada, texto, rev); err != nil {
			return Instantanea{}, err
		}
		return a.Instantanea(id)
	default:
		d.mu.Unlock()
		return Instantanea{}, validation.Nuevo(CodigoAccionNoValida, nil)
	}
}

// Comprobacion de un documento antes de guardar varios (RF-014).
type Comprobacion struct {
	DocumentoID string
	// Situacion: listo, conflicto, sin-ruta, solo-lectura, sin-cambios o no-encontrado.
	Situacion string
}

// ResultadoVarios es el resultado real de un documento en un guardado múltiple.
type ResultadoVarios struct {
	DocumentoID string
	Resultado   ResultadoGuardado
	Error       error
}

func deduplicar(ids []string) []string {
	vistos := map[string]bool{}
	var res []string
	for _, id := range ids {
		if !vistos[id] {
			vistos[id] = true
			res = append(res, id)
		}
	}
	return res
}

// ComprobarVarios contrasta todos los documentos con el disco sin escribir
// ninguno (RF-014, RF-019). Los documentos sin cambios no se escriben.
func (a *Almacen) ComprobarVarios(ids []string) []Comprobacion {
	var res []Comprobacion
	for _, id := range deduplicar(ids) {
		c := Comprobacion{DocumentoID: id}
		d, err := a.doc(id)
		if err != nil {
			c.Situacion = "no-encontrado"
			res = append(res, c)
			continue
		}
		d.mu.Lock()
		ruta, base, estado, soloLectura := d.ruta, d.base, d.estado, d.soloLectura
		d.mu.Unlock()
		switch {
		case soloLectura:
			c.Situacion = "solo-lectura"
		case ruta == "":
			c.Situacion = "sin-ruta"
		case estado == EnConflicto:
			c.Situacion = "conflicto"
		case estado == Limpio:
			c.Situacion = "sin-cambios"
		default:
			if _, cambio := a.cambiado(ruta, base); cambio {
				c.Situacion = "conflicto"
			} else {
				c.Situacion = "listo"
			}
		}
		res = append(res, c)
	}
	return res
}

// GuardarVarios guarda una vez cada documento y devuelve el resultado real de
// cada uno. Un fallo o conflicto de uno no impide guardar los demás.
func (a *Almacen) GuardarVarios(ctx context.Context, ids []string) []ResultadoVarios {
	var res []ResultadoVarios
	for _, id := range deduplicar(ids) {
		r, err := a.Guardar(ctx, id)
		res = append(res, ResultadoVarios{DocumentoID: id, Resultado: r, Error: err})
	}
	return res
}

// textoDeArchivo convierte los bytes leídos del disco en el texto del
// documento. Un .bpmn pasa por xmlsafe.Decodificar para admitir ISO-8859-1
// (008 T016). Si no se puede decodificar (otra codificación, UTF-8 no válido)
// o solo hay un BOM de UTF-8, se conserva el texto tal cual: el motor lo
// diagnostica y el guardado no altera el archivo. BytesDeArchivo es la inversa.
func textoDeArchivo(tipo string, datos []byte) string {
	if tipo != "bpmn" {
		return string(datos)
	}
	t, err := xmlsafe.Decodificar(datos)
	if err != nil || bytes.HasPrefix(datos, []byte{0xEF, 0xBB, 0xBF}) && t == string(datos[3:]) {
		return string(datos)
	}
	return t
}
