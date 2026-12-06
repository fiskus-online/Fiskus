import { describe, expect, it } from 'vitest'
import { toleranceInput, planNotes, planSummary, bulkPlan, plannedShift, shiftLabel, shiftOf, shiftOptions, shiftsFromForm, shiftsToForm, absenceFromForm, absenceText, absenceToForm, limitNotes, balance, clock, durationMinutes, newAbsence, rowAbsences, dayNote, extrasText, ownWorkForm, printRows, rowExtras, workTimeOf, workTimeInput, workTimeLabel, eventFromForm, eventToForm, filterAttendance, kindLabel, monthSheet, nextKinds, normalTime, shortDate, stateInfo, timeOf, weekday } from './attendance.js'

describe('dochádzka', () => {
  it.each([
    [0, '0:00'],
    [485, '8:05'],
    [59, '0:59'],
    [-90, '−1:30'],
    [6000, '100:00'],
  ])('clock %i', (m, out) => expect(clock(m)).toBe(out))

  it.each([
    ['7', '07:00'],
    ['758', '07:58'],
    ['7:58', '07:58'],
    ['7.5', '07:05'],
    ['1630', '16:30'],
    ['24:00', ''],
    ['7:60', ''],
    ['abc', ''],
    ['', ''],
  ])('normalTime %s', (s, out) => expect(normalTime(s)).toBe(out))

  it.each([
    ['out', '', 'mimo práce', 'muted', ['in']],
    ['in', '2026-12-01T07:58', 'v práci od 07:58', 'paid', ['break', 'out']],
    ['break', '2026-12-01T12:00', 'prestávka od 12:00', 'draft', ['back', 'out']],
  ])('stav %s', (state, since, label, tone, next) => {
    expect(stateInfo(state, since)).toEqual({ label, tone })
    expect(nextKinds(state)).toEqual(next)
  })

  it('formulár udalosti', () => {
    const e = { id: 4, employeeId: 2, at: '2026-12-02T16:30', kind: 'out', note: 'zabudla' }
    const f = eventToForm(e)
    expect(f).toEqual({ id: 4, employeeId: 2, date: '2026-12-02', time: '16:30', kind: 'out', note: 'zabudla' })
    expect(eventFromForm({ ...f, time: '1545' })).toEqual({ employeeId: 2, at: '2026-12-02T15:45', kind: 'out', note: 'zabudla' })
    expect(eventFromForm({ ...f, time: 'x' }).at).toBe('')
  })

  it('texty a dátumy', () => {
    expect(kindLabel('back')).toBe('Koniec prestávky')
    expect(timeOf('2026-12-01T07:58')).toBe('07:58')
    expect(shortDate('2026-12-01')).toBe('1. 12.')
    expect(weekday('2026-12-05')).toBe('so')
    expect(balance({ minutes: 480, fundMinutes: 600 })).toBe(-120)
    expect(balance({ minutes: 480, fundMinutes: 0 })).toBeNull()
  })

  it('mesačný výkaz má každý deň mesiaca', () => {
    const sheet = monthSheet({ days: [{ date: '2026-02-03', minutes: 480 }] }, 2026, 2)
    expect(sheet).toHaveLength(28)
    expect(sheet[2].day.minutes).toBe(480)
    expect(sheet[0].day).toBeNull()
    expect(sheet[0].weekend).toBe(true) // 1. 2. 2026 je nedeľa
    expect(sheet[1].weekend).toBe(false)
  })

  it.each([
    ['', 2],
    ['stala', 1],
    ['technik', 1],
    ['x', 0],
  ])('hľadanie „%s“', (q, n) => {
    const rows = [
      { employee: { firstName: 'Jana', lastName: 'Stála', position: 'účtovníčka' } },
      { employee: { firstName: 'Peter', lastName: 'Nový', position: 'technik' } },
    ]
    expect(filterAttendance(rows, q)).toHaveLength(n)
  })

  it.each([
    [null, ''],
    [{ events: [{ kind: 'in' }] }, ''],
    [{ problems: ['Chýba odchod'], open: true, events: [] }, 'Chýba odchod; zmena trvá'],
    [{ events: [{ manual: true, note: 'lekár' }, { note: 'lekár' }, { note: 'porada' }] }, 'zapísané ručne; lekár; porada'],
  ])('poznámka k dňu %#', (day, out) => expect(dayNote(day)).toBe(out))

  it('na tlač idú zamestnanci s dochádzkou alebo vybraný', () => {
    const rows = [
      { employee: { id: 1 }, days: [{ date: '2026-02-03' }] },
      { employee: { id: 2 }, days: [] },
    ]
    expect(printRows(rows).map((r) => r.employee.id)).toEqual([1])
    expect(printRows(rows, '2').map((r) => r.employee.id)).toEqual([2])
    expect(printRows(undefined)).toEqual([])
  })

  it('súčty na zvýhodnenia: iba nenulové', () => {
    const row = { nightMinutes: 360, saturdayMinutes: 0, sundayMinutes: 90, holidayMinutes: 0, overMinutes: 30 }
    expect(rowExtras(row).map((x) => [x.label, x.minutes])).toEqual([['V noci', 360], ['V nedeľu', 90]])
    expect(rowExtras({})).toEqual([])
    expect(rowExtras(null)).toEqual([])
  })

  it.each([
    [{ nightMinutes: 360, sundayMinutes: 90, overMinutes: 30 }, 'noc 6:00, ne 1:30'],
    [{ date: '2026-12-25', night: 360, saturday: 0, sunday: 0, holiday: 480 }, 'noc 6:00, sviatok 8:00'],
    [{ date: '2026-12-01', night: 0 }, ''],
    [null, ''],
  ])('text zvýhodnení %#', (x, out) => expect(extrasText(x)).toBe(out))

  it('mimo pracovnej doby je medzi zvýhodneniami', () => {
    expect(extrasText({ date: '2026-12-01', outside: 60 })).toBe('mimo doby 1:00')
    expect(rowExtras({ outsideMinutes: 75 })).toEqual([{ label: 'Mimo pracovnej doby', short: 'mimo doby', minutes: 75 }])
  })

  it.each([
    [{ workFrom: '07:00', workTo: '15:30' }, '07:00 – 15:30'],
    [{ workFrom: '07:00', workTo: '' }, ''],
    [undefined, ''],
  ])('text pracovnej doby %#', (s, out) => expect(workTimeLabel(s)).toBe(out))

  it.each([
    [{ workFrom: '7', workTo: '15.30', breakAt: '1130' }, { workFrom: '07:00', workTo: '15:30', breakAt: '11:30' }],
    [{ workFrom: '', workTo: ' ', breakAt: null }, { workFrom: '', workTo: '', breakAt: '' }],
    [{ workFrom: 'ráno', workTo: '15:30', breakAt: '' }, { workFrom: 'ráno', workTo: '15:30', breakAt: '' }],
  ])('formulár pracovnej doby %#', (f, out) => expect(workTimeInput(f)).toEqual(out))

  it.each([
    ['firemná', { workFrom: '07:00', workTo: '15:30', breakAt: '11:30', work: {} }, { workFrom: '07:00', workTo: '15:30', breakAt: '11:30', own: false }],
    ['vlastná doba, firemná prestávka', { workFrom: '07:00', workTo: '15:30', breakAt: '11:30', work: { 5: { workFrom: '13:00', workTo: '20:00', breakAt: '' } } },
      { workFrom: '13:00', workTo: '20:00', breakAt: '11:30', own: true }],
    ['iba vlastná prestávka', { workFrom: '07:00', workTo: '15:30', breakAt: '', work: { 5: { workFrom: '', workTo: '', breakAt: '10:00' } } },
      { workFrom: '07:00', workTo: '15:30', breakAt: '10:00', own: true }],
    ['nič nastavené', undefined, { workFrom: '', workTo: '', breakAt: '', own: false }],
  ])('pracovná doba zamestnanca: %s', (_, s, out) => expect(workTimeOf(s, 5)).toEqual(out))

  it('formulár vlastnej doby je prázdny, kým ju zamestnanec nemá', () => {
    expect(ownWorkForm({ workFrom: '07:00', work: {} }, 5)).toEqual({ workFrom: '', workTo: '', breakAt: '' })
    expect(ownWorkForm({ work: { 5: { workFrom: '13:00', workTo: '20:00', breakAt: '17:00' } } }, 5)).toEqual({ workFrom: '13:00', workTo: '20:00', breakAt: '17:00' })
  })

  it('ospravedlnená neprítomnosť sa ráta do rozdielu oproti fondu', () => {
    expect(balance({ minutes: 480, absenceMinutes: 120, fundMinutes: 600 })).toBe(0)
    expect(balance({ minutes: 0, absenceMinutes: 480, unexcusedMinutes: 480, fundMinutes: 960 })).toBe(-480)
  })

  it.each([
    ['2', 120],
    ['2,5', 150],
    ['2.25', 135],
    ['2:30', 150],
    ['0:45', 45],
    ['', 0],
    ['2:75', 0],
    ['dve', 0],
    ['-1', 0],
  ])('dĺžka %s', (s, out) => expect(durationMinutes(s)).toBe(out))

  it.each([
    [{ kind: 'doctor', minutes: 120 }, 'Lekár 2:00'],
    [{ kind: 'trip', minutes: 0 }, 'Služobná cesta celý deň'],
    [{ kind: 'xy', minutes: 30 }, 'xy 0:30'],
  ])('text neprítomnosti %#', (ab, out) => expect(absenceText(ab)).toBe(out))

  it('formulár neprítomnosti', () => {
    expect(newAbsence(5, '2026-12-01')).toEqual({ id: 0, employeeId: 5, date: '2026-12-01', kind: 'doctor', whole: false, length: '', note: '' })
    const f = absenceToForm({ id: 7, employeeId: 5, date: '2026-12-01', kind: 'doctor', minutes: 90, length: 90 })
    expect(f).toEqual({ id: 7, employeeId: 5, date: '2026-12-01', kind: 'doctor', whole: false, length: '1:30', note: '' })
    expect(absenceFromForm(f)).toEqual({ employeeId: 5, date: '2026-12-01', kind: 'doctor', minutes: 90, note: '' })
    expect(absenceToForm({ id: 8, employeeId: 5, date: '2026-12-02', kind: 'trip', minutes: 0, note: 'Viedeň' }).whole).toBe(true)
    expect(absenceFromForm({ ...f, whole: true, length: '3' }).minutes).toBe(0)
    expect(absenceFromForm({ ...f, length: '' })).toBeNull()
  })

  it('neprítomnosti podľa dôvodu a v poznámke dňa', () => {
    expect(rowAbsences({ absenceByKind: { trip: 480, doctor: 120, leave: 0 } })).toEqual([
      { kind: 'doctor', label: 'Lekár', minutes: 120 },
      { kind: 'trip', label: 'Služobná cesta', minutes: 480 },
    ])
    expect(rowAbsences({})).toEqual([])
    expect(dayNote({ absences: [{ kind: 'doctor', minutes: 120, note: 'kontrola' }], events: [] })).toBe('Lekár 2:00; kontrola')
  })

  it.each([
    ['v limite', [{ kind: 'doctor', limitMinutes: 3360, beforeMinutes: 2880, monthMinutes: 120, paidMinutes: 120, overMinutes: 0 }],
      [{ kind: 'doctor', over: false, text: 'Lekár v roku 50:00 z 56:00 (7 dní)' }]],
    ['vyšší limit z nastavenia', [{ kind: 'doctor', days: 10, limitMinutes: 4800, beforeMinutes: 0, monthMinutes: 60, paidMinutes: 60, overMinutes: 0 }],
      [{ kind: 'doctor', over: false, text: 'Lekár v roku 1:00 z 80:00 (10 dní)' }]],
    ['nad limit', [{ kind: 'escort', limitMinutes: 3360, beforeMinutes: 3000, monthMinutes: 480, paidMinutes: 360, overMinutes: 120 }],
      [{ kind: 'escort', over: true, text: 'Sprevádzanie k lekárovi v roku 58:00 z 56:00 (7 dní) — 2:00 bez náhrady mzdy' }]],
    ['bez limitov', undefined, []],
  ])('ročný limit plateného voľna: %s', (_, limits, out) => expect(limitNotes({ limits })).toEqual(out))

  describe('zmeny a rozpis', () => {
    const settings = { shifts: [{ id: 3, name: 'Ranná', workFrom: '06:00', workTo: '14:00', breakAt: '10:00' }, { id: 5, name: 'Nočná', workFrom: '22:00', workTo: '06:00', breakAt: '' }] }
    const row = { plan: { '2026-02-02': 3, '2026-02-07': 5, '2026-02-09': 99 } }

    it('zmena podľa id a jej názov', () => {
      expect(shiftOf(settings, 5).name).toBe('Nočná')
      expect(shiftOf(settings, 99)).toBeNull()
      expect(shiftOf(undefined, 3)).toBeNull()
      expect(shiftLabel(shiftOf(settings, 3))).toBe('Ranná 06:00 – 14:00')
      expect(shiftLabel(null)).toBe('')
      expect(plannedShift(settings, row, '2026-02-02')).toBe('Ranná')
      expect(plannedShift(settings, row, '2026-02-03')).toBe('')
      expect(plannedShift(settings, row, '2026-02-09')).toBe('') // zmazaná zmena
    })

    it('voľby zmeny začínajú dňom bez rozpisu', () => {
      expect(shiftOptions(settings).map((o) => [o.value, o.label])).toEqual([[0, '—'], [3, 'Ranná'], [5, 'Nočná']])
      expect(shiftOptions(null)).toEqual([{ value: 0, label: '—' }])
    })

    it('rozpis na pracovné dni mesiaca a jeho zrušenie', () => {
      const sheet = monthSheet({ days: [] }, 2026, 2)
      const days = bulkPlan(sheet, row, 3)
      expect(Object.keys(days)).toHaveLength(20) // február 2026 má 20 dní po – pi
      expect(days['2026-02-02']).toBe(3)
      expect(days['2026-02-07']).toBeUndefined() // sobota
      expect(bulkPlan(sheet, row, 0)).toEqual({ '2026-02-02': 0, '2026-02-07': 0, '2026-02-09': 0 })
      expect(bulkPlan(sheet, {}, 0)).toEqual({})
    })

    it('formulár zmien', () => {
      expect(shiftsToForm(settings)[1]).toEqual({ id: 5, name: 'Nočná', workFrom: '22:00', workTo: '06:00', breakAt: '' })
      expect(shiftsToForm(undefined)).toEqual([])
      expect(shiftsFromForm([
        { id: 3, name: ' Ranná ', workFrom: '6', workTo: '14', breakAt: '10' },
        { id: 0, name: '', workFrom: '', workTo: '', breakAt: '' },
        { name: 'Nová', workFrom: '8.30', workTo: '', breakAt: '' },
      ])).toEqual([
        { id: 3, name: 'Ranná', workFrom: '06:00', workTo: '14:00', breakAt: '10:00' },
        { id: 0, name: 'Nová', workFrom: '08:30', workTo: '', breakAt: '' },
      ])
    })
  })

  describe('kontrola rozpisu', () => {
    it.each([
      [{ late: 12, early: 0 }, ['meškanie 0:12']],
      [{ late: 25, early: 60 }, ['meškanie 0:25', 'skorší odchod 1:00']],
      [{ missed: true, late: 0, early: 0 }, ['neprišiel na zmenu']],
      [{ late: 0, early: 0 }, []],
      [null, []],
    ])('odchýlky dňa %#', (day, out) => expect(planNotes(day)).toEqual(out))

    it.each([
      [{ missedDays: 2, lateDays: 1, lateMinutes: 25, earlyDays: 1, earlyMinutes: 60 }, 'neprišiel 2×, meškanie 1× (0:25), skorší odchod 1× (1:00)'],
      [{ missedDays: 0, lateDays: 3, lateMinutes: 95, earlyDays: 0, earlyMinutes: 0 }, 'meškanie 3× (1:35)'],
      [{ missedDays: 0, lateDays: 0, earlyDays: 0 }, ''],
      [undefined, ''],
    ])('odchýlky za mesiac %#', (row, out) => expect(planSummary(row)).toBe(out))

    it('odchýlka je v poznámke dňa na tlači', () => {
      expect(dayNote({ late: 12, early: 0, events: [], problems: [] })).toBe('meškanie 0:12')
      expect(dayNote({ missed: true, events: [], absences: [], problems: [] })).toBe('neprišiel na zmenu')
    })
  })

  it.each([['5', 5], [' 10 ', 10], ['', 0], [null, 0], [0, 0], ['päť', -1], ['-3', -1], ['2,5', -1]])('tolerancia meškania %s', (v, out) =>
    expect(toleranceInput(v)).toBe(out))
})
