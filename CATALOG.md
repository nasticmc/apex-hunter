# Optional reference catalog

The catalog is off by default. No telemetry is uploaded. To use one, choose a trusted, directly accessible HTTPS manifest. Set the environment variable before starting the engine. For example, this PowerShell command selects the project’s development catalogue. It starts empty. Replace the address to use another compatible collection.

```powershell
$env:APEX_HUNTER_CATALOG = 'https://raw.githubusercontent.com/nasticmc/apex-hunter/dev/catalog/manifest.json'
.\Apex.exe
```

For the game plugin set the variable in Windows user environment settings and restart the launcher and game. Remove it and restart to disable the catalog. URLs must work without cookies, query strings, credentials or redirects. A private GitHub repository usually requires authentication and cannot serve as the direct source.

From the gaming PC's loopback dashboard, refresh the catalog and select a lap to import. Loading the list reads only the local cache. Refresh downloads the manifest and import downloads the selected lap if the same file is not already in history. The host receives normal HTTP request information including your IP and the requested file. A failed refresh keeps the last valid manifest. Downloaded laps remain usable offline in History, marked as imports and excluded from personal records. The demo keeps the cache in memory only.

The SQLite cache is keyed by manifest URL. A matching SHA-256 digest, car/layout name, track length, duration and valid telemetry are required before insertion. Lap times come from the final telemetry sample. Driver names are publisher-supplied aliases. Use the [contribution guide](catalog/README.md) for publishing or hosting a test catalog.

## Local API

- `GET /catalog` returns Configured, Updated and Entries without contacting a remote server.
- `POST /catalog` with `{}` requests a refresh. `POST /catalog/import` with `{"ID":"example"}` imports one cached manifest entry and returns a lap summary.
- Writes require a loopback connection, same-origin browser request and JSON content type.
