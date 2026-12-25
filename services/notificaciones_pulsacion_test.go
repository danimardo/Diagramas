package services

import "testing"

// 014 T030 (RF-059e, CA-059h): la respuesta a la notificación pide abrir la
// comparación; los datos se validan porque vienen del sistema operativo.
func TestPulsacionNotificacion(t *testing.T) {
	em := &emisorConexiones{}
	d := &Dependencias{Emisor: em}
	if !PulsacionNotificacion(d, map[string]any{"proyecto": "p1", "aviso": "a1"}) {
		t.Fatal("datos válidos rechazados")
	}
	if len(em.eventos) != 1 || em.eventos[0] != EventoAbrirComparacion || em.cargas[0] != (AbrirComparacionEventoDTO{ProyectoID: "p1", AvisoID: "a1"}) {
		t.Fatalf("evento: %v %v", em.eventos, em.cargas)
	}
	largo := string(make([]byte, 201))
	for _, datos := range []map[string]any{nil, {"proyecto": "p1"}, {"proyecto": "p1", "aviso": 3}, {"proyecto": "", "aviso": "a"}, {"proyecto": "p", "aviso": largo}} {
		if PulsacionNotificacion(d, datos) {
			t.Fatalf("datos no válidos aceptados: %v", datos)
		}
	}
	if len(em.eventos) != 1 {
		t.Fatal("emitió con datos no válidos")
	}
	if PulsacionNotificacion(&Dependencias{}, map[string]any{"proyecto": "p1", "aviso": "a1"}) {
		t.Fatal("sin emisor")
	}
}
