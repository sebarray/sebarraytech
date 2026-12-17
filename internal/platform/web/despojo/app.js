const el = id => document.getElementById(id)
const audio = el('audio')
const files = ['domingo.mp3','requiem.mp3','tu nieto.mp3']
let album = JSON.parse(el('local-data').textContent)
let index = 0
let unlocked = false
const durations = []
const format = seconds => Number.isFinite(seconds) ? Math.floor(seconds / 60) + ':' + String(Math.floor(seconds % 60)).padStart(2,'0') : '—'
const paths = {
  play:'M7 4v16l13-8z', pause:'M6 4h4v16H6zm8 0h4v16h-4z',
  prev:'M4 5h3v14H4zm15 0v14L8 12z', next:'M17 5h3v14h-3zM5 5l11 7-11 7z',
  volume:'M3 9h4l5-4v14l-5-4H3z M15 8q5 4 0 8m3-11q8 7 0 14',
  muted:'M3 9h4l5-4v14l-5-4H3z M16 9l6 6m0-6l-6 6',
  lock:'M5 10h14v11H5z M8 10V7a4 4 0 0 1 8 0v3',
  signal:'M3 10h3v8H3zm5-7h3v18H8zm5 4h3v13h-3zm5 4h3v6h-3z'
}
function icon(name) {
  const outline = ['lock','volume','muted'].includes(name)
  return '<svg aria-hidden="true" viewBox="0 0 24 24" fill="'+(outline?'none':'currentColor')+'" stroke="'+(outline?'currentColor':'none')+'" stroke-width="1.8"><path d="'+paths[name]+'"/></svg>'
}
for (const key of ['prev','next','lock']) el(key).innerHTML = icon(key)
function render() {
  const playing = !audio.paused
  el('current').textContent = album.canciones[index].titulo
  el('hero').innerHTML = icon(playing?'pause':'play') + (playing?'Pausar':'Escuchar EP')
  el('play').innerHTML = icon(playing?'pause':'play')
  el('play').setAttribute('aria-label',playing?'Pausar':'Reproducir')
  el('end').textContent = format(durations[index])
  album.canciones.forEach((song,i) => {
    const row = el('tracks').children[i]
    row.classList.toggle('active',i===index)
    row.setAttribute('aria-label',(i===index && playing?'Pausar ':'Escuchar ')+song.titulo)
    row.querySelector('em').innerHTML = i===index ? icon('signal') : String(i+1).padStart(2,'0')
    row.querySelector('strong').textContent = song.titulo
    row.querySelector('.duration').textContent = format(durations[i])
    row.lastElementChild.innerHTML = icon(i===index && playing?'pause':'play')
  })
  if (files.every((_,i)=>Number.isFinite(durations[i]))) el('total').textContent = format(durations.reduce((a,b)=>a+b,0))+' min'
}
function progress() {
  const position = audio.duration ? audio.currentTime/audio.duration : 0
  el('time').textContent = format(audio.currentTime)
  el('seek').value = position*1000
  el('seek').style.setProperty('--fill',position*100+'%')
}
async function start() {
  try { await audio.play() }
  catch (error) { if (error.name !== 'AbortError') el('current').textContent = 'No se pudo reproducir el tema' }
}
function select(i) {
  index = i
  audio.src = files[i]
  progress()
  render()
}
function toggle() { if(audio.paused) start(); else audio.pause() }
files.forEach((file,i) => {
  const row = document.createElement('button')
  row.className = 'track'
  row.innerHTML = '<em></em><strong></strong><span class="duration"></span><span></span>'
  row.onclick = () => { if (index===i) toggle(); else { select(i); start() } }
  el('tracks').append(row)
  const probe = new Audio()
  probe.preload = 'metadata'
  probe.onloadedmetadata = () => { durations[i]=probe.duration; render() }
  probe.src = file
})
el('hero').onclick = el('play').onclick = toggle
el('prev').onclick = () => { select((index+files.length-1)%files.length); start() }
el('next').onclick = () => { select((index+1)%files.length); start() }
audio.onended = () => { if(index+1<files.length){ select(index+1); start() } else select(0) }
audio.onplay = audio.onpause = render
audio.ontimeupdate = progress
el('seek').oninput = () => { if(Number.isFinite(audio.duration)) audio.currentTime=audio.duration*el('seek').value/1000; progress() }
function volume() {
  const v = audio.muted?0:audio.volume
  el('mute').innerHTML = icon(v?'volume':'muted')
  el('mute').setAttribute('aria-label',v?'Silenciar':'Activar sonido')
  el('vol').value = v
  el('vol').style.setProperty('--fill',v*100+'%')
}
el('vol').oninput = () => { audio.volume = Number(el('vol').value); audio.muted=false; volume() }
el('mute').onclick = () => { if (!audio.volume) { audio.volume=1; audio.muted=false } else audio.muted=!audio.muted; volume() }
function page() {
  const song = album.canciones[Number(el('choice').value)]
  const copy = el('copy')
  copy.replaceChildren()
  function add(tag,text) { const part=document.createElement(tag); part.textContent=text; copy.append(part) }
  if(song.titulo_provisional) add('small','Título provisional')
  add('h3','Letra')
  song.estrofas.forEach(verse=>add('p',verse.join('\n')))
  add('h3','Descripción')
  song.descripcion.split('\n\n').forEach(p=>add('p',p))
}
function showPages() {
  el('gate').hidden=true
  el('pages').hidden=false
  el('choice').replaceChildren(...album.canciones.map((s,i)=>new Option(s.titulo,i)))
  el('choice').value=index
  page()
}
document.querySelectorAll('.notesBtn').forEach(b=>b.onclick=()=>{
  if(unlocked) showPages()
  el('modal').showModal()
  if(!unlocked) el('answer').focus()
})
el('close').onclick=()=>el('modal').close()
el('choice').onchange=page
el('gate').onsubmit=e=>{
  e.preventDefault()
  if(el('answer').value.trim()==='920'){ unlocked=true; showPages(); el('choice').focus() }
  else { el('msg').textContent='Ese número no abre el cuaderno. Probá de nuevo.'; el('answer').select() }
}
select(0)
volume()
if(location.protocol!=='file:') fetch('despojos.json').then(r=>r.json()).then(data=>{album=data; render(); if(unlocked) showPages()}).catch(()=>{})
