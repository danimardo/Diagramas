package backups

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// Claves de preferencia_proyecto de las copias automáticas. Sin fila, las
// copias están activadas y van a la carpeta por omisión (RF-081).
const (
	claveDesactivadas = "copias.desactivadas"
	claveCarpeta      = "copias.carpeta"
	claveContenido    = "copias.contenido"
	claveIntegra      = "copias.integra"
)

// Programacion de las copias automáticas de un proyecto. Carpeta vacía es la
// carpeta por omisión dentro de Documentos.
type Programacion struct {
	Activas bool
	Carpeta string
}

// Automatico describe un proyecto abierto para su copia automática.
// Documentos es la carpeta de documentos del usuario; vacía, no hay carpeta
// por omisión.
type Automatico struct {
	ID, Nombre, Origen, Documentos string
	// AlCopiar avisa de que va a copiar y devuelve cómo dar la copia por
	// terminada; nil no avisa.
	AlCopiar func() (fin func(), err error)
	// AlCopiada recibe la copia escrita, con su informe; puede ser nil.
	AlCopiada func(Copia)
}

// nombresReservados de Windows: no sirven como carpeta, ni con extensión.
var nombresReservados = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"CONIN$": true, "CONOUT$": true, "COM0": true, "COM1": true, "COM2": true, "COM3": true, "COM4": true,
	"COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true, "LPT0": true, "LPT1": true,
	"LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true}

// nombreSeguro convierte el nombre del proyecto, que no es de confianza, en
// un nombre de archivo de un solo tramo.
func nombreSeguro(nombre string) string {
	s := sanear(strings.ToValidUTF8(nombre, "_"))
	tronco, _, _ := strings.Cut(s, ".")
	if nombresReservados[strings.ToUpper(strings.TrimRight(tronco, " "))] {
		return "_" + s
	}
	return s
}

// CarpetaPorDefecto es <documentos>\Diagramas\Copias\<proyecto>.
func CarpetaPorDefecto(documentos, proyecto string) string {
	return filepath.Join(documentos, "Diagramas", "Copias", nombreSeguro(proyecto))
}

func (c *Copias) preferencia(ctx context.Context, proyectoID, clave string) (string, bool, error) {
	var v string
	err := c.db.QueryRowContext(ctx, `SELECT valor FROM preferencia_proyecto WHERE proyecto_id = ? AND clave = ?`, proyectoID, clave).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, noDisponible(err)
}

// fijarPreferencia guarda el valor; vacío elimina la fila.
func (c *Copias) fijarPreferencia(ctx context.Context, proyectoID, clave, valor string) error {
	var err error
	if valor == "" {
		_, err = c.db.ExecContext(ctx, `DELETE FROM preferencia_proyecto WHERE proyecto_id = ? AND clave = ?`, proyectoID, clave)
	} else {
		_, err = c.db.ExecContext(ctx, `INSERT INTO preferencia_proyecto(proyecto_id, clave, valor) VALUES (?, ?, ?)
			ON CONFLICT(proyecto_id, clave) DO UPDATE SET valor = excluded.valor`, proyectoID, clave, valor)
	}
	return noDisponible(err)
}

// Programacion devuelve cómo se copia automáticamente un proyecto.
func (c *Copias) Programacion(ctx context.Context, proyectoID string) (Programacion, error) {
	_, desactivadas, err := c.preferencia(ctx, proyectoID, claveDesactivadas)
	if err != nil {
		return Programacion{}, err
	}
	carpeta, _, err := c.preferencia(ctx, proyectoID, claveCarpeta)
	return Programacion{Activas: !desactivadas, Carpeta: carpeta}, err
}

// Programar guarda la programación. Una carpeta elegida ha de ser absoluta,
// existir y estar fuera del proyecto.
func (c *Copias) Programar(ctx context.Context, proyectoID string, p Programacion, origen string) error {
	if !ids.Valido(proyectoID) {
		return validation.Nuevo(CodigoCopiaDesconocida, nil)
	}
	if p.Carpeta != "" {
		if !filepath.IsAbs(p.Carpeta) {
			return destinoNoValido("ruta")
		}
		p.Carpeta = filepath.Clean(p.Carpeta)
		if info, err := os.Stat(p.Carpeta); err != nil || !info.IsDir() {
			return destinoNoValido("destino")
		}
		if dentro(origen, p.Carpeta) {
			return destinoNoValido("dentro-del-proyecto")
		}
	}
	desactivadas := ""
	if !p.Activas {
		desactivadas = "si"
	}
	if err := c.fijarPreferencia(ctx, proyectoID, claveDesactivadas, desactivadas); err != nil {
		return err
	}
	return c.fijarPreferencia(ctx, proyectoID, claveCarpeta, p.Carpeta)
}

// huellaContenido resume los archivos que entrarían en una copia. No usa las
// fechas: un paquete se vuelve a extraer en cada apertura.
func huellaContenido(origen string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(origen, func(r string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || (strings.HasPrefix(d.Name(), ".") && strings.HasSuffix(d.Name(), ".tmp")) {
			return nil
		}
		rel, err := filepath.Rel(origen, r)
		if err != nil {
			return err
		}
		suma, err := huellaArchivo(r)
		if err != nil {
			// Una referencia que no se puede leer no detiene la copia: queda
			// fuera y se avisa (RF-082).
			if !esReferencia(filepath.ToSlash(rel)) {
				return err
			}
			suma = "sin-acceso"
		}
		_, err = fmt.Fprintf(h, "%q %s\n", filepath.ToSlash(rel), suma)
		return err
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

// Automatica hace la copia programada si toca: activadas, cambios desde la
// última copia (o desde que se observó el proyecto por primera vez) y un día
// desde la última (RF-081). Si falla no cambia nada y se vuelve a intentar.
func (c *Copias) Automatica(ctx context.Context, p Automatico) (bool, error) {
	pr, err := c.Programacion(ctx, p.ID)
	if err != nil || !pr.Activas {
		return false, err
	}
	huella, err := huellaContenido(p.Origen)
	if err != nil {
		return false, validation.Nuevo(CodigoOrigenNoDisponible, nil)
	}
	anterior, hay, err := c.preferencia(ctx, p.ID, claveContenido)
	if err != nil {
		return false, err
	}
	if !hay {
		return false, c.fijarPreferencia(ctx, p.ID, claveContenido, huella)
	}
	if anterior == huella {
		return false, nil
	}
	toca, err := c.Toca(ctx, p.ID, true)
	if err != nil || !toca {
		return false, err
	}
	carpeta := pr.Carpeta
	if carpeta == "" {
		if p.Documentos == "" {
			return false, destinoNoValido("documentos")
		}
		carpeta = CarpetaPorDefecto(p.Documentos, p.Nombre)
		if dentro(p.Origen, carpeta) {
			return false, destinoNoValido("dentro-del-proyecto")
		}
		if err = os.MkdirAll(carpeta, 0o750); err != nil {
			return false, destinoNoValido("escritura")
		}
	}
	if p.AlCopiar != nil {
		fin, errT := p.AlCopiar()
		if errT != nil {
			return false, errT
		}
		defer fin()
	}
	cp, err := c.Crear(ctx, Solicitud{Origen: p.Origen, Destino: carpeta})
	if cp.Ruta == "" {
		return false, err
	}
	if p.AlCopiada != nil {
		p.AlCopiada(cp)
	}
	// La copia ya está escrita: un fallo posterior (retención) se informa
	// sin repetirla.
	return true, errors.Join(err, c.fijarPreferencia(ctx, p.ID, claveContenido, huella))
}
