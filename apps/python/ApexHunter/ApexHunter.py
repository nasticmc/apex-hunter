# Assetto Corsa embedded Python 3.3
import ac
import acsys
import os
import time

BIND = "0.0.0.0"
PORT = 8777
ROOT = os.path.dirname(os.path.abspath(__file__))
HUD = os.path.join(os.environ["APPDATA"], "ApexCoach", "hud-%d.txt" % os.getpid())
TRAFFIC = os.path.join(os.environ["APPDATA"], "ApexCoach", "traffic-%d.txt" % os.getpid())
traffic_elapsed = 0
traffic_warned = False
labels = []
elapsed = 0
started = False


def acMain(ac_version):
    global started
    app = ac.newApp("Apex Hunter")
    ac.setSize(app, 410, 148)
    for i in range(5):
        label = ac.addLabel(app, "")
        ac.setPosition(label, 12, 30 + i * 22)
        ac.setFontSize(label, 16 if i == 0 else 14)
        labels.append(label)
    ac.setText(labels[0], "Starting Apex Hunter...")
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
        ac.setText(labels[0], "Could not launch ApexHunter.exe")
    return "ApexHunter"


def send_traffic():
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
        rows.append("%d %.4f %.4f %.4f %.8f" %
                    (car, ox, oy, oz, read(car, cs.NormalizedSplinePosition)))
    with open(TRAFFIC + ".tmp", "w") as output:
        output.write("\n".join(rows))
    os.replace(TRAFFIC + ".tmp", TRAFFIC)


def acUpdate(deltaT):
    global elapsed, traffic_elapsed, traffic_warned
    traffic_elapsed += deltaT
    if started and traffic_elapsed >= 0.1:
        traffic_elapsed = 0
        try:
            send_traffic()
        except Exception as error:
            if not traffic_warned:
                ac.log("Apex Hunter opponent feed: " + str(error))
                traffic_warned = True
    elapsed += deltaT
    if not started or elapsed < 0.25:
        return
    elapsed = 0
    try:
        with open(HUD, "r", encoding="utf-8") as source:
            status, message, address = source.read().split("\n")
        if time.time() - os.path.getmtime(HUD) > 4 and address:
            raise IOError()
    except (IOError, ValueError):
        status, message, address = "Waiting for Apex Hunter...", "", ""
    lines = [status]
    for i in range(3):
        cut = len(message) if len(message) <= 46 else message.rfind(" ", 0, 47)
        if cut < 1:
            cut = 46
        lines.append(message[:cut])
        message = message[cut:].strip()
    lines.append("http://" + address if address else "")
    for label, line in zip(labels, lines):
        ac.setText(label, line)
