// Package logging es el envoltorio de slog del producto: catálogo cerrado de
// códigos, campos permitidos, saneamiento de rutas (LOG-005) y rotación
// propia de 10 MB, 200 MB y 14 días (LOG-002, D-001-2). Escribir nunca
// condiciona el éxito de una operación.
package logging

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"diagramas/internal/clock"
	"diagramas/internal/validation"
)

// Límites por defecto (LOG-002).
const (
	MaxArchivoPorDefecto = 10 * 1000 * 1000
	MaxTotalPorDefecto   = 200 * 1000 * 1000
	MaxEdadPorDefecto    = 14 * 24 * time.Hour
	maxValor             = 256
)

// Topes de RegistroService (contracts/servicios.md).
const (
	MaxCamposFrontend    = 16
	MaxClaveFrontend     = 32
	MaxValorFrontend     = 256
	CodigoEventoInvalido = "REG-EVENTO-INVALIDO"
)

// Estado del registro.
type Estado string

// Estados del archivo de registro.
const (
	EstadoActivo     Estado = "activo"
	EstadoSuspendido Estado = "suspendido"
	EstadoRecuperado Estado = "recuperado"
)

// Campos de un evento: identificadores, códigos y recuentos.
type Campos map[string]any

// Opciones del registrador.
type Opciones struct {
	Dir             string
	Reloj           clock.Reloj
	Depuracion      bool
	Personal        string
	MaxArchivo      int64
	MaxTotal        int64
	MaxEdad         time.Duration
	Abrir           func(ruta string) (io.WriteCloser, error)
	AlCambiarEstado func(Estado)
}

// Registrador escribe eventos del catálogo.
type Registrador struct {
	mu       sync.Mutex
	op       Opciones
	actual   io.WriteCloser
	nombre   string
	tamano   int64
	estado   Estado
	desde    time.Time
	personal *regexp.Regexp
	cerrado  bool
}

var (
	usuariosWindows = regexp.MustCompile(`(?i)[a-z]:[\\/]+users[\\/]+[^\\/"\s]+`)
	codigoSeguro    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
)

// camposAcotados son los campos de texto que llegan de fuera (R1-14, T047):
// fuera del patrón se registran como «desconocido».
var camposAcotados = map[string]bool{"codigoRecibido": true, "clave": true, "extension": true}

func acotarCampos(campos Campos) Campos {
	var res Campos
	for k, v := range campos {
		if !camposAcotados[k] {
			continue
		}
		if txt, ok := v.(string); ok && codigoSeguro.MatchString(txt) {
			continue
		}
		if res == nil {
			res = make(Campos, len(campos))
			maps.Copy(res, campos)
		}
		res[k] = "desconocido"
	}
	if res == nil {
		return campos
	}
	return res
}

// Nuevo crea un registrador. No abre el archivo hasta el primer evento.
func Nuevo(op Opciones) (*Registrador, error) {
	if op.Reloj == nil {
		op.Reloj = clock.Sistema()
	}
	if op.MaxArchivo <= 0 {
		op.MaxArchivo = MaxArchivoPorDefecto
	}
	if op.MaxTotal <= 0 {
		op.MaxTotal = MaxTotalPorDefecto
	}
	if op.MaxEdad <= 0 {
		op.MaxEdad = MaxEdadPorDefecto
	}
	if op.Abrir == nil {
		op.Abrir = func(ruta string) (io.WriteCloser, error) {
			return os.OpenFile(ruta, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) //nolint:gosec // ruta construida por el registrador dentro de op.Dir
		}
	}
	r := &Registrador{op: op, estado: EstadoActivo}
	if p := strings.TrimRight(op.Personal, `\/`); p != "" {
		partes := strings.FieldsFunc(p, func(c rune) bool { return c == '\\' || c == '/' })
		for i := range partes {
			partes[i] = regexp.QuoteMeta(partes[i])
		}
		r.personal = regexp.MustCompile(`(?i)` + strings.Join(partes, `[\\/]+`))
	}
	return r, nil
}

// Estado devuelve el estado actual del registro.
func (r *Registrador) Estado() Estado {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.estado
}

// Cerrar cierra el archivo actual.
func (r *Registrador) Cerrar() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cerrado = true
	if r.actual != nil {
		err := r.actual.Close()
		r.actual = nil
		return err
	}
	return nil
}

// RegistrarFrontend valida un evento que llega del frontend: solo códigos
// FRT- y los topes del contrato.
func (r *Registrador) RegistrarFrontend(codigo, operacion string, campos Campos) error {
	invalido := validation.Nuevo(CodigoEventoInvalido, nil)
	if !strings.HasPrefix(codigo, "FRT-") {
		return invalido
	}
	if len(campos) > MaxCamposFrontend {
		return invalido
	}
	for k, v := range campos {
		if utf8.RuneCountInString(k) > MaxClaveFrontend {
			return invalido
		}
		if s, ok := v.(string); ok && utf8.RuneCountInString(s) > MaxValorFrontend {
			return invalido
		}
	}
	if utf8.RuneCountInString(operacion) > 64 {
		return invalido
	}
	r.Registrar(codigo, operacion, campos)
	return nil
}

// Registrar escribe un evento. Un código desconocido o un campo no permitido
// se sustituye por REG-EVENTO-INVALIDO con el código recibido acotado.
func (r *Registrador) Registrar(codigo, operacion string, campos Campos) {
	entrada, ok := catalogo[codigo]
	if ok {
		permitidos := map[string]bool{}
		for _, c := range entrada.Campos {
			permitidos[c] = true
		}
		for k := range campos {
			if !permitidos[k] {
				ok = false
				break
			}
		}
	}
	if !ok {
		recibido := codigo
		if !codigoSeguro.MatchString(recibido) {
			recibido = "desconocido"
		}
		codigo, entrada, operacion = CodigoEventoInvalido, catalogo[CodigoEventoInvalido], ""
		campos = Campos{"codigoRecibido": recibido}
	}
	campos = acotarCampos(campos)
	if entrada.Nivel == slog.LevelDebug && !r.op.Depuracion {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cerrado {
		return
	}
	ahora := r.op.Reloj.Ahora()
	linea := r.formatear(ahora, entrada.Nivel, codigo, operacion, campos)
	if r.estado == EstadoSuspendido {
		dur := ahora.Sub(r.desde).Milliseconds()
		aviso := r.formatear(ahora, slog.LevelInfo, "REG-RECUPERADO", "", Campos{"duracionMs": dur})
		if r.escribir(ahora, aviso) != nil {
			return
		}
		r.cambiar(EstadoRecuperado)
		r.cambiar(EstadoActivo)
	}
	if err := r.escribir(ahora, linea); err != nil {
		r.suspender(ahora)
	}
}

func (r *Registrador) cambiar(e Estado) {
	r.estado = e
	if r.op.AlCambiarEstado != nil {
		r.op.AlCambiarEstado(e)
	}
}

func (r *Registrador) suspender(ahora time.Time) {
	if r.actual != nil {
		_ = r.actual.Close() // el disco ya falló; se suspende igualmente
		r.actual = nil
	}
	if r.estado != EstadoSuspendido {
		r.desde = ahora
		r.cambiar(EstadoSuspendido)
	}
}

func (r *Registrador) formatear(ahora time.Time, nivel slog.Level, codigo, operacion string, campos Campos) []byte {
	var buf bytes.Buffer
	h := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(grupos []string, a slog.Attr) slog.Attr {
			if len(grupos) > 0 {
				return a
			}
			switch a.Key {
			case slog.TimeKey:
				return slog.String("instante", clock.FormatoInstante(a.Value.Time()))
			case slog.LevelKey:
				return slog.String("nivel", a.Value.String())
			case slog.MessageKey:
				return slog.String("codigo", a.Value.String())
			}
			return a
		},
	})
	rec := slog.NewRecord(ahora, nivel, codigo, 0)
	if operacion != "" {
		rec.AddAttrs(slog.String("operacion", r.sanear(operacion)))
	}
	claves := make([]string, 0, len(campos))
	for k := range campos {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	attrs := make([]any, 0, len(claves))
	for _, k := range claves {
		attrs = append(attrs, r.atributo(k, campos[k]))
	}
	rec.AddAttrs(slog.Group("campos", attrs...))
	_ = h.Handle(context.Background(), rec)
	return buf.Bytes()
}

func (r *Registrador) atributo(k string, v any) slog.Attr {
	switch x := v.(type) {
	case string:
		return slog.String(k, r.sanear(x))
	case bool:
		return slog.Bool(k, x)
	case int:
		return slog.Int(k, x)
	case int64:
		return slog.Int64(k, x)
	case float64:
		return slog.Float64(k, x)
	default:
		return slog.String(k, "no-admitido")
	}
}

// sanear normaliza rutas personales (LOG-005), retira controles y acota.
func (r *Registrador) sanear(s string) string {
	if r.personal != nil {
		s = r.personal.ReplaceAllString(s, "~")
	}
	s = usuariosWindows.ReplaceAllString(s, "~")
	var b strings.Builder
	n := 0
	for _, c := range s {
		if c < 0x20 || c == 0x7f {
			continue
		}
		if n == maxValor {
			break
		}
		b.WriteRune(c)
		n++
	}
	return b.String()
}

func (r *Registrador) escribir(ahora time.Time, linea []byte) error {
	if r.actual != nil && r.tamano > 0 && r.tamano+int64(len(linea)) > r.op.MaxArchivo {
		_ = r.actual.Close() // se rota igualmente; el siguiente archivo es nuevo
		r.actual = nil
	}
	if r.actual == nil {
		if err := os.MkdirAll(r.op.Dir, 0o700); err != nil {
			return err
		}
		nombre := r.nuevoNombre(ahora)
		w, err := r.op.Abrir(filepath.Join(r.op.Dir, nombre))
		if err != nil {
			return err
		}
		r.actual, r.nombre, r.tamano = w, nombre, 0
		r.purgar(ahora)
	}
	n, err := r.actual.Write(linea)
	r.tamano += int64(n)
	return err
}

func (r *Registrador) nuevoNombre(ahora time.Time) string {
	base := "diagramas-" + ahora.UTC().Format("20060102-150405")
	nombre := base + ".log"
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(r.op.Dir, nombre)); os.IsNotExist(err) && nombre != r.nombre {
			return nombre
		}
		nombre = fmt.Sprintf("%s-%d.log", base, i)
	}
}

// purgar borra primero lo más antiguo: archivos de más de MaxEdad y, después,
// los necesarios para que lo cerrado más un archivo completo quepa en MaxTotal.
func (r *Registrador) purgar(ahora time.Time) {
	entradas, err := os.ReadDir(r.op.Dir)
	if err != nil {
		return
	}
	type arch struct {
		nombre string
		tam    int64
		mod    time.Time
	}
	var cerrados []arch
	var total int64
	for _, e := range entradas {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "diagramas-") || !strings.HasSuffix(e.Name(), ".log") || e.Name() == r.nombre {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		ruta := filepath.Join(r.op.Dir, e.Name())
		if ahora.Sub(info.ModTime()) > r.op.MaxEdad {
			_ = os.Remove(ruta) // purga por antigüedad: un fallo se reintenta en la próxima rotación
			continue
		}
		cerrados = append(cerrados, arch{e.Name(), info.Size(), info.ModTime()})
		total += info.Size()
	}
	sort.Slice(cerrados, func(i, j int) bool { return cerrados[i].nombre < cerrados[j].nombre })
	for len(cerrados) > 0 && total+r.op.MaxArchivo > r.op.MaxTotal {
		_ = os.Remove(filepath.Join(r.op.Dir, cerrados[0].nombre))
		total -= cerrados[0].tam
		cerrados = cerrados[1:]
	}
}
