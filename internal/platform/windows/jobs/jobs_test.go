//go:build windows

package jobs

import (
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

const variableAyudante = "DIAGRAMAS_JOBS_AYUDANTE"

// TestMain hace de proceso hijo cuando la variable lo pide: «memoria»
// reserva 256 MiB cuando se cierra la entrada estándar y «espera» bloquea
// leyéndola.
func TestMain(m *testing.M) {
	switch os.Getenv(variableAyudante) {
	case "memoria":
		// Sin esperar, con el equipo cargado terminaba antes de estar en el Job.
		_, _ = io.ReadAll(os.Stdin)
		b := make([]byte, 256<<20)
		for i := range b {
			b[i] = 1
		}
		os.Exit(0)
	case "espera":
		_, _ = io.ReadAll(os.Stdin)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func hijo(t *testing.T, modo string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^$")
	cmd.Env = append(os.Environ(), variableAyudante+"="+modo)
	return cmd
}

func TestLimiteDeMemoriaTerminaElProceso(t *testing.T) {
	j, err := Nuevo(64 << 20)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = j.Cerrar() }()
	cmd := hijo(t, "memoria")
	entrada, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err = j.Asignar(cmd.Process.Pid); err != nil {
		_ = cmd.Process.Kill()
		t.Fatal(err)
	}
	_ = entrada.Close()
	if err = cmd.Wait(); err == nil {
		t.Fatal("el hijo superó el límite de memoria y terminó bien")
	}
}

func TestTerminarYCerrarMatanElArbol(t *testing.T) {
	for _, cerrar := range []bool{false, true} {
		j, err := Nuevo(512 << 20)
		if err != nil {
			t.Fatal(err)
		}
		cmd := hijo(t, "espera")
		entrada, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err = cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if err = j.Asignar(cmd.Process.Pid); err != nil {
			_ = cmd.Process.Kill()
			t.Fatal(err)
		}
		if cerrar {
			err = j.Cerrar()
		} else {
			err = j.Terminar()
		}
		if err != nil {
			t.Fatal(err)
		}
		fin := make(chan error, 1)
		go func() { fin <- cmd.Wait() }()
		select {
		case <-fin:
			// El hijo seguía bloqueado leyendo la entrada, que aún no se ha
			// cerrado: si terminó, lo mató el Job Object. TerminateJobObject
			// fija el código 1; el cierre con KILL_ON_JOB_CLOSE, el 0.
			if !cerrar && cmd.ProcessState.ExitCode() != 1 {
				t.Fatalf("código de salida %d", cmd.ProcessState.ExitCode())
			}
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			t.Fatal("el hijo sigue vivo")
		}
		_ = entrada.Close()
		_ = j.Cerrar()
	}
}

func TestErrores(t *testing.T) {
	if _, err := Nuevo(0); err == nil {
		t.Fatal("límite cero aceptado")
	}
	j, err := Nuevo(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	if err = j.Asignar(0); err == nil {
		t.Fatal("pid 0 aceptado")
	}
	if err = j.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if err = j.Cerrar(); err != nil {
		t.Fatal("cerrar dos veces falla")
	}
}
