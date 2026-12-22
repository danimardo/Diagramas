package documents

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"diagramas/internal/validation"
)

// 002 T007 y T033: guardado seguro de R-005 (huella, temporal, nueva
// comprobación y sustitución), cambio externo, disco lleno, conflicto resuelto
// una vez por documento y destino bloqueado.

// sistemaPrueba envuelve el sistema real para simular fallos.
type sistemaPrueba struct {
	SistemaOS
	alEscribirTemporal func(destino string) error
	fallosRenombrar    int
	renombres          int
}

func (s *sistemaPrueba) EscribirTemporal(dir, patron string, datos []byte) (string, error) {
	if s.alEscribirTemporal != nil {
		if err := s.alEscribirTemporal(dir); err != nil {
			return "", err
		}
	}
	return s.SistemaOS.EscribirTemporal(dir, patron, datos)
}

func (s *sistemaPrueba) Renombrar(origen, destino string) error {
	s.renombres++
	if s.fallosRenombrar > 0 {
		s.fallosRenombrar--
		return &os.LinkError{Op: "rename", Old: origen, New: destino, Err: syscall.Errno(32)} // ERROR_SHARING_VIOLATION
	}
	return s.SistemaOS.Renombrar(origen, destino)
}

func editar(t *testing.T, a *Almacen, id string, texto string) {
	t.Helper()
	txt, rev := a.Texto(id)
	if _, err := a.AplicarCambios(Solicitud{DocumentoID: id, RevisionBase: rev, Origen: OrigenCodigo,
		Cambios: []Cambio{{Desde: 0, Hasta: len([]rune(txt)), Texto: texto}}}); err != nil {
		t.Fatal(err)
	}
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func temporales(t *testing.T, dir string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, ".*.tmp"))
	return m
}

func TestGuardadoSeguro(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "nuevo")
	res, err := a.Guardar(t.Context(), d.ID)
	if err != nil || res.Revision != 1 {
		t.Fatalf("guardar: %+v %v", res, err)
	}
	if leer(t, ruta) != "nuevo" || a.Estado(d.ID).Estado != Limpio {
		t.Fatalf("contenido %q estado %v", leer(t, ruta), a.Estado(d.ID))
	}
	if a.HuellaBase(d.ID).SHA != sha("nuevo") {
		t.Fatal("la huella base debe ser la de lo escrito")
	}
	if tmp := temporales(t, filepath.Dir(ruta)); len(tmp) != 0 {
		t.Fatalf("no deben quedar temporales: %v", tmp)
	}
}

func TestCambioExternoAntesDeGuardarAbreConflicto(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	if err := os.WriteFile(ruta, []byte("externo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Guardar(t.Context(), d.ID); !validation.Es(err, CodigoConflicto) {
		t.Fatalf("se esperaba %s: %v", CodigoConflicto, err)
	}
	if leer(t, ruta) != "externo" || a.Estado(d.ID).Estado != EnConflicto {
		t.Fatal("el original externo debe quedar intacto y el documento en conflicto")
	}
	// Cancelar («más tarde») conserva el texto local y el aviso (CA-005).
	if _, err := a.ResolverConflicto(t.Context(), d.ID, MasTarde); err != nil {
		t.Fatal(err)
	}
	if txt, _ := a.Texto(d.ID); txt != "local" || a.Estado(d.ID).Estado != EnConflicto {
		t.Fatalf("cancelar debe conservar texto y conflicto: %q %v", txt, a.Estado(d.ID))
	}
}

func TestCambioExternoDuranteElGuardado(t *testing.T) {
	ruta := ""
	sis := &sistemaPrueba{}
	sis.alEscribirTemporal = func(string) error {
		return os.WriteFile(ruta, []byte("cambiado mientras se guardaba"), 0o600)
	}
	a, _ := nuevoAlmacen(t, func(o *Opciones) { o.Sistema = sis })
	ruta = escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	if _, err := a.Guardar(t.Context(), d.ID); !validation.Es(err, CodigoConflicto) {
		t.Fatalf("la segunda comprobación debe detectar el cambio: %v", err)
	}
	if leer(t, ruta) != "cambiado mientras se guardaba" {
		t.Fatal("no debe sustituirse el archivo cambiado")
	}
	if tmp := temporales(t, filepath.Dir(ruta)); len(tmp) != 0 {
		t.Fatalf("el temporal descartado debe borrarse: %v", tmp)
	}
}

func TestDiscoLleno(t *testing.T) {
	sis := &sistemaPrueba{alEscribirTemporal: func(string) error { return syscall.Errno(112) }} // ERROR_DISK_FULL
	a, _ := nuevoAlmacen(t, func(o *Opciones) { o.Sistema = sis })
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	if _, err := a.Guardar(t.Context(), d.ID); !validation.Es(err, CodigoSinEspacio) {
		t.Fatalf("se esperaba %s: %v", CodigoSinEspacio, err)
	}
	if leer(t, ruta) != "original" || a.Estado(d.ID).Estado != FalloAlGuardar {
		t.Fatal("el original debe quedar intacto y el estado en fallo")
	}
	if txt, _ := a.Texto(d.ID); txt != "local" {
		t.Fatal("el texto local se conserva")
	}
}

func TestConflictoSeResuelveUnaVezConVariasVistas(t *testing.T) {
	a, eventos := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	if err := os.WriteFile(ruta, []byte("externo"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _ = a.Guardar(t.Context(), d.ID)
	*eventos = nil
	// Las dos vistas eligen sobrescribir: solo la primera escribe.
	if _, err := a.ResolverConflicto(t.Context(), d.ID, Sobrescribir); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ResolverConflicto(t.Context(), d.ID, Sobrescribir); err != nil {
		t.Fatalf("la segunda resolución no debe fallar: %v", err)
	}
	if leer(t, ruta) != "local" || a.Estado(d.ID).Estado != Limpio {
		t.Fatalf("contenido %q estado %v", leer(t, ruta), a.Estado(d.ID))
	}
	limpios := 0
	for _, e := range *eventos {
		if e.Tipo == EventoEstado && e.Estado == Limpio {
			limpios++
		}
	}
	if limpios != 1 {
		t.Fatalf("la resolución debe propagarse una vez: %d", limpios)
	}
}

func TestSobrescribirSiVuelveACambiar(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	_ = os.WriteFile(ruta, []byte("externo 1"), 0o600)
	_, _ = a.Guardar(t.Context(), d.ID)
	_ = os.WriteFile(ruta, []byte("externo 2, más largo"), 0o600)
	if _, err := a.ResolverConflicto(t.Context(), d.ID, Sobrescribir); !validation.Es(err, CodigoConflicto) {
		t.Fatalf("si vuelve a cambiar debe repetirse la comprobación: %v", err)
	}
	if leer(t, ruta) != "externo 2, más largo" {
		t.Fatal("no debe sobrescribirse un cambio que no se vio")
	}
}

func TestRecargarDescartaLocalYSubeRevision(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	_ = os.WriteFile(ruta, []byte("externo"), 0o600)
	_, _ = a.Guardar(t.Context(), d.ID)
	if _, err := a.ResolverConflicto(t.Context(), d.ID, Recargar); err != nil {
		t.Fatal(err)
	}
	txt, rev := a.Texto(d.ID)
	if txt != "externo" || rev != 2 || a.Estado(d.ID).Estado != Limpio {
		t.Fatalf("recargar: %q %d %v", txt, rev, a.Estado(d.ID))
	}
}

func TestDestinoBloqueadoSeReintentaYConserva(t *testing.T) {
	var esperas []time.Duration
	sis := &sistemaPrueba{fallosRenombrar: 2}
	a, _ := nuevoAlmacen(t, func(o *Opciones) {
		o.Sistema = sis
		o.Esperar = func(d time.Duration) { esperas = append(esperas, d) }
	})
	ruta := escribirArchivo(t, "original")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "local")
	if _, err := a.Guardar(t.Context(), d.ID); err != nil {
		t.Fatalf("dos bloqueos y un éxito: %v", err)
	}
	if leer(t, ruta) != "local" || sis.renombres != 3 {
		t.Fatalf("contenido %q, intentos %d", leer(t, ruta), sis.renombres)
	}
	var total time.Duration
	for _, e := range esperas {
		total += e
	}
	if total > time.Second {
		t.Fatalf("los reintentos deben caber en 1 s: %v", esperas)
	}

	sis.fallosRenombrar = 10
	editar(t, a, d.ID, "otra vez")
	_, err := a.Guardar(t.Context(), d.ID)
	if !validation.Es(err, CodigoSinPermiso) {
		t.Fatalf("bloqueo persistente: %v", err)
	}
	var ve *validation.Error
	if !errors.As(err, &ve) || ve.Parametros["motivo"] != "destino-bloqueado" {
		t.Fatalf("motivo del fallo: %v", err)
	}
	if leer(t, ruta) != "local" {
		t.Fatal("el original debe conservarse")
	}
	if tmp := temporales(t, filepath.Dir(ruta)); len(tmp) != 1 {
		t.Fatalf("el temporal debe conservarse para recuperar: %v", tmp)
	}
}

func TestGuardarVariosCompruebaTodosAntesYDeduplica(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	r1 := escribirArchivo(t, "uno")
	r2 := escribirArchivo(t, "dos")
	d1, _ := a.Abrir(r1, "dbml")
	d2, _ := a.Abrir(r2, "dbml")
	d3, _ := a.Nuevo("dbml")
	editar(t, a, d1.ID, "uno local")
	editar(t, a, d2.ID, "dos local")
	_ = os.WriteFile(r2, []byte("dos externo"), 0o600)

	comp := a.ComprobarVarios([]string{d1.ID, d2.ID, d3.ID, d1.ID})
	if len(comp) != 3 {
		t.Fatalf("la comprobación debe deduplicar: %+v", comp)
	}
	estados := map[string]string{}
	for _, c := range comp {
		estados[c.DocumentoID] = c.Situacion
	}
	if estados[d1.ID] != "listo" || estados[d2.ID] != "conflicto" || estados[d3.ID] != "sin-ruta" {
		t.Fatalf("situaciones: %v", estados)
	}
	if leer(t, r1) != "uno" {
		t.Fatal("comprobar no escribe nada")
	}

	res := a.GuardarVarios(t.Context(), []string{d1.ID, d2.ID, d3.ID, d1.ID})
	if len(res) != 3 {
		t.Fatalf("un resultado por documento: %+v", res)
	}
	for _, r := range res {
		switch r.DocumentoID {
		case d1.ID:
			if r.Error != nil || leer(t, r1) != "uno local" {
				t.Fatalf("d1: %v", r.Error)
			}
		case d2.ID:
			if !validation.Es(r.Error, CodigoConflicto) || leer(t, r2) != "dos externo" {
				t.Fatalf("d2: %v", r.Error)
			}
		case d3.ID:
			if !validation.Es(r.Error, CodigoRutaNoValida) {
				t.Fatalf("d3: %v", r.Error)
			}
		}
	}
}

// 002 T022: el guardado múltiple con diario escribe la instantánea tomada al
// preparar; si después hubo ediciones, el documento sigue modificado.
func TestGuardarInstantanea(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	ruta := escribirArchivo(t, "uno")
	d, _ := a.Abrir(ruta, "dbml")
	editar(t, a, d.ID, "dos")
	texto, rev := a.Texto(d.ID)
	editar(t, a, d.ID, "tres")
	if _, err := a.GuardarInstantanea(t.Context(), d.ID, texto, rev); err != nil {
		t.Fatal(err)
	}
	if leer(t, ruta) != "dos" || a.Estado(d.ID).Estado != Modificado {
		t.Fatalf("instantánea: %q %v", leer(t, ruta), a.Estado(d.ID).Estado)
	}
	texto, rev = a.Texto(d.ID)
	if _, err := a.GuardarInstantanea(t.Context(), d.ID, texto, rev); err != nil || a.Estado(d.ID).Estado != Limpio {
		t.Fatalf("instantánea vigente: %v", err)
	}
}
