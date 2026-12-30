# Assetto Corsa embedded Python 3.3
import ac
import os
import time

BIND = "0.0.0.0"
PORT = 8777
ROOT = os.path.dirname(os.path.abspath(__file__))
HUD = os.path.join(os.environ["APPDATA"], "ApexCoach", "hud-%d.txt" % os.getpid())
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
        if os.path.exists(HUD):
            os.remove(HUD)
        os.spawnv(os.P_NOWAIT, exe, ['"' + exe + '"', '--parent', str(os.getpid()),
                                    '--bind', BIND, '--port', str(PORT)])
        started = True
    except Exception as error:
        ac.log("Apex Hunter: " + str(error))
        ac.setText(labels[0], "Could not launch ApexHunter.exe")
    return "ApexHunter"


def acUpdate(deltaT):
    global elapsed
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
