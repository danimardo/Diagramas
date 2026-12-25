; Instalador de Diagramas (016 T012, RF-079, RF-131). NSIS 3.13, por usuario y sin elevación.
;
; Se compila con la tarea `instalador` de Taskfile.yml, que pasa:
;   -DVERSION=<x.y.z>  -DORIGEN=<carpeta con Diagramas.exe, diagramas-cli.exe y node.exe>
;   -DSALIDA=<ruta del instalador>  [-DPOLITICA=<carpeta con diagramas-policy.json y .sig>]
; El instalador no se ejecuta durante el desarrollo: la prueba real es 016 T019.

Unicode true
RequestExecutionLevel user
SetCompressor /SOLID lzma
ManifestDPIAware true

!ifndef VERSION
  !error "Falta -DVERSION=x.y.z"
!endif
!ifndef ORIGEN
  !error "Falta -DORIGEN=<carpeta con los ejecutables>"
!endif
!ifndef SALIDA
  !define SALIDA "diagramas-instalador.exe"
!endif

!define PRODUCTO "Diagramas"
!define CLAVE_DESINSTALAR "Software\Microsoft\Windows\CurrentVersion\Uninstall\${PRODUCTO}"
!define CLAVE_PRODUCTO "Software\${PRODUCTO}"

VIProductVersion "${VERSION}.0"
VIFileVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "${PRODUCTO}"
VIAddVersionKey "FileDescription" "Instalador de ${PRODUCTO}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "(c) 2026, autores de Diagramas"

!include "MUI2.nsh"
!include "nsDialogs.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
!include "x64.nsh"
!include "Sections.nsh"

Name "${PRODUCTO}"
OutFile "${SALIDA}"
; Por usuario: sin elevación y con rutas con espacios (todo va entre comillas).
InstallDir "$LOCALAPPDATA\Programs\${PRODUCTO}"
InstallDirRegKey HKCU "${CLAVE_PRODUCTO}" "Carpeta"
ShowInstDetails show
ShowUninstDetails show

InstType "$(TIPO_COMPLETA)"
InstType "$(TIPO_SOLO_CLI)"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
; Imágenes propias: lateral de bienvenida y final, y cabecera a la derecha.
!define MUI_WELCOMEFINISHPAGE_BITMAP "bienvenida.bmp"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "cabecera.bmp"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_NOAUTOCLOSE

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
UninstPage custom un.PaginaDatos un.PaginaDatosSalir
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "French"
!insertmacro MUI_LANGUAGE "Portuguese"

; ---------------------------------------------------------------- textos

LangString TIPO_COMPLETA ${LANG_SPANISH} "Completa (escritorio y línea de órdenes)"
LangString TIPO_COMPLETA ${LANG_ENGLISH} "Full (desktop and command line)"
LangString TIPO_COMPLETA ${LANG_FRENCH} "Complète (bureau et ligne de commande)"
LangString TIPO_COMPLETA ${LANG_PORTUGUESE} "Completa (ambiente de trabalho e linha de comandos)"
LangString TIPO_SOLO_CLI ${LANG_SPANISH} "Solo línea de órdenes"
LangString TIPO_SOLO_CLI ${LANG_ENGLISH} "Command line only"
LangString TIPO_SOLO_CLI ${LANG_FRENCH} "Ligne de commande uniquement"
LangString TIPO_SOLO_CLI ${LANG_PORTUGUESE} "Apenas linha de comandos"
LangString SEC_COMUN ${LANG_SPANISH} "Componentes comunes (Node incluido, política y licencias)"
LangString SEC_COMUN ${LANG_ENGLISH} "Common components (bundled Node, policy and licenses)"
LangString SEC_COMUN ${LANG_FRENCH} "Composants communs (Node inclus, politique et licences)"
LangString SEC_COMUN ${LANG_PORTUGUESE} "Componentes comuns (Node incluído, política e licenças)"
LangString SEC_ESCRITORIO ${LANG_SPANISH} "Diagramas (escritorio)"
LangString SEC_ESCRITORIO ${LANG_ENGLISH} "Diagramas (desktop)"
LangString SEC_ESCRITORIO ${LANG_FRENCH} "Diagramas (bureau)"
LangString SEC_ESCRITORIO ${LANG_PORTUGUESE} "Diagramas (ambiente de trabalho)"
LangString SEC_CLI ${LANG_SPANISH} "diagramas-cli (línea de órdenes)"
LangString SEC_CLI ${LANG_ENGLISH} "diagramas-cli (command line)"
LangString SEC_CLI ${LANG_FRENCH} "diagramas-cli (ligne de commande)"
LangString SEC_CLI ${LANG_PORTUGUESE} "diagramas-cli (linha de comandos)"
LangString SEC_PATH ${LANG_SPANISH} "Añadir diagramas-cli al PATH del usuario (opcional)"
LangString SEC_PATH ${LANG_ENGLISH} "Add diagramas-cli to the user PATH (optional)"
LangString SEC_PATH ${LANG_FRENCH} "Ajouter diagramas-cli au PATH de l'utilisateur (facultatif)"
LangString SEC_PATH ${LANG_PORTUGUESE} "Adicionar o diagramas-cli ao PATH do utilizador (opcional)"
LangString MSG_PATH_FALLO ${LANG_SPANISH} "No se pudo añadir diagramas-cli al PATH del usuario (código $0). La instalación continúa; puede añadirlo a mano."
LangString MSG_PATH_FALLO ${LANG_ENGLISH} "diagramas-cli could not be added to the user PATH (code $0). The installation continues; you can add it by hand."
LangString MSG_PATH_FALLO ${LANG_FRENCH} "Impossible d'ajouter diagramas-cli au PATH de l'utilisateur (code $0). L'installation continue ; vous pouvez l'ajouter à la main."
LangString MSG_PATH_FALLO ${LANG_PORTUGUESE} "Não foi possível adicionar o diagramas-cli ao PATH do utilizador (código $0). A instalação continua; pode adicioná-lo manualmente."
LangString MSG_PATH_BAJA_FALLO ${LANG_SPANISH} "No se pudo retirar diagramas-cli del PATH del usuario (código $0). La desinstalación continúa; retírelo a mano."
LangString MSG_PATH_BAJA_FALLO ${LANG_ENGLISH} "diagramas-cli could not be removed from the user PATH (code $0). The uninstall continues; remove it by hand."
LangString MSG_PATH_BAJA_FALLO ${LANG_FRENCH} "Impossible de retirer diagramas-cli du PATH de l'utilisateur (code $0). La désinstallation continue ; retirez-le à la main."
LangString MSG_PATH_BAJA_FALLO ${LANG_PORTUGUESE} "Não foi possível remover o diagramas-cli do PATH do utilizador (código $0). A desinstalação continua; remova-o manualmente."
LangString MSG_EN_USO ${LANG_SPANISH} "Diagramas o diagramas-cli se está ejecutando. Ciérrelo (o espere a que termine la conversión) y pulse Reintentar."
LangString MSG_EN_USO ${LANG_ENGLISH} "Diagramas or diagramas-cli is running. Close it (or wait for the conversion to finish) and click Retry."
LangString MSG_EN_USO ${LANG_FRENCH} "Diagramas ou diagramas-cli est en cours d'exécution. Fermez-le (ou attendez la fin de la conversion) puis cliquez sur Réessayer."
LangString MSG_EN_USO ${LANG_PORTUGUESE} "O Diagramas ou o diagramas-cli está em execução. Feche-o (ou aguarde o fim da conversão) e clique em Repetir."
LangString DATOS_TITULO ${LANG_SPANISH} "Datos locales"
LangString DATOS_TITULO ${LANG_ENGLISH} "Local data"
LangString DATOS_TITULO ${LANG_FRENCH} "Données locales"
LangString DATOS_TITULO ${LANG_PORTUGUESE} "Dados locais"
LangString DATOS_SUBTITULO ${LANG_SPANISH} "Por defecto se conservan. Sus proyectos, originales y exportaciones no se borran nunca."
LangString DATOS_SUBTITULO ${LANG_ENGLISH} "They are kept by default. Your projects, originals and exports are never deleted."
LangString DATOS_SUBTITULO ${LANG_FRENCH} "Ils sont conservés par défaut. Vos projets, originaux et exportations ne sont jamais supprimés."
LangString DATOS_SUBTITULO ${LANG_PORTUGUESE} "Por omissão são mantidos. Os seus projetos, originais e exportações nunca são apagados."
LangString DATOS_CONSERVAR ${LANG_SPANISH} "Conservar mis datos locales (recomendado)"
LangString DATOS_CONSERVAR ${LANG_ENGLISH} "Keep my local data (recommended)"
LangString DATOS_CONSERVAR ${LANG_FRENCH} "Conserver mes données locales (recommandé)"
LangString DATOS_CONSERVAR ${LANG_PORTUGUESE} "Manter os meus dados locais (recomendado)"
LangString DATOS_BORRAR ${LANG_SPANISH} "Borrar los datos locales que marque:"
LangString DATOS_BORRAR ${LANG_ENGLISH} "Delete the local data I tick:"
LangString DATOS_BORRAR ${LANG_FRENCH} "Supprimer les données locales cochées :"
LangString DATOS_BORRAR ${LANG_PORTUGUESE} "Apagar os dados locais que marcar:"
LangString CAT_PREFERENCIAS ${LANG_SPANISH} "Preferencias"
LangString CAT_PREFERENCIAS ${LANG_ENGLISH} "Preferences"
LangString CAT_PREFERENCIAS ${LANG_FRENCH} "Préférences"
LangString CAT_PREFERENCIAS ${LANG_PORTUGUESE} "Preferências"
LangString CAT_HISTORIAL ${LANG_SPANISH} "Historial"
LangString CAT_HISTORIAL ${LANG_ENGLISH} "History"
LangString CAT_HISTORIAL ${LANG_FRENCH} "Historique"
LangString CAT_HISTORIAL ${LANG_PORTUGUESE} "Histórico"
LangString CAT_BORRADORES ${LANG_SPANISH} "Borradores"
LangString CAT_BORRADORES ${LANG_ENGLISH} "Drafts"
LangString CAT_BORRADORES ${LANG_FRENCH} "Brouillons"
LangString CAT_BORRADORES ${LANG_PORTUGUESE} "Rascunhos"
LangString CAT_PUNTOS ${LANG_SPANISH} "Puntos de restauración"
LangString CAT_PUNTOS ${LANG_ENGLISH} "Restore points"
LangString CAT_PUNTOS ${LANG_FRENCH} "Points de restauration"
LangString CAT_PUNTOS ${LANG_PORTUGUESE} "Pontos de restauro"
LangString CAT_CONEXIONES ${LANG_SPANISH} "Conexiones"
LangString CAT_CONEXIONES ${LANG_ENGLISH} "Connections"
LangString CAT_CONEXIONES ${LANG_FRENCH} "Connexions"
LangString CAT_CONEXIONES ${LANG_PORTUGUESE} "Ligações"
LangString CAT_CREDENCIALES ${LANG_SPANISH} "Credenciales guardadas"
LangString CAT_CREDENCIALES ${LANG_ENGLISH} "Saved credentials"
LangString CAT_CREDENCIALES ${LANG_FRENCH} "Identifiants enregistrés"
LangString CAT_CREDENCIALES ${LANG_PORTUGUESE} "Credenciais guardadas"
LangString CAT_CONFIANZA ${LANG_SPANISH} "Permisos de confianza"
LangString CAT_CONFIANZA ${LANG_ENGLISH} "Trust grants"
LangString CAT_CONFIANZA ${LANG_FRENCH} "Autorisations de confiance"
LangString CAT_CONFIANZA ${LANG_PORTUGUESE} "Permissões de confiança"
LangString CAT_CACHES ${LANG_SPANISH} "Cachés"
LangString CAT_CACHES ${LANG_ENGLISH} "Caches"
LangString CAT_CACHES ${LANG_FRENCH} "Caches"
LangString CAT_CACHES ${LANG_PORTUGUESE} "Caches"
LangString CAT_REGISTROS ${LANG_SPANISH} "Registros"
LangString CAT_REGISTROS ${LANG_ENGLISH} "Logs"
LangString CAT_REGISTROS ${LANG_FRENCH} "Journaux"
LangString CAT_REGISTROS ${LANG_PORTUGUESE} "Registos"
LangString MSG_BORRADORES ${LANG_SPANISH} "Hay borradores. ¿Desea exportarlos a una carpeta antes de borrarlos? (Si responde No, se borrarán sin copia.)"
LangString MSG_BORRADORES ${LANG_ENGLISH} "There are drafts. Do you want to export them to a folder before deleting them? (If you answer No, they will be deleted without a copy.)"
LangString MSG_BORRADORES ${LANG_FRENCH} "Il y a des brouillons. Voulez-vous les exporter dans un dossier avant de les supprimer ? (Si vous répondez Non, ils seront supprimés sans copie.)"
LangString MSG_BORRADORES ${LANG_PORTUGUESE} "Existem rascunhos. Deseja exportá-los para uma pasta antes de os apagar? (Se responder Não, serão apagados sem cópia.)"
LangString MSG_CARPETA ${LANG_SPANISH} "Carpeta nueva o vacía donde exportar los borradores"
LangString MSG_CARPETA ${LANG_ENGLISH} "New or empty folder to export the drafts to"
LangString MSG_CARPETA ${LANG_FRENCH} "Dossier nouveau ou vide où exporter les brouillons"
LangString MSG_CARPETA ${LANG_PORTUGUESE} "Pasta nova ou vazia onde exportar os rascunhos"
LangString MSG_CONFIRMAR ${LANG_SPANISH} "Se borrarán de forma definitiva los datos locales marcados. Sus proyectos, originales y exportaciones no se tocan. ¿Continuar?"
LangString MSG_CONFIRMAR ${LANG_ENGLISH} "The ticked local data will be permanently deleted. Your projects, originals and exports are not touched. Continue?"
LangString MSG_CONFIRMAR ${LANG_FRENCH} "Les données locales cochées seront supprimées définitivement. Vos projets, originaux et exportations ne sont pas touchés. Continuer ?"
LangString MSG_CONFIRMAR ${LANG_PORTUGUESE} "Os dados locais marcados serão apagados definitivamente. Os seus projetos, originais e exportações não são afetados. Continuar?"
LangString MSG_FALLO_DATOS ${LANG_SPANISH} "No se pudieron borrar los datos locales (código $0). La desinstalación se ha detenido y no se ha quitado nada más."
LangString MSG_FALLO_DATOS ${LANG_ENGLISH} "The local data could not be deleted (code $0). The uninstall was stopped and nothing else was removed."
LangString MSG_FALLO_DATOS ${LANG_FRENCH} "Les données locales n'ont pas pu être supprimées (code $0). La désinstallation a été interrompue et rien d'autre n'a été supprimé."
LangString MSG_FALLO_DATOS ${LANG_PORTUGUESE} "Não foi possível apagar os dados locais (código $0). A desinstalação foi interrompida e nada mais foi removido."

; ---------------------------------------------------------------- en uso

; En una instalación o desinstalación silenciosa (/S) no hay quien pulse
; «Reintentar»: se cancela sin tocar nada (código 2) en vez de colgarse.
; Un archivo de «en-uso» bloqueado es un proceso vivo; uno sin bloqueo es un
; resto de un cierre anómalo y se borra (RF-073). Nunca se sustituye un
; ejecutable en uso.
!macro ComprobarEnUso prefijo
  ${prefijo}reintentar:
  StrCpy $R9 0
  FindFirst $R0 $R1 "$APPDATA\Diagramas\en-uso\*.*"
  ${prefijo}bucle:
    StrCmp $R1 "" ${prefijo}fin
    StrCmp $R1 "." ${prefijo}siguiente
    StrCmp $R1 ".." ${prefijo}siguiente
    ClearErrors
    Delete "$APPDATA\Diagramas\en-uso\$R1"
    IfErrors 0 ${prefijo}siguiente
    StrCpy $R9 1
  ${prefijo}siguiente:
    FindNext $R0 $R1
    Goto ${prefijo}bucle
  ${prefijo}fin:
  FindClose $R0
  StrCmp $R9 1 0 ${prefijo}libre
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(MSG_EN_USO)" /SD IDCANCEL IDRETRY ${prefijo}reintentar
    Abort
  ${prefijo}libre:
!macroend

Function .onInit
  SetShellVarContext current
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "Windows x64"
    Abort
  ${EndIf}
  Call SeleccionarPathPorParametro
  Call SeleccionarTipoPorParametro
FunctionEnd

Function .onVerifyInstDir
  ; No se instala en la raíz de una unidad.
  StrLen $0 $INSTDIR
  ${If} $0 < 4
    Abort
  ${EndIf}
FunctionEnd

; ---------------------------------------------------------------- secciones

Section "-comprobar"
  SetShellVarContext current
  !insertmacro ComprobarEnUso inst_
SectionEnd

Section "$(SEC_COMUN)" SecComun
  SectionIn 1 2 RO
  SetOutPath "$INSTDIR"
  File "${ORIGEN}\node.exe"
  File /oname=LICENSE "..\..\..\LICENSE"
  File /oname=NOTICE "..\..\..\NOTICE"
  File /oname=CHANGELOG.md "..\..\..\CHANGELOG.md"
  ; RF-131: la última política firmada vigente, para que un equipo de solo CLI
  ; conozca la mínima desde la instalación. Sin ella, se permite el uso local.
  !ifdef POLITICA
    File "${POLITICA}\diagramas-policy.json"
    File "${POLITICA}\diagramas-policy.json.sig"
  !endif
  WriteUninstaller "$INSTDIR\desinstalar.exe"
  WriteRegStr HKCU "${CLAVE_PRODUCTO}" "Carpeta" "$INSTDIR"
  WriteRegStr HKCU "${CLAVE_DESINSTALAR}" "DisplayName" "${PRODUCTO}"
  WriteRegStr HKCU "${CLAVE_DESINSTALAR}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${CLAVE_DESINSTALAR}" "Publisher" "Diagramas"
  WriteRegStr HKCU "${CLAVE_DESINSTALAR}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${CLAVE_DESINSTALAR}" "UninstallString" '"$INSTDIR\desinstalar.exe"'
  WriteRegDWORD HKCU "${CLAVE_DESINSTALAR}" "NoModify" 1
  WriteRegDWORD HKCU "${CLAVE_DESINSTALAR}" "NoRepair" 1
SectionEnd

Section "$(SEC_ESCRITORIO)" SecEscritorio
  SectionIn 1
  SetOutPath "$INSTDIR"
  File "${ORIGEN}\Diagramas.exe"
  CreateShortCut "$SMPROGRAMS\${PRODUCTO}.lnk" "$INSTDIR\Diagramas.exe"
SectionEnd

Section "$(SEC_CLI)" SecCLI
  SectionIn 1 2
  SetOutPath "$INSTDIR"
  File "${ORIGEN}\diagramas-cli.exe"
SectionEnd

; RF-132: el PATH del usuario es una casilla sin marcar. La instalación
; silenciosa no la activa salvo el parámetro explícito /PATH=1.
Section /o "$(SEC_PATH)" SecPath
  SetShellVarContext current
  ${If} ${FileExists} "$INSTDIR\diagramas-cli.exe"
    ; La lógica (tipo del valor, sin duplicados, sin truncar, aviso a Windows)
    ; vive en diagramas-cli.exe: las cadenas de NSIS truncan a 1024 caracteres.
    ExecWait '"$INSTDIR\diagramas-cli.exe" --instalador-path anadir --carpeta "$INSTDIR"' $0
    ${If} $0 != 0
      DetailPrint "$(MSG_PATH_FALLO)"
    ${EndIf}
  ${EndIf}
SectionEnd

Function SeleccionarPathPorParametro
  ${GetParameters} $R0
  ${GetOptions} $R0 "/PATH=" $R1
  ${If} $R1 == "1"
    SectionSetFlags ${SecPath} ${SF_SELECTED}
  ${EndIf}
FunctionEnd

; Instalación silenciosa de solo la línea de órdenes: /TIPO=SOLOCLI (sin el
; escritorio). Cualquier otro valor deja el tipo completo.
Function SeleccionarTipoPorParametro
  ${GetParameters} $R0
  ${GetOptions} $R0 "/TIPO=" $R1
  ${If} $R1 == "SOLOCLI"
    SectionSetFlags ${SecEscritorio} 0
  ${EndIf}
FunctionEnd

; ---------------------------------------------------------------- desinstalación

Var DlgConservar
Var DlgBorrar
Var DlgPreferencias
Var DlgHistorial
Var DlgBorradores
Var DlgPuntos
Var DlgConexiones
Var DlgCredenciales
Var DlgConfianza
Var DlgCaches
Var DlgRegistros
Var OpcionesDatos
Var ArgExportar

Function un.onInit
  SetShellVarContext current
  StrCpy $OpcionesDatos ""
  StrCpy $ArgExportar ""
FunctionEnd

; Sin Diagramas.exe (instalación de solo CLI) no hay datos locales de
; escritorio que gestionar: se omite la página.
Function un.PaginaDatos
  IfFileExists "$INSTDIR\Diagramas.exe" +2 0
    Abort
  !insertmacro MUI_HEADER_TEXT "$(DATOS_TITULO)" "$(DATOS_SUBTITULO)"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateRadioButton} 0 0 100% 12u "$(DATOS_CONSERVAR)"
  Pop $DlgConservar
  ${NSD_Check} $DlgConservar
  ${NSD_CreateRadioButton} 0 14u 100% 12u "$(DATOS_BORRAR)"
  Pop $DlgBorrar
  ${NSD_CreateCheckbox} 12u 30u 45% 11u "$(CAT_PREFERENCIAS)"
  Pop $DlgPreferencias
  ${NSD_CreateCheckbox} 12u 43u 45% 11u "$(CAT_HISTORIAL)"
  Pop $DlgHistorial
  ${NSD_CreateCheckbox} 12u 56u 45% 11u "$(CAT_BORRADORES)"
  Pop $DlgBorradores
  ${NSD_CreateCheckbox} 12u 69u 45% 11u "$(CAT_PUNTOS)"
  Pop $DlgPuntos
  ${NSD_CreateCheckbox} 12u 82u 45% 11u "$(CAT_CONEXIONES)"
  Pop $DlgConexiones
  ${NSD_CreateCheckbox} 55% 30u 45% 11u "$(CAT_CREDENCIALES)"
  Pop $DlgCredenciales
  ${NSD_CreateCheckbox} 55% 43u 45% 11u "$(CAT_CONFIANZA)"
  Pop $DlgConfianza
  ${NSD_CreateCheckbox} 55% 56u 45% 11u "$(CAT_CACHES)"
  Pop $DlgCaches
  ${NSD_CreateCheckbox} 55% 69u 45% 11u "$(CAT_REGISTROS)"
  Pop $DlgRegistros
  nsDialogs::Show
FunctionEnd

!macro AnadirCategoria casilla nombre
  ${NSD_GetState} ${casilla} $1
  ${If} $1 == ${BST_CHECKED}
    ${If} $OpcionesDatos == ""
      StrCpy $OpcionesDatos "${nombre}"
    ${Else}
      StrCpy $OpcionesDatos "$OpcionesDatos,${nombre}"
    ${EndIf}
  ${EndIf}
!macroend

Function un.PaginaDatosSalir
  ${NSD_GetState} $DlgBorrar $0
  ${If} $0 != ${BST_CHECKED}
    StrCpy $OpcionesDatos ""
    Return
  ${EndIf}
  !insertmacro AnadirCategoria $DlgPreferencias "preferencias"
  !insertmacro AnadirCategoria $DlgHistorial "historial"
  !insertmacro AnadirCategoria $DlgBorradores "borradores"
  !insertmacro AnadirCategoria $DlgPuntos "puntos"
  !insertmacro AnadirCategoria $DlgConexiones "conexiones"
  !insertmacro AnadirCategoria $DlgCredenciales "credenciales"
  !insertmacro AnadirCategoria $DlgConfianza "confianza"
  !insertmacro AnadirCategoria $DlgCaches "caches"
  !insertmacro AnadirCategoria $DlgRegistros "registros"
  ${If} $OpcionesDatos == ""
    Return
  ${EndIf}
  ; Confirmación explícita del borrado.
  MessageBox MB_YESNO|MB_ICONEXCLAMATION|MB_DEFBUTTON2 "$(MSG_CONFIRMAR)" IDYES confirmado
    StrCpy $OpcionesDatos ""
    Abort
  confirmado:
  ; CA-079: con borradores, se ofrece exportarlos antes de borrarlos.
  ${NSD_GetState} $DlgBorradores $1
  ${If} $1 == ${BST_CHECKED}
    MessageBox MB_YESNO|MB_ICONQUESTION "$(MSG_BORRADORES)" IDYES exportar
      StrCpy $ArgExportar "--sin-exportar-borradores"
      Return
    exportar:
      nsDialogs::SelectFolderDialog "$(MSG_CARPETA)" "$DOCUMENTS"
      Pop $2
      ${If} $2 == "error"
        StrCpy $OpcionesDatos ""
        Abort
      ${EndIf}
      StrCpy $ArgExportar '--exportar-borradores="$2"'
  ${EndIf}
FunctionEnd

Section "un.Datos locales"
  SetShellVarContext current
  !insertmacro ComprobarEnUso un_
  ; Los datos se borran antes que los archivos: hace falta Diagramas.exe.
  ${If} $OpcionesDatos != ""
    ; Se invoca con las categorías elegidas; sin --confirmar no borra nada.
    ExecWait '"$INSTDIR\Diagramas.exe" --desinstalar --borrar=$OpcionesDatos $ArgExportar --confirmar' $0
    ${If} $0 != 0
      MessageBox MB_OK|MB_ICONSTOP "$(MSG_FALLO_DATOS)"
      Abort
    ${EndIf}
  ${EndIf}
SectionEnd

; RF-132: se retira solo la entrada que añadió el instalador, antes de borrar
; diagramas-cli.exe, que es quien la conoce.
Section "un.Entorno"
  SetShellVarContext current
  ${If} ${FileExists} "$INSTDIR\diagramas-cli.exe"
    ExecWait '"$INSTDIR\diagramas-cli.exe" --instalador-path quitar' $0
    ${If} $0 != 0
      DetailPrint "$(MSG_PATH_BAJA_FALLO)"
    ${EndIf}
  ${EndIf}
SectionEnd

; Solo se borra lo que el instalador puso: la carpeta de instalación puede ser
; cualquiera y nunca se borra de forma recursiva.
Section "un.Archivos"
  SetShellVarContext current
  Delete "$INSTDIR\Diagramas.exe"
  ; Lo que deja la restauración del ejecutable anterior (T026): también es de la
  ; instalación y sin él la carpeta no quedaría vacía.
  Delete "$INSTDIR\Diagramas.exe.fallido-*"
  Delete "$INSTDIR\diagramas-cli.exe"
  Delete "$INSTDIR\node.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE"
  Delete "$INSTDIR\CHANGELOG.md"
  Delete "$INSTDIR\diagramas-policy.json"
  Delete "$INSTDIR\diagramas-policy.json.sig"
  Delete "$INSTDIR\desinstalar.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${PRODUCTO}.lnk"
  DeleteRegKey HKCU "${CLAVE_DESINSTALAR}"
  DeleteRegKey HKCU "${CLAVE_PRODUCTO}"
SectionEnd
