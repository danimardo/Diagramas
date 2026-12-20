package connectors

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"io"
	"net"
	"syscall"
)

// ClasificarComun traduce los errores que no dependen del controlador:
// contexto, red y TLS. Devuelve nil si el error no es de esos tipos.
func ClasificarComun(ctx context.Context, err error) *Fallo {
	if ctx != nil && ctx.Err() != nil {
		return FalloDeContexto(ctx.Err())
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return FalloDeContexto(err)
	}
	var verif *tls.CertificateVerificationError
	var autoridad x509.UnknownAuthorityError
	var nombre x509.HostnameError
	var invalido x509.CertificateInvalidError
	var cabecera tls.RecordHeaderError
	var alerta tls.AlertError
	if errors.As(err, &verif) || errors.As(err, &autoridad) || errors.As(err, &nombre) ||
		errors.As(err, &invalido) || errors.As(err, &cabecera) || errors.As(err, &alerta) {
		return NuevoFallo(ClaseTLS, "TLS")
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return NuevoFallo(ClaseTiempoDeEspera, "RED-PLAZO")
	}
	var op *net.OpError
	var dns *net.DNSError
	if errors.As(err, &op) || errors.As(err, &dns) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, sql.ErrConnDone) {
		return NuevoFallo(ClaseConectividad, "RED")
	}
	return nil
}

// Recorrer ejecuta una consulta del conjunto fijo y entrega cada fila.
func Recorrer(ctx context.Context, c Consultor, id IDConsulta, leer func(*sql.Rows) error) error {
	filas, err := Consultar(ctx, c, id)
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		if err := leer(filas); err != nil {
			return err
		}
	}
	return filas.Err()
}
