# Funciones comunes del guion de la prueba real del instalador (016 T019).
# Se carga con «. .\Comun.ps1». No instala nada por sí solo.

Set-StrictMode -Version Latest

# No pisa la raíz que el guion que lo carga ya recibió como parámetro.
if (-not (Test-Path -LiteralPath variable:script:RaizRepositorio)) { $script:RaizRepositorio = $null }
$script:EvidenciaActual = $null
$script:ProcesosPropios = New-Object System.Collections.Generic.List[int]

# ----------------------------------------------------------------- saneado

# Todo lo que se escribe (consola e informe) pasa por aquí: sin nombre de
# usuario, de equipo ni de dominio, y con las carpetas conocidas abreviadas.
function Get-Sustituciones {
    $pares = New-Object System.Collections.Generic.List[object]
    $agregar = {
        param($valor, $marca)
        if ($valor -and $valor.Length -ge 3) { $pares.Add(@($valor, $marca)) }
    }
    # De lo más largo a lo más corto, para que una ruta no se rompa por su nombre.
    & $agregar $env:LOCALAPPDATA '%LOCALAPPDATA%'
    & $agregar $env:APPDATA '%APPDATA%'
    & $agregar $env:TEMP '%TEMP%'
    & $agregar $env:USERPROFILE '%USERPROFILE%'
    & $agregar ([Environment]::GetFolderPath('Programs')) '%PROGRAMS%'
    & $agregar $env:USERDOMAIN '<dominio>'
    & $agregar $env:COMPUTERNAME '<equipo>'
    & $agregar $env:USERNAME '<usuario>'
    & $agregar ([Environment]::UserName) '<usuario>'
    & $agregar ([Environment]::MachineName) '<equipo>'
    if ($script:RaizRepositorio) { & $agregar $script:RaizRepositorio '<repo>' }
    return $pares | Sort-Object { $_[0].Length } -Descending
}

function Limpiar-Texto {
    param([AllowNull()][string]$Texto)
    if ($null -eq $Texto) { return '' }
    $salida = $Texto
    foreach ($p in (Get-Sustituciones)) {
        $salida = [regex]::Replace($salida, [regex]::Escape($p[0]), [string]$p[1], 'IgnoreCase')
        $corto = $p[0] -replace '\\', '/'
        if ($corto -ne $p[0]) { $salida = [regex]::Replace($salida, [regex]::Escape($corto), [string]$p[1], 'IgnoreCase') }
    }
    return $salida
}

function Escribir-Linea {
    param([string]$Texto, [string]$Color = 'Gray')
    Write-Host (Limpiar-Texto $Texto) -ForegroundColor $Color
}

# ----------------------------------------------------------------- registro

$script:Pasos = New-Object System.Collections.Generic.List[object]
$script:Notas = New-Object System.Collections.Generic.List[string]

function Registrar-Nota {
    param([string]$Texto)
    $script:Notas.Add((Limpiar-Texto $Texto))
    Escribir-Linea "   · $Texto" 'DarkGray'
}

# Ejecuta un bloque como un paso del informe. Un fallo (excepción o Afirmar
# falso) lo marca FALLO y no detiene el guion: la limpieza siempre se hace.
function Invoke-Paso {
    param([string]$Nombre, [string]$Criterio, [scriptblock]$Bloque)
    Escribir-Linea "== $Nombre" 'Cyan'
    $evidencia = New-Object System.Collections.Generic.List[string]
    $script:EvidenciaActual = $evidencia
    $inicio = Get-Date
    $estado = 'PASA'
    $motivo = ''
    try {
        & $Bloque
    } catch {
        $estado = 'FALLO'
        $motivo = $_.Exception.Message
        if ($_.InvocationInfo -and $_.InvocationInfo.ScriptLineNumber) { $motivo += " (línea $($_.InvocationInfo.ScriptLineNumber))" }
    }
    $seg = [int]((Get-Date) - $inicio).TotalSeconds
    $script:Pasos.Add([pscustomobject]@{
        Nombre = $Nombre; Criterio = $Criterio; Estado = $estado; Motivo = (Limpiar-Texto $motivo)
        Segundos = $seg; Evidencia = @($evidencia | ForEach-Object { Limpiar-Texto $_ })
    })
    $color = if ($estado -eq 'PASA') { 'Green' } else { 'Red' }
    Escribir-Linea "   -> $estado ($seg s) $motivo" $color
}

function Anotar-Evidencia {
    param([string]$Texto)
    if ($script:EvidenciaActual) { $script:EvidenciaActual.Add($Texto) }
    Escribir-Linea "   · $Texto" 'DarkGray'
}

function Afirmar {
    param([bool]$Condicion, [string]$Mensaje)
    if (-not $Condicion) { throw $Mensaje }
}

function Esperar-Hasta {
    param([scriptblock]$Condicion, [int]$Segundos, [int]$CadaMs = 500)
    $limite = (Get-Date).AddSeconds($Segundos)
    while ((Get-Date) -lt $limite) {
        if (& $Condicion) { return $true }
        Start-Sleep -Milliseconds $CadaMs
    }
    return [bool](& $Condicion)
}

# ----------------------------------------------------------------- huellas

function Get-Huella {
    param([string]$Ruta)
    if (-not (Test-Path -LiteralPath $Ruta -PathType Leaf)) { return '' }
    return (Get-FileHash -LiteralPath $Ruta -Algorithm SHA256).Hash.ToLowerInvariant()
}

# ----------------------------------------------------------------- entorno (PATH)

# Lee HKCU\Environment sin expandir variables y con el tipo de cada valor: es la
# «copia exacta» que se restaura al final.
function Get-EntornoUsuario {
    $k = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $false)
    $r = [ordered]@{}
    if ($k) {
        try {
            foreach ($n in $k.GetValueNames()) {
                $tipo = $k.GetValueKind($n).ToString()
                $valor = $k.GetValue($n, $null, [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
                if ($valor -is [string[]]) { $valor = ($valor -join "`0") }
                $r[$n] = [pscustomobject]@{ Tipo = $tipo; Valor = [string]$valor }
            }
        } finally { $k.Close() }
    }
    return $r
}

function Get-PathUsuario {
    $e = Get-EntornoUsuario
    if ($e.Contains('Path')) { return $e['Path'] }
    return [pscustomobject]@{ Tipo = 'Ausente'; Valor = '' }
}

# Avisa a Windows y a las aplicaciones abiertas de que cambió el entorno.
function Send-CambioDeEntorno {
    if (-not ('Diagramas.Prueba.Nativo' -as [type])) {
        Add-Type -Namespace 'Diagramas.Prueba' -Name 'Nativo' -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("user32.dll", SetLastError = true, CharSet = System.Runtime.InteropServices.CharSet.Unicode)]
public static extern System.IntPtr SendMessageTimeout(System.IntPtr hWnd, uint Msg, System.UIntPtr wParam, string lParam, uint fuFlags, uint uTimeout, out System.UIntPtr lpdwResult);
'@
    }
    $res = [UIntPtr]::Zero
    [void][Diagramas.Prueba.Nativo]::SendMessageTimeout([IntPtr]0xFFFF, 0x1A, [UIntPtr]::Zero, 'Environment', 2, 5000, [ref]$res)
}

# Devuelve el PATH a una copia exacta (valor y tipo). Solo toca «Path».
function Restore-PathUsuario {
    param($Copia)
    $actual = Get-PathUsuario
    if ($actual.Tipo -eq $Copia.Tipo -and $actual.Valor -ceq $Copia.Valor) { return $false }
    $k = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    try {
        if ($Copia.Tipo -eq 'Ausente') {
            if ($null -ne $k.GetValue('Path', $null)) { $k.DeleteValue('Path') }
        } else {
            $k.SetValue('Path', $Copia.Valor, ([Microsoft.Win32.RegistryValueKind]$Copia.Tipo))
        }
    } finally { $k.Close() }
    Send-CambioDeEntorno
    return $true
}

# ----------------------------------------------------------------- estado

function Get-Instantanea {
    param($Rutas)
    $claves = @(
        'HKCU:\Software\Diagramas',
        'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Diagramas',
        'HKLM:\Software\Diagramas',
        'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Diagramas'
    )
    $procs = @(Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -in @('Diagramas', 'diagramas-cli') } | ForEach-Object { $_.ProcessName })
    return [pscustomobject]@{
        Entorno  = Get-EntornoUsuario
        Claves   = @($claves | ForEach-Object { [pscustomobject]@{ Ruta = $_; Existe = (Test-Path -LiteralPath $_) } })
        Rutas    = @($Rutas | ForEach-Object { [pscustomobject]@{ Ruta = $_; Existe = (Test-Path -LiteralPath $_) } })
        Procesos = $procs
    }
}

# Diferencias entre dos instantáneas (lista vacía = idénticas).
function Compare-Instantaneas {
    param($Antes, $Despues)
    $d = New-Object System.Collections.Generic.List[string]
    $nombres = @($Antes.Entorno.Keys) + @($Despues.Entorno.Keys) | Sort-Object -Unique
    foreach ($n in $nombres) {
        $a = if ($Antes.Entorno.Contains($n)) { $Antes.Entorno[$n] } else { $null }
        $b = if ($Despues.Entorno.Contains($n)) { $Despues.Entorno[$n] } else { $null }
        if ($null -eq $a) { $d.Add("Entorno de usuario: aparece el valor «$n»") }
        elseif ($null -eq $b) { $d.Add("Entorno de usuario: desaparece el valor «$n»") }
        elseif ($a.Tipo -ne $b.Tipo -or $a.Valor -cne $b.Valor) { $d.Add("Entorno de usuario: cambia «$n» (tipo $($a.Tipo) -> $($b.Tipo))") }
    }
    for ($i = 0; $i -lt $Antes.Claves.Count; $i++) {
        if ($Antes.Claves[$i].Existe -ne $Despues.Claves[$i].Existe) { $d.Add("Clave del registro $($Antes.Claves[$i].Ruta): existía=$($Antes.Claves[$i].Existe), ahora=$($Despues.Claves[$i].Existe)") }
    }
    for ($i = 0; $i -lt $Antes.Rutas.Count; $i++) {
        if ($Antes.Rutas[$i].Existe -ne $Despues.Rutas[$i].Existe) { $d.Add("Ruta $($Antes.Rutas[$i].Ruta): existía=$($Antes.Rutas[$i].Existe), ahora=$($Despues.Rutas[$i].Existe)") }
    }
    $nuevos = @($Despues.Procesos | Where-Object { $Antes.Procesos -notcontains $_ })
    if ($nuevos.Count -gt 0) { $d.Add("Procesos que no estaban: $($nuevos -join ', ')") }
    return ,$d
}

# ----------------------------------------------------------------- procesos

function Start-Proceso {
    param([string]$Ruta, [string]$Argumentos = '', [string]$Salida = $null, [switch]$Oculto)
    $p = @{ FilePath = $Ruta; PassThru = $true }
    if ($Argumentos) { $p.ArgumentList = $Argumentos }
    if ($Salida) { $p.RedirectStandardOutput = $Salida }
    if ($Oculto) { $p.WindowStyle = 'Hidden' }
    $proc = Start-Process @p
    $script:ProcesosPropios.Add($proc.Id)
    return $proc
}

function Stop-ProcesoPropio {
    param([int]$Id)
    if ($Id -in $script:ProcesosPropios) {
        Stop-Process -Id $Id -Force -ErrorAction SilentlyContinue
    }
}

# Ejecuta un programa y devuelve código y salida (sin ventana).
function Invoke-Programa {
    param([string]$Ruta, [string]$Argumentos = '', [int]$Segundos = 120)
    $o = [IO.Path]::GetTempFileName(); $e = [IO.Path]::GetTempFileName()
    try {
        $p = Start-Process -FilePath $Ruta -ArgumentList $Argumentos -PassThru -WindowStyle Hidden -RedirectStandardOutput $o -RedirectStandardError $e
        $script:ProcesosPropios.Add($p.Id)
        if (-not $p.WaitForExit($Segundos * 1000)) { Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue; throw "$([IO.Path]::GetFileName($Ruta)) no terminó en $Segundos s" }
        return [pscustomobject]@{ Codigo = $p.ExitCode; Salida = (Get-Content -LiteralPath $o -Raw -ErrorAction SilentlyContinue); Errores = (Get-Content -LiteralPath $e -Raw -ErrorAction SilentlyContinue) }
    } finally {
        Remove-Item -LiteralPath $o, $e -Force -ErrorAction SilentlyContinue
    }
}

# ----------------------------------------------------------------- informe

function Write-Informe {
    param([string]$Ruta, $Contexto, $Diferencias, [string]$Resultado)
    $l = New-Object System.Collections.Generic.List[string]
    $l.Add('# Informe de la prueba real del instalador (016 T019)')
    $l.Add('')
    $l.Add("- Fecha: $((Get-Date).ToUniversalTime().ToString('yyyy-MM-dd HH:mm')) UTC")
    $l.Add("- Resultado global: **$Resultado**")
    foreach ($k in $Contexto.Keys) { $l.Add("- ${k}: $(Limpiar-Texto ([string]$Contexto[$k]))") }
    $l.Add('')
    $l.Add('## Pasos')
    $l.Add('')
    $l.Add('| # | Paso | Criterio | Resultado | Segundos |')
    $l.Add('|---|---|---|---|---|')
    $i = 0
    foreach ($p in $script:Pasos) {
        $i++
        $l.Add("| $i | $($p.Nombre) | $($p.Criterio) | $($p.Estado) | $($p.Segundos) |")
    }
    $l.Add('')
    foreach ($p in $script:Pasos) {
        $l.Add("### $($p.Nombre) · $($p.Estado)")
        if ($p.Motivo) { $l.Add(''); $l.Add("Motivo: $($p.Motivo)") }
        if ($p.Evidencia.Count -gt 0) { $l.Add(''); foreach ($e in $p.Evidencia) { $l.Add("- $e") } }
        $l.Add('')
    }
    $l.Add('## Estado final del equipo')
    $l.Add('')
    if ($Diferencias.Count -eq 0) { $l.Add('Idéntico al inicial: PATH del usuario (valor y tipo), claves del registro, carpetas, acceso directo y procesos.') }
    else { $l.Add('**HAY RESIDUOS** (diferencias con el estado inicial):'); $l.Add(''); foreach ($d in $Diferencias) { $l.Add("- $(Limpiar-Texto $d)") } }
    $l.Add('')
    if ($script:Notas.Count -gt 0) { $l.Add('## Notas y límites'); $l.Add(''); foreach ($n in $script:Notas) { $l.Add("- $n") }; $l.Add('') }
    $l.Add('## Pendiente de comprobación manual')
    $l.Add('')
    $l.Add('- Pantalla del desinstalador (casillas de datos, advertencia y exportación de borradores): el desinstalador silencioso conserva los datos, así que la selección se ve a mano. El borrado selectivo y la exportación se probaron con la misma orden que invoca el desinstalador.')
    $l.Add('- Instalación con la ventana del instalador (casilla del PATH desmarcada por defecto, Reintentar con la CLI en uso).')
    $l.Add('- Aviso de restauración visible una sola vez en la ventana, en los cuatro idiomas.')
    $l.Add('- Cuenta de usuario estándar: si la cuenta pertenece a Administradores, el guion lo anota arriba.')
    $dir = Split-Path -Parent $Ruta
    if (-not (Test-Path -LiteralPath $dir)) { New-Item -ItemType Directory -Path $dir -Force | Out-Null }
    [IO.File]::WriteAllText($Ruta, (($l -join "`r`n") + "`r`n"), (New-Object Text.UTF8Encoding($false)))
}
