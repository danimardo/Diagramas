// Package dbmlcore adapta @dbml/core 13.1.1, ejecutado en el anfitrión JS de
// 003 (Node auxiliar, D-003-2), al análisis de SQL por sentencia y a la
// emisión de DDL de PostgreSQL, SQL Server y MySQL/MariaDB (011 T018, T020 y
// T030, D-011-3). Solo trabaja sobre texto: no abre bases de datos ni
// ejecuta sentencias (RF-068). La fusión de los resultados parciales y toda
// la validación de entradas y salidas se hacen en Go.
package dbmlcore

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"diagramas/internal/engines/js"
	"diagramas/internal/engines/js/paquetes"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/importar"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

const paqueteJS = "sql"

// Códigos estables.
const (
	// CodigoSentenciaNoValida: @dbml/core no acepta la sentencia; Linea es la
	// de su inicio.
	CodigoSentenciaNoValida = "SQL-SENTENCIA-NO-VALIDA"
	// CodigoSinValidar: se superó el tope de validaciones aisladas.
	CodigoSinValidar = "SQL-SENTENCIA-SIN-VALIDAR"
	// CodigoEmisionFallida: la biblioteca no pudo generar el DDL.
	CodigoEmisionFallida = "DDL-EMISION-FALLIDA"
)

// Motor ejecuta el paquete JS de SQL. El paquete pesa unos 15 MB: se lee y
// se registra la primera vez que se usa, no al arrancar.
type Motor struct {
	anf  *js.Anfitrion
	una  sync.Once
	errR error
}

// Nuevo crea el motor. Falla en el primer uso si el paquete no se generó
// (`wails3 task motores:js`).
func Nuevo(anf *js.Anfitrion) (*Motor, error) {
	if anf == nil {
		return nil, validation.Nuevo(CodigoEmisionFallida, map[string]string{"motivo": "sin-anfitrion"})
	}
	return &Motor{anf: anf}, nil
}

func (m *Motor) asegurar() error {
	m.una.Do(func() {
		codigo, err := paquetes.Leer(paqueteJS)
		if err != nil {
			m.errR = err
			return
		}
		m.errR = m.anf.Registrar(paqueteJS, codigo)
	})
	return m.errR
}

// Resultado de importar: DBML de las sentencias aceptadas y las incidencias
// de las demás.
type Resultado = importar.ResultadoSQL

// Interpretable indica si la sentencia se envía a @dbml/core.
func Interpretable(s sql.Sentencia) bool { return importar.Interpretable(s) }

type entradaImportar struct {
	Dialecto   string      `json:"dialecto"`
	Sentencias []sentencia `json:"sentencias"`
}

type sentencia struct {
	Texto string `json:"texto"`
	Linea int    `json:"linea"`
}

type salidaImportar struct {
	DBML    string `json:"dbml"`
	Errores []struct {
		Linea int `json:"linea"`
	} `json:"errores"`
	Omitidas []struct {
		Linea int `json:"linea"`
	} `json:"omitidas"`
	Dialecto bool `json:"dialecto"`
}

// Importar convierte las sentencias interpretables en DBML. Las que
// @dbml/core rechaza se devuelven con su línea y el resto sigue.
func (m *Motor) Importar(ctx context.Context, d sql.Dialecto, ss []sql.Sentencia) (Resultado, error) {
	var r Resultado
	ent := entradaImportar{Dialecto: string(d)}
	for _, s := range ss {
		if Interpretable(s) {
			ent.Sentencias = append(ent.Sentencias, sentencia{Texto: s.Texto, Linea: s.Linea})
		}
	}
	r.Enviadas = len(ent.Sentencias)
	if r.Enviadas == 0 {
		return r, nil
	}
	if err := m.asegurar(); err != nil {
		return r, err
	}
	datos, err := json.Marshal(ent)
	if err != nil {
		return r, err
	}
	salida, err := m.anf.Ejecutar(ctx, paqueteJS, "importarSql", datos)
	if err != nil {
		return r, err
	}
	var o salidaImportar
	if err := json.Unmarshal(salida, &o); err != nil || !o.Dialecto {
		return r, validation.Nuevo(sql.CodigoDialectoNoAdmitido, nil)
	}
	r.DBML = o.DBML
	for _, e := range o.Errores {
		r.Errores = append(r.Errores, sql.Incidencia{Codigo: CodigoSentenciaNoValida, Linea: e.Linea})
	}
	for _, e := range o.Omitidas {
		r.Avisos = append(r.Avisos, sql.Incidencia{Codigo: CodigoSinValidar, Linea: e.Linea})
	}
	return r, nil
}

// Emisor devuelve el emisor de DDL del dialecto: PostgreSQL, SQL Server,
// MySQL y MariaDB (como MySQL). SQLite tiene el suyo propio.
func (m *Motor) Emisor(d sql.Dialecto) ddl.Emisor { return emisor{m: m, d: d} }

type emisor struct {
	m *Motor
	d sql.Dialecto
}

// verbos admitidos en la salida de la biblioteca.
var verbosAdmitidos = map[string]bool{"CREATE": true, "ALTER": true, "COMMENT": true, "EXEC": true}

// Emitir implementa ddl.Emisor: valida la entrada, pide el DDL a @dbml/core
// y revisa que la salida solo contenga CREATE, ALTER, COMMENT y los EXEC de
// propiedades extendidas de SQL Server.
func (e emisor) Emitir(es ddl.Esquema, c ddl.Cabecera) (string, []ddl.Aviso, error) {
	if e.d == sql.SQLite {
		return "", nil, validation.Nuevo(ddl.CodigoDialectoNoAdmitido, map[string]string{"dialecto": "sqlite"})
	}
	c.Dialecto = e.d
	if err := ddl.ValidarEmision(e.d, es); err != nil {
		return "", nil, err
	}
	if err := e.m.asegurar(); err != nil {
		return "", nil, err
	}
	dbml, avisos := importar.EscribirDBML(es)
	datos, err := json.Marshal(map[string]string{"dialecto": string(e.d), "dbml": dbml})
	if err != nil {
		return "", nil, err
	}
	salida, err := e.m.anf.Ejecutar(context.Background(), paqueteJS, "exportarSql", datos)
	if err != nil {
		return "", nil, err
	}
	var o struct {
		SQL    string `json:"sql"`
		Valido bool   `json:"valido"`
	}
	if err = json.Unmarshal(salida, &o); err != nil || !o.Valido {
		return "", nil, validation.Nuevo(CodigoEmisionFallida, map[string]string{"dialecto": string(e.d)})
	}
	div, err := sql.Dividir(o.SQL, sql.Opciones{Dialecto: e.d})
	if err != nil || len(div.Errores) > 0 {
		return "", nil, validation.Nuevo(ddl.CodigoSalidaNoSegura, nil)
	}
	for _, s := range div.Sentencias {
		if !verbosAdmitidos[s.Verbo] {
			return "", nil, validation.Nuevo(ddl.CodigoSalidaNoSegura, nil)
		}
	}
	return c.Texto() + "\n" + strings.TrimRight(o.SQL, "\n") + "\n", avisos, nil
}
