"""Exercise the plugin against synthetic AC callbacks and render its layout."""
import os
import json
import sys
import base64
import runpy
import tempfile
from html import escape
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from playwright.sync_api import sync_playwright


def simulate():
    windows = {}
    def window(name):
        windows[name] = dict(labels=[], shapes=[])
        return windows[name]

    def label(parent, text):
        item = {}
        parent['labels'].append(item)
        return item

    def state(car, key, tyre=0):
        if key == 'TyreContactPoint':
            return [(-.85,0,1.4),(.85,0,1.4),(-.85,0,-1.4),(.85,0,-1.4)][tyre]
        if key == 'WorldPosition':
            return [(0,0,0),(-3,0,1),(4,0,10),(2,0,-8),(18,0,0),(0,5,0)][car]
        return dict(Gas=.0, Brake=.65, Clutch=.23, Handbrake=.0, Steer=-.32, SpeedKMH=184, Gear=5, RPM=7250,
                    LapCount=3, LapTime=63821, LastLap=99253, BestLap=98861,
                    NormalizedSplinePosition=.65)[key]

    ac = SimpleNamespace(newApp=window, addLabel=label, log=print,
                         getCarState=state, getCarsCount=lambda:6)
    for key in ('setPosition setSize setText setFontColor setFontSize setBackgroundTexture '
                'setFontAlignment setTitle setIconPosition setBackgroundOpacity drawBorder addRenderCallback').split():
        setattr(ac, key, lambda obj,*args,key=key:obj.update({key:args}))
    keys = 'TyreContactPoint WorldPosition NormalizedSplinePosition Gas Brake Clutch Handbrake Steer SpeedKMH Gear RPM LapCount LapTime LastLap BestLap'
    acsys = SimpleNamespace(CS=SimpleNamespace(**{k:k for k in keys.split()}),
                            WHEELS=SimpleNamespace(FL=0,FR=1,RL=2,RR=3))
    with tempfile.TemporaryDirectory() as temp, patch.dict(os.environ,APPDATA=temp), patch.dict(sys.modules,ac=ac,acsys=acsys), patch.object(os,'spawnv'):
        Path(temp,'ApexCoach').mkdir()
        h=runpy.run_path('apps/python/ApexHunter/ApexHunter.py')
        h['acMain']('1')
        data=dict(FlagLabel="BLUE", Grip=87, GearTarget=3, ShiftProgress=.78,
                  GearHint="Target gear 3 · brake in 45 m", StrategyHint="Lift 34 m before Z4", Guide=dict(Pace=dict(Action="BRAKE",Detail="Ref 178 km/h   +6",Strip="RRRRRRYYYGGG"),Countdown="Z3   +12 m", Best=.83, Active=True, Tip="Fast zone  482 m  /  91% peak"),Status="LIVE",Address="192.168.1.24:8777",Lap="4",Delta="-0.24",
                  Fuel="27.2", MaxRPM=8500, Range="10.4", Tyres="86 / 88    91 / 90",
                  Message="Zone 3. Try braking 4 metres later.",
                  Brake=dict(Zone=3,Kind="early",Text="8 m EARLY"))
        Path(h['HUD']).write_text(json.dumps(data))
        h['acUpdate'](.25)
        assert len(windows)==9 and len(Path(h['TRAFFIC']).read_text().splitlines())==6
        assert h['labels']['proximity']['setText']==('LEFT',)
        assert h['labels']['current']['setText']==('1:03.821',)
        assert h['labels']['timing']['setText']==('8 m EARLY',)
        assert h['project']((0,0,0),[(1,0,1),(1,0,-1)],[(-1,0,1),(-1,0,-1)],[(8,0,-3)])==[(3,8,False)]
        assert h['project']((0,0,0),[(0,0,0)]*2,[(0,0,0)]*2,[]) is None
        for w in windows.values():
            if 'addRenderCallback' in w:
                colors=[]
                ac.glColor4f=lambda *c:colors.append(c)
                ac.glQuad=lambda *q:w['shapes'].append((q,colors[-1]))
                w['addRenderCallback'][0](.016)
        assert h['labels']['flag']['setText']==('BLUE',)
        assert h['labels']['grip']['setText']==('87%',)
        assert len(windows['AH Dash']['shapes'])==12
        assert len(windows['AH Flags']['shapes'])==2
        assert len(windows['AH Pace']['shapes'])==12
        assert len(windows['AH Brakes']['shapes'])==2
        assert h['labels']['steering']['setText']==('-32%',)
        assert len(windows['AH Radar']['shapes'])==12
    return windows


def rgb(color):
    return 'rgb%s' % (tuple(round(v*255) for v in color[:3]),)


def render(w):
    width,height=w['setSize']
    texture=base64.b64encode(Path(w['setBackgroundTexture'][0]).read_bytes()).decode()
    body='<div style="position:relative;width:%dpx;height:%dpx"><img width="%d" src="data:image/png;base64,%s">'%(width,height,width,texture)
    for (x,y,a,b),color in w['shapes']:
        body+='<div style="position:absolute;left:%fpx;top:%fpx;width:%fpx;height:%fpx;background:%s"></div>'%(x,y,a,b,rgb(color))
    for item in w['labels']:
        x,y=item['setPosition']
        body+='<div style="position:absolute;left:%dpx;top:%dpx;font-size:%dpx;color:%s;width:%dpx;text-align:%s;white-space:pre">%s</div>'%(x,y,item['setFontSize'][0],rgb(item['setFontColor']),item['setSize'][0],item['setFontAlignment'][0],escape(item['setText'][0]))
    return body+'</div>'


if __name__=='__main__':
    windows=simulate()
    with sync_playwright() as p:
        browser=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox'])
        page=browser.new_page(viewport=dict(width=838,height=1230))
        page.set_content('''<style>body{margin:0;background:radial-gradient(ellipse at 40% 5%,#2c3e45,#11191e);color:white;font:16px Arial}
        main,section{display:flex;gap:24px;justify-content:center}section{flex-direction:column;align-items:center}
        header,footer{text-align:center;font: bold 12px Arial;color:#c1fb61;letter-spacing:2px;margin:28px auto}
        footer{font:14px Arial;letter-spacing:0;color:#bfced6}</style>
        <header>APEX HUNTER　 /　 IN-GAME WINDOWS</header><main><section>'''
        +render(windows['Apex Hunter'])+render(windows['AH Pace'])+render(windows['AH Brakes'])+render(windows['AH Flags'])+render(windows['AH Radar'])+'</section><section>'
        +''.join(render(windows['AH '+name]) for name in ['Car','Dash','Laps','Pedals'])
        +'</section></main><footer>Simulated layout　 /　 Independent sample states　 /　 Each panel moves and closes independently</footer>')
        page.screenshot(path='docs/screens/Panels.png')
