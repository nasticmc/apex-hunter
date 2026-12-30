# Apex Hunter history and installation

## Windows installation

Choose either the portable archives or ApexHunterSetup.exe. The installer requires an administrator account and installs the standalone application. To add the in-game app, close Assetto Corsa, select the optional plugin task and choose the game folder containing acs.exe. Enable Apex Hunter in the game settings. Run one engine at a time. Windows uninstall removes the installed application files and leaves local telemetry intact.

To compile the installer with Inno Setup 6.3 or newer, run these commands in PowerShell from the checkout root after installing Go and adding ISCC.exe to PATH.

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -trimpath -ldflags="-s -w" -o Apex.exe .
go build -trimpath -ldflags="-s -w -H=windowsgui" -o apps/python/ApexHunter/ApexHunter.exe .
iscc installer.iss
```

The resulting file is dist/ApexHunterSetup.exe. Set a release version with `iscc /DAppVersion=4.0.0 installer.iss`.

## Recording and recovery

Each completed clean flying lap goes into %APPDATA%\ApexCoach\history.sqlite with UTC completion time, car and layout, measured lap time and a compressed telemetry trace. A restart, combination change, lap counter reset or gap of over 30 minutes between saved laps starts a new session. The fastest measured lap per combination is marked as a personal record. Earlier CSVs and reference files stay available on disk outside the database. The demo keeps its own temporary database in memory.

Recording uses a bounded background queue. SQLite commits each complete lap atomically and replays committed changes after an unexpected exit. An interrupted lap or a lap waiting for the writer may be missing. A busy or unavailable database does not stop live coaching. For a backup, close the game and dashboard engine, then copy the whole ApexCoach data folder, including any SQLite journal files. Storage grows as laps accumulate.

## Sharing and privacy

Exported JSON contains position, controls, sensors, the car and track combination, and available zone analysis. Imports accept a full lap export up to 32 MiB and 120,000 samples with ordered telemetry. Imports receive a separate comparison entry with their own import date. Imported laps can be selected as a parallel ghost. They cannot set personal records or replace your personal driving reference. See [CSV](CSV.md) and [Ghost](GHOST.md). Garage notes are stored per car and layout, up to 16,000 UTF-8 bytes each.

To import or edit notes, use the local dashboard at http://127.0.0.1:8777 on the gaming PC. Other clients with dashboard access can read saved laps and notes. Keep sensitive information out of notes.

## Per-user standalone installer

For machines without admin access, build the separate standalone-only installer with NSIS 3.11 or later. Run `makensis portable-setup.nsi` after building Apex.exe. ApexHunterPersonalSetup.exe installs to the current user's local Programs folder, creates Start menu entries and registers an uninstaller. It does not install the AC plugin. Use the plugin ZIP separately if needed. The normal GitHub workflow uses the full Inno Setup installer above.
