# Assetto Corsa embedded Python 3.3
import ac
import acsys
import os
import json
import math
import textwrap
import time

BIND = "0.0.0.0"
PORT = 8777
ROOT = os.path.dirname(os.path.abspath(__file__))
HUD = os.path.join(os.environ["APPDATA"], "ApexCoach", "hud-%d.txt" % os.getpid())
TRAFFIC = os.path.join(os.environ["APPDATA"], "ApexCoach", "traffic-%d.txt" % os.getpid())
traffic_elapsed = 0
traffic_warned = False
elapsed = 0
started = False


WHITE = (0.95, 0.98, 1)
LIME = (0.73, 1, 0.35)
GREY = (0.68, 0.77, 0.82)
GOLD = (1, 0.73, 0.32)
CORAL = (1, 0.55, 0.44)
BLUE = (0.48, 0.8, 1)
labels = {}
app = None
alert = None


def field(name, x, y, width, size, alignment="left", window=None):
    label = ac.addLabel(app if window is None else window, "")
    labels[name] = label
    ac.setSize(label, width, size + 6)
    ac.setPosition(label, x, y)
    ac.setFontSize(label, size)
    ac.setFontAlignment(label, alignment)


def show(name, value, color=WHITE):
    if last_values.get(name) == (value, color):
        return
    last_values[name] = (value, color)
    label = labels[name]
    ac.setFontColor(label, color[0], color[1], color[2], 1)
    ac.setText(label, value)


def display(data):
    global alert, telemetry
    telemetry = data
    dashboard(data)
    guide = data.get("Guide", {})
    pace = guide.get("Pace", {})
    strip = pace.get("Strip", "")
    show("action", pace.get("Action") or "STANDBY", COLORS.get(strip[:1], GREY))
    show("difference", pace.get("Detail") or "Waiting for data", GREY)
    show("countdown", guide.get("Countdown") or "Waiting for clean lap", LIME)
    show("guideTip", guide.get("Tip") or "Personal best by distance", GREY)
    show("bestBrake", "%.0f%%" % (100*guide["Best"]) if guide.get("Active") else "-", BLUE)
    show("litres", data.get("Fuel") or "-")
    show("range", data.get("Range") or "-")
    show("core", data.get("Tyres") or "-")
    spotter = data.get("Spotter", False)
    if alert != spotter:
        texture = "spotter" if spotter else "panel"
        ac.setBackgroundTexture(app, "apps/python/ApexHunter/" + texture + ".png")
        alert = spotter
    status = data.get("Status", "STANDBY")
    show("status", status, LIME if status == "LIVE" else GREY)
    show("lap", data.get("Lap") or "-")
    delta = data.get("Delta") or "-"
    show("delta", delta, GREY if delta == "-" else CORAL if delta.startswith("+") else LIME)
    show("lapdelta", delta, GREY if delta == "-" else CORAL if delta.startswith("+") else LIME)
    show("fuel", data.get("Fuel") or "-")
    cue = data.get("Brake", {})
    zone = cue.get("Zone")
    show("zone", "Z%d" % zone if zone else "", GREY)
    show("timing", cue.get("Text") or "-", {"early": BLUE, "late": CORAL, "on": LIME}.get(cue.get("Kind"), GREY))
    message = data.get("Message") or "Listening for the next call"
    lines = textwrap.wrap(message, 41)
    show("first", lines[0] if lines else "", GOLD if spotter else WHITE)
    show("second", (lines[1][:38] + "..." if len(lines) > 2 else lines[1]) if len(lines) > 1 else "")
    address = data.get("Address")
    show("address", "http://" + address if address else "-", GREY)


def acMain(ac_version):
    global started, app, alert
    last_values.clear()
    app = ac.newApp("Apex Hunter")
    make_panels()
    ac.setSize(app, 416, 240)
    ac.setTitle(app, "")
    ac.setIconPosition(app, -10000, -10000)
    ac.drawBorder(app, 0)
    ac.setBackgroundOpacity(app, 1)
    field("status", 198, 11, 180, 12, "right")
    field("lap", 16, 59, 80, 28)
    field("delta", 114, 59, 151, 28)
    field("fuel", 284, 59, 120, 28)
    field("zone", 83, 108, 80, 15)
    field("timing", 164, 104, 222, 21, "right")
    field("first", 24, 163, 372, 16)
    field("second", 24, 183, 372, 16)
    field("address", 103, 215, 294, 12)
    alert = None
    display({"Message": "Starting Apex Hunter..."})
    exe = os.path.join(ROOT, "ApexHunter.exe")
    try:
        for path in (HUD, TRAFFIC):
            if os.path.exists(path):
                os.remove(path)
        os.spawnv(os.P_NOWAIT, exe, ['"' + exe + '"', '--parent', str(os.getpid()),
                                    '--bind', BIND, '--port', str(PORT)])
        started = True
    except Exception as error:
        ac.log("Apex Hunter: " + str(error))
        display({"Status": "OFFLINE", "Message": "Could not launch ApexHunter.exe"})
    return "ApexHunter"


# These are separate AC apps. The shared update callback runs even when
# the engineer window is hidden. Rendering is scoped to the visible app.
pedals = [0]*5
rpm_fraction = 0
nearby = None
panel_elapsed = 0
instrument_warned = False
telemetry = {}
last_values = {}


def make_panel(name, width, height, callback=None):
    window = ac.newApp("AH " + name)
    ac.setSize(window, width, height)
    ac.setTitle(window, "")
    ac.setIconPosition(window, -10000, -10000)
    ac.drawBorder(window, 0)
    ac.setBackgroundOpacity(window, 1)
    ac.setBackgroundTexture(window, "apps/python/ApexHunter/" + name + ".png")
    if callback:
        ac.addRenderCallback(window, callback)
    return window


COLORS = {"R": (1, .27, .25), "Y": (1, .84, .19), "G": (.26, 1, .47)}


def draw_pace(deltaT):
    strip = telemetry.get("Guide", {}).get("Pace", {}).get("Strip", "")
    for i, code in enumerate(strip):
        quad(16 + i*32, 81 if i == 0 else 86, 28, 21 if i == 0 else 16,
             COLORS.get(code, (.2, .25, .3)))


FLAG_COLORS = {"YELLOW": (1, .86, .1), "BLUE": BLUE, "BLACK": WHITE,
               "WHITE": WHITE, "CHEQUERED": WHITE, "PENALTY": CORAL,
               "GREEN": LIME, "ORANGE": GOLD}


def draw_flags(deltaT):
    flag = telemetry.get("FlagLabel")
    if flag not in FLAG_COLORS:
        return
    for x in (18, 338):
        if flag == "CHEQUERED":
            for i in range(6):
                for j in range(3):
                    quad(x+i*10, 50+j*10, 10, 10, WHITE if (i+j)%2 else (0, 0, 0))
        else:
            quad(x, 50, 60, 30, FLAG_COLORS[flag])
            if flag == "BLACK":
                quad(x+2, 52, 56, 26, (0, 0, 0))


def draw_dash(deltaT):
    progress = telemetry.get("ShiftProgress", 0)
    for i in range(12):
        color = (.16, .23, .26)
        if telemetry.get("Shift"):
            color = CORAL
        elif progress >= (i+1)/12.0:
            color = LIME if i < 8 else GOLD
        quad(16 + 24*i, 109, 21, 11, color)


def dashboard(data):
    flag = data.get("FlagLabel") or "OFFLINE"
    show("flag", flag, FLAG_COLORS.get(flag, GREY))
    grip = data.get("Grip")
    show("grip", "-" if grip is None else "%.0f%%" % grip,
         GOLD if grip is not None and grip >= 100 else WHITE)
    show("target", str(data.get("GearTarget") or "-"), LIME)
    hint = data.get("GearHint") or "Awaiting gear data"
    show("shift", "SHIFT UP" if data.get("Shift") else hint[:34],
         CORAL if data.get("Shift") else GREY)
    show("strategy", (data.get("StrategyHint") or "Awaiting race data")[:32])


def make_panels():
    window = make_panel("Flags", 416, 94, draw_flags)
    field("flag", 79, 44, 258, 29, "center", window)
    window = make_panel("Dash", 320, 236, draw_dash)
    field("target", 16, 62, 128, 31, "left", window)
    field("grip", 170, 62, 134, 31, "left", window)
    field("shift", 16, 132, 288, 15, "left", window)
    field("strategy", 16, 199, 288, 16, "left", window)
    window = make_panel("Pace", 416, 132, draw_pace)
    field("action", 16, 42, 188, 25, "left", window)
    field("difference", 184, 49, 215, 15, "right", window)
    field("scale", 16, 108, 384, 11, "left", window)
    show("scale", "NOW                         +10 m per block                       +110 m", GREY)
    window = make_panel("Pedals", 320, 320, draw_pedals)
    for i, key in enumerate(("gas", "brake", "clutch", "handbrake", "steering")):
        field(key, 178, 40 + 54*i, 126, 18, "right", window)
    window = make_panel("Brakes", 320, 218, draw_brakes)
    field("countdown", 16, 41, 288, 23, "left", window)
    field("liveBrake", 178, 80, 126, 18, "right", window)
    field("bestBrake", 178, 134, 126, 18, "right", window)
    field("guideTip", 16, 187, 290, 14, "left", window)
    window = make_panel("Laps", 320, 180)
    for i, key in enumerate(("current", "last", "best", "lapdelta")):
        field(key, 112, 43 + 33*i, 192, 22, "right", window)
    field("count", 174, 10, 111, 13, "right", window)
    window = make_panel("Car", 320, 204, draw_rpm)
    field("speed", 16, 61, 98, 31, "left", window)
    field("gear", 143, 61, 56, 31, "left", window)
    field("rpm", 208, 65, 96, 25, "right", window)
    field("litres", 16, 136, 96, 21, "left", window)
    field("range", 118, 136, 184, 21, "left", window)
    field("core", 96, 172, 208, 15, "right", window)
    window = make_panel("Radar", 280, 304, draw_radar)
    field("proximity", 64, 273, 200, 15, "right", window)


def quad(x, y, width, height, color):
    ac.glColor4f(color[0], color[1], color[2], 1)
    ac.glQuad(x, y, width, height)


def draw_pedals(deltaT):
    for i, color in enumerate((LIME, CORAL, BLUE, GOLD)):
        if pedals[i]:
            quad(16, 69 + 54*i, 288*pedals[i], 14, color)


    if pedals[4]:
        quad(160 + min(0, pedals[4])*144, 285, abs(pedals[4])*144, 14, WHITE)
    quad(159, 282, 2, 20, GREY)


def draw_rpm(deltaT):
    if rpm_fraction:
        quad(16, 105, 288*rpm_fraction, 6, CORAL if rpm_fraction >= .95 else LIME)


def marker(x, y, color):
    quad(x-6, y-12, 12, 24, color)
    quad(x-4, y-6, 8, 5, (.08, .14, .16))
    quad(x-4, y+5, 8, 3, (.08, .14, .16))


def draw_radar(deltaT):
    for side, ahead, close in nearby or ():
        marker(140 + side*7.33, 158 - ahead*7.33, GOLD if close else BLUE)
    marker(140, 158, LIME)


def project(center, front, rear, cars):
    # Derive forward from the axle centres, including when stopped or reversing.
    fx, fz = [front[0][i]+front[1][i]-rear[0][i]-rear[1][i] for i in (0, 2)]
    rx, rz = [front[1][i]-front[0][i] for i in (0, 2)]
    length, width = math.hypot(fx, fz), math.hypot(rx, rz)
    if not (2 < length < 12 and .5 < width < 3):
        return None
    result = []
    for x, y, z in cars:
        dx, dz = x-center[0], z-center[2]
        if abs(y-center[1]) > 2.25 or math.hypot(dx, dz) > 15:
            continue
        side = (dx*rx + dz*rz)/width
        ahead = (dx*fx + dz*fz)/length
        result.append((side, ahead, .8 <= abs(side) <= 5 and abs(ahead) <= 5))
    return result


def lap_time(ms):
    if ms <= 0:
        return "-"
    return "%d:%02d.%03d" % (ms//60000, (ms//1000)%60, ms%1000)


# Optional Windows joystick overrides: (device, axis, released, pressed).
# Axes 0..5 correspond to X, Y, Z, R, U, V. Swap endpoints for inverted pedals.
AXES = {}  # Example: {"handbrake": (1, 0, 0, 65535)}


def extra_input(name, channels):
    try:
        if name in AXES:
            import ctypes
            device, axis, start, end = AXES[name]
            info = (ctypes.c_uint32 * 13)()
            info[0], info[1] = 52, 63
            if ctypes.windll.winmm.joyGetPosEx(device, ctypes.byref(info)) != 0:
                return None
            value = (info[2 + axis] - start) / float(end - start)
            return 2 * value - 1 if name == "steering" else value
        for channel in channels:
            key = getattr(acsys.CS, channel, None)
            if key is not None:
                return ac.getCarState(0, key)
    except Exception:
        return None
    return None


def draw_brakes(deltaT):
    guide = telemetry.get("Guide", {})
    if pedals[1]:
        quad(16, 109, 288*pedals[1], 14, CORAL)
    if guide.get("Active") and guide["Best"]:
        quad(16, 163, 288*guide["Best"], 14, BLUE)


def instruments():
    global rpm_fraction
    cs = acsys.CS
    def read(key):
        return ac.getCarState(0, key)
    for i, key in enumerate((cs.Gas, cs.Brake)):
        pedals[i] = min(1, max(0, read(key)))
        show(("gas", "brake")[i], "%.0f%%" % (pedals[i]*100), (LIME, CORAL)[i])
    show("liveBrake", "%.0f%%" % (100*pedals[1]), CORAL)
    for i, (name, keys, color) in enumerate((
            ("clutch", ("Clutch",), BLUE),
            ("handbrake", ("Handbrake", "HandBrake"), GOLD),
            ("steering", ("Steer",), WHITE)), 2):
        value = extra_input(name, keys)
        if value is None or not math.isfinite(value):
            pedals[i] = 0
            show(name, "N/A", GREY)
        else:
            pedals[i] = max(-1 if i == 4 else 0, min(1, value))
            show(name, ("%+.0f%%" if i == 4 else "%.0f%%") % (100*pedals[i]), color)
    show("speed", "%.0f" % read(cs.SpeedKMH))
    gear = int(read(cs.Gear))-1
    show("gear", "R" if gear < 0 else "N" if gear == 0 else str(gear), LIME)
    rpm = read(cs.RPM)
    show("rpm", "%.0f" % rpm)
    limit = telemetry.get("MaxRPM", 0)
    rpm_fraction = min(1, max(0, rpm/limit)) if limit > 0 else 0
    show("count", "LAP %d" % (read(cs.LapCount)+1), LIME)
    for name, channel in (("current", "LapTime"), ("last", "LastLap"), ("best", "BestLap")):
        key = getattr(cs, channel, None)
        value = lap_time(read(key)) if key is not None else "-"
        show(name, value, LIME if name == "best" else WHITE)


def send_traffic():
    global nearby
    nearby = None
    cars = []
    # Capture all positions at once so the engine never mixes different frames.
    read = ac.getCarState
    cs = acsys.CS
    fl = read(0, cs.TyreContactPoint, acsys.WHEELS.FL)
    fr = read(0, cs.TyreContactPoint, acsys.WHEELS.FR)
    x, y, z = read(0, cs.WorldPosition)
    rows = ["%.6f %.4f %.4f %.4f %.4f %.4f %.8f" %
            (time.time(), x, y, z, fr[0] - fl[0], fr[2] - fl[2],
             read(0, cs.NormalizedSplinePosition))]
    connected = getattr(ac, "isConnected", None)
    in_pit = getattr(ac, "isCarInPit", None)
    for car in range(1, min(256, ac.getCarsCount())):
        if (connected and not connected(car)) or (in_pit and in_pit(car)):
            continue
        ox, oy, oz = read(car, cs.WorldPosition)
        cars.append((ox, oy, oz))
        rows.append("%d %.4f %.4f %.4f %.8f" %
                    (car, ox, oy, oz, read(car, cs.NormalizedSplinePosition)))
    rear = (read(0, cs.TyreContactPoint, acsys.WHEELS.RL),
            read(0, cs.TyreContactPoint, acsys.WHEELS.RR))
    nearby = project((x, y, z), (fl, fr), rear, cars)
    if not started:
        return
    with open(TRAFFIC + ".tmp", "w") as output:
        output.write("\n".join(rows))
    os.replace(TRAFFIC + ".tmp", TRAFFIC)


def acUpdate(deltaT):
    global elapsed, traffic_elapsed, traffic_warned
    global panel_elapsed, instrument_warned
    panel_elapsed += deltaT
    if panel_elapsed >= .033:
        panel_elapsed = 0
        try:
            instruments()
        except Exception as error:
            if not instrument_warned:
                ac.log("Apex Hunter instruments: " + str(error))
                instrument_warned = True
    traffic_elapsed += deltaT
    if traffic_elapsed >= 0.1:
        traffic_elapsed = 0
        try:
            send_traffic()
        except Exception as error:
            if not traffic_warned:
                ac.log("Apex Hunter opponent feed: " + str(error))
                traffic_warned = True
        if nearby is None:
            show("proximity", "NO DATA", GREY)
        else:
            left = any(side < 0 and close for side, ahead, close in nearby)
            right = any(side >= 0 and close for side, ahead, close in nearby)
            warning = "BOTH SIDES" if left and right else "LEFT" if left else "RIGHT" if right else ""
            show("proximity", warning or "%d NEARBY" % len(nearby), GOLD if warning else GREY)
    elapsed += deltaT
    if not started or elapsed < 0.05:
        return
    elapsed = 0
    try:
        with open(HUD, "r", encoding="utf-8") as source:
            data = json.load(source)
        if time.time() - os.path.getmtime(HUD) > .6 and data.get("Address"):
            raise IOError()
    except (IOError, ValueError):
        data = {"Message": "Waiting for Apex Hunter..."}
    display(data)
