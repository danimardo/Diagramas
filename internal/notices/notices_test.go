package notices

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/validation"
)

// 014 T012 (RF-059e a RF-059m, RF-ACL-065, D-014-3): avisos locales con
// reloj simulado.

type entorno struct {
	t     *testing.T
	reloj *clock.Fijo
	a     *Almacen
	ruta  string
}

func nuevo(t *testing.T) *entorno {
	t.Helper()
	e := &entorno{t: t, reloj: clock.NuevoFijo(time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)), ruta: filepath.Join(t.TempDir(), "avisos.db")}
	e.abrir()
	return e
}

func (e *entorno) abrir() {
	e.t.Helper()
	a, err := Abrir(e.t.Context(), e.ruta, Opciones{Reloj: e.reloj})
	if err != nil {
		e.t.Fatal(err)
	}
	e.a = a
	e.t.Cleanup(func() { _ = a.Cerrar() })
}

func columnaBorrada(objeto string) Deteccion {
	return Deteccion{ProyectoID: "p1", ConexionID: "c1", Objeto: "columna:ventas.pedidos." + objeto, Tabla: "tabla:ventas.pedidos",
		Esquema: "ventas", ElementoTipo: "columna", Tipo: "baja", Antes: "int"}
}

func registrar(t *testing.T, e *entorno, d Deteccion) Resultado {
	t.Helper()
	r, err := e.a.Registrar(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRepeticionesDelMismoCambioSeAgrupan(t *testing.T) {
	e := nuevo(t)
	d := columnaBorrada("importe")
	var primero Resultado
	for i := range 3 { // 09:00, 09:15, 09:30
		r := registrar(t, e, d)
		if i == 0 {
			primero = r
			if r.Estado != Nuevo {
				t.Fatalf("estado: %s", r.Estado)
			}
		}
		e.reloj.Avanzar(15 * time.Minute)
	}
	avisos := e.a.Listar(Filtro{Proyecto: "p1"})
	if len(avisos) != 1 {
		t.Fatalf("un solo aviso: %d", len(avisos))
	}
	a := avisos[0]
	if a.ID != primero.Aviso.ID || a.Repeticiones != 2 || !a.Primera.Equal(time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)) ||
		!a.Ultima.Equal(time.Date(2026, 12, 21, 9, 30, 0, 0, time.UTC)) {
		t.Fatalf("aviso agrupado: %+v", a)
	}
	// Otro cambio en la misma tabla no cuenta como repetición.
	registrar(t, e, columnaBorrada("total"))
	if n := len(e.a.Listar(Filtro{Proyecto: "p1"})); n != 2 {
		t.Fatalf("otro cambio es otro aviso: %d", n)
	}
	// La misma huella en otra conexión es otro aviso (proyecto y conexión forman parte de la identidad).
	otra := d
	otra.ConexionID = "c2"
	registrar(t, e, otra)
	if n := len(e.a.Listar(Filtro{Proyecto: "p1"})); n != 3 {
		t.Fatalf("misma diferencia en otra conexión: %d", n)
	}
}

func regla(id, ambito, objetivo, tipo string, imp Importancia, prioridad int) Regla {
	return Regla{ID: id, ProyectoID: "p1", Ambito: ambito, Objetivo: objetivo, TipoCambio: tipo, Importancia: imp, Prioridad: prioridad}
}

func TestPrecedenciaDeReglas(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := columnaBorrada("importe")
	guardar := func(rs ...Regla) {
		t.Helper()
		for _, r := range rs {
			if err := e.a.GuardarRegla(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
	}
	clasificar := func() Clasificacion { t.Helper(); return e.a.Clasificar(d) }

	// Sin reglas, vale la predeterminada de D-014-3.
	if c := clasificar(); c.Importancia != Alta || !c.Predeterminada || len(c.Reglas) != 0 {
		t.Fatalf("predeterminada: %+v", c)
	}
	// Reglas generales del proyecto, del esquema y de la tabla: gana la de la tabla.
	guardar(regla("proy", AmbitoProyecto, "", "", Baja, 0), regla("esq", AmbitoEsquema, "ventas", "", Media, 0), regla("tab", AmbitoTabla, "tabla:ventas.pedidos", "", Informativa, 0))
	if c := clasificar(); c.Importancia != Informativa || !slices.Equal(c.Reglas, []string{"tab"}) || c.Predeterminada {
		t.Fatalf("tabla sobre esquema sobre proyecto: %+v", c)
	}
	// Una regla de eliminaciones en la tabla prevalece solo para ese tipo de cambio.
	guardar(regla("tab-baja", AmbitoTabla, "tabla:ventas.pedidos", "baja", Alta, 0))
	if c := clasificar(); c.Importancia != Alta || !slices.Equal(c.Reglas, []string{"tab-baja"}) {
		t.Fatalf("regla limitada al tipo: %+v", c)
	}
	alta := d
	alta.Tipo = "alta"
	if c := e.a.Clasificar(alta); !slices.Equal(c.Reglas, []string{"tab"}) {
		t.Fatalf("la regla de eliminaciones no afecta a las altas: %+v", c)
	}
	// Regla de proyecto limitada a eliminaciones frente a regla de tabla general: prevalece la de tabla (RF-ACL-065).
	if err := e.a.BorrarRegla(ctx, "p1", "tab-baja"); err != nil {
		t.Fatal(err)
	}
	guardar(regla("proy-baja", AmbitoProyecto, "", "baja", Alta, 0))
	if c := clasificar(); !slices.Equal(c.Reglas, []string{"tab"}) {
		t.Fatalf("el ámbito pesa más que la restricción por tipo: %+v", c)
	}
	// Una regla fuera de alcance (otra tabla) no interviene.
	guardar(regla("otra", AmbitoTabla, "tabla:ventas.otra", "", Alta, 0))
	if c := clasificar(); slices.Contains(c.Reglas, "otra") {
		t.Fatalf("regla ajena: %+v", c)
	}
}

func TestEmpateDePrioridadYImportanciaMuestraLasReglas(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := columnaBorrada("importe")
	for _, r := range []Regla{regla("a", AmbitoEsquema, "ventas", "", Baja, 0), regla("b", AmbitoEsquema, "ventas", "", Media, 0)} {
		if err := e.a.GuardarRegla(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	// Igual prioridad y distinta importancia: la mayor.
	if c := e.a.Clasificar(d); c.Importancia != Media || !slices.Equal(c.Reglas, []string{"b"}) {
		t.Fatalf("mayor importancia: %+v", c)
	}
	// Dar prioridad superior a la otra refleja la configuración elegida.
	if err := e.a.GuardarRegla(ctx, regla("a", AmbitoEsquema, "ventas", "", Baja, 5)); err != nil {
		t.Fatal(err)
	}
	if c := e.a.Clasificar(d); c.Importancia != Baja || !slices.Equal(c.Reglas, []string{"a"}) {
		t.Fatalf("prioridad explícita: %+v", c)
	}
	// Igual prioridad e importancia: se muestran las dos reglas y un solo aviso.
	for _, r := range []Regla{regla("a", AmbitoEsquema, "ventas", "", Media, 0), regla("b", AmbitoEsquema, "ventas", "", Media, 0)} {
		if err := e.a.GuardarRegla(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	c := e.a.Clasificar(d)
	if c.Importancia != Media || !slices.Equal(c.Reglas, []string{"a", "b"}) {
		t.Fatalf("reglas que sustentan el resultado: %+v", c)
	}
	registrar(t, e, d)
	registrar(t, e, d)
	if n := len(e.a.Listar(Filtro{Proyecto: "p1"})); n != 1 {
		t.Fatalf("un solo aviso: %d", n)
	}
	// Las reglas no modifican los controles de riesgo de 015: la importancia es solo una etiqueta.
	if got := e.a.Listar(Filtro{Proyecto: "p1"})[0]; got.Importancia != Media || !slices.Equal(got.Reglas, []string{"a", "b"}) {
		t.Fatalf("el aviso identifica las reglas: %+v", got)
	}
}

func TestClasificacionPredeterminada(t *testing.T) {
	casos := []struct {
		nombre string
		d      Deteccion
		quiero Importancia
	}{
		{"borrar tabla", Deteccion{ElementoTipo: "tabla", Tipo: "baja"}, Alta},
		{"borrar columna", Deteccion{ElementoTipo: "columna", Tipo: "baja"}, Alta},
		{"quitar clave primaria", Deteccion{ElementoTipo: "clave", Tipo: "baja"}, Alta},
		{"quitar clave foránea", Deteccion{ElementoTipo: "foranea", Tipo: "baja"}, Alta},
		{"tipo con pérdida", Deteccion{ElementoTipo: "columna", Tipo: "cambio", Aspecto: "tipo", Antes: "numeric(12,2)", Despues: "numeric(8,2)"}, Alta},
		{"texto más corto", Deteccion{ElementoTipo: "columna", Tipo: "cambio", Aspecto: "tipo", Antes: "varchar(100)", Despues: "varchar(20)"}, Alta},
		{"tipo sin pérdida", Deteccion{ElementoTipo: "columna", Tipo: "cambio", Aspecto: "tipo", Antes: "int", Despues: "bigint"}, Media},
		{"texto más largo", Deteccion{ElementoTipo: "columna", Tipo: "cambio", Aspecto: "tipo", Antes: "varchar(20)", Despues: "varchar(100)"}, Media},
		{"nulabilidad", Deteccion{ElementoTipo: "columna", Tipo: "cambio", Aspecto: "nula", Antes: "false", Despues: "true"}, Media},
		{"índice único", Deteccion{ElementoTipo: "indice", Tipo: "alta", Unico: true}, Media},
		{"columna nueva nula", Deteccion{ElementoTipo: "columna", Tipo: "alta", Nula: true}, Baja},
		{"índice no único", Deteccion{ElementoTipo: "indice", Tipo: "alta"}, Baja},
		{"tabla nueva", Deteccion{ElementoTipo: "tabla", Tipo: "alta"}, Baja},
		{"vista cambia", Deteccion{ElementoTipo: "vista", Tipo: "cambio", Aspecto: "definicion"}, Informativa},
		{"rutina cambia", Deteccion{ElementoTipo: "funcion", Tipo: "cambio", Aspecto: "definicion"}, Informativa},
		{"trigger cambia", Deteccion{ElementoTipo: "trigger", Tipo: "cambio", Aspecto: "definicion"}, Informativa},
		{"secuencia cambia", Deteccion{ElementoTipo: "secuencia", Tipo: "cambio", Aspecto: "definicion"}, Informativa},
	}
	for _, c := range casos {
		if got := Predeterminada(c.d); got != c.quiero {
			t.Errorf("%s: %s, esperada %s", c.nombre, got, c.quiero)
		}
	}
}

func TestImpactoDeLasDependencias(t *testing.T) {
	e := nuevo(t)
	// Dos eliminaciones equivalentes: la columna usada por vistas refleja el mayor impacto.
	conVistas := columnaBorrada("importe")
	conVistas.Dependientes = 3
	sin := columnaBorrada("nota")
	rv := registrar(t, e, conVistas)
	rs := registrar(t, e, sin)
	if rv.Aviso.Impacto <= rs.Aviso.Impacto || rv.Aviso.Dependientes != 3 {
		t.Fatalf("impacto: %+v frente a %+v", rv.Aviso, rs.Aviso)
	}
	if rs.Aviso.DependenciasDesconocidas {
		t.Fatal("con cobertura completa, la ausencia de dependencias está comprobada")
	}
	// Con cobertura parcial se distinguen las dependencias desconocidas de la ausencia comprobada.
	parcial := columnaBorrada("otra")
	parcial.DependenciasDesconocidas = true
	if r := registrar(t, e, parcial); !r.Aviso.DependenciasDesconocidas {
		t.Fatalf("dependencias desconocidas: %+v", r.Aviso)
	}
	// Una importancia menor se sube un nivel si hay dependientes: nunca por encima de alta.
	nueva := Deteccion{ProyectoID: "p1", ConexionID: "c1", Objeto: "columna:ventas.pedidos.n", Tabla: "tabla:ventas.pedidos", ElementoTipo: "columna",
		Tipo: "alta", Nula: true, Dependientes: 2}
	if r := registrar(t, e, nueva); r.Aviso.Importancia != Media {
		t.Fatalf("la importancia sube con los dependientes: %+v", r.Aviso)
	}
}

func TestResolucionHistorialYLimpiezaA30Dias(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	var ids []string
	for _, n := range []string{"a", "b", "c", "pendiente"} {
		ids = append(ids, registrar(t, e, columnaBorrada(n)).Aviso.ID)
	}
	e.reloj.Avanzar(60 * 24 * time.Hour) // detectados hace 60 días
	for i, motivo := range []string{ResolucionDesaparecido, ResolucionIncorporado, ResolucionDescartado} {
		if err := e.a.Resolver(ctx, ids[i], motivo); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.a.Resolver(ctx, ids[0], "inventado"); !validation.Es(err, CodigoResolucionNoValida) {
		t.Fatalf("motivo no válido: %v", err)
	}
	// Antes de 30 días desde la resolución, la limpieza conserva todo.
	e.reloj.Avanzar(29 * 24 * time.Hour)
	if n, err := e.a.Limpiar(ctx); err != nil || n != 0 {
		t.Fatalf("limpieza prematura: %d %v", n, err)
	}
	if len(e.a.Listar(Filtro{Proyecto: "p1", Estado: EstadoResuelto})) != 3 {
		t.Fatal("el historial conserva los tres avisos resueltos")
	}
	// Cumplido el plazo solo se elimina lo resuelto; lo pendiente se conserva con independencia de su antigüedad.
	e.reloj.Avanzar(24 * time.Hour)
	if n, err := e.a.Limpiar(ctx); err != nil || n != 3 {
		t.Fatalf("limpieza: %d %v", n, err)
	}
	pend := e.a.Listar(Filtro{Proyecto: "p1"})
	if len(pend) != 1 || pend[0].ID != ids[3] || pend[0].Estado != EstadoPendiente {
		t.Fatalf("pendientes: %+v", pend)
	}
	// Resolver deja fecha, hora y motivo.
	if err := e.a.Resolver(ctx, ids[3], ResolucionDescartado); err != nil {
		t.Fatal(err)
	}
	r := e.a.Listar(Filtro{Proyecto: "p1", Estado: EstadoResuelto})[0]
	if r.Resolucion != ResolucionDescartado || !r.ResueltoEn.Equal(e.reloj.Ahora()) {
		t.Fatalf("resolución: %+v", r)
	}
}

func TestConciliarResuelveSoloLoConfirmadamenteDesaparecido(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := columnaBorrada("importe")
	h := d.Huella()
	registrar(t, e, d)
	e.reloj.Avanzar(15 * time.Minute)
	registrar(t, e, d)
	// La consulta no leyó el objeto afectado: el aviso sigue pendiente.
	n, err := e.a.Conciliar(ctx, "p1", "c1", map[string]bool{}, func(objeto string) bool { return true })
	if err != nil || n != 0 {
		t.Fatalf("no leído: %d %v", n, err)
	}
	if got := e.a.Listar(Filtro{Proyecto: "p1"}); len(got) != 1 {
		t.Fatalf("debe seguir pendiente: %+v", got)
	}
	// Recuperado el acceso, la diferencia ha desaparecido: resolución automática con fechas y contador.
	e.reloj.Avanzar(15 * time.Minute)
	n, err = e.a.Conciliar(ctx, "p1", "c1", map[string]bool{}, func(string) bool { return false })
	if err != nil || n != 1 {
		t.Fatalf("conciliar: %d %v", n, err)
	}
	r := e.a.Listar(Filtro{Proyecto: "p1", Estado: EstadoResuelto})
	if len(r) != 1 || r[0].Resolucion != ResolucionDesaparecido || r[0].Repeticiones != 1 ||
		!r[0].Primera.Equal(time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)) || !r[0].ResueltoEn.Equal(e.reloj.Ahora()) {
		t.Fatalf("historial: %+v", r)
	}
	// Una diferencia vigente no se resuelve.
	registrar(t, e, columnaBorrada("total"))
	if n, _ := e.a.Conciliar(ctx, "p1", "c1", map[string]bool{columnaBorrada("total").Huella(): true}, func(string) bool { return false }); n != 0 {
		t.Fatalf("la diferencia sigue vigente: %d", n)
	}
	_ = h
}

func TestExclusionPorPlazo(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := columnaBorrada("importe")
	id := registrar(t, e, d).Aviso.ID
	hasta := e.reloj.Ahora().Add(48 * time.Hour)
	if err := e.a.Descartar(ctx, id, ModoPlazo, hasta, "lo acepta el equipo"); err != nil {
		t.Fatal(err)
	}
	if r := registrar(t, e, d); r.Estado != Silenciado {
		t.Fatalf("durante el plazo la misma diferencia no genera avisos: %s", r.Estado)
	}
	e.reloj.Avanzar(49 * time.Hour)
	if r := registrar(t, e, d); r.Estado != Nuevo {
		t.Fatalf("tras el vencimiento vuelve a avisar: %s", r.Estado)
	}
	// El aviso original sigue resuelto durante su retención.
	if len(e.a.Listar(Filtro{Proyecto: "p1", Estado: EstadoResuelto})) != 1 {
		t.Fatal("el aviso descartado queda en el historial")
	}
	// Un plazo no válido se rechaza.
	id2 := registrar(t, e, columnaBorrada("x")).Aviso.ID
	if err := e.a.Descartar(ctx, id2, ModoPlazo, e.reloj.Ahora().Add(-time.Hour), ""); !validation.Es(err, CodigoExclusionNoValida) {
		t.Fatalf("plazo pasado: %v", err)
	}
	if err := e.a.Descartar(ctx, id2, "siempre", time.Time{}, ""); !validation.Es(err, CodigoExclusionNoValida) {
		t.Fatalf("modo no válido: %v", err)
	}
}

func TestExclusionMientrasSeaIdentica(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := Deteccion{ProyectoID: "p1", ConexionID: "c1", Objeto: "columna:ventas.pedidos.importe", Tabla: "tabla:ventas.pedidos", ElementoTipo: "columna",
		Tipo: "cambio", Aspecto: "tipo", Antes: "numeric(10,2)", Despues: "numeric(12,2)"}
	id := registrar(t, e, d).Aviso.ID
	if err := e.a.Descartar(ctx, id, ModoIdentica, time.Time{}, ""); err != nil {
		t.Fatal(err)
	}
	if r := registrar(t, e, d); r.Estado != Silenciado {
		t.Fatalf("la misma diferencia sigue silenciada: %s", r.Estado)
	}
	// Se modifica de nuevo la definición: la nueva diferencia avisa.
	cambiada := d
	cambiada.Despues = "numeric(14,2)"
	if r := registrar(t, e, cambiada); r.Estado != Nuevo {
		t.Fatalf("una diferencia distinta avisa: %s", r.Estado)
	}
	// Si la diferencia desaparece de forma confirmada y reaparece, es una detección nueva.
	if _, err := e.a.Conciliar(ctx, "p1", "c1", map[string]bool{}, func(string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	if r := registrar(t, e, d); r.Estado != Nuevo {
		t.Fatalf("tras desaparecer y reaparecer es nueva: %s", r.Estado)
	}
}

func TestExclusionPermanenteSobreviveALaLimpiezaYSePuedeRevisarYBorrar(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := columnaBorrada("importe")
	id := registrar(t, e, d).Aviso.ID
	if err := e.a.Descartar(ctx, id, ModoPermanente, time.Time{}, "tabla de histórico"); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(31 * 24 * time.Hour)
	if _, err := e.a.Limpiar(ctx); err != nil {
		t.Fatal(err)
	}
	ex := e.a.Exclusiones("p1")
	if len(ex) != 1 || ex[0].Modo != ModoPermanente || ex[0].Motivo != "tabla de histórico" {
		t.Fatalf("la regla permanente sigue disponible para revisión: %+v", ex)
	}
	if r := registrar(t, e, d); r.Estado != Silenciado {
		t.Fatalf("silencia el mismo cambio: %s", r.Estado)
	}
	// No silencia cambios ajenos a su alcance: otro objeto, otro tipo de cambio u otra conexión.
	otro := columnaBorrada("total")
	cambio := d
	cambio.Tipo, cambio.Aspecto, cambio.Antes, cambio.Despues = "cambio", "tipo", "int", "bigint"
	otraConexion := d
	otraConexion.ConexionID = "c2"
	for _, x := range []Deteccion{otro, cambio, otraConexion} {
		if r := registrar(t, e, x); r.Estado != Nuevo {
			t.Fatalf("un cambio ajeno no debe silenciarse: %+v → %s", x, r.Estado)
		}
	}
	// Eliminar la regla vuelve a notificar.
	if err := e.a.BorrarExclusion(ctx, "p1", ex[0].ID); err != nil {
		t.Fatal(err)
	}
	if r := registrar(t, e, d); r.Estado != Nuevo {
		t.Fatalf("sin la regla vuelve a notificar: %s", r.Estado)
	}
}

func TestAvisosYExclusionesSonLocalesPorUsuario(t *testing.T) {
	e1 := nuevo(t)
	e2 := nuevo(t) // otra cuenta del sistema: otro almacén
	d := columnaBorrada("importe")
	id := registrar(t, e1, d).Aviso.ID
	if err := e1.a.Descartar(t.Context(), id, ModoPermanente, time.Time{}, ""); err != nil {
		t.Fatal(err)
	}
	// Vuelve a abrir el proyecto: la exclusión sigue vigente para el primero.
	if err := e1.a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	e1.abrir()
	if r := registrar(t, e1, d); r.Estado != Silenciado {
		t.Fatalf("la exclusión persiste: %s", r.Estado)
	}
	if r := registrar(t, e2, d); r.Estado != Nuevo {
		t.Fatalf("el segundo usuario recibe el aviso: %s", r.Estado)
	}
	if len(e2.a.Exclusiones("p1")) != 0 {
		t.Fatal("las exclusiones no se comparten")
	}
}

func TestRecordatoriosPorImportanciaSinContarDetecciones(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	alta := columnaBorrada("importe")
	baja := Deteccion{ProyectoID: "p1", ConexionID: "c1", Objeto: "tabla:ventas.nueva", Tabla: "tabla:ventas.nueva", ElementoTipo: "tabla", Tipo: "alta"}
	registrar(t, e, alta)
	registrar(t, e, baja)
	if err := e.a.ConfigurarRecordatorio(ctx, Alta, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := e.a.ConfigurarRecordatorio(ctx, Baja, 0); err != nil {
		t.Fatal(err)
	}
	if got := e.a.Recordatorios(ctx); len(got) != 0 {
		t.Fatalf("antes del plazo: %+v", got)
	}
	e.reloj.Avanzar(25 * time.Hour)
	got := e.a.Recordatorios(ctx)
	if len(got) != 1 || got[0].Importancia != Alta || got[0].Repeticiones != 0 {
		t.Fatalf("solo se recuerda la categoría activada y sin contar como detección: %+v", got)
	}
	if again := e.a.Recordatorios(ctx); len(again) != 0 {
		t.Fatalf("un recordatorio no se repite hasta el siguiente plazo: %+v", again)
	}
	// Un aviso resuelto no genera recordatorios.
	e.reloj.Avanzar(25 * time.Hour)
	if err := e.a.Resolver(ctx, got[0].ID, ResolucionIncorporado); err != nil {
		t.Fatal(err)
	}
	if got := e.a.Recordatorios(ctx); len(got) != 0 {
		t.Fatalf("resuelto: %+v", got)
	}
	if err := e.a.ConfigurarRecordatorio(ctx, "urgente", time.Hour); !validation.Es(err, CodigoResolucionNoValida) && err == nil {
		t.Fatal("una importancia desconocida debe rechazarse")
	}
}

func TestContadoresPorProyecto(t *testing.T) {
	e := nuevo(t)
	registrar(t, e, columnaBorrada("a"))
	registrar(t, e, columnaBorrada("b"))
	otro := columnaBorrada("a")
	otro.ProyectoID = "p2"
	registrar(t, e, otro)
	c := e.a.Contadores()
	if c["p1"].Pendientes != 2 || c["p2"].Pendientes != 1 || c["p1"].PorImportancia[Alta] != 2 {
		t.Fatalf("contadores: %+v", c)
	}
}

func TestPerdidaDeTipo(t *testing.T) {
	si := [][2]string{{"numeric(12,2)", "numeric(8,2)"}, {"numeric(12,2)", "numeric(12,0)"}, {"varchar(100)", "varchar(20)"}, {"bigint", "int"},
		{"text", "int"}, {"timestamp", "date"}}
	no := [][2]string{{"int", "bigint"}, {"varchar(20)", "varchar(100)"}, {"numeric(8,2)", "numeric(12,2)"}, {"varchar(20)", "text"}, {"int", "int"}}
	for _, c := range si {
		if !PerdidaDeTipo(c[0], c[1]) {
			t.Errorf("%s → %s debía tener pérdida", c[0], c[1])
		}
	}
	for _, c := range no {
		if PerdidaDeTipo(c[0], c[1]) {
			t.Errorf("%s → %s no debía tener pérdida", c[0], c[1])
		}
	}
}

// 014 T019: precedencia de reglas, casos que los mutantes vivos de Gremlins
// dejaron sin cubrir.
func TestPrecedenciaPrioridadExplicitaAmbitoYTipo(t *testing.T) {
	e := nuevo(t)
	ctx := t.Context()
	d := columnaBorrada("importe")
	guardar := func(rs ...Regla) {
		t.Helper()
		for _, r := range rs {
			if err := e.a.GuardarRegla(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Una prioridad explícita mayor vence al ámbito más específico.
	guardar(regla("tab", AmbitoTabla, "tabla:ventas.pedidos", "", Baja, 0), regla("proy-prio", AmbitoProyecto, "", "", Alta, 5))
	if c := e.a.Clasificar(d); c.Importancia != Alta || !slices.Equal(c.Reglas, []string{"proy-prio"}) {
		t.Fatalf("la prioridad explícita debe vencer: %+v", c)
	}
	// Con prioridad igual, la menor no vence aunque aparezca después.
	if c := e.a.Clasificar(d); slices.Contains(c.Reglas, "tab") {
		t.Fatalf("regla de menor prioridad: %+v", c)
	}
	// En el mismo ámbito y prioridad, la limitada al tipo vence a la general.
	guardar(regla("esq", AmbitoEsquema, "ventas", "", Media, 0), regla("esq-baja", AmbitoEsquema, "ventas", "baja", Informativa, 0))
	if err := e.a.BorrarRegla(ctx, "p1", "proy-prio"); err != nil {
		t.Fatal(err)
	}
	if err := e.a.BorrarRegla(ctx, "p1", "tab"); err != nil {
		t.Fatal(err)
	}
	if c := e.a.Clasificar(d); !slices.Equal(c.Reglas, []string{"esq-baja"}) || c.Importancia != Informativa {
		t.Fatalf("el tipo desempata dentro del ámbito: %+v", c)
	}
	// Un esquema vacío en la detección no encaja con una regla de esquema.
	sinEsquema := d
	sinEsquema.Esquema = ""
	if c := e.a.Clasificar(sinEsquema); !c.Predeterminada {
		t.Fatalf("regla de esquema sin esquema: %+v", c)
	}
	// Otro proyecto nunca interviene.
	otro := d
	otro.ProyectoID = "p2"
	if c := e.a.Clasificar(otro); !c.Predeterminada {
		t.Fatalf("regla de otro proyecto: %+v", c)
	}
	// La regla de tabla encaja por el identificador de la tabla o por el del objeto.
	guardar(regla("col", AmbitoTabla, d.Objeto, "", Baja, 0))
	if c := e.a.Clasificar(d); !slices.Equal(c.Reglas, []string{"col"}) {
		t.Fatalf("regla por objeto: %+v", c)
	}
	// Empate exacto: gana la mayor importancia y solo se citan las reglas con ella.
	guardar(regla("t1", AmbitoTabla, "tabla:ventas.pedidos", "", Media, 3), regla("t2", AmbitoTabla, "tabla:ventas.pedidos", "", Alta, 3), regla("t3", AmbitoTabla, "tabla:ventas.pedidos", "", Alta, 3))
	if c := e.a.Clasificar(d); c.Importancia != Alta || !slices.Equal(c.Reglas, []string{"t2", "t3"}) {
		t.Fatalf("empate: %+v", c)
	}
	// Con dependientes, la predeterminada sube un nivel; con regla no sube.
	dep := Deteccion{ProyectoID: "p9", Objeto: "tabla:s.t", ElementoTipo: "tabla", Tipo: "alta", Dependientes: 2}
	if c := e.a.Clasificar(dep); c.Importancia != Media || !c.Predeterminada {
		t.Fatalf("dependientes: %+v", c)
	}
}
