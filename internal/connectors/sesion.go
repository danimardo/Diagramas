package connectors

import (
	"context"
	"database/sql"
)

// Traductor clasifica un error del controlador (RF-123) sin su mensaje.
type Traductor func(ctx context.Context, err error) *Fallo

// Sesion abre una conexión con el plazo de conexión, inicia una transacción
// de solo lectura cuando el motor la admite y ejecuta fn con el plazo de
// catálogo. Al terminar o agotar un plazo cierra la conexión (CA-CRED-01).
// Si v no es nil, sus conexiones se cortan al vencer cada plazo.
func Sesion(ctx context.Context, t Tiempos, db *sql.DB, soloLectura bool, traducir Traductor, v *Vigia,
	fn func(ctx context.Context, c Consultor) *Fallo) *Fallo {
	defer db.Close()
	if err := ctx.Err(); err != nil {
		return FalloDeContexto(err)
	}
	t = t.Efectivos()
	db.SetMaxOpenConns(1)
	ctxConectar, cancelarConectar := context.WithTimeout(ctx, t.Conectar)
	detener := context.AfterFunc(ctxConectar, v.Cortar)
	conn, err := db.Conn(ctxConectar)
	if err == nil {
		err = conn.PingContext(ctxConectar)
	}
	if err != nil {
		f := traducir(ctxConectar, err)
		cancelarConectar()
		if conn != nil {
			_ = conn.Close()
		}
		return f
	}
	detener()
	cancelarConectar()
	defer conn.Close()

	ctxLeer, cancelarLeer := context.WithTimeout(ctx, t.Catalogo)
	defer cancelarLeer()
	defer context.AfterFunc(ctxLeer, v.Cortar)()
	if !soloLectura {
		return fn(ctxLeer, conn)
	}
	tx, err := conn.BeginTx(ctxLeer, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return traducir(ctxLeer, err)
	}
	defer func() { _ = tx.Rollback() }()
	return fn(ctxLeer, tx)
}

// Escalar lee una fila con valores de texto de una consulta del conjunto.
func Escalar(ctx context.Context, c Consultor, id IDConsulta, destinos ...any) error {
	filas, err := Consultar(ctx, c, id)
	if err != nil {
		return err
	}
	defer filas.Close()
	if !filas.Next() {
		if err := filas.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	if err := filas.Scan(destinos...); err != nil {
		return err
	}
	return filas.Err()
}

// ComprobarVersion devuelve el fallo `version-no-admitida` si procede.
func ComprobarVersion(m Motor, version string) *Fallo {
	if VersionAdmitida(m, version) {
		return nil
	}
	return NuevoFallo(ClaseVersionNoAdmitida, "VERSION").ConParametro("version", version)
}
