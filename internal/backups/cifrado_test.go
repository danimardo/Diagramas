package backups

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"testing"

	"diagramas/internal/validation"
)

// 002 T019 y T035 (RF-083, CA-083, R-008): cifrado autenticado por
// fragmentos; una clave errónea o una copia manipulada no producen salida.

// Parámetros reducidos para que las pruebas sean rápidas; el formato y las
// comprobaciones son los mismos.
var rapidos = Parametros{MemoriaKiB: 8 * 1024, Pasadas: 1, Hilos: 1}

const clave = "correcta caballo batería grapa"

func cifrar(t *testing.T, datos []byte, fragmento int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := cifrarCon(&b, bytes.NewReader(datos), clave, rapidos, fragmento); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func aleatorio(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func TestCifrarYDescifrar(t *testing.T) {
	for _, n := range []int{0, 1, 4096, 4096 * 3, 4096*3 + 17} {
		datos := aleatorio(n)
		c := cifrar(t, datos, 4096)
		if n > 64 && bytes.Contains(c, datos[:64]) {
			t.Fatal("texto en claro en la copia")
		}
		var salida bytes.Buffer
		if err := Descifrar(&salida, bytes.NewReader(c), clave); err != nil || !bytes.Equal(salida.Bytes(), datos) {
			t.Fatalf("%d bytes: %v", n, err)
		}
	}
	// Dos cifrados del mismo contenido difieren: sal y prefijo aleatorios.
	d := aleatorio(100)
	if bytes.Equal(cifrar(t, d, 4096), cifrar(t, d, 4096)) {
		t.Fatal("sal o nonce repetidos")
	}
}

// fragmentos devuelve los desplazamientos de inicio de cada fragmento.
func fragmentos(t *testing.T, c []byte) []int {
	t.Helper()
	var inicios []int
	p := longitudCabecera
	for p < len(c) {
		inicios = append(inicios, p)
		p += 1 + 4 + int(binary.BigEndian.Uint32(c[p+1:p+5]))
	}
	if p != len(c) {
		t.Fatalf("estructura inesperada: %d != %d", p, len(c))
	}
	return inicios
}

func rechazada(t *testing.T, nombre string, c []byte, clave string) {
	t.Helper()
	var salida bytes.Buffer
	err := Descifrar(&salida, bytes.NewReader(c), clave)
	if !validation.Es(err, CodigoCopiaRechazada) && !validation.Es(err, CodigoFormatoDesconocido) {
		t.Fatalf("%s: se esperaba rechazo: %v", nombre, err)
	}
	if salida.Len() != 0 {
		t.Fatalf("%s: %d bytes en claro producidos", nombre, salida.Len())
	}
}

func TestManipulacionesRechazadasSinSalida(t *testing.T) {
	datos := aleatorio(4096*3 + 100) // 4 fragmentos
	c := cifrar(t, datos, 4096)
	ini := fragmentos(t, c)
	if len(ini) != 4 {
		t.Fatalf("fragmentos: %d", len(ini))
	}
	rechazada(t, "clave errónea", c, "otra clave distinta")

	m := bytes.Clone(c)
	m[len(m)-1] ^= 1
	rechazada(t, "último byte alterado", m, clave)

	m = bytes.Clone(c)
	m[20] ^= 1 // parámetros o sal en la cabecera
	rechazada(t, "cabecera alterada", m, clave)

	// Truncar en el límite entre fragmentos (T035).
	rechazada(t, "truncada en un límite", bytes.Clone(c[:ini[2]]), clave)
	// Borrar el fragmento final.
	rechazada(t, "sin fragmento final", bytes.Clone(c[:ini[3]]), clave)
	// Truncar dentro de un fragmento.
	rechazada(t, "truncada dentro", bytes.Clone(c[:ini[1]+10]), clave)
	// Reordenar dos fragmentos.
	m = append(append(append(bytes.Clone(c[:ini[0]]), c[ini[1]:ini[2]]...), c[ini[0]:ini[1]]...), c[ini[2]:]...)
	rechazada(t, "reordenada", m, clave)
	// Duplicar un fragmento.
	m = append(bytes.Clone(c[:ini[1]]), c[ini[0]:]...)
	rechazada(t, "fragmento duplicado", m, clave)
	// Marcar como final un fragmento intermedio.
	m = bytes.Clone(c)
	m[ini[1]] = 1
	rechazada(t, "bandera final alterada", m, clave)
	// Datos sobrantes tras el final.
	rechazada(t, "datos sobrantes", append(bytes.Clone(c), 0, 0, 0, 0, 0), clave)
	// Formato desconocido.
	rechazada(t, "sin cabecera", []byte("PK\x03\x04 esto es un zip"), clave)
}

func TestParametrosHostilesRechazados(t *testing.T) {
	c := cifrar(t, []byte("x"), 4096)
	for _, desplazamiento := range []int{9, 13, 17} { // memoria, pasadas, hilos
		m := bytes.Clone(c)
		binary.BigEndian.PutUint32(m[desplazamiento:], 0xFFFFFFFF)
		rechazada(t, "parámetro enorme", m, clave)
	}
}

func TestContrasenaValidada(t *testing.T) {
	var b bytes.Buffer
	for _, mal := range []string{"", "corta", string(make([]byte, 2000))} {
		if err := Cifrar(&b, bytes.NewReader(nil), mal); !validation.Es(err, CodigoContrasenaNoValida) {
			t.Fatalf("%q: %v", mal, err)
		}
	}
}
