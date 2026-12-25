// Package connections guarda las conexiones a bases de datos sin secretos,
// las categorías de entorno y las autorizaciones locales de comprobaciones
// automáticas en producción (013 T016; RF-124, RF-CONEX-01 a RF-CONEX-04).
// La biblioteca global y las autorizaciones viven en una base interna propia
// (storage de 001); las conexiones de un proyecto se exportan al proyecto
// con ExportarProyecto. No depende de Wails.
package connections

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"diagramas/internal/clock"
	"diagramas/internal/connectors"
	"diagramas/internal/ids"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoNoValida     = "CON-NO-VALIDA"
	CodigoNoEncontrada = "CON-NO-ENCONTRADA"
	CodigoConfirmacion = "CON-SALIDA-PRODUCCION-SIN-CONFIRMAR"
	CodigoSoloLectura  = "CON-SOLO-LECTURA"
	CodigoClaseFija    = "CON-CLASE-INMUTABLE"
	// Borrado de categorías (RF-CONEX-02a).
	CodigoCategoriaEnUso  = "CON-CATEGORIA-EN-USO"
	CodigoUltimaCategoria = "CON-ULTIMA-CATEGORIA"
	// CodigoSinAutorizacion: comprobación automática en producción sin
	// autorización vigente (RF-CONEX-03).
	CodigoSinAutorizacion = "CON-SIN-AUTORIZACION"
)

// Error con código estable y parámetros sin contenido de usuario.
type Error struct {
	Codigo string
	Campo  string
}

func (e *Error) Error() string {
	if e.Campo == "" {
		return e.Codigo
	}
	return e.Codigo + " (campo=" + e.Campo + ")"
}

func noValida(campo string) error { return &Error{Codigo: CodigoNoValida, Campo: campo} }

// Clase de entorno (RF-124).
type Clase string

// Clases de entorno.
const (
	ClaseProduccion   Clase = "produccion"
	ClaseNoProduccion Clase = "no-produccion"
)

// Ambito de una conexión.
type Ambito string

// Ámbitos.
const (
	AmbitoProyecto Ambito = "proyecto"
	AmbitoGlobal   Ambito = "global"
)

// Motivos por los que no se permite una comprobación automática.
const (
	MotivoSinAutorizacion = "sin-autorizacion"
	MotivoHuellaCambiada  = "huella-cambiada"
	MotivoSuspendida      = "suspendida"
	MotivoNoEncontrada    = "no-encontrada"
)

// Topes de entrada.
const (
	maxTexto     = 200
	maxEtiquetas = 32
	maxHorarios  = 64
)

// CategoriaEntorno identifica el entorno. La clase se fija al crearla y no
// cambia al personalizarla (RF-124).
type CategoriaEntorno struct {
	ID              string `json:"id"`
	Nombre          string `json:"nombre"`
	Color           string `json:"color,omitempty"`
	Icono           string `json:"icono,omitempty"`
	Etiqueta        string `json:"etiqueta"`
	AvisoAlConectar bool   `json:"avisoAlConectar,omitempty"`
	clase           Clase
}

// Clase devuelve la clase fija de la categoría.
func (c CategoriaEntorno) Clase() Clase { return c.clase }

// Reintentos de la conexión (R-007).
type Reintentos struct {
	Numero  int             `json:"numero"`
	Esperas []time.Duration `json:"esperas"`
	Activos bool            `json:"activos"`
}

// Conexion sin secretos. Huella es la huella sensible calculada al guardar.
type Conexion struct {
	ID            string                `json:"id"`
	Nombre        string                `json:"nombre"`
	Ambito        Ambito                `json:"ambito"`
	ProyectoID    string                `json:"proyectoId,omitempty"`
	Motor         connectors.Motor      `json:"motor"`
	Parametros    connectors.Parametros `json:"parametros"`
	CategoriaID   string                `json:"categoriaId"`
	Carpeta       string                `json:"carpeta,omitempty"`
	Etiquetas     []string              `json:"etiquetas,omitempty"`
	Favorita      bool                  `json:"favorita,omitempty"`
	CredencialRef string                `json:"credencialRef,omitempty"`
	// DestinoCredencial es la huella del destino al que la persona
	// consintió enviar la credencial guardada (A-16). Lo fija la biblioteca.
	DestinoCredencial string             `json:"destinoCredencial,omitempty"`
	Tiempos           connectors.Tiempos `json:"tiempos"`
	Reintentos        Reintentos         `json:"reintentos"`
	Huella            string             `json:"-"`
}

// AutorizacionAutomatica de un par proyecto y conexión (RF-CONEX-03).
type AutorizacionAutomatica struct {
	ProyectoID      string     `json:"proyectoId"`
	ConexionID      string     `json:"conexionId"`
	Horarios        []string   `json:"horarios"`
	Zona            string     `json:"zona"`
	Huella          string     `json:"huella"`
	AceptadaEn      time.Time  `json:"aceptadaEn"`
	SuspendidaHasta *time.Time `json:"suspendidaHasta,omitempty"`
}

// Confirmacion explícita que identifica la conexión (RF-124).
type Confirmacion struct{ ConexionID string }

// Cambio resultante de guardar una conexión.
type Cambio struct {
	Sensible    bool
	Invalidadas []string // proyectos cuya autorización se invalidó
}

// Opciones de la biblioteca.
type Opciones struct {
	Reloj clock.Reloj
	// ZonaEquipo devuelve la zona IANA del equipo (T026).
	ZonaEquipo func() string
}

// Biblioteca de conexiones, categorías y autorizaciones.
type Biblioteca struct {
	mu       sync.Mutex
	base     *storage.Base
	reloj    clock.Reloj
	zona     func() string
	cats     map[string]CategoriaEntorno
	orden    []string
	conex    map[string]Conexion
	autoriza map[[2]string]AutorizacionAutomatica
}

var migraciones = []storage.Migracion{{Version: 1, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
	for _, s := range []string{
		`CREATE TABLE categorias(id TEXT PRIMARY KEY, posicion INTEGER NOT NULL, clase TEXT NOT NULL CHECK (clase IN ('produccion','no-produccion')), datos TEXT NOT NULL)`,
		`CREATE TABLE conexiones(id TEXT PRIMARY KEY, datos TEXT NOT NULL)`,
		`CREATE TABLE autorizaciones(proyecto TEXT NOT NULL, conexion TEXT NOT NULL, datos TEXT NOT NULL, PRIMARY KEY (proyecto, conexion))`,
	} {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}}, {Version: 2, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
	// Registro de actividad (LOG-004, T018).
	for _, s := range []string{
		`CREATE TABLE actividad(id TEXT PRIMARY KEY, conexion TEXT NOT NULL, inicio TEXT NOT NULL, datos TEXT NOT NULL)`,
		`CREATE INDEX actividad_conexion ON actividad(conexion, inicio)`,
		`CREATE INDEX actividad_inicio ON actividad(inicio)`,
	} {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}}, {Version: 3, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
	// Suspensiones por credenciales rechazadas (RF-CRED-02).
	_, err := tx.ExecContext(ctx, `CREATE TABLE suspensiones(conexion TEXT PRIMARY KEY, clase TEXT NOT NULL)`)
	return err
}}}

// CategoriasPorDefecto de CA-CONEX-04.
func categoriasPorDefecto() []CategoriaEntorno {
	return []CategoriaEntorno{
		{ID: "desarrollo", Nombre: "Desarrollo", Etiqueta: "DES", Icono: "codigo", clase: ClaseNoProduccion},
		{ID: "pruebas", Nombre: "Pruebas", Etiqueta: "PRU", Icono: "matraz", clase: ClaseNoProduccion},
		{ID: "preproduccion", Nombre: "Preproducción", Etiqueta: "PRE", Icono: "reloj", clase: ClaseNoProduccion},
		{ID: "produccion", Nombre: "Producción", Etiqueta: "PRO", Icono: "alerta", AvisoAlConectar: true, clase: ClaseProduccion},
	}
}

// Abrir abre la biblioteca local en ruta.
func Abrir(ctx context.Context, ruta string, o Opciones) (*Biblioteca, error) {
	b := &Biblioteca{reloj: o.Reloj, zona: o.ZonaEquipo, cats: map[string]CategoriaEntorno{},
		conex: map[string]Conexion{}, autoriza: map[[2]string]AutorizacionAutomatica{}}
	if b.reloj == nil {
		b.reloj = clock.Sistema()
	}
	if b.zona == nil {
		b.zona = func() string { return time.Local.String() }
	}
	base, err := storage.Abrir(ctx, ruta, migraciones)
	if err != nil {
		return nil, err
	}
	b.base = base
	if err := b.cargar(ctx); err != nil {
		_ = base.Cerrar()
		return nil, err
	}
	if len(b.cats) == 0 && !base.SoloLectura() {
		for _, c := range categoriasPorDefecto() {
			if err := b.guardarCategoria(ctx, c); err != nil {
				_ = base.Cerrar()
				return nil, err
			}
		}
	}
	return b, nil
}

// Cerrar cierra la base.
func (b *Biblioteca) Cerrar() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.base.Cerrar()
}

func (b *Biblioteca) cargar(ctx context.Context) error {
	db := b.base.DB()
	filas, err := db.QueryContext(ctx, `SELECT id, clase, datos FROM categorias ORDER BY posicion`)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		var id, clase, datos string
		if err := filas.Scan(&id, &clase, &datos); err != nil {
			return err
		}
		var c CategoriaEntorno
		if err := json.Unmarshal([]byte(datos), &c); err != nil {
			return err
		}
		c.ID, c.clase = id, Clase(clase)
		b.cats[id] = c
		b.orden = append(b.orden, id)
	}
	if err := filas.Err(); err != nil {
		return err
	}
	if err := cargarJSON(ctx, db, `SELECT datos FROM conexiones`, func(c Conexion) {
		c.Huella = b.huella(c)
		b.conex[c.ID] = c
	}); err != nil {
		return err
	}
	return cargarJSON(ctx, db, `SELECT datos FROM autorizaciones`, func(a AutorizacionAutomatica) {
		b.autoriza[[2]string{a.ProyectoID, a.ConexionID}] = a
	})
}

func cargarJSON[T any](ctx context.Context, db *sql.DB, consulta string, fn func(T)) error {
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
		var v T
		if err := json.Unmarshal([]byte(datos), &v); err != nil {
			return err
		}
		fn(v)
	}
	return filas.Err()
}

func (b *Biblioteca) escribir(ctx context.Context, sentencia string, args ...any) error {
	if b.base.SoloLectura() {
		return &Error{Codigo: CodigoSoloLectura}
	}
	_, err := b.base.DB().ExecContext(ctx, sentencia, args...)
	return err
}

func texto(campo, v string, obligatorio bool) error {
	if obligatorio && strings.TrimSpace(v) == "" {
		return noValida(campo)
	}
	if len(v) > maxTexto || strings.ContainsFunc(v, unicode.IsControl) {
		return noValida(campo)
	}
	return nil
}

func validarCategoria(c CategoriaEntorno) error {
	for _, v := range []struct {
		campo, valor string
		ob           bool
	}{{"nombre", c.Nombre, true}, {"etiqueta", c.Etiqueta, true}, {"color", c.Color, false}, {"icono", c.Icono, false}} {
		if err := texto(v.campo, v.valor, v.ob); err != nil {
			return err
		}
	}
	return nil
}

func (b *Biblioteca) guardarCategoria(ctx context.Context, c CategoriaEntorno) error {
	datos, err := json.Marshal(c)
	if err != nil {
		return err
	}
	// Una nueva va detrás de la última, aunque se hayan borrado otras.
	if err := b.escribir(ctx, `INSERT INTO categorias(id, posicion, clase, datos)
		VALUES (?, (SELECT COALESCE(MAX(posicion), -1) + 1 FROM categorias), ?, ?)
		ON CONFLICT(id) DO UPDATE SET datos = excluded.datos`, c.ID, string(c.clase), string(datos)); err != nil {
		return err
	}
	if _, ok := b.cats[c.ID]; !ok {
		b.orden = append(b.orden, c.ID)
	}
	b.cats[c.ID] = c
	return nil
}

// CrearCategoria crea una categoría con su clase fija.
func (b *Biblioteca) CrearCategoria(c CategoriaEntorno, clase Clase) (CategoriaEntorno, error) {
	if clase != ClaseProduccion && clase != ClaseNoProduccion {
		return CategoriaEntorno{}, noValida("clase")
	}
	if err := validarCategoria(c); err != nil {
		return CategoriaEntorno{}, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	c.ID, c.clase = ids.Nuevo(), clase
	if err := b.guardarCategoria(context.Background(), c); err != nil {
		return CategoriaEntorno{}, err
	}
	return c, nil
}

// PersonalizarCategoria cambia nombre, color, icono, etiqueta y aviso. La
// clase se conserva siempre (RF-124).
func (b *Biblioteca) PersonalizarCategoria(c CategoriaEntorno) (CategoriaEntorno, error) {
	if err := validarCategoria(c); err != nil {
		return CategoriaEntorno{}, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	actual, ok := b.cats[c.ID]
	if !ok {
		return CategoriaEntorno{}, &Error{Codigo: CodigoNoEncontrada, Campo: "categoria"}
	}
	c.clase = actual.clase
	if err := b.guardarCategoria(context.Background(), c); err != nil {
		return CategoriaEntorno{}, err
	}
	return c, nil
}

// BorrarCategoria elimina una categoría que no usa ninguna conexión, global
// o de proyecto. La única que quede no se borra (RF-CONEX-02a).
func (b *Biblioteca) BorrarCategoria(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.cats[id]; !ok {
		return &Error{Codigo: CodigoNoEncontrada, Campo: "categoria"}
	}
	for _, c := range b.conex {
		if c.CategoriaID == id {
			return &Error{Codigo: CodigoCategoriaEnUso, Campo: "categoria"}
		}
	}
	if len(b.cats) == 1 {
		return &Error{Codigo: CodigoUltimaCategoria, Campo: "categoria"}
	}
	if err := b.escribir(context.Background(), `DELETE FROM categorias WHERE id = ?`, id); err != nil {
		return err
	}
	delete(b.cats, id)
	b.orden = slices.DeleteFunc(b.orden, func(x string) bool { return x == id })
	return nil
}

// Categorias en su orden de creación.
func (b *Biblioteca) Categorias() []CategoriaEntorno {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := make([]CategoriaEntorno, 0, len(b.orden))
	for _, id := range b.orden {
		r = append(r, b.cats[id])
	}
	return r
}

// Categoria devuelve una categoría.
func (b *Biblioteca) Categoria(id string) (CategoriaEntorno, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.cats[id]
	return c, ok
}

// sensible son los campos de RF-CONEX-04 más las opciones de conexión (TLS),
// el motor y, en producción, la zona del equipo (T026).
type sensible struct {
	Motor         connectors.Motor
	Servidor      string
	Instancia     string
	Puerto        int
	Base          string
	Ruta          string
	DSN           string
	Controlador   string
	Usuario       string
	Autenticacion connectors.Autenticacion
	Opciones      [][2]string
	CredencialRef string
	CategoriaID   string
	Clase         Clase
	ZonaEquipo    string
}

func (b *Biblioteca) huella(c Conexion) string {
	p := c.Parametros
	s := sensible{Motor: c.Motor, Servidor: p.Servidor, Instancia: p.Instancia, Puerto: p.Puerto, Base: p.Base, Ruta: p.Ruta,
		DSN: p.DSN, Controlador: p.Controlador, Usuario: p.Usuario, Autenticacion: p.Autenticacion,
		CredencialRef: c.CredencialRef, CategoriaID: c.CategoriaID}
	for _, k := range slices.Sorted(maps.Keys(p.Opciones)) {
		s.Opciones = append(s.Opciones, [2]string{strings.ToLower(k), p.Opciones[k]})
	}
	if cat, ok := b.cats[c.CategoriaID]; ok {
		s.Clase = cat.clase
		if cat.clase == ClaseProduccion {
			s.ZonaEquipo = b.zona()
		}
	}
	datos, _ := json.Marshal(s) //nolint:errchkjson // tipos simples
	suma := sha256.Sum256(datos)
	return hex.EncodeToString(suma[:])
}

// Huella devuelve la huella sensible de c con las categorías y la zona
// actuales.
func (b *Biblioteca) Huella(c Conexion) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.huella(c)
}

func (b *Biblioteca) validar(c Conexion) error {
	if err := texto("nombre", c.Nombre, true); err != nil {
		return err
	}
	switch c.Ambito {
	case AmbitoGlobal:
		if c.ProyectoID != "" {
			return noValida("proyectoId")
		}
	case AmbitoProyecto:
		if err := texto("proyectoId", c.ProyectoID, true); err != nil {
			return err
		}
	default:
		return noValida("ambito")
	}
	if _, ok := b.cats[c.CategoriaID]; !ok {
		return noValida("categoriaId")
	}
	if err := connectors.ValidarParametros(c.Motor, c.Parametros); err != nil {
		// P-EJ-01: la frontera conserva el código específico (sin el valor).
		if v, ok := errors.AsType[*validation.Error](err); ok {
			switch v.Codigo {
			case connectors.CodigoParametroProhibido, connectors.CodigoOpcionNoAdmitida, connectors.CodigoMotorDesconocido:
				return &Error{Codigo: v.Codigo, Campo: "parametros"}
			}
		}
		return noValida("parametros")
	}
	if len(c.Etiquetas) > maxEtiquetas {
		return noValida("etiquetas")
	}
	for _, e := range c.Etiquetas {
		if err := texto("etiquetas", e, true); err != nil {
			return err
		}
	}
	for campo, v := range map[string]string{"carpeta": c.Carpeta, "credencialRef": c.CredencialRef} {
		if err := texto(campo, v, false); err != nil {
			return err
		}
	}
	if c.Tiempos.Conectar < 0 || c.Tiempos.Catalogo < 0 || c.Reintentos.Numero < 0 || len(c.Reintentos.Esperas) > 16 {
		return noValida("tiempos")
	}
	for _, e := range c.Reintentos.Esperas {
		if e < time.Minute || e > 24*time.Hour {
			return noValida("reintentos")
		}
	}
	return nil
}

// Guardar crea (sin ID o con un ID nuevo) o actualiza una conexión. Un cambio sensible
// invalida las autorizaciones de producción de todos los proyectos
// (RF-CONEX-04). Sacarla de una categoría de producción exige Mover con
// confirmación.
func (b *Biblioteca) Guardar(c Conexion) (Conexion, Cambio, error) {
	return b.GuardarConfirmado(c, nil)
}

// GuardarConfirmado es Guardar con la confirmación de salida de producción.
func (b *Biblioteca) GuardarConfirmado(c Conexion, conf *Confirmacion) (Conexion, Cambio, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.guardar(c, conf)
}

func (b *Biblioteca) guardar(c Conexion, conf *Confirmacion) (Conexion, Cambio, error) {
	if err := b.validar(c); err != nil {
		return Conexion{}, Cambio{}, err
	}
	var cambio Cambio
	anterior, existe := b.conex[c.ID]
	if c.ID == "" {
		c.ID = ids.Nuevo()
	} else if err := texto("id", c.ID, true); err != nil {
		// Un ID nuevo dado por la persona llamante se conserva (importación
		// desde el proyecto).
		return Conexion{}, Cambio{}, err
	}
	if existe && anterior.CategoriaID != c.CategoriaID &&
		b.cats[anterior.CategoriaID].clase == ClaseProduccion && b.cats[c.CategoriaID].clase != ClaseProduccion &&
		(conf == nil || conf.ConexionID != c.ID) {
		return Conexion{}, Cambio{}, &Error{Codigo: CodigoConfirmacion, Campo: "categoriaId"}
	}
	// Asignar una credencial es consentir su destino actual; en otro caso
	// se conserva el destino consentido, sin aceptar el del llamante.
	switch {
	case c.CredencialRef == "":
		c.DestinoCredencial = ""
	case !existe || anterior.CredencialRef != c.CredencialRef:
		c.DestinoCredencial = HuellaDestino(c)
	default:
		c.DestinoCredencial = anterior.DestinoCredencial
	}
	c.Etiquetas = slices.Clone(c.Etiquetas)
	c.Parametros.Opciones = maps.Clone(c.Parametros.Opciones)
	c.Huella = b.huella(c)
	cambio.Sensible = existe && c.Huella != anterior.Huella
	datos, err := json.Marshal(c)
	if err != nil {
		return Conexion{}, Cambio{}, err
	}
	if err := b.escribir(context.Background(), `INSERT INTO conexiones(id, datos) VALUES (?, ?) ON CONFLICT(id) DO UPDATE SET datos = excluded.datos`,
		c.ID, string(datos)); err != nil {
		return Conexion{}, Cambio{}, err
	}
	b.conex[c.ID] = c
	if cambio.Sensible {
		for k, a := range b.autoriza {
			if k[1] == c.ID && a.Huella != c.Huella {
				cambio.Invalidadas = append(cambio.Invalidadas, k[0])
			}
		}
		slices.Sort(cambio.Invalidadas)
	}
	return c, cambio, nil
}

// ConfirmarDestinoCredencial registra que la persona acepta enviar la
// credencial guardada al destino actual de la conexión (CA-CONEX-08a).
func (b *Biblioteca) ConfirmarDestinoCredencial(conexionID string) (Conexion, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.conex[conexionID]
	if !ok {
		return Conexion{}, &Error{Codigo: CodigoNoEncontrada, Campo: "conexion"}
	}
	if c.CredencialRef == "" {
		return c, nil
	}
	c.DestinoCredencial = HuellaDestino(c)
	datos, err := json.Marshal(c)
	if err != nil {
		return Conexion{}, err
	}
	if err := b.escribir(context.Background(), `UPDATE conexiones SET datos = ? WHERE id = ?`, string(datos), c.ID); err != nil {
		return Conexion{}, err
	}
	b.conex[c.ID] = c
	return c, nil
}

// HuellaDestino resume el destino efectivo y la identidad de la conexión:
// motor, parámetros y opciones, sin categoría, zona ni credencial.
func HuellaDestino(c Conexion) string {
	p := c.Parametros
	s := sensible{Motor: c.Motor, Servidor: p.Servidor, Instancia: p.Instancia, Puerto: p.Puerto, Base: p.Base, Ruta: p.Ruta,
		DSN: p.DSN, Controlador: p.Controlador, Usuario: p.Usuario, Autenticacion: p.Autenticacion}
	for _, k := range slices.Sorted(maps.Keys(p.Opciones)) {
		s.Opciones = append(s.Opciones, [2]string{strings.ToLower(k), p.Opciones[k]})
	}
	datos, _ := json.Marshal(s) //nolint:errchkjson // tipos simples
	suma := sha256.Sum256(datos)
	return hex.EncodeToString(suma[:])
}

// Mover cambia la categoría de entorno. Sacar la conexión de producción
// exige una confirmación que la identifique (RF-124).
func (b *Biblioteca) Mover(conexionID, categoriaID string, conf *Confirmacion) (Conexion, Cambio, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.conex[conexionID]
	if !ok {
		return Conexion{}, Cambio{}, &Error{Codigo: CodigoNoEncontrada, Campo: "conexion"}
	}
	if _, ok := b.cats[categoriaID]; !ok {
		return Conexion{}, Cambio{}, &Error{Codigo: CodigoNoEncontrada, Campo: "categoria"}
	}
	c.CategoriaID = categoriaID
	return b.guardar(c, conf)
}

// Borrar elimina una conexión y sus autorizaciones.
func (b *Biblioteca) Borrar(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.conex[id]; !ok {
		return &Error{Codigo: CodigoNoEncontrada, Campo: "conexion"}
	}
	if err := b.escribir(context.Background(), `DELETE FROM conexiones WHERE id = ?`, id); err != nil {
		return err
	}
	if err := b.escribir(context.Background(), `DELETE FROM autorizaciones WHERE conexion = ?`, id); err != nil {
		return err
	}
	if err := b.escribir(context.Background(), `DELETE FROM suspensiones WHERE conexion = ?`, id); err != nil {
		return err
	}
	delete(b.conex, id)
	for k := range b.autoriza {
		if k[1] == id {
			delete(b.autoriza, k)
		}
	}
	return nil
}

// Conexion devuelve una conexión.
func (b *Biblioteca) Conexion(id string) (Conexion, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.conex[id]
	return c, ok
}

// Disponibles devuelve las conexiones globales y las del proyecto, por nombre.
func (b *Biblioteca) Disponibles(proyectoID string) []Conexion {
	b.mu.Lock()
	defer b.mu.Unlock()
	var r []Conexion
	for _, c := range b.conex {
		if c.Ambito == AmbitoGlobal || c.ProyectoID == proyectoID {
			r = append(r, c)
		}
	}
	slices.SortFunc(r, func(x, y Conexion) int {
		return strings.Compare(x.Nombre+"\x00"+x.ID, y.Nombre+"\x00"+y.ID)
	})
	return r
}

func (b *Biblioteca) guardarAutorizacion(a AutorizacionAutomatica) error {
	datos, err := json.Marshal(a)
	if err != nil {
		return err
	}
	if err := b.escribir(context.Background(), `INSERT INTO autorizaciones(proyecto, conexion, datos) VALUES (?, ?, ?)
		ON CONFLICT(proyecto, conexion) DO UPDATE SET datos = excluded.datos`, a.ProyectoID, a.ConexionID, string(datos)); err != nil {
		return err
	}
	b.autoriza[[2]string{a.ProyectoID, a.ConexionID}] = a
	return nil
}

// Autorizar registra la aceptación explícita de comprobaciones automáticas
// para el par proyecto y conexión, con sus horarios, su zona IANA (vacía:
// la del equipo) y la huella actual.
func (b *Biblioteca) Autorizar(proyectoID, conexionID string, horarios []string, zona string) error {
	if zona != "" {
		if _, err := time.LoadLocation(zona); err != nil || len(zona) > maxTexto {
			return noValida("zona")
		}
	}
	if err := texto("proyectoId", proyectoID, true); err != nil {
		return err
	}
	if len(horarios) > maxHorarios {
		return noValida("horarios")
	}
	for _, h := range horarios {
		if err := texto("horarios", h, true); err != nil {
			return err
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.conex[conexionID]
	if !ok {
		return &Error{Codigo: CodigoNoEncontrada, Campo: "conexion"}
	}
	if zona == "" {
		zona = b.zona()
	}
	return b.guardarAutorizacion(AutorizacionAutomatica{ProyectoID: proyectoID, ConexionID: conexionID,
		Horarios: slices.Clone(horarios), Zona: zona, Huella: b.huella(c), AceptadaEn: b.reloj.Ahora().UTC()})
}

// Suspender pausa las comprobaciones automáticas del par hasta el instante.
func (b *Biblioteca) Suspender(proyectoID, conexionID string, hasta time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	a, ok := b.autoriza[[2]string{proyectoID, conexionID}]
	if !ok {
		return &Error{Codigo: CodigoNoEncontrada, Campo: "autorizacion"}
	}
	h := hasta.UTC()
	a.SuspendidaHasta = &h
	return b.guardarAutorizacion(a)
}

// Autorizacion devuelve la autorización del par, si existe.
func (b *Biblioteca) Autorizacion(proyectoID, conexionID string) (AutorizacionAutomatica, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	a, ok := b.autoriza[[2]string{proyectoID, conexionID}]
	return a, ok
}

// AutomaticaPermitida indica si una comprobación automática del proyecto
// puede consultar la conexión: fuera de producción, siempre; en producción,
// solo con autorización vigente para el par, con la huella actual y sin
// pausa. El horario lo comprueba el planificador de 014.
func (b *Biblioteca) AutomaticaPermitida(proyectoID, conexionID string) (bool, string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	c, ok := b.conex[conexionID]
	if !ok {
		return false, MotivoNoEncontrada
	}
	if b.cats[c.CategoriaID].clase != ClaseProduccion {
		return true, ""
	}
	a, ok := b.autoriza[[2]string{proyectoID, conexionID}]
	if !ok {
		return false, MotivoSinAutorizacion
	}
	if a.Huella != b.huella(c) {
		return false, MotivoHuellaCambiada
	}
	if a.SuspendidaHasta != nil && b.reloj.Ahora().Before(*a.SuspendidaHasta) {
		return false, MotivoSuspendida
	}
	return true, ""
}

// proyectoV1 es el formato de las conexiones dentro del proyecto.
type proyectoV1 struct {
	Version    int        `json:"version"`
	Conexiones []Conexion `json:"conexiones"`
}

// ExportarProyecto serializa conexiones para el archivo de proyecto, sin
// secretos ni huellas locales.
func ExportarProyecto(cs []Conexion) ([]byte, error) {
	return json.Marshal(proyectoV1{Version: 1, Conexiones: cs})
}

// ImportarProyecto lee conexiones del proyecto. La validación completa se
// hace al guardarlas en la biblioteca.
func ImportarProyecto(datos []byte) ([]Conexion, error) {
	var p proyectoV1
	if err := json.Unmarshal(datos, &p); err != nil {
		return nil, noValida("proyecto")
	}
	if p.Version != 1 {
		return nil, fmt.Errorf("%w: versión %d", noValida("version"), p.Version)
	}
	return p.Conexiones, nil
}
