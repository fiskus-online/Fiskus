<script setup>
// Daň z príjmov právnickej osoby: výsledok hospodárenia a nedaňové účty
// z hlavnej knihy, úpravy základu dane zadá daňovník, výpočet robí server.
import { computed, onMounted, ref, watch } from 'vue'
import { useToast } from 'primevue/usetoast'
import Button from 'primevue/button'
import Checkbox from 'primevue/checkbox'
import InputText from 'primevue/inputtext'
import InputNumber from 'primevue/inputnumber'
import Select from 'primevue/select'
import FormField from '../components/FormField.vue'
import { api, ApiError } from '../lib/api.js'
import { saveBlob } from '../lib/export.js'
import { session, can } from '../lib/session.js'
import { formatAmount } from '../lib/format.js'
import { addRowOptions, subRowOptions, advanceText, applyPrev, carryYears, corpTaxForm, corpTaxPayload, microOptions, minTaxOptions, nextCarryYear, postedText, prevApplied, prevText, usedText } from '../lib/corptax.js'

const toast = useToast()
const canWrite = computed(() => can('ledger.write'))
const thisYear = new Date().getFullYear()
// priznanie za minulý rok sa podáva do 31. 3. — v prvej polovici roka ponúkni ten
const year = ref(new Date().getMonth() < 6 ? thisYear - 1 : thisYear)
const ct = ref(null)
const form = ref(null)
const errors = ref({})
const busy = ref(false)
const loadError = ref('')

function fill(t) {
  ct.value = t
  form.value = corpTaxForm(t.input)
}

async function load() {
  loadError.value = ''
  try {
    fill(await api.corpTax(session.companyId, year.value))
  } catch (e) {
    ct.value = null
    loadError.value = e.message
  }
}
onMounted(load)
watch(year, load)

const yearOptions = computed(() => (ct.value?.years ?? [thisYear, thisYear - 1]).map((y) => ({ label: String(y), value: y })))
const lossYears = computed(() => carryYears(year.value, ct.value?.params?.lossYears ?? 5))
const creditYears = computed(() => carryYears(year.value, ct.value?.params?.creditYears ?? 3))
const used = computed(() => [...(ct.value?.lossUsed ?? []), ...(ct.value?.credits ?? [])].length > 0)

const addItem = (list) => list.push({ text: '', amount: null, row: 'other' })
function addCarry(list, count) {
  const y = nextCarryYear(year.value, count, list)
  if (y !== null) list.push({ year: y, left: null })
}

async function save(quiet = false) {
  busy.value = true
  try {
    fill(await api.saveCorpTax(session.companyId, year.value, corpTaxPayload(form.value)))
    errors.value = {}
    if (!quiet) toast.add({ severity: 'success', summary: 'Údaje uložené, daň prepočítaná', life: 2500 })
    return true
  } catch (e) {
    if (e instanceof ApiError && e.fields.length) {
      errors.value = e.fieldMap()
      toast.add({ severity: 'error', summary: 'Skontrolujte vyznačené polia', detail: e.fields[0].message, life: 5000 })
    } else {
      toast.add({ severity: 'error', summary: 'Uloženie zlyhalo', detail: e.message, life: 6000 })
    }
    return false
  } finally {
    busy.value = false
  }
}
const offerPrev = computed(() => ct.value?.prev && !prevApplied(form.value, ct.value.prev))
function takePrev() {
  form.value = applyPrev(form.value, ct.value.prev)
}

// zaúčtovanie dane: najprv uloží úpravy, aby sa účtovala prepočítaná daň
async function post() {
  if (!(await save(true))) return
  busy.value = true
  try {
    fill(await api.postCorpTax(session.companyId, year.value))
    toast.add({ severity: 'success', summary: 'Daň zaúčtovaná', detail: postedText(ct.value), life: 5000 })
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Daň sa nezaúčtovala', detail: e.message, life: 6000 })
  } finally {
    busy.value = false
  }
}
// XML priznania: najprv uloží úpravy, aby súbor zodpovedal obrazovke
async function downloadXML() {
  if (canWrite.value && !(await save(true))) return
  busy.value = true
  try {
    const { blob, name } = await api.corpTaxXML(session.companyId, year.value)
    saveBlob(blob, name)
    toast.add({ severity: 'success', summary: 'Priznanie stiahnuté', detail: `${name} načítajte na portáli finančnej správy (formulár DPPOv25), skontrolujte a doplňte ostatné časti.`, life: 9000 })
  } catch (e) {
    if (e instanceof ApiError && e.fields.length) errors.value = e.fieldMap()
    toast.add({ severity: 'error', summary: 'Priznanie sa nedá zostaviť', detail: e.fields?.[0]?.message ?? e.message, life: 8000 })
  } finally {
    busy.value = false
  }
}
const err = (k) => errors.value[k]
const print = () => window.print()
</script>

<template>
  <div class="corptax">
    <header class="head">
      <h1>Daň z príjmov <span class="sub">právnická osoba</span></h1>
      <Select v-model="year" :options="yearOptions" option-label="label" option-value="value" size="small" aria-label="Zdaňovacie obdobie" class="noprint" />
      <div class="spacer" />
      <Button v-if="ct?.xml" label="XML pre eDane" icon="pi pi-file-export" size="small" severity="secondary" outlined class="noprint" :loading="busy" @click="downloadXML" />
      <Button v-if="ct" label="Tlačiť" icon="pi pi-print" size="small" severity="secondary" outlined class="noprint" @click="print" />
    </header>

    <p v-if="loadError" class="warn">{{ loadError }}</p>

    <template v-if="ct && form">
      <ul v-if="ct.notes?.length" class="notes">
        <li v-for="n in ct.notes" :key="n"><i class="pi pi-exclamation-circle" aria-hidden="true" /> {{ n }}</li>
      </ul>

      <div class="body">
        <!-- výpočet ako list z účtovnej knihy -->
        <section class="sheet ledger" aria-label="Výpočet dane">
          <h2>Výpočet za {{ year }}</h2>
          <p class="who">{{ ct.company.name }}<template v-if="ct.company.dic"> · DIČ {{ ct.company.dic }}</template></p>
          <table>
            <tbody>
              <tr v-for="r in ct.rows" :key="r.key" :class="{ sum: r.sum, total: r.final, detail: r.detail }">
                <td>{{ r.text }}</td>
                <td class="num"><span :class="{ grand: r.final }">{{ formatAmount(r.amount) }}</span></td>
              </tr>
            </tbody>
          </table>
          <p class="hint">
            {{ ct.micro ? 'Mikrodaňovník' : 'Nie je mikrodaňovník' }} · sadzba {{ ct.rate }} % podľa zdaniteľných príjmov.
            {{ advanceText(ct.advance, year) }}
          </p>
          <p v-if="ct.posted" class="posted"><i class="pi pi-check-circle" aria-hidden="true" /> {{ postedText(ct) }}</p>
          <ul v-if="used" class="used">
            <li v-for="u in ct.lossUsed" :key="'l' + u.year">Strata {{ usedText(u) }}</li>
            <li v-for="u in ct.credits" :key="'c' + u.year">Minimálna daň {{ usedText(u) }}</li>
          </ul>
          <p class="hint">
            Výsledok hospodárenia je z hlavnej knihy bez účtov dane z príjmov (59x). Výpočet je podklad k priznaniu — riadky tlačiva vyplníte na
            portáli finančnej správy.
          </p>
        </section>

        <!-- údaje, ktoré zadáva daňovník -->
        <div class="forms noprint">
          <fieldset class="sheet form-section">
            <legend>Úpravy výsledku hospodárenia</legend>
            <p class="lead">
              Fiškus pripočíta náklady a odpočíta výnosy na účtoch, ktoré sú v účtovom rozvrhu označené ako nedaňové. Ostatné položky (neuhradené
              služby, rozdiel účtovných a daňových odpisov, nadlimitné cestovné…) doplňte.
            </p>
            <table v-if="ct.input.booksAdd.length || ct.input.booksSub.length" class="books" :class="{ off: form.ignoreBook }">
              <tbody>
                <tr v-for="b in ct.input.booksAdd" :key="'a' + b.text">
                  <td>+ {{ b.text }}</td>
                  <td class="num">{{ formatAmount(b.amount) }}</td>
                </tr>
                <tr v-for="b in ct.input.booksSub" :key="'s' + b.text">
                  <td>− {{ b.text }}</td>
                  <td class="num">{{ formatAmount(b.amount) }}</td>
                </tr>
              </tbody>
            </table>
            <label class="check">
              <Checkbox v-model="form.ignoreBook" binary :disabled="!canWrite" input-id="ct-ignore" />
              <span>Nedaňové účty z rozvrhu nepoužiť — položky zadám sám</span>
            </label>

            <template v-for="g in [{ key: 'add', title: 'Zvyšujú výsledok hospodárenia', list: form.add, rows: addRowOptions }, { key: 'sub', title: 'Znižujú výsledok hospodárenia', list: form.sub, rows: subRowOptions }]" :key="g.key">
              <h3>{{ g.title }}</h3>
              <div v-for="(it, i) in g.list" :key="i" class="item">
                <FormField label="Položka" :error="err(`${g.key}.${i}.text`)">
                  <InputText v-model="it.text" size="small" :invalid="!!err(`${g.key}.${i}.text`)" :disabled="!canWrite" />
                </FormField>
                <FormField label="Suma" :error="err(`${g.key}.${i}.amount`)">
                  <InputNumber v-model="it.amount" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :invalid="!!err(`${g.key}.${i}.amount`)" :disabled="!canWrite" />
                </FormField>
                <Button v-if="canWrite" icon="pi pi-times" text rounded size="small" severity="secondary" aria-label="Odstrániť položku" @click="g.list.splice(i, 1)" />
                <FormField label="Riadok priznania" class="row-pick" :error="err(`${g.key}.${i}.row`)">
                  <Select v-model="it.row" :options="g.rows" option-label="label" option-value="value" size="small" fluid :disabled="!canWrite" />
                </FormField>
              </div>
              <Button v-if="canWrite" label="Pridať položku" icon="pi pi-plus" text size="small" @click="addItem(g.list)" />
            </template>
          </fieldset>

          <fieldset class="sheet form-section">
            <legend>Daňová strata z minulých rokov</legend>
            <p class="lead">
              Stratu možno odpočítavať {{ ct.params.lossYears }} rokov. Mikrodaňovník do výšky základu dane, ostatní najviac do polovice. Zadajte
              neodpočítaný zostatok straty z každého roka.
            </p>
            <p v-if="offerPrev" class="prev">
              {{ prevText(ct.prev) }}
              <Button v-if="canWrite" :label="`Prevziať z roku ${ct.prev.year}`" icon="pi pi-download" size="small" severity="secondary" outlined @click="takePrev" />
            </p>
            <div v-for="(l, i) in form.losses" :key="i" class="item carry">
              <FormField label="Rok" :error="err(`losses.${i}.year`)">
                <Select v-model="l.year" :options="lossYears" option-label="label" option-value="value" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Neodpočítaná strata" :error="err(`losses.${i}.left`)">
                <InputNumber v-model="l.left" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Pôvodná strata" :error="err(`losses.${i}.total`)" hint="ak sa líši">
                <InputNumber v-model="l.total" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
              <Button v-if="canWrite" icon="pi pi-times" text rounded size="small" severity="secondary" aria-label="Odstrániť stratu" @click="form.losses.splice(i, 1)" />
            </div>
            <Button v-if="canWrite && form.losses.length < lossYears.length" label="Pridať stratu" icon="pi pi-plus" text size="small" @click="addCarry(form.losses, lossYears.length)" />
            <div class="form-grid">
              <FormField label="Mikrodaňovník" :span="2" :error="err('micro')" :hint="`podľa príjmov: do ${formatAmount(ct.params.microLimit)} €; nie pri prepojených osobách`">
                <Select v-model="form.micro" :options="microOptions" option-label="label" option-value="value" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Odpočítať najviac" :span="2" :error="err('lossLimit')" hint="prázdne = čo zákon dovolí">
                <InputNumber v-model="form.lossLimit" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
            </div>
          </fieldset>

          <fieldset class="sheet form-section">
            <legend>Sadzba a minimálna daň</legend>
            <div class="form-grid">
              <FormField label="Zdaniteľné príjmy" :span="2" :error="err('taxableRevenue')" :hint="`prázdne = výnosy z účtovníctva ${formatAmount(ct.input.revenue)} €`">
                <InputNumber v-model="form.taxableRevenue" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Minimálna daň" :span="2" :error="err('minTax')" hint="polovičná: 20 % zamestnancov so zdravotným postihnutím; neplatí sa: prvý rok firmy, likvidácia">
                <Select v-model="form.minTax" :options="minTaxOptions" option-label="label" option-value="value" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Úľavy a zápočet dane zo zahraničia" :span="2" :error="err('reliefs')">
                <InputNumber v-model="form.reliefs" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Zaplatené preddavky na daň" :span="2" :error="err('prepaid')" hint="za tento rok">
                <InputNumber v-model="form.prepaid" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
            </div>
            <h3>Minimálna daň z minulých rokov na zápočet</h3>
            <p class="lead">
              Rozdiel medzi zaplatenou minimálnou daňou a vypočítanou daňou možno započítať {{ ct.params.creditYears }} roky na daň, ktorá minimálnu
              daň prevyšuje.
            </p>
            <div v-for="(c, i) in form.credits" :key="i" class="item carry">
              <FormField label="Rok" :error="err(`credits.${i}.year`)">
                <Select v-model="c.year" :options="creditYears" option-label="label" option-value="value" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Nezapočítaná suma" :error="err(`credits.${i}.left`)">
                <InputNumber v-model="c.left" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
              <FormField label="Pôvodný rozdiel" :error="err(`credits.${i}.total`)" hint="ak sa líši">
                <InputNumber v-model="c.total" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" :disabled="!canWrite" />
              </FormField>
              <Button v-if="canWrite" icon="pi pi-times" text rounded size="small" severity="secondary" aria-label="Odstrániť zápočet" @click="form.credits.splice(i, 1)" />
            </div>
            <Button v-if="canWrite && form.credits.length < creditYears.length" label="Pridať rok" icon="pi pi-plus" text size="small" @click="addCarry(form.credits, creditYears.length)" />
          </fieldset>

          <fieldset class="sheet form-section">
            <legend>Hlavička priznania</legend>
            <p class="lead">Do XML priznania. Názov, sídlo, IČO a DIČ sú z nastavení firmy.</p>
            <div class="form-grid">
              <FormField label="SK NACE hlavnej činnosti" :span="2" :error="err('nace')" hint="5 číslic, napr. 62.01.0">
                <InputText v-model="form.nace" size="small" :invalid="!!err('nace')" :disabled="!canWrite" />
              </FormField>
              <FormField label="Hlavná činnosť" :span="2" :error="err('activity')">
                <InputText v-model="form.activity" size="small" :disabled="!canWrite" />
              </FormField>
            </div>
          </fieldset>

          <fieldset class="sheet form-section">
            <legend>Osoba oprávnená na podanie</legend>
            <p class="lead">Štatutár (napr. konateľ) alebo splnomocnená osoba, ktorá priznanie podpisuje. Do XML priznania; nemusíte vypĺňať.</p>
            <div class="form-grid">
              <FormField label="Priezvisko" :span="2" :error="err('signer.last')"><InputText v-model="form.signer.last" size="small" :invalid="!!err('signer.last')" :disabled="!canWrite" /></FormField>
              <FormField label="Meno" :span="2" :error="err('signer.first')"><InputText v-model="form.signer.first" size="small" :invalid="!!err('signer.first')" :disabled="!canWrite" /></FormField>
              <FormField label="Titul pred" :error="err('signer.title')"><InputText v-model="form.signer.title" size="small" :disabled="!canWrite" /></FormField>
              <FormField label="Titul za" :error="err('signer.titleAfter')"><InputText v-model="form.signer.titleAfter" size="small" :disabled="!canWrite" /></FormField>
              <FormField label="Vzťah k firme" :span="2" :error="err('signer.role')" hint="napr. konateľ, prokurista, daňový poradca"><InputText v-model="form.signer.role" size="small" :invalid="!!err('signer.role')" :disabled="!canWrite" /></FormField>
              <FormField label="Ulica (trvalý pobyt)" :span="2" :error="err('signer.street')"><InputText v-model="form.signer.street" size="small" :disabled="!canWrite" /></FormField>
              <FormField label="Číslo" :error="err('signer.number')"><InputText v-model="form.signer.number" size="small" :disabled="!canWrite" /></FormField>
              <FormField label="PSČ" :error="err('signer.zip')"><InputText v-model="form.signer.zip" size="small" inputmode="numeric" :invalid="!!err('signer.zip')" :disabled="!canWrite" /></FormField>
              <FormField label="Obec" :span="2" :error="err('signer.city')"><InputText v-model="form.signer.city" size="small" :disabled="!canWrite" /></FormField>
              <FormField label="Štát" :span="2" :error="err('signer.country')"><InputText v-model="form.signer.country" size="small" :disabled="!canWrite" /></FormField>
              <FormField label="Telefón" :span="2" :error="err('signer.phone')"><InputText v-model="form.signer.phone" size="small" inputmode="tel" :disabled="!canWrite" /></FormField>
              <FormField label="E-mail" :span="2" :error="err('signer.email')"><InputText v-model="form.signer.email" size="small" inputmode="email" :invalid="!!err('signer.email')" :disabled="!canWrite" /></FormField>
            </div>
          </fieldset>

          <div v-if="canWrite" class="actions">
            <Button :label="ct.posted ? 'Zaúčtovať daň znova' : 'Zaúčtovať daň'" icon="pi pi-book" size="small" severity="secondary" outlined :loading="busy"
              :disabled="Number(ct.due) <= 0" @click="post" />
            <Button label="Uložiť a prepočítať" icon="pi pi-check" size="small" :loading="busy" @click="save()" />
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.corptax {
  padding: 14px 16px 24px;
}
.head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.head h1 {
  font-size: var(--fs-xl);
}
.sub {
  font-size: var(--fs-md);
  font-weight: 400;
  color: var(--ink-faint);
}
.spacer {
  flex: 1;
}
.notes {
  list-style: none;
  margin: 12px 0 0;
  padding: 8px 12px;
  background: var(--tone-draft-bg);
  color: var(--tone-draft);
  border-left: 3px solid var(--tone-draft);
}
.notes li + li {
  margin-top: 4px;
}
.warn {
  margin-top: 12px;
  color: var(--tone-overdue);
}
.body {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.25fr);
  gap: 14px;
  margin-top: 14px;
  align-items: start;
}
.sheet {
  background: var(--sheet);
  border: 1px solid var(--rule);
}
.ledger {
  border-top: 3px solid var(--blue-deep);
  padding: 12px 14px;
  position: sticky;
  top: 10px;
}
.ledger h2 {
  font-size: var(--fs-md);
}
.who {
  margin: 2px 0 6px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.ledger table,
.books {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--fs-md);
}
.ledger td,
.books td {
  padding: 5px 4px;
  border-bottom: 1px solid var(--rule-soft);
  vertical-align: top;
}
.num {
  text-align: right;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
.ledger tr.detail td {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  padding: 2px 4px 2px 18px;
  border-bottom: 0;
}
.ledger tr.sum td {
  font-weight: 600;
  border-top: 1px solid var(--rule);
}
.ledger tr.total td {
  font-weight: 700;
  font-size: var(--fs-lg);
  border-bottom: 0;
  padding-top: 10px;
}
.grand {
  text-decoration: underline double;
  text-underline-offset: 4px;
}
.hint {
  display: block;
  margin-top: 8px;
  font-size: var(--fs-xs);
  color: var(--ink-faint);
}
.used {
  margin: 8px 0 0;
  padding-left: 18px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.forms {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}
.form-section {
  margin: 0;
  padding: 12px 14px;
}
.form-section h3 {
  margin: 14px 0 4px;
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--ink-soft);
}
.lead {
  margin: 0 0 10px;
  font-size: var(--fs-sm);
  color: var(--ink-soft);
  max-width: 75ch;
}
.books {
  font-size: var(--fs-sm);
  margin-bottom: 8px;
}
.books.off {
  color: var(--ink-faint);
  text-decoration: line-through;
}
.check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--fs-sm);
}
.item {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 9.5rem 2rem;
  gap: 8px;
  align-items: end;
  margin-bottom: 6px;
}
.item .row-pick {
  grid-column: 1 / 3;
  margin-top: -2px;
}
.item.carry {
  grid-template-columns: 6rem minmax(0, 10rem) minmax(0, 10rem) 2rem;
  align-items: start;
}
.item.carry > button {
  margin-top: 1.4rem;
}
.item :deep(input) {
  width: 100%;
}
.form-grid {
  margin-top: 10px;
}
.actions {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
}
.posted {
  margin: 8px 0 0;
  font-size: var(--fs-sm);
  color: var(--blue-deep);
}
.prev {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin: 0 0 10px;
  padding: 8px 10px;
  background: var(--blue-wash);
  font-size: var(--fs-sm);
}
@media (max-width: 980px) {
  .body {
    grid-template-columns: minmax(0, 1fr);
  }
  .ledger {
    position: static;
  }
}
@media (max-width: 760px) {
  .item.carry {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) 2rem;
  }
  .item.carry > :first-child {
    grid-column: 1 / -1;
  }
  .corptax {
    padding: 10px 10px 20px;
  }
  .head h1 {
    font-size: var(--fs-lg);
  }
  .item {
    grid-template-columns: minmax(0, 1fr) 7.5rem 2rem;
  }
}
@media print {
  .noprint {
    display: none !important;
  }
  .body {
    display: block;
  }
  .ledger {
    border: 0;
    position: static;
    max-width: 640px;
  }
}
</style>
