package js

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/logging"
	"diagramas/internal/validation"
)

// variableSinNode permite saltar explícitamente estas pruebas en un equipo
// sin Node.js. Sin ella, la ausencia de Node es un fallo, no un salto.
const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

func nodeDePrueba(t *testing.T) string {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	ruta, err := Localizar(Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatalf("Node.js no está disponible (%v): define %s con la ruta de node, añádelo al PATH o define %s=1 para saltar estas pruebas", err, VariableNode, variableSinNode)
	}
	return ruta
}

type registroDePrueba struct {
	mu      sync.Mutex
	eventos []string
	campos  []logging.Campos
}

func (r *registroDePrueba) Registrar(codigo, _ string, campos logging.Campos) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.eventos = append(r.eventos, codigo)
	r.campos = append(r.campos, campos)
}

func (r *registroDePrueba) buscar(codigo string) (logging.Campos, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, c := range r.eventos {
		if c == codigo {
			return r.campos[i], true
		}
	}
	return nil, false
}

func nuevoDePrueba(t *testing.T, op Opciones) *Anfitrion {
	t.Helper()
	op.Node = nodeDePrueba(t)
	a := Nuevo(op)
	t.Cleanup(func() { _ = a.Cerrar() })
	for _, p := range []string{"pruebas", "hostil", "escena"} {
		codigo, err := os.ReadFile(filepath.Join("testdata", p+".js"))
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Registrar(p, string(codigo)); err != nil {
			t.Fatalf("Registrar(%s): %v", p, err)
		}
	}
	return a
}

func motivo(t *testing.T, err error, codigo string) string {
	t.Helper()
	var v *validation.Error
	if !errors.As(err, &v) || v.Codigo != codigo {
		t.Fatalf("error = %v; se esperaba %s", err, codigo)
	}
	return v.Parametros["motivo"]
}

func ejecutarEco(t *testing.T, a *Anfitrion) {
	t.Helper()
	got, err := a.Ejecutar(t.Context(), "pruebas", "eco", []byte(`{"n":1}`))
	if err != nil {
		t.Fatalf("eco tras recuperación: %v", err)
	}
	if string(got) != `{"recibido":{"n":1}}` {
		t.Fatalf("eco = %s", got)
	}
}

func TestEjecutarDevuelveJSON(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	got, err := a.Ejecutar(t.Context(), "pruebas", "eco", []byte(`{"a":1,"b":"ñ\u2028"}`))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Recibido struct {
			A int
			B string
		}
	}
	if errJ := json.Unmarshal(got, &v); errJ != nil || v.Recibido.A != 1 || v.Recibido.B != "ñ\u2028" {
		t.Fatalf("eco = %s (%v)", got, errJ)
	}
	got, err = a.Ejecutar(t.Context(), "pruebas", "esperar", []byte(`[1,2,3]`))
	if err != nil || string(got) != `[1,2,3]` {
		t.Fatalf("esperar = %s, %v", got, err)
	}
	got, err = a.Ejecutar(t.Context(), "pruebas", "indefinido", []byte(`null`))
	if err != nil || string(got) != `null` {
		t.Fatalf("indefinido = %s, %v", got, err)
	}
	if v := a.Version(); !strings.HasPrefix(v, "v") {
		t.Fatalf("Version() = %q", v)
	}
}

func TestErroresDelPaquete(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	casos := []struct {
		paquete, funcion, entrada, motivo string
	}{
		{"pruebas", "lanzar", `{}`, "excepcion"},
		{"pruebas", "rechazar", `{}`, "excepcion"},
		{"pruebas", "circular", `{}`, "excepcion"},
		{"pruebas", "noExiste", `{}`, "funcion-desconocida"},
		{"pruebas", "toString", `{}`, "funcion-desconocida"},
		{"ausente", "eco", `{}`, "paquete-desconocido"},
		{"pruebas", "eco", `{no es json`, "entrada-no-valida"},
		{"pruebas", "no válida", `{}`, "funcion-desconocida"},
	}
	for _, c := range casos {
		_, err := a.Ejecutar(t.Context(), c.paquete, c.funcion, []byte(c.entrada))
		if m := motivo(t, err, diagrams.CodigoMotorFallo); m != c.motivo {
			t.Errorf("%s.%s: motivo = %q; se esperaba %q", c.paquete, c.funcion, m, c.motivo)
		}
	}
	ejecutarEco(t, a)
}

func TestRegistrarRechazaNombres(t *testing.T) {
	a := Nuevo(Opciones{Node: "node"})
	for _, n := range []string{"", "Mayus", "con espacio", "../salir", strings.Repeat("a", 65)} {
		if err := a.Registrar(n, "globalThis.f = () => 1;"); err == nil {
			t.Errorf("Registrar(%q) aceptado", n)
		}
	}
}

func TestSinRedNiArchivosNiModulos(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	secreto := filepath.Join(t.TempDir(), "secreto.txt")
	if err := os.WriteFile(secreto, []byte("SECRETO-123"), 0o600); err != nil {
		t.Fatal(err)
	}
	entrada, _ := json.Marshal(map[string]string{"ruta": secreto})
	for _, f := range []string{"leerConRequire", "leerConProcess", "leerConImport", "leerEscapando", "leerDesdeTemporizador", "leerDesdeConsola", "leerConEval", "red", "socket", "webSocket"} {
		got, err := a.Ejecutar(t.Context(), "hostil", f, entrada)
		if bytes.Contains(got, []byte("SECRETO")) || (err != nil && strings.Contains(err.Error(), "SECRETO")) {
			t.Fatalf("%s leyó el archivo", f)
		}
		if m := motivo(t, err, diagrams.CodigoMotorFallo); m != "excepcion" {
			t.Errorf("%s: motivo = %q, salida %s", f, m, got)
		}
	}
	got, err := a.Ejecutar(t.Context(), "pruebas", "inventario", []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	var inv map[string]string
	if err := json.Unmarshal(got, &inv); err != nil {
		t.Fatal(err)
	}
	for n, tipo := range inv {
		if tipo != "undefined" {
			t.Errorf("el contexto expone %s (%s)", n, tipo)
		}
	}
}

// TestPermisosDelProceso comprueba la segunda barrera: aunque un código
// saliera del contexto vm, el proceso Node no puede leer ni escribir
// archivos, lanzar procesos ni crear hilos.
func TestPermisosDelProceso(t *testing.T) {
	node := nodeDePrueba(t)
	dir := t.TempDir()
	secreto := filepath.Join(dir, "secreto.txt")
	if err := os.WriteFile(secreto, []byte("SECRETO-123"), 0o600); err != nil {
		t.Fatal(err)
	}
	ruta, _ := json.Marshal(secreto)
	programa := `const r = (f) => { try { f(); return "permitido"; } catch (e) { return e.code ?? String(e); } };
const fs = process.getBuiltinModule("node:fs");
console.log(JSON.stringify({
  leer: r(() => fs.readFileSync(` + string(ruta) + `)),
  escribir: r(() => fs.writeFileSync(` + string(ruta) + ` + ".2", "x")),
  proceso: r(() => process.getBuiltinModule("node:child_process").execFileSync(process.execPath, ["-v"])),
  hilo: r(() => new (process.getBuiltinModule("node:worker_threads").Worker)("1", { eval: true })),
  env: Object.keys(process.env).filter((k) => !/^(SYSTEMROOT)$/i.test(k)),
}));`
	cmd := exec.CommandContext(t.Context(), node, argumentos(Opciones{}, programa)...)
	cmd.Env = entorno()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var r struct {
		Leer, Escribir, Proceso, Hilo string
		Env                           []string
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for n, v := range map[string]string{"leer": r.Leer, "escribir": r.Escribir, "proceso": r.Proceso, "hilo": r.Hilo} {
		if v != "ERR_ACCESS_DENIED" {
			t.Errorf("%s: %s", n, v)
		}
	}
	if len(r.Env) != 0 {
		t.Errorf("variables de entorno heredadas: %v", r.Env)
	}
	if _, err := os.Stat(secreto + ".2"); err == nil {
		t.Error("el proceso escribió un archivo")
	}
}

func TestCancelacionPorContexto(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	ejecutarEco(t, a)
	ctx, cancelar := context.WithCancel(t.Context())
	time.AfterFunc(100*time.Millisecond, cancelar)
	inicio := time.Now()
	_, err := a.Ejecutar(ctx, "pruebas", "bucle", []byte(`{}`))
	if d := time.Since(inicio); d > time.Second {
		t.Fatalf("la cancelación tardó %v", d)
	}
	motivo(t, err, diagrams.CodigoCancelada)
	ejecutarEco(t, a)
}

func TestCancelacionAntesDeEmpezar(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	_, err := a.Ejecutar(ctx, "pruebas", "eco", []byte(`{}`))
	motivo(t, err, diagrams.CodigoCancelada)
	ejecutarEco(t, a)
}

func TestTiempoMaximo(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{TiempoMaximo: 300 * time.Millisecond})
	ejecutarEco(t, a)
	inicio := time.Now()
	_, err := a.Ejecutar(t.Context(), "pruebas", "bucle", []byte(`{}`))
	if d := time.Since(inicio); d > 2*time.Second {
		t.Fatalf("el tiempo máximo tardó %v", d)
	}
	if m := motivo(t, err, diagrams.CodigoMotorFallo); m != "tiempo-maximo" {
		t.Fatalf("motivo = %q", m)
	}
	// Solo se comprueba que el motor se recupera: con 300 ms, el eco fallaba
	// en un equipo cargado.
	a.op.TiempoMaximo = TiempoMaximoPorOmision
	ejecutarEco(t, a)
}

// El tiempo máximo cuenta solo la ejecución: lanzar Node y cargar el
// paquete tienen su propio plazo, así que un tiempo máximo menor que el
// arranque no hace fallar una función instantánea.
// La carga del paquete tarda 400 ms, el doble del límite de ejecución: si el
// arranque contara, el eco fallaría siempre. El eco tiene 200 ms de margen, así
// que la prueba no depende de la carga del equipo (antes, 20 ms sin carga lenta).
func TestTiempoMaximoNoCuentaElArranque(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{TiempoMaximo: 200 * time.Millisecond})
	const cargaLenta = `const fin = Date.now() + 400; while (Date.now() < fin) {} globalThis.eco = (e) => ({ recibido: e });`
	if err := a.Registrar("cargalenta", cargaLenta); err != nil {
		t.Fatal(err)
	}
	inicio := time.Now()
	got, err := a.Ejecutar(t.Context(), "cargalenta", "eco", []byte(`{"n":1}`))
	if err != nil {
		t.Fatalf("eco tras una carga lenta: %v", err)
	}
	if d := time.Since(inicio); d < 400*time.Millisecond {
		t.Fatalf("la carga duró %v: no superó el límite de ejecución y la prueba no demuestra nada", d)
	}
	if string(got) != `{"recibido":{"n":1}}` {
		t.Fatalf("eco = %s", got)
	}
}

func TestTopeDeMemoria(t *testing.T) {
	reg := &registroDePrueba{}
	a := nuevoDePrueba(t, Opciones{MemoriaMB: 64, Registro: reg})
	_, err := a.Ejecutar(t.Context(), "pruebas", "memoria", []byte(`{}`))
	if m := motivo(t, err, diagrams.CodigoMotorFallo); m != "proceso-terminado" {
		t.Fatalf("motivo = %q", m)
	}
	c, ok := reg.buscar(eventoProcesoTerminado)
	if !ok {
		t.Fatalf("no se registró %s: %v", eventoProcesoTerminado, reg.eventos)
	}
	if s, _ := c["stderr"].(string); s == "" {
		t.Errorf("stderr vacío en el registro: %v", c)
	}
	ejecutarEco(t, a)
}

func TestProcesoQueMuere(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	ejecutarEco(t, a)
	// Muerte durante una petición.
	time.AfterFunc(200*time.Millisecond, a.matarParaPrueba)
	inicio := time.Now()
	_, err := a.Ejecutar(t.Context(), "pruebas", "bucle", []byte(`{}`))
	// La caída se detecta sola, muy antes del tiempo máximo (30 s); con 2 s de
	// margen la prueba fallaba en un equipo cargado.
	if d := time.Since(inicio); d > TiempoMaximoPorOmision/3 {
		t.Fatalf("la caída tardó %v en detectarse", d)
	}
	if m := motivo(t, err, diagrams.CodigoMotorFallo); m != "proceso-terminado" {
		t.Fatalf("motivo = %q", m)
	}
	ejecutarEco(t, a)
	// Muerte en reposo: la siguiente petición relanza el proceso.
	a.matarYEsperar(t)
	ejecutarEco(t, a)
}

func TestNodeNoDisponible(t *testing.T) {
	a := Nuevo(Opciones{Node: filepath.Join(t.TempDir(), "no-existe", "node.exe")})
	if err := a.Registrar("p", "globalThis.f = () => 1;"); err != nil {
		t.Fatal(err)
	}
	_, err := a.Ejecutar(t.Context(), "p", "f", []byte(`{}`))
	if m := motivo(t, err, diagrams.CodigoMotorFallo); m != "node-no-disponible" {
		t.Fatalf("motivo = %q", m)
	}
}

func TestLocalizar(t *testing.T) {
	dir := t.TempDir()
	falso := filepath.Join(dir, "mi-node.exe")
	if err := os.WriteFile(falso, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Localizar(Opciones{Node: falso}); err != nil || got != falso {
		t.Fatalf("opción explícita: %q, %v", got, err)
	}
	t.Setenv(VariableNode, falso)
	got, err := Localizar(Opciones{})
	if variableNodeAdmitida {
		// Desarrollo y pruebas: la variable elige el Node.
		if err != nil || got != falso {
			t.Fatalf("variable: %q, %v", got, err)
		}
	} else if err == nil {
		// Versión publicada (-tags production): la variable se ignora.
		t.Fatalf("la compilación de producción no debe obedecer %s: %q", VariableNode, got)
	}
	t.Setenv(VariableNode, "")
	t.Setenv("PATH", dir)
	if _, err := Localizar(Opciones{}); err == nil {
		t.Fatal("sin opción, variable ni Node junto al ejecutable debe fallar, aunque haya PATH")
	}
}

func TestConcurrencia(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			entrada := []byte(`{"i":` + string(rune('0'+i)) + `}`)
			got, err := a.Ejecutar(t.Context(), "pruebas", "eco", entrada)
			if err != nil || string(got) != `{"recibido":`+string(entrada)+`}` {
				t.Errorf("eco %d = %s, %v", i, got, err)
			}
		})
	}
	wg.Wait()
}

func TestCerrar(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	ejecutarEco(t, a)
	if err := a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	_, err := a.Ejecutar(t.Context(), "pruebas", "eco", []byte(`{}`))
	if m := motivo(t, err, diagrams.CodigoMotorFallo); m != "cerrado" {
		t.Fatalf("motivo = %q", m)
	}
}

func TestAdaptadorMotor(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	caps := diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "prueba", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeMermaid}}
	var m diagrams.Motor = &Adaptador{Anfitrion: a, Paquete: "escena", Funcion: "escena", Caps: caps}
	if got := m.Capacidades(); got.Motor != caps.Motor {
		t.Fatalf("Capacidades = %+v", got)
	}
	r, err := m.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "doc", Revision: 3, Lenguaje: diagrams.LenguajeMermaid, Fuente: "hola", OperacionID: "op-1"})
	if err != nil {
		t.Fatal(err)
	}
	if r.OperacionID != "op-1" || r.Estado != diagrams.Terminada || r.Escena == nil {
		t.Fatalf("resultado = %+v", r)
	}
	if errV := r.Escena.Validar(); errV != nil {
		t.Fatal(errV)
	}
	if r.Escena.Revision != 3 || len(r.Escena.Elementos) != 1 || r.Escena.Elementos[0].Etiqueta != "hola" {
		t.Fatalf("escena = %+v", r.Escena)
	}
	// Una salida que no es un ResultadoEscena es un fallo del motor.
	m = &Adaptador{Anfitrion: a, Paquete: "pruebas", Funcion: "eco", Caps: caps}
	_, err = m.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "doc", Lenguaje: diagrams.LenguajeMermaid})
	if mot := motivo(t, err, diagrams.CodigoMotorFallo); mot != "salida-no-valida" {
		t.Fatalf("motivo = %q", mot)
	}
}

// matarYEsperar simula una caída en reposo y espera a que el anfitrión la haya
// recogido: matar solo la pide, y bajo carga el proceso tarda en terminar. Una
// pausa fija no lo garantiza y la petición siguiente fallaría.
func (a *Anfitrion) matarYEsperar(t *testing.T) {
	t.Helper()
	a.mu.Lock()
	p := a.procVisible
	a.mu.Unlock()
	if p == nil {
		t.Fatal("no hay proceso que matar")
	}
	p.matar()
	select {
	case <-p.fin:
	case <-time.After(30 * time.Second):
		t.Fatal("el proceso no terminó")
	}
}

// matarParaPrueba simula una caída del proceso sin tomar el turno.
func (a *Anfitrion) matarParaPrueba() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if p := a.procVisible; p != nil {
		p.matar()
	}
}

// PID permite medir la memoria del proceso Node (003 T015): 0 sin proceso,
// el del proceso vivo tras una petición, otro tras relanzarlo y 0 al cerrar.
func TestPID(t *testing.T) {
	a := nuevoDePrueba(t, Opciones{})
	if p := a.PID(); p != 0 {
		t.Fatalf("PID() antes de lanzar = %d", p)
	}
	ejecutarEco(t, a)
	primero := a.PID()
	if primero <= 0 {
		t.Fatalf("PID() con proceso = %d", primero)
	}
	a.matarYEsperar(t)
	ejecutarEco(t, a)
	if p := a.PID(); p <= 0 || p == primero {
		t.Fatalf("PID() tras relanzar = %d (antes %d)", p, primero)
	}
	if err := a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if p := a.PID(); p != 0 {
		t.Fatalf("PID() tras cerrar = %d", p)
	}
}
