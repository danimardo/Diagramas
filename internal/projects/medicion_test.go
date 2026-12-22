package projects

import (
	"archive/zip"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// T034 · Medición de D-002-2: validar y extraer paquetes en los topes de
// R-004. Solo corre con DIAGRAMAS_MEDIR=1.
func TestMedirPaquetes(t *testing.T) {
	if os.Getenv("DIAGRAMAS_MEDIR") == "" {
		t.Skip("medición: DIAGRAMAS_MEDIR=1")
	}
	casos := []struct {
		nombre   string
		entradas int
		tamano   int
	}{
		{"19999 entradas de 4 KiB y el manifiesto", 19999, 4 << 10},
		{"1 entrada de 256 MiB", 1, 256 << 20},
	}
	for _, c := range casos {
		dir := t.TempDir()
		paquete := filepath.Join(dir, "medida.diagramas")
		crearPaqueteMedida(t, paquete, c.entradas, c.tamano)
		info, _ := os.Stat(paquete)

		pico := vigilarMemoria()
		inicio := time.Now()
		f, err := os.Open(paquete)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = ValidarPaquete(f, info.Size(), TopesIniciales()); err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		_ = f.Close()
		validar := time.Since(inicio)
		inicio = time.Now()
		if err = ExtraerPaquete(paquete, filepath.Join(dir, "extraido"), TopesIniciales()); err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		extraer := time.Since(inicio)
		t.Logf("MEDIDA paquete caso=%q bytes_zip=%d validar=%s extraer=%s pico_heap=%dMiB",
			c.nombre, info.Size(), validar, extraer, pico()>>20)
	}
}

func crearPaqueteMedida(t *testing.T, ruta string, entradas, tamano int) {
	t.Helper()
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, _ := zw.Create("manifest.json")
	_, _ = fmt.Fprint(w, `{"formato":1,"producto":"0.1.0","proyecto":{"id":"5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11","nombre":"Medida"},"documentos":[],"vistas":[]}`)
	bloque := make([]byte, 1<<20)
	for i := range entradas {
		w, err = zw.Create(fmt.Sprintf("modelos/%03d/doc-%05d.dbml", i%200, i))
		if err != nil {
			t.Fatal(err)
		}
		for resto := tamano; resto > 0; resto -= len(bloque) {
			n := min(resto, len(bloque))
			_, _ = rand.Read(bloque[:n])
			if _, err = w.Write(bloque[:n]); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err = zw.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
}

// vigilarMemoria muestrea el heap cada 10 ms y devuelve el pico al pararla.
func vigilarMemoria() func() uint64 {
	var pico atomic.Uint64
	parar := make(chan struct{})
	hecho := make(chan struct{})
	runtime.GC()
	go func() {
		defer close(hecho)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			if m.HeapAlloc > pico.Load() {
				pico.Store(m.HeapAlloc)
			}
			select {
			case <-parar:
				return
			case <-time.After(10 * time.Millisecond):
			}
		}
	}()
	return func() uint64 {
		close(parar)
		<-hecho
		return pico.Load()
	}
}
