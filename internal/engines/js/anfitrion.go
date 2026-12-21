// Package js es el anfitrión del motor JavaScript de 003 (T011, D-003-2):
// ejecuta los paquetes JS de los lenguajes de 006 a 009 en un proceso Node.js
// auxiliar, sin acceso a red ni a archivos y con cancelación por contexto.
//
// Aislamiento en dos barreras (R-004):
//
//  1. El proceso se lanza con el modelo de permisos de Node (`--permission`)
//     sin ningún `--allow-*`: no puede leer ni escribir archivos, lanzar
//     procesos, crear hilos, cargar complementos, usar WASI ni el inspector.
//     El programa anfitrión no se lee de disco: se pasa con `-e`. El entorno
//     del proceso está vacío (Go solo añade SYSTEMROOT en Windows), de modo que
//     NODE_OPTIONS u otras variables no alteran el arranque.
//  2. Node 24 no limita la red con `--permission`. Por eso cada paquete se
//     evalúa en un contexto `vm` propio en el que no entra ningún objeto del
//     anfitrión: no hay `require`, `process`, `fetch`, `WebSocket` ni
//     `import()`, y los temporizadores y la consola se definen dentro del
//     contexto. El anfitrión borra además esos globales de su propio ámbito.
//
// Protocolo: líneas JSON por stdin y stdout con identificador de petición
// (anfitrion.mjs). stderr se acota y solo se registra como diagnóstico.
// Las peticiones se atienden de una en una: Node ejecuta un único hilo y la
// cancelación mata el proceso, que se relanza perezosamente en la siguiente
// petición y vuelve a cargar los paquetes registrados.
package js

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"sync"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/logging"
	"diagramas/internal/validation"
)

//go:embed anfitrion.mjs
var programa string

// VariableNode es la variable de entorno con la ruta del ejecutable de Node
// cuando no se indica en las opciones.
const VariableNode = "DIAGRAMAS_NODE"

// Valores por omisión de las opciones.
const (
	TiempoMaximoPorOmision = 30 * time.Second
	MemoriaMBPorOmision    = 1024
	MaxSalidaPorOmision    = 64 << 20
	// TiempoArranquePorOmision limita lanzar Node y cargar un paquete.
	TiempoArranquePorOmision = 30 * time.Second
	maxStderr                = 2 << 10
	esperaCierre             = 2 * time.Second
)

// Registrador recibe los eventos del anfitrión; lo cumple
// *logging.Registrador.
type Registrador interface {
	Registrar(codigo, operacion string, campos logging.Campos)
}

// Opciones del anfitrión. Los valores cero toman los de por omisión.
type Opciones struct {
	// Node es la ruta del ejecutable. Vacía: ver Localizar.
	Node string
	// BuscarEnPATH permite usar el node del PATH como último recurso. Solo
	// para desarrollo y pruebas: el producto usa el Node empaquetado.
	BuscarEnPATH bool
	// TiempoMaximo de la ejecución de una función; al superarlo se mata el
	// proceso. No incluye lanzar Node ni cargar el paquete (TiempoArranque).
	TiempoMaximo time.Duration
	// TiempoArranque limita lanzar Node y cargar un paquete.
	TiempoArranque time.Duration
	// MemoriaMB es el tope del montón de V8 (--max-old-space-size).
	MemoriaMB int
	// MaxSalida es el tamaño máximo en bytes de una respuesta.
	MaxSalida int
	// Registro de diagnóstico; nil no registra.
	Registro Registrador
}

// Localizar devuelve el ejecutable de Node, por este orden: la opción Node,
// la variable DIAGRAMAS_NODE (solo en desarrollo y pruebas: la compilación con
// -tags production la ignora), un node(.exe) junto al ejecutable de la
// aplicación (el Node empaquetado) y, solo con BuscarEnPATH, el PATH.
func Localizar(op Opciones) (string, error) {
	if op.Node != "" {
		return op.Node, nil
	}
	if v := os.Getenv(VariableNode); v != "" && variableNodeAdmitida {
		return v, nil
	}
	nombre := "node"
	if runtime.GOOS == "windows" {
		nombre = "node.exe"
	}
	if exe, err := os.Executable(); err == nil {
		junto := filepath.Join(filepath.Dir(exe), nombre)
		if st, err := os.Stat(junto); err == nil && !st.IsDir() {
			return junto, nil
		}
	}
	if op.BuscarEnPATH {
		return exec.LookPath(nombre)
	}
	return "", errors.New("node no encontrado: indique Opciones.Node o " + VariableNode)
}

// argumentos de Node para un programa pasado con -e.
func argumentos(op Opciones, prog string) []string {
	mem := op.MemoriaMB
	if mem <= 0 {
		mem = MemoriaMBPorOmision
	}
	return []string{
		"--permission",
		"--no-addons",
		"--max-old-space-size=" + strconv.Itoa(mem),
		"--input-type=module",
		"-e", prog,
	}
}

// entorno vacío: no hereda NODE_OPTIONS, NODE_PATH ni el PATH.
func entorno() []string { return []string{} }

var (
	reNombre  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)
	reFuncion = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]{0,63}$`)
)

func fallo(motivo string) error {
	return validation.Nuevo(diagrams.CodigoMotorFallo, map[string]string{"motivo": motivo})
}

func cancelada() error {
	return validation.Nuevo(diagrams.CodigoCancelada, map[string]string{"motivo": "cancelada"})
}

// Anfitrion ejecuta paquetes JS en un proceso Node auxiliar. Es seguro para
// uso concurrente.
type Anfitrion struct {
	op    Opciones
	turno chan struct{} // semáforo de una plaza: una petición a la vez

	mu       sync.Mutex
	paquetes map[string]string
	version  string
	cerrado  bool
	proc     *proceso // solo con el turno
	sigID    int64    // solo con el turno
	// procVisible refleja proc bajo mu para matarParaPrueba.
	procVisible *proceso
}

// Nuevo crea un anfitrión. El proceso se lanza en la primera petición.
func Nuevo(op Opciones) *Anfitrion {
	if op.TiempoMaximo <= 0 {
		op.TiempoMaximo = TiempoMaximoPorOmision
	}
	if op.TiempoArranque <= 0 {
		op.TiempoArranque = TiempoArranquePorOmision
	}
	if op.MaxSalida <= 0 {
		op.MaxSalida = MaxSalidaPorOmision
	}
	return &Anfitrion{op: op, turno: make(chan struct{}, 1), paquetes: map[string]string{}}
}

// Registrar añade o sustituye el código de un paquete. El código, un IIFE
// sin dependencias de Node, debe definir en globalThis las funciones que se
// invocarán con Ejecutar. Se carga en el proceso en su primer uso.
func (a *Anfitrion) Registrar(paquete, codigo string) error {
	if !reNombre.MatchString(paquete) {
		return fallo("paquete-no-valido")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.paquetes[paquete] = codigo
	return nil
}

// Version devuelve la versión de Node del último proceso lanzado, o una
// cadena vacía si aún no se ha lanzado.
func (a *Anfitrion) Version() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.version
}

// PID devuelve el identificador del proceso Node vivo, o 0 si no hay
// ninguno. Solo sirve para medir su memoria (banco de escala de 003 T015);
// no da acceso al proceso.
func (a *Anfitrion) PID() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.procVisible == nil || a.procVisible.cmd.Process == nil {
		return 0
	}
	return a.procVisible.cmd.Process.Pid
}

// Ejecutar invoca funcion del paquete con entrada, un valor JSON, y devuelve
// el valor JSON que produce (null si no devuelve nada). Los errores son
// estables: REN-CANCELADA si ctx termina y REN-MOTOR-FALLO con un motivo
// (excepcion, funcion-desconocida, paquete-desconocido, entrada-no-valida,
// salida-no-valida, tiempo-maximo, proceso-terminado, node-no-disponible,
// cerrado) en otro caso.
func (a *Anfitrion) Ejecutar(ctx context.Context, paquete, funcion string, entrada []byte) ([]byte, error) {
	if !json.Valid(entrada) {
		return nil, fallo("entrada-no-valida")
	}
	if !reFuncion.MatchString(funcion) {
		return nil, fallo("funcion-desconocida")
	}
	select {
	case a.turno <- struct{}{}:
	case <-ctx.Done():
		return nil, cancelada()
	}
	defer func() { <-a.turno }()
	if ctx.Err() != nil {
		return nil, cancelada()
	}

	a.mu.Lock()
	codigo, ok := a.paquetes[paquete]
	cerrado := a.cerrado
	a.mu.Unlock()
	if cerrado {
		return nil, fallo("cerrado")
	}
	if !ok {
		return nil, fallo("paquete-desconocido")
	}

	arranque, cancelarArranque := context.WithTimeoutCause(ctx, a.op.TiempoArranque, errTiempoMaximo)
	defer cancelarArranque()
	p, err := a.asegurarProceso(arranque)
	if err != nil {
		return nil, err
	}
	if p.cargados[paquete] != codigo {
		if _, err := a.peticion(arranque, p, map[string]any{"op": "cargar", "paquete": paquete, "codigo": codigo}); err != nil {
			return nil, err
		}
		p.cargados[paquete] = codigo
	}
	ctx, cancelar := context.WithTimeoutCause(ctx, a.op.TiempoMaximo, errTiempoMaximo)
	defer cancelar()
	return a.peticion(ctx, p, map[string]any{"op": "ejecutar", "paquete": paquete, "funcion": funcion, "entrada": string(entrada)})
}

// asegurarProceso devuelve el proceso vivo o lanza uno nuevo. Requiere el
// turno.
func (a *Anfitrion) asegurarProceso(ctx context.Context) (*proceso, error) {
	if a.proc != nil {
		select {
		case <-a.proc.fin:
			a.fijarProceso(nil) // murió en reposo: se relanza
		default:
			return a.proc, nil
		}
	}
	node, err := Localizar(a.op)
	if err != nil {
		return nil, fallo("node-no-disponible")
	}
	p, err := lanzar(node, a.op)
	if err != nil {
		return nil, fallo("node-no-disponible")
	}
	a.fijarProceso(p)
	// Saludo inicial con la versión de Node.
	linea, err := a.esperar(ctx, p, nil)
	if err != nil {
		return nil, err
	}
	var hola struct {
		ID      int64  `json:"id"`
		Version string `json:"version"`
	}
	if json.Unmarshal(linea, &hola) != nil || hola.ID != 0 || hola.Version == "" {
		a.terminar(p, "protocolo")
		return nil, fallo("proceso-terminado")
	}
	a.mu.Lock()
	a.version = hola.Version
	a.mu.Unlock()
	a.registrar(eventoProcesoIniciado, logging.Campos{"version": hola.Version})
	return p, nil
}

type respuesta struct {
	ID    int64           `json:"id"`
	OK    json.RawMessage `json:"ok"`
	Error string          `json:"error"`
}

// peticion envía un mensaje y espera su respuesta. Requiere el turno.
func (a *Anfitrion) peticion(ctx context.Context, p *proceso, msg map[string]any) ([]byte, error) {
	a.sigID++
	id := a.sigID
	msg["id"] = id
	datos, err := json.Marshal(msg)
	if err != nil {
		return nil, fallo("entrada-no-valida")
	}
	linea, err := a.esperar(ctx, p, append(datos, '\n'))
	if err != nil {
		return nil, err
	}
	var r respuesta
	if err := json.Unmarshal(linea, &r); err != nil || r.ID != id {
		a.terminar(p, "protocolo")
		return nil, fallo("proceso-terminado")
	}
	if r.Error != "" {
		switch r.Error {
		case "excepcion", "funcion-desconocida", "paquete-desconocido", "salida-no-valida", "carga":
			return nil, fallo(r.Error)
		default:
			a.terminar(p, "protocolo")
			return nil, fallo("proceso-terminado")
		}
	}
	if len(r.OK) == 0 {
		return nil, fallo("salida-no-valida")
	}
	return []byte(r.OK), nil
}

// esperar escribe datos (si hay) y espera la siguiente línea de salida, la
// cancelación, el tiempo máximo o la muerte del proceso. La escritura va en
// otra gorrutina: si Node está ocupado y el tubo se llena, matar el proceso
// la desbloquea.
func (a *Anfitrion) esperar(ctx context.Context, p *proceso, datos []byte) ([]byte, error) {
	escrito := make(chan error, 1)
	if datos != nil {
		go func() {
			_, err := p.stdin.Write(datos)
			escrito <- err
		}()
	}
	for {
		select {
		case err := <-escrito:
			if err != nil {
				a.terminar(p, "escritura")
				return nil, fallo("proceso-terminado")
			}
		case linea := <-p.lineas:
			return linea, nil
		case <-p.fin:
			// Una línea puede haber llegado justo antes del final.
			select {
			case linea := <-p.lineas:
				return linea, nil
			default:
			}
			a.terminar(p, p.motivoFin())
			return nil, fallo("proceso-terminado")
		case <-ctx.Done():
			if errors.Is(context.Cause(ctx), errTiempoMaximo) {
				a.terminar(p, "tiempo-maximo")
				return nil, fallo("tiempo-maximo")
			}
			a.terminar(p, "cancelada")
			return nil, cancelada()
		}
	}
}

// errTiempoMaximo es la causa del plazo propio (TiempoMaximo), para
// distinguirlo de un plazo o una cancelación del llamante.
var errTiempoMaximo = errors.New("tiempo máximo del motor JS")

// terminar mata el proceso, espera a que acabe y registra el motivo con el
// final de stderr. Requiere el turno.
func (a *Anfitrion) terminar(p *proceso, motivo string) {
	p.matar()
	<-p.fin
	if a.proc == p {
		a.fijarProceso(nil)
	}
	campos := logging.Campos{"motivo": motivo}
	if s := p.stderr.String(); s != "" {
		campos["stderr"] = s
	}
	a.registrar(eventoProcesoTerminado, campos)
}

func (a *Anfitrion) registrar(codigo string, campos logging.Campos) {
	if a.op.Registro != nil {
		a.op.Registro.Registrar(codigo, "", campos)
	}
}

// Cerrar termina el proceso. Las peticiones posteriores fallan con el
// motivo «cerrado». Espera a la petición en curso.
func (a *Anfitrion) Cerrar() error {
	a.turno <- struct{}{}
	defer func() { <-a.turno }()
	a.mu.Lock()
	a.cerrado = true
	a.mu.Unlock()
	p := a.proc
	if p == nil {
		return nil
	}
	a.fijarProceso(nil)
	_ = p.stdin.Close() // el anfitrión JS sale al cerrarse stdin
	select {
	case <-p.fin:
	case <-time.After(esperaCierre):
		p.matar()
		<-p.fin
	}
	return nil
}

// fijarProceso cambia el proceso actual. Requiere el turno.
func (a *Anfitrion) fijarProceso(p *proceso) {
	a.proc = p
	a.mu.Lock()
	a.procVisible = p
	a.mu.Unlock()
}

// proceso es un Node lanzado con el programa anfitrión.
type proceso struct {
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	lineas   chan []byte
	fin      chan struct{}
	stderr   *colaAcotada
	cargados map[string]string

	muFin    sync.Mutex
	errFin   error
	excedido bool
}

func lanzar(node string, op Opciones) (*proceso, error) {
	// Ejecutable elegido por configuración del producto, no por el usuario
	// final; los argumentos son fijos.
	cmd := exec.Command(node, argumentos(op, programa)...) //nolint:gosec,noctx // ruta de Node configurada; el proceso vive más que una petición y se mata explícitamente
	cmd.Env = entorno()
	cmd.Dir = filepath.Dir(node)
	cmd.SysProcAttr = atributosProceso()
	p := &proceso{cmd: cmd, lineas: make(chan []byte), fin: make(chan struct{}), stderr: &colaAcotada{max: maxStderr}, cargados: map[string]string{}}
	cmd.Stderr = p.stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p.stdin = stdin
	go p.leer(stdout, op.MaxSalida)
	return p, nil
}

// leer reparte las líneas de stdout hasta el final del proceso.
func (p *proceso) leer(stdout io.Reader, maxSalida int) {
	defer close(p.fin)
	lector := bufio.NewScanner(stdout)
	lector.Buffer(make([]byte, 64<<10), maxSalida+64)
	for lector.Scan() {
		linea := append([]byte(nil), lector.Bytes()...)
		select {
		case p.lineas <- linea:
		case <-time.After(esperaCierre):
			// Nadie espera: respuesta huérfana tras una cancelación.
		}
	}
	if errors.Is(lector.Err(), bufio.ErrTooLong) {
		p.muFin.Lock()
		p.excedido = true
		p.muFin.Unlock()
	}
	p.matar()
	err := p.cmd.Wait()
	p.muFin.Lock()
	p.errFin = err
	p.muFin.Unlock()
}

func (p *proceso) matar() {
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}

func (p *proceso) motivoFin() string {
	p.muFin.Lock()
	defer p.muFin.Unlock()
	if p.excedido {
		return "salida-excedida"
	}
	if p.errFin != nil {
		return "salida-anomala"
	}
	return "salida"
}

// colaAcotada conserva los primeros bytes de stderr hasta max.
type colaAcotada struct {
	mu  sync.Mutex
	max int
	b   []byte
}

func (c *colaAcotada) Write(d []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if r := c.max - len(c.b); r > 0 {
		c.b = append(c.b, d[:min(r, len(d))]...)
	}
	return len(d), nil
}

func (c *colaAcotada) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return string(c.b)
}
