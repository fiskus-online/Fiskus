import { describe, expect, it } from 'vitest'
import { customsForm, customsPayLabel, customsPayload, importCandidates, vatLabel } from './customs.js'

describe('rozhodnutie colného úradu', () => {
  const list = [
    { id: 1, number: 'PF1', supplier: { name: 'Shenzhen', country: 'CN' }, supplyKind: 'goods', summary: { total: '900' }, currency: '' },
    { id: 2, number: 'PF2', supplier: { name: 'Bosch', country: 'DE' }, supplyKind: 'goods', summary: { total: '10' } },
    { id: 3, number: 'PF3', supplier: { name: 'AWS', country: 'US' }, supplyKind: 'services', summary: { total: '5' } },
    { id: 4, number: 'PF4', supplier: { name: 'Colný úrad', country: 'SK' }, customs: { duty: '1' }, summary: { total: '1' } },
    { id: 5, number: 'PF5', supplier: { name: 'Acme', country: 'US' }, supplyKind: 'goods', summary: { total: '100' }, currency: 'USD' },
  ]
  it('iba tovar z krajín mimo EÚ, bez samotného rozhodnutia', () => {
    expect(importCandidates(list).map((x) => x.value)).toEqual([1, 5])
    expect(importCandidates(list, 5).map((x) => x.value)).toEqual([1])
    expect(importCandidates(list)[1].label).toBe('PF5 – Acme (100,00 USD)')
  })
  it('odoslanie a úprava', () => {
    expect(customsPayload({ duty: '1 036,5', importId: 1 })).toEqual({ duty: '1036.5', importId: 1, selfAssessed: false })
    expect(customsPayload({ duty: '36', importId: 1, selfAssessed: true })).toEqual({ duty: '36', importId: 1, selfAssessed: true })
    expect(customsPayload({ duty: '' })).toEqual({ duty: '0', importId: 0, selfAssessed: false })
    expect(customsPayload(null)).toBeUndefined()
    expect(customsForm({ duty: '36.00', importId: 1, importNumber: 'PF1' })).toEqual({ duty: '36,00', importId: 1, importNumber: 'PF1', selfAssessed: false })
    expect(customsForm({ duty: '36.00', selfAssessed: true }).selfAssessed).toBe(true)
    expect(customsForm(null)).toBeNull()
  })

  it.each([
    ['bežný doklad', {}, 'DPH', 'Na úhradu'],
    ['prenesenie', { reverseCharge: true }, 'DPH (samozdanenie)', 'Na úhradu'],
    ['rozhodnutie colného úradu', { customs: { duty: '36' } }, 'DPH pri dovoze', 'Na úhradu colnému úradu'],
    ['daň uvedená v priznaní', { customs: { duty: '36', selfAssessed: true } }, 'DPH pri dovoze (v priznaní)', 'Na úhradu colnému úradu (iba clo)'],
  ])('názvy v súhrne: %s', (_, p, vat, pay) => {
    expect(vatLabel(p)).toBe(vat)
    expect(customsPayLabel(p)).toBe(pay)
  })
})
