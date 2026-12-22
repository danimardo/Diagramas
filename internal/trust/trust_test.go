package trust

import (
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T018 (RF-022, RF-095, RF-018a; CA-022, CA-095, CA-038b): confianza,
// recientes y excepciones locales por proyecto. Nada de esto viaja.

const proyecto = "5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11"

func nuevaBase(t *testing.T) (*storage.Base, *clock.Fijo) {
	t.Helper()
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b, clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
}

func TestConfianzaPorSeparadoYRevocable(t *testing.T) {
	b, reloj := nuevaBase(t)
	c := NuevaConfianza(b.DB(), reloj)
	ctx := t.Context()
	acc, err := c.Acceso(ctx, proyecto)
	if err != nil || !acc.Ajeno || len(acc.Recursos) != 0 {
		t.Fatalf("un proyecto nuevo es ajeno: %+v %v", acc, err)
	}
	if c.Permite(ctx, proyecto, RecursoProyecto, Lectura) {
		t.Fatal("sin conceder no se permite")
	}
	// CA-022: editar el contenido interno sin autorizar una ruta de red.
	if err = c.Conceder(ctx, proyecto, RecursoProyecto, Permisos{Lectura: true, Escritura: true}); err != nil {
		t.Fatal(err)
	}
	red := `\\servidor\compartido\datos`
	if !c.Permite(ctx, proyecto, RecursoProyecto, Escritura) || c.Permite(ctx, proyecto, red, Lectura) {
		t.Fatal("el contenido interno no autoriza la ruta de red")
	}
	if err = c.Conceder(ctx, proyecto, red, Permisos{Lectura: true}); err != nil {
		t.Fatal(err)
	}
	if !c.Permite(ctx, proyecto, red+`\tabla.csv`, Lectura) || c.Permite(ctx, proyecto, red, Escritura) {
		t.Fatal("lectura y escritura se conceden por separado; la carpeta cubre su contenido")
	}
	if c.Permite(ctx, proyecto, `\\servidor\compartido\datos-otros`, Lectura) {
		t.Fatal("un prefijo que no es carpeta no cubre")
	}
	if c.Permite(ctx, "7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44", RecursoProyecto, Lectura) {
		t.Fatal("la confianza es por proyecto")
	}
	acc, _ = c.Acceso(ctx, proyecto)
	if acc.Ajeno || len(acc.Recursos) != 2 {
		t.Fatalf("acceso: %+v", acc)
	}
	if err = c.Revocar(ctx, proyecto, red); err != nil {
		t.Fatal(err)
	}
	if c.Permite(ctx, proyecto, red, Lectura) {
		t.Fatal("revocado")
	}
	for _, mal := range []string{"", "relativa/ruta", "C:", "proyecto2"} {
		if err = c.Conceder(ctx, proyecto, mal, Permisos{Lectura: true}); !validation.Es(err, CodigoRecursoDesconocido) {
			t.Fatalf("%q: %v", mal, err)
		}
	}
	if err = c.Conceder(ctx, proyecto, RecursoProyecto, Permisos{Escritura: true}); !validation.Es(err, CodigoPermisoNoValido) {
		t.Fatalf("escritura sin lectura: %v", err)
	}
	// En otro equipo (otra base local) el proyecto vuelve a ser ajeno.
	b2, _ := nuevaBase(t)
	if acc, _ = NuevaConfianza(b2.DB(), reloj).Acceso(ctx, proyecto); !acc.Ajeno {
		t.Fatal("la confianza no viaja")
	}
}

type sistemaPrueba map[string]error

func (s sistemaPrueba) Stat(ruta string) (fs.FileInfo, error) {
	if err, ok := s[ruta]; ok {
		return nil, err
	}
	return nil, nil
}

// CA-095: tres proyectos; uno movido y otro sin permiso de lectura.
func TestRecientesExplicanElMotivo(t *testing.T) {
	b, reloj := nuevaBase(t)
	movido, sinPermiso, normal := `C:\p\movido`, `C:\p\sin-permiso`, `C:\p\normal`
	r := NuevosRecientes(b.DB(), reloj, sistemaPrueba{movido: fs.ErrNotExist, sinPermiso: fs.ErrPermission})
	ctx := t.Context()
	for _, ruta := range []string{movido, sinPermiso, normal} {
		reloj.Avanzar(time.Minute)
		if err := r.Anotar(ctx, Reciente{Tipo: TipoProyecto, Ruta: ruta, Nombre: filepath.Base(ruta)}); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := r.Listar(ctx)
	if err != nil || len(lista) != 3 || lista[0].Ruta != normal {
		t.Fatalf("más reciente primero: %+v %v", lista, err)
	}
	motivos := map[string]Motivo{}
	for _, e := range lista {
		motivos[e.Ruta] = r.Comprobar(e)
	}
	if motivos[movido] != MotivoNoExiste || motivos[sinPermiso] != MotivoSinAcceso || motivos[normal] != MotivoDisponible {
		t.Fatalf("motivos: %v", motivos)
	}
	// Reabrir actualiza el uso sin duplicar; quitar lo elimina.
	reloj.Avanzar(time.Minute)
	if err = r.Anotar(ctx, Reciente{Tipo: TipoProyecto, Ruta: `c:\P\MOVIDO`, Nombre: "movido"}); err != nil {
		t.Fatal(err)
	}
	if lista, _ = r.Listar(ctx); len(lista) != 3 || lista[0].Nombre != "movido" {
		t.Fatalf("sin duplicados: %+v", lista)
	}
	if err = r.Quitar(ctx, movido); err != nil {
		t.Fatal(err)
	}
	if lista, _ = r.Listar(ctx); len(lista) != 2 {
		t.Fatalf("quitado: %+v", lista)
	}
	if err = r.Anotar(ctx, Reciente{Tipo: "otro", Ruta: normal, Nombre: "x"}); !validation.Es(err, CodigoRecienteNoValido) {
		t.Fatalf("tipo desconocido: %v", err)
	}
	if err = r.Anotar(ctx, Reciente{Tipo: TipoDocumento, Ruta: "relativa.dbml", Nombre: "x"}); !validation.Es(err, CodigoRecienteNoValido) {
		t.Fatalf("ruta relativa: %v", err)
	}
	for i := range MaxRecientes + 5 {
		reloj.Avanzar(time.Second)
		_ = r.Anotar(ctx, Reciente{Tipo: TipoDocumento, Ruta: filepath.Join(`C:\d`, string(rune('a'+i%26))+string(rune('a'+i/26))), Nombre: "d"})
	}
	if lista, _ = r.Listar(ctx); len(lista) != MaxRecientes+2 {
		t.Fatalf("tope por tipo: %d", len(lista))
	}
}

// RF-018a, CA-037b: una excepción local prevalece y al quitarla vale la general.
func TestExcepcionesPorProyecto(t *testing.T) {
	b, _ := nuevaBase(t)
	p := NuevasPreferencias(b.DB())
	ctx := t.Context()
	otro := "7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44"
	if v, propia, err := p.Efectiva(ctx, proyecto, ClaveModoRecalculo, "automatico"); err != nil || v != "automatico" || propia {
		t.Fatalf("sin excepción, la general: %q %v %v", v, propia, err)
	}
	if err := p.Fijar(ctx, proyecto, ClaveModoRecalculo, "manual"); err != nil {
		t.Fatal(err)
	}
	if v, propia, _ := p.Efectiva(ctx, proyecto, ClaveModoRecalculo, "automatico"); v != "manual" || !propia {
		t.Fatalf("la excepción prevalece: %q", v)
	}
	if v, _, _ := p.Efectiva(ctx, otro, ClaveModoRecalculo, "automatico"); v != "automatico" {
		t.Fatal("la excepción es solo de ese proyecto")
	}
	if err := p.Quitar(ctx, proyecto, ClaveModoRecalculo); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := p.Efectiva(ctx, proyecto, ClaveModoRecalculo, "manual"); v != "manual" {
		t.Fatal("al quitarla vale la general vigente")
	}
	casos := map[[2]string]bool{
		{ClaveModoRecalculo, "a-veces"}:      false,
		{ClaveUmbralTamano, "1500"}:          true,
		{ClaveUmbralTamano, "0"}:             false,
		{ClaveUmbralTamano, "1e3"}:           false,
		{ClaveUmbralDuracion, "2000"}:        true,
		{ClaveUmbralDuracion, "99999999999"}: false,
		{"idioma", "es"}:                     false,
	}
	for c, valido := range casos {
		err := p.Fijar(ctx, proyecto, c[0], c[1])
		if valido && err != nil || !valido && !validation.Es(err, CodigoExcepcionNoValida) {
			t.Fatalf("%v: %v", c, err)
		}
	}
	ex, err := p.Excepciones(ctx, proyecto)
	if err != nil || len(ex) != 2 || ex[ClaveUmbralTamano] != "1500" {
		t.Fatalf("excepciones: %v %v", ex, err)
	}
}
