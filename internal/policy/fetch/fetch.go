// Package fetch descarga la política firmada y su .sig (T029, R2-14): solo
// HTTPS, plazo total de 15 s, 256 KB como máximo y redirecciones acotadas,
// también a HTTPS. No verifica la firma: eso es de internal/policy. Lo usan
// el escritorio y, cuando exista, la CLI.
package fetch

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// Valores por defecto.
const (
	PlazoPorDefecto  = 15 * time.Second
	MaxRedirecciones = 3
)

// Opciones de la descarga. Cliente nil usa uno propio sin proxys ajenos al
// sistema; las pruebas pasan el del servidor TLS local.
type Opciones struct {
	Cliente *http.Client
	Plazo   time.Duration
}

var errRedireccion = errors.New("redirección no admitida")

func sinRed(motivo string) error {
	return validation.Nuevo(policy.CodigoSinRed, map[string]string{"motivo": motivo})
}

// Descargar obtiene url y url+".sig". Cualquier fallo de red, estado HTTP o
// redirección devuelve POL-SIN-RED; un fallo nunca cambia la mínima.
func Descargar(ctx context.Context, direccion string, op Opciones) (datos, firma []byte, err error) {
	if op.Plazo <= 0 {
		op.Plazo = PlazoPorDefecto
	}
	if !esHTTPS(direccion) {
		return nil, nil, sinRed("no-https")
	}
	cliente := &http.Client{}
	if op.Cliente != nil {
		c := *op.Cliente
		cliente = &c
	}
	cliente.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > MaxRedirecciones || req.URL.Scheme != "https" {
			return errRedireccion
		}
		return nil
	}
	ctx, cancelar := context.WithTimeout(ctx, op.Plazo)
	defer cancelar()
	datos, err = obtener(ctx, cliente, direccion, policy.MaxBytes)
	if err != nil {
		return nil, nil, err
	}
	firma, err = obtener(ctx, cliente, direccion+".sig", policy.MaxBytesFirma)
	if err != nil {
		return nil, nil, err
	}
	return datos, firma, nil
}

func esHTTPS(direccion string) bool {
	u, err := url.Parse(direccion)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

func obtener(ctx context.Context, cliente *http.Client, direccion string, max int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return nil, sinRed("direccion")
	}
	resp, err := cliente.Do(req)
	if err != nil {
		if errors.Is(err, errRedireccion) {
			return nil, sinRed("redireccion")
		}
		return nil, sinRed("red")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, sinRed("http-" + strconv.Itoa(resp.StatusCode))
	}
	cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, int64(max)+1))
	if err != nil {
		return nil, sinRed("red")
	}
	if len(cuerpo) > max {
		return nil, validation.Nuevo(policy.CodigoTamano, map[string]string{"maximo": strconv.Itoa(max)})
	}
	return cuerpo, nil
}
