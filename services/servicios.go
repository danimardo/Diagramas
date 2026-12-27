// Package services expone a la ventana los casos de uso de internal/ con DTO
// propios. Es la única capa, junto con la composición, que conoce Wails; aquí
// solo se valida la frontera y se convierten tipos (ARCHITECTURE).
package services

import (
	"maps"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/editing"
	"diagramas/internal/interchange/sql/dbmlcore"
	"diagramas/internal/languages"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/layout"
	"diagramas/internal/logging"
	"diagramas/internal/menu"
	"diagramas/internal/policy"
	"diagramas/internal/preferences"
	"diagramas/internal/search"
	"diagramas/internal/updates"
	"diagramas/internal/validation"
)

// Nombres de los eventos de Go al frontend.
const (
	EventoApariencia = "sistema:apariencia"
	EventoRegistro   = "registro:estado"
)

// Emisor envía eventos al frontend. La composición lo implementa con Wails.
type Emisor interface {
	Emitir(nombre string, datos any)
}

// AparienciaSistema es la apariencia de Windows que lee el adaptador.
type AparienciaSistema struct {
	Oscuro             bool
	Transparencia      bool
	MovimientoReducido bool
}

// Dependencias de los servicios, inyectadas por la composición.
type Dependencias struct {
	Version       string
	Preferencias  *preferences.Servicio
	Registro      *logging.Registrador
	Emisor        Emisor
	IdiomaSistema func() string
	Apariencia    func() AparienciaSistema
	// DesdeProceso mide el tiempo monótono desde el inicio del proceso
	// (ARR-VENTANA-UTIL, T051). Puede ser nil en pruebas.
	DesdeProceso func() time.Duration
	// AlVentanaUtil se llama una vez, cuando la interfaz ya escucha los
	// eventos: abre los archivos con los que se inició el proceso (RF-016).
	AlVentanaUtil func()
	// Nucleo compone los casos de uso de 002.
	Nucleo *Nucleo
	// Lenguajes registra los adaptadores de 006 a 009 (004); la búsqueda
	// estructural usa sus símbolos. Nil crea un registro vacío.
	Lenguajes *languages.Registro
	// AplicarMenu reconstruye la barra de menú nativa con las etiquetas de la
	// interfaz (001 T053). Nil en la server build, que no tiene menú nativo.
	AplicarMenu func(menu.Etiquetas, menu.Habilitadas)
	// AbrirCarpetaSistema muestra una carpeta en el gestor de archivos (002
	// T099). Nil en la server build.
	AbrirCarpetaSistema func(ruta string) error
	// CerrarVentana cierra la ventana principal por el mismo camino que su
	// botón de cierre, de modo que RF-007 sigue protegiendo los cambios.
	CerrarVentana func()
	// AbrirVentanaLienzo crea o trae al frente la segunda ventana, con el
	// título ya traducido, y CerrarVentanaLienzo la cierra (005 T012). Nil: sin
	// ventanas nuevas.
	AbrirVentanaLienzo  func(titulo string) error
	CerrarVentanaLienzo func()
	ventanaLienzo       *VentanaLienzoService
	// ModeloDBML analiza fuentes DBML para ModeloService (006). Nil deja el
	// servicio sin modelo: responde REN-LENGUAJE-NO-ADMITIDO.
	ModeloDBML *dbml.Analizador
	// MotorSQL analiza y emite SQL de PostgreSQL, SQL Server y MySQL con
	// @dbml/core (011). Nil deja solo SQLite y Draw.io.
	MotorSQL *dbmlcore.Motor
	// Mermaid da su SVG propio a las exportaciones (011 T011). Nil exporta
	// Mermaid desde su escena.
	Mermaid *mermaid.Analizador
	// Edicion registra los editores de 006 a 009 para EdicionService (010).
	// Nil deja el servicio sin editores: ninguna operación se admite.
	Edicion *editing.Registro

	// 016: política firmada y guarda (nil sin claves de política), dirección
	// HTTPS de la política (vacía hasta que la fije la publicación humana) y
	// cliente HTTP (nil usa el de fetch; las pruebas pasan el del servidor
	// local).
	Politica        *policy.Gestor
	URLPolitica     string
	ClientePolitica *http.Client
	// Actualizador de 016 (nil sin clave pública de actualización, T001), sus
	// preferencias y la carpeta de datos donde viven las marcas en-uso.
	Actualizador       *updates.Actualizador
	PrefsActualizacion *updates.AlmacenPreferencias
	DatosInstalacion   string
	// Recuperador guarda la copia del ejecutable anterior y el aviso de que se
	// restauró (T026); nil si no se pudo localizar el ejecutable.
	Recuperador *updates.Recuperador
	// Diagnóstico y «Acerca de» (RF-077, HU-016-B): carpeta de registros,
	// descripción del sistema, CHANGELOG.md y licencias de terceros
	// incrustados por la composición.
	DirRegistros      string
	Sistema           func() string
	Novedades         []byte
	LicenciasTerceros []byte

	// CachesRenderizado son los análisis de dibujo que los lenguajes conservan
	// en memoria (002 T093, RF-088).
	CachesRenderizado []CacheRenderizado
	// buscador guarda los índices de búsqueda; lo fija NuevoBusqueda.
	buscador *search.Buscador

	// reglas es la activación de reglas de calidad compartida por ReglasService
	// y CorreccionesService (004).
	onceReglas sync.Once
	reglas     *activacionReglas

	// Distribuidor calcula la distribución automática e inteligente (005).
	// Nil: DistribucionService responde REN-MOTOR-FALLO.
	Distribuidor layout.Distribuidor
	// visual es el estado del complemento visual compartido por
	// ComplementoService y DistribucionService (005).
	onceVisual sync.Once
	visual     *almacenVisual

	// Conexiones de 013: biblioteca, credenciales de sesión y conectores.
	Conexiones *DependenciasConexiones
	// Ingenieria de 014: importaciones, avisos y programación.
	Ingenieria *DependenciasIngenieria
	// Migraciones de 015: orígenes de comparación y biblioteca de
	// correspondencias. Nil deja ComparacionService y MigracionesService sin
	// función (CMP-NO-DISPONIBLE).
	Migraciones *DependenciasMigraciones
}

// Conjunto reúne los servicios que la composición registra en Wails. La
// prueba de superficie recorre sus campos y los compara con
// contracts/servicios.md; la composición registra cada campo.
type Conjunto struct {
	Aplicacion   *AplicacionService
	Preferencias *PreferenciasService
	Registro     *RegistroService
	Documentos   *DocumentosService
	Proyectos    *ProyectosService
	Historial    *HistorialService
	Recuperacion *RecuperacionService
	Copias       *CopiasService
	Sesion       *SesionService
	Renderizado  *RenderizadoService
	Busqueda     *BusquedaService
	Modelo       *ModeloService
	Reglas       *ReglasService
	Correcciones *CorreccionesService
	Conversion   *ConversionService
	// MotorPlantUML configura el motor oficial opcional (007).
	MotorPlantUML *MotorPlantUMLService
	// Edicion convierte las operaciones del lienzo en cambios de la fuente (010).
	Edicion    *EdicionService
	Conexiones *ConexionesService
	// 016 · contracts/servicios.md
	Politica      *PoliticaService
	Actualizacion *ActualizacionService
	Diagnostico   *DiagnosticoService
	// Importacion: Draw.io, SQL y DDL de 011.
	Importacion *ImportacionService
	// 005: complemento visual, estilos y distribución.
	Complemento  *ComplementoService
	Distribucion *DistribucionService
	// 014 · contracts/servicios.md
	IngenieriaInversa *IngenieriaInversaService
	Avisos            *AvisosService
	// Rendimiento: modo de rendimiento de 017.
	Rendimiento *RendimientoService
	// Exportacion: PDF, imágenes, HTML y Markdown de 011.
	Exportacion *ExportacionService
	// VentanaLienzo: el lienzo en otra ventana (005 T012).
	VentanaLienzo *VentanaLienzoService
	// 015 · contracts/servicios.md
	Comparacion *ComparacionService
	Migraciones *MigracionesService
}

// Nuevos crea el conjunto de servicios.
func Nuevos(d *Dependencias) Conjunto {
	return Conjunto{NuevoAplicacion(d), NuevoPreferencias(d), NuevoRegistro(d),
		NuevoDocumentos(d), NuevoProyectos(d), NuevoHistorial(d), NuevoRecuperacion(d), NuevoCopias(d), NuevoSesion(d), NuevoRenderizado(d), NuevoBusqueda(d), NuevoModelo(d), NuevoReglas(d), NuevoCorrecciones(d), NuevoConversion(d), NuevoMotorPlantUML(d), NuevoEdicion(d), NuevoConexiones(d), NuevoPolitica(d), NuevoActualizacion(d), NuevoDiagnostico(d), NuevoImportacion(d), NuevoComplemento(d), NuevoDistribucion(d), NuevoIngenieriaInversa(d), NuevoAvisos(d), NuevoRendimiento(d), NuevoExportacion(d), NuevoVentanaLienzo(d), NuevoComparacion(d), NuevoMigraciones(d)}
}

// Registrados devuelve los servicios del conjunto en orden.
func Registrados(d *Dependencias) []any {
	c := Nuevos(d)
	return []any{c.Aplicacion, c.Preferencias, c.Registro, c.Documentos, c.Proyectos, c.Historial, c.Recuperacion, c.Copias, c.Sesion, c.Renderizado, c.Busqueda, c.Modelo, c.Reglas, c.Correcciones, c.Conversion, c.MotorPlantUML, c.Edicion, c.Conexiones, c.Politica, c.Actualizacion, c.Diagnostico, c.Importacion, c.Complemento, c.Distribucion, c.IngenieriaInversa, c.Avisos, c.Rendimiento, c.Exportacion, c.VentanaLienzo, c.Comparacion, c.Migraciones}
}

// Depuracion indica si la versión es anterior a 1.0.0 (LOG-001).
func Depuracion(version string) bool {
	mayor, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	n, err := strconv.Atoi(mayor)
	return err != nil || n < 1
}

// ---- AplicacionService ----

// EstadoAplicacionDTO resume el estado de la aplicación.
type EstadoAplicacionDTO struct {
	Version               string `json:"version"`
	Depuracion            bool   `json:"depuracion"`
	IdiomaSistema         string `json:"idiomaSistema"`
	TemaSistema           string `json:"temaSistema"`
	Transparencia         bool   `json:"transparencia"`
	MovimientoReducido    bool   `json:"movimientoReducido"`
	PreferenciasIlegibles bool   `json:"preferenciasIlegibles"`
}

// AplicacionService informa del estado de la aplicación.
type AplicacionService struct {
	d         *Dependencias
	ventanaUt sync.Once
	// Última barra de menú pedida por la interfaz (001 T053 y T054).
	menuMu      sync.Mutex
	etiquetas   menu.Etiquetas
	habilitadas menu.Habilitadas
}

// NuevoAplicacion crea el servicio.
func NuevoAplicacion(d *Dependencias) *AplicacionService { return &AplicacionService{d: d} }

// Estado devuelve la versión, la depuración, el idioma y la apariencia del
// sistema y si las preferencias son ilegibles.
func (s *AplicacionService) Estado() EstadoAplicacionDTO {
	// El frontend pide el estado al montar la primera vista: es el momento en
	// que la ventana ya es útil (T051). Se registra una sola vez.
	s.ventanaUt.Do(func() {
		if s.d.AlVentanaUtil != nil {
			go s.d.AlVentanaUtil()
		}
		if s.d.DesdeProceso != nil && s.d.Registro != nil {
			s.d.Registro.Registrar("ARR-VENTANA-UTIL", "", logging.Campos{"desdeProcesoMs": s.d.DesdeProceso().Milliseconds()})
		}
	})
	a := s.d.Apariencia()
	return EstadoAplicacionDTO{
		Version:               s.d.Version,
		Depuracion:            Depuracion(s.d.Version),
		IdiomaSistema:         preferences.ResolverIdioma("sistema", s.d.IdiomaSistema()),
		TemaSistema:           preferences.ResolverApariencia("sistema", a.Oscuro),
		Transparencia:         a.Transparencia,
		MovimientoReducido:    a.MovimientoReducido,
		PreferenciasIlegibles: s.d.Preferencias.Ilegible(),
	}
}

// FijarMenu recibe de la interfaz las etiquetas traducidas de la barra de menú
// nativa y la reconstruye; la interfaz lo llama al arrancar y al cambiar de
// idioma (001 T053). Sin menú nativo no hace nada.
func (s *AplicacionService) FijarMenu(etiquetas map[string]string) error {
	et, err := menu.Validar(etiquetas)
	if err != nil {
		return err
	}
	s.menuMu.Lock()
	defer s.menuMu.Unlock()
	s.etiquetas = et
	s.reconstruirMenu()
	return nil
}

// FijarMenuHabilitado recibe de la interfaz el conjunto de entradas
// condicionales que proceden ahora (renombrar, historial y comparar) y
// reconstruye la barra con las últimas etiquetas (001 T054). Sin etiquetas
// aún, solo conserva el estado. Un estado igual al vigente no reconstruye.
func (s *AplicacionService) FijarMenuHabilitado(acciones []string) error {
	h, err := menu.ValidarHabilitadas(acciones)
	if err != nil {
		return err
	}
	s.menuMu.Lock()
	defer s.menuMu.Unlock()
	if maps.Equal(h, s.habilitadas) || (len(h) == 0 && len(s.habilitadas) == 0) {
		return nil
	}
	s.habilitadas = h
	if s.etiquetas != nil {
		s.reconstruirMenu()
	}
	return nil
}

// Salir cierra la ventana como la entrada «Salir» del menú, para la paleta de
// órdenes (002 T048): por su camino normal, que conserva el trabajo (RF-007).
func (s *AplicacionService) Salir() {
	PulsarMenu(s.d, menu.AccionSalir)
}

// reconstruirMenu aplica etiquetas y estado vigentes; el llamador tiene menuMu.
func (s *AplicacionService) reconstruirMenu() {
	if s.d.AplicarMenu != nil {
		s.d.AplicarMenu(s.etiquetas, maps.Clone(s.habilitadas))
	}
}

// ---- PreferenciasService ----

// PreferenciasDTO es el estado completo de las preferencias.
type PreferenciasDTO struct {
	Idioma     string `json:"idioma"`
	Apariencia string `json:"apariencia"`
	Efectos    string `json:"efectos"`
	// Guardado y recuperación (RF-002, RF-004): `desactivado` o `activado` y
	// segundos de inactividad (5, 10, 30, 60 o 120).
	Autoguardado      string `json:"autoguardado"`
	IntervaloGuardado string `json:"intervaloGuardado"`
	// Ajuste general de recálculo de las migraciones (RF-018a): modo
	// `predeterminado`, `automatico` o `manual` y umbral de aviso en segundos
	// (3, 5, 10, 15, 30 o 60).
	RecalculoModo   string `json:"recalculoModo"`
	RecalculoUmbral string `json:"recalculoUmbral"`
	// Arranque (RF-006): `restaurar` o `bienvenida`. Cierre de la ventana con
	// cambios (RF-007): `preguntar` o `silencioso`.
	Inicio string `json:"inicio"`
	Cierre string `json:"cierre"`
	// Notificaciones del sistema por importancia del aviso (014 RF-059e):
	// `activado` o `desactivado`.
	NotificarAlta        string `json:"notificarAlta"`
	NotificarMedia       string `json:"notificarMedia"`
	NotificarBaja        string `json:"notificarBaja"`
	NotificarInformativa string `json:"notificarInformativa"`
	// Complemento visual de los documentos sueltos (RF-045a): `local` o
	// `compartido`.
	ComplementoVisual string `json:"complementoVisual"`
}

// CambioPreferenciaDTO es una actualización de una preferencia.
type CambioPreferenciaDTO struct {
	Clave string `json:"clave"`
	Valor string `json:"valor"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002, R-002).
func (c *CambioPreferenciaDTO) UnmarshalJSON(datos []byte) error {
	type alias CambioPreferenciaDTO
	var a alias
	if err := validation.DecodificarEstricto(datos, &a, 8*1024); err != nil {
		return err
	}
	*c = CambioPreferenciaDTO(a)
	return nil
}

func dto(p preferences.Preferencias) PreferenciasDTO {
	return PreferenciasDTO{Idioma: p.Idioma, Apariencia: p.Apariencia, Efectos: p.Efectos,
		Autoguardado: p.Autoguardado, IntervaloGuardado: p.IntervaloGuardado,
		RecalculoModo: p.RecalculoModo, RecalculoUmbral: p.RecalculoUmbral,
		Inicio: p.Inicio, Cierre: p.Cierre,
		NotificarAlta: p.NotificarAlta, NotificarMedia: p.NotificarMedia, NotificarBaja: p.NotificarBaja, NotificarInformativa: p.NotificarInformativa,
		ComplementoVisual: p.ComplementoVisual}
}

// PreferenciasService lee y cambia las preferencias.
type PreferenciasService struct{ d *Dependencias }

// NuevoPreferencias crea el servicio.
func NuevoPreferencias(d *Dependencias) *PreferenciasService { return &PreferenciasService{d: d} }

// Obtener devuelve las preferencias vigentes.
func (s *PreferenciasService) Obtener() (PreferenciasDTO, error) {
	p, err := s.d.Preferencias.Obtener()
	return dto(p), err
}

// Actualizar cambia una preferencia y devuelve el estado completo después de
// guardarlo. Las actualizaciones se serializan en internal/preferences.
func (s *PreferenciasService) Actualizar(cambio CambioPreferenciaDTO) (PreferenciasDTO, error) {
	p, err := s.d.Preferencias.Actualizar(cambio.Clave, cambio.Valor)
	if err != nil && validation.Es(err, preferences.CodigoValorNoAdmitido) {
		clave := cambio.Clave
		if _, ok := preferences.Admitidos[clave]; !ok {
			clave = "desconocida"
		}
		s.d.Registro.Registrar("PRF-VALOR-RECHAZADO", "", logging.Campos{"clave": clave, "motivo": "valor-no-admitido"})
	}
	if err == nil && cambio.Clave == "complementoVisual" && s.d.Nucleo != nil {
		s.d.visualDe().recargarSueltos(s.d.Nucleo)
	}
	return dto(p), err
}

// Restablecer vuelve a los valores iniciales.
func (s *PreferenciasService) Restablecer() (PreferenciasDTO, error) {
	p, err := s.d.Preferencias.Restablecer()
	if err == nil {
		s.d.Registro.Registrar("PRF-RESTABLECIDA", "", nil)
		if s.d.Nucleo != nil {
			s.d.visualDe().recargarSueltos(s.d.Nucleo)
		}
	}
	return dto(p), err
}

// ---- RegistroService ----

// EventoFrontendDTO es un evento que el frontend pide registrar.
type EventoFrontendDTO struct {
	Codigo    string            `json:"codigo"`
	Operacion string            `json:"operacion,omitempty"`
	Campos    map[string]string `json:"campos"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002, R-002).
func (e *EventoFrontendDTO) UnmarshalJSON(datos []byte) error {
	type alias EventoFrontendDTO
	var a alias
	if err := validation.DecodificarEstricto(datos, &a, 16*1024); err != nil {
		return err
	}
	*e = EventoFrontendDTO(a)
	return nil
}

// RegistroService recibe eventos FRT- del frontend.
type RegistroService struct{ d *Dependencias }

// NuevoRegistro crea el servicio.
func NuevoRegistro(d *Dependencias) *RegistroService { return &RegistroService{d: d} }

// Registrar valida y escribe un evento del frontend. Nunca falla por no poder
// escribir el archivo (LOG-002).
func (s *RegistroService) Registrar(evento EventoFrontendDTO) error {
	campos := make(logging.Campos, len(evento.Campos))
	for k, v := range evento.Campos {
		// 016 (CA-077): segunda red contra secretos, SQL y contenido.
		campos[k] = sanearValor(v)
	}
	return s.d.Registro.RegistrarFrontend(evento.Codigo, evento.Operacion, campos)
}

// ---- Eventos ----

// AparienciaEventoDTO es la carga de sistema:apariencia.
type AparienciaEventoDTO struct {
	Tema               string `json:"tema"`
	Transparencia      bool   `json:"transparencia"`
	MovimientoReducido bool   `json:"movimientoReducido"`
}

// RegistroEventoDTO es la carga de registro:estado.
type RegistroEventoDTO struct {
	Estado string `json:"estado"`
}

// NotificarApariencia emite sistema:apariencia con la apariencia actual.
func NotificarApariencia(d *Dependencias) {
	a := d.Apariencia()
	d.Emisor.Emitir(EventoApariencia, AparienciaEventoDTO{
		Tema:               preferences.ResolverApariencia("sistema", a.Oscuro),
		Transparencia:      a.Transparencia,
		MovimientoReducido: a.MovimientoReducido,
	})
}

// NotificarRegistro emite registro:estado.
func NotificarRegistro(d *Dependencias, e logging.Estado) {
	d.Emisor.Emitir(EventoRegistro, RegistroEventoDTO{Estado: string(e)})
}
