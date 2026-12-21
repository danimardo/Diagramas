package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/connections"
	"diagramas/internal/connectors"
	"diagramas/internal/credentials"
	"diagramas/internal/scheduling"
	"diagramas/internal/validation"
)

// 013 T019: ConexionesService (contracts/servicios.md) y eventos
// conexion:estado y conexion:aviso.

const sembradoServicio = "Sembr4do-servicio-}{;"

type emisorConexiones struct {
	mu      sync.Mutex
	eventos []string
	cargas  []any
}

func (e *emisorConexiones) Emitir(nombre string, d any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.eventos = append(e.eventos, nombre)
	e.cargas = append(e.cargas, d)
}

// conectorFalso registra el secreto recibido y responde según la conexión.
type conectorFalso struct {
	mu       sync.Mutex
	recibido []string
}

func (*conectorFalso) Motor() connectors.Motor { return connectors.MotorPostgres }

func (c *conectorFalso) Probar(_ context.Context, cx connectors.Conexion, s *connectors.Secreto) (connectors.InfoServidor, *connectors.Fallo) {
	c.mu.Lock()
	c.recibido = append(c.recibido, s.Valor())
	c.mu.Unlock()
	if s.Valor() != sembradoServicio {
		return connectors.InfoServidor{}, connectors.NuevoFallo(connectors.ClaseCredencialesRechazadas, "28P01")
	}
	return connectors.InfoServidor{Motor: cx.Motor, Version: "18.1", Admitida: true}, nil
}

func (c *conectorFalso) LeerCatalogo(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, _ connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	if _, f := c.Probar(ctx, cx, s); f != nil {
		return connectors.Catalogo{}, f
	}
	return connectors.Catalogo{Motor: cx.Motor, Version: "18.1"}, nil
}

type pruebaConexiones struct {
	s      *ConexionesService
	d      *Dependencias
	em     *emisorConexiones
	falso  *conectorFalso
	reloj  *clock.Fijo
	llaves *credentials.Memoria
}

func nuevaPruebaConexiones(t *testing.T) *pruebaConexiones {
	t.Helper()
	p := &pruebaConexiones{em: &emisorConexiones{}, falso: &conectorFalso{}, llaves: credentials.NuevaMemoria(),
		reloj: clock.NuevoFijo(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))}
	b, err := connections.Abrir(t.Context(), filepath.Join(t.TempDir(), "conexiones.db"), connections.Opciones{
		Reloj: p.reloj, ZonaEquipo: func() string { return "Europe/Madrid" }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	p.d = &Dependencias{Emisor: p.em, Conexiones: &DependenciasConexiones{
		Biblioteca:   b,
		Credenciales: connections.NuevasCredenciales(p.llaves),
		Conectores:   map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: p.falso},
	}}
	p.s = NuevoConexiones(p.d)
	return p
}

func codigoDe(err error) string {
	if e, ok := err.(*validation.Error); ok { //nolint:errorlint // frontera: siempre *validation.Error
		return e.Codigo
	}
	return fmt.Sprintf("%T", err)
}

func decodificarDTO[T any](t *testing.T, j string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(j), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestConexionesServicioCiclo(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	cats := p.s.Categorias()
	if len(cats) != 4 || cats[3].Clase != "produccion" {
		t.Fatalf("categorías: %+v", cats)
	}
	// La clase no se cambia desde la frontera.
	pro := cats[3]
	pro.Clase, pro.Nombre = "no-produccion", "Pruebas"
	if _, err := p.s.GuardarCategoria(pro); codigoDe(err) != connections.CodigoClaseFija {
		t.Fatalf("clase inmutable: %v", err)
	}
	pro.Clase = "produccion"
	if c, err := p.s.GuardarCategoria(pro); err != nil || c.Nombre != "Pruebas" || c.Clase != "produccion" {
		t.Fatalf("renombrar: %+v %v", c, err)
	}
	dto := decodificarDTO[ConexionDTO](t, `{"nombre":"Ventas","ambito":"global","motor":"postgres",
		"parametros":{"servidor":"db.local","puerto":5432,"base":"ventas","usuario":"lector","opciones":{"sslmode":"require"}},
		"categoriaId":"`+pro.ID+`","etiquetas":["crm"]}`)
	g, err := p.s.Guardar(dto)
	if err != nil || g.Conexion.ID == "" {
		t.Fatalf("guardar: %+v %v", g, err)
	}
	// Probar sin credenciales: manual pide credenciales.
	if _, err = p.s.Probar(g.Conexion.ID); codigoDe(err) != connections.CodigoPedirCredenciales {
		t.Fatalf("probar sin credenciales: %v", err)
	}
	// Credencial errónea: clase de RF-123 como código, sin el secreto.
	if err = p.s.Credenciales(g.Conexion.ID, "mala", false); err != nil {
		t.Fatal(err)
	}
	_, err = p.s.Probar(g.Conexion.ID)
	if codigoDe(err) != "CON-CREDENCIALES-RECHAZADAS" {
		t.Fatalf("credencial errónea: %v", err)
	}
	// Recuperación con la buena, guardada en el llavero con consentimiento.
	if err = p.s.Credenciales(g.Conexion.ID, sembradoServicio, true); err != nil {
		t.Fatal(err)
	}
	info, err := p.s.Probar(g.Conexion.ID)
	if err != nil || info.Version != "18.1" || !info.Admitida {
		t.Fatalf("probar: %+v %v", info, err)
	}
	lista := p.s.Listar("global", "")
	if len(lista) != 1 || lista[0].CredencialRef == "" {
		t.Fatalf("listar: %+v", lista)
	}
	// Autorizar en A; cambio sensible lo invalida.
	a, err := p.s.Autorizar("A", g.Conexion.ID, []string{"diario 07:00"}, "Europe/Madrid")
	if err != nil || !a.Vigente || a.Zona != "Europe/Madrid" {
		t.Fatalf("autorizar: %+v %v", a, err)
	}
	cambio := lista[0]
	cambio.Parametros.Servidor = "db2.local"
	g2, err := p.s.Guardar(cambio)
	if err != nil || len(g2.AutorizacionInvalidada) != 1 || g2.AutorizacionInvalidada[0] != "A" {
		t.Fatalf("cambio sensible: %+v %v", g2, err)
	}
	// La credencial del llavero no viaja al nuevo destino sin confirmar.
	if _, err = p.s.Probar(g.Conexion.ID); codigoDe(err) != connections.CodigoDestinoCambiado {
		t.Fatalf("nuevo destino: %v", err)
	}
	if err = p.s.Credenciales(g.Conexion.ID, sembradoServicio, true); err != nil {
		t.Fatal(err)
	}
	if _, err = p.s.Probar(g.Conexion.ID); err != nil {
		t.Fatalf("tras volver a dar la credencial: %v", err)
	}
	// Sacar de producción exige confirmación de esa conexión.
	salida := g2.Conexion
	salida.CategoriaID = cats[0].ID
	if _, err = p.s.Guardar(salida); codigoDe(err) != connections.CodigoConfirmacion {
		t.Fatalf("salida sin confirmar: %v", err)
	}
	salida.ConfirmarSalida = salida.ID
	if _, err = p.s.Guardar(salida); err != nil {
		t.Fatalf("salida confirmada: %v", err)
	}
	// Suspender, actividad y borrar.
	if _, err = p.s.Suspender("A", g.Conexion.ID, "2026-12-20T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err = p.s.Suspender("A", g.Conexion.ID, "mañana"); codigoDe(err) != connections.CodigoNoValida {
		t.Fatalf("instante no válido: %v", err)
	}
	if err = p.d.Conexiones.Biblioteca.RegistrarLectura(scheduling.LecturaCatalogo{ConexionID: g.Conexion.ID,
		Origen: scheduling.OrigenManual, Inicio: p.reloj.Ahora(), Fin: p.reloj.Ahora(), Resultado: scheduling.ResultadoExito}); err != nil {
		t.Fatal(err)
	}
	act, err := p.s.Actividad(FiltroActividadDTO{ConexionID: g.Conexion.ID})
	if err != nil || len(act) != 1 || act[0].Resultado != "exito" {
		t.Fatalf("actividad: %+v %v", act, err)
	}
	p.s.Olvidar(g.Conexion.ID)
	if err := p.s.Borrar(g.Conexion.ID); err != nil {
		t.Fatal(err)
	}
	if len(p.s.Listar("global", "")) != 0 {
		t.Fatal("no se borró")
	}
	// Ni eventos, ni DTO, ni errores contienen el secreto.
	todo := fmt.Sprintf("%+v %+v %+v", p.em.cargas, lista, g2)
	if strings.Contains(todo, sembradoServicio) {
		t.Fatal("el secreto cruza la frontera")
	}
}

func TestConexionesEntradasHostiles(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	cat := p.s.Categorias()[0].ID
	// P-EJ-01: la frontera conserva el código específico del parámetro.
	for _, c := range []struct{ j, codigo string }{
		{`{"nombre":"x","ambito":"global","motor":"postgres","parametros":{"servidor":"h","opciones":{"password":"x"}},"categoriaId":"` + cat + `"}`, connectors.CodigoParametroProhibido},
		{`{"nombre":"x","ambito":"global","motor":"postgres","parametros":{"servidor":"h","opciones":{"sslmode":"inventado"}},"categoriaId":"` + cat + `"}`, connectors.CodigoOpcionNoAdmitida},
		{`{"nombre":"x","ambito":"global","motor":"postgres","parametros":{"servidor":"h;PWD=x"},"categoriaId":"` + cat + `"}`, connections.CodigoNoValida},
		{`{"nombre":"x","ambito":"global","motor":"otro","parametros":{"servidor":"h"},"categoriaId":"` + cat + `"}`, connectors.CodigoMotorDesconocido},
	} {
		_, err := p.s.Guardar(decodificarDTO[ConexionDTO](t, c.j))
		if codigoDe(err) != c.codigo {
			t.Errorf("%s: código %q, esperado %q", c.j, codigoDe(err), c.codigo)
		}
		if v, ok := errors.AsType[*validation.Error](err); !ok || v.Parametros["campo"] != "parametros" || strings.Contains(err.Error(), "PWD") {
			t.Errorf("%s: campo o contenido inesperado: %v", c.j, err)
		}
	}
	var x ConexionDTO
	if err := json.Unmarshal([]byte(`{"nombre":"x","secreto":"y"}`), &x); err == nil {
		t.Error("aceptó un campo desconocido")
	}
	if _, err := p.s.Probar("no-existe"); codigoDe(err) != connections.CodigoNoEncontrada {
		t.Errorf("probar inexistente: %v", err)
	}
}

func TestConexionesComprobacionAutomatica(t *testing.T) { // RF-CRED-06, RF-CONEX-03
	p := nuevaPruebaConexiones(t)
	cats := p.s.Categorias()
	g, err := p.s.Guardar(decodificarDTO[ConexionDTO](t, `{"nombre":"P","ambito":"global","motor":"postgres",
		"parametros":{"servidor":"db.local","usuario":"u"},"categoriaId":"`+cats[3].ID+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	id := g.Conexion.ID
	elegible := ElegibleConexiones(p.d)
	// Producción sin aceptar: no elegible y sin aviso de credenciales.
	if err := elegible(scheduling.Solicitud{ConexionID: id, ProyectoID: "A", Origen: scheduling.OrigenProgramada}); err == nil {
		t.Fatal("producción sin aceptar elegible")
	}
	if _, err := p.s.Autorizar("A", id, []string{"diario"}, ""); err != nil {
		t.Fatal(err)
	}
	// Sin credenciales: no elegible, aviso sin diálogo.
	if err := elegible(scheduling.Solicitud{ConexionID: id, ProyectoID: "A", Origen: scheduling.OrigenProgramada}); err == nil {
		t.Fatal("sin credenciales elegible")
	}
	if len(p.em.eventos) != 1 || p.em.eventos[0] != EventoConexionAviso {
		t.Fatalf("eventos: %v", p.em.eventos)
	}
	if av, ok := p.em.cargas[0].(ConexionAvisoEventoDTO); !ok || av.Codigo != connections.CodigoSinCredenciales || av.ConexionID != id {
		t.Fatalf("aviso: %+v", p.em.cargas[0])
	}
	// La manual no depende de la autorización de producción.
	if err := elegible(scheduling.Solicitud{ConexionID: id, ProyectoID: "B", Origen: scheduling.OrigenManual}); err != nil {
		t.Fatalf("manual: %v", err)
	}
	if err := p.s.Credenciales(id, sembradoServicio, false); err != nil {
		t.Fatal(err)
	}
	if err := elegible(scheduling.Solicitud{ConexionID: id, ProyectoID: "A", Origen: scheduling.OrigenProgramada}); err != nil {
		t.Fatalf("con credenciales: %v", err)
	}
	// Ejecutor y registro: lectura real con el conector y evento de estado.
	cat, f := EjecutorConexiones(p.d)(t.Context(), id, "")
	if f != nil || cat.Version != "18.1" {
		t.Fatalf("ejecutor: %+v %v", cat, f)
	}
	RegistrarConexiones(p.d)(scheduling.LecturaCatalogo{ConexionID: id, Origen: scheduling.OrigenProgramada,
		Inicio: p.reloj.Ahora(), Fin: p.reloj.Ahora(), Resultado: scheduling.ResultadoFallo, ClaseFallo: connectors.ClaseTiempoDeEspera})
	ultimo := p.em.cargas[len(p.em.cargas)-1]
	if e, ok := ultimo.(ConexionEstadoEventoDTO); !ok || e.ClaseFallo != "tiempo-de-espera" || e.ConexionID != id {
		t.Fatalf("estado: %+v", ultimo)
	}
	if act, _ := p.s.Actividad(FiltroActividadDTO{ConexionID: id}); len(act) != 1 {
		t.Fatalf("actividad registrada: %d", len(act))
	}
}

// 013 T020: la interfaz necesita leer el estado de la autorización (UI-DEC-017,
// «Suspendidas: la conexión cambió») sin crearla ni cambiarla.
func TestConexionesLeerAutorizacion(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	cats := p.s.Categorias()
	g, err := p.s.Guardar(decodificarDTO[ConexionDTO](t, `{"nombre":"P","ambito":"global","motor":"postgres",
		"parametros":{"servidor":"db.local","usuario":"u"},"categoriaId":"`+cats[3].ID+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	id := g.Conexion.ID
	a, err := p.s.Autorizacion("A", id)
	if err != nil || a.Vigente || a.Motivo != "sin-autorizacion" || a.Horarios == nil || a.Proximas == nil {
		t.Fatalf("sin autorizar: %+v %v", a, err)
	}
	if _, err = p.s.Autorizacion("A", "no-existe"); codigoDe(err) != connections.CodigoNoEncontrada {
		t.Fatalf("conexión inexistente: %v", err)
	}
	if _, err = p.s.Autorizar("A", id, []string{"cada 1440 min"}, "Europe/Madrid"); err != nil {
		t.Fatal(err)
	}
	if a, _ = p.s.Autorizacion("A", id); !a.Vigente || a.Zona != "Europe/Madrid" || len(a.Horarios) != 1 {
		t.Fatalf("autorizada: %+v", a)
	}
	// Un cambio sensible (otro servidor) la invalida y la lectura lo muestra.
	cambio := g.Conexion
	cambio.Parametros.Servidor = "otro.local"
	if _, err = p.s.Guardar(cambio); err != nil {
		t.Fatal(err)
	}
	if a, _ = p.s.Autorizacion("A", id); a.Vigente || a.Motivo != "huella-cambiada" {
		t.Fatalf("tras el cambio: %+v", a)
	}
}
