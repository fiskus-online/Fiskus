<script setup>
// Mesačný výkaz dochádzky na tlač: jeden hárok A4 na zamestnanca s podpismi.
// ?id= vytlačí jedného zamestnanca, inak všetkých s dochádzkou v mesiaci.
// Odpracovaný čas a prestávky počíta server.
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from 'primevue/button'
import { api } from '../lib/api.js'
import { session } from '../lib/session.js'
import { addressLines } from '../lib/parties.js'
import { employeeName, periodLabel } from '../lib/payroll.js'
import { balance, clock, limitNotes, dayNote, extrasText, monthSheet, plannedShift, planSummary, printRows, rowAbsences, rowExtras, shortDate, weekday, workTimeLabel, workTimeOf } from '../lib/attendance.js'

const route = useRoute()
const router = useRouter()
const year = Number(route.query.rok)
const month = Number(route.query.mesiac)
const view = ref(null)
const error = ref('')
const company = computed(() => session.company ?? {})
const rows = computed(() => printRows(view.value?.rows, route.query.id))
const autoBreak = computed(() => !!view.value?.settings?.autoBreak)
onMounted(async () => {
  try {
    view.value = await api.attendance(session.companyId, year, month)
    document.title = `Výkaz dochádzky ${periodLabel(year, month)}`
  } catch (e) {
    error.value = e.fields?.[0]?.message ?? e.message
  }
})
const back = () => router.push({ path: '/dochadzka', query: { rok: year, mesiac: month } })
const print = () => window.print()
</script>

<template>
  <div class="print-root">
    <nav class="toolbar">
      <Button icon="pi pi-arrow-left" label="Späť" text size="small" @click="back" />
      <div class="spacer" />
      <span class="tip">V okne tlače zvoľte „Uložiť ako PDF“</span>
      <Button icon="pi pi-print" label="Tlačiť / PDF" size="small" :disabled="!rows.length" @click="print" />
    </nav>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-else-if="view && !rows.length" class="error">V mesiaci {{ periodLabel(year, month) }} nie je žiadna dochádzka.</p>

    <article v-for="r in rows" :key="r.employee.id" class="sheet">
      <header class="head">
        <div>
          <h1>Výkaz dochádzky</h1>
          <p class="period">{{ periodLabel(year, month) }}</p>
        </div>
        <div class="firm">
          <strong>{{ company.name }}</strong>
          <span>{{ addressLines(company).join(', ') }}</span>
          <span v-if="company.ico">IČO {{ company.ico }}</span>
        </div>
      </header>

      <dl class="who">
        <div>
          <dt>Zamestnanec</dt>
          <dd>{{ employeeName(r.employee) }}</dd>
        </div>
        <div v-if="r.employee.position">
          <dt>Pracovné zaradenie</dt>
          <dd>{{ r.employee.position }}</dd>
        </div>
      </dl>

      <table class="days">
        <thead>
          <tr>
            <th>Deň</th>
            <th class="num">Príchod</th>
            <th class="num">Odchod</th>
            <th class="num">Prestávky</th>
            <th class="num">Odpracované</th>
            <th class="note">Poznámka</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="d in monthSheet(r, year, month)" :key="d.date" :class="{ weekend: d.weekend }">
            <td class="date">{{ shortDate(d.date) }} <span class="wd">{{ weekday(d.date) }}</span></td>
            <td class="num">{{ d.day?.first }}</td>
            <td class="num">{{ d.day?.last }}</td>
            <td class="num">
              <template v-if="d.day && d.day.breaks + d.day.autoBreak">{{ clock(d.day.breaks + d.day.autoBreak) }}<span v-if="d.day.autoBreak"> A</span></template>
            </td>
            <td class="num strong">{{ d.day?.minutes ? clock(d.day.minutes) : '' }}</td>
            <td class="note">{{ [plannedShift(view.settings, r, d.date), extrasText(d.day), dayNote(d.day)].filter(Boolean).join('; ') }}</td>
          </tr>
        </tbody>
        <tfoot>
          <tr>
            <td colspan="4">Odpracované spolu ({{ r.workedDays }} {{ r.workedDays === 1 ? 'deň' : r.workedDays >= 2 && r.workedDays <= 4 ? 'dni' : 'dní' }})</td>
            <td class="num total">{{ clock(r.minutes) }}</td>
            <td />
          </tr>
          <tr v-if="r.fundMinutes" class="fund">
            <td colspan="4">Fond pracovného času</td>
            <td class="num">{{ clock(r.fundMinutes) }}</td>
            <td />
          </tr>
          <tr v-if="r.fundMinutes" class="fund">
            <td colspan="4">Rozdiel</td>
            <td class="num">{{ clock(balance(r)) }}</td>
            <td />
          </tr>
        </tfoot>
      </table>
      <p v-if="rowExtras(r).length" class="sums">
        <strong>Z odpracovaného času:</strong>
        <span v-for="x in rowExtras(r)" :key="x.label">{{ x.label.toLowerCase() }} {{ clock(x.minutes) }}</span>
      </p>
      <p v-if="rowAbsences(r).length" class="sums">
        <strong>Neprítomnosť:</strong>
        <span v-for="x in rowAbsences(r)" :key="x.kind">{{ x.label }} {{ clock(x.minutes) }}</span>
      </p>
      <p v-if="limitNotes(r).length" class="sums">
        <strong>Platené voľno:</strong>
        <span v-for="l in limitNotes(r)" :key="l.kind">{{ l.text }}</span>
      </p>
      <p v-if="planSummary(r)" class="sums">
        <strong>Oproti rozpisu zmien:</strong>
        <span>{{ planSummary(r) }}</span>
      </p>
      <p class="legend">
        Časy sú v hodinách a minútach. Zmena patrí dňu, v ktorom sa začala. Noc je čas od 22:00 do 6:00.
        <span v-if="r.fundMinutes && r.absenceMinutes">Rozdiel porovnáva odpracovaný čas s ospravedlnenou neprítomnosťou a fond.</span>
        <span v-if="workTimeLabel(workTimeOf(view?.settings, r.employee.id))">Pracovná doba {{ workTimeLabel(workTimeOf(view.settings, r.employee.id)) }}.</span>
        <span v-if="autoBreak">A = prestávka 30 minút odpočítaná pri zmene nad 6 hodín.</span>
      </p>
      <footer class="sign">
        <span>Dňa: ……………………</span>
        <span>Zamestnanec: ……………………………</span>
        <span>Zamestnávateľ: ……………………………</span>
      </footer>
    </article>
  </div>
</template>

<style scoped>
.print-root {
  min-height: 100%;
  background: #e9ecf0;
  padding: 0 0 40px;
}
.toolbar {
  position: sticky;
  top: 0;
  z-index: 2;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 16px;
  background: var(--sheet);
  border-bottom: 1px solid var(--rule);
}
.spacer {
  flex: 1;
}
.tip {
  font-size: var(--fs-sm);
  color: var(--ink-faint);
}
.error {
  text-align: center;
  color: var(--tone-overdue);
  padding: 40px;
}
.sheet {
  width: 210mm;
  max-width: 100%;
  min-height: 287mm;
  margin: 24px auto 0;
  padding: 11mm 14mm;
  background: #fff;
  color: #1d2633;
  font-size: 9pt;
  line-height: 1.3;
  box-shadow:
    0 1px 3px rgba(18, 24, 32, 0.12),
    0 8px 28px rgba(18, 24, 32, 0.08);
  break-after: page;
}
.head {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  border-bottom: 2px solid #1f3a5c;
  padding-bottom: 6px;
}
h1 {
  margin: 0;
  font-size: 15pt;
  color: #1f3a5c;
}
.period {
  margin: 0;
  font-size: 10.5pt;
}
.firm {
  display: flex;
  flex-direction: column;
  text-align: right;
  font-size: 8.5pt;
}
.who {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 32px;
  margin: 8px 0;
}
.who dt {
  font-size: 7.5pt;
  color: #4a5a6c;
}
.who dd {
  margin: 0;
  font-weight: 600;
}
.days {
  width: 100%;
  border-collapse: collapse;
  font-variant-numeric: tabular-nums;
}
.days th {
  font-size: 7.5pt;
  color: #4a5a6c;
  font-weight: 600;
  text-align: left;
  border-bottom: 1px solid #1f3a5c;
  padding: 3px 5px;
}
.days td {
  padding: 1.7px 5px;
  border-bottom: 1px solid #d5dbe2;
  vertical-align: top;
}
.days .num {
  text-align: right;
  white-space: nowrap;
  width: 5.2rem;
}
.date {
  white-space: nowrap;
  width: 4.6rem;
}
.wd {
  color: #4a5a6c;
}
.weekend td {
  background: #f1f4f7;
}
.strong {
  font-weight: 600;
}
.note {
  font-size: 8pt;
  color: #4a5a6c;
}
.days tfoot td {
  border-bottom: none;
  padding-top: 4px;
  font-weight: 600;
}
.days tfoot .fund td {
  font-weight: 400;
  padding-top: 1px;
}
.days tfoot .total {
  border-bottom: 3px double #1d2633;
}
.sums {
  margin: 5px 0 0;
  display: flex;
  flex-wrap: wrap;
  gap: 0 14px;
  font-variant-numeric: tabular-nums;
}
.legend span {
  margin-right: 0.3em;
}
.legend {
  margin: 8px 0 0;
  font-size: 8pt;
  color: #4a5a6c;
}
.sign {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px;
  margin-top: 10mm;
}
@media (max-width: 600px) {
  .tip {
    display: none;
  }
  .sheet {
    padding: 6mm 3mm;
    font-size: 8.5pt;
  }
  .head {
    flex-direction: column;
    gap: 4px;
  }
  .firm {
    text-align: left;
  }
  .days .num {
    width: auto;
  }
  .days td,
  .days th {
    padding-left: 3px;
    padding-right: 3px;
  }
  .date {
    width: auto;
  }
}
@media print {
  .print-root {
    background: none;
    padding: 0;
  }
  .toolbar {
    display: none;
  }
  /* okraje dáva strana tlače; bez vlastných okrajov sa mesiac zmestí na jednu A4 */
  .sheet {
    margin: 0;
    padding: 0;
    box-shadow: none;
    min-height: auto;
  }
  .sign {
    break-inside: avoid;
  }
}
</style>
