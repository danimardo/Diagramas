package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// 007 T017 y T021: rutas del motor PlantUML solo en el almacén local del
// equipo; Configurar valida en Go y solo acepta un java.exe.

func archivo(t *testing.T, dir, nombre string) string {
	t.Helper()
	ruta := filepath.Join(dir, nombre)
	if err := os.WriteFile(ruta, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestMotorPlantUMLEstadoYConfigurar(t *testing.T) {
	e := nuevo002(t)
	m := e.c.MotorPlantUML
	est, err := m.Estado()
	if err != nil || est.Estado != "no-configurado" {
		t.Fatalf("inicial %+v %v", est, err)
	}
	dir := t.TempDir()
	jar := archivo(t, dir, "plantuml-1.2026.10.jar")
	casos := []ConfigurarMotorDTO{
		{JavaRuta: archivo(t, dir, "otro.exe"), MotorRuta: jar},
		{JavaRuta: filepath.Join(dir, "falta", "java.exe"), MotorRuta: jar},
		{JavaRuta: "java.exe", MotorRuta: jar},
		{JavaRuta: dir, MotorRuta: jar},
	}
	javaFalso := filepath.Join(t.TempDir(), "java.exe")
	if err = os.WriteFile(javaFalso, []byte("no es un ejecutable"), 0o600); err != nil {
		t.Fatal(err)
	}
	casos = append(casos,
		ConfigurarMotorDTO{JavaRuta: javaFalso, MotorRuta: archivo(t, dir, "motor.zip")},
		ConfigurarMotorDTO{JavaRuta: javaFalso, MotorRuta: jar}, // no responde a -version
	)
	for _, c := range casos {
		if _, err = m.Configurar(c); !validation.Es(err, CodigoRutaNoValida) {
			t.Errorf("%+v: %v", c, err)
		}
	}
	if est, _ = m.Estado(); est.Estado != "no-configurado" {
		t.Fatalf("un rechazo cambió el estado: %+v", est)
	}
}

// Con un java.exe real (si existe en el equipo) la configuración queda
// disponible, se guarda fuera del proyecto y un motor borrado pasa a no
// disponible con su motivo.
func TestMotorPlantUMLConJavaReal(t *testing.T) {
	java := os.Getenv("DIAGRAMAS_JAVA")
	if java == "" {
		t.Skip("sin DIAGRAMAS_JAVA")
	}
	e := nuevo002(t)
	m := e.c.MotorPlantUML
	jar := archivo(t, t.TempDir(), "plantuml.jar")
	est, err := m.Configurar(ConfigurarMotorDTO{JavaRuta: java, MotorRuta: jar})
	if err != nil || est.Estado != "disponible" || est.JavaRuta != java {
		t.Fatalf("%+v %v", est, err)
	}
	if _, err = os.Stat(filepath.Join(e.datos, archivoMotorPlantUML)); err != nil {
		t.Fatalf("no se guardó en el almacén local: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(e.carpeta, "proyecto.json")); strings.Contains(string(b), "plantuml") {
		t.Fatal("la selección viajó con el proyecto")
	}
	if err = os.Remove(jar); err != nil {
		t.Fatal(err)
	}
	if est, _ = e.c.MotorPlantUML.Estado(); est.Estado != "no-disponible" || est.Motivo != "motor-ausente" {
		t.Fatalf("%+v", est)
	}
}
