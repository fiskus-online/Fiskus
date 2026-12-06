import { describe, expect, it } from 'vitest'
import { buyerName, buyerVat, callOffForm, callOffPayload, emptyCallOff, filterCallOff, statusHint, statusText, sv2Kind } from './calloff.js'

const row = (o = {}) => ({
  id: 1, side: 'out', partner: 'Stroje Brno s.r.o.', vatId: 'CZ12345678', sent: '2026-03-10', arrived: '2026-03-12', goods: 'Ložiská 6204',
  quantity: '400 ks', value: '1500.00', warehouse: 'Brno, Sklad 4', keeper: '', replacedOn: null, newPartner: '', newVatId: '', returnedOn: null,
  suppliedOn: null, note: '', deadline: '2027-03-12', status: 'open', daysLeft: 200, ...o,
})
const flat = (s) => s.replace(/\s/g, ' ')

describe('stav zásielky', () => {
  it.each([
    [row(), 'V sklade · do 12. 3. 2027'],
    [row({ status: 'soon' }), 'Lehota sa končí · do 12. 3. 2027'],
    [row({ status: 'overdue' }), 'Po lehote od 12. 3. 2027'],
    [row({ status: 'supplied', suppliedOn: '2026-09-01' }), 'Prevzaté 1. 9. 2026'],
    [row({ status: 'returned', returnedOn: '2026-10-02' }), 'Vrátené 2. 10. 2026'],
  ])('text %#', (r, want) => {
    expect(flat(statusText(r))).toBe(want)
  })
  it.each([
    [row(), ''],
    [row({ status: 'soon', daysLeft: 14 }), 'Do konca lehoty zostáva 14 dní.'],
    [row({ status: 'overdue' }), 'registráciu pre DPH v štáte skladu'],
    [row({ status: 'overdue', side: 'in' }), 'registrovať pre DPH na Slovensku'],
  ])('rada %#', (r, want) => {
    want ? expect(statusHint(r)).toContain(want) : expect(statusHint(r)).toBe('')
  })
  it('aktuálny odberateľ po nahradení', () => {
    const r = row({ replacedOn: '2026-05-05', newPartner: 'Nástroje Olomouc', newVatId: 'CZ87654321' })
    expect([buyerName(r), buyerVat(r)]).toEqual(['Nástroje Olomouc', 'CZ87654321'])
    expect([buyerName(row()), buyerVat(row())]).toEqual(['Stroje Brno s.r.o.', 'CZ12345678'])
  })
})

describe('formulár', () => {
  it('nový záznam je dodávateľský a prázdny', () => {
    expect(emptyCallOff()).toMatchObject({ id: 0, side: 'out', partner: '', value: null, sent: null, replacedOn: null })
  })
  it('tam a späť zachová údaje', () => {
    const r = row({ replacedOn: '2026-05-05', newPartner: 'Nástroje Olomouc', newVatId: 'CZ87654321', returnedOn: '2026-06-20' })
    const p = callOffPayload(callOffForm(r))
    expect(p).toMatchObject({
      side: 'out', partner: 'Stroje Brno s.r.o.', vatId: 'CZ12345678', sent: '2026-03-10', arrived: '2026-03-12', value: '1500', goods: 'Ložiská 6204',
      replacedOn: '2026-05-05', newPartner: 'Nástroje Olomouc', newVatId: 'CZ87654321', returnedOn: '2026-06-20', suppliedOn: null,
    })
    expect(p.id).toBeUndefined()
  })
  it.each([
    ['bez dátumu nahradenia sa nový odberateľ neposiela', { newPartner: 'X', newVatId: 'CZ1' }, { newPartner: '', newVatId: '', replacedOn: null }],
    ['odberateľ nahradenie nezapisuje', { side: 'in', replacedOn: '2026-05-05' }, { replacedOn: null }],
    ['prázdna hodnota je nula', { value: '0' }, { value: '0' }],
  ])('%s', (_, over, want) => {
    expect(callOffPayload(callOffForm(row(over)))).toMatchObject(want)
  })
})

describe('filterCallOff', () => {
  const rows = [row(), row({ id: 2, side: 'in', partner: 'Lieferant GmbH', vatId: 'DE811907980', goods: 'Plechy', status: 'supplied' })]
  it.each([
    ['', 'all', [1, 2]],
    ['brno loziska', 'all', [1]],
    ['de811', 'all', [2]],
    ['prevzate', 'all', [2]],
    ['', 'in', [2]],
    ['loziska', 'in', []],
    ['odber', 'all', [2]],
  ])('„%s“ strana %s', (q, side, want) => {
    expect(filterCallOff(rows, q, side).map((r) => r.id)).toEqual(want)
  })
  it('bez záznamov', () => {
    expect(filterCallOff(null, 'x')).toEqual([])
  })
})

describe('sv2Kind', () => {
  it.each([
    [{ return: false, oldVatId: '' }, 'Premiestnenie'],
    [{ return: false, oldVatId: '12345678' }, 'Nahradenie odberateľa'],
    [{ return: true, oldVatId: '' }, 'Vrátenie tovaru'],
  ])('%#', (l, want) => {
    expect(sv2Kind(l)).toBe(want)
  })
})
