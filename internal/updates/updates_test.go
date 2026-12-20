package updates

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Las pruebas usan testing/synctest: el reloj es simulado y los plazos de 30 s,
// 60 s, 10 min y 24 h transcurren al instante. La integración con un servidor
// local y el actualizador de Wails está en services/actualizador_test.go.

type fuenteFalsa struct {
	mu         sync.Mutex
	versiones  map[Canal]*Version
	errBuscar  map[Canal]error
	buscadas   []Canal
	descargas  int
	descargar  func(ctx context.Context, n int, progreso func(int64, int64)) error
	instaladas int
}

func (f *fuenteFalsa) Buscar(_ context.Context, c Canal) (*Version, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.buscadas = append(f.buscadas, c)
	if err := f.errBuscar[c]; err != nil {
		return nil, err
	}
	if v := f.versiones[c]; v != nil {
		cp := *v
		return &cp, nil
	}
	return nil, nil
}

func (f *fuenteFalsa) Descargar(ctx context.Context, _ Version, progreso func(int64, int64)) error {
	f.mu.Lock()
	f.descargas++
	n, d := f.descargas, f.descargar
	f.mu.Unlock()
	if d == nil {
		progreso(10, 10)
		return nil
	}
	return d(ctx, n, progreso)
}

func (f *fuenteFalsa) Instalar(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.instaladas++
	return nil
}

func (f *fuenteFalsa) contar() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.descargas, f.instaladas
}

func (f *fuenteFalsa) canales() []Canal {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Canal(nil), f.buscadas...)
}

func firmaOK() *Firma { return &Firma{Algoritmo: "ed25519", Valor: make([]byte, 64)} }

func version(n string) *Version {
	return &Version{Numero: n, Canal: CanalEstable, Tamano: 100 * 1024 * 1024, Firma: firmaOK()}
}

type registro struct {
	mu      sync.Mutex
	estados []Estado
}

func (r *registro) notificar(e Estado) {
	r.mu.Lock()
	r.estados = append(r.estados, e)
	r.mu.Unlock()
}

func (r *registro) progresos() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, e := range r.estados {
		if e.Estado == EstadoDescargando && e.Escrito > 0 {
			n++
		}
	}
	return n
}

func nuevo(f *fuenteFalsa, r *registro, ajustar func(*Opciones)) *Actualizador {
	op := Opciones{
		Version:      "1.0.0",
		Fuente:       f,
		EspacioLibre: func() (uint64, error) { return 1 << 40, nil },
	}
	if r != nil {
		op.Notificar = r.notificar
	}
	if ajustar != nil {
		ajustar(&op)
	}
	return Nuevo(op)
}

func bloquearHastaCancelar(ctx context.Context, _ int, _ func(int64, int64)) error {
	<-ctx.Done()
	return ctx.Err()
}

// CA-016-A: 30 s hasta el primer byte, dos intentos separados 60 s y fallo
// explicado; el contador se reinicia al pulsar «Buscar actualizaciones».
func TestPrimerByteYDosIntentos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}, descargar: bloquearHastaCancelar}
		a := nuevo(f, nil, nil)
		inicio := time.Now()
		err := a.Buscar(t.Context())
		if !EsCodigo(err, CodigoRed) {
			t.Fatalf("error %v", err)
		}
		if d := time.Since(inicio); d != 30*time.Second+60*time.Second+30*time.Second {
			t.Fatalf("duración %v", d)
		}
		e := a.Estado()
		if e.Estado != EstadoFallo || e.Error != CodigoRed || e.Intentos != 2 {
			t.Fatalf("estado %+v", e)
		}
		if n, _ := f.contar(); n != 2 {
			t.Fatalf("descargas %d", n)
		}
		// Una reevaluación automática no reintenta más allá de dos.
		a.Reevaluar(t.Context())
		if n, _ := f.contar(); n != 2 {
			t.Fatalf("tras reevaluar: %d", n)
		}
		// Recuperación: la red vuelve y el usuario busca de nuevo.
		f.mu.Lock()
		f.descargar = nil
		f.mu.Unlock()
		if err := a.Buscar(t.Context()); err != nil {
			t.Fatal(err)
		}
		if e := a.Estado(); e.Estado != EstadoLista || e.Intentos != 1 {
			t.Fatalf("recuperado %+v", e)
		}
	})
}

func TestSinDatosTreintaSegundos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
		f.descargar = func(ctx context.Context, n int, progreso func(int64, int64)) error {
			if n == 2 {
				progreso(10, 10)
				return nil
			}
			for i := range 5 {
				time.Sleep(20 * time.Second) // datos cada 20 s: no vence
				progreso(int64(i+1), 10)
			}
			<-ctx.Done() // y después se detiene
			return ctx.Err()
		}
		a := nuevo(f, nil, nil)
		inicio := time.Now()
		if err := a.Buscar(t.Context()); err != nil {
			t.Fatal(err)
		}
		// 100 s de datos + 30 s sin datos + 60 s de espera + segundo intento.
		if d := time.Since(inicio); d != 190*time.Second {
			t.Fatalf("duración %v", d)
		}
		if e := a.Estado(); e.Estado != EstadoLista {
			t.Fatalf("estado %+v", e)
		}
	})
}

func TestEspacioPaqueteMas50MB(t *testing.T) {
	for _, c := range []struct {
		libre uint64
		ok    bool
	}{{100*1024*1024 + MargenEspacio - 1, false}, {100*1024*1024 + MargenEspacio, true}} {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
		a := nuevo(f, nil, func(o *Opciones) { o.EspacioLibre = func() (uint64, error) { return c.libre, nil } })
		err := a.Buscar(t.Context())
		n, _ := f.contar()
		if c.ok != (err == nil) || (!c.ok && (!EsCodigo(err, CodigoEspacio) || n != 0)) {
			t.Fatalf("libre %d: %v, descargas %d", c.libre, err, n)
		}
	}
}

func TestFirmaErroneaRechazadaSinReintento(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
		f.descargar = func(context.Context, int, func(int64, int64)) error { return ErrFirma }
		a := nuevo(f, nil, nil)
		if err := a.Buscar(t.Context()); !EsCodigo(err, CodigoFirma) {
			t.Fatalf("error %v", err)
		}
		synctest.Wait()
		if n, _ := f.contar(); n != 1 {
			t.Fatalf("una firma inválida no se reintenta: %d", n)
		}
		e := a.Estado()
		if e.Estado != EstadoFallo || e.Error != CodigoFirma {
			t.Fatalf("estado %+v", e)
		}
		if err := a.Instalar(t.Context()); err == nil {
			t.Fatal("no hay paquete listo que instalar")
		}
	})
}

// T025 (R2-04): versión sin firma, solo con resumen, algoritmo inesperado o
// menor o igual que la instalada.
func TestVersionesNoAceptables(t *testing.T) {
	sinFirma := version("1.1.0")
	sinFirma.Firma = nil
	soloResumen := version("1.1.0")
	soloResumen.Firma = nil
	soloResumen.Resumen = true
	otroAlg := version("1.1.0")
	otroAlg.Firma = &Firma{Algoritmo: "ecdsa-p256", Valor: make([]byte, 64)}
	corta := version("1.1.0")
	corta.Firma = &Firma{Algoritmo: "ed25519", Valor: make([]byte, 10)}
	for nombre, v := range map[string]*Version{"sin firma": sinFirma, "solo resumen": soloResumen, "algoritmo": otroAlg, "firma corta": corta} {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: v}}
		a := nuevo(f, nil, nil)
		if err := a.Buscar(t.Context()); !EsCodigo(err, CodigoFirma) {
			t.Errorf("%s: %v", nombre, err)
		}
		if n, _ := f.contar(); n != 0 {
			t.Errorf("%s: no debe descargarse", nombre)
		}
	}
	for _, n := range []string{"1.0.0", "0.9.0", "1.0.0-beta"} {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version(n)}}
		a := nuevo(f, nil, nil)
		if err := a.Buscar(t.Context()); err != nil || a.Estado().Estado != EstadoAlDia {
			t.Errorf("%s: %v %+v", n, err, a.Estado())
		}
	}
	// Un canal estable no ofrece preliminares.
	pre := version("1.1.0-beta.1")
	f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: pre}}
	a := nuevo(f, nil, nil)
	if err := a.Buscar(t.Context()); err != nil || a.Estado().Estado != EstadoAlDia {
		t.Errorf("preliminar en estable: %v %+v", err, a.Estado())
	}
}

// RF-073: con trabajo activo la descarga y la instalación esperan y se
// reanudan solas al desaparecer los bloqueos.
func TestDiferimientoAnteTrabajoActivo(t *testing.T) {
	var mu sync.Mutex
	bloqueos := []Bloqueo{{Tipo: BloqueoProcesoCLI, Detalle: "4242"}}
	f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
	a := nuevo(f, nil, func(o *Opciones) {
		o.Bloqueos = func() []Bloqueo {
			mu.Lock()
			defer mu.Unlock()
			return append([]Bloqueo(nil), bloqueos...)
		}
	})
	if err := a.Buscar(t.Context()); !EsCodigo(err, CodigoBloqueada) {
		t.Fatalf("error %v", err)
	}
	if e := a.Estado(); e.Estado != EstadoDisponible || len(e.Bloqueos) != 1 {
		t.Fatalf("estado %+v", e)
	}
	if n, _ := f.contar(); n != 0 {
		t.Fatal("no se descarga con trabajo activo")
	}
	mu.Lock()
	bloqueos = nil
	mu.Unlock()
	a.Reevaluar(t.Context())
	if e := a.Estado(); e.Estado != EstadoLista {
		t.Fatalf("tras liberar %+v", e)
	}
	mu.Lock()
	bloqueos = []Bloqueo{{Tipo: BloqueoSinGuardar}}
	mu.Unlock()
	if err := a.Instalar(t.Context()); !EsCodigo(err, CodigoBloqueada) {
		t.Fatalf("instalar con bloqueos: %v", err)
	}
	if _, inst := f.contar(); inst != 0 {
		t.Fatal("nunca se sustituye con trabajo activo")
	}
	mu.Lock()
	bloqueos = nil
	mu.Unlock()
	a.Reevaluar(t.Context())
	if _, inst := f.contar(); inst != 1 {
		t.Fatal("la instalación pedida se reanuda sola")
	}
}

func TestProgresoComoMaximoCada250ms(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
		f.descargar = func(_ context.Context, _ int, progreso func(int64, int64)) error {
			for i := range 100 {
				time.Sleep(10 * time.Millisecond)
				progreso(int64(i+1), 100)
			}
			return nil
		}
		r := &registro{}
		a := nuevo(f, r, nil)
		if err := a.Buscar(t.Context()); err != nil {
			t.Fatal(err)
		}
		// 1 s de descarga: como mucho 4 avisos periódicos más el inicial y el final.
		if n := r.progresos(); n > 6 || n < 2 {
			t.Fatalf("avisos de progreso %d", n)
		}
	})
}

func TestCancelarDescarga(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
		empezada := make(chan struct{})
		f.descargar = func(ctx context.Context, _ int, progreso func(int64, int64)) error {
			progreso(1, 10)
			close(empezada)
			<-ctx.Done()
			return ctx.Err()
		}
		a := nuevo(f, nil, nil)
		hecho := make(chan error)
		go func() { hecho <- a.Buscar(context.Background()) }()
		<-empezada
		a.Cancelar()
		if err := <-hecho; err != nil {
			t.Fatalf("cancelar no es un fallo: %v", err)
		}
		if e := a.Estado(); e.Estado != EstadoDisponible {
			t.Fatalf("estado %+v", e)
		}
		if n, _ := f.contar(); n != 1 {
			t.Fatalf("cancelar no reintenta: %d", n)
		}
	})
}

// T030 (R2-15): comprobación al arrancar y cada 24 h, reintento a los 10 min
// tras un fallo y vuelta a estable ante 404 en el canal preliminar.
func TestPlanificador(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fuenteFalsa{errBuscar: map[Canal]error{CanalEstable: errors.New("sin red")}}
		a := nuevo(f, nil, nil)
		ctx, cancelar := context.WithCancel(t.Context())
		hecho := make(chan struct{})
		go func() { a.Ejecutar(ctx); close(hecho) }()
		synctest.Wait()
		if len(f.canales()) != 1 {
			t.Fatalf("al arrancar: %v", f.canales())
		}
		if e := a.Estado(); e.Estado != EstadoFallo || e.Error != CodigoRed {
			t.Fatalf("estado %+v", e)
		}
		time.Sleep(10*time.Minute - time.Second)
		synctest.Wait()
		if len(f.canales()) != 1 {
			t.Fatal("reintento antes de 10 min")
		}
		f.mu.Lock()
		f.errBuscar = nil
		f.mu.Unlock()
		time.Sleep(time.Second)
		synctest.Wait()
		if len(f.canales()) != 2 || a.Estado().Estado != EstadoAlDia {
			t.Fatalf("reintento a los 10 min: %v %+v", f.canales(), a.Estado())
		}
		time.Sleep(24*time.Hour - time.Second)
		synctest.Wait()
		if len(f.canales()) != 2 {
			t.Fatal("comprobación antes de 24 h")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if len(f.canales()) != 3 {
			t.Fatalf("cada 24 h: %v", f.canales())
		}
		cancelar()
		<-hecho
	})
}

func TestPreliminarVuelveAEstableAnte404(t *testing.T) {
	f := &fuenteFalsa{
		errBuscar: map[Canal]error{CanalPreliminar: ErrNoEncontrado},
		versiones: map[Canal]*Version{CanalEstable: version("1.1.0")},
	}
	a := nuevo(f, nil, func(o *Opciones) {
		o.Preferencias = func() Preferencias { return Preferencias{Canal: CanalPreliminar} }
	})
	if err := a.Buscar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(f.canales()) != 2 || f.canales()[0] != CanalPreliminar || f.canales()[1] != CanalEstable {
		t.Fatalf("canales %v", f.canales())
	}
	if e := a.Estado(); e.Version != "1.1.0" || e.Estado != EstadoLista {
		t.Fatalf("estado %+v", e)
	}
	// En preliminar sí se ofrecen versiones preliminares.
	f2 := &fuenteFalsa{versiones: map[Canal]*Version{CanalPreliminar: version("1.1.0-beta.1")}}
	a2 := nuevo(f2, nil, func(o *Opciones) {
		o.Preferencias = func() Preferencias { return Preferencias{Canal: CanalPreliminar} }
	})
	if err := a2.Buscar(t.Context()); err != nil || a2.Estado().Version != "1.1.0-beta.1" {
		t.Fatalf("preliminar: %v %+v", err, a2.Estado())
	}
}

func TestInstalacionAutomaticaOpcional(t *testing.T) {
	f := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
	a := nuevo(f, nil, nil)
	if err := a.Buscar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, inst := f.contar(); inst != 0 {
		t.Fatal("sin instalación automática se pregunta antes de instalar")
	}
	f2 := &fuenteFalsa{versiones: map[Canal]*Version{CanalEstable: version("1.1.0")}}
	a2 := nuevo(f2, nil, func(o *Opciones) {
		o.Preferencias = func() Preferencias { return Preferencias{Canal: CanalEstable, Automatica: true} }
	})
	if err := a2.Buscar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, inst := f2.contar(); inst != 1 {
		t.Fatal("con instalación automática se instala al quedar lista")
	}
}
