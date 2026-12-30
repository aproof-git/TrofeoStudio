'use strict'

// A wizard draft is independent of the editor and active LCD profile.
$('#setup').onclick = () => {
  if (!pending && !dirty && !rawBad) return openSetup()
  msg(tr(dirty ? 'Entwurf zuerst speichern.' : 'Eingaben prüfen oder Vorgang abwarten.'), true)
}
function openSetup() {
  const box = $('#wizard')
  if (box.open) return
  const version = D.DB.Version
  let lang = D.UILanguage, display = lang, direction = 'portrait', design = D.Factory[0].ID
  let source = D.Platform === 'linux' ? 'hwmon' : 'http://127.0.0.1:8085'
  let page = 0, busy = false, scan, imageURL, login = false, name = ''
  let bindings = {}
  const id = 'user-' + crypto.randomUUID().slice(0,12)
  const t = (de,en) => lang === 'de' ? de : en
  const languages = [['de','Deutsch'],['en','English']]

  function draft() {
    const x = oriented(D.Factory.find(v => v.ID === design), direction)
    x.ID = id
    x.Name = name.trim() || x.Name + t(' · Mein LCD',' · My LCD')
    x.Log = false
    x.LocalActivation = true
    x.Bindings = {...bindings}
    Object.assign(x.C,{language:display,lhm:source?'true':'false',perf_log:'false'})
    if (source) x.C.lhm_url = source
    for (const [k,field] of Object.entries({RAD:'lhm_cpu_fan',REAR:'lhm_case_fan',PUMP:'lhm_pump',TOP:''})) {
      const reading = scan?.List.find(item => item.ID === bindings[k])
      if (field) x.C[field] = reading?.Name || ''
      else x.Top = reading?.Name || ''
    }
    return x
  }
  function release() {
    if (imageURL) URL.revokeObjectURL(imageURL)
    imageURL = null
  }
  box.onclose = release
  box.oncancel = e => { if (busy) e.preventDefault() }
  async function run(task) {
    if (busy) return
    const scroll = box.querySelector('.setup-content').scrollTop
    busy = true
    const err = box.querySelector('[role=alert]')
    err.textContent = t('Bitte warten …','Please wait …')
    const controls = [...box.querySelectorAll('button,select,input')].filter(n => !n.disabled)
    controls.forEach(n => n.disabled = true)
    try {
      await task()
      err.textContent = ''
    } catch (e) {
      err.textContent = e.message
    } finally {
      controls.forEach(n => n.disabled = false)
      busy = false
      if (page===2) box.querySelector('.setup-content').scrollTop=scroll
    }
  }
  function drawStep() {
    release()
    box.replaceChildren()
    box.lang = lang
    const cooling = {RAD:'Radiator',REAR:t('Heck','Rear'),TOP:t('Oben','Top'),PUMP:t('Pumpe','Pump')}
    const steps = [t('Willkommen','Welcome'), 'Display', t('Sensoren','Sensors'),
      t('Startprofil','Starter profile'), 'System', t('Prüfen und speichern','Review and save')]
    el('small',box,'TROFEO STUDIO  /  '+ (page+1)+' · 6')
    const title=el('h2',box,steps[page])
    title.id='setup-title'
    title.tabIndex=-1
    const bar=el('progress',box)
    bar.max=6
    bar.value=page+1
    const area=el('div',box,null,'setup-content')
    const error=el('p',box)
    error.setAttribute('role','alert')
    const actions=row(box)
    function choice(title,items,current,change) {
      const label=el('label',area,title)
      const n=el('select',label)
      for (const [key,text] of items) n.add(new Option(text,key))
      n.value=current
      n.onchange=()=>change(n.value)
      return n
    }
    const yes=t('Ja','Yes'), no=t('Nein','No')
    if (page===0) {
      choice('Studio',languages,lang,v=>{lang=v;drawStep()})
      note(area,t('Richte dein Trofeo Vision 9.16 ein. Wir erstellen ein neues Profil. Deine bisherigen Profile und die aktuelle Anzeige bleiben erhalten.','Set up your Trofeo Vision 9.16. We will create a new profile and keep your existing profiles and display unchanged.'))
      if (D.DB.Setup==='pending') btn(area,t('Überspringen','Skip'),()=>run(async()=>{
        await api('skipSetup',{Version:version})
        box.close()
        await init(p.ID,tab)
      })).id='skip-setup'
    } else if (page===1) {
      note(area,D.Offline ? t('Offline · Vorschau ohne USB','Offline · preview without USB') :
        t('Trofeo Vision 9.16 · Anschluss vor dem Anwenden prüfen.','Trofeo Vision 9.16 · check the connection before applying.'))
      choice(t('Ausrichtung','Orientation'),[['portrait',t('Hochformat','Portrait')+' · 462 × 1920'],['landscape',t('Querformat','Landscape')+' · 1920 × 462']],direction,v=>direction=v)
      choice(t('LCD-Sprache','LCD language'),languages,display,v=>display=v)
    } else if (page===2) {
      const sources=[['http://127.0.0.1:8085','LibreHardwareMonitor · 127.0.0.1:8085'],['',t('Später einrichten','Set up later')]]
      if (D.Platform==='linux') sources.unshift(['hwmon','Linux · hwmon'])
      choice(t('Quelle','Source'),sources,source,v=>{source=v;scan=null;bindings={};drawStep()})
      if (source) {
        btn(area,t('Sensoren prüfen','Check sensors'),()=>run(async()=>{
          try {
            const result=await api('inspect',{P:draft()})
            if (!result.List?.length) throw Error()
            scan=result
          } catch {
            scan=null
            drawStep()
            box.querySelector('[role=alert]').textContent=source==='hwmon'
              ? t('hwmon-Zugriff prüfen oder später einrichten.','Check hwmon access or set up later.')
              : t('LHM-Webserver auf Port 8085 starten oder später einrichten.','Start the LHM web server on port 8085 or set up later.')
            return
          }
          drawStep()
        })).id='scan-setup'
        if (scan) {
          note(area,t('Momentaufnahme. Prüfe Lüfter und Pumpe anhand der Verkabelung.','Snapshot. Check fan and pump wiring before assigning channels.'))
          const used = new Set()
          for (const key of D.Columns.filter(k=>k!=='DELTA')) {
            const available=scan.List.filter(r=>r.Unit===unitOf(key))
            const matched=available.find(r=>r.Matched?.includes(key))
            const value=bindings[key]||''
            const items=[['',t('Standard','Default')+' · '+(matched?.Name || '—')],['off',t('Nicht verbaut','Not installed')],
              ...available.map(r=>[r.ID,r.Value.toLocaleString(lang,{maximumFractionDigits:2})+' '+r.Unit+' · '+r.Label])]
            const n=choice(cooling[key]||key,items,value,v=>{
              if(v) bindings[key]=v
              else delete bindings[key]
              box.querySelector('#scan-setup').click()
            })
            n.id='setup-'+key
            if (value && value!=='off' && !available.some(r=>r.ID===value)) {
              n.add(new Option(t('Quelle fehlt','Source missing'),value,true,true))
              error.textContent=t('Fehlende Zuordnung korrigieren.','Correct missing mappings.')
            }
            const actual=value || matched?.ID
            if (actual && actual!=='off') {
              if (used.has(actual)) error.textContent=t('Messpunkt mehrfach gewählt. Zuordnung prüfen.','Reading used twice. Check the mappings.')
              used.add(actual)
            }
          }
        }
      }
    } else if (page===3) {
      choice(t('Vorlage','Template'),D.Factory.map(x=>[x.ID,x.Name]),design,v=>{design=v;drawStep()})
      const input=el('input',el('label',area,t('Profilname','Profile name')))
      input.value=name
      input.placeholder=draft().Name
      input.oninput=()=>name=input.value
      btn(area,t('PNG-Vorschau','PNG preview'),()=>run(async()=>{
        const blob=await api('preview',{P:draft(),Mode:'idle'})
        release()
        imageURL=URL.createObjectURL(blob)
        img.src=imageURL
        img.hidden=false
      }))
      const img=el('img',area)
      img.alt=t('Profilvorschau','Profile preview')
      img.hidden=true
    } else if (page===4) {
      note(area,D.DataDir)
      note(area,t('Profile und Einstellungen bleiben lokal. CSV- und Performance-Protokolle sind im neuen Profil aus.','Profiles and settings stay local. CSV and performance logs are off for this profile.'))
      if (!D.Offline) {
        choice(t('Studio-Autostart','Studio autostart'),[['keep',t('Unverändert','Leave unchanged')],['on',t('Einrichten oder ersetzen','Enable or replace')]],login?'on':'keep',v=>login=v==='on')
        if(D.Platform==='windows') note(area,t('Den LCD-Treiber unter Windows separat einrichten.','Configure Windows LCD driver startup separately.'))
      }
    } else {
      const x=draft()
      el('h3',area,x.Name)
      note(area,'Studio · '+lang.toUpperCase()+' / LCD · '+display.toUpperCase())
      note(area,(direction==='portrait'?t('Hochformat','Portrait'):t('Querformat','Landscape'))+' · '+(source||t('Ohne Sensoren','Sensors off')))
      note(area,t('Autostart ändern · ','Change autostart · ')+(login?yes:no))
      note(area,t('Nach dem Speichern kannst du das neue Profil mit „Auf LCD anwenden“ aktivieren.','After saving, choose “Apply to LCD” to activate the new profile.'))
    }
    btn(actions,t('Abbrechen','Cancel'),()=>box.close()).id='cancel-setup'
    el('span',actions,null,'space')
    if(page) btn(actions,t('Zurück','Back'),()=>{page--;drawStep()})
    const next=btn(actions,page===5?t('Profil speichern','Save profile'):t('Weiter','Next'),()=>{
      if(page<5) {page++;drawStep();return}
      run(async()=>{
        const x=draft()
        await api('setup',{P:x,Mode:lang,Version:version})
        box.close()
        await init(x.ID)
        if(login) {
          try {await api('login',{Mode:'on'})}
          catch(e) {return msg(t('Profil gespeichert. Autostart fehlgeschlagen. ','Profile saved. Autostart failed. ')+e.message,true)}
        }
        msg(t('Profil gespeichert. Jetzt auf LCD anwenden.','Profile saved. Apply it to the LCD when ready.'))
      })
    },'primary')
    next.id='next-setup'
    next.disabled=page===2 && !!source && (!scan || !!error.textContent)
    box.scrollTop=0
    if(box.open) box.querySelector('h2').focus()
  }
  drawStep()
  box.showModal()
}
