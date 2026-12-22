package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"diagramas/internal/diagrams"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"diagramas/internal/exporting"
	"diagramas/internal/validation"
)

// Manifiesto incremental (RF-026, RF-027, R-004): .diagramas-export.json en
// la carpeta de destino. Guarda solo huellas SHA-256, rutas relativas e
// instantes UTC: ningún secreto, contenido ni ruta del equipo.
const (
	ArchivoManifiesto = ".diagramas-export.json"
	maxManifiesto     = 8 << 20
	// CodigoManifiesto identifica un manifiesto ilegible.
	CodigoManifiesto = "CLI-MANIFIESTO-NO-VALIDO"
	maxRecurso       = 64 << 20
)

type huellasSalida struct {
	Fuente        string `json:"fuente"`
	Recursos      string `json:"recursos"`
	Estilos       string `json:"estilos"`
	Configuracion string `json:"configuracion"`
	Motor         string `json:"motor"`
}

type salidaManifiesto struct {
	Ruta         string        `json:"ruta"`
	Huellas      huellasSalida `json:"huellas"`
	HuellaSalida string        `json:"huellaSalida"`
	Instante     string        `json:"instante"`
}

type manifiesto struct {
	Formato int                `json:"formato"`
	Salidas []salidaManifiesto `json:"salidas"`
}

type estadoManifiesto int

const (
	manifiestoAusente estadoManifiesto = iota
	manifiestoValido
	manifiestoDanado
)

func leerManifiesto(raiz *os.Root) (manifiesto, estadoManifiesto) {
	f, err := raiz.Open(ArchivoManifiesto)
	if errors.Is(err, os.ErrNotExist) {
		return manifiesto{Formato: 1}, manifiestoAusente
	}
	if err != nil {
		return manifiesto{}, manifiestoDanado
	}
	defer func() { _ = f.Close() }()
	datos, err := io.ReadAll(io.LimitReader(f, maxManifiesto+1))
	if err != nil {
		return manifiesto{}, manifiestoDanado
	}
	var m manifiesto
	if err := validation.DecodificarEstricto(datos, &m, maxManifiesto); err != nil || m.Formato != 1 {
		return manifiesto{}, manifiestoDanado
	}
	return m, manifiestoValido
}

func (m manifiesto) buscar(ruta string) (salidaManifiesto, bool) {
	for _, s := range m.Salidas {
		if strings.EqualFold(s.Ruta, ruta) {
			return s, true
		}
	}
	return salidaManifiesto{}, false
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func huellaArchivo(raiz *os.Root, rel string) (string, error) {
	f, err := raiz.Open(rel)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// calcularHuellas devuelve las huellas de un par antes de generarlo. Si el
// motor no puede dar sus dependencias, no hay huellas fiables.
func calcularHuellas(ctx context.Context, env Entorno, p par) (huellasSalida, bool) {
	dep, err := env.Exportador.Dependencias(ctx, p.sol)
	if err != nil {
		return huellasSalida{}, false
	}
	rutas := slices.Clone(dep.Recursos)
	slices.Sort(rutas)
	var rec bytes.Buffer
	for _, r := range rutas {
		datos, err := p.sol.Leer(r, maxRecurso)
		if err != nil {
			fmt.Fprintf(&rec, "ilegible:%s;", motivoDeError(err))
			continue
		}
		rec.WriteString(sha(datos) + ";")
	}
	claves := make([]string, 0, len(p.sol.Propiedades))
	for k := range p.sol.Propiedades {
		claves = append(claves, k)
	}
	slices.Sort(claves)
	var cfg strings.Builder
	cfg.WriteString("formato=" + p.formato + "\n")
	// La sintaxis de secuencias la fija el tipo: el mismo texto como .puml o como .seq
	// da otra salida y no debe reutilizar la anterior (007 H-1).
	if sx := diagrams.SintaxisDeTipo(p.doc.Tipo); sx != "" {
		cfg.WriteString("sintaxis=" + sx + "\n")
	}
	for _, k := range claves {
		cfg.WriteString(k + "=" + p.sol.Propiedades[k] + "\n")
	}
	return huellasSalida{
		Fuente: sha(p.doc.Fuente), Recursos: sha(rec.Bytes()), Estilos: sha(dep.Estilos),
		Configuracion: sha([]byte(cfg.String())), Motor: sha([]byte(env.Exportador.Version())),
	}, true
}

// incremental es el estado de manifiesto y conflictos de una ejecución.
type incremental struct {
	env      Entorno
	man      manifiesto
	estado   estadoManifiesto
	conflict map[string]bool
	activo   bool
}

func (i *incremental) conflicto(destino string) bool { return i.conflict[destino] }

// prepararIncremental calcula las huellas de cada par y, con --update,
// decide qué se omite, qué se regenera y qué es un conflicto (RF-026, RF-027).
func prepararIncremental(ctx context.Context, env Entorno, inv *Invocacion, raiz *os.Root, existe func(string) bool, pares []par, _ *Raices, diag *registroDiag) *incremental {
	inc := &incremental{env: env, conflict: map[string]bool{}}
	if raiz == nil {
		return inc // --dry-run: no se lee ni se escribe el manifiesto
	}
	inc.activo = true
	inc.man, inc.estado = leerManifiesto(raiz)
	if inc.estado == manifiestoDanado {
		diag.Linea("manifiesto ilegible: las salidas existentes no tienen procedencia verificable")
	}
	update := inv.Opciones.Bool("update")
	enConflicto := inv.Opciones.Texto("on-conflict")
	usados := map[string]bool{}
	for _, p := range pares {
		if p.destino != "" {
			usados[strings.ToLower(p.destino)] = true
		}
	}
	for i := range pares {
		p := &pares[i]
		if p.estado != "" || p.sol.Leer == nil {
			continue
		}
		h, ok := calcularHuellas(ctx, env, *p)
		if ok {
			p.huella = &h
		}
		if !update || !existe(p.destino) {
			continue
		}
		// El destino existe: ¿es una salida nuestra y sin tocar?
		ent, tiene := inc.man.buscar(p.destino)
		if tiene && inc.estado == manifiestoValido {
			if actual, err := huellaArchivo(raiz, p.destino); err == nil && actual == ent.HuellaSalida {
				if ok && h == ent.Huellas {
					p.estado, p.motivo = exporting.Omitido, MotivoSinCambios
				}
				continue // nuestra: se regenera sobre ella si cambió algo
			}
		}
		// Ajena, modificada o sin procedencia verificable (RF-027).
		switch enConflicto {
		case "overwrite":
			continue
		case "rename":
			inc.renombrar(raiz, p, h, ok, existe, usados)
		default:
			inc.conflict[p.destino] = true
		}
	}
	return inc
}

// renombrar busca el primer destino con sufijo _n que sea libre o que ya sea
// una salida nuestra intacta (para no crear una copia nueva en cada pasada).
func (i *incremental) renombrar(raiz *os.Root, p *par, h huellasSalida, ok bool, existe func(string) bool, usados map[string]bool) {
	ext := path.Ext(p.destino)
	base := strings.TrimSuffix(p.destino, ext)
	for n := 1; ; n++ {
		cand := fmt.Sprintf("%s_%d%s", base, n, ext)
		if usados[strings.ToLower(cand)] {
			continue
		}
		if !existe(cand) {
			usados[strings.ToLower(cand)] = true
			p.destino = cand
			return
		}
		if i.estado != manifiestoValido {
			continue
		}
		ent, tiene := i.man.buscar(cand)
		if !tiene {
			continue
		}
		if actual, err := huellaArchivo(raiz, cand); err != nil || actual != ent.HuellaSalida {
			continue
		}
		usados[strings.ToLower(cand)] = true
		p.destino = cand
		if ok && h == ent.Huellas {
			p.estado, p.motivo = exporting.Omitido, MotivoSinCambios
		}
		return
	}
}

// cerrar actualiza el manifiesto con lo escrito en esta ejecución. Un
// manifiesto ilegible se conserva con el sufijo .invalido antes de escribir
// el nuevo; si no se escribió nada, no se toca nada.
func (i *incremental) cerrar(pares []par, rs []exporting.Resultado, raiz *os.Root) {
	if !i.activo || raiz == nil {
		return
	}
	escritas := map[string]salidaManifiesto{}
	for _, p := range pares {
		if p.exec < 0 || p.exec >= len(rs) || p.huella == nil {
			continue
		}
		if e := rs[p.exec].Estado; e != exporting.Completo && e != exporting.Incompleto {
			continue
		}
		h, err := huellaArchivo(raiz, p.destino)
		if err != nil {
			continue
		}
		escritas[strings.ToLower(p.destino)] = salidaManifiesto{
			Ruta: p.destino, Huellas: *p.huella, HuellaSalida: h, Instante: i.env.ahora().UTC().Format(time.RFC3339),
		}
	}
	if len(escritas) == 0 {
		return
	}
	nuevo := manifiesto{Formato: 1}
	if i.estado == manifiestoValido {
		for _, s := range i.man.Salidas {
			if _, reemplazada := escritas[strings.ToLower(s.Ruta)]; reemplazada {
				continue
			}
			if _, err := raiz.Lstat(s.Ruta); err != nil {
				continue // la salida ya no existe
			}
			nuevo.Salidas = append(nuevo.Salidas, s)
		}
	}
	for _, s := range escritas {
		nuevo.Salidas = append(nuevo.Salidas, s)
	}
	slices.SortFunc(nuevo.Salidas, func(a, b salidaManifiesto) int { return strings.Compare(a.Ruta, b.Ruta) })
	if i.estado == manifiestoDanado {
		for n := 0; ; n++ {
			destino := ArchivoManifiesto + ".invalido"
			if n > 0 {
				destino = fmt.Sprintf("%s.%d", destino, n)
			}
			if _, err := raiz.Lstat(destino); err != nil {
				_ = raiz.Rename(ArchivoManifiesto, destino)
				break
			}
		}
	}
	datos, err := jsonIndentado(nuevo)
	if err != nil {
		return
	}
	tmp := ArchivoManifiesto + ".tmp"
	if f, err := raiz.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600); err == nil {
		_, errW := f.Write(datos)
		errC := f.Close()
		if errW == nil && errC == nil && raiz.Rename(tmp, ArchivoManifiesto) == nil {
			return
		}
		_ = raiz.Remove(tmp)
	}
}
