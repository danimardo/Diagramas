// Package recovery registra las operaciones multidocumento antes de la
// primera escritura, detecta al arrancar las interrumpidas y ofrece solo
// opciones verificables: completar, revertir o rescate manual (002, RF-090,
// R-005). También escribe la copia de emergencia si falla SQLite (RF-008).
// No depende de Wails.
package recovery

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/clock"
	"diagramas/internal/history"
	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoDiarioNoDisponible    = "REC-DIARIO-NO-DISPONIBLE"
	CodigoRecuperacionPendiente = "REC-RECUPERACION-PENDIENTE"
	CodigoOpcionNoSegura        = "REC-OPCION-NO-SEGURA"
	CodigoDestinoCambiado       = "REC-DESTINO-CAMBIADO"
	CodigoVerificacionFallida   = "REC-VERIFICACION-FALLIDA"
	CodigoOperacionDesconocida  = "REC-OPERACION-DESCONOCIDA"
	CodigoRutaNoValida          = "REC-RUTA-NO-VALIDA"
	CodigoCopiaDanada           = "REC-COPIA-DANADA"
)

// Estados de una operación (data-model.md).
const (
	Preparada   = "preparada"
	Aplicando   = "aplicando"
	Verificando = "verificando"
	Cerrada     = "cerrada"
	Revirtiendo = "revirtiendo"
	Manual      = "manual"
)

// Elemento de una operación: el contenido final de un documento.
type Elemento struct {
	DocumentoID string
	Ruta        string // relativa a la raíz, con `/`
	Datos       []byte
}

// Operacion por preparar.
type Operacion struct {
	ProyectoID string
	Raiz       string
	Tipo       string
	Elementos  []Elemento
}

// Situacion de un destino al contrastarlo con sus huellas.
type Situacion string

// Situaciones de un destino.
const (
	Aplicado   Situacion = "aplicado"
	SinAplicar Situacion = "sin-aplicar"
	Cambiado   Situacion = "cambiado"
)

// Opcion de recuperación.
type Opcion string

// Opciones de recuperación.
const (
	OpcionCompletar Opcion = "completar"
	OpcionRevertir  Opcion = "revertir"
	OpcionManual    Opcion = "manual"
)

// EstadoElemento de una operación pendiente.
type EstadoElemento struct {
	DocumentoID string
	Ruta        string
	Situacion   Situacion
}

// Pendiente es una operación sin cerrar con sus opciones verificables.
type Pendiente struct {
	ID         string
	ProyectoID string
	Tipo       string
	Estado     string
	Creada     string
	Elementos  []EstadoElemento
	Opciones   []Opcion
}

// Opciones del diario.
type Opciones struct {
	// Escribir sustituye un archivo; por defecto EscribirSeguro.
	Escribir func(ruta string, datos []byte) error
}

// Diario de operaciones sobre la base interna de historial.
type Diario struct {
	db       *sql.DB
	hist     *history.Historial
	reloj    clock.Reloj
	escribir func(string, []byte) error
}

// Nuevo crea el diario.
func Nuevo(db *sql.DB, hist *history.Historial, reloj clock.Reloj, op Opciones) *Diario {
	if op.Escribir == nil {
		op.Escribir = EscribirSeguro
	}
	return &Diario{db: db, hist: hist, reloj: reloj, escribir: op.Escribir}
}

// EscribirSeguro escribe un temporal en el mismo directorio, lo fuerza a
// disco y sustituye el destino (R-005).
func EscribirSeguro(ruta string, datos []byte) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(ruta), "."+filepath.Base(ruta)+"-*.tmp")
	if err != nil {
		return err
	}
	if _, err = f.Write(datos); err == nil {
		err = f.Sync()
	}
	if errCerrar := f.Close(); err == nil {
		err = errCerrar
	}
	if err == nil {
		err = os.Rename(f.Name(), ruta)
	}
	if err != nil {
		_ = os.Remove(f.Name()) // temporal propio
	}
	return err
}

func sinDiario(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	return validation.Nuevo(CodigoDiarioNoDisponible, nil)
}

func rutaValida(r string) bool {
	return r != "" && !strings.Contains(r, `\`) && filepath.IsLocal(filepath.FromSlash(r))
}

// leerHuella devuelve la huella actual del destino o "" si no existe.
func leerHuella(ruta string) (string, bool, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // destino registrado en el diario dentro de la raíz
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return history.Huella(datos), true, nil
}

// Preparar comprueba todos los destinos y registra la operación con sus
// respaldos antes de escribir nada. Un proyecto con una recuperación
// pendiente no admite otra operación; los demás proyectos siguen disponibles.
func (d *Diario) Preparar(ctx context.Context, op Operacion) (string, error) {
	if !filepath.IsAbs(op.Raiz) || len(op.Elementos) == 0 || op.Tipo == "" {
		return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "operacion"})
	}
	vistos := map[string]bool{}
	for _, e := range op.Elementos {
		if !rutaValida(e.Ruta) || e.DocumentoID == "" || vistos[e.DocumentoID] || vistos[strings.ToLower(e.Ruta)] {
			return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "elemento"})
		}
		vistos[e.DocumentoID], vistos[strings.ToLower(e.Ruta)] = true, true
	}
	if op.ProyectoID != "" {
		var n int
		if err := d.db.QueryRowContext(ctx, `SELECT count(*) FROM operacion WHERE proyecto_id = ? AND estado <> 'cerrada'`,
			op.ProyectoID).Scan(&n); err != nil {
			return "", sinDiario(err)
		}
		if n > 0 {
			return "", validation.Nuevo(CodigoRecuperacionPendiente, nil)
		}
	}
	previos := make([][]byte, len(op.Elementos))
	for i, e := range op.Elementos {
		datos, err := os.ReadFile(filepath.Join(op.Raiz, filepath.FromSlash(e.Ruta)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			return "", validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "lectura"})
		default:
			previos[i] = datos
		}
	}
	id := ids.Nuevo()
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return "", sinDiario(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	var proyecto any
	if op.ProyectoID != "" {
		proyecto = op.ProyectoID
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO operacion(id, proyecto_id, tipo, estado, raiz, creada) VALUES (?, ?, ?, ?, ?, ?)`,
		id, proyecto, op.Tipo, Preparada, op.Raiz, clock.FormatoInstante(d.reloj.Ahora())); err != nil {
		return "", sinDiario(err)
	}
	for i, e := range op.Elementos {
		if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO documento(id, revision) VALUES (?, 0)`, e.DocumentoID); err != nil {
			return "", sinDiario(err)
		}
		final, err := history.GuardarContenidoEn(ctx, tx, e.Datos)
		if err != nil {
			return "", sinDiario(err)
		}
		var previo any
		if previos[i] != nil {
			if previo, err = history.GuardarContenidoEn(ctx, tx, previos[i]); err != nil {
				return "", sinDiario(err)
			}
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO elemento(operacion_id, documento_id, orden, ruta_relativa, hash_previo, hash_final, respaldo)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, id, e.DocumentoID, i, e.Ruta, previo, final, previo); err != nil {
			return "", sinDiario(err)
		}
	}
	return id, sinDiario(tx.Commit())
}

type elemento struct {
	documentoID, ruta, previo, final string
	respaldo                         sql.NullString
}

type operacion struct {
	id, proyecto, tipo, estado, raiz, creada string
	elementos                                []elemento
}

func (d *Diario) cargar(ctx context.Context, id string) (*operacion, error) {
	op := &operacion{id: id}
	var proyecto sql.NullString
	err := d.db.QueryRowContext(ctx, `SELECT proyecto_id, tipo, estado, raiz, creada FROM operacion WHERE id = ?`, id).
		Scan(&proyecto, &op.tipo, &op.estado, &op.raiz, &op.creada)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, validation.Nuevo(CodigoOperacionDesconocida, nil)
	}
	if err != nil {
		return nil, sinDiario(err)
	}
	op.proyecto = proyecto.String
	filas, err := d.db.QueryContext(ctx, `SELECT documento_id, ruta_relativa, COALESCE(hash_previo, ''), hash_final, respaldo
		FROM elemento WHERE operacion_id = ? ORDER BY orden`, id)
	if err != nil {
		return nil, sinDiario(err)
	}
	defer func() { _ = filas.Close() }() // lectura
	for filas.Next() {
		var e elemento
		if err = filas.Scan(&e.documentoID, &e.ruta, &e.previo, &e.final, &e.respaldo); err != nil {
			return nil, sinDiario(err)
		}
		op.elementos = append(op.elementos, e)
	}
	return op, sinDiario(filas.Err())
}

func (op *operacion) destino(e elemento) string {
	return filepath.Join(op.raiz, filepath.FromSlash(e.ruta))
}

// situacion contrasta un destino con sus huellas.
func (op *operacion) situacion(e elemento) (Situacion, error) {
	actual, existe, err := leerHuella(op.destino(e))
	if err != nil {
		return Cambiado, nil //nolint:nilerr // un destino ilegible no es verificable: se trata como cambiado
	}
	switch {
	case existe && actual == e.final:
		return Aplicado, nil
	case existe && actual == e.previo, !existe && e.previo == "":
		return SinAplicar, nil
	default:
		return Cambiado, nil
	}
}

func (d *Diario) fijarEstado(ctx context.Context, id, estado string) error {
	q := `UPDATE operacion SET estado = ? WHERE id = ?`
	if estado == Cerrada {
		// Los respaldos se liberan solo al cerrar.
		if _, err := d.db.ExecContext(ctx, `UPDATE elemento SET respaldo = NULL WHERE operacion_id = ?`, id); err != nil {
			return sinDiario(err)
		}
	}
	_, err := d.db.ExecContext(ctx, q, estado, id)
	return sinDiario(err)
}

// verificar comprueba que todos los destinos estén en la situación esperada
// y cierra la operación.
func (d *Diario) verificar(ctx context.Context, op *operacion, esperada Situacion) error {
	if err := d.fijarEstado(ctx, op.id, Verificando); err != nil {
		return err
	}
	for _, e := range op.elementos {
		if s, _ := op.situacion(e); s != esperada {
			return validation.Nuevo(CodigoVerificacionFallida, nil)
		}
	}
	return d.fijarEstado(ctx, op.id, Cerrada)
}

// Aplicar escribe los destinos en orden. Antes de empezar contrasta todos
// y, antes de cada escritura, el destino concreto: un cambio externo detiene
// la operación sin pisar nada y la deja para recuperar.
func (d *Diario) Aplicar(ctx context.Context, id string) error {
	op, err := d.cargar(ctx, id)
	if err != nil {
		return err
	}
	if op.estado != Preparada {
		return validation.Nuevo(CodigoOpcionNoSegura, map[string]string{"estado": op.estado})
	}
	for _, e := range op.elementos {
		if s, _ := op.situacion(e); s != SinAplicar && s != Aplicado {
			return validation.Nuevo(CodigoDestinoCambiado, nil)
		}
	}
	if err = d.fijarEstado(ctx, id, Aplicando); err != nil {
		return err
	}
	if err = d.escribirFinales(ctx, op); err != nil {
		return err
	}
	return d.verificar(ctx, op, Aplicado)
}

func (d *Diario) escribirFinales(ctx context.Context, op *operacion) error {
	for _, e := range op.elementos {
		s, _ := op.situacion(e)
		if s == Aplicado {
			continue
		}
		if s != SinAplicar {
			return validation.Nuevo(CodigoDestinoCambiado, nil)
		}
		datos, err := d.hist.LeerContenido(ctx, e.final)
		if err != nil {
			return err
		}
		if err = d.escribir(op.destino(e), datos); err != nil {
			return err
		}
	}
	return nil
}

// Pendientes devuelve las operaciones sin cerrar con la situación de cada
// destino y solo las opciones verificables.
func (d *Diario) Pendientes(ctx context.Context) ([]Pendiente, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT id FROM operacion WHERE estado <> 'cerrada' ORDER BY creada, id`)
	if err != nil {
		return nil, sinDiario(err)
	}
	var idsPend []string
	for filas.Next() {
		var id string
		if err = filas.Scan(&id); err != nil {
			_ = filas.Close()
			return nil, sinDiario(err)
		}
		idsPend = append(idsPend, id)
	}
	if err = filas.Close(); err != nil {
		return nil, sinDiario(err)
	}
	var res []Pendiente
	for _, id := range idsPend {
		op, err := d.cargar(ctx, id)
		if err != nil {
			return nil, err
		}
		p := Pendiente{ID: id, ProyectoID: op.proyecto, Tipo: op.tipo, Estado: op.estado, Creada: op.creada}
		cambiado := false
		for _, e := range op.elementos {
			s, _ := op.situacion(e)
			cambiado = cambiado || s == Cambiado
			p.Elementos = append(p.Elementos, EstadoElemento{DocumentoID: e.documentoID, Ruta: e.ruta, Situacion: s})
		}
		if !cambiado {
			p.Opciones = append(p.Opciones, OpcionCompletar, OpcionRevertir)
		}
		p.Opciones = append(p.Opciones, OpcionManual)
		res = append(res, p)
	}
	return res, nil
}

func (d *Diario) pendiente(ctx context.Context, id string) (*operacion, error) {
	op, err := d.cargar(ctx, id)
	if err != nil {
		return nil, err
	}
	if op.estado == Cerrada {
		return nil, validation.Nuevo(CodigoOperacionDesconocida, map[string]string{"estado": Cerrada})
	}
	for _, e := range op.elementos {
		if s, _ := op.situacion(e); s == Cambiado {
			return nil, validation.Nuevo(CodigoOpcionNoSegura, nil)
		}
	}
	return op, nil
}

// Completar escribe los destinos que faltan, comprobando cada uno.
func (d *Diario) Completar(ctx context.Context, id string) error {
	op, err := d.pendiente(ctx, id)
	if err != nil {
		return err
	}
	if err = d.fijarEstado(ctx, id, Aplicando); err != nil {
		return err
	}
	if err = d.escribirFinales(ctx, op); err != nil {
		return err
	}
	return d.verificar(ctx, op, Aplicado)
}

// Revertir restaura los respaldos de los destinos ya escritos.
func (d *Diario) Revertir(ctx context.Context, id string) error {
	op, err := d.pendiente(ctx, id)
	if err != nil {
		return err
	}
	if err = d.fijarEstado(ctx, id, Revirtiendo); err != nil {
		return err
	}
	for _, e := range op.elementos {
		s, _ := op.situacion(e)
		switch {
		case s == SinAplicar:
			continue
		case s != Aplicado:
			return validation.Nuevo(CodigoDestinoCambiado, nil)
		case e.previo == "":
			if err = os.Remove(op.destino(e)); err != nil {
				return err
			}
		default:
			datos, err := d.hist.LeerContenido(ctx, e.respaldo.String)
			if err != nil {
				return err
			}
			if err = d.escribir(op.destino(e), datos); err != nil {
				return err
			}
		}
	}
	return d.verificar(ctx, op, SinAplicar)
}

// Rescatar exporta el respaldo (`.previo`) y el resultado (`.final`) de cada
// documento a carpeta, que no debe existir, sin tocar los destinos. La
// operación queda en manual con sus respaldos.
func (d *Diario) Rescatar(ctx context.Context, id, carpeta string) error {
	op, err := d.cargar(ctx, id)
	if err != nil {
		return err
	}
	if op.estado == Cerrada {
		return validation.Nuevo(CodigoOperacionDesconocida, map[string]string{"estado": Cerrada})
	}
	if _, err = os.Lstat(carpeta); !errors.Is(err, fs.ErrNotExist) || !filepath.IsAbs(carpeta) {
		return validation.Nuevo(CodigoRutaNoValida, map[string]string{"motivo": "rescate"})
	}
	for _, e := range op.elementos {
		base := filepath.Join(carpeta, filepath.FromSlash(e.ruta))
		if e.respaldo.Valid {
			datos, err := d.hist.LeerContenido(ctx, e.respaldo.String)
			if err != nil {
				return err
			}
			if err = EscribirSeguro(base+".previo", datos); err != nil {
				return err
			}
		}
		datos, err := d.hist.LeerContenido(ctx, e.final)
		if err != nil {
			return err
		}
		if err = EscribirSeguro(base+".final", datos); err != nil {
			return err
		}
	}
	return d.fijarEstado(ctx, id, Manual)
}

// CerrarManual da por resuelta una operación tras el rescate manual y libera
// sus respaldos.
func (d *Diario) CerrarManual(ctx context.Context, id string) error {
	op, err := d.cargar(ctx, id)
	if err != nil {
		return err
	}
	if op.estado != Manual {
		return validation.Nuevo(CodigoOpcionNoSegura, map[string]string{"estado": op.estado})
	}
	return d.fijarEstado(ctx, id, Cerrada)
}
