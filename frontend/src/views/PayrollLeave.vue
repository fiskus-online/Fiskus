<script setup>
// Evidencia dovoleniek: nárok za rok, prenos z minulého roka, čerpanie
// z hodín dovolenky vo mzdách a zostatok. Všetko počíta server.
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import Button from 'primevue/button'
import Checkbox from 'primevue/checkbox'
import Dialog from 'primevue/dialog'
import IconField from 'primevue/iconfield'
import InputIcon from 'primevue/inputicon'
import InputText from 'primevue/inputtext'
import Select from 'primevue/select'
import FormField from '../components/FormField.vue'
import ExportButton from '../components/ExportButton.vue'
import { api, ApiError } from '../lib/api.js'
import { can, session } from '../lib/session.js'
import { leaveColumns } from '../lib/columns.js'
import { employeeName, filterLeaves, leaveDays, leaveFromForm, leaveKindLabel, leaveToForm, weeksLabel } from '../lib/payroll.js'

const route = useRoute()
const router = useRouter()
const toast = useToast()
const canWrite = computed(() => can('ledger.write'))
const thisYear = new Date().getFullYear()
const year = ref(Number(route.query.rok) || thisYear)
const years = [thisYear - 2, thisYear - 1, thisYear, thisYear + 1].map((y) => ({ label: String(y), value: y }))
const view = ref(null)
const loading = ref(true)
const search = ref('')
const rateOptions = [
  { label: '1 deň', value: 1 },
  { label: '2 dni', value: 2 },
]
const monthNames = ['jan', 'feb', 'mar', 'apr', 'máj', 'jún', 'júl', 'aug', 'sep', 'okt', 'nov', 'dec']

async function load() {
  loading.value = true
  try {
    view.value = await api.leaves(session.companyId, year.value)
  } catch (e) {
    view.value = null
    toast.add({ severity: 'error', summary: 'Dovolenky sa nenačítali', detail: e.fields?.[0]?.message ?? e.message, life: 6000 })
  } finally {
    loading.value = false
  }
}
onMounted(load)
watch(year, (y) => {
  router.replace({ query: { rok: y } })
  load()
})
const visible = computed(() => filterLeaves(view.value?.list, search.value))

// ---- detail: čerpanie po mesiacoch, ručný prenos ----
const current = ref(null)
const form = ref(null)
const errors = ref({})
const busy = ref(false)
function open(r) {
  current.value = r
  form.value = leaveToForm(r.setting)
  errors.value = {}
}
async function save() {
  busy.value = true
  try {
    view.value = await api.saveLeave(session.companyId, year.value, current.value.employee.id, leaveFromForm(form.value))
    current.value = view.value.list.find((r) => r.employee.id === current.value.employee.id)
    errors.value = {}
    toast.add({ severity: 'success', summary: 'Uložené', life: 2000 })
  } catch (e) {
    errors.value = e instanceof ApiError ? e.fieldMap() : {}
    if (!Object.keys(errors.value).length) toast.add({ severity: 'error', summary: 'Neuložené', detail: e.message, life: 6000 })
  } finally {
    busy.value = false
  }
}
const toPayroll = (m) => router.push({ path: '/mzdy', query: { rok: year.value, mesiac: m } })
</script>

<template>
  <section class="page">
    <header class="head">
      <h1>Dovolenky</h1>
      <Select v-model="year" :options="years" option-label="label" option-value="value" size="small" aria-label="Rok" />
      <div class="spacer" />
      <IconField class="search">
        <InputIcon class="pi pi-search" />
        <InputText v-model="search" placeholder="Hľadať zamestnanca" size="small" aria-label="Hľadať" />
      </IconField>
      <ExportButton :name="`Dovolenky ${year}`" :columns="leaveColumns" :rows="visible" />
    </header>

    <p class="info">
      Nárok podľa Zákonníka práce: 4 týždne, 5 týždňov od roku, v ktorom zamestnanec dovŕši 33 rokov, alebo ak sa trvalo stará o dieťa; pri časti roka
      1/12 za každý celý mesiac. Krátenie podľa § 109 nastavíte v detaile zamestnanca. Čerpanie je z hodín dovolenky vo mzdách, nevyčerpaný zostatok prechádza do ďalšieho roka. Dni sú pri päťdňovom
      pracovnom týždni.
    </p>

    <p v-if="loading" class="muted">Načítavam…</p>
    <p v-else-if="view && !view.list.length" class="muted">V roku {{ year }} nie je žiadny zamestnanec v pracovnom pomere.</p>
    <div v-else-if="view" class="wrap">
      <table class="list">
        <thead>
          <tr>
            <th>Zamestnanec</th>
            <th class="num hide-m">Nárok</th>
            <th class="num hide-m">Prenos</th>
            <th class="num hide-m">Čerpané</th>
            <th class="num">Zostatok</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in visible" :key="r.employee.id" tabindex="0" @click="open(r)" @keydown.enter="open(r)">
            <td>
              <div class="who">{{ employeeName(r.employee) }}</div>
              <div class="sub">{{ weeksLabel(r.weeks) }} · {{ leaveKindLabel(r.kind) }}</div>
            </td>
            <td class="num hide-m">{{ leaveDays(r.entitled) }}<span v-if="Number(r.cut)" class="sub"> −{{ leaveDays(r.cut) }}</span></td>
            <td class="num hide-m">{{ leaveDays(r.carry) }}<span v-if="r.setting.carrySet" class="sub"> ručne</span></td>
            <td class="num hide-m">{{ leaveDays(r.taken) }}</td>
            <td class="num strong" :class="{ minus: Number(r.remaining) < 0 }">
              {{ leaveDays(r.remaining) }} d
              <div class="sub show-m">nárok {{ leaveDays(r.entitled) }}<template v-if="Number(r.cut)"> − {{ leaveDays(r.cut) }}</template> + {{ leaveDays(r.carry) }} − {{ leaveDays(r.taken) }}</div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Dialog :visible="!!current" :header="current ? `Dovolenka ${year} — ${employeeName(current.employee)}` : ''" modal :style="{ width: '36rem' }"
      :breakpoints="{ '600px': '96vw' }" @update:visible="(v) => !v && (current = null)">
      <div v-if="current">
        <table class="sum">
          <tbody>
            <tr><td>Výmera</td><td class="num">{{ weeksLabel(current.weeks) }} ({{ leaveKindLabel(current.kind) }})</td></tr>
            <tr><td>Nárok za rok {{ year }}</td><td class="num">{{ leaveDays(current.entitled) }} d</td></tr>
            <tr v-if="Number(current.cut)"><td>Krátenie (§ 109 ZP)<span v-if="current.missed" class="sub"> — {{ current.missed }} zameškaných dní</span></td><td class="num">−{{ leaveDays(current.cut) }} d</td></tr>
            <tr><td>Prenos z roku {{ year - 1 }}<span v-if="current.carryAuto" class="sub"> — zostatok z evidencie</span></td><td class="num">{{ leaveDays(current.carry) }} d</td></tr>
            <tr><td>Čerpané ({{ leaveDays(current.takenHours) }} h)</td><td class="num">−{{ leaveDays(current.taken) }} d</td></tr>
            <tr class="total"><td>Zostatok</td><td class="num" :class="{ minus: Number(current.remaining) < 0 }">{{ leaveDays(current.remaining) }} d</td></tr>
          </tbody>
        </table>
        <div class="months" role="list" aria-label="Čerpanie po mesiacoch">
          <button v-for="(d, i) in current.byMonth" :key="i" type="button" role="listitem" :class="{ on: Number(d) }" :title="`Mzdy ${i + 1}/${year}`" @click="toPayroll(i + 1)">
            <span>{{ monthNames[i] }}</span><strong>{{ Number(d) ? leaveDays(d) : '·' }}</strong>
          </button>
        </div>
        <p class="hint">Dovolenku zadáte v hodinách pri zamestnancovi vo mzdách daného mesiaca.</p>
        <form class="carry" @submit.prevent="save">
          <label class="chk"><Checkbox v-model="form.carrySet" binary :disabled="!canWrite" /> Prenos z minulého roka zadám ručne</label>
          <div class="form-grid two">
            <FormField v-if="form.carrySet" label="Prenesené dni" :error="errors.carry" hint="napr. pri začatí evidencie vo Fiškuse"><InputText v-model="form.carry" size="small" inputmode="decimal" fluid :disabled="!canWrite" /></FormField>
            <FormField label="Poznámka" :span="form.carrySet ? 1 : 2"><InputText v-model="form.note" size="small" fluid :disabled="!canWrite" /></FormField>
          </div>
          <fieldset class="cut" :disabled="!canWrite">
            <legend>Krátenie dovolenky (§ 109 Zákonníka práce)</legend>
            <label class="chk"><Checkbox v-model="form.cut" binary :disabled="!canWrite" /> Krátiť za zameškané pracovné dni (PN, rodičovská dovolenka)</label>
            <p class="hint">Z miezd: {{ current.sickDays }} pracovných dní PN. Kráti sa od 100 zameškaných dní o 1/12, za každých ďalších 21 o ďalšiu 1/12. PN pre pracovný úraz sa nepočíta.</p>
            <template v-if="form.cut">
              <label class="chk"><Checkbox v-model="form.missedSet" binary :disabled="!canWrite" /> Zameškané dni zadám ručne</label>
              <FormField v-if="form.missedSet" label="Zameškané pracovné dni" :error="errors.missed"><InputText v-model="form.missed" size="small" inputmode="numeric" fluid /></FormField>
            </template>
            <div class="form-grid two">
              <FormField label="Neospravedlnené zmeny" :error="errors.unexcused" hint="časti zmien sa sčítajú"><InputText v-model="form.unexcused" size="small" inputmode="decimal" fluid /></FormField>
              <FormField label="Krátiť za zmenu o" :error="errors.unexcusedRate"><Select v-model="form.unexcusedRate" :options="rateOptions" option-label="label" option-value="value" size="small" fluid /></FormField>
            </div>
          </fieldset>
          <div v-if="canWrite" class="actions"><Button type="submit" label="Uložiť" icon="pi pi-check" size="small" :loading="busy" /></div>
        </form>
      </div>
    </Dialog>
  </section>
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
  margin: 0;
}
.spacer {
  flex: 1;
}
.info {
  margin: 0;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  max-width: 80ch;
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
.sum {
  width: 100%;
  border-collapse: collapse;
  font-variant-numeric: tabular-nums;
}
.list th {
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
.num {
  text-align: right;
  white-space: nowrap;
}
th.num {
  text-align: right;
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
.sum td {
  padding: 4px 2px;
  border-bottom: 1px solid var(--rule);
  font-size: var(--fs-sm);
}
.sum .total td {
  font-weight: 600;
  border-bottom: 3px double var(--ink);
}
.months {
  display: grid;
  grid-template-columns: repeat(12, 1fr);
  gap: 2px;
  margin: 12px 0 4px;
}
.months button {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 3px 0;
  border: 1px solid var(--rule);
  background: var(--sheet);
  font: inherit;
  font-size: var(--fs-xs);
  color: var(--ink-faint);
  cursor: pointer;
}
.months button.on {
  color: var(--ink);
  background: var(--paper);
}
.months strong {
  font-variant-numeric: tabular-nums;
}
.hint {
  margin: 0 0 12px;
  font-size: var(--fs-xs);
  color: var(--ink-faint);
}
.carry {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.cut {
  border: 1px solid var(--rule);
  padding: 6px 8px 8px;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.cut legend {
  padding: 0 4px;
  font-size: var(--fs-sm);
  font-weight: 600;
}
.cut .hint {
  margin: 0;
}
.chk {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--fs-sm);
}
.two {
  grid-template-columns: 1fr 1fr;
}
.actions {
  display: flex;
  justify-content: flex-end;
}
@media (max-width: 760px) {
  .hide-m {
    display: none;
  }
  .show-m {
    display: block;
  }
  .months {
    grid-template-columns: repeat(6, 1fr);
  }
}
</style>
