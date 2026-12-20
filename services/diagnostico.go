package services

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"

	"diagramas/internal/logging"
	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// Topes del visor y del paquete (VAL-003).
const (
	tamanoPaginaRegistros = 100
	maxPaginaRegistros    = 500
	maxEntradasLeidas     = 50_000
	maxErroresPaquete     = 500
	maxTextoNovedad       = 20_000
	maxLineaRegistro      = 64 * 1024
	// CodigoDiagnosticoRuta: ruta de destino del paquete no válida.
	CodigoDiagnosticoRuta = "DIA-RUTA-NO-VALIDA"
	// CodigoDiagnosticoFiltro: filtro del visor fuera de tope o mal formado.
	CodigoDiagnosticoFiltro = "DIA-FILTRO-NO-VALIDO"
)

var nivelesRegistro = []string{"DEBUG", "INFO", "WARN", "ERROR"}

// FiltroRegistrosDTO filtra el visor (UI-SCR-023) por nivel, prefijo de
// código e intervalo, con paginación.
type FiltroRegistrosDTO struct {
	Niveles []string `json:"niveles,omitempty"`
	Codigo  string   `json:"codigo,omitempty"`
	Desde   string   `json:"desde,omitempty"`
	Hasta   string   `json:"hasta,omitempty"`
	Pagina  int      `json:"pagina,omitempty"`
	Tamano  int      `json:"tamano,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (f *FiltroRegistrosDTO) UnmarshalJSON(datos []byte) error {
	type alias FiltroRegistrosDTO
	var a alias
	if err := validation.DecodificarEstricto(datos, &a, 4*1024); err != nil {
		return err
	}
	*f = FiltroRegistrosDTO(a)
	return nil
}

// EntradaRegistroDTO es una fila del visor, ya sanitizada.
type EntradaRegistroDTO struct {
	Instante string            `json:"instante"`
	Nivel    string            `json:"nivel"`
	Codigo   string            `json:"codigo"`
	Campos   map[string]string `json:"campos"`
}

// RegistrosDTO es una página del visor.
type RegistrosDTO struct {
	Total    int                  `json:"total"`
	Entradas []EntradaRegistroDTO `json:"entradas"`
}

// ArchivoPaqueteDTO es un archivo del paquete con su contenido.
type ArchivoPaqueteDTO struct {
	Nombre    string `json:"nombre"`
	Contenido string `json:"contenido"`
}

// PaqueteDTO es la vista previa del paquete (PaqueteDiagnostico).
type PaqueteDTO struct {
	Archivos []ArchivoPaqueteDTO `json:"archivos"`
	Errores  int                 `json:"errores"`
}

// NovedadDTO es una versión del historial integrado.
type NovedadDTO struct {
	Version string `json:"version"`
	Fecha   string `json:"fecha,omitempty"`
	Texto   string `json:"texto"`
}

// LicenciaTerceroDTO es un componente de terceros con su licencia.
type LicenciaTerceroDTO struct {
	Nombre     string `json:"nombre"`
	Version    string `json:"version"`
	Ecosistema string `json:"ecosistema"`
	Licencia   string `json:"licencia"`
	Texto      string `json:"texto,omitempty"`
}

// AcercaDeDTO alimenta UI-SCR-005 y UI-SCR-025 sin red.
type AcercaDeDTO struct {
	Producto  string               `json:"producto"`
	Version   string               `json:"version"`
	Licencia  string               `json:"licencia"`
	Novedades []NovedadDTO         `json:"novedades"`
	Licencias []LicenciaTerceroDTO `json:"licencias"`
}

// DiagnosticoService ofrece el visor de registros, el paquete de diagnóstico
// local y «Acerca de». No existe ninguna acción de envío (RF-077).
type DiagnosticoService struct{ d *Dependencias }

// NuevoDiagnostico crea el servicio.
func NuevoDiagnostico(d *Dependencias) *DiagnosticoService { return &DiagnosticoService{d: d} }

func errFiltro(campo string) error {
	return validation.Nuevo(CodigoDiagnosticoFiltro, map[string]string{"campo": campo})
}

// Registros devuelve una página del registro local, de lo más reciente a lo
// más antiguo, con los valores sanitizados.
func (s *DiagnosticoService) Registros(f FiltroRegistrosDTO) (RegistrosDTO, error) {
	out := RegistrosDTO{Entradas: []EntradaRegistroDTO{}}
	if f.Tamano == 0 {
		f.Tamano = tamanoPaginaRegistros
	}
	if f.Tamano < 0 || f.Tamano > maxPaginaRegistros {
		return out, errFiltro("tamano")
	}
	if f.Pagina < 0 {
		return out, errFiltro("pagina")
	}
	if err := validation.TextoMax("codigo", f.Codigo, 32); err != nil {
		return out, err
	}
	for _, n := range f.Niveles {
		if !slices.Contains(nivelesRegistro, n) {
			return out, errFiltro("niveles")
		}
	}
	var desde, hasta time.Time
	var err error
	if f.Desde != "" {
		if desde, err = time.Parse(time.RFC3339, f.Desde); err != nil {
			return out, errFiltro("desde")
		}
	}
	if f.Hasta != "" {
		if hasta, err = time.Parse(time.RFC3339, f.Hasta); err != nil {
			return out, errFiltro("hasta")
		}
	}
	var filtradas []EntradaRegistroDTO
	for _, e := range s.leer() {
		if len(f.Niveles) > 0 && !slices.Contains(f.Niveles, e.Nivel) {
			continue
		}
		if f.Codigo != "" && !strings.HasPrefix(e.Codigo, f.Codigo) {
			continue
		}
		if t, errT := time.Parse(time.RFC3339, e.Instante); errT == nil {
			if (!desde.IsZero() && t.Before(desde)) || (!hasta.IsZero() && t.After(hasta)) {
				continue
			}
		}
		filtradas = append(filtradas, e)
	}
	out.Total = len(filtradas)
	ini := min(f.Pagina*f.Tamano, len(filtradas))
	fin := min(ini+f.Tamano, len(filtradas))
	out.Entradas = append(out.Entradas, filtradas[ini:fin]...)
	return out, nil
}

// leer recorre los archivos del registro, del más reciente al más antiguo.
func (s *DiagnosticoService) leer() []EntradaRegistroDTO {
	if s.d == nil || s.d.DirRegistros == "" {
		return nil
	}
	archivos, err := filepath.Glob(filepath.Join(s.d.DirRegistros, "diagramas-*.log"))
	if err != nil {
		return nil
	}
	sort.Sort(sort.Reverse(sort.StringSlice(archivos)))
	var out []EntradaRegistroDTO
	for _, a := range archivos {
		lineas := leerLineas(a)
		for i := len(lineas) - 1; i >= 0 && len(out) < maxEntradasLeidas; i-- {
			if e, ok := interpretarLinea(lineas[i]); ok {
				out = append(out, e)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Instante > out[j].Instante })
	return out
}

func leerLineas(ruta string) [][]byte {
	f, err := os.Open(ruta) //nolint:gosec // archivo del registro propio, dentro de DirRegistros
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 4096), maxLineaRegistro)
	var out [][]byte
	for sc.Scan() {
		out = append(out, bytes.Clone(sc.Bytes()))
	}
	return out
}

var reCodigoRegistro = regexp.MustCompile(`^[A-Z0-9-]{1,48}$`)

func interpretarLinea(l []byte) (EntradaRegistroDTO, bool) {
	var x struct {
		Instante string         `json:"instante"`
		Nivel    string         `json:"nivel"`
		Codigo   string         `json:"codigo"`
		Campos   map[string]any `json:"campos"`
	}
	if json.Unmarshal(l, &x) != nil || !reCodigoRegistro.MatchString(x.Codigo) || !slices.Contains(nivelesRegistro, x.Nivel) {
		return EntradaRegistroDTO{}, false
	}
	e := EntradaRegistroDTO{Instante: x.Instante, Nivel: x.Nivel, Codigo: x.Codigo, Campos: map[string]string{}}
	for k, v := range x.Campos {
		if len(e.Campos) == 16 || len(k) > 32 {
			break
		}
		var txt string
		switch y := v.(type) {
		case string:
			txt = y
		default:
			b, _ := json.Marshal(y)
			txt = string(b)
		}
		e.Campos[k] = sanearValor(txt)
	}
	return e, true
}

// VistaPreviaPaquete devuelve exactamente lo que contendría el paquete.
func (s *DiagnosticoService) VistaPreviaPaquete() (PaqueteDTO, error) {
	resumen := map[string]any{
		"producto":     "Diagramas",
		"version":      s.d.Version,
		"sistema":      s.sistema(),
		"so":           runtime.GOOS,
		"arquitectura": runtime.GOARCH,
		"go":           runtime.Version(),
		"depuracion":   Depuracion(s.d.Version),
		"generado":     time.Now().UTC().Format(time.RFC3339),
	}
	r, err := json.MarshalIndent(resumen, "", "  ")
	if err != nil {
		return PaqueteDTO{}, err
	}
	var errores strings.Builder
	n := 0
	for _, e := range s.leer() {
		if e.Nivel != "ERROR" && e.Nivel != "WARN" {
			continue
		}
		if n == maxErroresPaquete {
			break
		}
		b, _ := json.Marshal(e)
		errores.Write(b)
		errores.WriteByte('\n')
		n++
	}
	return PaqueteDTO{Archivos: []ArchivoPaqueteDTO{
		{Nombre: "resumen.json", Contenido: string(r)},
		{Nombre: "errores.jsonl", Contenido: errores.String()},
	}, Errores: n}, nil
}

func (s *DiagnosticoService) sistema() string {
	if s.d.Sistema == nil {
		return runtime.GOOS
	}
	return sanearValor(s.d.Sistema())
}

// GenerarPaquete escribe el ZIP en ruta, elegida con el diálogo nativo. Solo
// a petición y nunca se envía.
func (s *DiagnosticoService) GenerarPaquete(ruta string) error {
	malo := validation.Nuevo(CodigoDiagnosticoRuta, nil)
	if validation.TextoMax("ruta", ruta, 4096) != nil || !filepath.IsAbs(ruta) || !strings.EqualFold(filepath.Ext(ruta), ".zip") {
		return malo
	}
	if info, err := os.Stat(filepath.Dir(ruta)); err != nil || !info.IsDir() {
		return malo
	}
	p, err := s.VistaPreviaPaquete()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(ruta), ".diagnostico-*")
	if err != nil {
		return malo
	}
	nombre := tmp.Name()
	z := zip.NewWriter(tmp)
	for _, a := range p.Archivos {
		w, errC := z.Create(a.Nombre)
		if errC == nil {
			_, errC = w.Write([]byte(a.Contenido))
		}
		if errC != nil {
			err = errC
			break
		}
	}
	err = errors.Join(err, z.Close(), tmp.Close())
	if err == nil {
		err = os.Rename(nombre, ruta)
	}
	if err != nil {
		_ = os.Remove(nombre)
		return err
	}
	if s.d.Registro != nil {
		s.d.Registro.Registrar(EventoDiaPaquete, "", logging.Campos{"archivos": len(p.Archivos)})
	}
	return nil
}

// AcercaDe devuelve la versión, las novedades hasta la instalada (sin
// anunciar posteriores) y las licencias de terceros, todo incrustado.
func (s *DiagnosticoService) AcercaDe() AcercaDeDTO {
	a := AcercaDeDTO{Producto: "Diagramas", Version: s.d.Version, Licencia: "Apache-2.0",
		Novedades: novedadesHasta(s.d.Novedades, s.d.Version), Licencias: []LicenciaTerceroDTO{}}
	var lic struct {
		Componentes []LicenciaTerceroDTO `json:"componentes"`
	}
	if json.Unmarshal(s.d.LicenciasTerceros, &lic) == nil {
		a.Licencias = append(a.Licencias, lic.Componentes...)
	}
	return a
}

var reEncabezadoNovedad = regexp.MustCompile(`^##\s+\[?v?([^\]\s]+)\]?(?:\s+-\s+(\S+))?\s*$`)

// novedadesHasta interpreta CHANGELOG.md («## [x.y.z] - fecha») y conserva
// las versiones menores o iguales que la instalada, de la más reciente a la
// más antigua. Las secciones sin versión SemVer («Sin publicar») se omiten.
func novedadesHasta(changelog []byte, instalada string) []NovedadDTO {
	out := []NovedadDTO{}
	var actual *NovedadDTO
	var cuerpo strings.Builder
	cerrar := func() {
		if actual == nil {
			return
		}
		texto := strings.TrimSpace(cuerpo.String())
		if len([]rune(texto)) > maxTextoNovedad {
			texto = string([]rune(texto)[:maxTextoNovedad])
		}
		actual.Texto = texto
		if c, err := policy.Comparar(actual.Version, instalada); err == nil && c <= 0 {
			out = append(out, *actual)
		}
		actual = nil
		cuerpo.Reset()
	}
	for linea := range strings.SplitSeq(strings.ReplaceAll(string(changelog), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(linea, "## ") {
			cerrar()
			if m := reEncabezadoNovedad.FindStringSubmatch(linea); m != nil {
				if _, err := policy.ParsearVersion(m[1]); err == nil {
					actual = &NovedadDTO{Version: m[1], Fecha: m[2]}
				}
			}
			continue
		}
		if actual != nil {
			cuerpo.WriteString(linea)
			cuerpo.WriteByte('\n')
		}
	}
	cerrar()
	sort.SliceStable(out, func(i, j int) bool {
		c, _ := policy.Comparar(out[i].Version, out[j].Version)
		return c > 0
	})
	return out
}
