# Apex Hunter project plan

[Latest public download](https://github.com/nasticmc/apex-hunter/releases/latest/download/Apex-Hunter-AC-plugin.zip) · [Release history](https://github.com/nasticmc/apex-hunter/releases) · [Setup](README.md)

Use this file when starting a feature or preparing a release. Record the user-visible result, the evidence for it and the remaining checks. A checked development item means implemented and tested locally. Only tagged releases belong in the release history.

## Development and site

- [x] Publish the [project site](https://nasticmc.github.io/apex-hunter/) with download links, a screenshot gallery and setup instructions. [Maintenance](site/README.md)
- [x] Add local session review on `dev`. Verified two stored sample laps, comparison playback and clean shutdown without the simulator.
- [ ] Check launching the review helper from Explorer on Windows alongside an active game session.

## Released

| Version | What shipped |
| --- | --- |
| [v0.4.0](https://github.com/nasticmc/apex-hunter/releases/tag/v0.4.0) | Android APK with direct LAN connection, customizable fullscreen dashboard, browser PWA and dual-asset releases. |
| [v0.3.0](https://github.com/nasticmc/apex-hunter/releases/tag/v0.3.0) | Adaptive pace line, Dash and Flags panels, corner reports, driving habits, vehicle telemetry and race forecasts. |
| [v0.2.0](https://github.com/nasticmc/apex-hunter/releases/tag/v0.2.0) | Predictive braking, fast-zone comparisons, AH Brakes, expanded controller inputs and default Windows speech for fresh installs. |
| [v0.1.0](https://github.com/nasticmc/apex-hunter/releases/tag/v0.1.0) | Single Windows x64 plugin ZIP, engineer, pedals, car, laps and radar windows, LAN dashboard, history, replay, ghost imports and race strategy. |

## v0.4.0 · Android dashboard

- [x] [Android APK](docs/ANDROID.md) with private LAN HTTP, saved server address, session-only password and v0.3.0 fallback. Verified the APK signature, local HTTP client and bundled interface with simulated telemetry.
- [x] CI builds the APK alongside the Windows plugin and attaches both on versioned releases.
- [ ] Configure a persistent release signing key in GitHub Actions and verify an in-place update.
- [ ] Check APK installation and reconnect on a physical Android device with a live game session.

- [x] [Custom dashboard](docs/ANDROID.md) with six instrument slots, presets, pedal bars, speed units and device-local preferences.
- [x] Fullscreen manifest, offline interface, reconnection, wake lock request and optional read-only HTTPS listener. Tested in mobile Chromium emulation and with a local TLS endpoint.
- [ ] Verify installation, rotation, wake lock, authentication and reconnection on a physical Android device over private Wi-Fi.

## v0.3.0 · Driver Intelligence

- [x] **Adaptive pace line** — AH Pace and Live show a speed-aware cue with 110 m of preview. Tested with synthetic telemetry in f023689.
- [x] [**Vehicle telemetry**](docs/VEHICLE.md) — Give drivers tyre, suspension, balance, assist and learned grip feedback. Clearly identify unsupported channels.
- [x] [**Driver coaching**](docs/DRIVER.md) — Compare individual corners, predict gears, improve voice calls and track recurring driving habits across clean laps.
- [x] [**Race strategy**](race.md) — Estimate fuel-saving opportunities, pit timing, tyre pace trends and opponent closing patterns.
- [x] **In-game displays** — Add flags, target gear, shift lights, grip and a compact strategy summary.
- [x] **Pit wall** — Show corner reports, car telemetry, strategy estimates and driver history on desktop and phone.
- [x] **Integration** — Run Go tests, exercise simulated game callbacks and dashboard states, cross-build Windows x64 and verify the staged plugin archive.

### Evidence and limitations

- Go tests and vet passed locally. The Windows amd64 executable and test binary cross-compiled. The archive passed integrity checks with 32 files.
- Simulated callbacks verified [nine windows](docs/screens/Panels.png). Desktop and 390 px browser tests exercised [Live](docs/screens/Live.png), [Engineer](docs/screens/Engineer.png), [Strategy](docs/screens/Strategy.png) and [Garage](docs/screens/Garage.png), including a stale-feed check.
- Grip is relative to historical loads. Tyre life uses a projected 1% pace drop. Rival trends assume a consistent car slot. ABS and TC are raw readings only. Keep these distinctions visible in release notes.

## Outstanding in-game validation

- [ ] Test on the original Assetto Corsa for Windows. Record car, layout, tyre compound and game version with each finding. Start with a road car and a GT car, then a short circuit and a long layout.
- [ ] Check install and upgrade from v0.2.0, window controls, icon visibility, radio priority and saved settings. Confirm session changes clear outdated recommendations.
- [ ] Compare flags, temperatures, pressures, suspension and gear readings against game instruments or logs. Test missing channels and replay transitions.
- [ ] Drive a race with pit stops and traffic. Compare predicted and actual fuel use, tyre pace and gaps. Check that uncertain recommendations stay silent.
- [ ] Check frame times and dashboard responsiveness during a full grid race and a long stint.

## Future candidates

- [ ] **Compatibility matrix** — Publish verified combinations and limitations for Kunos cars, tracks and layouts. Keep untested combinations clearly marked.
- [ ] **Calibration review** — Compare predicted marker, gear and fuel range with the next lap’s measured results. Show error trends by combination.
- [ ] **Session debrief** — Rank three repeatable opportunities by time loss with a replay link and one drill each.
- [ ] **Optional road overlay** — Investigate a CSP-rendered racing line while keeping the stock Python plugin usable independently.
- [ ] **Regression fixtures** — Add consented, anonymised session traces for a pit stop, yellow flag, mixed-grip stint and traffic battle.
