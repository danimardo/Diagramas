package backups

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/credentials"
	"diagramas/internal/projects"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T019 (RF-081 a RF-083; CA-081, CA-082, CA-083).

type perfil struct {
	copias *Copias
	reloj  *clock.Fijo
	cred   *credentials.Memoria
}

func nuevoPerfil(t *testing.T) *perfil {
	t.Helper()
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	cred := credentials.NuevaMemoria()
	return &perfil{copias: Nuevas(b.DB(), Opciones{Reloj: reloj, Credenciales: cred, Parametros: rapidos}), reloj: reloj, cred: cred}
}

// proyectoDePrueba copia el proyecto ventas con un temporal, un documento
// vinculado y su complemento visual.
func proyectoDePrueba(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "ventas")
	err := filepath.WalkDir("../../tests/fixtures/proyectos/ventas", func(r string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("../../tests/fixtures/proyectos/ventas", r)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dir, rel), 0o750)
		}
		datos, err := os.ReadFile(r)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), datos, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	p, _ := projects.AbrirCarpeta(dir)
	if _, err = p.Manifiesto.AgregarDocumento("", "mermaid", true); err != nil {
		t.Fatal(err)
	}
	m, _ := p.Manifiesto.Serializar()
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), m, 0o600)
	_ = os.WriteFile(filepath.Join(dir, "modelos", ".ventas.dbml-123.tmp"), []byte("temporal"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "modelos", "ventas.dbml.diagramas.json"), []byte(`{"formato":1,"posiciones":{}}`), 0o600)
	return dir
}

func leerTodo(t *testing.T, raiz string) map[string]string {
	t.Helper()
	m := map[string]string{}
	_ = filepath.WalkDir(raiz, func(r string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(raiz, r)
			datos, _ := os.ReadFile(r)
			m[filepath.ToSlash(rel)] = string(datos)
		}
		return nil
	})
	return m
}

func TestCopiaVerificadaYRestauradaComoIndependiente(t *testing.T) {
	p := nuevoPerfil(t)
	origen := proyectoDePrueba(t)
	destino := t.TempDir()
	c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino})
	if err != nil {
		t.Fatal(err)
	}
	if c.Cifrada || !strings.HasSuffix(c.Ruta, ".diagramas") || filepath.Dir(c.Ruta) != destino {
		t.Fatalf("copia: %+v", c)
	}
	// CA-082: manifiesto de incluidos, excluidos y dependencias externas.
	inc := map[string]bool{}
	for _, e := range c.Informe.Incluidos {
		inc[e.Ruta] = true
	}
	if !inc["manifest.json"] || !inc["modelos/ventas.dbml"] || !inc["modelos/ventas.dbml.diagramas.json"] || inc["modelos/.ventas.dbml-123.tmp"] {
		t.Fatalf("incluidos: %+v", c.Informe.Incluidos)
	}
	if len(c.Informe.Excluidos) != 1 || len(c.Informe.Dependencias) != 1 {
		t.Fatalf("excluidos y dependencias: %+v", c.Informe)
	}
	if err = p.copias.Verificar(t.Context(), c.ID, ""); err != nil {
		t.Fatal(err)
	}
	restaurado := filepath.Join(t.TempDir(), "restaurado")
	r, err := p.copias.Restaurar(t.Context(), c.Ruta, restaurado, "")
	if err != nil {
		t.Fatal(err)
	}
	original, _ := projects.AbrirCarpeta(origen)
	nuevo, err := projects.AbrirCarpeta(restaurado)
	if err != nil {
		t.Fatal(err)
	}
	if nuevo.Manifiesto.Proyecto.ID == original.Manifiesto.Proyecto.ID || r.ProyectoID != nuevo.Manifiesto.Proyecto.ID {
		t.Fatal("la restauración crea un proyecto independiente")
	}
	if nuevo.Manifiesto.Documentos[0].ID != original.Manifiesto.Documentos[0].ID {
		t.Fatal("los documentos conservan su identificador")
	}
	if len(r.Dependencias) != 1 {
		t.Fatalf("aviso de recursos externos: %+v", r)
	}
	a, b := leerTodo(t, origen), leerTodo(t, restaurado)
	if a["modelos/ventas.dbml"] != b["modelos/ventas.dbml"] || b["modelos/.ventas.dbml-123.tmp"] != "" || b[NombreInforme] != "" {
		t.Fatalf("contenido restaurado: %v", b)
	}
	if _, err = p.copias.Restaurar(t.Context(), c.Ruta, origen, ""); !validation.Es(err, CodigoDestinoNoValido) {
		t.Fatalf("restaurar nunca sustituye el original: %v", err)
	}
	if _, err = p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: filepath.Join(origen, "modelos")}); !validation.Es(err, CodigoDestinoNoValido) {
		t.Fatalf("destino dentro del proyecto: %v", err)
	}
}

// CA-081: una copia dañada se detecta y no se restaura.
func TestCopiaDanadaDetectada(t *testing.T) {
	p := nuevoPerfil(t)
	c, err := p.copias.Crear(t.Context(), Solicitud{Origen: proyectoDePrueba(t), Destino: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	datos, _ := os.ReadFile(c.Ruta)
	datos[len(datos)/3] ^= 0xFF
	_ = os.WriteFile(c.Ruta, datos, 0o600)
	if err = p.copias.Verificar(t.Context(), c.ID, ""); !validation.Es(err, CodigoCopiaDanada) {
		t.Fatalf("verificar: %v", err)
	}
	lista, _ := p.copias.Listar(t.Context(), c.ProyectoID)
	if len(lista) != 1 || lista[0].Estado != EstadoDanada {
		t.Fatalf("estado: %+v", lista)
	}
	destino := filepath.Join(t.TempDir(), "r")
	if _, err = p.copias.Restaurar(t.Context(), c.Ruta, destino, ""); err == nil {
		t.Fatal("copia dañada restaurada")
	}
	if _, err = os.Stat(destino); err == nil {
		t.Fatal("una restauración rechazada no deja carpeta")
	}
}

// CA-083: restaurar en otro perfil con contraseña; clave errónea o copia
// manipulada se rechazan sin salida en claro.
func TestCopiaCifradaEnOtroPerfil(t *testing.T) {
	p := nuevoPerfil(t)
	origen := proyectoDePrueba(t)
	c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: t.TempDir(), Cifrar: true, Contrasena: clave})
	if err != nil {
		t.Fatal(err)
	}
	datos, _ := os.ReadFile(c.Ruta)
	if !c.Cifrada || !strings.HasSuffix(c.Ruta, ".diagramas.cifrado") || bytes.Contains(datos, []byte("clientes")) || bytes.Contains(datos, []byte("manifest.json")) {
		t.Fatal("la copia cifrada no contiene nada en claro")
	}
	otro := nuevoPerfil(t)
	dirOtro := t.TempDir()
	if _, err = otro.copias.Restaurar(t.Context(), c.Ruta, filepath.Join(dirOtro, "mal"), "clave equivocada"); !validation.Es(err, CodigoCopiaRechazada) {
		t.Fatalf("clave errónea: %v", err)
	}
	manipulada := filepath.Join(dirOtro, "manipulada.diagramas.cifrado")
	m := bytes.Clone(datos)
	m[len(m)-20] ^= 1
	_ = os.WriteFile(manipulada, m, 0o600)
	if _, err = otro.copias.Restaurar(t.Context(), manipulada, filepath.Join(dirOtro, "manip"), clave); !validation.Es(err, CodigoCopiaRechazada) {
		t.Fatalf("manipulada: %v", err)
	}
	if entradas, _ := os.ReadDir(dirOtro); len(entradas) != 1 {
		t.Fatalf("sin salida en claro: %v", entradas)
	}
	if _, err = otro.copias.Restaurar(t.Context(), c.Ruta, filepath.Join(dirOtro, "bien"), clave); err != nil {
		t.Fatal(err)
	}
	if leerTodo(t, filepath.Join(dirOtro, "bien"))["modelos/ventas.dbml"] != leerTodo(t, origen)["modelos/ventas.dbml"] {
		t.Fatal("contenido restaurado")
	}
}

// RF-083: clave voluntaria en el llavero para copias automáticas; sin ella
// no se produce una copia en claro.
func TestClaveEnElLlavero(t *testing.T) {
	p := nuevoPerfil(t)
	origen := proyectoDePrueba(t)
	pr, _ := projects.AbrirCarpeta(origen)
	id := pr.Manifiesto.Proyecto.ID
	if err := p.copias.Configurar(t.Context(), id, Ajustes{Cifrar: true, GuardarEnLlavero: true, Contrasena: clave}); err != nil {
		t.Fatal(err)
	}
	aj, _ := p.copias.Ajustes(t.Context(), id)
	if !aj.Cifrar || !aj.ClaveEnLlavero {
		t.Fatalf("ajustes: %+v", aj)
	}
	destino := t.TempDir()
	c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino})
	if err != nil || !c.Cifrada {
		t.Fatalf("copia automática con la clave del llavero: %+v %v", c, err)
	}
	// Revocada fuera de la aplicación: la copia cifrada falla sin copia en claro.
	p.cred.Rechazar = true
	p.reloj.Avanzar(time.Hour)
	if _, err = p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino}); !validation.Es(err, CodigoClaveNoDisponible) {
		t.Fatalf("sin clave: %v", err)
	}
	if entradas, _ := os.ReadDir(destino); len(entradas) != 1 {
		t.Fatalf("no debe quedar otra copia: %v", entradas)
	}
	p.cred.Rechazar = false
	if err = p.copias.Configurar(t.Context(), id, Ajustes{Cifrar: true}); err != nil {
		t.Fatal(err)
	}
	if aj, _ = p.copias.Ajustes(t.Context(), id); aj.ClaveEnLlavero {
		t.Fatal("quitar la clave del llavero la olvida")
	}
}

// RF-081: diez copias por proyecto y una diaria si hay cambios.
func TestRetencionYProgramacion(t *testing.T) {
	p := nuevoPerfil(t)
	origen := proyectoDePrueba(t)
	destino := t.TempDir()
	var id string
	for range 12 {
		p.reloj.Avanzar(time.Hour)
		c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino})
		if err != nil {
			t.Fatal(err)
		}
		id = c.ProyectoID
	}
	lista, _ := p.copias.Listar(t.Context(), id)
	entradas, _ := os.ReadDir(destino)
	if len(lista) != Conservar || len(entradas) != Conservar {
		t.Fatalf("se conservan %d: %d filas y %d archivos", Conservar, len(lista), len(entradas))
	}
	if toca, _ := p.copias.Toca(t.Context(), id, true); toca {
		t.Fatal("hace menos de un día")
	}
	p.reloj.Avanzar(24 * time.Hour)
	if toca, _ := p.copias.Toca(t.Context(), id, false); toca {
		t.Fatal("sin cambios no hay copia")
	}
	if toca, _ := p.copias.Toca(t.Context(), id, true); !toca {
		t.Fatal("una diaria con cambios")
	}
}

func TestBuscarCopia(t *testing.T) {
	p := nuevoPerfil(t)
	c, err := p.copias.Crear(t.Context(), Solicitud{Origen: proyectoDePrueba(t), Destino: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.copias.Buscar(t.Context(), c.ID)
	if err != nil || b.Ruta != c.Ruta || b.ProyectoID != c.ProyectoID {
		t.Fatalf("%+v %v", b, err)
	}
	if _, err = p.copias.Buscar(t.Context(), "nada"); !validation.Es(err, CodigoCopiaDesconocida) {
		t.Fatalf("desconocida: %v", err)
	}
}
