package scheduling_test

import (
	"slices"
	"testing"
	"time"

	"diagramas/internal/scheduling"
	"diagramas/internal/validation"
)

// 014 T010, T020 (RF-059a a RF-059d, RF-ACL-061, RF-ACL-062): programación
// con reloj simulado de pared y monótono, con cambios de hora y saltos.

// relojSim es un reloj de pared y monótono controlado por la prueba.
type relojSim struct {
	pared time.Time
	mono  time.Duration
}

func (r *relojSim) Pared() time.Time        { return r.pared }
func (r *relojSim) Monotono() time.Duration { return r.mono }
func (r *relojSim) Avanzar(d time.Duration) { r.pared, r.mono = r.pared.Add(d), r.mono+d }
func (r *relojSim) Saltar(d time.Duration)  { r.pared = r.pared.Add(d) } // suspensión o cambio manual de la hora
func nuevoSim(t time.Time) *relojSim        { return &relojSim{pared: t.UTC()} }
func utc(s string) time.Time                { t, _ := time.Parse("2006-01-02 15:04", s); return t }
func madrid(t *testing.T) *time.Location {
	t.Helper()
	l, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

type banco014 struct {
	t     *testing.T
	reloj *relojSim
	g     *scheduling.Programador
	zona  string
}

func nuevoProgramador(t *testing.T, inicio time.Time) *banco014 {
	t.Helper()
	b := &banco014{t: t, reloj: nuevoSim(inicio), zona: "Europe/Madrid"}
	b.g = scheduling.NuevoProgramador(scheduling.OpcionesProgramador{Reloj: b.reloj, ZonaEquipo: func() string { return b.zona }})
	return b
}

// tick avanza el reloj cada paso hasta alcanzar d y devuelve lo que dispara; cada disparo
// se da por ejecutado.
func (b *banco014) avanzar(d, paso time.Duration) []scheduling.Disparo {
	b.t.Helper()
	var r []scheduling.Disparo
	for t := time.Duration(0); t < d; t += paso {
		b.reloj.Avanzar(paso)
		for _, x := range b.g.Tick() {
			r = append(r, x)
			b.g.Ejecutada(x.ConexionID, x.ProyectoID)
		}
	}
	return r
}

func cada(conexion string, d time.Duration) scheduling.Programacion {
	return scheduling.Programacion{ConexionID: conexion, ProyectoID: "p1", Intervalo: d, Zona: "Europe/Madrid"}
}

func TestProgramacionValidaLosExtremosDelIntervalo(t *testing.T) {
	for _, ok := range []time.Duration{15 * time.Minute, time.Hour, 7 * 24 * time.Hour} {
		if err := cada("c", ok).Validar(); err != nil {
			t.Errorf("%v debe admitirse: %v", ok, err)
		}
	}
	for _, mal := range []time.Duration{14*time.Minute + 59*time.Second, time.Minute, 7*24*time.Hour + time.Second, -time.Hour} {
		err := cada("c", mal).Validar()
		if !validation.Es(err, scheduling.CodigoIntervaloNoValido) {
			t.Errorf("%v debe rechazarse con %s: %v", mal, scheduling.CodigoIntervaloNoValido, err)
		}
	}
	p := cada("c", time.Hour)
	p.Zona = "Mars/Olympus"
	if !validation.Es(p.Validar(), scheduling.CodigoZonaNoValida) {
		t.Error("una zona IANA desconocida debe rechazarse")
	}
	p = cada("c", time.Hour)
	p.Ventanas = []scheduling.Ventana{{Desde: "18:00", Hasta: "09:00"}}
	if !validation.Es(p.Validar(), scheduling.CodigoVentanaNoValida) {
		t.Error("una ventana invertida debe rechazarse")
	}
	p = cada("c", time.Hour)
	p.Citas = []scheduling.Cita{{Dia: time.Monday, Hora: "25:00"}}
	if !validation.Es(p.Validar(), scheduling.CodigoCitaNoValida) {
		t.Error("una cita con hora no válida debe rechazarse")
	}
	if !validation.Es(scheduling.Programacion{ConexionID: "c", ProyectoID: "p"}.Validar(), scheduling.CodigoSinCalendario) {
		t.Error("una programación sin intervalo, citas ni apertura no tiene calendario")
	}
}

func TestIntervaloRespetaHorarioYPausaPorConexion(t *testing.T) {
	loc := madrid(t)
	// Lunes 2026-12-21 08:50 en Madrid (07:50 UTC).
	b := nuevoProgramador(t, time.Date(2026, 12, 21, 8, 50, 0, 0, loc))
	laboral := cada("a", 15*time.Minute)
	laboral.Ventanas = []scheduling.Ventana{{Dias: []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}, Desde: "09:00", Hasta: "18:00"}}
	semanal := cada("b", 7*24*time.Hour)
	for _, p := range []scheduling.Programacion{laboral, semanal} {
		if err := b.g.Registrar(p, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	b.g.ProyectoAbierto("p1")

	// Fuera de horario no se lee nada; a las 09:00 llega la primera lectura (vencida a las 09:05).
	got := b.avanzar(10*time.Minute, time.Minute) // hasta 09:00
	if len(got) != 0 {
		t.Fatalf("lecturas fuera de horario: %+v", got)
	}
	got = b.avanzar(time.Hour, time.Minute) // hasta 10:00: 09:05, 09:20, 09:35 y 09:50
	if len(got) != 4 || slices.ContainsFunc(got, func(d scheduling.Disparo) bool { return d.ConexionID != "a" }) {
		t.Fatalf("lecturas de la mañana: %+v", got)
	}
	// Pausar la primera no detiene la segunda ni pierde su configuración.
	b.g.Pausar("a", "p1")
	antes := len(b.avanzar(2*time.Hour, time.Minute))
	if antes != 0 {
		t.Fatalf("una conexión en pausa no se comprueba: %d", antes)
	}
	b.g.Reanudar("a", "p1")
	got = b.avanzar(30*time.Minute, time.Minute)
	if len(got) == 0 || got[0].ConexionID != "a" {
		t.Fatalf("tras reanudar vuelve a comprobarse: %+v", got)
	}
	if st := b.g.Estado("b", "p1"); st.Pausada {
		t.Fatal("la pausa de una conexión no afecta a la otra")
	}
	// Fuera de horario (después de las 18:00) no se lee.
	b.reloj.Avanzar(10 * time.Hour)
	b.g.Tick()
	got = b.avanzar(2*time.Hour, time.Minute)
	if len(got) != 0 {
		t.Fatalf("lecturas de noche: %+v", got)
	}
}

func TestHoraRepetidaSeEjecutaUnaVez(t *testing.T) {
	loc := madrid(t)
	// 2026-10-25: a las 03:00 CEST el reloj vuelve a las 02:00 CET; la hora 02:30 se repite.
	b := nuevoProgramador(t, time.Date(2026, 10, 25, 1, 30, 0, 0, loc))
	p := scheduling.Programacion{ConexionID: "c", ProyectoID: "p1", Zona: "Europe/Madrid", Citas: []scheduling.Cita{{Dia: time.Sunday, Hora: "02:30"}}}
	if err := b.g.Registrar(p, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.g.ProyectoAbierto("p1")
	got := b.avanzar(3*time.Hour, time.Minute) // cruza las dos 02:30
	if len(got) != 1 {
		t.Fatalf("la cita repetida debe ejecutarse una vez: %d", len(got))
	}
}

func TestHoraInexistenteQuedaPendienteHastaLaPrimeraOportunidad(t *testing.T) {
	loc := madrid(t)
	// 2026-03-29: a las 02:00 CET el reloj salta a las 03:00 CEST; la 02:30 no existe.
	b := nuevoProgramador(t, time.Date(2026, 3, 29, 1, 30, 0, 0, loc))
	p := scheduling.Programacion{ConexionID: "c", ProyectoID: "p1", Zona: "Europe/Madrid", Citas: []scheduling.Cita{{Dia: time.Sunday, Hora: "02:30"}}}
	if err := b.g.Registrar(p, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.g.ProyectoAbierto("p1")
	got := b.avanzar(2*time.Hour, time.Minute)
	if len(got) != 1 {
		t.Fatalf("la hora inexistente se atiende una vez en la primera oportunidad: %d", len(got))
	}
	if h := got[0].Instante.In(loc); h.Hour() != 3 || h.Minute() > 1 {
		t.Fatalf("debía ejecutarse al reaparecer el reloj (03:00): %v", h)
	}

	// Con una ventana autorizada de 09:00 a 18:00 espera a su primera oportunidad permitida.
	b = nuevoProgramador(t, time.Date(2026, 3, 29, 1, 30, 0, 0, loc))
	p.Ventanas = []scheduling.Ventana{{Desde: "09:00", Hasta: "18:00"}}
	if err := b.g.Registrar(p, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.g.ProyectoAbierto("p1")
	got = b.avanzar(5*time.Hour, time.Minute) // hasta las 07:30
	if len(got) != 0 {
		t.Fatalf("fuera de la ventana no se lee: %+v", got)
	}
	got = b.avanzar(3*time.Hour, time.Minute)
	if len(got) != 1 || got[0].Instante.In(loc).Hour() != 9 {
		t.Fatalf("debía ejecutarse a las 09:00: %+v", got)
	}
}

func TestIntervalosSeMidenEnTiempoTranscurridoAlCruzarLaHoraRepetida(t *testing.T) {
	loc := madrid(t)
	b := nuevoProgramador(t, time.Date(2026, 10, 25, 1, 0, 0, 0, loc))
	if err := b.g.Registrar(cada("c", 15*time.Minute), time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.g.ProyectoAbierto("p1")
	got := b.avanzar(3*time.Hour, time.Minute)
	if len(got) != 12 {
		t.Fatalf("12 lecturas en 3 horas reales: %d", len(got))
	}
	for i := 1; i < len(got); i++ {
		if d := got[i].Instante.Sub(got[i-1].Instante); d != 15*time.Minute {
			t.Fatalf("lecturas separadas %v, no 15 minutos reales", d)
		}
	}
}

func TestSuspensionYSaltosDeRelojAgrupanLoVencido(t *testing.T) {
	loc := madrid(t)
	b := nuevoProgramador(t, time.Date(2026, 12, 21, 10, 0, 0, 0, loc))
	laboral := cada("c", 15*time.Minute)
	laboral.Ventanas = []scheduling.Ventana{{Desde: "09:00", Hasta: "18:00"}}
	if err := b.g.Registrar(laboral, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.g.ProyectoAbierto("p1")
	b.avanzar(30*time.Minute, time.Minute)

	// Suspensión de 3 intervalos dentro de la ventana: una sola lectura.
	b.reloj.Saltar(45 * time.Minute)
	got := b.avanzar(time.Minute, time.Minute)
	if len(got) != 1 {
		t.Fatalf("tres intervalos vencidos se agrupan en una lectura: %d", len(got))
	}
	// Suspensión hasta fuera de la ventana: nada hasta la siguiente ventana y entonces una sola.
	b.reloj.Saltar(8 * time.Hour) // 11:xx → ~19:xx
	if fuera := b.avanzar(time.Minute, time.Minute); len(fuera) != 0 {
		t.Fatalf("fuera de la ventana no se lee tras reanudar: %+v", fuera)
	}
	b.reloj.Saltar(13 * time.Hour) // ~08:xx del día siguiente
	got = b.avanzar(2*time.Hour, time.Minute)
	if len(got) < 1 || got[0].Instante.In(loc).Hour() != 9 {
		t.Fatalf("la primera lectura llega con la ventana: %+v", got)
	}
	// Un salto hacia atrás no provoca lecturas ficticias.
	b.reloj.Saltar(-3 * time.Hour)
	if got := b.avanzar(5*time.Minute, time.Minute); len(got) != 0 {
		t.Fatalf("un salto atrás no es una lectura vencida: %+v", got)
	}
}

func TestReaperturaAgrupaEscalonaYRespetaElHorario(t *testing.T) {
	loc := madrid(t)
	ultima := time.Date(2026, 12, 21, 9, 0, 0, 0, loc).UTC()
	b := nuevoProgramador(t, time.Date(2026, 12, 21, 10, 0, 0, 0, loc)) // cuatro intervalos de 15 min después
	for _, c := range []string{"a", "b", "c"} {
		p := cada(c, 15*time.Minute)
		p.AlAbrir = c == "a"
		p.Ventanas = []scheduling.Ventana{{Desde: "09:00", Hasta: "18:00"}}
		if err := b.g.Registrar(p, ultima); err != nil {
			t.Fatal(err)
		}
	}
	disp := b.g.ProyectoAbierto("p1")
	// «a» coincide la comprobación al abrir con la pendiente: una sola lectura.
	if len(disp) != 1 || disp[0].ConexionID != "a" || disp[0].Origen != scheduling.OrigenAlAbrir {
		t.Fatalf("al abrir: %+v", disp)
	}
	b.g.Ejecutada("a", "p1")
	// «b» y «c» están pendientes: una lectura cada una, escalonadas 30 s.
	var tiempos []time.Time
	var conex []string
	for range 80 {
		b.reloj.Avanzar(time.Second)
		for _, x := range b.g.Tick() {
			tiempos, conex = append(tiempos, b.reloj.Pared()), append(conex, x.ConexionID)
			b.g.Ejecutada(x.ConexionID, x.ProyectoID)
		}
	}
	if !slices.Equal(conex, []string{"b", "c"}) {
		t.Fatalf("pendientes de la reapertura: %v", conex)
	}
	if d := tiempos[1].Sub(tiempos[0]); d != 30*time.Second {
		t.Fatalf("escalonado de %v, esperado 30 s", d)
	}

	// Fuera de horario la recuperación espera a la siguiente ventana.
	b = nuevoProgramador(t, time.Date(2026, 12, 21, 20, 0, 0, 0, loc))
	p := cada("c", 15*time.Minute)
	p.Ventanas = []scheduling.Ventana{{Desde: "09:00", Hasta: "18:00"}}
	if err := b.g.Registrar(p, time.Date(2026, 12, 21, 17, 0, 0, 0, loc).UTC()); err != nil {
		t.Fatal(err)
	}
	if d := b.g.ProyectoAbierto("p1"); len(d) != 0 {
		t.Fatalf("la apertura fuera de horario no consulta: %+v", d)
	}
	b.reloj.Avanzar(13 * time.Hour) // 09:00 del día siguiente
	got := b.avanzar(time.Minute, time.Second)
	if len(got) != 1 {
		t.Fatalf("una sola lectura al comenzar la ventana: %d", len(got))
	}
}

func TestSoloConElProyectoAbierto(t *testing.T) {
	b := nuevoProgramador(t, utc("2026-12-21 10:00"))
	if err := b.g.Registrar(cada("c", 15*time.Minute), time.Time{}); err != nil {
		t.Fatal(err)
	}
	if got := b.avanzar(time.Hour, time.Minute); len(got) != 0 {
		t.Fatalf("sin proyecto abierto no se consulta: %+v", got)
	}
	for _, d := range b.g.ProyectoAbierto("p1") { // lo vencido durante el cierre
		b.g.Ejecutada(d.ConexionID, d.ProyectoID)
	}
	if got := b.avanzar(30*time.Minute, time.Minute); len(got) == 0 {
		t.Fatal("con el proyecto abierto se consulta")
	}
	b.g.ProyectoCerrado("p1")
	if got := b.avanzar(time.Hour, time.Minute); len(got) != 0 {
		t.Fatalf("al cerrar el proyecto se detiene la programación: %+v", got)
	}
}

func TestCambioDeZonaDelEquipoEnProduccionExigeAceptacion(t *testing.T) {
	b := nuevoProgramador(t, utc("2026-12-21 10:00"))
	p := cada("c", 15*time.Minute)
	p.Zona = "" // zona del equipo
	p.Produccion = true
	if err := b.g.Registrar(p, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.g.ProyectoAbierto("p1")
	if got := b.avanzar(time.Hour, time.Minute); len(got) != 0 {
		t.Fatalf("sin aceptar la zona del equipo no hay comprobaciones automáticas en producción: %+v", got)
	}
	b.g.AceptarZona("c", "p1")
	if got := b.avanzar(time.Hour, time.Minute); len(got) == 0 {
		t.Fatal("aceptada la zona, vuelve a comprobarse")
	}
	b.zona = "America/Mexico_City" // la persona viaja
	if got := b.avanzar(time.Hour, time.Minute); len(got) != 0 {
		t.Fatalf("un cambio de zona del equipo detiene las comprobaciones de producción: %+v", got)
	}
	if st := b.g.Estado("c", "p1"); !st.DetenidaPorZona {
		t.Fatalf("estado: %+v", st)
	}
	b.g.AceptarZona("c", "p1")
	if got := b.avanzar(time.Hour, time.Minute); len(got) == 0 {
		t.Fatal("tras aceptar las nuevas ventanas se reanuda")
	}
	// Una conexión con zona explícita conserva su horario de origen.
	pe := cada("e", 15*time.Minute)
	pe.Produccion = true
	if err := b.g.Registrar(pe, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.zona = "Asia/Tokyo"
	if st := b.g.Estado("e", "p1"); st.DetenidaPorZona {
		t.Fatal("una zona explícita no depende de la zona del equipo")
	}
}

func TestProximasEjecucionesEnHoraLocalConFechaYZona(t *testing.T) {
	loc := madrid(t)
	b := nuevoProgramador(t, time.Date(2026, 12, 21, 12, 0, 0, 0, loc))
	b.zona = "Europe/Madrid"
	p := cada("c", 15*time.Minute)
	p.Zona = "Asia/Tokyo"
	p.Ventanas = []scheduling.Ventana{{Desde: "09:00", Hasta: "18:00"}} // en Tokio
	if err := b.g.Registrar(p, time.Time{}); err != nil {
		t.Fatal(err)
	}
	prox, err := b.g.Proximas("c", "p1", 3)
	if err != nil || len(prox) != 3 {
		t.Fatalf("próximas: %+v %v", prox, err)
	}
	// 12:00 en Madrid son las 20:00 en Tokio: fuera de la ventana; la siguiente es a las 09:15 de Tokio
	// (01:15 en Madrid del día siguiente), después de 15 minutos desde la programación.
	if prox[0].Local != "2026-12-22 01:00" || prox[0].ZonaLocal != "Europe/Madrid" || prox[0].ZonaConexion != "Asia/Tokyo" {
		t.Fatalf("primera próxima ejecución: %+v", prox[0])
	}
	if d := prox[1].Instante.Sub(prox[0].Instante); d != 15*time.Minute {
		t.Fatalf("separación entre ejecuciones: %v", d)
	}
}
