// Diagramas: composición de la aplicación de escritorio y de la server build
// de pruebas. Aquí se conectan los adaptadores, el dominio y Wails.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"diagramas/internal/clock"
	"diagramas/internal/connections"
	"diagramas/internal/credentials"
	"diagramas/internal/diagrams"
	"diagramas/internal/editing"
	"diagramas/internal/engines/js"
	"diagramas/internal/engines/js/paquetes"
	"diagramas/internal/instance"
	"diagramas/internal/interchange/sql/dbmlcore"
	"diagramas/internal/languages"
	"diagramas/internal/languages/bpmn"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/languages/sequence/adaptador"
	"diagramas/internal/layout"
	"diagramas/internal/licenses"
	"diagramas/internal/logging"
	"diagramas/internal/notices"
	"diagramas/internal/policy"
	"diagramas/internal/preferences"
	"diagramas/internal/reverse"
	"diagramas/internal/storage"
	"diagramas/internal/updates"
	"diagramas/services"
)

// version del producto; la sustituye la construcción con -ldflags.
var version = "0.1.0"

//go:embed all:frontend/dist
var assets embed.FS

// novedades es el historial integrado de «Acerca de» (HU-016-B).
//
//go:embed CHANGELOG.md
var novedades []byte

func init() {
	application.RegisterEvent[services.AparienciaEventoDTO](services.EventoApariencia)
	application.RegisterEvent[services.RegistroEventoDTO](services.EventoRegistro)
	application.RegisterEvent[services.DocumentoRevisionEventoDTO](services.EventoDocumentoRevision)
	application.RegisterEvent[services.DocumentoEstadoEventoDTO](services.EventoDocumentoEstado)
	application.RegisterEvent[services.AlmacenEstadoEventoDTO](services.EventoAlmacenEstado)
	application.RegisterEvent[services.HistorialLimiteEventoDTO](services.EventoHistorialLimite)
	application.RegisterEvent[services.CopiaFalloEventoDTO](services.EventoCopiaFallo)
	application.RegisterEvent[services.CopiaNubeEventoDTO](services.EventoCopiaNube)
	application.RegisterEvent[services.CopiaOmitidosEventoDTO](services.EventoCopiaOmitidos)
	application.RegisterEvent[services.RecuperacionPendienteEventoDTO](services.EventoRecuperacionPendiente)
	application.RegisterEvent[services.AbrirEventoDTO](services.EventoAbrir)
	application.RegisterEvent[services.CerrarVentanaEventoDTO](services.EventoCerrarVentana)
	application.RegisterEvent[services.SimulacionProgresoEventoDTO](services.EventoSimulacionProgreso)
	application.RegisterEvent[services.EscenaListaEventoDTO](services.EventoEscenaLista)
	application.RegisterEvent[services.BusquedaProgresoEventoDTO](services.EventoBusquedaProgreso)
	application.RegisterEvent[services.RendimientoModoEventoDTO](services.EventoRendimientoModo)
	application.RegisterEvent[services.MenuAccionEventoDTO](services.EventoMenuAccion)
	application.RegisterEvent[services.ConexionEstadoEventoDTO](services.EventoConexionEstado)
	application.RegisterEvent[services.ConexionAvisoEventoDTO](services.EventoConexionAviso)
	application.RegisterEvent[services.EstadoPoliticaDTO](services.EventoPolitica)
	application.RegisterEvent[services.EstadoActualizacionDTO](services.EventoActualizacion)
	application.RegisterEvent[services.ContadoresAvisosDTO](services.EventoAvisosCambio)
	application.RegisterEvent[services.AbrirComparacionEventoDTO](services.EventoAbrirComparacion)
	application.RegisterEvent[services.ComprobacionEstadoDTO](services.EventoComprobacionEstado)
	application.RegisterEvent[services.ProgresoExportacionDTO](services.EventoExportacion)
	application.RegisterEvent[services.VentanaLienzoDTO](services.EventoVentanaLienzo)
	application.RegisterEvent[services.ComplementoCambioDTO](services.EventoComplementoCambio)
	application.RegisterEvent[services.VistaCambioDTO](services.EventoVistaCambio)
}

// emisor adapta el gestor de eventos de Wails a services.Emisor.
type emisor struct{ app *application.App }

func (e emisor) Emitir(nombre string, datos any) {
	if e.app != nil {
		e.app.Event.Emit(nombre, datos)
	}
}

// entorno reúne lo que cambia entre escritorio y server build.
type entorno struct {
	rutas         rutas
	idiomaSistema func() string
	apariencia    func() services.AparienciaSistema
	ajustar       func(op *application.Options, d *services.Dependencias, reg *logging.Registrador)
	credenciales  credentials.Almacen
	ventana       func(app *application.App, d *services.Dependencias)
	// 016: claves de la política (las de producción en el escritorio, T001;
	// en la server build, solo las de las pruebas), marca en-uso del proceso
	// y actualizador (solo escritorio).
	clavesPolitica   func() string
	registrarProceso func(datos string) (io.Closer, error)
	actualizador     func(app *application.App, d *services.Dependencias)
	sistema          func() string
}

type rutas struct {
	Datos        string
	Registros    string
	Preferencias string
	Personal     string
	// Documentos del usuario, base de la carpeta de copias (002 RF-081).
	Documentos string
}

func main() {
	if codigo, hecho := desinstalarSiSePide(os.Args[1:]); hecho {
		os.Exit(codigo)
	}
	if err := ejecutar(); err != nil {
		log.Fatal(err)
	}
}

func ejecutar() error {
	inicio := time.Now()
	ent, err := nuevoEntorno()
	if err != nil {
		return err
	}
	reloj := clock.Sistema()
	d := &services.Dependencias{
		Version:       version,
		IdiomaSistema: ent.idiomaSistema,
		Apariencia:    ent.apariencia,
	}
	em := &emisor{}
	d.Emisor = em
	reg, err := logging.Nuevo(logging.Opciones{
		Dir:             ent.rutas.Registros,
		Reloj:           reloj,
		Depuracion:      services.Depuracion(version),
		Personal:        ent.rutas.Personal,
		AlCambiarEstado: func(e logging.Estado) { services.NotificarRegistro(d, e) },
	})
	if err != nil {
		return err
	}
	defer func() { _ = reg.Cerrar() }()
	d.Registro = reg
	d.DesdeProceso = func() time.Duration { return time.Since(inicio) }
	reg.Registrar("ARR-PROCESO", "", logging.Campos{"monotonicoMs": int64(0)})

	prefs, err := preferences.Abrir(context.Background(), ent.rutas.Preferencias, reloj)
	if err != nil {
		return fmt.Errorf("preferencias: %w", err)
	}
	defer func() { _ = prefs.Cerrar() }()
	if prefs.Ilegible() {
		reg.Registrar("PRF-ILEGIBLE", "", logging.Campos{"motivo": "base-ilegible"})
	}
	d.Preferencias = prefs

	// 002: base interna del historial, el diario y la confianza local.
	hist, temporal, err := abrirHistorial(context.Background(), ent.rutas.Datos)
	if err != nil {
		return fmt.Errorf("historial: %w", err)
	}
	defer func() {
		_ = hist.Cerrar()
		if temporal != "" {
			_ = os.RemoveAll(temporal)
		}
	}()
	// 003 y 006: anfitrión JS y adaptadores de lenguaje. 007 a 009 añaden
	// aquí los suyos.
	anfitrion := js.Nuevo(js.Opciones{Registro: reg, BuscarEnPATH: services.Depuracion(version)})
	defer func() { _ = anfitrion.Cerrar() }()
	d.Lenguajes = languages.NuevoRegistro()
	d.Edicion = editing.NuevoRegistro() // 010: editores de las matrices de 006 a 009
	motores, an, mm, err := registrarLenguajes(anfitrion, d.Lenguajes, d.Edicion)
	d.ModeloDBML = an
	d.Mermaid = mm
	// 002 T093: las cachés de dibujo que se pueden vaciar desde Preferencias.
	if an != nil {
		d.CachesRenderizado = append(d.CachesRenderizado, an)
	}
	if mm != nil {
		d.CachesRenderizado = append(d.CachesRenderizado, mm)
	}
	// 011: SQL de PostgreSQL, SQL Server y MySQL con @dbml/core (carga perezosa).
	if m, errSQL := dbmlcore.Nuevo(anfitrion); errSQL == nil {
		d.MotorSQL = m
	}
	if err != nil {
		reg.Registrar(dbml.EventoNoDisponible, "", logging.Campos{"motivo": "paquete-no-generado"})
	}
	if m, bp, errBPMN := registrarBPMN(anfitrion, d.Lenguajes, d.Edicion); errBPMN != nil {
		reg.Registrar(bpmn.EventoNoDisponible, "", logging.Campos{"motivo": "paquete-no-generado"})
	} else {
		motores = append(motores, m)
		d.CachesRenderizado = append(d.CachesRenderizado, bp)
	}
	// 005: distribución automática e inteligente sobre el mismo anfitrión.
	if codigo, errD := paquetes.Leer(layout.Paquete); errD == nil && anfitrion.Registrar(layout.Paquete, codigo) == nil {
		d.Distribuidor = layout.Nuevo(anfitrion)
	} // Sin el paquete generado, DistribucionService responde REN-MOTOR-FALLO.
	d.Nucleo = services.NuevoNucleo(services.OpcionesNucleo{
		Base: hist.DB(), Datos: ent.rutas.Datos, Reloj: reloj, Credenciales: ent.credenciales, Emisor: em, SinProteccion: temporal != "", Preferencias: prefs,
		Motores: motores, CarpetaDocumentos: ent.rutas.Documentos,
	})

	// 013: biblioteca de conexiones sin secretos y credenciales de sesión.
	// Si su base no se puede abrir, la aplicación sigue sin conexiones.
	if bib, errC := connections.Abrir(context.Background(), filepath.Join(ent.rutas.Datos, "conexiones.db"),
		connections.Opciones{Reloj: reloj}); errC == nil {
		cred := connections.NuevasCredenciales(ent.credenciales)
		defer func() {
			cred.Cerrar()
			_ = bib.Cerrar()
		}()
		d.Conexiones = &services.DependenciasConexiones{Biblioteca: bib, Credenciales: cred}
	} else {
		reg.Registrar(services.RegistroBibliotecaIlegible, "", logging.Campos{"motivo": "base-ilegible"})
	}

	// 014: importaciones, avisos y programación de comprobaciones. Si sus
	// bases no se pueden abrir, la aplicación sigue sin ingeniería inversa.
	if d.Conexiones != nil {
		if alm, errA := reverse.AbrirAlmacen(context.Background(), filepath.Join(ent.rutas.Datos, "ingenieria.db")); errA == nil {
			if av, errV := notices.Abrir(context.Background(), filepath.Join(ent.rutas.Datos, "avisos.db"), notices.Opciones{Reloj: reloj}); errV == nil {
				defer func() {
					_ = av.Cerrar()
					_ = alm.Cerrar()
				}()
				d.Ingenieria = &services.DependenciasIngenieria{Almacen: alm, Avisos: av, Emisor: em, Leer: services.LeerFuenteConexiones(d)}
				_ = d.Ingenieria.Restaurar()
				cicloCtx, parar := context.WithCancel(context.Background())
				defer parar()
				go d.Ingenieria.Ciclo(cicloCtx, 30*time.Second, d.Nucleo.ProyectosAbiertos)
			} else {
				_ = alm.Cerrar()
			}
		}
	}

	// 013: reintentos del planificador de lecturas. Se cierra antes que las
	// bases de 013 y 014 (los defer van al revés).
	if d.Conexiones != nil {
		reintentosCtx, pararReintentos := context.WithCancel(context.Background())
		defer func() {
			pararReintentos()
			services.CerrarLecturas(d)
		}()
		go services.CicloReintentos(reintentosCtx, d)
	}

	// 015: comparación y migraciones. Solo leen; nunca ejecutan SQL.
	d.Migraciones = &services.DependenciasMigraciones{Origen: services.OrigenesMigraciones(d), Emisor: em,
		DirBiblioteca: filepath.Join(ent.rutas.Datos, "correspondencias")}

	// 016: política firmada y GuardaPolitica (RF-074, RF-130, RF-131).
	politica, err := abrirPolitica(ent, reg)
	if err != nil {
		return err
	}
	d.Politica = politica
	d.URLPolitica = urlPolitica
	d.DatosInstalacion = ent.rutas.Datos
	d.PrefsActualizacion = updates.NuevoAlmacenPreferencias(filepath.Join(ent.rutas.Datos, "actualizacion.json"))
	d.DirRegistros = ent.rutas.Registros
	d.Sistema = ent.sistema
	d.Novedades = novedades
	// Sin `wails3 task licencias` el inventario no está incrustado y «Acerca
	// de» muestra la lista vacía; verify y el paquete lo exigen.
	d.LicenciasTerceros, _ = licenses.Leer()
	services.ConectarPolitica(d)
	if marca, errMarca := ent.registrarProceso(ent.rutas.Datos); errMarca != nil {
		reg.Registrar(services.EventoArrProcesoEnUso, "", logging.Campos{"motivo": "bloqueo"})
	} else if marca != nil {
		defer func() { _ = marca.Close() }()
	}
	c := services.Nuevos(d)
	servicios := []application.Service{
		application.NewService(c.Aplicacion),
		application.NewService(c.Preferencias),
		application.NewService(c.Registro),
		application.NewService(c.Documentos),
		application.NewService(c.Proyectos),
		application.NewService(c.Historial),
		application.NewService(c.Recuperacion),
		application.NewService(c.Copias),
		application.NewService(c.Sesion),
		application.NewService(c.Renderizado),
		application.NewService(c.Busqueda),
		application.NewService(c.Modelo),
		application.NewService(c.Reglas),
		application.NewService(c.Correcciones),
		application.NewService(c.Conversion),
		application.NewService(c.MotorPlantUML),
		application.NewService(c.Edicion),
		application.NewService(c.Conexiones),
		application.NewService(c.Politica),
		application.NewService(c.Actualizacion),
		application.NewService(c.Diagnostico),
		application.NewService(c.Importacion),
		application.NewService(c.Complemento),
		application.NewService(c.Distribucion),
		application.NewService(c.IngenieriaInversa),
		application.NewService(c.Avisos),
		application.NewService(c.Rendimiento),
		application.NewService(c.Exportacion),
		application.NewService(c.VentanaLienzo),
		application.NewService(c.Comparacion),
		application.NewService(c.Migraciones),
	}
	op := application.Options{
		Name:        "Diagramas",
		Description: "Diagramas técnicos desde código",
		Services:    servicios,
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		PanicHandler: func(p *application.PanicDetails) {
			reg.Registrar("PAN-CONTENIDO", "", logging.Campos{"operacion": "desconocida", "origen": "servicio"})
		},
	}
	ent.ajustar(&op, d, reg)
	app := application.New(op)
	em.app = app
	ent.actualizador(app, d)

	app.Event.OnApplicationEvent(events.Windows.SystemThemeChanged, func(*application.ApplicationEvent) {
		services.NotificarApariencia(d)
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		reg.Registrar("ARR-INICIO", "", logging.Campos{"version": version, "depuracion": services.Depuracion(version)})
		go nucleoEnMarcha(app.Context(), d.Nucleo)
		if d.Actualizador != nil {
			go d.Actualizador.Ejecutar(app.Context())
		}
	})
	ent.ventana(app, d)

	err = app.Run()
	reg.Registrar("ARR-CIERRE", "", logging.Campos{"duracionMs": time.Since(inicio).Milliseconds()})
	return err
}

// tiposAdmitidos de la segunda instancia (002 T039): documentos y paquetes.
var tiposAdmitidos = []string{".dbml", ".mmd", ".mermaid", ".puml", ".plantuml", ".seq", ".bpmn", ".diagramas"}

// recibirDeOtraInstancia valida los argumentos que reenvía otra instancia, los
// registra y abre lo aceptado, lo que avisa a la ventana con aplicacion:abrir
// (002 T039). La instancia única nativa solo existe en escritorio; la server
// build de pruebas la simula llamando a esta misma función.
func recibirDeOtraInstancia(d *services.Dependencias, reg *logging.Registrador, args []string, dir string) {
	res := instance.Validar(args, dir, tiposAdmitidos)
	descartados := 0
	for _, n := range res.Descartados {
		descartados += n
	}
	reg.Registrar("INS-ARGUMENTOS-RECIBIDOS", "", logging.Campos{"aceptados": len(res.Aceptadas), "descartados": descartados})
	for _, x := range res.Detalle {
		reg.Registrar("INS-ARGUMENTO-DESCARTADO", "", logging.Campos{"motivo": string(x.Motivo), "extension": x.Extension})
	}
	if len(res.Aceptadas) > 0 && d.Nucleo != nil {
		go d.Nucleo.AbrirRecibidas(context.Background(), res.Aceptadas)
	}
}

// registrarLenguajes crea los motores de escena, registra los adaptadores
// Lenguaje y los editores de 010, y devuelve el analizador DBML para ModeloService. Si falta un
// paquete JS generado, ese lenguaje queda sin motor y el error se devuelve
// para registrarlo; los demás siguen disponibles.
func registrarLenguajes(anfitrion *js.Anfitrion, lenguajes *languages.Registro, edicion *editing.Registro) ([]diagrams.Motor, *dbml.Analizador, *mermaid.Analizador, error) {
	// 007: secuencias en Go puro, sin depender del anfitrión JS.
	motores := []diagrams.Motor{adaptador.NuevoMotor()}
	if err := lenguajes.Registrar(diagrams.LenguajeSecuencias, adaptador.Lenguaje{}); err != nil {
		return motores, nil, nil, err
	}
	if err := edicion.Registrar(diagrams.LenguajeSecuencias, editing.NuevoEditorSecuencias()); err != nil {
		return motores, nil, nil, err
	}
	an, err := dbml.NuevoAnalizador(anfitrion)
	if err != nil {
		return motores, nil, nil, err
	}
	if err := lenguajes.Registrar(diagrams.LenguajeDBML, dbml.NuevoLenguaje(an)); err != nil {
		return motores, nil, nil, err
	}
	if err := edicion.Registrar(diagrams.LenguajeDBML, editing.NuevoEditorDBML(an)); err != nil {
		return motores, nil, nil, err
	}
	motores = append(motores, dbml.NuevoMotor(an))
	// 009: Mermaid en el anfitrión JS; sequenceDiagram se delega en 007.
	mm, errMermaid := mermaid.NuevoAnalizador(anfitrion)
	if errMermaid != nil {
		return motores, an, nil, errMermaid
	}
	if errMermaid = lenguajes.Registrar(diagrams.LenguajeMermaid, mermaid.NuevoLenguaje(mm)); errMermaid != nil {
		return motores, an, nil, errMermaid
	}
	if errMermaid = edicion.Registrar(diagrams.LenguajeMermaid, editing.NuevoEditorMermaid(mm)); errMermaid != nil {
		return motores, an, nil, errMermaid
	}
	return append(motores, mermaid.NuevoMotor(mm)), an, mm, nil
}

// registrarBPMN crea el motor de escena de BPMN (008) y registra su
// adaptador Lenguaje. Es independiente de DBML: si falta uno de los dos
// paquetes JS generados, el otro sigue disponible.
func registrarBPMN(anfitrion *js.Anfitrion, lenguajes *languages.Registro, edicion *editing.Registro) (diagrams.Motor, *bpmn.Analizador, error) {
	an, err := bpmn.NuevoAnalizador(anfitrion)
	if err != nil {
		return nil, nil, err
	}
	if err := lenguajes.Registrar(diagrams.LenguajeBPMN, bpmn.NuevoLenguaje(an)); err != nil {
		return nil, nil, err
	}
	if err := edicion.Registrar(diagrams.LenguajeBPMN, editing.NuevoEditorBPMN(an)); err != nil {
		return nil, nil, err
	}
	return bpmn.NuevoMotor(an), an, nil
}

// nucleoEnMarcha avisa de lo pendiente al arrancar y ejecuta cada segundo el
// borrador, el guardado automático y los puntos (R-007).
func nucleoEnMarcha(ctx context.Context, n *services.Nucleo) {
	n.AlArrancar(ctx)
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n.Tic(ctx)
		}
	}
}

// abrirHistorial abre la base interna de 002. Si falla, sigue con una base
// temporal en la carpeta que devuelve, que se borra al salir, para no impedir
// la edición (RF-008). temporal vacío indica la base protegida.
func abrirHistorial(ctx context.Context, datos string) (b *storage.Base, temporal string, err error) {
	b, err = storage.Abrir(ctx, filepath.Join(datos, "historial.db"), storage.MigracionesHistorial)
	if err == nil {
		return b, "", nil
	}
	temporal, errTmp := os.MkdirTemp("", "diagramas-historial-*")
	if errTmp != nil {
		return nil, "", errors.Join(err, errTmp)
	}
	b, errTmp = storage.Abrir(ctx, filepath.Join(temporal, "historial.db"), storage.MigracionesHistorial)
	if errTmp != nil {
		_ = os.RemoveAll(temporal)
		return nil, "", errors.Join(err, errTmp)
	}
	return b, temporal, nil
}

// abrirPolitica abre la copia local de la política, la vuelve a verificar e
// importa la del instalador en el primer arranque. Unas claves mal formadas
// son un error de compilación del paquete y detienen el arranque.
func abrirPolitica(ent entorno, reg *logging.Registrador) (*policy.Gestor, error) {
	claves, err := parsearClavesPolitica(ent.clavesPolitica())
	if err != nil {
		return nil, fmt.Errorf("claves de la política: %w", err)
	}
	g, err := policy.AbrirGestor(filepath.Join(ent.rutas.Datos, "Politica"), policy.NuevoVerificador(claves...), version)
	if err != nil {
		return nil, fmt.Errorf("política: %w", err)
	}
	importarPoliticaInstalador(g)
	if v := g.Vigente(); v != nil {
		reg.Registrar(services.EventoPolAceptada, "", logging.Campos{"origen": string(v.Origen), "modo": string(g.Guarda().Estado().Modo)})
	}
	return g, nil
}
