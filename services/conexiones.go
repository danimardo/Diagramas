package services

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/connections"
	"diagramas/internal/connectors"
	"diagramas/internal/connectors/mysql"
	"diagramas/internal/connectors/odbc"
	"diagramas/internal/connectors/postgres"
	"diagramas/internal/connectors/sqlite"
	"diagramas/internal/connectors/sqlserver"
	"diagramas/internal/logging"
	"diagramas/internal/scheduling"
	"diagramas/internal/validation"
)

// Eventos de 013 (contracts/servicios.md).
const (
	// EventoConexionEstado avisa del resultado de una lectura y de su clase
	// de fallo (ciclo de fallo y suspensión).
	EventoConexionEstado = "conexion:estado"
	// EventoConexionAviso avisa sin diálogo de una comprobación automática
	// omitida, por ejemplo por falta de credenciales (RF-CRED-06).
	EventoConexionAviso = "conexion:aviso"
)

// CodigoConexionInterno es un fallo interno sin detalle de usuario.
const CodigoConexionInterno = "CON-INTERNO"

// RegistroBibliotecaIlegible es el código de registro cuando la base de
// conexiones no se puede abrir; la aplicación sigue sin conexiones.
const RegistroBibliotecaIlegible = "CON-BIBLIOTECA-ILEGIBLE"

func init() {
	if err := logging.Ampliar(map[string]logging.Entrada{
		RegistroBibliotecaIlegible: {Nivel: slog.LevelError, Campos: []string{"motivo"}},
	}); err != nil {
		panic(err)
	}
}

// DependenciasConexiones de 013, inyectadas por la composición.
type DependenciasConexiones struct {
	Biblioteca   *connections.Biblioteca
	Credenciales *connections.Credenciales
	// Conectores por motor; nil usa ConectoresPorDefecto.
	Conectores map[connectors.Motor]connectors.Conector
	// Reloj de los reintentos; nil usa el del sistema.
	Reloj clock.Reloj

	mu   sync.Mutex
	plan *scheduling.Planificador
	// avisados guarda cuándo se emitió cada aviso de credenciales.
	avisados map[ConexionAvisoEventoDTO]time.Time
}

// ConectoresPorDefecto devuelve los conectores de la primera versión.
func ConectoresPorDefecto() map[connectors.Motor]connectors.Conector {
	return map[connectors.Motor]connectors.Conector{
		connectors.MotorSQLServer: sqlserver.Nuevo(),
		connectors.MotorPostgres:  postgres.Nuevo(),
		connectors.MotorMySQL:     mysql.Nuevo(),
		connectors.MotorMariaDB:   mysql.NuevoMariaDB(),
		connectors.MotorSQLite:    sqlite.Nuevo(),
		connectors.MotorODBC:      odbc.Nuevo(),
	}
}

const topeConexionDTO = 64 * 1024

// ParametrosDTO son los parámetros de conexión, sin secretos.
type ParametrosDTO struct {
	Servidor      string            `json:"servidor,omitempty"`
	Instancia     string            `json:"instancia,omitempty"`
	Puerto        int               `json:"puerto,omitempty"`
	Base          string            `json:"base,omitempty"`
	Ruta          string            `json:"ruta,omitempty"`
	DSN           string            `json:"dsn,omitempty"`
	Controlador   string            `json:"controlador,omitempty"`
	Usuario       string            `json:"usuario,omitempty"`
	Autenticacion string            `json:"autenticacion,omitempty"`
	Opciones      map[string]string `json:"opciones,omitempty"`
}

// ReintentosDTO configura los reintentos de una conexión (RF-CRED-03):
// hasta 16 esperas de 1 a 1440 minutos.
type ReintentosDTO struct {
	Activos    bool  `json:"activos"`
	EsperasMin []int `json:"esperasMin"`
}

// ConexionDTO es una conexión sin secretos. CredencialRef solo se lee: la
// fija Credenciales. ConfirmarSalida, con el ID de la conexión, confirma
// sacarla de una categoría de producción (RF-124).
type ConexionDTO struct {
	ID              string        `json:"id,omitempty"`
	Nombre          string        `json:"nombre"`
	Ambito          string        `json:"ambito"`
	ProyectoID      string        `json:"proyectoId,omitempty"`
	Motor           string        `json:"motor"`
	Parametros      ParametrosDTO `json:"parametros"`
	CategoriaID     string        `json:"categoriaId"`
	Carpeta         string        `json:"carpeta,omitempty"`
	Etiquetas       []string      `json:"etiquetas,omitempty"`
	Favorita        bool          `json:"favorita,omitempty"`
	CredencialRef   string        `json:"credencialRef,omitempty"`
	ConectarS       int           `json:"conectarS,omitempty"`
	CatalogoS       int           `json:"catalogoS,omitempty"`
	ConfirmarSalida string        `json:"confirmarSalida,omitempty"`
	// Reintentos ausente conserva los guardados.
	Reintentos *ReintentosDTO `json:"reintentos,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConexionDTO) UnmarshalJSON(d []byte) error {
	type alias ConexionDTO
	a, err := decodificar[alias](d, topeConexionDTO)
	*x = ConexionDTO(a)
	return err
}

// GuardadoConexionDTO es el resultado de Guardar.
type GuardadoConexionDTO struct {
	Conexion               ConexionDTO `json:"conexion"`
	AutorizacionInvalidada []string    `json:"autorizacionInvalidada"`
}

// CategoriaDTO es una categoría de entorno; la clase solo se fija al crearla.
type CategoriaDTO struct {
	ID              string `json:"id,omitempty"`
	Nombre          string `json:"nombre"`
	Color           string `json:"color,omitempty"`
	Icono           string `json:"icono,omitempty"`
	Etiqueta        string `json:"etiqueta"`
	AvisoAlConectar bool   `json:"avisoAlConectar,omitempty"`
	Clase           string `json:"clase"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CategoriaDTO) UnmarshalJSON(d []byte) error {
	type alias CategoriaDTO
	a, err := decodificar[alias](d, 8*1024)
	*x = CategoriaDTO(a)
	return err
}

// InfoServidorDTO es el resultado de Probar.
type InfoServidorDTO struct {
	Motor    string `json:"motor"`
	Version  string `json:"version"`
	Admitida bool   `json:"admitida"`
}

// AutorizacionDTO es la autorización de comprobaciones automáticas de un
// par proyecto y conexión. Proximas lo calcula el planificador de 014 con
// los horarios; hasta entonces va vacío.
type AutorizacionDTO struct {
	ProyectoID      string   `json:"proyectoId"`
	ConexionID      string   `json:"conexionId"`
	Horarios        []string `json:"horarios"`
	Zona            string   `json:"zona"`
	AceptadaEn      string   `json:"aceptadaEn"`
	SuspendidaHasta string   `json:"suspendidaHasta,omitempty"`
	Vigente         bool     `json:"vigente"`
	Motivo          string   `json:"motivo,omitempty"`
	Proximas        []string `json:"proximas"`
}

// FiltroActividadDTO filtra el registro de actividad.
type FiltroActividadDTO struct {
	ConexionID string `json:"conexionId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *FiltroActividadDTO) UnmarshalJSON(d []byte) error {
	type alias FiltroActividadDTO
	a, err := decodificar[alias](d, 4*1024)
	*x = FiltroActividadDTO(a)
	return err
}

// LecturaCatalogoDTO es una entrada del registro de actividad (LOG-004).
type LecturaCatalogoDTO struct {
	ID             string   `json:"id"`
	ConexionID     string   `json:"conexionId"`
	Proyectos      []string `json:"proyectos"`
	Origen         string   `json:"origen"`
	Inicio         string   `json:"inicio"`
	Fin            string   `json:"fin"`
	Resultado      string   `json:"resultado"`
	ClaseFallo     string   `json:"claseFallo,omitempty"`
	PartesNoLeidas []string `json:"partesNoLeidas"`
}

// ConexionEstadoEventoDTO es la carga de conexion:estado y cada entrada de
// Estados. Intento, Intentos y Proximo (RFC 3339) describen el reintento
// pendiente (RF-CRED-03); EnCurso, una lectura activa (RF-CRED-05).
type ConexionEstadoEventoDTO struct {
	ConexionID string `json:"conexionId"`
	Resultado  string `json:"resultado"`
	ClaseFallo string `json:"claseFallo,omitempty"`
	Suspendida bool   `json:"suspendida,omitempty"`
	Intento    int    `json:"intento,omitempty"`
	Intentos   int    `json:"intentos,omitempty"`
	Proximo    string `json:"proximo,omitempty"`
	EnCurso    bool   `json:"enCurso,omitempty"`
}

// ComprobacionAhoraDTO resume «Comprobar ahora». Comparada es falso cuando el
// proyecto no tiene importaciones de la conexión: solo se leyó el catálogo.
type ComprobacionAhoraDTO struct {
	Comparada bool `json:"comparada"`
	Nuevos    int  `json:"nuevos"`
	Resueltos int  `json:"resueltos"`
	Parcial   bool `json:"parcial"`
}

// ConexionAvisoEventoDTO es la carga de conexion:aviso.
type ConexionAvisoEventoDTO struct {
	ConexionID string `json:"conexionId"`
	ProyectoID string `json:"proyectoId,omitempty"`
	Codigo     string `json:"codigo"`
}

// ConexionesService gestiona conexiones, categorías, credenciales y
// autorizaciones (013, contracts/servicios.md).
type ConexionesService struct{ d *Dependencias }

// NuevoConexiones crea el servicio.
func NuevoConexiones(d *Dependencias) *ConexionesService { return &ConexionesService{d: d} }

func conexionesDe(d *Dependencias) (*DependenciasConexiones, error) {
	if d == nil || d.Conexiones == nil || d.Conexiones.Biblioteca == nil || d.Conexiones.Credenciales == nil {
		return nil, validation.Nuevo(CodigoConexionInterno, nil)
	}
	return d.Conexiones, nil
}

// frontera traduce los errores internos a errores estables sin contenido.
func frontera(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*connections.Error](err); ok {
		var p map[string]string
		if e.Campo != "" {
			p = map[string]string{"campo": e.Campo}
		}
		return validation.Nuevo(e.Codigo, p)
	}
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v
	}
	return validation.Nuevo(CodigoConexionInterno, nil)
}

func falloFrontera(f *connectors.Fallo) error {
	p := map[string]string{}
	if f.CodigoBase != "" {
		p["codigo"] = f.CodigoBase
	}
	maps.Copy(p, f.Parametros)
	return validation.Nuevo(f.Codigo(), p)
}

func reintentosDTO(r connections.Reintentos) *ReintentosDTO {
	x := &ReintentosDTO{Activos: r.Activos, EsperasMin: []int{}}
	esperas := r.Esperas
	if !r.Activos && r.Numero == 0 && len(esperas) == 0 {
		def := scheduling.PoliticaPorDefecto()
		x.Activos, esperas = def.Activos, def.Esperas
	}
	for _, e := range esperas {
		x.EsperasMin = append(x.EsperasMin, int(e/time.Minute))
	}
	return x
}

func desdeReintentos(x ReintentosDTO) connections.Reintentos {
	var esperas []time.Duration
	for _, m := range x.EsperasMin {
		esperas = append(esperas, time.Duration(m)*time.Minute)
	}
	// Desactivados sin esperas se guardan con las de por defecto, para no
	// confundirse con «sin configurar».
	if len(esperas) == 0 && !x.Activos {
		esperas = slices.Clone(scheduling.PoliticaPorDefecto().Esperas)
	}
	return connections.Reintentos{Numero: len(esperas), Esperas: esperas, Activos: x.Activos}
}

func aDTO(c connections.Conexion) ConexionDTO {
	p := c.Parametros
	return ConexionDTO{Reintentos: reintentosDTO(c.Reintentos), ID: c.ID, Nombre: c.Nombre, Ambito: string(c.Ambito), ProyectoID: c.ProyectoID, Motor: string(c.Motor),
		Parametros: ParametrosDTO{Servidor: p.Servidor, Instancia: p.Instancia, Puerto: p.Puerto, Base: p.Base, Ruta: p.Ruta,
			DSN: p.DSN, Controlador: p.Controlador, Usuario: p.Usuario, Autenticacion: string(p.Autenticacion), Opciones: p.Opciones},
		CategoriaID: c.CategoriaID, Carpeta: c.Carpeta, Etiquetas: c.Etiquetas, Favorita: c.Favorita, CredencialRef: c.CredencialRef,
		ConectarS: int(c.Tiempos.Conectar / time.Second), CatalogoS: int(c.Tiempos.Catalogo / time.Second)}
}

func desdeDTO(x ConexionDTO) connections.Conexion {
	p := x.Parametros
	return connections.Conexion{ID: x.ID, Nombre: x.Nombre, Ambito: connections.Ambito(x.Ambito), ProyectoID: x.ProyectoID,
		Motor: connectors.Motor(x.Motor), Parametros: connectors.Parametros{Servidor: p.Servidor, Instancia: p.Instancia, Puerto: p.Puerto,
			Base: p.Base, Ruta: p.Ruta, DSN: p.DSN, Controlador: p.Controlador, Usuario: p.Usuario,
			Autenticacion: connectors.Autenticacion(p.Autenticacion), Opciones: p.Opciones},
		CategoriaID: x.CategoriaID, Carpeta: x.Carpeta, Etiquetas: x.Etiquetas, Favorita: x.Favorita,
		Tiempos: connectors.Tiempos{Conectar: time.Duration(x.ConectarS) * time.Second, Catalogo: time.Duration(x.CatalogoS) * time.Second}}
}

func categoriaDTO(c connections.CategoriaEntorno) CategoriaDTO {
	return CategoriaDTO{ID: c.ID, Nombre: c.Nombre, Color: c.Color, Icono: c.Icono, Etiqueta: c.Etiqueta,
		AvisoAlConectar: c.AvisoAlConectar, Clase: string(c.Clase())}
}

// Listar devuelve las conexiones: ambito «global», «proyecto» (las del
// proyecto indicado) o vacío (las disponibles para el proyecto).
func (s *ConexionesService) Listar(ambito, proyectoID string) []ConexionDTO {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return []ConexionDTO{}
	}
	r := []ConexionDTO{}
	for _, c := range dc.Biblioteca.Disponibles(proyectoID) {
		if ambito == "" || string(c.Ambito) == ambito {
			r = append(r, aDTO(c))
		}
	}
	return r
}

// Guardar crea o actualiza una conexión. Un cambio sensible devuelve los
// proyectos cuya autorización quedó invalidada.
func (s *ConexionesService) Guardar(x ConexionDTO) (GuardadoConexionDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return GuardadoConexionDTO{}, err
	}
	c := desdeDTO(x)
	// La referencia de credencial no se acepta de la frontera.
	c.CredencialRef = ""
	if anterior, ok := dc.Biblioteca.Conexion(c.ID); ok {
		c.CredencialRef = anterior.CredencialRef
		c.Reintentos = anterior.Reintentos
	}
	if x.Reintentos != nil {
		c.Reintentos = desdeReintentos(*x.Reintentos)
	}
	var conf *connections.Confirmacion
	if x.ConfirmarSalida != "" {
		conf = &connections.Confirmacion{ConexionID: x.ConfirmarSalida}
	}
	g, cambio, err := dc.Biblioteca.GuardarConfirmado(c, conf)
	if err != nil {
		return GuardadoConexionDTO{}, frontera(err)
	}
	if cambio.Sensible {
		dc.planificador(s.d).DestinoCambiado(g.ID)
	}
	inv := cambio.Invalidadas
	if inv == nil {
		inv = []string{}
	}
	return GuardadoConexionDTO{Conexion: aDTO(g), AutorizacionInvalidada: inv}, nil
}

// Borrar elimina la conexión, su secreto de sesión y el del llavero.
func (s *ConexionesService) Borrar(id string) error {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return err
	}
	c, ok := dc.Biblioteca.Conexion(id)
	if !ok {
		return validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	if err := dc.Credenciales.Retirar(c); err != nil {
		return frontera(err)
	}
	if err := dc.Biblioteca.Borrar(id); err != nil {
		return frontera(err)
	}
	dc.planificador(s.d).Olvidar(id)
	return nil
}

// Categorias devuelve las categorías de entorno.
func (s *ConexionesService) Categorias() []CategoriaDTO {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return []CategoriaDTO{}
	}
	r := []CategoriaDTO{}
	for _, c := range dc.Biblioteca.Categorias() {
		r = append(r, categoriaDTO(c))
	}
	return r
}

// GuardarCategoria crea (sin ID) o personaliza una categoría. La clase no
// cambia: pedir otra devuelve CON-CLASE-INMUTABLE (RF-124).
func (s *ConexionesService) GuardarCategoria(x CategoriaDTO) (CategoriaDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return CategoriaDTO{}, err
	}
	c := connections.CategoriaEntorno{ID: x.ID, Nombre: x.Nombre, Color: x.Color, Icono: x.Icono, Etiqueta: x.Etiqueta,
		AvisoAlConectar: x.AvisoAlConectar}
	if x.ID == "" {
		n, errC := dc.Biblioteca.CrearCategoria(c, connections.Clase(x.Clase))
		return categoriaDTO(n), frontera(errC)
	}
	actual, ok := dc.Biblioteca.Categoria(x.ID)
	if !ok {
		return CategoriaDTO{}, validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	if x.Clase != "" && connections.Clase(x.Clase) != actual.Clase() {
		return CategoriaDTO{}, validation.Nuevo(connections.CodigoClaseFija, nil)
	}
	n, err := dc.Biblioteca.PersonalizarCategoria(c)
	return categoriaDTO(n), frontera(err)
}

// BorrarCategoria elimina una categoría sin uso (RF-CONEX-02a).
func (s *ConexionesService) BorrarCategoria(id string) error {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return err
	}
	return frontera(dc.Biblioteca.BorrarCategoria(id))
}

func (dc *DependenciasConexiones) conector(m connectors.Motor) (connectors.Conector, bool) {
	cs := dc.Conectores
	if cs == nil {
		cs = ConectoresPorDefecto()
	}
	c, ok := cs[m]
	return c, ok
}

func conexionConector(c connections.Conexion) connectors.Conexion {
	return connectors.Conexion{ID: c.ID, Motor: c.Motor, Parametros: c.Parametros, Tiempos: c.Tiempos}
}

// Probar conecta y lee la versión del servidor. Es una acción de la
// persona: sin credenciales devuelve CON-PEDIR-CREDENCIALES.
func (s *ConexionesService) Probar(id string) (InfoServidorDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return InfoServidorDTO{}, err
	}
	c, ok := dc.Biblioteca.Conexion(id)
	if !ok {
		return InfoServidorDTO{}, validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	con, ok := dc.conector(c.Motor)
	if !ok {
		return InfoServidorDTO{}, validation.Nuevo(connections.CodigoNoValida, map[string]string{"campo": "motor"})
	}
	p := dc.planificador(s.d)
	if p.Ciclo(id).Suspendido {
		return InfoServidorDTO{}, validation.Nuevo(CodigoCredencialesSuspendidas, nil)
	}
	secreto, err := dc.Credenciales.Obtener(c, connections.OrigenManual)
	if err != nil {
		return InfoServidorDTO{}, frontera(err)
	}
	defer secreto.Borrar()
	t := c.Tiempos.Efectivos()
	ctx, cancelar := context.WithTimeout(context.Background(), t.Conectar+t.Catalogo)
	defer cancelar()
	info, f := con.Probar(ctx, conexionConector(c), secreto)
	p.Informar(id, f)
	dc.anotarSuspension(id)
	if f != nil {
		return InfoServidorDTO{}, falloFrontera(f)
	}
	return InfoServidorDTO{Motor: string(info.Motor), Version: info.Version, Admitida: info.Admitida}, nil
}

// ProbarReutilizando es la comprobación manual en la que la persona confirma
// expresamente volver a usar las credenciales rechazadas (RF-CRED-02). Si el
// servidor las rechaza otra vez, quedan de nuevo suspendidas.
func (s *ConexionesService) ProbarReutilizando(id string) (InfoServidorDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return InfoServidorDTO{}, err
	}
	dc.planificador(s.d).CredencialesCambiadas(id)
	dc.anotarSuspension(id)
	return s.Probar(id)
}

// Credenciales da el secreto de una conexión para la sesión y, con
// consentimiento, lo guarda en el llavero. Darlo confirma el destino actual
// (CA-CONEX-08a). Si el llavero falla, queda solo en la sesión y se devuelve
// CRED-ALMACEN-NO-DISPONIBLE.
func (s *ConexionesService) Credenciales(id, secreto string, guardar bool) error {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return err
	}
	c, ok := dc.Biblioteca.Conexion(id)
	if !ok {
		return validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	ref, err := dc.Credenciales.Usar(c, secreto, guardar)
	// Credenciales nuevas levantan la suspensión (RF-CRED-02), también si
	// solo quedan en la sesión porque el llavero falló.
	if err == nil || validation.Es(frontera(err), connections.CodigoLlavero) {
		dc.planificador(s.d).CredencialesCambiadas(id)
		dc.anotarSuspension(id)
	}
	if err != nil {
		return frontera(err)
	}
	if guardar && ref != c.CredencialRef {
		c.CredencialRef = ref
		if c, _, err = dc.Biblioteca.Guardar(c); err != nil {
			return frontera(err)
		}
	}
	if c.CredencialRef != "" {
		if _, err := dc.Biblioteca.ConfirmarDestinoCredencial(c.ID); err != nil {
			return frontera(err)
		}
	}
	return nil
}

// Olvidar borra el secreto de sesión de la conexión.
func (s *ConexionesService) Olvidar(id string) {
	if dc, err := conexionesDe(s.d); err == nil {
		dc.Credenciales.Olvidar(id)
	}
}

func (s *ConexionesService) autorizacion(dc *DependenciasConexiones, proyectoID, id string) (AutorizacionDTO, error) {
	a, ok := dc.Biblioteca.Autorizacion(proyectoID, id)
	if !ok {
		return AutorizacionDTO{}, validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	vigente, motivo := dc.Biblioteca.AutomaticaPermitida(proyectoID, id)
	r := AutorizacionDTO{ProyectoID: a.ProyectoID, ConexionID: a.ConexionID, Horarios: a.Horarios, Zona: a.Zona,
		AceptadaEn: a.AceptadaEn.UTC().Format(time.RFC3339), Vigente: vigente, Motivo: motivo, Proximas: []string{}}
	if r.Horarios == nil {
		r.Horarios = []string{}
	}
	if a.SuspendidaHasta != nil {
		r.SuspendidaHasta = a.SuspendidaHasta.UTC().Format(time.RFC3339)
	}
	return r, nil
}

// Autorizacion lee el estado de la autorización del par proyecto y
// conexión sin crearla: sin autorización devuelve vigente=false y motivo
// «sin-autorizacion» (UI-DEC-017). Una conexión inexistente es
// CON-NO-ENCONTRADA.
func (s *ConexionesService) Autorizacion(proyectoID, id string) (AutorizacionDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return AutorizacionDTO{}, err
	}
	if _, ok := dc.Biblioteca.Conexion(id); !ok {
		return AutorizacionDTO{}, validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	if _, ok := dc.Biblioteca.Autorizacion(proyectoID, id); !ok {
		return AutorizacionDTO{ProyectoID: proyectoID, ConexionID: id, Horarios: []string{}, Motivo: "sin-autorizacion", Proximas: []string{}}, nil
	}
	return s.autorizacion(dc, proyectoID, id)
}

// Autorizar acepta las comprobaciones automáticas del par proyecto y
// conexión con sus horarios y zona IANA (vacía: la del equipo).
func (s *ConexionesService) Autorizar(proyectoID, id string, horarios []string, zona string) (AutorizacionDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return AutorizacionDTO{}, err
	}
	if err := dc.Biblioteca.Autorizar(proyectoID, id, horarios, zona); err != nil {
		return AutorizacionDTO{}, frontera(err)
	}
	return s.autorizacion(dc, proyectoID, id)
}

// Suspender pausa las comprobaciones automáticas del par hasta el instante
// RFC 3339.
func (s *ConexionesService) Suspender(proyectoID, id, hasta string) (AutorizacionDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return AutorizacionDTO{}, err
	}
	t, err := time.Parse(time.RFC3339, hasta)
	if err != nil {
		return AutorizacionDTO{}, validation.Nuevo(connections.CodigoNoValida, map[string]string{"campo": "hasta"})
	}
	if err := dc.Biblioteca.Suspender(proyectoID, id, t); err != nil {
		return AutorizacionDTO{}, frontera(err)
	}
	return s.autorizacion(dc, proyectoID, id)
}

// Actividad devuelve el registro de lecturas de una conexión (LOG-004).
func (s *ConexionesService) Actividad(f FiltroActividadDTO) ([]LecturaCatalogoDTO, error) {
	dc, err := conexionesDe(s.d)
	if err != nil {
		return nil, err
	}
	ls, err := dc.Biblioteca.Actividad(f.ConexionID)
	if err != nil {
		return nil, frontera(err)
	}
	r := make([]LecturaCatalogoDTO, 0, len(ls))
	for _, l := range ls {
		x := LecturaCatalogoDTO{ID: l.ID, ConexionID: l.ConexionID, Proyectos: l.Proyectos, Origen: string(l.Origen),
			Inicio: l.Inicio.UTC().Format(time.RFC3339Nano), Fin: l.Fin.UTC().Format(time.RFC3339Nano), Resultado: l.Resultado,
			ClaseFallo: string(l.ClaseFallo), PartesNoLeidas: l.PartesNoLeidas}
		if x.Proyectos == nil {
			x.Proyectos = []string{}
		}
		if x.PartesNoLeidas == nil {
			x.PartesNoLeidas = []string{}
		}
		r = append(r, x)
	}
	return r, nil
}

// Estados devuelve las conexiones con un fallo sin recuperar, incluida una
// suspensión de una sesión anterior, o con una lectura en curso. No lee nada.
func (s *ConexionesService) Estados(proyectoID string) []ConexionEstadoEventoDTO {
	r := []ConexionEstadoEventoDTO{}
	dc, err := conexionesDe(s.d)
	if err != nil {
		return r
	}
	p := dc.planificador(s.d)
	for _, c := range dc.Biblioteca.Disponibles(proyectoID) {
		e := ConexionEstadoEventoDTO{ConexionID: c.ID}
		dc.completarEstado(p, &e)
		if e.ClaseFallo != "" {
			e.Resultado = scheduling.ResultadoFallo
		}
		if e.ClaseFallo != "" || e.EnCurso {
			r = append(r, e)
		}
	}
	return r
}

// ComprobarAhora es la comprobación manual de la persona (RF-CRED-05): se
// atiende enseguida o comparte la lectura en curso, y no consume el turno
// programado. Compara con las importaciones del proyecto, si las hay.
func (s *ConexionesService) ComprobarAhora(proyectoID, id string) (ComprobacionAhoraDTO, error) {
	var r ComprobacionAhoraDTO
	dc, err := conexionesDe(s.d)
	if err != nil {
		return r, err
	}
	if proyectoID == "" {
		return r, validation.Nuevo(connections.CodigoNoValida, map[string]string{"campo": "proyectoId"})
	}
	if _, ok := dc.Biblioteca.Conexion(id); !ok {
		return r, validation.Nuevo(connections.CodigoNoEncontrada, nil)
	}
	di, err := ingenieriaDe(s.d)
	if err != nil {
		return r, err
	}
	ctx := context.Background()
	if len(di.propios(proyectoID, id)) == 0 {
		_, err = di.Leer(ctx, proyectoID, id)
		return r, err
	}
	c, err := di.Comprobar(ctx, proyectoID, id, scheduling.OrigenManual)
	if err != nil {
		return r, err
	}
	return ComprobacionAhoraDTO{Comparada: true, Nuevos: c.Nuevos, Resueltos: c.Resueltos, Parcial: len(c.NoLeidas) > 0}, nil
}

// ---- Integración con el planificador ----

// ElegibleConexiones comprueba, para scheduling.Opciones.Elegible, que una
// solicitud automática tiene autorización vigente en producción y
// credenciales disponibles. Sin credenciales emite conexion:aviso, sin
// diálogo (RF-CRED-06). Las manuales no dependen de la autorización.
func ElegibleConexiones(d *Dependencias) func(scheduling.Solicitud) error {
	return func(sol scheduling.Solicitud) error {
		dc, err := conexionesDe(d)
		if err != nil {
			return err
		}
		c, ok := dc.Biblioteca.Conexion(sol.ConexionID)
		if !ok {
			return validation.Nuevo(connections.CodigoNoEncontrada, nil)
		}
		if sol.Origen == scheduling.OrigenManual {
			return nil
		}
		if ok, motivo := dc.Biblioteca.AutomaticaPermitida(sol.ProyectoID, sol.ConexionID); !ok {
			return validation.Nuevo(connections.CodigoSinAutorizacion, map[string]string{"motivo": motivo})
		}
		secreto, err := dc.Credenciales.Obtener(c, connections.OrigenAutomatico)
		if err != nil {
			e := frontera(err)
			if v, ok := errors.AsType[*validation.Error](e); ok && d.Emisor != nil {
				dc.avisar(d.Emisor, ConexionAvisoEventoDTO{ConexionID: c.ID, ProyectoID: sol.ProyectoID, Codigo: v.Codigo})
			}
			return e
		}
		secreto.Borrar()
		return nil
	}
}

// EjecutorConexiones lee el catálogo de una conexión para
// scheduling.Opciones.Ejecutar con las credenciales de la sesión o del
// llavero.
func EjecutorConexiones(d *Dependencias) scheduling.Ejecutor {
	return func(ctx context.Context, conexionID, _ string) (connectors.Catalogo, *connectors.Fallo) {
		dc, err := conexionesDe(d)
		if err != nil {
			return connectors.Catalogo{}, connectors.NuevoFallo(connectors.ClaseDesconocido, CodigoConexionInterno)
		}
		c, ok := dc.Biblioteca.Conexion(conexionID)
		if !ok {
			return connectors.Catalogo{}, connectors.NuevoFallo(connectors.ClaseDesconocido, connections.CodigoNoEncontrada)
		}
		con, ok := dc.conector(c.Motor)
		if !ok {
			return connectors.Catalogo{}, connectors.NuevoFallo(connectors.ClaseControlador, connections.CodigoNoValida)
		}
		secreto, err := dc.Credenciales.Obtener(c, connections.OrigenAutomatico)
		if err != nil {
			return connectors.Catalogo{}, connectors.NuevoFallo(connectors.ClaseDesconocido, codigoValidacion(frontera(err)))
		}
		defer secreto.Borrar()
		t := c.Tiempos.Efectivos()
		ctx, cancelar := context.WithTimeout(ctx, t.Conectar+t.Catalogo)
		defer cancelar()
		return con.LeerCatalogo(ctx, conexionConector(c), secreto, connectors.Filtro{})
	}
}

func codigoValidacion(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return CodigoConexionInterno
}

// RegistrarConexiones guarda cada lectura en el registro de actividad y
// emite conexion:estado, para scheduling.Opciones.Registrar.
func RegistrarConexiones(d *Dependencias) func(scheduling.LecturaCatalogo) {
	return func(l scheduling.LecturaCatalogo) {
		dc, err := conexionesDe(d)
		if err != nil {
			return
		}
		r := l
		r.Proyectos = slices.DeleteFunc(slices.Clone(l.Proyectos), func(p string) bool { return p == "" })
		_ = dc.Biblioteca.RegistrarLectura(r) // el fallo del registro no detiene la lectura
		dc.emitirEstado(d.Emisor, ConexionEstadoEventoDTO{ConexionID: l.ConexionID, Resultado: l.Resultado,
			ClaseFallo: string(l.ClaseFallo)})
	}
}
