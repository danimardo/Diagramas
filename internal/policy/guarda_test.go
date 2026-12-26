package policy

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"diagramas/internal/validation"
)

func TestGuardaSinPoliticaPermiteTodo(t *testing.T) {
	g := NuevaGuarda("1.0.0")
	for _, op := range Operaciones() {
		if err := g.Permitir(op); err != nil {
			t.Fatalf("%s sin política: %v", op, err)
		}
	}
	if e := g.Estado(); e.Modo != ModoNormal || len(e.Bloqueadas) != 0 {
		t.Fatalf("estado %+v", e)
	}
}

func TestGuardaModoRestringido(t *testing.T) {
	g := NuevaGuarda("1.2.0-beta")
	g.FijarMinima("1.2.0")
	e := g.Estado()
	if e.Modo != ModoRestringido {
		t.Fatalf("1.2.0-beta < 1.2.0 debe restringir: %+v", e)
	}
	for _, op := range []Operacion{OpLeer, OpExportarCopia, OpDiagnostico, OpActualizar, OpSalir, OpCancelar, OpTerminar} {
		if err := g.Permitir(op); err != nil {
			t.Errorf("%s debe estar permitida en modo restringido: %v", op, err)
		}
	}
	bloqueadas := []Operacion{OpEditar, OpImportar, OpConectar, OpComparar, OpMigrar, OpConvertir}
	for _, op := range bloqueadas {
		err := g.Permitir(op)
		if !validation.Es(err, CodigoRestringido) {
			t.Errorf("%s debe bloquearse con motivo: %v", op, err)
		}
		ve, ok := errors.AsType[*validation.Error](err)
		if !ok || ve.Parametros["minima"] != "1.2.0" || ve.Parametros["operacion"] != string(op) {
			t.Errorf("motivo sin mínima u operación: %+v", ve)
		}
	}
	if !slices.Equal(e.Bloqueadas, bloqueadas) {
		t.Fatalf("bloqueadas %v", e.Bloqueadas)
	}
}

func TestGuardaMinimaNuncaBaja(t *testing.T) {
	g := NuevaGuarda("1.0.0")
	g.FijarMinima("2.0.0")
	g.FijarMinima("0.5.0")
	if e := g.Estado(); e.Modo != ModoRestringido || e.Minima != "2.0.0" {
		t.Fatalf("la mínima bajó: %+v", e)
	}
}

// RF-ACL-073 y CA-ACL-073: una mínima que sube durante un guardado deja
// terminarlo; el siguiente trabajo queda bloqueado.
func TestGuardaTrabajoEnCursoTermina(t *testing.T) {
	g := NuevaGuarda("1.0.0")
	var estados []Estado
	var mu sync.Mutex
	g.AlCambiar(func(e Estado) {
		mu.Lock()
		estados = append(estados, e)
		mu.Unlock()
	})
	fin, err := g.Iniciar(OpEditar)
	if err != nil {
		t.Fatal(err)
	}
	g.FijarMinima("1.1.0")
	if e := g.Estado(); e.Modo != ModoRestringido || e.EnCurso != 1 {
		t.Fatalf("durante el trabajo: %+v", e)
	}
	if _, err := g.Iniciar(OpEditar); !validation.Es(err, CodigoRestringido) {
		t.Fatalf("un trabajo nuevo debe bloquearse: %v", err)
	}
	fin()
	fin() // idempotente
	if e := g.Estado(); e.EnCurso != 0 || e.Modo != ModoRestringido {
		t.Fatalf("tras terminar: %+v", e)
	}
	if _, err := g.Iniciar(OpExportarCopia); err != nil {
		t.Fatalf("exportar una copia sigue disponible: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(estados) < 3 {
		t.Fatalf("se esperaban avisos de cambio: %d", len(estados))
	}
}

func TestGuardaOperacionDesconocidaSeBloquea(t *testing.T) {
	g := NuevaGuarda("1.0.0")
	g.FijarMinima("2.0.0")
	if err := g.Permitir(Operacion("inventada")); !validation.Es(err, CodigoRestringido) {
		t.Fatalf("una operación desconocida falla cerrado: %v", err)
	}
}

// 016 T041: la banda habla del trabajo que ya estaba en curso al subir la
// mínima. Una copia permitida que empieza después cuenta para aplazar la
// actualización (EnCurso), pero no como trabajo anterior.
func TestGuardaTrabajosAnterioresALaRestriccion(t *testing.T) {
	g := NuevaGuarda("1.0.0")
	previo, err := g.Iniciar(OpExportarCopia)
	if err != nil {
		t.Fatal(err)
	}
	g.FijarMinima("1.1.0")
	nuevo, err := g.Iniciar(OpExportarCopia)
	if err != nil {
		t.Fatal(err)
	}
	if e := g.Estado(); e.EnCurso != 2 || e.Anteriores != 1 {
		t.Fatalf("con uno anterior y uno nuevo: %+v", e)
	}
	previo()
	if e := g.Estado(); e.EnCurso != 1 || e.Anteriores != 0 {
		t.Fatalf("solo el nuevo: %+v", e)
	}
	nuevo()
	if e := g.Estado(); e.EnCurso != 0 || e.Anteriores != 0 {
		t.Fatalf("ninguno: %+v", e)
	}
}
