// Sklad: zobrazenie kariet a dokladov, filtre. Ocenenie počíta server.
import { inPicked } from './filters.js'
import { formatAmount } from './format.js'
import { matches, searchTerms } from './search.js'

export const kindLabels = { receipt: 'Príjemka', issue: 'Výdajka', count: 'Inventúrny rozdiel', transfer: 'Presun' }
export const itemKindLabels = { goods: 'tovar', material: 'materiál', product: 'výrobky' }

/** Názov dokladu: „Príjemka“, pri vrátení „Príjemka – vrátenie“. */
export const docLabel = (d) => (d.return ? 'Príjemka – vrátenie' : kindLabels[d.kind] ?? d.kind)

/** Karty po hľadaní, sklade a filtri „pod minimom“. */
export function filterCards(cards, { search = '', warehouse = '', low = false } = {}) {
  const terms = searchTerms(search)
  return cards.filter(
    (c) => (!warehouse || c.warehouse === warehouse) && (!low || c.low) && matches(terms, [c.code, c.name, c.warehouse, itemKindLabels[c.kind]]),
  )
}

/** Doklady po hľadaní, druhu a sklade; najnovšie prvé. */
export function filterDocs(docs, { search = '', kind = '', warehouse = '' } = {}) {
  const terms = searchTerms(search)
  return docs
    .filter(
      (d) =>
        inPicked(kind, d.kind) &&
        (!warehouse || d.warehouse === warehouse) &&
        matches(terms, [d.number, d.partner, d.note, d.linkNumber, d.purchaseNumber, d.to, docLabel(d), ...d.lines.map((l) => l.name)]),
    )
    .slice()
    .reverse()
}

/** Riadky dokladov na export: jeden riadok na položku. */
export const docRows = (docs) => docs.flatMap((d) => d.lines.map((l) => ({ ...d, line: l })))

/** Prázdny riadok dokladu. */
export const blankLine = () => ({ itemId: null, quantity: '', unitCost: '' })

/** Riadky formulára pre API. */
export function apiLines(lines) {
  const num = (s) => String(s ?? '').replace(/\s/g, '').replace(',', '.') || '0'
  return lines.filter((l) => l.itemId).map((l) => ({ itemId: l.itemId, quantity: num(l.quantity), unitCost: num(l.unitCost) }))
}

/** Cena sa zadáva pri príjemke a pri prebytku (kladné množstvo inventúry). */
export const needsCost = (kind, quantity, ret = false) => (kind === 'receipt' && !ret) || (kind === 'count' && Number(String(quantity).replace(',', '.')) > 0)

/** Prijatá faktúra príjemky do formulára: pri príjemke z objednávky purchaseId, inak linkId. */
export function receiptPurchase(d) {
  if (!d || d.kind !== 'receipt' || d.return) return 0
  if (d.linkKind === 'porder') return d.purchaseId || 0
  return d.linkKind === 'purchase' ? d.linkId : 0
}

/** Väzba príjemky pre API: objednávka ostane, faktúra ide do purchaseId. */
export function receiptLink(f) {
  if (f.kind !== 'receipt' || f.return) return f.linkKind === 'porder' ? { linkKind: 'porder', linkId: f.linkId } : {}
  if (f.linkKind === 'porder') return { linkKind: 'porder', linkId: f.linkId, purchaseId: f.purchase || 0 }
  return f.purchase ? { linkKind: 'purchase', linkId: f.purchase } : {}
}

// ----- vedľajšie náklady obstarania príjemky (clo, doprava) -----

/** Podľa čoho sa vedľajšie náklady rozpočítajú na riadky. */
export const extraByOptions = [
  { value: 'value', label: 'podľa hodnoty riadku' },
  { value: 'quantity', label: 'podľa množstva' },
]

/** Vedľajšie náklady sa zadávajú iba pri príjemke od dodávateľa. */
export const hasExtra = (f) => f?.kind === 'receipt' && !f.return

/** Polia dokladu pre API: suma s čiarkou → bodka; mimo príjemky nič. */
export function extraPayload(f) {
  if (!hasExtra(f)) return {}
  const extra = String(f.extra ?? '').replace(/\s/g, '').replace(',', '.') || '0'
  return { extra, extraBy: Number(extra) > 0 ? f.extraBy || 'value' : '' }
}

/** Doklad zo servera → polia formulára. */
export function extraForm(d) {
  return { extra: Number(d?.extra) ? formatAmount(d.extra) : '', extraBy: d?.extraBy || 'value' }
}

/** Riadok uloženej príjemky s vedľajšími nákladmi: „+ 15,00 € vedľajšie náklady = 115,00 €“ (sumy zo servera). */
export function extraLineText(l) {
  if (!(Number(l?.extra) > 0)) return ''
  return `+ ${formatAmount(l.extra)} € vedľajšie náklady = ${formatAmount(l.total)} €`
}
