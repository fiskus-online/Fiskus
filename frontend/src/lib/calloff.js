// Call-off stock: záznamy o tovare v sklade pre vopred známeho odberateľa
// (§ 8a, § 11a zákona o DPH). Stav a lehotu počíta server.
import { formatDate, fromISODate, toISODate } from './format.js'
import { matches, searchTerms } from './search.js'

export const sideOptions = [
  { label: 'Som dodávateľ — tovar v sklade v EÚ (§ 8a)', value: 'out' },
  { label: 'Som odberateľ — tovar v sklade na Slovensku (§ 11a)', value: 'in' },
]

export const sideShort = (side) => (side === 'in' ? 'Odber (§ 11a)' : 'Dodanie (§ 8a)')

const STATUS = {
  open: 'V sklade',
  soon: 'Lehota sa končí',
  overdue: 'Po lehote',
  supplied: 'Prevzaté',
  returned: 'Vrátené',
}
export const statusLabel = (s) => STATUS[s] ?? s

/** Stav s lehotou: „V sklade · do 12. 3. 2027“, „Po lehote 5 dní“. */
export function statusText(r) {
  switch (r.status) {
    case 'open':
    case 'soon':
      return `${STATUS[r.status]} · do ${formatDate(r.deadline)}`
    case 'overdue':
      return `Po lehote od ${formatDate(r.deadline)}`
    case 'supplied':
      return `Prevzaté ${formatDate(r.suppliedOn)}`
    case 'returned':
      return `Vrátené ${formatDate(r.returnedOn)}`
  }
  return r.status
}

/** Čo treba urobiť pri zásielke po lehote alebo tesne pred ňou. */
export function statusHint(r) {
  if (r.status === 'overdue') {
    return r.side === 'out'
      ? 'Lehota 12 mesiacov uplynula: ide o premiestnenie vlastného tovaru (§ 8 ods. 4) v deň po lehote — treba registráciu pre DPH v štáte skladu.'
      : 'Lehota 12 mesiacov uplynula: dodávateľ premiestnil vlastný tovar a má sa registrovať pre DPH na Slovensku.'
  }
  if (r.status === 'soon') return `Do konca lehoty zostáva ${r.daysLeft} dní.`
  return ''
}

/** Aktuálny odberateľ zásielky (po nahradení nový). */
export const buyerName = (r) => (r.replacedOn ? r.newPartner : r.partner)
export const buyerVat = (r) => (r.replacedOn ? r.newVatId : r.vatId)

const DATES = ['sent', 'arrived', 'replacedOn', 'returnedOn', 'suppliedOn']

export function emptyCallOff() {
  return callOffForm({ side: 'out' })
}

/** Záznam z API do formulára (dátumy ako Date, hodnota ako číslo). */
export function callOffForm(e = {}) {
  const f = {
    id: e.id ?? 0,
    side: e.side || 'out',
    partner: e.partner ?? '',
    vatId: e.vatId ?? '',
    warehouse: e.warehouse ?? '',
    keeper: e.keeper ?? '',
    goods: e.goods ?? '',
    quantity: e.quantity ?? '',
    value: e.value && Number(e.value) ? Number(e.value) : null,
    newPartner: e.newPartner ?? '',
    newVatId: e.newVatId ?? '',
    note: e.note ?? '',
  }
  for (const k of DATES) f[k] = e[k] ? fromISODate(e[k]) : null
  return f
}

/** Formulár do tela požiadavky. */
export function callOffPayload(f) {
  const out = {
    side: f.side,
    partner: f.partner,
    vatId: f.vatId,
    warehouse: f.warehouse,
    keeper: f.keeper,
    goods: f.goods,
    quantity: f.quantity,
    value: String(f.value ?? 0),
    newPartner: f.replacedOn ? f.newPartner : '',
    newVatId: f.replacedOn ? f.newVatId : '',
    note: f.note,
  }
  for (const k of DATES) out[k] = f[k] ? toISODate(f[k]) : null
  if (f.side === 'in') out.replacedOn = null
  return out
}

/** Hľadanie v zázname: partner, IČ DPH, tovar, sklad, stav. */
export function filterCallOff(rows, query, side = 'all') {
  const terms = searchTerms(query)
  return (rows ?? []).filter(
    (r) =>
      (side === 'all' || r.side === side) &&
      matches(terms, [r.partner, r.vatId, r.newPartner, r.newVatId, r.goods, r.quantity, r.warehouse, r.note, statusLabel(r.status), sideShort(r.side)]),
  )
}

/** Riadok II. časti súhrnného výkazu: čo sa stalo. */
export function sv2Kind(l) {
  if (l.return) return 'Vrátenie tovaru'
  if (l.oldVatId) return 'Nahradenie odberateľa'
  return 'Premiestnenie'
}
