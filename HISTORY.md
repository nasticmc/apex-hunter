# Apex Hunter history and installation

## Windows installation

Close the game and extract **Apex-Hunter-AC-plugin.zip** into the Assetto Corsa directory containing `acs.exe`. Merge the `apps` and `content` folders. Enable **ApexHunter** in the game’s UI Modules settings and start a session. The plugin launches the bundled Windows x64 engine. See the [setup guide](README.md#assetto-corsa-in-game-app) for panel controls and removal instructions. Updates leave your recorded laps intact.

## Recording and recovery

Each completed clean flying lap goes into %APPDATA%\ApexCoach\history.sqlite with UTC completion time, car and layout, measured lap time and a compressed telemetry trace. A restart, combination change, lap counter reset or gap of over 30 minutes between saved laps starts a new session. The fastest measured lap per combination is marked as a personal record. Earlier CSVs and reference files stay available on disk outside the database. The demo keeps its own temporary database in memory.

Recording uses a bounded background queue. SQLite commits each complete lap atomically and replays committed changes after an unexpected exit. An interrupted lap or a lap waiting for the writer may be missing. A busy or unavailable database does not stop live coaching. For a backup, close the game and dashboard engine, then copy the whole ApexCoach data folder, including any SQLite journal files. Storage grows as laps accumulate.

## Sharing and privacy

Exported JSON contains position, controls, sensors, the car and track combination, and available zone analysis. Imports accept a full lap export up to 32 MiB and 120,000 samples with ordered telemetry. Imports receive a separate comparison entry with their own import date. Imported laps can be selected as a parallel ghost. They cannot set personal records or replace your personal driving reference. See [CSV](CSV.md) and [Ghost](GHOST.md). Garage notes are stored per car and layout, up to 16,000 UTF-8 bytes each.

To import or edit notes, use the local dashboard at http://127.0.0.1:8777 on the gaming PC. Other clients with dashboard access can read saved laps and notes. Keep sensitive information out of notes.
