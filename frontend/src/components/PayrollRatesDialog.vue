<script setup>
// Sadzby mzdových zvýhodnení firmy: noc, sobota, nedeľa a nadčas.
// Čo je platná sadzba, rozhoduje server; dialóg iba zobrazí jeho hodnoty.
import { ref, watch } from 'vue'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import FormField from './FormField.vue'
import { api, ApiError } from '../lib/api.js'
import { session } from '../lib/session.js'
import Select from 'primevue/select'
import { compPayOptions, overtimeFundOptions, roundOptions, rateFields, rateHint, ratesFromForm, ratesToForm } from '../lib/payroll.js'

const props = defineProps({ rates: { type: Object, default: () => ({}) } })
const emit = defineEmits(['saved'])
const visible = defineModel('visible', { type: Boolean, default: false })

const form = ref(ratesToForm())
const errors = ref({})
const error = ref('')
const busy = ref(false)

watch(visible, (v) => {
  if (!v) return
  form.value = ratesToForm(props.rates)
  errors.value = {}
  error.value = ''
})

function legal() {
  form.value = ratesToForm({ rates: props.rates.default })
}
const fieldError = (key) => errors.value[key]

async function save() {
  busy.value = true
  error.value = ''
  try {
    await api.savePayrollRates(session.companyId, ratesFromForm(form.value))
    errors.value = {}
    visible.value = false
    emit('saved')
  } catch (e) {
    errors.value = e instanceof ApiError ? e.fieldMap() : {}
    if (!Object.keys(errors.value).length) error.value = e.message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Dialog v-model:visible="visible" modal header="Sadzby a pravidlá miezd" :style="{ width: '30rem', maxWidth: '96vw' }">
    <p class="lead">
      Platia pre celú firmu a pre mesiace, ktoré ešte nie sú uzavreté. Vyššiu sadzbu zadajte, ak ju máte v kolektívnej
      alebo pracovnej zmluve, alebo pri rizikových prácach (noc 50 %, nadčas 35 %).
    </p>
    <form class="rates" @submit.prevent="save">
      <FormField v-for="[key, label, base] in rateFields" :key="key" :label="`${label} (%)`" :error="errors[key]"
        :hint="`${base}; ${rateHint(rates, key)}`">
        <InputText v-model="form[key]" size="small" inputmode="numeric" class="num" :aria-label="`${label}, sadzba v percentách`" />
      </FormField>
      <p class="note">Zvýhodnenie za sviatok je zo zákona 100 % priemerného zárobku a nemení sa.</p>
      <h3 class="sub">Náhradné voľno za nadčas</h3>
      <FormField class="wide" label="Mzda za nadčas, za ktorý sa čerpá voľno" hint="platí pri mesačnej mzde; zákon to necháva na dohodu">
        <Select v-model="form.compPayNow" :options="compPayOptions" option-label="label" option-value="value" size="small" fluid
          aria-label="Kedy sa vyplatí mzda za nadčas, za ktorý sa čerpá náhradné voľno" />
      </FormField>
      <FormField label="Lehota čerpania (mesiace)" :error="fieldError('comp.months')" hint="po mesiaci nadčasu; zákon 4, ak nie je dohodnuté inak">
        <InputText v-model="form.compMonths" size="small" inputmode="numeric" class="num" aria-label="Lehota čerpania náhradného voľna v mesiacoch" />
      </FormField>
      <h3 class="sub">Výpočet</h3>
      <FormField class="wide" label="Mzda za hodinu nadčasu pri mesačnej mzde" hint="mesačná mzda delená fondom; zákon spôsob neurčuje">
        <Select v-model="form.overtimeAvgFund" :options="overtimeFundOptions" option-label="label" option-value="value" size="small" fluid
          aria-label="Z čoho sa počíta mzda za hodinu nadčasu pri mesačnej mzde" />
      </FormField>
      <FormField class="wide" label="Zaokrúhlenie zvýhodnení na centy" hint="noc, sobota, nedeľa, sviatok a nadčas">
        <Select v-model="form.roundNearest" :options="roundOptions" option-label="label" option-value="value" size="small" fluid
          aria-label="Zaokrúhlenie mzdových zvýhodnení" />
      </FormField>
      <h3 class="sub">Platené voľno v roku</h3>
      <FormField label="Lekár (dni)" :error="fieldError('rules.doctorDays')" hint="zákon 7; viac podľa kolektívnej zmluvy">
        <InputText v-model="form.doctorDays" size="small" inputmode="numeric" class="num" aria-label="Ročný limit plateného voľna na lekára v dňoch" />
      </FormField>
      <FormField label="Sprevádzanie (dni)" :error="fieldError('rules.escortDays')" hint="zákon 7">
        <InputText v-model="form.escortDays" size="small" inputmode="numeric" class="num" aria-label="Ročný limit plateného voľna na sprevádzanie v dňoch" />
      </FormField>
      <h3 class="sub">Vážne prevádzkové dôvody</h3>
      <FormField class="wide" label="Náhrada mzdy (% priemerného zárobku)" :error="fieldError('rules.downtimePercent')"
        hint="zákon najmenej 60 %; podľa písomnej dohody so zástupcami zamestnancov">
        <InputText v-model="form.downtimePercent" size="small" inputmode="numeric" class="num" placeholder="60" aria-label="Náhrada mzdy pri vážnych prevádzkových dôvodoch v percentách" />
      </FormField>
      <p v-if="error" class="err-box">{{ error }}</p>
    </form>
    <template #footer>
      <Button label="Predvolené" title="Zákonné sadzby a predvolené pravidlá" text size="small" @click="legal" />
      <span class="spacer" />
      <Button label="Zrušiť" text size="small" @click="visible = false" />
      <Button label="Uložiť" icon="pi pi-check" size="small" :loading="busy" @click="save" />
    </template>
  </Dialog>
</template>

<style scoped>
.lead, .note { margin: 0 0 0.75rem; color: var(--ink-soft, #55606e); font-size: 0.9rem; line-height: 1.4; }
.note { margin: 0.25rem 0 0; }
.rates { display: grid; grid-template-columns: 1fr 1fr; gap: 0.6rem 1rem; }
.rates .note, .rates .err-box, .rates .sub, .rates .wide { grid-column: 1 / -1; }
.sub { margin: 0.5rem 0 0; font-size: 1rem; font-weight: 600; color: var(--ink, #1f3a5c); }
.spacer { flex: 1; }
@media (max-width: 480px) {
  .rates { grid-template-columns: 1fr; }
}
</style>
