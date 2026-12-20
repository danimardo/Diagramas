// Prueba de equivalencia de 003 (T016, RF-103, CA-103, escenario 7 de la
// guía): la server build y un binario sin Wails producen la misma escena
// canónica sobre el corpus.
//
// La server build se pide por HTTP, como la vista: DocumentosService.Abrir
// abre cada archivo y RenderizadoService.Solicitar y Resultado producen la
// escena de la revisión vigente. El binario sin Wails (sinwails) recorre el
// mismo planificador y el mismo motor desde internal/. Las dos salidas se
// normalizan con forma.Formar (documento y revisión fijos) y se comparan
// byte a byte. La server build no es el escritorio: el límite se registra en
// ejecucion.md.
//
// Necesita DIAGRAMAS_SERVIDOR con la ruta de la server build
// (`wails3 task test:equivalencia` la compila y la fija); sin ella se salta.
package equivalencia_test

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/tests/equivalencia/forma"
)

const (
	variableServidor = "DIAGRAMAS_SERVIDOR"
	esperaServidor   = 60 * time.Second
	esperaEscena     = time.Minute
)

func TestEquivalenciaServerBuildYSinWails(t *testing.T) {
	servidor := os.Getenv(variableServidor)
	if servidor == "" {
		t.Skip("equivalencia: defina " + variableServidor + " con la server build (wails3 task test:equivalencia)")
	}
	archivos := corpus(t)
	sinWails := ejecutarSinWails(t, archivos)
	cli := arrancarServidor(t, servidor)

	if len(sinWails) != len(archivos) {
		t.Fatalf("sinwails devolvió %d resultados para %d archivos", len(sinWails), len(archivos))
	}
	conEscena := 0
	porLenguaje := map[diagrams.Lenguaje]int{}
	for i, ruta := range archivos {
		t.Run(filepath.Base(ruta), func(t *testing.T) {
			l, _ := forma.Lenguaje(ruta)
			r := cli.escena(t, ruta, l)
			got, err := forma.Formar(ruta, r)
			if err != nil {
				t.Fatal(err)
			}
			want := sinWails[i]
			if want.Archivo != filepath.ToSlash(ruta) {
				t.Fatalf("orden de sinwails: %s, se esperaba %s", want.Archivo, ruta)
			}
			a, _ := json.Marshal(got)
			b, _ := json.Marshal(want)
			if !bytes.Equal(a, b) {
				t.Fatalf("la server build y el binario sin Wails difieren:\nserver:   %.600s\nsinwails: %.600s", a, b)
			}
			if got.Escena != nil {
				conEscena++
				porLenguaje[l]++
			}
		})
	}
	if conEscena == 0 {
		t.Fatal("ningún archivo del corpus produjo escena: la comparación no prueba nada")
	}
	// Cada lenguaje del corpus debe aportar al menos una escena: si no, la
	// equivalencia de ese lenguaje no probaría nada.
	for _, l := range []diagrams.Lenguaje{diagrams.LenguajeDBML, diagrams.LenguajeSecuencias, diagrams.LenguajeMermaid, diagrams.LenguajeBPMN} {
		if porLenguaje[l] == 0 {
			t.Errorf("ningún archivo de %s produjo escena", l)
		}
	}
	t.Logf("%d archivos comparados, %d con escena %v", len(archivos), conEscena, porLenguaje)
}

// corpus devuelve, en orden, los archivos de tests/corpus cuyo lenguaje
// tiene motor. Falla si no hay ninguno.
func corpus(t *testing.T) []string {
	t.Helper()
	raiz, err := filepath.Abs(filepath.Join("..", "corpus"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	err = filepath.WalkDir(raiz, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if _, ok := forma.Lenguaje(p); ok && !d.IsDir() {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("el corpus no tiene archivos de lenguajes con motor")
	}
	slices.Sort(out)
	return out
}

func ejecutarSinWails(t *testing.T, archivos []string) []forma.Resultado {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "sinwails")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", exe, "./sinwails").CombinedOutput(); err != nil { //nolint:noctx // compila el binario de la prueba
		t.Fatalf("go build sinwails: %v\n%s", err, out)
	}
	cmd := exec.Command(exe, archivos...) //nolint:noctx // binario recién compilado, rutas del corpus
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("sinwails: %v\n%s", err, stderr.String())
	}
	var rs []forma.Resultado
	if err := json.Unmarshal(out, &rs); err != nil {
		t.Fatalf("salida de sinwails: %v", err)
	}
	return rs
}

// cliente de la server build: llamadas a los servicios por /wails/runtime.
type cliente struct {
	http   *http.Client
	origen string
	sig    int
}

func puertoLibre(t *testing.T) int {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

func arrancarServidor(t *testing.T, ruta string) *cliente {
	t.Helper()
	secreto := make([]byte, 32)
	if _, err := rand.Read(secreto); err != nil {
		t.Fatal(err)
	}
	s := hex.EncodeToString(secreto)
	puerto := puertoLibre(t)
	cmd := exec.Command(ruta) //nolint:noctx // server build indicada por la tarea de pruebas
	cmd.Env = append(os.Environ(),
		"DIAGRAMAS_DATOS="+t.TempDir(),
		"DIAGRAMAS_PUERTO="+strconv.Itoa(puerto),
		"DIAGRAMAS_SECRETO="+s,
	)
	var salida bytes.Buffer
	cmd.Stdout, cmd.Stderr = &salida, &salida
	if err := cmd.Start(); err != nil {
		t.Fatalf("server build: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if t.Failed() {
			t.Logf("salida de la server build:\n%.4000s", salida.String())
		}
	})
	jar, _ := cookiejar.New(nil)
	c := &cliente{
		http: &http.Client{Jar: jar, Timeout: esperaEscena, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		origen: "http://127.0.0.1:" + strconv.Itoa(puerto),
	}
	limite := time.Now().Add(esperaServidor)
	for {
		resp, err := c.http.Get(c.origen + "/?secreto=" + s) //nolint:noctx // bucle local de la prueba
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusSeeOther {
				return c
			}
		}
		if time.Now().After(limite) {
			t.Fatalf("la server build no respondió en %v (%v)", esperaServidor, err)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (c *cliente) llamar(metodo string, arg, res any) error {
	c.sig++
	cuerpo, err := json.Marshal(map[string]any{
		"object": 0, "method": 0,
		"args": map[string]any{"call-id": "equivalencia-" + strconv.Itoa(c.sig), "methodName": "diagramas/services." + metodo, "args": []any{arg}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, c.origen+"/wails/runtime", bytes.NewReader(cuerpo)) //nolint:noctx // bucle local de la prueba
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.origen)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	datos, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d: %.500s", metodo, resp.StatusCode, datos)
	}
	return json.Unmarshal(datos, res)
}

// DTO de services, solo con lo que lee la prueba (services/renderizado.go y
// services/documentos.go).
type (
	rangoDTO  struct{ Desde, Hasta int }
	rectDTO   struct{ X, Y, Ancho, Alto float64 }
	escenaDTO struct {
		DocumentoID string
		Revision    int64
		Estado      string
		Motor       struct{ Nombre, Version string }
		Elementos   []struct {
			ID, Tipo, Estilo, Etiqueta, Padre string
			Geometria                         rectDTO
			Rango                             *rangoDTO
		}
		Relaciones []struct {
			ID, Tipo, Origen, Destino, Estilo, Cardinalidad string
			Puntos                                          []struct{ X, Y float64 }
			Rango                                           *rangoDTO
		}
		Limites rectDTO
	}
	resultadoDTO struct {
		Terminada    bool
		Estado       string
		Escena       *escenaDTO
		Diagnosticos []struct {
			Codigo, Gravedad, Clase, DocumentoID string
			Rango                                *rangoDTO
			Parametros                           map[string]string
		}
	}
)

// escena abre el archivo en la server build, pide la escena de su revisión
// vigente y la devuelve con los tipos de internal/diagrams.
func (c *cliente) escena(t *testing.T, ruta string, l diagrams.Lenguaje) diagrams.ResultadoEscena {
	t.Helper()
	var doc struct {
		ID       string
		Revision int64
		Texto    string
	}
	if err := c.llamar("DocumentosService.Abrir", map[string]string{"rutaLocal": ruta}, &doc); err != nil {
		t.Fatal(err)
	}
	fuente, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if want := forma.Texto(ruta, fuente); doc.Texto != want {
		t.Fatalf("la server build abrió un texto distinto del esperado (%d frente a %d bytes): la comparación no sería de la misma fuente", len(doc.Texto), len(want))
	}
	var op struct{ OperacionID string }
	if err := c.llamar("RenderizadoService.Solicitar", map[string]any{"documentoId": doc.ID, "revision": doc.Revision, "lenguaje": string(l)}, &op); err != nil {
		t.Fatal(err)
	}
	limite := time.Now().Add(esperaEscena)
	for {
		var r resultadoDTO
		if err := c.llamar("RenderizadoService.Resultado", map[string]string{"operacionId": op.OperacionID}, &r); err != nil {
			t.Fatal(err)
		}
		if r.Terminada {
			return aDiagramas(r)
		}
		if time.Now().After(limite) {
			t.Fatal(errors.New("la escena no terminó a tiempo"))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func aRango(r *rangoDTO) *diagrams.Rango {
	if r == nil {
		return nil
	}
	return &diagrams.Rango{Desde: r.Desde, Hasta: r.Hasta}
}

func aRect(r rectDTO) diagrams.Rect {
	return diagrams.Rect{X: r.X, Y: r.Y, Ancho: r.Ancho, Alto: r.Alto}
}

// aDiagramas deshace escenaDTO de services: la conversión inversa, campo a
// campo, para serializar con la forma canónica de internal/diagrams.
func aDiagramas(r resultadoDTO) diagrams.ResultadoEscena {
	out := diagrams.ResultadoEscena{Estado: diagrams.EstadoResultado(r.Estado)}
	for _, d := range r.Diagnosticos {
		out.Diagnosticos = append(out.Diagnosticos, diagrams.Diagnostico{
			Codigo: d.Codigo, Gravedad: diagrams.Gravedad(d.Gravedad), Clase: diagrams.Clase(d.Clase),
			Rango: aRango(d.Rango), Parametros: d.Parametros, DocumentoID: d.DocumentoID,
		})
	}
	if r.Escena == nil {
		return out
	}
	e := &diagrams.Escena{
		DocumentoID: r.Escena.DocumentoID, Revision: r.Escena.Revision, Estado: diagrams.EstadoEscena(r.Escena.Estado),
		Motor: diagrams.MotorInfo{Nombre: r.Escena.Motor.Nombre, Version: r.Escena.Motor.Version}, Limites: aRect(r.Escena.Limites),
	}
	for _, el := range r.Escena.Elementos {
		e.Elementos = append(e.Elementos, diagrams.Elemento{
			ID: diagrams.ID(el.ID), Tipo: el.Tipo, Geometria: aRect(el.Geometria), Estilo: el.Estilo,
			Etiqueta: el.Etiqueta, Rango: aRango(el.Rango), Padre: diagrams.ID(el.Padre),
		})
	}
	for _, x := range r.Escena.Relaciones {
		rel := diagrams.Relacion{
			ID: diagrams.ID(x.ID), Tipo: x.Tipo, Origen: diagrams.ID(x.Origen), Destino: diagrams.ID(x.Destino),
			Estilo: x.Estilo, Cardinalidad: x.Cardinalidad, Rango: aRango(x.Rango),
		}
		for _, p := range x.Puntos {
			rel.Puntos = append(rel.Puntos, diagrams.Punto{X: p.X, Y: p.Y})
		}
		e.Relaciones = append(e.Relaciones, rel)
	}
	out.Escena = e
	return out
}
