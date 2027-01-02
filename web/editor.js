function lines() {
  return p.Layout.split(/\r?\n/)
}
function parse(line, i) {
  let w = line.trim().match(/(?:[^\s"]|"[^"]*")+/g) || [],
    kind = w.shift(),
    obj = Object.create(null)
  if (!kinds.includes(kind)) return null
  for (let item of w) {
    let j = item.indexOf('=')
    if (j > 0) obj[item.slice(0, j)] = item.slice(j + 1).replace(/^"|"$/g, '')
  }
  return { i, kind, obj }
}
function elements() {
  return lines().map(parse).filter(Boolean)
}
function change(e) {
  let l = lines()
  l[e.i] =
    e.kind +
    ' ' +
    Object.entries(e.obj)
      .sort(([a], [b]) => Number(a === 'text') - Number(b === 'text'))
      .filter(([k, v]) => v !== '' || k === 'text')
      .map(
        ([k, v]) =>
          k +
          '=' +
          (/\s/.test(v) || ['text', 'file'].includes(k)
            ? '"' + v.replaceAll('"', "'") + '"'
            : v),
      )
      .join(' ')
  p.Layout = l.join('\n')
  mark()
  let raw = $('#layoutRaw')
  if (raw) raw.value = p.Layout
}
const base = {
  text: 'x=50 y=50 anchor=c w=90 size=5 color=#FFFFFF font=smooth text="CPU {cpu_temp}"',
  rect: 'x=5 y=46 w=90 h=8 color=#142433 opacity=80',
  bar: 'x=5 y=50 w=90 h=1 value=cpu color=#65F0CD back=#244153',
  ring: 'x=50 y=50 w=40 h=10 anchor=c value=gpu color=#65F0CD back=#183142 thick=10 text="{gpu}"',
  spectrum:
    'x=5 y=47 w=90 h=6 style=area bars=48 sym=true color=#59DAFF color2=#FF4667',
  image: 'x=10 y=45 w=80 h=10 opacity=90',
  calendar: 'x=5 y=45 w=90 h=12',
  procs: 'x=5 y=45 w=90 h=14 sort=cpu',
  cozy: 'x=0 y=0 w=100 h=100 object=snow anim=true',
  weather: 'x=5 y=45 w=90 h=10',
  forecast: 'x=5 y=45 w=90 h=10 days=3',
}
function editor() {
  let d = card(tr('Template-Editor'))
  const modes=el('div',d,null,'editor-modes')
  for(const [expert,label] of [[false,'Standard'],[true,say('Experte','Expert')]]){
    const button=btn(modes,label,()=>{
      if(expert===expertMode)return
      expertMode=expert
      resetTools()
      view()
    })
    button.setAttribute('aria-pressed',String(expert===expertMode))
  }
  if(!expertMode){
    if(p.C.layout==='custom')return simplePanel(d)
    if(p.C.layout!=='tiles'){
      note(d,say('Für feste Layouts stehen im Expertenmodus weitere Optionen bereit.','Switch to Expert for fixed layouts.'))
      return
    }
  }
  if(expertMode)cfg(d, 'layout')
  let presets = Object.keys(D.Builtins)
    .filter((k) => !k.endsWith('.portrait'))
    .sort()
  if (expertMode && presets.length) {
    let load = row(d)
    load.style.marginTop = '12px'
    let pick = select(
      load,
      presets,
      presets.includes(p.C.layout) ? p.C.layout : 'halo',
      () => {},
    )
    btn(load, tr('Als Ebenen laden'), () => {
      if (p.Layout && !confirm(tr('Ebenen im Entwurf ersetzen?'))) return
      p.C.layout = 'custom'
      p.Layout =
        D.Builtins[
          pick.value + (p.C.orientation === 'portrait' ? '.portrait' : '')
        ] || D.Builtins[pick.value]
      sel = -1
      mark()
      view()
    })
  }
  if (p.C.layout === 'tiles') {
    note(d, tr('Komma trennt Spalten, | beginnt eine neue Zeile.'))
    cfg(d, 'tiles')
    let rows =
      p.C.tiles?.split('|').map((s) => s.split(',').map((x) => x.trim())) || []
    function sync() {
      p.C.tiles = rows.map((r) => r.join(', ')).join(' | ')
      mark()
      view()
    }
    rows.forEach((ls, i) => {
      let r = row(d)
      r.style.marginTop = '9px'
      ls.forEach((x, j) =>
        select(
          r,
          [tr('– entfernen –'), ...S.tiles, ...S.tiles.map((n) => n + ':ring'), x],
          x,
          (v) => {
            if (v.startsWith('–')) ls.splice(j, 1)
            else ls[j] = v
            if (!ls.length) rows.splice(i, 1)
            sync()
          },
        ),
      )
      btn(r, '＋', () => {
        ls.push('cpu')
        sync()
      })
    })
    btn(d, tr('＋ Zeile'), () => {
      rows.push(['cpu', 'gpu'])
      sync()
    })
    group(
      card(tr('Kacheldesign')),
      'tiles_opacity tiles_radius tiles_gap tiles_theme tiles_font tiles_color tiles_text_color tiles_bg tiles_bg_dim tiles_rpm tiles_fan_max tiles_bar_color',
    )
    return
  }
  if (p.C.layout !== 'custom') {
    note(
      d,
      tr('Die Anordnung ist in diesem Trofeo-Layout festgelegt. Für freie Ebenen „custom“ wählen.'),
    )
    return
  }
  spectrumControl(d)
  let list = elements()
  if (!list.some((e) => e.i === sel)) sel = list[0]?.i ?? -1
  let r = row(d),
    kind = select(r, kinds, 'text', () => {})
  r.style.margin = '12px 0'
  btn(
    r,
    tr('＋ Ebene'),
    () => {
      let k = kind.value
      if (k === "spectrum") p.ShowSpectrum = true
      p.Layout =
        p.Layout.trimEnd() +
        '\n' +
        k +
        ' ' +
        base[k] +
        (k === 'image'
          ? ' file="' + (D.Media.find((n) => n.endsWith('.png')) || '') + '"'
          : '')
      sel = lines().length - 1
      mark()
      view()
    },
    'primary',
  )
  btn(r, tr('Leeren'), () => {
    if (confirm(tr('Alle Ebenen im Entwurf entfernen?'))) {
      p.Layout = ''
      mark()
      view()
    }
  })
  note(
    d,
    tr('Ebene in der Vorschau ziehen oder hier auswählen. Position und Größe in Prozent.'),
  )
  let n = el('select', d, null, 'wide')
  list.forEach((e) => {
    let o = el(
      'option',
      n,
      e.i +
        1 +
        ' · ' +
        e.kind +
        '   ' +
        (e.obj.text || e.obj.value || e.obj.color || ''),
    )
    o.value = e.i
  })
  n.value = sel
  n.onchange = () => {
    sel = +n.value
    view()
  }
  let e = list.find((e) => e.i === sel)
  if (e) {
    let v = e.obj,
      r = row(d)
    r.style.marginTop = '10px'
    function edit(op) {
      let l = lines(),
        j = sel
      if (op === 'dup') {
        l.splice(j + 1, 0, l[j])
        sel++
      } else if (op === 'del') l.splice(j, 1)
      else if (l[j + op] != null) {
        ;[l[j], l[j + op]] = [l[j + op], l[j]]
        sel += op
      }
      p.Layout = l.join('\n')
      mark()
      view()
    }
    btn(r, tr('Duplizieren'), () => edit('dup'))
    btn(r, '↑', () => edit(-1))
    btn(r, '↓', () => edit(1))
    btn(r, tr('Entfernen'), () => edit('del'))
    let box = card(tr('Eigenschaften · ') + e.kind)
    function prop(g, k) {
      let choices = S.props[k] || [],
        range = S.ranges[k]
      if (k === 'file') choices = D.Media.filter((x) => !x.endsWith('.mp4'))
      let a = field(
        g,
        k,
        v[k] || '',
        (s) => {
          v[k] = s
          change(e)
        },
        choices.length ? ['', ...choices] : [],
        range ? 'number' : 'text',
        range?.join(' – ') || '',
      )
      if (range) {
        a.min = range[0]
        a.max = range[1]
        a.step = 'any'
      }
      return a
    }
    let keys = new Set([
      'x',
      'y',
      'w',
      'h',
      'anchor',
      'opacity',
      'color',
      ...Object.keys(v),
    ])
    if (e.kind === 'text' || e.kind === 'ring') {
      keys.add('text')
      keys.add('size')
      keys.add('weight')
      keys.add('font')
      let txt = prop(box, 'text'),
        r = row(box)
      r.style.margin = '10px 0'
      let a = select(
        r,
        [
          ...S.placeholders.map((k) => '{' + k + '}'),
          ...D.Columns.flatMap((k) => ['@' + k + '@', '@MAX' + k + '@']),
          '@STATUS@',
        ],
        '{cpu}',
        () => {},
      )
      btn(r, tr('Einfügen'), () => {
        txt.setRangeText(a.value, txt.selectionStart, txt.selectionEnd, 'end')
        txt.oninput()
        txt.focus()
      })
    }
    if (e.kind === 'spectrum')
      'style shape gap bars sym color2 flow flip band channel'
        .split(' ')
        .forEach((k) => keys.add(k))
    let g = grid(box)
    for (let k of keys) if (k !== 'text') prop(g, k)
    let more = grid(fold(box, tr('Weitere Eigenschaften')))
    for (let k of Object.keys(S.props)) if (!keys.has(k)) prop(more, k)
  }
  let f = fold(body, tr('Layout-Quelltext · .layout'))
  let raw = el('textarea', f)
  raw.id = 'layoutRaw'
  raw.rows = 14
  raw.value = p.Layout
  raw.oninput = () => {
    p.Layout = raw.value
    mark()
  }
  btn(f, tr('Ebenen aktualisieren'), view)
}
function url(n) {
  return n.split('/').map(encodeURIComponent).join('/')
}
const demo = {
  cpu: '42%',
  gpu: '88%',
  ram: '51%',
  cpu_temp: '53°C',
  gpu_temp: '62°C',
  fps: '165',
  time_short: '21:07',
  time: '21:07:43',
  cpu_freq: '5.1 GHz',
  ram_used: '16 GB',
  gpu_power: '242 W',
  cpu_power: '71 W',
  weather_temp: '14°C',
  song: 'Neon · Horizon',
  date: '29.12.2026',
  cpu_mhz: '5100',
  disk: '32%', disk_read: '120 MB/s', disk_write: '38 MB/s', net_down: '12 MB/s', net_up: '2 MB/s',
  gpu_hotspot: '71°C',
}
const samples = {
  CPU: 53,
  GPU: 62,
  CCD: 49,
  HOT: 71,
  VRAM: 66,
  PUMP: 3342,
  REAR: 873,
  TOP: 821,
  RAD: 1103,
  DIMM1: 41,
  DIMM2: 42,
  SSD1: 43,
  SSD2: 45,
  GPU1: 1300,
  GPU2: 1299,
  DELTA: 9,
  GPU_MHZ: 2595,
  CPU_MAX: 58,
  CPU_MHZ: 4850,
  GPU_MEM_MHZ: 2200,
  GPU_PPT_W: 109,
  STATUS: 'OK',
}
function paint() {
  if (!p) return
  let c = p.C,
    stage = $('#stage'),
    s = $('#screen'),
    bg = $('#bg'),
    l = $('#layers'),
    portrait = c.orientation === 'portrait',
    ratio = portrait ? 462 / 1920 : 1920 / 462
  $('main').classList.toggle('landscape', !portrait)
  $('#orientation').value = c.orientation
  let w = Math.min(stage.clientWidth - 16, (stage.clientHeight - 20) * ratio),
    h = w / ratio
  s.style.width = w + 'px'
  s.style.height = h + 'px'
  s.style.backgroundColor = c.background_color || '#030711'
  $('#size').textContent = portrait ? '462 × 1920' : '1920 × 462'
  if (lastBG !== c.background) {
    lastBG = c.background
    bg.replaceChildren()
    if (lastBG && D.Media.includes(lastBG)) {
      let m = el(/\.mp4$/i.test(lastBG) ? 'video' : 'img', bg)
      m.muted = m.loop = m.autoplay = true
      if (m.tagName === "IMG") m.onload = () => { if (m === bg.firstChild) paint() }
      m.src = url(lastBG)
    }
  }
  let m = bg.firstChild
  if (m) {
    // Match the native renderer's 1:1 image fit in a scaled preview.
    const nativeSize = c.background_fit === 'original' && m.naturalWidth
    const pos = c.background_position || 'center'
    const iw = nativeSize ? m.naturalWidth * w / (portrait ? 462 : 1920) : w
    const ih = nativeSize ? m.naturalHeight * h / (portrait ? 1920 : 462) : h
    m.style.width = iw + 'px'
    m.style.height = ih + 'px'
    m.style.left = (w-iw) * (pos.includes('left') ? 0 : pos.includes('right') ? 1 : .5) + 'px'
    m.style.top = (h-ih) * (pos.includes('top') ? 0 : pos.includes('bottom') ? 1 : .5) + 'px'
    m.style.objectFit =
      { original: 'contain', stretch: 'fill' }[c.background_fit] ||
      c.background_fit ||
      'cover'
    m.style.objectPosition = (c.background_position || 'center').replace(
      '-',
      ' ',
    )
    m.style.filter = 'brightness(' + (100 - Math.max(0, Math.min(100, +c.background_dim || 0))) + '%)'
    m.style.transform =
      'translate(' +
      ((+c.background_offset_x || 0) * w) / (portrait ? 462 : 1920) +
      'px,' +
      ((+c.background_offset_y || 0) * h) / (portrait ? 1920 : 462) +
      'px)'
  }
  l.replaceChildren()
  l.style.display = 'block'
  if (p.MediaOnly && c.layout === 'custom' && tab !== 1) return
  let scale = Math.min(w, h) / 462
  if (c.layout === 'tiles') {
    let rows = (c.tiles || '').split('|')
    if (portrait) {
      const tiles = rows.flatMap(r => r.split(','))
      const cols = tiles.length > 6 ? 2 : 1
      rows = []
      for (let i=0; i<tiles.length; i+=cols) rows.push(tiles.slice(i,i+cols).join(','))
    }
    l.style.display = 'grid'
    l.style.gap = '4px'
    l.style.padding = '5px'
    rows.forEach((x) => {
      let r = row(l)
      r.style.gap = '3px'
      for (let t of x.split(',')) {
        let k = t.trim().split(':')[0]
        let cell = el(
          'div',
          r,
          k.replaceAll('_', ' ').toUpperCase() +
            '\n' +
            (demo[k] ||
              {
                pump: '3342',
                cpu_fan: '1103',
                gpu_fan: '1299',
                case_fan: '873',
                cpu_watt: '71 W',
                gpu_watt: '242 W',
                mb_temp: '33°C',
                disk_temp: '52°C',
              }[k] ||
              '—'),
          'tile',
        )
        Object.assign(cell.style, {
          flex: 1,
          height: '100%',
          whiteSpace: 'pre-line',
          fontSize: 21 * scale + 'px',
          backgroundColor:
            'rgba(4,12,24,' + +(c.tiles_opacity ?? 60) / 100 + ')',
        })
      }
    })
    return
  }
  l.style.padding = '0'
  if (c.layout !== 'custom') {
    el('div', l, (c.layout || 'default') + tr(' · Trofeo-PNG öffnen'), 'card')
    return
  }
  for (let e of elements()) {
    if (e.kind === "spectrum" && !p.ShowSpectrum) continue
    let v = e.obj,
      a = v.anchor || (e.kind === 'ring' ? 'c' : 'tl'),
      x = a.includes('r') ? 100 : a.includes('l') ? 0 : 50,
      y = a.includes('b') ? 100 : a.includes('t') ? 0 : 50
    let box = el(
        'div',
        l,
        null,
        'layer' + (tab === 1 && sel === e.i ? ' selected' : ''),
      ),
      col = v.color?.startsWith('#') ? v.color : '#eff6ff'
    box.dataset.kind = e.kind
    let width = ((+v.w || 20) * w) / 100,
      ht = ((+v.h || 4) * h) / 100
    Object.assign(box.style, {
      left: (+v.x || 0) + '%',
      top: (+v.y || 0) + '%',
      transform: 'translate(-' + x + '%,-' + y + '%)',
      width: width + 'px',
      height: ht + 'px',
      color: col,
      opacity: (v.opacity ?? 100) / 100,
      fontSize: (+v.size || 3) * 8 * scale + 'px',
      fontWeight: 600,
      justifyContent:
        x === 100 ? 'flex-end' : x === 50 ? 'center' : 'flex-start',
    })
    if (v.text)
      box.textContent = v.text
        .replace(/\{(\w+)\}/g, (_, k) =>
          k === 'weather_city' ? c.weather_city || '' : (demo[k] ?? '–'),
        )
        .replace(/@(\w+)@/g, (_, k) => {
          k = k.replace(/^MAX/, '')
          const value = (tab === 3 ? live : samples)[k]
          if (k === 'DELTA' && Number.isFinite(value)) {
            return value.toLocaleString(tr('de-DE'), {
              maximumFractionDigits: 1, useGrouping: false,
            })
          }
          return value ?? '–'
        })
    switch (e.kind) {
      case 'text':
        box.style.height = 'auto'
        if (!v.w) box.style.width = 'auto'
        if (box.scrollWidth > width && v.w)
          box.style.fontSize =
            (parseFloat(box.style.fontSize) * width) / box.scrollWidth + 'px'
        break
      case 'rect':
        box.style.backgroundColor = col
        break
      case 'bar':
        box.style.background =
          'linear-gradient(90deg,' +
          col +
          ',' +
          (v.color2 || col) +
          ' 62%, ' +
          (v.back || '#183142') +
          ' 62%)'
        break
      case 'ring':
        box.style.borderRadius = '50%'
        box.style.border = '3px solid ' + col
        box.style.borderLeftColor = v.back || '#183142'
        break
      case 'image':
        if (D.Media.includes(v.file)) {
          let m = el('img', box)
          m.src = url(v.file)
          m.style.cssText = 'max-width:100%;max-height:100%'
        }
        break
      case 'spectrum':
        for (let i = 0; i < 32; i++) {
          let b = el('div', box)
          b.style.cssText =
            'flex:1;height:' +
            (14 + Math.abs(Math.sin(i * 0.48) * Math.cos(i * 0.28)) * 85) +
            '%;background:' +
            (i > 15 ? v.color2 || col : col)
        }
        break
      default:
        box.textContent = e.kind
    }
    if(tab===1 && !expertMode){
      enableHandles(box,e,w,h)
      continue
    }
    box.onpointerdown = (ev) => {
      if (tab !== 1 || ev.button!==0) return
      ev.preventDefault()
      sel = e.i
      let X = +v.x || 0,
        Y = +v.y || 0
      document.onpointermove = (t) => {
        v.x = Math.max(
          0,
          Math.min(100, X + ((t.clientX - ev.clientX) * 100) / w),
        ).toFixed(2)
        v.y = Math.max(
          0,
          Math.min(100, Y + ((t.clientY - ev.clientY) * 100) / h),
        ).toFixed(2)
        change(e)
      }
      document.onpointerup = () => {
        document.onpointermove = document.onpointerup = null
        view()
      }
    }
  }
}
new ResizeObserver(paint).observe($('#stage'))
fetch('schema.json')
  .then((r) => r.json())
  .then((x) => {
    S = x
    return init()
  })
