package credentials

import (
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"diagramas/internal/validation"
)

// 002 T038 (ADR-004, D-002-4): almacén de secretos con referencias opacas.

func probarContrato(t *testing.T, a Almacen, revocarFuera func(ref string)) {
	t.Helper()
	ref := NuevaReferencia()
	if _, err := a.Leer(ref); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("sin guardar: %v", err)
	}
	secreto := "contraseña de la copia ñ"
	if err := a.Guardar(ref, secreto); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Olvidar(ref) })
	if s, err := a.Leer(ref); err != nil || s != secreto {
		t.Fatalf("leer: %v", err)
	}
	// Olvidar elimina el secreto guardado.
	if err := a.Olvidar(ref); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Leer(ref); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("tras olvidar: %v", err)
	}
	if err := a.Olvidar(ref); err != nil {
		t.Fatalf("olvidar dos veces no falla: %v", err)
	}
	// Revocación fuera de la aplicación.
	if err := a.Guardar(ref, secreto); err != nil {
		t.Fatal(err)
	}
	revocarFuera(ref)
	if _, err := a.Leer(ref); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("tras revocar: %v", err)
	}
	// Validación sin filtrar el secreto en el error.
	for _, mal := range []string{"", strings.Repeat("x", MaxSecreto+1)} {
		err := a.Guardar(ref, mal)
		if !validation.Es(err, CodigoSecretoNoValido) || mal != "" && strings.Contains(err.Error(), mal[:10]) {
			t.Fatalf("secreto no válido: %v", err)
		}
	}
	if err := a.Guardar("no-es-una-referencia", secreto); !validation.Es(err, CodigoReferenciaNoValida) {
		t.Fatalf("referencia: %v", err)
	}
}

func TestMemoria(t *testing.T) {
	m := NuevaMemoria()
	probarContrato(t, m, m.Revocar)
	// Rechazo del almacén: no hay secreto y el error no lo revela.
	m.Rechazar = true
	ref := NuevaReferencia()
	if err := m.Guardar(ref, "secreto-rechazado"); !validation.Es(err, CodigoNoDisponible) || strings.Contains(err.Error(), "secreto-rechazado") {
		t.Fatalf("rechazo: %v", err)
	}
	if _, err := m.Leer(ref); !validation.Es(err, CodigoNoDisponible) {
		t.Fatalf("rechazo al leer: %v", err)
	}
}

// Contra el Administrador de credenciales real, con un servicio propio de
// pruebas que se limpia al terminar.
func TestSistema(t *testing.T) {
	servicio := "Diagramas pruebas " + NuevaReferencia()
	s := NuevoSistema(servicio)
	probarContrato(t, s, func(ref string) { _ = keyring.Delete(servicio, ref) })
}

func TestTraduccionDeErrores(t *testing.T) {
	casos := map[error]string{
		keyring.ErrNotFound:            CodigoNoEncontrado,
		keyring.ErrSetDataTooBig:       CodigoSecretoNoValido,
		keyring.ErrUnsupportedPlatform: CodigoNoDisponible,
	}
	for err, codigo := range casos {
		if !validation.Es(traducir(err), codigo) {
			t.Fatalf("%v → %v", err, traducir(err))
		}
	}
}
