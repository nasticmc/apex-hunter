# Building Apex Hunter

With Go 1.24.4 or later and Python 3, run these commands from the repository root in a POSIX shell.

```sh
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o apps/python/ApexHunter/ApexHunter.exe .
python3 tools/stage_plugin.py
(cd dist/Apex-Hunter-AC-plugin && zip -qr ../Apex-Hunter-AC-plugin.zip apps content)
```

For a synthetic dashboard session without Assetto Corsa, run `go run . --demo` from source. Demo laps and notes are temporary.

Shared memory field reference https://github.com/mdjarv/assettocorsasharedmemory

## Automated builds

GitHub Actions tests and packages the Windows x64 plugin and Android app on pushes to `main` and manual runs only. Open **Actions → Windows build**, choose a successful run and download **Apex-Hunter-AC-plugin** or **Apex-Hunter-Android** under Artifacts within 14 days. Extract it directly into the folder containing `acs.exe`.

### Releases

A push to main builds artifacts only. For a versioned release, manually run Windows build on main with an unused release tag such as v0.4.0. Only that explicit input creates a GitHub release with the plugin ZIP and **Apex-Hunter-Dash.apk**. Leave the field blank when manually testing a development branch. The optional update check in Settings contacts GitHub for the latest public release when the page opens. Download and installation remain manual.

The Windows helper is unsigned. Synthetic data, unit tests and mocked game APIs cannot validate actual game compatibility. Test a practice session before relying on any guidance in a race.

## Android APK

The Android job runs alongside Windows on pushes to main and on manual runs. It builds the Java activity, bundles the dashboard, aligns the APK and verifies the signature. The publish job requires both builds. Actions wraps the APK in an artifact ZIP. A versioned release attaches the installable APK directly.

To build locally, use Linux, JDK 17, Android SDK Platform 35, Build Tools 35.0.0, OpenSSL and zip. Set `ANDROID_HOME`, then run `bash android/build.sh dev`. The file is `dist/Apex-Hunter-Dash.apk`. Version codes use Unix time in seconds.

### Signing updates

A temporary key is generated for development builds and for releases without signing secrets. Android will reject an in-place update signed with a different key. Uninstall the previous app first, which also removes local settings. For consistent signing across public releases, configure these two GitHub Actions secrets on the repository before publishing. Do not commit private keys.

1. Create a dedicated PKCS12 keystore on a trusted computer with one signing entry. Use the same strong password for the store and key. Keep a secure backup. Losing it prevents in-place updates.
2. With GitHub CLI authenticated as an administrator, run these commands in Bash outside your checkout. The second secret command prompts for the password.

```bash
keytool -genkeypair -keystore ah-dash.p12 -storetype PKCS12 -alias dash \
  -keyalg RSA -keysize 3072 -validity 10000 -dname 'CN=Apex Hunter'
base64 < ah-dash.p12 | tr -d '\n' | gh secret set AH_KEYSTORE_BASE64 -R nasticmc/apex-hunter
gh secret set AH_KEYSTORE_PASSWORD -R nasticmc/apex-hunter
```

The build uses saved signing credentials only on main. Check the signer certificate SHA-256 fingerprint in the build log before distributing an update.
