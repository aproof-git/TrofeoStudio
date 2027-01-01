'use strict'

function visibleProfiles() {
  return D.DB.Profiles.filter(x => !D.DB.Archived?.[x.ID])
}

$('#manage-profiles').onclick = () => {
  if (pending || !discard()) return
  const t = (de,en) => document.documentElement.lang === 'en' ? en : de
  const modal = $('#dialog')
  const box = el('div',showDialog(),null,'manager')
  el('h2',box,tr('Profile verwalten'))
  const tabs = row(box)
  const filter = el('input',box)
  filter.type = 'search'
  filter.placeholder = t('Profil suchen …','Find a profile …')
  filter.setAttribute('aria-label',filter.placeholder)
  const status = el('div',box)
  status.setAttribute('role','status')
  const list = el('div',box,null,'managed-list')
  let archived = false
  const changeTab = value => { archived = value; filter.value = ''; draw() }
  const visible = btn(tabs,'',()=>changeTab(false))
  const hidden = btn(tabs,'',()=>changeTab(true))
  async function change(mode,x,name) {
    if (pending) return
    pending = true
    box.inert = true
    $('#close').disabled = true
    modal.oncancel = e=>e.preventDefault()
    try {
      await api(mode === 'delete' ? 'delete' : 'manage',{
        Mode:mode, P:{ID:x?.ID,Name:name}, Version:D.DB.Version,
      })
      const id = mode === 'restore' ? x.ID : p.ID
      await init(id,tab)
      status.textContent = t('Gespeichert. Sicherung unter System verfügbar.','Saved. Backup available under System.')
      draw()
    } catch (e) {
      status.textContent = e.message === 'profile.name' ? 'Name mit bis zu 120 Byte ohne Steuerzeichen eingeben.' :
        e.message === 'profile.protected' ? 'Aktives und letztes sichtbares Profil sind geschützt.' : e.message
    } finally {
      pending = false
      box.inert = false
      $('#close').disabled = false
      modal.oncancel = null
    }
  }
  function draw() {
    const n = visibleProfiles().length
    visible.textContent = t('Sichtbar','Visible')+' · '+n
    hidden.textContent = t('Archiv','Archive')+' · '+(D.DB.Profiles.length-n)
    visible.setAttribute('aria-pressed',String(!archived))
    hidden.setAttribute('aria-pressed',String(archived))
    list.replaceChildren()
    const query = filter.value.trim().toLowerCase()
    for (const x of D.DB.Profiles) {
      if (!!D.DB.Archived?.[x.ID] !== archived) continue
      const title = x.Name
      if (!title.toLowerCase().includes(query)) continue
      const active = x.ID===D.DB.Active?.ID
      const line = el('div',list,null,'managed-row')
      const desc = el('div',line)
      el('strong',desc,title)
      if (active) el('small',desc,t('Aktiv auf dem LCD','Active on LCD'))
      const actions = row(line)
      btn(actions,t('Umbenennen','Rename'),()=>{
        actions.replaceChildren()
        const input = el('input',actions)
        input.value = x.Name
        input.setAttribute('aria-label',tr('Profilname'))
        const save = btn(actions,tr('Speichern'),()=>change('rename',x,input.value),'primary')
        input.oninput = () => {save.disabled = !input.value.trim() || input.value.trim() === x.Name || new TextEncoder().encode(input.value.trim()).length>120}
        input.oninput()
        input.onkeydown = e=>{if(e.key==='Enter')save.click()}
        btn(actions,t('Abbrechen','Cancel'),draw)
        input.select()
      })
      if (archived) {
        btn(actions,t('Wiederherstellen','Restore'),()=>change('restore',x))
        if (x.ID.startsWith('user-')) btn(actions,t('Löschen','Delete'),()=>{
          actions.replaceChildren()
          btn(actions,t('Löschen bestätigen','Confirm deletion'),()=>change('delete',x),'danger')
          btn(actions,t('Abbrechen','Cancel'),draw)
        })
      } else {
        btn(actions,t('Archivieren','Archive'),()=>change('archive',x)).disabled = active || n===1
      }
    }
    if (!list.childElementCount) note(list,query?t('Keine Treffer','No matches'):t('Archiv ist leer.','Archive is empty.'))
  }
  filter.oninput = draw
  draw()
  filter.focus()
}
