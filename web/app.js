'use strict'
const $ = (s) => document.querySelector(s),
  el = (tag, parent, txt, cls) => {
    let n = document.createElement(tag)
    if (parent) parent.append(n)
    if (txt != null) n.textContent = txt
    if (cls) n.className = cls
    return n
  }
const btn = (a, t, f, cls) => {
    let b = el('button', a, t, cls)
    b.onclick = f
    return b
  },
  row = (a) => el('div', a, null, 'row wrap'),
  grid = (a) => el('div', a, null, 'grid'),
  note = (a, t) => el('p', a, t)
function card(title, a = body) {
  let d = el('div', a, null, 'card')
  el('h3', d, title)
  return d
}
function fold(a, t) {
  let d = el('details', a)
  el('summary', d, t)
  return d
}
const body = $('#body'),
  tabs = ['Profil', 'Editor', 'Medien', 'Sensoren', 'Parameter', 'Prüfung', 'System'],
  kinds = [
    'text',
    'rect',
    'bar',
    'ring',
    'spectrum',
    'image',
    'calendar',
    'weather',
    'forecast',
    'cozy',
    'procs',
  ]
let S,
  D,
  p,
  tab = 0,
  dirty = false,
  sel = -1,
  lastBG = '',
  toastTimer,
  poll,
  seq = 0,
  rawBad = false,
  live = {},
  pending = false
function msg(t, err = false) {
  let n = $('#toast')
  clearTimeout(toastTimer)
  n.textContent = t
  n.className = err ? 'err' : ''
  n.style.display = 'block'
  toastTimer = setTimeout(() => (n.style.display = 'none'), err ? 8500 : 3600)
}
window.onunhandledrejection = (e) =>
  msg(e.reason.message || String(e.reason), true)
async function api(k, q = {}, file) {
  let r = await fetch('api/' + k, {
    method: 'POST',
    headers: { 'X-Studio': '1' },
    body: file || JSON.stringify(q),
  })
  if (!r.ok) throw Error(localMessage((await r.text()).trim()))
  return k === 'preview' ? r.blob() : r.json()
}
function mark() {
  dirty = true
  $('#dirty').textContent = '●'
  paint()
}
function discard() {
  return !dirty || confirm(tr('Ungespeicherte Änderungen verwerfen?'))
}
window.onbeforeunload = (e) => {
  if (dirty) e.returnValue = true
}
// The renderer and the Studio canvas already supply the plain background.
function classicBody(layout) {
  const clean = text => text.replace(/\r/g, '').trim()
  const original = clean(layout || '')
  const prefix = 'rect x=0 y=0 w=100 h=100 color=#07101E opacity=100\n'
  const body = original.startsWith(prefix) ? original.slice(prefix.length) : original
  return D.Classic.some(x => clean(x.Layout) === body || clean(x.Other.Layout) === body)
    ? body : null
}
function revealClassic(profile) {
  if (!profile?.C?.background) return
  const body = classicBody(profile.Layout)
  if (body && body !== profile.Layout.replace(/\r/g, '').trim()) profile.Layout = body
}
function selectBackground(path) {
  const other = p.Other
  const orientation = p.C.orientation
  const classic = classicBody(p.Layout)
  const stem = path?.match(/^BG\/Atlas\/[^/]+\/(?=portrait\.gif$|landscape\.gif$)/)?.[0]
  if (stem) {
    const current = stem + orientation + '.gif'
    if (D.Media.includes(current)) path = current
    if (classic && other?.C && !other.C.background && classicBody(other.Layout)) {
      const pair = stem + (orientation === 'portrait' ? 'landscape' : 'portrait') + '.gif'
      if (D.Media.includes(pair)) other.C.background = pair
    }
  }
  p.C.background = path || ''
  if (stem) {
    Object.assign(p.C, {background_fit:'contain', background_offset_x:'0', background_offset_y:'0'})
  } else if (importedImage(path)) {
    Object.assign(p.C,{background_fit:'contain',background_position:'center',background_offset_x:'0',background_offset_y:'0'})
  } else {
    p.MediaOnly = false
  }
  revealClassic(p)
  revealClassic(other)
}
function choose(x, t = 0) {
  resetTools()
  p = structuredClone(x)
  revealClassic(p)
  revealClassic(p.Other)
  dirty = rawBad = false
  sel = -1
  live = {}
  tab = t
  render()
}
async function init(id, t = 0) {
  D = await api('state')
  setLanguage(D.UILanguage)
  choose(
    visibleProfiles().find(
      (x) => x.ID === (id || D.DB.Active?.ID || D.DB.Profiles[0].ID),
    ) || visibleProfiles()[0],
    t,
  )
  if (D.Issue) msg(localMessage(D.Issue), true)
  $('#setup').disabled = false
  if (D.DB.Setup === 'pending' && !id && !D.DB.Active) openSetup()
  window.chrome?.webview?.postMessage?.('studio.ui.ready')
}
$('#stop-driver').onclick = async () => {
  if (pending || !confirm(tr('LCD-Treiber stoppen? Studio und Autostart bleiben unverändert.'))) return
  const stop = $('#stop-driver')
  stop.disabled = pending = true
  msg(tr('LCD-Treiber wird gestoppt …'))
  try {
    let result = await api('stopDriver',{Mode:'stop'})
    if (result.ForceRequired && result.Driver &&
        confirm(tr('Der LCD-Treiber antwortet nicht auf die Stopp-Anfrage. Erzwungenes Beenden kann die USB-Übertragung unterbrechen. Trotzdem beenden?'))) {
      result = await api('stopDriver',{Mode:'force'})
    }
    if (D.NativeDisplay?.Running) D.NativeDisplay = await api("displayStatus")
    D.Driver = result.Driver
    D.PlatformInfo = result.PlatformInfo
    updateDriverStatus()
    msg(result.Driver ? tr('LCD-Treiber läuft noch.') : tr('LCD-Treiber gestoppt. Zum Starten Profil erneut anwenden.'),result.Driver)
  } finally {
    pending = false
    stop.disabled = !D.Driver
  }
}
function updateDriverStatus() {
  const active = D.NativeDisplay?.Running
  $('#apply').disabled = false
  if (active) {
    $('#active').textContent = 'Native · ' + D.NativeDisplay.Label + ' · USB ' + (D.NativeDisplay.Rate || '…') + ' FPS'
    $('#stop-driver').textContent = document.documentElement.lang === 'de' ? 'Native Ausgabe stoppen' : 'Stop native output'
    $('#stop-driver').disabled = false
    return
  }
  $('#stop-driver').textContent = tr('LCD-Dienst stoppen')
  $('#stop-driver').disabled = !D.Driver
  let act = D.DB.Active
  if (D.Platform === 'linux') {
    $('#active').title = localMessage(D.PlatformInfo)
    $('#apply').textContent = D.Offline ? tr('Offline übernehmen') : tr('Auf LCD anwenden ↗')
    labels.lhm = tr('Sensoren aktiv')
    labels.lhm_url = tr('Quelle · hwmon oder lokale LHM-Adresse')
  }
  $('#active').textContent =
    (D.Platform === 'linux' ? 'Linux · ' : '') + (D.Offline ? 'Offline' : D.Driver ? tr('Treiber läuft') : tr('Treiber inaktiv')) +
    '   /   ' +
    (act
      ? act.Name + (act.C.orientation === 'landscape' ? tr(' · Querformat') : tr(' · Hochformat')) + (act.Log ? tr(' · CSV an') : '')
      : tr('Noch kein Studio-Profil aktiv'))
}
function render() {
  $("#atlas-open").disabled = false
  const act = D.DB.Active
  updateDriverStatus()
  $('#name').value = p.Name
  $('#dirty').textContent = dirty ? '●' : ''
  $('#del').hidden = D.Factory.some((x) => x.ID === p.ID) || p.ID === act?.ID
  $('#restore').hidden = !D.Factory.some((x) => x.ID === p.ID)
  $('#list').replaceChildren()
  $('#manage-profiles').disabled = false
  visibleProfiles().forEach((v) => {
    let b = btn(
      $('#list'),
      '',
      () => {
        if (discard()) choose(v)
      },
      v.ID === p.ID ? 'on' : '',
    )
    if (v.ID === p.ID) b.setAttribute('aria-current','true')
    b.append(v.Name)
    if (v.ID === act?.ID) el('i', b, '●')
  })
  view()
}
function view() {
  clearTimeout(poll)
  seq++
  $('#tabs').replaceChildren()
  tabs.forEach((v, i) =>
    btn(
      $('#tabs'),
      tr(v),
      () => {
        if (rawBad) return msg(tr('Konfiguration erst korrigieren.'), true)
        tab = i
        view()
        $('#work').scrollTop = 0
        $('#tabs .on').focus({preventScroll:true})
      },
      tab === i ? 'on' : '',
    ),
  )
  $('#tabs .on').setAttribute('aria-current','page')
  body.replaceChildren()
  if (tab === 1 && p.MediaOnly) {
    note(body, tr('Nur Hintergrund ist aktiv. Schalte die Option im Profil aus, um die Ebenen auf dem LCD zu sehen.'))
  }
  ;[home, editor, media, sensors, params, checks, systemCenter][tab]()
  paint()
}
function oriented(source, to) {
  const x = structuredClone(source)
  if (x.C.orientation === to) return x
  const next = x.Other
  const C = {orientation: x.C.orientation}
  for (const key of ['layout', 'tiles', 'background_fit', 'background_position', 'background_offset_x', 'background_offset_y']) {
    if (key in x.C) C[key] = x.C[key]
    delete x.C[key]
    if (key in next.C) x.C[key] = next.C[key]
  }
  if ('background' in next.C) {
    C.background = x.C.background || ''
    x.C.background = next.C.background
  }
  x.Other = {Layout:x.Layout, C}
  x.Layout = next.Layout
  x.C.orientation = to
  if (!panelArt(x.C.background,to)) x.MediaOnly=false
  return x
}
function switchOrientation(to) {
  if (rawBad) {
    $('#orientation').value = p.C.orientation
    return msg(tr('Konfiguration erst korrigieren.'), true)
  }
  resetTools()
  p = oriented(p, to)
  sel = -1
  mark()
  view()
}
$('#orientation').onchange = e => switchOrientation(e.target.value)
function both() {
  return D.DB.Profiles.flatMap(x => ['portrait','landscape'].map(to => oriented(x,to)))
}
function make(copy) {
  if (!discard()) return
  let name = prompt(tr('Profilname'), copy ? p.Name + tr(' Kopie') : tr('Mein Dashboard'))
  if (!name?.trim()) return
  let x = structuredClone(copy ? p : D.Classic[0])
  x.Name = name
  x.ID = 'user-' + crypto.randomUUID().slice(0, 12)
  x.Log = false
  x.C.perf_log = 'false'
  if (!copy) {
    x.C.background = ''
    x.Layout =
      'text x=50 y=8 w=90 size=6 anchor=c color=#70FFDB font=smooth text="{time_short}"\ntext x=50 y=90 w=90 size=4 anchor=c color=#FFFFFF font=smooth text="CPU {cpu_temp}   GPU {gpu_temp}"'
  }
  if (!copy) x.Other.Layout = x.Layout.replace('y=8 ', 'y=28 ').replace('y=90 ', 'y=70 ')
  choose(oriented(x, p.C.orientation), 1)
  mark()
}
$('#new').onclick = () => make(false)
$('#dup').onclick = () => make(true)
$('#name').oninput = (e) => {
  p.Name = e.target.value
  mark()
}
$('#restore').onclick = () => {
  if (confirm(tr('Beide Ausrichtungen auf die Originalvorlage zurücksetzen?'))) {
    choose(oriented(D.Factory.find((x) => x.ID === p.ID), p.C.orientation))
    mark()
  }
}
async function commit(k) {
  if (pending || rawBad)
    return msg(tr('Eingaben prüfen oder Vorgang abwarten.'), true)
  if (k === 'delete' && !confirm(tr('Profil löschen?'))) return
  pending = true
  document.querySelector('main').inert = true
  msg(k === 'apply' ? tr('Renderer prüft das Profil …') : tr('Bitte warten …'))
  try {
    const request = { P: structuredClone(p), Version: D.DB.Version }
    await api(k, request)
    await init(k === 'delete' ? '' : p.ID, tab)
    msg(
      k === 'apply' && D.Offline ? tr('Offline gespeichert · keine USB-Ausgabe') : k === 'apply'
        ? tr('Profil angewendet · Startparameter ggf. nach Treiberneustart aktiv.')
        : k === 'global' ? tr('Globaler Standard und Entwurf gespeichert.')
        : k === 'clearGlobal' ? tr('Globaler Standard entfernt.')
        : k === 'save'
          ? tr('Entwurf gespeichert.')
          : tr('Profil gelöscht.'),
    )
  } finally {
    pending = false
    document.querySelector('main').inert = false
  }
}
$('#save').onclick = () => commit('save')
$('#apply').onclick = () => commit('apply')
$('#del').onclick = () => commit('delete')
$('#quit').onclick = async () => {
  if (
    discard() &&
    confirm(
      document.documentElement.lang === 'de' ? 'Studio schließen? Eine aktive LCD-Ausgabe läuft weiter.' : 'Close Studio? Active LCD output will keep running.',
    )
  ) {
    const state = await api('quit')
    dirty = false
    document.body.textContent =
      state?.Background ? (document.documentElement.lang === 'de' ? 'Die LCD-Ausgabe läuft weiter. Du kannst diesen Tab schließen.' : 'LCD output continues. You can close this tab.') : tr('Studio beendet. Das Fenster kann geschlossen werden.')
  }
}
function showDialog() {
  let m = $('#modal')
  m.replaceChildren()
  $('#dialog').showModal()
  return m
}
$('#close').onclick = () => $('#dialog').close()
$('#render').onclick = async () => {
  let b = await api('preview', { P: p, Mode: $('#mode').value })
  let img = el('img', showDialog())
  img.src = URL.createObjectURL(b)
  img.onload = () => URL.revokeObjectURL(img.src)
}
function select(a, choices, v, fn) {
  let n = el('select', a)
  ;[...new Set(choices)].forEach((k) => {
    const caption = k === 'true' ? tr('Ein') : k === 'false' ? tr('Aus') : k
    let o = el('option', n, caption || tr('— Standard —'))
    o.value = k
  })
  n.value = v
  n.onchange = () => fn(n.value)
  return n
}
function field(a, title, v, fn, c = [], type = 'text', ph = '', help = '') {
  let d = el('div', a, null, 'cell')
  d.title = help
  const caption = el('label', d, title)
  let line = row(d)
  line.className = 'row'
  let n = c.length ? select(line, c, v, fn) : el('input', line)
  n.setAttribute('aria-label', title)
  caption.onclick = () => n.focus()
  if (c.length) return n
  n.type = type
  n.value = v ?? ''
  n.placeholder = ph
  n.oninput = () => fn(n.value)
  if (/^#[\da-f]{6}$/i.test(v) || (type === 'text' && title === 'color')) {
    let col = el('input', line)
    col.type = 'color'
    col.value = v || '#ffffff'
    col.oninput = () => {
      n.value = col.value
      fn(n.value)
    }
  }
  return n
}
const labels = {
  layout: 'Layout',
  orientation: 'Ausrichtung',
  flip: 'Um 180° drehen',
  weather_city: 'Ort',
  background: 'Hintergrund',
  background_fit: 'Skalierung',
  background_offset_x: 'X (px)',
  background_offset_y: 'Y (px)',
  background_color: 'Hintergrundfarbe',
  background_dim: 'Abdunklung (%)',
  background_position: 'Position',
  performance_max_fps: 'Bildrate · FPS',
  performance_spectrum_fps: 'Spektrum · FPS',
  performance_sensor_interval_ms: 'Messintervall (ms)',
  music_screen: 'Separater Musikscreen',
  gaming_screen: 'Separater Gamingscreen',
  lhm_cpu_fan: 'CPU / Radiator · Name',
  lhm_pump: 'Pumpe · Name',
  lhm_case_fan: 'Gehäuse · Name',
  lhm_interval: 'Intervall (Sekunden)',
  lhm_url: 'LHM-Adresse',
  lhm: 'LHM aktiv',
  perf_log: 'Performance-Log',
}
function cfg(a, k, raw = false) {
  if (k === 'lhm' && (D.DB.Defaults?.[p.C.lhm_url] || p.LocalActivation)) {
    const shared = !!D.DB.Defaults?.[p.C.lhm_url]
    const n = field(a, raw ? k : tr(labels.lhm), shared && !p.LocalActivation ? 'global' : p.C.lhm || 'false', x => {
      p.LocalActivation = x !== 'global'
      if (p.LocalActivation) p.C.lhm = x
      mark()
    }, shared ? ['global','true','false'] : ['true','false'])
    for (const option of n.options) option.text = {global:tr('Global · Ein'),true:tr('Ein · nur dieses Profil'),false:tr('Aus · nur dieses Profil')}[option.value]
    return n
  }
  let f = S.fields[k] || {},
    v = p.C[k] ?? '',
    choices = f.c || []
  if (f.t === 'Multi' || (raw && ['layout', 'theme'].includes(k))) choices = []
  if(k==='background' && !choices.length) choices=['']
  if (k === 'background') choices = D.Media.filter(n=>panelArt(n,p.C.orientation))
  let h = helpText(k, f) || k
  let n = field(
    a,
    (raw ? k : tr(labels[k]) || k) + (f.r ? ' ↻' : ''),
    v,
    (x) => {
      if (k === 'orientation') return switchOrientation(x)
      if (k === 'background') selectBackground(x)
      else if (x === '') delete p.C[k]
      else p.C[k] = x
      mark()
      if (k==='background') view()
    },
    k === 'orientation' ? ['portrait','landscape'] : choices.length ? ['', ...choices, ...(v ? [v] : [])] : [],
    f.t === 'Secret'
      ? 'password'
      : ['Float', 'int'].includes(f.t)
        ? 'number'
        : 'text',
    f.d || f.t || '',
    h,
  )
  if (f.t === 'Color' && !n.parentElement.querySelector('[type=color]')) {
    let m = el('input', n.parentElement)
    m.type = 'color'
    m.oninput = () => {
      n.value = m.value
      n.oninput()
    }
  }
  if (f.n?.length) {
    n.min = f.n[0]
    n.max = f.n[1]
    n.step = f.t === 'Float' ? 'any' : 1
    n.title = h + ' · ' + f.n.join(' – ')
  }
  return n
}
function group(a, keys) {
  let d = grid(a)
  keys.split(' ').forEach((k) => cfg(d, k))
  return d
}
function logging(a) {
  let d = card(tr('Logging pro Profil'), a),
    g = grid(d)
  field(
    g,
    tr('Sensor-CSV'),
    String(p.Log),
    (x) => {
      p.Log = x === 'true'
      mark()
    },
    ['false', 'true'],
  )
  note(d, say('Sensor-CSV ab Anwendung unter StudioData/Logs.', 'Sensor CSV files are saved in StudioData/Logs after applying.'))
}
function spectrumControl(parent) {
  if (!p.ShowSpectrum) return
  btn(parent, say('Altes Spektrum deaktivieren','Disable legacy spectrum'), () => {
    p.ShowSpectrum = false
    mark()
    view()
  })
}
const importedImage = n => !!n && !n.startsWith('BG/Atlas/') && /\.(png|jpe?g|gif)$/i.test(n)
const panelArt = (n,o) => importedImage(n) || /^BG\/Atlas\/[^/]+\/(portrait|landscape)\.gif$/.test(n) && n.endsWith('/'+o+'.gif')
const nativeParams = ['orientation','flip','background','background_color','background_dim','background_fit','background_position','background_offset_x','background_offset_y','lhm','lhm_url','lhm_interval']
function activeParams(c) {
  return nativeParams.filter(k => {
    if (['background_fit','background_position','background_offset_x','background_offset_y'].includes(k)) return importedImage(c.background)
    if (k==='background_color') return !c.background || importedImage(c.background)
    if (k==='background_dim') return panelArt(c.background,c.orientation)
    return true
  })
}
function mediaControls(d) {
  cfg(d, 'background')
  const art = p.C.background || ''
  const supported = panelArt(art,p.C.orientation)
  if (importedImage(art)) {
    const g=grid(d)
    const fit=cfg(g,'background_fit')
    const names={contain:say('Einpassen','Fit'),cover:say('Ausfüllen','Fill'),stretch:say('Strecken','Stretch'),original:'1:1'}
    for(const o of fit.options) o.text=names[o.value]||o.text
    cfg(g,'background_dim')
    if(tab===2) {
      note(d,say('Ziehe das Bild in der Vorschau, um es zu verschieben.','Drag the image in the preview to reposition it.'))
      btn(row(d),say('Zentrieren','Centre'),()=>{
        Object.assign(p.C,{background_position:'center',background_offset_x:'0',background_offset_y:'0'})
        mark()
      })
    }
  } else if (supported) cfg(d,'background_dim')
  else if (!art) cfg(d,'background_color')
  else note(d,say('Dieses Medium ist nur in der Vorschau verfügbar.','This file is preview-only.'))
  if (p.C.layout !== 'custom' || (!supported && !p.MediaOnly)) return
  const label = el('label', d, null, 'audio-toggle')
  const toggle = el('input', label)
  toggle.id = 'media-only'
  toggle.type = 'checkbox'
  toggle.checked = !!p.MediaOnly
  el('span', label, tr('Nur Hintergrund'))
  toggle.onchange = () => {
    p.MediaOnly = toggle.checked
    mark()
  }
  note(d, tr('Deine Ebenen bleiben gespeichert und im Editor sichtbar.'))
}
function home() {
  let d = card(tr('Display & Layout'))
  group(d, 'orientation flip')
  d = card(tr('Hintergrund'))
  mediaControls(d)
  btn(row(d), tr('Medien durchsuchen →'), () => {
    tab = 2
    view()
  })
  if (p.ShowSpectrum) {
    spectrumControl(d)
  }
  logging(body)
}
function media() {
  let d = card(tr('Medienbibliothek'))
  mediaControls(d)
  let r = row(d),
    file = el('input', d)
  file.type = 'file'
  file.accept = '.gif,.png,.jpg,.jpeg,.webp'
  file.hidden = true
  btn(r, tr('＋ Importieren'), () => file.click(), 'primary')
  const zone=el('div',d,say('Bild oder GIF hier ablegen','Drop an image or GIF here'))
  zone.style.cssText='padding:20px;margin-top:12px;border:1px dashed #538497;border-radius:10px;text-align:center'
  let busy=false
  async function load(f) {
    if (!f || busy) return
    busy=true
    const draft=p
    try {
      if(f.size>64*1024*1024 || !/\.(png|jpe?g|gif|webp)$/i.test(f.name)) throw Error(say('GIF, PNG, JPEG oder WebP bis 64 MiB wählen.','Choose GIF, PNG, JPEG or WebP up to 64 MiB.'))
      let name=f.name
      if (/\.webp$/i.test(name)) {
        const h=new Uint8Array(await f.slice(0,32).arrayBuffer())
        if(String.fromCharCode(...h.slice(12,16))==='VP8X' && (h[20]&2)) throw Error(say('Für Animationen bitte GIF verwenden.','For animation use GIF.'))
        const bmp=await createImageBitmap(f)
        try {
          if(bmp.width*bmp.height>16777216||Math.max(bmp.width,bmp.height)>8192)throw Error('WebP max. 16 MP / 8192 px')
          const canvas=document.createElement('canvas')
          canvas.width=bmp.width;canvas.height=bmp.height
          canvas.getContext('2d').drawImage(bmp,0,0)
          f=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'))
          if(!f||f.size>64*1024*1024)throw Error('PNG max. 64 MiB')
          name=name.replace(/\.webp$/i,'.png')
        } finally {bmp.close()}
      }
      const n = await api('upload?name=' + encodeURIComponent(name), {}, f)
      if(!D.Media.includes(n))D.Media.push(n)
      if(p!==draft)return
      selectBackground(n)
      mark()
      view()
    } catch(e){msg(e.message,true)}
    finally {busy=false;file.value=''}
  }
  file.onchange=()=>load(file.files[0])
  zone.ondragover=e=>{e.preventDefault();zone.style.borderColor='#39ddeb'}
  zone.ondragleave=()=>{zone.style.borderColor='#538497'}
  zone.ondrop=e=>{e.preventDefault();zone.ondragleave();load(e.dataTransfer.files[0])}
  btn(r, tr('Zufälliges Mood-GIF'), () => {
    let l = D.Media.filter(
      (x) => /^BG\/Mood\/.*\.gif$/i.test(x) && x !== p.C.background,
    )
    if (!l.length) return msg(tr('Keine weiteren Mood-GIFs'))
    selectBackground(l[Math.floor(Math.random() * l.length)])
    p.C.background_fit = 'contain'
    mark()
    view()
  })
  btn(r, tr('Aktualisieren'), async () => {
    D.Media = (await api('state')).Media
    view()
  })
  note(
    d,
    say('GIF bis 4 MP, PNG und JPEG bis 16 MP. Statische WebP-Dateien werden beim Import als PNG gespeichert.','GIF up to 4 MP, PNG and JPEG up to 16 MP. Static WebP files are saved as PNG on import.'),
  )
  if (!D.Media.length)
    note(
      d,
      tr('Noch keine Medien. Importiere ein Bild oder GIF, um die Galerie zu füllen.'),
    )
  let search = el('input', body, null, 'wide')
  search.placeholder = tr('Dateien filtern …')
  let g = el('div', body, null, 'gallery')
  function list() {
    g.replaceChildren()
    D.Media.filter((n) =>
      panelArt(n,p.C.orientation) && n.toLowerCase().includes(search.value.toLowerCase()),
    ).forEach((n) => {
      let b = btn(
        g,
        '',
        () => {
          selectBackground(n)
          mark()
          view()
        },
        p.C.background === n ? 'on' : '',
      )
      if (!/\.mp4$/i.test(n)) {
        let img = el('img', b)
        img.loading = 'lazy'
        img.src = (/\.(png|jpe?g|gif)$/i.test(n) ? 'thumb/' : '') + url(n)
      } else el('p', b, '▶ MP4')
      el('div', b, n.split('/').pop())
    })
  }
  search.oninput = list
  list()
}
const unitOf = k => ['RAD','REAR','TOP','PUMP','GPU1','GPU2'].includes(k) ? 'RPM'
    : k.startsWith('VRAM_') ? 'MiB' : k.endsWith('_W') ? 'W'
    : k.endsWith('LOAD') ? '%' : k.endsWith('MHZ') ? 'MHz' : k === 'DELTA' ? 'K' : '°C'
function sensors() {
  const linux = D.Platform === 'linux'
  let d = card(linux ? tr('Linux-Sensoren') : 'LibreHardwareMonitor')
  if (linux) {
    note(d, tr('hwmon liest Linux-Sensoren und bei installiertem NVIDIA-Treiber zusätzlich NVML oder nvidia-smi. Für eine lokale LHM-Quelle die HTTP-Adresse eintragen.'))
    const game = fold(d, tr('Spiele-FPS unter Linux · MangoHud'))
    note(game, tr('FPS-Monitor im Profil einschalten und Studio vor dem Spiel starten. Die Spiel-FPS kommen aus MangoHud. Ohne aktuelle Quelle zeigt das LCD einen Strich. Die Live-View im Editor verwendet Beispielwerte.'))
    if (D.FPSLaunch) {
      note(game, tr('Steam · Eigenschaften → Startoptionen. MangoHud muss installiert sein. Diese Option schreibt alle 500 ms lokale CSV-Messwerte in den Sitzungsordner. Vorhandene Startoptionen beim Einrichten berücksichtigen.'))
      const line = el('input', game)
      line.readOnly = true
      line.value = D.FPSLaunch
      line.setAttribute('aria-label', tr('Steam-Startoption für MangoHud'))
      line.onclick = () => line.select()
      btn(game, tr('Startoption kopieren'), async () => {
        line.select()
        try {
          await navigator.clipboard.writeText(line.value)
          msg(tr('Startoption kopiert'))
        } catch { msg(tr('Markierten Text mit Strg+C kopieren')) }
      })
    } else note(game, tr('Für externe FPS-Quellen siehe Linux.md. Eine gesetzte Variable TROFEO_FPS_FILE hat Vorrang.'))
    btn(d, tr('Linux-Sensoren verwenden'), () => {
      p.C.lhm = 'true'
      p.C.lhm_url = 'hwmon'
      p.LocalActivation = false
      mark()
      view()
    })
  }
  const defaults = () => D.DB.Defaults?.[p.C.lhm_url]
  let g = group(d, 'lhm')
  const endpoint = cfg(g,'lhm_url')
  endpoint.addEventListener('change', () => { view() })
  cfg(g,'lhm_interval')
  const fans = {RAD:'lhm_cpu_fan', REAR:'lhm_case_fan', PUMP:'lhm_pump'}
  const roleNames = {RAD:'Radiator', REAR:tr('Heck'), TOP:tr('Oben hinten'), PUMP:tr('Pumpe')}
  note(d, defaults() ? tr('Globaler Standard aktiv · ')+p.C.lhm_url : tr('Noch kein globaler Standard für diese Quelle.'))
  const bar=row(d)
  btn(bar,tr('Als globalen Standard speichern'),()=>{
    if (confirm(tr('Entwurf speichern und diese Sensorzuordnung als Standard für alle Profile dieser Quelle verwenden? Eigene Zuordnungen bleiben erhalten.'))) commit('global')
  })
  if (defaults()) {
    btn(bar,tr('Profil auf Standard zurücksetzen'),()=>{
      if (!confirm(tr('Aktivierung und Sensorzuordnungen dieses Entwurfs auf den globalen Standard zurücksetzen?'))) return
      p.Bindings={}
      p.LocalActivation=false
      for(const field of Object.values(fans)) delete p.C[field]
      p.Top=''
      mark()
      view()
    })
    btn(bar,tr('Globalen Standard entfernen'),()=>{
      if(confirm(tr('Entwurf speichern und den globalen Standard für diese Quelle entfernen? Profile ohne eigene Zuordnung verwenden wieder die Automatik.'))) commit('clearGlobal')
    })
  }
  note(d,tr('Eigene Zuweisungen haben Vorrang. „Global · Ein“ aktiviert die Sensoren automatisch. „Aus · nur dieses Profil“ setzt eine Ausnahme. Änderungen erreichen das LCD erst über „Auf LCD anwenden“.'))
  note(
    d,
    linux ? tr('Wähle die Drehzahlsensoren für Lüfter und Pumpe unter „Sensoren zuordnen“. Prüfe die Drehzahlen am Mainboard.') : tr('LHM als Administrator starten und den lokalen Webserver aktivieren. Drehzahlen unter „Sensoren zuordnen“ auswählen und mit dem BIOS vergleichen.'),
  )
  let mapping = fold(d, tr('Sensoren zuordnen · je Profil'))
  note(
    mapping,
    tr('Wähle einen Messpunkt pro Rolle. Bei mehreren möglichen Treffern bleibt die automatische Zuordnung leer. Eigene Beschriftungen legst du im Editor an.'),
  )
  note(mapping,tr('Mehrere GPUs? Wähle bei GPU die Kerntemperatur der gewünschten Karte. Die Automatik verwendet dann deren Sensoren. CPU_MAX zeigt den heißesten erkannten Kern, CPU_MHZ den höchsten gemeldeten Kerntakt. GPU_PPT_W bleibt getrennt von GPU_W.'))
  const controls = row(mapping), fields = el('div', mapping, null, 'sensorMap')
  const summary = el('p', mapping, '', 'mapInfo')
  const short = i => {
    const path = i.Label.split(' / '), chip = path.find(x => x.includes(' · '))
    if (!chip) return [path.length > 2 ? path.at(-3) : '', i.Name].filter(Boolean).join(' · ')
    const [kind, bus, model] = chip.split(' · ')
    const device = model || (kind === 'amdgpu' ? 'Radeon '+bus : '') || ({k10temp:'AMD',coretemp:'Intel',spd5118:'DDR5 '+bus})[kind] || kind
    return device + ' · ' + (i.Name === 'Core (Tctl/Tdie)' ? 'Tctl/Tdie' : i.Name)
  }
  let loaded = false, snapshot, generation = 0
  const rows = new Map()
  function refresh(x) {
    snapshot = x
    const list = x.List || [], used = new Map()
    p.Bindings ??= {}
    for (const k of D.Columns) {
      if (k === 'DELTA') continue
      const unit = unitOf(k)
      if (!rows.has(k)) {
        const box = el('div',fields,null,'mapBox')
        const label = el('label',box,roleNames[k] || k)
        const value = el('b',box)
        const select = el('select',box)
        select.id = 'map-'+k
        label.htmlFor = select.id
        const status = el('small',box)
        rows.set(k,{box,select,value,status})
        select.onchange = () => {
          if (select.value === '@legacy') return
          if (roleNames[k]) {
            const reading = snapshot?.List?.find(i => i.Unit === 'RPM' && i.ID === select.value)
            if (k === 'TOP') p.Top = reading?.Name || ''
            else if (reading) p.C[fans[k]] = reading.Name
            else delete p.C[fans[k]]
          }
          p.Bindings[k] = select.value
          mark()
          reload()
        }
      }
      const {select,value,status,box} = rows.get(k)
      const bind = p.Bindings[k] || ''
      const options = list.filter(i => i.Unit === unit)
      const ownName = k==='TOP' ? p.Top : fans[k] && p.C[fans[k]]
      const inherited = defaults()?.Bindings[k]
      const effective = bind || (!ownName && inherited)
      const item = options.find(i => effective && effective!=='@auto' ? i.ID===effective : i.Matched?.includes(k))
      const names = options.map(short)
      const signature = JSON.stringify([bind,inherited,ownName,options.map(i=>[i.ID,i.Label])])
      if (signature !== select.dataset.signature) {
        select.dataset.signature = signature
        const caption = defaults() ? 'Global · '+(inherited==='off'?tr('Nicht verbaut'):inherited?tr('Zuordnung'):defaults().Pins?.[k]||tr('Automatisch')) : tr('Automatisch')
        select.replaceChildren(new Option(caption,''),new Option(tr('Nicht verbaut'),'off'))
        options.forEach((i,j)=>{
          const o = new Option(names.indexOf(names[j]) === names.lastIndexOf(names[j]) ? names[j] : i.Label,i.ID)
          o.title = i.Label+' · '+i.ID
          select.add(o)
        })
        if (ownName && !bind) select.add(new Option(tr('Bisherige Zuordnung')+' · '+ownName,'@legacy'))
        if (defaults() || bind==='@auto') select.add(new Option(tr('Automatisch im Profil'),'@auto'))
        if (bind && bind !== 'off' && bind!=='@auto' && !item) select.add(new Option(tr('Nicht erreichbar'),bind))
        select.value = ownName && !bind ? "@legacy" : bind
      }
      // Keep selection and focus intact while refreshing the visible readings.
      options.forEach((i,j) => {
        const option = select.options[j+2]
        const name = names.indexOf(names[j]) === names.lastIndexOf(names[j]) ? names[j] : i.Label
        const caption = i.Value.toLocaleString(tr('de-DE'),{maximumFractionDigits:2})+' '+unit+' · '+name
        if (option.text !== caption) option.text = caption
        option.title = caption+' · '+i.Label+' · '+i.ID
      })
      select.title = item ? item.Label+' · '+item.ID : bind || tr('Automatisch')
      const v = item?.Value
      value.textContent = v == null ? '—' : v.toLocaleString(tr('de-DE'),{maximumFractionDigits:1})+' '+unit
      value.className = v == null ? '' : p.Warn[k]>0 && v>=p.Warn[k] ? 'warn' : 'ok'
      status.textContent = (bind || ownName ? tr('Profil · ') : defaults() ? 'Global · ' : '') +
        (effective === 'off' ? tr('Deaktiviert') : item ? short(item) : effective && effective!=='@auto' ? tr('Quelle fehlt') : tr('Kein eindeutiger Wert'))
      box.classList.remove('duplicate')
      if (item) {
        if (!used.has(item.ID)) used.set(item.ID,[])
        used.get(item.ID).push(k)
      }
    }
    for (const keys of used.values()) if (keys.length>1) for (const k of keys) {
      const r=rows.get(k)
      r.box.classList.add('duplicate')
      r.status.textContent = tr('Auch für ')+keys.filter(x=>x!==k).join(', ')
    }
    summary.textContent = [localMessage(x.Info), list.length+tr(' Messpunkte'), x.Status==='AUS'?tr('Nur Vorschau · Sensoren im Profil deaktiviert'):''].filter(Boolean).join(' · ')
  }
  function reload() {
    loaded=true
    clearTimeout(poll)
    run()
  }
  btn(controls, tr('Lokale Sensoren laden'), reload)
  btn(controls, tr('Diagnose exportieren'), () => {
    if (!snapshot) return msg(tr('Zuerst Sensoren laden.'),true)
    const data={platform:D.Platform,info:snapshot.Info,sensors:snapshot.List.map(({Name,Unit,Value,Matched})=>({Name,Unit,Value,Matched}))}
    const a=document.createElement('a')
    a.href=URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:'application/json'}))
    a.download=tr('Trofeo-Sensoren.json')
    a.click()
    setTimeout(()=>URL.revokeObjectURL(a.href),1000)
  })
  let title = el('h3', d, tr('Verbindung wird geprüft …')),
    table = el('div', d),
    info = note(d, '')
  btn(d, tr('Aktive Maxima zurücksetzen'), async () => {
    await api('reset')
    msg(tr('Neue Messreihe gestartet'))
  })
  let id = seq
  async function run() {
    const token = ++generation
    try {
      let x = await api(loaded ? 'inspect' : 'live', { P: p })
      if (id !== seq || token !== generation) return
      if (loaded) refresh(x)
      live = x.V
      title.textContent = tr('Sensoren ') + tr(x.Status)
      title.className = x.Status === 'OK' ? 'ok' : 'warn'
      table.replaceChildren()
      D.Columns.forEach((k) => {
        let r = el('div', table, null, 'sensor'),
          v = x.V[k],
          unit = ' '+unitOf(k)
        el(
          'span',
          r,
          {
            RAD: 'Radiator',
            REAR: tr('Heck'),
            TOP: tr('Oben hinten'),
            PUMP: tr('Pumpe'),
            HOT: 'GPU Hotspot',
          }[k] || k,
        )
        el(
          'b',
          r,
          (v == null ? '--' : v.toLocaleString(tr('de-DE'),{maximumFractionDigits:2})) + unit,
          v >= p.Warn[k] && p.Warn[k] > 0 ? 'warn' : '',
        )
        if (p.ID === D.DB.Active?.ID) el('span', r, 'Max ' + (x.Max[k]?.toLocaleString(tr('de-DE'),{maximumFractionDigits:2}) ?? '–'))
      })
      info.textContent =
        localMessage(x.Issue) || x.Log || tr('Maxima laufen bei aktivem CSV oder Live-Layout.')
      paint()
    } catch (e) {
      if (id !== seq || token !== generation) return
      if (loaded) {refresh({List:[],Info:tr('Quelle nicht erreichbar')});snapshot=null}
      table.replaceChildren()
      title.textContent = e.message
    }
    if (id === seq && token === generation)
      poll = setTimeout(run, Math.max(1, +p.C.lhm_interval || 2) * 1000)
  }
  run()
  let w = grid(fold(body, tr('Warnwerte für @COLOR…@ · 0 deaktiviert')))
  D.Columns.forEach((k) =>
    field(
      w,
      k,
      p.Warn[k],
      (v) => {
        p.Warn[k] = +v
        mark()
      },
      [],
      'number',
    ),
  )
  logging(body)
}
function params() {
  const parameters = activeParams(p.C).map(k=>[k,S.fields[k]]).filter(([,f])=>f)
  let d = card('Trofeo Studio · ' + parameters.length + tr(' Felder'))
  note(d, tr('Bildrate und JPEG-Qualität stellst du unter System ein. Zugangsdaten stehen lokal im Klartext.'))
  let input = el('input', d, null, 'wide')
  input.placeholder = tr('Parameter oder Beschreibung suchen …')
  let a = el('div', body)
  function list() {
    a.replaceChildren()
    let gs = {}
    for (let [k, f] of parameters) {
      if (
        !(k + ' ' + f.g + ' ' + helpText(k, f) + ' ' + tr(labels[k]))
          .toLowerCase()
          .includes(input.value.toLowerCase())
      )
        continue
      if (!gs[f.g]) {
        let box = fold(a, f.g.toUpperCase())
        box.open = !!input.value
        gs[f.g] = grid(box)
      }
      cfg(gs[f.g], k, true)
    }
  }
  input.oninput = list
  list()
}
function checks() {
  let d = card(tr('Profilprüfung'))
  note(
    d,
    tr('Prüft den aktuellen Entwurf oder beide Ausrichtungen aller gespeicherten Profile. Der Rendertest ruft den Renderer für jedes Profil ohne LCD-Zugriff auf.'),
  )
  let r = row(d),
    out = el('pre', d)
  async function check(batch, real) {
    out.textContent = ''
    for (let x of batch) {
      out.textContent += x.Name + (x.C.orientation === 'portrait' ? tr(' · Hochformat') : tr(' · Querformat')) + ' … '
      try {
        await api(real ? 'preview' : 'validate', { P: x })
        out.textContent += 'OK\n'
      } catch (e) {
        out.textContent += e.message + '\n'
      }
    }
  }
  btn(r, tr('Entwurf prüfen'), () => check([p], false))
  btn(r, tr('Alle prüfen'), () => check(both(), false))
  btn(r, tr('Alle rendern'), () => check(both(), true))
  d = card(tr('Anmeldung & Betrieb'))
  if (localMessage(D.PlatformInfo)) note(d, localMessage(D.PlatformInfo))
  note(
    d,
    D.Platform === 'linux' ? tr('XDG-Autostart öffnet Studio bei der Desktop-Anmeldung ohne Browser und startet den Treiber bei aktivem Profil und verbundenem Display. Programme am selben Ort belassen.') : tr('Den Treiber-Autostart separat einrichten. Für dynamische Sensoren und CSV kann die zusätzliche Studio-Aufgabe das Studio ohne Browser starten. Die EXE muss am selben Ort bleiben.'),
  )
  r = row(d)
  btn(r, 'System · Autostart', () => {tab=6;view()})
  note(
    d,
    document.documentElement.lang === 'de' ? 'Die LCD-Ausgabe läuft im Hintergrund weiter. Zum vollständigen Beenden zuerst die Ausgabe stoppen.' : 'LCD output continues in the background. Stop output first to exit completely.',
  )
}

// A template always starts as a separate draft, including both orientations.
$('#atlas-open').onclick = () => {
  const box = $('#atlas')
  box.replaceChildren()
  const head = row(box)
  el('small', head, 'TROFEO    /    ATLAS')
  el('span', head, '', 'space')
  btn(head, tr('Schließen') + '  ×', () => box.close())
  el('h2', box, tr('Vorlage als neues Profil öffnen')).id = 'atlas-title'
  el('p', box, tr('Beide Ausrichtungen sind enthalten. Deine Profile bleiben erhalten.'))
  const gallery = el('div', box, null, 'atlas-grid')
  let missing = false
  D.Atlas.forEach((art) => {
    const source = art.Profile
    const path = source.C.background || D.Media.find(n => n.toLowerCase().endsWith('-' + art.File.toLowerCase() + '.gif'))
    const card = btn(gallery, '', () => {
      if (!discard()) return
      const x = oriented(source, p.C.orientation)
      x.ID = 'user-' + crypto.randomUUID().slice(0, 12)
      if (path && !source.Other.C.background) x.C.background = path
      box.close()
      choose(x)
      mark()
      $('#work').scrollTop = 0
      $('#name').focus({preventScroll:true})
    }, 'atlas-card')
    card.style.setProperty('--ink', art.Accent)
    card.style.setProperty('--glow', art.Secondary)
    if (path) {
      const img = el('img', card)
      img.alt = ''
      img.src = 'thumb/' + url(path)
    } else missing = true
    el('small', card, path ? art.Tag : tr('Ohne Bild'))
    el('strong', card, art.Profile.Name)
    el('span', card, tr('Neuer Entwurf') + '  →')
  })
  if (missing) note(box, tr('Fehlende Motive kannst du unter Medien ergänzen.'))
  const legacy = fold(box, tr('Klassische Vorlagen'))
  const buttons = row(legacy)
  buttons.classList.add('classic-options')
  const summaries = {
    apex: ['Auslastung von CPU, GPU und RAM', 'CPU, GPU and RAM usage'],
    focus: ['Ortszeit und Datum', 'Local time and date'],
    'mood-game': ['GPU-Temperatur, Last, Leistung und RAM', 'GPU temperature, load, power and RAM'],
    'mood-focus': ['Uhrzeit, RAM-Belegung und CPU-Last', 'Clock, RAM used and CPU load'],
    thermal: ['Temperaturen von CPU, GPU, Hotspot und VRAM', 'CPU, GPU, hotspot and VRAM temperatures'],
    horizon: ['Drehzahlen von Pumpe, Radiator, Heck und Deckel', 'Pump, radiator, rear and top fan speeds'],
    neon: ['CPU-Takt und Leistungsaufnahme von CPU und GPU', 'CPU clock and CPU/GPU power'],
  }
  for (const original of D.Classic) {
    const name = original.Name
    const details = summaries[original.ID]
    const button = btn(buttons, '', () => {
      if (!discard()) return
      const x = oriented(original, p.C.orientation)
      x.ID = 'user-' + crypto.randomUUID().slice(0,12)
      x.Name = name + ' · Classic'
      box.close()
      choose(x)
      mark()
      $('#work').scrollTop = 0
      $('#name').focus({preventScroll:true})
    })
    el('strong', button, name)
    if (details) el('span', button, details[document.documentElement.lang === 'en' ? 1 : 0])
  }
  box.showModal()
  box.scrollTop = 0
}
