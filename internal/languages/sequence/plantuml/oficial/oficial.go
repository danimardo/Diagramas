// Package oficial ejecuta el motor PlantUML oficial que aporta la persona
// (RF-110, R-005): proceso hijo sin shell, perfil SANDBOX, -Xmx512m, entorno
// vacío salvo SystemRoot y TEMP, entrada y salida estándar, 30 s y, en
// Windows, un Job Object con límite de memoria. Antes, el filtro del
// analizador Go rechaza toda directiva (RF-111): una fuente hostil nunca
// llega al motor.
package oficial

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"time"

	dg "diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/plantuml"
	"diagramas/internal/validation"
)

// Códigos del motor oficial.
const (
	CodigoNoDisponible = "SEQ-MOTOR-NO-DISPONIBLE"
	CodigoTiempo       = "SEQ-MOTOR-TIEMPO"
	CodigoFallo        = "SEQ-MOTOR-FALLO"
)

// Límites de R-005.
const (
	Tiempo       = 30 * time.Second
	MemoriaJava  = "-Xmx512m"
	LimiteJob    = 768 << 20 // memoria por proceso: el montón más la JVM
	MaxSalida    = 32 << 20
	PerfilSandbx = "-DPLANTUML_SECURITY_PROFILE=SANDBOX"
)

// Config son las rutas locales del equipo; no viajan con el proyecto.
type Config struct {
	Java  string
	Motor string
}

// Argumentos devuelve la línea de órdenes fija del motor.
func Argumentos(c Config) []string {
	return []string{MemoriaJava, PerfilSandbx, "-Djava.awt.headless=true", "-jar", c.Motor, "-pipe", "-tsvg", "-charset", "UTF-8"}
}

// Entorno devuelve el entorno del hijo: solo SystemRoot y TEMP.
func Entorno() []string {
	var out []string
	for _, k := range []string{"SystemRoot", "TEMP"} {
		if v, ok := os.LookupEnv(k); ok {
			out = append(out, k+"="+v)
		}
	}
	return out
}

// Filtrar aplica el analizador Go: devuelve el primer rechazo, si lo hay.
func Filtrar(fuente string) error {
	r := plantuml.Analizar(fuente)
	for _, d := range r.Diagnosticos {
		if d.Codigo == sequence.CodigoDirectivaRechazada || d.Codigo == sequence.CodigoTipoNoAdmitido {
			return validation.Nuevo(d.Codigo, d.Parametros)
		}
	}
	return nil
}

type salidaAcotada struct {
	bytes.Buffer
	excedida bool
}

func (s *salidaAcotada) Write(p []byte) (int, error) {
	if s.Len()+len(p) > MaxSalida {
		s.excedida = true
		return 0, errors.New("salida excesiva")
	}
	return s.Buffer.Write(p)
}

// Ejecutar devuelve el SVG del motor oficial.
func Ejecutar(ctx context.Context, c Config, fuente string) ([]byte, error) {
	if err := Filtrar(fuente); err != nil {
		return nil, err
	}
	if c.Java == "" || c.Motor == "" {
		return nil, validation.Nuevo(CodigoNoDisponible, map[string]string{"motivo": "no-configurado"})
	}
	if st, err := os.Stat(c.Java); err != nil || !st.Mode().IsRegular() {
		return nil, validation.Nuevo(CodigoNoDisponible, map[string]string{"motivo": "java-ausente"})
	}
	ctx, cancelar := context.WithTimeout(ctx, Tiempo)
	defer cancelar()
	cmd := exec.CommandContext(ctx, c.Java, Argumentos(c)...) //nolint:gosec // G204: ruta elegida por la persona y argumentos fijos, sin shell.
	cmd.Env = Entorno()
	cmd.Stdin = bytes.NewReader([]byte(fuente))
	var salida salidaAcotada
	var errores salidaAcotada
	cmd.Stdout, cmd.Stderr = &salida, &errores
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return nil, validation.Nuevo(CodigoNoDisponible, map[string]string{"motivo": "no-arranca"})
	}
	liberar, err := contener(ctx, cmd.Process.Pid)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, validation.Nuevo(CodigoFallo, map[string]string{"motivo": "contencion"})
	}
	defer liberar()
	err = cmd.Wait()
	switch {
	case ctx.Err() != nil:
		return nil, validation.Nuevo(CodigoTiempo, map[string]string{"maximoMs": strconv.FormatInt(Tiempo.Milliseconds(), 10)})
	case salida.excedida:
		return nil, validation.Nuevo(dg.CodigoTopeSuperado, map[string]string{"campo": "salida", "maximo": strconv.Itoa(MaxSalida)})
	case err != nil:
		codigo := -1
		if cmd.ProcessState != nil {
			codigo = cmd.ProcessState.ExitCode()
		}
		return nil, validation.Nuevo(CodigoFallo, map[string]string{"salida": strconv.Itoa(codigo)})
	}
	return salida.Bytes(), nil
}
