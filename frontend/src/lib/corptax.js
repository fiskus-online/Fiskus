// Daň z príjmov právnickej osoby: formulár úprav základu dane (výpočet robí server).
import { formatAmount } from './format.js'

/** Mikrodaňovník: prázdna hodnota API = podľa príjmov (Select nezobrazí ''). */
export const microOptions = [
  { label: 'Podľa príjmov', value: 'auto' },
  { label: 'Áno', value: 'yes' },
  { label: 'Nie', value: 'no' },
]

export const minTaxOptions = [
  { label: 'Plná', value: 'full' },
  { label: 'Polovičná', value: 'half' },
  { label: 'Neplatí sa', value: 'none' },
]

const num = (s) => (s === undefined || s === null || s === '' || Number(s) === 0 ? null : Number(s))
const opt = (s) => (s === undefined || s === null || s === '' ? null : Number(s))
const str = (n) => (n === null || n === undefined || n === '' ? '0' : String(n))

/** Údaje z API do formulára (sumy ako čísla pre InputNumber). */
export function corpTaxForm(input = {}) {
  const items = (a) => (a ?? []).map((i) => ({ text: i.text, amount: num(i.amount) }))
  const carry = (a) => (a ?? []).map((c) => ({ year: c.year, left: num(c.left), total: num(c.total) }))
  return {
    ignoreBook: !!input.ignoreBook,
    add: items(input.add),
    sub: items(input.sub),
    taxableRevenue: opt(input.taxableRevenue),
    micro: input.micro || 'auto',
    losses: carry(input.losses),
    lossLimit: opt(input.lossLimit),
    reliefs: num(input.reliefs),
    minTax: input.minTax || 'full',
    credits: carry(input.credits),
    prepaid: num(input.prepaid),
    nace: input.nace ?? '',
    activity: input.activity ?? '',
  }
}

/** Formulár do tela požiadavky; prázdne riadky sa vynechajú. */
export function corpTaxPayload(form) {
  const items = (a) => a.filter((i) => i.text?.trim() || i.amount).map((i) => ({ text: i.text ?? '', amount: str(i.amount) }))
  const carry = (a) => a.filter((c) => c.left).map((c) => ({ year: c.year, left: str(c.left), total: str(c.total) }))
  return {
    ignoreBook: form.ignoreBook,
    add: items(form.add),
    sub: items(form.sub),
    taxableRevenue: form.taxableRevenue === null ? null : String(form.taxableRevenue),
    micro: form.micro === 'auto' ? '' : form.micro,
    losses: carry(form.losses),
    lossLimit: form.lossLimit === null ? null : String(form.lossLimit),
    reliefs: str(form.reliefs),
    minTax: form.minTax === 'full' ? '' : form.minTax,
    credits: carry(form.credits),
    prepaid: str(form.prepaid),
    nace: form.nace ?? '',
    activity: form.activity ?? '',
  }
}

/** Roky, z ktorých možno preniesť stratu (count = 5) alebo minimálnu daň (3). */
export function carryYears(year, count) {
  return Array.from({ length: count }, (_, i) => ({ label: String(year - 1 - i), value: year - 1 - i }))
}

/** Prvý voľný rok pre nový riadok prenosu (najnovší nepoužitý). */
export function nextCarryYear(year, count, rows) {
  const used = new Set(rows.map((r) => r.year))
  return carryYears(year, count).find((o) => !used.has(o.value))?.value ?? null
}

/** Veta o preddavkoch na ďalšie obdobie. */
export function advanceText(advance, year) {
  if (!advance?.kind) return `V roku ${year + 1} sa preddavky na daň neplatia.`
  const every = advance.kind === 'month' ? 'mesačne' : 'štvrťročne'
  return `V roku ${year + 1} sa platia preddavky ${formatAmount(advance.amount)} € ${every}.`
}

/** Riadok o použití prenesenej straty alebo minimálnej dane. */
export function usedText(u) {
  const left = Number(u.left) > 0 ? `, zostáva ${formatAmount(u.left)} € (najneskôr za rok ${u.last})` : ''
  return `${u.year}: použité ${formatAmount(u.used)} €${left}`
}

/** Čo zostalo z výpočtu minulého roka (návrh na prevzatie). */
export function prevText(prev) {
  if (!prev) return ''
  const sum = (a) => a.reduce((t, c) => t + Number(c.left), 0)
  const parts = []
  if (prev.losses.length) parts.push(`neodpočítaná strata ${formatAmount(sum(prev.losses).toFixed(2))} €`)
  if (prev.credits.length) parts.push(`minimálna daň na zápočet ${formatAmount(sum(prev.credits).toFixed(2))} €`)
  return `Z výpočtu za rok ${prev.year} zostáva: ${parts.join(', ')}.`
}

/** Prevezme straty a minimálnu daň z minulého roka do formulára (nahradí zadané). */
export function applyPrev(form, prev) {
  const rows = (a) => a.map((c) => ({ year: c.year, left: Number(c.left), total: num(c.total) })).sort((x, y) => y.year - x.year)
  return { ...form, losses: rows(prev.losses), credits: rows(prev.credits) }
}

/** Je vo formulári to isté, čo navrhuje minulý rok? (návrh sa už neponúka) */
export function prevApplied(form, prev) {
  const same = (rows, carry) =>
    rows.filter((r) => r.left).length === carry.length && carry.every((c) => rows.some((r) => r.year === c.year && Number(r.left) === Number(c.left)))
  return same(form.losses, prev.losses) && same(form.credits, prev.credits)
}

/** Stav zaúčtovania dane. */
export function postedText(ct) {
  if (!ct.posted) return ''
  return `Daň ${formatAmount(ct.postedAmount)} € je zaúčtovaná dokladom ${ct.posted} (591/341).`
}
