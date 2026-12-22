package services

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"diagramas/internal/recovery"
	"diagramas/internal/validation"
)

// CodigoRutaNoValida: ruta de Java o del motor PlantUML rechazada (007,
// contracts/servicios.md).
const CodigoRutaNoValida = "SEQ-RUTA-NO-VALIDA"

// archivoMotorPlantUML guarda la selección en los datos locales del equipo,
// nunca en el proyecto (RF-110).
const archivoMotorPlantUML = "motor-plantuml.json"

const tiempoVersionJava = 10 * time.Second

// ConfigurarMotorDTO son las rutas que la persona elige.
type ConfigurarMotorDTO struct {
	JavaRuta  string `json:"javaRuta"`
	MotorRuta string `json:"motorRuta"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConfigurarMotorDTO) UnmarshalJSON(d []byte) error {
	type alias ConfigurarMotorDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ConfigurarMotorDTO(a)
	return err
}

// MotorPlantUMLDTO es el estado del motor oficial opcional.
type MotorPlantUMLDTO struct {
	JavaRuta  string `json:"javaRuta,omitempty"`
	MotorRuta string `json:"motorRuta,omitempty"`
	Estado    string `json:"estado"` // no-configurado, disponible o no-disponible
	Motivo    string `json:"motivo,omitempty"`
}

// MotorPlantUMLService configura el motor PlantUML oficial opcional.
type MotorPlantUMLService struct{ n *Nucleo }

// NuevoMotorPlantUML crea el servicio.
func NuevoMotorPlantUML(d *Dependencias) *MotorPlantUMLService {
	return &MotorPlantUMLService{n: nucleo(d)}
}

func (s *MotorPlantUMLService) ruta() string {
	return filepath.Join(s.n.op.Datos, archivoMotorPlantUML)
}

func esArchivo(ruta string) bool {
	st, err := os.Stat(ruta)
	return err == nil && st.Mode().IsRegular()
}

// Estado lee la selección local y comprueba que los archivos siguen ahí.
func (s *MotorPlantUMLService) Estado() (MotorPlantUMLDTO, error) {
	b, err := os.ReadFile(s.ruta())
	if errors.Is(err, fs.ErrNotExist) {
		return MotorPlantUMLDTO{Estado: "no-configurado"}, nil
	}
	var dto MotorPlantUMLDTO
	if err != nil || json.Unmarshal(b, &dto) != nil || dto.JavaRuta == "" || dto.MotorRuta == "" {
		return MotorPlantUMLDTO{Estado: "no-disponible", Motivo: "configuracion-ilegible"}, nil //nolint:nilerr // una selección ilegible es un estado, no un fallo del servicio.
	}
	dto.Estado, dto.Motivo = "disponible", ""
	switch {
	case !esArchivo(dto.JavaRuta):
		dto.Estado, dto.Motivo = "no-disponible", "java-ausente"
	case !esArchivo(dto.MotorRuta):
		dto.Estado, dto.Motivo = "no-disponible", "motor-ausente"
	}
	return dto, nil
}

func rutaNoValida(campo, motivo string) error {
	return validation.Nuevo(CodigoRutaNoValida, map[string]string{"campo": campo, "motivo": motivo})
}

// Configurar valida en Go las rutas (absolutas, archivos, java.exe y .jar),
// ejecuta solo «java -version» con tiempo máximo y guarda la selección.
func (s *MotorPlantUMLService) Configurar(x ConfigurarMotorDTO) (MotorPlantUMLDTO, error) {
	java, motor := filepath.Clean(x.JavaRuta), filepath.Clean(x.MotorRuta)
	switch {
	case !filepath.IsAbs(java) || !strings.EqualFold(filepath.Base(java), "java.exe"):
		return MotorPlantUMLDTO{}, rutaNoValida("javaRuta", "no-es-java")
	case !esArchivo(java):
		return MotorPlantUMLDTO{}, rutaNoValida("javaRuta", "no-existe")
	case !filepath.IsAbs(motor) || !strings.EqualFold(filepath.Ext(motor), ".jar"):
		return MotorPlantUMLDTO{}, rutaNoValida("motorRuta", "no-es-jar")
	case !esArchivo(motor):
		return MotorPlantUMLDTO{}, rutaNoValida("motorRuta", "no-existe")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoVersionJava)
	defer cancelar()
	cmd := exec.CommandContext(ctx, java, "-version") //nolint:gosec // G204: ruta validada y elegida por la persona; argumentos fijos, sin shell.
	cmd.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot")}
	if err := cmd.Run(); err != nil {
		return MotorPlantUMLDTO{}, rutaNoValida("javaRuta", "no-responde")
	}
	dto := MotorPlantUMLDTO{JavaRuta: java, MotorRuta: motor}
	b, err := json.Marshal(dto)
	if err != nil {
		return MotorPlantUMLDTO{}, err
	}
	if err = recovery.EscribirSeguro(s.ruta(), b); err != nil {
		return MotorPlantUMLDTO{}, err
	}
	return s.Estado()
}
