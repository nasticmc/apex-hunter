"""Stage the drop-in Assetto Corsa tree after building the Windows helper."""
from pathlib import Path
from shutil import copyfile

root = Path(__file__).resolve().parents[1]
app = Path("apps/python/ApexHunter")
icons = Path("content/gui/icons")
output = root / "dist" / "Apex-Hunter-AC-plugin"

files = [app / name for name in (
    "ApexHunter.py", "ApexHunter.exe", "icons/Apex Hunter.png",
    "panel.png", "spotter.png", "Car.png", "Laps.png", "Pedals.png", "Radar.png", "Brakes.png", "Pace.png", "Dash.png", "Flags.png",
)]
files += [icons / f"{name}_{state}.png"
          for name in ("Apex Hunter", "AH Car", "AH Laps", "AH Pedals", "AH Radar", "AH Brakes", "AH Pace", "AH Dash", "AH Flags")
          for state in ("ON", "OFF")]

if __name__ == "__main__":
    sources = {path: path for path in files}
    sources[app / "THIRD_PARTY.txt"] = Path("THIRD_PARTY.txt")
    for source in sources.values():
        if not (root / source).stat().st_size:
            raise ValueError(f"Empty plugin file: {source}")
    for path in output.rglob("*"):
        if path.is_file() and path.relative_to(output) not in sources:
            raise ValueError(f"Unexpected file in staging directory: {path}")
    for target, source in sources.items():
        (output / target).parent.mkdir(parents=True, exist_ok=True)
        copyfile(root / source, output / target)
    print(f"Staged {len(sources)} files in {output}")
