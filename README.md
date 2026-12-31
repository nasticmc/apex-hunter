<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/apex-hunter-dark.svg">
  <img alt="Apex Hunter" src="docs/apex-hunter-light.svg" width="370">
</picture>

# Race engineer for Assetto Corsa

Apex Hunter reads live telemetry on a Windows gaming PC. Compare a lap with your own best or a shared reference, review where the gap opened, and practise one change at a time. Designed for the original Assetto Corsa. The live timing, audio and opponent feeds still need validation in the game.

[Installation](HISTORY.md) · [Screenshots](docs/README.md) · [Driving drills](dynamics.md) · [Race strategy](race.md) · [Ghost guide](GHOST.md)

![Apex Hunter live dashboard with synthetic demo data](docs/screens/Live.png)

## First drive

1. [Install the plugin](#assetto-corsa-in-game-app) and start a session. Assetto Corsa starts the telemetry engine automatically.
2. Open **http://127.0.0.1:8777** on the gaming PC. Select a browser or Windows voice. For live driving, leave the pits and record a complete clean flying lap.
3. Use **Engineer** to review a zone, then try one small adjustment on a clear practice lap. Your braking model needs three comparable stops in that zone.

## Compare against a shared lap

1. On the gaming PC, open **Library**. The active car, circuit layout and length determine which saved laps appear.
2. Pick a saved lap, or use **Choose JSON or CSV** to load a lap you have permission to use. For [CSV](CSV.md), confirm the exact combination and length in metres. For Apex Hunter JSON, the file supplies the combination.
3. Choose **Compare** to review your most recent other driven lap against that target, or **Use ghost** to follow the target in Live. Positive time delta means you are behind. Blue marks the ghost's approximate progress on the reference path. **Stop ghost** clears it.
4. For a specific pair, choose **Replay**, select both laps and press **Load**. Click a chart or map to jump to a corner. Imported laps never replace personal records.

![Lap comparison in Replay](docs/screens/Replay.png)

The [optional community catalogue](CATALOG.md) accepts authorised laps via a trusted HTTPS manifest. The repository includes a [contribution guide](catalog/README.md) and a synthetic test file. The production manifest starts empty. Driver labels are supplied by contributors. No professional telemetry subscription or verified professional laps are bundled.

## Pit wall

- **Live** shows current position on your learned reference line, braking markers, acceleration and traffic. Rings indicate acceleration in g. They do not represent a fixed maximum grip limit.
- **Engineer** offers seven [drills](dynamics.md). Choose a zone in the braking model, type a corner name for that braking marker, select a training mode and apply it to the radio. Labels follow a car and layout within about 20 m of the saved marker. They are user-defined because each car can combine turns differently. The overlay and voice share the latest call.
- **Strategy** combines fuel use, tyre wear and damage with [plugin traffic estimates](race.md). Spotter calls depend on fresh opponent positions. Check mirrors even when the engineer says clear.
- **Replay** loads two completed laps for the same car and layout, including shared laps. Choose Load, then seek via the timeline, track map, telemetry plot or zone buttons. Traces align by distance. Positive time means the driven lap is slower. Heat colours show approximate local losses or gains and line separation. The driving advice stored with each lap belongs to the original comparison.
- **Library** ranks compatible reference laps and lets you select a live comparison.
- **History** groups your accepted laps into sessions. Choose a car and layout for personal records, weekly or monthly progress, and session statistics. Export a lap as JSON for a friend or import one as a comparison. See [recording and recovery](HISTORY.md) for storage and limitations.
- **Garage** keeps setup notes by car and layout. Repeated handling patterns unlock experiments. The app never edits car setup files.
- **Settings** controls radio verbosity, delivery and Windows speech. Enable one speech output to avoid duplicates. Windows speech uses Windows PowerShell and System.Speech in the background. Browser commands via Ask engineer require an available recognition provider, microphone permission and usually localhost. Recognition may send audio to that provider. Core coaching and data storage work offline.


## Assetto Corsa in-game app

1. Close the original Assetto Corsa and any previous Apex Hunter instance. Extract the plugin ZIP and merge its **apps** and **content** folders into the **assettocorsa** game directory. Check that both ApexHunter.py and ApexHunter.exe are under `assettocorsa/apps/python/ApexHunter/`. The executable is an unsigned Go helper.
2. Enable **ApexHunter** under Options → General → UI Modules, or Content Manager → Settings → Assetto Corsa → Apps. Start a driving session and select **Apex Hunter** from the right-hand app bar.
3. The Python app launches the background telemetry engine. The overlay shows status, lap delta, fuel, the latest coaching message and a dashboard address. The engine exits with the game process. Hiding the overlay leaves the engine running. Windows speech defaults on for new setups. Saved voice preferences take priority. In Settings, check **Speak through Windows** and click **Save radio** for a radio check. To use browser speech instead, uncheck it, save and click **Enable voice**.
4. If the overlay reports a port conflict, stop the other instance or change PORT in ApexHunter.py and restart the game. If it stays on Waiting, check the installed files and AC's Python log. To uninstall, close the game and remove the ApexHunter app folder and its ON/OFF icons in `content/gui/icons` (Apex Hunter, AH Car, AH Laps, AH Pedals, AH Brakes and AH Radar).

![Simulated in-game windows](docs/screens/Panels.png)

Open each window independently from the right-hand app bar. Drag the header to position it and toggle its icon to hide it. The stock HUD stays under your control.

| Window | What it shows |
| --- | --- |
| Apex Hunter | Engineer or priority spotter call, brake timing, delta, fuel and dashboard address |
| AH Pedals | Throttle, brake, clutch, handbrake and centred steering |
| AH Brakes | Countdown to the personal-best brake marker, live input in coral and best-lap input in blue at the same track position |
| AH Laps | Lap number, current, last and session best times, plus delta to your coaching reference |
| AH Car | Speed, gear, RPM, shift bar, fuel, estimated range and tyre core temperatures in FL/FR then RL/RR order |
| AH Radar | Your car in lime, facing up, with other cars within 15 m in blue. Amber indicates potential side overlap (0.8–5 m laterally and up to 5 m longitudinally). Rings are 5 m apart. |

**AH Brakes** counts down in metres and seconds at current speed. A plus sign shows distance past the marker. The bottom line shows the quickest comparable zone from the coaching reference and up to six recent clean laps. Its marker is measured from the start line. The pressure figure is peak pedal input before minimum speed, not physical brake force. The fastest zone may come from a slower lap. With three consistent stops and comparable conditions, the estimate adjusts that marker by up to 5 m for approach speed. Treat estimates as practice guidance. The countdown and blue bar always use the personal best.

**Extra inputs** depend on the channels exposed by your game. N/A means unavailable. To use a Windows controller axis directly, edit `AXES` in ApexHunter.py and restart the game. For example, `AXES = {"handbrake": (1, 0, 0, 65535), "clutch": (0, 2, 65535, 0)}`. Each tuple specifies the zero-based Windows joystick ID, axis (X/Y/Z/R/U/V are 0–5), released reading and fully pressed reading. For `"steering"` use the readings at left and right lock. Verify polarity and range while parked. Raw controller readings bypass game calibration.

**Brake timing** appears for three seconds in the engineer window and Live dashboard. The first application reaching 15% brake within a zone is compared with your active personal reference, independent of the ghost. Differences under 6 m read ON MARK. Larger differences show EARLY or LATE with the distance. This measures timing, not a safe limit. Use the engineer’s advice alongside it. The cue waits for a valid lap with comparable grip and tyres.

**Radar** uses wheel contact positions and nearby car centres sampled about ten times per second. It omits pit and disconnected cars when those flags are available, and filters out large elevation differences. Markers show relative positions, not exact vehicle footprints. NO DATA means the feed or orientation is unavailable. Always check mirrors and leave space.

## Dashboard access

The plugin listens on **0.0.0.0:8777** by default. Open http://127.0.0.1:8777 on the gaming PC. On a phone or tablet on the same network, use the PC's Wi-Fi or Ethernet IPv4 address, for example http://192.168.1.20:8777. If the displayed address belongs to a VPN or virtual adapter, use the address listed by ipconfig for the active LAN adapter.

HTTP is unencrypted. By default anyone who can reach the port can see telemetry, lap history, notes and driver statistics. Set the Windows environment variable `APEX_HUNTER_PASSWORD` before starting the app or game to require the username `hunter` and this password on remote devices. Use a unique password. Import, settings writes and garage edits require the local dashboard on the gaming PC. Limit Windows Firewall access to trusted private networks and avoid port forwarding. For PC-only use, set BIND to "127.0.0.1" in ApexHunter.py. Change PORT in the same file to use another port. Restart the game after editing.

## Driving with the plugin

1. Enable voice and listen for the radio check. If using browser speech, keep the tab open and exempt it from sleeping tabs.
2. After a clean flying lap, watch for the reference time, braking zones and delta. Positive seconds mean time lost. Previous lap shows the last accepted comparison. Zone numbers follow braking events.
3. Exit Assetto Corsa to stop the engine. Clean laps are saved as CSV files in `%APPDATA%\ApexCoach`. Pedals run from 0 to 1. JSON files hold the fastest trace per layout and car. Move the reference files elsewhere while closed to relearn references.

## What the advice means

Apex reads AC's three local shared memory pages at up to 50 Hz. It uses the simulator's normalized spline distance, layout ID, track length and car model. No per-car or per-track files are required. It expects repeated timed laps with a normal start/finish crossing. Point-to-point stages, drag runs, drift and open practice areas without lap timing are unsupported. Live compatibility across Kunos content needs in-game validation.

Pit visits, penalties, more than two tyres off track, large telemetry gaps and position jumps disqualify the trace. Pause or reconnect may require a fresh lap. This is an estimate of lap validity. Lap times use sampled timestamps and may differ slightly from official timing.

A reference brake application above 15% followed by at least 18 km/h of speed loss defines a zone. Nearby applications can merge. The comparison runs from up to 70 m before the marker through approximately 85 m after the speed minimum, clipped at the next zone or lap boundary. Zones spanning the finish line may be incomplete. A missed marker warning requires excess speed and no detected braking. On exit, a loss of at least 0.09 s with similar approach speed and at least 6 m of marker difference can trigger a suggested 3–5 m adjustment towards your reference. These are experiments for the next lap. Time differences include line and throttle effects. The tool cannot infer the absolute grip limit or account for traffic, setups, fuel or tyre changes. Practise changes in clear conditions first.

If waiting persists, confirm original AC is running on this PC in live driving mode, not replay or menus. Check both programs run under the same Windows account. No support for ACC, EVO or consoles.

## Source

With Go 1.24.4 or later and Python 3, run these commands from the repository root in a POSIX shell.

```sh
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o apps/python/ApexHunter/ApexHunter.exe .
python3 tools/stage_plugin.py
(cd dist/Apex-Hunter-AC-plugin && zip -qr ../Apex-Hunter-AC-plugin.zip apps content)
```

For a synthetic dashboard session without Assetto Corsa, run `go run . --demo` from source. Demo laps and notes are temporary.

Shared memory field reference https://github.com/mdjarv/assettocorsasharedmemory

## Braking model and consistency

The original reference coaching above applies during calibration. The dashboard uses the most recent six accepted laps in this session. Your fastest reference persists, while the model recalibrates on restart or a profile change. The demo preloads three synthetic laps.

Select a braking zone and compare the marker distances measured from the start line. Before the exit, the estimate uses the reference entry speed. After the exit, it uses your observed brake-onset speed. Use the Previous lap button to review a completed comparison and the model available at that time.

Each zone needs three comparable stops. The target is the reference speed minimum at its recorded position. With speeds in m/s and spline distance in metres, effective deceleration is (entry speed squared − minimum speed squared) / (2 × distance). The median deceleration predicts the distance needed to reach the target from a given entry speed. This average includes braking, drag, gradients and release. It cannot predict maximum tyre grip or separate these effects. The model filters stops differing by over 12 km/h at entry, 10 km/h at minimum speed or 35 m at the minimum. It withholds a prediction when the deceleration range exceeds 25% of the median. Model-based changes are capped at 3 m later or 5 m earlier, after measurable time loss. Test in practice before using in races.

Practice drill
1. Start with the suggested focus zone. Choose a permanent trackside cue.
2. Check the last three comparable brake positions. The target is a maximum difference of 5 m. Spread elsewhere on the dashboard means maximum minus minimum across the available sample, up to six laps.
3. Check zone time and exit speed as well. Repeating a slow line can produce a tight spread. Coasting counts time from the reference marker to the zone end with both pedals below 5%. Some coasting is intentional.
4. Change one thing at a time. The model cannot see nearby traffic, flags, tyre wear or setup changes. Treat distances as approximate and never as real-time braking commands.

## Analysing a stint

Current references use separate v3-*.json files so older V2 records remain intact. The live dashboard updates in a browser. Keep the game running, enable voice and select Previous lap for an uninterrupted review. Zone labels refer to brake events in lap order.

- Line and brake release. Select a zone after the exit. The green and grey traces show pedal application against distance. The blue trace shows horizontal displacement from the reference, measured perpendicular to its direction at matching spline positions. The peak curvature shift approximates where the path turns most sharply. Positive means later. This can be misleading in a chicane and does not locate the kerb or the geometric apex. Trail time counts brake over 5% with absolute steering input above 0.08. Steering calibration varies by car.
- Conditions. The model matches compound, mean core temperature within 10 °C and track grip within 2.5 percentage points. A recent compatible lap can temporarily replace the outright best as the working reference. Changed conditions can suppress marker advice. These are empirical filters. No absolute friction coefficient or optimal temperature is assumed.
- Theoretical best. After two accepted laps the tool sums fastest braking zones and intervening stretches from the reference and six recent laps. Adjacent sections may have incompatible speeds or conditions. Treat this as an optimistic estimate.
- Voice. After losing at least 0.09 s in a zone on the previous accepted lap, expect a brief cue about 4–5 seconds before the marker if speed and spacing allow. The estimate uses current speed. Audio may be interrupted by newer calls.
- Fuel. The median of up to five recent clean lap burns gives remaining range. For a known lap count the plan allows one reserve lap and counts the unfinished portion of this lap. Fuel to add is the total shortfall. Account for tank capacity, additional stops, mandatory windows, timed races and changing pace yourself. Check the simulator before committing to a strategy.
- Profile. Percentages cover comparison stops across all car and layout combinations saved locally in driver.json. Early and late mean over 6 m from reference, slow exit means over 4 km/h slower and long coast means over 0.3 s. Categories overlap. Move driver.json out of the folder with Apex closed to reset.

## Automated Windows builds

GitHub Actions tests and packages the Windows x64 plugin on pushes to `main` and manual runs only. Open **Actions → Windows build**, choose a successful run and download **Apex-Hunter-AC-plugin** under Artifacts within 14 days. Extract it directly into the folder containing `acs.exe`.

### Releases

A push to main builds artifacts only. For a versioned release, manually run Windows build on main with an unused release tag such as v4.0.0. Only that explicit input creates a GitHub release with the plugin ZIP. Leave the field blank when manually testing a development branch. The optional update check in Settings contacts GitHub for the latest public release when the page opens. Download and installation remain manual.

The app is unsigned. Synthetic data, unit tests and mocked game APIs cannot validate actual game compatibility. Test a practice session before relying on any guidance in a race.
