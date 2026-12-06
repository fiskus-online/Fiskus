import { describe, expect, it } from 'vitest'
import { isMicro, notesBody, notesForm, notesMark, notesSections } from './notes.js'

const server = {
  year: 2026,
  basis: 'Účtovná závierka je riadna.',
  defaultPolicies: 'Majetok sa oceňuje obstarávacou cenou.\n\nZásoby váženým priemerom.',
  company: { name: 'Vzorová s.r.o.', address: 'Hlavná 1, 811 01 Bratislava', ico: '12345678' },
  input: { activity: 'Elektroinštalácie', prevApproved: null, liabilities5y: '0' },
  rows: [{ statement: 'aktíva', code: '01', label: 'SPOLU MAJETOK', current: '1000', previous: '0' }],
}
const money = (v) => `${v} €`

describe('notesForm a notesBody', () => {
  it('prázdny dátum a nulová suma sú prázdne polia a späť', () => {
    const f = notesForm(server)
    expect(f).toMatchObject({ activity: 'Elektroinštalácie', prevApproved: '', liabilities5y: '', notGoingConcern: false })
    expect(notesBody(f)).toMatchObject({ activity: 'Elektroinštalácie', prevApproved: null, liabilities5y: '0' })
  })
  it('suma so slovenskou čiarkou, neplatná suma', () => {
    expect(notesBody({ ...notesForm(server), liabilities5y: '12 000,50' }).liabilities5y).toBe('12000.50')
    expect(notesBody({ ...notesForm(server), liabilities5y: 'veľa' })).toBeNull()
  })
})

describe('notesSections', () => {
  it('prázdne články vynechá, zásady sú návrh Fiškusu', () => {
    const s = notesSections(server, money)
    expect(s.map((x) => x.title.split('.')[1])).toEqual([' I', ' III', ' IV'])
    expect(s[0].paragraphs[0]).toBe('Vzorová s.r.o., Hlavná 1, 811 01 Bratislava, IČO 12345678.')
    expect(s[1].paragraphs).toEqual([
      'Účtovná závierka je zostavená za predpokladu, že účtovná jednotka bude nepretržite pokračovať v činnosti.',
      'Majetok sa oceňuje obstarávacou cenou.',
      'Zásoby váženým priemerom.',
    ])
    expect(s[2].table).toBe(true)
  })
  it('zadané texty a čísla', () => {
    const n = { ...server, input: { ...server.input, policies: 'Vlastné zásady.', events: 'Zmena spoločníka.', liabilities5y: '12000', prevApproved: '2026-03-20', employees: '2,5' } }
    const s = notesSections(n, money)
    expect(s[0].paragraphs).toContain('Účtovná závierka za predchádzajúce účtovné obdobie bola schválená 20. 3. 2026.')
    expect(s[0].paragraphs).toContain('Priemerný prepočítaný počet zamestnancov: 2,5.')
    expect(s[1].paragraphs[1]).toBe('Vlastné zásady.')
    expect(s[2].paragraphs[0]).toBe('Záväzky so zostatkovou dobou splatnosti dlhšou ako päť rokov: 12000 €.')
    expect(s.at(-1).title).toMatch(/^Čl. VI\./)
    expect(notesSections(null, money)).toEqual([])
  })
})

describe('poznámky mikro účtovnej jednotky (Úč MÚJ 3-01)', () => {
  const micro = { ...server, form: 'muj', rows: [], input: { employees: '1' } }

  it('označenie podľa vzoru závierky', () => {
    expect(isMicro(micro)).toBe(true)
    expect(isMicro(server)).toBe(false)
    expect(notesMark(micro)).toBe('Úč MÚJ 3-01')
    expect(notesMark({ form: 'pod' })).toBe('Úč POD 3-01')
    expect(notesMark(null)).toBe('Úč POD 3-01')
  })

  it('bez ďalších údajov má iba čl. I a II s návrhom zásad', () => {
    const s = notesSections(micro, money)
    expect(s.map((x) => x.title)).toEqual(['Čl. I. Všeobecné údaje', 'Čl. II. Informácie o prijatých postupoch'])
    expect(s[0].paragraphs).toEqual(['Vzorová s.r.o., Hlavná 1, 811 01 Bratislava, IČO 12345678.', 'Účtovná závierka je riadna.', 'Priemerný prepočítaný počet zamestnancov: 1.'])
    expect(s[1].paragraphs).toEqual([
      'Účtovná závierka je zostavená za predpokladu, že účtovná jednotka bude nepretržite pokračovať vo svojej činnosti.',
      'Majetok sa oceňuje obstarávacou cenou.',
      'Zásoby váženým priemerom.',
    ])
    expect(s.some((x) => x.table)).toBe(false)
  })

  it('čl. III a ďalšie informácie v poradí osnovy', () => {
    const n = {
      ...micro,
      input: {
        notGoingConcern: true, policies: 'Vlastné zásady.', policyChanges: 'Bez zmien.', subsidies: 'Dotácia do výnosov.', errors: 'Oprava 2025.',
        unusual: 'Predaj budovy.', liabilities5y: '12000', secured: 'Úver zabezpečený záložným právom.', ownShares: 'Žiadne.', bodies: 'Pôžička konateľovi 5 000 €.',
        offBalance: 'Operatívny prenájom auta.', contingent: 'Súdny spor.', publicService: 'Neposkytuje.', events: 'Požiar skladu.', other: 'Iné.',
        activity: 'do osnovy mikro nepatrí', prevApproved: '2026-03-20',
      },
    }
    const s = notesSections(n, money)
    expect(s.map((x) => x.title)).toEqual([
      'Čl. I. Všeobecné údaje',
      'Čl. II. Informácie o prijatých postupoch',
      'Čl. III. Informácie, ktoré vysvetľujú a dopĺňajú súvahu a výkaz ziskov a strát',
      'Ďalšie informácie',
    ])
    expect(s[0].paragraphs.join(' ')).not.toContain('do osnovy mikro nepatrí')
    expect(s[1].paragraphs).toEqual([
      'Účtovná závierka nie je zostavená za predpokladu nepretržitého pokračovania v činnosti.',
      'Vlastné zásady.', 'Bez zmien.', 'Dotácia do výnosov.', 'Oprava 2025.',
    ])
    expect(s[2].paragraphs).toEqual([
      'Predaj budovy.',
      'Záväzky so zostatkovou dobou splatnosti dlhšou ako päť rokov: 12000 €.',
      'Úver zabezpečený záložným právom.', 'Žiadne.', 'Pôžička konateľovi 5 000 €.', 'Operatívny prenájom auta.', 'Súdny spor.', 'Neposkytuje.',
    ])
    expect(s[3].paragraphs).toEqual(['Požiar skladu.', 'Iné.'])
  })

  it('formulár nesie body osnovy mikro účtovnej jednotky', () => {
    const f = notesForm({ input: { policyChanges: 'Zmena.', subsidies: 'Dotácia.', ownShares: 'Podiel.', publicService: 'Nie.' } })
    expect([f.policyChanges, f.subsidies, f.ownShares, f.publicService]).toEqual(['Zmena.', 'Dotácia.', 'Podiel.', 'Nie.'])
    const b = notesBody({ ...f, subsidies: '  Dotácia.  ' })
    expect(b.subsidies).toBe('Dotácia.')
    expect(b.ownShares).toBe('Podiel.')
  })
})
