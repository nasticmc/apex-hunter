"""Render the original vector artwork using Chromium. Run from repository root."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import struct

app = Path("apps/python/ApexHunter")
symbol = Path("docs/monogram.svg").read_text()
word = Path("docs/apex-hunter-dark.svg").read_text()
icon = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120"><rect width="120" height="120" rx="26" fill="#10171c"/><g transform="translate(5 29)">' + symbol.split('>',1)[1].split('</svg>')[0]+'</g></svg>'
Path("docs/icon.svg").write_text(icon)
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path="/usr/bin/chromium",args=["--no-sandbox"])
    page=browser.new_page()
    def render(vector,width,height):
        page.set_viewport_size(dict(width=width,height=height))
        page.set_content('<style>body{margin:0}body>svg{display:block;width:100%;height:100%}</style>'+vector)
        return page.screenshot(omit_background=True)
    for size in (192,512):
        Path("dash/%d.png" % size).write_bytes(render(icon,size,size))
    sizes=[16,24,32,48,64,128,256]
    images=[render(icon,i,i) for i in sizes]
    (app/"icons/Apex Hunter.png").write_bytes(images[-2])
    Path("docs/icon.png").write_bytes(images[-1])
    Path("content/gui/icons/Apex Hunter_ON.png").write_bytes(images[4])
    Path("content/gui/icons/Apex Hunter_OFF.png").write_bytes(render(icon.replace('#aaff19','#91a2ac').replace('#f6f8f9','#93a2ac'),64,64))
    table=struct.pack("<HHH",0,1,len(images))
    offset=6+16*len(images)
    for i,png in zip(sizes,images):
        table+=struct.pack("<BBBBHHII",i%256,i%256,0,0,1,32,len(png),offset)
        offset+=len(png)
    Path('docs/ApexHunter.ico').write_bytes(table+b''.join(images))
    badge=word.replace('<svg ','<svg x="14" y="7" width="158" height="24" ')
    for alert in [False,True]:
        accent='#ffba52' if alert else '#b5fc53'
        card=f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 416 240">
        <defs><linearGradient id="bg" x2="1" y2=".4"><stop stop-color="#162129"/><stop offset="1" stop-color="#090e13"/></linearGradient></defs>
        <rect x=".5" y=".5" width="415" height="239" rx="9" fill="url(#bg)" stroke="#405057"/>
        {badge}
        <path d="M14 38H402 M98 49V90 M267 49V90" stroke="#34434b"/>
        <g fill="#afc1cd" font-family="Arial,sans-serif" font-weight="bold" font-size="10.5" letter-spacing="1.35">
        <text x="16" y="57">LAP</text><text x="114" y="57">DELTA / S</text><text x="284" y="57">FUEL / L</text>
        <text x="16" y="229">PIT WALL</text></g>
        <rect x="10" y="99" width="396" height="36" rx="5" fill="#090f13"/>
        <text x="24" y="121" fill="#afc1cd" font-family="Arial,sans-serif" font-weight="bold" font-size="11" letter-spacing="1.2">BRAKE</text>
        <g transform="translate(0 40)"><rect x="10" y="101" width="396" height="69" rx="5" fill="{'#402811' if alert else '#1b2c2d'}"/>
        <path d="M12 105V166" stroke="{accent}" stroke-width="3"/>
        <g fill="{accent}"><path d="M24 113h2v4h-2zm4-3h2v10h-2zm4-2h2v14h-2zm4 4h2v6h-2zm4-1h2v8h-2z"/>
        <text x="50" y="119" font-family="Arial,sans-serif" font-weight="bold" font-size="10.5" letter-spacing="1.5">{'SPOTTER' if alert else 'ENGINEER'}</text></g></g></svg>"""
        (app/('spotter.png' if alert else 'panel.png')).write_bytes(render(card,832,480))
    for name,title,w,h in [('Dash','DRIVER DASH',320,236),('Flags','RACE CONTROL',416,94),('Pace','PACE LINE',416,132),('Pedals','DRIVER INPUTS',320,320),('Brakes','BRAKE GUIDE',320,218),('Laps','LAP TIMES',320,180),('Car','CAR STATUS',320,204),('Radar','SPOTTER',280,304)]:
        def label(x,y,text,color='#a8bbc6',size=11):
            return f'<text x="{x}" y="{y}" fill="{color}" font-size="{size}">{text}</text>'
        contents=label(58,24,title,'#eff6fa',13)
        if name in ('Pedals','Brakes'):
            for i,key in enumerate(['THROTTLE','BRAKE','CLUTCH','HANDBRAKE','STEERING'] if name=='Pedals' else ['LIVE BRAKE','BEST LAP']):
                y=(60 if name=='Pedals' else 100)+54*i
                contents+=label(16,y,key)
                contents+=f'<rect x="16" y="{y+9}" width="288" height="14" rx="2" fill="#070d11"/>'
        if name=='Dash':
            contents+=label(16,60,'TARGET GEAR')+label(170,60,'LEARNED GRIP')
            contents+='<path stroke="#35434c" d="M150 47V98 M16 171H304"/>'
            contents+=label(16,192,'STRATEGY', '#c1fb61')
        if name=='Laps':
            for i,key in enumerate(['CURRENT','LAST','BEST','DELTA / S']):
                contents+=label(16,64+33*i,key)
        if name=='Car':
            contents+=label(16,59,'KM/H')+label(143,59,'GEAR')+label(222,59,'RPM')
            contents+='<rect x="16" y="105" width="288" height="6" fill="#080e11"/>'
            contents+=label(16,134,'FUEL / L')+label(118,134,'RANGE / LAPS')+label(16,188,'TYRES / °C')
            contents+='<path stroke="#35434c" d="M118 46V95M201 46V95M16 168H304"/>'
        if name=='Radar':
            contents+='''<g fill="none" stroke="#34474e"><circle cx="140" cy="158" r="110" fill="#0a1217"/>
            <circle cx="140" cy="158" r="73"/><circle cx="140" cy="158" r="37"/>
            <path d="M30 158H250M140 48V268" stroke-dasharray="4 4"/></g>
            <path d="M133 54L140 45L147 54" stroke="#c1fb61" fill="none" stroke-width="2"/>'''
            contents+=label(15,289,'15 M')
        mini=symbol.replace('<svg ','<svg x="14" y="8" width="36" height="20" ')
        vector=f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}">
        <defs><linearGradient id="bg" x2="1" y2=".4"><stop stop-color="#162129"/><stop offset="1" stop-color="#090e13"/></linearGradient></defs>
        <rect x=".5" y=".5" width="{w-1}" height="{h-1}" rx="9" fill="url(#bg)" stroke="#405057"/>
        {mini}<path stroke="#34434b" d="M14 36H{w-14}"/>
        <g font-family="Arial,sans-serif" font-weight="bold" letter-spacing="1.3">{contents}</g></svg>'''
        (app/(name+'.png')).write_bytes(render(vector,w*2,h*2))
        for suffix in ['ON','OFF']:
            source=Path('content/gui/icons/Apex Hunter_'+suffix+'.png')
            tint='#aaff19' if suffix=='ON' else '#91a2ac'
            glyph=icon.replace('translate(5 29)','translate(5 12)').replace('</svg>',f'<text x="60" y="102" font-family="Arial,sans-serif" font-weight="bold" text-anchor="middle" fill="{tint}" font-size="23">{name.upper()}</text></svg>')
            if suffix=='OFF':
                glyph=glyph.replace('#aaff19',tint).replace('#f6f8f9',tint)
            (source.parent/('AH '+name+'_'+suffix+'.png')).write_bytes(render(glyph,64,64))
    browser.close()
