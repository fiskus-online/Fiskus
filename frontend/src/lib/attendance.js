// Dochádzka: zobrazenie údajov zo servera (zmeny a odpracovaný čas počíta server).
import { matches, searchTerms } from './search.js'
import { employeeName } from './payroll.js'

export const kindLabels = { in: 'Príchod', out: 'Odchod', break: 'Prestávka', back: 'Koniec prestávky' }
export const kindLabel = (k) => kindLabels[k] ?? k
export const kindOptions = Object.entries(kindLabels).map(([value, label]) => ({ value, label }))

/** Minúty ako h:mm (záporné s mínusom). */
export function clock(minutes) {
  const n = Math.abs(Math.trunc(Number(minutes) || 0))
  return `${minutes < 0 ? '−' : ''}${Math.floor(n / 60)}:${String(n % 60).padStart(2, '0')}`
}

/** Čas udalosti „RRRR-MM-DDThh:mm“ → „hh:mm“. */
export const timeOf = (at) => String(at ?? '').slice(11, 16)

/** Dátum udalosti → „1. 12.“ */
export function shortDate(iso) {
  const [, m, d] = String(iso ?? '').slice(0, 10).split('-')
  return d ? `${Number(d)}. ${Number(m)}.` : ''
}

const weekdays = ['ne', 'po', 'ut', 'st', 'št', 'pi', 'so']
/** Deň v týždni z dátumu RRRR-MM-DD. */
export function weekday(iso) {
  const [y, m, d] = String(iso).split('-').map(Number)
  return weekdays[new Date(y, m - 1, d).getDay()]
}

/** Stav zamestnanca: text a tón značky. */
export function stateInfo(state, since) {
  const t = timeOf(since)
  if (state === 'in') return { label: t ? `v práci od ${t}` : 'v práci', tone: 'paid' }
  if (state === 'break') return { label: t ? `prestávka od ${t}` : 'prestávka', tone: 'draft' }
  return { label: 'mimo práce', tone: 'muted' }
}

/** Udalosti, ktoré môžu v stave nasledovať (rovnaké pravidlo ako na serveri). */
export function nextKinds(state) {
  if (state === 'in') return ['break', 'out']
  if (state === 'break') return ['back', 'out']
  return ['in']
}

/** Rozdiel odpracovaného času s ospravedlnenou neprítomnosťou a fondu; bez fondu null. */
export const balance = (row) => (row.fundMinutes ? row.minutes + (row.absenceMinutes || 0) - row.fundMinutes : null)

export function filterAttendance(rows = [], search = '') {
  const terms = searchTerms(search)
  return rows.filter((r) => matches(terms, [employeeName(r.employee), r.employee.position]))
}

/** Nová udalosť pre formulár (dnešok alebo deň mesiaca). */
export function newEvent(employeeId, date, kind = 'in') {
  return { id: 0, employeeId, date, time: '', kind, note: '' }
}

export function eventToForm(e) {
  return { id: e.id, employeeId: e.employeeId, date: e.at.slice(0, 10), time: e.at.slice(11, 16), kind: e.kind, note: e.note ?? '' }
}

/** „7.5“, „758“, „7:58“ → „07:58“; neplatné → ''. */
export function normalTime(s) {
  const t = String(s ?? '').trim().replace(/[.,\s]/g, ':')
  let h, m
  if (/^\d{1,2}$/.test(t)) [h, m] = [Number(t), 0]
  else if (/^\d{3,4}$/.test(t)) [h, m] = [Number(t.slice(0, -2)), Number(t.slice(-2))]
  else if (/^\d{1,2}:\d{1,2}$/.test(t)) [h, m] = t.split(':').map(Number)
  else return ''
  if (h > 23 || m > 59) return ''
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
}

export function eventFromForm(f) {
  const time = normalTime(f.time)
  return { employeeId: f.employeeId, at: time && f.date ? `${f.date}T${time}` : '', kind: f.kind, note: f.note ?? '' }
}

/** Dni mesiaca RRRR-MM-DD. */
export function monthDates(year, month) {
  const n = new Date(year, month, 0).getDate()
  return Array.from({ length: n }, (_, i) => `${year}-${String(month).padStart(2, '0')}-${String(i + 1).padStart(2, '0')}`)
}

/** Riadky mesačného výkazu: každý deň mesiaca s dochádzkou alebo prázdny. */
export function monthSheet(row, year, month) {
  const byDate = Object.fromEntries((row?.days ?? []).map((d) => [d.date, d]))
  return monthDates(year, month).map((date) => ({
    date,
    weekend: ['so', 'ne'].includes(weekday(date)),
    day: byDate[date] ?? null,
  }))
}

/** Poznámka k dňu vo vytlačenom výkaze: neprítomnosti, upozornenia, otvorená zmena, ručné zápisy a poznámky udalostí. */
export function dayNote(day) {
  if (!day) return ''
  const out = [...(day.absences ?? []).map(absenceText), ...planNotes(day), ...(day.problems ?? [])]
  if (day.open) out.push('zmena trvá')
  const events = day.events ?? []
  if (events.some((e) => e.manual)) out.push('zapísané ručne')
  for (const e of [...events, ...(day.absences ?? [])]) if (e.note && !out.includes(e.note)) out.push(e.note)
  return out.join('; ')
}

/** Zamestnanci na tlač výkazu: jeden podľa id, inak všetci s dochádzkou v mesiaci. */
export function printRows(rows = [], id = 0) {
  return rows.filter((r) => (id ? r.employee.id === Number(id) : (r.days ?? []).length > 0))
}

/** Druhy času na mzdové zvýhodnenia; kľúč dňa a kľúč mesačného súčtu. */
export const extraKinds = [
  { day: 'night', row: 'nightMinutes', label: 'V noci', short: 'noc' },
  { day: 'saturday', row: 'saturdayMinutes', label: 'V sobotu', short: 'so' },
  { day: 'sunday', row: 'sundayMinutes', label: 'V nedeľu', short: 'ne' },
  { day: 'holiday', row: 'holidayMinutes', label: 'Vo sviatok', short: 'sviatok' },
  { day: 'outside', row: 'outsideMinutes', label: 'Mimo pracovnej doby', short: 'mimo doby' },
]

/** Nenulové mesačné súčty zamestnanca: noc, sobota, nedeľa, sviatok, mimo pracovnej doby. */
export function rowExtras(row) {
  if (!row) return []
  return extraKinds.map((k) => ({ label: k.label, short: k.short, minutes: row[k.row] || 0 })).filter((x) => x.minutes > 0)
}

/** „noc 6:00, so 4:00“ — mesačný súčet (riadok) alebo deň. */
export function extrasText(x) {
  if (!x) return ''
  const list = 'date' in x ? extraKinds.map((k) => ({ short: k.short, minutes: x[k.day] || 0 })).filter((e) => e.minutes > 0) : rowExtras(x)
  return list.map((e) => `${e.short} ${clock(e.minutes)}`).join(', ')
}

/** Pracovná doba z nastavenia ako text „07:00 – 15:30“; nenastavená ''. */
export const workTimeLabel = (s) => (s?.workFrom && s?.workTo ? `${s.workFrom} – ${s.workTo}` : '')

/** Formulár pracovnej doby → údaje pre server; neplatný čas ostane, aby ho server odmietol. */
export function workTimeInput(f) {
  const t = (v) => (String(v ?? '').trim() ? normalTime(v) || String(v).trim() : '')
  return { workFrom: t(f.workFrom), workTo: t(f.workTo), breakAt: t(f.breakAt) }
}

/** Pracovná doba zamestnanca: vlastná, inak firemná (rovnaké pravidlo ako na serveri). */
export function workTimeOf(settings, employeeId) {
  const own = settings?.work?.[employeeId] ?? {}
  return {
    workFrom: own.workFrom || settings?.workFrom || '',
    workTo: own.workFrom ? own.workTo : settings?.workTo || '',
    breakAt: own.breakAt || settings?.breakAt || '',
    own: !!(own.workFrom || own.breakAt),
  }
}

/** Formulár vlastnej pracovnej doby zamestnanca z nastavenia. */
export function ownWorkForm(settings, employeeId) {
  const own = settings?.work?.[employeeId] ?? {}
  return { workFrom: own.workFrom ?? '', workTo: own.workTo ?? '', breakAt: own.breakAt ?? '' }
}

/** Dôvody neprítomnosti (rovnaké kódy a poradie ako na serveri). */
export const absenceKinds = {
  doctor: 'Lekár',
  escort: 'Sprevádzanie k lekárovi',
  trip: 'Služobná cesta',
  leave: 'Dovolenka',
  sick: 'PN',
  care: 'OČR',
  comp: 'Náhradné voľno',
  unpaid: 'Neplatené voľno',
  unexcused: 'Neospravedlnená neprítomnosť',
  other: 'Iná prekážka v práci',
}
export const absenceLabel = (k) => absenceKinds[k] ?? k
export const absenceOptions = Object.entries(absenceKinds).map(([value, label]) => ({ value, label }))

/** „Lekár 2:00“ alebo „Služobná cesta celý deň“. */
export function absenceText(ab) {
  return `${absenceLabel(ab.kind)} ${ab.minutes ? clock(ab.minutes) : 'celý deň'}`
}

/** Dĺžka „2“, „2,5“, „2.5“, „2:30“ → minúty; neplatná alebo nulová → 0. */
export function durationMinutes(s) {
  const t = String(s ?? '').trim().replace(',', '.')
  if (/^\d{1,2}:\d{1,2}$/.test(t)) {
    const [h, m] = t.split(':').map(Number)
    return m > 59 ? 0 : h * 60 + m
  }
  if (/^\d{1,2}(\.\d{1,2})?$/.test(t)) return Math.round(Number(t) * 60)
  return 0
}

export function newAbsence(employeeId, date) {
  return { id: 0, employeeId, date, kind: 'doctor', whole: false, length: '', note: '' }
}

export function absenceToForm(ab) {
  return { id: ab.id, employeeId: ab.employeeId, date: ab.date, kind: ab.kind, whole: !ab.minutes, length: ab.minutes ? clock(ab.minutes) : '', note: ab.note ?? '' }
}

/** Formulár → údaje pre server; nevyplnená dĺžka pri neprítomnosti na časť dňa je chyba (null). */
export function absenceFromForm(f) {
  const minutes = f.whole ? 0 : durationMinutes(f.length)
  if (!f.whole && !minutes) return null
  return { employeeId: f.employeeId, date: f.date, kind: f.kind, minutes, note: f.note ?? '' }
}

/** Neprítomnosti zamestnanca v mesiaci podľa dôvodu (nenulové, v poradí dôvodov). */
export function rowAbsences(row) {
  const by = row?.absenceByKind ?? {}
  return Object.keys(absenceKinds)
    .map((kind) => ({ kind, label: absenceKinds[kind], minutes: by[kind] || 0 }))
    .filter((x) => x.minutes > 0)
}

// ---- zmeny a rozpis ----

/** Zmena podľa id zo zoznamu zmien firmy; neznáma null. */
export const shiftOf = (settings, id) => (settings?.shifts ?? []).find((s) => s.id === id) ?? null

/** „Ranná 06:00 – 14:00“ */
export const shiftLabel = (s) => (s ? `${s.name} ${s.workFrom} – ${s.workTo}` : '')

/** Voľby zmeny pre deň: bez rozpisu a zmeny firmy. */
export function shiftOptions(settings) {
  return [{ value: 0, label: '—' }, ...(settings?.shifts ?? []).map((s) => ({ value: s.id, label: s.name, title: shiftLabel(s) }))]
}

/** Názov zmeny naplánovanej zamestnancovi na deň; bez rozpisu ''. */
export const plannedShift = (settings, row, date) => shiftOf(settings, row?.plan?.[date])?.name ?? ''

/**
 * Rozpis na viac dní naraz: zmena shiftId na pracovné dni (po – pi) mesiaca,
 * alebo 0 na všetky dni s rozpisom (zrušenie). Vráti { deň: zmena } pre server.
 */
export function bulkPlan(sheet, row, shiftId) {
  const days = {}
  for (const d of sheet) {
    if (shiftId ? !d.weekend : row?.plan?.[d.date]) days[d.date] = shiftId
  }
  return days
}

/** Zmeny z nastavenia → riadky formulára. */
export const shiftsToForm = (settings) => (settings?.shifts ?? []).map((s) => ({ id: s.id, name: s.name, workFrom: s.workFrom, workTo: s.workTo, breakAt: s.breakAt ?? '' }))

/** Riadky formulára → zmeny pre server (časy znormalizované, prázdne riadky vynechané). */
export function shiftsFromForm(rows = []) {
  return rows
    .filter((r) => [r.name, r.workFrom, r.workTo, r.breakAt].some((v) => String(v ?? '').trim()))
    .map((r) => ({ id: r.id || 0, name: String(r.name ?? '').trim(), ...workTimeInput(r) }))
}

// ---- kontrola rozpisu ----

/** Odchýlky dňa od rozpisu zmien: „meškanie 0:12“, „skorší odchod 0:20“, „neprišiel na zmenu“. */
export function planNotes(day) {
  if (!day) return []
  const out = []
  if (day.missed) out.push('neprišiel na zmenu')
  if (day.late > 0) out.push(`meškanie ${clock(day.late)}`)
  if (day.early > 0) out.push(`skorší odchod ${clock(day.early)}`)
  return out
}

const times = (n) => `${n}×`

/** Odchýlky od rozpisu za mesiac: „neprišiel 2×, meškanie 1× (0:25), skorší odchod 1× (1:00)“; bez odchýlok ''. */
export function planSummary(row) {
  if (!row) return ''
  const out = []
  if (row.missedDays > 0) out.push(`neprišiel ${times(row.missedDays)}`)
  if (row.lateDays > 0) out.push(`meškanie ${times(row.lateDays)} (${clock(row.lateMinutes)})`)
  if (row.earlyDays > 0) out.push(`skorší odchod ${times(row.earlyDays)} (${clock(row.earlyMinutes)})`)
  return out.join(', ')
}

/** Tolerancia meškania z formulára → minúty; prázdne 0, neplatné -1 (server odmietne s hláškou). */
export function toleranceInput(v) {
  const t = String(v ?? '').trim()
  if (!t) return 0
  return /^\d{1,3}$/.test(t) ? Number(t) : -1
}

/**
 * Čerpanie ročného limitu plateného voľna (lekár, sprevádzanie): riadky
 * „Lekár v roku 58:00 z 56:00 (7 dní)“; over = v mesiaci je čas nad limit.
 */
export function limitNotes(row) {
  return (row?.limits ?? []).map((l) => {
    const used = (l.beforeMinutes || 0) + (l.monthMinutes || 0)
    const text = `${absenceKinds[l.kind] ?? l.kind} v roku ${clock(used)} z ${clock(l.limitMinutes)} (${l.days || 7} dní)`
    return l.overMinutes > 0
      ? { kind: l.kind, over: true, text: `${text} — ${clock(l.overMinutes)} bez náhrady mzdy` }
      : { kind: l.kind, over: false, text }
  })
}
