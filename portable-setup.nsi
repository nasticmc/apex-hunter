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
 File "CSV.md"
 File "GHOST.md"
 File "CATALOG.md"
 File /r "docs"
 File /r "catalog"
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
 Delete "$INSTDIR\CSV.md"
 Delete "$INSTDIR\GHOST.md"
 Delete "$INSTDIR\CATALOG.md"
 Delete "$INSTDIR\docs\icon.svg"
 Delete "$INSTDIR\docs\icon.png"
 Delete "$INSTDIR\docs\ApexHunter.ico"
 Delete "$INSTDIR\docs\screens\HUD.png"
 Delete "$INSTDIR\docs\screens\Panels.png"
 Delete "$INSTDIR\docs\README.md"
 Delete "$INSTDIR\docs\apex-hunter-dark.svg"
 Delete "$INSTDIR\docs\apex-hunter-light.svg"
 Delete "$INSTDIR\docs\concepts.png"
 Delete "$INSTDIR\docs\monogram-light.svg"
 Delete "$INSTDIR\docs\monogram.svg"
 Delete "$INSTDIR\docs\screens\Engineer.png"
 Delete "$INSTDIR\docs\screens\Garage.png"
 Delete "$INSTDIR\docs\screens\History.png"
 Delete "$INSTDIR\docs\screens\Library.png"
 Delete "$INSTDIR\docs\screens\Live.png"
 Delete "$INSTDIR\docs\screens\Mobile.png"
 Delete "$INSTDIR\docs\screens\Replay.png"
 Delete "$INSTDIR\docs\screens\Settings.png"
 Delete "$INSTDIR\docs\screens\Strategy.png"
 Delete "$INSTDIR\catalog\.gitattributes"
 Delete "$INSTDIR\catalog\README.md"
 Delete "$INSTDIR\catalog\example.json"
 Delete "$INSTDIR\catalog\laps\example.json"
 Delete "$INSTDIR\catalog\manifest.json"
 Delete "$INSTDIR\catalog\schema.json"
 RMDir "$INSTDIR\docs\screens"
 RMDir "$INSTDIR\docs"
 RMDir "$INSTDIR\catalog\laps"
 RMDir "$INSTDIR\catalog"
 Delete "$INSTDIR\THIRD_PARTY.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${UNKEY}"
SectionEnd
