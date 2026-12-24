package services

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/connections"
	"diagramas/internal/connectors"
	"diagramas/internal/scheduling"
)

// 013 T028 a T031: el planificador compuesto en la aplicación. Las lecturas
// de catálogo pasan por él (RF-CRED-01 a 05, RF-CONEX-05, RF-ACL-063).

// conexionDePrueba crea una conexión PostgreSQL contra el conector falso y
// da la contraseña indicada para la sesión.
func conexionDePrueba(t *testing.T, p *pruebaConexiones, secreto string) string {
	t.Helper()
	cats := p.s.Categorias()
	g, err := p.s.Guardar(ConexionDTO{Nombre: "Ventas", Ambito: "global", Motor: "postgres", CategoriaID: cats[0].ID,
		Parametros: ParametrosDTO{Servidor: "db.local", Base: "ventas", Usuario: "lector"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = p.s.Credenciales(g.Conexion.ID, secreto, false); err != nil {
		t.Fatal(err)
	}
	return g.Conexion.ID
}

func (c *conectorFalso) envios() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.recibido)
}

func leerProgramada(t *testing.T, p *pruebaConexiones, id string) error {
	t.Helper()
	_, err := LeerFuenteConexiones(p.d)(ConOrigenLectura(t.Context(), scheduling.OrigenProgramada), "A", id)
	return err
}

// CA-CRED-07: el siguiente intervalo no vuelve a enviar una contraseña
// rechazada, y cambiarla recupera las lecturas.
func TestContrasenaRechazadaNoSeReenvia(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	id := conexionDePrueba(t, p, "mala")
	if err := leerProgramada(t, p, id); codigoDe(err) != "CON-CREDENCIALES-RECHAZADAS" {
		t.Fatalf("primer intento: %v", err)
	}
	err := leerProgramada(t, p, id)
	if n := p.falso.envios(); n != 1 {
		t.Fatalf("la contraseña rechazada se envió %d veces", n)
	}
	if codigoDe(err) != "CON-CREDENCIALES-SUSPENDIDAS" {
		t.Fatalf("siguiente intervalo: %v", err)
	}
	if err = p.s.Credenciales(id, sembradoServicio, false); err != nil {
		t.Fatal(err)
	}
	if err = leerProgramada(t, p, id); err != nil {
		t.Fatalf("recuperación: %v", err)
	}
	if n := p.falso.envios(); n != 2 {
		t.Fatalf("envíos tras recuperar: %d", n)
	}
}

// Un rechazo en «Probar» también suspende; repetir «Probar» no la reenvía.
func TestProbarRechazadaSuspende(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	id := conexionDePrueba(t, p, "mala")
	if _, err := p.s.Probar(id); codigoDe(err) != "CON-CREDENCIALES-RECHAZADAS" {
		t.Fatalf("probar: %v", err)
	}
	if err := leerProgramada(t, p, id); codigoDe(err) != "CON-CREDENCIALES-SUSPENDIDAS" {
		t.Fatalf("programada tras probar: %v", err)
	}
	if _, err := p.s.Probar(id); codigoDe(err) != "CON-CREDENCIALES-SUSPENDIDAS" {
		t.Fatalf("probar de nuevo: %v", err)
	}
	if n := p.falso.envios(); n != 1 {
		t.Fatalf("envíos: %d", n)
	}
}

// conRed hace fallar la red del conector falso mientras caida es true.
type conRed struct {
	*conectorFalso
	caida bool
}

func (c *conRed) LeerCatalogo(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, f connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	cat, fallo := c.conectorFalso.LeerCatalogo(ctx, cx, s, f)
	if c.caida {
		return connectors.Catalogo{}, connectors.NuevoFallo(connectors.ClaseConectividad, "X")
	}
	return cat, fallo
}

func avanzarYProcesar(p *pruebaConexiones, d time.Duration) {
	p.reloj.Avanzar(d)
	ProcesarReintentos(p.d)
	p.d.Conexiones.planificador(p.d).Esperar()
}

// RF-CRED-01 a 03: un fallo de red se reintenta a 1, 5 y 15 minutos, queda en
// la actividad, emite conexion:estado y se detiene al cerrar.
func TestReintentosComposicion(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	red := &conRed{conectorFalso: p.falso, caida: true}
	p.d.Conexiones.Conectores = map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: red}
	p.d.Conexiones.Reloj = p.reloj
	id := conexionDePrueba(t, p, sembradoServicio)
	if err := leerProgramada(t, p, id); codigoDe(err) != "CON-CONECTIVIDAD" {
		t.Fatalf("lectura: %v", err)
	}
	avanzarYProcesar(p, 59*time.Second)
	if n := p.falso.envios(); n != 1 {
		t.Fatalf("antes de un minuto: %d", n)
	}
	avanzarYProcesar(p, time.Second)
	if n := p.falso.envios(); n != 2 {
		t.Fatalf("al minuto: %d", n)
	}
	red.caida = false
	avanzarYProcesar(p, 5*time.Minute)
	avanzarYProcesar(p, time.Hour)
	if n := p.falso.envios(); n != 3 {
		t.Fatalf("el éxito cancela los reintentos: %d", n)
	}
	act, err := p.s.Actividad(FiltroActividadDTO{ConexionID: id})
	if err != nil || len(act) != 3 || act[0].Origen != "reintento" || act[0].Resultado != "exito" {
		t.Fatalf("actividad: %+v %v", act, err)
	}
	var estados int
	p.em.mu.Lock()
	for _, n := range p.em.eventos {
		if n == EventoConexionEstado {
			estados++
		}
	}
	p.em.mu.Unlock()
	// Cada lectura avisa al empezar (en curso) y al terminar.
	if estados != 6 {
		t.Fatalf("conexion:estado: %d", estados)
	}
	red.caida = true
	_ = leerProgramada(t, p, id)
	CerrarLecturas(p.d)
	avanzarYProcesar(p, time.Hour)
	if n := p.falso.envios(); n != 4 {
		t.Fatalf("tras cerrar no hay reintentos: %d", n)
	}
}

// La política de la conexión se guarda, se conserva al editar y se aplica.
func TestReintentosDeLaConexion(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	red := &conRed{conectorFalso: p.falso, caida: true}
	p.d.Conexiones.Conectores = map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: red}
	p.d.Conexiones.Reloj = p.reloj
	id := conexionDePrueba(t, p, sembradoServicio)
	c := p.s.Listar("", "")[0]
	if c.Reintentos == nil || !c.Reintentos.Activos || len(c.Reintentos.EsperasMin) != 3 {
		t.Fatalf("por defecto: %+v", c.Reintentos)
	}
	c.Reintentos = &ReintentosDTO{Activos: false}
	if _, err := p.s.Guardar(c); err != nil {
		t.Fatal(err)
	}
	c.Reintentos = nil
	c.Nombre = "Ventas 2"
	if g, err := p.s.Guardar(c); err != nil || g.Conexion.Reintentos.Activos {
		t.Fatalf("ausente conserva: %+v %v", g, err)
	}
	_ = leerProgramada(t, p, id)
	avanzarYProcesar(p, time.Hour)
	if n := p.falso.envios(); n != 1 {
		t.Fatalf("desactivados: %d", n)
	}
	c.Reintentos = &ReintentosDTO{Activos: true, EsperasMin: []int{0}}
	if _, err := p.s.Guardar(c); codigoDe(err) != connections.CodigoNoValida {
		t.Fatalf("espera no válida: %v", err)
	}
}

// La suspensión sobrevive al cierre: la contraseña del llavero no se reenvía
// sola al reabrir.
func TestSuspensionSobreviveAlCierre(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	ruta := filepath.Join(t.TempDir(), "conexiones.db")
	abrir := func() *connections.Biblioteca {
		b, err := connections.Abrir(t.Context(), ruta, connections.Opciones{Reloj: p.reloj})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	b := abrir()
	p.d.Conexiones.Biblioteca = b
	id := conexionDePrueba(t, p, "mala")
	if err := p.s.Credenciales(id, "mala", true); err != nil {
		t.Fatal(err)
	}
	_ = leerProgramada(t, p, id)
	CerrarLecturas(p.d)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b2 := abrir()
	t.Cleanup(func() { _ = b2.Cerrar() })
	p.d.Conexiones = &DependenciasConexiones{Biblioteca: b2, Credenciales: connections.NuevasCredenciales(p.llaves),
		Conectores: map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: p.falso}}
	if err := leerProgramada(t, p, id); codigoDe(err) != CodigoCredencialesSuspendidas {
		t.Fatalf("tras reabrir: %v", err)
	}
	if n := p.falso.envios(); n != 1 {
		t.Fatalf("envíos: %d", n)
	}
}

// Sin nada configurado no se lee nada.
func TestSinConfiguracionNoSeLeeNada(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	p.d.Conexiones.Reloj = p.reloj
	avanzarYProcesar(p, 24*time.Hour)
	CerrarLecturas(p.d)
	CerrarLecturas(&Dependencias{})
	ProcesarReintentos(&Dependencias{})
	if n := p.falso.envios(); n != 0 || len(p.em.eventos) != 0 {
		t.Fatalf("lecturas %d, eventos %v", n, p.em.eventos)
	}
}

// Un fallo consume el turno ordinario: el Programador no vuelve a proponer la
// lectura en el siguiente ciclo (30 s), que reenviaría la contraseña.
func TestFalloConsumeElTurnoOrdinario(t *testing.T) {
	x := nuevoInversa(t)
	x.importar(t)
	pr := x.dep.programador()
	if err := pr.Registrar(scheduling.Programacion{ProyectoID: "p1", ConexionID: "c1", AlAbrir: true}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	disparos := pr.ProyectoAbierto("p1")
	if len(disparos) != 1 {
		t.Fatalf("al abrir: %+v", disparos)
	}
	x.catalog = "no-existe.json"
	if _, err := x.dep.Comprobar(t.Context(), "p1", "c1", disparos[0].Origen); err == nil {
		t.Fatal("se esperaba un fallo")
	}
	if d := pr.Tick(); len(d) != 0 {
		t.Fatalf("se vuelve a proponer: %+v", d)
	}
}

// RF-CRED-02: la confirmación expresa reutiliza las credenciales rechazadas
// una vez; si vuelven a rechazarse, quedan suspendidas.
func TestProbarReutilizandoConfirmado(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	id := conexionDePrueba(t, p, "mala")
	_ = leerProgramada(t, p, id)
	if _, err := p.s.ProbarReutilizando(id); codigoDe(err) != "CON-CREDENCIALES-RECHAZADAS" {
		t.Fatalf("confirmada: %v", err)
	}
	if err := leerProgramada(t, p, id); codigoDe(err) != CodigoCredencialesSuspendidas {
		t.Fatalf("vuelve a suspender: %v", err)
	}
	if n := p.falso.envios(); n != 2 {
		t.Fatalf("envíos: %d", n)
	}
}

// RF-CRED-06: un reintento en espera sin credenciales no repite el aviso.
func TestAvisoSinCredencialesNoSeRepite(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	p.d.Conexiones.Reloj = p.reloj
	red := &conRed{conectorFalso: p.falso, caida: true}
	p.d.Conexiones.Conectores = map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: red}
	id := conexionDePrueba(t, p, sembradoServicio)
	_ = leerProgramada(t, p, id)
	p.s.Olvidar(id)
	for range 20 {
		avanzarYProcesar(p, 5*time.Second+3*time.Second)
	}
	var avisos int
	p.em.mu.Lock()
	for _, n := range p.em.eventos {
		if n == EventoConexionAviso {
			avisos++
		}
	}
	p.em.mu.Unlock()
	if avisos != 1 || p.falso.envios() != 1 {
		t.Fatalf("avisos %d, envíos %d", avisos, p.falso.envios())
	}
}
