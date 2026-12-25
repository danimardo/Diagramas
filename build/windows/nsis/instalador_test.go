// Package nsis comprueba el guion del instalador NSIS (016 T012 y T033). No
// ejecuta el instalador: la instalación real es 016 T019 (reserva humana).
package nsis

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func guion(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("project.nsi")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// RF-079 y RF-131: instalador por usuario, con componentes, sin borrados
// recursivos de la carpeta de instalación y con el desinstalador selectivo.
func TestGuionDelInstalador(t *testing.T) {
	g := guion(t)
	debe := map[string]string{
		"por usuario, sin elevación":       "RequestExecutionLevel user",
		"carpeta de usuario":               `InstallDir "$LOCALAPPDATA\Programs\${PRODUCTO}"`,
		"tipo completa":                    "InstType \"$(TIPO_COMPLETA)\"",
		"tipo solo CLI":                    "InstType \"$(TIPO_SOLO_CLI)\"",
		"componente escritorio":            "Section \"$(SEC_ESCRITORIO)\" SecEscritorio",
		"componente CLI":                   "Section \"$(SEC_CLI)\" SecCLI",
		"política firmada incluida":        `File "${POLITICA}\diagramas-policy.json.sig"`,
		"Node incluido":                    `File "${ORIGEN}\node.exe"`,
		"detecta procesos en uso":          `"$APPDATA\Diagramas\en-uso\*.*"`,
		"desinstalación selectiva":         `--desinstalar --borrar=$OpcionesDatos $ArgExportar --confirmar`,
		"exportación previa de borradores": `--exportar-borradores="$2"`,
		"renuncia explícita a exportar":    `--sin-exportar-borradores`,
		"confirmación del borrado":         "MSG_CONFIRMAR",
		"detiene la desinstalación":        "MSG_FALLO_DATOS",
		"casilla del PATH sin marcar":      `Section /o "$(SEC_PATH)" SecPath`,
		"alta del PATH con la CLI":         `--instalador-path anadir --carpeta "$INSTDIR"`,
		"baja del PATH con la CLI":         `--instalador-path quitar`,
		"PATH silencioso solo explícito":   `"/PATH="`,
		"solo CLI silencioso":              `"/TIPO="`,
		"borra el ejecutable fallido":      `Delete "$INSTDIR\Diagramas.exe.fallido-*"`,
		"en uso sin diálogo en silencio":   `/SD IDCANCEL IDRETRY`,
	}
	for nombre, trozo := range debe {
		if !strings.Contains(g, trozo) {
			t.Errorf("falta %s: %q", nombre, trozo)
		}
	}
	for nombre, trozo := range map[string]string{
		"borrado recursivo":               "RMDir /r",
		"instalación de máquina":          "HKLM",
		"carpeta de Archivos de programa": "$PROGRAMFILES",
		"cambio del PATH":                 "EnVar",
		"PATH escrito desde NSIS":         "Environment",
		"PATH en cadenas de NSIS":         "ReadRegStr HKCU",
		"descarga en el instalador":       "inetc::",
	} {
		if strings.Contains(g, trozo) {
			t.Errorf("no debe haber %s: %q", nombre, trozo)
		}
	}
	// El borrado de datos precede al de los archivos (hace falta Diagramas.exe).
	if strings.Index(g, `Section "un.Datos locales"`) > strings.Index(g, `Section "un.Archivos"`) {
		t.Error("los datos deben borrarse antes que los archivos")
	}
	// La baja del PATH se hace antes de borrar diagramas-cli.exe.
	if strings.Index(g, `Section "un.Entorno"`) > strings.Index(g, `Section "un.Archivos"`) || !strings.Contains(g, `Section "un.Entorno"`) {
		t.Error("el PATH debe retirarse antes de borrar los archivos")
	}
	// Cada texto está en los cuatro idiomas de la interfaz.
	re := regexp.MustCompile(`(?m)^LangString (\w+) \$\{LANG_(\w+)\}`)
	idiomas := map[string]map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(g, -1) {
		if idiomas[m[1]] == nil {
			idiomas[m[1]] = map[string]bool{}
		}
		idiomas[m[1]][m[2]] = true
	}
	if len(idiomas) < 20 {
		t.Fatalf("pocos textos: %d", len(idiomas))
	}
	for texto, ls := range idiomas {
		if len(ls) != 4 {
			t.Errorf("%s no está en es, en, fr y pt: %v", texto, ls)
		}
	}
	// Las categorías del guion son las que entiende --desinstalar.
	for _, c := range []string{"preferencias", "historial", "borradores", "puntos", "conexiones", "credenciales", "confianza", "caches", "registros"} {
		if !strings.Contains(g, `"`+c+`"`) {
			t.Errorf("la categoría %q no está en el desinstalador", c)
		}
	}
}

func makensis() string {
	if v := os.Getenv("DIAGRAMAS_NSIS"); v != "" {
		return v
	}
	cs, _ := filepath.Glob(filepath.Join("..", "..", "..", "..", "..", "herramientas", "nsis", "nsis-*", "makensis.exe"))
	if len(cs) > 0 {
		abs, _ := filepath.Abs(cs[len(cs)-1])
		return abs
	}
	return ""
}

// El guion compila sin avisos (-WX) con ejecutables de mentira. Solo compila:
// el instalador no se ejecuta aquí.
func TestElGuionCompilaSinAvisos(t *testing.T) {
	exe := makensis()
	if exe == "" {
		t.Skip("NO COMPROBADO: makensis no está disponible (defina DIAGRAMAS_NSIS o instale NSIS en .local/herramientas/nsis)")
	}
	origen := t.TempDir()
	for _, f := range []string{"node.exe", "Diagramas.exe", "diagramas-cli.exe"} {
		if err := os.WriteFile(filepath.Join(origen, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	politica := t.TempDir()
	for _, f := range []string{"diagramas-policy.json", "diagramas-policy.json.sig"} {
		if err := os.WriteFile(filepath.Join(politica, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	salida := filepath.Join(t.TempDir(), "instalador de prueba.exe")
	cmd := exec.CommandContext(context.Background(), exe, "-V2", "-WX", "-DVERSION=0.1.0", "-DORIGEN="+origen, "-DPOLITICA="+politica, "-DSALIDA="+salida, "project.nsi")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("makensis: %v\n%s", err, out)
	}
	if st, err := os.Stat(salida); err != nil || st.Size() < 10_000 {
		t.Fatalf("instalador no generado: %v", err)
	}
	// Sin versión no compila.
	cmd = exec.CommandContext(context.Background(), exe, "-V1", "-DORIGEN="+origen, "project.nsi")
	if err := cmd.Run(); err == nil {
		t.Fatal("sin -DVERSION debe fallar")
	}
}

// Imágenes propias del instalador (aprobadas el 24-12-2026), a las medidas que
// recomienda Modern UI 2: lateral de bienvenida y final, y cabecera.
func TestImagenesDelInstalador(t *testing.T) {
	g := guion(t)
	for _, linea := range []string{
		`!define MUI_WELCOMEFINISHPAGE_BITMAP "bienvenida.bmp"`,
		`!define MUI_HEADERIMAGE` + "\n",
		`!define MUI_HEADERIMAGE_RIGHT`,
		`!define MUI_HEADERIMAGE_BITMAP "cabecera.bmp"`,
	} {
		if !strings.Contains(strings.ReplaceAll(g, "\r\n", "\n"), linea) {
			t.Errorf("falta %q", linea)
		}
	}
	for archivo, medida := range map[string][2]uint32{"bienvenida.bmp": {164, 314}, "cabecera.bmp": {150, 57}} {
		b, err := os.ReadFile(archivo)
		if err != nil {
			t.Error(err)
			continue
		}
		if len(b) < 30 || string(b[:2]) != "BM" {
			t.Errorf("%s no es un BMP", archivo)
			continue
		}
		ancho, alto, bits := binary.LittleEndian.Uint32(b[18:]), binary.LittleEndian.Uint32(b[22:]), binary.LittleEndian.Uint16(b[28:])
		if ancho != medida[0] || alto != medida[1] || bits != 24 {
			t.Errorf("%s: %dx%d a %d bits; se espera %dx%d a 24", archivo, ancho, alto, bits, medida[0], medida[1])
		}
	}
}
