package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func leerArchivo(t *testing.T, r string) string {
	t.Helper()
	b, err := os.ReadFile(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func estadosPorEntrada(inf InformeLote) map[string]string {
	m := map[string]string{}
	for _, r := range inf.Resultados {
		m[r.Entrada] = r.Estado
	}
	return m
}

// montaje: tres documentos; a y b enlazan un recurso cada uno.
type montajeInc struct {
	dir, entrada, out string
	d                 *dobleExportador
	r1, r2            string
}

func nuevoMontajeInc(t *testing.T) montajeInc {
	t.Helper()
	dir := t.TempDir()
	m := montajeInc{dir: dir, entrada: filepath.Join(dir, "in"), out: filepath.Join(dir, "out"), d: nuevoDoble()}
	crearDocumentos(m.entrada, 3)
	m.r1 = escribir(t, filepath.Join(m.entrada, "recursos", "uno.txt"), "R1")
	m.r2 = escribir(t, filepath.Join(m.entrada, "recursos", "dos.txt"), "R2")
	m.d.recursos = map[string][]string{"d000.dbml": {m.r1}, "d001.dbml": {m.r2}}
	return m
}

func (m montajeInc) ejecutar(t *testing.T, extra ...string) (int, InformeLote, string) {
	t.Helper()
	m.d.llamadas = nil
	args := append([]string{"export", m.entrada, "--out", m.out, "--format", "svg", "--json"}, extra...)
	c, o, e := ejecutar(t, entornoExport(m.d), args...)
	if !json.Valid([]byte(o)) {
		t.Fatalf("salida no JSON (%d): %q %q", c, o, e)
	}
	return c, informe(t, o), e
}

// T012 · RF-026: el manifiesto lleva huellas SHA-256 y nada sensible.
func TestManifiestoSinSecretos(t *testing.T) {
	m := nuevoMontajeInc(t)
	if c, _, e := m.ejecutar(t, "--background", "secreto-sintetico-123"); c != 0 {
		t.Fatalf("%d %s", c, e)
	}
	crudo := leerArchivo(t, filepath.Join(m.out, ".diagramas-export.json"))
	var man struct {
		Formato int `json:"formato"`
		Salidas []struct {
			Ruta     string            `json:"ruta"`
			Huellas  map[string]string `json:"huellas"`
			Salida   string            `json:"huellaSalida"`
			Instante string            `json:"instante"`
		} `json:"salidas"`
	}
	if err := json.Unmarshal([]byte(crudo), &man); err != nil {
		t.Fatal(err)
	}
	if man.Formato != 1 || len(man.Salidas) != 3 {
		t.Fatalf("manifiesto: %s", crudo)
	}
	hex := regexp.MustCompile(`^[0-9a-f]{64}$`)
	for _, s := range man.Salidas {
		for _, k := range []string{"fuente", "recursos", "estilos", "configuracion", "motor"} {
			if !hex.MatchString(s.Huellas[k]) {
				t.Errorf("%s: huella %s = %q", s.Ruta, k, s.Huellas[k])
			}
		}
		if !hex.MatchString(s.Salida) || !strings.HasSuffix(s.Instante, "Z") {
			t.Errorf("%s: %+v", s.Ruta, s)
		}
	}
	for _, prohibido := range []string{"secreto-sintetico", "Table t0", m.dir, "R1", "uno.txt"} {
		if strings.Contains(crudo, prohibido) {
			t.Errorf("el manifiesto contiene %q", prohibido)
		}
	}
}

// CA-026 · EV-026: cambiar solo un recurso vinculado regenera lo afectado y
// omite los idénticos.
func TestUpdateRegeneraSoloLoAfectado(t *testing.T) {
	m := nuevoMontajeInc(t)
	if c, _, e := m.ejecutar(t, "--update"); c != 0 {
		t.Fatalf("primera: %d %s", c, e)
	}
	// Sin cambios: todo omitido y el motor no se llama.
	c, inf, _ := m.ejecutar(t, "--update")
	if c != 0 || contar(inf)["omitido"] != 3 || len(m.d.llamadas) != 0 {
		t.Fatalf("sin cambios: %d %v %v", c, contar(inf), m.d.llamadas)
	}
	for _, r := range inf.Resultados {
		if r.Motivo != MotivoSinCambios {
			t.Fatalf("motivo %q", r.Motivo)
		}
	}
	// Cambia solo el recurso de d000.
	escribir(t, m.r1, "R1-NUEVO")
	c, inf, _ = m.ejecutar(t, "--update")
	if c != 0 || !slices.Equal(m.d.llamadas, []string{"d000.dbml|svg"}) {
		t.Fatalf("recurso: %d llamadas %v", c, m.d.llamadas)
	}
	if e := estadosPorEntrada(inf); e["d000.dbml"] != "completo" || e["d001.dbml"] != "omitido" || e["d002.dbml"] != "omitido" {
		t.Fatalf("estados %v", e)
	}
	if !strings.Contains(leerArchivo(t, filepath.Join(m.out, "d000.svg")), "R1-NUEVO") {
		t.Fatal("la salida no refleja el recurso nuevo")
	}
	// Cambia la fuente de d002.
	escribir(t, filepath.Join(m.entrada, "d002.dbml"), "Table otra { id int }")
	m.ejecutar(t, "--update")
	if !slices.Equal(m.d.llamadas, []string{"d002.dbml|svg"}) {
		t.Fatalf("fuente: %v", m.d.llamadas)
	}
	// Cambia la configuración: se regenera todo.
	m.ejecutar(t, "--update", "--theme", "oscuro")
	if len(m.d.llamadas) != 3 {
		t.Fatalf("configuración: %v", m.d.llamadas)
	}
	// Cambia el motor.
	m.d.version = "motor-2"
	m.ejecutar(t, "--update", "--theme", "oscuro")
	if len(m.d.llamadas) != 3 {
		t.Fatalf("motor: %v", m.d.llamadas)
	}
	// Una salida borrada se regenera sin conflicto.
	_ = os.Remove(filepath.Join(m.out, "d001.svg"))
	c, _, _ = m.ejecutar(t, "--update", "--theme", "oscuro")
	if c != 0 || !slices.Equal(m.d.llamadas, []string{"d001.dbml|svg"}) {
		t.Fatalf("borrada: %d %v", c, m.d.llamadas)
	}
}

// CA-027 · EV-027: un SVG editado fuera o un manifiesto dañado producen un
// conflicto y se conservan; con rename se produce otra salida.
func TestSalidaAjenaProduceConflicto(t *testing.T) {
	m := nuevoMontajeInc(t)
	m.ejecutar(t, "--update")
	svg := filepath.Join(m.out, "d001.svg")
	if err := os.WriteFile(svg, []byte("EDITADO A MANO"), 0o600); err != nil {
		t.Fatal(err)
	}
	escribir(t, m.r2, "R2-NUEVO") // además habría que regenerarlo

	// Sin permiso: se conserva y es un conflicto que hace fallar el lote.
	c, inf, _ := m.ejecutar(t, "--update")
	if c != 1 || estadosPorEntrada(inf)["d001.dbml"] != "conflicto" || leerArchivo(t, svg) != "EDITADO A MANO" {
		t.Fatalf("conflicto: %d %v %q", c, estadosPorEntrada(inf), leerArchivo(t, svg))
	}
	if len(m.d.llamadas) != 0 {
		t.Fatalf("no debe generarse sobre una salida ajena: %v", m.d.llamadas)
	}
	// --fail-fast se detiene en el conflicto.
	crearAdicional := filepath.Join(m.entrada, "d009.dbml")
	escribir(t, crearAdicional, "Table z { id int }")
	c, inf, _ = m.ejecutar(t, "--update", "--fail-fast")
	if c != 1 || estadosPorEntrada(inf)["d009.dbml"] != "omitido" {
		t.Fatalf("fail-fast: %d %v", c, estadosPorEntrada(inf))
	}
	_ = os.Remove(crearAdicional)

	// --on-conflict rename: otra salida; la editada se conserva.
	c, inf, _ = m.ejecutar(t, "--update", "--on-conflict", "rename")
	if c != 0 || leerArchivo(t, svg) != "EDITADO A MANO" {
		t.Fatalf("rename: %d %q", c, leerArchivo(t, svg))
	}
	var dest string
	for _, r := range inf.Resultados {
		if r.Entrada == "d001.dbml" {
			dest = r.Destino
		}
	}
	if dest != "d001_1.svg" || !strings.Contains(leerArchivo(t, filepath.Join(m.out, dest)), "R2-NUEVO") {
		t.Fatalf("destino renombrado %q", dest)
	}
	// El manifiesto ahora conoce la salida renombrada: otra pasada la omite.
	c, inf, _ = m.ejecutar(t, "--update", "--on-conflict", "rename")
	_ = inf
	if c != 0 {
		t.Fatalf("segunda pasada: %d", c)
	}
	// --on-conflict overwrite: sustituye expresamente.
	os.Remove(filepath.Join(m.out, "d001_1.svg"))
	c, _, _ = m.ejecutar(t, "--update", "--on-conflict", "overwrite")
	if c != 0 || !strings.HasPrefix(leerArchivo(t, svg), "svg|") {
		t.Fatalf("overwrite: %d %q", c, leerArchivo(t, svg))
	}
}

func TestManifiestoDanadoOAusenteNoDaProcedencia(t *testing.T) {
	for nombre, contenido := range map[string]string{
		"basura":            "no es json {{{",
		"campo desconocido": `{"formato":1,"salidas":[],"extra":true}`,
		"formato posterior": `{"formato":9,"salidas":[]}`,
		"ausente":           "",
	} {
		t.Run(nombre, func(t *testing.T) {
			m := nuevoMontajeInc(t)
			m.ejecutar(t, "--update")
			man := filepath.Join(m.out, ".diagramas-export.json")
			if contenido == "" {
				_ = os.Remove(man)
			} else {
				_ = os.WriteFile(man, []byte(contenido), 0o600)
			}
			antes := leerArchivo(t, filepath.Join(m.out, "d000.svg"))
			// Las salidas existentes no tienen procedencia verificable.
			c, inf, _ := m.ejecutar(t, "--update")
			if c != 1 || contar(inf)["conflicto"] != 3 || len(m.d.llamadas) != 0 || leerArchivo(t, filepath.Join(m.out, "d000.svg")) != antes {
				t.Fatalf("%d %v llamadas %v", c, contar(inf), m.d.llamadas)
			}
			if contenido != "" && contenido != leerArchivo(t, man) && !archivoExiste(filepath.Join(m.out, ".diagramas-export.json.invalido")) {
				t.Fatal("el manifiesto dañado no se conservó")
			}
			// Con rename se producen otras salidas y el manifiesto vuelve a ser válido.
			c, _, _ = m.ejecutar(t, "--update", "--on-conflict", "rename")
			if c != 0 {
				t.Fatalf("rename: %d", c)
			}
			c, inf, _ = m.ejecutar(t, "--update", "--on-conflict", "rename")
			if c != 0 || contar(inf)["omitido"] != 3 {
				t.Fatalf("tras reparar: %d %v", c, contar(inf))
			}
		})
	}
}

func archivoExiste(r string) bool { _, err := os.Stat(r); return err == nil }

// Sin --update la política por defecto no consulta el manifiesto, pero lo
// mantiene al día para la siguiente ejecución.
func TestManifiestoSeMantieneSinUpdate(t *testing.T) {
	m := nuevoMontajeInc(t)
	m.ejecutar(t) // sin --update
	if !archivoExiste(filepath.Join(m.out, ".diagramas-export.json")) {
		t.Fatal("sin manifiesto")
	}
	c, inf, _ := m.ejecutar(t, "--update")
	if c != 0 || contar(inf)["omitido"] != 3 {
		t.Fatalf("%d %v", c, contar(inf))
	}
	// --dry-run no escribe manifiesto.
	m2 := nuevoMontajeInc(t)
	m2.ejecutar(t, "--dry-run")
	if archivoExiste(filepath.Join(m2.out, ".diagramas-export.json")) {
		t.Fatal("--dry-run escribió el manifiesto")
	}
}

// 007 H-1: el mismo texto como .puml o como .seq produce otra salida, así que
// su huella de configuración difiere y no se reutiliza la salida anterior.
func TestHuellaDistingueLaSintaxisDeSecuencias(t *testing.T) {
	d := nuevoDoble()
	env := entornoExport(d)
	huella := func(tipo string) huellasSalida {
		p := par{doc: Documento{Tipo: tipo, Fuente: []byte("A -> B : x\n")}, formato: "svg"}
		h, ok := calcularHuellas(t.Context(), env, p)
		if !ok {
			t.Fatal("sin huellas")
		}
		return h
	}
	pu, se, db := huella("plantuml"), huella("diagrams"), huella("dbml")
	if pu.Configuracion == se.Configuracion {
		t.Fatal("plantuml y diagrams comparten huella de configuración")
	}
	if pu.Fuente != se.Fuente {
		t.Fatal("la huella de la fuente solo depende del contenido")
	}
	if db.Configuracion != huella("mermaid").Configuracion {
		t.Fatal("los tipos que no son de secuencias no cambian su huella")
	}
}
