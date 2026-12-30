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
  tabs = ['Profil', 'Editor', 'Medien', 'Sensoren', 'Parameter', 'Prüfung'],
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
  if (!r.ok) throw Error(await r.text())
  return k === 'preview' ? r.blob() : r.json()
}
function mark() {
  dirty = true
  $('#dirty').textContent = '●'
  paint()
}
function discard() {
  return !dirty || confirm('Ungespeicherte Änderungen verwerfen?')
}
window.onbeforeunload = (e) => {
  if (dirty) e.returnValue = true
}
function choose(x, t = 0) {
  p = structuredClone(x)
  dirty = rawBad = false
  sel = -1
  live = {}
  tab = t
  render()
}
async function init(id, t = 0) {
  D = await api('state')
  choose(
    D.DB.Profiles.find(
      (x) => x.ID === (id || D.DB.Active?.ID || 'duel'),
    ) || D.DB.Profiles[0],
    t,
  )
  if (D.Issue) msg(D.Issue, true)
}
function render() {
  let act = D.DB.Active
  if (D.Platform === 'linux') {
    $('#active').title = D.PlatformInfo
    $('#apply').textContent = D.Offline ? 'Offline übernehmen' : 'Auf LCD anwenden ↗'
    labels.lhm = 'Sensoren aktiv'
    labels.lhm_url = 'Quelle · hwmon oder lokale LHM-Adresse'
  }
  $('#active').textContent =
    (D.Platform === 'linux' ? 'Linux · ' : '') + (D.Offline ? 'Offline' : D.Driver ? 'Treiber läuft' : 'Treiber inaktiv') +
    '   /   ' +
    (act
      ? act.Name + (act.C.orientation === 'landscape' ? ' · Querformat' : ' · Hochformat') + (act.Log ? ' · CSV an' : '')
      : 'Noch kein Studio-Profil aktiv')
  $('#name').value = p.Name
  $('#dirty').textContent = dirty ? '●' : ''
  $('#del').hidden = D.Factory.some((x) => x.ID === p.ID) || p.ID === act?.ID
  $('#restore').hidden = !D.Factory.some((x) => x.ID === p.ID)
  $('#list').replaceChildren()
  D.DB.Profiles.forEach((v, i) => {
    let b = btn(
      $('#list'),
      '',
      () => {
        if (discard()) choose(v)
      },
      v.ID === p.ID ? 'on' : '',
    )
    el('span', b, (i + 1 + '').padStart(2, '0'))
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
      v,
      () => {
        if (rawBad) return msg('Konfiguration erst korrigieren.', true)
        tab = i
        view()
      },
      tab === i ? 'on' : '',
    ),
  )
  body.replaceChildren()
  ;[home, editor, media, sensors, params, checks][tab]()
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
  x.Other = {Layout:x.Layout, C}
  x.Layout = next.Layout
  x.C.orientation = to
  return x
}
function switchOrientation(to) {
  if (rawBad) {
    $('#orientation').value = p.C.orientation
    return msg('Konfiguration erst korrigieren.', true)
  }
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
  let name = prompt('Profilname', copy ? p.Name + ' Kopie' : 'Mein Dashboard')
  if (!name?.trim()) return
  let x = structuredClone(copy ? p : D.Factory[0])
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
  if (confirm('Beide Ausrichtungen auf die Originalvorlage zurücksetzen?')) {
    choose(oriented(D.Factory.find((x) => x.ID === p.ID), p.C.orientation))
    mark()
  }
}
async function commit(k) {
  if (pending || rawBad)
    return msg('Eingaben prüfen oder Vorgang abwarten.', true)
  if (k === 'delete' && !confirm('Profil löschen?')) return
  pending = true
  document.querySelector('main').inert = true
  msg(k === 'apply' ? 'Renderer prüft das Profil …' : 'Bitte warten …')
  try {
    await api(k, { P: p, Version: D.DB.Version })
    await init(k === 'delete' ? '' : p.ID, tab)
    msg(
      k === 'apply' && D.Offline ? 'Offline gespeichert · keine USB-Ausgabe' : k === 'apply'
        ? 'Profil angewendet · Startparameter ggf. nach Treiberneustart aktiv.'
        : k === 'global' ? 'Globaler Standard und Entwurf gespeichert.'
        : k === 'clearGlobal' ? 'Globaler Standard entfernt.'
        : k === 'save'
          ? 'Entwurf gespeichert.'
          : 'Profil gelöscht.',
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
      D.Platform === 'linux' ? 'Studio und den von Studio gestarteten LCD-Treiber beenden?' : 'Studio beenden? CSV und Live-Platzhalter stoppen. Trofeo läuft weiter.',
    )
  ) {
    await api('quit')
    dirty = false
    document.body.textContent =
      'Studio beendet. Das Fenster kann geschlossen werden.'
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
    let o = el('option', n, k || '— Standard —')
    o.value = k
  })
  n.value = v
  n.onchange = () => fn(n.value)
  return n
}
function field(a, title, v, fn, c = [], type = 'text', ph = '', help = '') {
  let d = el('div', a, null, 'cell')
  d.title = help
  el('label', d, title)
  let line = row(d)
  line.className = 'row'
  if (c.length) return select(line, c, v, fn)
  let n = el('input', line)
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
    const n = field(a, raw ? k : labels.lhm, shared && !p.LocalActivation ? 'global' : p.C.lhm || 'false', x => {
      p.LocalActivation = x !== 'global'
      if (p.LocalActivation) p.C.lhm = x
      mark()
    }, shared ? ['global','true','false'] : ['true','false'])
    for (const option of n.options) option.text = {global:'Global · Ein',true:'Ein · nur dieses Profil',false:'Aus · nur dieses Profil'}[option.value]
    return n
  }
  let f = S.fields[k] || {},
    v = p.C[k] ?? '',
    choices = f.c || []
  if (f.t === 'Multi' || (raw && ['layout', 'theme'].includes(k))) choices = []
  if (!raw && k === 'layout') choices = ['custom', ...S.layouts]
  if (k === 'background') choices = D.Media
  let h = f.h || k
  let n = field(
    a,
    (raw ? k : labels[k] || k) + (f.r ? ' ↻' : ''),
    v,
    (x) => {
      if (k === 'orientation') return switchOrientation(x)
      if (x === '') delete p.C[k]
      else p.C[k] = x
      mark()
      if (!raw && ['layout', 'background'].includes(k)) view()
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
  let d = card('Logging pro Profil', a),
    g = grid(d)
  field(
    g,
    'Sensor-CSV',
    String(p.Log),
    (x) => {
      p.Log = x === 'true'
      mark()
    },
    ['false', 'true'],
  )
  cfg(g, 'perf_log')
  note(
    d,
    'CSV ab Anwendung in StudioData/Logs · Performance-Log über Trofeo. Neue Profile starten mit beiden Schaltern aus.',
  )
}
function home() {
  let d = card('Display & Layout')
  group(d, 'layout orientation weather_city flip')
  note(
    d,
    'Das Layout custom verwendet die Ebenen aus dem Editor. Uhrzeit und Ort liefert der Treiber.',
  )
  d = card('Hintergrund')
  cfg(d, 'background')
  group(d, 'background_fit background_dim')
  btn(row(d), 'Medien durchsuchen →', () => {
    tab = 2
    view()
  })
  d = card('Leistung & Audio')
  group(
    d,
    'performance_max_fps performance_spectrum_fps performance_sensor_interval_ms fps_monitor music_screen gaming_screen',
  )
  note(
    d,
    'Das Spektrum im freien Layout bleibt bei music_screen = false im Dashboard integriert. ↻ erfordert einen Treiberneustart.',
  )
  logging(body)
}
function media() {
  let d = card('Medienbibliothek')
  cfg(d, 'background')
  group(
    d,
    'background_fit background_position background_dim background_effect background_offset_x background_offset_y background_color',
  )
  let r = row(d),
    file = el('input', d)
  file.type = 'file'
  file.accept = '.gif,.png,.jpg,.jpeg,.mp4,.webp,.bmp'
  file.hidden = true
  btn(r, '＋ Importieren', () => file.click(), 'primary')
  file.onchange = async () => {
    let f = file.files[0]
    if (!f) return
    let n = await api('upload?name=' + encodeURIComponent(f.name), {}, f)
    D.Media.push(n)
    p.C.background = n
    p.C.background_fit = 'contain'
    mark()
    view()
  }
  btn(r, 'Zufälliges Mood-GIF', () => {
    let l = D.Media.filter(
      (x) => /^BG\/Mood\/.*\.gif$/i.test(x) && x !== p.C.background,
    )
    if (!l.length) return msg('Keine weiteren Mood-GIFs')
    p.C.background = l[Math.floor(Math.random() * l.length)]
    p.C.background_fit = 'contain'
    mark()
    view()
  })
  btn(r, 'Aktualisieren', async () => {
    D.Media = (await api('state')).Media
    view()
  })
  note(
    d,
    'Import kopiert nach BG/Studio. Für die Zufallsauswahl GIFs in BG/Mood ablegen. MP4 benötigt FFmpeg. GIFs in der Galerie per Klick auswählen.',
  )
  if (!D.Media.length)
    note(
      d,
      'Noch keine Medien. Importiere ein Bild oder GIF, um die Galerie zu füllen.',
    )
  let search = el('input', body, null, 'wide')
  search.placeholder = 'Dateien filtern …'
  let g = el('div', body, null, 'gallery')
  function list() {
    g.replaceChildren()
    D.Media.filter((n) =>
      n.toLowerCase().includes(search.value.toLowerCase()),
    ).forEach((n) => {
      let b = btn(
        g,
        '',
        () => {
          p.C.background = n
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
function sensors() {
  const linux = D.Platform === 'linux'
  let d = card(linux ? 'Linux-Sensoren' : 'LibreHardwareMonitor')
  if (linux) {
    note(d, 'hwmon liest Linux-Sensoren und bei installiertem NVIDIA-Treiber zusätzlich NVML oder nvidia-smi. Für eine lokale LHM-Quelle die HTTP-Adresse eintragen.')
    const game = fold(d, 'Spiele-FPS unter Linux · MangoHud')
    note(game, 'FPS-Monitor im Profil einschalten und Studio vor dem Spiel starten. Die Spiel-FPS kommen aus MangoHud. Ohne aktuelle Quelle zeigt das LCD einen Strich. Die Live-View im Editor verwendet Beispielwerte.')
    if (D.FPSLaunch) {
      note(game, 'Steam · Eigenschaften → Startoptionen. MangoHud muss installiert sein. Diese Option schreibt alle 500 ms lokale CSV-Messwerte in den Sitzungsordner. Vorhandene Startoptionen beim Einrichten berücksichtigen.')
      const line = el('input', game)
      line.readOnly = true
      line.value = D.FPSLaunch
      line.setAttribute('aria-label', 'Steam-Startoption für MangoHud')
      line.onclick = () => line.select()
      btn(game, 'Startoption kopieren', async () => {
        line.select()
        try {
          await navigator.clipboard.writeText(line.value)
          msg('Startoption kopiert')
        } catch { msg('Markierten Text mit Strg+C kopieren') }
      })
    } else note(game, 'Für externe FPS-Quellen siehe Linux.md. Eine gesetzte Variable TROFEO_FPS_FILE hat Vorrang.')
    btn(d, 'Linux-Sensoren verwenden', () => {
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
  for (const [k,name] of Object.entries(fans)) {
    const input=cfg(g,name)
    if (defaults()?.Pins[k]) input.placeholder='Global · '+defaults().Pins[k]
  }
  field(g, 'Oberer Lüfter · Name', p.Top, (x) => {
    p.Top = x
    mark()
  }, [], 'text', defaults()?.Pins.TOP ? 'Global · '+defaults().Pins.TOP : '')
  note(d, defaults() ? 'Globaler Standard aktiv · '+p.C.lhm_url : 'Noch kein globaler Standard für diese Quelle.')
  const bar=row(d)
  btn(bar,'Als globalen Standard speichern',()=>{
    if (confirm('Entwurf speichern und Sensoren für alle Profile dieser Quelle einschalten? Zuordnungen und Lüfternamen werden zum Standard. Eigene Zuordnungen anderer Profile bleiben erhalten.')) commit('global')
  })
  if (defaults()) {
    btn(bar,'Profil auf Standard zurücksetzen',()=>{
      if (!confirm('Aktivierung, Zuordnungen und Lüfternamen dieses Entwurfs auf den globalen Standard zurücksetzen?')) return
      p.Bindings={}
      p.LocalActivation=false
      for(const field of Object.values(fans)) delete p.C[field]
      p.Top=''
      mark()
      view()
    })
    btn(bar,'Globalen Standard entfernen',()=>{
      if(confirm('Entwurf speichern und den globalen Standard für diese Quelle entfernen? Profile ohne eigene Zuordnung verwenden wieder die Automatik.')) commit('clearGlobal')
    })
  }
  note(d,'Eigene Zuweisungen haben Vorrang. „Global · Ein“ aktiviert die Sensoren automatisch. „Aus · nur dieses Profil“ setzt eine Ausnahme. Änderungen erreichen das LCD erst über „Auf LCD anwenden“.')
  note(
    d,
    linux ? 'Für Thermal den exakten Lüfternamen eintragen. Für Horizon Pro und CSV die Messpunkte unten auswählen. Kanalnummern vor der Zuordnung am Mainboard prüfen.' : 'LHM als Administrator starten und Remote Web Server lokal aktivieren. Zuordnung im BIOS prüfen. Namen exakt eingeben, z. B. Fan #1. Die Zuordnung unten gilt für Studio und CSV. Für die Treiber-Kacheln gelten die Namen oben.',
  )
  let mapping = fold(d, 'Sensoren zuordnen · je Profil')
  note(
    mapping,
    'Messpunkte der ausgewählten Quelle zuordnen. Die automatische Zuordnung verwendet die eingetragenen Namen und bekannte Sensorbezeichnungen. Ohne eindeutigen Treffer bleibt der Wert leer.',
  )
  note(mapping,'Mehrere GPUs? Wähle bei GPU die Kerntemperatur der gewünschten Karte. Die Automatik verwendet dann deren Sensoren. CPU_MAX zeigt den heißesten erkannten Kern, CPU_MHZ den höchsten gemeldeten Kerntakt. GPU_PPT_W bleibt getrennt von GPU_W.')
  const controls = row(mapping), fields = el('div', mapping, null, 'sensorMap')
  const summary = el('p', mapping, '', 'mapInfo')
  const unitOf = k => ['RAD','REAR','TOP','PUMP','GPU1','GPU2'].includes(k) ? 'RPM'
    : k.startsWith('VRAM_') ? 'MiB' : k.endsWith('_W') ? 'W'
    : k.endsWith('LOAD') ? '%' : k.endsWith('MHZ') ? 'MHz' : k === 'DELTA' ? 'K' : '°C'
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
        const label = el('label',box,k)
        const value = el('b',box)
        const select = el('select',box)
        select.id = 'map-'+k
        label.htmlFor = select.id
        const status = el('small',box)
        rows.set(k,{box,select,value,status})
        select.onchange = () => {
          p.Bindings[k] = select.value
          mark()
          reload()
        }
      }
      const {select,value,status,box} = rows.get(k)
      const bind = p.Bindings[k] || ''
      const options = list.filter(i => i.Unit === unit)
      const ownName = k==='TOP' ? p.Top : fans[k] && p.C[fans[k]]
      const inherited = !ownName && defaults()?.Bindings[k]
      const effective = bind || inherited
      const item = options.find(i => effective && effective!=='@auto' ? i.ID===effective : i.Matched?.includes(k))
      const names = options.map(short)
      const signature = JSON.stringify([bind,inherited,ownName,options.map(i=>[i.ID,i.Label])])
      if (signature !== select.dataset.signature) {
        select.dataset.signature = signature
        const caption = defaults() && !ownName ? 'Global · '+(inherited==='off'?'Nicht verbaut':inherited?'Zuordnung':defaults().Pins[k]||'Automatisch') : 'Automatisch'
        select.replaceChildren(new Option(caption,''),new Option('Nicht verbaut','off'))
        options.forEach((i,j)=>{
          const o = new Option(names.indexOf(names[j]) === names.lastIndexOf(names[j]) ? names[j] : i.Label,i.ID)
          o.title = i.Label+' · '+i.ID
          select.add(o)
        })
        if (defaults() || bind==='@auto') select.add(new Option('Automatisch im Profil','@auto'))
        if (bind && bind !== 'off' && bind!=='@auto' && !item) select.add(new Option('Nicht erreichbar',bind))
        select.value = bind
      }
      // Keep selection and focus intact while refreshing the visible readings.
      options.forEach((i,j) => {
        const option = select.options[j+2]
        const name = names.indexOf(names[j]) === names.lastIndexOf(names[j]) ? names[j] : i.Label
        const caption = i.Value.toLocaleString('de-DE',{maximumFractionDigits:2})+' '+unit+' · '+name
        if (option.text !== caption) option.text = caption
        option.title = caption+' · '+i.Label+' · '+i.ID
      })
      select.title = item ? item.Label+' · '+item.ID : bind || 'Automatisch'
      const v = item?.Value
      value.textContent = v == null ? '—' : v.toLocaleString('de-DE',{maximumFractionDigits:1})+' '+unit
      value.className = v == null ? '' : p.Warn[k]>0 && v>=p.Warn[k] ? 'warn' : 'ok'
      status.textContent = (bind || ownName ? 'Profil · ' : defaults() ? 'Global · ' : '') +
        (effective === 'off' ? 'Deaktiviert' : item ? short(item) : effective && effective!=='@auto' ? 'Quelle fehlt' : 'Kein eindeutiger Wert')
      box.classList.remove('duplicate')
      if (item) {
        if (!used.has(item.ID)) used.set(item.ID,[])
        used.get(item.ID).push(k)
      }
    }
    for (const keys of used.values()) if (keys.length>1) for (const k of keys) {
      const r=rows.get(k)
      r.box.classList.add('duplicate')
      r.status.textContent = 'Auch für '+keys.filter(x=>x!==k).join(', ')
    }
    summary.textContent = [x.Info, list.length+' Messpunkte', x.Status==='AUS'?'Nur Vorschau · Sensoren im Profil deaktiviert':''].filter(Boolean).join(' · ')
  }
  function reload() {
    loaded=true
    clearTimeout(poll)
    run()
  }
  btn(controls, 'Lokale Sensoren laden', reload)
  btn(controls, 'Diagnose exportieren', () => {
    if (!snapshot) return msg('Zuerst Sensoren laden.',true)
    const data={platform:D.Platform,info:snapshot.Info,sensors:snapshot.List.map(({Name,Unit,Value,Matched})=>({Name,Unit,Value,Matched}))}
    const a=document.createElement('a')
    a.href=URL.createObjectURL(new Blob([JSON.stringify(data,null,2)],{type:'application/json'}))
    a.download='Trofeo-Sensoren.json'
    a.click()
    setTimeout(()=>URL.revokeObjectURL(a.href),1000)
  })
  let title = el('h3', d, 'Verbindung wird geprüft …'),
    table = el('div', d),
    info = note(d, '')
  btn(d, 'Aktive Maxima zurücksetzen', async () => {
    await api('reset')
    msg('Neue Messreihe gestartet')
  })
  let id = seq
  async function run() {
    const token = ++generation
    try {
      let x = await api(loaded ? 'inspect' : 'live', { P: p })
      if (id !== seq || token !== generation) return
      if (loaded) refresh(x)
      live = x.V
      title.textContent = 'Sensoren ' + x.Status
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
            REAR: 'Heck',
            TOP: 'Oben hinten',
            PUMP: 'Pumpe',
            HOT: 'GPU Hotspot',
          }[k] || k,
        )
        el(
          'b',
          r,
          (v == null ? '--' : v.toLocaleString('de-DE',{maximumFractionDigits:2})) + unit,
          v >= p.Warn[k] && p.Warn[k] > 0 ? 'warn' : '',
        )
        if (p.ID === D.DB.Active?.ID) el('span', r, 'Max ' + (x.Max[k]?.toLocaleString('de-DE',{maximumFractionDigits:2}) ?? '–'))
      })
      info.textContent =
        x.Issue || x.Log || 'Maxima laufen bei aktivem CSV oder Live-Layout.'
      paint()
    } catch (e) {
      if (id !== seq || token !== generation) return
      if (loaded) {refresh({List:[],Info:'Quelle nicht erreichbar'});snapshot=null}
      table.replaceChildren()
      title.textContent = e.message
    }
    if (id === seq && token === generation)
      poll = setTimeout(run, Math.max(1, +p.C.lhm_interval || 2) * 1000)
  }
  run()
  let w = grid(fold(body, 'Warnwerte für @COLOR…@ · 0 deaktiviert'))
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
  let d = card('Trofeo 3.20 · ' + Object.keys(S.fields).length + ' Felder')
  note(
    d,
    'Layout-Rotation z. B. default:30, weather:5. Leere Felder verwenden den Treiberstandard. Hinweise per Mauszeiger · ↻ Neustart · Mehrfachwerte mit Komma. Zugangsdaten stehen lokal im Klartext.',
  )
  let input = el('input', d, null, 'wide')
  input.placeholder = 'Parameter oder Beschreibung suchen …'
  let a = el('div', body)
  function list() {
    a.replaceChildren()
    let gs = {}
    for (let [k, f] of Object.entries(S.fields)) {
      if (
        !(k + ' ' + f.g + ' ' + f.h + ' ' + labels[k])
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
  let b = fold(body, 'Expertenmodus · alle Schlüssel als Text')
  let text = el('textarea', b)
  text.rows = 16
  b.ontoggle = () => {
    if (b.open && !rawBad)
      text.value = Object.entries(D.DB.Defaults?.[p.C.lhm_url] && !p.LocalActivation ? {...p.C,lhm:"true"} : p.C)
        .map(([k, v]) => k + ' = ' + v)
        .join('\n')
  }
  let err = note(b, '')
  text.oninput = () => {
    let c = Object.create(null)
    rawBad = false
    for (let line of text.value.split('\n')) {
      if (!line.trim() || line.trim().startsWith('#')) continue
      let m = line.match(/^\s*(\w+)\s*=\s*(.*)$/)
      if (!m || m[1] in c || m[1] === '__proto__') {
        rawBad = true
        break
      }
      c[m[1]] = m[2].trim()
    }
    if (!rawBad) {
      if (c.orientation !== p.C.orientation) {
        if (['landscape','portrait'].includes(c.orientation)) return switchOrientation(c.orientation)
        rawBad = true
      } else {
        const inherited = D.DB.Defaults?.[p.C.lhm_url] && !p.LocalActivation
        if (inherited && c.lhm === 'true') {
          if (p.C.lhm == null) delete c.lhm
          else c.lhm = p.C.lhm
        } else if (inherited && c.lhm === 'false') p.LocalActivation = true
        p.C = c
        list()
      }
    }
    err.textContent = rawBad
      ? 'Ausrichtung, Gleichheitszeichen und doppelte Schlüssel prüfen'
      : 'Übernommen'
    mark()
  }
}
function checks() {
  let d = card('Profilprüfung')
  note(
    d,
    'Prüft den aktuellen Entwurf oder beide Ausrichtungen aller gespeicherten Profile. Der Rendertest ruft den Renderer für jedes Profil ohne LCD-Zugriff auf.',
  )
  let r = row(d),
    out = el('pre', d)
  async function check(batch, real) {
    out.textContent = ''
    for (let x of batch) {
      out.textContent += x.Name + (x.C.orientation === 'portrait' ? ' · Hochformat' : ' · Querformat') + ' … '
      try {
        await api(real ? 'preview' : 'validate', { P: x })
        out.textContent += 'OK\n'
      } catch (e) {
        out.textContent += e.message + '\n'
      }
    }
  }
  btn(r, 'Entwurf prüfen', () => check([p], false))
  btn(r, 'Alle prüfen', () => check(both(), false))
  btn(r, 'Alle rendern', () => check(both(), true))
  d = card('Anmeldung & Betrieb')
  if (D.PlatformInfo) note(d, D.PlatformInfo)
  note(
    d,
    D.Platform === 'linux' ? 'XDG-Autostart öffnet Studio bei der Desktop-Anmeldung ohne Browser und startet den Treiber bei aktivem Profil und verbundenem Display. Programme am selben Ort belassen.' : 'Den Treiber-Autostart separat einrichten. Für dynamische Sensoren und CSV kann die zusätzliche Studio-Aufgabe das Studio ohne Browser starten. Die EXE muss am selben Ort bleiben.',
  )
  r = row(d)
  for (let mode of ['on', 'off'])
    btn(
      r,
      mode === 'on'
        ? 'Studio-Autostart einrichten'
        : 'Studio-Autostart entfernen',
      async () => {
        if (
          confirm(
            'Studio-Aufgabe ' +
              (mode === 'on' ? 'einrichten oder ersetzen?' : 'entfernen?'),
          )
        ) {
          await api('login', { Mode: mode })
          msg('Autostart geändert')
        }
      },
    )
  note(
    d,
    D.Platform === 'linux' ? 'Das Schließen des Tabs lässt Studio weiterlaufen. Ein erneuter Start öffnet die Oberfläche. Studio beenden stoppt auch den eigenen Treiber.' : 'Fenster schließen lässt Studio weiterlaufen. Erneuter EXE-Start öffnet die Oberfläche. „Studio beenden“ stoppt den Hintergrunddienst.',
  )
}
