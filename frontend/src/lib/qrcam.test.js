import { describe, expect, it } from 'vitest'
import jsQR from 'jsqr'
import QRCode from 'qrcode'
import { cameraErrorText, cameraProblem, cameraSupported, cardCode, qrFileName, qrSvg, scanFrame } from './qrcam.js'

describe('QR kód na dochádzkovom termináli', () => {
  const cam = { mediaDevices: { getUserMedia: () => {} } }
  it.each([
    ['HTTPS s kamerou', { isSecureContext: true, navigator: cam }, true, ''],
    ['http v sieti', { isSecureContext: false, navigator: cam }, false, 'Kamera funguje iba cez HTTPS — pri adrese http:// ju prehliadač nepovolí.'],
    ['prehliadač bez kamery', { isSecureContext: true, navigator: {} }, false, 'Tento prehliadač nemá prístup ku kamere.'],
    ['bez okna', undefined, false, 'Kamera funguje iba cez HTTPS — pri adrese http:// ju prehliadač nepovolí.'],
  ])('kamera: %s', (_, win, ok, problem) => {
    expect(cameraSupported(win ?? null)).toBe(ok)
    expect(cameraProblem(win ?? null)).toBe(problem)
  })

  it.each([
    ['FQ-MFRGGZDFMZTWQ2LKNNWG23TP', 'FQ-MFRGGZDFMZTWQ2LKNNWG23TP'],
    ['  0012345678\n', '0012345678'],
    ['12345', ''],
    ['kód s medzerou', ''],
    ['x'.repeat(65), ''],
    [undefined, ''],
  ])('kód z QR %#', (text, out) => expect(cardCode(text)).toBe(out))

  it.each([
    ['NotAllowedError', 'Prístup ku kamere je zakázaný — povoľte ho v nastavení prehliadača pre túto stránku.'],
    ['NotFoundError', 'Tablet nemá kameru, ktorú by sa dalo použiť.'],
    ['NotReadableError', 'Kameru práve používa iná aplikácia.'],
    ['AbortError', 'Kameru sa nepodarilo spustiť.'],
  ])('chyba kamery %s', (name, out) => expect(cameraErrorText({ name })).toBe(out))

  it('súbor s QR kódom', () => {
    expect(qrFileName('Ing. Jana Nová')).toBe('QR dochadzka Ing. Jana Nova.svg')
    expect(qrFileName('Ján/Šťastný & syn')).toBe('QR dochadzka Jan Stastny syn.svg')
    expect(qrFileName('')).toBe('QR dochadzka zamestnanec.svg')
  })

  it('vygenerovaný QR kód sa dá prečítať zo snímky', async () => {
    const code = 'FQ-MFRGGZDFMZTWQ2LKNNWG23TP'
    expect(await qrSvg(code)).toContain('<svg')
    // snímka: QR kód vykreslený do bodov (RGBA), 6 bodov na modul
    const qr = QRCode.create(code, { errorCorrectionLevel: 'M' })
    const n = qr.modules.size
    const scale = 6
    const quiet = 4
    const size = (n + quiet * 2) * scale
    const data = new Uint8ClampedArray(size * size * 4).fill(255)
    for (let y = 0; y < n; y++) {
      for (let x = 0; x < n; x++) {
        if (!qr.modules.get(y, x)) continue
        for (let dy = 0; dy < scale; dy++) {
          for (let dx = 0; dx < scale; dx++) {
            const i = (((y + quiet) * scale + dy) * size + (x + quiet) * scale + dx) * 4
            data[i] = data[i + 1] = data[i + 2] = 0
          }
        }
      }
    }
    expect(scanFrame({ data, width: size, height: size })).toBe(code)
    expect(scanFrame({ data: new Uint8ClampedArray(size * size * 4).fill(255), width: size, height: size })).toBe('')
    expect(scanFrame(null)).toBe('')
    expect(jsQR).toBeTypeOf('function')
  })
})
