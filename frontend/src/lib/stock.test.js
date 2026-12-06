import { describe, expect, it } from 'vitest'
import { extraByOptions, extraForm, extraLineText, extraPayload, hasExtra, apiLines, docLabel, docRows, filterCards, filterDocs, needsCost, receiptLink, receiptPurchase } from './stock.js'

const cards = [
  { warehouse: 'HL', itemId: 1, code: 'R24', name: 'Relé 24 V', kind: 'goods', low: true },
  { warehouse: 'BB', itemId: 2, code: 'K3', name: 'Kábel CYKY', kind: 'material', low: false },
]
const docs = [
  { number: 'PR2026001', kind: 'receipt', warehouse: 'HL', partner: 'Veľkoobchod', lines: [{ name: 'Relé 24 V' }, { name: 'Kábel CYKY' }] },
  { number: 'VY2026001', kind: 'issue', warehouse: 'HL', linkNumber: 'FA20260001', lines: [{ name: 'Relé 24 V' }] },
  { number: 'PR2026002', kind: 'receipt', return: true, warehouse: 'BB', lines: [{ name: 'Kábel CYKY' }] },
]

describe('sklad', () => {
  it('karty', () => {
    expect(filterCards(cards, { search: 'rele' })).toHaveLength(1)
    expect(filterCards(cards, { warehouse: 'BB' })[0].code).toBe('K3')
    expect(filterCards(cards, { low: true })).toHaveLength(1)
    expect(filterCards(cards, { search: 'material' })).toHaveLength(1)
  })
  it('doklady', () => {
    expect(filterDocs(docs)[0].number).toBe('PR2026002')
    expect(filterDocs(docs, { search: 'fa20260001' })).toHaveLength(1)
    expect(filterDocs(docs, { kind: 'receipt' })).toHaveLength(2)
    expect(filterDocs(docs, { search: 'vratenie' })).toHaveLength(1)
    expect(docLabel(docs[2])).toBe('Príjemka – vrátenie')
    expect(docRows(docs)).toHaveLength(4)
  })
  it('formulár', () => {
    expect(apiLines([{ itemId: 1, quantity: '2,5', unitCost: '1 200,00' }, { itemId: null }])).toEqual([{ itemId: 1, quantity: '2.5', unitCost: '1200.00' }])
    expect(needsCost('receipt', '1')).toBe(true)
    expect(needsCost('receipt', '1', true)).toBe(false)
    expect(needsCost('count', '-1')).toBe(false)
    expect(needsCost('count', '2')).toBe(true)
    expect(needsCost('issue', '2')).toBe(false)
  })
})

describe('väzba príjemky na prijatú faktúru', () => {
  it('formulár a API', () => {
    const cases = [
      { d: { kind: 'receipt', linkKind: 'purchase', linkId: 7 }, form: 7, api: { linkKind: 'purchase', linkId: 7 } },
      { d: { kind: 'receipt', linkKind: 'porder', linkId: 3, purchaseId: 9 }, form: 9, api: { linkKind: 'porder', linkId: 3, purchaseId: 9 } },
      { d: { kind: 'receipt', linkKind: 'porder', linkId: 3 }, form: 0, api: { linkKind: 'porder', linkId: 3, purchaseId: 0 } },
      { d: { kind: 'receipt' }, form: 0, api: {} },
      { d: { kind: 'issue' }, form: 0, api: {} },
    ]
    for (const c of cases) {
      expect(receiptPurchase(c.d)).toBe(c.form)
      expect(receiptLink({ ...c.d, purchase: c.form })).toEqual(c.api)
    }
    // nová väzba na faktúru pri ručnej príjemke
    expect(receiptLink({ kind: 'receipt', purchase: 5 })).toEqual({ linkKind: 'purchase', linkId: 5 })
  })
})


describe('vedľajšie náklady obstarania', () => {
  it.each([
    ['príjemka', { kind: 'receipt', return: false }, true],
    ['vrátenie od odberateľa', { kind: 'receipt', return: true }, false],
    ['výdajka', { kind: 'issue' }, false],
    ['bez dokladu', null, false],
  ])('zadávajú sa: %s', (_, f, out) => expect(hasExtra(f)).toBe(out))

  it.each([
    ['suma s čiarkou', { kind: 'receipt', extra: '1 060,5', extraBy: 'quantity' }, { extra: '1060.5', extraBy: 'quantity' }],
    ['predvolený kľúč', { kind: 'receipt', extra: '60' }, { extra: '60', extraBy: 'value' }],
    ['prázdne', { kind: 'receipt', extra: '', extraBy: 'quantity' }, { extra: '0', extraBy: '' }],
    ['výdajka nič neposiela', { kind: 'issue', extra: '60' }, {}],
  ])('požiadavka: %s', (_, f, out) => expect(extraPayload(f)).toEqual(out))

  it('formulár a riadok', () => {
    expect(extraForm({ extra: '60.00', extraBy: 'quantity' })).toEqual({ extra: '60,00', extraBy: 'quantity' })
    expect(extraForm()).toEqual({ extra: '', extraBy: 'value' })
    expect(extraLineText({ extra: '15.00', total: '115.00' })).toBe('+ 15,00 € vedľajšie náklady = 115,00 €')
    expect(extraLineText({ extra: '0.00', total: '100.00' })).toBe('')
    expect(extraByOptions.map((o) => o.value)).toEqual(['value', 'quantity'])
  })
})
