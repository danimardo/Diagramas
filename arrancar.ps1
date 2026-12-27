<#
.SYNOPSIS
  Compila Diagramas si hace falta y la abre para probarla, sin instalar nada.
.DESCRIPTION
  La primera vez descarga las dependencias y tarda unos minutos. Después solo
  compila si ha cambiado el código.
.PARAMETER Recompilar
  Compila aunque no haya cambios.
.PARAMETER DatosDePrueba
  Usa ajustes, recientes e historial aparte, en .local\datos-prueba, sin tocar los tuyos.
.PARAMETER SoloCompilar
  Prepara el ejecutable sin abrirlo.
.EXAMPLE
  .\arrancar.ps1
.EXAMPLE
  .\arrancar.ps1 -DatosDePrueba
#>
[CmdletBinding()]
param([switch]$Recompilar, [switch]$DatosDePrueba, [switch]$SoloCompilar)

$ErrorActionPreference = 'Stop'
$raiz = $PSScriptRoot
$salida = Join-Path $raiz 'bin\prueba'
$exe = Join-Path $salida 'Diagramas.exe'

function Invoke-Paso([string]$Titulo, [scriptblock]$Orden) {
  Write-Host "· $Titulo" -ForegroundColor Cyan
  & $Orden
  if ($LASTEXITCODE -ne 0) { throw "Ha fallado: $Titulo (código $LASTEXITCODE)." }
}

function Add-AlPath([string]$Carpeta) {
  if (Test-Path -LiteralPath $Carpeta) { $env:PATH = "$Carpeta;$env:PATH" }
}

function Test-Desfasado {
  if ($Recompilar -or -not (Test-Path -LiteralPath $exe)) { return $true }
  $fecha = (Get-Item -LiteralPath $exe).LastWriteTimeUtc
  # Incluye los archivos nuevos que aún no están en Git.
  $fuentes = git ls-files --cached --others --exclude-standard -- '*.go' go.mod go.sum build frontend internal motores services
  foreach ($f in $fuentes) {
    $info = [IO.FileInfo]::new((Join-Path $raiz $f))
    if ($info.Exists -and $info.LastWriteTimeUtc -gt $fecha) { return $true }
  }
  return $false
}

function Install-Dependencias([string]$Carpeta) {
  # npm escribe este archivo al terminar: si falta o es más viejo, hay que instalar.
  $hecho = Get-Item -LiteralPath (Join-Path $Carpeta 'node_modules\.package-lock.json') -Force -ErrorAction SilentlyContinue
  $bloqueo = Get-Item -LiteralPath (Join-Path $Carpeta 'package-lock.json')
  if ($hecho -and $hecho.LastWriteTimeUtc -ge $bloqueo.LastWriteTimeUtc) { return }
  Invoke-Paso "Instalando dependencias de $Carpeta" { npm.cmd ci --no-audit --no-fund --prefix $Carpeta }
}

# Diagramas solo admite una ventana: con otra abierta, se vería esa y no la nueva.
$abierta = Get-Process -Name 'Diagramas' -ErrorAction SilentlyContinue
if ($abierta -and -not $SoloCompilar) {
  Write-Warning 'Diagramas ya está abierto. Guarda tu trabajo, ciérralo y vuelve a ejecutar este script.'
  $abierta | ForEach-Object { Write-Host "  $($_.Path)" }
  exit 1
}

$entorno = @{ PATH = $env:PATH; GOTOOLCHAIN = $env:GOTOOLCHAIN; APPDATA = $env:APPDATA; LOCALAPPDATA = $env:LOCALAPPDATA }
Push-Location -LiteralPath $raiz
try {
  Add-AlPath (Join-Path $env:USERPROFILE 'go\bin')
  Add-AlPath (Join-Path $env:LOCALAPPDATA 'Programs\go1.27.5\go\bin')
  Add-AlPath (Join-Path $raiz '.local\herramientas\wails-3.1.0')
  $env:GOTOOLCHAIN = 'local'
  foreach ($h in 'git', 'go', 'node', 'npm.cmd', 'wails3') {
    if (-not (Get-Command $h -ErrorAction SilentlyContinue)) { throw "Falta «$h». Instálalo o añádelo al PATH." }
  }

  if (Test-Desfasado) {
    New-Item -ItemType Directory -Force -Path $salida | Out-Null
    Install-Dependencias 'frontend'
    Invoke-Paso 'Preparando los motores de diagramas y las licencias' { wails3 task licencias }
    Invoke-Paso 'Construyendo la interfaz' { npm.cmd run build --prefix frontend }
    $syso = Join-Path $raiz 'wails_windows_amd64.syso'
    try {
      Invoke-Paso 'Preparando el icono' {
        wails3 generate syso -arch amd64 -icon build/windows/icon.ico -manifest build/windows/wails.exe.manifest -info build/windows/info.json -out wails_windows_amd64.syso
      }
      Invoke-Paso 'Compilando la aplicación' { go build -tags production -ldflags '-H windowsgui' -o $exe . }
    } finally {
      Remove-Item -LiteralPath $syso -ErrorAction SilentlyContinue
    }
  } else {
    Write-Host '· Sin cambios desde la última compilación' -ForegroundColor Cyan
  }

  # La aplicación dibuja con el Node que tiene al lado; sin él no hay diagramas.
  $node = Join-Path $salida 'node.exe'
  if (-not (Test-Path -LiteralPath $node)) { Copy-Item -LiteralPath (node -p 'process.execPath') -Destination $node }

  if ($SoloCompilar) { Write-Host "Listo: $exe" -ForegroundColor Green; return }

  if ($DatosDePrueba) {
    $datos = Join-Path $raiz '.local\datos-prueba'
    foreach ($v in 'APPDATA', 'LOCALAPPDATA') {
      $c = Join-Path $datos $v
      New-Item -ItemType Directory -Force -Path $c | Out-Null
      Set-Item -Path "Env:$v" -Value $c
    }
  }
  $p = Start-Process -FilePath $exe -WorkingDirectory $salida -PassThru
  if ($p.WaitForExit(3000)) { throw "Diagramas se ha cerrado al arrancar (código $($p.ExitCode))." }
  Write-Host "Diagramas está abierto (proceso $($p.Id))." -ForegroundColor Green
} finally {
  Pop-Location
  foreach ($v in $entorno.Keys) { Set-Item -Path "Env:$v" -Value $entorno[$v] }
}
