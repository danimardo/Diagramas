# Buenas prácticas de Go en Diagramas

Copia ajustada de la guía de la biblioteca (`S:\Manuales\Spec Kit\Wails\prompts\Go_buenas_practicas.md`, 11-12-2026), según 001 T024 y R-013 de [research](../specs/001-infraestructura/research.md). Se conservan los identificadores de regla. Si algo de abajo contradice la constitución, [ARCHITECTURE](../ARCHITECTURE.md) o un plan, mandan ellos.

## Ajustes del proyecto (19-12-2026)

| Tema | Decisión en Diagramas |
|---|---|
| Versión de Go | 1.27.5 con `toolchain go1.27.5` y `GOTOOLCHAIN=local` ([versiones](versiones.md)). |
| golangci-lint | v2.16.0, configuración en [`.golangci.yml`](../.golangci.yml) a partir del §11. |
| Formato | `gofmt` y `goimports`. No se usa `gofumpt`, para no tener dos reglas de formato. |
| Linters | La lista explícita del §11 más `nolintlint`. Los opcionales (depguard, forbidigo, gochecknoglobals…) siguen sin activar hasta medir su ruido. |
| Frontera del dominio | La comprueba `internal/arquitectura_test.go` con `go list -deps`, en lugar de depguard. |
| Etiquetas de compilación | `verify` analiza también `-tags server` (solo pruebas de extremo a extremo). |
| Exclusiones | `frontend/` y `.local/`. En las pruebas no se aplican gosec ni errcheck. |
| `//nolint` | Solo con linter concreto y motivo en la misma línea. |
| Primera medición | 26 incidencias con la configuración de partida, todas corregidas o justificadas con `//nolint` (19-12-2026). |

Las rutas relativas de la guía original (`wails/ficha-wails-v3.md`, `PILOTO.md`, `Tests.md`) remiten a la biblioteca, no a este repositorio.

---

# Prompt: buenas prácticas de Go para el backend de Wails v3

> Guía de reglas cortas de Go idiomático para el backend (Go ≥1.26) de una aplicación Wails v3. Ficha técnica: [wails/ficha-wails-v3.md](wails/ficha-wails-v3.md). Se enlaza desde [Arquitectura y gobernanza](SpecKit_Project_Architecture_and_Governance_Bootstrap.md) y desde [Agents.md](Agents.md); las pruebas se desarrollan en [Tests.md](Tests.md) y aquí solo se enlazan.

## 1. Para qué sirve y cómo se usa

**Para qué sirve.** Reúne reglas concretas que un agente cumple al escribir Go y que un revisor (humano, otro agente o una herramienta) puede comprobar. No es un ensayo: cada regla dice qué hacer, qué no hacer, de dónde sale y quién la comprueba (`linter (<nombre>)`, `test` o `revisión`).

**Cómo se usa.**

1. Al crear el proyecto, el agente copia esta guía a `ARCHITECTURE.md` (sección «Go») y la ajusta: quita reglas que no apliquen, añade las propias y fija las versiones reales.
2. El plan base fija la versión de Go en `go.mod`, la versión de `golangci-lint` y las dependencias de test que necesiten aprobación (§5 y §11).
3. `verify` ejecuta lo que marca «linter» y «test»; el revisor aplica lo que marca «revisión».
4. Una regla que un linter no comprueba y que genera falsos positivos en el proyecto se baja a «revisión» y se anota en el plan; no se desactiva en silencio.

**Prioridad.** Si esta guía contradice la constitución o el plan del proyecto, mandan ellos. Un cambio de comportamiento no se decide aquí. Los límites de dependencias nuevas siguen en el Bootstrap: toda dependencia fuera del plan necesita aprobación de la persona responsable.

**Fuentes y fecha de consulta (2026-12-11).**

| Sigla | Fuente |
|---|---|
| EG | [Effective Go](https://go.dev/doc/effective_go) |
| CR | [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) |
| GG | [Google Go Style Guide](https://google.github.io/styleguide/go/) (guía, decisiones y buenas prácticas) |
| UG | [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) |
| RN | Notas de versión de Go (go.dev/doc/go1.24, go1.25, go1.26), leídas el 2026-12-11 |
| GL | Documentación de golangci-lint (golangci-lint.run), consultada el 2026-12-11 |

EG, CR, GG y UG son guías estables que no se han releído línea a línea en esta consulta: cuando una regla cita una de ellas, es la fuente conceptual; la API concreta citada sí se ha contrastado con RN o GL. Las reglas sobre APIs de Go 1.21 a 1.23 (`min`/`max`, `slices`, `maps`, `for range n`, `iter`, semántica de variable de bucle por iteración) son conocidas pero **no se han releído en esta consulta** (solo se leyeron 1.24, 1.25 y 1.26): el piloto debe confirmarlas.

**Marcado.** Lo no probado en un proyecto real se marca **[no verificado en piloto]** y se recoge en la [lista del piloto](PILOTO.md) (sobre todo PIL-17 a PIL-21). Lo que no se pudo confirmar en la documentación va como «[sin confirmar]».

**Versiones confirmadas en la consulta.**

| Elemento | Versión | Fuente |
|---|---|---|
| Go | 1.26 (publicada en febrero de 2026; es «la última versión» en la página de notas) | RN go1.26 |
| `golangci-lint` | v2.16.0, publicada el 2026-12-09; formato de configuración `version: "2"` | GitHub releases de golangci/golangci-lint; GL |
| `go.uber.org/goleak` | v1.3.0 (2023-10-24), última según proxy.golang.org | proxy.golang.org, 2026-12-11 |
| Gremlins | v0.8.0 (según `Tests.md` §34, no reconsultada aquí) | `Tests.md` |

`go mod init` en Go 1.26 escribe `go 1.25.0` por defecto (RN go1.26). El proyecto debe fijar `go 1.26` (o la versión del plan) en `go.mod` a propósito; no confíes en el valor por defecto.

## 2. Paquetes y nombres

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| P1 | Nombres de paquete cortos, en minúscula, una sola palabra, sin `_` ni mayúsculas. | EG, GG | linter (revive: `var-naming`, `package-comments`) |
| P2 | Sin paquetes `util`, `common`, `helpers`, `base`, `misc`: nombra el paquete por lo que ofrece (`retry`, `clock`, `slugify`). | GG, CR | revive (`var-naming` marca nombres de paquete sin significado) **[sin confirmar la regla exacta]**; revisión |
| P3 | Sin tartamudeo: `config.Config` es aceptable, `config.ConfigLoader` no; `store.NewStore` no, `store.New` sí. | GG, UG | revive (`exported`); revisión |
| P4 | Código que no debe importar nadie de fuera, en `internal/`. La lógica de dominio vive en `internal/<dominio>/` y no importa Wails (reglas del Bootstrap). | RN, Bootstrap | compilador (`internal/`); linter (depguard, ver §11); test de imports |
| P5 | Sin prefijo `Get` en los getters: `Owner()`, no `GetOwner()`; el setter sí es `SetOwner`. | EG | revive; revisión |
| P6 | MixedCaps: `userID`, `parseURL`; nunca `snake_case` ni `ALL_CAPS` para constantes. | EG, GG | revive (`var-naming`) |
| P7 | Acrónimos con una sola caja: `URL`, `ID`, `HTTP`, `JSON` (`ServeHTTP`, `userID`, `xmlHTTPRequest`). | CR | revive (`var-naming`) |
| P8 | Nombre corto para un ámbito corto (`i`, `r`, `ctx`); nombre descriptivo para un ámbito largo o un valor exportado. | GG, CR | revisión |
| P9 | Comentario de documentación en todo identificador exportado, empezando por su nombre: `// Store guarda...`. Un comentario de paquete por paquete. | EG, CR | linter (revive: `exported`, `package-comments`) |
| P10 | Los errores centinela se llaman `ErrXxx`; los tipos de error, `XxxError`. | GG, UG | linter (staticcheck ST1012; revive `error-naming`) |
| P11 | Un paquete con un solo fichero enorme se divide por responsabilidad, no por tipo (`models.go`, `types.go`). | GG | revisión |

```go
// Mal: tartamudeo y nombre vacío
package util
func GetUserName(u *User) string { return u.Name }

// Bien
package account
func (u *User) Name() string { return u.name }
```

## 3. Errores

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| E1 | Todo error se comprueba o se devuelve. `_ =` solo con un comentario que lo justifique. | EG, CR, Bootstrap | linter (errcheck) |
| E2 | Al propagar, añade contexto y conserva la causa con `%w`: `fmt.Errorf("abrir perfil %q: %w", id, err)`. | UG, GG | linter (errorlint, regla `errorf`) |
| E3 | Comparar con `errors.Is(err, ErrX)` y extraer con `errors.As(err, &target)`. Nunca `err == ErrX` (salvo `io.EOF` en bucles de lectura documentados), nunca `err.Error() == "..."`. | RN go1.13, UG | linter (errorlint: `comparison`, `asserts`) |
| E4 | En Go 1.26 existe `errors.AsType[T](err)`, versión genérica de `As`: «type-safe, faster, and, in most cases, easier to use». Úsalo en código nuevo en lugar de declarar una variable de destino. | RN go1.26 | revisión (el linter errorlint de GL no lo exige **[sin confirmar]**) |
| E5 | Define errores centinela (`var ErrNoEncontrado = errors.New("...")`) para condiciones que el llamador distingue; define un tipo de error (`type ValidacionError struct{...}`) cuando el llamador necesita datos. | GG, UG | revisión |
| E6 | No registres y devuelvas el mismo error: o lo manejas (y lo registras) o lo devuelves (y lo registra quien lo maneje). | UG, GG | revisión |
| E7 | Mensajes en minúscula, sin punto final ni salto de línea: `"abrir perfil: permiso denegado"`. | CR, GG | linter (staticcheck ST1005) |
| E8 | Acumula varios errores con `errors.Join(errs...)`; `errors.Is`/`As` los recorren. | RN go1.20 **[sin releer]** | revisión |
| E9 | Sin `panic` en el flujo normal. `panic` solo para errores de programación imposibles de recuperar o en `init` de arranque; nunca atraviesa la frontera de un binding de Wails. | EG, CR | revisión; linter (forbidigo, opcional) |
| E10 | `recover()` solo en el límite de una goroutine propia o de un servicio, y convierte el pánico en error registrado con el catálogo (§9). | GG | revisión |
| E11 | No devuelvas `nil` envuelto en una interfaz de error: devuelve `nil` literal. | UG, FAQ de Go | linter (govet, nilness **[sin confirmar]**; nilerr para el caso contrario); test |
| E12 | Un error que cruza al frontend por un binding se traduce a un código estable del contrato; no expongas mensajes internos ni rutas. | Bootstrap | test de contrato; revisión |

```go
var ErrNoEncontrado = errors.New("perfil no encontrado")

func (s *Store) Perfil(id string) (Perfil, error) {
	p, err := s.leer(id)
	if err != nil {
		return Perfil{}, fmt.Errorf("leer perfil %q: %w", id, err)
	}
	return p, nil
}

// Go 1.26
if ve, ok := errors.AsType[*ValidacionError](err); ok {
	campo = ve.Campo
}
```

## 4. Interfaces y tipos

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| I1 | Interfaces pequeñas (uno o dos métodos), definidas **en el paquete consumidor**, no en el que las implementa. | CR, GG | revisión |
| I2 | «Acepta interfaces, devuelve structs»: los constructores y funciones públicas devuelven el tipo concreto. | CR, GG | linter (ireturn, opcional) **[no verificado en piloto]**; revisión |
| I3 | No crees una interfaz antes de tener dos implementaciones reales o una necesidad de test; no la crees «por si acaso». | GG, CR | revisión |
| I4 | Comprueba en compilación que un tipo implementa una interfaz: `var _ Almacen = (*AlmacenDisco)(nil)`. | UG | compilador |
| I5 | Receptores coherentes: o todos los métodos del tipo con receptor puntero, o todos con valor. Puntero si el tipo muta, contiene un `sync.Mutex` o es grande. | CR, GG | linter (revive: `receiver-naming`; recvcheck) **[no verificado en piloto]** |
| I6 | Nombre de receptor corto y único (`s` para `Store`), nunca `this` ni `self`. | CR | linter (revive: `receiver-naming`) |
| I7 | Valor cero útil: el tipo debe funcionar sin constructor siempre que sea razonable (`sync.Mutex`, `bytes.Buffer`). Si no puede, el constructor `New…` es obligatorio y se documenta. | EG, UG | revisión; test |
| I8 | No copies un tipo con `sync.Mutex` ni `sync.WaitGroup`. | UG | linter (govet: `copylocks`) |
| I9 | `any` en el contrato frontend ↔ Go está prohibido (Bootstrap); en el resto, usa tipos concretos o genéricos que eliminen duplicación real. | Bootstrap, GG | revisión |
| I10 | Los genéricos solo para eliminar duplicación real; no para «flexibilidad». | GG, Bootstrap | revisión |
| I11 | Campos de struct exportados solo si el contrato lo necesita (bindings, JSON); lo demás, minúscula. | GG | revisión |
| I12 | `time.Duration` para duraciones, nunca `int` de segundos; `time.Time` para instantes. | UG | revisión; linter (durationcheck, opcional) |

```go
// En el consumidor (internal/sesion), no en rt-store
type guardador interface {
	Guardar(ctx context.Context, s Sesion) error
}

var _ guardador = (*disco.Almacen)(nil) // se coloca donde ambos tipos son visibles
```

## 5. Concurrencia

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| C1 | Toda goroutine tiene un **dueño** que sabe cuándo termina y cómo se cancela. Sin `go f()` suelto. | UG, GG, Bootstrap | test (goleak o synctest); revisión |
| C2 | `context.Context` es el primer parámetro (`ctx`) de toda operación larga o cancelable. Nunca se guarda en un struct (salvo tipos cuyo propósito sea representar una petición). | CR, RN | linter (revive: `context-as-argument`; containedctx; contextcheck) |
| C3 | Propaga el `ctx` recibido; no crees `context.Background()` en medio de una cadena de llamadas. | GG | linter (contextcheck); revisión |
| C4 | Siempre `defer cancel()` tras `context.WithCancel/Timeout/Deadline`. | EG, GG | linter (govet: `lostcancel`) |
| C5 | Cierra un canal **solo el que envía** y solo cuando no habrá más envíos. Nunca cierra el receptor. Un canal con varios emisores lo cierra quien los coordina. | EG, GG | revisión |
| C6 | Mutex para estado compartido simple; canales para transferir propiedad o coordinar fases. No uses canales para proteger un contador. | EG, Go Wiki | revisión |
| C7 | `defer mu.Unlock()` justo después de `mu.Lock()`; el mutex junto a los datos que protege, sin exportarlo. | UG | revisión; linter (govet: `copylocks`) |
| C8 | Para lanzar varias goroutines y esperarlas, usa `sync.WaitGroup.Go` (Go 1.25): une `Add(1)`, `go` y `defer Done()`. | RN go1.25 | revisión; `go vet` (analizador `waitgroup`, 1.25) |
| C9 | `go vet` (analizador `waitgroup`, Go 1.25) marca `wg.Add(1)` dentro de la goroutine que cuenta. No lo hagas. | RN go1.25 | linter (govet) |
| C10 | `golang.org/x/sync/errgroup` solo si el plan aprueba la dependencia (Bootstrap); sin ella, `WaitGroup.Go` más un canal o `errors.Join`. | Bootstrap | revisión (`go.mod` contra el plan) |
| C11 | Sin `time.Sleep` como sincronización, ni en código ni en tests; espera por canal, `WaitGroup`, `context` o condición con plazo. Única excepción: dentro de una burbuja de `synctest` (C16), donde el reloj es virtual y `time.Sleep` avanza al instante. | Bootstrap, `Tests.md` §25 | test; linter (forbidigo para `time.Sleep`, opcional) |
| C12 | Una goroutine que espera usa `select` con `<-ctx.Done()` junto a su otro canal; los `time.After` en bucles se sustituyen por `time.NewTimer` y `Stop`. | GG | revisión |
| C13 | Estado perezoso compartido con `sync.OnceValue` / `sync.OnceFunc` / `sync.Once`; no con una global mutable sin sincronizar (Bootstrap). | Bootstrap | linter (gochecknoglobals, opcional); revisión |
| C14 | El código concurrente se ejecuta con `go test -race` en `verify` (en Windows exige cgo habilitado y un compilador C; comprueba el entorno **[no verificado en piloto]**). | Go docs (race detector), `Tests.md` | test (`go test -race ./...`) |
| C15 | Detección de fugas: `go.uber.org/goleak` (v1.3.0) con `goleak.VerifyTestMain(m)` en el paquete que lanza goroutines. Es una dependencia de test **nueva: necesita aprobación**. | proxy.golang.org, doc de goleak | test |
| C16 | Si el código usa temporizadores o espera por tiempo, `testing/synctest` (estable desde Go 1.25) ejecuta el test en una «burbuja» con reloj virtual, sin dormir. | RN go1.25 | test |
| C17 | Un `Emit` de evento de Wails desde una goroutine de dominio pasa por el servicio, que posee la goroutine y la cancela al apagar la aplicación. | Bootstrap | revisión; test |

```go
func (s *Servicio) Arrancar(ctx context.Context) {
	var wg sync.WaitGroup
	for _, t := range s.tareas {
		wg.Go(func() { t.Ejecutar(ctx) }) // Go 1.25
	}
	wg.Wait() // el dueño espera a todas; ctx las cancela
}
```

```go
// Fugas: en el paquete con goroutines (goleak necesita aprobación)
func TestMain(m *testing.M) { goleak.VerifyTestMain(m) }
```

```go
// Temporizadores sin dormir (Go 1.25)
func TestExpira(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache(time.Minute)
		c.Poner("a", 1)
		time.Sleep(2 * time.Minute) // reloj virtual dentro de la burbuja
		synctest.Wait()
		if _, ok := c.Obtener("a"); ok {
			t.Fatal("debería haber expirado")
		}
	})
}
```

El ejemplo de `synctest.Test(t, func(t *testing.T){...})` sigue la forma descrita en las notas de Go 1.25 («`Test` runs a test function in an isolated bubble»). La firma exacta debe comprobarse en `pkg.go.dev/testing/synctest` **[no verificado en piloto]**. Nota: en Go 1.26 la API antigua `synctest.Run` (experimental) ya no existe (RN go1.25 anunció su retirada en 1.26).

## 6. Funciones y diseño

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| F1 | Retorno temprano: el camino feliz queda sin sangrar; no uses `else` tras `return`. | EG, CR | linter (revive: `indent-error-flow`, `early-return`) |
| F2 | `defer` para liberar recursos justo tras adquirirlos (`Close`, `Unlock`, `cancel`). Cuidado con `defer` dentro de bucles: extrae una función. | EG, UG | revisión; linter (gocritic: `deferInLoop`) **[no verificado en piloto]** |
| F3 | Comprueba el error de `Close` cuando importa (escritura); en lectura, `defer f.Close()` basta. | GG | linter (errcheck); revisión |
| F4 | Sin parámetros booleanos ambiguos (`Abrir(true, false)`): usa tipos con nombre (`type Modo int`), opciones o dos funciones. | GG, UG | revisión; linter (revive: `flag-parameter`, opcional) |
| F5 | Muchos parámetros opcionales: opciones funcionales (`type Option func(*config)`) o un struct de opciones con valor cero útil. Dos o tres parámetros: parámetros normales. | UG, Dave Cheney **[sin confirmar la fuente exacta]** | revisión |
| F6 | Constructores `New…` que validan y devuelven `(*T, error)` si pueden fallar; ninguna E/S en un constructor sin `ctx`. | EG, GG | revisión |
| F7 | Inyección de dependencias **por constructor**, con tipos concretos o interfaces del consumidor. Sin contenedores DI (`wire`, `dig`, `fx`) salvo decisión aprobada en el plan. | GG, Bootstrap | revisión (`go.mod` contra el plan) |
| F8 | El servicio de Wails es una struct con sus dependencias inyectadas y registrada en `application.Options.Services`; el dominio se le pasa ya construido. | ficha-wails-v3, Bootstrap | revisión |
| F9 | Sin estado global mutable (variables de paquete que cambian). Lo constante o inmutable (tablas, regex precompiladas) puede ser global. | UG, GG | linter (gochecknoglobals, opcional) **[no verificado en piloto]** |
| F10 | `init()` sin efectos (sin E/S, red, goroutines ni lectura de entorno); solo registra o valida invariantes locales. | UG, Bootstrap | linter (gochecknoinits); revisión |
| F11 | Funciones de pocas responsabilidades y legibles; evita retornos con nombre salvo para documentar o con `defer` que modifica el resultado. | CR, GG | linter (nakedret; nonamedreturns, opcional) |
| F12 | Pasa slices y mapas sin suponer propiedad: copia en la frontera si el llamador puede mutarlos o si los guardas. | UG | revisión; test |
| F13 | Preasigna capacidad cuando la conoces (`make([]T, 0, n)`). | UG | linter (prealloc, opcional) |
| F14 | Un `switch` sobre un tipo enumerado cubre todos los casos o tiene `default` explícito. | GG | linter (exhaustive, opcional) **[no verificado en piloto]** |
| F15 | Sin `reflect` ni `unsafe` fuera de adaptadores con test. | GG | linter (gosec G103); revisión |

```go
type Option func(*config)

func WithTimeout(d time.Duration) Option { return func(c *config) { c.timeout = d } }

func NewClient(baseURL string, opts ...Option) (*Client, error) {
	cfg := config{timeout: 10 * time.Second}
	for _, o := range opts {
		o(&cfg)
	}
	return &Client{baseURL: baseURL, cfg: cfg}, nil
}
```

## 7. Modernización de Go reciente

Solo se listan cambios confirmados en las notas de versión de 1.24, 1.25 y 1.26 (leídas el 2026-12-11), más los de 1.21–1.23 marcados «[sin releer]».

| # | Usa | En lugar de | Versión | Fuente | Comprueba |
|---|---|---|---|---|---|
| M1 | `for range n` y `for i := range n` | `for i := 0; i < n; i++` si no hay otra lógica | 1.22 **[sin releer]** | RN go1.22 | linter (intrange); `go fix` |
| M2 | `min`, `max`, `clear` integrados | funciones auxiliares propias | 1.21 **[sin releer]** | RN go1.21 | linter (modernize); `go fix` |
| M3 | Paquetes `slices` y `maps` (`slices.Contains`, `slices.Sort`, `maps.Keys`) | bucles manuales o `sort.Slice` | 1.21–1.23 **[sin releer]** | RN | linter (modernize); `go fix` |
| M4 | Iteradores: `iter.Seq`, `strings.Lines`, `strings.SplitSeq`, `FieldsSeq` | `strings.Split` si solo iteras | 1.23 (`iter`), 1.24 (`strings.SplitSeq`, `Lines`) | RN go1.24 | revisión; linter (modernize) |
| M5 | Cada iteración del bucle tiene su variable: borra la copia `x := x` | copia defensiva | 1.22 **[sin releer]** | RN go1.22 | linter (copyloopvar) |
| M6 | `t.Context()` y `b.Context()` (se cancelan al terminar el test, antes de `Cleanup`) | `context.WithCancel(context.Background())` en tests | 1.24 | RN go1.24 | linter (usetesting) |
| M7 | `for b.Loop() { ... }` en benchmarks | `for i := 0; i < b.N; i++` | 1.24 | RN go1.24 | linter (modernize) **[no verificado en piloto]**; revisión |
| M8 | `os.OpenRoot` y `os.Root` para acceso confinado a un directorio | `filepath.Join` + comprobar prefijo | 1.24; métodos ampliados en 1.25 (`MkdirAll`, `ReadFile`, `WriteFile`, `RemoveAll`, `Rename`…) | RN go1.24, go1.25 | revisión; gosec (G304/G703) |
| M9 | `sync.WaitGroup.Go` | `wg.Add(1); go func(){ defer wg.Done() ... }()` | 1.25 | RN go1.25 | revisión; govet (`waitgroup`) |
| M10 | `testing/synctest` (estable) | `time.Sleep` en tests de temporizadores | 1.25 (experimental en 1.24) | RN go1.25 | test |
| M11 | `new(expr)`: `new` acepta una expresión, p. ej. `Person{Age: new(yearsSince(born))}` para punteros a literal | helper `ptr(x)` o variable temporal | 1.26 | RN go1.26 | `go fix`; revisión |
| M12 | `errors.AsType[T]` | `var t *T; errors.As(err, &t)` | 1.26 | RN go1.26 | revisión |
| M13 | `omitzero` en etiquetas JSON (omite el valor cero, incluidos `time.Time`) | `omitempty` con `time.Time` | 1.24 | RN go1.24 | revisión |
| M14 | Alias de tipo genérico (`type Set[T comparable] = map[T]struct{}`) | duplicar el tipo | 1.24 | RN go1.24 | revisión |
| M15 | Directiva `tool` en `go.mod` (`go get -tool`, `go tool <nombre>`) para fijar herramientas de desarrollo | `tools.go` con importaciones en blanco | 1.24 | RN go1.24 | revisión (nueva dependencia necesita aprobación) |
| M16 | `net.JoinHostPort(host, port)` | `fmt.Sprintf("%s:%d", ...)` para direcciones | `go vet` lo marca desde 1.25 (`hostport`) | RN go1.25 | linter (govet; nosprintfhostport) |
| M17 | `runtime.AddCleanup` | `runtime.SetFinalizer` en código nuevo | 1.24 | RN go1.24 | revisión |
| M18 | `slog.NewMultiHandler` para enviar un registro a varios manejadores | handler propio que reenvía | 1.26 | RN go1.26 | revisión |
| M19 | `signal.NotifyContext` cancela con causa (señal recibida) | goroutine propia sobre `signal.Notify` | causa en 1.26 | RN go1.26 | revisión |
| M20 | Comprueba `err` justo tras la llamada y antes de usar el resultado: Go 1.25 ya hace efectivo un pánico por nil que antes se retrasaba | usar `f.Name()` antes de `if err != nil` | 1.25 | RN go1.25 | test; linter (staticcheck) |

**`go fix` (Go 1.26).** Fue «completamente rehecho» y es ahora el hogar de los *modernizadores*: «dozens of fixers» más un inliner a nivel de fuente que respeta `//go:fix inline`. Se apoya en el mismo marco de análisis que `go vet`, y las notas afirman que no deberían cambiar el comportamiento del programa (RN go1.26). Uso recomendado **[no verificado en piloto]**: ejecutarlo en una rama, revisar el diff y pasar `verify`; no lo ejecutes sobre código generado (bindings). La lista exacta de modernizadores y sus opciones no se ha confirmado: consulta `go help fix` en la versión fijada **[sin confirmar]**. `golangci-lint` incluye además un linter `modernize` y `intrange`, `copyloopvar`, `usetesting` y `perfsprint` (lista oficial de linters en GL).

**Go 1.26, otras novedades** (RN go1.26): el recolector Green Tea está activado por defecto; `go mod init` escribe `go 1.25.0`; `go tool doc` se sustituye por `go doc`; la restricción de que un tipo genérico no pueda referirse a sí mismo en su lista de parámetros se ha levantado; `net/http.ServeMux` redirige con 307 en lugar de 301 al añadir la barra final; `net/url.Parse` rechaza `:` en el host sin corchetes. Revisa estos cambios de comportamiento al subir de versión.

## 8. Tests

La estrategia completa, el orden de ejecución, la cobertura, el *mutation testing* (Gremlins) y los E2E están en [Tests.md](Tests.md). Aquí solo van las reglas de estilo Go.

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| T1 | Tests de tabla con subtests: `for _, tc := range casos { t.Run(tc.nombre, func(t *testing.T) { ... }) }`. Casos con nombre legible. | GG, UG | revisión; linter (thelper, tparallel) |
| T2 | `t.Parallel()` solo si el test no comparte estado, ficheros ni puertos; con cuidado en tablas. Desde Go 1.22 la variable del bucle es por iteración y no hace falta copiarla. | GG, RN go1.22 **[sin releer]** | linter (paralleltest, tparallel, opcional) **[no verificado en piloto]**; `go test -race` |
| T3 | Helpers con `t.Helper()` como primera sentencia. | GG | linter (thelper) |
| T4 | `t.Cleanup(func(){...})` para liberar recursos; `t.TempDir()` para ficheros; `t.Setenv` para variables de entorno; `t.Context()` para el contexto del test. | RN go1.24, docs de `testing` | linter (usetesting) |
| T5 | Sin dormir: ni `time.Sleep` ni `runtime.Gosched()` repetido; espera por condición con plazo (`Tests.md` §25) o `testing/synctest`. | `Tests.md`, RN go1.25 | test (`-race -count=N -shuffle=on`); revisión |
| T6 | Mensajes de fallo claros: `t.Errorf("Foo(%q) = %v; quiero %v", in, got, want)`; `t.Fatal` solo cuando continuar no tiene sentido. | CR, GG | revisión |
| T7 | Comparar con `cmp.Diff` (`github.com/google/go-cmp`, dependencia de test **que necesita aprobación**) o con comparaciones explícitas; no uses `reflect.DeepEqual` para estructuras con tiempo o punteros sin entender su semántica. | GG | revisión |
| T8 | Fuzzing nativo (`func FuzzXxx(f *testing.F)`) en parsers y decodificadores del límite del sistema (importadores, validadores); el corpus semilla se versiona en `testdata/fuzz/`. | docs de `testing` (fuzzing) | test (`go test -fuzz=. -fuzztime=…` como tarea separada, no en `verify:quick`) |
| T9 | Ejemplos `func ExampleXxx()` con `// Output:` para la API pública estable: son documentación comprobada. | EG, docs de `testing` | test; linter (testableexamples, opcional) |
| T10 | Tests de caja negra (`package x_test`) para la API pública; de caja blanca (`package x`) solo para internos que lo justifiquen. | GG | linter (testpackage, opcional) **[no verificado en piloto]**; revisión |
| T11 | Dobles de test escritos a mano contra las interfaces del consumidor; sin generadores de mocks salvo aprobación del plan. | GG, Bootstrap | revisión |
| T12 | `go test -race ./...` en `verify`; `-shuffle=on` y `-count=N` para cazar dependencias de orden y carreras (`Tests.md`). | `Tests.md` §25 | test |
| T13 | Sin dependencia de la red real, la hora real ni la clave de un servicio de pago en tests automáticos (reglas del Bootstrap y `Tests.md`). | Bootstrap, `Tests.md` | test; revisión |
| T14 | Benchmarks con `for b.Loop()` (Go 1.24); solo donde haya un requisito de rendimiento. | RN go1.24 | revisión |

```go
func TestParseDuracion(t *testing.T) {
	casos := []struct {
		nombre  string
		entrada string
		quiero  time.Duration
		hayErr  bool
	}{
		{"segundos", "5s", 5 * time.Second, false},
		{"vacío", "", 0, true},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Parallel()
			got, err := ParseDuracion(tc.entrada)
			if (err != nil) != tc.hayErr {
				t.Fatalf("ParseDuracion(%q) error = %v; hayErr = %v", tc.entrada, err, tc.hayErr)
			}
			if got != tc.quiero {
				t.Errorf("ParseDuracion(%q) = %v; quiero %v", tc.entrada, got, tc.quiero)
			}
		})
	}
}
```

## 9. Logging y observabilidad

Coherente con la fila «Logging» de la tabla «Código moderno obligatorio» del Bootstrap y con la guía de logging de la biblioteca ([Añadir_uso_de_log_profesional.md](Añadir_uso_de_log_profesional.md)).

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| L1 | Solo `log/slog`. Sin `log` estándar ni `fmt.Println`/`fmt.Printf` en producción. | Bootstrap, RN | linter (forbidigo para `fmt.Print*` y `log.*`; depguard para `log`) |
| L2 | Registra **eventos del catálogo** de la funcionalidad con sus campos permitidos; nombre del evento estable (`slog.Info("sesion.iniciada", ...)`), nunca un mensaje libre. | Bootstrap | revisión; test (el test comprueba el evento emitido con un handler en memoria) |
| L3 | Atributos tipados y con clave estable: `slog.String("perfil_id", id)`, no pares sueltos desordenados. | docs de `log/slog` | linter (sloglint: `attr-only` o `kv-only`, uno solo) |
| L4 | Sin datos sensibles en el log: texto de reuniones o documentos, claves, tokens, rutas personales, importes. Registra identificadores opacos y recuentos. | Bootstrap | revisión; test de redacción |
| L5 | Un `*slog.Logger` se inyecta por constructor; no uses `slog.Default()` en el dominio. | GG, Bootstrap | revisión |
| L6 | Usa el logger con contexto (`InfoContext(ctx, ...)`) cuando el manejador extrae datos del `ctx`. | docs de `log/slog` | linter (sloglint: `context`) |
| L7 | Un error se registra una sola vez, donde se maneja (E6), con el error como atributo (`slog.Any("error", err)` o `slog.String`). | UG | revisión |
| L8 | Niveles: `Debug` solo en desarrollo, `Info` para eventos del catálogo, `Warn` recuperable, `Error` solo para fallos que requieren atención. | docs de `log/slog` | revisión |
| L9 | El log de desarrollo y el de producción se configuran en un único sitio de arranque (`cmd`/`main`), con rotación y retención según el plan. | Bootstrap | revisión |

`slog.NewMultiHandler` (Go 1.26) permite enviar el mismo registro a fichero y a consola sin código propio. Los nombres exactos de las opciones de `sloglint` deben comprobarse en GL **[sin confirmar]**.

## 10. Seguridad básica

| # | Regla | Fuente | Comprueba |
|---|---|---|---|
| S1 | `gosec` en `verify` (a través de `golangci-lint`). Un hallazgo no se suprime con `//nolint` sin motivo escrito y aprobado. | GL (linters), proyecto gosec | linter (gosec) |
| S2 | `govulncheck ./...` antes de preparar una publicación y tras cambiar dependencias; el resultado y su fecha se anotan. Instalarlo es una herramienta nueva: **necesita aprobación**; la directiva `tool` de `go.mod` (Go 1.24) permite fijar su versión. | docs de Go (vulnerabilidades), RN go1.24 | test/CI (govulncheck) **[no verificado en piloto]** |
| S3 | Toda entrada que cruza un **binding de Wails** es no fiable: valídala en Go (tipo, longitud, rango, enumeraciones, política de campos desconocidos), aunque el frontend ya la haya validado. Zod en el frontend no sustituye a Go (reglas de [Uso_de_Esquemas_zod.md](Uso_de_Esquemas_zod.md) y Bootstrap §8.1). | Bootstrap | test (casos hostiles en cada binding); revisión |
| S4 | `os/exec` **sin shell**: `exec.CommandContext(ctx, "programa", arg1, arg2)`, jamás `sh -c`/`cmd /c` con texto concatenado. El ejecutable es una constante o una lista blanca; nunca un valor del usuario. | docs de `os/exec`, gosec G204 | linter (gosec G204); revisión |
| S5 | Rutas que llegan del exterior: abre con `os.OpenRoot` (Go 1.24/1.25, confinado, rechaza `..` y enlaces simbólicos que escapan) o, si no es posible, `filepath.Clean` + `filepath.IsLocal` + comprobación de prefijo. | RN go1.24, docs de `path/filepath` | linter (gosec G304, G305, G703); test con `../` |
| S6 | Sin secretos en el código, en `go.mod`, en logs ni en variables de entorno de la configuración de la app (Bootstrap). | Bootstrap | linter (gosec G101); revisión |
| S7 | Permisos mínimos al crear ficheros y directorios (`0o600`, `0o700` para datos del usuario). | docs de `os`, gosec | linter (gosec G301, G302, G306) |
| S8 | HTTP saliente: cliente con `Timeout` y `http.NewRequestWithContext`; cierra `resp.Body`; limita lo que lees (`io.LimitReader`). | UG, GG | linter (noctx, bodyclose, gosec G107/G110) |
| S9 | TLS sin `InsecureSkipVerify`. | docs de `crypto/tls` | linter (gosec G402) |
| S10 | Aleatoriedad de seguridad con `crypto/rand`, no `math/rand`. | docs | linter (gosec G404) |
| S11 | Sin `unsafe` salvo en un adaptador documentado y con test. | GG | linter (gosec G103) |
| S12 | Plantillas HTML con `html/template` y nunca interpolando HTML de origen externo. | docs | linter (gosec G203) |
| S13 | Descompresión con límites (tamaño y número de entradas) y comprobación de rutas del archivo. | gosec | linter (gosec G110, G305) |

```go
// Bien: sin shell, con contexto y lista blanca
cmd := exec.CommandContext(ctx, rutaFfmpeg, "-i", entradaValidada, salidaValidada)
```

Los identificadores de reglas `G…` proceden de la lista de gosec que muestra GL (consultada el 2026-12-11); la lista de reglas cambia entre versiones de `golangci-lint`, así que comprueba los códigos en la versión fijada.

## 11. Configuración de partida de golangci-lint para `verify`

**Estado confirmado (2026-12-11).**

- Última versión: **v2.16.0** (publicada el 2026-12-09 según los *releases* de GitHub). Fija la versión exacta en el plan; no uses `latest`.
- Formato de configuración: `version: "2"` («el único valor posible», GL). Los formateadores van en una sección propia `formatters` y los linters en `linters`; `linters.default` admite `standard` (por defecto), `all`, `none` y `fast`. Los linters `standard` son errcheck, govet, ineffassign, staticcheck y unused **[sin confirmar en esta consulta; comprueba `golangci-lint linters`]**.
- Formateadores disponibles (GL): `gci`, `gofmt`, `gofumpt`, `goimports`, `golines`, `swaggo`.
- Exclusiones: `linters.exclusions` con `generated` (`strict`, `lax` o `disable`; por defecto `lax`), `paths`, `rules` y `presets` (`comments`, `common-false-positives`, `legacy`, `std-error-handling`).
- Subcomandos útiles: `golangci-lint run`, `golangci-lint fmt` (solo formato; `-d/--diff` muestra el diff sin reescribir), `golangci-lint config verify` (valida la configuración contra el esquema JSON), `golangci-lint linters` **[sin confirmar el nombre exacto]**.
- La instalación de `golangci-lint` y el fijado de su versión son una **herramienta nueva: necesitan la aprobación de la persona responsable**. El agente puede preparar la instalación, pero no la ejecuta sin esa aprobación.

**Ejecución por impacto (GL, página de CLI).**

| Opción | Efecto |
|---|---|
| `--new-from-rev REV` | Solo incidencias creadas tras la revisión `REV`. Recomendada en CI frente a `--new`. |
| `--new-from-merge-base REF` | Solo incidencias creadas tras el mejor ancestro común con `HEAD`. En el fichero: `issues.new-from-merge-base`. El formato exacto del valor no está detallado en la página de CLI; en el fichero de ejemplo es una rama (`main`). |
| `--new-from-patch PATH` | Solo incidencias del parche indicado. |
| `--new` / `-n` | Solo incidencias nuevas: cambios sin preparar o sin seguimiento, o `HEAD~` si no hay. Puede saltarse el parche actual si hay generados sin preparar. |
| `--whole-files` | Incluye todo el fichero tocado (requiere `--new-from-rev` o `--new-from-patch`). |

Reglas de uso en `verify`:

- `verify:quick`: `golangci-lint run --new-from-merge-base=main ./...` (o `--new-from-rev=<rev base>`) sobre los paquetes tocados; una selección vacía no es un éxito (la ejecución dice cuántos paquetes analizó).
- `verify` completo y puertas de publicación: `golangci-lint run ./...` sin `--new-*`, de modo que ninguna deuda quede oculta. Con `--new-*` el análisis sigue siendo del módulo; lo que se filtra son las incidencias.
- `golangci-lint fmt -d` (o `gofmt -l`) comprueba el formato sin reescribir; `golangci-lint run --fix` y `fmt` sin `-d` reescriben ficheros: solo en una tarea de formato aprobada.
- Una ejecución fallida o interrumpida nunca se presenta como superada (Bootstrap).

**`.golangci.yml` de partida [no verificado en piloto].** Los nombres de linters y claves salen de GL (2026-12-11). Los ajustes finos (`settings`) deben comprobarse con `golangci-lint config verify` antes de adoptarlos.

```yaml
# .golangci.yml: configuración de partida (golangci-lint v2.x, fijar la versión en el plan)
# [no verificado en piloto]
version: "2"

run:
  timeout: 10m            # evita bloqueos en CI; ajustar tras medir
  tests: true             # los tests también se analizan
  modules-download-mode: readonly   # no modificar go.mod al analizar
  # build-tags: [windows]  # añadir las etiquetas reales del proyecto

linters:
  default: none           # lista explícita: nada se activa por sorpresa al actualizar
  enable:
    # Base (estándar de golangci-lint)
    - errcheck            # E1, F3: errores sin comprobar
    - govet               # copylocks, lostcancel, waitgroup, hostport, printf...
    - ineffassign
    - staticcheck         # incluye revisiones de estilo y deprecaciones
    - unused
    # Estilo y diseño
    - revive              # nombres, exported, receptores, context-as-argument
    - gocritic            # patrones comunes de error y estilo
    # Errores y contexto
    - errorlint           # %w, errors.Is/As (E2, E3)
    - nilerr              # devuelve nil con err != nil (y viceversa)
    - contextcheck        # propagación de ctx (C3)
    - containedctx        # ctx en struct (C2)
    # HTTP
    - bodyclose
    - noctx
    # Seguridad
    - gosec               # S1..S13
    # Modernización y limpieza
    - modernize           # sugiere API moderna (M1..M7)
    - intrange            # for range n (M1)
    - copyloopvar         # borra copias de variable de bucle (M5)
    - usetesting          # t.Context, t.TempDir, t.Setenv (M6, T4)
    - perfsprint
    # Logging
    - sloglint            # slog coherente (L3, L6)
    # Tests
    - thelper             # t.Helper (T3)
    - tparallel
    - testableexamples
    # Candidatos opcionales, activar tras medir ruido en el piloto:
    # - depguard          # imports: dominio no importa Wails (P4, L1)
    # - forbidigo         # fmt.Print*, log.*, time.Sleep (L1, C11)
    # - gochecknoglobals  # estado global (F9)
    # - gochecknoinits    # init() (F10)
    # - paralleltest
    # - testpackage
    # - exhaustive
    # - recvcheck
    # - ireturn

  settings:
    errcheck:
      check-type-assertions: true     # a := b.(T) sin comprobar
    errorlint:
      errorf: true
      asserts: true
      comparison: true
    govet:
      enable-all: true                # [sin confirmar] la clave; algunos analizadores son ruidosos (fieldalignment)
      disable:
        - fieldalignment              # optimización de memoria, no corrección
    gosec:
      excludes: []                    # no excluir reglas sin motivo aprobado
    revive:
      # reglas por defecto de revive; añadir solo las del proyecto
      rules:
        - name: exported
        - name: package-comments
        - name: var-naming
        - name: receiver-naming
        - name: context-as-argument
        - name: error-naming
        - name: indent-error-flow
    # depguard (ejemplo; la forma exacta de `rules` debe comprobarse) [sin confirmar]:
    # depguard:
    #   rules:
    #     dominio-sin-wails:
    #       files: ["**/internal/**"]
    #       deny:
    #         - pkg: github.com/wailsapp/wails/v3
    #           desc: el dominio no importa Wails (Bootstrap)

  exclusions:
    generated: strict                 # respeta «Code generated ... DO NOT EDIT.»
    paths:
      - frontend/bindings             # bindings de `wails3 generate bindings`; ajustar a la ruta real
      - frontend/node_modules
    presets:
      - comments
      - std-error-handling
    rules:
      - path: '(.+)_test\.go'
        linters:
          - gosec                     # los tests usan rutas y permisos temporales; revisar tras medir
          - errcheck

formatters:
  enable:
    - gofumpt                         # superconjunto estricto de gofmt
    - goimports
  exclusions:
    generated: strict
    paths:
      - frontend/bindings
```

Notas de la configuración:

- `default: none` con lista explícita sigue la política de la biblioteca de no activar herramientas por sorpresa al actualizar; el coste es que un linter nuevo útil hay que añadirlo a mano. Alternativa: `default: standard` más `enable`.
- **Bindings generados.** `wails3 generate bindings` produce código (TypeScript y, según proyecto, Go). `generated: strict` excluye los ficheros con la cabecera estándar de Go (`// Code generated ... DO NOT EDIT.`); los ficheros TypeScript no los analiza Go. Si algún Go generado no lleva esa cabecera, añade su ruta a `exclusions.paths` **[no verificado en piloto]**. El código generado tampoco se pasa por `go fix` ni por mutation testing (`Tests.md` §34).
- **gofumpt** es más estricto que `gofmt`: elige uno en el plan, no los dos con reglas distintas.
- Los linters de la lista opcional no se activan en bloque: se miden en el piloto (ruido, tiempo) y se promueven uno a uno en el plan.
- `//nolint` solo con linter concreto y motivo (`//nolint:gosec // motivo`); `nolintlint` puede comprobarlo **[no verificado en piloto]**.
- Una regla de la tabla de este documento cuyo linter no esté activado queda como «revisión» hasta que se active.

## 12. Tabla resumen: regla → cómo se comprueba

| Regla | Comprobación |
|---|---|
| P1, P6, P7 nombres | linter (revive: `var-naming`) |
| P2 sin `util`/`common` | revisión (revive parcial) |
| P3 tartamudeo | linter (revive: `exported`) y revisión |
| P4 `internal/` y dominio sin Wails | compilador; linter (depguard) o test de imports |
| P5 sin `Get` | revisión |
| P9 documentación de exportados | linter (revive) |
| E1 errores sin comprobar | linter (errcheck) |
| E2, E3 `%w`, `errors.Is/As` | linter (errorlint) |
| E4 `errors.AsType` | revisión |
| E5, E6, E8, E9, E10 | revisión |
| E7 mensajes de error | linter (staticcheck ST1005) |
| E11 nil en interfaz de error | linter (nilerr, govet) y test |
| E12 errores hacia el frontend | test de contrato y revisión |
| I1, I2, I3 interfaces | revisión |
| I4 comprobación en compilación | compilador |
| I5, I6 receptores | linter (revive) |
| I8 copia de locks | linter (govet: `copylocks`) |
| C1 goroutines con dueño | test (goleak o synctest) y revisión |
| C2, C3 `context` | linter (revive, containedctx, contextcheck) |
| C4 `cancel()` | linter (govet: `lostcancel`) |
| C5, C6, C7 canales y mutex | revisión |
| C8, C9 `WaitGroup.Go` y `Add` | revisión; linter (govet: `waitgroup`) |
| C10 `errgroup` | revisión (`go.mod` contra el plan) |
| C11 sin `time.Sleep` | test; linter (forbidigo, opcional) |
| C14 carreras | test (`go test -race`) |
| C15 fugas | test (goleak, con aprobación) |
| C16 temporizadores | test (`testing/synctest`) |
| F1 retorno temprano | linter (revive) |
| F2, F3 `defer` | linter (errcheck, gocritic) y revisión |
| F4, F5, F6, F7, F8 diseño | revisión |
| F9, F10 global e `init` | linter (gochecknoglobals, gochecknoinits, opcionales) y revisión |
| M1 a M7 modernización | linter (intrange, modernize, copyloopvar, usetesting); `go fix` |
| M8 `os.Root` | revisión; linter (gosec) |
| M9, M11, M12 | revisión; `go fix` para `new(expr)` |
| T1, T6, T7, T11 estilo de test | revisión |
| T3 `t.Helper` | linter (thelper) |
| T4 `t.Cleanup`, `t.TempDir`, `t.Context` | linter (usetesting) |
| T5 sin dormir | test (`-race -count=N -shuffle=on`) y revisión |
| T8 fuzzing | test (`go test -fuzz`, tarea separada) |
| T9 ejemplos | test; linter (testableexamples, opcional) |
| T12 `-race` | test |
| L1 solo `slog` | linter (forbidigo o depguard) |
| L2 eventos del catálogo | test (handler en memoria) y revisión |
| L3, L6 atributos y contexto | linter (sloglint) |
| L4 sin datos sensibles | test de redacción y revisión |
| S1 gosec | linter (gosec) |
| S2 vulnerabilidades | `govulncheck` (con aprobación) |
| S3 entrada del binding | test (casos hostiles) y revisión |
| S4 `os/exec` sin shell | linter (gosec G204) y revisión |
| S5 rutas | linter (gosec G304, G305, G703) y test con `../` |
| S7 a S13 | linter (gosec, noctx, bodyclose) |
| Formato | linter (formatters `gofumpt`/`goimports` o `gofmt`) |

**Pendientes antes de adoptar la guía en un proyecto:** fijar la versión de Go y de `golangci-lint` en el plan; aprobar goleak, go-cmp, `govulncheck` y la herramienta de lint como dependencias o herramientas; medir en el piloto el ruido de los linters opcionales; comprobar en el entorno Windows que `go test -race` funciona (cgo y compilador C) y confirmar los puntos marcados **[sin confirmar]** y **[no verificado en piloto]**.
