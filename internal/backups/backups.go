// Package backups crea, verifica y restaura copias de proyectos (002,
// RF-081 a RF-083, R-008, R-009). Una copia es un paquete `.diagramas` con
// un informe de incluidos, excluidos, inaccesibles y dependencias externas,
// opcionalmente cifrado. Restaurar crea siempre un proyecto independiente.
// No depende de Wails.
package backups

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"diagramas/internal/clock"
	"diagramas/internal/credentials"
	"diagramas/internal/ids"
	"diagramas/internal/projects"
	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// Códigos de error estables.
const (
	CodigoCopiaDanada        = "COP-COPIA-DANADA"
	CodigoDestinoNoValido    = "COP-DESTINO-NO-VALIDO"
	CodigoOrigenNoDisponible = "COP-ORIGEN-NO-DISPONIBLE"
	CodigoClaveNoDisponible  = "COP-CLAVE-NO-DISPONIBLE"
	CodigoNoDisponible       = "COP-NO-DISPONIBLE"
	CodigoCopiaDesconocida   = "COP-COPIA-DESCONOCIDA"
)

// Constantes de RF-081 y del formato de la copia.
const (
	Conservar        = 10
	Periodo          = 24 * time.Hour
	NombreInforme    = ".copia-diagramas.json"
	EstadoVerificada = "verificada"
	EstadoDanada     = "danada"
	extensionCopia   = ".diagramas"
	extensionCifrada = ".diagramas.cifrado"
	maxInforme       = 16 << 20
)

// MotivoReferenciaIlegible: referencia de importación que no se ha podido
// interpretar y queda fuera para no copiarla sin filtrar (RF-082).
const MotivoReferenciaIlegible = "referencia-ilegible"

// carpetaReferencias es donde viven las referencias de ingeniería inversa.
const carpetaReferencias = "ingenieria/"

func esReferencia(rel string) bool {
	rel = strings.ToLower(rel)
	return strings.HasPrefix(rel, carpetaReferencias) && strings.HasSuffix(rel, ".json")
}

// Entrada del informe. En dependencias, Ruta es el identificador del
// documento vinculado que no se incluyó.
type Entrada struct {
	Ruta   string `json:"ruta"`
	SHA256 string `json:"sha256,omitempty"`
	Bytes  int64  `json:"bytes,omitempty"`
	Motivo string `json:"motivo,omitempty"`
}

// Informe de contenido de una copia (CA-082).
type Informe struct {
	Formato      int       `json:"formato"`
	ProyectoID   string    `json:"proyecto"`
	Creada       string    `json:"creada"`
	Incluidos    []Entrada `json:"incluidos"`
	Excluidos    []Entrada `json:"excluidos"`
	Inaccesibles []Entrada `json:"inaccesibles"`
	Dependencias []Entrada `json:"dependencias"`
}

// Omitidas son las referencias de ingeniería que no han entrado en la copia:
// las ilegibles y las que no se han podido leer (RF-082).
func (i Informe) Omitidas() []Entrada {
	var r []Entrada
	for _, e := range slices.Concat(i.Excluidos, i.Inaccesibles) {
		if e.Motivo == MotivoReferenciaIlegible || (e.Motivo == "sin-acceso" && esReferencia(e.Ruta)) {
			r = append(r, e)
		}
	}
	return r
}

// Copia registrada en este equipo.
type Copia struct {
	ID         string
	ProyectoID string
	Ruta       string
	Creada     string
	Huella     string
	Estado     string
	Cifrada    bool
	Informe    Informe
}

// Solicitud de copia. Vinculados: documentos vinculados incluidos de forma
// explícita, con su ruta local (RF-082).
type Solicitud struct {
	Origen     string
	Destino    string
	Cifrar     bool
	Contrasena string
	Vinculados map[string]string
}

// Ajustes de copia de un proyecto.
type Ajustes struct {
	Cifrar           bool
	GuardarEnLlavero bool
	Contrasena       string
	ClaveEnLlavero   bool // solo lectura
}

// Restauracion realizada.
type Restauracion struct {
	Carpeta      string
	ProyectoID   string
	Dependencias []Entrada
}

// Opciones del servicio.
type Opciones struct {
	Reloj        clock.Reloj
	Credenciales credentials.Almacen
	Parametros   Parametros
}

// Copias de proyectos sobre la base interna.
type Copias struct {
	db *sql.DB
	op Opciones
}

// Nuevas crea el servicio.
func Nuevas(db *sql.DB, op Opciones) *Copias {
	if op.Reloj == nil {
		op.Reloj = clock.Sistema()
	}
	if op.Parametros == (Parametros{}) {
		op.Parametros = ParametrosIniciales()
	}
	return &Copias{db: db, op: op}
}

func noDisponible(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*validation.Error](err); ok {
		return err
	}
	return validation.Nuevo(CodigoNoDisponible, nil)
}

func destinoNoValido(motivo string) error {
	return validation.Nuevo(CodigoDestinoNoValido, map[string]string{"motivo": motivo})
}

func danada() error { return validation.Nuevo(CodigoCopiaDanada, nil) }

func huellaArchivo(ruta string) (string, error) {
	f, err := os.Open(ruta) //nolint:gosec // copia elegida por el usuario
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }() // lectura
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func dentro(base, ruta string) bool {
	rel, err := filepath.Rel(base, ruta)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func sanear(nombre string) string {
	var b strings.Builder
	for _, r := range nombre {
		if r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			r = '_'
		}
		b.WriteRune(r)
	}
	s := strings.TrimRight(b.String(), ". ")
	for utf8.RuneCountInString(s) > 80 {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	if s == "" {
		return "proyecto"
	}
	return s
}

// Ajustes devuelve los ajustes de copia de un proyecto.
func (c *Copias) Ajustes(ctx context.Context, proyectoID string) (Ajustes, error) {
	var a Ajustes
	var ref sql.NullString
	err := c.db.QueryRowContext(ctx, `SELECT cifrar, referencia FROM copia_ajuste WHERE proyecto_id = ?`, proyectoID).Scan(&a.Cifrar, &ref)
	if errors.Is(err, sql.ErrNoRows) {
		return a, nil
	}
	a.ClaveEnLlavero = ref.Valid
	return a, noDisponible(err)
}

func (c *Copias) referencia(ctx context.Context, proyectoID string) (string, error) {
	var ref sql.NullString
	err := c.db.QueryRowContext(ctx, `SELECT referencia FROM copia_ajuste WHERE proyecto_id = ?`, proyectoID).Scan(&ref)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return ref.String, noDisponible(err)
}

// Configurar fija el cifrado y, con consentimiento, guarda la contraseña en
// el llavero para las copias automáticas. Sin consentimiento la olvida.
func (c *Copias) Configurar(ctx context.Context, proyectoID string, a Ajustes) error {
	if !ids.Valido(proyectoID) {
		return validation.Nuevo(CodigoCopiaDesconocida, nil)
	}
	anterior, err := c.referencia(ctx, proyectoID)
	if err != nil {
		return err
	}
	var ref any
	switch {
	case a.Cifrar && a.GuardarEnLlavero && a.Contrasena == "" && anterior != "":
		ref = anterior // se conserva la clave ya guardada
	case a.Cifrar && a.GuardarEnLlavero:
		if err = validarContrasena(a.Contrasena); err != nil {
			return err
		}
		if c.op.Credenciales == nil {
			return validation.Nuevo(CodigoClaveNoDisponible, nil)
		}
		nueva := anterior
		if nueva == "" {
			nueva = credentials.NuevaReferencia()
		}
		if err = c.op.Credenciales.Guardar(nueva, a.Contrasena); err != nil {
			return validation.Nuevo(CodigoClaveNoDisponible, nil)
		}
		ref = nueva
	case anterior != "" && c.op.Credenciales != nil:
		if err = c.op.Credenciales.Olvidar(anterior); err != nil {
			return validation.Nuevo(CodigoClaveNoDisponible, nil)
		}
	}
	_, err = c.db.ExecContext(ctx, `INSERT INTO copia_ajuste(proyecto_id, cifrar, referencia) VALUES (?, ?, ?)
		ON CONFLICT(proyecto_id) DO UPDATE SET cifrar = excluded.cifrar, referencia = excluded.referencia`, proyectoID, a.Cifrar, ref)
	return noDisponible(err)
}

type archivo struct {
	rel, origen string
}

// recoger lista lo que entra en la copia y lo que no, con su motivo.
func recoger(origen string, m *projects.Manifiesto, vinculados map[string]string, inf *Informe) ([]archivo, error) {
	var lista []archivo
	err := filepath.WalkDir(origen, func(r string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(origen, r)
		rel = filepath.ToSlash(rel)
		if err != nil {
			inf.Inaccesibles = append(inf.Inaccesibles, Entrada{Ruta: rel, Motivo: "sin-acceso"})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		switch {
		case r == origen || d.IsDir():
		case !d.Type().IsRegular():
			inf.Excluidos = append(inf.Excluidos, Entrada{Ruta: rel, Motivo: "enlace"})
		case strings.HasPrefix(d.Name(), ".") && strings.HasSuffix(d.Name(), ".tmp"):
			inf.Excluidos = append(inf.Excluidos, Entrada{Ruta: rel, Motivo: "temporal"})
		case rel == NombreInforme:
			inf.Excluidos = append(inf.Excluidos, Entrada{Ruta: rel, Motivo: "reservado"})
		case projects.ValidarRuta(rel) != nil:
			inf.Inaccesibles = append(inf.Inaccesibles, Entrada{Ruta: rel, Motivo: "nombre-no-valido"})
		default:
			lista = append(lista, archivo{rel: rel, origen: r})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, d := range m.Documentos {
		if !d.Vinculado {
			continue
		}
		if ruta, ok := vinculados[d.ID]; ok && filepath.IsAbs(ruta) {
			rel := "vinculados/" + d.ID + "/" + sanear(filepath.Base(ruta))
			lista = append(lista, archivo{rel: rel, origen: ruta})
			continue
		}
		inf.Dependencias = append(inf.Dependencias, Entrada{Ruta: d.ID, Motivo: "vinculado"})
	}
	return lista, nil
}

// abrirParaCopiar devuelve lo que se escribirá de un archivo. filtro puede
// sustituir su contenido u omitirlo (datos nil y omitir).
func abrirParaCopiar(a archivo, filtro projects.Transformacion) (r io.ReadCloser, omitir bool, errLectura, errFiltro error) {
	if filtro != nil {
		datos, omitir, err := filtro(a.rel, func() ([]byte, error) {
			b, err := os.ReadFile(a.origen)
			errLectura = err
			return b, err
		})
		switch {
		case errLectura != nil:
			return nil, false, errLectura, nil
		case err != nil:
			return nil, false, nil, err
		case omitir:
			return nil, true, nil, nil
		case datos != nil:
			return io.NopCloser(bytes.NewReader(datos)), false, nil, nil
		}
	}
	f, err := os.Open(a.origen)
	if err != nil {
		return nil, false, err, nil
	}
	return f, false, nil, nil
}

// escribirZip escribe el paquete de la copia con el informe al final. Una
// referencia ilegible queda fuera y anotada; cualquier otro fallo del filtro
// hace fallar la copia: nada sale sin filtrar.
func escribirZip(w io.Writer, lista []archivo, inf *Informe, filtro projects.Transformacion) error {
	z := zip.NewWriter(w)
	for _, a := range lista {
		f, omitir, errLectura, err := abrirParaCopiar(a, filtro)
		switch {
		case validation.Es(err, reverse.CodigoReferenciaIlegible):
			inf.Excluidos = append(inf.Excluidos, Entrada{Ruta: a.rel, Motivo: MotivoReferenciaIlegible})
			continue
		case err != nil:
			return err
		case omitir:
			inf.Excluidos = append(inf.Excluidos, Entrada{Ruta: a.rel, Motivo: "temporal"})
			continue
		case errLectura != nil:
			inf.Inaccesibles = append(inf.Inaccesibles, Entrada{Ruta: a.rel, Motivo: "sin-acceso"})
			continue
		}
		dst, err := z.CreateHeader(&zip.FileHeader{Name: a.rel, Method: zip.Deflate})
		if err != nil {
			_ = f.Close()
			return err
		}
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(dst, h), f)
		_ = f.Close() // lectura
		if err != nil {
			return err
		}
		inf.Incluidos = append(inf.Incluidos, Entrada{Ruta: a.rel, SHA256: hex.EncodeToString(h.Sum(nil)), Bytes: n})
	}
	datos, err := json.MarshalIndent(inf, "", "  ")
	if err != nil {
		return err
	}
	dst, err := z.Create(NombreInforme)
	if err != nil {
		return err
	}
	if _, err = dst.Write(datos); err != nil {
		return err
	}
	return z.Close()
}

// Crear escribe, verifica y registra una copia. Si hay que cifrar y no hay
// contraseña, no escribe nada: nunca una copia en claro en su lugar.
func (c *Copias) Crear(ctx context.Context, s Solicitud) (Copia, error) {
	if !filepath.IsAbs(s.Origen) || !filepath.IsAbs(s.Destino) {
		return Copia{}, destinoNoValido("ruta")
	}
	if info, err := os.Stat(s.Destino); err != nil || !info.IsDir() {
		return Copia{}, destinoNoValido("destino")
	}
	if dentro(s.Origen, s.Destino) {
		return Copia{}, destinoNoValido("dentro-del-proyecto")
	}
	p, err := projects.AbrirCarpeta(s.Origen)
	if err != nil {
		return Copia{}, err
	}
	pid := p.Manifiesto.Proyecto.ID
	aj, err := c.Ajustes(ctx, pid)
	if err != nil {
		return Copia{}, err
	}
	cifrar, contrasena := s.Cifrar || aj.Cifrar, s.Contrasena
	if cifrar && contrasena == "" {
		ref, errRef := c.referencia(ctx, pid)
		if errRef != nil || ref == "" || c.op.Credenciales == nil {
			return Copia{}, validation.Nuevo(CodigoClaveNoDisponible, nil)
		}
		if contrasena, err = c.op.Credenciales.Leer(ref); err != nil {
			return Copia{}, validation.Nuevo(CodigoClaveNoDisponible, nil)
		}
	}
	if cifrar {
		if err = validarContrasena(contrasena); err != nil {
			return Copia{}, err
		}
	}
	// RF-082: sin elección expresa, las referencias viajan sin definiciones.
	var filtro projects.Transformacion = reverse.SinDefinicionesAlCompartir
	incluir, err := c.IncluirDefiniciones(ctx, pid)
	if err != nil {
		return Copia{}, err
	}
	if incluir {
		filtro = nil
	}
	ahora := c.op.Reloj.Ahora().UTC()
	inf := &Informe{Formato: 1, ProyectoID: pid, Creada: clock.FormatoInstante(ahora)}
	lista, err := recoger(s.Origen, p.Manifiesto, s.Vinculados, inf)
	if err != nil {
		return Copia{}, destinoNoValido("origen")
	}
	tmp, err := os.CreateTemp(s.Destino, ".copia-*.tmp")
	if err != nil {
		return Copia{}, destinoNoValido("escritura")
	}
	descartar := func(err error) (Copia, error) {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name()) // temporal propio
		return Copia{}, err
	}
	if cifrar {
		pr, pw := io.Pipe()
		errCifrar := make(chan error, 1)
		go func() {
			errC := cifrarCon(tmp, pr, contrasena, c.op.Parametros, TamanoFragmento)
			_ = pr.CloseWithError(errC)
			errCifrar <- errC
		}()
		err = escribirZip(pw, lista, inf, filtro)
		_ = pw.CloseWithError(err)
		if errC := <-errCifrar; err == nil {
			err = errC
		}
	} else {
		err = escribirZip(tmp, lista, inf, filtro)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if err != nil {
		return descartar(err)
	}
	if err = tmp.Close(); err != nil {
		return descartar(err)
	}
	if err = c.verificarArchivo(tmp.Name(), cifrar, contrasena); err != nil {
		return descartar(err)
	}
	huella, err := huellaArchivo(tmp.Name())
	if err != nil {
		return descartar(err)
	}
	ext := extensionCopia
	if cifrar {
		ext = extensionCifrada
	}
	base := filepath.Join(s.Destino, nombreSeguro(p.Manifiesto.Proyecto.Nombre)+"-"+ahora.Format("20060102T150405Z"))
	final := base + ext
	for i := 2; ; i++ {
		if _, err = os.Lstat(final); errors.Is(err, fs.ErrNotExist) {
			break
		}
		final = fmt.Sprintf("%s-%d%s", base, i, ext)
	}
	if err = os.Rename(tmp.Name(), final); err != nil {
		return descartar(err)
	}
	cp := Copia{ID: ids.Nuevo(), ProyectoID: pid, Ruta: final, Creada: inf.Creada, Huella: huella, Estado: EstadoVerificada, Cifrada: cifrar, Informe: *inf}
	if _, err = c.db.ExecContext(ctx, `INSERT INTO copia(id, proyecto_id, destino, creada, huella, estado, cifrada) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		cp.ID, pid, final, cp.Creada, huella, EstadoVerificada, cifrar); err != nil {
		return cp, noDisponible(err)
	}
	// Sin apuntar la copia íntegra no se retira ninguna.
	if err = c.apuntarIntegra(ctx, s.Origen, cp); err != nil {
		return cp, err
	}
	return cp, c.retener(ctx, pid, inf.Omitidas())
}

// copiaIntegra es la última copia que llevó todas las referencias y en buen
// estado. Se apunta al crearla: una copia cifrada no se puede releer sin clave.
type copiaIntegra struct {
	Copia       string   `json:"copia"`
	Referencias []string `json:"referencias"`
}

// apuntarIntegra anota cp si no omite nada y ninguna referencia que lleva
// está estropeada (con las definiciones incluidas se copian tal cual).
func (c *Copias) apuntarIntegra(ctx context.Context, origen string, cp Copia) error {
	if len(cp.Informe.Omitidas()) > 0 {
		return nil
	}
	raiz, err := os.OpenRoot(origen)
	if err != nil {
		return nil // sin poder comprobarla se conserva la anterior
	}
	defer func() { _ = raiz.Close() }() // lectura
	ci := copiaIntegra{Copia: cp.ID}
	for _, e := range cp.Informe.Incluidos {
		if !esReferencia(e.Ruta) {
			continue
		}
		leer := func() ([]byte, error) { return raiz.ReadFile(e.Ruta) }
		if _, _, errRef := reverse.SinDefinicionesAlCompartir(e.Ruta, leer); errRef != nil {
			return nil // no sirve como íntegra: se conserva la anterior
		}
		ci.Referencias = append(ci.Referencias, e.Ruta)
	}
	if len(ci.Referencias) == 0 {
		return nil
	}
	datos, err := json.Marshal(ci)
	if err != nil {
		return noDisponible(err)
	}
	return c.fijarPreferencia(ctx, cp.ProyectoID, claveIntegra, string(datos))
}

// protegida es la copia que la retención no toca: la última íntegra, mientras
// la copia recién hecha omita referencias que aquella sí llevó (RF-082).
func (c *Copias) protegida(ctx context.Context, proyectoID string, omitidas []Entrada) (string, error) {
	if len(omitidas) == 0 {
		return "", nil
	}
	valor, hay, err := c.preferencia(ctx, proyectoID, claveIntegra)
	var ci copiaIntegra
	if err != nil || !hay || json.Unmarshal([]byte(valor), &ci) != nil {
		return "", err
	}
	for _, e := range omitidas {
		if slices.Contains(ci.Referencias, e.Ruta) {
			return ci.Copia, nil
		}
	}
	return "", nil
}

// retener conserva las Conservar copias más recientes del proyecto y, si las
// últimas omiten referencias, una más: la última que las llevó. Solo borra
// archivos registrados cuyo contenido sigue siendo el que escribió la
// aplicación; si el usuario puso otra cosa en esa ruta, se olvida el registro.
func (c *Copias) retener(ctx context.Context, proyectoID string, omitidas []Entrada) error {
	guardar, err := c.protegida(ctx, proyectoID, omitidas)
	if err != nil {
		return err
	}
	filas, err := c.db.QueryContext(ctx, `SELECT id, destino, huella FROM copia WHERE proyecto_id = ? ORDER BY creada DESC, rowid DESC LIMIT -1 OFFSET ?`,
		proyectoID, Conservar)
	if err != nil {
		return noDisponible(err)
	}
	type vieja struct{ id, ruta, huella string }
	var viejas []vieja
	for filas.Next() {
		var v vieja
		if err = filas.Scan(&v.id, &v.ruta, &v.huella); err != nil {
			_ = filas.Close()
			return noDisponible(err)
		}
		viejas = append(viejas, v)
	}
	if err = filas.Close(); err != nil {
		return noDisponible(err)
	}
	for _, v := range viejas {
		if v.id == guardar {
			continue
		}
		if err = borrarCopiaPropia(v.ruta, v.huella); err != nil {
			continue // se reintenta en la siguiente copia
		}
		if _, err = c.db.ExecContext(ctx, `DELETE FROM copia WHERE id = ?`, v.id); err != nil {
			return noDisponible(err)
		}
	}
	return nil
}

// borrarCopiaPropia borra ruta solo si es un archivo normal con la huella
// registrada. Que no exista o que sea otra cosa no es un error.
func borrarCopiaPropia(ruta, huella string) error {
	info, err := os.Lstat(ruta)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return nil
	}
	if err != nil {
		return err
	}
	actual, err := huellaArchivo(ruta)
	if err != nil || actual != huella {
		return err
	}
	return os.Remove(ruta)
}

// Listar devuelve las copias de un proyecto, la más reciente primero.
func (c *Copias) Listar(ctx context.Context, proyectoID string) ([]Copia, error) {
	filas, err := c.db.QueryContext(ctx, `SELECT id, destino, creada, huella, estado, cifrada FROM copia WHERE proyecto_id = ? ORDER BY creada DESC, rowid DESC`, proyectoID)
	if err != nil {
		return nil, noDisponible(err)
	}
	defer func() { _ = filas.Close() }() // lectura
	var lista []Copia
	for filas.Next() {
		cp := Copia{ProyectoID: proyectoID}
		if err = filas.Scan(&cp.ID, &cp.Ruta, &cp.Creada, &cp.Huella, &cp.Estado, &cp.Cifrada); err != nil {
			return nil, noDisponible(err)
		}
		lista = append(lista, cp)
	}
	return lista, noDisponible(filas.Err())
}

// Toca indica si corresponde la copia diaria: hubo cambios y pasó un día
// desde la última (RF-081).
func (c *Copias) Toca(ctx context.Context, proyectoID string, modificado bool) (bool, error) {
	if !modificado {
		return false, nil
	}
	var ultima sql.NullString
	if err := c.db.QueryRowContext(ctx, `SELECT max(creada) FROM copia WHERE proyecto_id = ?`, proyectoID).Scan(&ultima); err != nil {
		return false, noDisponible(err)
	}
	if !ultima.Valid {
		return true, nil
	}
	t, err := time.Parse(time.RFC3339Nano, ultima.String)
	if err != nil {
		return true, nil //nolint:nilerr // una fecha ilegible no debe impedir la copia
	}
	return c.op.Reloj.Ahora().Sub(t) >= Periodo, nil
}

// verificarArchivo comprueba una copia recién escrita o guardada.
func (c *Copias) verificarArchivo(ruta string, cifrada bool, contrasena string) error {
	if cifrada {
		f, err := os.Open(ruta) //nolint:gosec // copia propia
		if err != nil {
			return danada()
		}
		defer func() { _ = f.Close() }() // lectura
		return Comprobar(f, contrasena)
	}
	_, err := verificarPaquete(ruta)
	return err
}

// verificarPaquete valida el paquete y la huella de cada archivo incluido.
func verificarPaquete(ruta string) (*Informe, error) {
	f, err := os.Open(ruta) //nolint:gosec // copia elegida por el usuario
	if err != nil {
		return nil, danada()
	}
	defer func() { _ = f.Close() }() // lectura
	info, err := f.Stat()
	if err != nil {
		return nil, danada()
	}
	if _, err = projects.ValidarPaquete(f, info.Size(), projects.TopesIniciales()); err != nil {
		return nil, danada()
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil {
		return nil, danada()
	}
	entradas := map[string]*zip.File{}
	for _, e := range z.File {
		entradas[e.Name] = e
	}
	fi, ok := entradas[NombreInforme]
	if !ok {
		return nil, danada()
	}
	var b bytes.Buffer
	if err = copiarEntrada(&b, fi); err != nil {
		return nil, danada()
	}
	var inf Informe
	if validation.DecodificarEstricto(b.Bytes(), &inf, maxInforme) != nil {
		return nil, danada()
	}
	esperados := map[string]bool{NombreInforme: true}
	for _, e := range inf.Incluidos {
		esperados[e.Ruta] = true
		zf, ok := entradas[e.Ruta]
		if !ok {
			return nil, danada()
		}
		h := sha256.New()
		if err = copiarEntrada(h, zf); err != nil || hex.EncodeToString(h.Sum(nil)) != e.SHA256 {
			return nil, danada()
		}
	}
	for nombre := range entradas {
		if !esperados[nombre] {
			return nil, danada()
		}
	}
	return &inf, nil
}

func copiarEntrada(w io.Writer, e *zip.File) error {
	r, err := e.Open()
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }() // lectura
	_, err = io.Copy(w, io.LimitReader(r, maxInforme*64))
	return err
}

// Verificar comprueba la huella de una copia registrada y su contenido. Con
// contraseña, también autentica una copia cifrada.
func (c *Copias) Verificar(ctx context.Context, id, contrasena string) error {
	var ruta, huella string
	var cifrada bool
	err := c.db.QueryRowContext(ctx, `SELECT destino, huella, cifrada FROM copia WHERE id = ?`, id).Scan(&ruta, &huella, &cifrada)
	if errors.Is(err, sql.ErrNoRows) {
		return validation.Nuevo(CodigoCopiaDesconocida, nil)
	}
	if err != nil {
		return noDisponible(err)
	}
	actual, err := huellaArchivo(ruta)
	switch {
	case err != nil || actual != huella:
		err = danada()
	case !cifrada:
		_, err = verificarPaquete(ruta)
	case contrasena != "":
		err = c.verificarArchivo(ruta, true, contrasena)
	}
	estado := EstadoVerificada
	if validation.Es(err, CodigoCopiaDanada) {
		estado = EstadoDanada
	}
	if _, errDB := c.db.ExecContext(ctx, `UPDATE copia SET estado = ? WHERE id = ?`, estado, id); errDB != nil && err == nil {
		return noDisponible(errDB)
	}
	return err
}

func cifrada(ruta string) (bool, error) {
	f, err := os.Open(ruta) //nolint:gosec // copia elegida por el usuario
	if err != nil {
		return false, danada()
	}
	defer func() { _ = f.Close() }() // lectura
	cab := make([]byte, len(magia))
	n, _ := io.ReadFull(f, cab)
	return n == len(magia) && string(cab) == magia, nil
}

// Restaurar crea un proyecto independiente en destino, que no debe existir.
// La copia se verifica entera antes de extraer nada; una copia cifrada con
// clave errónea o manipulada no produce ninguna salida.
func (c *Copias) Restaurar(ctx context.Context, ruta, destino, contrasena string) (Restauracion, error) {
	if !filepath.IsAbs(ruta) || !filepath.IsAbs(destino) {
		return Restauracion{}, destinoNoValido("ruta")
	}
	if _, err := os.Lstat(destino); !errors.Is(err, fs.ErrNotExist) {
		return Restauracion{}, destinoNoValido("destino-existe")
	}
	var huella string
	err := c.db.QueryRowContext(ctx, `SELECT huella FROM copia WHERE destino = ?`, ruta).Scan(&huella)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Restauracion{}, noDisponible(err)
	}
	if huella != "" {
		if actual, errH := huellaArchivo(ruta); errH != nil || actual != huella {
			return Restauracion{}, danada()
		}
	}
	paquete := ruta
	esCifrada, err := cifrada(ruta)
	if err != nil {
		return Restauracion{}, err
	}
	if esCifrada {
		tmp, errD := descifrarTemporal(ruta, filepath.Dir(destino), contrasena)
		if errD != nil {
			return Restauracion{}, errD
		}
		defer func() { _ = os.Remove(tmp) }() // temporal propio
		paquete = tmp
	}
	inf, err := verificarPaquete(paquete)
	if err != nil {
		return Restauracion{}, err
	}
	if err = projects.ExtraerPaquete(paquete, destino, projects.TopesIniciales()); err != nil {
		return Restauracion{}, err
	}
	r, err := independizar(destino, inf)
	if err != nil {
		_ = os.RemoveAll(destino) // carpeta recién creada por esta restauración
		return Restauracion{}, err
	}
	return r, nil
}

func descifrarTemporal(ruta, dir, contrasena string) (string, error) {
	if err := validarContrasena(contrasena); err != nil {
		return "", copiaRechazada()
	}
	src, err := os.Open(ruta) //nolint:gosec // copia elegida por el usuario
	if err != nil {
		return "", danada()
	}
	defer func() { _ = src.Close() }() // lectura
	tmp, err := os.CreateTemp(dir, ".restaurar-*.tmp")
	if err != nil {
		return "", destinoNoValido("escritura")
	}
	err = Descifrar(tmp, src, contrasena)
	if errCerrar := tmp.Close(); err == nil {
		err = errCerrar
	}
	if err != nil {
		_ = os.Remove(tmp.Name()) // temporal propio, vacío si la copia no se autenticó
		return "", err
	}
	return tmp.Name(), nil
}

// independizar quita el informe y da al proyecto restaurado un
// identificador nuevo, para que no comparta estado local con el original.
func independizar(destino string, inf *Informe) (Restauracion, error) {
	if err := os.Remove(filepath.Join(destino, NombreInforme)); err != nil {
		return Restauracion{}, err
	}
	p, err := projects.AbrirCarpeta(destino)
	if err != nil {
		return Restauracion{}, err
	}
	r := Restauracion{Carpeta: destino, ProyectoID: p.Manifiesto.Proyecto.ID, Dependencias: inf.Dependencias}
	if p.Manifiesto.Posterior() {
		return r, nil // un formato posterior no se reescribe; conserva su identificador
	}
	p.Manifiesto.Proyecto.ID = ids.Nuevo()
	nombre := []rune(p.Manifiesto.Proyecto.Nombre)
	p.Manifiesto.Proyecto.Nombre = strings.TrimSpace(string(nombre[:min(len(nombre), 240)]) + " (restaurado)")
	datos, err := p.Manifiesto.Serializar()
	if err != nil {
		return Restauracion{}, err
	}
	if err = os.WriteFile(filepath.Join(destino, "manifest.json"), datos, 0o600); err != nil {
		return Restauracion{}, err
	}
	r.ProyectoID = p.Manifiesto.Proyecto.ID
	return r, nil
}

// Buscar devuelve una copia registrada.
func (c *Copias) Buscar(ctx context.Context, id string) (Copia, error) {
	cp := Copia{ID: id}
	err := c.db.QueryRowContext(ctx, `SELECT proyecto_id, destino, creada, huella, estado, cifrada FROM copia WHERE id = ?`, id).
		Scan(&cp.ProyectoID, &cp.Ruta, &cp.Creada, &cp.Huella, &cp.Estado, &cp.Cifrada)
	if errors.Is(err, sql.ErrNoRows) {
		return cp, validation.Nuevo(CodigoCopiaDesconocida, nil)
	}
	return cp, noDisponible(err)
}
