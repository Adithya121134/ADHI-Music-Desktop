!include "MUI2.nsh"
!include "FileFunc.nsh"

!define APP_NAME "ADHI Music"
!define APP_EXE "ADHI Music.exe"
!define APP_VERSION "1.0.0"
!define APP_PUBLISHER "ADHI"
!define APP_ID "com.adhi.music.desktop"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "..\build\windows-amd64\ADHI-Music-Setup-${APP_VERSION}.exe"
InstallDir "$LOCALAPPDATA\Programs\${APP_NAME}"
InstallDirRegKey HKCU "${UNINSTALL_KEY}" "InstallLocation"
RequestExecutionLevel user
SetCompressor /SOLID lzma
Unicode True

!define MUI_ABORTWARNING
!define MUI_ICON "..\assets\AppIcon.ico"
!define MUI_UNICON "..\assets\AppIcon.ico"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\LICENSE"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES

!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Launch ${APP_NAME}"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Section "${APP_NAME} (Required)" SecApp
  SectionIn RO
  ; Close any running instance cleanly before installing or upgrading
  nsExec::ExecToStack 'taskkill /T /IM "${APP_EXE}" /F'
  Pop $0
  Pop $1
  Sleep 400

  SetOutPath "$INSTDIR"

  File "..\build\windows-amd64\${APP_EXE}"
  File "..\resources\icon.png"
  File "..\resources\tray-o-mark.png"
  File "..\resources\tray-wordmark.png"
  File "..\LICENSE"

  SetOutPath "$INSTDIR\bin"
  File /r "..\resources\windows-amd64\bin\*.*"

  SetOutPath "$INSTDIR\licenses"
  File /r "..\resources\windows-amd64\licenses\*.*"

  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Uninstall.exe"

  ; Start Menu Shortcuts
  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortcut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
  CreateShortcut "$SMPROGRAMS\${APP_NAME}\Uninstall ${APP_NAME}.lnk" "$INSTDIR\Uninstall.exe" "" "$INSTDIR\Uninstall.exe" 0

  ; URL scheme registration (adhimusic://)
  WriteRegStr HKCU "Software\Classes\adhimusic" "" "URL:ADHI Music Protocol"
  WriteRegStr HKCU "Software\Classes\adhimusic" "URL Protocol" ""
  WriteRegStr HKCU "Software\Classes\adhimusic\DefaultIcon" "" "$INSTDIR\${APP_EXE},0"
  WriteRegStr HKCU "Software\Classes\adhimusic\shell\open\command" "" '"$INSTDIR\${APP_EXE}" "%1"'

  ; Add/Remove Programs metadata
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "${APP_PUBLISHER}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE},0"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1

  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "EstimatedSize" "$0"
SectionEnd

Section "Desktop Shortcut" SecDesktop
  CreateShortcut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecApp} "Core ADHI Music application, playback engine (FFmpeg, yt-dlp, QuickJS), and resources."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Create an ADHI Music shortcut on your Desktop."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  ; Close any running instance cleanly before uninstalling
  nsExec::ExecToStack 'taskkill /T /IM "${APP_EXE}" /F'
  Pop $0
  Pop $1
  Sleep 400

  ; Remove shortcuts and registry entries
  Delete "$DESKTOP\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall ${APP_NAME}.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"

  DeleteRegKey HKCU "${UNINSTALL_KEY}"
  DeleteRegKey HKCU "Software\Classes\adhimusic"

  ; Remove installed application binaries and resources (preserve user data in AppData)
  RMDir /r "$INSTDIR\bin"
  RMDir /r "$INSTDIR\licenses"
  Delete "$INSTDIR\${APP_EXE}"
  Delete "$INSTDIR\icon.png"
  Delete "$INSTDIR\tray-o-mark.png"
  Delete "$INSTDIR\tray-wordmark.png"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd
