package integracion

// 017 T013 · 017 · CA-035c, CA-036b y CA-037c: modo de recálculo, factor que
// lo determina, umbral de duración, trabajo durante el cálculo y cancelación.

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"diagramas/internal/backups"
	"diagramas/internal/clock"
	"diagramas/internal/credentials"
	"diagramas/internal/migrations"
	"diagramas/internal/preferences"
	"diagramas/internal/schema/diff"
	"diagramas/internal/storage"
	"diagramas/services"
)

// eventosSim recoge el progreso de las simulaciones.
type eventosSim struct {
	mu sync.Mutex
	xs []services.SimulacionProgresoEventoDTO
	c  chan struct{}
}

func (e *eventosSim) Emitir(_ string, datos any) {
	if x, ok := datos.(services.SimulacionProgresoEventoDTO); ok {
		e.mu.Lock()
		e.xs = append(e.xs, x)
		e.mu.Unlock()
		e.c <- struct{}{}
	}
}

func (e *eventosSim) estados(tarea string) []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := []string{}
	for _, x := range e.xs {
		if x.TareaID == tarea {
			r = append(r, x.Estado)
		}
	}
	return r
}

func (e *eventosSim) esperar(t *testing.T, tarea, estado string) {
	t.Helper()
	limite := time.After(20 * time.Second)
	for {
		if slices.Contains(e.estados(tarea), estado) {
			return
		}
		select {
		case <-e.c:
		case <-limite:
			t.Fatalf("la tarea %q no llegó a %q: %v", tarea, estado, e.estados(tarea))
		}
	}
}

// equipo es una instalación con su propia base interna: una persona en un
// equipo. Varias pueden abrir la misma carpeta del proyecto.
type equipo struct {
	ev  *eventosSim
	dm  *services.DependenciasMigraciones
	cmp *services.ComparacionService
	mig *services.MigracionesService
	pro *services.ProyectosService
	pid string
	bd  *sql.DB
	dir string
	// prefs son las preferencias generales de esta persona en este equipo.
	prefs *preferences.Servicio

	mu     sync.Mutex
	modelo diff.Instantanea
}

func (e *equipo) fijarModelo(m diff.Instantanea) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.modelo = m
}

func nuevoEquipo(t *testing.T, carpeta string, modelo diff.Instantanea) *equipo {
	t.Helper()
	dir := t.TempDir()
	b, err := storage.Abrir(t.Context(), filepath.Join(dir, "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return equipoCon(t, b.DB(), dir, carpeta, modelo)
}

// reabrir simula cerrar la aplicación y volver a abrir el proyecto con la
// misma base interna.
func (e *equipo) reabrir(t *testing.T, carpeta string) *equipo {
	t.Helper()
	return equipoCon(t, e.bd, e.dir, carpeta, e.modelo)
}

func equipoCon(t *testing.T, bd *sql.DB, dir, carpeta string, modelo diff.Instantanea) *equipo {
	t.Helper()
	e := &equipo{ev: &eventosSim{c: make(chan struct{}, 256)}, modelo: modelo, bd: bd, dir: dir}
	prefs, err := preferences.Abrir(t.Context(), filepath.Join(dir, "preferencias.db"), clock.Sistema())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prefs.Cerrar() })
	e.prefs = prefs
	n := services.NuevoNucleo(services.OpcionesNucleo{Base: bd, Datos: dir, Reloj: clock.Sistema(), Credenciales: credentials.NuevaMemoria(), Emisor: e.ev, Preferencias: prefs,
		Parametros: backups.Parametros{MemoriaKiB: 8 * 1024, Pasadas: 1, Hilos: 1}})
	e.dm = &services.DependenciasMigraciones{Emisor: e.ev, Origen: func(_ context.Context, _ string, o services.OrigenDTO) (services.OrigenLeido, error) {
		if o.Tipo == "conexion" {
			return services.OrigenLeido{Motor: "postgres", Version: "16", Etiqueta: "pg", Instante: time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)}, nil
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		return services.OrigenLeido{Instantanea: e.modelo, Etiqueta: "ventas"}, nil
	}}
	d := &services.Dependencias{Nucleo: n, Emisor: e.ev, Migraciones: e.dm}
	e.cmp, e.mig, e.pro = services.NuevoComparacion(d), services.NuevoMigraciones(d), services.NuevoProyectos(d)
	p, err := e.pro.AbrirCarpeta(services.RutaDTO{Ruta: carpeta})
	if err != nil {
		t.Fatal(err)
	}
	e.pid = p.ID
	if _, err = e.pro.ConcederAcceso(services.ConcederDTO{ProyectoID: p.ID, Recurso: "proyecto", Lectura: true, Escritura: true}); err != nil {
		t.Fatal(err)
	}
	return e
}

func copiaVentas(t *testing.T) string {
	t.Helper()
	carpeta := filepath.Join(t.TempDir(), "ventas")
	if err := os.CopyFS(carpeta, os.DirFS(filepath.Join("..", "fixtures", "proyectos", "ventas"))); err != nil {
		t.Fatal(err)
	}
	return carpeta
}

// modeloDe crea tablas con columnas repartidas entre ellas.
func modeloDe(tablas, columnas int) diff.Instantanea {
	var i diff.Instantanea
	for n := range tablas {
		i.Elementos = append(i.Elementos, diff.Elemento{ID: fmt.Sprintf("tabla:public.t%d", n), Tipo: "tabla", Esquema: "public", Nombre: fmt.Sprintf("t%d", n), Propiedades: map[string]string{}})
	}
	for n := range columnas {
		i.Elementos = append(i.Elementos, diff.Elemento{ID: fmt.Sprintf("columna:%d", n), Tipo: "columna", Padre: fmt.Sprintf("tabla:public.t%d", n%tablas), Esquema: "public",
			Nombre: fmt.Sprintf("c%d", n), Propiedades: map[string]string{"tipo": "integer", "nula": "true"}})
	}
	return i
}

func (e *equipo) preparar(t *testing.T) services.RefMigracionDTO {
	t.Helper()
	c, err := e.cmp.Comparar(services.CompararDTO{ProyectoID: e.pid, Origen: services.OrigenDTO{Tipo: "documento", DocumentoID: "d"}, Destino: services.OrigenDTO{Tipo: "conexion", ConexionID: "c"}})
	if err != nil {
		t.Fatal(err)
	}
	m, err := e.mig.Preparar(services.PrepararDTO{ProyectoID: e.pid, ComparacionID: c.ID, Motor: "postgres", Version: "16"})
	if err != nil {
		t.Fatal(err)
	}
	return services.RefMigracionDTO{ProyectoID: e.pid, MigracionID: m.ID}
}

func (e *equipo) simular(t *testing.T, ref services.RefMigracionDTO) services.MigracionDTO {
	t.Helper()
	x, err := e.mig.Simular(ref)
	if err != nil {
		t.Fatal(err)
	}
	e.ev.esperar(t, x.TareaID, "completada")
	return e.obtener(t, ref)
}

func (e *equipo) obtener(t *testing.T, ref services.RefMigracionDTO) services.MigracionDTO {
	t.Helper()
	m, err := e.mig.Obtener(ref)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func (e *equipo) configurar(t *testing.T, ref services.RefMigracionDTO, f func(*services.ConfigurarDTO)) services.MigracionDTO {
	t.Helper()
	x := services.ConfigurarDTO{ProyectoID: ref.ProyectoID, MigracionID: ref.MigracionID}
	f(&x)
	m, err := e.mig.Configurar(x)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// 017 · CA-036b: igualar un límite mantiene el automático; una unidad más en
// un solo factor lo hace manual y se registra cuál fue.
func TestRecalculoAAmbosLadosDeCadaLimite(t *testing.T) {
	l := migrations.LimitesPorDefecto()
	if l.Tablas != 1000 || l.Columnas != 10000 || l.Relaciones != 3000 {
		t.Fatalf("límites de RF-063p: %+v", l)
	}
	base := migrations.Tamano(l)
	decidir := func(x migrations.Tamano, _ time.Duration) migrations.Decision {
		return migrations.DecidirRecalculo(x, l, "")
	}
	if d := decidir(base, 0); d.Modo != migrations.ModoAutomatico || d.Factor != "" {
		t.Fatalf("en los límites y sin tiempos previos: %+v", d)
	}
	for factor, cambia := range map[string]func(*migrations.Tamano){
		"tablas":      func(x *migrations.Tamano) { x.Tablas++ },
		"columnas":    func(x *migrations.Tamano) { x.Columnas++ },
		"relaciones":  func(x *migrations.Tamano) { x.Relaciones++ },
		"operaciones": func(x *migrations.Tamano) { x.Operaciones++ },
		"profundidad": func(x *migrations.Tamano) { x.Profundidad++ },
	} {
		x := base
		cambia(&x)
		if d := decidir(x, 0); d.Modo != migrations.ModoManual || d.Factor != factor {
			t.Errorf("%s: %+v", factor, d)
		}
	}
	// La duración previa nunca determina el modo (decisión del promotor).
	for _, previa := range []time.Duration{10 * time.Second, 10*time.Second + time.Nanosecond, time.Hour} {
		if d := decidir(base, previa); d.Modo != migrations.ModoAutomatico || d.Factor != "" {
			t.Errorf("duración previa %v: %+v", previa, d)
		}
	}
	// Cambiar el umbral de tamaño mueve el límite.
	if d := migrations.DecidirRecalculo(migrations.Tamano{Tablas: 1001}, migrations.LimitesPara(1001), ""); d.Modo != migrations.ModoAutomatico {
		t.Errorf("límite ampliado: %+v", d)
	}
}

// 017 · CA-035c: por debajo del límite se recalcula solo y se puede seguir
// trabajando; por encima espera a la persona. Cancelar conserva el resultado
// anterior con su advertencia.
func TestRecalculoEnSegundoPlanoYManual(t *testing.T) {
	for _, c := range []struct {
		tablas int
		modo   string
	}{{1000, "automatico"}, {1001, "manual"}} {
		t.Run(c.modo, func(t *testing.T) {
			modelo := modeloDe(c.tablas, c.tablas)
			e := nuevoEquipo(t, copiaVentas(t), modelo)
			// El modelo inicial de la migración es el catálogo: se compara consigo
			// mismo con una tabla más para medir el tamaño del límite.
			e.dm.Origen = conCatalogo(e, modelo)
			nuevo := modelo
			nuevo.Elementos = append(append([]diff.Elemento{}, modelo.Elementos...), diff.Elemento{ID: "tabla:public.extra", Tipo: "tabla", Esquema: "public", Nombre: "extra", Propiedades: map[string]string{}})
			e.fijarModelo(nuevo)
			ref := e.preparar(t)
			m := e.simular(t, ref)
			if m.ModoRecalculo != c.modo || m.Simulacion == nil || !m.Simulacion.Vigente {
				t.Fatalf("modo %s (%s)", m.ModoRecalculo, m.FactorRecalculo)
			}
			t.Logf("tablas=%d modo=%s factor=%q", c.tablas, m.ModoRecalculo, m.FactorRecalculo)

			libre := make(chan struct{})
			e.dm.Pausa = func() { <-libre }
			defer func() {
				select {
				case <-libre:
				default:
					close(libre)
				}
			}()
			version := "17"
			m = e.configurar(t, ref, func(x *services.ConfigurarDTO) { x.Version = &version })
			if m.Simulacion.Vigente || m.GenerarHabilitado {
				t.Fatal("el resultado anterior no puede figurar como vigente")
			}
			if c.modo == "manual" {
				if m.TareaID != "" {
					t.Fatal("en modo manual no se inicia ningún cálculo")
				}
				x, err := e.mig.Simular(ref)
				if err != nil {
					t.Fatal(err)
				}
				m.TareaID = x.TareaID
			}
			if m.TareaID == "" {
				m = e.obtener(t, ref)
			}
			tarea := m.TareaID
			if tarea == "" {
				t.Fatal("el recálculo automático debe empezar sin intervención")
			}
			// Con el cálculo retenido se sigue trabajando.
			if o := e.obtener(t, ref); o.TareaID != tarea || o.Simulacion.Vigente {
				t.Fatalf("durante el cálculo: tarea %q, vigente %v", o.TareaID, o.Simulacion.Vigente)
			}
			inicio := time.Now()
			if err := e.mig.CancelarSimulacion(services.TareaSimulacionDTO{TareaID: tarea}); err != nil {
				t.Fatal(err)
			}
			close(libre)
			e.ev.esperar(t, tarea, "cancelada")
			t.Logf("cancelación atendida en %v", time.Since(inicio))
			m = e.obtener(t, ref)
			if m.Simulacion == nil || m.Simulacion.Vigente || m.GenerarHabilitado || m.TareaID != "" {
				t.Fatalf("tras cancelar se conserva el anterior desactualizado y no se reinicia solo: %+v", m.Simulacion)
			}
		})
	}
}

func conCatalogo(e *equipo, catalogo diff.Instantanea) func(context.Context, string, services.OrigenDTO) (services.OrigenLeido, error) {
	modelo := e.dm.Origen
	return func(ctx context.Context, p string, o services.OrigenDTO) (services.OrigenLeido, error) {
		x, err := modelo(ctx, p, o)
		if o.Tipo == "conexion" {
			x.Instantanea = catalogo
		}
		return x, err
	}
}

// Un cambio del modelo durante el cálculo rehace las operaciones: el resultado
// de la revisión anterior nunca se presenta como vigente (015 · CA-035a).
func TestRecalculoTrasCambiarElModelo(t *testing.T) {
	e := nuevoEquipo(t, copiaVentas(t), modeloDe(2, 2))
	ref := e.preparar(t)
	antes := e.simular(t, ref)
	e.fijarModelo(modeloDe(3, 3))
	m := e.obtener(t, ref)
	if len(m.Operaciones) <= len(antes.Operaciones) {
		t.Fatalf("las operaciones deben corresponder al modelo nuevo: %d y %d", len(antes.Operaciones), len(m.Operaciones))
	}
	if m.Simulacion.Vigente || m.TareaID == "" {
		t.Fatalf("vigente %v, tarea %q", m.Simulacion.Vigente, m.TareaID)
	}
	e.ev.esperar(t, m.TareaID, "completada")
	if m = e.obtener(t, ref); !m.Simulacion.Vigente || !m.GenerarHabilitado {
		t.Fatal("el recálculo sustituye al resultado anterior")
	}
	g, err := e.mig.Generar(services.GenerarDTO{ProyectoID: e.pid, MigracionID: ref.MigracionID})
	if err != nil || len(g.Archivos) == 0 {
		t.Fatalf("generar: %+v %v", g, err)
	}
}

// 017 · CA-037c: en cada umbral, antes y al alcanzarlo no se ofrece el
// cambio; al superarlo sí, sin detener el cálculo ni invalidar el resultado.
func TestUmbralesDeDuracion(t *testing.T) {
	for _, u := range []int{3, 5, 10, 15, 30, 60} {
		t.Run(fmt.Sprintf("%ds", u), func(t *testing.T) {
			lim := time.Duration(u) * time.Second
			if migrations.SuperaUmbral(lim-time.Nanosecond, u) || migrations.SuperaUmbral(lim, u) || !migrations.SuperaUmbral(lim+time.Nanosecond, u) {
				t.Fatal("solo se supera por encima del umbral")
			}
			e := nuevoEquipo(t, copiaVentas(t), modeloDe(2, 2))
			ref := e.preparar(t)
			e.configurar(t, ref, func(x *services.ConfigurarDTO) { x.UmbralSegundos = &u })
			e.simular(t, ref)

			var programado time.Duration
			var avisar func()
			libre := make(chan struct{})
			e.dm.Temporizador = func(d time.Duration, f func()) func() bool {
				programado, avisar = d, f
				return func() bool { return true }
			}
			e.dm.Cronometro = func() func() time.Duration { return func() time.Duration { return lim + time.Second } }
			e.dm.Pausa = func() { <-libre }
			version := "17"
			e.configurar(t, ref, func(x *services.ConfigurarDTO) { x.Version = &version })
			tarea := e.obtener(t, ref).TareaID
			if programado <= lim || programado > lim+10*time.Millisecond {
				t.Fatalf("aviso programado a los %v", programado)
			}
			avisar()
			e.ev.esperar(t, tarea, "lenta")
			if m := e.obtener(t, ref); m.TareaID != tarea {
				t.Fatal("superar el umbral no detiene el cálculo")
			}
			close(libre)
			e.ev.esperar(t, tarea, "completada")
			m := e.obtener(t, ref)
			if !m.Simulacion.Vigente {
				t.Fatal("la duración no invalida un resultado vigente")
			}
			// La duración previa superó el umbral: se ofrece pasar a manual, pero
			// el modo sigue siendo automático hasta que la persona acepte.
			if m.ModoRecalculo != "automatico" || m.FactorRecalculo != "" || m.RecalculoManual || !m.OfertaManual {
				t.Fatalf("duración previa: %s por %q, oferta %v", m.ModoRecalculo, m.FactorRecalculo, m.OfertaManual)
			}
			// No responder lo deja igual y el recálculo siguiente comienza solo.
			e.dm.Pausa = nil
			version = "16"
			m = e.configurar(t, ref, func(x *services.ConfigurarDTO) { x.Version = &version })
			if m.ModoRecalculo != "automatico" || m.TareaID == "" {
				t.Fatalf("sin responder: %s, tarea %q", m.ModoRecalculo, m.TareaID)
			}
			e.ev.esperar(t, m.TareaID, "completada")
			// Rechazar el cambio mantiene el modo automático y deja de ofrecerlo.
			no := false
			if m = e.configurar(t, ref, func(x *services.ConfigurarDTO) { x.RecalculoManual = &no }); m.ModoRecalculo != "automatico" || m.OfertaManual {
				t.Fatalf("tras rechazar: %s, oferta %v", m.ModoRecalculo, m.OfertaManual)
			}
		})
	}
}
