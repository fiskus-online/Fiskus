# Dochádzka

Menu **Mzdy → Dochádzka** je malý dochádzkový systém: zamestnanci si na
tablete pri vchode zapisujú príchod, prestávku a odchod, a vy vidíte, kto
je v práci, koľko kto odpracoval a kde treba dochádzku opraviť. Zákonník
práce (§ 99) ukladá zamestnávateľovi evidovať začiatok a koniec času,
v ktorom zamestnanec pracoval — túto evidenciu Fiškus vedie.

## Terminál na tablete

1. V časti Dochádzka otvorte **Terminál a PIN-y** a zapnite **Terminál pre
   tablet**. Fiškus vytvorí tajný odkaz.
2. Každému zamestnancovi nastavte **PIN** (4 až 8 číslic). Fiškus PIN
   neukladá čitateľne; zabudnutý PIN nastavíte nanovo.
3. Odkaz otvorte v prehliadači tabletu a pridajte si ho na plochu.

Na termináli zamestnanec ťukne na svoje meno, vyberie udalosť a potvrdí ju
PIN-om. Terminál ponúka iba to, čo dáva zmysel: kto nie je v práci, zapíše
**Príchod**; kto je v práci, **Prestávku** alebo **Odchod**; kto je na
prestávke, jej **Koniec** alebo **Odchod**. Po zápise terminál ukáže
potvrdenie s časom a vráti sa na zoznam mien. Čas je čas počítača
s Fiškusom, nie tabletu.

Terminál sa otvára bez prihlásenia. Kto má odkaz, vidí mená zamestnancov
a či sú v práci — k účtovníctvu, mzdám ani iným údajom sa cez neho
nedostane. Po piatich nesprávnych PIN-och sa zápis zamestnanca na
5 minút zablokuje. Ak sa odkaz dostane, kam nemá, tlačidlom **Vytvoriť
nový odkaz** starý prestane platiť.

**Nainštalovaný Fiškus (počítač):** tablet sa pripája na počítač v tej
istej sieti. Zapnite **Nastavenia → Mobil v sieti**; odkaz na terminál sa
zmení na adresu počítača v sieti. Tablet netreba párovať, počítač však musí
byť zapnutý a Fiškus spustený. **Fiškus na serveri:** odkaz funguje
odkiaľkoľvek, kde je server dostupný.

## Mesačný prehľad

Zoznam ukazuje pri každom zamestnancovi aktuálny stav (v práci od…,
prestávka od…, mimo práce), počet odpracovaných dní, odpracovaný čas, fond
pracovného času mesiaca (pri mesačnej mzde s týždenným úväzkom) a rozdiel.
Výstražná značka upozorní na dni, ktoré treba skontrolovať. Zoznam sa dá
prehľadávať a exportovať.

Kliknutím na zamestnanca otvoríte **výkaz po dňoch**: udalosti, prestávky
a odpracovaný čas každého dňa mesiaca; aj ten sa dá exportovať.

- Zmena patrí dňu, v ktorom sa začala — nočná zmena z pondelka na utorok
  je pondelková.
- Prestávky sa do odpracovaného času nepočítajú.
- Voľba **Pri zmene nad 6 hodín odpočítať 30 minút prestávky** doplní
  prestávku na odpočinok a jedenie, ak ju zamestnanec nezapísal alebo
  zapísal kratšiu (vo výkaze označená písmenom A).

## Opravy

Zabudnutý odchod, príchod bez terminálu alebo zlý čas opravíte vo výkaze
zamestnanca: tlačidlom **+** pri dni pridáte udalosť, kliknutím na udalosť
ju upravíte alebo zmažete. Ručne zapísané a upravené udalosti sú označené
ceruzkou a každá zmena je v zázname zmien (audit).

Fiškus upozorní na:

- **Chýba odchod** — zmena bez odchodu staršia ako 16 hodín, alebo ďalší
  príchod bez odchodu,
- **Odchod bez príchodu**, **prestávku bez príchodu**,
- **zmenu dlhšiu ako 16 hodín**.

## Tlač výkazu

Mesačný výkaz dochádzky vytlačíte alebo uložíte do PDF:

- **Tlač výkazov** v hlavičke Dochádzky pripraví výkaz každého zamestnanca,
  ktorý má v mesiaci dochádzku — každý na samostatnom hárku A4,
- **Tlač** vo výkaze zamestnanca vytlačí iba jeho.

Na hárku je firma, zamestnanec a mesiac, pri každom dni príchod, odchod,
prestávky a odpracovaný čas, v poznámke upozornenia, ručné zápisy
a poznámky k udalostiam. Dole je odpracovaný čas spolu, fond pracovného
času, rozdiel a miesto na podpis zamestnanca a zamestnávateľa. V okne
tlače zvoľte „Uložiť ako PDF“, ak chcete výkaz archivovať alebo poslať.

## Hodiny do miezd

Zamestnancom s hodinovou mzdou sa odpracované hodiny dajú prevziať
z dochádzky priamo do výplatnej listiny:

- V časti **Mzdy** tlačidlo **Hodiny z dochádzky** prevezme hodiny naraz
  všetkým zamestnancom s hodinovou mzdou, ktorí majú v mesiaci dochádzku.
  Tlačidlo je viditeľné, len keď je čo prevziať a mesiac nie je uzavretý.
- V detaile zamestnanca je riadok **Z dochádzky … h** s odkazom **použiť
  ako odpracované hodiny** (doplní pole, uloží sa až tlačidlom
  Prepočítať) a s odkazom na výkaz dochádzky.

Preberá sa odpracovaný čas po odpočítaní prestávok, zaokrúhlený na
stotiny hodiny (9 h 45 min = 9,75 h). Zamestnanca, ktorý má v dochádzke
upozornenie (chýba odchod, zmena nad 16 hodín) alebo mu zmena ešte trvá,
Fiškus vynechá a vypíše ho — najprv opravte výkaz, potom hodiny prevezmite
znova. Prevzatie môžete opakovať, hodiny sa vždy prepíšu aktuálnym stavom
dochádzky; ručne zadané hodiny ostatných zamestnancov sa nemenia.

Pri mesačnej mzde sa hodiny z dochádzky do miezd neprenášajú — mzda sa
nekráti podľa dochádzky; dovolenku a PN zadávate vo mzdách.

Dochádzka zatiaľ neeviduje nadčasy, nočnú prácu ani dôvody neprítomnosti.
