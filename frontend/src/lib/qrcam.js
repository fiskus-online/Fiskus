// QR kód zamestnanca pred kamerou dochádzkového terminálu. Prehliadač pustí
// stránku ku kamere iba v zabezpečenom kontexte (HTTPS alebo localhost).
import jsQR from 'jsqr'
import QRCode from 'qrcode'

/** Dá sa na tomto zariadení použiť kamera? (HTTPS alebo localhost a prehliadač s kamerou) */
export function cameraSupported(win = globalThis) {
  return !!(win?.isSecureContext && typeof win.navigator?.mediaDevices?.getUserMedia === 'function')
}

/** Prečo kamera nie je dostupná — text pre toho, kto terminál nastavuje; '' ak je. */
export function cameraProblem(win = globalThis) {
  if (cameraSupported(win)) return ''
  if (!win?.isSecureContext) return 'Kamera funguje iba cez HTTPS — pri adrese http:// ju prehliadač nepovolí.'
  return 'Tento prehliadač nemá prístup ku kamere.'
}

/** Kód z QR kódu: orezaný, 6 až 64 znakov bez medzier; inak ''. */
export function cardCode(text) {
  const t = String(text ?? '').trim()
  return t.length >= 6 && t.length <= 64 && !/\s/.test(t) ? t : ''
}

/** Prečíta QR kód z jednej snímky kamery (ImageData); vráti kód alebo ''. */
export function scanFrame(image) {
  if (!image?.data) return ''
  const res = jsQR(image.data, image.width, image.height, { inversionAttempts: 'dontInvert' })
  return cardCode(res?.data)
}

/** Správa pri chybe kamery podľa mena výnimky z getUserMedia. */
export function cameraErrorText(err) {
  switch (err?.name) {
    case 'NotAllowedError':
    case 'SecurityError':
      return 'Prístup ku kamere je zakázaný — povoľte ho v nastavení prehliadača pre túto stránku.'
    case 'NotFoundError':
    case 'OverconstrainedError':
      return 'Tablet nemá kameru, ktorú by sa dalo použiť.'
    case 'NotReadableError':
      return 'Kameru práve používa iná aplikácia.'
    default:
      return 'Kameru sa nepodarilo spustiť.'
  }
}

/** QR kód zamestnanca ako SVG (na zobrazenie a tlač). */
export function qrSvg(code) {
  return QRCode.toString(code, { type: 'svg', errorCorrectionLevel: 'M', margin: 2 })
}

/** Názov súboru s QR kódom: „QR dochadzka Jana Nova.svg“ (bez diakritiky a znakov, ktoré súbor nesmie mať). */
export function qrFileName(name) {
  const plain = String(name ?? '')
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^A-Za-z0-9 ._-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return `QR dochadzka ${plain || 'zamestnanec'}.svg`
}
