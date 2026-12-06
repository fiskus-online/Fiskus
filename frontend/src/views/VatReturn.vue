<script setup>
import VatCoefficient from '../components/VatCoefficient.vue'
import { coefYear } from '../lib/coef.js'
// Priznanie k DPH (DPHv25) a kontrolný výkaz (KVDPHv25). Všetky sumy počíta
// backend (/api/companies/{cid}/vat); rozhranie ich iba zobrazuje.
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import Button from 'primevue/button'
import Select from 'primevue/select'
import SelectButton from 'primevue/selectbutton'
import InputText from 'primevue/inputtext'
import IconField from 'primevue/iconfield'
import InputIcon from 'primevue/inputicon'
import { useToast } from 'primevue/usetoast'
import { api } from '../lib/api.js'
import { codes } from '../lib/codes.js'
import { formatAmount, formatDate, formatMoney, formatQuantity } from '../lib/format.js'
import { session } from '../lib/session.js'
import { defaultPeriod, dueDate, kindParams, lastKnownOf, periodOptions, returnKinds, suggestKind } from '../lib/vat.js'
import DatePicker from 'primevue/datepicker'
import { fromISODate, toISODate } from '../lib/format.js'
import { matches, searchTerms } from '../lib/search.js'
import { kvColumns, sv2Columns, svColumns, vatRowColumns } from '../lib/columns.js'
import { sv2Kind } from '../lib/calloff.js'
import { saveBlob } from '../lib/export.js'
import { privateUseText } from '../lib/logbook.js'
import ExportButton from '../components/ExportButton.vue'

const props = defineProps({ tab: { type: String, default: 'dph' } })
const router = useRouter()
const toast = useToast()

const KEY = `fiskus.vatPeriodKind.${session.companyId}`
function storedKind() {
  try {
    return localStorage.getItem(KEY)
  } catch {
    return null
  }
}
const kind = ref(storedKind() || session.company?.vatPeriod || 'month')
const kinds = [
  { label: 'Mesiac', value: 'month' },
  { label: 'Štvrťrok', value: 'quarter' },
]
const options = computed(() => periodOptions(kind.value))
const period = ref(defaultPeriod(kind.value))
const excess = ref('')
const data = ref(null)
const error = ref('')
const loading = ref(false)
const showAll = ref(false)
const search = ref('')
const busyXML = ref('')
// druh priznania (riadne / opravné / dodatočné) a zaznamenané podania
const filings = ref([])
const sup = ref({ druh: 'riadne', zistene: '', posledne: '', r37: '' })
const zisteneDate = computed({
  get: () => fromISODate(sup.value.zistene),
  set: (d) => (sup.value.zistene = d ? toISODate(d) : ''),
})
const opts = () => kindParams(sup.value)
async function loadFilings() {
  try {
    filings.value = await api.vatFilings(session.companyId, period.value)
  } catch {
    filings.value = []
  }
  const deadline = dueDateISO(period.value)
  const druh = suggestKind(filings.value, deadline, toISODate(new Date()))
  sup.value = { druh, zistene: druh === 'dodatocne' ? toISODate(new Date()) : '', posledne: lastKnownOf(filings.value), r37: '' }
}
const dueDateISO = (p) => dueDate(p) || ''

watch(kind, (k) => {
  try {
    localStorage.setItem(KEY, k)
  } catch {
    /* ignorovať */
  }
  period.value = defaultPeriod(k)
})

async function load() {
  if (!period.value) return
  loading.value = true
  try {
    data.value = await api.vat(session.companyId, period.value, excess.value.trim().replace(',', '.'), opts())
    error.value = ''
  } catch (e) {
    data.value = null
    error.value = e.fields?.[0]?.message ?? e.message
  } finally {
    loading.value = false
  }
}
let timer
watch([period, excess, () => JSON.stringify(sup.value)], () => {
  clearTimeout(timer)
  timer = setTimeout(load, 250)
})
watch(period, loadFilings)
onMounted(() => loadFilings().then(load))
const recording = ref(false)
async function recordFiling() {
  recording.value = true
  try {
    filings.value = await api.recordVatFiling(session.companyId, period.value, excess.value.trim().replace(',', '.'), opts())
    toast.add({ severity: 'success', summary: 'Podanie zaznamenané', detail: 'Pri ďalšej oprave Fiškus navrhne opravné alebo dodatočné priznanie.', life: 5000 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Podanie sa nezaznamenalo', detail: e.message, life: 6000 })
  } finally {
    recording.value = false
  }
}
// podaný KV zo súboru XML — keď podanie nebolo zaznamenané vo Fiškuse
const kvFileInput = ref(null)
const loadingKV = ref(false)
async function loadFiledKV(ev) {
  const file = ev.target.files?.[0]
  ev.target.value = ''
  if (!file) return
  loadingKV.value = true
  try {
    const r = await api.loadFiledKV(session.companyId, period.value, file)
    const what = { R: 'riadny', O: 'opravný', D: 'dodatočný' }[r.druh] ?? ''
    toast.add({ severity: 'success', summary: `Načítaný podaný ${what} kontrolný výkaz`, detail: r.druh === 'D' ? 'Použitý na predchádzajúci podaný stav.' : '', life: 4000 })
    await load()
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Výkaz sa nenačítal', detail: e.fields?.[0]?.message ?? e.message, life: 8000 })
  } finally {
    loadingKV.value = false
  }
}
const kindLabel = (k) => returnKinds.find((x) => x.value === k)?.label.toLowerCase() ?? k

const rows = computed(() => data.value?.rows ?? {})
const val = (code) => rows.value[code] ?? '0'

// riadky tlačiva po sekciách; predvolene iba vyplnené a súčtové
const sections = computed(() => {
  const out = []
  for (const def of codes.vatRows ?? []) {
    const value = rows.value[def.code]
    if (!showAll.value && !value && !def.total) continue
    let s = out.find((x) => x.name === def.section)
    if (!s) out.push((s = { name: def.section, rows: [] }))
    s.rows.push({ ...def, value: value ?? '' })
  }
  return out
})
const flatRows = computed(() => sections.value.flatMap((s) => s.rows))

const result = computed(() => {
  if (rows.value.r33) return { label: 'Nadmerný odpočet', value: rows.value.r33, tone: 'paid' }
  return { label: 'Vlastná daňová povinnosť na úhradu', value: rows.value.r35 ?? rows.value.r32 ?? '0', tone: 'issued' }
})

// kontrolný výkaz; pri dodatočnom priznaní iba opravované riadky (dodatočný KV zo servera)
const fixMode = computed(() => data.value?.kind === 'dodatocne' && !!data.value?.kvFix)
const kvData = computed(() => (fixMode.value ? data.value.kvFix : data.value?.kv))
const FIX = { 1: { label: 'storno', title: 'Kód opravy 1 — ruší pôvodne podaný riadok' }, 2: { label: 'nový', title: 'Kód opravy 2 — správny alebo chýbajúci riadok' } }
const kvSections = computed(() => {
  const kv = kvData.value
  if (!kv) return []
  const terms = searchTerms(search.value)
  const f = (list, section) =>
    list
      .map((x) => ({ ...x, section }))
      .filter((x) => matches(terms, [x.partner, x.name, x.number, x.original, x.base, x.vat, x.baseDiff, x.label, x.code, x.goods]))
  return [
    { code: 'A.1', title: 'Vydané faktúry platiteľom DPH', rows: f(kv.a1, 'A.1'), kind: 'invoice' },
    { code: 'A.2', title: 'Vydané faktúry – prenesenie daňovej povinnosti (§ 69 ods. 12)', rows: f(kv.a2 ?? [], 'A.2'), kind: 'invoice', a2: true },
    { code: 'B.1', title: 'Prijaté faktúry – prenesenie daňovej povinnosti', rows: f(kv.b1, 'B.1'), kind: 'purchase' },
    { code: 'B.2', title: 'Prijaté faktúry s odpočtom DPH', rows: f(kv.b2, 'B.2'), kind: 'purchase' },
    { code: 'C.1', title: 'Vydané opravné faktúry (dobropisy) platiteľom', rows: f(kv.c1, 'C.1'), kind: 'invoice', correction: true },
    { code: 'C.2', title: 'Prijaté opravné faktúry (dobropisy od dodávateľov)', rows: f(kv.c2 ?? [], 'C.2'), kind: 'purchase', correction: true },
  ]
})
const kvAll = computed(() => kvSections.value.flatMap((s) => s.rows))

// súhrnný výkaz
const SV_CODES = { 0: 'tovar', 1: 'trojstranný obchod', 2: 'služby' }
const svRows = computed(() => {
  const terms = searchTerms(search.value)
  return (data.value?.sv ?? []).filter((l) => matches(terms, [l.country, l.vatId, l.name, l.value, SV_CODES[l.code]]))
})
const sv2Rows = computed(() => {
  const terms = searchTerms(search.value)
  return (data.value?.sv2 ?? []).filter((l) => matches(terms, [l.country, l.vatId, l.oldVatId, l.name, l.goods, sv2Kind(l)]))
})
// súhrnné riadky D.1 a D.2; v dodatočnom KV aj storno pôvodného
const sumRows = (old, cur) => [old, cur].filter((x) => x && (x.count > 0 || x.fix))
const d1 = computed(() => sumRows(kvData.value?.d1Old, kvData.value?.d1))
const d2 = computed(() => sumRows(kvData.value?.d2Old, kvData.value?.d2))
// B.3: súhrn (B.3.1) alebo po dodávateľoch (B.3.2) — rozhodol server podľa limitu
const b3 = computed(() => {
  const kv = kvData.value
  const sums = [kv?.b31Old, kv?.b31].filter(Boolean)
  if (sums.length) return { part: 'B.3.1', rows: sums }
  const rows = kv?.b32 ?? []
  return { part: rows.length ? 'B.3.2' : 'B.3', rows }
})

function openDoc(kind, id) {
  if (!id) return
  if (kind === 'cash') router.push(`/pokladna/${id}/tlac`)
  else router.push(kind === 'purchase' ? `/prijate/${id}` : `/faktury/${id}`)
}

async function downloadXML(which) {
  busyXML.value = which
  try {
    const { blob, name } = await api.vatXML(session.companyId, which, period.value, excess.value.trim().replace(',', '.'), which === 'sv' ? {} : opts())
    saveBlob(blob, name)
    toast.add({ severity: 'success', summary: `Uložené ${name}`, detail: 'Súbor načítajte v eDane alebo na portáli finančnej správy.', life: 5000 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'XML nemožno vytvoriť', detail: e.message, life: 6000 })
  } finally {
    busyXML.value = ''
  }
}
</script>

<template>
  <div class="page">
    <header class="head">
      <nav class="tabs" aria-label="Výkazy DPH">
        <RouterLink to="/dph" :class="{ on: tab === 'dph' }">Priznanie k DPH</RouterLink>
        <RouterLink to="/kontrolny-vykaz" :class="{ on: tab === 'kv' }">Kontrolný výkaz</RouterLink>
        <RouterLink to="/suhrnny-vykaz" :class="{ on: tab === 'sv' }">Súhrnný výkaz</RouterLink>
      </nav>
      <div class="spacer" />
      <SelectButton v-model="kind" :options="kinds" option-label="label" option-value="value" :allow-empty="false" size="small" aria-label="Druh obdobia" />
      <Select v-model="period" :options="options" option-label="label" option-value="value" size="small" class="period" aria-label="Obdobie" />
    </header>

      <section v-if="tab !== 'sv' && (data || filings.length || sup.druh !== 'riadne')" class="kindbar" aria-label="Druh priznania">
        <SelectButton v-model="sup.druh" :options="returnKinds" option-label="label" option-value="value" :allow-empty="false" size="small" aria-label="Druh priznania" />
        <template v-if="sup.druh === 'dodatocne'">
          <label>
            <span>Dátum zistenia</span>
            <DatePicker v-model="zisteneDate" date-format="d. m. yy" size="small" show-icon icon-display="input" />
          </label>
          <label>
            <span>Posledná známa povinnosť (−&nbsp;odpočet)</span>
            <InputText v-model="sup.posledne" size="small" inputmode="decimal" placeholder="napr. 230,00 alebo -60,00" />
          </label>
          <label>
            <span>r. 37 (ak sa líši od r. 36)</span>
            <InputText v-model="sup.r37" size="small" inputmode="decimal" placeholder="= r. 36" />
          </label>
        </template>
        <div class="spacer" />
        <span v-if="filings.length" class="filed">
          Podané: <template v-for="(f, i) in filings" :key="i"><template v-if="i">, </template>{{ kindLabel(f.kind) }} {{ formatDate(f.filed) }}</template>
        </span>
        <Button label="Zaznamenať podanie" icon="pi pi-check-square" severity="secondary" outlined size="small" :loading="recording" :disabled="!data"
          v-tooltip.bottom="'Po podaní v eDane si Fiškus zapamätá výsledok — pri ďalšej oprave navrhne opravné alebo dodatočné priznanie'" @click="recordFiling" />
        <template v-if="tab === 'kv' && sup.druh === 'dodatocne'">
          <input ref="kvFileInput" type="file" accept=".xml,text/xml,application/xml" hidden @change="loadFiledKV" />
          <Button label="Načítať podaný KV (XML)" icon="pi pi-upload" severity="secondary" outlined size="small" :loading="loadingKV"
            v-tooltip.bottom="'Podaný kontrolný výkaz zo súboru XML — riadny alebo opravný, potom dodatočné v poradí podania'" @click="kvFileInput.click()" />
        </template>
      </section>
      <p v-if="tab === 'kv' && sup.druh === 'dodatocne' && (fixMode || data?.kvFixNote)" class="kindnote">
        <i class="pi pi-info-circle" />
        <template v-if="fixMode">
          Dodatočný kontrolný výkaz obsahuje iba opravované riadky voči podanému výkazu: <b>storno</b> (kód opravy 1) ruší
          pôvodný riadok, <b>nový</b> (kód 2) je správny alebo chýbajúci riadok. Porovnané s: {{ data.kvBase }}.
        </template>
        <template v-else-if="data?.kvFixNote">{{ data.kvFixNote }}</template>
      </p>
    <p v-if="error" class="error"><i class="pi pi-exclamation-circle" /> {{ error }}</p>

    <template v-if="data">
      <section class="ledger" aria-label="Výsledok">
        <div class="figure">
          <span class="label">Daň na výstupe (r. 17)</span>
          <span class="value">{{ formatAmount(val('r17')) }}</span>
        </div>
        <div class="figure">
          <span class="label">Odpočet dane (r. 18–19)</span>
          <span class="value">{{ formatAmount(data.deduction) }}</span>
        </div>
        <div class="figure" v-if="rows.r25">
          <span class="label">Dobropisy (r. 25)</span>
          <span class="value">{{ formatAmount(val('r25')) }}</span>
        </div>
        <div class="figure result" :data-tone="result.tone">
          <span class="label">{{ result.label }}</span>
          <span class="value"><span class="grand">{{ formatAmount(result.value) }} €</span></span>
        </div>
        <div class="figure due">
          <span class="label">Podať a zaplatiť do</span>
          <span class="value small">{{ formatDate(dueDate(period)) }}</span>
        </div>
      </section>

      <section v-if="data.warnings.length" class="warnings" aria-label="Na kontrolu">
        <h2><i class="pi pi-exclamation-triangle" /> Na kontrolu ({{ data.warnings.length }})</h2>
        <ul>
          <li v-for="(w, i) in data.warnings" :key="i">
            <a v-if="w.id" href="#" @click.prevent="openDoc(w.kind, w.id)">{{ w.doc || 'koncept' }}</a>
            <span v-else>{{ w.doc }}</span>
            — {{ w.message }}
          </li>
        </ul>
      </section>

      <!-- PRIZNANIE -->
      <template v-if="tab === 'dph'">
        <div class="toolbar">
          <span class="muted">{{ data.invoices }} vydaných a {{ data.purchases }} prijatých dokladov<template v-if="data.cash">, {{ data.cash }} pokladničných</template> · {{ data.label }}</span>
          <div class="spacer" />
          <label class="excess">
            <span>Nadmerný odpočet z minulého obdobia (r. 34)</span>
            <InputText v-model="excess" size="small" inputmode="decimal" placeholder="0,00" aria-label="Nadmerný odpočet z minulého obdobia" />
          </label>
          <label class="all"><input v-model="showAll" type="checkbox" /> všetky riadky</label>
          <ExportButton :name="`Priznanie DPH ${period}`" :columns="vatRowColumns" :rows="flatRows" />
          <Button label="XML pre eDane" icon="pi pi-file-export" size="small" :loading="busyXML === 'dph'" @click="downloadXML('dph')" />
        </div>

        <table class="form">
          <tbody v-for="s in sections" :key="s.name">
            <tr class="sec"><th colspan="3">{{ s.name }}</th></tr>
            <tr v-for="r in s.rows" :key="r.code" :class="{ total: r.total, zero: !r.value }">
              <td class="code">{{ r.code.slice(1) }}</td>
              <td class="label">{{ r.label }}</td>
              <td class="amount">
                <span :class="{ grand: r.total && r.value && ['r32', 'r33', 'r35'].includes(r.code) }">{{ r.value ? formatAmount(r.value) : '' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="data.coef" class="coef-note">
          V r. 18 – 19 je vysporiadanie pomerného odpočítania za rok {{ data.coef.year }}: {{ formatMoney(data.coef.total) }}
          (ročný koeficient {{ data.coef.final }} %<template v-if="data.coef.provisional">, predbežný {{ data.coef.provisional }} %</template>, {{ data.coef.docs }} dokladov).
        </p>
        <p v-for="(u, i) in data.privateUse ?? []" :key="'pu' + i" class="coef-note">
          V r. 01 – 04 a v KV D.2 je daň zo súkromného použitia vozidla (§ 9 ods. 2) — {{ privateUseText(u) }}.
        </p>
        <p v-for="(a, i) in data.adjustments ?? []" :key="'adj' + i" class="coef-note">
          V r. 18 – 19 je úprava odpočítanej dane — {{ a.label }}: {{ Number(a.tax) > 0 ? 'dodatočne odpočítateľná' : 'dodatočne neodpočítateľná' }}
          daň {{ formatMoney(a.tax) }} ({{ a.reason }}).
        </p>
        <VatCoefficient :year="coefYear(period)" @saved="load" />
      </template>

      <!-- SÚHRNNÝ VÝKAZ -->
      <template v-else-if="tab === 'sv'">
        <div class="toolbar">
          <IconField class="search">
            <InputIcon class="pi pi-search" />
            <InputText v-model="search" placeholder="Hľadať štát, IČ DPH, odberateľa" size="small" aria-label="Hľadať v súhrnnom výkaze" />
          </IconField>
          <div class="spacer" />
          <ExportButton :name="`Súhrnný výkaz ${period}`" :columns="svColumns" :rows="svRows" />
          <Button label="XML pre eDane" icon="pi pi-file-export" size="small" :loading="busyXML === 'sv'" :disabled="!data.sv.length && !data.sv2?.length" @click="downloadXML('sv')" />
        </div>
        <section class="kv">
          <h2>Dodania tovarov a služieb do iných štátov EÚ <span class="muted">{{ svRows.length }}</span></h2>
          <div v-if="svRows.length" class="table-wrap">
            <table class="lines">
              <thead>
                <tr><th>Štát</th><th>IČ DPH</th><th>Odberateľ</th><th class="num">Hodnota</th><th>Kód</th><th class="num">Dokladov</th></tr>
              </thead>
              <tbody>
                <tr v-for="(l, i) in svRows" :key="i">
                  <td>{{ l.country }}</td>
                  <td class="mono">{{ l.vatId }}</td>
                  <td class="partner">{{ l.name }}</td>
                  <td class="num">{{ formatAmount(l.value) }}</td>
                  <td>{{ l.code }} – {{ SV_CODES[l.code] }}</td>
                  <td class="num">{{ l.count }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else-if="sv2Rows.length" class="empty">V tomto období nie sú žiadne dodania do iných štátov EÚ — výkaz sa podáva pre II. časť.</p>
          <p v-else class="empty">V tomto období nie sú žiadne dodania do iných štátov EÚ — súhrnný výkaz sa nepodáva.</p>
        </section>
        <section v-if="data.sv2?.length" class="kv">
          <h2>II. časť — tovar v režime call-off stock <span class="muted">{{ sv2Rows.length }}</span></h2>
          <div class="toolbar">
            <p class="muted">Zo záznamov <RouterLink to="/call-off-stock">Call-off stock</RouterLink>; hodnota sa neuvádza.</p>
            <div class="spacer" />
            <ExportButton :name="`Súhrnný výkaz ${period} – call-off stock`" :columns="sv2Columns" :rows="sv2Rows" />
          </div>
          <div v-if="sv2Rows.length" class="table-wrap">
            <table class="lines">
              <thead>
                <tr><th>Štát</th><th>IČ DPH odberateľa</th><th>IČ DPH pôvodného</th><th>Udalosť</th><th>Odberateľ</th><th>Dátum</th></tr>
              </thead>
              <tbody>
                <tr v-for="(l, i) in sv2Rows" :key="i">
                  <td>{{ l.country }}</td>
                  <td class="mono">{{ l.vatId }}</td>
                  <td class="mono">{{ l.oldVatId }}</td>
                  <td>{{ sv2Kind(l) }}</td>
                  <td class="partner">{{ l.name }}</td>
                  <td>{{ formatDate(l.date) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="empty">Hľadaniu nevyhovuje žiadny riadok.</p>
        </section>
      </template>

      <!-- KONTROLNÝ VÝKAZ -->
      <template v-else>
        <div class="toolbar">
          <IconField class="search">
            <InputIcon class="pi pi-search" />
            <InputText v-model="search" placeholder="Hľadať IČ DPH, partnera, číslo faktúry" size="small" aria-label="Hľadať v kontrolnom výkaze" />
          </IconField>
          <div class="spacer" />
          <ExportButton :name="`Kontrolný výkaz ${period}`" :columns="kvColumns" :rows="kvAll" />
          <Button label="XML pre eDane" icon="pi pi-file-export" size="small" :loading="busyXML === 'kv'" @click="downloadXML('kv')" />
        </div>

        <section v-for="s in kvSections" :key="s.code" class="kv">
          <h2><span class="part">{{ s.code }}</span> {{ s.title }} <span class="muted">{{ s.rows.length }}</span></h2>
          <div v-if="s.rows.length" class="table-wrap">
            <table class="lines">
              <thead>
                <tr>
                  <th>IČ DPH</th>
                  <th>Partner</th>
                  <th>{{ s.correction ? 'Opravná faktúra' : 'Faktúra' }}</th>
                  <th v-if="s.correction">Pôvodná</th>
                  <th v-else>Dodanie</th>
                  <th class="num">Základ</th>
                  <template v-if="s.a2">
                    <th>Plnenie</th>
                    <th>Kód / druh</th>
                    <th class="num">Množstvo</th>
                  </template>
                  <template v-else>
                    <th class="num">Daň</th>
                    <th class="num">%</th>
                  </template>
                  <th v-if="s.kind === 'purchase'" class="num">Odpočet</th>
                  <th v-if="fixMode">Oprava</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(l, i) in s.rows" :key="i" tabindex="0" @click="openDoc(s.kind, l.id)" @keydown.enter="openDoc(s.kind, l.id)">
                  <td class="mono">{{ l.partner || '—' }}</td>
                  <td class="partner">{{ l.name }}</td>
                  <td class="mono">{{ l.number }}</td>
                  <td v-if="s.correction" class="mono">{{ l.original || '—' }}</td>
                  <td v-else>{{ formatDate(l.date) }}</td>
                  <td class="num">{{ formatAmount(l.base ?? l.baseDiff) }}</td>
                  <template v-if="s.a2">
                    <td>{{ l.label }}</td>
                    <td class="mono">{{ l.code || l.goods || '—' }}</td>
                    <td class="num">{{ l.quantity ? `${formatQuantity(l.quantity)} ${l.unit}` : '—' }}</td>
                  </template>
                  <template v-else>
                    <td v-if="l.a2" class="num muted" title="Opravná faktúra k A.2 — daň priznáva odberateľ">prenesenie</td>
                    <td v-else class="num">{{ formatAmount(l.vat ?? l.vatDiff) }}</td>
                    <td v-if="l.a2" class="num">{{ [l.code || l.goods, l.quantity ? `${formatQuantity(l.quantity)} ${l.unit}` : ''].filter(Boolean).join(' · ') || '—' }}</td>
                    <td v-else class="num">{{ l.rate }}</td>
                  </template>
                  <td v-if="s.kind === 'purchase'" class="num">{{ formatAmount(s.code === 'C.2' ? l.deductedDiff : l.deducted) }}</td>
                  <td v-if="fixMode"><span class="fix" :data-fix="l.fix" :title="FIX[l.fix]?.title">{{ FIX[l.fix]?.label }}</span></td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="empty">Žiadne záznamy.</p>
        </section>

        <section class="kv">
          <h2><span class="part">{{ b3.part }}</span> Pokladničné bloky (zjednodušené faktúry) s odpočtom <span class="muted">{{ b3.rows.reduce((n, r) => n + r.count, 0) }}</span></h2>
          <div v-if="b3.rows.length" class="table-wrap">
            <table class="lines">
              <thead>
                <tr><th v-if="b3.part === 'B.3.2'">IČ DPH dodávateľa</th><th v-if="b3.part === 'B.3.2'">Dodávateľ</th><th class="num">Základ</th><th class="num">Daň</th><th class="num">Odpočet</th><th v-if="fixMode">Oprava</th></tr>
              </thead>
              <tbody>
                <tr v-for="(r, i) in b3.rows" :key="i">
                  <td v-if="b3.part === 'B.3.2'" class="mono">{{ r.partner }}</td>
                  <td v-if="b3.part === 'B.3.2'">{{ r.name }}</td>
                  <td class="num">{{ formatAmount(r.base) }}</td>
                  <td class="num">{{ formatAmount(r.vat) }}</td>
                  <td class="num">{{ formatAmount(r.deducted) }}</td>
                  <td v-if="fixMode"><span class="fix" :data-fix="r.fix" :title="FIX[r.fix]?.title">{{ FIX[r.fix]?.label }}</span></td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="empty">Žiadne záznamy.</p>
        </section>

        <section class="kv">
          <h2><span class="part">D.1</span> Tržby z e-kasy súhrnne <span class="muted">{{ d1.find((x) => x.fix !== 1)?.count ?? 0 }}</span></h2>
          <table v-if="d1.length" class="lines d2">
            <thead>
              <tr><th class="num">Obrat spolu</th><th class="num">Základ 23 %</th><th class="num">Daň 23 %</th><th class="num">Základ znížené</th><th class="num">Daň znížené</th><th v-if="fixMode">Oprava</th></tr>
            </thead>
            <tbody>
              <tr v-for="(r, i) in d1" :key="i">
                <td class="num">{{ formatAmount(r.turnover) }}</td>
                <td class="num">{{ formatAmount(r.base) }}</td>
                <td class="num">{{ formatAmount(r.vat) }}</td>
                <td class="num">{{ formatAmount(r.baseReduced) }}</td>
                <td class="num">{{ formatAmount(r.vatReduced) }}</td>
                <td v-if="fixMode"><span class="fix" :data-fix="r.fix" :title="FIX[r.fix]?.title">{{ FIX[r.fix]?.label }}</span></td>
              </tr>
            </tbody>
          </table>
          <p v-else class="empty">Žiadne záznamy.</p>
        </section>

        <section class="kv">
          <h2><span class="part">D.2</span> Ostatné vydané faktúry súhrnne (neplatitelia DPH) <span class="muted">{{ d2.find((x) => x.fix !== 1)?.count ?? 0 }}</span></h2>
          <table v-if="d2.length" class="lines d2">
            <thead>
              <tr><th class="num">Základ 23 %</th><th class="num">Daň 23 %</th><th class="num">Základ znížené</th><th class="num">Daň znížené</th><th v-if="fixMode">Oprava</th></tr>
            </thead>
            <tbody>
              <tr v-for="(r, i) in d2" :key="i">
                <td class="num">{{ formatAmount(r.base) }}</td>
                <td class="num">{{ formatAmount(r.vat) }}</td>
                <td class="num">{{ formatAmount(r.baseReduced) }}</td>
                <td class="num">{{ formatAmount(r.vatReduced) }}</td>
                <td v-if="fixMode"><span class="fix" :data-fix="r.fix" :title="FIX[r.fix]?.title">{{ FIX[r.fix]?.label }}</span></td>
              </tr>
            </tbody>
          </table>
          <p v-else class="empty">Žiadne záznamy.</p>
        </section>
      </template>

      <p class="note">
        Výpočet vychádza z vystavených faktúr (podľa dátumu dodania), dobropisov (podľa dátumu vyhotovenia) a prijatých faktúr
        (podľa neskoršieho z dátumov dodania a doručenia). XML pred podaním skontrolujte v eDane.
      </p>
    </template>
    <p v-else-if="loading" class="muted">Počítam…</p>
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
.tabs {
  display: flex;
  gap: 2px;
}
.tabs a {
  padding: 4px 12px 6px;
  font-size: var(--fs-xl);
  font-weight: 600;
  color: var(--ink-faint);
  text-decoration: none;
  border-bottom: 2px solid transparent;
}
.tabs a.on {
  color: var(--ink);
  border-bottom-color: var(--blue-deep);
}
.spacer {
  flex: 1;
}
.period {
  min-width: 170px;
}
.error {
  color: var(--tone-overdue);
  margin: 0;
}
.muted {
  color: var(--ink-faint);
  font-size: var(--fs-sm);
}
.ledger {
  display: flex;
  flex-wrap: wrap;
  border-top: 2px solid var(--ink);
  border-bottom: 1px solid var(--rule);
  background: var(--sheet);
}
.figure {
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 8px 20px 9px 14px;
  border-right: 1px solid var(--rule);
}
.figure .label {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.figure .value {
  font-size: var(--fs-xl);
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.figure .value.small {
  font-size: var(--fs-lg);
}
.figure.result[data-tone='paid'] .value {
  color: var(--tone-paid);
}
.figure.due {
  margin-left: auto;
  border-right: 0;
}
.grand {
  border-bottom: 3px double currentColor;
  line-height: 1.15;
}
.kindbar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 8px 12px;
  padding: 8px 10px;
  background: var(--sheet);
  border: 1px solid var(--rule);
}
.kindbar label {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.kindbar label :deep(input) {
  width: 11rem;
}
.kindbar .filed {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.kindnote {
  margin: 0;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.warnings {
  border-left: 3px solid var(--tone-overdue);
  background: var(--tone-overdue-bg);
  padding: 8px 12px;
}
.warnings h2 {
  margin: 0 0 4px;
  font-size: var(--fs-md);
  color: var(--tone-overdue);
}
.warnings ul {
  margin: 0;
  padding-left: 18px;
  font-size: var(--fs-sm);
}
.warnings a {
  color: var(--blue-deep);
  font-weight: 600;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.coef-note {
  margin: 8px 0 0;
  padding: 6px 10px;
  border-left: 3px solid var(--blue);
  background: var(--blue-wash);
  font-size: var(--fs-sm);
}
.excess {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.excess input {
  width: 110px;
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.all {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  display: flex;
  align-items: center;
  gap: 4px;
}
.search {
  width: 320px;
}
.search :deep(input) {
  width: 100%;
}
table {
  border-collapse: collapse;
  width: 100%;
  background: var(--sheet);
  font-size: var(--fs-md);
}
.form {
  border: 1px solid var(--rule);
}
.form .sec th {
  text-align: left;
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--ink-soft);
  background: var(--paper);
  padding: 6px 10px 4px;
  border-top: 1px solid var(--rule);
}
.form td {
  padding: 3px 10px;
  border-bottom: 1px solid var(--rule-soft);
}
.form .code {
  width: 48px;
  color: var(--ink-faint);
  font-variant-numeric: tabular-nums;
}
.form .amount {
  width: 160px;
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.form .zero .label {
  color: var(--ink-faint);
}
.form .total td {
  font-weight: 700;
}
.kv h2 {
  font-size: var(--fs-md);
  margin: 4px 0 6px;
  display: flex;
  gap: 8px;
  align-items: baseline;
}
.part {
  background: var(--blue-deep);
  color: #fff;
  font-size: var(--fs-xs);
  padding: 1px 6px;
  border-radius: 3px;
}
.table-wrap {
  overflow-x: auto;
  border: 1px solid var(--rule);
}
.lines th {
  text-align: left;
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--ink-soft);
  background: var(--paper);
  padding: 5px 10px;
  border-bottom: 1px solid var(--rule);
  white-space: nowrap;
}
.lines td {
  padding: 3px 10px;
  border-bottom: 1px solid var(--rule-soft);
  white-space: nowrap;
}
.lines tbody tr {
  cursor: pointer;
}
.lines tbody tr:hover {
  background: var(--blue-wash);
}
.lines .num {
  text-align: right;
  font-variant-numeric: tabular-nums;
}
.lines .partner {
  white-space: normal;
  min-width: 160px;
}
.mono {
  font-variant-numeric: tabular-nums;
}
.d2 {
  border: 1px solid var(--rule);
  max-width: 560px;
}
.empty {
  margin: 0;
  font-size: var(--fs-sm);
  color: var(--ink-faint);
}
.note {
  margin: 4px 0 0;
  font-size: var(--fs-sm);
  color: var(--ink-faint);
}

@media (max-width: 640px) {
  .tabs {
    max-width: 100%;
    overflow-x: auto;
  }
  .tabs a {
    font-size: var(--fs-md);
    padding: 4px 8px 6px;
    white-space: nowrap;
  }
  .period {
    flex: 1;
  }
  .figure {
    flex: 1 1 45%;
    padding: 6px 10px;
  }
  .figure .value {
    font-size: var(--fs-lg);
  }
  .figure.due {
    margin-left: 0;
  }
  .excess {
    flex-wrap: wrap;
  }
  .search {
    width: 100%;
  }
  .form .amount {
    width: 110px;
  }
  .form td {
    padding: 3px 6px;
  }
}
.fix {
  font-size: var(--fs-xs);
  font-weight: 600;
  padding: 1px 6px;
  border: 1px solid currentColor;
  border-radius: 2px;
  white-space: nowrap;
}
.fix[data-fix='1'] {
  color: var(--tone-overdue);
}
.fix[data-fix='2'] {
  color: var(--blue);
}
</style>
