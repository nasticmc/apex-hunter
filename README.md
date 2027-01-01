<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/apex-hunter-dark.svg">
  <img alt="Apex Hunter" src="docs/apex-hunter-light.svg" width="370">
</picture>

# Race engineer for Assetto Corsa

Apex Hunter coaches you through timed laps in the original Assetto Corsa on Windows x64. Learn where you lost time, compare pedal traces and hear the engineer without opening a browser.

**[Download the latest plugin ZIP](https://github.com/nasticmc/apex-hunter/releases/latest/download/Apex-Hunter-AC-plugin.zip)** · **[Android APK](https://github.com/nasticmc/apex-hunter/releases/latest/download/Apex-Hunter-Dash.apk)** · [Release notes](https://github.com/nasticmc/apex-hunter/releases/latest) · [Screenshots](docs/README.md) · [Project plan](plan.md) · [Website](https://nasticmc.github.io/apex-hunter/)

## Assetto Corsa in-game app

1. Close the game. Extract **Apex-Hunter-AC-plugin.zip** into the folder containing `acs.exe`. Merge both `apps` and `content`. The plugin starts its bundled Windows helper automatically.
2. Enable **ApexHunter** in **Options → General → UI Modules** or **Content Manager → Settings → Assetto Corsa → Apps**.
3. Start a practice session. Open **Apex Hunter** and **AH Brakes** from the right-hand app bar. Complete a clean flying lap to establish a reference.
4. Open [the dashboard](http://127.0.0.1:8777) on the gaming PC to review a zone in **Engineer**. The dashboard is accessible on your local network by default. [Check access settings](#dashboard-access) before driving on a shared network.

**Upgrading?** Save any changes to `ApexHunter.py` before extracting the new files. Reapply custom settings to the updated script. Saved laps and radio preferences stay in `%APPDATA%\ApexCoach`.

![Simulated layout of the nine Apex Hunter windows](docs/screens/Panels.png)

*Simulated plugin layout with sample telemetry. Test the unsigned app in practice before relying on it in a race.*

Open each window independently from the right-hand app bar. Drag the header to position it and toggle its icon to hide it. The stock HUD stays under your control.

| Window | What it shows |
| --- | --- |
| Apex Hunter | Engineer or priority spotter call, brake timing, delta, fuel and dashboard address |
| AH Pedals | Throttle, brake, clutch, handbrake and centred steering |
| AH Flags | Latest reported flag with a large text label and colour swatches |
| AH Dash | Reference gear, learned shift lights, relative grip load and race strategy hints |
| AH Pace | Adaptive speed cue and the next 110 m of your reference lap |
| AH Brakes | Countdown to the personal-best brake marker, live input in coral and best-lap input in blue at the same track position |
| AH Laps | Lap number, current, last and session best times, plus delta to your coaching reference |
| AH Car | Speed, gear, RPM, shift bar, fuel, estimated range and tyre core temperatures in FL/FR then RL/RR order |
| AH Radar | Your car in lime, facing up, with other cars within 15 m in blue. Amber indicates potential side overlap (0.8–5 m laterally and up to 5 m longitudinally). Rings are 5 m apart. |

## Review saved laps without starting Assetto Corsa

In the development build, double-click `apps\python\ApexHunter\ApexHunter.exe` or run it with `--review`. Use the same Windows account as your driving sessions. The local browser opens **History**. Choose a car, layout and session, then select **Replay** to compare traces or **Export** to save the lap.

Review mode reads your usual archive without starting the radio or simulator feed. It listens only on your PC, on a separate port. **Stop review** shuts it down. Closing the tab allows it to time out after 15 minutes without requests. The in-game plugin continues to launch in live mode.

## Android dashboard

Install **Apex-Hunter-Dash.apk** and enter the PC address shown in game. The app connects over local HTTP with no certificate setup. Alternatively, open the pit wall on your phone and tap **Dash**. Choose six instruments, save a layout and enter full screen. For APK installation, signing notes and browser PWA setup, see [Android setup](docs/ANDROID.md).

![Dashboard preview with demo telemetry](docs/screens/Dash.png)

## Driver intelligence

Start with **AH Dash** and **AH Flags** in the app bar. Each window can be hidden independently. The flag panel mirrors the simulator feed. Always follow the game’s race control messages.

- **Live** shows the reference corner gear and learns shift RPM from repeatable full-throttle upshifts. The grip percentage compares your combined acceleration with previous high loads at similar speeds. It can exceed 100%.
- **Engineer** shows your latest corner report. Compare the braking point, pedal peak, minimum speed, throttle pickup and exit with the quicker trace.
- **Strategy** lists [vehicle readings](docs/VEHICLE.md) in front-left, front-right, rear-left, rear-right order. The [race outlook](race.md#reading-the-live-race-estimates) estimates stop windows and pace loss. Select Race or Endurance mode for extra calls.
- **Garage** tracks [driving habits](docs/DRIVER.md) from completed clean laps. Use the sample counts to decide which patterns to practise.

## Reading the pace line

Open **AH Pace** from the app bar or follow the same strip on **Live**. The raised left block is your current instruction. Each step to the right previews another 10 m of the coaching reference. Grey blocks extend beyond the recorded lap. The signed number compares your speed with the reference in km/h.

- **Green · SEND IT** — The reference driver used at least 80% throttle and your speed is close to or below theirs. Build power as grip allows.
- **Yellow · MAINTAIN** — Balance the car, lift if needed and prepare for the next change.
- **Red · BRAKE** — The reference is braking, or your extra speed calls for an earlier stop. A consistent braking model converts excess kinetic energy into up to 35 m of extra stopping distance.

The strip follows progress around the circuit. It does not draw a path on the road or judge your lateral position. Standby suppresses cues for invalid laps, pits, reported caution flags, spotter overlap or incompatible conditions. The feed can miss hazards. Follow flags and check traffic before accelerating.

## Reading the brake guide

| Display | What to look for |
| --- | --- |
| Countdown | Metres and estimated seconds to your personal-best brake marker. A plus sign means you have passed it. |
| Coral and blue bars | Compare live brake input with your personal best at the same track position. |
| Fast zone | Brake point measured from the start line and peak pedal input from your quickest comparable zone. This can come from a slower overall lap. |
| Estimate | After three consistent stops, the engineer can adjust the suggested marker by up to 5 m for your approach speed. |

For example, **Fast zone 482 m / 91% peak** means you started braking 482 m into the lap and reached 91% pedal input during that stop. Build pressure progressively and check exit speed before changing markers. The game reports pedal input rather than physical pedal force.

**Brake timing** appears for three seconds in the engineer window and Live dashboard. The first application reaching 15% brake within a zone is compared with your active personal reference, independent of the ghost. Differences under 6 m read ON MARK. Larger differences show EARLY or LATE with the distance. This measures timing, not a safe limit. Use the engineer’s advice alongside it. The cue waits for a valid lap with comparable grip and tyres.

[How predictions work](docs/COACHING.md) · [Driving drills](dynamics.md) · [Race strategy](race.md)

## Voice and controls

Windows speech defaults on for new installations. To hear a radio check, open **Settings**, check **Speak through Windows** and select **Save radio**. To use browser speech, uncheck Windows speech, save and click **Enable voice**. Keep the browser tab awake for browser speech.

**Extra inputs** depend on the channels exposed by your game. N/A means unavailable. To use a Windows controller axis directly, edit `AXES` in ApexHunter.py and restart the game. For example, `AXES = {"handbrake": (1, 0, 0, 65535), "clutch": (0, 2, 65535, 0)}`. Each tuple specifies the zero-based Windows joystick ID, axis (X/Y/Z/R/U/V are 0–5), released reading and fully pressed reading. For `"steering"` use the readings at left and right lock. Verify polarity and range while parked. Raw controller readings bypass game calibration.

**Radar** uses wheel contact positions and nearby car centres sampled about ten times per second. It omits pit and disconnected cars when those flags are available, and filters out large elevation differences. Markers show relative positions, not exact vehicle footprints. NO DATA means the feed or orientation is unavailable. Always check mirrors and leave space.

## Dashboard access

The plugin listens on **0.0.0.0:8777** by default. Open http://127.0.0.1:8777 on the gaming PC. On a phone or tablet on the same network, use the PC's Wi-Fi or Ethernet IPv4 address, for example http://192.168.1.20:8777. If the displayed address belongs to a VPN or virtual adapter, use the address listed by ipconfig for the active LAN adapter.

HTTP is unencrypted. By default anyone who can reach the port can see telemetry, lap history, notes and driver statistics. Set the Windows environment variable `APEX_HUNTER_PASSWORD` before starting the app or game to require the username `hunter` and this password on remote devices. Use a unique password. Import, settings writes and garage edits require the local dashboard on the gaming PC. Limit Windows Firewall access to trusted private networks and avoid port forwarding. For PC-only use, set BIND to "127.0.0.1" in ApexHunter.py. Change PORT in the same file to use another port. Restart the game after editing.

## Pit wall

- **Live** shows current position on your learned reference line, braking markers, acceleration and traffic. Rings indicate acceleration in g. They do not represent a fixed maximum grip limit.
- **Engineer** offers seven [drills](dynamics.md). Choose a zone in the braking model, type a corner name for that braking marker, select a training mode and apply it to the radio. Labels follow a car and layout within about 20 m of the saved marker. They are user-defined because each car can combine turns differently. The overlay and voice share the latest call.
- **Strategy** combines fuel use, tyre wear and damage with [plugin traffic estimates](race.md). Spotter calls depend on fresh opponent positions. Check mirrors even when the engineer says clear.
- **Replay** loads two completed laps for the same car and layout, including shared laps. Choose Load, then seek via the timeline, track map, telemetry plot or zone buttons. Traces align by distance. Positive time means the driven lap is slower. Heat colours show approximate local losses or gains and line separation. The driving advice stored with each lap belongs to the original comparison.
- **Library** ranks compatible reference laps and lets you select a live comparison.
- **History** groups your accepted laps into sessions. Choose a car and layout for personal records, weekly or monthly progress, and session statistics. Export a lap as JSON for a friend or import one as a comparison. See [recording and recovery](HISTORY.md) for storage and limitations.
- **Garage** keeps setup notes by car and layout. Repeated handling patterns unlock experiments. The app never edits car setup files.
- **Settings** controls radio verbosity, delivery and Windows speech. Enable one speech output to avoid duplicates. Windows speech uses Windows PowerShell and System.Speech in the background. Browser commands via Ask engineer require an available recognition provider, microphone permission and usually localhost. Recognition may send audio to that provider. Core coaching and data storage work offline.

## Compare against a shared lap

1. On the gaming PC, open **Library**. The active car, circuit layout and length determine which saved laps appear.
2. Pick a saved lap, or use **Choose JSON or CSV** to load a lap you have permission to use. For [CSV](CSV.md), confirm the exact combination and length in metres. For Apex Hunter JSON, the file supplies the combination.
3. Choose **Compare** to review your most recent other driven lap against that target, or **Use ghost** to follow the target in Live. Positive time delta means you are behind. Blue marks the ghost's approximate progress on the reference path. **Stop ghost** clears it.
4. For a specific pair, choose **Replay**, select both laps and press **Load**. Click a chart or map to jump to a corner. Imported laps never replace personal records.

![Lap comparison in Replay](docs/screens/Replay.png)

The [optional community catalogue](CATALOG.md) accepts authorised laps via a trusted HTTPS manifest. The repository includes a [contribution guide](catalog/README.md) and a synthetic test file. The production manifest starts empty. Driver labels are supplied by contributors. No professional telemetry subscription or verified professional laps are bundled.

## Troubleshooting and removal

- **Waiting for telemetry** — Check that you are driving in the original Assetto Corsa under the same Windows account. Menus and replays do not supply live driving data. Check the game’s Python log if the app fails to load.
- **Port conflict** — Close other Apex Hunter instances or change `PORT` in `apps/python/ApexHunter/ApexHunter.py` and restart the game.
- **Removal** — Close the game. Delete only `apps/python/ApexHunter` and its ON/OFF icons in `content/gui/icons` for Apex Hunter, AH Brakes, AH Pedals, AH Laps, AH Car and AH Radar. Your saved data stays in `%APPDATA%\ApexCoach`.

[History and backups](HISTORY.md) · [Building from source](docs/BUILD.md)
