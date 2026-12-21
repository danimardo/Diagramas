package updates

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	winplat "diagramas/internal/platform/windows"
	"diagramas/internal/validation"
)

// 016 T026 (R2-05, CA-016-A): copia del ejecutable anterior, señal de arranque
// correcto con plazo y restauración si el nuevo no arranca, conservando los
// datos del usuario.

type escenarioRecuperacion struct {
	datos, exe string
	ahora      time.Time
	r          *Recuperador
}

func nuevoEscenario(t *testing.T) *escenarioRecuperacion {
	t.Helper()
	dir := t.TempDir()
	e := &escenarioRecuperacion{datos: filepath.Join(dir, "datos"), exe: filepath.Join(dir, "app", "Diagramas.exe"), ahora: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)}
	for _, d := range []string{e.datos, filepath.Dir(e.exe)} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	e.escribir(t, e.exe, "EJECUTABLE 1.0.0")
	e.escribir(t, filepath.Join(e.datos, "borrador.dbml"), "Table t { id int }")
	e.r = &Recuperador{Dir: filepath.Join(e.datos, "actualizacion"), Ahora: func() time.Time { return e.ahora }}
	return e
}

func (e *escenarioRecuperacion) escribir(t *testing.T, ruta, texto string) {
	t.Helper()
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func leerTexto(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPrepararGuardaCopiaDelEjecutableAnterior(t *testing.T) {
	e := nuevoEscenario(t)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	p, ok, err := e.r.Pendiente()
	if err != nil || !ok || p.VersionAnterior != "1.0.0" || p.VersionNueva != "1.1.0" || p.Ejecutable != e.exe {
		t.Fatalf("%+v %v %v", p, ok, err)
	}
	if got := leerTexto(t, p.Respaldo); got != "EJECUTABLE 1.0.0" {
		t.Fatalf("copia: %q", got)
	}
	// Un ejecutable que no existe no deja nada pendiente.
	otro := nuevoEscenario(t)
	if err := otro.r.Preparar(filepath.Join(otro.datos, "no-existe.exe"), "1.0.0", "1.1.0"); err == nil {
		t.Fatal("sin ejecutable no hay copia posible")
	}
	if _, ok, _ := otro.r.Pendiente(); ok {
		t.Fatal("no debe quedar una actualización pendiente sin copia")
	}
}

func TestArranqueCorrectoDentroDelPlazoCierraLaActualizacion(t *testing.T) {
	e := nuevoEscenario(t)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	e.escribir(t, e.exe, "EJECUTABLE 1.1.0") // el instalador ya cambió el ejecutable
	e.ahora = e.ahora.Add(10 * time.Second)
	res, err := e.r.Evaluar("1.1.0")
	if err != nil || res != EnCurso {
		t.Fatalf("dentro del plazo: %v %v", res, err)
	}
	if err = e.r.Confirmar(); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := e.r.Pendiente(); ok {
		t.Fatal("confirmado el arranque no debe quedar nada pendiente")
	}
	if res, _ = e.r.Evaluar("1.1.0"); res != Nada {
		t.Fatalf("tras confirmar: %v", res)
	}
	if leerTexto(t, e.exe) != "EJECUTABLE 1.1.0" {
		t.Fatal("el ejecutable nuevo no debe tocarse")
	}
}

func TestSinSenalDeArranqueSeRestauraElAnteriorYSeConservanLosDatos(t *testing.T) {
	e := nuevoEscenario(t)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	e.escribir(t, e.exe, "EJECUTABLE 1.1.0 ROTO")
	e.ahora = e.ahora.Add(PlazoArranque + time.Second)
	res, err := e.r.Evaluar("1.1.0")
	if err != nil || res != Restaurado {
		t.Fatalf("vencido el plazo: %v %v", res, err)
	}
	if got := leerTexto(t, e.exe); got != "EJECUTABLE 1.0.0" {
		t.Fatalf("debía volver el anterior: %q", got)
	}
	if got := leerTexto(t, filepath.Join(e.datos, "borrador.dbml")); got != "Table t { id int }" {
		t.Fatalf("los datos deben conservarse: %q", got)
	}
	if _, ok, _ := e.r.Pendiente(); ok {
		t.Fatal("restaurado no debe seguir pendiente")
	}
	// El ejecutable fallido se conserva con otro nombre para diagnóstico.
	fallidos, _ := filepath.Glob(e.exe + ".fallido-*")
	if len(fallidos) != 1 || leerTexto(t, fallidos[0]) != "EJECUTABLE 1.1.0 ROTO" {
		t.Fatalf("fallidos: %v", fallidos)
	}
	// Evaluar de nuevo no repite la restauración.
	if res, _ = e.r.Evaluar("1.0.0"); res != Nada {
		t.Fatalf("segunda evaluación: %v", res)
	}
}

func TestCopiaAlteradaNoSeRestauraYElFalloSeInforma(t *testing.T) {
	e := nuevoEscenario(t)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	p, _, _ := e.r.Pendiente()
	e.escribir(t, p.Respaldo, "CORRUPTO")
	e.escribir(t, e.exe, "EJECUTABLE 1.1.0 ROTO")
	e.ahora = e.ahora.Add(PlazoArranque + time.Second)
	res, err := e.r.Evaluar("1.1.0")
	if err == nil || res != FalloRestauracion {
		t.Fatalf("la copia alterada no debe usarse: %v %v", res, err)
	}
	if leerTexto(t, e.exe) != "EJECUTABLE 1.1.0 ROTO" {
		t.Fatal("sin copia fiable no se toca el ejecutable")
	}
}

func TestEjecutandoLaVersionAnteriorSeDescartaLoPendiente(t *testing.T) {
	e := nuevoEscenario(t)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	// El instalador no llegó a cambiar el ejecutable: sigue la 1.0.0.
	res, err := e.r.Evaluar("1.0.0")
	if err != nil || res != Descartado {
		t.Fatalf("%v %v", res, err)
	}
	if _, ok, _ := e.r.Pendiente(); ok {
		t.Fatal("debe limpiarse")
	}
}

// T032 (R2-17): el intercambio del ejecutable es exclusivo; dos instancias
// no preparan una actualización a la vez ni pisan la copia ni lo pendiente.
func TestIntercambioExclusivoEntreInstancias(t *testing.T) {
	e := nuevoEscenario(t)
	e.r.Bloquear = winplat.BloquearExclusivo
	otra := &Recuperador{Dir: e.r.Dir, Ahora: e.r.Ahora, Bloquear: winplat.BloquearExclusivo}
	t.Cleanup(e.r.liberar)
	t.Cleanup(otra.liberar)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	err := otra.Preparar(e.exe, "1.0.0", "1.2.0")
	v, ok := errors.AsType[*validation.Error](err)
	if !ok || v.Codigo != CodigoIntercambio {
		t.Fatalf("la segunda instancia debía rechazarse con %s: %v", CodigoIntercambio, err)
	}
	if p, ok, _ := e.r.Pendiente(); !ok || p.VersionNueva != "1.1.0" {
		t.Fatalf("la segunda instancia no debe tocar lo pendiente: %+v", p)
	}
	// Al terminar la primera (confirmación o fallo del reinicio) se libera.
	if err = e.r.Confirmar(); err != nil {
		t.Fatal(err)
	}
	if err = otra.Preparar(e.exe, "1.0.0", "1.2.0"); err != nil {
		t.Fatalf("liberado el bloqueo debía poder preparar: %v", err)
	}
}

// Un bloqueo que dejó un proceso caído (archivo sin manejador abierto) no
// impide actualizar.
func TestBloqueoHuerfanoNoImpideActualizar(t *testing.T) {
	e := nuevoEscenario(t)
	e.r.Bloquear = winplat.BloquearExclusivo
	t.Cleanup(e.r.liberar)
	if err := os.MkdirAll(e.r.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	e.escribir(t, filepath.Join(e.r.Dir, archivoBloqueo), "")
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatalf("bloqueo huérfano: %v", err)
	}
}

// Si no se puede bloquear por otra causa, no se instala y no queda nada a medias.
func TestFalloAlBloquearNoDejaCopiaNiPendiente(t *testing.T) {
	e := nuevoEscenario(t)
	e.r.Bloquear = func(string) (io.Closer, error) { return nil, errors.New("disco de solo lectura") }
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err == nil {
		t.Fatal("debía fallar")
	}
	if _, ok, _ := e.r.Pendiente(); ok {
		t.Fatal("no debe quedar pendiente")
	}
	if _, err := os.Stat(filepath.Join(e.r.Dir, carpetaCopia)); err == nil {
		t.Fatal("no debe quedar copia")
	}
}

// 016 T026 (aviso al usuario): tras restaurar el ejecutable anterior queda un
// aviso que se lee una sola vez, también en un arranque posterior.
func TestRestauracionDejaUnAvisoQueSeLeeUnaVez(t *testing.T) {
	e := nuevoEscenario(t)
	if _, ok := e.r.TomarAviso(); ok {
		t.Fatal("sin restauración no hay aviso")
	}
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	e.escribir(t, e.exe, "EJECUTABLE 1.1.0 ROTO")
	e.ahora = e.ahora.Add(PlazoArranque + time.Second)
	if res, err := e.r.Evaluar("1.1.0"); err != nil || res != Restaurado {
		t.Fatalf("%v %v", res, err)
	}
	// Otro Recuperador sobre la misma carpeta (el arranque siguiente) lo ve.
	siguiente := &Recuperador{Dir: e.r.Dir, Ahora: e.r.Ahora}
	a, ok := siguiente.TomarAviso()
	if !ok || a.VersionFallida != "1.1.0" || a.VersionRestaurada != "1.0.0" || a.Fecha.IsZero() {
		t.Fatalf("aviso %+v %v", a, ok)
	}
	if _, ok = siguiente.TomarAviso(); ok {
		t.Fatal("el aviso solo se da una vez")
	}
	if _, ok = e.r.TomarAviso(); ok {
		t.Fatal("el aviso ya se tomó")
	}
}

func TestSinRestauracionNoHayAviso(t *testing.T) {
	// Arranque correcto, versión anterior (se descarta) y copia no fiable.
	e := nuevoEscenario(t)
	if err := e.r.Preparar(e.exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if res, _ := e.r.Evaluar("1.1.0"); res != EnCurso {
		t.Fatal(res)
	}
	if err := e.r.Confirmar(); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.r.TomarAviso(); ok {
		t.Fatal("un arranque confirmado no avisa")
	}
	e2 := nuevoEscenario(t)
	_ = e2.r.Preparar(e2.exe, "1.0.0", "1.1.0")
	if res, _ := e2.r.Evaluar("1.0.0"); res != Descartado {
		t.Fatal(res)
	}
	if _, ok := e2.r.TomarAviso(); ok {
		t.Fatal("descartar no avisa")
	}
	e3 := nuevoEscenario(t)
	_ = e3.r.Preparar(e3.exe, "1.0.0", "1.1.0")
	e3.escribir(t, filepath.Join(e3.r.Dir, carpetaCopia, "Diagramas.exe.bak"), "ALTERADA")
	e3.ahora = e3.ahora.Add(PlazoArranque + time.Second)
	if res, _ := e3.r.Evaluar("1.1.0"); res != FalloRestauracion {
		t.Fatal(res)
	}
	if _, ok := e3.r.TomarAviso(); ok {
		t.Fatal("si no se restauró no se avisa de que se restauró")
	}
}

// Un archivo de aviso ilegible, enorme o con versiones vacías se ignora y se
// borra: nunca bloquea el arranque.
func TestAvisoIlegibleSeIgnora(t *testing.T) {
	for nombre, contenido := range map[string]string{
		"no JSON":   "{ roto",
		"vacío":     `{"versionFallida":"","versionRestaurada":""}`,
		"enorme":    `{"versionFallida":"` + string(make([]byte, 8192)) + `"}`,
		"con texto": `{"versionFallida":"1.1.0\nINYECTADO","versionRestaurada":"1.0.0"}`,
	} {
		e := nuevoEscenario(t)
		e.escribir(t, filepath.Join(e.datos, "x"), "")
		if err := os.MkdirAll(e.r.Dir, 0o750); err != nil {
			t.Fatal(err)
		}
		e.escribir(t, filepath.Join(e.r.Dir, archivoAviso), contenido)
		if _, ok := e.r.TomarAviso(); ok {
			t.Errorf("%s: no debía devolver aviso", nombre)
		}
		if _, err := os.Stat(filepath.Join(e.r.Dir, archivoAviso)); err == nil {
			t.Errorf("%s: el archivo ilegible debía borrarse", nombre)
		}
	}
}
