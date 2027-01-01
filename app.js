'use strict'
const reviewing=document.documentElement.hasAttribute('data-review')
const tabs=reviewing?['History','Replay']:['Live','Engineer','Strategy','Replay','Library','History','Garage','Settings']
let tab='Live',state={},ref=[],config={},recordings=[],A,B,playing=false,cacheKey='',noteCar='',lastDraw=0
const green='#c1fb61',blue='#77c5ff',red='#ff906d',grey='#435059'
function notify(m){put('notice',m)}
async function api(path,data){
 const response=await fetch('/'+path,data===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)})
 if(!response.ok)throw Error(await response.text())
 return response.json()
}
window.addEventListener('unhandledrejection',e=>notify(e.reason.message))
function fields(id,pairs){
 const root=$(id);root.replaceChildren()
 for(const [label,value] of pairs){
 const div=document.createElement('div'),small=document.createElement('small'),p=document.createElement('p')
 small.textContent=label;p.textContent=value;div.append(small,p);root.append(div)
 }
}
function choose(id,items,selected=$(id).value){
 const el=$(id);el.replaceChildren(...items.map(([v,k])=>new Option(k,v)))
 if(items.some(([v])=>String(v)===String(selected)))el.value=selected
}
function route(){
 tab=location.hash.slice(1);if(!tabs.includes(tab))tab=tabs[0]
 for(const k of tabs){$(k).hidden=k!==tab;$('tab'+k).classList.toggle('on',k===tab)}
 window.scrollTo(0,0);notify('');playing=false;put('play','Play')
 if(tab==='History'||tab==='Replay')library()
 if(tab==='Garage')garage()
 if(tab==='Library')references()
 if(tab==='Replay'&&A)render()
}
const navIcons={
 Live:'M2 12h5l3-9 4 18 3-9h5',
 Engineer:'M4 20V9m8 11V4m8 16v-6',
 Strategy:'M4 21V3m0 2q4-3 8 0t8 0v10q-4 3-8 0t-8 0',
 Replay:'M4 9a9 9 0 1 1 0 7M4 4v5h5m1 0 5 3-5 3z',
 Library:'M4 4v16M9 4v16m5-15 6 15',
 History:'M3 12a9 9 0 1 0 9-9 9 9 0 0 0-9 9m9-5v5l4 2',
 Garage:'M3 20V8l9-5 9 5v12M7 20V10h10v10M7 14h10M7 18h10',
 Settings:'M3 7h5m4 0h9M3 17h10m4 0h4M8 4v6h4V4zM13 14v6h4v-6z'
}
for(const t of tabs){const b=document.createElement('button');b.id='tab'+t;b.innerHTML=`<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" stroke-linecap="round"><path d="${navIcons[t]}"/></svg>`;b.append(t);b.onclick=()=>location.hash=t;$('nav').append(b)}
window.onhashchange=route
function listVoices(){
 const saved=localStorage.voiceName||''
 choose('voices',[['','Default'],...(window.speechSynthesis?.getVoices()||[]).map(v=>[v.name,v.name])],saved)
}
listVoices()
if(window.speechSynthesis)speechSynthesis.onvoiceschanged=listVoices
$('tone').value=localStorage.tone||'Neutral'
function speak(text){
 if(!window.speechSynthesis)return
 const u=new SpeechSynthesisUtterance(text)
 u.voice=speechSynthesis.getVoices().find(v=>v.name===$('voices').value)||null
 u.rate={Calm:.88,Neutral:1,Urgent:1.2}[$('tone').value]
 speechSynthesis.cancel();speechSynthesis.speak(u)
}
$('mic').onclick=()=>{
 const Rec=window.SpeechRecognition||window.webkitSpeechRecognition
 if(!Rec)return notify('Speech recognition is unavailable. Try Chrome on localhost.')
 if(!confirm('Your browser may send microphone audio to its recognition provider. Start one voice request?'))return
 const mic=new Rec();mic.lang='en-US'
 mic.onresult=e=>{
 const text=e.results[0][0].transcript.toLowerCase()
 const answer=text.includes('fuel')?$('fuel').textContent+' '+state.Plan:text.includes('gap')?(state.Race.Ahead.ID?'Gap ahead '+state.Race.Ahead.Seconds.toFixed(1)+' seconds. ':'')+(state.Race.Behind.ID?'Gap behind '+state.Race.Behind.Seconds.toFixed(1)+' seconds. ':state.Race.Traffic):text.includes('last lap')?state.Summary:text.includes('repeat')?state.Message:state.Focus
 notify(answer||'Still learning');speak(answer||'Still learning')
 }
 mic.onerror=e=>notify('Microphone unavailable · '+e.error)
 mic.start()
}
function nameField(){put('details','Radio mode · '+config.Mode);$('nickname').value=config.Names?.[$('corner').selectedIndex]||''}
$('corner').onchange=nameField
async function settings(save){
 const i=$('corner').selectedIndex
 const v=save?{Mode:$('mode').value,Detail:$('verbosity').value,Native:$('native').checked,Zone:Math.max(1,i+1),Car:state.Name,Mark:save==='mode'?(state.Zones?.[i]?.Mark||0):0,Label:$('nickname').value.trim()}:undefined
 config=await api('settings',v)
 if(config.Native){voice=false;$('voice').classList.remove('on');put('voice','Windows voice · Settings')}
 else if(!voice)put('voice','Enable voice')
 $('native').disabled=!config.Windows;$('native').checked=config.Native
 $('mode').value=config.Mode;$('verbosity').value=config.Detail
 if(config.Zone<=$('corner').length)$('corner').selectedIndex=config.Zone-1
 nameField()
 put('connection',config.Version+' · '+location.origin+' · LAN password '+(config.Auth?'enabled':'disabled'))
 if(save)notify('Radio settings saved'+(state.Demo?' for this demo':''))
}
$('saveMode').onclick=()=>settings('mode')
$('saveRadio').onclick=()=>{localStorage.voiceName=$('voices').value;localStorage.tone=$('tone').value;settings('radio')}
async function garage(){
 const name=state.Name
 if(!name||noteCar===name)return
 const result=await api('notes?name='+encodeURIComponent(name))
 noteCar=name;put('car',name);$('notes').value=result.Notes
}
$('saveNotes').onclick=async()=>{await api('notes',{Name:noteCar,Notes:$('notes').value});notify('Garage notes saved')}
function canvas(id){
 const el=$(id),w=el.clientWidth,h=el.clientHeight,d=window.devicePixelRatio||1
 el.width=w*d;el.height=h*d;const g=el.getContext('2d');g.scale(d,d);g.lineJoin='round';g.lineCap='round';g.font='12px monospace'
 return {g,w,h}
}
function line(g,color,x,y,a,b,width=1){g.beginPath();g.strokeStyle=color;g.lineWidth=width;g.moveTo(x,y);g.lineTo(a,b);g.stroke()}
function dot(g,x,y,r,color){g.beginPath();g.arc(x,y,r,0,2*Math.PI);g.fillStyle=color;g.fill()}
function idx(a,d,key='D'){
 let lo=0,hi=a.length-1
 while(lo<hi){const mid=(lo+hi)>>1;if(a[mid][key]<d)lo=mid+1;else hi=mid}
 return lo
}
function aligned(a,d,key){
 const i=idx(a,d,key),x=a[i],y=a[Math.max(0,i-1)]
 return x===y?x.T:y.T+(x.T-y.T)*Math.max(0,Math.min(1,(d-y.D)/(x.D-y.D)))
}
function track(id,a,marker,b,zones){
 const {g,w,h}=canvas(id)
 g.fillStyle='#adbec5'
 if(!a?.length){g.fillText('Waiting for a complete lap',12,30);return}
 let l=Infinity,r=-Infinity,t=Infinity,f=-Infinity
 for(const p of a){l=Math.min(l,p.X);r=Math.max(r,p.X);t=Math.min(t,p.Z);f=Math.max(f,p.Z)}
 if(r-l+f-t<5){g.fillText('Position data unavailable',12,30);return}
 const scale=Math.min((w-46)/Math.max(1,r-l),(h-46)/Math.max(1,f-t))
 const xy=p=>[w/2+(p.X-(l+r)/2)*scale,h/2+(p.Z-(t+f)/2)*scale]
 const stride=Math.max(1,Math.floor(a.length/550))
 g.lineCap='round'
 g.beginPath()
 for(let i=0;i<a.length;i+=stride)g.lineTo(...xy(a[i]))
 g.lineWidth=10;g.strokeStyle='#080e12';g.stroke()
 const heat=$('heat').value
 let prev=a[0],base=prev
 for(let i=stride;i<a.length;i+=stride){
 const p=a[i];let color='#9daeb6'
 if(id==='circuit'){
 if(heat==='Brake')color=p.B>.15?red:grey
 else if(b?.length){
 const q=b[idx(b,p.D)]
 if(heat==='Line gap')color=Math.hypot(q.X-p.X,q.Z-p.Z)>2?red:blue
 else{
 const loss=p.T-base.T-aligned(b,p.D)+aligned(b,base.D)
 color=loss>.025?red:loss<-.025?green:grey
 if(p.D-base.D>65)base=prev
 }
 }
 }
 line(g,color,...xy(prev),...xy(p),5);prev=p
 }
 for(const [i,q] of (zones||[]).entries()){
 const [x,y]=xy(a[idx(a,q.Mark)])
 dot(g,x,y,5,'#0c1419');dot(g,x,y,3,'#ffd370')
 if((zones||[]).length<17){g.fillStyle='#ffd370';g.fillText('Z'+(i+1),x-8,y-11)}
 }
 if(marker){dot(g,...xy(marker),8,'#080f12');dot(g,...xy(marker),5,green)}
 if(id==='map'&&state.Ghost?.Valid){
 const rival=a[idx(a,state.D-state.Ghost.DistanceDelta)]
 dot(g,...xy(rival),5,blue)
 }
 if(id==='circuit')$(id).onclick=e=>{
 let score=Infinity,pos=0
 for(const p of a){const [x,y]=xy(p),d=Math.hypot(x-e.offsetX,y-e.offsetY);if(d<score){score=d;pos=p.T}}
 seek(pos)
 }
}
let trail=[]
function circle(s){
 const {g,w,h}=canvas('circle'),x=w/2,y=h/2,r=Math.min(x,y)-10
 line(g,grey,x-r,y,x+r,y);line(g,grey,x,y-r,x,y+r)
 for(const radius of [r/2,r]){g.strokeStyle=grey;g.beginPath();g.arc(x,y,radius,0,2*Math.PI);g.stroke()}
 trail.push([x+s.LatG*r/2,y-s.LongG*r/2]);if(trail.length>20)trail.shift()
 trail.forEach(([a,b],i)=>{g.globalAlpha=(i+1)/trail.length;dot(g,a,b,3,green)})
 put('gs',s.LatG.toFixed(2)+' lateral · '+s.LongG.toFixed(2)+' longitudinal · rings 1 / 2 g')
}
// Hide time-sensitive recommendations as soon as the game feed goes stale.
function pitWall(s){
 const fresh=s && s.Age>=0 && s.Age<500 && (s.Status==='Recording'||s.Status==='Learning reference'||s.Status==='Waiting for a clean lap start')
 const live=fresh?s:null, intel=live?.Intel
 const gear=live&&!live.Invalid&&!live.InPit&&!live.Race.Spotter&&[0,7].includes(live.Flag||0)?intel:null
 const load=live?.Vehicle?.GripValid?live.Vehicle.GripPct:null
 const flag=live?.FlagLabel||'OFFLINE'
 put('flagName',flag)
 $('flagName').dataset.flag=flag
 put('gearCue',gear?.Shift?'SHIFT UP':gear?.GearHint||(gear?'Learning':'—'))
 $('shiftMeter').value=gear?.Progress||0
 $('shiftBox').dataset.alert=!!gear?.Shift
 put('loadPct',load==null?(fresh?'Learning':'—'):Math.round(load)+'%')
 $('loadMeter').value=load==null?0:load/100
 $('loadBox').dataset.alert=load>=100
 if(tab==='Engineer'){
  put('reportZone',intel?.Title||(fresh?'Complete a braking zone':'Waiting for telemetry'))
  fields('cornerData',intel?.Rows||[])
 }
 if(tab==='Strategy'){
  put('raceHint',(gear&&live?.Race.Hint)||(fresh?'Monitoring stint':'Waiting for telemetry'))
  fields('raceData',live?.Race.Rows||[])
  fields('vehicleData',live?.Vehicle.Rows||[])
 }
 if(tab==='Garage'&&s)fields('habitData',s.Intel.Habits?.length?s.Intel.Habits:[['Learning','Complete clean laps to record driving habits.']])
}
function liveUpdate(s){
 pitWall(s)
 state=s
 renderGhost(s)
 const key=s.Name+'|'+s.Best+'|'+s.N
 if(key!==cacheKey){
 const changed=cacheKey.split('|')[0]!==s.Name;cacheKey=key
 api('reference').then(a=>ref=a||[])
 if(changed||!config.Mode)settings();else if(s.Zones?.length&&!config.Names?.length)settings()
 if(tab==='Garage')garage()
 if(tab==='Library'&&changed)references()
 }
 const race=s.Race
 put('diag',(s.NativeError?'Windows speech failed · ':'')+'Telemetry age '+(s.Age>=0?s.Age+' ms':'—')+' · '+s.Status)
 if(tab==='Live'){
 track('map',ref,s,null,s.Zones)
 circle(s)
 const i=(s.Zones||[]).findIndex(z=>z.Mark>s.D)
 put('next',i<0?'':(config.Names?.[i]||'Zone '+(i+1))+' · '+Math.round(s.Zones[i].Mark-s.D)+' m to reference braking')
 put('gear','Gear '+s.Gear+' · '+s.RPM+' rpm')
 put('traffic',[race.Spotter,race.Traffic].filter(Boolean).join(' · ')||'No traffic feed')
 }
 if(tab==='Engineer'){
 const i=$('corner').selectedIndex
 const q=(prev?s.Last:s.Zones)?.[i],d=q?.Dynamics
 const mode=$('mode').value
 put('planmode',mode==='Race'&&s.Plan?s.Plan:mode==='Corner'&&d?.Advice?d.Advice:s.Training.Plans?.[mode]||'Learning this combination')
 put('summary',s.Summary)
 fields('dyn',q?.Done?Object.entries({'Balance':d.Balance||'—','Understeer':d.Under.toFixed(2)+' s','Oversteer':d.Over.toFixed(2)+' s','Wheelspin':d.Spin.toFixed(2)+' s','Brake vs ref':d.Efficiency?Math.round(d.Efficiency)+'%':'—','Peak load':d.PeakG.toFixed(2)+' g','Gear / ref':d.Comparable?d.Gear+' / '+d.RefGear:'—','Shifts':d.Shifts,'Pickup delay':d.PickupKnown?signed(d.PickupDelay)+' s':'—'}):[])
 put('dynamicAdvice',q?.Done?d.Advice:'Complete a zone or select Previous lap.')
 }
 if(tab==='Strategy'){
 fields('opponents',[['Ahead',race.Ahead],['Behind',race.Behind]].map(([label,g])=>[label,g.ID>0?'#'+g.ID+' · '+(g.Seconds>0?g.Seconds.toFixed(1)+' s':Math.round(g.Metres)+' m')+' · '+signed(g.Closing)+' m/s'+(g.Catch>0?' · catch in '+Math.round(g.Catch)+' s':''):'—']))
 put('pitTips',[race.PitTip,race.FuelTip,race.StopComparison].filter(Boolean).join(' '))
 put('tyreTips',race.TyreTip);put('damage',race.DamageTip)
 }
 put('setup',s.Training.Setup||'Waiting for repeatable handling evidence')
}
function labelLap(x){return (x.Best?'★ ':'')+fmt(x.Seconds)+' · '+(x.Source==='import'?(x.Label||'Imported'):'Lap '+x.Number)+' · '+new Date(x.Date).toLocaleString()}
function choices(){
 const a=recordings.find(x=>x.ID===+$('lapA').value)
 choose('lapB',[['','Solo'],...recordings.filter(x=>x.Name===a?.Name&&Math.abs(x.Length-a.Length)<2&&x.ID!==a.ID).map(x=>[x.ID,labelLap(x)])])
 if(!$('lapB').value&&$('lapB').length>1){const best=recordings.find(x=>x.Best&&x.Name===a.Name&&x.ID!==a.ID);if(best)$('lapB').value=best.ID;else $('lapB').selectedIndex=1}
}
$('lapA').onchange=choices
let requestID=0
async function loadLap(){
 const id=++requestID
 playing=false;put('play','Play')
 const a=$('lapA').value,b=$('lapB').value
 if(!a){put('description','Finish a clean lap to unlock replay.');return}
 const pair=await Promise.all([api('lap?id='+a),b?api('lap?id='+b):null])
 if(id!==requestID)return
 ;[A,B]=pair
 $('export').href='/lap?id='+a+'&download=1'
 put('description',A.Name+' · '+labelLap(A)+(B?' · '+signed(A.Seconds-B.Seconds)+' s vs selected lap':''))
 const report=$('report');report.replaceChildren()
 for(const [i,q] of (A.Zones||[]).entries()){
 const btn=document.createElement('button')
 let delta=q.Loss
 if(B)delta=aligned(A.Samples,q.End)-aligned(A.Samples,q.Start)-aligned(B.Samples,q.End)+aligned(B.Samples,q.Start)
 btn.textContent='Z'+(i+1)+' · '+signed(delta)+' s'
 btn.className=delta>.09?'loss':'fast';btn.onclick=()=>seek(aligned(A.Samples,q.Mark))
 const p=document.createElement('p');p.textContent=q.Advice?'Recorded coach · '+q.Advice:''
 report.append(btn,p)
 }
 if(!report.children.length)put('report','No recorded zone feedback. Use the charts to compare traces.')
 seek(0)
}
$('loadLap').onclick=loadLap
async function library(target){
 recordings=(await api('history'))||[]
 choose('lapA',recordings.map(x=>[x.ID,x.Name+' · '+labelLap(x)]),target||$('lapA').value)
 choices()
 choose('combo',[...new Set(recordings.map(x=>x.Name))].map(n=>[n,n]))
 sessions()
 if(tab==='Replay'&&(!A||target||A.ID!==+$('lapA').value))await loadLap()
}
function sessions(){
 const ids=new Map()
 for(const x of recordings)if(x.Name===$('combo').value)ids.set(x.Session,new Date(x.Date).toLocaleString())
 choose('session',[['','All sessions'],...[...ids].map(([id,name])=>[id,name])])
 historyList()
}
function historyList(){
 const laps=recordings.filter(x=>x.Name===$('combo').value&&(!$('session').value||x.Session===$('session').value))
 const root=$('laps');root.replaceChildren()
 const times=laps.filter(x=>x.Source!=='import').map(x=>x.Seconds)
 const avg=times.reduce((s,t)=>s+t,0)/times.length
 put('reportText',times.length?times.length+' driven laps · best '+fmt(Math.min(...times))+' · average '+fmt(avg)+' · standard deviation '+Math.sqrt(times.reduce((s,t)=>s+(t-avg)**2,0)/times.length).toFixed(2)+' s':laps.length?'Imported comparisons only':'No saved laps yet.')
 for(const x of laps){
 const row=document.createElement('div'),b=document.createElement('button'),link=document.createElement('a')
 row.className='line';b.textContent='Replay';b.onclick=()=>{$('lapA').value=x.ID;choices();A=null;location.hash='Replay'}
 link.href='/lap?id='+x.ID+'&download=1';link.textContent='Export'
 row.append(document.createTextNode(labelLap(x)),link,b);root.append(row)
 }
 const periods=new Map()
 for(const x of laps.filter(x=>x.Source!=='import').reverse()){
 const date=new Date(x.Date)
 if($('period').value==='Week')date.setUTCDate(date.getUTCDate()-(date.getUTCDay()+6)%7)
 const k=date.toISOString().slice(0,$('period').value==='Week'?10:7)
 periods.set(k,Math.min(periods.get(k)||Infinity,x.Seconds))
 }
 const {g,w,h}=canvas('progress'),points=[...periods],ts=[...periods.values()]
 let last
 points.forEach(([k,t],i)=>{
 const x=45+(w-90)*i/Math.max(1,ts.length-1),y=25+(h-55)*(t-Math.min(...ts))/Math.max(.01,Math.max(...ts)-Math.min(...ts))
 if(last)line(g,green,...last,x,y,2)
 dot(g,x,y,4,green);last=[x,y]
 if(i===0||i===points.length-1&&w>190){g.fillStyle='#ccd4da';g.fillText(fmt(t),x-30,y-10);g.fillText(k,x-35,h-6)}
 })
 put('trend',ts.length>1?signed(ts.at(-1)-ts[0])+' s across '+ts.length+' periods':'Recorded periods appear as you drive.')
}
$('combo').onchange=sessions;$('session').onchange=historyList;$('period').onchange=historyList
$('refresh').onclick=()=>library()
function renderGhost(s){
 const g=s.Ghost
 $('ghostLive').hidden=!g.Active
 put('mapLegend',g.Active?'Lime · car / Blue · ghost / Gold · brakes':'Lime · car / Gold · brakes')
 $('stopGhost').disabled=!g.Active
 put('targetName',g.Active?(g.Label||'Lap #'+g.ID)+' · '+fmt(g.Seconds):'Choose a target')
 put('targetHint',g.Active?g.Status:'Activate a compatible lap to see a second delta and hear corner comparisons. Your personal reference stays in place.')
 if(!g.Active)return
 put('ghostName','Ghost · '+(g.Label||'Lap #'+g.ID)+' / '+fmt(g.Seconds))
 fields('ghostFields',g.Valid?[['Delta',signed(g.Delta)+' s'],['Speed vs ghost',signed(g.SpeedDelta)+' km/h'],['Distance ahead',signed(g.DistanceDelta)+' m'],['Zone loss',g.Zone?signed(g.ZoneLoss)+' s':'—']]:[])
 put('ghostHint',g.Valid&&g.Zone?'Z'+g.Zone+' · '+(g.BrakeKnown?'Brake '+signed(g.BrakeOffset)+' m · ':'')+'Exit '+signed(g.ExitDelta)+' km/h · '+g.Advice:g.Status)
}
function action(label,fn){
 const b=document.createElement('button');b.textContent=label
 b.onclick=async()=>{b.disabled=true;try{await fn()}finally{b.disabled=false}}
 return b
}
async function setGhost(ID){
 const g=await api('ghost',{ID})
 renderGhost({...state,Ghost:g})
 if(ID)location.hash='Live'
 else notify('Ghost stopped. Personal coaching continues.')
}
$('stopGhost').onclick=()=>setGhost(0)
function matches(x){return state.Name&&state.Name===x.Name&&Math.abs(state.Length-x.Length)<=2}
async function references(){
 const laps=await api('history')
 const compatible=laps.filter(matches).sort((a,b)=>a.Seconds-b.Seconds)
 const own=compatible.filter(x=>x.Source!=='import')
 const root=$('targets');root.replaceChildren()
 put('pairName',state.Name?state.Name+'  /  '+Math.round(state.Length)+' m · '+compatible.length+' matching laps':'Start driving to match saved laps to the active car and layout.')
 $('refName').value=state.Name||'';$('refLength').value=state.Length||''
 if(!compatible.length)put('targets','Drive a clean lap or import a matching reference.')
 for(const x of compatible){
 const row=document.createElement('div');row.className='entry'
 const p=document.createElement('p'),bar=document.createElement('div'),time=document.createElement('strong')
 p.textContent=(x.Label|| (x.Source==='import'?'Imported lap':x.Source==='demo'?'Demo lap '+x.Number:'Lap '+x.Number))+' · '+new Date(x.Date).toLocaleString()+(x.Best?' · Personal best':'')
 bar.className='line';time.textContent=fmt(x.Seconds);bar.append(time)
 if(own.length)bar.append(document.createTextNode(signed(x.Seconds-own[0].Seconds)+' s vs best'))
 const other=own.filter(y=>y.ID!==x.ID).sort((a,b)=>b.ID-a.ID)[0]
 if(other)bar.append(action('Compare',async()=>{
 await library(other.ID);$('lapB').value=x.ID
 await loadLap();location.hash='Replay'
 }))
 bar.append(action('Use ghost',()=>setGhost(x.ID)))
 row.append(p,bar);root.append(row)
 }
 await catalogView(false)
}
async function catalogView(refresh){
 const data=await api('catalog',refresh?{}:undefined)
 $('syncCatalog').disabled=!data.Configured
 put('syncInfo',!data.Configured?'Set APEX_HUNTER_CATALOG to a trusted HTTPS manifest to browse shared laps. Local imports work offline.':data.Updated?'Cached '+new Date(data.Updated).toLocaleString():'Sync to load available references.')
 const root=$('community');root.replaceChildren()
 const entries=(data.Entries||[]).filter(matches)
 if(data.Updated&&!entries.length)put('community','No matching community laps.')
 for(const item of entries){
 const row=document.createElement('div');row.className='entry'
 const p=document.createElement('p');p.textContent=item.Driver+' · '+fmt(item.Seconds)+' · '+item.Description
 row.append(p,action('Save lap',async()=>{await api('catalog/import',{ID:item.ID});await references();notify('Saved to your reference library.')}))
 root.append(row)
 }
}
$('syncCatalog').onclick=()=>catalogView(true)
$('reloadLibrary').onclick=()=>references()
$('upload').onclick=()=>$('importFile').click()
$('importButton').onclick=()=>location.hash='Library'
$('importFile').onchange=async e=>{
 const file=e.target.files[0];if(!file)return
 e.target.value=''
 if(file.size>32*1024*1024)return notify('Maximum import size is 32 MiB.')
 const Label=$('refLabel').value.trim()||file.name.slice(0,55)
 const raw=await file.text()
 let result
 if(/\.json$/i.test(file.name)){
 const lap=JSON.parse(raw);lap.Label=$('refLabel').value.trim()||lap.Label||Label
 result=await api('import',lap)
 }else{
 const Name=$('refName').value.trim(),Length=Number($('refLength').value)
 if(!Name||Length<20)return notify('Enter a car, layout and length before choosing your CSV.')
 result=await api('csv',{Name,Length,Label,CSV:raw})
 }
 await references()
 put('importStatus','Saved '+fmt(result.Seconds)+' · '+result.Name)
 notify(matches(result)?'Reference ready. Select Use ghost or Compare.':'Lap saved to History. Load its car and layout to use it live.')
}
let seconds=0
function seek(t){if(A){seconds=Math.max(0,Math.min(A.Seconds,t));render()}}
function render(){
 if(!A||tab!=='Replay')return
 const a=A.Samples,b=B?.Samples,p=a[idx(a,seconds,'T')]
 $('seek').value=seconds*10000/A.Seconds
 put('clock',fmt(seconds)+' / '+fmt(A.Seconds)+' · '+Math.round(p.D)+' m')
 track('circuit',a,p,b,A.Zones)
 put('key',{'Time loss':b?'Coral loss · lime gain vs selected lap over ~65 m':'Load a comparison to show time loss',Brake:'Coral above 15% brake','Line gap':b?'Coral above 2 m separation · blue within 2 m':'Select a comparison lap'}[$('heat').value])
 put('caption',Math.round(p.V)+' km/h · gear '+p.Gear+' · '+Number(p.LatG).toFixed(2)+' lateral g'+(b?' · '+signed(p.T-aligned(b,p.D))+' s':''))
 const {g,w,h}=canvas('graphs')
 const bins=Math.floor(w),maxV=Math.max(100,...[a,b].filter(Boolean).map(arr=>arr.reduce((m,x)=>Math.max(m,x.V),0)))
 for(const [row,[key,name,low,high]] of [['V','Speed',0,maxV],['B','Brake',0,1],['G','Throttle',0,1],['Steer','Steer',-1,1],['Gear','Gear',-1,9]].entries()){
 const top=row*h/5
 g.fillStyle='#cad4db';g.fillText(name+'  '+p[key].toFixed(key==='Gear'?0:2),4,top+13)
 line(g,grey,0,top+74,w,top+74)
 for(const arr of [b,a]){
 if(!arr)continue
 g.beginPath();g.strokeStyle=arr===a?green:blue;g.lineWidth=1.6
 for(let i=0;i<bins;i++){
 const v=arr[idx(arr,i*A.Length/bins)][key]
 g.lineTo(i,top+73-50*Math.max(0,Math.min(1,(v-low)/(high-low))))
 }
 g.stroke()
 }
 }
 const x=p.D*w/A.Length;line(g,'white',x,0,x,h)
}
$('graphs').onclick=e=>{if(A)seek(aligned(A.Samples,e.offsetX*A.Length/$('graphs').clientWidth))}
$('heat').onchange=render
$('seek').oninput=e=>{if(A)seek(e.target.value*A.Seconds/10000)}
$('play').onclick=()=>{if(!A)return;if(seconds>=A.Seconds)seek(0);playing=!playing;put('play',playing?'Pause':'Play');lastDraw=performance.now()}
setInterval(()=>{if(playing){const now=performance.now();seek(seconds+(now-lastDraw)*Number($('rate').value)/1000);lastDraw=now;if(seconds>=A.Seconds){playing=false;put('play','Play')}}},60)
window.onresize=()=>{if(tab==='Replay')render();if(tab==='History')historyList()}
async function checkVersion(){
 if(!$('updates').checked){put('updateStatus','');return}
 try{
 const res=await fetch('https://api.github.com/repos/nasticmc/apex-hunter/releases/latest')
 if(!res.ok)throw Error()
 const {tag_name}=await res.json()
 put('updateStatus',tag_name===config.Version?'Up to date':'Latest published version · '+tag_name)
 }catch{put('updateStatus','No public release available. Check GitHub while signed in.')}
}
$('updates').checked=localStorage.checkUpdates==='yes'
$('updates').onchange=()=>{localStorage.checkUpdates=$('updates').checked?'yes':'no';checkVersion()}
if(reviewing){
 document.title='Apex Hunter · Session review'
 $('Live').hidden=true
 $('importButton').hidden=true
 document.querySelector('header .line').remove()
 const stop=document.createElement('button')
 stop.textContent='Stop review'
 document.querySelector('header').append(stop)
 put('diag','Session review · Saved laps on this PC · Read only')
 const ping=setInterval(()=>fetch('/ping').catch(()=>notify('Review server stopped. Open ApexHunter.exe to restart.')),30000)
 stop.onclick=async()=>{
  await api('exit',{})
  clearInterval(ping)
  document.querySelector('main').textContent='Review stopped. You can close this tab.'
 }
}else{
 update()
 if($('updates').checked)setTimeout(checkVersion,2000)
}
route()
