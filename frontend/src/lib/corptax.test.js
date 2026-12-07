import { describe, expect, it } from 'vitest'
import { addRowOptions, subRowOptions, advanceText, applyPrev, carryYears, corpTaxForm, corpTaxPayload, nextCarryYear, postedText, prevApplied, prevText, usedText } from './corptax.js'

describe('corpTaxForm a corpTaxPayload', () => {
  it.each([
    ['prázdne', {}, { micro: 'auto', minTax: 'full', taxableRevenue: null, lossLimit: null, prepaid: null, add: [] }],
    ['voľby z API', { micro: 'no', minTax: 'half', taxableRevenue: '0', lossLimit: '1000.50', prepaid: '200' }, { micro: 'no', minTax: 'half', taxableRevenue: 0, lossLimit: 1000.5, prepaid: 200 }],
    ['položky a prenosy', { add: [{ text: 'A', amount: '10' }, { text: 'B', amount: '5', row: 'r140' }], losses: [{ year: 2024, left: '500' }] }, { add: [{ text: 'A', amount: 10, row: 'other' }, { text: 'B', amount: 5, row: 'r140' }], losses: [{ year: 2024, left: 500, total: null }] }],
  ])('%s', (_, input, want) => {
    expect(corpTaxForm(input)).toMatchObject(want)
  })

  it('payload: predvolené voľby sú prázdne, sumy reťazce, prázdne riadky preč', () => {
    const f = corpTaxForm({})
    f.add.push({ text: 'Neuhradené služby', amount: 150, row: 'r140' }, { text: '', amount: null, row: 'other' })
    f.signer.last = ' Nová '
    f.losses.push({ year: 2024, left: 5000 }, { year: 2023, left: null })
    f.prepaid = 200
    expect(corpTaxPayload(f)).toEqual({
      ignoreBook: false,
      add: [{ text: 'Neuhradené služby', amount: '150', row: 'r140' }],
      sub: [],
      taxableRevenue: null,
      micro: '',
      losses: [{ year: 2024, left: '5000', total: '0' }],
      lossLimit: null,
      reliefs: '0',
      minTax: '',
      credits: [],
      prepaid: '200',
      nace: '',
      activity: '',
      signer: { last: 'Nová', first: '', title: '', titleAfter: '', role: '', street: '', number: '', zip: '', city: '', country: '', phone: '', email: '' },
    })
  })

  it('osoba oprávnená na podanie z API do formulára', () => {
    expect(corpTaxForm({ signer: { last: 'Nová', role: 'konateľka' } }).signer).toMatchObject({ last: 'Nová', first: '', role: 'konateľka', zip: '' })
    expect(Object.keys(corpTaxForm({}).signer)).toHaveLength(12)
  })

  it('voľby riadkov: hodnoty nie sú prázdne a ostatné sú prvé', () => {
    for (const opts of [addRowOptions, subRowOptions]) {
      expect(opts[0].value).toBe('other')
      expect(opts.every((o) => o.value && o.label.startsWith('r. '))).toBe(true)
    }
    expect(addRowOptions.map((o) => o.value)).toEqual(['other', 'r110', 'r140', 'r150', 'r170'])
    expect(subRowOptions.map((o) => o.value)).toEqual(['other', 'r210', 'r230', 'r240', 'r250', 'r260', 'r270'])
  })

  it('payload: zvolené hodnoty a nulový limit ostanú', () => {
    const f = { ...corpTaxForm({ micro: 'yes', minTax: 'none' }), lossLimit: 0, taxableRevenue: 99000 }
    expect(corpTaxPayload(f)).toMatchObject({ micro: 'yes', minTax: 'none', lossLimit: '0', taxableRevenue: '99000' })
  })

  it('payload: riadok so sumou bez textu sa pošle (server vypýta text)', () => {
    const f = corpTaxForm({})
    f.sub.push({ text: '', amount: 5 })
    expect(corpTaxPayload(f).sub).toEqual([{ text: '', amount: '5', row: '' }])
  })
})

describe('prenosy', () => {
  it('roky od najnovšieho', () => {
    expect(carryYears(2026, 3).map((o) => o.value)).toEqual([2025, 2024, 2023])
  })
  it.each([
    [[], 2025],
    [[{ year: 2025 }], 2024],
    [[{ year: 2025 }, { year: 2024 }, { year: 2023 }], null],
  ])('ďalší voľný rok %#', (rows, want) => {
    expect(nextCarryYear(2026, 3, rows)).toBe(want)
  })
  it.each([
    [{ year: 2024, used: '4000', left: '0', last: 2029 }, '2024: použité 4 000,00 €'],
    [{ year: 2025, used: '7000', left: '8000', last: 2030 }, '2025: použité 7 000,00 €, zostáva 8 000,00 € (najneskôr za rok 2030)'],
  ])('text použitia %#', (u, want) => {
    expect(usedText(u).replace(/\s/g, ' ')).toBe(want)
  })
})

describe('advanceText', () => {
  it.each([
    [{ kind: '', amount: '0' }, 'V roku 2027 sa preddavky na daň neplatia.'],
    [{ kind: 'quarter', amount: '2500' }, 'V roku 2027 sa platia preddavky 2 500,00 € štvrťročne.'],
    [{ kind: 'month', amount: '2000' }, 'V roku 2027 sa platia preddavky 2 000,00 € mesačne.'],
  ])('%#', (a, want) => {
    expect(advanceText(a, 2026).replace(/\s/g, ' ')).toBe(want)
  })
})

describe('prenos z minulého roka', () => {
  const prev = { year: 2025, losses: [{ year: 2024, left: '500.00', total: '900.00' }, { year: 2025, left: '2000.00' }], credits: [{ year: 2025, left: '340.00' }] }
  it.each([
    [prev, 'Z výpočtu za rok 2025 zostáva: neodpočítaná strata 2 500,00 €, minimálna daň na zápočet 340,00 €.'],
    [{ year: 2025, losses: [], credits: [{ year: 2025, left: '340.00' }] }, 'Z výpočtu za rok 2025 zostáva: minimálna daň na zápočet 340,00 €.'],
    [null, ''],
  ])('text %#', (p, want) => {
    expect(prevText(p).replace(/\s/g, ' ')).toBe(want)
  })
  it('prevzatie nahradí zadané riadky, najnovší rok prvý', () => {
    const f = applyPrev({ ...corpTaxForm({}), losses: [{ year: 2023, left: 1 }], prepaid: 5 }, prev)
    expect(f.losses).toEqual([{ year: 2025, left: 2000, total: null }, { year: 2024, left: 500, total: 900 }])
    expect(f.credits).toEqual([{ year: 2025, left: 340, total: null }])
    expect(f.prepaid).toBe(5)
    expect(prevApplied(f, prev)).toBe(true)
  })
  it.each([
    [{ losses: [], credits: [] }, false],
    [{ losses: [{ year: 2024, left: 500 }, { year: 2025, left: 2000 }], credits: [{ year: 2025, left: 340 }, { year: 2024, left: null }] }, true],
    [{ losses: [{ year: 2024, left: 500 }, { year: 2025, left: 1999 }], credits: [{ year: 2025, left: 340 }] }, false],
  ])('už prevzaté %#', (f, want) => {
    expect(prevApplied(f, prev)).toBe(want)
  })
})

describe('postedText', () => {
  it.each([
    [{ posted: '', postedAmount: '0' }, ''],
    [{ posted: 'ID2026004', postedAmount: '1260' }, 'Daň 1 260,00 € je zaúčtovaná dokladom ID2026004 (591/341).'],
  ])('%#', (ct, want) => {
    expect(postedText(ct).replace(/\s/g, ' ')).toBe(want)
  })
})

describe('údaje do hlavičky priznania a pôvodné sumy', () => {
  it('SK NACE, činnosť a pôvodná výška straty tam a späť', () => {
    const f = corpTaxForm({ nace: '62.01.0', activity: 'Programovanie', losses: [{ year: 2023, left: '6000', total: '9000' }] })
    expect(f).toMatchObject({ nace: '62.01.0', activity: 'Programovanie', losses: [{ year: 2023, left: 6000, total: 9000 }] })
    expect(corpTaxPayload(f)).toMatchObject({ nace: '62.01.0', activity: 'Programovanie', losses: [{ year: 2023, left: '6000', total: '9000' }] })
  })
})
