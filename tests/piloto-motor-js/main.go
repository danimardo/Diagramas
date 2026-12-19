// Piloto HALL-003 (003 T002) · Ejecuta un caso del corpus con QuickJS
// (github.com/fastschema/qjs v0.0.6 sobre wazero) y escribe una línea JSON
// con la salida, los tiempos y el pico de memoria del proceso. Sin red: el
// motor no tiene fetch ni sockets; sin archivos: CWD es una carpeta vacía.
// Desechable tras D-003-2 (T017).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"github.com/fastschema/qjs"
)

var extension = map[string]string{"dbml": ".dbml", "bpmn": ".bpmn", "mermaid": ".mmd", "dagre": ".dagre.json", "elk": ".elk.json"}

type resultado struct {
	Motor     string  `json:"motor"`
	Lenguaje  string  `json:"lenguaje"`
	Caso      string  `json:"caso"`
	Error     *string `json:"error"`
	Salida    *string `json:"salida"`
	CargaMs   int64   `json:"cargaMs"`
	PrimeraMs int64   `json:"primeraMs"`
	MedianaMs int64   `json:"medianaMs"`
	PicoMB    int64   `json:"picoMB"`
}

// repeticiones son las ejecuciones medidas, la primera incluida (mínimo 1);
// PILOTO_REPETICIONES la cambia.
func repeticiones() int {
	if n, err := strconv.Atoi(os.Getenv("PILOTO_REPETICIONES")); err == nil && n >= 1 {
		return n
	}
	return 5
}

func fuente(aqui, l, caso string) (string, error) {
	ruta := filepath.Join(aqui, "..", "corpus", l, caso)
	if caso == "escala"+extension[l] {
		ruta = filepath.Join(aqui, "dist", "escala", caso)
	}
	b, err := os.ReadFile(ruta) //nolint:gosec // piloto local
	return string(b), err
}

func ejecutar(aqui, l, caso string) (r resultado) {
	r = resultado{Motor: "quickjs", Lenguaje: l, Caso: caso}
	// Un pánico de wasm se registra como resultado: es parte de lo que se mide.
	defer func() {
		if p := recover(); p != nil {
			s := fmt.Sprintf("pánico: %.200v", p)
			r.Error, r.Salida = &s, nil
		}
	}()
	fallo := func(err error) resultado {
		s := err.Error()
		if len(s) > 300 {
			s = s[:300]
		}
		r.Error = &s
		return r
	}
	src, err := fuente(aqui, l, caso)
	if err != nil {
		return fallo(err)
	}
	paquete, err := os.ReadFile(filepath.Join(aqui, "dist", l+".js")) //nolint:gosec // piloto local
	if err != nil {
		return fallo(err)
	}
	vacia, err := os.MkdirTemp("", "piloto-qjs-*")
	if err != nil {
		return fallo(err)
	}
	defer func() { _ = os.RemoveAll(vacia) }()

	t0 := time.Now()
	rt, err := qjs.New(qjs.Option{CWD: vacia, MaxStackSize: 256 << 10, MaxExecutionTime: 120000, Context: context.Background()})
	if err != nil {
		return fallo(err)
	}
	defer rt.Close()
	ctx := rt.Context()
	codigo := string(paquete)
	if os.Getenv("PILOTO_SOLO_ANALIZAR") != "" {
		codigo = "(function(){" + codigo + "\n})"
	}
	v, err := ctx.Eval(l+".js", qjs.Code(codigo))
	if err != nil {
		return fallo(fmt.Errorf("carga: %w", err))
	}
	v.Free()
	r.CargaMs = time.Since(t0).Milliseconds()

	var tiempos []int64
	for range repeticiones() {
		ctx.Global().SetPropertyStr("__fuente", ctx.NewString(src))
		t := time.Now()
		p, err := ctx.Eval("ejecutar.js", qjs.Code("piloto(globalThis.__fuente)"))
		if err != nil {
			return fallo(err)
		}
		res := p
		if p.IsPromise() {
			if res, err = p.Await(); err != nil {
				return fallo(err)
			}
		}
		s := res.String()
		res.Free()
		tiempos = append(tiempos, time.Since(t).Milliseconds())
		r.Salida = &s
	}
	r.PrimeraMs = tiempos[0]
	slices.Sort(tiempos)
	r.MedianaMs = tiempos[len(tiempos)/2]
	return r
}

// picoMB lee PeakWorkingSetSize del proceso (Windows, psapi).
func picoMB() int64 {
	type contadores struct {
		cb                         uint32
		pageFaultCount             uint32
		peakWorkingSetSize         uintptr
		workingSetSize             uintptr
		quotaPeakPagedPoolUsage    uintptr
		quotaPagedPoolUsage        uintptr
		quotaPeakNonPagedPoolUsage uintptr
		quotaNonPagedPoolUsage     uintptr
		pagefileUsage              uintptr
		peakPagefileUsage          uintptr
	}
	var c contadores
	c.cb = uint32(unsafe.Sizeof(c))
	proc := syscall.NewLazyDLL("psapi.dll").NewProc("GetProcessMemoryInfo")
	h, _ := syscall.GetCurrentProcess()
	if r, _, _ := proc.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.cb)); r == 0 {
		return -1
	}
	return int64(c.peakWorkingSetSize >> 20)
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "uso: piloto <carpeta del piloto> <lenguaje> <caso>")
		os.Exit(2)
	}
	r := ejecutar(os.Args[1], os.Args[2], os.Args[3])
	r.PicoMB = picoMB()
	_ = json.NewEncoder(os.Stdout).Encode(r)
}
