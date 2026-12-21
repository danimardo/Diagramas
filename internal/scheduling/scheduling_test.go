package scheduling_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/connectors"
	"diagramas/internal/scheduling"
)

// 013 T008 (RF-CRED-01 a RF-CRED-05, RF-CONEX-05, RF-ACL-063): planificador
// con reloj simulado y un ejecutor controlado por la prueba.

type llamada struct {
	conexion, clave string
	ctx             context.Context //nolint:containedctx // la prueba comprueba la cancelación
	responder       chan respuesta
}

type respuesta struct {
	cat   connectors.Catalogo
	fallo *connectors.Fallo
}

type banco struct {
	t        *testing.T
	reloj    *clock.Fijo
	llamadas chan llamada
	mu       sync.Mutex
	vetados  map[string]bool // proyectos no elegibles
	registro []scheduling.LecturaCatalogo
	politica map[string]scheduling.PoliticaReintentos
	p        *scheduling.Planificador
}

func nuevoBanco(t *testing.T) *banco {
	t.Helper()
	b := &banco{
		t:        t,
		reloj:    clock.NuevoFijo(instante("09:00:00")),
		llamadas: make(chan llamada, 16),
		vetados:  map[string]bool{},
		politica: map[string]scheduling.PoliticaReintentos{},
	}
	b.p = scheduling.Nuevo(scheduling.Opciones{
		Reloj: b.reloj,
		Ejecutar: func(ctx context.Context, conexion, clave string) (connectors.Catalogo, *connectors.Fallo) {
			l := llamada{conexion: conexion, clave: clave, ctx: ctx, responder: make(chan respuesta, 1)}
			b.llamadas <- l
			select {
			case r := <-l.responder:
				return r.cat, r.fallo
			case <-ctx.Done():
				return connectors.Catalogo{}, connectors.FalloDeContexto(ctx.Err())
			}
		},
		Elegible: func(s scheduling.Solicitud) error {
			b.mu.Lock()
			defer b.mu.Unlock()
			if b.vetados[s.ProyectoID] {
				return errors.New("pausa")
			}
			return nil
		},
		Politica: func(conexion string) scheduling.PoliticaReintentos {
			b.mu.Lock()
			defer b.mu.Unlock()
			if p, ok := b.politica[conexion]; ok {
				return p
			}
			return scheduling.PoliticaPorDefecto()
		},
		Registrar: func(l scheduling.LecturaCatalogo) {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.registro = append(b.registro, l)
		},
	})
	t.Cleanup(b.p.Cerrar)
	return b
}

func (b *banco) vetar(proyecto string, v bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.vetados[proyecto] = v
}

func (b *banco) llamada() llamada {
	b.t.Helper()
	select {
	case l := <-b.llamadas:
		return l
	case <-time.After(5 * time.Second):
		b.t.Fatal("no hubo lectura")
		return llamada{}
	}
}

func (b *banco) sinLlamadas() {
	b.t.Helper()
	select {
	case l := <-b.llamadas:
		b.t.Fatalf("lectura inesperada: %s", l.conexion)
	case <-time.After(50 * time.Millisecond):
	}
}

func (b *banco) a(hora string) {
	b.t.Helper()
	objetivo := instante(hora)
	b.reloj.Avanzar(objetivo.Sub(b.reloj.Ahora()))
	b.p.Procesar()
}

func (b *banco) resultado(e *scheduling.Espera) scheduling.Resultado {
	b.t.Helper()
	select {
	case r := <-e.Resultado():
		return r
	case <-time.After(5 * time.Second):
		b.t.Fatal("sin resultado")
		return scheduling.Resultado{}
	}
}

var (
	red         = connectors.NuevoFallo(connectors.ClaseConectividad, "X")
	rechazo     = connectors.NuevoFallo(connectors.ClaseCredencialesRechazadas, "28P01")
	permisos    = connectors.NuevoFallo(connectors.ClasePermisos, "42501")
	exito       = respuesta{cat: connectors.Catalogo{Motor: connectors.MotorPostgres, Version: "18"}}
	fallaRed    = respuesta{fallo: red}
	fallaClave  = respuesta{fallo: rechazo}
	fallaPermis = respuesta{fallo: permisos}
)

func instante(hora string) time.Time {
	t, err := time.Parse(time.RFC3339, "2026-12-21T"+hora+"Z")
	if err != nil {
		panic(err)
	}
	return t
}

func sol(conexion, proyecto string, origen scheduling.Origen) scheduling.Solicitud {
	return scheduling.Solicitud{ConexionID: conexion, ProyectoID: proyecto, Origen: origen, Clave: "destino-1"}
}

// fallarYEsperar ejecuta una lectura que falla con r y espera su resultado.
func (b *banco) leer(s scheduling.Solicitud, r respuesta) scheduling.Resultado {
	b.t.Helper()
	e := b.p.Solicitar(s)
	b.llamada().responder <- r
	return b.resultado(e)
}

func (b *banco) reintento(r respuesta) {
	b.t.Helper()
	l := b.llamada()
	l.responder <- r
	b.p.Esperar()
}

func TestUnaConsultaPorConexion(t *testing.T) {
	b := nuevoBanco(t)
	e1 := b.p.Solicitar(sol("c1", "A", scheduling.OrigenProgramada))
	l1 := b.llamada()
	// Compatible: comparte la lectura en curso.
	e2 := b.p.Solicitar(sol("c1", "B", scheduling.OrigenManual))
	// Incompatible: espera a que termine la primera.
	inc := sol("c1", "C", scheduling.OrigenManual)
	inc.Clave = "otro-filtro"
	e3 := b.p.Solicitar(inc)
	// Otra conexión sigue sin esperar.
	e4 := b.p.Solicitar(sol("c2", "A", scheduling.OrigenProgramada))
	l4 := b.llamada()
	if l4.conexion != "c2" {
		t.Fatalf("se esperaba c2, hubo %s", l4.conexion)
	}
	b.sinLlamadas()
	l1.responder <- exito
	r1, r2 := b.resultado(e1), b.resultado(e2)
	if r1.Estado != scheduling.Entregado || r2.Estado != scheduling.Entregado || !r2.Compartida {
		t.Fatalf("resultados: %+v %+v", r1, r2)
	}
	l3 := b.llamada()
	if l3.clave != "otro-filtro" {
		t.Fatalf("clave: %s", l3.clave)
	}
	l3.responder <- exito
	l4.responder <- exito
	b.resultado(e3)
	b.resultado(e4)
	b.p.Esperar()
	if len(b.registro) != 3 {
		t.Fatalf("una entrada por lectura: %+v", b.registro)
	}
}

func TestReintentosUnoCincoQuince(t *testing.T) { // CA-CRED-08
	b := nuevoBanco(t)
	r := b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
	if r.Fallo == nil || r.Fallo.Clase != connectors.ClaseConectividad {
		t.Fatalf("resultado: %+v", r)
	}
	b.a("09:00:59")
	b.sinLlamadas()
	b.a("09:01:00")
	b.reintento(fallaRed)
	b.a("09:05:59")
	b.sinLlamadas()
	b.a("09:06:00")
	b.reintento(fallaRed)
	b.a("09:20:59")
	b.sinLlamadas()
	b.a("09:21:00")
	b.reintento(fallaRed)
	c := b.p.Ciclo("c1")
	if !c.Agotado || !c.Proximo.IsZero() || c.Intentos != 3 {
		t.Fatalf("ciclo: %+v", c)
	}
	b.a("11:00:00")
	b.sinLlamadas()
}

func TestExitoCancelaReintentos(t *testing.T) { // CA-CRED-08, segunda parte
	b := nuevoBanco(t)
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
	b.a("09:01:00")
	b.reintento(fallaRed)
	b.a("09:06:00")
	b.reintento(exito)
	if c := b.p.Ciclo("c1"); c.Activo() {
		t.Fatalf("ciclo tras el éxito: %+v", c)
	}
	b.a("09:21:00")
	b.sinLlamadas()
	var recuperaciones int
	for _, l := range b.registro {
		if l.Recuperacion {
			recuperaciones++
		}
	}
	if recuperaciones != 1 {
		t.Fatalf("recuperación registrada %d veces", recuperaciones)
	}
}

func TestEsperasConfigurablesYDesactivadas(t *testing.T) { // CA-CRED-09
	b := nuevoBanco(t)
	b.politica["sin"] = scheduling.PoliticaReintentos{}
	b.politica["propia"] = scheduling.PoliticaReintentos{Activos: true, Esperas: []time.Duration{2 * time.Minute, 6 * time.Minute}}
	b.leer(sol("sin", "A", scheduling.OrigenProgramada), fallaRed)
	b.leer(sol("propia", "A", scheduling.OrigenProgramada), fallaRed)
	b.a("09:01:59")
	b.sinLlamadas()
	b.a("09:02:00")
	if l := b.llamada(); l.conexion != "propia" {
		t.Fatalf("reintento de %s", l.conexion)
	} else {
		l.responder <- fallaRed
		b.p.Esperar()
	}
	b.a("09:07:59")
	b.sinLlamadas()
	b.a("09:08:00")
	b.reintento(fallaRed)
	b.a("10:00:00")
	b.sinLlamadas()
}

func TestOrdinariaSustituyeAlReintento(t *testing.T) { // CA-CRED-10
	for _, final := range []respuesta{fallaRed, exito} {
		b := nuevoBanco(t)
		b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
		b.a("09:01:00")
		b.reintento(fallaRed)
		b.a("09:06:00")
		b.reintento(fallaRed)
		b.a("09:15:00")
		b.leer(sol("c1", "A", scheduling.OrigenProgramada), final)
		c := b.p.Ciclo("c1")
		if final.fallo != nil && (!c.Agotado || c.Intentos != 3) {
			t.Fatalf("la ordinaria debe agotar el ciclo: %+v", c)
		}
		if final.fallo == nil && c.Activo() {
			t.Fatalf("la ordinaria con éxito cancela el ciclo: %+v", c)
		}
		b.a("09:21:00")
		b.sinLlamadas()
	}
}

func TestOrdinariaDuranteReintentoActivo(t *testing.T) { // CA-CRED-11
	b := nuevoBanco(t)
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
	b.a("09:01:00")
	l := b.llamada() // reintento en curso
	e := b.p.Solicitar(sol("c1", "A", scheduling.OrigenProgramada))
	b.sinLlamadas()
	l.responder <- fallaRed
	if r := b.resultado(e); !r.Compartida {
		t.Fatalf("la ordinaria debe compartir el reintento: %+v", r)
	}
	b.p.Esperar()
	if c := b.p.Ciclo("c1"); c.Intentos != 1 || !c.Proximo.Equal(instante("09:06:00")) {
		t.Fatalf("contado una sola vez y sin desplazar: %+v", c)
	}
	if len(b.registro) != 2 {
		t.Fatalf("un único resultado registrado por lectura: %d", len(b.registro))
	}
}

func TestManualDuranteUnFallo(t *testing.T) { // CA-CRED-12
	b := nuevoBanco(t)
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
	b.a("09:01:00")
	b.reintento(fallaRed)
	b.a("09:03:00")
	b.leer(sol("c1", "A", scheduling.OrigenManual), fallaRed)
	c := b.p.Ciclo("c1")
	if c.Intentos != 1 || !c.Proximo.Equal(instante("09:06:00")) {
		t.Fatalf("la manual fallida no consume ni reinicia: %+v", c)
	}
	b.a("09:04:00")
	b.leer(sol("c1", "A", scheduling.OrigenManual), exito)
	if c := b.p.Ciclo("c1"); c.Activo() {
		t.Fatalf("la manual con éxito cancela: %+v", c)
	}
	b.a("09:06:00")
	b.sinLlamadas()
}

func TestManualDuranteReintentoActivoYRechazo(t *testing.T) { // CA-CRED-13
	b := nuevoBanco(t)
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
	b.a("09:01:00")
	l := b.llamada()
	e := b.p.Solicitar(sol("c1", "A", scheduling.OrigenManual))
	b.sinLlamadas()
	l.responder <- fallaClave
	if r := b.resultado(e); !r.Compartida || r.Fallo.Clase != connectors.ClaseCredencialesRechazadas {
		t.Fatalf("manual: %+v", r)
	}
	b.p.Esperar()
	if c := b.p.Ciclo("c1"); !c.Suspendido || !c.Proximo.IsZero() {
		t.Fatalf("suspensión: %+v", c)
	}
	// Los turnos posteriores no reenvían las credenciales rechazadas.
	b.a("09:15:00")
	r := b.resultado(b.p.Solicitar(sol("c1", "A", scheduling.OrigenProgramada)))
	if r.Estado != scheduling.Omitida || r.Motivo != scheduling.MotivoSuspendida {
		t.Fatalf("programada tras rechazo: %+v", r)
	}
	r = b.resultado(b.p.Solicitar(sol("c1", "A", scheduling.OrigenManual)))
	if r.Estado != scheduling.Omitida {
		t.Fatalf("manual sin confirmar: %+v", r)
	}
	b.sinLlamadas()
	// Recuperación: confirmar expresamente o cambiar credenciales.
	confirmada := sol("c1", "A", scheduling.OrigenManual)
	confirmada.ConfirmaReutilizar = true
	b.leer(confirmada, fallaClave)
	b.p.CredencialesCambiadas("c1")
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaPermis)
	if c := b.p.Ciclo("c1"); c.Suspendido || c.Clase != connectors.ClasePermisos || !c.Proximo.IsZero() {
		t.Fatalf("permisos no se reintentan: %+v", c)
	}
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), exito)
}

func TestAgrupacionSinAmpliarAcceso(t *testing.T) { // CA-CONEX-10
	b := nuevoBanco(t)
	ea := b.p.Solicitar(sol("g", "A", scheduling.OrigenProgramada))
	l := b.llamada()
	eb := b.p.Solicitar(sol("g", "B", scheduling.OrigenProgramada))
	b.vetar("B", true) // B entra en pausa durante la lectura
	l.responder <- exito
	ra, rb := b.resultado(ea), b.resultado(eb)
	if ra.Estado != scheduling.Entregado || rb.Estado != scheduling.Descartado {
		t.Fatalf("A %+v, B %+v", ra, rb)
	}
	if rb.Catalogo.Version != "" {
		t.Fatal("un proyecto no elegible no recibe metadatos")
	}
	b.p.Esperar()
	if len(b.registro) != 1 || !slices.Equal(b.registro[0].Proyectos, []string{"A", "B"}) {
		t.Fatalf("una sola lectura: %+v", b.registro)
	}
	// Un proyecto en pausa no puede ni solicitar.
	if r := b.resultado(b.p.Solicitar(sol("g", "B", scheduling.OrigenProgramada))); r.Estado != scheduling.Omitida {
		t.Fatalf("B en pausa: %+v", r)
	}
	b.sinLlamadas()
}

func TestFalloDeLecturaCompartida(t *testing.T) { // CA-ACL-063
	b := nuevoBanco(t)
	ea := b.p.Solicitar(sol("g", "A", scheduling.OrigenProgramada))
	l := b.llamada()
	eb := b.p.Solicitar(sol("g", "B", scheduling.OrigenProgramada))
	l.responder <- fallaRed
	b.resultado(ea)
	b.resultado(eb)
	b.p.Esperar()
	b.vetar("B", true)
	b.a("09:01:00")
	b.reintento(exito)
	b.a("09:30:00")
	b.sinLlamadas()
	ultima := b.registro[len(b.registro)-1]
	if !slices.Equal(ultima.Proyectos, []string{"A"}) || ultima.Origen != scheduling.OrigenReintento {
		t.Fatalf("un solo reintento y solo para A: %+v", ultima)
	}
	entregas := b.p.Entregas("A")
	if len(entregas) == 0 || entregas[len(entregas)-1].Estado != scheduling.Entregado {
		t.Fatalf("A recibe el resultado del reintento: %+v", entregas)
	}
	if e := b.p.Entregas("B"); len(e) != 1 {
		t.Fatalf("B no recibe el reintento: %+v", e)
	}
}

func TestPausaAntesDelReintento(t *testing.T) { // CA-CONEX-07, CA-CRED-06
	b := nuevoBanco(t)
	b.leer(sol("c1", "A", scheduling.OrigenProgramada), fallaRed)
	b.vetar("A", true)
	b.a("09:01:00")
	b.sinLlamadas()
	b.vetar("A", false)
	b.a("09:02:00")
	b.reintento(exito)
}

func TestElegibilidadAntesDeCadaIntento(t *testing.T) {
	b := nuevoBanco(t)
	b.vetar("A", true)
	r := b.resultado(b.p.Solicitar(sol("c1", "A", scheduling.OrigenAlAbrir)))
	if r.Estado != scheduling.Omitida || r.Motivo != scheduling.MotivoNoElegible {
		t.Fatalf("%+v", r)
	}
	b.sinLlamadas()
}

func TestCerrarCancelaYDescarta(t *testing.T) { // CA-CRED-04, RF-CRED-01
	b := nuevoBanco(t)
	b.leer(sol("c2", "A", scheduling.OrigenProgramada), fallaRed)
	e := b.p.Solicitar(sol("c1", "A", scheduling.OrigenProgramada))
	l := b.llamada()
	b.p.Cerrar()
	if l.ctx.Err() == nil {
		t.Fatal("la lectura en curso no se canceló")
	}
	r := b.resultado(e)
	if r.Estado != scheduling.Descartado || r.Catalogo.Version != "" {
		t.Fatalf("un resultado parcial no se entrega: %+v", r)
	}
	b.a("09:30:00")
	b.sinLlamadas()
	if r := b.resultado(b.p.Solicitar(sol("c1", "A", scheduling.OrigenManual))); r.Estado != scheduling.Omitida {
		t.Fatalf("tras cerrar: %+v", r)
	}
}
