package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"diagramas/internal/convert/sequence"
	"diagramas/internal/exporting"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/interchange/sql/sqlite"
	modelo "diagramas/internal/languages/sequence"
)

// MotivoConversionNoAdmitida: el par entrada y destino no tiene conversión.
const MotivoConversionNoAdmitida = "CLI-CONVERSION-NO-ADMITIDA"

// emisoresDDL son los dialectos con emisor hoy (D-011-3).
var emisoresDDL = map[sql.Dialecto]ddl.Emisor{sql.SQLite: sqlite.Emisor{}}

func sintaxisDe(nombre string) (modelo.Sintaxis, bool) {
	switch strings.ToLower(filepath.Ext(nombre)) {
	case ".seq":
		return modelo.SintaxisDiagrams, true
	case ".mmd", ".mermaid":
		return modelo.SintaxisMermaid, true
	case ".puml", ".plantuml":
		return modelo.SintaxisPlantUML, true
	}
	return "", false
}

// validarDestinoConvert comprueba --to antes de leer nada.
func validarDestinoConvert(to string) error {
	if modelo.Sintaxis(to).Valida() {
		return nil
	}
	if slices.Contains(sql.Dialectos, sql.Dialecto(to)) {
		return nil
	}
	return uso("--to %q no es una sintaxis (diagrams, mermaid, plantuml) ni un dialecto SQL (%s)", to, joinDialectos())
}

func joinDialectos() string {
	var ds []string
	for _, d := range sql.Dialectos {
		ds = append(ds, string(d))
	}
	return strings.Join(ds, ", ")
}

// extensionDestino es la extensión de los archivos que produce --to.
func extensionDestino(to string) string {
	switch modelo.Sintaxis(to) {
	case modelo.SintaxisDiagrams:
		return ".seq"
	case modelo.SintaxisMermaid:
		return ".mmd"
	case modelo.SintaxisPlantUML:
		return ".puml"
	}
	return ".sql"
}

// MotivoDestinoDuplicado: dos entradas darían el mismo archivo de salida.
const MotivoDestinoDuplicado = "CLI-DESTINO-DUPLICADO"

// ejecutarConvert convierte una o varias entradas. Con una sola, --out es el
// archivo de salida; con varias (o si --out es una carpeta existente), es la
// carpeta y cada entrada produce «nombre» con la extensión del destino. Un
// fallo no impide convertir las demás salvo con --fail-fast, y se informa de
// cada una (RF-118, CA-ACL-072).
func ejecutarConvert(ctx context.Context, env Entorno, inv *Invocacion) int {
	o := inv.Opciones
	inicio := env.ahora()
	to, out := o.Texto("to"), o.Texto("out")
	if err := validarDestinoConvert(to); err != nil {
		fallo(env, err)
		return CodigoParametros
	}
	carpeta := len(inv.Entradas) > 1
	if st, err := os.Stat(out); err == nil && st.IsDir() {
		carpeta = true
	}
	rs := make([]ResultadoJSON, 0, len(inv.Entradas))
	usados := map[string]bool{}
	detenido := false
	for _, entrada := range inv.Entradas {
		destino := out
		if carpeta {
			nombre := strings.TrimSuffix(filepath.Base(entrada), filepath.Ext(filepath.Base(entrada))) + extensionDestino(to)
			destino = filepath.Join(out, nombre)
		}
		r := ResultadoJSON{Entrada: filepath.Base(entrada), Formato: to, Destino: filepath.Base(destino)}
		switch clave := strings.ToLower(destino); {
		case detenido:
			r.Estado, r.Motivo = EstadoOmitido, exporting.MotivoDetenido
		case usados[clave]:
			r.Estado, r.Motivo = string(exporting.Conflicto), MotivoDestinoDuplicado
		case ctx.Err() != nil:
			r.Estado, r.Motivo = "fallido", exporting.MotivoCancelado
		default:
			usados[clave] = true
			convertirUna(ctx, env, entrada, destino, to, o.Bool("aceptar-perdidas"), &r)
		}
		if o.Bool("fail-fast") && r.Estado != "completo" && r.Estado != EstadoOmitido {
			detenido = true
		}
		rs = append(rs, r)
	}
	codigo := codigoGlobal(rs)
	escribirInforme(env.Stdout, nuevoInforme(inicio, env.ahora(), rs, codigo), o.Bool("json"))
	return codigo
}

func convertirUna(ctx context.Context, env Entorno, entrada, destino, to string, aceptar bool, r *ResultadoJSON) {
	t0 := time.Now()
	texto, estado, motivo := convertir(ctx, env, entrada, destino, to, aceptar, r)
	r.Duracion = time.Since(t0).Milliseconds()
	if estado == "" && motivo == "" {
		if err := escribirReemplazando(destino, []byte(texto)); err != nil {
			estado, motivo = "fallido", "EXP-ESCRITURA"
		} else {
			estado = "completo"
		}
	}
	r.Estado, r.Motivo = estado, motivo
}

// convertir hace la conversión sin escribir. Devuelve el texto y, si no hay
// que escribir, el estado y el motivo.
func convertir(ctx context.Context, env Entorno, entrada, out, to string, aceptar bool, r *ResultadoJSON) (texto, estado, motivo string) {
	tipo, rechazo := tipoPorExtension(entrada)
	if rechazo == MotivoSoloEscritorio {
		return "", "fallido", rechazo
	}
	if _, err := rutaSegura(entrada); err != nil {
		return "", "fallido", motivoDeError(err)
	}
	raices, err := NuevasRaices([]string{entrada}, nil)
	if err != nil {
		return "", "fallido", motivoDeError(err)
	}
	defer func() { _ = raices.Cerrar() }()
	if mismoArchivo(entrada, out) {
		return "", "fallido", "CLI-DESTINO-ES-LA-ENTRADA"
	}
	datos, err := raices.Leer(entrada, MaxFuenteBytes)
	if err != nil {
		return "", "fallido", motivoDeError(err)
	}
	if rechazo != "" {
		return "", "fallido", rechazo
	}
	if modelo.Sintaxis(to).Valida() {
		origen, ok := sintaxisDe(entrada)
		if !ok {
			return "", "fallido", MotivoConversionNoAdmitida
		}
		inf, errConv := sequence.Convertir(string(datos), origen, modelo.Sintaxis(to))
		if errConv != nil {
			return "", "fallido", motivoDeError(errConv)
		}
		for _, a := range inf.Avisos {
			r.Perdidas = append(r.Perdidas, fmt.Sprintf("línea %d · %s · %s · %s", a.LineaOrigen, a.Construccion, a.Estado, a.Efecto))
		}
		confirmacion := ""
		if aceptar {
			confirmacion = inf.Huella
		}
		if errConf := sequence.ComprobarConfirmacion(inf, confirmacion); errConf != nil {
			return "", estadoRequiereDecision, motivoDeError(errConf)
		}
		return inf.Texto, "", ""
	}
	// DBML a DDL (RF-117).
	if tipo != "dbml" {
		return "", "fallido", MotivoConversionNoAdmitida
	}
	if env.Motores == nil {
		return "", "fallido", CodigoMotorNoConectado
	}
	d := sql.Dialecto(to)
	if _, ok := emisoresDDL[d]; !ok {
		return "", "fallido", ddl.CodigoDialectoNoAdmitido
	}
	m, _, err := env.Motores.DBML(ctx, string(datos))
	if err != nil {
		return "", "fallido", motivoDeError(err)
	}
	if m == nil {
		return "", "fallido", "DBML-SINTAXIS"
	}
	esquema, avisos := ddl.DesdeModelo(m)
	nombre := strings.TrimSuffix(filepath.Base(entrada), filepath.Ext(entrada))
	txt, mas, err := ddl.Exportar(esquema, d, ddl.Cabecera{Documento: nombre, Version: "1"}, emisoresDDL)
	if err != nil {
		return "", "fallido", motivoDeError(err)
	}
	for _, a := range append(avisos, mas...) {
		r.Avisos = append(r.Avisos, a.Codigo)
	}
	return txt, "", ""
}

const estadoRequiereDecision = "requiere-decision"

func mismoArchivo(a, b string) bool {
	ra, errA := rutaReal(a)
	if errA != nil {
		return false
	}
	if rb, err := rutaReal(b); err == nil {
		return iguales(ra, rb)
	}
	return false
}

// escribirReemplazando escribe en un temporal del mismo directorio y lo
// renombra: un fallo conserva el destino anterior.
func escribirReemplazando(ruta string, datos []byte) error {
	dir := filepath.Dir(ruta)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(ruta)+".*.tmp")
	if err != nil {
		return err
	}
	nombre := tmp.Name()
	_, errW := tmp.Write(datos)
	errC := tmp.Close()
	if err := errors.Join(errW, errC); err != nil {
		_ = os.Remove(nombre)
		return err
	}
	if err := os.Rename(nombre, ruta); err != nil {
		_ = os.Remove(nombre)
		return err
	}
	return nil
}
