<#
.SYNOPSIS
  Guion de la prueba real del instalador en Windows (016 T019). RESERVA HUMANA.
.DESCRIPTION
  Instala, actualiza, restaura, desinstala y reinstala Diagramas en ESTE equipo,
  por usuario y sin elevación, solo con datos de prueba, y lo deja como estaba.

  Sin -Confirmo EJECUTAR-PRUEBA-REAL no instala nada: comprueba el equipo e
  imprime el plan (equivale a -SoloPlan).

  Antes de empezar guarda una copia exacta del PATH del usuario y del estado
  (claves, carpetas, acceso directo, procesos). ABORTA, sin tocar nada, si ya hay
  una instalación de Diagramas o datos reales en %LOCALAPPDATA% o %APPDATA%.
  Al terminar, también si falla, quita lo que creó y restaura el PATH; si algo
  no vuelve a su estado, el informe lo marca como RESIDUO.

  El informe no lleva nombre de usuario ni de equipo.
.PARAMETER Confirmo
  Debe ser exactamente EJECUTAR-PRUEBA-REAL.
.PARAMETER SoloPlan
  Comprueba y muestra el plan; no compila ni instala.
.PARAMETER Instaladores
  Carpeta ya compilada con Construir-Instaladores.ps1 (se reutiliza).
.PARAMETER DocumentosLargos
  Documentos de la conversión larga (3 formatos cada uno). 800 son 1-2 minutos.
.PARAMETER Informe
  Ruta del informe Markdown. Por defecto, .local\informes\instalador-<fecha>.md.
.EXAMPLE
  .\Probar-Instalador.ps1 -SoloPlan
.EXAMPLE
  .\Probar-Instalador.ps1 -Confirmo EJECUTAR-PRUEBA-REAL
#>
[CmdletBinding()]
param(
    [string]$Confirmo = '',
    [switch]$SoloPlan,
    [string]$Instaladores,
    [int]$DocumentosLargos = 800,
    [string]$Informe,
    [string]$Makensis,
    [string]$Node,
    [string]$Go = 'go',
    [string]$RaizRepositorio = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path,
    [switch]$PermitirAdministrador
)
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
. (Join-Path $PSScriptRoot 'Comun.ps1')
$script:RaizRepositorio = $RaizRepositorio

$EJECUTAR = ($Confirmo -ceq 'EJECUTAR-PRUEBA-REAL') -and -not $SoloPlan

# ----------------------------------------------------------------- rutas del equipo
$Inst = Join-Path $env:LOCALAPPDATA 'Programs\Diagramas'
$Datos = Join-Path $env:APPDATA 'Diagramas'
$Registros = Join-Path $env:LOCALAPPDATA 'Diagramas'
$Atajo = Join-Path ([Environment]::GetFolderPath('Programs')) 'Diagramas.lnk'
$ClaveProducto = 'HKCU:\Software\Diagramas'
$ClaveDesinstalar = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Diagramas'
$RutasVigiladas = @($Inst, $Datos, $Registros, $Atajo)

# ----------------------------------------------------------------- comprobaciones previas
function Get-Problemas {
    $p = New-Object System.Collections.Generic.List[string]
    if ($PSVersionTable.PSEdition -eq 'Core' -and -not $IsWindows) { $p.Add('Solo Windows.') }
    $id = [Security.Principal.WindowsIdentity]::GetCurrent()
    if (([Security.Principal.WindowsPrincipal]$id).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator) -and -not $PermitirAdministrador) {
        $p.Add('El guion se ejecuta con elevación. La prueba real es de un usuario sin permisos de administrador: abra una consola normal.')
    }
    foreach ($c in @($ClaveProducto, $ClaveDesinstalar)) { if (Test-Path -LiteralPath $c) { $p.Add("Ya hay una instalación registrada de Diagramas ($c).") } }
    if (Test-Path -LiteralPath $Inst) { $p.Add("Ya existe la carpeta de instalación $Inst.") }
    if (Test-Path -LiteralPath $Atajo) { $p.Add('Ya existe el acceso directo de Diagramas en el menú Inicio.') }
    if (Test-Path -LiteralPath $Datos) { $p.Add("Hay datos de Diagramas en $Datos : pueden ser reales y el guion no los toca.") }
    if (Test-Path -LiteralPath $Registros) { $p.Add("Hay datos de Diagramas en $Registros : pueden ser reales y el guion no los toca.") }
    $vivos = @(Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -in @('Diagramas', 'diagramas-cli') })
    if ($vivos.Count -gt 0) { $p.Add('Diagramas o diagramas-cli se están ejecutando: ciérrelos.') }
    return , $p
}

function Write-Plan {
    Escribir-Linea 'PLAN (nada de esto se ejecuta sin -Confirmo EJECUTAR-PRUEBA-REAL):' 'Cyan'
    @(
        '0. Comprobar que no hay instalación ni datos reales; copiar el PATH del usuario y el estado.',
        '1. Compilar dos instaladores (versión actual y una superior de prueba) con el NSIS portable; no cambia la versión del producto.',
        '2. Instalación completa silenciosa, por usuario: ficheros, registro, acceso directo, PATH SIN cambios (casilla sin marcar).',
        '3. Actualización con una conversión larga de la CLI en curso: el instalador se cancela, el ejecutable no se sustituye y la conversión termina; después actualiza.',
        '4. Restauración del ejecutable anterior si la versión nueva no confirma su arranque; datos intactos; aviso pendiente.',
        '5. Desinstalación conservando los datos y reinstalación: borradores, puntos y proyectos intactos.',
        '6. Borrado selectivo de borradores con exportación previa (la orden del desinstalador) y sin exportación (se rechaza).',
        '7. Solo CLI con /PATH=1 en una ruta con espacios: política incluida, PATH con la entrada añadida una vez y mismo tipo; al desinstalar, PATH idéntico al original.',
        '8. Limpieza (también si algo falla): procesos propios, instalación, claves, datos de prueba y PATH exacto; informe sin nombre de usuario ni de equipo.'
    ) | ForEach-Object { Escribir-Linea "  $_" 'Gray' }
}

$problemas = Get-Problemas
if ($problemas.Count -gt 0) {
    Escribir-Linea 'NO SE PUEDE EMPEZAR. No se ha tocado nada:' 'Red'
    $problemas | ForEach-Object { Escribir-Linea "  - $_" 'Red' }
    exit 3
}
if (-not $EJECUTAR) {
    Escribir-Linea 'El equipo está limpio: no hay instalación ni datos de Diagramas.' 'Green'
    Write-Plan
    exit 0
}

# ----------------------------------------------------------------- copia del estado
$Trabajo = Join-Path $env:TEMP ('diagramas-prueba-instalador-' + [Guid]::NewGuid().ToString('N').Substring(0, 8))
New-Item -ItemType Directory -Path $Trabajo | Out-Null
$ConEspacios = Join-Path $Trabajo 'Programas de prueba\Diagramas'
$Antes = Get-Instantanea -Rutas $RutasVigiladas
$PathOriginal = Get-PathUsuario
# Copia de seguridad del PATH en disco, por si el proceso muriera a medias.
$CopiaPath = Join-Path $Trabajo 'path-original.json'
$PathOriginal | ConvertTo-Json | Set-Content -LiteralPath $CopiaPath -Encoding UTF8
$esAdminGrupo = ((whoami /groups 2>$null) -join ' ') -match 'S-1-5-32-544'
$Contexto = [ordered]@{
    'Sistema'       = (Get-CimInstance Win32_OperatingSystem -ErrorAction SilentlyContinue | ForEach-Object { "$($_.Caption) $($_.Version)" })
    'Cuenta'        = $(if ($esAdminGrupo) { 'pertenece a Administradores (sin elevar): NO es una cuenta estándar' } else { 'estándar' })
    'PATH original' = "$($PathOriginal.Tipo), $($PathOriginal.Valor.Length) caracteres"
}
if ($esAdminGrupo) { Registrar-Nota 'La cuenta pertenece al grupo Administradores (sin elevar): T019 pide una cuenta estándar; repetir con una cuenta estándar para cerrar ese punto.' }
$resultadoFinal = 'FALLO'

function Wait-Desinstalado {
    # El desinstalador silencioso se copia a una carpeta temporal y el original sale ya.
    param([string]$Carpeta, [int]$Segundos = 120)
    $ok = Esperar-Hasta { -not (Test-Path -LiteralPath $ClaveDesinstalar) -and -not (Test-Path -LiteralPath $Carpeta) } $Segundos
    Afirmar $ok 'El desinstalador no terminó de quitar la instalación a tiempo.'
}
function Invoke-Instalador {
    param([string]$Ruta, [string]$Argumentos)
    $p = Start-Process -FilePath $Ruta -ArgumentList $Argumentos -Wait -PassThru
    return $p.ExitCode
}
function Assert-PathIgual {
    param($Esperado, [string]$Cuando)
    $a = Get-PathUsuario
    Afirmar ($a.Tipo -eq $Esperado.Tipo -and $a.Valor -ceq $Esperado.Valor) "El PATH del usuario cambió ($Cuando): tipo $($Esperado.Tipo) -> $($a.Tipo), $($Esperado.Valor.Length) -> $($a.Valor.Length) caracteres."
}
function Get-Cuenta {
    return (Invoke-Programa $script:Herramienta "contar --datos `"$Datos`"").Salida | ConvertFrom-Json
}

try {
    # ------------------------------------------------------------- instaladores
    Invoke-Paso 'Compilar los dos instaladores' 'T019, CON-014 (la versión del producto no cambia)' {
        if (-not $Instaladores) { $script:DirInstaladores = Join-Path $Trabajo 'instaladores' } else { $script:DirInstaladores = $Instaladores }
        if (-not (Test-Path -LiteralPath (Join-Path $script:DirInstaladores 'compilacion.json'))) {
            $args2 = @{ Salida = $script:DirInstaladores; RaizRepositorio = $RaizRepositorio; Go = $Go }
            if ($Makensis) { $args2.Makensis = $Makensis }
            if ($Node) { $args2.Node = $Node }
            [void](& (Join-Path $PSScriptRoot 'Construir-Instaladores.ps1') @args2)
        }
        $script:Comp = Get-Content -LiteralPath (Join-Path $script:DirInstaladores 'compilacion.json') -Raw | ConvertFrom-Json
        Anotar-Evidencia "Versión actual $($script:Comp.Actual) · superior de prueba $($script:Comp.Superior)"
        Anotar-Evidencia "Diagramas.exe actual $($script:Comp.Hashes.actual.Diagramas.Substring(0, 12)) · superior $($script:Comp.Hashes.superior.Diagramas.Substring(0, 12))"
        Afirmar ($script:Comp.Hashes.actual.Diagramas -ne $script:Comp.Hashes.superior.Diagramas) 'Los dos Diagramas.exe son idénticos: la prueba de actualización no distinguiría nada.'
        $script:Actual = $script:Comp.Hashes.actual
        $script:Superior = $script:Comp.Hashes.superior
        $script:Herramienta = Join-Path $script:DirInstaladores 'herramienta.exe'
    }
    $listo = ($script:Pasos.Count -gt 0) -and ($script:Pasos[0].Estado -eq 'PASA')

    if ($listo) {
        # --------------------------------------------------------- 2. instalación completa
        Invoke-Paso 'Instalación completa, por usuario y sin elevación' 'RF-079, RF-131, RF-132 (casilla sin marcar), CA-084' {
            $codigo = Invoke-Instalador $script:Actual.Instalador '/S'
            Afirmar ($codigo -eq 0) "El instalador salió con código $codigo."
            foreach ($f in 'Diagramas.exe', 'diagramas-cli.exe', 'node.exe', 'LICENSE', 'NOTICE', 'CHANGELOG.md', 'diagramas-policy.json', 'diagramas-policy.json.sig', 'desinstalar.exe') {
                Afirmar (Test-Path -LiteralPath (Join-Path $Inst $f)) "Falta $f en la carpeta de instalación."
            }
            Afirmar ((Get-Huella (Join-Path $Inst 'Diagramas.exe')) -eq $script:Actual.Diagramas) 'Diagramas.exe instalado no es el compilado.'
            Afirmar ((Get-Huella (Join-Path $Inst 'diagramas-cli.exe')) -eq $script:Actual.Cli) 'diagramas-cli.exe instalado no es el compilado.'
            $d = Get-ItemProperty -LiteralPath $ClaveDesinstalar
            Afirmar ($d.DisplayVersion -eq $script:Comp.Actual) "DisplayVersion es $($d.DisplayVersion)."
            Afirmar ((Get-ItemProperty -LiteralPath $ClaveProducto).Carpeta -eq $Inst) 'La carpeta registrada no es la de instalación.'
            Afirmar (Test-Path -LiteralPath $Atajo) 'Falta el acceso directo del menú Inicio.'
            Afirmar (-not (Test-Path 'HKLM:\Software\Diagramas') -and -not (Test-Path 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Diagramas')) 'Se escribió en HKLM: no es una instalación por usuario.'
            Assert-PathIgual $PathOriginal 'tras instalar con la casilla sin marcar'
            $v = Invoke-Programa (Join-Path $Inst 'diagramas-cli.exe') 'version'
            Afirmar ($v.Codigo -eq 0 -and $v.Salida -match [regex]::Escape($script:Comp.Actual)) "diagramas-cli version: $($v.Salida)"
            $pc = Invoke-Programa (Join-Path $Inst 'diagramas-cli.exe') 'policy check'
            Afirmar ($pc.Codigo -eq 0 -and $pc.Salida -match '(?i)minima') "policy check no muestra la política incluida: $($pc.Salida)"
            Anotar-Evidencia "Instalación en %LOCALAPPDATA%\Programs\Diagramas · código 0 · PATH idéntico ($($PathOriginal.Tipo), $($PathOriginal.Valor.Length) caracteres) · sin claves en HKLM"
            Anotar-Evidencia "policy check: $((($pc.Salida -split "`n") | Where-Object { $_ -match 'minima|modo|origen' }) -join ' | ')"
        }

        # --------------------------------------------------------- 3. actualización con conversión larga
        Invoke-Paso 'Actualización con una conversión larga de la CLI en curso' 'RF-073, CA-073, M-18' {
            $entrada = Join-Path $Trabajo 'largo\entrada'
            New-Item -ItemType Directory -Path $entrada -Force | Out-Null
            1..$DocumentosLargos | ForEach-Object { Set-Content -LiteralPath (Join-Path $entrada "d$_.dbml") -Value "Table t$_ { id int`n nombre varchar`n}`nTable u$_ { id int }`nRef: t$_.id > u$_.id" -Encoding UTF8 }
            $salidaConv = Join-Path $Trabajo 'largo\salida'
            $informeConv = Join-Path $Trabajo 'largo\informe.json'
            $cli = Join-Path $Inst 'diagramas-cli.exe'
            $conv = Start-Proceso $cli "export `"$entrada`" --out `"$salidaConv`" --format svg,png,pdf --json" -Salida $informeConv -Oculto
            $marca = Esperar-Hasta { (Test-Path -LiteralPath (Join-Path $Datos 'en-uso')) -and (@(Get-ChildItem -LiteralPath (Join-Path $Datos 'en-uso') -ErrorAction SilentlyContinue).Count -gt 0) } 30
            Afirmar $marca 'La CLI no dejó su marca en %APPDATA%\Diagramas\en-uso.'
            $hashCli = Get-Huella $cli
            # El instalador superior, con la CLI en marcha, no debe sustituir nada.
            $codigo = Invoke-Instalador $script:Superior.Instalador '/S'
            $sigueViva = -not $conv.HasExited
            Afirmar $sigueViva 'La conversión terminó antes que el intento de actualizar: suba -DocumentosLargos y repita.'
            Afirmar ($codigo -ne 0) 'El instalador no se canceló con la CLI en marcha.'
            Afirmar ((Get-Huella $cli) -eq $hashCli -and $hashCli -eq $script:Actual.Cli) 'El ejecutable de la CLI se sustituyó mientras estaba en uso.'
            Afirmar ((Get-Huella (Join-Path $Inst 'Diagramas.exe')) -eq $script:Actual.Diagramas) 'Diagramas.exe se sustituyó con la CLI en uso.'
            Afirmar ((Get-ItemProperty -LiteralPath $ClaveDesinstalar).DisplayVersion -eq $script:Comp.Actual) 'La versión registrada cambió.'
            Anotar-Evidencia "Instalador superior con la conversión en curso: código $codigo (cancelado), ejecutable intacto $($hashCli.Substring(0, 12))"
            $termino = $conv.WaitForExit(900000)
            Afirmar $termino 'La conversión no terminó en 15 minutos.'
            Afirmar ($conv.ExitCode -eq 0) "La conversión terminó con código $($conv.ExitCode)."
            $inf = Get-Content -LiteralPath $informeConv -Raw | ConvertFrom-Json
            $completos = @($inf.resultados | Where-Object { $_.estado -eq 'completo' }).Count
            Afirmar ($completos -eq $DocumentosLargos * 3) "Solo $completos de $($DocumentosLargos * 3) salidas completas."
            Anotar-Evidencia "La conversión terminó sin pérdidas: $completos salidas completas, código 0"
            [void](Esperar-Hasta { @(Get-ChildItem -LiteralPath (Join-Path $Datos 'en-uso') -ErrorAction SilentlyContinue).Count -eq 0 } 15)
            $codigo2 = Invoke-Instalador $script:Superior.Instalador '/S'
            Afirmar ($codigo2 -eq 0) "Con la CLI parada, el instalador superior salió con código $codigo2."
            Afirmar ((Get-Huella (Join-Path $Inst 'diagramas-cli.exe')) -eq $script:Superior.Cli) 'La CLI no es la superior tras actualizar.'
            Afirmar ((Get-Huella (Join-Path $Inst 'Diagramas.exe')) -eq $script:Superior.Diagramas) 'Diagramas.exe no es el superior tras actualizar.'
            Afirmar ((Get-ItemProperty -LiteralPath $ClaveDesinstalar).DisplayVersion -eq $script:Comp.Superior) 'DisplayVersion no es la superior.'
            $v = Invoke-Programa (Join-Path $Inst 'diagramas-cli.exe') 'version'
            Afirmar ($v.Salida -match [regex]::Escape($script:Comp.Superior)) "version: $($v.Salida)"
            Assert-PathIgual $PathOriginal 'tras actualizar'
            Anotar-Evidencia "Actualización a $($script:Comp.Superior) tras terminar la conversión · código 0"
        }

        # --------------------------------------------------------- 4. restauración del anterior
        Invoke-Paso 'Restauración del ejecutable anterior si la versión nueva no confirma su arranque' 'CA-016-A, T026' {
            $proyecto = Join-Path $Trabajo 'Documentos\ventas'
            $r = Invoke-Programa $script:Herramienta "sembrar --datos `"$Datos`" --proyecto `"$proyecto`""
            Afirmar ($r.Codigo -eq 0) "No se pudieron sembrar los datos de prueba: $($r.Errores)"
            $c = Get-Cuenta
            Afirmar ($c.borradores -eq 2 -and $c.manuales -eq 1) 'Los datos sembrados no son los esperados.'
            $original = Get-Huella (Join-Path $proyecto 'modelo.dbml')
            # Estado de «actualización sin confirmar»: la anterior guardada y el plazo vencido.
            $dirAct = Join-Path $Datos 'actualizacion'
            $respaldo = Join-Path $dirAct 'anterior\Diagramas.exe.bak'
            New-Item -ItemType Directory -Path (Split-Path -Parent $respaldo) -Force | Out-Null
            Copy-Item -LiteralPath (Join-Path (Split-Path -Parent $script:Actual.Instalador) 'Diagramas.exe') -Destination $respaldo -Force
            $pend = [ordered]@{
                versionAnterior = $script:Comp.Actual
                versionNueva    = $script:Comp.Superior
                ejecutable      = (Join-Path $Inst 'Diagramas.exe')
                respaldo        = $respaldo
                huella          = $script:Actual.Diagramas
                inicio          = (Get-Date).ToUniversalTime().AddMinutes(-10).ToString('yyyy-MM-ddTHH:mm:ss.fffZ')
            }
            [IO.File]::WriteAllText((Join-Path $dirAct 'pendiente.json'), ($pend | ConvertTo-Json), (New-Object Text.UTF8Encoding($false)))
            $app = Start-Proceso (Join-Path $Inst 'Diagramas.exe')
            $volvio = Esperar-Hasta { (Get-Huella (Join-Path $Inst 'Diagramas.exe')) -eq $script:Actual.Diagramas } 90
            Stop-ProcesoPropio $app.Id
            Afirmar $volvio 'Diagramas.exe no volvió a la versión anterior en 90 s.'
            $fallidos = @(Get-ChildItem -LiteralPath $Inst -Filter 'Diagramas.exe.fallido-*' -ErrorAction SilentlyContinue)
            Afirmar ($fallidos.Count -eq 1 -and (Get-Huella $fallidos[0].FullName) -eq $script:Superior.Diagramas) 'No se conservó el ejecutable fallido con otro nombre.'
            Afirmar (-not (Test-Path -LiteralPath (Join-Path $dirAct 'pendiente.json'))) 'Sigue pendiente la actualización.'
            $c = Get-Cuenta
            Afirmar ($c.borradores -eq 2 -and $c.manuales -eq 1) 'Los datos cambiaron en la restauración.'
            Afirmar ((Get-Huella (Join-Path $proyecto 'modelo.dbml')) -eq $original) 'El proyecto original cambió.'
            Anotar-Evidencia "Restaurado Diagramas.exe $($script:Actual.Diagramas.Substring(0, 12)); el fallido se conserva; datos intactos (2 borradores, 1 punto manual)"
            $aviso = Join-Path $dirAct 'restauracion.json'
            if (Test-Path -LiteralPath $aviso) {
                Anotar-Evidencia 'El aviso de restauración quedó pendiente. Se arranca de nuevo la aplicación para comprobar que su ventana lo pide y lo consume (una sola vez).'
                $app2 = Start-Proceso (Join-Path $Inst 'Diagramas.exe')
                $consumido = Esperar-Hasta { -not (Test-Path -LiteralPath $aviso) } 60
                Stop-ProcesoPropio $app2.Id
                Afirmar $consumido 'La ventana no pidió el aviso de restauración en 60 s.'
                Anotar-Evidencia 'La ventana pidió el aviso y Go lo borró: no se repetirá'
            } else {
                Registrar-Nota 'El aviso de restauración ya lo había consumido la propia ventana que restauró (carrera normal); el texto visible se comprueba a mano.'
            }
        }

        # --------------------------------------------------------- 5. desinstalar conservando y reinstalar
        Invoke-Paso 'Desinstalación conservando los datos y reinstalación' 'RF-079, CA-079' {
            $proyecto = Join-Path $Trabajo 'Documentos\ventas'
            $original = Get-Huella (Join-Path $proyecto 'modelo.dbml')
            [void](Start-Process -FilePath (Join-Path $Inst 'desinstalar.exe') -ArgumentList '/S' -PassThru)
            Wait-Desinstalado $Inst
            Afirmar (-not (Test-Path -LiteralPath $Atajo)) 'Queda el acceso directo.'
            Afirmar (-not (Test-Path -LiteralPath $ClaveProducto)) 'Queda HKCU\Software\Diagramas.'
            Assert-PathIgual $PathOriginal 'tras desinstalar'
            $c = Get-Cuenta
            Afirmar ($c.borradores -eq 2 -and $c.manuales -eq 1) 'La desinstalación silenciosa no conservó los datos.'
            Afirmar ((Get-Huella (Join-Path $proyecto 'modelo.dbml')) -eq $original) 'La desinstalación tocó el proyecto original.'
            Anotar-Evidencia 'Desinstalada: sin carpeta, sin claves, sin acceso directo; datos y proyecto intactos'
            $codigo = Invoke-Instalador $script:Superior.Instalador '/S'
            Afirmar ($codigo -eq 0) "La reinstalación salió con código $codigo."
            $c2 = Get-Cuenta
            Afirmar ($c2.borradores -eq 2 -and $c2.manuales -eq 1) 'Tras reinstalar, los datos no se conservaron.'
            Afirmar ((Get-ItemProperty -LiteralPath $ClaveDesinstalar).DisplayVersion -eq $script:Comp.Superior) 'DisplayVersion tras reinstalar.'
            Anotar-Evidencia 'Reinstalada conservando los datos: 2 borradores y 1 punto manual intactos'
        }

        # --------------------------------------------------------- 6. borrado selectivo con exportación
        Invoke-Paso 'Borrado selectivo de borradores: exportar antes de borrar' 'RF-079, CA-079, T033' {
            $exe = Join-Path $Inst 'Diagramas.exe'
            $proyecto = Join-Path $Trabajo 'Documentos\ventas'
            $original = Get-Huella (Join-Path $proyecto 'modelo.dbml')
            # Sin decidir qué hacer con los borradores: se rechaza y no se borra nada.
            $r = Invoke-Programa $exe '--desinstalar --borrar=borradores --confirmar'
            Afirmar ($r.Codigo -eq 2) "Sin decisión sobre los borradores debía rechazarse (código 2), salió $($r.Codigo)."
            Afirmar ((Get-Cuenta).borradores -eq 2) 'Se borraron borradores sin exportar ni decidir.'
            # Sin confirmar: no borra nada.
            $r = Invoke-Programa $exe "--desinstalar --borrar=borradores --exportar-borradores=`"$(Join-Path $Trabajo 'x')`""
            Afirmar ($r.Codigo -eq 2 -and (Get-Cuenta).borradores -eq 2) 'Sin --confirmar debía rechazarse sin borrar.'
            # Con exportación y confirmación.
            $destino = Join-Path $Trabajo 'borradores-exportados'
            $r = Invoke-Programa $exe "--desinstalar --borrar=borradores --exportar-borradores=`"$destino`" --confirmar"
            Afirmar ($r.Codigo -eq 0) "Borrado con exportación: código $($r.Codigo) $($r.Errores)"
            $n = @(Get-ChildItem -LiteralPath $destino -File -ErrorAction SilentlyContinue).Count
            Afirmar ($n -eq 2) "Se exportaron $n borradores, quiero 2."
            $c = Get-Cuenta
            Afirmar ($c.borradores -eq 0 -and $c.manuales -eq 1) "Tras borrar: $($c.borradores) borradores y $($c.manuales) puntos manuales."
            Afirmar ((Get-Huella (Join-Path $proyecto 'modelo.dbml')) -eq $original) 'El borrado selectivo tocó el proyecto original.'
            Anotar-Evidencia 'Sin decisión → código 2; sin confirmar → código 2; con exportación → 2 borradores exportados y borrados, el punto manual y el proyecto original intactos'
        }

        # --------------------------------------------------------- 7. solo CLI con PATH
        Invoke-Paso 'Desinstalar y solo CLI con la casilla del PATH, en una ruta con espacios' 'RF-132, CA-132, CA-131' {
            [void](Start-Process -FilePath (Join-Path $Inst 'desinstalar.exe') -ArgumentList '/S' -PassThru)
            Wait-Desinstalado $Inst
            Assert-PathIgual $PathOriginal 'tras la desinstalación completa'
            $codigo = Invoke-Instalador $script:Superior.Instalador "/S /TIPO=SOLOCLI /PATH=1 /D=$ConEspacios"
            Afirmar ($codigo -eq 0) "El instalador de solo CLI salió con código $codigo."
            Afirmar (Test-Path -LiteralPath (Join-Path $ConEspacios 'diagramas-cli.exe')) 'Falta diagramas-cli.exe.'
            Afirmar (-not (Test-Path -LiteralPath (Join-Path $ConEspacios 'Diagramas.exe'))) 'Solo CLI no debe instalar el escritorio.'
            Afirmar (-not (Test-Path -LiteralPath $Atajo)) 'Solo CLI no debe crear el acceso directo del escritorio.'
            Afirmar (Test-Path -LiteralPath (Join-Path $ConEspacios 'diagramas-policy.json.sig')) 'Falta la política incluida.'
            $p = Get-PathUsuario
            $esperado = if ($PathOriginal.Valor -eq '') { $ConEspacios } elseif ($PathOriginal.Valor.EndsWith(';')) { $PathOriginal.Valor + $ConEspacios + ';' } else { $PathOriginal.Valor + ';' + $ConEspacios }
            Afirmar ($p.Tipo -eq $PathOriginal.Tipo -or $PathOriginal.Tipo -eq 'Ausente') "El tipo del PATH cambió de $($PathOriginal.Tipo) a $($p.Tipo)."
            Afirmar ($p.Valor -ceq $esperado) 'El PATH no es el original más la carpeta de la CLI, exactamente.'
            $veces = @($p.Valor -split ';' | Where-Object { $_ -ieq $ConEspacios }).Count
            Afirmar ($veces -eq 1) "La carpeta de la CLI aparece $veces veces en el PATH."
            Anotar-Evidencia "PATH ($($p.Tipo)): original + entrada añadida una vez, $($PathOriginal.Valor.Length) → $($p.Valor.Length) caracteres, contenido anterior íntegro"
            $pc = Invoke-Programa (Join-Path $ConEspacios 'diagramas-cli.exe') 'policy check'
            Afirmar ($pc.Codigo -eq 0 -and $pc.Salida -match '(?i)minima') "policy check sin red: $($pc.Salida)"
            Anotar-Evidencia 'Solo CLI: política incluida visible con policy check, sin red ni escritorio'
            [void](Start-Process -FilePath (Join-Path $ConEspacios 'desinstalar.exe') -ArgumentList '/S' -PassThru)
            Wait-Desinstalado $ConEspacios
            Assert-PathIgual $PathOriginal 'tras desinstalar el solo CLI'
            Anotar-Evidencia 'Al desinstalar, el PATH quedó idéntico al original (valor y tipo)'
        }
    } else {
        Registrar-Nota 'No se compilaron los instaladores: no se ejecutó ningún paso de instalación.'
    }
}
finally {
    # ------------------------------------------------------------- limpieza (siempre)
    Escribir-Linea '== Limpieza: dejar el equipo como estaba' 'Cyan'
    foreach ($id in @($script:ProcesosPropios)) { Stop-Process -Id $id -Force -ErrorAction SilentlyContinue }
    Start-Sleep -Milliseconds 500
    # Si quedó algo instalado por el guion, se desinstala con su propio desinstalador.
    foreach ($carpeta in @($Inst, $ConEspacios)) {
        $d = Join-Path $carpeta 'desinstalar.exe'
        if (Test-Path -LiteralPath $d) {
            try {
                [void](Start-Process -FilePath $d -ArgumentList '/S' -PassThru)
                [void](Esperar-Hasta { -not (Test-Path -LiteralPath $ClaveDesinstalar) -and -not (Test-Path -LiteralPath $carpeta) } 90)
            } catch { Registrar-Nota "El desinstalador de limpieza falló: $($_.Exception.Message)" }
        }
    }
    # Lo siguiente no existía al empezar (la comprobación previa lo exigía): se borra por nombre exacto.
    foreach ($r in @($Inst, $Datos, $Registros, $Atajo)) {
        if (Test-Path -LiteralPath $r) {
            try { Remove-Item -LiteralPath $r -Recurse -Force -ErrorAction Stop } catch { Registrar-Nota "No se pudo borrar $r : $($_.Exception.Message)" }
        }
    }
    foreach ($k in @($ClaveProducto, $ClaveDesinstalar)) {
        if (Test-Path -LiteralPath $k) {
            try { Remove-Item -LiteralPath $k -Recurse -Force -ErrorAction Stop } catch { Registrar-Nota "No se pudo borrar $k" }
        }
    }
    try {
        if (Restore-PathUsuario $PathOriginal) { Registrar-Nota 'El PATH del usuario no estaba como al empezar: se restauró la copia exacta.' }
    } catch {
        Registrar-Nota "No se pudo restaurar el PATH: $($_.Exception.Message). La copia está en path-original.json de la carpeta de trabajo."
    }
    $Despues = Get-Instantanea -Rutas $RutasVigiladas
    $diferencias = Compare-Instantaneas $Antes $Despues
    $fallos = @($script:Pasos | Where-Object { $_.Estado -ne 'PASA' }).Count
    if ($fallos -eq 0 -and $script:Pasos.Count -gt 0 -and $diferencias.Count -eq 0) { $resultadoFinal = 'PASA' }
    elseif ($diferencias.Count -gt 0) { $resultadoFinal = 'RESIDUOS' }
    else { $resultadoFinal = 'FALLO' }
    if (-not $Informe) { $Informe = Join-Path $RaizRepositorio ('.local\informes\instalador-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '.md') }
    Write-Informe -Ruta $Informe -Contexto $Contexto -Diferencias $diferencias -Resultado $resultadoFinal
    Escribir-Linea "Informe: $Informe" 'Cyan'
    if ($diferencias.Count -eq 0) {
        Remove-Item -LiteralPath $Trabajo -Recurse -Force -ErrorAction SilentlyContinue
    } else {
        Escribir-Linea "Quedan RESIDUOS. Se conserva la carpeta de trabajo con la copia del PATH: $Trabajo" 'Red'
        $diferencias | ForEach-Object { Escribir-Linea "  - $_" 'Red' }
    }
}
Escribir-Linea "RESULTADO: $resultadoFinal" $(if ($resultadoFinal -eq 'PASA') { 'Green' } else { 'Red' })
if ($resultadoFinal -eq 'PASA') { exit 0 } elseif ($resultadoFinal -eq 'RESIDUOS') { exit 4 } else { exit 1 }
