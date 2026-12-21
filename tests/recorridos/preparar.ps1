# Reúne los archivos de docs/recorridos-manuales.md en una carpeta nueva.
# No instala nada, no abre la aplicación y no toca ningún proyecto existente.
param([string]$Destino = (Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'Diagramas-recorridos'))
$ErrorActionPreference = 'Stop'
if (Test-Path -LiteralPath $Destino) { throw "La carpeta ya existe: $Destino. Indica otra con -Destino o retírala tú antes." }
$corpus = Join-Path $PSScriptRoot '..\corpus'
New-Item -ItemType Directory -Path $Destino | Out-Null

# Cincuenta tablas y sus relaciones (CA-105, recorridos con lector de pantalla).
$texto = [System.Text.StringBuilder]::new()
foreach ($i in 1..50) {
  $n = $i.ToString('00')
  [void]$texto.AppendLine("Table tabla_$n {`n  id integer [pk]`n  nombre varchar(80) [not null]`n  anterior_id integer`n}`n")
}
foreach ($i in 2..50) { [void]$texto.AppendLine("Ref: tabla_$($i.ToString('00')).anterior_id > tabla_$(($i - 1).ToString('00')).id") }
[System.IO.File]::WriteAllText((Join-Path $Destino 'cincuenta-tablas.dbml'), $texto.ToString())

$archivos = @{
  'bpmn'       = 'colaboracion.bpmn', 'rama-sin-destino.bpmn', 'ejecutable.bpmn'
  'secuencias' = 'pedido.puml', 'hostil-getenv.puml', 'hostil-imagen.puml', 'hostil-import.puml', 'hostil-include.puml',
                 'hostil-includesub.puml', 'hostil-includeurl.puml', 'hostil-load-json.puml', 'hostil-otras.puml', 'hostil-theme.puml'
}
foreach ($carpeta in $archivos.Keys) {
  foreach ($nombre in $archivos[$carpeta]) { Copy-Item -LiteralPath (Join-Path $corpus "$carpeta\$nombre") -Destination $Destino }
}
# CA-112: tipos de PlantUML que la aplicación no admite.
[System.IO.File]::WriteAllText((Join-Path $Destino 'clases.puml'), "@startuml`nclass Pedido {`n  +total()`n}`nPedido --> Cliente`n@enduml`n")
[System.IO.File]::WriteAllText((Join-Path $Destino 'actividad.puml'), "@startuml`nstart`n:Preparar pedido;`nstop`n@enduml`n")
# CA-111: cebo. Si algo lo lee, Process Monitor lo muestra.
[System.IO.File]::WriteAllText((Join-Path $Destino 'cebo.txt'), "CEBO: este archivo no debe leerse.`n")
[System.IO.File]::WriteAllText((Join-Path $Destino 'incluye-cebo.puml'), "@startuml`n!include $((Join-Path $Destino 'cebo.txt') -replace '\\','/')`nA -> B : hola`n@enduml`n")
Get-ChildItem -LiteralPath $Destino | Select-Object Name, Length
"Listo: $Destino"
