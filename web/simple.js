'use strict'

// History belongs to the current draft and orientation. Locks are editing aids.
let expertMode = false, locks = new Set(), past = [], future = [], editGroup
const hiddenPrefix = '# studio-hidden '
const say = (a,b) => document.documentElement.lang === 'en' ? b : a
function resetTools() {
  locks.clear()
  past = []
  future = []
  editGroup = null
}
function snapshot() {
  return {layout:p.Layout,audio:p.ShowSpectrum,index:sel,locks:[...locks]}
}
function remember(group) {
  if (group && group === editGroup) return
  editGroup = group
  past.push(snapshot())
  if (past.length > 50) past.shift()
  future = []
  if ($('#undo-layer')) {
    $('#undo-layer').disabled = false
    $('#redo-layer').disabled = true
  }
}
function travel(from,to) {
  if (!from.length) return
  editGroup = null
  to.push(snapshot())
  const x = from.pop()
  p.Layout = x.layout
  p.ShowSpectrum = x.audio
  sel = x.index
  locks = new Set(x.locks)
  mark()
  view()
}
function simpleLayers() {
  return lines().map((line,i)=>{
    const hidden = line.startsWith(hiddenPrefix)
    const e = parse(hidden ? line.slice(hiddenPrefix.length) : line,i)
    return e && {...e,hidden}
  }).filter(Boolean)
}
function readings() {
  return [
    ['cpu_temp','CPU · '+say('Temperatur','Temperature')],
    ['gpu_temp','GPU · '+say('Temperatur','Temperature')],
    ['gpu_hotspot','GPU · Hotspot'],['cpu_power','CPU · Watt'],['gpu_power','GPU · Watt'],
    ['cpu','CPU · '+say('Auslastung','Load')],['gpu','GPU · '+say('Auslastung','Load')],
    ['ram','RAM'],['fps','FPS'],['cpu_mhz','CPU · MHz'],
  ]
}
function options(parent,title,pairs,value,fn) {
  const box = el('label',parent,title,'easy-field')
  const n = el('select',box)
  for(const [id,label] of pairs) el('option',n,label).value=id
  n.value=value
  n.onchange=()=>fn(n.value)
  return n
}
function pickElement() {
  const modal=showDialog(), picker=el('div',modal,null,'easy-picker')
  el('h2',picker,say('Element hinzufügen','Add element'))
  const tiles=el('div',picker,null,'easy-tiles')
  const wide=p.C.orientation==='landscape'
  function tile(title,sample,fn) {
    const b=btn(tiles,'',()=>{$('#dialog').close();fn()})
    el('span',b,sample)
    el('strong',b,title)
    return b
  }
  const insert=(kind,props)=>()=>addSimple(kind,props)
  tile(say('Text','Text'),'Aa',insert('text',{text:say('Mein Text','My text')}))
  tile(say('Sensorwert','Sensor'),'54 °C',insert('text',{text:'{cpu_temp}'}))
  tile(say('Balken','Bar'),'▰▰▰▱▱',insert('bar',{h:wide?'5':'1.4'}))
  tile(say('Ring','Ring'),'◔ 65%',insert('ring',{w:wide?'7':'32',h:wide?'29':'7.7'}))
  tile(say('Uhrzeit','Clock'),'21:07',insert('text',{text:'{time_short}'}))
  tile(say('Datum','Date'),'31.12.',insert('text',{text:'{date}'}))
  tile(say('Spektrum','Spectrum'),'▂▅▇▃▆▂',insert('spectrum',{h:wide?'26':'8'}))
  tile(say('Fläche','Rectangle'),'▬',insert('rect',{h:wide?'18':'6'}))
  tile(say('Trennlinie','Divider'),'────',insert('rect',{color:'#65F0CD',h:wide?'0.65':'0.16'}))
  const images=stillImages()
  if(images.length) tile(say('Bild','Image'),'▧',insert('image',{file:images[0],h:wide?'32':'12'}))
  tile(say('Medien & Animation','Media & animation'),'▷ GIF',()=>{tab=2;view()})
  note(picker,say('Bilder zuerst unter Medien laden. GIF und Video laufen als Hintergrund.','Load images in Media first. GIFs and videos play as backgrounds.'))
}
function stillImages(){return D.Media.filter(n=>/\.(png|jpe?g|webp|bmp)$/i.test(n))}
function addSimple(kind,props,copy) {
  const all=simpleLayers()
  if(all.length>=200) return msg(say('Maximal 200 Ebenen','Maximum of 200 layers'),true)
  remember()
  const e=copy ? structuredClone(copy) : parse(kind+' '+base[kind],0)
  const v=e.obj, wide=p.C.orientation==='landscape'
  if(!copy) Object.assign(v,{anchor:'c',w:wide?'26':'70',h:wide?'13':'4'},props)
  const bounds=$('#screen').getBoundingClientRect()
  const occupied=[...document.querySelectorAll('#layers .layer')].map(n=>n.getBoundingClientRect())
  let best=Infinity
  for(const y of [50,40,60,30,70,20,80,10,90]) for(const x of wide?[50,30,70,16,84]:[50]) {
    const a=v.anchor||'tl'
    const w=+v.w* bounds.width/100 || 30,h=+v.h*bounds.height/100||16
    const l=bounds.left+x*bounds.width/100-w*(a.includes('l')?0:a.includes('r')?1:0.5)
    const t=bounds.top+y*bounds.height/100-h*(a.includes('t')?0:a.includes('b')?1:0.5)
    let score=occupied.reduce((s,b)=>s+Math.max(0,Math.min(l+w,b.right)-Math.max(l,b.left))*Math.max(0,Math.min(t+h,b.bottom)-Math.max(t,b.top)),0)
    if(l<bounds.left||l+w>bounds.right||t<bounds.top||t+h>bounds.bottom) score+=1e7
    if(score<best){best=score;v.x=String(x);v.y=String(y)}
  }
  if(kind==='spectrum')p.ShowSpectrum=true
  sel=e.i=lines().length
  change(e)
  view()
}
function layerActions(parent,e) {
  const l=lines(), i=e.i, frozen=locks.has(i)
  function action(label,fn,disabled=false) {
    btn(parent,label,()=>{
      sel=i
      if(fn)fn()
      view()
    }).disabled=disabled
  }
  action(frozen?say('Entsperren','Unlock'):say('Sperren','Lock'),()=>frozen?locks.delete(i):locks.add(i))
  action(e.hidden?say('Einblenden','Show'):say('Ausblenden','Hide'),()=>{
    remember()
    l[i]=e.hidden?l[i].slice(hiddenPrefix.length):hiddenPrefix+l[i]
    p.Layout=l.join('\n')
    mark()
  },frozen)
  action(tr('Duplizieren'),()=>addSimple(e.kind,{},e),frozen)
  action(tr('Entfernen'),()=>{
    remember()
    l.splice(i,1)
    locks=new Set([...locks].map(k=>k>i?k-1:k))
    p.Layout=l.join('\n')
    sel=-1
    mark()
  },frozen)
}
function simplePanel(d) {
  const r=row(d)
  btn(r,say('＋ Element hinzufügen','＋ Add element'),pickElement,'primary').id='add-element'
  const undo=btn(r,say('Rückgängig','Undo'),()=>travel(past,future))
  undo.id='undo-layer'
  undo.disabled=!past.length
  const redo=btn(r,say('Wiederholen','Redo'),()=>travel(future,past))
  redo.id='redo-layer'
  redo.disabled=!future.length
  const all=simpleLayers(), e=all.find(x=>x.i===sel)||all[0]
  if(!e)return
  sel=e.i
  const names={text:'Text',bar:say('Balken','Bar'),rect:say('Fläche','Rectangle'),ring:'Ring',spectrum:say('Spektrum','Spectrum'),image:say('Bild','Image'),weather:say('Wetter','Weather'),forecast:say('Vorhersage','Forecast'),calendar:say('Kalender','Calendar'),procs:say('Prozesse','Processes')}
  const labels=all.map((x,i)=>[String(x.i),(i+1)+' · '+(names[x.kind]||x.kind)+'  '+(x.obj.text||x.obj.value||x.obj.color||'')+(x.hidden?' · '+say('ausgeblendet','hidden'):'')+(locks.has(x.i)?' · '+say('gesperrt','locked'):'')])
  options(d,say('Ebene','Layer'),labels,String(sel),v=>{sel=+v;view()}).id='layer-choice'
  layerActions(row(d),e)
  spectrumControl(d)
  if(e.hidden||locks.has(sel))return
  const box=card(say('Gestaltung','Appearance'))
  const v=e.obj
  function set(k,value,group){remember(group);v[k]=String(value);change(e)}
  if(e.kind==='text'||e.kind==='ring'){
    const txt=field(box,'Text',v.text||'',value=>set('text',value,txt))
    const pairs=[['',say('Messwert einfügen …','Insert reading …')],...readings(),['time_short',say('Uhrzeit','Clock')],['date',say('Datum','Date')],...D.Columns.map(c=>['@'+c+'@',c])]
    const n=options(box,say('Live-Wert','Live value'),pairs,'',value=>{
      if(!value)return
      const token=value.startsWith('@')?value:'{'+value+'}'
      if(/^(\{\w+\}|@\w+@)$/.test(txt.value))txt.value=token
      else txt.setRangeText(token,txt.selectionStart,txt.selectionEnd,'end')
      set('text',txt.value)
      n.value=''
      txt.focus()
    })
  }
  if(e.kind==='bar'||e.kind==='ring')options(box,say('Messwert','Metric'),readings(),v.value,k=>{
    remember()
    if(e.kind==='ring'&&v.text==='{'+v.value+'}')v.text='{'+k+'}'
    v.value=k;change(e);view()
  })
  if(e.kind==='image')options(box,say('Bild','Image'),stillImages().map(n=>[n,n]),v.file,x=>set('file',x))
  const g=grid(box)
  function slider(k,label,defaultValue,max){
    const a=el('label',g,label,'easy-field')
    const n=el('input',a)
    n.type='range';n.min=k==='opacity'?0:1;n.max=max;n.value=v[k]??defaultValue
    n.oninput=()=>set(k,n.value,n)
  }
  if(['text','ring'].includes(e.kind))slider('size',say('Schriftgröße','Font size'),3,80)
  slider('w',say('Breite','Width'),20,100)
  if(e.kind!=='text')slider('h',say('Höhe','Height'),4,100)
  slider('opacity',say('Deckkraft','Opacity'),100,100)
  if(e.kind!=='image'){
    const col=el('input',el('label',g,say('Farbe','Color'),'easy-field'))
    col.type='color';col.value=/^#[\da-f]{6}$/i.test(v.color)?v.color:'#ffffff'
    col.oninput=()=>set('color',col.value,col)
  }
  note(box,say('In der Vorschau ziehen. Am Eckpunkt skalieren. Alt hält die Position frei von Hilfslinien.','Drag in the preview. Resize using the corner. Hold Alt to disable snapping.'))
}

function enableHandles(box,e,w,h) {
  const grip=sel===e.i && !locks.has(e.i) ? el('span',box,null,'resize-grip') : null
  box.oncontextmenu=ev=>{
    ev.preventDefault()
    sel=e.i
    view()
    const menu=showDialog()
    el('h3',menu,say('Ebene bearbeiten','Edit layer'))
    const actions=row(menu)
    layerActions(actions,e)
    actions.addEventListener('click',()=>$('#dialog').close())
  }
  if(locks.has(e.i)){box.style.cursor='default';return}
  box.onpointerdown=ev=>{
    if(ev.button!==0||!ev.isPrimary)return
    ev.preventDefault()
    const resize=ev.target===grip, v=e.obj, x=+v.x||0,y=+v.y||0
    const width=+v.w||20,height=+v.h||4,size=+v.size||3
    const guides=[50]
    const rows=[50]
    for(const item of elements()){
      if(item.i===e.i||item.kind==='spectrum'&&!p.ShowSpectrum)continue
      guides.push(+item.obj.x||0)
      rows.push(+item.obj.y||0)
    }
    const clamp=(n,min,max)=>Math.min(max,Math.max(min,n)).toFixed(2)
    let moved=false
    sel=e.i
    function move(t){
      if(t.pointerId!==ev.pointerId)return
      const direction=p.C.flip==='true'?-1:1
      const dx=(t.clientX-ev.clientX)*direction,dy=(t.clientY-ev.clientY)*direction
      if(!moved && Math.abs(dx)+Math.abs(dy)<3)return
      if(!moved)remember()
      moved=true
      const align=(n,list,dimension)=>t.altKey?undefined:list.find(a=>Math.abs(a-n)*dimension<400)
      const xx=x+dx*100/w, yy=y+dy*100/h
      const a=align(xx,guides,w), b=align(yy,rows,h)
      if(resize){
        v.w=clamp(width+dx*100/w,1,100)
        if(e.kind==='text')v.size=clamp(size+dy*100/Math.min(w,h)/2,1,80)
        else v.h=clamp(height+dy*100/h,0.1,100)
      } else {
        v.x=clamp(a??xx,0,100)
        v.y=clamp(b??yy,0,100)
      }
      change(e)
      if(!resize)for(const [axis,value] of [['left',a],['top',b]])if(value!=null)
        el('div',$('#layers'),null,'snap-'+axis).style[axis]=value+'%'
    }
    function finish(){
      document.removeEventListener('pointermove',move)
      document.removeEventListener('pointerup',finish)
      document.removeEventListener('pointercancel',finish)
      window.removeEventListener('blur',finish)
      view()
    }
    document.addEventListener('pointermove',move)
    document.addEventListener('pointerup',finish)
    document.addEventListener('pointercancel',finish)
    window.addEventListener('blur',finish)
  }
}
document.addEventListener('keydown',ev=>{
  if(tab!==1||expertMode||pending||p?.C.layout!=='custom'||$('dialog[open]')||
     ev.target.closest('input,textarea,select,[contenteditable]')||!(ev.ctrlKey||ev.metaKey))return
  const key=ev.key.toLowerCase()
  if(key!=='z'&&key!=='y')return
  ev.preventDefault()
  if(key==='y'||ev.shiftKey)travel(future,past)
  else travel(past,future)
})
