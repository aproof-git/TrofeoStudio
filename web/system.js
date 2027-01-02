'use strict'

function systemCenter() {
  const de = document.documentElement.lang === 'de'
  const t = (a,b) => de ? a : b
  const fmt = date => new Date(date).toLocaleString(de ? 'de-DE' : 'en-US')
  const labels = {ok:'OK',warn:t('Hinweis','Warning'),error:t('Fehler','Error'),unknown:t('Unbekannt','Unknown')}
  const errors = {
    'backup.running':t('Vor der Wiederherstellung LCD-Dienst stoppen.','Stop LCD output before restoring.'),
    'backup.missing':t('Sicherung fehlt.','Backup missing.'),
    'backup.invalid':t('Sicherung beschädigt oder inkompatibel. Andere Version wählen.','Backup damaged or incompatible. Choose another version.'),
    'backup.verify':t('Prüfung fehlgeschlagen. Rücksicherung angefordert.','Verification failed. Rollback requested.'),
    'backup.large':t('Sicherung überschreitet das Größenlimit.','Backup exceeds the size limit.'),
    'startup.verify':t('Autostart konnte nicht bestätigt werden. Systemeintrag prüfen.','Could not verify autostart. Check the system entry.'),
    'startup.unknown':t('Autostart unklar. Einträge im Betriebssystem prüfen.','Unable to determine startup state. Check system settings.'),
  }
  function report(parent,level,title,detail) {
    const line=el('div',parent,null,'health-line')
    el('span',line,labels[level],'health-flag '+level)
    el('strong',line,title)
    el('span',line,detail)
  }
  function go(to) {tab=to;view()}
  nativeDisplayCard(t)
  updateCard(t)
  const healthBox=card(t('Systemzustand','System Health Center'))
  const buttons=row(healthBox)
  btn(buttons,t('Erneut prüfen','Recheck'),view,'primary').id='health-retry'
  btn(buttons,tr('Sensoren'),()=>go(3))
  btn(buttons,tr('Medien'),()=>go(2))
  btn(buttons,tr('Prüfung'),()=>go(5))
  const stamp=note(healthBox,t('Prüfung läuft …','Checking …'))
  const rows=el('div',healthBox)
  rows.id='health-results'
  rows.setAttribute('aria-live','polite')
  const startupBox=card(t('Studio-Autostart','Studio autostart'))
  const state=el('div',startupBox)
  state.id='startup-state'
  const controls=row(startupBox)
  const isLinux=D.Platform==='linux'
  note(startupBox,isLinux?t('XDG startet Studio bei der Desktop-Anmeldung. Der Watt-Dienst bleibt unabhängig.','XDG launches Studio at desktop login. The power service is independent.'):
    t('Die Windows-Aufgabe startet Studio. Der LCD-Treiber hat eine eigene Startkonfiguration.','The Windows task starts Studio. The LCD driver has separate startup settings.'))
  const backups=card(t('Sicherung und Wiederherstellung','Backup and recovery'))
  note(backups,t('StudioData/Backup enthält gespeicherte Profile, Zuordnungen und Konfigurationskopien. Medien, Logs und Autostart separat sichern. Dateien können Zugangsdaten enthalten.','StudioData/Backup contains saved profiles, mappings and configuration copies. Back up media, logs and startup settings separately. Files may contain credentials.'))
  const points=el('div',backups)
  points.id='backup-list'
  function failure(node,e) {
    if (!node.isConnected) return
    node.replaceChildren()
    report(node,'error',t('Prüfen','Check'),errors[e.message]||e.message)
  }
  async function mutate(fn) {
    if(pending)return
    pending=true
    document.querySelector('main').inert=true
    try {await fn()} catch(e){msg(errors[e.message]||e.message,true)}
    finally {pending=false;document.querySelector('main').inert=false}
  }
  function showStartup(s) {
    state.replaceChildren()
    controls.replaceChildren()
    const detail={
      on:t('Aktiv · Startpfad geprüft','Enabled · launch path verified'),
      off:t('Kein Studio-Eintrag','No Studio entry'),
      mismatch:t('Eintrag weicht ab oder ist deaktiviert. Pfad prüfen und bei Bedarf ersetzen.','Entry differs or is disabled. Check paths and replace if needed.'),
      multiple:t('Mehrere Aufgaben gefunden. In der Aufgabenplanung prüfen.','Multiple tasks found. Review Task Scheduler.'),
      unknown:t('Status nicht lesbar. Zugriffsrechte prüfen.','Unable to read status. Check permissions.'),
    }
    report(state,s==='on'||s==='off'?'ok':s==='unknown'?'unknown':'warn',isLinux?'XDG':'Task Scheduler',detail[s]||detail.unknown)
    if(D.Offline) return note(controls,t('Offline-Modus · Änderungen gesperrt','Offline mode · changes disabled'))
    if(!['on','off','mismatch'].includes(s)) return
    for(const mode of ['on','off']) {
      if(mode===s)continue
      const label=mode==='on'?tr('Studio-Autostart einrichten'):tr('Studio-Autostart entfernen')
      btn(controls,label,()=> {
        if(!confirm(label+'? '+(mode==='on'?t('Ein vorhandener Eintrag wird ersetzt.','This replaces any existing entry.') : '')))return
        mutate(async()=>{
          try {showStartup(await api('login',{Mode:mode}));msg(tr('Autostart geändert'))}
          catch(e) {showStartup(await api('loginStatus'));throw e}
        })
      })
    }
  }
  function showPoints(data) {
    points.replaceChildren()
    const kinds={profiles:t('Vor Profiländerung','Before profile change'),manual:t('Manuell','Manual'),restore:t('Vor Wiederherstellung','Before restore'),setup:t('Vor Einrichtung','Before setup'),apply:t('Vor Übernahme','Before apply')}
    const bar=row(points)
    const clean=()=>{
      if(!dirty&&!rawBad)return true
      msg(tr('Entwurf zuerst speichern.'),true)
      return false
    }
    const change=(op,Mode)=>mutate(async()=>showPoints(await api(op,{Version:D.DB.Version,Mode})))
    btn(bar,t('Jetzt sichern','Back up now'),()=>{if(clean())change('checkpoint','')},'primary').id='backup-now'
    const limit=el('input',el('label',bar,t('Behalten ','Keep ')))
    limit.type='number'
    limit.min=3
    limit.max=50
    limit.required=true
    limit.value=data.Limit
    btn(bar,t('Limit setzen','Set limit'),()=>{
      if(!limit.reportValidity())return
      if(+limit.value<data.Items.length&&!confirm(t('Ältere Sicherungen jetzt löschen?','Delete older backups now?')))return
      change('retention',limit.value)
    })
    if(!data.Items.length)return note(points,t('Keine neuen Sicherungspunkte. Ältere Dateisicherungen bleiben im Ordner.','No managed backups yet. Older files remain in the folder.'))
    note(points,t('Die neuesten Sicherungen stehen oben. Nach dem Wiederherstellen das Profil erneut anwenden.','Newest first. Reapply your profile after restoring.'))
    const list=el('div',points,null,'recovery-list')
    for(const point of data.Items) {
      const entry=el('div',list,null,'recovery-entry')
      const desc=el('div',entry)
      el('strong',desc,fmt(point.Time)+' · '+kinds[point.Kind])
      el('div',desc,point.Valid?point.Profiles+t(' Profile · ',' profiles · ')+(point.Active||t('Kein aktives Profil','No active profile')):errors['backup.invalid'])
      const restore=btn(entry,t('Wiederherstellen','Restore'),()=>{
        if(!clean()||!confirm(fmt(point.Time)+'\n'+t('Profilbibliothek ersetzen? Studio sichert den jetzigen Stand. Bei aktivem Profil in der Sicherung wird die LCD-Konfiguration neu erstellt.','Replace the profile library? Studio backs up the current state. If the backup has an active profile, its LCD configuration will be rebuilt.')))return
        mutate(async()=>{
          await api('restore',{Mode:point.ID,Version:D.DB.Version})
          await init(p.ID,6)
          msg(t('Wiederhergestellt. Profil prüfen und erneut anwenden.','Restored. Check and reapply the profile.'))
        })
      })
      restore.disabled=!point.Valid
    }
  }
  function showHealth(h) {
    if(!rows.isConnected)return
    stamp.textContent=fmt(h.Time)+' · '+t('Sensoren im Entwurf · Anzeige im aktiven Profil','Draft sensors · active display profile')
    D.Driver=h.Driver
    updateDriverStatus()
    const usb={
      connected:['ok',t('Unterstütztes USB-Gerät erkannt','Supported USB device detected')],
      permission:['error',isLinux?t('udev-Regel und Zugriffsrechte prüfen','Check udev rule and permissions'):t('Gerätestatus in Windows prüfen','Check device status in Windows')],
      missing:['warn',t('Kein Display erkannt. Kabel und USB-Anschluss prüfen.','No display detected. Check cable and USB port.')],
      unknown:['unknown',t('USB nicht geprüft. Verbindung am Gerät prüfen.','USB unverified. Check the display connection.')]
    }[h.USB]||['unknown','—']
    report(rows,usb[0],'USB',usb[1])
    report(rows,!h.Verified?'error':h.Driver?'ok':'warn','Trofeo Display',
      !h.Verified?t('Passendes Displaymodul aus demselben Paket verwenden.','Use the matching display module from this package.'):
      (h.Driver?tr('Treiber läuft'):tr('Treiber inaktiv'))+' · '+(h.Panel?h.Panel+' · '+tr(h.Orientation==='portrait'?'Hochformat':'Querformat'):tr('Noch kein Studio-Profil aktiv')))
    report(rows,h.Config||h.External||h.Issue?'error':'ok',t('Konfiguration','Configuration'),
      localMessage(h.Config||h.Issue)||(h.External?t('Externe Änderung prüfen.','Check external changes.'):t('Beide Ausrichtungen geprüft.','Both orientations checked.')))
    report(rows,h.Media?'error':'ok',tr('Medien'),h.Media?t('Datei prüfen · ','Check file · ')+h.Media:t('Verweise geprüft','References checked'))
    const sensor=h.Provider==='on'
    report(rows,sensor?'ok':h.Provider==='off'?'unknown':'error',p.C.lhm_url==='hwmon'?'hwmon':'LHM',
      sensor?h.Readings+tr(' Messpunkte')+' · '+h.Latency+' ms · '+fmt(h.Updated):
      h.Provider==='off'?t('Im Profil deaktiviert','Disabled for this profile'):t('Keine Werte. Quelle und Rechte prüfen.','No readings. Check source and permissions.'))
    const gaps=[...(h.Invalid||[]),...(h.Missing||[]),...(h.Duplicate||[])]
    report(rows,!sensor?'unknown':gaps.length?'warn':'ok',t('Zuordnung','Mapping'),
      !sensor?'—':gaps.length?t('Fehlend oder doppelt · ','Missing or duplicate · ')+gaps.join(', '):t('Kernwerte verfügbar','Core readings available'))
    report(rows,"ok","USB",D.NativeDisplay?.Rate ? D.NativeDisplay.Rate+" FPS" : "—")
  }
  api('backups').then(showPoints).catch(e=>failure(points,e))
  if (!isLinux) {
    const legacy=el('div',startupBox)
    const refreshLegacy=async(recheck=false)=>{
      legacy.replaceChildren()
      const flags=await api('legacyStatus')
      if(!legacy.isConnected)return
      const show=(level,de,en)=>report(legacy,level,'trofeo_lcd.exe',t(de,en))
      if(flags&1)show('error','Alter Treiber läuft. Vor der LCD-Ausgabe beenden.','Old driver running. Close it before using the LCD.')
      if(flags&2)show('warn','Aktive Aufgabe gefunden. In der Aufgabenplanung prüfen und deaktivieren.','Enabled task found. Review and disable it in Task Scheduler.')
      if(flags&4)show('warn','Alte Programmdatei gefunden. Die Datei allein blockiert das LCD nicht.','Old executable found. The file alone does not block the LCD.')
      if(flags&8)show('unknown','Prüfung unvollständig. Task-Manager und Aufgabenplanung prüfen.','Incomplete check. Review Task Manager and Task Scheduler.')
      if(recheck && !(flags&10))report(legacy,'ok','trofeo_lcd.exe',t('Keine aktive Aufgabe gefunden.','No enabled task found.'))
      if(flags&2){
        note(legacy,t('Unter Aufgabenplanungsbibliothek nur die Aufgabe deaktivieren, deren Aktion trofeo_lcd.exe startet.','In Task Scheduler Library, disable only the task whose action starts trofeo_lcd.exe.'))
        const actions=row(legacy)
        const open=btn(actions,t('Aufgabenplanung öffnen','Open Task Scheduler'),async()=>{
          if(open.disabled)return
          open.disabled=true
          try { await api('openTaskScheduler') }
          catch(e){ msg(t('Aufgabenplanung konnte nicht geöffnet werden.','Could not open Task Scheduler.')+' '+e.message,true) }
          finally { open.disabled=false }
        })
        btn(actions,t('Aufgabe erneut prüfen','Recheck task'),async()=>{
          try {
            await refreshLegacy(true)
          } catch(e){failure(legacy,e)}
        })
      }
    }
    refreshLegacy().catch(e=>failure(legacy,e))
  }
  api('loginStatus').then(showStartup).catch(e=>failure(state,e))
  api('health',{P:p}).then(showHealth).catch(e=>failure(rows,e))
}

// A temporary hardware session, independent of the saved renderer configuration.
function nativeDisplayCard(t) {
  if (!D.NativeDisplay?.Available) return
  const box = card(t('Native Displaysteuerung','Native display control') + ' · 9.16')
  box.id = 'native-display'
  note(box, t('„Aktuelle Ausgabe“ behält Layout, Ausrichtung und Sensoren bei. Für ein anderes Profil nutze „Auf LCD anwenden“. Eine gewählte Vorlage ersetzt das Layout.', '“Current output” keeps the layout, orientation and sensors. Use “Apply to LCD” for a different profile. Choosing a template replaces the layout.'))
  if (D.NativeDisplay.Service) note(box,t('Nativer Dienst · Läuft unabhängig von Studio bis zum Stopp.','Native service · Runs independently until stopped.'))
  const fields = grid(box)
  function pick(title, options, value) {
    const label = el('label', fields, title)
    const sel = el('select', label)
    for (const [id, name] of options) el('option', sel, name).value = id
    if (value && options.some(([id]) => id === value)) sel.value = value
    return sel
  }
  const choices = D.Atlas.map(a => [a.ID, a.ID === 'duel' ? t('Duell','Duel') : a.Profile.Name])
  const design = pick(t('Vorlage','Template'), [
    ['',t('Vorlage wählen','Choose a template')],
    ['current',t('Aktuelle Ausgabe','Current output')], ...choices
  ])
  const orientation = pick(t('Ausrichtung','Orientation'),[['portrait',tr('Hochformat')],['landscape',tr('Querformat')]], p.C.orientation)
  const rate = pick(t('Bildrate','Frame rate'),[['24','24 FPS'],['30',t('30 FPS · experimentell','30 FPS · experimental')]])
  const chroma = pick('JPEG · Q75',[['420','4:2:0'],['422','4:2:2']])
  let running
  function selectOutput(state) {
    running = !!state.Running
    design.options[1].disabled = !running
    const id = p.ID.replace(/^atlas-/, '')
    design.value = running ? 'current' : choices.some(([key]) => key === id) ? id : ''
    if (state.Output) {
      rate.value = state.Output.FPS
      chroma.value = state.Output.Chroma
    }
  }
  const controls = row(box)
  const start = btn(controls,D.NativeDisplay.Service ? t('Displaydienst starten','Start display service') : t('Native Ausgabe starten','Start native output'),()=>change(true),'primary')
  const stop = btn(controls,D.NativeDisplay.Service ? t('Displaydienst stoppen','Stop display service') : t('Ausgabe stoppen','Stop output'),()=>change(false))
  const status = note(box,'')
  let busy = false
  function show(state) {
    D.NativeDisplay = state
    fields.inert = busy
    if (running !== !!state.Running) selectOutput(state)
    const keep = design.value === 'current'
    orientation.disabled = keep
    if (keep && state.Output) orientation.value = state.Output.Orientation
    start.disabled = busy || !design.value || (keep && !state.Output)
    if (state.Running) start.textContent=t('Ausgabe aktualisieren','Update output')
    else start.textContent=state.Service?t('Displaydienst starten','Start display service'):t('Native Ausgabe starten','Start native output')
    stop.disabled = busy || !state.Running
    status.textContent = state.Running ? state.Label + ' · USB ' + (state.Rate || '…') + ' FPS'
      : state.Error || t('Bereit. Die Ausgabe läuft nach dem Schließen weiter.','Ready. Output continues when Studio closes.')
    updateDriverStatus()
  }
  async function change(on) {
    if (busy || pending) return
    if (on && !confirm(t('Trofeo Vision 9.16 angeschlossen und TRCC geschlossen?','Trofeo Vision 9.16 connected and TRCC closed?'))) return
    pending = busy = true
    show(D.NativeDisplay)
    try {
      const keep = design.value === 'current'
      const Mode = [design.value,keep ? 'keep' : orientation.value,rate.value,chroma.value].join('/')
      D.NativeDisplay = await api(on?'displayStart':'displayStop',on?{Mode,P:keep ? {} : p,Version:D.DB.Version}:{})
      if (on) D.Driver = false
      selectOutput(D.NativeDisplay)
    } catch (e) { msg(e.message,true) }
    finally { pending = busy = false; show(D.NativeDisplay) }
  }
  design.onchange = () => show(D.NativeDisplay)
  show(D.NativeDisplay)
  box.refreshNative = show
}
setInterval(async () => {
  if (typeof D === 'undefined' || !D?.NativeDisplay?.Available || pending) return
  const box = $('#native-display')
  if (!box && !D.NativeDisplay.Running) return
  try {
    const state = await api('displayStatus')
    if (pending) return
    if (D.NativeDisplay.Running && !state.Running && state.Error) msg(state.Error,true)
    D.NativeDisplay = state
    if (box?.isConnected) box.refreshNative(state)
    else updateDriverStatus()
  } catch {}
}, 1500)

function updateCard(t) {
  const box=card(t('Updates','Updates'))
  const current=document.title.replace(/^Trofeo Studio /,'')
  note(box,t('Installiert · ','Installed · ')+current)
  const controls=row(box)
  const channel=el('select',controls)
  channel.setAttribute('aria-label',t('Updatekanal','Update channel'))
  el('option',channel,t('Stabil','Stable')).value='stable'
  el('option',channel,t('Vorschau · Beta','Preview · Beta')).value='preview'
  const check=btn(controls,t('Nach Updates suchen','Check for updates'),()=>run(''))
  const status=note(box,'')
  status.setAttribute('aria-live','polite')
  status.style.overflowWrap='anywhere'
  const action=row(box)
  const reset=()=>{
    action.replaceChildren()
    status.textContent=t('Manuelle Prüfung über GitHub. Keine automatische Installation.','Manual check via GitHub. No automatic installation.')
  }
  reset()
  channel.onchange=reset
  if (D.Offline || current.startsWith('dev-')) {
    check.disabled=channel.disabled=true
    status.textContent=t('Die Onlineprüfung ist in diesem Testmodus deaktiviert.','Online checks are disabled in this test build.')
  }
  async function run(review) {
    check.disabled=channel.disabled=true
    action.replaceChildren()
    status.textContent=review?t('Paket wird geladen und geprüft …','Downloading and verifying package …'):t('Katalog wird geprüft …','Verifying catalog …')
    try {
      const r=await api('updateCenter',{Mode:channel.value+':'+review})
      if(r.Path) {
        status.textContent=t('Paket geprüft und gespeichert · ','Package verified and saved · ')+r.Path
      } else if(!r.Available) {
        status.textContent=t('Keine neuere Version in diesem Kanal.','No newer version on this channel.')
      } else {
        status.textContent=r.Version+' · '+r.Notes[t('de','en')]
        btn(action,t('Herunterladen','Download')+' · '+Math.ceil(r.Size/1048576)+' MiB',()=>run(r.Review),'primary')
        el('span',action,r.File)
      }
    } catch(e) {
      const code=String(e.message).trim()
      status.textContent=code==='missing'?t('Noch kein Katalog oder Paket verfügbar.','No catalog or package available yet.'):
        code==='changed'?t('Angebot geändert. Bitte erneut prüfen.','Offer changed. Please check again.'):
        code==='busy'?t('Prüfung oder Download läuft bereits.','A check or download is already running.'):
        code==='storage'?t('Speicherort nicht verfügbar.','Storage unavailable.'):
        code==='network'?t('GitHub ist nicht erreichbar.','GitHub is unavailable.'):
        t('Updateprüfung fehlgeschlagen. Kein Paket freigegeben.','Update verification failed. No package approved.')
    } finally {check.disabled=channel.disabled=false}
  }
}
