// Mzdy: číselníky, formulár zamestnanca a hľadanie. Všetky sumy (odvody,
// daň, čistá mzda, súčty) počíta server — tu sa iba zobrazujú.
import { matches, searchTerms } from './search.js'
import { formatAmount, formatDate, fromISODate, toISODate } from './format.js'

export const contracts = [
  { value: 'tpp', label: 'Pracovný pomer', short: 'PP' },
  { value: 'dopc', label: 'Dohoda o pracovnej činnosti', short: 'DoPČ' },
  { value: 'dovp', label: 'Dohoda o vykonaní práce', short: 'DoVP' },
  { value: 'dobps', label: 'Dohoda o brigádnickej práci študentov', short: 'DoBPŠ' },
]
export const contractLabel = (v) => contracts.find((c) => c.value === v)?.label ?? v
export const contractShort = (v) => contracts.find((c) => c.value === v)?.short ?? v

export const insurers = [
  { value: '25', label: 'VšZP (25)' },
  { value: '24', label: 'Dôvera (24)' },
  { value: '27', label: 'Union (27)' },
]
export const insurerLabel = (v) => insurers.find((i) => i.value === v)?.label ?? v

export const pensions = [
  { value: '', label: 'Bez dôchodku' },
  { value: 'old', label: 'Starobný (aj predčasný, výsluhový po dôchodkovom veku)' },
  { value: 'disabled', label: 'Invalidný nad 70 %' },
]

export const monthNames = ['január', 'február', 'marec', 'apríl', 'máj', 'jún', 'júl', 'august', 'september', 'október', 'november', 'december']

/** „Nová Jana, Ing.“ → zobrazované meno. */
export function employeeName(e) {
  return [e?.title, e?.firstName, e?.lastName].filter(Boolean).join(' ')
}

/** Dohoda: odvodová výnimka sa dá uplatniť (študent DoBPŠ, dôchodca na dohode). */
export function oopAllowed(e) {
  return e.contract === 'dobps' || (['dopc', 'dovp'].includes(e.contract) && !!e.pension)
}

/** Pracovný vzťah trvá v mesiaci RRRR-MM. */
export function activeIn(e, ym) {
  if (e.start && e.start.slice(0, 7) > ym) return false
  return !e.end || e.end.slice(0, 7) >= ym
}

/** Stav zamestnanca k mesiacu: aktívny, ukončený, nastúpi. */
export function employeeState(e, ym) {
  if (e.start && e.start.slice(0, 7) > ym) return { tone: 'draft', label: 'nastúpi' }
  if (e.end && e.end.slice(0, 7) < ym) return { tone: 'cancelled', label: 'ukončený' }
  return { tone: 'paid', label: 'pracuje' }
}

/** Hľadanie v zamestnancoch (bez diakritiky, viac slov). */
export function filterEmployees(list, { search = '', all = true, ym = '' } = {}) {
  const terms = searchTerms(search)
  return list.filter(
    (e) =>
      (all || activeIn(e, ym)) &&
      matches(terms, [employeeName(e), e.position, contractLabel(e.contract), contractShort(e.contract), insurerLabel(e.insurer), e.city, e.email]),
  )
}

const amt = (v) => (Number(v) ? String(v).replace('.', ',') : '')
const num = (v) => String(v ?? '').replace(/\s/g, '').replace(',', '.') || '0'

export function newEmployee(today = new Date()) {
  const y = today.getFullYear()
  const m = String(today.getMonth() + 1).padStart(2, '0')
  return {
    id: 0, firstName: '', lastName: '', title: '', rc: '', street: '', city: '', zip: '', iban: '', email: '', insurer: '25',
    contract: 'tpp', regular: true, start: `${y}-${m}-01`, end: '', position: '', hourly: false, wage: '', hours: '40',
    nczd: true, bonus: false, children: [], pension: '', ztp: false, oop: false, careFrom: '', careTo: '', note: '',
  }
}

/** Zamestnanec z API → formulár (sumy s desatinnou čiarkou). */
export function employeeToForm(e) {
  return { ...e, wage: amt(e.wage), hours: amt(e.hours), leaveWeeks: e.leaveWeeks || null, children: (e.children ?? []).map((c) => ({ ...c, months: [...(c.months ?? Array(12).fill(false))] })) }
}

/** Formulár → API. */
export function employeeFromForm(f) {
  return {
    ...f,
    wage: num(f.wage),
    hours: num(f.hours),
    regular: f.contract === 'tpp' ? true : !!f.regular,
    oop: oopAllowed(f) ? !!f.oop : false,
    childCare: f.contract === 'tpp' ? !!f.childCare : false,
    careFrom: f.contract === 'tpp' ? f.careFrom || '' : '',
    careTo: f.contract === 'tpp' && f.careFrom ? f.careTo || '' : '',
    leaveWeeks: f.contract === 'tpp' ? Number(f.leaveWeeks) || 0 : 0,
    children: f.bonus ? f.children : [],
  }
}

/** Suma so 4 desatinnými miestami (priemerný zárobok, DVZ zo servera). */
export function dec4(v) {
  const [w, f = ''] = String(v ?? '0').split('.')
  return `${w},${(f + '0000').slice(0, 4)}`
}

/** Vstupy mesiaca z výplatnej listiny → formulár. */
export function inputToForm(i) {
  return {
    employeeId: i.employeeId, hours: amt(i.hours), base: amt(i.base), extra: amt(i.extra), surcharges: amt(i.surcharges), leave: amt(i.leave), sickPay: amt(i.sickPay),
    deduction: amt(i.deduction), note: i.note ?? '', leaveHours: amt(i.leaveHours), obstacleHours: amt(i.obstacleHours), downtimeHours: amt(i.downtimeHours), downtimeFrom: i.downtimeFrom ? fromISODate(i.downtimeFrom) : null, downtimeTo: i.downtimeTo ? fromISODate(i.downtimeTo) : null, overtimeHours: amt(i.overtimeHours), overtimeCompHours: amt(i.overtimeCompHours), compTakenHours: amt(i.compTakenHours), avgHourly: amt(i.avgHourly), dvz: amt(i.dvz),
    sick: (i.sick ?? []).map((s) => ({ start: s.start ? fromISODate(s.start) : null, end: s.end ? fromISODate(s.end) : null })),
  }
}

export function inputFromForm(f) {
  return {
    employeeId: f.employeeId, hours: num(f.hours), base: num(f.base), extra: num(f.extra), surcharges: num(f.surcharges), leave: num(f.leave), sickPay: num(f.sickPay),
    deduction: num(f.deduction), note: f.note, leaveHours: num(f.leaveHours), obstacleHours: num(f.obstacleHours), downtimeHours: num(f.downtimeHours), downtimeFrom: f.downtimeFrom ? toISODate(f.downtimeFrom) : '', downtimeTo: f.downtimeTo ? toISODate(f.downtimeTo) : '', overtimeHours: num(f.overtimeHours), overtimeCompHours: num(f.overtimeCompHours), compTakenHours: num(f.compTakenHours), avgHourly: num(f.avgHourly), dvz: num(f.dvz),
    sick: (f.sick ?? []).filter((s) => s.start || s.end).map((s) => ({ start: s.start ? toISODate(s.start) : '', end: s.end ? toISODate(s.end) : '' })),
  }
}

/** Názov mesiaca: „marec 2026“. */
export const periodLabel = (year, month) => `${monthNames[month - 1]} ${year}`

/** Predchádzajúci / nasledujúci mesiac. */
export function shiftMonth(year, month, d) {
  const t = year * 12 + (month - 1) + d
  return { year: Math.floor(t / 12), month: (t % 12) + 1 }
}

const pairLabels = {
  '521/331': 'Hrubé mzdy',
  '527/331': 'Náhrada príjmu pri PN',
  '524/336': 'Poistné zamestnávateľa',
  '331/336': 'Poistné zamestnancov',
  '331/342': 'Preddavok na daň',
  '342/331': 'Daňový bonus vyplatený zamestnávateľom',
  '331/379': 'Zrážky zo mzdy',
}

/** Riadky dokladu miezd zo servera (MD, D, MD, D …) → dvojice na zobrazenie. */
export function postingPairs(lines = []) {
  const out = []
  for (let i = 0; i + 1 < lines.length; i += 2) {
    const md = lines[i].account
    const d = lines[i + 1].account
    out.push({ md, d, amount: lines[i].debit, label: pairLabels[`${md}/${d}`] ?? '' })
  }
  return out
}

/** Súčet vybraných úhrad v eurách (sumy sú hotové zo servera; sčíta sa v centoch). */
export function payTotal(payments = [], keys = []) {
  const set = new Set(keys)
  const cents = payments.filter((p) => set.has(p.key)).reduce((a, p) => a + Math.round(Number(p.amount) * 100), 0)
  return (cents / 100).toFixed(2)
}

/** Predvolene vybrané úhrady: všetky bez problému. */
export const payDefault = (payments = []) => payments.filter((p) => !p.problem).map((p) => p.key)

/** Platobné údaje → formulár so všetkými poisťovňami. */
export function paySettingsForm(s = {}, codes = ['24', '25', '27']) {
  const health = {}
  for (const c of codes) health[c] = { iban: s.health?.[c]?.iban ?? '', vs: s.health?.[c]?.vs ?? '' }
  return { socialIban: s.socialIban ?? '', socialVs: s.socialVs ?? '', taxOud: s.taxOud ?? '', payDay: s.payDay || null, contactFirst: s.contactFirst ?? '', contactLast: s.contactLast ?? '', contactPhone: s.contactPhone ?? '', contactEmail: s.contactEmail ?? '', refundIban: s.refundIban ?? '', health }
}

/** Ročné zúčtovanie: hľadanie a filter „iba žiadosti“. */
export function filterSettlements(list = [], { search = '', requested = false } = {}) {
  const terms = searchTerms(search)
  return list.filter((r) => (!requested || r.request?.requested) && matches(terms, [employeeName(r.employee), r.employee.position]))
}

/** Dochádzka zamestnanca vo mzdách (view.attendance zo servera) → text a či sa dá prevziať. */
export function attendanceNote(att) {
  if (!att) return null
  const hours = `${String(att.hours).replace('.', ',')} h${Number(att.tripHours) > 0 ? ` (z toho služobná cesta ${String(att.tripHours).replace('.', ',')} h)` : ''}`
  if (att.problems) return { text: `Z dochádzky ${hours} — ${att.problems === 1 ? '1 deň treba' : `${att.problems} dni treba`} skontrolovať`, usable: false }
  if (att.open) return { text: `Z dochádzky ${hours} — zmena ešte trvá`, usable: false }
  return { text: `Z dochádzky ${hours}`, usable: true }
}

/** Dá sa z dochádzky niečo prevziať? Hodiny pri hodinovej mzde, zvýhodnenia a dovolenka pri každom. */
export function hasAttendanceHours(rows = [], attendance = {}, compPayNow = false) {
  return rows.some((r) => {
    const at = attendance?.[r.employee.id]
    return (
      !!at &&
      (r.employee.hourly ||
        Number(at.surcharge?.total) > 0 ||
        Number(r.input?.surcharges) > 0 ||
        Number(at.leaveHours) > 0 ||
        at.sick?.length > 0 ||
        (compPayNow && !r.employee.hourly && !isAgreement(r.employee.contract) && Number(at.compHours) > 0) ||
        (Number(at.paidHours) > 0 && !isAgreement(r.employee.contract)))
    )
  })
}

const surchargeKinds = [
  ['night', 'noc'],
  ['saturday', 'sobota'],
  ['sunday', 'nedeľa'],
  ['holiday', 'sviatok'],
]

/** Mzdové zvýhodnenia z dochádzky (hodiny a sumy zo servera) → riadky na zobrazenie a suma spolu. */
export function surchargeLines(att) {
  if (!att?.surcharge || !att.extra) return { lines: [], total: '0' }
  const lines = surchargeKinds
    .filter(([k]) => Number(att.extra[k]) > 0)
    .map(([k, label]) => ({ label, hours: String(att.extra[k]).replace('.', ','), amount: att.surcharge[k] }))
  return { lines, total: att.surcharge.total ?? '0' }
}

/** „noc 6,00 h = 12,62 €, sviatok 8,00 h = 80,31 €“ */
export function surchargeText(att) {
  return surchargeLines(att)
    .lines.map((l) => `${l.label} ${l.hours} h = ${formatAmount(l.amount)} €`)
    .join(', ')
}

/** Zdravotné poisťovne zamestnancov na výplatnej listine (kódy, zoradené). */
export function healthInsurersOf(rows = []) {
  return [...new Set(rows.map((r) => r.employee.insurer).filter(Boolean))].sort()
}

/** Dovolenky: hľadanie podľa mena a funkcie. */
export function filterLeaves(list = [], search = '') {
  const terms = searchTerms(search)
  return list.filter((r) => matches(terms, [employeeName(r.employee), r.employee.position]))
}

const leaveKinds = { rok: 'za kalendárny rok', pomerna: 'pomerná časť', odprac: 'za odpracované dni', bez: 'bez nároku' }
/** Druh nároku na dovolenku. */
export const leaveKindLabel = (k) => leaveKinds[k] ?? k

/** Dni dovolenky zo servera (0,5 dňa): „12,5“, nula prázdna. */
export function leaveDays(v) {
  const n = Number(v)
  if (!n) return '0'
  return String(Math.round(n * 100) / 100).replace('.', ',')
}

/** „4 týždne“, „5 týždňov“. */
export function weeksLabel(n) {
  if (n === 1) return '1 týždeň'
  if (n >= 2 && n <= 4) return `${n} týždne`
  return `${n} týždňov`
}

/** Ručný prenos a poznámka → formulár a späť. */
export const leaveToForm = (s = {}) => ({
  carrySet: !!s.carrySet,
  carry: s.carrySet ? leaveDays(s.carry) : '',
  note: s.note ?? '',
  cut: !!s.cut,
  missedSet: !!s.missedSet,
  missed: s.missedSet ? String(s.missed ?? 0) : '',
  unexcused: Number(s.unexcused) ? leaveDays(s.unexcused) : '',
  unexcusedRate: s.unexcusedRate || 1,
})
export const leaveFromForm = (f) => ({
  carrySet: !!f.carrySet,
  carry: f.carrySet ? num(f.carry) : '0',
  note: f.note ?? '',
  cut: !!f.cut,
  missedSet: !!(f.cut && f.missedSet),
  missed: f.cut && f.missedSet ? Math.trunc(Number(num(f.missed))) || 0 : 0,
  unexcused: num(f.unexcused),
  unexcusedRate: Number(num(f.unexcused)) ? Number(f.unexcusedRate) || 1 : 0,
})

/** Text výsledku ročného zúčtovania (suma zo servera: + zrazí, − vráti). */
export function settlementOutcome(result) {
  const v = Number(result)
  if (v > 0) return 'nedoplatok — zrazí zo mzdy'
  if (v < 0) return 'preplatok — vráti vo mzde'
  return 'bez rozdielu'
}

/** Žiadosť o ročné zúčtovanie → formulár a späť (sumy ako text). */
export function settlementToForm(r = {}) {
  return {
    requested: !!r.requested,
    dds: r.dds ?? '',
    spouse: !!r.spouse,
    spouseMonths: r.spouse?.months ?? 12,
    spouseIncome: r.spouse?.ownIncome ?? '',
    spouseName: r.spouse?.name ?? '',
    otherIncome: r.otherIncome ?? '',
    otherSocial: r.otherSocial ?? '',
    otherHealth: r.otherHealth ?? '',
    otherPrepaid: r.otherPrepaid ?? '',
    otherBonus: r.otherBonus ?? '',
    date: r.date ?? '',
    settleMonth: r.settleMonth ?? '',
  }
}

export function settlementFromForm(f) {
  const n = (v) => (v === '' || v == null ? '0' : String(v).replace(',', '.').replace(/\s/g, ''))
  return {
    requested: f.requested,
    dds: n(f.dds),
    spouse: f.spouse ? { name: f.spouseName, months: Number(f.spouseMonths) || 0, ownIncome: n(f.spouseIncome) } : null,
    otherIncome: n(f.otherIncome),
    otherSocial: n(f.otherSocial),
    otherHealth: n(f.otherHealth),
    otherPrepaid: n(f.otherPrepaid),
    otherBonus: n(f.otherBonus),
    date: f.date || '',
    settleMonth: f.settleMonth || '',
  }
}

/** Riadky tlačiva ročného zúčtovania (kód, text) v poradí. */
export const settlementLines = [
  ['01', 'Úhrn zdaniteľných príjmov zo závislej činnosti'],
  ['01a', 'z toho príjmy z dohôd'],
  ['02', 'Úhrn poistného zamestnanca'],
  ['02a', 'z toho sociálne poistenie'],
  ['02b', 'z toho zdravotné poistenie'],
  ['03', 'Základ dane (r. 01 − r. 02)'],
  ['04a', 'Nezdaniteľná časť na daňovníka'],
  ['04b', 'Nezdaniteľná časť na manžela/manželku'],
  ['04c', 'Príspevky na doplnkové dôchodkové sporenie'],
  ['04', 'Nezdaniteľné časti spolu'],
  ['05', 'Zdaniteľná mzda (r. 03 − r. 04)'],
  ['06', 'Daň podľa § 15'],
  ['09', 'Nárok na daňový bonus'],
  ['10', 'Daňový bonus vyplatený zamestnávateľom'],
  ['11', 'Daňový bonus na vyplatenie (r. 09 − r. 10 > 0)'],
  ['13', 'Daňový bonus na vybratie (r. 09 − r. 10 < 0)'],
  ['14', 'Daň znížená o daňový bonus'],
  ['18', 'Úhrn zrazených preddavkov na daň'],
  ['19', 'Nedoplatok dane (r. 06 − r. 18 > 0)'],
  ['20', 'Preplatok dane (r. 06 − r. 18 < 0)'],
  ['22', 'Zamestnávateľ zrazí (+) alebo vráti (−)'],
]

/** Riadky II. oddielu potvrdenia o zdaniteľných príjmoch (vzor POT395v26), ktoré Fiškus vypĺňa. */
export const certificateLines = [
  ['01', 'Úhrn vyplatených zdaniteľných príjmov zo závislej činnosti (§ 5 zákona), okrem príjmov, z ktorých sa daň vyberá zrážkou podľa § 43 zákona'],
  ['01a', 'úhrn príjmov plynúcich na základe dohôd o prácach vykonávaných mimo pracovného pomeru'],
  ['02', 'Poistné a príspevky celkom (r. 02a + r. 02b + r. 02c)'],
  ['02a', 'úhrn poistného na sociálne poistenie (zabezpečenie)'],
  ['02b', 'úhrn poistného na zdravotné poistenie'],
  ['03', 'Čiastkový základ dane (r. 01 − r. 02)'],
  ['04', 'Úhrn preddavkov na daň zrazených podľa § 35 zákona (bez uplatnenia daňového bonusu)'],
  ['11', 'Nezdaniteľná časť základu dane na daňovníka, na ktorú zamestnávateľ prihliadol'],
]

/** Mriežka 12 mesiacov (r. 13, r. 14): true pre mesiace v zozname. */
export function monthGrid(months = []) {
  const set = new Set(months)
  return Array.from({ length: 12 }, (_, i) => set.has(i + 1))
}

/** Riadky ročného zúčtovania na výplatnej páske (znamienko podľa vplyvu na čistú mzdu; sumy zo servera). */
export function settleLines(result = {}) {
  const out = []
  const abs = (v) => String(v).replace(/^-/, '')
  const neg = (v) => String(v).startsWith('-')
  const tax = result.settleTax
  if (tax && Number(tax)) {
    out.push(neg(tax) ? { label: 'Ročné zúčtovanie — preplatok dane', sign: '+', amount: abs(tax) } : { label: 'Ročné zúčtovanie — nedoplatok dane', sign: '−', amount: tax })
  }
  const bonus = result.settleBonus
  if (bonus && Number(bonus)) {
    out.push(neg(bonus) ? { label: 'Ročné zúčtovanie — vrátenie bonusu', sign: '−', amount: abs(bonus) } : { label: 'Ročné zúčtovanie — doplatok bonusu', sign: '+', amount: bonus })
  }
  return out
}

/** Mesiace, v ktorých možno vyrovnať ročné zúčtovanie za rok (január až apríl nasledujúceho roka). */
export function settleMonthOptions(year) {
  const y = year + 1
  return [{ label: 'ručne (mimo miezd)', value: '' }, ...[1, 2, 3, 4].map((m) => ({ label: `mzda za ${monthNames[m - 1]} ${y}`, value: `${y}-0${m}` }))]
}

const hoursText = (v) => `${String(v).replace('.', ',')} h`

/** Dovolenka zapísaná v dochádzke: text a hodnota do poľa hodín dovolenky; bez dovolenky null. */
export function attendanceLeave(att) {
  if (!(Number(att?.leaveHours) > 0)) return null
  return { text: `Dovolenka v dochádzke ${hoursText(att.leaveHours)}`, value: String(att.leaveHours).replace('.', ',') }
}

/** PN z dochádzky, ktorú treba vo mzdách zadať ručne; inak ''. */
export function attendanceManual(att) {
  if (att?.sick?.length) return ''
  return Number(att?.sickHours) > 0 ? `V dochádzke je aj PN ${hoursText(att.sickHours)} — zadajte PN nižšie ručne` : ''
}

/** „5. 10. 2026 – 9. 10. 2026“, jeden deň „7. 10. 2026“, bez konca „od 20. 10. 2026 (trvá)“. */
export function sickSpellText(s) {
  if (!s?.end) return `od ${formatDate(s?.start)} (trvá)`
  return s.end === s.start ? formatDate(s.start) : `${formatDate(s.start)} – ${formatDate(s.end)}`
}

/** Riadok „PN v dochádzke: …“ v detaile zamestnanca; null, ak dochádzka obdobia PN nemá. */
export function attendanceSick(att) {
  if (!att?.sick?.length) return null
  return { text: `PN v dochádzke: ${att.sick.map(sickSpellText).join(', ')}`, spells: att.sick }
}

/**
 * Doplní do formulára PN z dochádzky, ktoré v ňom ešte nie sú (podľa prvého dňa).
 * Zadané PN nemení — koniec mohol byť upravený podľa potvrdenia o PN.
 */
export function addSickSpells(formSick = [], spells = []) {
  const have = new Set(formSick.filter((s) => s.start).map((s) => toISODate(s.start)))
  const add = spells.filter((s) => !have.has(s.start)).map((s) => ({ start: fromISODate(s.start), end: s.end ? fromISODate(s.end) : null }))
  return [...formSick.filter((s) => s.start || s.end), ...add].sort((a, b) => (a.start ?? 0) - (b.start ?? 0))
}

/**
 * Lekár a sprevádzanie z dochádzky: text a hodnota do poľa prekážok v práci.
 * Pri dohode náhrada mzdy nepatrí — iba text bez hodnoty. Bez záznamu null.
 */
export function attendanceObstacle(att, employee) {
  if (!(Number(att?.paidHours) > 0)) {
    // celé voľno v mesiaci je nad ročný limit: nie je čo prevziať, ale treba to vidieť
    return Number(att?.unpaidHours) > 0
      ? { text: `Lekár a sprevádzanie v dochádzke ${hoursText(att.unpaidHours)} — nad ročný limit, bez náhrady mzdy`, value: '' }
      : null
  }
  const text = `Lekár a sprevádzanie v dochádzke ${hoursText(att.paidHours)}`
  if (isAgreement(employee?.contract)) return { text: `${text} — pri dohode bez náhrady mzdy`, value: '' }
  const over = Number(att.unpaidHours) > 0 ? `; ďalších ${hoursText(att.unpaidHours)} je nad ročný limit — bez náhrady mzdy` : ''
  return { text: text + over, value: String(att.paidHours).replace('.', ',') }
}

/** Čas nad fond z dochádzky ako návrh hodín nadčasu (mesačná mzda); bez neho null. */
export function attendanceOvertime(att, employee) {
  if (employee?.hourly || !(Number(att?.overHours) > 0)) return null
  return { text: `V dochádzke je ${hoursText(att.overHours)} nad fond pracovného času`, value: String(att.overHours).replace('.', ',') }
}

/** Dohoda (DoPČ, DoVP, DoBPŠ): práca nadčas sa pri nej nevykonáva. */
export const isAgreement = (contract) => ['dopc', 'dovp', 'dobps'].includes(contract)

// ----- sadzby mzdových zvýhodnení firmy -----

/** Polia dialógu sadzieb v poradí, v akom sa zobrazujú. */
export const rateFields = [
  ['night', 'Nočná práca', 'z minimálnej mzdy za hodinu'],
  ['saturday', 'Sobota', 'z minimálnej mzdy za hodinu'],
  ['sunday', 'Nedeľa', 'z minimálnej mzdy za hodinu'],
  ['overtime', 'Nadčas', 'z priemerného zárobku'],
]

/** Sadzby zo servera → formulár (reťazce). */
export function ratesToForm(rv = {}) {
  const r = rv.rates ?? {}
  return {
    ...Object.fromEntries(rateFields.map(([k]) => [k, r[k] ? String(r[k]) : ''])),
    compPayNow: !!rv.comp?.payNow,
    compMonths: rv.comp?.months ? String(rv.comp.months) : '',
    overtimeAvgFund: !!rv.rules?.overtimeAvgFund,
    roundNearest: !!rv.rules?.roundNearest,
    doctorDays: rv.rules?.doctorDays ? String(rv.rules.doctorDays) : '',
    escortDays: rv.rules?.escortDays ? String(rv.rules.escortDays) : '',
    downtimePercent: rv.rules?.downtimePercent ? String(rv.rules.downtimePercent) : '',
  }
}

/** Z čoho sa pri mesačnej mzde počíta mzda za hodinu nadčasu. */
export const overtimeFundOptions = [
  { value: false, label: 'z fondu pracovného času mesiaca' },
  { value: true, label: 'z priemerného fondu (týždenný čas × 52 / 12)' },
]

/** Zaokrúhlenie mzdových zvýhodnení na centy. */
export const roundOptions = [
  { value: false, label: 'nahor — v prospech zamestnanca' },
  { value: true, label: 'matematicky' },
]

/** Voľby, kedy sa pri mesačnej mzde vyplatí mzda za nadčas kompenzovaný voľnom. */
export const compPayOptions = [
  { value: false, label: 'pri čerpaní voľna — mesačná mzda sa vtedy nekráti' },
  { value: true, label: 'v mesiaci nadčasu — čerpané voľno je bez mzdy' },
]

/** Formulár → telo požiadavky; prázdne pole je 0 (zákonná sadzba), nečíslo ostáva na chybu servera. */
export function ratesFromForm(f = {}) {
  const int = (v) => {
    const t = String(v ?? '').trim().replace('%', '').trim()
    if (!t) return 0
    return /^\d{1,4}$/.test(t) ? Number(t) : -1
  }
  return {
    ...Object.fromEntries(rateFields.map(([k]) => [k, int(f[k])])),
    comp: { payNow: !!f.compPayNow, months: int(f.compMonths) },
    rules: { overtimeAvgFund: !!f.overtimeAvgFund, roundNearest: !!f.roundNearest, doctorDays: int(f.doctorDays), escortDays: int(f.escortDays), downtimePercent: int(f.downtimePercent) },
  }
}

/** Nápoveda pod poľom: „zákon 40 %, najmenej 35 %“ alebo „zákon najmenej 25 %“. */
export function rateHint(rv = {}, key) {
  const d = rv.default?.[key]
  const min = rv.min?.[key]
  if (!d) return ''
  return min && min < d ? `zákon ${d} %, pri pravidelnej práci najmenej ${min} %` : `zákon najmenej ${d} %`
}

/** „noc 50 %, nadčas 35 %“ — iba sadzby, ktoré sa líšia od zákonných; prázdne pri zákonných. */
export function ratesSummary(rv = {}) {
  if (!rv.custom) return ''
  const short = { night: 'noc', saturday: 'sobota', sunday: 'nedeľa', overtime: 'nadčas' }
  return rateFields
    .filter(([k]) => rv.rates?.[k] !== rv.default?.[k])
    .map(([k]) => `${short[k]} ${rv.rates[k]} %`)
    .join(', ')
}

/** Sadzba zvýhodnenia za nadčas na páske; staršie uzavreté mesiace ju nemajú uloženú (25 %). */
export function overtimePercent(result = {}) {
  return result.overtimePercent || 25
}

// ----- náhradné voľno za nadčas -----

/** „január 2027“ z „2027-01“. */
function ymLabel(ym) {
  const [y, m] = String(ym).split('-').map(Number)
  return periodLabel(y, m)
}

/**
 * Riadok o náhradnom voľne za nadčas v detaile zamestnanca; null, ak žiadne nemá.
 * warn = časť je po lehote 4 mesiacov a patrí za ňu zvýhodnenie.
 */
export function compTimeNote(comp) {
  if (!comp) return null
  const base = `Náhradné voľno za nadčas: nárok ${hoursText(comp.earned)}, čerpané ${hoursText(comp.taken)}`
  if (!(Number(comp.left) > 0)) return { text: `${base} — vyčerpané`, warn: false }
  if (Number(comp.overdue) > 0) {
    return { text: `${base}, ostáva ${hoursText(comp.left)} — z toho ${hoursText(comp.overdue)} po lehote ${monthsText(comp.months)}, patrí za ne zvýhodnenie`, warn: true }
  }
  return { text: `${base}, ostáva ${hoursText(comp.left)}${comp.due ? ` — vyčerpať do konca mesiaca ${ymLabel(comp.due)}` : ''}`, warn: false }
}

/** „4 mesiacov“, „1 mesiaca“ — lehota v 2. páde; bez údaja zákonné 4 mesiace. */
export function monthsText(n) {
  const m = Number(n) || 4
  return `${m} ${m === 1 ? 'mesiaca' : 'mesiacov'}`
}

/** Hodiny nadčasu so mzdou na páske; staršie mesiace ich nemajú uložené (všetky hodiny nadčasu). */
export function overtimePaidHours(row = {}) {
  return Number(row.result?.overtimePaidHours) > 0 ? row.result.overtimePaidHours : row.input?.overtimeHours
}

/** Text po stiahnutí mesačného prehľadu pre daňový úrad: kam s ním a hlavné sumy. */
export function prehladToast(name, t) {
  const parts = [`preddavky ${formatAmount(t.r01)} €`]
  if (Number(t.a)) parts.push(`daňový bonus ${formatAmount(t.a)} €`)
  if (Number(t.c)) {
    const how = Number(t.refund)
      ? 'o poukázanie na váš účet žiada III. časť prehľadu'
      : 'o vrátenie požiadajte v III. časti na portáli, alebo zadajte účet na vrátenie bonusu v Platobných údajoch'
    parts.push(`z toho ${formatAmount(t.c)} € z vlastných prostriedkov — ${how}`)
  }
  parts.push(`odvod ${formatAmount(t.r08)} €`)
  return `${name} načítajte na portáli finančnej správy (formulár PREHLADv26). ${parts.join(', ')}.`
}

/** Vylúčená doba (starostlivosť o dieťa) pri zamestnancovi: „od 26. 10. 2026, trvá“. */
export function careText(e) {
  if (!e?.careFrom) return ''
  return `od ${formatDate(e.careFrom)}${e.careTo ? ` do ${formatDate(e.careTo)}` : ', trvá'}`
}

/**
 * Riadky I. a III. časti ročného hlásenia o vyúčtovaní dane na kontrolu.
 * Sumy sú hotové zo servera; nulové riadky bonusu a rozdielu sa vynechajú.
 */
export function annualReportLines(t) {
  if (!t) return []
  const rows = [
    ['0', 'Zúčtované a vyplatené zdaniteľné príjmy', t.r00, true],
    ['1', 'Zrazené preddavky na daň', t.r01, true],
    ['2', 'Z ročného zúčtovania za minulý rok (+ nedoplatky, − preplatky)', t.r02],
    ['4', 'Daň (r. 1 + r. 2)', t.r04, true],
    ['5', 'Daňový bonus (− vyplatený, + vybratý)', t.r05],
    ['8', 'Odvodová povinnosť (r. 4 + r. 5)', t.r08, true],
    ['9', 'Odvedené preddavky za celý rok', t.r09, true],
    ['10', 'Daňový preplatok', t.r10],
    ['11', 'Daňový nedoplatok', t.r11],
    ['A', 'Daňový bonus vyplatený spolu', t.a],
    ['B', 'z toho z úhrnu zrazených preddavkov', t.b],
    ['C', 'z toho z prostriedkov zamestnávateľa', t.c],
  ]
  return rows
    .filter(([, , v, always]) => always || Number(v))
    .map(([row, label, v]) => ({ row, label, amount: formatAmount(v), strong: row === '8' || row === '10' || row === '11' }))
}

/** Súhrn pod hlásením: koľko zamestnancov ide do IV. a V. časti a kedy bolo ročné zúčtovanie. */
export function annualReportSummary(v) {
  if (!v) return ''
  const parts = [`IV. časť (bez ročného zúčtovania): ${v.partIV}`, `V. časť (s ročným zúčtovaním): ${v.partV}`]
  if (v.settledOn) parts.push(`ročné zúčtovanie vykonané ${formatDate(v.settledOn)}`)
  return `Zamestnanci — ${parts.join(', ')}.`
}

/** Text po stiahnutí ročného hlásenia: kam s ním a hlavné sumy. */
export function hlasenieToast(name, v) {
  const t = v.report
  const parts = [`odvodová povinnosť ${formatAmount(t.r08)} €`, `odvedené ${formatAmount(t.r09)} €`]
  if (Number(t.r10)) parts.push(`preplatok ${formatAmount(String(t.r10).replace('-', ''))} €`)
  if (Number(t.r11)) parts.push(`nedoplatok ${formatAmount(t.r11)} €`)
  return `${name} načítajte na portáli finančnej správy (formulár HLASENIEv23) do ${formatDate(v.deadline)}. ${parts.join(', ')}.`
}
