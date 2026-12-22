package history

import (
	"crypto/rand"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 002 T011 (CA-009): superar cada límite de RF-009 con historial sintético.
// Si solo quedan objetos protegidos, se avisa sin borrarlos.

func poblar(t *testing.T, h *Historial, reloj interface{ Avanzar(time.Duration) }, doc string, n int, tamano int) {
	t.Helper()
	for i := range n {
		reloj.Avanzar(time.Minute)
		// Datos aleatorios: el tope cuenta bytes almacenados y no se comprimen.
		datos := []byte(fmt.Sprintf("%s-%04d-%s", doc, i, aleatorio(tamano)))
		if _, err := h.CrearPunto(t.Context(), doc, datos, Automatico, ""); err != nil {
			t.Fatal(err)
		}
	}
}

func contar(t *testing.T, h *Historial, doc string) map[Clase]int {
	t.Helper()
	ps, err := h.Puntos(t.Context(), doc)
	if err != nil {
		t.Fatal(err)
	}
	m := map[Clase]int{}
	for _, p := range ps {
		m[p.Clase]++
	}
	return m
}

func TestLimiteDeVersionesPorDocumento(t *testing.T) {
	h, reloj, _ := nuevo(t, LimitesIniciales())
	poblar(t, h, reloj, "d1", 130, 0)
	inf, err := h.Purgar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if c := contar(t, h, "d1"); c[Automatico] != 100 || inf.Purgados != 30 || inf.SoloProtegidos {
		t.Fatalf("130 automáticos con límite 100: %v %+v", c, inf)
	}
	ps, _ := h.Puntos(t.Context(), "d1")
	if ps[0].Creado.Before(ps[len(ps)-1].Creado.Add(-100 * time.Minute)) {
		t.Fatal("deben purgarse los más antiguos")
	}
}

func TestLimiteDeAntiguedad(t *testing.T) {
	h, reloj, _ := nuevo(t, LimitesIniciales())
	poblar(t, h, reloj, "d1", 10, 0)
	reloj.Avanzar(85 * 24 * time.Hour)
	poblar(t, h, reloj, "d1", 5, 0)
	reloj.Avanzar(6 * 24 * time.Hour) // los 10 primeros pasan de 90 días
	inf, err := h.Purgar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if c := contar(t, h, "d1"); c[Automatico] != 5 || inf.Purgados != 10 {
		t.Fatalf("antigüedad: %v %+v", c, inf)
	}
}

func TestLimiteDeEspacioTotal(t *testing.T) {
	l := LimitesIniciales()
	l.BytesTotales = 10 * 1024
	h, reloj, _ := nuevo(t, l)
	poblar(t, h, reloj, "d1", 6, 1024)
	poblar(t, h, reloj, "d2", 6, 1024)
	inf, err := h.Purgar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	c, _ := h.Consumo(t.Context())
	if c.Bytes > l.BytesTotales || inf.Purgados == 0 || inf.SoloProtegidos {
		t.Fatalf("espacio: %+v %+v", c, inf)
	}
	if contar(t, h, "d1")[Automatico] >= contar(t, h, "d2")[Automatico] {
		t.Fatal("deben purgarse primero los automáticos más antiguos de cualquier documento")
	}
}

func TestSoloProtegidosPorEncimaDelEspacio(t *testing.T) {
	l := LimitesIniciales()
	l.BytesTotales = 1024
	h, reloj, _ := nuevo(t, l)
	for i, c := range []Clase{Manual, Emergencia, Borrador} {
		reloj.Avanzar(time.Minute)
		if _, err := h.CrearPunto(t.Context(), "d1", []byte(fmt.Sprintf("%d%s", i, aleatorio(1024))), c, ""); err != nil {
			t.Fatal(err)
		}
	}
	inf, err := h.Purgar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !inf.SoloProtegidos || inf.Purgados != 0 || len(contar(t, h, "d1")) != 3 {
		t.Fatalf("solo protegidos: %+v %v", inf, contar(t, h, "d1"))
	}
}

func TestBorradoresConservaLosVeinteMasRecientes(t *testing.T) {
	h, reloj, _ := nuevo(t, LimitesIniciales())
	for i := range 30 {
		reloj.Avanzar(5 * time.Second)
		if _, err := h.CrearPunto(t.Context(), "d1", []byte(strconv.Itoa(i)), Borrador, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.Purgar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if c := contar(t, h, "d1"); c[Borrador] != 20 {
		t.Fatalf("borradores: %v", c)
	}
}

func aleatorio(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return string(b)
}

// T034: el tope de espacio cuenta lo almacenado; un texto repetitivo
// comprimido ocupa mucho menos que su tamaño lógico.
func TestTopeCuentaBytesAlmacenados(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	texto := []byte(strings.Repeat("Table a { id integer }\n", 4096))
	if _, err := h.CrearPunto(t.Context(), "d1", texto, Manual, ""); err != nil {
		t.Fatal(err)
	}
	c, err := h.Consumo(t.Context())
	if err != nil || c.Bytes <= 0 || c.Bytes >= int64(len(texto))/10 {
		t.Fatalf("consumo %d de %d lógicos: %v", c.Bytes, len(texto), err)
	}
}
