// Čítačka čipov a čiarových kódov sa správa ako klávesnica: kód „napíše“
// za zlomok sekundy a ukončí ho Enterom. Podľa rýchlosti ho odlíšime od
// písania človeka (PIN na klávesnici).

/**
 * Zberač kódu z čítačky. key(kláves, čas v ms) vráti kód, keď príde Enter po
 * rýchlo napísanom reťazci dlhom aspoň minLength; inak null.
 */
export function createWedge({ minLength = 6, maxGap = 80 } = {}) {
  let buf = ''
  let last = 0
  return {
    key(key, t) {
      if (key === 'Enter') {
        const code = buf
        const quick = t - last <= maxGap * 4
        buf = ''
        return quick && code.length >= minLength ? code : null
      }
      if (typeof key !== 'string' || key.length !== 1) return null
      // pauza dlhšia ako čítačka = začína nový reťazec (človek)
      buf = buf && t - last > maxGap ? key : buf + key
      last = t
      return null
    },
    reset() {
      buf = ''
    },
  }
}
