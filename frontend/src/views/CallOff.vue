<script setup>
// Call-off stock: záznamy o tovare uloženom v sklade pre vopred známeho
// odberateľa (§ 70 zákona o DPH). Dodávateľské záznamy plnia II. časť
// súhrnného výkazu; stav a lehotu 12 mesiacov počíta server.
import { computed, onMounted, ref } from 'vue'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import Button from 'primevue/button'
import DatePicker from 'primevue/datepicker'
import Dialog from 'primevue/dialog'
import IconField from 'primevue/iconfield'
import InputIcon from 'primevue/inputicon'
import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import Select from 'primevue/select'
import SelectButton from 'primevue/selectbutton'
import FormField from '../components/FormField.vue'
import ExportButton from '../components/ExportButton.vue'
import { api, ApiError } from '../lib/api.js'
import { can, session } from '../lib/session.js'
import { formatAmount, formatDate } from '../lib/format.js'
import { callOffColumns } from '../lib/columns.js'
import { buyerName, buyerVat, callOffForm, callOffPayload, emptyCallOff, filterCallOff, sideOptions, sideShort, statusHint, statusText } from '../lib/calloff.js'

const toast = useToast()
const confirm = useConfirm()
const canWrite = computed(() => can('ledger.write'))
const rows = ref([])
const loading = ref(true)
const search = ref('')
const side = ref('all')
const sideFilter = [
  { label: 'Všetko', value: 'all' },
  { label: 'Dodanie', value: 'out' },
  { label: 'Odber', value: 'in' },
]

async function load() {
  loading.value = true
  try {
    rows.value = await api.callOff(session.companyId)
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Záznamy sa nenačítali', detail: e.message, life: 6000 })
  } finally {
    loading.value = false
  }
}
onMounted(load)
const visible = computed(() => filterCallOff(rows.value, search.value, side.value))

const form = ref(null)
const current = ref(null) // riadok zo zoznamu (stav, lehota)
const errors = ref({})
const busy = ref(false)
function open(r) {
  current.value = r
  form.value = r ? callOffForm(r) : emptyCallOff()
  errors.value = {}
}
const out = computed(() => form.value?.side === 'out')

async function save() {
  busy.value = true
  try {
    await api.saveCallOff(session.companyId, callOffPayload(form.value), form.value.id)
    form.value = null
    toast.add({ severity: 'success', summary: 'Záznam uložený', life: 2000 })
    await load()
  } catch (e) {
    errors.value = e instanceof ApiError ? e.fieldMap() : {}
    toast.add({ severity: 'error', summary: 'Záznam sa neuložil', detail: e.fields?.[0]?.message ?? e.message, life: 6000 })
  } finally {
    busy.value = false
  }
}
function remove() {
  const f = form.value
  confirm.require({
    header: 'Zmazať záznam',
    message: `${f.goods} — ${f.partner} sa zo záznamov call-off stock odstráni. Ak už bol v súhrnnom výkaze, zmizne aj z neho.`,
    acceptProps: { label: 'Zmazať', severity: 'danger' },
    rejectProps: { label: 'Ponechať', severity: 'secondary', outlined: true },
    accept: async () => {
      try {
        await api.deleteCallOff(session.companyId, f.id)
        form.value = null
        await load()
      } catch (e) {
        toast.add({ severity: 'error', summary: 'Záznam sa nezmazal', detail: e.message, life: 6000 })
      }
    },
  })
}
</script>

<template>
  <section class="page">
    <header class="head">
      <h1>Call-off stock</h1>
      <SelectButton v-model="side" :options="sideFilter" option-label="label" option-value="value" :allow-empty="false" size="small" aria-label="Strana" />
      <div class="spacer" />
      <IconField class="search">
        <InputIcon class="pi pi-search" />
        <InputText v-model="search" placeholder="Hľadať partnera, IČ DPH, tovar" size="small" aria-label="Hľadať" />
      </IconField>
      <ExportButton name="Call-off stock" :columns="callOffColumns" :rows="visible" />
      <Button v-if="canWrite" label="Nová zásielka" icon="pi pi-plus" size="small" @click="open(null)" />
    </header>

    <p class="info">
      Tovar uložený v sklade pre vopred známeho odberateľa, ktorý si ho prevezme do 12 mesiacov. Ako dodávateľ ho pri odoslaní nefakturujete —
      premiestnenie, nahradenie odberateľa a vrátenie idú do II. časti súhrnného výkazu. Faktúru do EÚ vystavíte, až keď si odberateľ tovar prevezme.
    </p>

    <p v-if="loading" class="muted">Načítavam…</p>
    <p v-else-if="!rows.length" class="muted">Zatiaľ žiadna zásielka v režime call-off stock.</p>
    <p v-else-if="!visible.length" class="muted">Hľadaniu nevyhovuje žiadny záznam.</p>
    <div v-else class="wrap">
      <table class="list">
        <thead>
          <tr>
            <th>Partner</th>
            <th class="hide-m">Tovar</th>
            <th class="hide-m">Odoslané</th>
            <th class="num hide-m">Hodnota</th>
            <th>Stav</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in visible" :key="r.id" tabindex="0" @click="open(r)" @keydown.enter="open(r)">
            <td>
              <div class="who">{{ buyerName(r) }}</div>
              <div class="sub">{{ buyerVat(r) }} · {{ sideShort(r.side) }}</div>
              <div class="sub show-m">{{ r.goods }}<template v-if="r.quantity"> · {{ r.quantity }}</template></div>
            </td>
            <td class="hide-m">{{ r.goods }}<div v-if="r.quantity" class="sub">{{ r.quantity }}</div></td>
            <td class="hide-m nowrap">{{ formatDate(r.sent) }}</td>
            <td class="num hide-m">{{ Number(r.value) ? formatAmount(r.value) : '' }}</td>
            <td :class="['state', r.status]">{{ statusText(r) }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <Dialog :visible="!!form" :header="form?.id ? 'Zásielka call-off stock' : 'Nová zásielka call-off stock'" modal :style="{ width: '44rem' }"
      :breakpoints="{ '760px': '96vw' }" @update:visible="(v) => !v && (form = null)">
      <form v-if="form" @submit.prevent="save">
        <p v-if="current && statusHint(current)" :class="['hintbar', current.status]">{{ statusHint(current) }}</p>
        <div class="form-grid">
          <FormField label="Moja úloha" :span="4" :error="errors.side">
            <Select v-model="form.side" :options="sideOptions" option-label="label" option-value="value" size="small" fluid :disabled="!canWrite" />
          </FormField>
          <FormField :label="out ? 'Odberateľ' : 'Dodávateľ'" :span="2" :error="errors.partner">
            <InputText v-model="form.partner" size="small" fluid :invalid="!!errors.partner" :disabled="!canWrite" />
          </FormField>
          <FormField label="IČ DPH" :span="2" :error="errors.vatId" hint="s kódom štátu, napr. CZ12345678">
            <InputText v-model="form.vatId" size="small" fluid :invalid="!!errors.vatId" :disabled="!canWrite" />
          </FormField>
          <FormField label="Odoslané" :span="2" :error="errors.sent">
            <DatePicker v-model="form.sent" date-format="d. m. yy" size="small" fluid :invalid="!!errors.sent" :disabled="!canWrite" />
          </FormField>
          <FormField label="Skončenie prepravy" :span="2" :error="errors.arrived" hint="od tohto dňa plynie 12 mesiacov">
            <DatePicker v-model="form.arrived" date-format="d. m. yy" size="small" fluid :invalid="!!errors.arrived" :disabled="!canWrite" />
          </FormField>
          <FormField label="Tovar" :span="4" :error="errors.goods">
            <InputText v-model="form.goods" size="small" fluid :invalid="!!errors.goods" :disabled="!canWrite" />
          </FormField>
          <FormField label="Množstvo" :span="2" :error="errors.quantity">
            <InputText v-model="form.quantity" size="small" fluid :disabled="!canWrite" />
          </FormField>
          <FormField label="Hodnota" :span="2" :error="errors.value">
            <InputNumber v-model="form.value" :min="0" :min-fraction-digits="2" locale="sk-SK" suffix=" €" size="small" fluid :disabled="!canWrite" />
          </FormField>
          <FormField label="Adresa skladu" :span="2" :error="errors.warehouse">
            <InputText v-model="form.warehouse" size="small" fluid :disabled="!canWrite" />
          </FormField>
          <FormField label="IČ DPH prevádzkovateľa skladu" :span="2" :error="errors.keeper" hint="ak sklad neprevádzkuje odberateľ">
            <InputText v-model="form.keeper" size="small" fluid :invalid="!!errors.keeper" :disabled="!canWrite" />
          </FormField>
        </div>

        <fieldset class="events" :disabled="!canWrite">
          <legend>Čo sa so zásielkou stalo</legend>
          <div class="form-grid">
            <FormField :label="out ? 'Odberateľ prevzal všetok tovar' : 'Prevzal som všetok tovar'" :span="2" :error="errors.suppliedOn"
              :hint="out ? 'dodanie do EÚ — vystavte faktúru' : 'nadobudnutie tovaru z EÚ — zapíšte prijatú faktúru'">
              <DatePicker v-model="form.suppliedOn" date-format="d. m. yy" size="small" fluid show-button-bar :invalid="!!errors.suppliedOn" />
            </FormField>
            <FormField :label="out ? 'Tovar sa vrátil na Slovensko' : 'Tovar sa vrátil dodávateľovi'" :span="2" :error="errors.returnedOn">
              <DatePicker v-model="form.returnedOn" date-format="d. m. yy" size="small" fluid show-button-bar :invalid="!!errors.returnedOn" />
            </FormField>
            <template v-if="out">
              <FormField label="Odberateľa nahradil iný" :span="4" :error="errors.replacedOn" hint="do 12 mesiacov, v tom istom štáte">
                <DatePicker v-model="form.replacedOn" date-format="d. m. yy" size="small" show-button-bar :invalid="!!errors.replacedOn" />
              </FormField>
              <template v-if="form.replacedOn">
                <FormField label="Nový odberateľ" :span="2" :error="errors.newPartner">
                  <InputText v-model="form.newPartner" size="small" fluid :invalid="!!errors.newPartner" />
                </FormField>
                <FormField label="IČ DPH nového odberateľa" :span="2" :error="errors.newVatId">
                  <InputText v-model="form.newVatId" size="small" fluid :invalid="!!errors.newVatId" />
                </FormField>
              </template>
            </template>
            <FormField label="Poznámka" :span="4" hint="napr. čiastočné odbery a čísla faktúr">
              <InputText v-model="form.note" size="small" fluid />
            </FormField>
          </div>
        </fieldset>

        <div v-if="canWrite" class="actions">
          <Button v-if="form.id" type="button" label="Zmazať" icon="pi pi-trash" size="small" severity="danger" text @click="remove" />
          <div class="spacer" />
          <Button type="submit" label="Uložiť" icon="pi pi-check" size="small" :loading="busy" />
        </div>
      </form>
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
  max-width: 85ch;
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
.list {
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
.num,
th.num {
  text-align: right;
  white-space: nowrap;
}
.nowrap {
  white-space: nowrap;
}
.who {
  font-weight: 600;
}
.sub {
  font-size: var(--fs-sm);
  color: var(--ink-soft);
}
.show-m {
  display: none;
}
.state.overdue,
.hintbar.overdue {
  color: var(--tone-overdue);
  font-weight: 600;
}
.state.soon {
  color: var(--tone-draft);
}
.state.supplied,
.state.returned {
  color: var(--ink-soft);
}
.hintbar {
  margin: 0 0 12px;
  padding: 8px 10px;
  background: var(--tone-draft-bg);
  font-size: var(--fs-sm);
}
.events {
  margin: 14px 0 0;
  padding: 10px 12px 12px;
  border: 1px solid var(--rule);
}
.events legend {
  padding: 0 6px;
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--ink-soft);
}
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
}
@media (max-width: 760px) {
  .page {
    padding: 10px 10px 20px;
  }
  .hide-m {
    display: none;
  }
  .show-m {
    display: block;
  }
  .search {
    flex: 1 1 100%;
  }
  .search :deep(input) {
    width: 100%;
  }
}
</style>
