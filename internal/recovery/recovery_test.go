package recovery

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/history"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T015 (RF-090, CA-090): una operación de 30 escrituras se interrumpe
// tras 18 y un destino cambia fuera de la aplicación.

const proyectoA = "5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11"
const proyectoB = "7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44"

type entorno struct {
	base  *storage.Base
	hist  *history.Historial
	reloj *clock.Fijo
	raiz  string
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	return &entorno{base: b, hist: history.Nuevo(b.DB(), reloj, history.LimitesIniciales()), reloj: reloj, raiz: t.TempDir()}
}

// diario simula un reinicio: cada llamada crea un diario nuevo sobre la base.
func (e *entorno) diario(escribir func(string, []byte) error) *Diario {
	return Nuevo(e.base.DB(), e.hist, e.reloj, Opciones{Escribir: escribir})
}

func docID(i int) string  { return fmt.Sprintf("00000000-0000-4000-8000-%012d", i) }
func ruta(i int) string   { return fmt.Sprintf("modelos/doc%02d.dbml", i) }
func previo(i int) string { return fmt.Sprintf("Table t%d { id int }\n", i) }
func final(i int) string  { return fmt.Sprintf("Table t%d { id bigint }\n", i) }

func (e *entorno) preparar30(t *testing.T, d *Diario, proyecto string) string {
	t.Helper()
	op := Operacion{ProyectoID: proyecto, Raiz: e.raiz, Tipo: "renombrar"}
	for i := range 30 {
		p := filepath.Join(e.raiz, filepath.FromSlash(ruta(i)))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(previo(i)), 0o600); err != nil {
			t.Fatal(err)
		}
		op.Elementos = append(op.Elementos, Elemento{DocumentoID: docID(i), Ruta: ruta(i), Datos: []byte(final(i))})
	}
	id, err := d.Preparar(t.Context(), op)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *entorno) leer(t *testing.T, i int) string {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(e.raiz, filepath.FromSlash(ruta(i))))
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

var errCorte = errors.New("corte de energía simulado")

// interrumpir aplica la operación y corta tras n escrituras.
func (e *entorno) interrumpir(t *testing.T, id string, n int) {
	t.Helper()
	hechas := 0
	d := e.diario(func(r string, datos []byte) error {
		if hechas == n {
			return errCorte
		}
		hechas++
		return EscribirSeguro(r, datos)
	})
	if err := d.Aplicar(t.Context(), id); !errors.Is(err, errCorte) {
		t.Fatalf("la aplicación debe cortarse: %v", err)
	}
}

func contarSituaciones(p Pendiente) map[Situacion]int {
	m := map[Situacion]int{}
	for _, el := range p.Elementos {
		m[el.Situacion]++
	}
	return m
}

func TestInterrupcionConDestinoCambiado(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.preparar30(t, e.diario(nil), proyectoA)
	e.interrumpir(t, id, 18)
	// Un destino aún no escrito cambia fuera de la aplicación.
	externo := "Table t25 { editado fuera }\n"
	if err := os.WriteFile(filepath.Join(e.raiz, filepath.FromSlash(ruta(25))), []byte(externo), 0o600); err != nil {
		t.Fatal(err)
	}
	// Los respaldos sobreviven a la purga del historial mientras la operación no se cierra.
	if _, err := e.hist.Purgar(t.Context()); err != nil {
		t.Fatal(err)
	}

	d := e.diario(nil) // reinicio
	pend, err := d.Pendientes(t.Context())
	if err != nil || len(pend) != 1 || pend[0].ID != id || pend[0].ProyectoID != proyectoA {
		t.Fatalf("pendientes: %+v %v", pend, err)
	}
	if c := contarSituaciones(pend[0]); c[Aplicado] != 18 || c[SinAplicar] != 11 || c[Cambiado] != 1 {
		t.Fatalf("situaciones: %v", c)
	}
	if len(pend[0].Opciones) != 1 || pend[0].Opciones[0] != OpcionManual {
		t.Fatalf("con un destino cambiado ninguna opción automática es segura: %v", pend[0].Opciones)
	}
	if err = d.Completar(t.Context(), id); !validation.Es(err, CodigoOpcionNoSegura) {
		t.Fatalf("completar no es verificable: %v", err)
	}
	if err = d.Revertir(t.Context(), id); !validation.Es(err, CodigoOpcionNoSegura) {
		t.Fatalf("revertir no es verificable: %v", err)
	}

	// Otro proyecto sigue disponible; el proyecto afectado no admite otra operación.
	if _, err = d.Preparar(t.Context(), Operacion{ProyectoID: proyectoA, Raiz: e.raiz, Tipo: "x",
		Elementos: []Elemento{{DocumentoID: docID(99), Ruta: "otro.dbml", Datos: []byte("x")}}}); !validation.Es(err, CodigoRecuperacionPendiente) {
		t.Fatalf("proyecto con recuperación pendiente: %v", err)
	}
	otraRaiz := t.TempDir()
	idB, err := d.Preparar(t.Context(), Operacion{ProyectoID: proyectoB, Raiz: otraRaiz, Tipo: "guardar",
		Elementos: []Elemento{{DocumentoID: docID(100), Ruta: "b.dbml", Datos: []byte("Table b {}")}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = d.Aplicar(t.Context(), idB); err != nil {
		t.Fatalf("otro proyecto: %v", err)
	}

	// Rescate manual: se exportan respaldo y resultado de cada documento.
	rescate := filepath.Join(t.TempDir(), "rescate")
	if err = d.Rescatar(t.Context(), id, rescate); err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		for _, sufijo := range []string{".previo", ".final"} {
			if _, err = os.Stat(filepath.Join(rescate, filepath.FromSlash(ruta(i))+sufijo)); err != nil {
				t.Fatalf("rescate de %d: %v", i, err)
			}
		}
	}
	// Los 30 resultados se verifican: nada se pisa.
	for i := range 30 {
		got := e.leer(t, i)
		switch {
		case i < 18 && got != final(i), i >= 18 && i != 25 && got != previo(i), i == 25 && got != externo:
			t.Fatalf("documento %d: %q", i, got)
		}
	}
	if err = d.CerrarManual(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if pend, _ = d.Pendientes(t.Context()); len(pend) != 0 {
		t.Fatalf("tras el rescate: %+v", pend)
	}
}

func TestCompletarTrasInterrupcion(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.preparar30(t, e.diario(nil), proyectoA)
	e.interrumpir(t, id, 18)
	d := e.diario(nil)
	pend, _ := d.Pendientes(t.Context())
	if len(pend) != 1 || len(pend[0].Opciones) != 3 {
		t.Fatalf("sin cambios externos se puede completar o revertir: %+v", pend)
	}
	if err := d.Completar(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		if e.leer(t, i) != final(i) {
			t.Fatalf("documento %d sin completar", i)
		}
	}
	if pend, _ = d.Pendientes(t.Context()); len(pend) != 0 {
		t.Fatal("la operación completada se cierra")
	}
}

func TestRevertirTrasInterrupcion(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.preparar30(t, e.diario(nil), proyectoA)
	e.interrumpir(t, id, 18)
	d := e.diario(nil)
	if err := d.Revertir(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		if e.leer(t, i) != previo(i) {
			t.Fatalf("documento %d sin revertir", i)
		}
	}
	if pend, _ := d.Pendientes(t.Context()); len(pend) != 0 {
		t.Fatal("la operación revertida se cierra")
	}
	var n int
	if err := e.base.DB().QueryRowContext(t.Context(), `SELECT count(*) FROM elemento WHERE respaldo IS NOT NULL`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("los respaldos se liberan al cerrar: %d %v", n, err)
	}
}

// Comprobar todos antes de escribir ninguno: un destino cambiado antes de
// empezar impide preparar la operación.
func TestPrepararCompruebaAntes(t *testing.T) {
	e := nuevoEntorno(t)
	d := e.diario(nil)
	id := e.preparar30(t, d, proyectoA)
	if err := os.WriteFile(filepath.Join(e.raiz, filepath.FromSlash(ruta(3))), []byte("cambio"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := d.Aplicar(t.Context(), id); !validation.Es(err, CodigoDestinoCambiado) {
		t.Fatalf("un destino cambiado detiene la operación antes de escribir: %v", err)
	}
	for i := range 30 {
		if i != 3 && e.leer(t, i) != previo(i) {
			t.Fatalf("no debe escribirse nada: %d", i)
		}
	}
	if _, err := d.Preparar(t.Context(), Operacion{ProyectoID: proyectoB, Raiz: e.raiz, Tipo: "x",
		Elementos: []Elemento{{DocumentoID: docID(1), Ruta: "../fuera.dbml", Datos: nil}}}); !validation.Es(err, CodigoRutaNoValida) {
		t.Fatalf("ruta fuera del proyecto: %v", err)
	}
}

// RF-008, CA-008: si SQLite falla no se escribe nada y queda la copia de
// emergencia en otra ubicación.
func TestSinDiarioNoSeEscribeYHayCopiaDeEmergencia(t *testing.T) {
	e := nuevoEntorno(t)
	d := e.diario(nil)
	p := filepath.Join(e.raiz, "a.dbml")
	if err := os.WriteFile(p, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = e.base.Cerrar()
	if _, err := d.Preparar(t.Context(), Operacion{ProyectoID: proyectoA, Raiz: e.raiz, Tipo: "guardar",
		Elementos: []Elemento{{DocumentoID: docID(1), Ruta: "a.dbml", Datos: []byte("nuevo")}}}); !validation.Es(err, CodigoDiarioNoDisponible) {
		t.Fatalf("sin diario: %v", err)
	}
	if datos, _ := os.ReadFile(p); string(datos) != "original" {
		t.Fatal("sin diario no se escribe")
	}
	docs := []DocumentoEmergencia{{ID: docID(1), Nombre: "a.dbml", Texto: "nuevo"}, {ID: docID(2), Nombre: `con:*?.dbml`, Texto: "ñ"}}
	carpeta, err := CopiaEmergencia(t.TempDir(), docs, e.reloj.Ahora())
	if err != nil {
		t.Fatal(err)
	}
	leidos, err := LeerEmergencia(carpeta)
	if err != nil || len(leidos) != 2 || leidos[0].Texto != "nuevo" || leidos[1].Texto != "ñ" || leidos[1].ID != docID(2) {
		t.Fatalf("recuperación posterior: %+v %v", leidos, err)
	}
	archivos, _ := os.ReadDir(carpeta)
	for _, a := range archivos {
		if a.Name() != "indice.json" && !filepath.IsLocal(a.Name()) {
			t.Fatalf("nombre no saneado: %q", a.Name())
		}
	}
	// Una copia manipulada se detecta.
	_ = os.WriteFile(filepath.Join(carpeta, archivos[0].Name()), []byte("manipulado"), 0o600)
	if _, err = LeerEmergencia(carpeta); !validation.Es(err, CodigoCopiaDanada) {
		t.Fatalf("copia manipulada: %v", err)
	}
}
