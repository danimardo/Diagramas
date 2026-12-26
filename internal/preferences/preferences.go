// Package preferences guarda las preferencias del usuario en su propia base
// (preferencias.db, R1-05). El caso de uso ActualizarPreferencia es su único
// escritor. Unas preferencias ilegibles se conservan sin tocar hasta que el
// usuario las restablece.
package preferences

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// Códigos de error del contrato.
const (
	CodigoClaveDesconocida = "PRF-CLAVE-DESCONOCIDA"
	CodigoValorNoAdmitido  = "PRF-VALOR-NO-ADMITIDO"
	CodigoSoloLectura      = "PRF-SOLO-LECTURA"
	CodigoNoDisponible     = "PRF-ALMACEN-NO-DISPONIBLE"
)

// Topes (VAL-003).
const (
	MaxClave      = 64
	MaxBytesValor = 4096
)

// Preferencias del usuario.
type Preferencias struct {
	Idioma     string
	Apariencia string
	Efectos    string
	// Autoguardado y IntervaloGuardado: RF-002 y RF-004. El intervalo son
	// segundos de inactividad.
	Autoguardado      string
	IntervaloGuardado string
	// RecalculoModo y RecalculoUmbral: ajuste general de recálculo de las
	// simulaciones de migración (RF-018a). Una excepción local del proyecto
	// prevalece sobre ellos.
	RecalculoModo   string
	RecalculoUmbral string
	// Inicio: restaurar la sesión anterior o empezar en Bienvenida (RF-006).
	Inicio string
	// Cierre: preguntar por los cambios o cerrar en silencio conservando los
	// borradores (RF-007).
	Cierre string
	// Notificaciones del sistema por importancia del aviso (014 RF-059e):
	// `activado` o `desactivado`.
	NotificarAlta        string
	NotificarMedia       string
	NotificarBaja        string
	NotificarInformativa string
	// ComplementoVisual: `local` o `compartido` (RF-045a).
	ComplementoVisual string
}

// Admitidos: valores de cada clave conocida. Los iniciales los fija Iniciales.
var Admitidos = map[string][]string{
	"idioma":            {"sistema", "es", "en", "pt", "fr"},
	"apariencia":        {"sistema", "claro", "oscuro"},
	"efectos":           {"automatico", "reducidos", "sin-efectos"},
	"autoguardado":      {"desactivado", "activado"},
	"intervaloGuardado": {"5", "10", "30", "60", "120"},
	"recalculoModo":     {RecalculoPredeterminado, "automatico", "manual"},
	"recalculoUmbral":   {"3", "5", "10", "15", "30", "60"},
	"inicio":            {"restaurar", "bienvenida"},
	"cierre":            {"preguntar", "silencioso"},
	"complementoVisual": {"local", "compartido"},

	"notificarAlta":        {"desactivado", "activado"},
	"notificarMedia":       {"desactivado", "activado"},
	"notificarBaja":        {"desactivado", "activado"},
	"notificarInformativa": {"desactivado", "activado"},
}

// RecalculoPredeterminado deja el modo en manos de los límites de tamaño de
// RF-063p; RecalculoUmbralInicial son los segundos de RF-063q.
const (
	RecalculoPredeterminado = "predeterminado"
	RecalculoUmbralInicial  = "10"
)

// IntervaloInicialGuardado son los segundos de inactividad iniciales (RF-004).
const IntervaloInicialGuardado = "30"

// Iniciales devuelve los valores iniciales.
func Iniciales() Preferencias {
	return Preferencias{Idioma: "sistema", Apariencia: "sistema", Efectos: "automatico",
		Autoguardado: "desactivado", IntervaloGuardado: IntervaloInicialGuardado,
		RecalculoModo: RecalculoPredeterminado, RecalculoUmbral: RecalculoUmbralInicial,
		Inicio: "restaurar", Cierre: "preguntar", ComplementoVisual: "local",
		NotificarAlta: "activado", NotificarMedia: "activado", NotificarBaja: "activado", NotificarInformativa: "desactivado"}
}

var migraciones = []storage.Migracion{
	{Version: 1, Aplicar: func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE preferencias(clave TEXT PRIMARY KEY, valor TEXT NOT NULL)`)
		return err
	}},
}

// Servicio es el dueño de las preferencias.
type Servicio struct {
	mu       sync.Mutex
	ruta     string
	reloj    clock.Reloj
	base     *storage.Base
	ilegible bool
	soloLect bool
}

// Abrir abre las preferencias. Si la base no se puede leer, el servicio queda
// en estado Ilegible: valores iniciales en memoria y sin escritura.
func Abrir(ctx context.Context, ruta string, reloj clock.Reloj) (*Servicio, error) {
	s := &Servicio{ruta: ruta, reloj: reloj}
	b, err := storage.Abrir(ctx, ruta, migraciones)
	if errors.Is(err, storage.ErrIlegible) {
		s.ilegible = true
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	s.base, s.soloLect = b, b.SoloLectura()
	return s, nil
}

// Ilegible indica que la base no se pudo leer.
func (s *Servicio) Ilegible() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ilegible
}

// Cerrar cierra la base.
func (s *Servicio) Cerrar() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.base != nil {
		err := s.base.Cerrar()
		s.base = nil
		return err
	}
	return nil
}

// Obtener devuelve las preferencias vigentes.
func (s *Servicio) Obtener() (Preferencias, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.leer()
}

func (s *Servicio) leer() (Preferencias, error) {
	p := Iniciales()
	if s.ilegible {
		return p, nil
	}
	if s.base == nil {
		return p, validation.Nuevo(CodigoNoDisponible, nil)
	}
	filas, err := s.base.DB().QueryContext(context.Background(), `SELECT clave, valor FROM preferencias`)
	if err != nil {
		return p, validation.Nuevo(CodigoNoDisponible, nil)
	}
	defer filas.Close()
	for filas.Next() {
		var clave, valor string
		if err := filas.Scan(&clave, &valor); err != nil {
			return p, validation.Nuevo(CodigoNoDisponible, nil)
		}
		if !admitido(clave, valor) {
			continue
		}
		switch clave {
		case "idioma":
			p.Idioma = valor
		case "apariencia":
			p.Apariencia = valor
		case "efectos":
			p.Efectos = valor
		case "autoguardado":
			p.Autoguardado = valor
		case "intervaloGuardado":
			p.IntervaloGuardado = valor
		case "recalculoModo":
			p.RecalculoModo = valor
		case "recalculoUmbral":
			p.RecalculoUmbral = valor
		case "inicio":
			p.Inicio = valor
		case "cierre":
			p.Cierre = valor
		case "complementoVisual":
			p.ComplementoVisual = valor
		case "notificarAlta":
			p.NotificarAlta = valor
		case "notificarMedia":
			p.NotificarMedia = valor
		case "notificarBaja":
			p.NotificarBaja = valor
		case "notificarInformativa":
			p.NotificarInformativa = valor
		}
	}
	return p, filas.Err()
}

// Autoguardado devuelve si el guardado automático está activo y la
// inactividad que exige (RF-002, RF-004). Si no se pueden leer las
// preferencias, vale lo inicial: desactivado.
func (s *Servicio) Autoguardado() (bool, time.Duration) {
	p, err := s.Obtener()
	if err != nil {
		p = Iniciales()
	}
	seg, err := strconv.Atoi(p.IntervaloGuardado)
	if err != nil {
		seg, _ = strconv.Atoi(IntervaloInicialGuardado)
	}
	return p.Autoguardado == "activado", time.Duration(seg) * time.Second
}

// NotificaImportancia indica si los avisos de esa importancia se notifican
// en el sistema. Si no se pueden leer las preferencias, vale lo inicial.
func (s *Servicio) NotificaImportancia(importancia string) bool {
	p, err := s.Obtener()
	if err != nil {
		p = Iniciales()
	}
	switch importancia {
	case "alta":
		return p.NotificarAlta == "activado"
	case "media":
		return p.NotificarMedia == "activado"
	case "baja":
		return p.NotificarBaja == "activado"
	case "informativa":
		return p.NotificarInformativa == "activado"
	}
	return false
}

func admitido(clave, valor string) bool {
	return slices.Contains(Admitidos[clave], valor)
}

// Validar comprueba una actualización sin aplicarla.
func Validar(clave, valor string) error {
	if err := validation.TextoMax("clave", clave, MaxClave); err != nil {
		return err
	}
	if err := validation.BytesMax("valor", valor, MaxBytesValor); err != nil {
		return err
	}
	if _, ok := Admitidos[clave]; !ok {
		return validation.Nuevo(CodigoClaveDesconocida, nil)
	}
	if !admitido(clave, valor) {
		return validation.Nuevo(CodigoValorNoAdmitido, map[string]string{"clave": clave})
	}
	return nil
}

// Actualizar es el caso de uso ActualizarPreferencia. Responde después de
// guardar; un error no cambia el valor anterior. Las claves desconocidas
// guardadas por otras versiones no se tocan.
func (s *Servicio) Actualizar(clave, valor string) (Preferencias, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := Validar(clave, valor); err != nil {
		p, _ := s.leer()
		return p, err
	}
	if s.ilegible || s.soloLect {
		p, _ := s.leer()
		return p, validation.Nuevo(CodigoSoloLectura, nil)
	}
	if s.base == nil {
		return Iniciales(), validation.Nuevo(CodigoNoDisponible, nil)
	}
	if _, err := s.base.DB().ExecContext(context.Background(), `INSERT INTO preferencias(clave, valor) VALUES (?, ?)
		ON CONFLICT(clave) DO UPDATE SET valor = excluded.valor`, clave, valor); err != nil {
		p, _ := s.leer()
		return p, validation.Nuevo(CodigoNoDisponible, nil)
	}
	return s.leer()
}

// Restablecer vuelve a los valores iniciales. Si la base era ilegible, la
// renombra a `.ilegible-<instante UTC>` y crea una nueva.
func (s *Servicio) Restablecer() (Preferencias, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ilegible {
		sello := strings.NewReplacer("-", "", ":", "").Replace(clock.FormatoInstante(s.reloj.Ahora()))
		if err := os.Rename(s.ruta, s.ruta+".ilegible-"+sello); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Iniciales(), validation.Nuevo(CodigoNoDisponible, nil)
		}
		b, err := storage.Abrir(context.Background(), s.ruta, migraciones)
		if err != nil {
			return Iniciales(), validation.Nuevo(CodigoNoDisponible, nil)
		}
		s.base, s.ilegible, s.soloLect = b, false, b.SoloLectura()
		return s.leer()
	}
	if s.soloLect {
		return Iniciales(), validation.Nuevo(CodigoSoloLectura, nil)
	}
	if s.base == nil {
		return Iniciales(), validation.Nuevo(CodigoNoDisponible, nil)
	}
	if _, err := s.base.DB().ExecContext(context.Background(), `DELETE FROM preferencias WHERE clave IN ('idioma', 'apariencia', 'efectos', 'autoguardado', 'intervaloGuardado', 'recalculoModo', 'recalculoUmbral', 'inicio', 'cierre', 'complementoVisual', 'notificarAlta', 'notificarMedia', 'notificarBaja', 'notificarInformativa') OR clave LIKE 'regla:%'`); err != nil {
		return Iniciales(), validation.Nuevo(CodigoNoDisponible, nil)
	}
	return s.leer()
}

// prefijoRegla distingue en la tabla las reglas de calidad desactivadas
// (RF-050), una fila por lenguaje y regla: «regla:<lenguaje>/<código>».
const prefijoRegla = "regla:"

// ReglasDesactivadas devuelve las reglas apagadas como «lenguaje/código». Si
// no se pueden leer, no hay ninguna: se muestran todos los diagnósticos.
func (s *Servicio) ReglasDesactivadas() map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := map[string]bool{}
	if s.base == nil {
		return res
	}
	filas, err := s.base.DB().QueryContext(context.Background(), `SELECT clave FROM preferencias WHERE clave LIKE 'regla:%'`)
	if err != nil {
		return res
	}
	defer filas.Close()
	for filas.Next() {
		var clave string
		if filas.Scan(&clave) != nil {
			return map[string]bool{}
		}
		res[strings.TrimPrefix(clave, prefijoRegla)] = true
	}
	if filas.Err() != nil {
		return map[string]bool{}
	}
	return res
}

// FijarRegla guarda la activación de una regla. Activa es lo inicial, así que
// solo ocupan fila las desactivadas. Quien llama comprueba que la regla existe.
func (s *Servicio) FijarRegla(lenguaje, codigo string, activa bool) error {
	clave := prefijoRegla + lenguaje + "/" + codigo
	if err := validation.TextoMax("clave", clave, MaxClave+len(prefijoRegla)); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ilegible || s.soloLect {
		return validation.Nuevo(CodigoSoloLectura, nil)
	}
	if s.base == nil {
		return validation.Nuevo(CodigoNoDisponible, nil)
	}
	consulta, args := `INSERT INTO preferencias(clave, valor) VALUES (?, 'desactivada') ON CONFLICT(clave) DO NOTHING`, []any{clave}
	if activa {
		consulta = `DELETE FROM preferencias WHERE clave = ?`
	}
	if _, err := s.base.DB().ExecContext(context.Background(), consulta, args...); err != nil {
		return validation.Nuevo(CodigoNoDisponible, nil)
	}
	return nil
}

// ResolverIdioma resuelve `sistema` con la etiqueta de idioma de Windows; si
// no es es, en, pt o fr, devuelve es.
func ResolverIdioma(pref, sistema string) string {
	if pref != "sistema" {
		return pref
	}
	base := strings.ToLower(strings.SplitN(strings.ReplaceAll(sistema, "_", "-"), "-", 2)[0])
	switch base {
	case "es", "en", "pt", "fr":
		return base
	}
	return "es"
}

// ResolverApariencia resuelve `sistema` con el tema de Windows.
func ResolverApariencia(pref string, sistemaOscuro bool) string {
	if pref != "sistema" {
		return pref
	}
	if sistemaOscuro {
		return "oscuro"
	}
	return "claro"
}
