package backups

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/validation"
)

// 002 (RF-081, RF-083): copias automáticas. Todo ocurre en carpetas temporales
// y con un llavero en memoria.

// El identificador del manifiesto de tests/fixtures/proyectos/ventas.
const idPrueba = "5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11"

func modificar(t *testing.T, origen, texto string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(origen, "modelos", "ventas.dbml"), []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func archivos(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var n []string
	for _, e := range es {
		n = append(n, e.Name())
	}
	return n
}

func TestCarpetaPorDefectoConNombresNoConfiables(t *testing.T) {
	docs := t.TempDir()
	base := filepath.Join(docs, "Diagramas", "Copias")
	for _, nombre := range []string{"Ventas", "..", ".", "", `..\..\fuera`, "../../fuera", `C:\Windows`, "CON", "nul.txt", "a\x00b", "LPT1"} {
		c := CarpetaPorDefecto(docs, nombre)
		if filepath.Dir(c) != base {
			t.Fatalf("%q sale de la carpeta de copias: %s", nombre, c)
		}
		tronco, _, _ := strings.Cut(strings.ToUpper(filepath.Base(c)), ".")
		for _, reservado := range []string{"CON", "NUL", "LPT1"} {
			if tronco == reservado || strings.Trim(filepath.Base(c), ". ") == "" {
				t.Fatalf("%q produce un nombre reservado: %s", nombre, c)
			}
		}
	}
}

func TestProgramacionPorDefectoYValidacion(t *testing.T) {
	p := nuevoPerfil(t)
	origen := proyectoDePrueba(t)
	pr, err := p.copias.Programacion(t.Context(), idPrueba)
	if err != nil || !pr.Activas || pr.Carpeta != "" {
		t.Fatalf("por defecto, activas en la carpeta por omisión: %+v %v", pr, err)
	}
	for _, mala := range []string{"relativa", filepath.Join(origen, "modelos"), filepath.Join(t.TempDir(), "no-existe")} {
		err = p.copias.Programar(t.Context(), idPrueba, Programacion{Activas: true, Carpeta: mala}, origen)
		if !validation.Es(err, CodigoDestinoNoValido) {
			t.Fatalf("%q: %v", mala, err)
		}
	}
	buena := t.TempDir()
	if err = p.copias.Programar(t.Context(), idPrueba, Programacion{Carpeta: buena}, origen); err != nil {
		t.Fatal(err)
	}
	if pr, _ = p.copias.Programacion(t.Context(), idPrueba); pr.Activas || pr.Carpeta != buena {
		t.Fatalf("guardada: %+v", pr)
	}
}

func TestAutomaticaDiariaSoloConCambios(t *testing.T) {
	p := nuevoPerfil(t)
	origen, docs := proyectoDePrueba(t), t.TempDir()
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen, Documentos: docs}
	carpeta := CarpetaPorDefecto(docs, "Ventas")
	pasar := func() bool {
		t.Helper()
		hecha, err := p.copias.Automatica(t.Context(), pa)
		if err != nil {
			t.Fatal(err)
		}
		return hecha
	}
	if pasar() || len(archivos(t, carpeta)) != 0 {
		t.Fatal("sin cambios desde que se abrió no hay copia")
	}
	modificar(t, origen, "Table a {\n id int\n}\n")
	if !pasar() || len(archivos(t, carpeta)) != 1 {
		t.Fatalf("la primera modificación se copia: %v", archivos(t, carpeta))
	}
	modificar(t, origen, "Table b {\n id int\n}\n")
	p.reloj.Avanzar(23 * time.Hour)
	if pasar() {
		t.Fatal("hace menos de un día")
	}
	p.reloj.Avanzar(time.Hour)
	if !pasar() || len(archivos(t, carpeta)) != 2 {
		t.Fatal("a las 24 h con cambios hay copia")
	}
	p.reloj.Avanzar(48 * time.Hour)
	if pasar() {
		t.Fatal("sin cambios nuevos no hay copia")
	}
}

func TestAutomaticaDesactivadaNoEscribe(t *testing.T) {
	p := nuevoPerfil(t)
	origen, docs := proyectoDePrueba(t), t.TempDir()
	if err := p.copias.Programar(t.Context(), idPrueba, Programacion{}, origen); err != nil {
		t.Fatal(err)
	}
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen, Documentos: docs}
	for _, texto := range []string{"a", "b"} {
		modificar(t, origen, texto)
		if hecha, err := p.copias.Automatica(t.Context(), pa); hecha || err != nil {
			t.Fatalf("%v %v", hecha, err)
		}
	}
	if len(archivos(t, docs)) != 0 {
		t.Fatalf("no escribe nada: %v", archivos(t, docs))
	}
}

func TestAutomaticaFalloSinPerdidaYReintento(t *testing.T) {
	p := nuevoPerfil(t)
	origen, destino := proyectoDePrueba(t), filepath.Join(t.TempDir(), "usb")
	if err := os.Mkdir(destino, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := p.copias.Programar(t.Context(), idPrueba, Programacion{Activas: true, Carpeta: destino}, origen); err != nil {
		t.Fatal(err)
	}
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen}
	if _, err := p.copias.Automatica(t.Context(), pa); err != nil {
		t.Fatal(err)
	}
	modificar(t, origen, "cambio")
	antes := leerTodo(t, origen)
	if err := os.Remove(destino); err != nil {
		t.Fatal(err)
	}
	if hecha, err := p.copias.Automatica(t.Context(), pa); hecha || !validation.Es(err, CodigoDestinoNoValido) {
		t.Fatalf("carpeta ausente: %v %v", hecha, err)
	}
	if _, err := os.Stat(destino); err == nil {
		t.Fatal("no recrea la carpeta elegida")
	}
	if got := leerTodo(t, origen); len(got) != len(antes) || got["modelos/ventas.dbml"] != "cambio" {
		t.Fatal("el proyecto no cambia")
	}
	if err := os.Mkdir(destino, 0o750); err != nil {
		t.Fatal(err)
	}
	if hecha, err := p.copias.Automatica(t.Context(), pa); !hecha || err != nil {
		t.Fatalf("al volver la carpeta se copia: %v %v", hecha, err)
	}
}

func TestAutomaticaCifradaConClaveDelLlavero(t *testing.T) {
	p := nuevoPerfil(t)
	origen, docs := proyectoDePrueba(t), t.TempDir()
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen, Documentos: docs}
	// Cifrar sin clave guardada: falla y no deja una copia en claro.
	if err := p.copias.Configurar(t.Context(), idPrueba, Ajustes{Cifrar: true}); err != nil {
		t.Fatal(err)
	}
	_, _ = p.copias.Automatica(t.Context(), pa)
	modificar(t, origen, "cambio")
	if _, err := p.copias.Automatica(t.Context(), pa); !validation.Es(err, CodigoClaveNoDisponible) {
		t.Fatalf("sin clave: %v", err)
	}
	if n := archivos(t, CarpetaPorDefecto(docs, "Ventas")); len(n) != 0 {
		t.Fatalf("no escribe: %v", n)
	}
	if err := p.copias.Configurar(t.Context(), idPrueba, Ajustes{Cifrar: true, GuardarEnLlavero: true, Contrasena: "clave-portable-1"}); err != nil {
		t.Fatal(err)
	}
	// Volver a guardar sin escribir la contraseña conserva la del llavero.
	if err := p.copias.Configurar(t.Context(), idPrueba, Ajustes{Cifrar: true, GuardarEnLlavero: true}); err != nil {
		t.Fatal(err)
	}
	if hecha, err := p.copias.Automatica(t.Context(), pa); !hecha || err != nil {
		t.Fatalf("cifrada: %v %v", hecha, err)
	}
	n := archivos(t, CarpetaPorDefecto(docs, "Ventas"))
	if len(n) != 1 || !strings.HasSuffix(n[0], extensionCifrada) {
		t.Fatalf("copia cifrada: %v", n)
	}
}

// La retención solo borra lo que la propia aplicación escribió: ni los demás
// archivos de la carpeta ni uno que el usuario puso en lugar de una copia.
func TestRetencionNoBorraArchivosAjenos(t *testing.T) {
	p := nuevoPerfil(t)
	origen, destino := proyectoDePrueba(t), t.TempDir()
	ajeno := filepath.Join(destino, "Ventas-20200101T000000Z.diagramas")
	if err := os.WriteFile(ajeno, []byte("ajeno"), 0o600); err != nil {
		t.Fatal(err)
	}
	var primera Copia
	for i := range Conservar + 2 {
		p.reloj.Avanzar(time.Hour)
		c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			primera = c
			if err = os.WriteFile(primera.Ruta, []byte("otro archivo del usuario"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, r := range []string{ajeno, primera.Ruta} {
		if _, err := os.Stat(r); err != nil {
			t.Fatalf("se borró un archivo que no es la copia: %s", r)
		}
	}
	// Las diez registradas, el ajeno y el sustituido.
	if n := archivos(t, destino); len(n) != Conservar+2 {
		t.Fatalf("archivos: %d %v", len(n), n)
	}
}
