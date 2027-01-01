Unicode true
SetCompressor zlib
RequestExecutionLevel user
!include "MUI2.nsh"
!ifndef ARCH
!define ARCH "amd64"
!endif
Name "MiuStep"
OutFile "../dist/MiuStep-windows-${ARCH}-setup.exe"
InstallDir "$LOCALAPPDATA\Programs\MiuStep"
ShowInstDetails show
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\MiuStep"
!macro EnsureStopped
 FindWindow $0 "MiuStep"
 StrCmp $0 0 +3
 MessageBox MB_OK "Exit MiuStep from the tray before continuing." /SD IDOK
 Abort
!macroend
Section
 !insertmacro EnsureStopped
 SetOutPath "$INSTDIR"
 File /oname=MiuStep.exe "../dist/MiuStep-${ARCH}.exe"
 File "../LICENSE"
 File "../NOTICE"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\MiuStep.lnk" "$INSTDIR\MiuStep.exe"
 WriteRegStr HKCU "${UNKEY}" "DisplayName" "MiuStep"
 WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "0.14.0"
 WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "Uninstall"
 !insertmacro EnsureStopped
 Delete "$SMSTARTUP\MiuStep.cmd"
 Delete "$SMPROGRAMS\MiuStep.lnk"
 Delete "$INSTDIR\MiuStep.exe"
 Delete "$INSTDIR\LICENSE"
 Delete "$INSTDIR\NOTICE"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${UNKEY}"
 MessageBox MB_YESNO "Remove your MiuStep settings?" IDNO done
 Delete "$APPDATA\MiuStep\settings.json"
 RMDir "$APPDATA\MiuStep"
 done:
SectionEnd
