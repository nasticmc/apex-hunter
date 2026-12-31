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

## Automated Windows builds

GitHub Actions tests and packages the Windows x64 plugin on pushes to `main` and manual runs only. Open **Actions → Windows build**, choose a successful run and download **Apex-Hunter-AC-plugin** under Artifacts within 14 days. Extract it directly into the folder containing `acs.exe`.

### Releases

A push to main builds artifacts only. For a versioned release, manually run Windows build on main with an unused release tag such as v0.3.0. Only that explicit input creates a GitHub release with the plugin ZIP. Leave the field blank when manually testing a development branch. The optional update check in Settings contacts GitHub for the latest public release when the page opens. Download and installation remain manual.

The app is unsigned. Synthetic data, unit tests and mocked game APIs cannot validate actual game compatibility. Test a practice session before relying on any guidance in a race.
