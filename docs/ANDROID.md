# Android driving dashboard

![Race dashboard with synthetic telemetry](screens/Dash.png)

## Android app · no HTTPS required

![Bundled app dashboard with demo data](screens/AndroidAPK.png)

1. Install **Apex-Hunter-Dash.apk** on Android 8 or later with an up-to-date Android System WebView. Use a trusted build. If asked, allow installation for the browser or file manager temporarily. The v0.3.0 PC plugin is compatible. Its release predates the APK.
2. Start a session on the gaming PC. Place both devices on the same trusted private network. Allow TCP port 8777 through Windows Firewall on private networks.
3. Launch **AH Dash**. Enter the PC's private IPv4 address from the in-game panel, for example `192.168.1.20:8777`. Tap **Connect**. The port defaults to 8777. The app accepts private addresses in 10/8, 172.16–31 or 192.168/16.
4. Tap **Layout** to configure the display. Tap the AH logo or **Connect** to change the address or re-enter your optional plugin password.

The app bundles its own interface, reads only telemetry and reconnects automatically. It stores the PC address and layout. The password stays in memory and must be re-entered after the process closes. HTTP sends telemetry and passwords in clear text. Use a unique password and a trusted network. Never forward the telemetry port to the internet.

**Updating test builds** — If the signing key changes, uninstall the older APK first. This resets the app's saved address and layout. PC lap history is unaffected. See [signing updates](BUILD.md#signing-updates).

## Browser alternative over Wi-Fi

1. Install the [Windows plugin](../README.md#assetto-corsa-in-game-app) and start a driving session. Connect the phone and PC to the same trusted network.
2. Open the address on the in-game Apex Hunter panel in Chrome and tap **Dash**. For example, a PC at `192.168.1.20` serves `http://192.168.1.20:8777/dash/`. Use your PC's IPv4 address. Allow the port on Windows Firewall only on private networks.
3. Rotate the phone, tap **Layout**, choose Race, Practice or Tyres, and assign the six tiles in reading order. Set km/h or mph, pedal bars and screen wake preference. Tap **Save layout**. Use **Full screen** and mount the device before driving.
4. Tap the AH logo for the pit wall. Each browser and address keeps its own saved layout. Changing from HTTP to HTTPS creates a separate layout.

The RPM strip fills relative to the car's rev limit. A learned upshift cue turns the strip red. The pace cue yields to spotter messages. A dash means no valid reading. Relative load compares combined acceleration to previously observed loads at similar speeds. [Portrait example](screens/DashTyres.png)

## Install the browser PWA on Android

Chrome requires a secure context for service workers, installation and wake lock. An ordinary LAN HTTP address supports the live dashboard and manual fullscreen. A home screen shortcut to that HTTP page may still show browser controls.

### Wi-Fi with a trusted certificate

The plugin can serve a second, read-only HTTPS endpoint. Use a PEM certificate trusted by the phone, with the gaming PC's LAN IP in its IP subject alternative names. Reserve that IP on the router. A local CA tool such as mkcert can issue a certificate for a private address. Use a CA you control, keep all private keys on the PC and never bypass a certificate warning.

For example, with mkcert installed, run the following in PowerShell on the gaming PC. Replace the example address first.

```powershell
$ip = '192.168.1.20'
$dir = Join-Path $env:LOCALAPPDATA 'ApexHunterTLS'
New-Item -ItemType Directory -Force -Path $dir
mkcert -cert-file "$dir\dash.pem" -key-file "$dir\dash-key.pem" $ip
[Environment]::SetEnvironmentVariable('APEX_HUNTER_TLS_CERT', "$dir\dash.pem", 'User')
[Environment]::SetEnvironmentVariable('APEX_HUNTER_TLS_KEY', "$dir\dash-key.pem", 'User')
mkcert -CAROOT
```

Only if you trust this CA, transfer its **public** `rootCA.pem` from the printed folder to your phone. Install it under Android security settings → Install a certificate → CA certificate. Android menus vary. Trusting a CA affects more than this app. Never transfer `rootCA-key.pem` or `dash-key.pem`. Managed devices may block this option.

Restart Steam, Content Manager and the game so the plugin inherits the variables. Allow TCP 8778 on your private network. Open `https://192.168.1.20:8778/dash/` with your own PC address. Check that Chrome trusts it. Use **Layout → Install app** when offered, or **Chrome menu → Add to Home screen → Install**. Launch the installed app from its icon. The manifest requests fullscreen and supports both orientations. OS behaviour varies.

The optional port variable is `APEX_HUNTER_TLS_PORT`. Check `%APPDATA%\ApexCoach\https-error.txt` if HTTPS fails to start. Remove both certificate variables and restart the game to disable HTTPS. The existing HTTP service remains on port 8777. Restrict it with your firewall if needed. Both services honour [remote password settings](../README.md#dashboard-access). Never forward these ports to the internet.

### USB alternative for developers

With Android platform tools and an authorised USB debugging connection, run `adb reverse tcp:8777 tcp:8777` on the gaming PC. Open `http://localhost:8777/dash/` in Android Chrome. Chrome treats localhost as a secure context. The connection requires the cable and may need re-establishing after a reboot. Run `adb reverse --remove tcp:8777` and turn off USB debugging when finished.

## Connection loss

The app caches its interface and icons. Telemetry always comes from the running PC. If the feed goes stale, the dashboard clears the instruments and retries. Wake lock depends on browser support, battery settings and the app staying visible.
