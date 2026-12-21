//go:build windows

package instalador

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func powershell(t *testing.T) string {
	t.Helper()
	for _, n := range []string{"pwsh", "powershell"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	t.Skip("no hay PowerShell")
	return ""
}

// Los guiones deben analizarse sin errores de sintaxis (no se ejecutan).
func TestGuionesSinErroresDeSintaxis(t *testing.T) {
	ps := powershell(t)
	cmd := `$m=0;foreach($f in 'Comun.ps1','Construir-Instaladores.ps1','Probar-Instalador.ps1'){$e=$null;[System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path $f).Path,[ref]$null,[ref]$e)|Out-Null;$m+=$e.Count;$e|%{Write-Output ($f+': '+$_.Message)}};exit $m`
	out, err := exec.CommandContext(context.Background(), ps, "-NoProfile", "-Command", cmd).CombinedOutput()
	if err != nil {
		t.Fatalf("errores de sintaxis:\n%s", out)
	}
}

func ejecutarPlan(t *testing.T, appdata, local string, extra ...string) (string, int) {
	t.Helper()
	ps := powershell(t)
	args := append([]string{"-NoProfile", "-File", "Probar-Instalador.ps1"}, extra...)
	cmd := exec.CommandContext(context.Background(), ps, args...)
	cmd.Env = append(os.Environ(), "APPDATA="+appdata, "LOCALAPPDATA="+local)
	out, err := cmd.CombinedOutput()
	code := 0
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

// Sin confirmación explícita no instala nada: solo comprueba y muestra el plan.
func TestSinConfirmacionSoloMuestraElPlan(t *testing.T) {
	d := t.TempDir()
	// La instalación real se busca bajo LOCALAPPDATA: aquí es una carpeta vacía.
	out, code := ejecutarPlan(t, filepath.Join(d, "a"), filepath.Join(d, "l"))
	if strings.Contains(out, "NO SE PUEDE EMPEZAR") {
		t.Skipf("este equipo ya tiene Diagramas instalado (clave o acceso directo): %s", out)
	}
	if code != 0 || !strings.Contains(out, "PLAN") || !strings.Contains(out, "EJECUTAR-PRUEBA-REAL") {
		t.Fatalf("código %d, salida:\n%s", code, out)
	}
}

// Con datos de Diagramas ya presentes aborta con 3 y no los toca.
func TestAbortaSiHayDatosReales(t *testing.T) {
	d := t.TempDir()
	app := filepath.Join(d, "a")
	if err := os.MkdirAll(filepath.Join(app, "Diagramas"), 0o755); err != nil {
		t.Fatal(err)
	}
	marca := filepath.Join(app, "Diagramas", "historial.db")
	if err := os.WriteFile(marca, []byte("real"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, code := ejecutarPlan(t, app, filepath.Join(d, "l"), "-Confirmo", "EJECUTAR-PRUEBA-REAL")
	if code != 3 || !strings.Contains(out, "NO SE PUEDE EMPEZAR") {
		t.Fatalf("debía abortar con 3, fue %d:\n%s", code, out)
	}
	if b, err := os.ReadFile(marca); err != nil || string(b) != "real" {
		t.Fatalf("los datos reales cambiaron: %v", err)
	}
}

// El saneado no deja el nombre de usuario ni el del equipo.
func TestInformeSinNombres(t *testing.T) {
	ps := powershell(t)
	cmd := `. .\Comun.ps1; $s = Limpiar-Texto ("C:\Users\" + $env:USERNAME + "\x en " + $env:COMPUTERNAME); Write-Output $s`
	out, err := exec.CommandContext(context.Background(), ps, "-NoProfile", "-Command", cmd).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, n := range []string{os.Getenv("USERNAME"), os.Getenv("COMPUTERNAME")} {
		if len(n) >= 3 && strings.Contains(strings.ToLower(string(out)), strings.ToLower(n)) {
			t.Fatalf("queda %q en: %s", n, out)
		}
	}
}

// Cargar Comun.ps1 no borra la raíz del repositorio que recibe el guion: sin
// ella no se encuentra el NSIS ni se compila nada (fallaba con «cadena vacía»).
func TestConstruirConservaLaRaizRecibida(t *testing.T) {
	ps := powershell(t)
	raiz := t.TempDir()
	cmd := exec.CommandContext(context.Background(), ps, "-NoProfile", "-File", "Construir-Instaladores.ps1",
		"-Salida", t.TempDir(), "-RaizRepositorio", raiz)
	var entorno []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "DIAGRAMAS_NSIS=") {
			entorno = append(entorno, e)
		}
	}
	cmd.Env = entorno
	out, _ := cmd.CombinedOutput()
	if !strings.Contains(string(out), "No se encuentra makensis.exe") {
		t.Fatalf("debía buscar el NSIS bajo la raíz recibida y no encontrarlo:\n%s", out)
	}
}
