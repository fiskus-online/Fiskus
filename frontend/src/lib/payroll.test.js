import { describe, expect, it } from 'vitest'
import {
  certificateLines,
  monthGrid,
  settleLines, settleMonthOptions,
  filterSettlements, settlementFromForm, settlementOutcome, settlementToForm,
  postingPairs, payTotal, payDefault, paySettingsForm,
  activeIn, addSickSpells, attendanceSick, sickSpellText, attendanceObstacle, isAgreement, attendanceOvertime, attendanceLeave, attendanceManual, attendanceNote, surchargeLines, surchargeText, contractLabel, dec4, hasAttendanceHours, employeeFromForm, filterLeaves, healthInsurersOf, leaveDays, leaveFromForm, leaveKindLabel, leaveToForm, weeksLabel, employeeName, employeeState, employeeToForm, filterEmployees, inputFromForm, inputToForm, newEmployee, careText, prehladToast, annualReportLines, annualReportSummary, hlasenieToast,
  oopAllowed, periodLabel, shiftMonth,
  compPayOptions, overtimeFundOptions, roundOptions, compTimeNote, monthsText, overtimePaidHours, overtimePercent, rateFields, rateHint, ratesFromForm, ratesSummary, ratesToForm,
} from './payroll.js'

const list = [
  { id: 1, firstName: 'Jana', lastName: 'Nová', contract: 'tpp', insurer: '25', start: '2026-01-01', end: '', position: 'účtovníčka' },
  { id: 2, firstName: 'Peter', lastName: 'Šťastný', contract: 'dovp', insurer: '24', start: '2026-03-01', end: '2026-03-31' },
]

describe('mzdy', () => {
  it('meno a druh', () => {
    expect(employeeName({ title: 'Ing.', firstName: 'Jana', lastName: 'Nová' })).toBe('Ing. Jana Nová')
    expect(contractLabel('dobps')).toBe('Dohoda o brigádnickej práci študentov')
  })

  it.each([
    ['2026-02', [1]],
    ['2026-03', [1, 2]],
    ['2026-04', [1]],
  ])('aktívni v %s', (ym, ids) => {
    expect(list.filter((e) => activeIn(e, ym)).map((e) => e.id)).toEqual(ids)
  })

  it('stav k mesiacu', () => {
    expect(employeeState(list[1], '2026-02').label).toBe('nastúpi')
    expect(employeeState(list[1], '2026-03').label).toBe('pracuje')
    expect(employeeState(list[1], '2026-05').label).toBe('ukončený')
  })

  it.each([
    [{ search: 'stastny' }, [2]],
    [{ search: 'dohoda vykonanie' }, []],
    [{ search: 'dohoda vykonaní' }, [2]],
    [{ search: 'VšZP' }, [1]],
    [{ search: 'uctovnicka' }, [1]],
    [{ all: false, ym: '2026-04' }, [1]],
  ])('hľadanie %o', (f, ids) => expect(filterEmployees(list, f).map((e) => e.id)).toEqual(ids))

  it('výnimka 200 € iba pri DoBPŠ a dôchodcovi na dohode', () => {
    expect(oopAllowed({ contract: 'dobps' })).toBe(true)
    expect(oopAllowed({ contract: 'dovp', pension: 'old' })).toBe(true)
    expect(oopAllowed({ contract: 'tpp', pension: 'old' })).toBe(false)
    expect(oopAllowed({ contract: 'dopc', pension: '' })).toBe(false)
  })

  it('formulár zamestnanca', () => {
    const f = newEmployee(new Date(2026, 2, 15))
    expect(f.start).toBe('2026-03-01')
    const body = employeeFromForm({ ...f, lastName: 'Nová', wage: '1 500,50', contract: 'dovp', regular: false, oop: true, bonus: false, children: [{ name: 'x' }] })
    expect(body).toMatchObject({ wage: '1500.50', hours: '40', regular: false, oop: false, children: [] })
    expect(employeeFromForm({ ...f, contract: 'tpp', regular: false }).regular).toBe(true)
    const back = employeeToForm({ ...body, wage: '1500.50', children: [{ name: 'Ema', rc: '130620/0005' }] })
    expect(back.wage).toBe('1500,50')
    expect(back.children[0].months).toHaveLength(12)
  })

  it('vstupy mesiaca', () => {
    const f = inputToForm({ employeeId: 3, hours: '12.5', extra: '0', sickPay: '40.00' })
    expect(f).toMatchObject({ hours: '12,5', extra: '', sickPay: '40,00' })
    expect(inputFromForm({ ...f, extra: '' })).toMatchObject({ employeeId: 3, hours: '12.5', extra: '0', sickPay: '40.00' })
  })

  it.each([
    ['s obdobím', { downtimeHours: '16', downtimeFrom: '2026-10-05', downtimeTo: '2026-10-06' }, { downtimeHours: '16', downtimeFrom: '2026-10-05', downtimeTo: '2026-10-06' }],
    ['bez prestoja', {}, { downtimeHours: '0', downtimeFrom: '', downtimeTo: '' }],
  ])('náhrada mzdy z prevádzkových dôvodov tam a späť: %s', (_, input, want) => {
    const f = inputToForm({ employeeId: 1, ...input })
    expect(f.downtimeFrom === null || f.downtimeFrom instanceof Date).toBe(true)
    expect(inputFromForm(f)).toMatchObject(want)
  })

  it.each([
    [{ contract: 'tpp', careFrom: '2026-10-26', careTo: '' }, { careFrom: '2026-10-26', careTo: '' }],
    [{ contract: 'tpp', careFrom: '', careTo: '2026-12-01' }, { careFrom: '', careTo: '' }],
    [{ contract: 'dovp', careFrom: '2026-10-26', careTo: '2026-12-01' }, { careFrom: '', careTo: '' }],
  ])('starostlivosť o dieťa v požiadavke %j', (f, want) => {
    expect(employeeFromForm({ ...newEmployee(), wage: '1', ...f })).toMatchObject(want)
  })

  it.each([
    [{ careFrom: '' }, ''],
    [null, ''],
    [{ careFrom: '2026-10-26', careTo: '' }, 'od 26. 10. 2026, trvá'],
    [{ careFrom: '2026-10-05', careTo: '2026-10-20' }, 'od 5. 10. 2026 do 20. 10. 2026'],
  ])('careText %j', (e, want) => {
    expect(careText(e).replace(/\s/g, ' ')).toBe(want)
  })

  it.each([
    [[{ start: '2026-04-20', end: '' }], [{ start: '2026-04-20', end: '' }]],
    [[{ start: '2026-04-20', end: '2026-04-30' }], [{ start: '2026-04-20', end: '2026-04-30' }]],
    [[], []],
  ])('PN vo formulári %j', (sick, back) => {
    const f = inputToForm({ employeeId: 1, sick, leaveHours: '16', dvz: '52.6027' })
    expect(f.leaveHours).toBe('16')
    expect(f.dvz).toBe('52,6027')
    f.sick.push({ start: null, end: null }) // prázdny riadok sa neodošle
    expect(inputFromForm(f).sick).toEqual(back)
    expect(inputFromForm(f).dvz).toBe('52.6027')
  })

  it.each([
    ['8.6538', '8,6538'],
    ['52.6', '52,6000'],
    ['10', '10,0000'],
  ])('dec4 %s', (v, out) => expect(dec4(v)).toBe(out))

  it('obdobie', () => {
    expect(periodLabel(2026, 3)).toBe('marec 2026')
    expect(shiftMonth(2026, 1, -1)).toEqual({ year: 2025, month: 12 })
    expect(shiftMonth(2026, 12, 1)).toEqual({ year: 2027, month: 1 })
  })
  it('dvojice zaúčtovania miezd', () => {
    const lines = [
      { account: '521', debit: '1500.00', credit: '0' },
      { account: '331', debit: '0', credit: '1500.00' },
      { account: '331', debit: '34.52', credit: '0' },
      { account: '379', debit: '0', credit: '34.52' },
    ]
    expect(postingPairs(lines)).toEqual([
      { md: '521', d: '331', amount: '1500.00', label: 'Hrubé mzdy' },
      { md: '331', d: '379', amount: '34.52', label: 'Zrážky zo mzdy' },
    ])
    expect(postingPairs()).toEqual([])
  })
  it('úhrady miezd: súčet a predvýber', () => {
    const pays = [
      { key: 'wage:1', amount: '1100.10' },
      { key: 'social', amount: '550.65' },
      { key: 'tax', amount: '-10.00', problem: 'nie je čo odviesť' },
    ]
    expect(payTotal(pays, ['wage:1', 'social'])).toBe('1650.75')
    expect(payTotal(pays, [])).toBe('0.00')
    expect(payDefault(pays)).toEqual(['wage:1', 'social'])
    const f = paySettingsForm({ socialVs: '1234567890', health: { 25: { iban: 'SK1', vs: '9' } } })
    expect(f.socialVs).toBe('1234567890')
    expect(f.health['25']).toEqual({ iban: 'SK1', vs: '9' })
    expect(f.health['24']).toEqual({ iban: '', vs: '' })
    expect(f.payDay).toBe(null)
    expect(paySettingsForm({ payDay: 10 }).payDay).toBe(10)
    expect(paySettingsForm().refundIban).toBe('')
    expect(paySettingsForm({ refundIban: 'SK31' }).refundIban).toBe('SK31')
  })
  it('ročné zúčtovanie: filter, výsledok, formulár', () => {
    const list = [
      { employee: { firstName: 'Jana', lastName: 'Nová', position: 'účtovníčka' }, request: { requested: true } },
      { employee: { firstName: 'Peter', lastName: 'Malý' }, request: {} },
    ]
    expect(filterSettlements(list, { search: 'nova' }).length).toBe(1)
    expect(filterSettlements(list, { requested: true }).length).toBe(1)
    expect(filterSettlements(list).length).toBe(2)
    expect(settlementOutcome('12.50')).toMatch(/nedoplatok/)
    expect(settlementOutcome('-3.00')).toMatch(/preplatok/)
    expect(settlementOutcome('0.00')).toBe('bez rozdielu')
    const f = settlementToForm({ requested: true, dds: '60.00', spouse: { name: 'Eva', months: 6, ownIncome: '100.00' } })
    expect(f.spouse).toBe(true)
    expect(settlementFromForm({ ...f, otherIncome: '1 000,50' })).toMatchObject({
      requested: true, dds: '60.00', spouse: { name: 'Eva', months: 6, ownIncome: '100.00' }, otherIncome: '1000.50', otherPrepaid: '0',
    })
    expect(settlementFromForm({ ...settlementToForm({}), spouse: false }).spouse).toBe(null)
  })
  it('ročné zúčtovanie vo mzde', () => {
    expect(settleLines({ settleTax: '-120.50', settleBonus: '30.00' })).toEqual([
      { label: 'Ročné zúčtovanie — preplatok dane', sign: '+', amount: '120.50' },
      { label: 'Ročné zúčtovanie — doplatok bonusu', sign: '+', amount: '30.00' },
    ])
    expect(settleLines({ settleTax: '5.00', settleBonus: '-2.00' }).map((l) => l.sign)).toEqual(['−', '−'])
    expect(settleLines({ settleTax: '0.00' })).toEqual([])
    const o = settleMonthOptions(2026)
    expect(o.length).toBe(5)
    expect(o[3]).toEqual({ label: 'mzda za marec 2027', value: '2027-03' })
  })
})

describe('potvrdenie o príjmoch', () => {
  it.each([
    [[], 0],
    [[1, 2, 3], 3],
    [[1, 12], 2],
  ])('mriežka mesiacov %j', (months, marked) => {
    const g = monthGrid(months)
    expect(g).toHaveLength(12)
    expect(g.filter(Boolean)).toHaveLength(marked)
    months.forEach((m) => expect(g[m - 1]).toBe(true))
  })
  it('riadky potvrdenia majú kódy zo servera', () => {
    expect(certificateLines.map(([c]) => c)).toEqual(['01', '01a', '02', '02a', '02b', '03', '04', '11'])
  })
})

describe('výkazy zdravotných poisťovní', () => {
  it.each([
    [[], []],
    [[{ employee: { insurer: '25' } }, { employee: { insurer: '24' } }, { employee: { insurer: '25' } }], ['24', '25']],
    [[{ employee: { insurer: '' } }, { employee: { insurer: '27' } }], ['27']],
  ])('poisťovne %#', (rows, out) => expect(healthInsurersOf(rows)).toEqual(out))
})

describe('dovolenky', () => {
  const list = [
    { employee: { id: 1, firstName: 'Jana', lastName: 'Stála', position: 'účtovníčka' } },
    { employee: { id: 2, firstName: 'Peter', lastName: 'Nový', position: 'technik' } },
  ]
  it.each([
    ['', 2],
    ['stala', 1],
    ['uctovnicka jana', 1],
    ['technik jana', 0],
  ])('hľadanie „%s“', (q, n) => expect(filterLeaves(list, q)).toHaveLength(n))
  it.each([
    ['12.50', '12,5'],
    ['20.00', '20'],
    ['0.00', '0'],
    ['-1.50', '-1,5'],
  ])('dni %s', (v, out) => expect(leaveDays(v)).toBe(out))
  it.each([
    [4, '4 týždne'],
    [5, '5 týždňov'],
    [1, '1 týždeň'],
  ])('výmera %i', (n, out) => expect(weeksLabel(n)).toBe(out))
  it('druh nároku a formulár prenosu', () => {
    expect(leaveKindLabel('pomerna')).toBe('pomerná časť')
    expect(leaveToForm({ carrySet: true, carry: '2.50', note: 'x' })).toMatchObject({ carrySet: true, carry: '2,5', note: 'x', cut: false, unexcused: '' })
    expect(leaveFromForm({ carrySet: true, carry: '2,5', note: 'x' })).toMatchObject({ carrySet: true, carry: '2.5', note: 'x' })
    expect(leaveFromForm({ carrySet: false, carry: '7', note: '' })).toMatchObject({ carrySet: false, carry: '0', note: '' })
  })
  it.each([
    [{ cut: true, missedSet: true, missed: '121' }, { cut: true, missedSet: true, missed: 121, unexcused: '0', unexcusedRate: 0 }],
    [{ cut: false, missedSet: true, missed: '121' }, { cut: false, missedSet: false, missed: 0 }],
    [{ cut: true, missedSet: false, missed: '50' }, { cut: true, missedSet: false, missed: 0 }],
    [{ unexcused: '1,5', unexcusedRate: 2 }, { unexcused: '1.5', unexcusedRate: 2 }],
    [{ unexcused: '', unexcusedRate: 2 }, { unexcused: '0', unexcusedRate: 0 }],
  ])('krátenie dovolenky vo formulári %j', (f, out) => {
    expect(leaveFromForm(f)).toMatchObject(out)
  })
  it('krátenie zo servera do formulára', () => {
    expect(leaveToForm({ cut: true, missedSet: true, missed: 121, unexcused: '1.50', unexcusedRate: 2 })).toMatchObject({
      cut: true, missedSet: true, missed: '121', unexcused: '1,5', unexcusedRate: 2,
    })
    expect(leaveToForm({ cut: true })).toMatchObject({ missedSet: false, missed: '', unexcusedRate: 1 })
  })
  it('výmera dovolenky len pri pracovnom pomere', () => {
    expect(employeeFromForm({ contract: 'tpp', leaveWeeks: 6, childCare: true, children: [] })).toMatchObject({ leaveWeeks: 6, childCare: true })
    expect(employeeFromForm({ contract: 'tpp', leaveWeeks: null, children: [] })).toMatchObject({ leaveWeeks: 0, childCare: false })
    expect(employeeFromForm({ contract: 'dovp', leaveWeeks: 6, childCare: true, children: [] })).toMatchObject({ leaveWeeks: 0, childCare: false })
  })
})

describe('dochádzka vo mzdách', () => {
  it.each([
    [undefined, null],
    [{ hours: '12.58', problems: 0, open: false }, { text: 'Z dochádzky 12,58 h', usable: true }],
    [{ hours: '8.00', problems: 1, open: false }, { text: 'Z dochádzky 8,00 h — 1 deň treba skontrolovať', usable: false }],
    [{ hours: '8.00', problems: 3, open: true }, { text: 'Z dochádzky 8,00 h — 3 dni treba skontrolovať', usable: false }],
    [{ hours: '4.00', problems: 0, open: true }, { text: 'Z dochádzky 4,00 h — zmena ešte trvá', usable: false }],
  ])('poznámka %j', (att, out) => expect(attendanceNote(att)).toEqual(out))
  it.each([
    [[{ employee: { id: 1, hourly: true } }], { 1: { hours: '1.00' } }, true],
    [[{ employee: { id: 1, hourly: false } }], { 1: { hours: '1.00' } }, false],
    [[{ employee: { id: 1, hourly: true } }], {}, false],
    [[{ employee: { id: 1, hourly: true } }], null, false],
  ])('tlačidlo prevzatia hodín %#', (rows, att, out) => expect(hasAttendanceHours(rows, att)).toBe(out))
  it.each([
    ['zvýhodnenie z dochádzky', [{ employee: { id: 1, hourly: false }, input: {} }], { 1: { surcharge: { total: '12.62' } } }, true],
    ['bez zvýhodnenia', [{ employee: { id: 1, hourly: false }, input: {} }], { 1: { surcharge: { total: '0' } } }, false],
    ['skôr prevzaté zvýhodnenie sa dá vynulovať', [{ employee: { id: 1, hourly: false }, input: { surcharges: '12.62' } }], { 1: { surcharge: { total: '0' } } }, true],
    ['bez dochádzky', [{ employee: { id: 1, hourly: false }, input: { surcharges: '12.62' } }], {}, false],
  ])('prevzatie z dochádzky: %s', (_, rows, att, out) => expect(hasAttendanceHours(rows, att)).toBe(out))

  it('zvýhodnenia z dochádzky: riadky a text', () => {
    const att = { extra: { night: '6.00', saturday: '0', sunday: '0', holiday: '8.00' }, surcharge: { night: '12.62', saturday: '0', sunday: '0', holiday: '80.31', total: '92.93' } }
    expect(surchargeLines(att)).toEqual({
      lines: [
        { label: 'noc', hours: '6,00', amount: '12.62' },
        { label: 'sviatok', hours: '8,00', amount: '80.31' },
      ],
      total: '92.93',
    })
    expect(surchargeText(att)).toBe('noc 6,00 h = 12,62 €, sviatok 8,00 h = 80,31 €')
    expect(surchargeLines(null)).toEqual({ lines: [], total: '0' })
    expect(surchargeText({ hours: '8.00' })).toBe('')
  })

  it('dovolenka a služobná cesta z dochádzky', () => {
    expect(attendanceLeave({ leaveHours: '20.00' })).toEqual({ text: 'Dovolenka v dochádzke 20,00 h', value: '20,00' })
    expect(attendanceLeave({ leaveHours: '0.00' })).toBeNull()
    expect(attendanceLeave(undefined)).toBeNull()
    expect(attendanceNote({ hours: '14.00', tripHours: '6.00' }).text).toBe('Z dochádzky 14,00 h (z toho služobná cesta 6,00 h)')
    expect(hasAttendanceHours([{ employee: { id: 1, hourly: false }, input: {} }], { 1: { leaveHours: '8.00' } })).toBe(true)
  })

  it.each([
    [{ sickHours: '16.00', paidHours: '0.00' }, 'V dochádzke je aj PN 16,00 h — zadajte PN nižšie ručne'],
    [{ sickHours: '8.00', paidHours: '1.50' }, 'V dochádzke je aj PN 8,00 h — zadajte PN nižšie ručne'],
    [{ sickHours: '0.00', paidHours: '2.00' }, ''],
    [undefined, ''],
    [{ sickHours: '16.00', sick: [{ start: '2026-10-05', end: '2026-10-06' }] }, ''],
  ])('PN z dochádzky treba zadať ručne %#', (att, out) => expect(attendanceManual(att)).toBe(out))

  it.each([
    ['obdobie', { start: '2026-10-05', end: '2026-10-09' }, '5. 10. 2026 – 9. 10. 2026'],
    ['jeden deň', { start: '2026-10-07', end: '2026-10-07' }, '7. 10. 2026'],
    ['trvá', { start: '2026-10-20', end: '' }, 'od 20. 10. 2026 (trvá)'],
  ])('obdobie PN: %s', (_, s, out) => expect(sickSpellText(s)).toBe(out))

  it('PN z dochádzky: riadok a doplnenie formulára', () => {
    const spells = [{ start: '2026-10-05', end: '2026-10-09' }, { start: '2026-10-20', end: '' }]
    expect(attendanceSick({ sick: spells })).toEqual({ text: 'PN v dochádzke: 5. 10. 2026 – 9. 10. 2026, od 20. 10. 2026 (trvá)', spells })
    expect(attendanceSick({ sickHours: '8.00' })).toBeNull()
    expect(attendanceSick(undefined)).toBeNull()
    expect(hasAttendanceHours([{ employee: { id: 1, hourly: false }, input: {} }], { 1: { sick: spells } })).toBe(true)

    const iso = (list) => list.map((s) => [s.start && inputFromForm({ sick: [s] }).sick[0].start, s.end && inputFromForm({ sick: [s] }).sick[0].end])
    // prázdny formulár dostane obe PN; trvajúca ostane bez konca
    expect(iso(addSickSpells([], spells))).toEqual([['2026-10-05', '2026-10-09'], ['2026-10-20', null]])
    // PN s upraveným koncom ostáva, prázdny riadok zmizne, nová sa zaradí podľa dátumu
    const form = inputToForm({ sick: [{ start: '2026-10-20', end: '2026-10-25' }] }).sick
    form.push({ start: null, end: null })
    expect(iso(addSickSpells(form, spells))).toEqual([['2026-10-05', '2026-10-09'], ['2026-10-20', '2026-10-25']])
  })

  it.each([
    [{ paidHours: '3.50' }, { contract: 'tpp' }, { text: 'Lekár a sprevádzanie v dochádzke 3,50 h', value: '3,50' }],
    [{ paidHours: '2.00' }, { contract: 'dobps' }, { text: 'Lekár a sprevádzanie v dochádzke 2,00 h — pri dohode bez náhrady mzdy', value: '' }],
    [{ paidHours: '0.00' }, { contract: 'tpp' }, null],
    [{ paidHours: '11.00', unpaidHours: '2.00' }, { contract: 'tpp' }, { text: 'Lekár a sprevádzanie v dochádzke 11,00 h; ďalších 2,00 h je nad ročný limit — bez náhrady mzdy', value: '11,00' }],
    [{ paidHours: '0.00', unpaidHours: '4.00' }, { contract: 'tpp' }, { text: 'Lekár a sprevádzanie v dochádzke 4,00 h — nad ročný limit, bez náhrady mzdy', value: '' }],
    [undefined, { contract: 'tpp' }, null],
  ])('lekár z dochádzky %#', (att, e, out) => expect(attendanceObstacle(att, e)).toEqual(out))

  it('lekár z dochádzky sa dá prevziať, pri dohode nie', () => {
    const att = { 1: { paidHours: '2.00' } }
    expect(hasAttendanceHours([{ employee: { id: 1, hourly: false, contract: 'tpp' }, input: {} }], att)).toBe(true)
    expect(hasAttendanceHours([{ employee: { id: 1, hourly: false, contract: 'dopc' }, input: {} }], att)).toBe(false)
    expect(inputFromForm({ ...inputToForm({ employeeId: 1, obstacleHours: '3.5' }) }).obstacleHours).toBe('3.5')
  })

  it.each([
    [{ overHours: '3.50' }, { hourly: false }, { text: 'V dochádzke je 3,50 h nad fond pracovného času', value: '3,50' }],
    [{ overHours: '3.50' }, { hourly: true }, null],
    [{ overHours: '0.00' }, { hourly: false }, null],
    [undefined, { hourly: false }, null],
  ])('návrh nadčasu z dochádzky %#', (att, e, out) => expect(attendanceOvertime(att, e)).toEqual(out))

  it.each([['tpp', false], ['dopc', true], ['dovp', true], ['dobps', true], [undefined, false]])('dohoda %s', (c, out) => expect(isAgreement(c)).toBe(out))

  it('nadčas vo formulári mzdy', () => {
    expect(inputToForm({ employeeId: 1, overtimeHours: '6.25' }).overtimeHours).toBe('6,25')
    expect(inputFromForm({ ...inputToForm({ employeeId: 1 }), overtimeHours: '6,25' }).overtimeHours).toBe('6.25')
  })

  it('zvýhodnenia vo formulári mzdy', () => {
    expect(inputToForm({ employeeId: 1, surcharges: '103.45' }).surcharges).toBe('103,45')
    expect(inputFromForm({ ...inputToForm({ employeeId: 1 }), surcharges: '103,45' }).surcharges).toBe('103.45')
  })
})

describe('sadzby zvýhodnení', () => {
  const legal = { night: 40, saturday: 50, sunday: 100, overtime: 25 }
  const min = { night: 35, saturday: 45, sunday: 90, overtime: 25 }
  const noRules = { overtimeAvgFund: false, roundNearest: false, doctorDays: '', escortDays: '', downtimePercent: '' }
  const zeroRules = { overtimeAvgFund: false, roundNearest: false, doctorDays: 0, escortDays: 0, downtimePercent: 0 }
  it.each([
    ['zákonné sadzby', { rates: legal, comp: { payNow: false, months: 4 } }, { night: '40', saturday: '50', sunday: '100', overtime: '25', compPayNow: false, compMonths: '4', ...noRules }],
    ['mzda za nadčas hneď a vlastné pravidlá', { rates: legal, comp: { payNow: true, months: 6 }, rules: { overtimeAvgFund: true, roundNearest: false, doctorDays: 10, escortDays: 7, downtimePercent: 80 } }, { night: '40', saturday: '50', sunday: '100', overtime: '25', compPayNow: true, compMonths: '6', overtimeAvgFund: true, roundNearest: false, doctorDays: '10', escortDays: '7', downtimePercent: '80' }],
    ['bez údajov', undefined, { night: '', saturday: '', sunday: '', overtime: '', compPayNow: false, compMonths: '', ...noRules }],
  ])('formulár: %s', (_, rv, want) => expect(ratesToForm(rv)).toEqual(want))
  it.each([
    ['čísla', { night: '50', saturday: ' 45 ', sunday: '100 %', overtime: '35', compPayNow: true, compMonths: '6', roundNearest: true, doctorDays: '10', downtimePercent: '75' }, { night: 50, saturday: 45, sunday: 100, overtime: 35, comp: { payNow: true, months: 6 }, rules: { overtimeAvgFund: false, roundNearest: true, doctorDays: 10, escortDays: 0, downtimePercent: 75 } }],
    ['prázdne je zákonná sadzba', { night: '', overtime: '35' }, { night: 0, saturday: 0, sunday: 0, overtime: 35, comp: { payNow: false, months: 0 }, rules: zeroRules }],
    ['nečíslo nechá odmietnuť server', { night: 'veľa', saturday: '4,5', compMonths: 'rok' }, { night: -1, saturday: -1, sunday: 0, overtime: 0, comp: { payNow: false, months: -1 }, rules: zeroRules }],
  ])('požiadavka: %s', (_, f, want) => expect(ratesFromForm(f)).toEqual(want))
  it('nápoveda ukáže zákonnú a najnižšiu sadzbu', () => {
    const rv = { default: legal, min }
    expect(rateHint(rv, 'night')).toBe('zákon 40 %, pri pravidelnej práci najmenej 35 %')
    expect(rateHint(rv, 'overtime')).toBe('zákon najmenej 25 %')
    expect(rateHint({}, 'night')).toBe('')
  })
  it.each([
    ['zákonné', { rates: legal, default: legal, custom: false }, ''],
    ['vlastné', { rates: { ...legal, night: 50, overtime: 35 }, default: legal, custom: true }, 'noc 50 %, nadčas 35 %'],
  ])('zhrnutie: %s', (_, rv, want) => expect(ratesSummary(rv)).toBe(want))
  it('sadzba nadčasu na páske', () => {
    expect(overtimePercent({ overtimePercent: 35 })).toBe(35)
    expect(overtimePercent({})).toBe(25)
    expect(rateFields.map(([k]) => k)).toEqual(['night', 'saturday', 'sunday', 'overtime'])
  })
})

describe('náhradné voľno za nadčas', () => {
  it.each([
    ['bez nároku', undefined, null],
    ['vyčerpané', { earned: '8.00', taken: '8.00', left: '0.00', overdue: '0.00' }, { text: 'Náhradné voľno za nadčas: nárok 8,00 h, čerpané 8,00 h — vyčerpané', warn: false }],
    ['ostáva s lehotou', { earned: '8.00', taken: '6.00', left: '2.00', overdue: '0.00', due: '2027-01' },
      { text: 'Náhradné voľno za nadčas: nárok 8,00 h, čerpané 6,00 h, ostáva 2,00 h — vyčerpať do konca mesiaca január 2027', warn: false }],
    ['po vlastnej lehote', { earned: '8.00', taken: '0.00', left: '8.00', overdue: '8.00', months: 6 },
      { text: 'Náhradné voľno za nadčas: nárok 8,00 h, čerpané 0,00 h, ostáva 8,00 h — z toho 8,00 h po lehote 6 mesiacov, patrí za ne zvýhodnenie', warn: true }],
    ['po lehote', { earned: '8.00', taken: '6.00', left: '2.00', overdue: '2.00' },
      { text: 'Náhradné voľno za nadčas: nárok 8,00 h, čerpané 6,00 h, ostáva 2,00 h — z toho 2,00 h po lehote 4 mesiacov, patrí za ne zvýhodnenie', warn: true }],
  ])('riadok v detaile: %s', (_, comp, out) => expect(compTimeNote(comp)).toEqual(out))

  it('hodiny nadčasu so mzdou na páske', () => {
    expect(overtimePaidHours({ input: { overtimeHours: '10.00' }, result: { overtimePaidHours: '6.00' } })).toBe('6.00')
    expect(overtimePaidHours({ input: { overtimeHours: '10.00' }, result: {} })).toBe('10.00')
  })

  it.each([
    ['mzda hneď, mesačná mzda', { id: 1, hourly: false, contract: 'tpp' }, true, true],
    ['mzda pri čerpaní', { id: 1, hourly: false, contract: 'tpp' }, false, false],
    ['hodinová mzda', { id: 1, hourly: true, contract: 'dobps' }, true, true],
  ])('čerpané voľno z dochádzky: %s', (_, employee, payNow, out) =>
    expect(hasAttendanceHours([{ employee, input: {} }], { 1: { compHours: '6.00' } }, payNow)).toBe(out))

  it('formulár nesie hodiny za náhradné voľno', () => {
    const f = inputToForm({ employeeId: 1, overtimeHours: '10.00', overtimeCompHours: '4.00', compTakenHours: '6.00' })
    expect(f.overtimeCompHours).toBe('4,00')
    expect(inputFromForm(f).overtimeCompHours).toBe('4.00')
    expect(inputFromForm(f).compTakenHours).toBe('6.00')
    expect(monthsText(1)).toBe('1 mesiaca')
    expect(monthsText(undefined)).toBe('4 mesiacov')
    expect(compPayOptions.map((o) => o.value)).toEqual([false, true])
    expect(overtimeFundOptions.map((o) => o.value)).toEqual([false, true])
    expect(roundOptions.map((o) => o.value)).toEqual([false, true])
  })
})

describe('prehladToast', () => {
  it.each([
    [{ r01: '170.10', a: '0', c: '0', r08: '170.10' }, 'prehlad-2026-10.xml načítajte na portáli finančnej správy (formulár PREHLADv26). preddavky 170,10 €, odvod 170,10 €.'],
    [{ r01: '290', a: '100', c: '0', r08: '190' }, 'prehlad-2026-10.xml načítajte na portáli finančnej správy (formulár PREHLADv26). preddavky 290,00 €, daňový bonus 100,00 €, odvod 190,00 €.'],
    [{ r01: '30', a: '200', c: '170', r08: '0' }, 'prehlad-2026-10.xml načítajte na portáli finančnej správy (formulár PREHLADv26). preddavky 30,00 €, daňový bonus 200,00 €, z toho 170,00 € z vlastných prostriedkov — o vrátenie požiadajte v III. časti na portáli, alebo zadajte účet na vrátenie bonusu v Platobných údajoch, odvod 0,00 €.'],
    [{ r01: '30', a: '200', c: '170', refund: '170', r08: '0' }, 'prehlad-2026-10.xml načítajte na portáli finančnej správy (formulár PREHLADv26). preddavky 30,00 €, daňový bonus 200,00 €, z toho 170,00 € z vlastných prostriedkov — o poukázanie na váš účet žiada III. časť prehľadu, odvod 0,00 €.'],
  ])('%j', (t, want) => {
    expect(prehladToast('prehlad-2026-10.xml', t).replace(/\s/g, ' ')).toBe(want)
  })
})

describe('ročné hlásenie o vyúčtovaní dane', () => {
  const base = { r00: '8100.00', r01: '620.40', r02: '0.00', r04: '620.40', r05: '0.00', r08: '620.40', r09: '620.40', r10: '0.00', r11: '0.00', a: '0.00', b: '0.00', c: '0.00' }
  it.each([
    ['bez bonusu a rozdielu', base, ['0', '1', '4', '8', '9']],
    ['bonus z vlastných prostriedkov', { ...base, r05: '-120.00', a: '300.00', b: '120.00', c: '180.00' }, ['0', '1', '4', '5', '8', '9', 'A', 'B', 'C']],
    ['ročné zúčtovanie a nedoplatok', { ...base, r02: '-15.30', r11: '10.00' }, ['0', '1', '2', '4', '8', '9', '11']],
    ['preplatok', { ...base, r10: '-30.00' }, ['0', '1', '4', '8', '9', '10']],
  ])('riadky: %s', (_, t, rows) => {
    expect(annualReportLines(t).map((l) => l.row)).toEqual(rows)
  })
  it('riadky majú sumy a zvýraznenie', () => {
    const lines = annualReportLines({ ...base, r11: '10.00' })
    expect({ ...lines[0], amount: lines[0].amount.replace(/\s/g, ' ') }).toEqual({ row: '0', label: 'Zúčtované a vyplatené zdaniteľné príjmy', amount: '8 100,00', strong: false })
    expect(lines.filter((l) => l.strong).map((l) => l.row)).toEqual(['8', '11'])
    expect(annualReportLines(null)).toEqual([])
  })
  it.each([
    [{ partIV: 2, partV: 1, settledOn: '2026-03-20' }, 'Zamestnanci — IV. časť (bez ročného zúčtovania): 2, V. časť (s ročným zúčtovaním): 1, ročné zúčtovanie vykonané 20. 3. 2026.'],
    [{ partIV: 3, partV: 0, settledOn: '' }, 'Zamestnanci — IV. časť (bez ročného zúčtovania): 3, V. časť (s ročným zúčtovaním): 0.'],
    [null, ''],
  ])('súhrn %j', (v, want) => {
    expect(annualReportSummary(v).replace(/\s/g, ' ')).toBe(want)
  })
  it.each([
    [base, 'hlasenie-2025.xml načítajte na portáli finančnej správy (formulár HLASENIEv23) do 30. 4. 2026. odvodová povinnosť 620,40 €, odvedené 620,40 €.'],
    [{ ...base, r09: '650.40', r10: '-30.00' }, 'hlasenie-2025.xml načítajte na portáli finančnej správy (formulár HLASENIEv23) do 30. 4. 2026. odvodová povinnosť 620,40 €, odvedené 650,40 €, preplatok 30,00 €.'],
    [{ ...base, r09: '610.40', r11: '10.00' }, 'hlasenie-2025.xml načítajte na portáli finančnej správy (formulár HLASENIEv23) do 30. 4. 2026. odvodová povinnosť 620,40 €, odvedené 610,40 €, nedoplatok 10,00 €.'],
  ])('správa po stiahnutí %#', (report, want) => {
    expect(hlasenieToast('hlasenie-2025.xml', { report, deadline: '2026-04-30' }).replace(/\s/g, ' ')).toBe(want)
  })
})
