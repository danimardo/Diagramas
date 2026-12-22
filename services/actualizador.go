package services

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"

	"diagramas/internal/policy"
	"diagramas/internal/updates"
)

// Adaptador del actualizador de Wails v3 (T010, T024, T031). La máquina de
// estados vive en internal/updates; aquí solo se traduce a app.Updater con el
// proveedor endpoint, sin ventana propia (WindowNone), sin CheckInterval (el
// planificador es de internal/updates) y con la clave pública incrustada, que
// hace obligatoria la firma (fail closed).

// ConfigActualizador fija la fuente de las actualizaciones.
type ConfigActualizador struct {
	// URL del manifiesto con {{platform}}, {{arch}} y {{channel}}.
	URL string
	// ClavePublica Ed25519 del actualizador (T001, distinta de la de la
	// política, T027). Sin clave no se crea el actualizador.
	ClavePublica []byte
	Version      string
	// Cliente HTTP; nil usa uno con plazo de cabeceras de 30 s.
	Cliente *http.Client
	// Recuperador guarda la copia del ejecutable anterior antes de instalar
	// y espera la señal de arranque correcto (T026); nil la desactiva.
	Recuperador *updates.Recuperador
	// Ejecutable en uso, que se copia; vacío usa os.Executable.
	Ejecutable string
}

// ErrSinClave indica que no hay clave pública de producción incrustada.
var ErrSinClave = errors.New("actualizador sin clave pública: llega con T001")

// canalesWails reparte las consultas entre los manifiestos estable y
// preliminar. En preliminar se ofrece la mayor de las dos: si el manifiesto
// preliminar no existe (404) se vuelve a estable, y una estable posterior
// también actualiza a quien sigue el canal preliminar (security-maintenance.md).
type canalesWails struct {
	mu                  sync.Mutex
	canal               updates.Canal
	estable, preliminar updater.Provider
	alProgreso          func(int64, int64)
	descargaCompleta    bool
}

func (c *canalesWails) Name() string { return "endpoint" }

func (c *canalesWails) Check(ctx context.Context, req updater.CheckRequest) (*updater.Release, error) {
	c.mu.Lock()
	canal := c.canal
	c.mu.Unlock()
	est, errEst := c.estable.Check(ctx, req)
	if canal != updates.CanalPreliminar {
		return est, errEst
	}
	pre, errPre := c.preliminar.Check(ctx, req)
	switch {
	case errPre != nil && errEst != nil:
		return nil, errors.Join(errPre, errEst)
	case errPre != nil || pre == nil:
		return est, errEst
	case est == nil:
		return pre, nil
	}
	if cmp, err := policy.Comparar(est.Version, pre.Version); err == nil && cmp > 0 {
		return est, nil
	}
	return pre, nil
}

func (c *canalesWails) Download(ctx context.Context, r *updater.Release, dst io.Writer, onProgress func(int64, int64)) error {
	c.mu.Lock()
	f := c.alProgreso
	c.descargaCompleta = false
	c.mu.Unlock()
	err := c.estable.Download(ctx, r, dst, func(w, t int64) {
		onProgress(w, t)
		if f != nil {
			f(w, t)
		}
	})
	if err == nil {
		c.mu.Lock()
		c.descargaCompleta = true
		c.mu.Unlock()
	}
	return err
}

// FuenteWails implementa updates.Fuente sobre *updater.Updater.
type FuenteWails struct {
	u       *updater.Updater
	canales *canalesWails
	// T026.
	rec        *updates.Recuperador
	ejecutable string
	actual     string
	mu         sync.Mutex
	nueva      string
	reiniciar  func(context.Context) error
}

// NuevaFuenteWails configura u (app.Updater en el escritorio) y devuelve la
// fuente. Falla sin clave pública.
func NuevaFuenteWails(u *updater.Updater, cfg ConfigActualizador) (*FuenteWails, error) {
	if len(cfg.ClavePublica) == 0 {
		return nil, ErrSinClave
	}
	cliente := cfg.Cliente
	if cliente == nil {
		cliente = &http.Client{Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ResponseHeaderTimeout: updates.PrimerBytePorDefecto,
			TLSHandshakeTimeout:   updates.PrimerBytePorDefecto,
		}}
	}
	est, err := endpoint.New(endpoint.Config{URL: cfg.URL, Channel: string(updates.CanalEstable), HTTPClient: cliente})
	if err != nil {
		return nil, err
	}
	pre, err := endpoint.New(endpoint.Config{URL: cfg.URL, Channel: string(updates.CanalPreliminar), HTTPClient: cliente})
	if err != nil {
		return nil, err
	}
	c := &canalesWails{canal: updates.CanalEstable, estable: est, preliminar: pre}
	err = u.Init(updater.Config{
		CurrentVersion: cfg.Version,
		Providers:      []updater.Provider{c},
		PublicKey:      cfg.ClavePublica,
		Window:         updater.WindowNone,
	})
	if err != nil {
		return nil, err
	}
	f := &FuenteWails{u: u, canales: c, rec: cfg.Recuperador, ejecutable: cfg.Ejecutable, actual: cfg.Version}
	f.reiniciar = u.Restart
	return f, nil
}

// Buscar consulta el canal pedido.
func (f *FuenteWails) Buscar(ctx context.Context, canal updates.Canal) (*updates.Version, error) {
	f.canales.mu.Lock()
	f.canales.canal = canal
	f.canales.mu.Unlock()
	rel, err := f.u.Check(ctx)
	if err != nil || rel == nil {
		return nil, err
	}
	v := &updates.Version{Numero: rel.Version, Canal: updates.Canal(rel.Channel), Notas: rel.Notes, Tamano: rel.Artifact.Size}
	if rel.Verification != nil {
		if len(rel.Verification.Signature) > 0 {
			v.Firma = &updates.Firma{Algoritmo: rel.Verification.SignatureAlgo, Valor: rel.Verification.Signature}
		} else if len(rel.Verification.Digest) > 0 {
			v.Resumen = true
		}
	}
	if v.Canal == "" {
		v.Canal = canal
	}
	f.mu.Lock()
	f.nueva = rel.Version
	f.mu.Unlock()
	return v, nil
}

// Descargar descarga, verifica con la clave incrustada y prepara la versión.
// Cualquier fallo posterior a una descarga completa se trata como paquete no
// válido (ErrFirma): se descarta y la versión instalada queda intacta.
func (f *FuenteWails) Descargar(ctx context.Context, _ updates.Version, progreso func(int64, int64)) error {
	f.canales.mu.Lock()
	f.canales.alProgreso = progreso
	f.canales.mu.Unlock()
	err := f.u.DownloadAndInstall(ctx)
	f.canales.mu.Lock()
	completa := f.canales.descargaCompleta
	f.canales.alProgreso = nil
	f.canales.mu.Unlock()
	if err != nil && completa && ctx.Err() == nil {
		return errors.Join(updates.ErrFirma, err)
	}
	return err
}

// Instalar reinicia en la versión preparada. Antes guarda una copia del
// ejecutable anterior y deja pendiente la señal de arranque correcto (T026):
// si no se puede guardar la copia, no se instala. Si el reinicio falla, no
// queda nada pendiente. Además, el ayudante de Wails guarda su propio .bak y
// lo restaura si el nuevo no llega a arrancar (comprobación nativa: T019).
func (f *FuenteWails) Instalar(ctx context.Context) error {
	if f.rec != nil {
		exe := f.ejecutable
		if exe == "" {
			var err error
			if exe, err = os.Executable(); err != nil {
				return err
			}
		}
		f.mu.Lock()
		nueva := f.nueva
		f.mu.Unlock()
		if err := f.rec.Preparar(exe, f.actual, nueva); err != nil {
			return err
		}
	}
	if err := f.reiniciar(ctx); err != nil {
		if f.rec != nil {
			_ = f.rec.Confirmar() // no se cambió nada: sin copia ni pendiente
		}
		return err
	}
	return nil
}
