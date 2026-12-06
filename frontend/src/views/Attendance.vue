<script setup>
// Dochádzka: mesačný prehľad zamestnancov, výkaz po dňoch s ručnými opravami,
// nastavenie terminálu pre tablet a PIN-ov. Odpracovaný čas počíta server.
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import IconField from 'primevue/iconfield'
import InputIcon from 'primevue/inputicon'
import InputText from 'primevue/inputtext'
import Select from 'primevue/select'
import ToggleSwitch from 'primevue/toggleswitch'
import Checkbox from 'primevue/checkbox'
import FormField from '../components/FormField.vue'
import ExportButton from '../components/ExportButton.vue'
import { api, ApiError } from '../lib/api.js'
import { can, session } from '../lib/session.js'
import { attendanceColumns, attendanceDayColumns } from '../lib/columns.js'
import { employeeName, periodLabel, shiftMonth } from '../lib/payroll.js'
import { saveBlob } from '../lib/export.js'
import { qrFileName, qrSvg } from '../lib/qrcam.js'
import { toleranceInput, planNotes, planSummary, bulkPlan, plannedShift, shiftLabel, shiftOf, shiftOptions, shiftsFromForm, shiftsToForm, absenceFromForm, absenceOptions, absenceText, absenceToForm, limitNotes, balance, clock, newAbsence, rowAbsences, eventFromForm, eventToForm, filterAttendance, kindLabel, kindOptions, extrasText, monthSheet, newEvent, ownWorkForm, printRows, rowExtras, shortDate, stateInfo, timeOf, weekday, workTimeInput, workTimeLabel, workTimeOf } from '../lib/attendance.js'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const canWrite = computed(() => can('ledger.write'))
const now = new Date()
const year = computed(() => Number(route.query.rok) || now.getFullYear())
const month = computed(() => Number(route.query.mesiac) || now.getMonth() + 1)
const view = ref(null)
const loading = ref(false)
const search = ref('')

async function load() {
  loading.value = true
  try {
    view.value = await api.attendance(session.companyId, year.value, month.value)
  } catch (e) {
    view.value = null
    toast.add({ severity: 'error', summary: 'Dochádzka sa nenačítala', detail: e.fields?.[0]?.message ?? e.message, life: 6000 })
  } finally {
    loading.value = false
  }
}
watch([year, month], load, { immediate: true })
function go(d) {
  const p = shiftMonth(year.value, month.value, d)
  router.replace({ query: { rok: p.year, mesiac: p.month } })
}
const rows = computed(() => filterAttendance(view.value?.rows, search.value))
const hasDays = computed(() => printRows(view.value?.rows).length > 0)
function printSheets(id) {
  router.push({ path: '/dochadzka/vykaz', query: { rok: year.value, mesiac: month.value, ...(id ? { id } : {}) } })
}
const settings = computed(() => view.value?.settings ?? { terminal: false, path: '', autoBreak: false, workFrom: '', workTo: '', breakAt: '', tolerance: 0, work: {}, shifts: [], hasPin: {}, hasCard: {} })

// ---- výkaz zamestnanca ----
const currentId = ref(null)
const current = computed(() => view.value?.rows.find((r) => r.employee.id === currentId.value) ?? null)
const sheet = computed(() =>
  current.value ? monthSheet(current.value, year.value, month.value).map((d) => ({ ...d, shift: plannedShift(settings.value, current.value, d.date) })) : [],
)
// rozpis zmien: zmena na deň alebo naraz na pracovné dni mesiaca
const planBusy = ref(false)
const bulkShift = ref(0)
async function savePlan(days, done) {
  if (!Object.keys(days).length) return
  planBusy.value = true
  try {
    view.value = await api.saveAttendancePlan(session.companyId, year.value, month.value, currentId.value, days)
    if (done) toast.add({ severity: 'success', summary: done, life: 2500 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Rozpis sa neuložil', detail: e.fields?.[0]?.message ?? e.message, life: 6000 })
  } finally {
    planBusy.value = false
  }
}
const planDay = (date, id) => savePlan({ [date]: id })
function planMonth() {
  const s = shiftOf(settings.value, bulkShift.value)
  if (s) savePlan(bulkPlan(sheet.value, current.value, s.id), `${s.name} na pracovné dni`)
}
const clearPlan = () => savePlan(bulkPlan(sheet.value, current.value, 0), 'Rozpis zrušený')
const hasPlan = computed(() => Object.keys(current.value?.plan ?? {}).length > 0)
const form = ref(null)
const errors = ref({})
const busy = ref(false)
// neprítomnosť (lekár, služobná cesta…): samostatný formulár vedľa udalostí
const absForm = ref(null)
const absErrors = ref({})
function open(r) {
  currentId.value = r.employee.id
  form.value = null
  absForm.value = null
}
function addAbsence(date) {
  form.value = null
  absForm.value = newAbsence(currentId.value, date ?? sheet.value.find((d) => !d.weekend)?.date ?? sheet.value[0]?.date)
  absErrors.value = {}
}
function editAbsence(ab) {
  if (!canWrite.value) return
  form.value = null
  absForm.value = absenceToForm(ab)
  absErrors.value = {}
}
async function runAbsence(fn, done) {
  busy.value = true
  try {
    view.value = await fn()
    absForm.value = null
    toast.add({ severity: 'success', summary: done, life: 2000 })
  } catch (e) {
    absErrors.value = e instanceof ApiError ? e.fieldMap() : {}
    if (!Object.keys(absErrors.value).length) toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  } finally {
    busy.value = false
  }
}
function saveAbsence() {
  const body = absenceFromForm(absForm.value)
  if (!body) {
    absErrors.value = { minutes: 'Zadajte dĺžku, napr. 2:30, alebo označte celý deň' }
    return
  }
  runAbsence(() => api.saveAttendanceAbsence(session.companyId, year.value, month.value, absForm.value.id, body), 'Uložené')
}
const removeAbsence = () => runAbsence(() => api.deleteAttendanceAbsence(session.companyId, year.value, month.value, absForm.value.id), 'Zmazané')
function add(date, day) {
  absForm.value = null
  const kind = day?.open || (day?.events.length && day.events[day.events.length - 1].kind !== 'out') ? 'out' : 'in'
  form.value = newEvent(currentId.value, date, kind)
  errors.value = {}
}
function edit(e) {
  if (!canWrite.value) return
  absForm.value = null
  form.value = eventToForm(e)
  errors.value = {}
}
async function run(fn, done) {
  busy.value = true
  try {
    view.value = await fn()
    form.value = null
    toast.add({ severity: 'success', summary: done, life: 2000 })
  } catch (e) {
    errors.value = e instanceof ApiError ? e.fieldMap() : {}
    if (!Object.keys(errors.value).length) toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  } finally {
    busy.value = false
  }
}
const save = () => run(() => api.saveAttendanceEvent(session.companyId, year.value, month.value, form.value.id, eventFromForm(form.value)), 'Uložené')
const remove = () => run(() => api.deleteAttendanceEvent(session.companyId, year.value, month.value, form.value.id), 'Zmazané')
const dateOptions = computed(() => sheet.value.map((d) => ({ value: d.date, label: `${shortDate(d.date)} ${weekday(d.date)}` })))

// ---- terminál a PIN-y ----
const setup = ref(false)
const pins = ref({})
const pinErrors = ref({})
// na desktope tablet otvára adresu počítača v sieti (Mobil v sieti), nie localhost
const lan = ref(null)
// pracovná doba: od – do a čas prestávky
const work = ref({ workFrom: '', workTo: '', breakAt: '' })
const workErrors = ref({})
const workBusy = ref(false)
async function saveWork() {
  workBusy.value = true
  try {
    const s = await api.saveAttendanceSettings(session.companyId, { terminal: settings.value.terminal, autoBreak: settings.value.autoBreak, ...workTimeInput(work.value) })
    view.value = { ...view.value, settings: s }
    work.value = { workFrom: s.workFrom, workTo: s.workTo, breakAt: s.breakAt }
    workErrors.value = {}
    toast.add({ severity: 'success', summary: s.workFrom ? `Pracovná doba ${workTimeLabel(s)}` : 'Pracovná doba zrušená', life: 2500 })
    load()
  } catch (e) {
    workErrors.value = e instanceof ApiError ? e.fieldMap() : {}
    if (!Object.keys(workErrors.value).length) toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  } finally {
    workBusy.value = false
  }
}
// zmeny firmy (ranná, poobedná, nočná) na rozpis po dňoch
const shiftRows = ref([])
const shiftErrors = ref({})
const shiftBusy = ref(false)
const addShift = () => shiftRows.value.push({ id: 0, name: '', workFrom: '', workTo: '', breakAt: '' })
async function saveShifts() {
  shiftBusy.value = true
  try {
    const s = await api.saveAttendanceShifts(session.companyId, shiftsFromForm(shiftRows.value))
    view.value = { ...view.value, settings: s }
    shiftRows.value = shiftsToForm(s)
    shiftErrors.value = {}
    toast.add({ severity: 'success', summary: 'Zmeny uložené', life: 2500 })
    load()
  } catch (e) {
    shiftErrors.value = e instanceof ApiError ? e.fieldMap() : {}
    if (!Object.keys(shiftErrors.value).length) toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  } finally {
    shiftBusy.value = false
  }
}
// tolerancia meškania a skoršieho odchodu oproti rozpisu
const tolerance = ref('')
const toleranceError = ref('')
async function saveTolerance() {
  try {
    const s = await api.saveAttendanceSettings(session.companyId, { terminal: settings.value.terminal, autoBreak: settings.value.autoBreak, tolerance: toleranceInput(tolerance.value) })
    view.value = { ...view.value, settings: s }
    tolerance.value = s.tolerance ? String(s.tolerance) : ''
    toleranceError.value = ''
    toast.add({ severity: 'success', summary: s.tolerance ? `Tolerancia ${s.tolerance} min` : 'Bez tolerancie', life: 2500 })
    load()
  } catch (e) {
    toleranceError.value = e.fields?.[0]?.message ?? e.message
  }
}
const shiftError = (i) => ['name', 'workFrom', 'workTo', 'breakAt'].map((f) => shiftErrors.value[`shifts.${i}.${f}`]).find(Boolean) ?? ''
// vlastná pracovná doba zamestnanca (prázdna = podľa firmy)
const ownWork = ref({})
const ownErrors = ref({})
function resetOwn() {
  ownWork.value = Object.fromEntries((view.value?.rows ?? []).map((r) => [r.employee.id, ownWorkForm(settings.value, r.employee.id)]))
  ownErrors.value = {}
}
async function saveOwn(emp, clear = false) {
  try {
    const s = await api.setAttendanceWorkTime(session.companyId, emp.id, clear ? { workFrom: '', workTo: '', breakAt: '' } : workTimeInput(ownWork.value[emp.id]))
    view.value = { ...view.value, settings: s }
    ownWork.value[emp.id] = ownWorkForm(s, emp.id)
    ownErrors.value[emp.id] = ''
    toast.add({ severity: 'success', summary: s.work[emp.id] ? 'Pracovná doba zamestnanca uložená' : 'Platí pracovná doba firmy', detail: employeeName(emp), life: 2500 })
    load()
  } catch (e) {
    ownErrors.value[emp.id] = e.fields?.[0]?.message ?? e.message
  }
}
watch(setup, async (on) => {
  if (on) {
    resetOwn()
    shiftRows.value = shiftsToForm(settings.value)
    shiftErrors.value = {}
    tolerance.value = settings.value.tolerance ? String(settings.value.tolerance) : ''
    toleranceError.value = ''
    work.value = { workFrom: settings.value.workFrom, workTo: settings.value.workTo, breakAt: settings.value.breakAt }
    workErrors.value = {}
  }
  if (!on || session.caps.mode !== 'desktop') return
  try {
    lan.value = await api.mobile()
  } catch {
    lan.value = null
  }
})
const lanBase = computed(() => (lan.value?.enabled && lan.value.urls?.length ? lan.value.urls[0].replace(/\/+$/, '') : ''))
const terminalURL = computed(() => (settings.value.path ? (lanBase.value || location.origin) + settings.value.path : ''))
async function saveSettings(patch) {
  try {
    const s = await api.saveAttendanceSettings(session.companyId, { terminal: settings.value.terminal, autoBreak: settings.value.autoBreak, ...patch })
    view.value = { ...view.value, settings: s }
    if ('autoBreak' in patch) load()
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  }
}
async function setPin(emp, pin) {
  try {
    const s = await api.setAttendancePIN(session.companyId, emp.id, pin)
    view.value = { ...view.value, settings: s }
    pins.value[emp.id] = ''
    pinErrors.value[emp.id] = ''
    toast.add({ severity: 'success', summary: pin ? 'PIN nastavený' : 'PIN zrušený', detail: employeeName(emp), life: 2500 })
  } catch (e) {
    pinErrors.value[emp.id] = e.fields?.[0]?.message ?? e.message
  }
}
// čip alebo karta zamestnanca: kód napíše čítačka (alebo ručne), prázdny ho zruší
const cards = ref({})
const cardErrors = ref({})
async function setCard(emp, code) {
  try {
    const s = await api.setAttendanceCard(session.companyId, emp.id, code)
    view.value = { ...view.value, settings: s }
    cards.value[emp.id] = ''
    cardErrors.value[emp.id] = ''
    toast.add({ severity: 'success', summary: code ? 'Čip priradený' : 'Čip zrušený', detail: employeeName(emp), life: 2500 })
  } catch (e) {
    cardErrors.value[emp.id] = e.fields?.[0]?.message ?? e.message
  }
}
// QR kód zamestnanca: server vygeneruje kód a vráti ho iba raz — tu sa ukáže a dá stiahnuť
const qr = ref(null) // { name, svg, file }
const qrBusy = ref(0)
async function newQR(emp) {
  qrBusy.value = emp.id
  try {
    const res = await api.newAttendanceQR(session.companyId, emp.id)
    view.value = { ...view.value, settings: res.settings }
    cardErrors.value[emp.id] = ''
    qr.value = { name: employeeName(emp), svg: await qrSvg(res.code), file: qrFileName(employeeName(emp)) }
  } catch (e) {
    cardErrors.value[emp.id] = e.fields?.[0]?.message ?? e.message
  } finally {
    qrBusy.value = 0
  }
}
function downloadQR() {
  saveBlob(new Blob([qr.value.svg], { type: 'image/svg+xml' }), qr.value.file)
}
async function copyURL() {
  try {
    await navigator.clipboard.writeText(terminalURL.value)
    toast.add({ severity: 'success', summary: 'Odkaz skopírovaný', life: 2000 })
  } catch {
    toast.add({ severity: 'info', summary: 'Odkaz označte a skopírujte ručne', life: 4000 })
  }
}
</script>

<template>
  <section class="page">
    <header class="head">
      <h1>Dochádzka</h1>
      <div class="period">
        <Button icon="pi pi-chevron-left" text size="small" aria-label="Predchádzajúci mesiac" @click="go(-1)" />
        <strong>{{ periodLabel(year, month) }}</strong>
        <Button icon="pi pi-chevron-right" text size="small" aria-label="Nasledujúci mesiac" @click="go(1)" />
      </div>
      <div class="spacer" />
      <IconField class="search">
        <InputIcon class="pi pi-search" />
        <InputText v-model="search" placeholder="Hľadať zamestnanca" size="small" aria-label="Hľadať" />
      </IconField>
      <ExportButton :name="`Dochádzka ${periodLabel(year, month)}`" :columns="attendanceColumns" :rows="rows" />
      <Button label="Tlač výkazov" icon="pi pi-print" severity="secondary" size="small" outlined :disabled="!hasDays" @click="printSheets()" />
      <Button v-if="canWrite" label="Nastavenie" icon="pi pi-cog" severity="secondary" size="small" outlined @click="setup = true" />
    </header>

    <p v-if="view && !settings.terminal" class="info">
      Zamestnanci si príchod, prestávku a odchod zapisujú na tablete pri vchode menom a PIN-om. Terminál zapnete tlačidlom „Nastavenie“;
      udalosti viete zapísať a opraviť aj ručne vo výkaze zamestnanca.
    </p>

    <p v-if="loading && !view" class="muted">Načítavam…</p>
    <p v-else-if="view && !view.rows.length" class="muted">V mesiaci {{ periodLabel(year, month) }} nie je žiadny zamestnanec. Pridajte ho v časti Zamestnanci.</p>
    <div v-else-if="view" class="wrap">
      <table class="list">
        <thead>
          <tr>
            <th>Zamestnanec</th>
            <th class="hide-m">Stav</th>
            <th class="num hide-m">Dni</th>
            <th class="num">Odpracované</th>
            <th class="num hide-m">Neprítomnosť</th>
            <th class="num hide-m">Fond</th>
            <th class="num hide-m">Rozdiel</th>
            <th class="hide-m">Z toho</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.employee.id" tabindex="0" @click="open(r)" @keydown.enter="open(r)">
            <td>
              <div class="who">
                {{ employeeName(r.employee) }}
                <span v-if="r.problems" class="warn" :title="`${r.problems} na kontrolu`"><i class="pi pi-exclamation-triangle" /> {{ r.problems }}</span>
              </div>
              <div class="sub show-m"><span class="tag" :data-tone="stateInfo(r.state, r.since).tone"><span class="tag-text">{{ stateInfo(r.state, r.since).label }}</span></span></div>
            </td>
            <td class="hide-m"><span class="tag" :data-tone="stateInfo(r.state, r.since).tone"><span class="tag-text">{{ stateInfo(r.state, r.since).label }}</span></span></td>
            <td class="num hide-m">{{ r.workedDays }}</td>
            <td class="num strong">{{ clock(r.minutes) }}</td>
            <td class="num hide-m" :title="rowAbsences(r).map((x) => `${x.label} ${clock(x.minutes)}`).join(', ')">
              {{ r.absenceMinutes + r.unexcusedMinutes ? clock(r.absenceMinutes + r.unexcusedMinutes) : '' }}
            </td>
            <td class="num hide-m">{{ r.fundMinutes ? clock(r.fundMinutes) : '' }}</td>
            <td class="num hide-m" :class="{ minus: balance(r) < 0 }">{{ balance(r) === null ? '' : clock(balance(r)) }}</td>
            <td class="hide-m extras">
              {{ extrasText(r) }}
              <div v-if="planSummary(r)" class="warn">{{ planSummary(r) }}</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- mesačný výkaz zamestnanca -->
    <Dialog :visible="!!current" :header="current ? `${employeeName(current.employee)} — ${periodLabel(year, month)}` : ''" modal :style="{ width: '46rem' }"
      :breakpoints="{ '760px': '98vw' }" @update:visible="(v) => !v && (currentId = null)">
      <div v-if="current" class="detail">
        <div class="totals">
          <span>Odpracované <strong>{{ clock(current.minutes) }}</strong></span>
          <span>Dni <strong>{{ current.workedDays }}</strong></span>
          <span v-if="current.fundMinutes">Fond <strong>{{ clock(current.fundMinutes) }}</strong></span>
          <span v-if="current.fundMinutes" :class="{ minus: balance(current) < 0 }">Rozdiel <strong>{{ clock(balance(current)) }}</strong></span>
          <span v-for="x in rowExtras(current)" :key="x.label">{{ x.label }} <strong>{{ clock(x.minutes) }}</strong></span>
          <span v-for="x in rowAbsences(current)" :key="x.kind" :class="{ minus: x.kind === 'unexcused' }">{{ x.label }} <strong>{{ clock(x.minutes) }}</strong></span>
          <span v-for="l in limitNotes(current)" :key="`limit-${l.kind}`" :class="{ minus: l.over }"
            title="Pracovné voľno s náhradou mzdy patrí zo zákona 7 dní v kalendárnom roku, osobitne na lekára a na sprevádzanie (§ 141 Zákonníka práce); vyšší limit nastavíte v Mzdy → Sadzby a pravidlá…">{{ l.text }}</span>
          <span v-if="planSummary(current)" class="minus">Oproti rozpisu: <strong>{{ planSummary(current) }}</strong></span>
          <div class="spacer" />
          <Button v-if="canWrite" label="Neprítomnosť" icon="pi pi-calendar-minus" severity="secondary" size="small" outlined @click="addAbsence()" />
          <Button label="Tlač" icon="pi pi-print" severity="secondary" size="small" outlined @click="printSheets(current.employee.id)" />
          <ExportButton :name="`Dochádzka ${employeeName(current.employee)} ${periodLabel(year, month)}`" :columns="attendanceDayColumns" :rows="sheet" />
        </div>

        <form v-if="form" class="event" @submit.prevent="save">
          <strong>{{ form.id ? 'Úprava udalosti' : 'Nová udalosť' }}</strong>
          <div class="event-grid">
            <FormField label="Deň" :error="errors.at"><Select v-model="form.date" :options="dateOptions" option-label="label" option-value="value" size="small" fluid /></FormField>
            <FormField label="Čas" hint="napr. 7:58"><InputText v-model="form.time" size="small" inputmode="numeric" placeholder="hh:mm" fluid autofocus /></FormField>
            <FormField label="Udalosť" :error="errors.kind"><Select v-model="form.kind" :options="kindOptions" option-label="label" option-value="value" size="small" fluid /></FormField>
            <FormField label="Poznámka" :error="errors.note"><InputText v-model="form.note" size="small" fluid /></FormField>
          </div>
          <div class="actions">
            <Button v-if="form.id" type="button" label="Zmazať" icon="pi pi-trash" severity="danger" text size="small" :disabled="busy" @click="remove" />
            <div class="spacer" />
            <Button type="button" label="Zrušiť" severity="secondary" text size="small" @click="form = null" />
            <Button type="submit" label="Uložiť" icon="pi pi-check" size="small" :loading="busy" />
          </div>
        </form>

        <form v-if="absForm" class="event" @submit.prevent="saveAbsence">
          <strong>{{ absForm.id ? 'Úprava neprítomnosti' : 'Nová neprítomnosť' }}</strong>
          <div class="event-grid">
            <FormField label="Deň" :error="absErrors.date"><Select v-model="absForm.date" :options="dateOptions" option-label="label" option-value="value" size="small" fluid /></FormField>
            <FormField label="Dôvod" :error="absErrors.kind"><Select v-model="absForm.kind" :options="absenceOptions" option-label="label" option-value="value" size="small" fluid /></FormField>
            <FormField label="Dĺžka" :error="absErrors.minutes" :hint="absForm.whole ? 'denný pracovný čas' : 'napr. 2:30 alebo 2,5'">
              <InputText v-model="absForm.length" size="small" inputmode="decimal" placeholder="h:mm" :disabled="absForm.whole" fluid />
            </FormField>
            <FormField label="Poznámka" :error="absErrors.note"><InputText v-model="absForm.note" size="small" fluid /></FormField>
          </div>
          <label class="switch"><Checkbox v-model="absForm.whole" binary /> Celý deň</label>
          <div class="actions">
            <Button v-if="absForm.id" type="button" label="Zmazať" icon="pi pi-trash" severity="danger" text size="small" :disabled="busy" @click="removeAbsence" />
            <div class="spacer" />
            <Button type="button" label="Zrušiť" severity="secondary" text size="small" @click="absForm = null" />
            <Button type="submit" label="Uložiť" icon="pi pi-check" size="small" :loading="busy" />
          </div>
        </form>

        <div v-if="canWrite && settings.shifts.length" class="plan">
          <span>Rozpis zmien</span>
          <Select v-model="bulkShift" :options="settings.shifts" option-label="name" option-value="id" placeholder="zmena" size="small" aria-label="Zmena na rozpis" />
          <Button label="Na pracovné dni" size="small" severity="secondary" outlined :disabled="!bulkShift" :loading="planBusy" @click="planMonth" />
          <Button v-if="hasPlan" label="Zrušiť rozpis" size="small" severity="secondary" text :disabled="planBusy" @click="clearPlan" />
        </div>

        <table class="sheet">
          <thead>
            <tr>
              <th>Deň</th>
              <th>Udalosti</th>
              <th class="num hide-m">Prestávky</th>
              <th class="num">Odpracované</th>
              <th v-if="canWrite" class="act" />
            </tr>
          </thead>
          <tbody>
            <tr v-for="d in sheet" :key="d.date" :class="{ weekend: d.weekend, empty: !d.day }">
              <td class="date">
                {{ shortDate(d.date) }} <span class="sub">{{ weekday(d.date) }}</span>
                <select v-if="canWrite && settings.shifts.length" class="shift" :value="current.plan?.[d.date] ?? 0" :disabled="planBusy"
                  :aria-label="`Zmena ${shortDate(d.date)}`" :title="shiftLabel(shiftOf(settings, current.plan?.[d.date]))" @change="(e) => planDay(d.date, Number(e.target.value))">
                  <option v-for="o in shiftOptions(settings)" :key="o.value" :value="o.value">{{ o.label }}</option>
                </select>
                <span v-else-if="d.shift" class="sub shift-name">{{ d.shift }}</span>
              </td>
              <td>
                <template v-if="d.day">
                  <button v-for="e in d.day.events" :key="e.id" type="button" class="chip" :data-kind="e.kind" :class="{ manual: e.manual }"
                    :title="`${kindLabel(e.kind)}${e.manual ? ' — zapísané ručne' : ''}${e.note ? ' — ' + e.note : ''}`" :disabled="!canWrite" @click="edit(e)">
                    <span>{{ kindLabel(e.kind) }}</span> {{ e.at.slice(0, 10) === d.date ? timeOf(e.at) : `${shortDate(e.at)} ${timeOf(e.at)}` }}<i v-if="e.manual" class="pi pi-pencil" />
                  </button>
                  <button v-for="ab in d.day.absences ?? []" :key="`a${ab.id}`" type="button" class="chip absence" :data-kind="ab.kind"
                    :title="`${absenceText(ab)}${ab.note ? ' — ' + ab.note : ''}`" :disabled="!canWrite" @click="editAbsence(ab)">
                    {{ absenceText(ab) }}
                  </button>
                  <span v-if="d.day.open" class="tag" data-tone="paid"><span class="tag-text">zmena trvá</span></span>
                  <div v-if="extrasText(d.day)" class="sub extras">z toho {{ extrasText(d.day) }}</div>
                  <div v-for="n in planNotes(d.day)" :key="n" class="warn">{{ n }}</div>
                  <div v-for="p in d.day.problems" :key="p" class="warn"><i class="pi pi-exclamation-triangle" /> {{ p }}</div>
                </template>
              </td>
              <td class="num hide-m">
                <template v-if="d.day && d.day.breaks + d.day.autoBreak">{{ clock(d.day.breaks + d.day.autoBreak) }}<span v-if="d.day.autoBreak" class="sub" title="z toho odpočítané automaticky"> A</span></template>
              </td>
              <td class="num strong">{{ d.day?.minutes ? clock(d.day.minutes) : '' }}</td>
              <td v-if="canWrite" class="act"><Button icon="pi pi-plus" text rounded size="small" severity="secondary" :aria-label="`Pridať udalosť ${shortDate(d.date)}`" @click="add(d.date, d.day)" /></td>
            </tr>
          </tbody>
        </table>
        <p class="hint">Zmena patrí dňu, v ktorom sa začala; práca v noci (22:00 – 6:00), v sobotu, v nedeľu a vo sviatok sa ráta podľa skutočného času. <template v-if="workTimeLabel(workTimeOf(settings, current.employee.id))">Pracovná doba {{ workTimeLabel(workTimeOf(settings, current.employee.id)) }}. </template><template v-if="settings.autoBreak">A = prestávka 30 minút odpočítaná pri zmene nad 6 hodín.</template></p>
      </div>
    </Dialog>

    <!-- terminál a PIN-y -->
    <Dialog v-model:visible="setup" header="Nastavenie dochádzky" modal :style="{ width: '38rem' }" :breakpoints="{ '760px': '98vw' }">
      <div class="setup">
        <label class="switch"><ToggleSwitch :model-value="settings.terminal" @update:model-value="(v) => saveSettings({ terminal: v })" /> Terminál pre tablet</label>
        <template v-if="settings.terminal">
          <div class="url">
            <InputText :model-value="terminalURL" readonly size="small" fluid aria-label="Odkaz na terminál" @focus="(e) => e.target.select()" />
            <Button icon="pi pi-copy" severity="secondary" size="small" outlined aria-label="Kopírovať odkaz" @click="copyURL" />
            <Button as="a" :href="settings.path" target="_blank" rel="noopener" icon="pi pi-external-link" severity="secondary" size="small" outlined aria-label="Otvoriť terminál" />
          </div>
          <p class="hint">
            Odkaz otvorte v prehliadači tabletu a pridajte si ho na plochu. Kto má odkaz, vidí mená zamestnancov a ich stav — nič iné z Fiškusu.
            <template v-if="session.caps.mode === 'desktop' && lanBase">Tablet musí byť v tej istej sieti ako tento počítač a Fiškus musí byť spustený; tablet netreba párovať.</template>
            <strong v-else-if="session.caps.mode === 'desktop'">Aby sa tablet k počítaču pripojil, zapnite Nastavenia → Mobil v sieti; odkaz sa potom zmení na adresu počítača v sieti.</strong>
          </p>
          <Button label="Vytvoriť nový odkaz" icon="pi pi-refresh" severity="secondary" text size="small" title="Starý odkaz prestane platiť" @click="saveSettings({ terminal: true, newLink: true })" />
        </template>
        <label class="switch"><ToggleSwitch :model-value="settings.autoBreak" @update:model-value="(v) => saveSettings({ autoBreak: v })" /> Pri zmene nad 6 hodín odpočítať 30 minút prestávky, ak nie je zapísaná</label>

        <h3>Pracovná doba</h3>
        <p class="hint">
          Práca mimo pracovnej doby sa vo výkaze počíta zvlášť — podklad na nadčasy. Automaticky odpočítaná prestávka sa ráta od času prestávky.
          Prázdne polia pracovnú dobu zrušia.
        </p>
        <form class="work" @submit.prevent="saveWork">
          <FormField label="Od" :error="workErrors.workFrom"><InputText v-model="work.workFrom" size="small" inputmode="numeric" placeholder="07:00" fluid /></FormField>
          <FormField label="Do" :error="workErrors.workTo"><InputText v-model="work.workTo" size="small" inputmode="numeric" placeholder="15:30" fluid /></FormField>
          <FormField label="Prestávka o" :error="workErrors.breakAt"><InputText v-model="work.breakAt" size="small" inputmode="numeric" placeholder="11:30" fluid /></FormField>
          <Button type="submit" label="Uložiť" icon="pi pi-check" size="small" severity="secondary" outlined :loading="workBusy" />
        </form>

        <h3>Zmeny</h3>
        <p class="hint">
          Ak sa u vás striedajú zmeny, pomenujte ich (ranná, poobedná, nočná). Vo výkaze zamestnanca potom každému dňu priradíte zmenu — má prednosť pred pracovnou dobou.
          Zmazaná zmena z rozpisu vypadne.
        </p>
        <div v-for="(s, i) in shiftRows" :key="i" class="shift-row">
          <InputText v-model="s.name" size="small" maxlength="30" placeholder="názov" :aria-label="`Názov zmeny ${i + 1}`" />
          <InputText v-model="s.workFrom" size="small" inputmode="numeric" placeholder="od" :aria-label="`Zmena ${i + 1} od`" />
          <InputText v-model="s.workTo" size="small" inputmode="numeric" placeholder="do" :aria-label="`Zmena ${i + 1} do`" />
          <InputText v-model="s.breakAt" size="small" inputmode="numeric" placeholder="prestávka" :aria-label="`Zmena ${i + 1} prestávka`" />
          <Button icon="pi pi-times" text rounded size="small" severity="secondary" :aria-label="`Odstrániť zmenu ${s.name || i + 1}`" @click="shiftRows.splice(i, 1)" />
          <small v-if="shiftError(i)" class="err">{{ shiftError(i) }}</small>
        </div>
        <div class="shift-actions">
          <Button label="Pridať zmenu" icon="pi pi-plus" text size="small" :disabled="shiftRows.length >= 12" @click="addShift" />
          <Button label="Uložiť zmeny" icon="pi pi-check" size="small" severity="secondary" outlined :loading="shiftBusy" @click="saveShifts" />
        </div>

        <form v-if="settings.shifts.length" class="tolerance" @submit.prevent="saveTolerance">
          <FormField label="Tolerancia meškania (min)" :error="toleranceError" hint="meškanie a skorší odchod do toľkoto minút sa nehlási">
            <InputText v-model="tolerance" size="small" inputmode="numeric" placeholder="0" fluid />
          </FormField>
          <Button type="submit" label="Uložiť" size="small" severity="secondary" outlined />
        </form>

        <h3>Pracovná doba zamestnanca</h3>
        <p class="hint">Iba pre toho, kto pracuje inak ako firma (popoludňajšia zmena, kratší úväzok). Prázdne polia = pracovná doba firmy.</p>
        <div v-for="r in view?.rows ?? []" :key="`w${r.employee.id}`" class="own-row">
          <span class="pin-name">{{ employeeName(r.employee) }} <small v-if="!settings.work[r.employee.id] && workTimeLabel(settings)" class="muted">{{ workTimeLabel(settings) }}</small></span>
          <template v-if="ownWork[r.employee.id]">
            <InputText v-model="ownWork[r.employee.id].workFrom" size="small" inputmode="numeric" placeholder="od" :aria-label="`Pracovná doba od — ${employeeName(r.employee)}`" />
            <InputText v-model="ownWork[r.employee.id].workTo" size="small" inputmode="numeric" placeholder="do" :aria-label="`Pracovná doba do — ${employeeName(r.employee)}`" />
            <InputText v-model="ownWork[r.employee.id].breakAt" size="small" inputmode="numeric" placeholder="prestávka" :aria-label="`Prestávka o — ${employeeName(r.employee)}`" />
          </template>
          <Button label="Uložiť" size="small" severity="secondary" outlined @click="saveOwn(r.employee)" />
          <Button v-if="settings.work[r.employee.id]" icon="pi pi-times" text rounded size="small" severity="secondary" :aria-label="`Zrušiť pracovnú dobu ${employeeName(r.employee)}`" @click="saveOwn(r.employee, true)" />
          <small v-if="ownErrors[r.employee.id]" class="err">{{ ownErrors[r.employee.id] }}</small>
        </div>

        <h3>PIN zamestnancov</h3>
        <p class="hint">PIN má 4 až 8 číslic. Fiškus ho neukladá čitateľne — zabudnutý PIN nastavíte nanovo.</p>
        <div v-for="r in view?.rows ?? []" :key="r.employee.id" class="pin-row">
          <span class="pin-name">{{ employeeName(r.employee) }} <i v-if="settings.hasPin[r.employee.id]" class="pi pi-check-circle ok" title="PIN je nastavený" /></span>
          <InputText v-model="pins[r.employee.id]" size="small" inputmode="numeric" maxlength="8" autocomplete="off" :placeholder="settings.hasPin[r.employee.id] ? 'nový PIN' : 'PIN'" :aria-label="`PIN ${employeeName(r.employee)}`" />
          <Button label="Nastaviť" size="small" severity="secondary" outlined :disabled="!pins[r.employee.id]" @click="setPin(r.employee, pins[r.employee.id])" />
          <Button v-if="settings.hasPin[r.employee.id]" icon="pi pi-times" text rounded size="small" severity="secondary" :aria-label="`Zrušiť PIN ${employeeName(r.employee)}`" @click="setPin(r.employee, '')" />
          <small v-if="pinErrors[r.employee.id]" class="err">{{ pinErrors[r.employee.id] }}</small>
        </div>
      
        <h3>Čip, karta alebo QR kód</h3>
        <p class="hint">
          Namiesto mena a PIN-u môže zamestnanec priložiť čip alebo kartu k čítačke pripojenej k tabletu (USB alebo Bluetooth čítačka, ktorá píše ako klávesnica).
          Kliknite do poľa zamestnanca a priložte jeho čip — kód sa vyplní sám. Fiškus ho neukladá čitateľne.
          Bez čítačky stačí <strong>QR kód</strong>: vytlačte ho zamestnancovi a ten ho ukáže kamere tabletu. Kamera funguje iba vtedy, keď terminál otvárate cez HTTPS.
          Zamestnanec má vždy jeden kód — nový čip alebo QR kód nahradí predchádzajúci.
        </p>
        <div v-for="r in view?.rows ?? []" :key="`c${r.employee.id}`" class="pin-row card-row">
          <span class="pin-name">{{ employeeName(r.employee) }} <i v-if="settings.hasCard[r.employee.id]" class="pi pi-check-circle ok" title="Čip je priradený" /></span>
          <InputText v-model="cards[r.employee.id]" size="small" maxlength="64" autocomplete="off" :placeholder="settings.hasCard[r.employee.id] ? 'nový čip' : 'priložte čip'"
            :aria-label="`Čip ${employeeName(r.employee)}`" @keydown.enter.prevent="cards[r.employee.id] && setCard(r.employee, cards[r.employee.id])" />
          <Button label="Priradiť" size="small" severity="secondary" outlined :disabled="!cards[r.employee.id]" @click="setCard(r.employee, cards[r.employee.id])" />
          <Button label="QR kód" icon="pi pi-qrcode" size="small" severity="secondary" outlined :loading="qrBusy === r.employee.id"
            :title="settings.hasCard[r.employee.id] ? 'Vytvorí nový QR kód — doterajší čip alebo QR kód prestane platiť' : 'Vytvorí QR kód, ktorým sa zamestnanec preukáže kamere tabletu'" @click="newQR(r.employee)" />
          <Button v-if="settings.hasCard[r.employee.id]" icon="pi pi-times" text rounded size="small" severity="secondary" :aria-label="`Zrušiť čip ${employeeName(r.employee)}`" @click="setCard(r.employee, '')" />
          <small v-if="cardErrors[r.employee.id]" class="err">{{ cardErrors[r.employee.id] }}</small>
        </div>
      </div>
    </Dialog>

    <Dialog :visible="!!qr" modal :header="`QR kód — ${qr?.name ?? ''}`" :style="{ width: '24rem', maxWidth: '96vw' }" @update:visible="(v) => !v && (qr = null)">
      <template v-if="qr">
        <!-- eslint-disable-next-line vue/no-v-html — SVG z knižnice qrcode, obsahom je kód vygenerovaný serverom -->
        <div class="qr-box" v-html="qr.svg" />
        <p class="hint">
          Kód sa zobrazí iba teraz — stiahnite ho a vytlačte (napríklad na kartičku). Kto ho má, zapíše dochádzku za zamestnanca, preto ho neposielajte ďalej.
          Pri strate vytvorte nový; starý tým prestane platiť.
        </p>
      </template>
      <template #footer>
        <Button label="Zavrieť" text size="small" @click="qr = null" />
        <Button label="Stiahnuť QR kód" icon="pi pi-download" size="small" @click="downloadQR" />
      </template>
    </Dialog>
  </section>
</template>

<style scoped>
.qr-box {
  width: min(100%, 16rem);
  margin: 0 auto 12px;
}
.qr-box :deep(svg) {
  display: block;
  width: 100%;
  height: auto;
}
.tolerance {
  display: grid;
  grid-template-columns: minmax(0, 16rem) auto;
  gap: 8px;
  align-items: start;
  margin-top: 8px;
}
.tolerance > button {
  margin-top: 1.35rem;
  justify-self: start;
}
.plan {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.shift {
  display: block;
  margin-top: 2px;
  max-width: 6.5rem;
  font: inherit;
  font-size: var(--fs-xs);
  color: var(--ink-soft);
  background: var(--sheet);
  border: 1px solid var(--rule);
  border-radius: 3px;
  padding: 1px 2px;
}
.shift-name {
  display: block;
}
.shift-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 4.6rem 4.6rem 6rem 2rem;
  gap: 6px;
  align-items: center;
  padding: 3px 0;
}
.shift-row .err {
  grid-column: 1 / -1;
  color: var(--tone-overdue);
}
.shift-actions {
  display: flex;
  justify-content: space-between;
  gap: 8px;
}
@media (max-width: 600px) {
  .shift-row {
    grid-template-columns: repeat(3, minmax(0, 1fr)) 2rem;
  }
  .shift-row > :first-child {
    grid-column: 1 / -1;
  }
}
.own-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 4.6rem 4.6rem 6rem auto 2rem;
  gap: 6px;
  align-items: center;
  padding: 3px 0;
}
.own-row .err {
  grid-column: 1 / -1;
  color: var(--tone-overdue);
}
.own-row .muted {
  color: var(--ink-faint);
  margin-left: 4px;
}
@media (max-width: 600px) {
  .own-row {
    grid-template-columns: repeat(3, minmax(0, 1fr)) auto 2rem;
  }
  .own-row .pin-name {
    grid-column: 1 / -1;
  }
}
.work {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 7rem)) auto;
  gap: 8px;
  align-items: start;
}
.work > button {
  margin-top: 1.35rem;
  justify-self: start;
}
@media (max-width: 600px) {
  .work {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .work > button {
    margin-top: 0;
    grid-column: 1 / -1;
  }
}
.page {
  padding: 14px 16px 24px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.head h1 {
  margin: 0;
}
.period {
  display: flex;
  align-items: center;
  gap: 2px;
}
.period strong {
  min-width: 8.5rem;
  text-align: center;
  font-size: var(--fs-md);
}
.spacer {
  flex: 1;
}
.info,
.hint {
  margin: 0;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  max-width: 80ch;
}
.hint {
  font-size: var(--fs-xs);
  color: var(--ink-faint);
}
.muted {
  color: var(--ink-soft);
}
.wrap {
  background: var(--sheet);
  border: 1px solid var(--rule);
  border-top: 2px solid var(--ink);
  overflow-x: auto;
}
.list,
.sheet {
  width: 100%;
  border-collapse: collapse;
  font-variant-numeric: tabular-nums;
}
.list th,
.sheet th {
  text-align: left;
  font-weight: 500;
  color: var(--ink-soft);
  font-size: var(--fs-sm);
  padding: 6px 10px;
  border-bottom: 1px solid var(--rule);
}
.list td {
  padding: 7px 10px;
  border-bottom: 1px solid var(--rule);
  vertical-align: top;
}
.list tbody tr {
  cursor: pointer;
}
.list tbody tr:hover,
.list tbody tr:focus-visible {
  background: var(--paper);
}
.num,
th.num {
  text-align: right;
  white-space: nowrap;
}
.strong {
  font-weight: 600;
}
.minus {
  color: var(--tone-overdue);
}
.who {
  font-weight: 600;
}
.sub {
  color: var(--ink-soft);
  font-size: var(--fs-xs);
  font-weight: 400;
}
.show-m {
  display: none;
}
.warn {
  color: var(--tone-overdue);
  font-size: var(--fs-xs);
  font-weight: 600;
}
.detail {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.totals {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 16px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.totals strong {
  color: var(--ink);
  font-variant-numeric: tabular-nums;
}
.totals .minus strong {
  color: var(--tone-overdue);
}
.event {
  border: 1px solid var(--rule);
  border-left: 3px solid var(--tone-issued);
  background: var(--paper);
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  position: sticky;
  top: 0;
  z-index: 1;
}
.event-grid {
  display: grid;
  grid-template-columns: 1fr 0.7fr 1.2fr 1.6fr;
  gap: 8px;
}
.actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.sheet td {
  padding: 3px 10px;
  border-bottom: 1px solid var(--rule-soft);
  vertical-align: middle;
}
.sheet .date {
  white-space: nowrap;
  width: 4.6rem;
}
.sheet .weekend {
  background: var(--paper);
}
.sheet .empty .date {
  color: var(--ink-faint);
}
.sheet .act {
  width: 2rem;
  padding: 0 2px;
  text-align: right;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin: 1px 4px 1px 0;
  padding: 1px 7px;
  border: 1px solid var(--rule);
  border-radius: 3px;
  background: var(--sheet);
  font: inherit;
  font-size: var(--fs-sm);
  font-variant-numeric: tabular-nums;
  color: var(--ink);
  cursor: pointer;
}
.chip {
  white-space: nowrap;
}
.chip:disabled {
  cursor: default;
}
.chip span {
  color: var(--ink-soft);
  font-size: var(--fs-xs);
}
.chip[data-kind='in'] {
  border-left: 3px solid var(--tone-paid);
}
.chip[data-kind='out'] {
  border-left: 3px solid var(--tone-issued);
}
.chip[data-kind='break'],
.chip[data-kind='back'] {
  border-left: 3px solid var(--tone-draft);
}
.chip.absence {
  border-left: 3px solid var(--ink-faint);
  background: var(--paper, transparent);
}
.chip.absence[data-kind='unexcused'] {
  border-left-color: var(--tone-overdue);
  color: var(--tone-overdue);
}
.chip .pi {
  font-size: 0.65rem;
  color: var(--ink-faint);
}
.setup {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.setup h3 {
  margin: 8px 0 0;
  font-size: var(--fs-md);
}
.switch {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--fs-sm);
}
.url {
  display: flex;
  gap: 6px;
}
.pin-row {
  display: grid;
  grid-template-columns: 1fr 7rem auto 2rem;
  align-items: center;
  gap: 6px;
}
.pin-row.card-row {
  grid-template-columns: 1fr 7rem auto auto 2rem;
}
.card-row .err {
  grid-column: 1 / -1;
}
.card-row :deep(.p-button-label) {
  white-space: nowrap;
}
.pin-name {
  font-size: var(--fs-sm);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ok {
  color: var(--tone-paid);
  font-size: 0.8rem;
}
.err {
  grid-column: 1 / -1;
  color: var(--tone-overdue);
}
@media (max-width: 760px) {
  .hide-m {
    display: none;
  }
  .show-m {
    display: block;
  }
  .event-grid {
    grid-template-columns: 1fr 1fr;
  }
  .sheet td,
  .sheet th {
    padding-left: 4px;
    padding-right: 4px;
  }
  .pin-row {
    grid-template-columns: 1fr 5.5rem auto 2rem;
  }
  .pin-row.card-row {
    grid-template-columns: 1fr auto auto 2rem;
    margin-bottom: 6px;
  }
  .card-row .pin-name {
    grid-column: 1 / -1;
  }
}
</style>
