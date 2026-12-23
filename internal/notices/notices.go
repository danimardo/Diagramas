// Package notices guarda los avisos de cambios estructurales de 014 en el
// almacén local de la cuenta del sistema (RF-059e a RF-059m, RF-ACL-065,
// M-14): agrupación por huella, importancia con reglas y precedencia,
// resolución con historial de 30 días, recordatorios y exclusiones
// personales. Nunca lleva credenciales ni datos de conexión y no depende de
// Wails. Las exclusiones solo afectan a los avisos: la comparación manual
// siempre muestra todas las diferencias.
package notices

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"sync"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/ids"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoAvisoNoEncontrado  = "AVI-NO-ENCONTRADO"
	CodigoResolucionNoValida = "AVI-RESOLUCION-NO-VALIDA"
	CodigoExclusionNoValida  = "AVI-EXCLUSION-NO-VALIDA"
	CodigoReglaNoValida      = "AVI-REGLA-NO-VALIDA"
	CodigoDeteccionNoValida  = "AVI-DETECCION-NO-VALIDA"
)

// Retencion de un aviso resuelto (RF-059j).
const Retencion = 30 * 24 * time.Hour

// Estado de un aviso.
const (
	EstadoPendiente = "pendiente"
	EstadoResuelto  = "resuelto"
	EstadoTodos     = "todos"
)

// Motivos de resolución (RF-059i).
const (
	ResolucionDesaparecido = "desaparecido"
	ResolucionIncorporado  = "incorporado"
	ResolucionDescartado   = "descartado"
)

// Modos de exclusión (RF-059k).
const (
	ModoPlazo      = "plazo"
	ModoIdentica   = "identica"
	ModoPermanente = "permanente"
)

// EstadoRegistro es el resultado de registrar una detección.
type EstadoRegistro string

// Resultados de Registrar.
const (
	Nuevo      EstadoRegistro = "nuevo"
	Repetido   EstadoRegistro = "repetido"
	Silenciado EstadoRegistro = "silenciado"
)

// Aviso agrupado (data-model.md).
type Aviso struct {
	ID                       string      `json:"id"`
	Huella                   string      `json:"huella"`
	ProyectoID               string      `json:"proyectoId"`
	ConexionID               string      `json:"conexionId"`
	Objeto                   string      `json:"objeto"`
	Tabla                    string      `json:"tabla,omitzero"`
	Esquema                  string      `json:"esquema,omitzero"`
	ElementoTipo             string      `json:"elementoTipo"`
	Tipo                     string      `json:"tipo"`
	Aspecto                  string      `json:"aspecto,omitzero"`
	Antes                    string      `json:"antes,omitzero"`
	Despues                  string      `json:"despues,omitzero"`
	Importancia              Importancia `json:"importancia"`
	Reglas                   []string    `json:"reglas,omitzero"`
	Predeterminada           bool        `json:"predeterminada,omitzero"`
	Dependientes             int         `json:"dependientes,omitzero"`
	DependenciasDesconocidas bool        `json:"dependenciasDesconocidas,omitzero"`
	Impacto                  int         `json:"impacto"`
	Primera                  time.Time   `json:"primera"`
	Ultima                   time.Time   `json:"ultima"`
	Repeticiones             int         `json:"repeticiones"`
	Estado                   string      `json:"estado"`
	Resolucion               string      `json:"resolucion,omitzero"`
	ResueltoEn               time.Time   `json:"resueltoEn,omitzero"`
	UltimoRecordatorio       time.Time   `json:"ultimoRecordatorio,omitzero"`
}

// Exclusion personal de avisos (RF-059k, RF-059l). Plazo e Identica se
// aplican a una huella; Permanente, al objeto y tipo de cambio de una
// conexión de un proyecto.
type Exclusion struct {
	ID         string    `json:"id"`
	ProyectoID string    `json:"proyectoId"`
	ConexionID string    `json:"conexionId"`
	Modo       string    `json:"modo"`
	Huella     string    `json:"huella,omitzero"`
	Objeto     string    `json:"objeto"`
	TipoCambio string    `json:"tipoCambio"`
	Hasta      time.Time `json:"hasta,omitzero"`
	Motivo     string    `json:"motivo,omitzero"`
	Creada     time.Time `json:"creada"`
}

// Resultado de Registrar.
type Resultado struct {
	Estado    EstadoRegistro
	Aviso     Aviso
	Exclusion string
}

// Filtro de Listar. Estado vacío son los pendientes.
type Filtro struct {
	Proyecto    string
	ConexionID  string
	Estado      string
	Importancia Importancia
}

// Contador de avisos pendientes de un proyecto.
type Contador struct {
	Pendientes     int
	PorImportancia map[Importancia]int
}

// Opciones del almacén.
type Opciones struct{ Reloj clock.Reloj }

// Almacen es el almacén local de avisos, reglas y exclusiones.
type Almacen struct {
	mu            sync.Mutex
	base          *storage.Base
	reloj         clock.Reloj
	avisos        map[string]*Aviso
	exclusiones   map[string]Exclusion
	reglas        map[string]Regla // clave proyecto\x00id
	recordatorios map[Importancia]time.Duration
}

var migraciones = []storage.Migracion{{Version: 1, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
	for _, s := range []string{
		`CREATE TABLE avisos(id TEXT PRIMARY KEY, estado TEXT NOT NULL, datos TEXT NOT NULL)`,
		`CREATE TABLE exclusiones(id TEXT PRIMARY KEY, datos TEXT NOT NULL)`,
		`CREATE TABLE reglas(proyecto TEXT NOT NULL, id TEXT NOT NULL, datos TEXT NOT NULL, PRIMARY KEY (proyecto, id))`,
		`CREATE TABLE ajustes(clave TEXT PRIMARY KEY, valor TEXT NOT NULL)`,
	} {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}}}

// Abrir abre el almacén local en ruta.
func Abrir(ctx context.Context, ruta string, o Opciones) (*Almacen, error) {
	a := &Almacen{reloj: o.Reloj, avisos: map[string]*Aviso{}, exclusiones: map[string]Exclusion{},
		reglas: map[string]Regla{}, recordatorios: map[Importancia]time.Duration{}}
	if a.reloj == nil {
		a.reloj = clock.Sistema()
	}
	base, err := storage.Abrir(ctx, ruta, migraciones)
	if err != nil {
		return nil, err
	}
	a.base = base
	if err := a.cargar(ctx); err != nil {
		_ = base.Cerrar()
		return nil, err
	}
	return a, nil
}

// Cerrar cierra la base.
func (a *Almacen) Cerrar() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.base.Cerrar()
}

func cargarTabla[T any](ctx context.Context, db *sql.DB, consulta string, destino func(T)) error {
	filas, err := db.QueryContext(ctx, consulta)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		var datos string
		if err := filas.Scan(&datos); err != nil {
			return err
		}
		var x T
		if err := json.Unmarshal([]byte(datos), &x); err != nil {
			return err
		}
		destino(x)
	}
	return filas.Err()
}

func (a *Almacen) cargar(ctx context.Context) error {
	db := a.base.DB()
	if err := cargarTabla(ctx, db, `SELECT datos FROM avisos`, func(x Aviso) { a.avisos[x.ID] = &x }); err != nil {
		return err
	}
	if err := cargarTabla(ctx, db, `SELECT datos FROM exclusiones`, func(x Exclusion) { a.exclusiones[x.ID] = x }); err != nil {
		return err
	}
	if err := cargarTabla(ctx, db, `SELECT datos FROM reglas`, func(x Regla) { a.reglas[x.ProyectoID+"\x00"+x.ID] = x }); err != nil {
		return err
	}
	filas, err := db.QueryContext(ctx, `SELECT clave, valor FROM ajustes`)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		var k, v string
		if err := filas.Scan(&k, &v); err != nil {
			return err
		}
		if d, err := time.ParseDuration(v); err == nil {
			a.recordatorios[Importancia(k)] = d
		}
	}
	return filas.Err()
}

func (a *Almacen) escribir(ctx context.Context, consulta string, args ...any) error {
	_, err := a.base.DB().ExecContext(ctx, consulta, args...)
	return err
}

func (a *Almacen) guardarAviso(ctx context.Context, x *Aviso) error {
	b, err := json.Marshal(x)
	if err != nil {
		return err
	}
	return a.escribir(ctx, `INSERT INTO avisos(id, estado, datos) VALUES (?, ?, ?) ON CONFLICT(id) DO UPDATE SET estado=excluded.estado, datos=excluded.datos`,
		x.ID, x.Estado, string(b))
}

func (a *Almacen) guardarExclusion(ctx context.Context, x Exclusion) error {
	b, err := json.Marshal(x)
	if err != nil {
		return err
	}
	return a.escribir(ctx, `INSERT INTO exclusiones(id, datos) VALUES (?, ?) ON CONFLICT(id) DO UPDATE SET datos=excluded.datos`, x.ID, string(b))
}

func errAviso(codigo, campo string) error {
	return validation.Nuevo(codigo, map[string]string{"campo": campo})
}

// valoresVisibles indica si los valores anterior y posterior pueden
// guardarse en el aviso: los valores por defecto pueden contener datos.
func valoresVisibles(aspecto string) bool { return aspecto != "predeterminado" }

// reglasDe devuelve las reglas de un proyecto.
func (a *Almacen) reglasDe(proyecto string) []Regla {
	var r []Regla
	for _, x := range a.reglas {
		if x.ProyectoID == proyecto {
			r = append(r, x)
		}
	}
	slices.SortFunc(r, func(x, y Regla) int { return cmp.Compare(x.ID, y.ID) })
	return r
}

// Clasificar clasifica una detección con las reglas del proyecto.
func (a *Almacen) Clasificar(d Deteccion) Clasificacion {
	a.mu.Lock()
	defer a.mu.Unlock()
	return clasificar(d, a.reglasDe(d.ProyectoID))
}

func (a *Almacen) exclusionQueAplica(d Deteccion, huella string, ahora time.Time) (string, bool) {
	for _, x := range a.exclusiones {
		if x.ProyectoID != d.ProyectoID || x.ConexionID != d.ConexionID {
			continue
		}
		switch x.Modo {
		case ModoPlazo:
			if x.Huella == huella && ahora.Before(x.Hasta) {
				return x.ID, true
			}
		case ModoIdentica:
			if x.Huella == huella {
				return x.ID, true
			}
		case ModoPermanente:
			if x.Objeto == d.Objeto && x.TipoCambio == d.Tipo {
				return x.ID, true
			}
		}
	}
	return "", false
}

// Registrar anota una detección: agrupa la repetición de un cambio pendiente,
// crea un aviso nuevo o lo silencia si una exclusión personal lo cubre.
func (a *Almacen) Registrar(ctx context.Context, d Deteccion) (Resultado, error) {
	if d.ProyectoID == "" || d.ConexionID == "" || d.Objeto == "" || !tipoCambioValido(d.Tipo) {
		return Resultado{}, errAviso(CodigoDeteccionNoValida, "deteccion")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := ahoraUTC(a.reloj.Ahora())
	huella := d.Huella()
	if id, ok := a.exclusionQueAplica(d, huella, ahora); ok {
		return Resultado{Estado: Silenciado, Exclusion: id}, nil
	}
	for _, x := range a.avisos {
		if x.Huella == huella && x.Estado == EstadoPendiente {
			x.Ultima = ahora
			x.Repeticiones++
			if err := a.guardarAviso(ctx, x); err != nil {
				return Resultado{}, err
			}
			return Resultado{Estado: Repetido, Aviso: *x}, nil
		}
	}
	c := clasificar(d, a.reglasDe(d.ProyectoID))
	x := &Aviso{ID: ids.Nuevo(), Huella: huella, ProyectoID: d.ProyectoID, ConexionID: d.ConexionID, Objeto: d.Objeto, Tabla: d.Tabla,
		Esquema: d.Esquema, ElementoTipo: d.ElementoTipo, Tipo: d.Tipo, Aspecto: d.Aspecto, Importancia: c.Importancia, Reglas: c.Reglas,
		Predeterminada: c.Predeterminada, Dependientes: d.Dependientes, DependenciasDesconocidas: d.DependenciasDesconocidas,
		Impacto: c.Importancia.orden()*100 + min(d.Dependientes, 99), Primera: ahora, Ultima: ahora, Estado: EstadoPendiente}
	if valoresVisibles(d.Aspecto) {
		x.Antes, x.Despues = d.Antes, d.Despues
	}
	a.avisos[x.ID] = x
	if err := a.guardarAviso(ctx, x); err != nil {
		delete(a.avisos, x.ID)
		return Resultado{}, err
	}
	return Resultado{Estado: Nuevo, Aviso: *x}, nil
}

func resolucionValida(m string) bool {
	return m == ResolucionDesaparecido || m == ResolucionIncorporado || m == ResolucionDescartado
}

func (a *Almacen) resolver(ctx context.Context, x *Aviso, motivo string, ahora time.Time) error {
	x.Estado, x.Resolucion, x.ResueltoEn = EstadoResuelto, motivo, ahora
	return a.guardarAviso(ctx, x)
}

// Resolver cierra un aviso con su motivo y lo conserva en el historial.
// Descartar un aviso no modifica el modelo ni la base de datos.
func (a *Almacen) Resolver(ctx context.Context, id, motivo string) error {
	if !resolucionValida(motivo) {
		return errAviso(CodigoResolucionNoValida, "motivo")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	x, ok := a.avisos[id]
	if !ok {
		return errAviso(CodigoAvisoNoEncontrado, "id")
	}
	if x.Estado == EstadoResuelto {
		return nil
	}
	return a.resolver(ctx, x, motivo, ahoraUTC(a.reloj.Ahora()))
}

// Incorporar resuelve como incorporados los avisos pendientes con las huellas
// dadas, al aplicar diferencias al modelo.
func (a *Almacen) Incorporar(ctx context.Context, proyecto, conexion string, huellas []string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := ahoraUTC(a.reloj.Ahora())
	n := 0
	for _, x := range a.avisos {
		if x.ProyectoID == proyecto && x.ConexionID == conexion && x.Estado == EstadoPendiente && slices.Contains(huellas, x.Huella) {
			if err := a.resolver(ctx, x, ResolucionIncorporado, ahora); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// Descartar resuelve el aviso como descartado y crea la exclusión elegida
// (RF-059k). hasta solo se usa con ModoPlazo.
func (a *Almacen) Descartar(ctx context.Context, id, modo string, hasta time.Time, motivo string) error {
	if modo != ModoPlazo && modo != ModoIdentica && modo != ModoPermanente {
		return errAviso(CodigoExclusionNoValida, "modo")
	}
	if len(motivo) > 500 {
		return errAviso(CodigoExclusionNoValida, "motivo")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	x, ok := a.avisos[id]
	if !ok {
		return errAviso(CodigoAvisoNoEncontrado, "id")
	}
	ahora := ahoraUTC(a.reloj.Ahora())
	ex := Exclusion{ID: ids.Nuevo(), ProyectoID: x.ProyectoID, ConexionID: x.ConexionID, Modo: modo, Huella: x.Huella, Objeto: x.Objeto,
		TipoCambio: x.Tipo, Motivo: motivo, Creada: ahora}
	if modo == ModoPlazo {
		if !hasta.After(ahora) {
			return errAviso(CodigoExclusionNoValida, "hasta")
		}
		ex.Hasta = hasta.UTC()
	}
	if err := a.guardarExclusion(ctx, ex); err != nil {
		return err
	}
	a.exclusiones[ex.ID] = ex
	if x.Estado == EstadoPendiente {
		return a.resolver(ctx, x, ResolucionDescartado, ahora)
	}
	return nil
}

// Exclusiones devuelve las exclusiones vigentes de un proyecto.
func (a *Almacen) Exclusiones(proyecto string) []Exclusion {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := ahoraUTC(a.reloj.Ahora())
	var r []Exclusion
	for _, x := range a.exclusiones {
		if x.ProyectoID == proyecto && (x.Modo != ModoPlazo || ahora.Before(x.Hasta)) {
			r = append(r, x)
		}
	}
	slices.SortFunc(r, func(x, y Exclusion) int { return cmp.Or(x.Creada.Compare(y.Creada), cmp.Compare(x.ID, y.ID)) })
	return r
}

// BorrarExclusion elimina una exclusión: la siguiente comprobación vuelve a
// avisar si la diferencia persiste.
func (a *Almacen) BorrarExclusion(ctx context.Context, proyecto, id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	x, ok := a.exclusiones[id]
	if !ok || x.ProyectoID != proyecto {
		return errAviso(CodigoAvisoNoEncontrado, "id")
	}
	if err := a.escribir(ctx, `DELETE FROM exclusiones WHERE id = ?`, id); err != nil {
		return err
	}
	delete(a.exclusiones, id)
	return nil
}

// Conciliar resuelve como desaparecidos los avisos pendientes de una
// conexión cuya diferencia ya no aparece (presentes son las huellas
// vigentes) y cuyo objeto sí se leyó: una consulta interrumpida o una parte
// no leída nunca resuelve nada (CA-059o). Una diferencia desaparecida de
// forma confirmada deja de estar cubierta por «mientras no cambie».
func (a *Almacen) Conciliar(ctx context.Context, proyecto, conexion string, presentes map[string]bool, noLeido func(objeto string) bool) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := ahoraUTC(a.reloj.Ahora())
	cubierto := func(objeto, tabla string) bool {
		return noLeido != nil && (noLeido(objeto) || tabla != "" && noLeido(tabla))
	}
	n := 0
	for _, x := range a.avisos {
		if x.ProyectoID != proyecto || x.ConexionID != conexion || x.Estado != EstadoPendiente || presentes[x.Huella] || cubierto(x.Objeto, x.Tabla) {
			continue
		}
		if err := a.resolver(ctx, x, ResolucionDesaparecido, ahora); err != nil {
			return n, err
		}
		n++
	}
	for id, x := range a.exclusiones {
		if x.ProyectoID != proyecto || x.ConexionID != conexion || x.Modo != ModoIdentica || presentes[x.Huella] || cubierto(x.Objeto, "") {
			continue
		}
		if err := a.escribir(ctx, `DELETE FROM exclusiones WHERE id = ?`, id); err != nil {
			return n, err
		}
		delete(a.exclusiones, id)
	}
	return n, nil
}

// Limpiar elimina los avisos resueltos hace 30 días o más y las exclusiones
// por plazo vencidas. Los pendientes y las reglas permanentes se conservan.
func (a *Almacen) Limpiar(ctx context.Context) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := ahoraUTC(a.reloj.Ahora())
	n := 0
	for id, x := range a.avisos {
		if x.Estado == EstadoResuelto && !ahora.Before(x.ResueltoEn.Add(Retencion)) {
			if err := a.escribir(ctx, `DELETE FROM avisos WHERE id = ?`, id); err != nil {
				return n, err
			}
			delete(a.avisos, id)
			n++
		}
	}
	for id, x := range a.exclusiones {
		if x.Modo == ModoPlazo && !ahora.Before(x.Hasta) {
			if err := a.escribir(ctx, `DELETE FROM exclusiones WHERE id = ?`, id); err != nil {
				return n, err
			}
			delete(a.exclusiones, id)
		}
	}
	return n, nil
}

// Listar devuelve los avisos que cumplen el filtro: primero por importancia
// y después el más reciente; el historial, por fecha de resolución.
func (a *Almacen) Listar(f Filtro) []Aviso {
	a.mu.Lock()
	defer a.mu.Unlock()
	estado := f.Estado
	if estado == "" {
		estado = EstadoPendiente
	}
	var r []Aviso
	for _, x := range a.avisos {
		if f.Proyecto != "" && x.ProyectoID != f.Proyecto || f.ConexionID != "" && x.ConexionID != f.ConexionID ||
			estado != EstadoTodos && x.Estado != estado || f.Importancia != "" && x.Importancia != f.Importancia {
			continue
		}
		r = append(r, *x)
	}
	slices.SortFunc(r, func(x, y Aviso) int {
		if x.Estado == EstadoResuelto && y.Estado == EstadoResuelto {
			return cmp.Or(y.ResueltoEn.Compare(x.ResueltoEn), cmp.Compare(x.ID, y.ID))
		}
		return cmp.Or(cmp.Compare(y.Importancia.orden(), x.Importancia.orden()), y.Ultima.Compare(x.Ultima), cmp.Compare(x.ID, y.ID))
	})
	return r
}

// Aviso devuelve un aviso por identificador.
func (a *Almacen) Aviso(id string) (Aviso, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	x, ok := a.avisos[id]
	if !ok {
		return Aviso{}, false
	}
	return *x, true
}

// Contadores devuelve los avisos pendientes por proyecto e importancia.
func (a *Almacen) Contadores() map[string]Contador {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := map[string]Contador{}
	for _, x := range a.avisos {
		if x.Estado != EstadoPendiente {
			continue
		}
		c, ok := r[x.ProyectoID]
		if !ok {
			c.PorImportancia = map[Importancia]int{}
		}
		c.Pendientes++
		c.PorImportancia[x.Importancia]++
		r[x.ProyectoID] = c
	}
	return r
}

// GuardarRegla crea o actualiza una regla de importancia.
func (a *Almacen) GuardarRegla(ctx context.Context, r Regla) error {
	if r.ProyectoID == "" || !r.Importancia.valida() || r.Prioridad < 0 || r.Prioridad > 100 || len(r.Objetivo) > 512 {
		return errAviso(CodigoReglaNoValida, "regla")
	}
	switch r.Ambito {
	case AmbitoProyecto:
		r.Objetivo = ""
	case AmbitoEsquema, AmbitoTabla:
		if r.Objetivo == "" {
			return errAviso(CodigoReglaNoValida, "objetivo")
		}
	default:
		return errAviso(CodigoReglaNoValida, "ambito")
	}
	if r.TipoCambio != "" && !tipoCambioValido(r.TipoCambio) {
		return errAviso(CodigoReglaNoValida, "tipoCambio")
	}
	if r.ID == "" {
		r.ID = ids.Nuevo()
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.escribir(ctx, `INSERT INTO reglas(proyecto, id, datos) VALUES (?, ?, ?) ON CONFLICT(proyecto, id) DO UPDATE SET datos=excluded.datos`,
		r.ProyectoID, r.ID, string(b)); err != nil {
		return err
	}
	a.reglas[r.ProyectoID+"\x00"+r.ID] = r
	return nil
}

// Reglas devuelve las reglas de un proyecto, de más a menos específicas.
func (a *Almacen) Reglas(proyecto string) []Regla {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := a.reglasDe(proyecto)
	slices.SortStableFunc(r, func(x, y Regla) int {
		return cmp.Or(cmp.Compare(y.Prioridad, x.Prioridad), cmp.Compare(rangoAmbito(y.Ambito), rangoAmbito(x.Ambito)))
	})
	return r
}

// BorrarRegla elimina una regla.
func (a *Almacen) BorrarRegla(ctx context.Context, proyecto, id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	k := proyecto + "\x00" + id
	if _, ok := a.reglas[k]; !ok {
		return errAviso(CodigoAvisoNoEncontrado, "id")
	}
	if err := a.escribir(ctx, `DELETE FROM reglas WHERE proyecto = ? AND id = ?`, proyecto, id); err != nil {
		return err
	}
	delete(a.reglas, k)
	return nil
}

// ConfigurarRecordatorio fija cada cuánto se recuerda un aviso pendiente de
// esa importancia; cero lo desactiva (RF-059h).
func (a *Almacen) ConfigurarRecordatorio(ctx context.Context, imp Importancia, cada time.Duration) error {
	if !imp.valida() || cada < 0 || cada > 365*24*time.Hour {
		return errAviso(CodigoResolucionNoValida, "importancia")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.escribir(ctx, `INSERT INTO ajustes(clave, valor) VALUES (?, ?) ON CONFLICT(clave) DO UPDATE SET valor=excluded.valor`, string(imp), cada.String()); err != nil {
		return err
	}
	a.recordatorios[imp] = cada
	return nil
}

// IntervaloRecordatorio devuelve cada cuánto se recuerda esa importancia;
// cero, nunca.
func (a *Almacen) IntervaloRecordatorio(imp Importancia) time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.recordatorios[imp]
}

// Recordatorios devuelve los avisos pendientes cuyo recordatorio vence y los
// marca como recordados. Un recordatorio no cuenta como detección.
func (a *Almacen) Recordatorios(ctx context.Context) []Aviso {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := ahoraUTC(a.reloj.Ahora())
	var r []Aviso
	for _, x := range a.avisos {
		cada := a.recordatorios[x.Importancia]
		if x.Estado != EstadoPendiente || cada <= 0 {
			continue
		}
		ref := x.Primera
		if x.UltimoRecordatorio.After(ref) {
			ref = x.UltimoRecordatorio
		}
		if ahora.Before(ref.Add(cada)) {
			continue
		}
		x.UltimoRecordatorio = ahora
		if err := a.guardarAviso(ctx, x); err != nil {
			continue
		}
		r = append(r, *x)
	}
	slices.SortFunc(r, func(x, y Aviso) int { return cmp.Compare(x.ID, y.ID) })
	return r
}
