package services

import (
	"context"
	"testing"
	"time"

	"diagramas/internal/notices"
	"diagramas/internal/validation"
)

// 014 T027 y T028 · RF-059h (CA-059n) y RF-059e: los recordatorios se
// activan por importancia y las notificaciones del sistema siguen los ajustes.

func (x *entornoInversa) detectar(t *testing.T, objeto string) notices.Aviso {
	t.Helper()
	r, err := x.dep.Avisos.Registrar(t.Context(), notices.Deteccion{ProyectoID: "p1", ConexionID: "c1", Objeto: objeto,
		ElementoTipo: "tabla", Tipo: "cambio", Aspecto: "tipo", Antes: "a", Despues: "b"})
	if err != nil {
		t.Fatal(err)
	}
	return r.Aviso
}

func TestRecordatoriosPorImportancia(t *testing.T) {
	x := nuevoInversa(t)
	env := &enviadorFalso{}
	x.dep.Notificador = NuevoNotificadorSistema(env, func(notices.Importancia) bool { return true })
	// Sin configurar, no hay recordatorios.
	ajustes, err := x.avisos.ConfiguracionRecordatorios()
	if err != nil || len(ajustes) != 4 {
		t.Fatalf("configuración: %+v %v", ajustes, err)
	}
	for _, a := range ajustes {
		if a.Horas != 0 {
			t.Fatalf("inicial: %+v", a)
		}
	}
	aviso := x.detectar(t, "tabla:ventas.clientes")
	if err = x.avisos.ConfigurarRecordatorio(RecordatorioDTO{Importancia: string(aviso.Importancia), Horas: 24}); err != nil {
		t.Fatal(err)
	}
	x.reloj.Avanzar(25 * time.Hour)
	x.dep.recordar(context.Background())
	if len(env.enviadas) != 1 || env.enviadas[0].ID != aviso.ID {
		t.Fatalf("recordatorio: %+v", env.enviadas)
	}
	if a, _ := x.dep.Avisos.Aviso(aviso.ID); a.Repeticiones != 0 {
		t.Fatal("el recordatorio incrementó el contador de detecciones")
	}
	// Desactivarlo detiene los recordatorios.
	if err = x.avisos.ConfigurarRecordatorio(RecordatorioDTO{Importancia: string(aviso.Importancia), Horas: 0}); err != nil {
		t.Fatal(err)
	}
	x.reloj.Avanzar(48 * time.Hour)
	x.dep.recordar(context.Background())
	if len(env.enviadas) != 1 {
		t.Fatalf("recordatorio desactivado: %+v", env.enviadas)
	}
	// Valores no válidos se rechazan sin cambiar nada.
	for _, malo := range []RecordatorioDTO{{Importancia: "urgente", Horas: 1}, {Importancia: "alta", Horas: -1}, {Importancia: "alta", Horas: 8761}, {Importancia: "alta", Horas: 1 << 40}} {
		if err = x.avisos.ConfigurarRecordatorio(malo); !validation.Es(err, notices.CodigoResolucionNoValida) {
			t.Fatalf("%+v: %v", malo, err)
		}
	}
}

func TestNotificacionesSiguenLasPreferencias(t *testing.T) {
	x := nuevoInversa(t)
	prefs := x.c.Preferencias.d.Preferencias
	env := &enviadorFalso{}
	x.dep.Notificador = NuevoNotificadorSistema(env, ImportanciasNotificadas(prefs))
	informativa := notices.Aviso{ID: "i", Importancia: notices.Informativa, Tipo: "alta", ElementoTipo: "indice"}
	alta := notices.Aviso{ID: "a", Importancia: notices.Alta, Tipo: "baja", ElementoTipo: "columna"}
	x.dep.notificar(informativa)
	x.dep.notificar(alta)
	if len(env.enviadas) != 1 || env.enviadas[0].ID != "a" {
		t.Fatalf("iniciales: %+v", env.enviadas)
	}
	for clave, valor := range map[string]string{"notificarAlta": "desactivado", "notificarInformativa": "activado"} {
		if _, err := x.c.Preferencias.Actualizar(CambioPreferenciaDTO{Clave: clave, Valor: valor}); err != nil {
			t.Fatal(err)
		}
	}
	x.dep.notificar(alta)
	x.dep.notificar(informativa)
	if len(env.enviadas) != 2 || env.enviadas[1].ID != "i" {
		t.Fatalf("tras cambiar: %+v", env.enviadas)
	}
}
