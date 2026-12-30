# Apex Coach | Assetto Corsa (original PC edition)

Extract the ZIP to a folder on your Windows x64 gaming PC. No installer, Python, game plug-in or admin access required. This is an unsigned development build.

1. Run Demo.cmd for a synthetic four-zone session. The demo runs faster than real time and never saves laps. Close the console to stop.
2. Run Apex.exe for live use. Leave the console open. The default browser opens a dashboard on this PC only. If necessary copy the address from the console into Edge or Chrome.
3. Select Enable voice and listen for the radio check. Use a local English browser voice if available. Keep the tab open and exempt it from sleeping tabs. Background throttling or speech availability can delay or suppress calls.
4. Drive out of the pits, cross the line and complete a clean flying lap. On the next lap watch for the reference time, braking zones and delta. Positive seconds mean time lost. Previous lap shows the last accepted comparison. Zone numbers follow braking events, not official corner numbers.
5. Close the console to disconnect. Completed clean laps are CSV files in %APPDATA%\ApexCoach. Pedals run from 0 to 1. JSON files hold the fastest trace per layout and car. Move the JSON files elsewhere while closed to relearn references. CSV files accumulate until you remove them.

## What the advice means

Apex reads AC's three local shared memory pages at up to 50 Hz. It uses the simulator's normalized spline distance, layout ID, track length and car model. No per-car or per-track files are required. It expects repeated timed laps with a normal start/finish crossing. Point-to-point stages, drag runs, drift and open practice areas without lap timing are unsupported. Live compatibility across Kunos content needs in-game validation.

Pit visits, penalties, more than two tyres off track, large telemetry gaps and position jumps disqualify the trace. Pause or reconnect may require a fresh lap. This is an estimate of lap validity. Lap times use sampled timestamps and may differ slightly from official timing.

A reference brake application above 15% followed by at least 18 km/h of speed loss defines a zone. Nearby applications can merge. The comparison runs from up to 70 m before the marker through approximately 85 m after the speed minimum, clipped at the next zone or lap boundary. Zones spanning the finish line may be incomplete. A missed marker warning requires excess speed and no detected braking. On exit, a loss of at least 0.09 s with similar approach speed and at least 6 m of marker difference can trigger a suggested 3–5 m adjustment towards your reference. These are experiments for the next lap. Time differences include line and throttle effects. The tool cannot infer the absolute grip limit or account for traffic, setups, fuel or tyre changes. Practise changes in clear conditions first.

If waiting persists, confirm original AC is running on this PC in live driving mode, not replay or menus. Check both programs run under the same Windows account. No support for ACC, EVO or consoles.

## Source

Go 1.24.4 or later. Run go test ./... then build with GOOS=windows GOARCH=amd64 go build -trimpath -o Apex.exe . from a POSIX shell. Linux supports --demo only. Shared memory field reference https://github.com/mdjarv/assettocorsasharedmemory
