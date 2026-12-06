// Poznámky k účtovnej závierke malej (Úč POD 3-01) a mikro účtovnej
// jednotky (Úč MÚJ 3-01): formulár ↔ API a časti na tlač. Čísla počíta server; tu sa len skladajú
// texty a vynechajú prázdne časti (§ 4 ods. 3 opatrenia).
import { formatDate, parseNumber } from './format.js'

const textFields = [
  'activity', 'employees', 'group', 'bodies', 'policies', 'errors', 'secured', 'unusual', 'contingent', 'offBalance', 'events', 'other',
  // body osnovy mikro účtovnej jednotky
  'policyChanges', 'subsidies', 'ownShares', 'publicService',
]

/** Je to závierka mikro účtovnej jednotky (vzor Úč MÚJ)? */
export const isMicro = (n) => n?.form === 'muj'

/** Označenie poznámok v hlavičke tlače a v texte: „Úč MÚJ 3-01“ alebo „Úč POD 3-01“. */
export const notesMark = (n) => (isMicro(n) ? 'Úč MÚJ 3-01' : 'Úč POD 3-01')

/** Formulár z odpovede servera. */
export function notesForm(n) {
  const i = n?.input ?? {}
  const f = {}
  for (const k of textFields) f[k] = i[k] ?? ''
  f.prevApproved = i.prevApproved || ''
  f.notGoingConcern = !!i.notGoingConcern
  f.liabilities5y = Number(i.liabilities5y) ? String(i.liabilities5y).replace('.', ',') : ''
  return f
}

/** Telo pre API; neplatná suma → null (chyba v poli). */
export function notesBody(f) {
  const body = { notGoingConcern: !!f.notGoingConcern, prevApproved: f.prevApproved || null }
  for (const k of textFields) body[k] = (f[k] ?? '').trim()
  const amt = (f.liabilities5y ?? '').trim()
  if (amt === '') body.liabilities5y = '0'
  else {
    const v = parseNumber(amt)
    if (v === null) return null
    body.liabilities5y = v
  }
  return body
}

/**
 * Časti poznámok na tlač: { title, paragraphs[] } v poradí článkov;
 * prázdne časti sa vynechajú. Zásady oceňovania sú zadaný text, inak návrh
 * Fiškusu.
 */
export function notesSections(n, money) {
  if (!n) return []
  if (isMicro(n)) return microSections(n, money)
  const i = n.input ?? {}
  const c = n.company ?? {}
  const t = (s) => (s ?? '').trim()
  const paras = (s) => t(s).split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean)
  const out = []
  const one = [`${c.name}${c.address ? `, ${c.address}` : ''}${c.ico ? `, IČO ${c.ico}` : ''}.`]
  if (t(i.activity)) one.push(`Predmet činnosti: ${t(i.activity)}`)
  if (i.prevApproved) one.push(`Účtovná závierka za predchádzajúce účtovné obdobie bola schválená ${formatDate(i.prevApproved)}.`)
  one.push(n.basis)
  one.push(...paras(i.group))
  if (t(i.employees)) one.push(`Priemerný prepočítaný počet zamestnancov: ${t(i.employees)}.`)
  out.push({ title: 'Čl. I. Všeobecné údaje', paragraphs: one })
  if (t(i.bodies)) out.push({ title: 'Čl. II. Informácie o orgánoch účtovnej jednotky', paragraphs: paras(i.bodies) })
  const three = [
    i.notGoingConcern
      ? 'Účtovná závierka nie je zostavená za predpokladu nepretržitého pokračovania v činnosti.'
      : 'Účtovná závierka je zostavená za predpokladu, že účtovná jednotka bude nepretržite pokračovať v činnosti.',
    ...paras(t(i.policies) || n.defaultPolicies),
    ...paras(i.errors),
  ]
  out.push({ title: 'Čl. III. Použité účtovné zásady a účtovné metódy', paragraphs: three })
  const four = []
  if (Number(i.liabilities5y)) four.push(`Záväzky so zostatkovou dobou splatnosti dlhšou ako päť rokov: ${money(i.liabilities5y)}.`)
  four.push(...paras(i.secured), ...paras(i.unusual))
  out.push({ title: 'Čl. IV. Informácie, ktoré vysvetľujú a dopĺňajú súvahu a výkaz ziskov a strát', paragraphs: four, table: (n.rows ?? []).length > 0 })
  if (t(i.contingent) || t(i.offBalance)) out.push({ title: 'Čl. V. Informácie o inom aktíve a inom pasíve', paragraphs: [...paras(i.contingent), ...paras(i.offBalance)] })
  if (t(i.events)) out.push({ title: 'Čl. VI. Informácie o udalostiach, ktoré nastali po dni, ku ktorému sa zostavuje účtovná závierka', paragraphs: paras(i.events) })
  if (t(i.other)) out.push({ title: 'Čl. VII. Ostatné informácie', paragraphs: paras(i.other) })
  return out
}

/**
 * Časti poznámok mikro účtovnej jednotky (Úč MÚJ 3-01, čl. I – III). Čl. I a II
 * sú vždy; čl. III iba ak má obsah. Informácie nad rámec osnovy (udalosti po
 * dni závierky, ostatné) idú do dobrovoľnej časti na konci.
 */
function microSections(n, money) {
  const i = n.input ?? {}
  const c = n.company ?? {}
  const t = (s) => (s ?? '').trim()
  const paras = (s) => t(s).split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean)
  const out = []
  const one = [`${c.name}${c.address ? `, ${c.address}` : ''}${c.ico ? `, IČO ${c.ico}` : ''}.`, n.basis, ...paras(i.group)]
  if (t(i.employees)) one.push(`Priemerný prepočítaný počet zamestnancov: ${t(i.employees)}.`)
  out.push({ title: 'Čl. I. Všeobecné údaje', paragraphs: one })
  out.push({
    title: 'Čl. II. Informácie o prijatých postupoch',
    paragraphs: [
      i.notGoingConcern
        ? 'Účtovná závierka nie je zostavená za predpokladu nepretržitého pokračovania v činnosti.'
        : 'Účtovná závierka je zostavená za predpokladu, že účtovná jednotka bude nepretržite pokračovať vo svojej činnosti.',
      ...paras(t(i.policies) || n.defaultPolicies),
      ...paras(i.policyChanges),
      ...paras(i.subsidies),
      ...paras(i.errors),
    ],
  })
  const three = [...paras(i.unusual)]
  if (Number(i.liabilities5y)) three.push(`Záväzky so zostatkovou dobou splatnosti dlhšou ako päť rokov: ${money(i.liabilities5y)}.`)
  three.push(...paras(i.secured), ...paras(i.ownShares), ...paras(i.bodies), ...paras(i.offBalance), ...paras(i.contingent), ...paras(i.publicService))
  if (three.length) out.push({ title: 'Čl. III. Informácie, ktoré vysvetľujú a dopĺňajú súvahu a výkaz ziskov a strát', paragraphs: three })
  const extra = [...paras(i.events), ...paras(i.other)]
  if (extra.length) out.push({ title: 'Ďalšie informácie', paragraphs: extra })
  return out
}
