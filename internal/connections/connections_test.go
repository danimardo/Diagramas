package connections

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/connectors"
)

// 013 T015 y T026 (RF-124, RF-CONEX-01 a RF-CONEX-04, R2-32).

var inicio = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)

type entorno struct {
	b     *Biblioteca
	reloj *clock.Fijo
	zona  string
	ruta  string
}

func nuevo(t *testing.T) *entorno {
	t.Helper()
	e := &entorno{reloj: clock.NuevoFijo(inicio), zona: "Europe/Madrid", ruta: filepath.Join(t.TempDir(), "conexiones.db")}
	b, err := Abrir(t.Context(), e.ruta, Opciones{
		Reloj: e.reloj, ZonaEquipo: func() string { return e.zona },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	e.b = b
	return e
}

func codigo(err error) string {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Codigo
	}
	return ""
}

func produccion(t *testing.T, e *entorno) CategoriaEntorno {
	t.Helper()
	c, err := e.b.CrearCategoria(CategoriaEntorno{Nombre: "Producción", Color: "#c00", Icono: "alerta", Etiqueta: "PRO",
		AvisoAlConectar: true}, ClaseProduccion)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func pruebas(t *testing.T, e *entorno) CategoriaEntorno {
	t.Helper()
	c, err := e.b.CrearCategoria(CategoriaEntorno{Nombre: "Pruebas", Etiqueta: "PRE"}, ClaseNoProduccion)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func global(t *testing.T, e *entorno, cat CategoriaEntorno) Conexion {
	t.Helper()
	c, _, err := e.b.Guardar(Conexion{Nombre: "Ventas", Ambito: AmbitoGlobal, Motor: connectors.MotorPostgres,
		Parametros:  connectors.Parametros{Servidor: "db.local", Puerto: 5432, Base: "ventas", Usuario: "lector"},
		CategoriaID: cat.ID, Etiquetas: []string{"crm"}, CredencialRef: "ref-1"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestClaseNoCambiaAlRenombrar(t *testing.T) { // RF-124, CA-124
	e := nuevo(t)
	pro := produccion(t, e)
	pro.Nombre, pro.Color, pro.Icono, pro.Etiqueta = "Pruebas", "#0c0", "hoja", "PRU"
	cambiada, err := e.b.PersonalizarCategoria(pro)
	if err != nil {
		t.Fatal(err)
	}
	if cambiada.Clase() != ClaseProduccion || cambiada.Nombre != "Pruebas" || cambiada.Etiqueta != "PRU" {
		t.Fatalf("categoría: %+v clase %s", cambiada, cambiada.Clase())
	}
	// La clase tampoco entra por JSON ni por una categoría fabricada.
	var falsa CategoriaEntorno
	if err := json.Unmarshal([]byte(`{"id":"`+pro.ID+`","nombre":"x","etiqueta":"X","clase":"no-produccion"}`), &falsa); err != nil {
		t.Fatal(err)
	}
	if c, _ := e.b.PersonalizarCategoria(falsa); c.Clase() != ClaseProduccion {
		t.Fatal("la clase cambió al personalizar")
	}
	if _, err := e.b.CrearCategoria(CategoriaEntorno{Nombre: "x"}, Clase("otra")); codigo(err) != CodigoNoValida {
		t.Fatalf("clase desconocida: %v", err)
	}
	if _, err := e.b.CrearCategoria(CategoriaEntorno{Nombre: "x", Etiqueta: ""}, ClaseNoProduccion); codigo(err) != CodigoNoValida {
		t.Fatalf("sin etiqueta legible (RF-CONEX-01): %v", err)
	}
}

func TestPorDefectoYPersistencia(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "conexiones.db")
	b, err := Abrir(t.Context(), ruta, Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	cats := b.Categorias()
	var nombres []string
	for _, c := range cats {
		nombres = append(nombres, c.Nombre+"/"+string(c.Clase()))
	}
	if !slices.Equal(nombres, []string{"Desarrollo/no-produccion", "Pruebas/no-produccion", "Preproducción/no-produccion", "Producción/produccion"}) {
		t.Fatalf("categorías por defecto: %v", nombres)
	}
	pro := cats[3]
	pro.Nombre = "Real"
	if _, err = b.PersonalizarCategoria(pro); err != nil {
		t.Fatal(err)
	}
	g, _, err := b.Guardar(Conexion{Nombre: "G", Ambito: AmbitoGlobal, Motor: connectors.MotorSQLite,
		Parametros: connectors.Parametros{Ruta: `C:\datos\a.db`}, CategoriaID: pro.ID, Favorita: true, Carpeta: "Clientes"})
	if err != nil {
		t.Fatal(err)
	}
	if err = b.Autorizar("proyecto-a", g.ID, []string{"L-V 08:00"}, ""); err != nil {
		t.Fatal(err)
	}
	if err = b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err = Abrir(t.Context(), ruta, Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	if c, ok := b.Categoria(pro.ID); !ok || c.Nombre != "Real" || c.Clase() != ClaseProduccion {
		t.Fatalf("categoría tras reabrir: %+v", c)
	}
	if c, ok := b.Conexion(g.ID); !ok || !c.Favorita || c.Carpeta != "Clientes" || c.Huella == "" {
		t.Fatalf("conexión tras reabrir: %+v", c)
	}
	if ok, motivo := b.AutomaticaPermitida("proyecto-a", g.ID); !ok {
		t.Fatalf("autorización tras reabrir: %s", motivo)
	}
}

func TestHuellaSensible(t *testing.T) { // RF-CONEX-04, R2-32
	e := nuevo(t)
	pro, pre := produccion(t, e), pruebas(t, e)
	base := global(t, e, pro)
	sensibles := map[string]func(*Conexion){
		"servidor":      func(c *Conexion) { c.Parametros.Servidor = "otro" },
		"instancia":     func(c *Conexion) { c.Parametros.Instancia = "B" },
		"puerto":        func(c *Conexion) { c.Parametros.Puerto = 5433 },
		"base":          func(c *Conexion) { c.Parametros.Base = "otra" },
		"ruta":          func(c *Conexion) { c.Parametros.Ruta = `C:\x.db` },
		"dsn":           func(c *Conexion) { c.Parametros.DSN = "x" },
		"controlador":   func(c *Conexion) { c.Parametros.Controlador = "x" },
		"usuario":       func(c *Conexion) { c.Parametros.Usuario = "otro" },
		"credencial":    func(c *Conexion) { c.CredencialRef = "ref-2" },
		"autenticacion": func(c *Conexion) { c.Parametros.Autenticacion = connectors.AutenticacionWindows },
		"opciones":      func(c *Conexion) { c.Parametros.Opciones = map[string]string{"sslmode": "disable"} },
		"motor":         func(c *Conexion) { c.Motor = connectors.MotorMySQL },
		"entorno":       func(c *Conexion) { c.CategoriaID = pre.ID },
	}
	h0 := e.b.Huella(base)
	if len(h0) != 64 {
		t.Fatalf("huella: %q", h0)
	}
	for nombre, cambiar := range sensibles {
		c := base
		c.Parametros.Opciones = nil
		cambiar(&c)
		if e.b.Huella(c) == h0 {
			t.Errorf("%s no cambia la huella", nombre)
		}
	}
	visuales := map[string]func(*Conexion){
		"nombre":    func(c *Conexion) { c.Nombre = "Otro" },
		"etiquetas": func(c *Conexion) { c.Etiquetas = []string{"z"} },
		"carpeta":   func(c *Conexion) { c.Carpeta = "Z" },
		"favorita":  func(c *Conexion) { c.Favorita = true },
		"tiempos":   func(c *Conexion) { c.Tiempos.Conectar = time.Minute },
	}
	for nombre, cambiar := range visuales {
		c := base
		cambiar(&c)
		if e.b.Huella(c) != h0 {
			t.Errorf("%s cambia la huella", nombre)
		}
	}
	// T026: en producción, la zona del equipo forma parte de la huella.
	e.zona = "America/Bogota"
	if e.b.Huella(base) == h0 {
		t.Error("la zona del equipo no cuenta en producción")
	}
	c := base
	c.CategoriaID = pre.ID
	h1 := e.b.Huella(c)
	e.zona = "Asia/Tokyo"
	if e.b.Huella(c) != h1 {
		t.Error("la zona del equipo cuenta fuera de producción")
	}
	// La huella no contiene datos en claro.
	if strings.Contains(h0, "db.local") {
		t.Error("huella en claro")
	}
}

func TestAutorizacionPorProyectoEInvalidacion(t *testing.T) { // RF-124, CA-124, CA-CONEX-06, CA-CONEX-08, CA-CONEX-09
	e := nuevo(t)
	pro, pre := produccion(t, e), pruebas(t, e)
	g := global(t, e, pro)
	if ok, motivo := e.b.AutomaticaPermitida("A", g.ID); ok || motivo != MotivoSinAutorizacion {
		t.Fatalf("producción sin aceptar: %v %s", ok, motivo)
	}
	if err := e.b.Autorizar("A", g.ID, []string{"diario 07:00"}, ""); err != nil {
		t.Fatal(err)
	}
	if ok, _ := e.b.AutomaticaPermitida("A", g.ID); !ok {
		t.Fatal("A aceptado y no permitido")
	}
	if ok, _ := e.b.AutomaticaPermitida("B", g.ID); ok {
		t.Fatal("aceptar en A autorizó a B")
	}
	// Cambios visuales: se conserva (CA-CONEX-09).
	g.Nombre, g.Etiquetas = "Ventas (real)", []string{"crm", "pro"}
	g, cambio, err := e.b.Guardar(g)
	if err != nil || cambio.Sensible || len(cambio.Invalidadas) != 0 {
		t.Fatalf("cambio visual: %+v %v", cambio, err)
	}
	if ok, _ := e.b.AutomaticaPermitida("A", g.ID); !ok {
		t.Fatal("un cambio visual invalidó la autorización")
	}
	// Cambio sensible: se invalida (CA-CONEX-08).
	g.Parametros.Servidor = "db2.local"
	g, cambio, err = e.b.Guardar(g)
	if err != nil || !cambio.Sensible || !slices.Equal(cambio.Invalidadas, []string{"A"}) {
		t.Fatalf("cambio sensible: %+v %v", cambio, err)
	}
	if ok, motivo := e.b.AutomaticaPermitida("A", g.ID); ok || motivo != MotivoHuellaCambiada {
		t.Fatalf("tras cambio sensible: %v %s", ok, motivo)
	}
	if err = e.b.Autorizar("A", g.ID, []string{"diario 07:00"}, ""); err != nil {
		t.Fatal(err)
	}
	// T026: un cambio de zona del equipo invalida en producción.
	e.zona = "UTC"
	if ok, motivo := e.b.AutomaticaPermitida("A", g.ID); ok || motivo != MotivoHuellaCambiada {
		t.Fatalf("tras cambiar la zona: %v %s", ok, motivo)
	}
	e.zona = "Europe/Madrid"
	// Suspensión temporal (RF-CONEX-03).
	if err = e.b.Suspender("A", g.ID, inicio.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if ok, motivo := e.b.AutomaticaPermitida("A", g.ID); ok || motivo != MotivoSuspendida {
		t.Fatalf("suspendida: %v %s", ok, motivo)
	}
	e.reloj.Avanzar(time.Hour)
	if ok, _ := e.b.AutomaticaPermitida("A", g.ID); !ok {
		t.Fatal("no se reanudó tras la pausa")
	}
	// Fuera de producción no hace falta aceptación.
	d, _, err := e.b.Guardar(Conexion{Nombre: "Dev", Ambito: AmbitoProyecto, ProyectoID: "A", Motor: connectors.MotorSQLite,
		Parametros: connectors.Parametros{Ruta: `C:\d.db`}, CategoriaID: pre.ID})
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := e.b.AutomaticaPermitida("A", d.ID); !ok {
		t.Fatal("no producción exige aceptación")
	}
	// Pasar a producción una conexión de pruebas exige autorización (CA-CONEX-06).
	d, _, err = e.b.Mover(d.ID, pro.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ok, motivo := e.b.AutomaticaPermitida("A", d.ID); ok || motivo != MotivoSinAutorizacion {
		t.Fatalf("pasada a producción: %v %s", ok, motivo)
	}
	if err := e.b.Autorizar("A", "inexistente", nil, ""); codigo(err) != CodigoNoEncontrada {
		t.Fatalf("autorizar inexistente: %v", err)
	}
}

func TestSacarDeProduccionExigeConfirmacion(t *testing.T) { // RF-124, CA-124
	e := nuevo(t)
	pro, pre := produccion(t, e), pruebas(t, e)
	g := global(t, e, pro)
	otra := global(t, e, pro)
	if _, _, err := e.b.Mover(g.ID, pre.ID, nil); codigo(err) != CodigoConfirmacion {
		t.Fatalf("sin confirmación: %v", err)
	}
	// Una confirmación de otra conexión no vale.
	if _, _, err := e.b.Mover(g.ID, pre.ID, &Confirmacion{ConexionID: otra.ID}); codigo(err) != CodigoConfirmacion {
		t.Fatalf("confirmación ajena: %v", err)
	}
	// Tampoco por Guardar.
	g2 := g
	g2.CategoriaID = pre.ID
	if _, _, err := e.b.Guardar(g2); codigo(err) != CodigoConfirmacion {
		t.Fatalf("sacar por Guardar: %v", err)
	}
	if c, _ := e.b.Conexion(g.ID); c.CategoriaID != pro.ID {
		t.Fatal("se movió sin confirmación")
	}
	movida, cambio, err := e.b.Mover(g.ID, pre.ID, &Confirmacion{ConexionID: g.ID})
	if err != nil || movida.CategoriaID != pre.ID || !cambio.Sensible {
		t.Fatalf("con confirmación: %+v %+v %v", movida, cambio, err)
	}
	// Entre categorías de producción no hace falta confirmación.
	pro2, _ := e.b.CrearCategoria(CategoriaEntorno{Nombre: "Producción UE", Etiqueta: "PRO-UE"}, ClaseProduccion)
	if _, _, err := e.b.Mover(otra.ID, pro2.ID, nil); err != nil {
		t.Fatalf("producción a producción: %v", err)
	}
	if _, _, err := e.b.Mover(otra.ID, "no-existe", nil); codigo(err) != CodigoNoEncontrada {
		t.Fatalf("categoría inexistente: %v", err)
	}
}

func TestAmbitosYSinSecretos(t *testing.T) { // RF-CONEX-01, CA-CONEX-01, CA-CONEX-02
	e := nuevo(t)
	pre := pruebas(t, e)
	g := global(t, e, pre)
	propia, _, err := e.b.Guardar(Conexion{Nombre: "Propia", Ambito: AmbitoProyecto, ProyectoID: "A", Motor: connectors.MotorSQLite,
		Parametros: connectors.Parametros{Ruta: `C:\p.db`}, CategoriaID: pre.ID})
	if err != nil {
		t.Fatal(err)
	}
	ids := func(cs []Conexion) []string {
		var r []string
		for _, c := range cs {
			r = append(r, c.ID)
		}
		slices.Sort(r)
		return r
	}
	esperadoA := []string{g.ID, propia.ID}
	slices.Sort(esperadoA)
	if got := ids(e.b.Disponibles("A")); !slices.Equal(got, esperadoA) {
		t.Fatalf("A: %v", got)
	}
	if got := ids(e.b.Disponibles("B")); !slices.Equal(got, []string{g.ID}) {
		t.Fatalf("B ve la exclusiva de A: %v", got)
	}
	// La exportación al proyecto no lleva secretos ni la huella local.
	datos, err := ExportarProyecto(e.b.Disponibles("A"))
	if err != nil {
		t.Fatal(err)
	}
	for _, prohibido := range []string{"secreto", "password", "pwd", "huella", "\"ref-1\"x"} {
		if strings.Contains(strings.ToLower(string(datos)), prohibido) {
			t.Errorf("la exportación contiene %q: %s", prohibido, datos)
		}
	}
	importadas, err := ImportarProyecto(datos)
	if err != nil || len(importadas) != 2 {
		t.Fatalf("importar: %v %v", importadas, err)
	}
	// Importar en otra biblioteca conserva los ID del proyecto.
	otra := nuevo(t)
	otraPre := pruebas(t, otra)
	for _, c := range importadas {
		c.CategoriaID = otraPre.ID
		if g, _, err := otra.b.Guardar(c); err != nil || g.ID != c.ID {
			t.Fatalf("importar en otra biblioteca: %v %v", g.ID, err)
		}
	}
	// Validaciones de entrada.
	malas := []Conexion{
		{Nombre: "", Ambito: AmbitoGlobal, Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: `C:\a.db`}, CategoriaID: pre.ID},
		{Nombre: "x", Ambito: "otro", Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: `C:\a.db`}, CategoriaID: pre.ID},
		{Nombre: "x", Ambito: AmbitoProyecto, Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: `C:\a.db`}, CategoriaID: pre.ID},
		{Nombre: "x", Ambito: AmbitoGlobal, ProyectoID: "A", Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: `C:\a.db`}, CategoriaID: pre.ID},
		{Nombre: "x", Ambito: AmbitoGlobal, Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: `C:\a.db`}, CategoriaID: "nada"},
		{Nombre: "x", Ambito: AmbitoGlobal, Motor: connectors.MotorPostgres, Parametros: connectors.Parametros{Servidor: "h", Opciones: map[string]string{"password": "x"}}, CategoriaID: pre.ID},
		{Nombre: "x", Ambito: AmbitoGlobal, Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: `C:\a.db`}, CategoriaID: pre.ID, Etiquetas: []string{"a\x00"}},
	}
	for i, m := range malas {
		if _, _, err := e.b.Guardar(m); err == nil {
			t.Errorf("caso %d aceptado", i)
		}
	}
	// Recuperación: borrar y volver a crear.
	if err := e.b.Borrar(propia.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.b.Conexion(propia.ID); ok {
		t.Fatal("no se borró")
	}
	if err := e.b.Borrar(propia.ID); codigo(err) != CodigoNoEncontrada {
		t.Fatalf("borrar dos veces: %v", err)
	}
}
