package services

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/backups"
)

// 002 (RF-081, RF-083): el núcleo hace las copias automáticas, informa de los
// fallos y expone sus ajustes. Documentos es una carpeta temporal.

func (e *entorno002) pasoCopias(t *testing.T, d time.Duration) {
	t.Helper()
	e.reloj.Avanzar(d)
	e.n.Tic(t.Context())
	e.n.esperarCopias()
}

func (e *entorno002) fallosCopia() []CopiaFalloEventoDTO {
	e.em.mu.Lock()
	defer e.em.mu.Unlock()
	var r []CopiaFalloEventoDTO
	for i, nombre := range e.em.eventos {
		if nombre == EventoCopiaFallo {
			r = append(r, e.em.datos[i].(CopiaFalloEventoDTO))
		}
	}
	return r
}

func (e *entorno002) cambiarFuente(t *testing.T, texto string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(e.carpeta, "modelos", "ventas.dbml"), []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCopiaAutomaticaDelProyectoAbierto(t *testing.T) {
	e := nuevo002(t)
	docs := t.TempDir()
	e.n.op.CarpetaDocumentos = docs
	p := e.abrirVentas(t, true)
	carpeta := backups.CarpetaPorDefecto(docs, "Ventas")
	a, err := e.c.Copias.Ajustes(ProyectoRefDTO{ProyectoID: p.ID})
	if err != nil || !a.Activas || a.Carpeta != "" || a.CarpetaEfectiva != carpeta || a.Cifrar || a.ClaveGuardada {
		t.Fatalf("ajustes por defecto: %+v %v", a, err)
	}
	e.pasoCopias(t, time.Second)
	e.cambiarFuente(t, "Table a {\n id int\n}\n")
	e.pasoCopias(t, time.Minute)
	lista, err := e.c.Copias.Listar(ProyectoRefDTO{ProyectoID: p.ID})
	if err != nil || len(lista) != 1 || filepath.Dir(lista[0].Ruta) != carpeta {
		t.Fatalf("copia automática: %+v %v", lista, err)
	}
	if f := e.fallosCopia(); len(f) != 0 {
		t.Fatalf("sin fallos: %+v", f)
	}
}

func TestCopiaAutomaticaAvisaDelFalloYLoRetira(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	usb := filepath.Join(t.TempDir(), "usb")
	if err := os.Mkdir(usb, 0o750); err != nil {
		t.Fatal(err)
	}
	cfg := ConfigurarCopiasDTO{ProyectoID: p.ID, Activas: true, Carpeta: usb}
	if err := e.c.Copias.Configurar(cfg); err != nil {
		t.Fatal(err)
	}
	e.pasoCopias(t, time.Second)
	if err := os.Remove(usb); err != nil {
		t.Fatal(err)
	}
	e.cambiarFuente(t, "cambio")
	e.pasoCopias(t, time.Minute)
	f := e.fallosCopia()
	if len(f) != 1 || f[0] != (CopiaFalloEventoDTO{ProyectoID: p.ID, Nombre: "Ventas", Codigo: backups.CodigoDestinoNoValido}) {
		t.Fatalf("aviso: %+v", f)
	}
	// La ventana puede no escuchar aún: el aviso se repite.
	e.pasoCopias(t, 6*time.Second)
	if n := len(e.fallosCopia()); n != 2 {
		t.Fatalf("repetido: %d", n)
	}
	if err := os.Mkdir(usb, 0o750); err != nil {
		t.Fatal(err)
	}
	e.pasoCopias(t, 11*time.Minute)
	f = e.fallosCopia()
	if ultimo := f[len(f)-1]; ultimo.Codigo != "" {
		t.Fatalf("retirado: %+v", f)
	}
	if es, _ := os.ReadDir(usb); len(es) != 1 {
		t.Fatalf("copia al volver: %v", es)
	}
}

func TestConfigurarCopiasCifradasExigeConsentimiento(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	cfg := ConfigurarCopiasDTO{ProyectoID: p.ID, Activas: true, Cifrar: true, Contrasena: "clave-portable-1"}
	if err := e.c.Copias.Configurar(cfg); err == nil {
		t.Fatal("sin consentimiento no se cifra la copia automática")
	}
	cfg.GuardarEnLlavero = true
	if err := e.c.Copias.Configurar(cfg); err != nil {
		t.Fatal(err)
	}
	a, _ := e.c.Copias.Ajustes(ProyectoRefDTO{ProyectoID: p.ID})
	if !a.Cifrar || !a.ClaveGuardada {
		t.Fatalf("%+v", a)
	}
	datos, err := os.ReadFile(filepath.Join(e.datos, "historial.db"))
	if err != nil || bytes.Contains(datos, []byte("clave-portable-1")) {
		t.Fatalf("la contraseña no está en la base: %v", err)
	}
}
