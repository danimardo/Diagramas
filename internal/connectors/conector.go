// Package connectors define el contrato común de los conectores de bases de
// datos de 013 (ADR-009): lectura de catálogo en solo lectura con un conjunto
// fijo de consultas por motor (RF-121), clasificación de fallos (RF-123) y
// secretos que nunca aparecen en errores ni registros (ADR-004). No depende
// de Wails. Cada motor vive en su subpaquete.
package connectors

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Motor identifica el tipo de servidor o de origen.
type Motor string

// Motores admitidos en la primera versión (OUT-010).
const (
	MotorSQLServer Motor = "sqlserver"
	MotorPostgres  Motor = "postgres"
	MotorMySQL     Motor = "mysql"
	MotorMariaDB   Motor = "mariadb"
	MotorSQLite    Motor = "sqlite"
	MotorODBC      Motor = "odbc"
)

// Motores devuelve los motores conocidos.
func Motores() []Motor {
	return []Motor{MotorSQLServer, MotorPostgres, MotorMySQL, MotorMariaDB, MotorSQLite, MotorODBC}
}

// Tiempos de espera por defecto (D-013-1, pendientes de la medición de T014).
const (
	EsperaConectarPorDefecto = 15 * time.Second
	EsperaCatalogoPorDefecto = 120 * time.Second
)

// Tiempos de espera de una conexión. Cero significa el valor por defecto.
type Tiempos struct {
	Conectar time.Duration
	Catalogo time.Duration
}

// Efectivos devuelve los tiempos con los valores por defecto aplicados.
func (t Tiempos) Efectivos() Tiempos {
	if t.Conectar <= 0 {
		t.Conectar = EsperaConectarPorDefecto
	}
	if t.Catalogo <= 0 {
		t.Catalogo = EsperaCatalogoPorDefecto
	}
	return t
}

// Conexion es la parte de una conexión que necesita un conector. No
// contiene secretos.
type Conexion struct {
	ID         string
	Motor      Motor
	Parametros Parametros
	Tiempos    Tiempos
}

// InfoServidor describe el servidor alcanzado.
type InfoServidor struct {
	Motor    Motor
	Version  string
	Admitida bool
}

// Filtro limita el catálogo devuelto. Vacío significa todos los esquemas
// visibles.
type Filtro struct {
	Esquemas []string
}

// Incluye indica si el esquema pasa el filtro.
func (f Filtro) Incluye(esquema string) bool {
	return len(f.Esquemas) == 0 || slices.Contains(f.Esquemas, esquema)
}

// Conector lee el catálogo de un motor (contracts/servicios.md). Solo
// ejecuta consultas de contracts/consultas.md mediante Consultar.
type Conector interface {
	Motor() Motor
	Probar(ctx context.Context, c Conexion, s *Secreto) (InfoServidor, *Fallo)
	LeerCatalogo(ctx context.Context, c Conexion, s *Secreto, f Filtro) (Catalogo, *Fallo)
}

// --- Secreto ------------------------------------------------------------------

// Secreto guarda una contraseña en memoria. No se imprime y se puede borrar.
type Secreto struct {
	mu    sync.Mutex
	valor []byte
}

// NuevoSecreto copia el valor recibido.
func NuevoSecreto(valor string) *Secreto { return &Secreto{valor: []byte(valor)} }

// Valor devuelve el secreto para entregarlo al controlador.
func (s *Secreto) Valor() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return string(s.valor)
}

// Vacio indica que no hay secreto.
func (s *Secreto) Vacio() bool { return s.Valor() == "" }

// Borrar sobrescribe y libera el secreto.
func (s *Secreto) Borrar() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.valor {
		s.valor[i] = 0
	}
	s.valor = nil
}

// String nunca muestra el valor.
func (s *Secreto) String() string { return "[secreto]" }

// GoString nunca muestra el valor.
func (s *Secreto) GoString() string { return "[secreto]" }

// --- Fallos (RF-123) -----------------------------------------------------------

// Clase de fallo de RF-123.
type Clase string

// Clases de RF-123 (research.md R-003).
const (
	ClaseConectividad           Clase = "conectividad"
	ClaseTiempoDeEspera         Clase = "tiempo-de-espera"
	ClaseCredencialesRechazadas Clase = "credenciales-rechazadas" //nolint:gosec // nombre de clase, no una credencial
	ClaseCuentaBloqueada        Clase = "cuenta-bloqueada"
	ClaseTLS                    Clase = "tls"
	ClaseControlador            Clase = "controlador"
	ClaseVersionNoAdmitida      Clase = "version-no-admitida"
	ClasePermisos               Clase = "permisos"
	ClaseDesconocido            Clase = "desconocido"
)

// Clases devuelve las clases de RF-123.
func Clases() []Clase {
	return []Clase{ClaseConectividad, ClaseTiempoDeEspera, ClaseCredencialesRechazadas, ClaseCuentaBloqueada,
		ClaseTLS, ClaseControlador, ClaseVersionNoAdmitida, ClasePermisos, ClaseDesconocido}
}

// Politica de una clase: solo depende de la clase.
type Politica struct {
	Reintentar    bool
	Suspender     bool
	AccionPersona bool
	Notificar     bool
}

// PoliticaDe devuelve la política de la clase; una clase sin traducción es
// desconocida.
func PoliticaDe(c Clase) Politica {
	switch c {
	case ClaseConectividad, ClaseTiempoDeEspera:
		return Politica{Reintentar: true}
	case ClaseCredencialesRechazadas, ClaseCuentaBloqueada:
		return Politica{Suspender: true}
	case ClaseTLS, ClaseControlador, ClaseVersionNoAdmitida, ClasePermisos:
		return Politica{AccionPersona: true}
	default:
		return Politica{Notificar: true}
	}
}

// Fallo es un error estable sin contenido de la persona: la clase, el
// código del controlador y parámetros sin secretos.
type Fallo struct {
	Clase      Clase
	CodigoBase string
	Parametros map[string]string
}

// NuevoFallo crea un fallo con el código del controlador (SQLSTATE, número
// de error o nombre interno), nunca con su mensaje.
func NuevoFallo(c Clase, codigoControlador string) *Fallo {
	return &Fallo{Clase: c, CodigoBase: codigoControlador}
}

// ConParametro añade un parámetro sin contenido sensible.
func (f *Fallo) ConParametro(clave, valor string) *Fallo {
	if f.Parametros == nil {
		f.Parametros = map[string]string{}
	}
	f.Parametros[clave] = valor
	return f
}

// Codigo devuelve el código estable `CON-<CLASE>` de contracts/servicios.md.
func (f *Fallo) Codigo() string { return "CON-" + strings.ToUpper(string(f.Clase)) }

func (f *Fallo) Error() string {
	partes := []string{}
	if f.CodigoBase != "" {
		partes = append(partes, "codigo="+f.CodigoBase)
	}
	claves := slices.Sorted(maps.Keys(f.Parametros))
	for _, k := range claves {
		partes = append(partes, k+"="+f.Parametros[k])
	}
	if len(partes) == 0 {
		return f.Codigo()
	}
	return f.Codigo() + " (" + strings.Join(partes, ", ") + ")"
}

// FalloDeContexto traduce la cancelación o el tiempo agotado.
func FalloDeContexto(err error) *Fallo {
	if errors.Is(err, context.DeadlineExceeded) {
		return NuevoFallo(ClaseTiempoDeEspera, "plazo")
	}
	return NuevoFallo(ClaseConectividad, "cancelada")
}

// --- Catálogo ------------------------------------------------------------------

// TipoObjeto del catálogo.
type TipoObjeto string

// Tipos de objeto leídos.
const (
	TipoTabla TipoObjeto = "tabla"
	TipoVista TipoObjeto = "vista"
)

// TipoRestriccion de una restricción.
type TipoRestriccion string

// Restricciones leídas.
const (
	RestriccionPrimaria TipoRestriccion = "primaria"
	RestriccionForanea  TipoRestriccion = "foranea"
	RestriccionUnica    TipoRestriccion = "unica"
)

// Columna de una tabla o vista.
type Columna struct {
	Nombre      string
	Posicion    int
	Tipo        string
	Nula        bool
	Predefinido *string
}

// Restriccion de una tabla.
type Restriccion struct {
	Nombre            string
	Tipo              TipoRestriccion
	Columnas          []string
	EsquemaReferido   string
	TablaReferida     string
	ColumnasReferidas []string
	AlActualizar      string
	AlBorrar          string
}

// Indice de una tabla. Una columna vacía es una expresión.
type Indice struct {
	Nombre   string
	Unico    bool
	Columnas []string
}

// Objeto del catálogo. Materializada marca una vista materializada.
// Definicion es el texto de la vista: solo vive en memoria durante la
// lectura (RF-058) y vacío si el motor no la entregó.
type Objeto struct {
	Esquema       string
	Nombre        string
	Tipo          TipoObjeto
	Materializada bool
	Definicion    string
	Columnas      []Columna
	Restricciones []Restriccion
	Indices       []Indice
}

// Rutina es un procedimiento o una función almacenados (014, D-EJ-04).
type Rutina struct {
	Esquema    string
	Nombre     string
	Funcion    bool
	Definicion string
}

// Trigger de una tabla o vista.
type Trigger struct {
	Esquema    string
	Nombre     string
	Tabla      string
	Definicion string
}

// Secuencia independiente de una tabla.
type Secuencia struct {
	Esquema string
	Nombre  string
}

// Categorías de Referencia. RefObjeto es una tabla o vista sin precisar
// (la dependencia no distingue), RefVista una vista, RefRutina una rutina
// y RefTrigger un trigger.
const (
	RefObjeto  = "objeto"
	RefVista   = "vista"
	RefRutina  = "rutina"
	RefTrigger = "trigger"
)

// Referencia identifica un objeto del catálogo por categoría, esquema y
// nombre.
type Referencia struct {
	Categoria string
	Esquema   string
	Nombre    string
}

// Dependencia declarada por el catálogo: Origen depende de Destino.
type Dependencia struct {
	Origen  Referencia
	Destino Referencia
}

// ParteNoLeida describe una parte del catálogo que no se pudo leer. Un
// permiso insuficiente no implica que el objeto haya desaparecido.
type ParteNoLeida struct {
	Parte string
	// Motivo es una Clase de RF-123 o MotivoTope.
	Motivo string
}

// MotivoTope indica que se alcanzó un tope de VAL-003.
const MotivoTope = "tope"

// MotivoNoSoportado indica que el motor no ofrece esa parte: no es un
// permiso ni un fallo y nunca produce bajas (RF-056, «según soporte»).
const MotivoNoSoportado = "no-soportado"

// Partes del catálogo de la ampliación de 013 (contracts/consultas.md, D-EJ-04).
const (
	ParteRutinas        = "rutinas"
	ParteTriggers       = "triggers"
	ParteSecuencias     = "secuencias"
	ParteMaterializadas = "vistas-materializadas"
	ParteDependencias   = "dependencias"
	ParteDefiniciones   = "definiciones"
)

// MaxDefinicionBytes es el tope de una definición (VAL-003): una mayor se
// omite y la parte «definiciones» queda no leída por tope.
const MaxDefinicionBytes = 1 << 20

// Catalogo es el modelo común entregado a 014.
type Catalogo struct {
	Motor          Motor
	Version        string
	Objetos        []Objeto
	Rutinas        []Rutina
	Triggers       []Trigger
	Secuencias     []Secuencia
	Dependencias   []Dependencia
	PartesNoLeidas []ParteNoLeida
	// Ampliado indica que el conector aplica la ampliación de consultas
	// (contracts/consultas.md v3): las partes que no ofrece figuran como
	// `no-soportado` y el resto se lee. Sin él, solo hay tablas y vistas.
	Ampliado bool
}

// Topes del catálogo leído (VAL-003): los de 006 para tablas.
const (
	MaxObjetos              = 5000
	MaxColumnasPorObjeto    = 4096
	MaxElementosPorCatalogo = 250000
)

// Armador construye un Catalogo a partir de filas sueltas, aplica el filtro
// y los topes y ordena el resultado.
type Armador struct {
	cat        Catalogo
	filtro     Filtro
	objetos    map[string]*Objeto
	orden      []string
	elementos  int
	topeObjeto bool
	topeTotal  bool
	topeAmpl   map[string]bool
	sinDef     bool
}

// NuevoArmador crea un armador.
func NuevoArmador(m Motor, version string, f Filtro) *Armador {
	return &Armador{cat: Catalogo{Motor: m, Version: version}, filtro: f, objetos: map[string]*Objeto{}, topeAmpl: map[string]bool{}}
}

func clave(esquema, nombre string) string { return esquema + "\x00" + nombre }

func (a *Armador) contar() bool {
	if a.elementos >= MaxElementosPorCatalogo {
		a.topeTotal = true
		return false
	}
	a.elementos++
	return true
}

// Objeto registra una tabla o vista.
func (a *Armador) Objeto(esquema, nombre string, tipo TipoObjeto) {
	if !a.filtro.Incluye(esquema) {
		return
	}
	k := clave(esquema, nombre)
	if _, ok := a.objetos[k]; ok {
		return
	}
	if len(a.objetos) >= MaxObjetos {
		a.topeObjeto = true
		return
	}
	if !a.contar() {
		return
	}
	a.objetos[k] = &Objeto{Esquema: esquema, Nombre: nombre, Tipo: tipo}
	a.orden = append(a.orden, k)
}

func (a *Armador) objeto(esquema, nombre string) *Objeto {
	return a.objetos[clave(esquema, nombre)]
}

// Columna añade una columna a un objeto ya registrado.
func (a *Armador) Columna(esquema, tabla string, c Columna) {
	o := a.objeto(esquema, tabla)
	if o == nil || len(o.Columnas) >= MaxColumnasPorObjeto || !a.contar() {
		return
	}
	o.Columnas = append(o.Columnas, c)
}

// Restriccion añade la columna en la posición indicada de una restricción.
func (a *Armador) Restriccion(esquema, tabla, nombre string, tipo TipoRestriccion, posicion int, columna,
	esquemaRef, tablaRef, columnaRef, alActualizar, alBorrar string) {
	o := a.objeto(esquema, tabla)
	if o == nil {
		return
	}
	var r *Restriccion
	for i := range o.Restricciones {
		if o.Restricciones[i].Nombre == nombre && o.Restricciones[i].Tipo == tipo {
			r = &o.Restricciones[i]
		}
	}
	if r == nil {
		if !a.contar() {
			return
		}
		o.Restricciones = append(o.Restricciones, Restriccion{Nombre: nombre, Tipo: tipo,
			EsquemaReferido: esquemaRef, TablaReferida: tablaRef,
			AlActualizar: NormalizarAccion(alActualizar), AlBorrar: NormalizarAccion(alBorrar)})
		r = &o.Restricciones[len(o.Restricciones)-1]
	}
	r.Columnas = colocar(r.Columnas, posicion, columna)
	if tipo == RestriccionForanea {
		r.ColumnasReferidas = colocar(r.ColumnasReferidas, posicion, columnaRef)
	}
}

// Indice añade la columna en la posición indicada de un índice.
func (a *Armador) Indice(esquema, tabla, nombre string, unico bool, posicion int, columna string) {
	o := a.objeto(esquema, tabla)
	if o == nil {
		return
	}
	var ix *Indice
	for i := range o.Indices {
		if o.Indices[i].Nombre == nombre {
			ix = &o.Indices[i]
		}
	}
	if ix == nil {
		if !a.contar() {
			return
		}
		o.Indices = append(o.Indices, Indice{Nombre: nombre, Unico: unico})
		ix = &o.Indices[len(o.Indices)-1]
	}
	ix.Columnas = colocar(ix.Columnas, posicion, columna)
}

// colocar sitúa v en la posición p (desde 1).
func colocar(s []string, p int, v string) []string {
	if p < 1 {
		p = len(s) + 1
	}
	for len(s) < p {
		s = append(s, "")
	}
	s[p-1] = v
	return s
}

// NoLeida anota una parte del catálogo que no se pudo leer.
func (a *Armador) NoLeida(parte string, motivo Clase) {
	a.cat.PartesNoLeidas = append(a.cat.PartesNoLeidas, ParteNoLeida{Parte: parte, Motivo: string(motivo)})
}

// Motor devuelve el motor del catálogo que se arma.
func (a *Armador) Motor() Motor { return a.cat.Motor }

// definicion devuelve el texto si cabe en el tope; si no, lo omite y lo anota.
func (a *Armador) definicion(texto string) string {
	if len(texto) > MaxDefinicionBytes {
		a.topeAmpl[ParteDefiniciones] = true
		return ""
	}
	return texto
}

// Definicion guarda en memoria el texto de una vista ya registrada. Un
// texto vacío indica que el motor no lo entregó (falta de permiso).
func (a *Armador) Definicion(esquema, nombre, texto string, valido bool) {
	o := a.objeto(esquema, nombre)
	if o == nil {
		return
	}
	if !valido || texto == "" {
		a.sinDef = true
		return
	}
	o.Definicion = a.definicion(texto)
}

// Materializada marca una vista como materializada.
func (a *Armador) Materializada(esquema, nombre string) {
	if o := a.objeto(esquema, nombre); o != nil {
		o.Materializada = true
	}
}

func (a *Armador) admitir(parte string, n int) bool {
	if parte != ParteDependencias && n >= MaxObjetos {
		a.topeAmpl[parte] = true
		return false
	}
	return a.contar()
}

// Rutina registra un procedimiento o una función.
func (a *Armador) Rutina(r Rutina, definicionValida bool) {
	if !a.filtro.Incluye(r.Esquema) || !a.admitir(ParteRutinas, len(a.cat.Rutinas)) {
		return
	}
	if definicionValida && r.Definicion != "" {
		r.Definicion = a.definicion(r.Definicion)
	} else {
		r.Definicion = ""
		a.sinDef = true
	}
	a.cat.Rutinas = append(a.cat.Rutinas, r)
}

// Trigger registra un trigger.
func (a *Armador) Trigger(t Trigger, definicionValida bool) {
	if !a.filtro.Incluye(t.Esquema) || !a.admitir(ParteTriggers, len(a.cat.Triggers)) {
		return
	}
	if definicionValida && t.Definicion != "" {
		t.Definicion = a.definicion(t.Definicion)
	} else {
		t.Definicion = ""
		a.sinDef = true
	}
	a.cat.Triggers = append(a.cat.Triggers, t)
}

// Secuencia registra una secuencia.
func (a *Armador) Secuencia(s Secuencia) {
	if !a.filtro.Incluye(s.Esquema) || !a.admitir(ParteSecuencias, len(a.cat.Secuencias)) {
		return
	}
	a.cat.Secuencias = append(a.cat.Secuencias, s)
}

// Dependencia registra una dependencia declarada. Se ignora si alguno de
// sus extremos está fuera del filtro.
func (a *Armador) Dependencia(d Dependencia) {
	if !a.filtro.Incluye(d.Origen.Esquema) || !a.filtro.Incluye(d.Destino.Esquema) ||
		!a.admitir(ParteDependencias, len(a.cat.Dependencias)) {
		return
	}
	a.cat.Dependencias = append(a.cat.Dependencias, d)
}

// NoSoportada anota una parte que el motor no ofrece.
func (a *Armador) NoSoportada(parte string) {
	a.cat.PartesNoLeidas = append(a.cat.PartesNoLeidas, ParteNoLeida{Parte: parte, Motivo: MotivoNoSoportado})
}

// Catalogo devuelve el resultado ordenado por esquema y nombre.
func (a *Armador) Catalogo() Catalogo {
	cat := a.cat
	cat.Ampliado = true
	claves := append([]string(nil), a.orden...)
	sort.Strings(claves)
	cat.Objetos = make([]Objeto, 0, len(claves))
	for _, k := range claves {
		o := *a.objetos[k]
		sort.SliceStable(o.Columnas, func(i, j int) bool { return o.Columnas[i].Posicion < o.Columnas[j].Posicion })
		sort.SliceStable(o.Restricciones, func(i, j int) bool { return o.Restricciones[i].Nombre < o.Restricciones[j].Nombre })
		sort.SliceStable(o.Indices, func(i, j int) bool { return o.Indices[i].Nombre < o.Indices[j].Nombre })
		cat.Objetos = append(cat.Objetos, o)
	}
	sort.SliceStable(cat.Rutinas, func(i, j int) bool {
		return clave(cat.Rutinas[i].Esquema, cat.Rutinas[i].Nombre) < clave(cat.Rutinas[j].Esquema, cat.Rutinas[j].Nombre)
	})
	sort.SliceStable(cat.Triggers, func(i, j int) bool {
		x, y := cat.Triggers[i], cat.Triggers[j]
		return clave(x.Esquema, x.Tabla+"\x00"+x.Nombre) < clave(y.Esquema, y.Tabla+"\x00"+y.Nombre)
	})
	sort.SliceStable(cat.Secuencias, func(i, j int) bool {
		return clave(cat.Secuencias[i].Esquema, cat.Secuencias[i].Nombre) < clave(cat.Secuencias[j].Esquema, cat.Secuencias[j].Nombre)
	})
	for _, p := range []string{ParteRutinas, ParteTriggers, ParteSecuencias, ParteDependencias, ParteDefiniciones} {
		if a.topeAmpl[p] {
			cat.PartesNoLeidas = append(cat.PartesNoLeidas, ParteNoLeida{Parte: p, Motivo: MotivoTope})
		}
	}
	if a.sinDef {
		cat.PartesNoLeidas = append(cat.PartesNoLeidas, ParteNoLeida{Parte: ParteDefiniciones, Motivo: string(ClasePermisos)})
	}
	if a.topeObjeto {
		cat.PartesNoLeidas = append(cat.PartesNoLeidas, ParteNoLeida{Parte: "objetos", Motivo: MotivoTope})
	}
	if a.topeTotal {
		cat.PartesNoLeidas = append(cat.PartesNoLeidas, ParteNoLeida{Parte: "elementos", Motivo: MotivoTope})
	}
	return cat
}

// Acciones referenciales normalizadas.
const (
	AccionSinAccion      = "sin-accion"
	AccionRestringir     = "restringir"
	AccionCascada        = "cascada"
	AccionNulo           = "nulo"
	AccionPredeterminado = "predeterminado"
)

// NormalizarAccion traduce la acción referencial de cualquier motor.
func NormalizarAccion(s string) string {
	switch s {
	case AccionSinAccion, AccionRestringir, AccionCascada, AccionNulo, AccionPredeterminado:
		return s
	}
	x := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), "_", " "))
	switch {
	case x == "":
		return ""
	case strings.HasSuffix(x, "NULL"):
		return AccionNulo
	case strings.HasSuffix(x, "DEFAULT"):
		return AccionPredeterminado
	case strings.HasSuffix(x, "CASCADE"):
		return AccionCascada
	case strings.HasSuffix(x, "RESTRICT"):
		return AccionRestringir
	default:
		return AccionSinAccion
	}
}
