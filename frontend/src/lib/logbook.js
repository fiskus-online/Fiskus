// Kniha jázd: číselníky, popisy a hľadanie. Kilometre, náklady a náhrady
// počíta server (internal/logbook), tu sa iba zobrazujú.
import { inPicked } from './filters.js'
import { matches, searchTerms } from './search.js'
import { formatAmount, formatDate } from './format.js'

export const fuelKinds = [
  { value: 'diesel', label: 'Nafta', unit: 'l' },
  { value: 'petrol', label: 'Benzín', unit: 'l' },
  { value: 'lpg', label: 'LPG', unit: 'l' },
  { value: 'cng', label: 'CNG', unit: 'kg' },
  { value: 'electric', label: 'Elektrina', unit: 'kWh' },
]

export const fuelUnit = (fuel) => fuelKinds.find((f) => f.value === fuel)?.unit ?? 'l'

export const ownerships = [
  { value: 'business', label: 'V obchodnom majetku' },
  { value: 'leased', label: 'Prenajaté, leasing' },
  { value: 'private', label: 'Súkromné' },
]

/** Spôsob uplatnenia PHM; paušál je 80 % (v majetku, prenajaté) alebo 50 % (súkromné). */
export function methodOptions(ownership) {
  const flat = ownership === 'private' ? 50 : 80
  return [
    { value: 'log', label: 'Podľa knihy jázd' },
    { value: 'flat', label: `Paušál ${flat} % PHM` },
  ]
}

/** Vysvetlenie, ako sa z knihy počítajú výdavky. */
export function methodHint(v) {
  if (!v) return ''
  if (v.ownership === 'private') {
    return v.method === 'flat'
      ? 'Súkromné vozidlo, paušál: výdavkom je 50 % ceny PHM z dokladov, bez základnej náhrady za km. Treba stav tachometra na začiatku a konci roka.'
      : 'Súkromné vozidlo: za služobné jazdy cestovné náhrady — základná náhrada za každý km (opotrebenie) a PHM podľa spotreby z technického preukazu a ceny z dokladov o tankovaní.'
  }
  return v.method === 'flat'
    ? 'Paušál: výdavkom je 80 % ceny PHM (pri nižšom podiele služobných jázd podľa knihy menej), kniha jázd nie je povinná — stačí stav tachometra na začiatku a konci roka. Odpisy a ostatné výdavky v podiele podnikania.'
    : 'Podľa knihy jázd: výdavkom je PHM na služobné jazdy, najviac podľa spotreby z technického preukazu (nadspotreba nie je daňový výdavok). PHM na súkromné jazdy sa z výdavkov vylúči.'
}

/** Popis vozidla do výberu: „BB-123AB Škoda Octavia“. */
export const vehicleLabel = (v) => `${v.plate} ${v.name}${v.archived ? ' – archivované' : ''}`

/** Trasa jazdy: „Banská Bystrica – Zvolen“. */
export const tripRoute = (t) => [t.from, t.to].filter(Boolean).join(' – ')

/** Čas jazdy „07:30–08:10“. */
export const tripTime = (t) => (t.depart || t.arrive ? `${t.depart || '?'}–${t.arrive || '?'}` : '')

export const tripKinds = [
  { value: 'business', label: 'Služobná' },
  { value: 'private', label: 'Súkromná' },
]

/** Hľadanie v jazdách (bez diakritiky, viac slov) a filter druhu. */
export function filterTrips(trips, query, kind = 'all') {
  const terms = searchTerms(query)
  return trips.filter(
    (t) => inPicked(kind, t.kind) && matches(terms, [formatDate(t.date), t.from, t.to, t.purpose, t.driver, t.note, String(t.km)]),
  )
}

/** Hľadanie v tankovaniach. */
export function filterFuel(list, query) {
  const terms = searchTerms(query)
  return list.filter((f) => matches(terms, [formatDate(f.date), f.station, f.docNumber, f.note, f.amount, f.quantity]))
}

/** Účely služobných jázd na našepkávanie (najčastejšie prvé). */
export function purposeSuggestions(trips, limit = 12) {
  const count = new Map()
  for (const t of trips) if (t.purpose) count.set(t.purpose, (count.get(t.purpose) ?? 0) + 1)
  return [...count.entries()].sort((a, b) => b[1] - a[1]).slice(0, limit).map(([p]) => p)
}

/** Nová jazda: dátum dnes, tachometer od posledného stavu, vodič vozidla. */
export function blankTrip(vehicle, today) {
  return { id: 0, vehicleId: vehicle.id, date: today, depart: '', arrive: '', from: '', to: '', purpose: '', kind: 'business',
    driver: vehicle.driver ?? '', odoStart: vehicle.lastOdometer || null, odoEnd: null, km: null, note: '' }
}

/** Spiatočná jazda k uloženej: opačná trasa, tachometer pokračuje. */
export function returnTrip(t) {
  return { ...t, id: 0, from: t.to, to: t.from, depart: '', arrive: '', odoStart: t.odoEnd || null, odoEnd: t.odoEnd && t.km ? t.odoEnd + t.km : null }
}

/** Stav zaúčtovania vyúčtovania do uzávierky (sumy zo servera). */
export function logbookPosting(r) {
  if (!r) return null
  const posting = Number(r.posting ?? 0)
  const posted = Number(r.posted ?? 0)
  if (posting === 0 && posted === 0) return { tone: 'draft', label: 'Nie je čo zaúčtovať', action: '' }
  if (posted === 0) return { tone: 'overdue', label: 'Nezaúčtované v uzávierke', action: 'Zaúčtovať do uzávierky' }
  if (posted !== posting) return { tone: 'overdue', label: 'Kniha sa zmenila po zaúčtovaní', action: 'Zaúčtovať znova' }
  return { tone: 'paid', label: 'Zaúčtované v uzávierke (stĺpec e6)', action: 'Zaúčtovať znova' }
}

/** Kategórie vozidiel z technického preukazu (rozhodujú o odpočte DPH). */
export const categories = [
  { value: 'M1', label: 'M1 – osobné auto' },
  { value: 'N1', label: 'N1 – úžitkové do 3,5 t' },
  { value: 'N2', label: 'N2 – nákladné' },
  { value: 'L3e', label: 'L3e – motocykel' },
  { value: 'L1e', label: 'L1e – malý motocykel' },
  { value: 'other', label: 'iná' },
]

/** Dôvody plného odpočtu DPH pri osobnom vozidle (§ 85n). */
export const vatReasons = [
  { value: 'exclusive', label: 'Výlučne na podnikanie (podrobná evidencia)' },
  { value: 'rental', label: 'Požičovňa, nájom' },
  { value: 'transport', label: 'Preprava osôb, taxi' },
  { value: 'school', label: 'Autoškola' },
  { value: 'demo', label: 'Predvádzacie, skúšobné, náhradné' },
]

/** Kategórie s obmedzeným odpočtom DPH na 50 % (§ 85n, 1. 1. 2026 – 30. 6. 2028). */
export const limitedVAT = (category) => ['M1', 'L1e', 'L3e'].includes(category)

/** Vysvetlenie odpočtu DPH pri vozidle. */
export function vatHint(v) {
  if (!v) return ''
  if (!limitedVAT(v.category)) return 'DPH z nákupov k vozidlu sa odpočítava v plnej výške (obmedzenie platí iba pre osobné autá a motocykle).'
  if (!v.fullVat) {
    return 'Osobné vozidlo používané aj súkromne: z nákupov k nemu (PHM, servis, nájom, kúpa) sa od 1. 1. 2026 do 30. 6. 2028 odpočíta 50 % DPH. Na doklade vyberte vozidlo a odpočet sa nastaví sám. Ak vozidlo predáte do 5 rokov, Fiškus v decembrovom (alebo IV. štvrťročnom) priznaní dodatočne odpočíta pomernú časť zvyšnej DPH z kúpy.'
  }
  if (v.fullVatFrom) {
    return `Kúpené s 50 % odpočtom, výlučne na podnikanie od ${v.fullVatFrom}: od toho roka sa z nákupov odpočíta celá DPH a v priznaní za posledné obdobie každého roka (do konca 5 rokov od kúpy) sa dodatočne odpočíta 1/10 DPH z kúpy. Oznámenie musí byť podané do 31. 12. predchádzajúceho roka.`
  }
  return v.vatReason === 'exclusive'
    ? 'Plný odpočet DPH: vozidlo iba na podnikanie. Treba elektronickú evidenciu každej jazdy (kniha jázd s VIN a tachometrom) aj nákladov a oznámenie daňovému úradu do lehoty na podanie priznania. Súkromná jazda sa zdaňuje.'
    : 'Plný odpočet DPH podľa výnimky § 85n ods. 4.'
}

// ---- import jázd z GPS ----
// Jazdy z trasy navrhuje server (internal/logbook/gps.go); tu sa iba
// upravujú pred uložením.

/** Miesto bez názvu má server pomenované súradnicami „48.73630, 19.14620“. */
export const isCoordName = (s) => /^-?\d{1,2}\.\d+, -?\d{1,3}\.\d+$/.test(s || '')

/**
 * Prepočíta stavy tachometra vybraných jázd za sebou: prvá začína stavom
 * z návrhu, každá ďalšia nadväzuje na koniec predchádzajúcej.
 */
export function chainOdometer(drafts) {
  let odo = null
  return drafts.map((d) => {
    if (!d.pick) return { ...d }
    if (odo == null) odo = d.odoStart || 0
    if (!odo) return { ...d, odoStart: 0, odoEnd: 0 }
    const km = Math.max(0, Math.round(Number(d.km) || 0))
    const out = { ...d, km, odoStart: odo, odoEnd: odo + km }
    odo = out.odoEnd
    return out
  })
}

/** Návrhy z náhľadu: duplicitné sa predvolene nevyberú. */
export const gpsDrafts = (preview) => chainOdometer((preview?.trips ?? []).map((t, i) => ({ ...t, key: i, pick: !t.duplicate })))

/** Jazdy na uloženie (bez pomocných polí náhľadu). */
export const gpsToSave = (drafts) =>
  drafts.filter((d) => d.pick).map(({ key, pick, duplicate, fromPoint, toPoint, meters, ...t }) => t)

/** Pridá alebo premenuje miesto v okolí bodu [lat, lon]. */
export function addPlace(places, point, name, radius = 300) {
  const n = (name || '').trim()
  if (!n || !point) return places
  return [...places.filter((p) => !(Math.abs(p.lat - point[0]) < 1e-5 && Math.abs(p.lon - point[1]) < 1e-5)), { name: n, lat: point[0], lon: point[1], radius }]
}

// ----- zdanenie súkromných jázd vozidla s plným odpočtom DPH (§ 9 ods. 2) -----

/** Či sa do základu dane ráta obstarávacia cena vozidla (vo formulári 'five', na serveri prázdna hodnota). */
export const privateAcqOptions = [
  { value: 'five', label: 'áno — 1/60 mesačne počas 5 rokov od kúpy' },
  { value: 'none', label: 'nie — daň z kúpy som neodpočítal alebo je vozidlo prenajaté' },
]

/** Zdanenie súkromných jázd sa ponúka pri vozidle firmy s knihou jázd (nie pri súkromnom a pri paušále). */
export function canTaxPrivate(v) {
  return !!v && v.ownership !== 'private' && v.method === 'log'
}

/** Voľba obstarávacej ceny: server → formulár a späť. */
export const privateAcqForm = (v) => (v === 'none' ? 'none' : 'five')
export const privateAcqPayload = (f) => (f?.privateVat && f.privateAcq === 'none' ? 'none' : '')

/** Vysvetlenie pod voľbou zdanenia súkromných jázd. */
export function privateVatHint(v) {
  if (!v?.privateVat) {
    return 'Ak ste si z vozidla a z nákladov naň odpočítali celú DPH a jazdíte ním aj súkromne, súkromné použitie sa má zdaniť (§ 9 ods. 2 zákona o DPH). Pri odpočte obmedzenom na 50 % sa nezdaňuje.'
  }
  const acq = v.privateAcq === 'none' ? '' : ' a 1/60 obstarávacej ceny za každý mesiac počas 5 rokov'
  return `V každom priznaní k DPH pribudne daň zo súkromných jázd: náklady na vozidlo s plne odpočítanou DPH${acq}, vynásobené podielom súkromných kilometrov z knihy jázd. Je v riadkoch 03 – 04 a v kontrolnom výkaze v časti D.2.`
}

/** Riadok v priznaní k DPH: „Dodávka (BB100AA): základ 120,00 €, daň 27,60 € — súkromne 200 z 1000 km …“ */
export function privateUseText(u) {
  return `${u.label}: základ ${formatAmount(u.base)} €, daň ${formatAmount(u.tax)} € (${u.rate} %) — ${u.note}`
}

/** Údaje, ktoré server k vozidlu iba dopĺňa na zobrazenie (app.VehicleInfo). */
const vehicleViewOnly = ['lastOdometer', 'trips', 'fuels', 'assetName']

/** Vozidlo z formulára pre API: bez údajov iba na zobrazenie — neznáme pole by server odmietol. */
export function vehiclePayload(f) {
  return Object.fromEntries(Object.entries(f ?? {}).filter(([k]) => !vehicleViewOnly.includes(k)))
}
