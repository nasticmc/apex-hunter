# Single-lap CSV import

Export one complete timed lap as a text table. Choose the matching car and layout and provide the track length in metres. Use Apex Hunter CSV or an SRT or MoTeC text export that exposes these channels.

| Channel | Examples | Accepted units |
| --- | --- | --- |
| Distance | Lap Distance, Distance, distance_m, Normalized Car Position | m by default, km, ft, mi, %, normalized fraction |
| Time | Lap Time, Time, Session Time, time_s | s by default, ms, minutes and seconds, hours and minutes and seconds |
| Speed | Ground Speed, Car Speed, Vehicle Speed, speed_kmh | km/h by default, mph, m/s |
| Brake | Brake, Brake Pos, Brake Pedal | fraction or % |
| Throttle | Throttle, Throttle Pos, Gas | fraction or % |

Header order and case do not matter. Units can follow a channel in brackets, parentheses or a separate row. For example, a MoTeC text export might start with this table after the file metadata.

```csv
"Time","Distance","Ground Speed","Brake Pos","Throttle Pos"
"s","m","km/h","%","%"
0.000,0.0,180,0,100
0.020,1.0,180,0,100
```

Use commas, semicolons or tabs, with decimal points or decimal commas. Quote decimal commas when using comma delimiters. Unlabelled pedals with a maximum over 1 are interpreted as percentages. Use explicit percentage units for low-input laps. Brake pressure in bar or psi cannot substitute for brake position. Numeric session timestamps starting above two seconds are shifted to start at zero. Duplicate distances retain the last sample. Include at least 51 distinct distance samples and start and finish within 18 m of the lap boundaries. Imports support up to 32 MiB and 120,000 distinct samples.

The importer reads optional numeric world X/Z coordinates, steering, gear, RPM, fuel, core temperatures, grip and G-force channels when available. Keep positions in metres and fuel in litres. Missing optional signals default to zero. Map overlays need matching track coordinates. For a full-fidelity exchange between Apex installations, use JSON. Binary MoTeC LD files and native session databases require conversion to text in the original application.
