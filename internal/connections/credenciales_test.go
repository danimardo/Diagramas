package connections

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/connectors"
	"diagramas/internal/credentials"
)

// 013 T017 (RF-CRED-06, R-005, CA-CONEX-02, CA-CONEX-08a): credenciales de
// sesión en memoria, llavero solo con consentimiento, aviso sin diálogo en
// comprobaciones automáticas y secretos sembrados.

const secretoSembrado = "S3mbrado-ÑÓ-}{;=-9f1c"

func sinSecreto(t *testing.T, donde string, v any) {
	t.Helper()
	if strings.Contains(fmt.Sprintf("%v %+v %#v", v, v, v), secretoSembrado) {
		t.Fatalf("el secreto aparece en %s", donde)
	}
}

func conexionPG(t *testing.T, e *entorno) Conexion {
	t.Helper()
	c, _, err := e.b.Guardar(Conexion{Nombre: "PG", Ambito: AmbitoGlobal, Motor: connectors.MotorPostgres,
		Parametros:  connectors.Parametros{Servidor: "db.local", Base: "ventas", Usuario: "lector"},
		CategoriaID: pruebas(t, e).ID})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCredencialDeSesionSinConsentimiento(t *testing.T) {
	e := nuevo(t)
	llavero := credentials.NuevaMemoria()
	cr := NuevasCredenciales(llavero)
	c := conexionPG(t, e)
	// Sin credenciales: la automática deja aviso sin diálogo; la manual pide.
	_, err := cr.Obtener(c, OrigenAutomatico)
	if codigo(err) != CodigoSinCredenciales {
		t.Fatalf("automática sin credenciales: %v", err)
	}
	if _, err = cr.Obtener(c, OrigenManual); codigo(err) != CodigoPedirCredenciales {
		t.Fatalf("manual sin credenciales: %v", err)
	}
	ref, err := cr.Usar(c, secretoSembrado, false)
	if err != nil || ref != "" {
		t.Fatalf("sin consentimiento: %q %v", ref, err)
	}
	s, err := cr.Obtener(c, OrigenAutomatico)
	if err != nil || s.Valor() != secretoSembrado {
		t.Fatalf("de sesión: %v", err)
	}
	s.Borrar() // la copia entregada no afecta a la de sesión
	if s2, _ := cr.Obtener(c, OrigenManual); s2.Valor() != secretoSembrado {
		t.Fatal("borrar la copia borró la sesión")
	}
	if strings.Contains(fmt.Sprintf("%v", llavero), secretoSembrado) {
		t.Fatal("se guardó en el llavero sin consentimiento")
	}
	sinSecreto(t, "las credenciales", cr)
	// Cerrar la sesión borra el secreto.
	cr.Cerrar()
	if _, err := cr.Obtener(c, OrigenAutomatico); codigo(err) != CodigoSinCredenciales {
		t.Fatalf("tras cerrar: %v", err)
	}
}

func TestCredencialEnLlaveroConConsentimiento(t *testing.T) { // CA-CONEX-02
	e := nuevo(t)
	llavero := credentials.NuevaMemoria()
	cr := NuevasCredenciales(llavero)
	c := conexionPG(t, e)
	ref, err := cr.Usar(c, secretoSembrado, true)
	if err != nil || ref == "" {
		t.Fatalf("con consentimiento: %q %v", ref, err)
	}
	c.CredencialRef = ref
	c, _, err = e.b.Guardar(c)
	if err != nil {
		t.Fatal(err)
	}
	cr.Cerrar()
	// Otra sesión lee del llavero.
	cr2 := NuevasCredenciales(llavero)
	s, err := cr2.Obtener(c, OrigenAutomatico)
	if err != nil || s.Valor() != secretoSembrado {
		t.Fatalf("del llavero: %v", err)
	}
	// Ni la biblioteca, ni el proyecto, ni la base local contienen el secreto.
	datos, _ := ExportarProyecto(e.b.Disponibles("A"))
	if strings.Contains(string(datos), secretoSembrado) {
		t.Fatal("el proyecto contiene el secreto")
	}
	if err = e.b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	archivos, _ := filepath.Glob(filepath.Join(filepath.Dir(e.ruta), "*"))
	for _, archivo := range archivos {
		contenido, _ := os.ReadFile(archivo)
		if strings.Contains(string(contenido), secretoSembrado) {
			t.Fatalf("%s contiene el secreto", filepath.Base(archivo))
		}
	}
	// Retirar la credencial: la siguiente automática avisa (CA-CONEX-02).
	if err = cr2.Retirar(c); err != nil {
		t.Fatal(err)
	}
	cr3 := NuevasCredenciales(llavero)
	if _, err = cr3.Obtener(c, OrigenAutomatico); codigo(err) != CodigoSinCredenciales {
		t.Fatalf("tras retirar: %v", err)
	}
	// Llavero no disponible: error estable sin secreto.
	llavero.Rechazar = true
	cr4 := NuevasCredenciales(llavero)
	_, err = cr4.Usar(c, secretoSembrado, true)
	if codigo(err) != CodigoLlavero {
		t.Fatalf("llavero rechazado: %v", err)
	}
	sinSecreto(t, "el error", err)
	// Queda solo en la sesión (contracts/servicios.md).
	if s, err := cr4.Obtener(c, OrigenManual); err != nil || s.Valor() != secretoSembrado {
		t.Fatalf("sin llavero no quedó en la sesión: %v", err)
	}
}

func TestCredencialNoViajaAOtroDestino(t *testing.T) { // CA-CONEX-08a, A-16
	e := nuevo(t)
	llavero := credentials.NuevaMemoria()
	cr := NuevasCredenciales(llavero)
	c := conexionPG(t, e)
	ref, _ := cr.Usar(c, secretoSembrado, true)
	c.CredencialRef = ref
	c, _, _ = e.b.Guardar(c)
	// Cambio de servidor: ni la de sesión ni la del llavero se envían.
	c.Parametros.Servidor = "intruso.example"
	c, _, err := e.b.Guardar(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = cr.Obtener(c, OrigenManual); codigo(err) != CodigoDestinoCambiado {
		t.Fatalf("sesión hacia otro destino: %v", err)
	}
	if _, err = NuevasCredenciales(llavero).Obtener(c, OrigenAutomatico); codigo(err) != CodigoDestinoCambiado {
		t.Fatalf("llavero hacia otro destino: %v", err)
	}
	// El llamante no puede saltarse la confirmación fijando el destino.
	c.DestinoCredencial = HuellaDestino(c)
	c, _, _ = e.b.Guardar(c)
	if _, err = NuevasCredenciales(llavero).Obtener(c, OrigenAutomatico); codigo(err) != CodigoDestinoCambiado {
		t.Fatalf("destino fijado por el llamante: %v", err)
	}
	// Tras confirmar el nuevo destino, se usa (recuperación).
	c, err = e.b.ConfirmarDestinoCredencial(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if s, err := NuevasCredenciales(llavero).Obtener(c, OrigenAutomatico); err != nil || s.Valor() != secretoSembrado {
		t.Fatalf("tras confirmar: %v", err)
	}
	// Cambios visuales no exigen confirmar.
	c.Nombre = "Otro nombre"
	c, _, _ = e.b.Guardar(c)
	if _, err := NuevasCredenciales(llavero).Obtener(c, OrigenAutomatico); err != nil {
		t.Fatalf("cambio visual: %v", err)
	}
}

func TestAutenticacionSinSecreto(t *testing.T) {
	e := nuevo(t)
	c := conexionPG(t, e)
	c.Parametros.Autenticacion = connectors.AutenticacionWindows
	c.Motor, c.Parametros.Usuario = connectors.MotorSQLServer, ""
	s, err := NuevasCredenciales(credentials.NuevaMemoria()).Obtener(c, OrigenAutomatico)
	if err != nil || !s.Vacio() {
		t.Fatalf("autenticación integrada: %v", err)
	}
}
