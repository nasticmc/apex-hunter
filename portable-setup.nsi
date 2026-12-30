; Per-user standalone alternative for cross-building without a Windows runner.
Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "Apex Hunter Personal"
OutFile "ApexHunterPersonalSetup.exe"
InstallDir "$LOCALAPPDATA\Programs\ApexHunterPersonal"
RequestExecutionLevel user
SetCompressor /SOLID lzma
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Function .onInit
 ${IfNot} ${RunningX64}
  MessageBox MB_OK "Apex Hunter requires 64-bit Windows."
  Abort
 ${EndIf}
 MessageBox MB_OKCANCEL "Install Apex Hunter standalone for this user? Close existing Apex Hunter sessions before continuing. This edition leaves the Assetto Corsa game folder untouched." IDOK install
 Abort
 install:
FunctionEnd

!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\ApexHunterPersonal"
Section
 SetOutPath "$INSTDIR"
 File "Apex.exe"
 File "Demo.cmd"
 File "README.md"
 File "HISTORY.md"
 File "race.md"
 File "dynamics.md"
 File "THIRD_PARTY.txt"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\Apex Hunter Personal.lnk" "$INSTDIR\Apex.exe"
 CreateShortcut "$SMPROGRAMS\Apex Hunter Personal Demo.lnk" "$INSTDIR\Apex.exe" "--demo"
 WriteRegStr HKCU "${UNKEY}" "DisplayName" "Apex Hunter Personal"
 WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd

Section "Uninstall"
 Delete "$SMPROGRAMS\Apex Hunter Personal.lnk"
 Delete "$SMPROGRAMS\Apex Hunter Personal Demo.lnk"
 Delete "$INSTDIR\Apex.exe"
 Delete "$INSTDIR\Demo.cmd"
 Delete "$INSTDIR\README.md"
 Delete "$INSTDIR\HISTORY.md"
 Delete "$INSTDIR\race.md"
 Delete "$INSTDIR\dynamics.md"
 Delete "$INSTDIR\THIRD_PARTY.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${UNKEY}"
SectionEnd
