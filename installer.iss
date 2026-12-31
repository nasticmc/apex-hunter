; Inno Setup 6.3 or newer. Compile from the repository root after both Go builds.
#ifndef AppVersion
  #define AppVersion "4.0-dev"
#endif

[Setup]
AppId=ApexHunter
AppName=Apex Hunter
AppVersion={#AppVersion}
DefaultDirName={autopf}\Apex Hunter
DefaultGroupName=Apex Hunter
OutputDir=dist
OutputBaseFilename=ApexHunterSetup
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=admin
WizardStyle=modern
Compression=lzma2
SolidCompression=yes
UninstallDisplayIcon={app}\Apex.exe
DisableProgramGroupPage=yes

[Tasks]
Name: "plugin"; Description: "Install the optional in-game app for Assetto Corsa"; Flags: unchecked
Name: "desktopicon"; Description: "Create a standalone desktop shortcut"; Flags: unchecked

[Files]
Source: "Apex.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "Demo.cmd"; DestDir: "{app}"; Flags: ignoreversion
Source: "README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "HISTORY.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "dynamics.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "race.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "CSV.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "GHOST.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "CATALOG.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "catalog\*"; DestDir: "{app}\catalog"; Flags: ignoreversion recursesubdirs
Source: "docs\*"; DestDir: "{app}\docs"; Flags: ignoreversion recursesubdirs
Source: "THIRD_PARTY.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "apps\python\ApexHunter\*.png"; DestDir: "{code:PluginPath}"; Tasks: plugin; Flags: ignoreversion
Source: "apps\python\ApexHunter\icons\*.png"; DestDir: "{code:PluginPath}\icons"; Tasks: plugin; Flags: ignoreversion
Source: "content\gui\icons\*.png"; DestDir: "{code:GameIconsPath}"; Tasks: plugin; Flags: ignoreversion
Source: "apps\python\ApexHunter\ApexHunter.py"; DestDir: "{code:PluginPath}"; Tasks: plugin; Flags: ignoreversion
Source: "apps\python\ApexHunter\ApexHunter.exe"; DestDir: "{code:PluginPath}"; Tasks: plugin; Flags: ignoreversion

[Icons]
Name: "{group}\Apex Hunter"; Filename: "{app}\Apex.exe"; WorkingDir: "{app}"
Name: "{group}\Apex Hunter Demo"; Filename: "{app}\Apex.exe"; Parameters: "--demo"; WorkingDir: "{app}"
Name: "{autodesktop}\Apex Hunter"; Filename: "{app}\Apex.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Code]
var
  GameDir: TInputDirWizardPage;

procedure InitializeWizard;
begin
  GameDir := CreateInputDirPage(wpSelectTasks, 'Assetto Corsa directory',
    'Choose the game folder containing acs.exe',
    'Close the game before continuing. Enable Apex Hunter in the game settings after installation.',
    False, '');
  GameDir.Add('Game folder:');
  GameDir.Values[0] := ExpandConstant('{commonpf32}\Steam\steamapps\common\assettocorsa');
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (PageID = GameDir.ID) and not WizardIsTaskSelected('plugin');
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  Result := True;
  if CurPageID = GameDir.ID then begin
    Result := FileExists(AddBackslash(GameDir.Values[0]) + 'acs.exe');
    if not Result then
      MsgBox('Select the Assetto Corsa folder containing acs.exe.', mbError, MB_OK);
  end;
end;

function PluginPath(Param: String): String;
begin
  Result := AddBackslash(GameDir.Values[0]) + 'apps\python\ApexHunter';
end;

function GameIconsPath(Param: String): String;
begin
  Result := AddBackslash(GameDir.Values[0]) + 'content\gui\icons';
end;
