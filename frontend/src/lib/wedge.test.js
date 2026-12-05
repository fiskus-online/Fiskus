import { describe, expect, it } from 'vitest'
import { createWedge } from './wedge.js'

// napíše znaky s rovnakým odstupom a vráti výsledok Enteru
function type(w, text, gap, start = 1000) {
  let t = start
  for (const ch of text) {
    w.key(ch, t)
    t += gap
  }
  return w.key('Enter', t)
}

describe('čítačka čipov ako klávesnica', () => {
  it.each([
    ['rýchly kód z čítačky', '0012345678', 10, '0012345678'],
    ['kód s písmenami', 'AB-77-C3', 15, 'AB-77-C3'],
    ['človek píše PIN', '482199', 250, null],
    ['krátky kód', '12345', 10, null],
    ['na hranici rýchlosti', '0012345678', 80, '0012345678'],
  ])('%s', (_, text, gap, out) => expect(type(createWedge(), text, gap)).toBe(out))

  it('po pauze začne nový kód', () => {
    const w = createWedge()
    w.key('9', 0)
    w.key('9', 500) // človek
    expect(type(w, '0012345678', 10, 2000)).toBe('0012345678')
  })

  it('Enter dlho po poslednom znaku nie je čítačka', () => {
    const w = createWedge()
    let t = 0
    for (const ch of '0012345678') w.key(ch, (t += 10))
    expect(w.key('Enter', t + 5000)).toBeNull()
  })

  it('riadiace klávesy sa do kódu nerátajú a kód sa po Enteri vyprázdni', () => {
    const w = createWedge()
    w.key('Shift', 0)
    expect(type(w, '0012345678', 10, 10)).toBe('0012345678')
    expect(w.key('Enter', 200)).toBeNull()
    w.key('1', 300)
    w.reset()
    expect(type(w, '23456', 10, 310)).toBeNull()
  })
})
