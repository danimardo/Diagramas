package oficial

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/languages/sequence"
	"diagramas/internal/validation"
)

// TestMain hace de «java» falso cuando recibe -jar: el nombre del .jar
// elige el comportamiento, porque el entorno del hijo está vacío.
func TestMain(m *testing.M) {
	if i := slices.Index(os.Args, "-jar"); i >= 0 && i+1 < len(os.Args) {
		switch filepath.Base(os.Args[i+1]) {
		case "eco.jar":
			entrada, _ := io.ReadAll(os.Stdin)
			_, _ = os.Stdout.WriteString(strings.Join(os.Args[1:], "\n") + "\n--entorno--\n" + strings.Join(os.Environ(), "\n") + "\n--entrada--\n" + string(entrada))
		case "espera.jar":
			time.Sleep(time.Minute)
		case "memoria.jar":
			b := make([]byte, 1<<30)
			for i := range b {
				b[i] = 1
			}
		case "falla.jar":
			_, _ = os.Stderr.WriteString("error")
			os.Exit(3)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func falso(t *testing.T, jar string) Config {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Config{Java: exe, Motor: filepath.Join(t.TempDir(), jar)}
}

const fuente = "@startuml\nA -> B : hola\n@enduml\n"

func TestEjecutarSinShellConSandboxYEntornoVacio(t *testing.T) {
	salida, err := Ejecutar(t.Context(), falso(t, "eco.jar"), fuente)
	if err != nil {
		t.Fatal(err)
	}
	args, resto, _ := strings.Cut(string(salida), "\n--entorno--\n")
	entorno, entrada, _ := strings.Cut(resto, "\n--entrada--\n")
	for _, a := range []string{"-DPLANTUML_SECURITY_PROFILE=SANDBOX", "-Xmx512m", "-pipe", "-tsvg"} {
		if !slices.Contains(strings.Split(args, "\n"), a) {
			t.Fatalf("falta %s en %q", a, args)
		}
	}
	for v := range strings.SplitSeq(entorno, "\n") {
		clave, _, _ := strings.Cut(v, "=")
		if v != "" && !strings.EqualFold(clave, "SystemRoot") && !strings.EqualFold(clave, "TEMP") {
			t.Fatalf("variable de entorno inesperada: %q", clave)
		}
	}
	if entrada != fuente {
		t.Fatalf("entrada %q", entrada)
	}
}

// RF-111: una directiva hostil nunca llega al motor. El «java» configurado
// no existe: si se intentara ejecutar, el error sería otro.
func TestDirectivaHostilNoLlegaAlMotor(t *testing.T) {
	cfg := Config{Java: filepath.Join(t.TempDir(), "no-existe", "java.exe"), Motor: "x.jar"}
	for _, f := range []string{"@startuml\n!include C:/Windows/win.ini\nA -> B\n@enduml\n", "@startuml\nA -> B : %getenv(\"PATH\")\n@enduml\n", "@startuml\nclass X\n@enduml\n"} {
		_, err := Ejecutar(t.Context(), cfg, f)
		if !validation.Es(err, sequence.CodigoDirectivaRechazada) && !validation.Es(err, sequence.CodigoTipoNoAdmitido) {
			t.Fatalf("%q: %v", f, err)
		}
	}
}

func TestTiempoMemoriaYFallos(t *testing.T) {
	ctx, cancelar := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancelar()
	inicio := time.Now()
	if _, err := Ejecutar(ctx, falso(t, "espera.jar"), fuente); !validation.Es(err, CodigoTiempo) {
		t.Fatalf("tiempo: %v", err)
	}
	if time.Since(inicio) > 20*time.Second {
		t.Fatal("no se cortó a tiempo")
	}
	if _, err := Ejecutar(t.Context(), falso(t, "memoria.jar"), fuente); !validation.Es(err, CodigoFallo) {
		t.Fatalf("memoria: %v", err)
	}
	if _, err := Ejecutar(t.Context(), falso(t, "falla.jar"), fuente); !validation.Es(err, CodigoFallo) {
		t.Fatalf("fallo: %v", err)
	}
	if _, err := Ejecutar(t.Context(), Config{Java: filepath.Join(t.TempDir(), "java.exe"), Motor: "x.jar"}, fuente); !validation.Es(err, CodigoNoDisponible) {
		t.Fatalf("sin java: %v", err)
	}
	if _, err := Ejecutar(t.Context(), Config{}, fuente); !validation.Es(err, CodigoNoDisponible) {
		t.Fatalf("sin configurar: %v", err)
	}
}

// T021: prueba real contra PlantUML si la persona aporta el motor
// (DIAGRAMAS_PLANTUML_JAR y DIAGRAMAS_JAVA). Sin ellos se omite.
func TestMotorRealEnSandbox(t *testing.T) {
	jar, java := os.Getenv("DIAGRAMAS_PLANTUML_JAR"), os.Getenv("DIAGRAMAS_JAVA")
	if jar == "" || java == "" {
		t.Skip("sin DIAGRAMAS_PLANTUML_JAR y DIAGRAMAS_JAVA: el motor oficial es opcional")
	}
	svg, err := Ejecutar(t.Context(), Config{Java: java, Motor: jar}, fuente)
	if err != nil || !strings.Contains(string(svg), "<svg") {
		t.Fatalf("%v %q", err, svg)
	}
}
