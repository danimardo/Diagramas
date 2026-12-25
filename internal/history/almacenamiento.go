package history

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/validation"
)

// Consumo por proyecto y tipo, liberación con vista previa y límites
// editables (002 T086, RF-088). Liberar solo quita puntos automáticos: nunca
// borradores, puntos manuales ni de emergencia, ni las copias, que son
// archivos fuera del historial.

// CodigoLimiteNoValido rechaza un límite fuera de su intervalo.
const CodigoLimiteNoValido = "HIS-LIMITE-NO-VALIDO"

// Intervalos admitidos de los límites editables (propuesta sin aprobar).
const (
	MinDias      = 1
	MaxDias      = 3650
	MinVersiones = 10
	MaxVersiones = 1000
	MinBytes     = int64(100 << 20)
	MaxBytes     = int64(100 << 30)
)

// Claves propias en preferencia_proyecto con proyecto_id vacío, que ningún
// proyecto real usa.
const (
	claveLimites        = "historial.limites"
	prefijoNombreClave  = "historial.nombre:"
	guardarPreferencia  = `INSERT INTO preferencia_proyecto(proyecto_id, clave, valor) VALUES ('', ?, ?) ON CONFLICT(proyecto_id, clave) DO UPDATE SET valor = excluded.valor`
	tipoDeshacer        = "deshacer"
	prioridadAutomatico = 4
)

// tiposPorPrioridad reparte cada contenido compartido: cuenta una sola vez,
// en el primero de estos tipos que lo use.
var tiposPorPrioridad = []string{string(Manual), string(Emergencia), string(Borrador), tipoDeshacer, string(Automatico)}

// Uso es el espacio de un tipo de entrada de un proyecto. ProyectoID vacío
// reúne los archivos sueltos y lo que no tiene proyecto conocido.
type Uso struct {
	ProyectoID string
	Nombre     string
	Tipo       string
	Bytes      int64
}

// Liberacion es lo que se quita, o se quitaría, del historial.
type Liberacion struct {
	Puntos int
	Bytes  int64
}

// AnotarDocumento registra a qué proyecto pertenece un documento.
func (h *Historial) AnotarDocumento(ctx context.Context, id, proyectoID string) error {
	_, err := h.db.ExecContext(ctx, `INSERT INTO documento(id, proyecto_id, revision) VALUES (?, ?, 0)
		ON CONFLICT(id) DO UPDATE SET proyecto_id = excluded.proyecto_id`, id, proyectoID)
	return noDisponible(err)
}

// NombrarProyecto recuerda el nombre con el que mostrar un proyecto.
func (h *Historial) NombrarProyecto(ctx context.Context, proyectoID, nombre string) error {
	_, err := h.db.ExecContext(ctx, guardarPreferencia, prefijoNombreClave+proyectoID, nombre)
	return noDisponible(err)
}

// AsignarProyecto asigna a un proyecto el historial que ya exista de sus
// documentos, sin crear filas.
func (h *Historial) AsignarProyecto(ctx context.Context, proyectoID, nombre string, documentos []string) error {
	for _, id := range documentos {
		if _, err := h.db.ExecContext(ctx, `UPDATE documento SET proyecto_id = ? WHERE id = ?`, proyectoID, id); err != nil {
			return noDisponible(err)
		}
	}
	return h.NombrarProyecto(ctx, proyectoID, nombre)
}

// Desglose reparte el espacio de los contenidos por proyecto y tipo.
func (h *Historial) Desglose(ctx context.Context) ([]Uso, error) {
	filas, err := h.db.QueryContext(ctx, `SELECT c.hash, length(c.datos), u.tipo, COALESCE(d.proyecto_id, ''), COALESCE(n.valor, '')
		FROM (SELECT contenido_hash, documento_id, clase AS tipo FROM punto
			UNION ALL SELECT contenido_hash, documento_id, 'deshacer' FROM deshacer) u
		JOIN contenido c ON c.hash = u.contenido_hash
		JOIN documento d ON d.id = u.documento_id
		LEFT JOIN preferencia_proyecto n ON n.proyecto_id = '' AND n.clave = ? || d.proyecto_id
		ORDER BY c.hash, COALESCE(d.proyecto_id, '')`, prefijoNombreClave)
	if err != nil {
		return nil, noDisponible(err)
	}
	defer func() { _ = filas.Close() }()
	type dueno struct {
		prioridad int
		uso       Uso
	}
	contenidos := map[string]dueno{}
	for filas.Next() {
		var hash string
		var u Uso
		if err := filas.Scan(&hash, &u.Bytes, &u.Tipo, &u.ProyectoID, &u.Nombre); err != nil {
			return nil, noDisponible(err)
		}
		p := slices.Index(tiposPorPrioridad, u.Tipo)
		if p < 0 {
			p = prioridadAutomatico
		}
		if d, ok := contenidos[hash]; !ok || p < d.prioridad {
			contenidos[hash] = dueno{p, u}
		}
	}
	if err := filas.Err(); err != nil {
		return nil, noDisponible(err)
	}
	suma := map[Uso]int64{}
	for _, d := range contenidos {
		clave := d.uso
		clave.Bytes = 0
		suma[clave] += d.uso.Bytes
	}
	out := make([]Uso, 0, len(suma))
	for u, n := range suma {
		u.Bytes = n
		out = append(out, u)
	}
	slices.SortFunc(out, func(a, b Uso) int {
		return strings.Compare(a.Nombre+"\x00"+a.ProyectoID+"\x00"+a.Tipo, b.Nombre+"\x00"+b.ProyectoID+"\x00"+b.Tipo)
	})
	return out, nil
}

// simulando ejecuta f en una transacción; sin confirmar es la vista previa.
func (h *Historial) simulando(ctx context.Context, confirmar bool, f func(*sql.Tx) (Liberacion, error)) (Liberacion, error) {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return Liberacion{}, noDisponible(err)
	}
	defer func() { _ = tx.Rollback() }() // sin efecto tras Commit
	l, err := f(tx)
	if err != nil {
		return Liberacion{}, noDisponible(err)
	}
	if confirmar {
		if err := tx.Commit(); err != nil {
			return Liberacion{}, noDisponible(err)
		}
	}
	return l, nil
}

func (h *Historial) liberar(ctx context.Context, proyectos []string, confirmar bool) (Liberacion, error) {
	return h.simulando(ctx, confirmar, func(tx *sql.Tx) (Liberacion, error) {
		var l Liberacion
		antes, err := bytesTotales(ctx, tx)
		if err != nil {
			return l, err
		}
		for _, p := range proyectos {
			r, errB := tx.ExecContext(ctx, `DELETE FROM punto WHERE clase = 'automatico'
				AND documento_id IN (SELECT id FROM documento WHERE COALESCE(proyecto_id, '') = ?)`, p)
			if errB != nil {
				return l, errB
			}
			n, _ := r.RowsAffected()
			l.Puntos += int(n)
		}
		if _, errC := liberarContenidos(ctx, tx); errC != nil {
			return l, errC
		}
		despues, err := bytesTotales(ctx, tx)
		l.Bytes = antes - despues
		return l, err
	})
}

// VistaLiberar dice qué quitaría Liberar, sin cambiar nada.
func (h *Historial) VistaLiberar(ctx context.Context, proyectos []string) (Liberacion, error) {
	return h.liberar(ctx, proyectos, false)
}

// Liberar quita los puntos automáticos de los proyectos elegidos.
func (h *Historial) Liberar(ctx context.Context, proyectos []string) (Liberacion, error) {
	return h.liberar(ctx, proyectos, true)
}

// Limites devuelve los límites vigentes.
func (h *Historial) Limites() Limites {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.limites
}

func validarLimites(l Limites) error {
	mal := func(campo string, minimo, maximo int64) error {
		return validation.Nuevo(CodigoLimiteNoValido, map[string]string{"campo": campo,
			"minimo": strconv.FormatInt(minimo, 10), "maximo": strconv.FormatInt(maximo, 10)})
	}
	switch {
	case l.Dias < MinDias || l.Dias > MaxDias:
		return mal("dias", MinDias, MaxDias)
	case l.VersionesPorDocumento < MinVersiones || l.VersionesPorDocumento > MaxVersiones:
		return mal("versiones", MinVersiones, MaxVersiones)
	case l.BytesTotales < MinBytes || l.BytesTotales > MaxBytes:
		return mal("megabytes", MinBytes>>20, MaxBytes>>20)
	}
	return nil
}

// editables deja en los límites vigentes solo los tres que la persona cambia.
func (h *Historial) editables(l Limites) (Limites, error) {
	if err := validarLimites(l); err != nil {
		return Limites{}, err
	}
	r := h.Limites()
	r.Dias, r.VersionesPorDocumento, r.BytesTotales = l.Dias, l.VersionesPorDocumento, l.BytesTotales
	return r, nil
}

// VistaLimites dice qué quitaría la retención con otros límites.
func (h *Historial) VistaLimites(ctx context.Context, l Limites) (Liberacion, error) {
	l, err := h.editables(l)
	if err != nil {
		return Liberacion{}, err
	}
	return h.simulando(ctx, false, func(tx *sql.Tx) (Liberacion, error) {
		inf, err := h.purgarCon(ctx, tx, l)
		return Liberacion{Puntos: inf.Purgados, Bytes: inf.BytesLiberados}, err
	})
}

type limitesGuardados struct {
	Dias      int   `json:"dias"`
	Versiones int   `json:"versiones"`
	Bytes     int64 `json:"bytes"`
}

// FijarLimites valida, guarda y aplica los límites. No purga: lo hace Purgar.
func (h *Historial) FijarLimites(ctx context.Context, l Limites) error {
	l, err := h.editables(l)
	if err != nil {
		return err
	}
	datos, err := json.Marshal(limitesGuardados{l.Dias, l.VersionesPorDocumento, l.BytesTotales})
	if err != nil {
		return err
	}
	if _, err = h.db.ExecContext(ctx, guardarPreferencia, claveLimites, string(datos)); err != nil {
		return noDisponible(err)
	}
	h.mu.Lock()
	h.limites = l
	h.mu.Unlock()
	return nil
}

// CargarLimites recupera los límites guardados; unos ausentes, ilegibles o
// fuera de intervalo dejan los que había.
func (h *Historial) CargarLimites(ctx context.Context) error {
	var texto string
	err := h.db.QueryRowContext(ctx, `SELECT valor FROM preferencia_proyecto WHERE proyecto_id = '' AND clave = ?`, claveLimites).Scan(&texto)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return noDisponible(err)
	}
	l, ok := h.decodificar(texto)
	if !ok {
		return nil
	}
	h.mu.Lock()
	h.limites = l
	h.mu.Unlock()
	return nil
}

func (h *Historial) decodificar(texto string) (Limites, bool) {
	var g limitesGuardados
	if json.Unmarshal([]byte(texto), &g) != nil {
		return Limites{}, false
	}
	l := h.Limites()
	l.Dias, l.VersionesPorDocumento, l.BytesTotales = g.Dias, g.Versiones, g.Bytes
	return l, validarLimites(l) == nil
}
