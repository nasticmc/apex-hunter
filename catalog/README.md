# Contribute a reference lap

The default [manifest](manifest.json) starts empty. [example.json](example.json) contains one synthetic test entry and is independent of the real list. The [schema](schema.json) describes version 1.

1. Drive a clean lap and download your own lap JSON from History. Share only laps you have permission to publish. Review the export before sharing. It can include timestamps, setup data and telemetry. Only `Name`, `Length` and `Samples` are needed.
2. Put the exact bytes in `laps/<slug>.json` under this directory. Use ASCII letters, numbers, underscores and hyphens. Do not exceed 32 MiB. Use a new file name for each revision.
3. In this directory run the following in PowerShell, replacing the file name. Use a public driver alias and unique ID.

   ```powershell
   $file = 'laps/my-lap.json'
   $lap = Get-Content -Raw -Encoding UTF8 $file | ConvertFrom-Json
   [ordered]@{
     ID = 'my-lap'
     Driver = 'Driver alias'
     Name = $lap.Name
     Length = $lap.Length
     Seconds = $lap.Samples[-1].T
     Description = 'Tyre compound, conditions and setup notes'
     File = $file
     SHA256 = (Get-FileHash $file -Algorithm SHA256).Hash.ToLowerInvariant()
   } | ConvertTo-Json
   ```
4. Add the resulting object to the `Entries` array in manifest.json. Keep the manifest below 2 MiB with at most 5,000 entries. Save UTF-8 without BOM. The client counts string limits in UTF-8 bytes. Run `go test -run TestCatalogFiles` from the repository root before submitting a pull request.
5. Reviewers should check driver consent, trace validity, provenance and car/layout information. Publish the files and manifest together over HTTPS with their relative paths intact. A correct hash verifies byte integrity, not that a lap was driven legitimately.
