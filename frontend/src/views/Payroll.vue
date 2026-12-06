<script setup>
// Mzdy — výplatná listina mesiaca: hrubá mzda, odvody, preddavok na daň,
// daňový bonus, čistá mzda a súčty na úhradu. Všetko počíta server; tu sa
// zadávajú iba mesačné údaje (hodiny, odmeny, náhrady, PN, zrážky).
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import DatePicker from 'primevue/datepicker'
import Drawer from 'primevue/drawer'
import InputText from 'primevue/inputtext'
import Menu from 'primevue/menu'
import FormField from '../components/FormField.vue'
import ExportButton from '../components/ExportButton.vue'
import PayrollPayDialog from '../components/PayrollPayDialog.vue'
import PayrollRatesDialog from '../components/PayrollRatesDialog.vue'
import { saveBlob } from '../lib/export.js'
import { api, ApiError } from '../lib/api.js'
import { can, session } from '../lib/session.js'
import { formatAmount, formatMoney } from '../lib/format.js'
import { payrollColumns } from '../lib/columns.js'
import { prehladToast, compTimeNote, monthsText, overtimePaidHours, addSickSpells, attendanceSick, attendanceObstacle, attendanceOvertime, isAgreement, attendanceLeave, attendanceManual, attendanceNote, surchargeLines, surchargeText, contractShort, dec4, employeeName, hasAttendanceHours, healthInsurersOf, inputFromForm, inputToForm, insurerLabel, overtimePercent, periodLabel, postingPairs, ratesSummary, settleLines, shiftMonth } from '../lib/payroll.js'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const confirm = useConfirm()
const canWrite = computed(() => can('ledger.write'))

const now = new Date()
const year = computed(() => Number(route.query.rok) || now.getFullYear())
const month = computed(() => Number(route.query.mesiac) || now.getMonth() + 1)
const view = ref(null)
const error = ref('')
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    view.value = await api.payroll(session.companyId, year.value, month.value)
    error.value = ''
  } catch (e) {
    view.value = null
    error.value = e.fields?.[0]?.message ?? e.message
  } finally {
    loading.value = false
  }
}
watch([year, month], load, { immediate: true })
function go(d) {
  const p = shiftMonth(year.value, month.value, d)
  router.replace({ query: { rok: p.year, mesiac: p.month } })
}
const rows = computed(() => view.value?.rows ?? [])
const t = computed(() => view.value?.totals)
const editable = computed(() => canWrite.value && view.value && !view.value.closed)

// ---- detail zamestnanca: výplatná páska a mesačné údaje ----
const openId = ref(null)
const row = computed(() => rows.value.find((r) => r.employee.id === openId.value))
const form = ref(null)
const errors = ref({})
const busy = ref(false)
function open(r) {
  openId.value = r.employee.id
  form.value = inputToForm(r.input)
  errors.value = {}
}
const drawer = computed({ get: () => !!row.value, set: (v) => !v && (openId.value = null) })
async function saveInput() {
  busy.value = true
  try {
    const inputs = rows.value.map((r) => (r.employee.id === openId.value ? inputFromForm(form.value) : r.input))
    view.value = await api.savePayroll(session.companyId, year.value, month.value, inputs)
    form.value = inputToForm(row.value.input)
    errors.value = {}
    toast.add({ severity: 'success', summary: 'Prepočítané', life: 1500 })
  } catch (e) {
    const idx = rows.value.findIndex((r) => r.employee.id === openId.value)
    const all = e instanceof ApiError ? e.fieldMap() : {}
    errors.value = Object.fromEntries(Object.entries(all).filter(([k]) => k.startsWith(`inputs.${idx}.`)).map(([k, v]) => [k.slice(`inputs.${idx}.`.length), v]))
    if (!Object.keys(errors.value).length) toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  } finally {
    busy.value = false
  }
}

// ---- uzavretie a otvorenie mesiaca ----
function closeMonth() {
  confirm.require({
    header: `Uzavrieť mzdy — ${periodLabel(year.value, month.value)}`,
    message: 'Výsledky sa uložia tak, ako sú, a neprepočítajú sa ani po zmene údajov zamestnanca. Mesiac sa dá otvoriť s uvedením dôvodu.',
    acceptProps: { label: 'Uzavrieť', size: 'small' },
    rejectProps: { label: 'Zrušiť', text: true, size: 'small' },
    accept: async () => {
      try {
        view.value = await api.closePayroll(session.companyId, year.value, month.value)
        toast.add({ severity: 'success', summary: 'Mzdy sú uzavreté', life: 3000 })
      } catch (e) {
        toast.add({ severity: 'error', summary: 'Mzdy sa neuzavreli', detail: e.fields?.[0]?.message ?? e.message, life: 6000 })
      }
    },
  })
}
const reopening = ref(false)
const reason = ref('')
const reasonErr = ref('')
async function reopen() {
  try {
    view.value = await api.reopenPayroll(session.companyId, year.value, month.value, reason.value)
    reopening.value = false
    reason.value = ''
    reasonErr.value = ''
  } catch (e) {
    reasonErr.value = e.fields?.[0]?.message ?? e.message
  }
}
const payOpen = ref(false)
const ratesOpen = ref(false)
// ---- zaúčtovanie do hlavnej knihy (podvojné účtovníctvo) ----
const double = computed(() => session.company?.bookkeeping === 'double')
const posting = ref(null)
const postOpen = ref(false)
const postBusy = ref(false)
// mesačný prehľad o preddavkoch na daň pre daňový úrad (XML)
const prehladBusy = ref(false)
const prehladMenu = ref(null)
const prehladItems = [
  { label: 'Riadny prehľad', icon: 'pi pi-file-export', command: () => downloadPrehlad('R') },
  { label: 'Opravný prehľad', icon: 'pi pi-replay', command: () => downloadPrehlad('O') },
]
async function downloadPrehlad(kind) {
  prehladBusy.value = true
  try {
    const { blob, name } = await api.payrollPrehlad(session.companyId, year.value, month.value, kind)
    const t = await api.payrollTaxReport(session.companyId, year.value, month.value)
    saveBlob(blob, name)
    toast.add({ severity: 'success', summary: 'Prehľad stiahnutý', detail: prehladToast(name, t), life: 10000 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Prehľad sa nedá zostaviť', detail: e.message, life: 10000 })
  } finally {
    prehladBusy.value = false
  }
}
// mesačný výkaz poistného pre Sociálnu poisťovňu (XML)
const mvppBusy = ref(false)
const mvppMenu = ref(null)
const mvppItems = [
  { label: 'Riadny výkaz', icon: 'pi pi-file-export', command: () => downloadMVPP('R') },
  { label: 'Opravný výkaz', icon: 'pi pi-replay', command: () => downloadMVPP('O') },
]
async function downloadMVPP(kind) {
  mvppBusy.value = true
  try {
    const { blob, name } = await api.payrollMVPP(session.companyId, year.value, month.value, kind)
    saveBlob(blob, name)
    toast.add({ severity: 'success', summary: 'Výkaz stiahnutý', detail: `${name} nahrajte na portáli Sociálnej poisťovne (eSlužby → Odvádzatelia poistného).`, life: 8000 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Výkaz sa nedá zostaviť', detail: e.message, life: 10000 })
  } finally {
    mvppBusy.value = false
  }
}

// hodiny z dochádzky pre zamestnancov s hodinovou mzdou
const attBusy = ref(false)
const showAttHours = computed(() => editable.value && hasAttendanceHours(rows.value, view.value?.attendance, view.value?.rates?.comp?.payNow))
async function ratesSaved() {
  await load()
  toast.add({
    severity: 'success',
    summary: 'Sadzby a pravidlá uložené',
    detail: 'Mzdy otvoreného mesiaca sú prepočítané. Zvýhodnenia za noc a víkend prevezmite znova tlačidlom Z dochádzky.',
    life: 8000,
  })
}

async function takeAttendance() {
  attBusy.value = true
  try {
    view.value = await api.payrollAttendanceHours(session.companyId, year.value, month.value)
    const skipped = view.value.skipped ?? []
    toast.add({
      severity: skipped.length ? 'warn' : 'success',
      summary: 'Prevzaté z dochádzky',
      detail: skipped.length ? `Vynechaní: ${skipped.join(', ')}` : undefined,
      life: skipped.length ? 10000 : 3000,
    })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Z dochádzky sa neprevzalo', detail: e.fields?.[0]?.message ?? e.message, life: 10000 })
  } finally {
    attBusy.value = false
  }
}

// mesačné výkazy preddavkov pre zdravotné poisťovne (dávka 514)
const zpMenu = ref(null)
const zpBusy = ref(false)
const zpItems = computed(() =>
  healthInsurersOf(rows.value).map((code) => ({
    label: insurerLabel(code),
    items: [
      { label: 'Výkaz preddavkov', icon: 'pi pi-file-export', command: () => downloadZP(code, 'N') },
      { label: 'Opravný výkaz', icon: 'pi pi-replay', command: () => downloadZP(code, 'O') },
    ],
  })),
)
async function downloadZP(code, kind) {
  zpBusy.value = true
  try {
    const { blob, name } = await api.payrollHealthReport(session.companyId, year.value, month.value, code, kind)
    saveBlob(blob, name)
    toast.add({ severity: 'success', summary: 'Výkaz stiahnutý', detail: `${name} nahrajte v elektronickej pobočke ${insurerLabel(code)}.`, life: 8000 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Výkaz sa nedá zostaviť', detail: e.message, life: 10000 })
  } finally {
    zpBusy.value = false
  }
}

async function loadPosting() {
  posting.value = null
  if (!double.value || !view.value?.closed) return
  try {
    posting.value = await api.payrollPosting(session.companyId, year.value, month.value)
  } catch {
    posting.value = null
  }
}
watch(() => [view.value?.closed, view.value?.year, view.value?.month, double.value], loadPosting)
const pairs = computed(() => postingPairs(posting.value?.lines))
async function post() {
  postBusy.value = true
  try {
    const doc = await api.postPayroll(session.companyId, year.value, month.value)
    postOpen.value = false
    toast.add({ severity: 'success', summary: `Zaúčtované ${doc.number}`, life: 3000 })
    await loadPosting()
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Nezaúčtované', detail: e.fields?.[0]?.message ?? e.message, life: 6000 })
  } finally {
    postBusy.value = false
  }
}
const health = computed(() => Object.entries(t.value?.health ?? {}).sort())
const fmtClosed = (s) => (s ? new Date(s).toLocaleDateString('sk-SK') : '')
</script>

<template>
  <div class="page">
    <header class="head">
      <h1>Mzdy</h1>
      <div class="period">
        <Button icon="pi pi-chevron-left" text size="small" aria-label="Predchádzajúci mesiac" @click="go(-1)" />
        <strong>{{ periodLabel(year, month) }}</strong>
        <Button icon="pi pi-chevron-right" text size="small" aria-label="Nasledujúci mesiac" @click="go(1)" />
      </div>
      <span v-if="view?.closed" class="tag" data-tone="paid" :title="`uzavrel ${view.closedBy} ${fmtClosed(view.closedAt)}`"><span class="tag-text"><i class="pi pi-lock" /> uzavreté</span></span>
      <div class="spacer" />
      <ExportButton v-if="rows.length" :name="`Mzdy ${periodLabel(year, month)}`" :columns="payrollColumns" :rows="rows" />
      <template v-if="view?.closed && rows.length && year >= 2026">
        <Button label="Prehľad DÚ" icon="pi pi-angle-down" icon-pos="right" severity="secondary" size="small" outlined :loading="prehladBusy"
          aria-haspopup="true" aria-controls="prehlad-menu" v-tooltip.bottom="'Prehľad o zrazených a odvedených preddavkoch na daň'" @click="(e) => prehladMenu.toggle(e)" />
        <Menu id="prehlad-menu" ref="prehladMenu" :model="prehladItems" popup />
        <Button label="Výkaz SP" icon="pi pi-angle-down" icon-pos="right" severity="secondary" size="small" outlined :loading="mvppBusy"
          aria-haspopup="true" aria-controls="mvpp-menu" @click="(e) => mvppMenu.toggle(e)" />
        <Menu id="mvpp-menu" ref="mvppMenu" :model="mvppItems" popup />
      </template>
      <template v-if="view?.closed && rows.length">
        <Button label="Výkazy ZP" icon="pi pi-angle-down" icon-pos="right" severity="secondary" size="small" outlined :loading="zpBusy"
          aria-haspopup="true" aria-controls="zp-menu" @click="(e) => zpMenu.toggle(e)" />
        <Menu id="zp-menu" ref="zpMenu" :model="zpItems" popup />
      </template>
      <Button v-if="view?.closed && rows.length && canWrite" label="Príkaz na úhradu…" icon="pi pi-send" severity="secondary" size="small" outlined @click="payOpen = true" />
      <Button v-if="rows.length" label="Výplatné pásky" icon="pi pi-print" severity="secondary" size="small" outlined
        @click="router.push({ path: '/mzdy/tlac', query: { rok: year, mesiac: month } })" />
      <Button v-if="showAttHours" label="Z dochádzky" icon="pi pi-clock" severity="secondary" size="small" outlined :loading="attBusy"
        title="Prevezme z dochádzky odpracované hodiny (hodinová mzda), dovolenku, lekára, PN, čerpané náhradné voľno (ak je bez mzdy) a zvýhodnenia za prácu v noci, cez víkend a vo sviatok" @click="takeAttendance" />
      <Button v-if="canWrite && view && !view.closed && rows.length" label="Sadzby a pravidlá…" icon="pi pi-percentage" severity="secondary" size="small" outlined
        :title="ratesSummary(view.rates) ? `Vlastné sadzby zvýhodnení: ${ratesSummary(view.rates)}` : 'Sadzby zvýhodnení za prácu v noci, v sobotu, v nedeľu a nadčas'" @click="ratesOpen = true" />
      <template v-if="canWrite && view">
        <Button v-if="view.closed" label="Otvoriť…" icon="pi pi-lock-open" text size="small" @click="reopening = true" />
        <Button v-else-if="rows.length" label="Uzavrieť mesiac" icon="pi pi-lock" size="small" @click="closeMonth" />
      </template>
    </header>

    <p v-if="error" class="err-box">{{ error }}</p>
    <p v-else-if="view && !rows.length" class="empty">
      V tomto mesiaci nikto nepracuje. <RouterLink to="/zamestnanci">Pridajte zamestnancov</RouterLink> — mzdy sa potom vypočítajú samy.
    </p>

    <section v-if="t && rows.length" class="sums" aria-label="Na úhradu">
      <div><span>Sociálna poisťovňa</span><strong class="num">{{ formatMoney(t.social) }}</strong><small>zamestnanci {{ formatAmount(t.socialEmployee) }} + firma {{ formatAmount(t.socialEmployer) }}</small></div>
      <div v-for="[ins, v] in health" :key="ins"><span>{{ insurerLabel(ins) }}</span><strong class="num">{{ formatMoney(v) }}</strong><small>zdravotné poistenie</small></div>
      <div><span>Daňový úrad</span><strong class="num">{{ formatMoney(t.tax) }}</strong><small>preddavky po daňovom bonuse</small></div>
      <div><span>Výplaty</span><strong class="num">{{ formatMoney(t.toPay) }}</strong><small>čistá mzda {{ formatAmount(t.net) }}</small></div>
      <div class="cost"><span>Cena práce</span><strong class="num"><span class="ledger">{{ formatMoney(t.cost) }}</span></strong><small>hrubé mzdy {{ formatAmount(t.gross) }}</small></div>
    </section>

    <p v-if="posting" class="gl">
      <i class="pi pi-book" aria-hidden="true" />
      <span v-if="posting.posted && posting.current">Zaúčtované v hlavnej knihe dokladom <RouterLink to="/hlavna-kniha">{{ posting.posted }}</RouterLink>.</span>
      <template v-else-if="posting.posted">Doklad {{ posting.posted }} nezodpovedá mzdám po otvorení mesiaca — zaúčtujte ich znova.</template>
      <template v-else>Mzdy ešte nie sú zaúčtované v hlavnej knihe.</template>
      <Button v-if="canWrite && !(posting.posted && posting.current)" :label="posting.posted ? 'Zaúčtovať znova…' : 'Zaúčtovať…'" size="small" text @click="postOpen = true" />
      <Button v-else-if="posting.posted" label="Zobraziť zápis" size="small" text @click="postOpen = true" />
    </p>

    <div v-if="rows.length" class="wrap">
      <table class="pl">
        <thead>
          <tr>
            <th>Zamestnanec</th><th class="num">Hrubá mzda</th><th class="num">Odvody zam.</th><th class="num">Preddavok</th><th class="num">Bonus</th>
            <th class="num">Čistá mzda</th><th class="num">Na výplatu</th><th class="num">Odvody firmy</th><th class="num">Cena práce</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.employee.id" tabindex="0" @click="open(r)" @keydown.enter="open(r)">
            <td class="name">
              <strong>{{ employeeName(r.employee) }}</strong>
              <small>{{ contractShort(r.employee.contract) }}<template v-if="r.employee.hourly"> · {{ formatAmount(r.input.hours) || 0 }} h</template></small>
              <i v-if="r.result.notes?.length" class="pi pi-info-circle note" :title="r.result.notes.join('\n')" aria-hidden="true" />
            </td>
            <td class="num">{{ formatAmount(r.result.gross) }}</td>
            <td class="num">{{ formatAmount(r.result.contrib) }}</td>
            <td class="num">{{ formatAmount(r.result.tax) }}</td>
            <td class="num">{{ Number(r.result.taxBonus) ? formatAmount(r.result.taxBonus) : '' }}</td>
            <td class="num">{{ formatAmount(r.result.net) }}</td>
            <td class="num strong">{{ formatAmount(r.result.toPay) }}</td>
            <td class="num">{{ formatAmount(r.result.contribER) }}</td>
            <td class="num">{{ formatAmount(r.result.cost) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <p v-if="rows.length" class="foot">Sadzby a limity podľa legislatívy {{ year }}. Kliknutím na zamestnanca zadáte hodiny, odmeny, dovolenku, PN a zrážky a uvidíte výplatnú pásku.</p>

    <Drawer v-model:visible="drawer" position="right" class="pl-panel" :header="row ? employeeName(row.employee) : ''">
      <template v-if="row">
        <p class="sub">{{ contractShort(row.employee.contract) }} · {{ insurerLabel(row.employee.insurer) }}<template v-if="row.employee.nczd"> · NČZD</template></p>
        <p v-if="!view.closed && attendanceNote(view.attendance?.[row.employee.id])" class="att">
          <i class="pi pi-clock" /> <span>{{ attendanceNote(view.attendance[row.employee.id]).text }}</span>
          <button v-if="editable && row.employee.hourly && form && attendanceNote(view.attendance[row.employee.id]).usable" type="button" class="linkish"
            @click="form.hours = String(view.attendance[row.employee.id].hours).replace('.', ',')">použiť ako odpracované hodiny</button>
          <RouterLink :to="{ path: '/dochadzka', query: { rok: year, mesiac: month } }">otvoriť dochádzku</RouterLink>
        </p>
        <p v-if="!view.closed && attendanceLeave(view.attendance?.[row.employee.id])" class="att">
          <i class="pi pi-sun" /> <span>{{ attendanceLeave(view.attendance[row.employee.id]).text }}</span>
          <button v-if="editable && form && attendanceNote(view.attendance[row.employee.id]).usable" type="button" class="linkish"
            @click="form.leaveHours = attendanceLeave(view.attendance[row.employee.id]).value">použiť ako hodiny dovolenky</button>
        </p>
        <p v-if="!view.closed && attendanceObstacle(view.attendance?.[row.employee.id], row.employee)" class="att">
          <i class="pi pi-heart" /> <span>{{ attendanceObstacle(view.attendance[row.employee.id], row.employee).text }}</span>
          <button v-if="editable && form && attendanceObstacle(view.attendance[row.employee.id], row.employee).value && attendanceNote(view.attendance[row.employee.id]).usable" type="button" class="linkish"
            @click="form.obstacleHours = attendanceObstacle(view.attendance[row.employee.id], row.employee).value">použiť ako prekážky v práci</button>
        </p>
        <p v-if="!view.closed && attendanceOvertime(view.attendance?.[row.employee.id], row.employee)" class="att">
          <i class="pi pi-stopwatch" /> <span>{{ attendanceOvertime(view.attendance[row.employee.id], row.employee).text }}</span>
          <button v-if="editable && form" type="button" class="linkish" title="O práci nadčas rozhoduje zamestnávateľ — použite, ak bola nariadená alebo odsúhlasená"
            @click="form.overtimeHours = attendanceOvertime(view.attendance[row.employee.id], row.employee).value">použiť ako nadčas</button>
        </p>
        <p v-if="!view.closed && attendanceSick(view.attendance?.[row.employee.id])" class="att">
          <i class="pi pi-heart" /> <span>{{ attendanceSick(view.attendance[row.employee.id]).text }}</span>
          <button v-if="editable && form" type="button" class="linkish" title="Posledný deň skontrolujte podľa potvrdenia o PN — náhrada príjmu patrí aj za víkend a sviatok"
            @click="form.sick = addSickSpells(form.sick, attendanceSick(view.attendance[row.employee.id]).spells)">použiť ako PN</button>
        </p>
        <p v-if="!view.closed && attendanceManual(view.attendance?.[row.employee.id])" class="att">
          <i class="pi pi-info-circle" /> <span>{{ attendanceManual(view.attendance[row.employee.id]) }}</span>
        </p>
        <p v-if="!view.closed && surchargeText(view.attendance?.[row.employee.id])" class="att">
          <i class="pi pi-moon" /> <span>Zvýhodnenia: {{ surchargeText(view.attendance[row.employee.id]) }}</span>
          <button v-if="editable && form && attendanceNote(view.attendance[row.employee.id]).usable" type="button" class="linkish"
            @click="form.surcharges = formatAmount(surchargeLines(view.attendance[row.employee.id]).total)">použiť {{ formatAmount(surchargeLines(view.attendance[row.employee.id]).total) }} €</button>
        </p>
        <p v-if="!view.closed && compTimeNote(row.comp)" class="att" :class="{ warn: compTimeNote(row.comp).warn }">
          <i class="pi pi-calendar-clock" /> <span>{{ compTimeNote(row.comp).text }}</span>
        </p>
        <form v-if="form" class="form-grid in-form" @submit.prevent="saveInput">
          <FormField v-if="row.employee.hourly" label="Odpracované hodiny" :error="errors.hours"><InputText v-model="form.hours" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <FormField label="Základná mzda" :error="errors.base" hint="prázdne = podľa zmluvy"><InputText v-model="form.base" size="small" inputmode="decimal" class="num" :placeholder="formatAmount(row.result.baseWage)" :disabled="!editable" /></FormField>
          <FormField label="Odmeny a príplatky" :error="errors.extra"><InputText v-model="form.extra" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <FormField label="Mzdové zvýhodnenia" :error="errors.surcharges" hint="noc, sobota, nedeľa, sviatok"><InputText v-model="form.surcharges" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <FormField label="Dovolenka (hod.)" :error="errors.leaveHours" :hint="row.employee.hourly ? 'aj sviatok; náhrada z priemerného zárobku' : 'náhrada z priemerného zárobku'"><InputText v-model="form.leaveHours" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <FormField v-if="!isAgreement(row.employee.contract)" label="Lekár, prekážky (hod.)" :error="errors.obstacleHours" hint="náhrada z priemerného zárobku">
            <InputText v-model="form.obstacleHours" size="small" inputmode="decimal" class="num" :disabled="!editable" />
          </FormField>
          <FormField v-if="!isAgreement(row.employee.contract)" label="Prevádzkové dôvody (hod.)" :error="errors.downtimeHours"
            :hint="`zamestnávateľ nemohol prideľovať prácu; náhrada ${view.rates?.rules?.downtimePercent ?? 60} % priemerného zárobku`">
            <InputText v-model="form.downtimeHours" size="small" inputmode="decimal" class="num" :disabled="!editable" />
          </FormField>
          <template v-if="!isAgreement(row.employee.contract) && Number(String(form.downtimeHours).replace(',', '.')) > 0">
            <FormField label="Prevádzkové dôvody od" :error="errors.downtimeFrom" hint="obdobie ide do výkazu SP">
              <DatePicker v-model="form.downtimeFrom" date-format="d. m. yy" size="small" fluid :disabled="!editable" />
            </FormField>
            <FormField label="Prevádzkové dôvody do" :error="errors.downtimeTo">
              <DatePicker v-model="form.downtimeTo" date-format="d. m. yy" size="small" fluid :disabled="!editable" />
            </FormField>
          </template>
          <FormField v-if="!isAgreement(row.employee.contract)" label="Nadčas (hod.)" :error="errors.overtimeHours" :hint="row.employee.hourly ? `zvýhodnenie ${view.rates?.rates?.overtime ?? 25} %; hodiny sú v odpracovaných` : `mzda a zvýhodnenie ${view.rates?.rates?.overtime ?? 25} %`">
            <InputText v-model="form.overtimeHours" size="small" inputmode="decimal" class="num" :disabled="!editable" />
          </FormField>
          <FormField v-if="!isAgreement(row.employee.contract)" label="Z toho za náhradné voľno (hod.)" :error="errors.overtimeCompHours" :hint="`dohodnuté voľno namiesto zvýhodnenia; čerpá sa do ${monthsText(view.rates?.comp?.months)}`">
            <InputText v-model="form.overtimeCompHours" size="small" inputmode="decimal" class="num" :disabled="!editable" />
          </FormField>
          <FormField v-if="view.rates?.comp?.payNow && !row.employee.hourly && !isAgreement(row.employee.contract)" label="Čerpané náhradné voľno (hod.)" :error="errors.compTakenHours" hint="voľno bez mzdy — kráti mesačnú mzdu">
            <InputText v-model="form.compTakenHours" size="small" inputmode="decimal" class="num" :disabled="!editable" />
          </FormField>
          <FormField label="Priemerný zárobok (€/h)" :error="errors.avgHourly" hint="prázdne = vypočíta Fiškus"><InputText v-model="form.avgHourly" size="small" inputmode="decimal" class="num" :placeholder="Number(row.result.avgHourly) ? dec4(row.result.avgHourly) : ''" :disabled="!editable" /></FormField>
          <FormField label="Iná náhrada mzdy" :error="errors.leave" hint="suma, napr. prekážky v práci"><InputText v-model="form.leave" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <fieldset class="sick" :disabled="!editable">
            <legend>Dočasná pracovná neschopnosť</legend>
            <div v-for="(s, i) in form.sick" :key="i" class="sick-row">
              <FormField :label="i ? '' : 'Prvý deň PN'" :error="errors[`sick.${i}.start`]"><DatePicker v-model="s.start" date-format="d. m. yy" size="small" fluid :aria-label="`Prvý deň PN ${i + 1}`" /></FormField>
              <FormField :label="i ? '' : 'Posledný deň'" :error="errors[`sick.${i}.end`]"><DatePicker v-model="s.end" date-format="d. m. yy" size="small" fluid placeholder="trvá" :aria-label="`Posledný deň PN ${i + 1}`" /></FormField>
              <Button v-if="editable" icon="pi pi-times" text rounded size="small" severity="secondary" :aria-label="`Odstrániť PN ${i + 1}`" @click="form.sick.splice(i, 1)" />
            </div>
            <Button v-if="editable" label="Pridať PN" icon="pi pi-plus" text size="small" @click="form.sick.push({ start: null, end: null })" />
            <p class="hint">Prvý deň aj vtedy, ak PN začala v minulom mesiaci. Náhradu za 1. – 14. deň vypočíta Fiškus z denného vymeriavacieho základu.</p>
          </fieldset>
          <FormField v-if="form.sick.length" label="DVZ (€/deň)" :error="errors.dvz" hint="prázdne = vypočíta Fiškus"><InputText v-model="form.dvz" size="small" inputmode="decimal" class="num" :placeholder="Number(row.result.dvz) ? dec4(row.result.dvz) : ''" :disabled="!editable" /></FormField>
          <FormField label="Iná náhrada pri PN" :error="errors.sickPay" hint="suma navyše; bez odvodov"><InputText v-model="form.sickPay" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <FormField label="Zrážky" :error="errors.deduction" hint="z čistej mzdy"><InputText v-model="form.deduction" size="small" inputmode="decimal" class="num" :disabled="!editable" /></FormField>
          <FormField label="Poznámka" :span="2"><InputText v-model="form.note" size="small" :disabled="!editable" /></FormField>
          <div v-if="editable" class="actions"><Button type="submit" label="Prepočítať" icon="pi pi-refresh" size="small" :loading="busy" /></div>
        </form>

        <ul v-if="row.result.notes?.length" class="notes">
          <li v-for="(n, i) in row.result.notes" :key="i"><i class="pi pi-info-circle" aria-hidden="true" /> {{ n }}</li>
        </ul>

        <table class="slip">
          <tbody>
            <tr><td>Základná mzda</td><td class="num">{{ formatAmount(row.result.baseWage) }}</td></tr>
            <tr v-if="Number(row.input.extra)"><td>Odmeny a príplatky</td><td class="num">{{ formatAmount(row.input.extra) }}</td></tr>
            <tr v-if="Number(row.result.overtimeWage)"><td>Mzda za nadčas ({{ formatAmount(overtimePaidHours(row)) }} h)</td><td class="num">{{ formatAmount(row.result.overtimeWage) }}</td></tr>
            <tr v-if="Number(row.result.overtimePay)"><td>Zvýhodnenie za nadčas ({{ overtimePercent(row.result) }} %)</td><td class="num">{{ formatAmount(row.result.overtimePay) }}</td></tr>
            <tr v-if="Number(row.result.surcharges)"><td>Mzdové zvýhodnenia (noc, víkend, sviatok)</td><td class="num">{{ formatAmount(row.result.surcharges) }}</td></tr>
            <tr v-if="Number(row.result.leave ?? row.input.leave)"><td>Náhrada mzdy</td><td class="num">{{ formatAmount(row.result.leave ?? row.input.leave) }}</td></tr>
            <tr class="sum"><td>Hrubá mzda</td><td class="num">{{ formatAmount(row.result.gross) }}</td></tr>
            <tr v-if="Number(row.result.sickPay)"><td>Náhrada príjmu pri PN</td><td class="num">{{ formatAmount(row.result.sickPay) }}</td></tr>
            <tr class="hd"><td colspan="2">Poistné zamestnanca</td></tr>
            <tr v-for="f in row.result.social.filter((x) => Number(x.employee))" :key="f.fund"><td class="in">{{ f.name }}</td><td class="num">−{{ formatAmount(f.employee) }}</td></tr>
            <tr><td class="in">Zdravotné poistenie</td><td class="num">−{{ formatAmount(row.result.healthEmployee) }}</td></tr>
            <tr class="sum"><td>Základ dane</td><td class="num">{{ formatAmount(row.result.taxBase) }}</td></tr>
            <tr v-if="Number(row.result.nczd)"><td class="in">Nezdaniteľná časť</td><td class="num">{{ formatAmount(row.result.nczd) }}</td></tr>
            <tr><td>Preddavok na daň</td><td class="num">{{ Number(row.result.tax) ? '−' : '' }}{{ formatAmount(row.result.tax) }}</td></tr>
            <tr v-if="Number(row.result.taxBonus)"><td>Daňový bonus na deti</td><td class="num">+{{ formatAmount(row.result.taxBonus) }}</td></tr>
            <tr v-for="l in settleLines(row.result)" :key="l.label"><td>{{ l.label }}</td><td class="num">{{ l.sign }}{{ formatAmount(l.amount) }}</td></tr>
            <tr class="sum"><td>Čistá mzda</td><td class="num">{{ formatAmount(row.result.net) }}</td></tr>
            <tr v-if="Number(row.result.deduction)"><td>Zrážky</td><td class="num">−{{ formatAmount(row.result.deduction) }}</td></tr>
            <tr class="total"><td>Na výplatu</td><td class="num"><span class="ledger">{{ formatMoney(row.result.toPay) }}</span></td></tr>
            <tr class="hd"><td colspan="2">Platí firma navyše</td></tr>
            <tr v-for="f in row.result.social.filter((x) => Number(x.employer))" :key="'er' + f.fund"><td class="in">{{ f.name }}</td><td class="num">{{ formatAmount(f.employer) }}</td></tr>
            <tr><td class="in">Zdravotné poistenie</td><td class="num">{{ formatAmount(row.result.healthEmployer) }}</td></tr>
            <tr class="sum"><td>Cena práce</td><td class="num">{{ formatAmount(row.result.cost) }}</td></tr>
          </tbody>
        </table>
      </template>
    </Drawer>

    <PayrollPayDialog v-model:visible="payOpen" :year="year" :month="month" />
    <PayrollRatesDialog v-model:visible="ratesOpen" :rates="view?.rates" @saved="ratesSaved" />
    <Dialog v-model:visible="postOpen" :header="`Zaúčtovanie miezd — ${periodLabel(year, month)}`" modal :style="{ width: '34rem' }" :breakpoints="{ '480px': '96vw' }">
      <p class="dlg">Interný doklad k poslednému dňu mesiaca. Na účte 331 zostane suma na výplatu, na 336 poistné a na 342 preddavok dane.</p>
      <table class="slip post">
        <thead><tr><th>MD</th><th>D</th><th>Text</th><th class="num">Suma</th></tr></thead>
        <tbody>
          <tr v-for="(p, i) in pairs" :key="i"><td>{{ p.md }}</td><td>{{ p.d }}</td><td>{{ p.label }}</td><td class="num">{{ formatAmount(p.amount) }}</td></tr>
          <tr class="total"><td colspan="3">Zostatok 331 — na výplatu</td><td class="num"><span class="ledger">{{ formatMoney(posting?.toPay) }}</span></td></tr>
        </tbody>
      </table>
      <template #footer>
        <Button label="Zavrieť" text size="small" @click="postOpen = false" />
        <Button v-if="canWrite && !(posting?.posted && posting?.current)" :label="posting?.posted ? 'Zaúčtovať znova' : 'Zaúčtovať'" icon="pi pi-check" size="small" :loading="postBusy" @click="post" />
      </template>
    </Dialog>

    <Dialog v-model:visible="reopening" :header="`Otvoriť mzdy — ${periodLabel(year, month)}`" modal :style="{ width: '28rem' }" :breakpoints="{ '480px': '96vw' }">
      <p class="dlg">Otvorené mzdy sa prepočítajú podľa aktuálnych údajov. Dôvod sa zapíše do auditu.</p>
      <label class="dlg-l">Dôvod
        <InputText v-model="reason" size="small" fluid autofocus :invalid="!!reasonErr" placeholder="napr. dodatočná odmena" />
      </label>
      <small v-if="reasonErr" class="err">{{ reasonErr }}</small>
      <template #footer>
        <Button label="Zrušiť" text size="small" @click="reopening = false" />
        <Button label="Otvoriť" icon="pi pi-lock-open" severity="danger" size="small" @click="reopen" />
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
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
  font-size: var(--fs-xl);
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
.empty,
.foot {
  color: var(--ink-soft);
  margin: 0;
  font-size: var(--fs-sm);
}
.err-box {
  color: var(--tone-overdue);
  margin: 0;
}
.sums {
  display: flex;
  flex-wrap: wrap;
  border-top: 2px solid var(--ink);
  border-bottom: 1px solid var(--rule);
  background: var(--sheet);
}
.sums > div {
  display: flex;
  flex-direction: column;
  padding: 8px 18px 9px 14px;
  border-right: 1px solid var(--rule);
  flex: 1 1 9rem;
}
.sums span {
  font-size: var(--fs-xs);
  color: var(--ink-soft);
}
.sums strong {
  font-size: var(--fs-lg);
}
.sums small {
  font-size: var(--fs-xs);
  color: var(--ink-faint);
  font-variant-numeric: tabular-nums;
}
.ledger {
  border-bottom: 3px double currentColor;
}
.wrap {
  overflow-x: auto;
}
.pl {
  width: 100%;
  border-collapse: collapse;
  background: var(--sheet);
  border: 1px solid var(--rule);
  font-size: var(--fs-sm);
}
.pl th {
  text-align: left;
  font-weight: 600;
  color: var(--ink-soft);
  padding: 6px 10px;
  border-bottom: 2px solid var(--ink);
  white-space: nowrap;
}
.pl td {
  padding: 6px 10px;
  border-bottom: 1px solid var(--rule);
  white-space: nowrap;
}
.pl .num {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.pl .strong {
  font-weight: 600;
}
.pl tbody tr {
  cursor: pointer;
}
.pl tbody tr:hover,
.pl tbody tr:focus-visible {
  background: var(--paper);
  outline: none;
}
.pl small {
  display: block;
  color: var(--ink-soft);
}
.pl .name {
  position: relative;
  padding-right: 24px;
}
.note {
  position: absolute;
  right: 6px;
  top: 8px;
  color: var(--tone-draft);
}
.sub {
  margin: 0 0 10px;
  color: var(--ink-soft);
  font-size: var(--fs-sm);
}
.in-form {
  grid-template-columns: 1fr 1fr;
  margin-bottom: 12px;
}
.att {
  margin: 0 0 8px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 10px;
}
.att.warn {
  color: var(--tone-overdue);
}
.att > span {
  flex: 1 1 12rem;
  min-width: 0;
}
.att > .pi {
  flex: none;
}
.linkish {
  padding: 0;
  border: 0;
  background: none;
  font: inherit;
  color: var(--tone-issued);
  text-decoration: underline;
  cursor: pointer;
}
.sick {
  grid-column: 1 / -1;
  margin: 2px 0;
  padding: 6px 8px 4px;
  border: 1px solid var(--rule);
  min-width: 0;
}
.sick legend {
  padding: 0 4px;
  font-size: var(--fs-sm);
  font-weight: 600;
}
.sick-row {
  display: grid;
  grid-template-columns: 1fr 1fr auto;
  gap: 8px;
  align-items: end;
  margin-bottom: 4px;
}
.sick .hint {
  margin: 2px 0 0;
  font-size: var(--fs-xs, 0.75rem);
  color: var(--ink-faint);
}
.actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
}
.notes {
  list-style: none;
  padding: 8px 10px;
  margin: 0 0 12px;
  background: var(--tone-draft-bg);
  font-size: var(--fs-sm);
}
.notes .pi {
  color: var(--tone-draft);
}
.slip {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--fs-sm);
  font-variant-numeric: tabular-nums;
}
.slip td {
  padding: 3px 0;
}
.slip .num {
  text-align: right;
}
.slip .in {
  padding-left: 12px;
  color: var(--ink-soft);
}
.slip .hd td {
  padding-top: 10px;
  font-size: var(--fs-xs);
  color: var(--ink-soft);
  font-weight: 600;
}
.slip .sum td {
  border-top: 1px solid var(--rule);
  font-weight: 600;
}
.slip .total td {
  border-top: 2px solid var(--ink);
  font-weight: 700;
  font-size: var(--fs-md);
  padding: 6px 0;
}
.gl {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.post th {
  text-align: left;
  font-size: var(--fs-xs);
  color: var(--ink-soft);
  font-weight: 600;
  border-bottom: 1px solid var(--rule);
  padding: 3px 8px 3px 0;
}
.post td {
  padding: 3px 8px 3px 0;
}
.post .num {
  text-align: right;
  padding-right: 0;
}
.dlg {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  margin: 0 0 10px;
}
.dlg-l {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--fs-sm);
}
.err {
  color: var(--tone-overdue);
}
@media (max-width: 640px) {
  .sums > div {
    flex: 1 1 45%;
    min-width: 0;
  }
  .pl th:nth-child(n + 3):not(:nth-child(7)),
  .pl td:nth-child(n + 3):not(:nth-child(7)) {
    display: none;
  }
}
</style>

<style>
.pl-panel.p-drawer {
  width: 30rem;
}
@media (max-width: 600px) {
  .pl-panel.p-drawer {
    width: 100vw !important;
  }
}
</style>
