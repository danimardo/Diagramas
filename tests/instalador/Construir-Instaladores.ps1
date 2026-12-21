<#
.SYNOPSIS
  Compila los dos instaladores de la prueba real (016 T019) sin ejecutarlos.
.DESCRIPTION
  Genera en -Salida:
    actual\   binarios y diagramas-<versión>-instalador.exe de la versión del producto
    superior\ lo mismo con una versión de prueba mayor (solo cambia -X main.version
              y el número del instalador; NO cambia la versión del producto)
    herramienta.exe  siembra y cuenta datos sintéticos
  Usa claves de política EFÍMERAS (carpeta temporal, fuera de Git) que se borran
  con la salida: no son las de producción. No ejecuta nada de lo compilado.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Salida,
    [string]$RaizRepositorio = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path,
    [string]$Makensis,
    [string]$Node,
    [string]$Go = 'go'
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'Comun.ps1')
$script:RaizRepositorio = $RaizRepositorio
$env:GOTOOLCHAIN = 'local'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

function Find-Makensis {
    param([string]$Pedido, [string]$Raiz)
    $candidatos = @($Pedido, $env:DIAGRAMAS_NSIS)
    foreach ($base in @($Raiz, (Join-Path $Raiz '..\..'), (Join-Path $Raiz '..'))) {
        $candidatos += Get-ChildItem -Path (Join-Path $base '.local\herramientas\nsis\nsis-*\makensis.exe'), (Join-Path $base 'herramientas\nsis\nsis-*\makensis.exe') -ErrorAction SilentlyContinue | Sort-Object FullName -Descending | ForEach-Object { $_.FullName }
    }
    foreach ($c in $candidatos) { if ($c -and (Test-Path -LiteralPath $c)) { return (Resolve-Path -LiteralPath $c).Path } }
    throw 'No se encuentra makensis.exe (NSIS portable en .local\herramientas\nsis\nsis-*\). Use -Makensis o DIAGRAMAS_NSIS.'
}

function Invoke-Go {
    param([string[]]$Argumentos)
    Push-Location $RaizRepositorio
    try {
        $salida = & $Go @Argumentos 2>&1
        if ($LASTEXITCODE -ne 0) { throw "go $($Argumentos -join ' ') falló:`n$($salida -join "`n")" }
        return ($salida -join "`n")
    } finally { Pop-Location }
}

$nsis = Find-Makensis -Pedido $Makensis -Raiz $RaizRepositorio
if (-not $Node) { $Node = (Get-Command node -ErrorAction Stop).Source }
if (-not (Test-Path -LiteralPath (Join-Path $RaizRepositorio 'frontend\dist\index.html'))) {
    throw 'Falta frontend\dist (compile antes con «wails3 task frontend:dist»).'
}
if (-not (Test-Path -LiteralPath (Join-Path $RaizRepositorio 'internal\licenses\generados'))) { Registrar-Nota 'internal\licenses\generados no existe: ejecute «wails3 task licencias» antes de compilar.' }

# Una salida no puede estar dentro de un repositorio Git (las claves efímeras no lo admiten y los
# binarios no deben acabar confirmados).
New-Item -ItemType Directory -Path $Salida -Force | Out-Null
$Salida = (Resolve-Path -LiteralPath $Salida).Path

$actual = (Invoke-Go @('run', './build/version', 'print')).Trim()
if ($actual -notmatch '^(\d+)\.(\d+)\.(\d+)$') { throw "La versión del producto «$actual» no es x.y.z." }
$superior = '{0}.{1}.{2}' -f $Matches[1], $Matches[2], ([int]$Matches[3] + 1)
Escribir-Linea "Versión del producto: $actual · versión superior de prueba: $superior (la del producto no se cambia)" 'Cyan'

# Claves efímeras y política firmada de ensayo (RF-131: la CLI conoce la mínima desde la instalación).
$clavesDir = Join-Path $Salida 'claves-efimeras'
$gen = Invoke-Go @('run', './cmd/diagramas-claves', 'generar', '--carpeta', $clavesDir, '--id-politica', ('ensayo-' + [Guid]::NewGuid().ToString('N').Substring(0, 8)))
if ($gen -notmatch '(?s)identificador:\s+(\S+)\s+clave p\S*blica:\s+(\S+)') { throw 'No se pudo leer la clave pública de política.' }
$idPol = $Matches[1]
$pubPol = $Matches[2]
$polDir = Join-Path $Salida 'politica'
New-Item -ItemType Directory -Path $polDir -Force | Out-Null
[IO.File]::WriteAllText((Join-Path $polDir 'diagramas-policy.json'), '{"formato":1,"emitida":"2026-12-01T00:00:00Z","min_version":"0.0.1","avisos":[]}', (New-Object Text.UTF8Encoding($false)))
[void](Invoke-Go @('run', './cmd/diagramas-claves', 'firmar-politica', '--clave', (Join-Path $clavesDir 'politica.key'), '--politica', (Join-Path $polDir 'diagramas-policy.json')))
# Las privadas efímeras ya no hacen falta: se borran antes de seguir.
Remove-Item -LiteralPath $clavesDir -Recurse -Force

$resumen = [ordered]@{ Actual = $actual; Superior = $superior; Hashes = [ordered]@{} }
foreach ($v in @(@{ Nombre = 'actual'; Version = $actual; Inyectar = $false }, @{ Nombre = 'superior'; Version = $superior; Inyectar = $true })) {
    $dir = Join-Path $Salida $v.Nombre
    New-Item -ItemType Directory -Path $dir -Force | Out-Null
    Copy-Item -LiteralPath $Node -Destination (Join-Path $dir 'node.exe') -Force
    $ver = if ($v.Inyectar) { " -X main.version=$($v.Version)" } else { '' }
    $claves = " -X main.clavesPolitica=${idPol}:${pubPol}"
    Escribir-Linea "Compilando $($v.Nombre) ($($v.Version))…" 'Gray'
    [void](Invoke-Go @('build', '-tags', 'production', '-trimpath', '-ldflags', "-H windowsgui$ver$claves", '-o', (Join-Path $dir 'Diagramas.exe'), '.'))
    [void](Invoke-Go @('build', '-tags', 'production', '-trimpath', '-ldflags', "$($ver.Trim())$claves".Trim(), '-o', (Join-Path $dir 'diagramas-cli.exe'), './cmd/diagramas-cli'))
    $inst = Join-Path $dir ("diagramas-{0}-instalador.exe" -f $v.Version)
    $nsi = Join-Path $RaizRepositorio 'build\windows\nsis\project.nsi'
    $out = & $nsis -V2 -WX "-DVERSION=$($v.Version)" "-DORIGEN=$dir" "-DPOLITICA=$polDir" "-DSALIDA=$inst" $nsi 2>&1
    if ($LASTEXITCODE -ne 0) { throw "makensis falló para $($v.Nombre):`n$($out -join "`n")" }
    $resumen.Hashes[$v.Nombre] = [ordered]@{
        Instalador = $inst; Version = $v.Version
        Diagramas = (Get-Huella (Join-Path $dir 'Diagramas.exe')); Cli = (Get-Huella (Join-Path $dir 'diagramas-cli.exe')); Node = (Get-Huella (Join-Path $dir 'node.exe'))
    }
}
[void](Invoke-Go @('build', '-o', (Join-Path $Salida 'herramienta.exe'), './tests/instalador/herramienta'))
Copy-Item -LiteralPath (Join-Path $polDir 'diagramas-policy.json') -Destination (Join-Path $Salida 'actual\diagramas-policy.json') -Force
Copy-Item -LiteralPath (Join-Path $polDir 'diagramas-policy.json.sig') -Destination (Join-Path $Salida 'actual\diagramas-policy.json.sig') -Force
$resumen | ConvertTo-Json -Depth 6 | Set-Content -LiteralPath (Join-Path $Salida 'compilacion.json') -Encoding UTF8
Escribir-Linea "Instaladores compilados en $Salida (no se han ejecutado)." 'Green'
return [pscustomobject]$resumen
