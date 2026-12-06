<script setup>
// Dochádzkový terminál pre tablet: zamestnanec ťukne na svoje meno, vyberie
// udalosť a potvrdí PIN-om, alebo priloží čip k čítačke (píše ako klávesnica). Stránku otvára tajný odkaz, bez prihlásenia;
// vidí iba mená a stav dochádzky.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { api } from '../lib/api.js'
import { createWedge } from '../lib/wedge.js'
import { cameraSupported } from '../lib/qrcam.js'
import QrCamera from '../components/QrCamera.vue'
import { clock, kindLabel, nextKinds, stateInfo, timeOf } from '../lib/attendance.js'

const props = defineProps({ token: { type: String, required: true } })
const view = ref(null)
const error = ref('')
const offline = ref(false)
const who = ref(null) // vybraný zamestnanec
const kind = ref('') // vybraná udalosť
const pin = ref('')
const pinError = ref('')
const busy = ref(false)
const done = ref(null) // potvrdenie posledného zápisu
const card = ref('') // kód priloženého čipu (zamestnanec sa ním už preukázal)
const cardError = ref('')
const wedge = createWedge()
const anyCard = computed(() => (view.value?.employees ?? []).some((e) => e.hasCard))
// QR kód cez kameru: iba pri HTTPS (inak prehliadač kameru nepovolí) a ak má niekto čip alebo QR kód
const canScan = cameraSupported(window)
const scanning = ref(false)
function onScan(code) {
  scanning.value = false
  onCard(code)
}

// hodiny podľa servera (tablet môže mať zlý čas)
const skew = ref(0)
const tick = ref(Date.now())
const nowDate = computed(() => new Date(tick.value + skew.value))
const two = (n) => String(n).padStart(2, '0')
const timeText = computed(() => `${two(nowDate.value.getHours())}:${two(nowDate.value.getMinutes())}`)
const dateText = computed(() => nowDate.value.toLocaleDateString('sk-SK', { weekday: 'long', day: 'numeric', month: 'long' }))

function apply(v) {
  view.value = v
  const [d, t] = v.now.split('T')
  const [y, mo, da] = d.split('-').map(Number)
  const [h, mi] = t.split(':').map(Number)
  const server = new Date(y, mo - 1, da, h, mi, new Date().getSeconds()).getTime()
  // server posiela minúty; odchýlku do 90 s nechaj na hodinách tabletu
  skew.value = Math.abs(server - Date.now()) > 90000 ? server - Date.now() : 0
}
async function load() {
  try {
    apply(await api.terminal(props.token))
    error.value = ''
    offline.value = false
  } catch (e) {
    if (e.status === 404) error.value = 'Odkaz na terminál neplatí. Nový odkaz vytvoríte vo Fiškuse v časti Dochádzka → Nastavenie.'
    else if (e.status === 429) error.value = e.message
    else offline.value = true
  }
}

let timers = []
let idle = null
function reset() {
  who.value = null
  kind.value = ''
  pin.value = ''
  pinError.value = ''
  done.value = null
  card.value = ''
  scanning.value = false
  clearTimeout(idle)
}
function touch(ms = 30000) {
  clearTimeout(idle)
  idle = setTimeout(reset, ms)
}
onMounted(() => {
  document.title = 'Dochádzka'
  load()
  timers = [setInterval(() => (tick.value = Date.now()), 1000), setInterval(() => !who.value && load(), 30000)]
})
onBeforeUnmount(() => {
  timers.forEach(clearInterval)
  clearTimeout(idle)
})

function pick(e) {
  if (!e.hasPin) return
  reset()
  who.value = e
  const next = nextKinds(e.state)
  kind.value = next.length === 1 ? next[0] : ''
  touch()
}
function choose(k) {
  kind.value = k
  pin.value = ''
  pinError.value = ''
  touch()
  if (card.value) submit()
}
// priložený čip: zistí zamestnanca; ak je možná iba jedna udalosť, hneď ju zapíše
let cardTimer = null
function showCardError(msg) {
  cardError.value = msg
  clearTimeout(cardTimer)
  cardTimer = setTimeout(() => (cardError.value = ''), 5000)
}
async function onCard(code) {
  if (busy.value) return
  reset()
  cardError.value = ''
  busy.value = true
  let e
  try {
    e = await api.terminalCard(props.token, code)
  } catch (err) {
    if (err.status === 404) error.value = 'Odkaz na terminál neplatí.'
    else if (err.status === 403) showCardError('Neznámy čip. Priradí ho ten, kto vedie dochádzku.')
    else showCardError(err.fields?.[0]?.message ?? err.message ?? 'Čip sa nepodarilo overiť')
    return
  } finally {
    busy.value = false
  }
  who.value = e
  card.value = code
  const next = nextKinds(e.state)
  touch()
  if (next.length === 1) choose(next[0])
}
function press(d) {
  if (busy.value) return
  pinError.value = ''
  if (d === 'back') pin.value = pin.value.slice(0, -1)
  else if (pin.value.length < 8) pin.value += d
  touch()
}
async function submit() {
  if ((!card.value && pin.value.length < 4) || busy.value) return
  busy.value = true
  try {
    const body = card.value ? { card: card.value, kind: kind.value } : { employeeId: who.value.id, pin: pin.value, kind: kind.value }
    const r = await api.terminalPunch(props.token, body)
    apply(r.view)
    who.value = null
    done.value = r
    touch(5000)
  } catch (e) {
    pin.value = ''
    if (e.status === 404) {
      reset()
      error.value = 'Odkaz na terminál neplatí.'
    } else if (card.value) {
      reset()
      showCardError(e.fields?.[0]?.message ?? e.message ?? 'Zápis sa nepodaril')
      load()
    } else {
      pinError.value = e.fields?.[0]?.message ?? e.message ?? 'Zápis sa nepodaril'
      if (e.status === 422) {
        kind.value = ''
        load()
      }
      touch()
    }
  } finally {
    busy.value = false
  }
}
function onKey(e) {
  // čítačka čipov napíše kód rýchlo a ukončí ho Enterom — má prednosť pred PIN-om
  const code = wedge.key(e.key, e.timeStamp)
  if (code) {
    e.preventDefault()
    onCard(code)
    return
  }
  if (!who.value || !kind.value || card.value) return
  if (/^\d$/.test(e.key)) press(e.key)
  else if (e.key === 'Backspace') press('back')
  else if (e.key === 'Enter') submit()
  else if (e.key === 'Escape') reset()
}
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))

const doneText = computed(() => {
  const r = done.value
  if (!r) return ''
  return { in: 'Dobrý deň!', out: 'Dovidenia!', break: 'Dobrú chuť!', back: 'Vitajte späť!' }[r.kind] ?? ''
})
</script>

<template>
  <main class="terminal">
    <header class="bar">
      <div>
        <div class="company">{{ view?.company ?? 'Dochádzka' }}</div>
        <div class="date">{{ dateText }}</div>
      </div>
      <div class="time" aria-live="off">{{ timeText }}</div>
    </header>

    <p v-if="error" class="fatal" role="alert">{{ error }}</p>
    <template v-else>
      <p v-if="offline" class="offline" role="status"><i class="pi pi-wifi" /> Bez spojenia s Fiškusom — skontrolujte, či je počítač zapnutý a tablet v sieti.</p>

      <p v-if="cardError" class="offline" role="alert"><i class="pi pi-id-card" /> {{ cardError }}</p>

      <!-- potvrdenie zápisu -->
      <section v-if="done" class="done" :data-kind="done.kind" role="status" @click="reset">
        <div class="done-kind">{{ kindLabel(done.kind) }} {{ timeOf(done.at) }}</div>
        <div class="done-name">{{ done.name }}</div>
        <div class="done-note">{{ doneText }}<template v-if="done.kind === 'out' && done.minutes"> Dnes odpracované {{ clock(done.minutes) }}.</template></div>
      </section>

      <!-- výber udalosti a PIN -->
      <section v-else-if="who" class="panel">
        <button type="button" class="back" @click="reset"><i class="pi pi-arrow-left" /> Späť</button>
        <h1>{{ who.name }}</h1>
        <p class="state"><span class="tag" :data-tone="stateInfo(who.state, who.since).tone"><span class="tag-text">{{ stateInfo(who.state, who.since).label }}</span></span></p>

        <div v-if="!kind" class="kinds">
          <button v-for="k in nextKinds(who.state)" :key="k" type="button" class="kind" :data-kind="k" @click="choose(k)">{{ kindLabel(k) }}</button>
        </div>
        <p v-else-if="card" class="pin-msg" role="status">Zapisujem…</p>
        <template v-else>
          <p class="chosen" :data-kind="kind">
            {{ kindLabel(kind) }}
            <button v-if="nextKinds(who.state).length > 1" type="button" class="change" @click="kind = ''">zmeniť</button>
          </p>
          <div class="dots" :class="{ bad: pinError }" aria-label="PIN">
            <span v-for="i in Math.max(4, pin.length)" :key="i" :class="{ on: i <= pin.length }" />
          </div>
          <p class="pin-msg" role="alert">{{ pinError || 'Zadajte svoj PIN' }}</p>
          <div class="pad">
            <button v-for="d in ['1', '2', '3', '4', '5', '6', '7', '8', '9']" :key="d" type="button" @click="press(d)">{{ d }}</button>
            <button type="button" class="aux" aria-label="Zmazať číslicu" @click="press('back')"><i class="pi pi-delete-left" /></button>
            <button type="button" @click="press('0')">0</button>
            <button type="button" class="ok" :disabled="pin.length < 4 || busy" @click="submit">OK</button>
          </div>
        </template>
      </section>

      <!-- zoznam zamestnancov -->
      <section v-else class="people">
        <p v-if="view && !view.employees.length" class="fatal">Vo Fiškuse zatiaľ nie je žiadny zamestnanec.</p>
        <QrCamera v-if="scanning" @code="onScan" @close="scanning = false" />
        <p v-if="anyCard && !scanning" class="scan-hint">
          <span><i class="pi pi-id-card" /> Priložte čip k čítačke{{ canScan ? ', ukážte QR kód kamere' : '' }} alebo ťuknite na svoje meno.</span>
          <button v-if="canScan" type="button" class="scan-btn" @click="scanning = true"><i class="pi pi-qrcode" /> Načítať QR kód</button>
        </p>
        <button v-for="e in view?.employees ?? []" :key="e.id" type="button" class="person" :data-state="e.state" :disabled="!e.hasPin" @click="pick(e)">
          <span class="name">{{ e.name }}</span>
          <span v-if="e.hasPin || e.hasCard" class="tag" :data-tone="stateInfo(e.state, e.since).tone"><span class="tag-text">{{ stateInfo(e.state, e.since).label }}</span></span>
          <span v-if="!e.hasPin" class="nopin">{{ e.hasCard ? 'iba čipom' : 'bez PIN-u — nastaví ho účtovník' }}</span>
        </button>
      </section>
    </template>
  </main>
</template>

<style scoped>
.scan-hint {
  grid-column: 1 / -1;
  margin: 0 0 4px;
  color: var(--ink-soft);
  font-size: var(--fs-md);
}
.scan-hint {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 16px;
}
.scan-btn {
  min-height: 48px;
  padding: 0 18px;
  font: inherit;
  font-size: var(--fs-md);
  font-weight: 600;
  border: 1px solid var(--ink, #1f3a5c);
  border-radius: 4px;
  background: var(--ink, #1f3a5c);
  color: #fff;
  cursor: pointer;
}
.scan-hint .pi {
  margin-right: 6px;
}
.terminal {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  background: var(--paper);
  color: var(--ink);
  user-select: none;
  -webkit-tap-highlight-color: transparent;
}
.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 24px;
  background: #1f3a5c;
  color: #fff;
}
.company {
  font-size: 1.25rem;
  font-weight: 600;
}
.date {
  opacity: 0.8;
}
.date::first-letter {
  text-transform: uppercase;
}
.time {
  font-size: 3rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1;
}
.fatal,
.offline {
  margin: 24px;
  padding: 16px;
  background: var(--tone-overdue-bg);
  color: var(--tone-overdue);
  font-size: 1.1rem;
  text-align: center;
}
.offline {
  margin: 12px 24px 0;
  padding: 10px;
  font-size: 1rem;
}
.people {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr));
  grid-auto-rows: min-content;
  gap: 12px;
  padding: 24px;
}
.people .fatal {
  grid-column: 1 / -1;
  margin: 0;
}
.person {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  min-height: 5.5rem;
  padding: 14px 16px;
  background: var(--sheet);
  border: 1px solid var(--rule);
  border-left: 6px solid var(--tone-cancelled);
  font: inherit;
  text-align: left;
  color: inherit;
  cursor: pointer;
}
.person[data-state='in'] {
  border-left-color: var(--tone-paid);
}
.person[data-state='break'] {
  border-left-color: var(--tone-draft);
}
.person:active {
  background: var(--tone-issued-bg);
}
.person:disabled {
  opacity: 0.55;
  cursor: default;
}
.person .name {
  font-size: 1.35rem;
  font-weight: 600;
}
.nopin {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.panel {
  flex: 1;
  width: 100%;
  max-width: 26rem;
  margin: 0 auto;
  padding: 16px 20px 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.back {
  align-self: flex-start;
  padding: 10px 14px 10px 0;
  border: 0;
  background: none;
  font: inherit;
  font-size: 1.05rem;
  color: #2f5d8c;
  cursor: pointer;
}
.panel h1 {
  margin: 0;
  font-size: 1.9rem;
  text-align: center;
}
.state {
  margin: 0 0 6px;
}
.kinds {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 8px;
}
.kind {
  min-height: 5rem;
  border: 0;
  font: inherit;
  font-size: 1.6rem;
  font-weight: 600;
  color: #fff;
  background: #1f3a5c;
  cursor: pointer;
}
.kind[data-kind='in'] {
  background: var(--tone-paid);
}
.kind[data-kind='break'],
.kind[data-kind='back'] {
  background: var(--tone-draft);
}
.kind:active {
  filter: brightness(0.9);
}
.chosen {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 600;
  color: #1f3a5c;
}
.chosen[data-kind='in'] {
  color: var(--tone-paid);
}
.chosen[data-kind='break'],
.chosen[data-kind='back'] {
  color: var(--tone-draft);
}
.change {
  margin-left: 8px;
  padding: 6px;
  border: 0;
  background: none;
  font: inherit;
  font-size: 0.95rem;
  font-weight: 400;
  color: #2f5d8c;
  text-decoration: underline;
  cursor: pointer;
}
.dots {
  display: flex;
  gap: 12px;
  margin-top: 6px;
}
.dots span {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  border: 2px solid var(--ink-soft);
}
.dots span.on {
  background: var(--ink);
  border-color: var(--ink);
}
.dots.bad span {
  border-color: var(--tone-overdue);
}
.pin-msg {
  margin: 0;
  min-height: 1.4em;
  color: var(--ink-soft);
  text-align: center;
}
.dots.bad + .pin-msg {
  color: var(--tone-overdue);
  font-weight: 600;
}
.pad {
  width: 100%;
  max-width: 20rem;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}
.pad button {
  min-height: 4.2rem;
  border: 1px solid var(--rule);
  background: var(--sheet);
  font: inherit;
  font-size: 1.7rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  color: var(--ink);
  cursor: pointer;
}
.pad button:active {
  background: var(--tone-issued-bg);
}
.pad .aux {
  color: var(--ink-soft);
}
.pad .ok {
  background: #1f3a5c;
  border-color: #1f3a5c;
  color: #fff;
}
.pad .ok:disabled {
  opacity: 0.4;
  cursor: default;
}
.done {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  padding: 24px;
  text-align: center;
  color: #fff;
  background: #1f3a5c;
  cursor: pointer;
}
.done[data-kind='in'] {
  background: var(--tone-paid);
}
.done[data-kind='break'],
.done[data-kind='back'] {
  background: var(--tone-draft);
}
.done-kind {
  font-size: 2.6rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.done-name {
  font-size: 1.6rem;
}
.done-note {
  font-size: 1.15rem;
  opacity: 0.9;
}
.tag {
  font-size: 1rem;
}
@media (max-width: 600px) {
  .bar {
    padding: 10px 14px;
  }
  .time {
    font-size: 2.2rem;
  }
  .company {
    font-size: 1.05rem;
  }
  .people {
    padding: 12px;
    grid-template-columns: 1fr;
  }
  .pad button {
    min-height: 3.6rem;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .dots.bad {
    animation: shake 0.3s;
  }
}
@keyframes shake {
  25% {
    transform: translateX(-6px);
  }
  75% {
    transform: translateX(6px);
  }
}
</style>
