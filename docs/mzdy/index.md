---
title: Mzdy
sidebar_position: 8
description: Zamestnanci a dohodári, výpočet mzdy, odvodov, preddavku na daň a daňového bonusu, výplatné pásky.
tags: [mzdy, zamestnanci]
---

# Mzdy

Fiškus vypočíta mzdy zamestnancov v pracovnom pomere aj odmeny z dohôd:
poistné do Sociálnej poisťovne po fondoch, zdravotné poistenie, preddavok
na daň, daňový bonus na deti, čistú mzdu a cenu práce. Počíta roky 2025,
2026 a 2027 podľa sadzieb a limitov platných v danom roku. Pre rok 2027
platí minimálna mzda 972 €, maximálny vymeriavací základ 17 820 € mesačne
a nezdaniteľná časť 516,64 € mesačne. Daňové priznanie za rok 2027 Fiškus
zostaví, až keď finančná správa vydá jeho tlačivo.

## Zamestnanci

V časti **Mzdy → Zamestnanci** zadáte pri každom:

![Zamestnanci — pracovný pomer aj dohody](../obrazky/zamestnanci.webp)
*Zamestnanci — pracovný pomer aj dohody*


| Údaj | Na čo sa použije |
|---|---|
| Druh vzťahu | pracovný pomer, DoPČ, DoVP, DoBPŠ — určuje fondy sociálneho poistenia |
| Pravidelný mesačný príjem (dohody) | dohoda s pravidelnou odmenou má poistenie ako pracovný pomer |
| Mesačná mzda alebo hodinová sadzba | základná mzda; pri hodinovej sa násobí odpracovanými hodinami |
| Zdravotná poisťovňa | súčty zdravotného poistenia podľa poisťovní |
| Dôchodok | starobný: bez invalidného poistenia a poistenia v nezamestnanosti; invalidný nad 70 %: bez poistenia v nezamestnanosti |
| ZŤP | znížená sadzba zdravotného poistenia |
| Odvodová výnimka 200 € | študent na DoBPŠ a dôchodca na dohode — sociálne poistenie až zo sumy nad 200 € (iba na jednej dohode); úrazové a garančné poistenie platí zamestnávateľ z celej odmeny |
| Vyhlásenie na NČZD | nezdaniteľná časť základu dane sa uplatní mesačne |
| Daňový bonus | deti s rodným číslom; vek a mesiace sa určia ako v daňovom priznaní |

## Výplatná listina

V časti **Mzdy** je výplatná listina mesiaca. Kliknutím na zamestnanca
zadáte mesačné údaje — odpracované hodiny, inú základnú mzdu (časť
mesiaca), odmeny, hodiny dovolenky, dočasnú pracovnú neschopnosť, iné
náhrady a zrážky — a uvidíte celú výplatnú pásku.

Ak používate [dochádzku](dochadzka.md), odpracované hodiny zamestnancov
s hodinovou mzdou prevezmete tlačidlom **Hodiny z dochádzky**.

![Výplatná listina za mesiac s odvodmi a daňou](../obrazky/mzdy.webp)
*Výplatná listina za mesiac s odvodmi a daňou*


Hore sú súčty na úhradu: **Sociálna poisťovňa** (zamestnanci aj firma),
**zdravotné poisťovne** zvlášť, **daňový úrad** (preddavky po daňovom
bonuse) a **výplaty**. Výplatné pásky vytlačíte alebo uložíte do PDF, dve
na hárok A4.

**Uzavrieť mesiac** uloží výsledky tak, ako sú — po zmene mzdy alebo údajov
zamestnanca sa uzavretý mesiac neprepočíta. Otvoriť ho môžete s uvedením
dôvodu (zapíše sa do auditu). Zamestnanca s uzavretou mzdou nezmažete,
zadáte mu koniec pracovného vzťahu.

## Dovolenka a PN

**Dovolenka (hod.)** — Fiškus vypočíta náhradu mzdy ako hodiny ×
priemerný hodinový zárobok (§ 116 a § 134 Zákonníka práce). Pri hodinovej
mzde sem patria aj hodiny sviatku, ktorý pripadol na pracovný deň.

Priemerný zárobok sa počíta z uzavretých miezd predchádzajúceho
kalendárneho štvrťroka: základná mzda, odmeny a príplatky delené
odpracovanými hodinami. Pri mesačnej mzde sú odpracované hodiny fond
pracovného času (pracovné dni × týždenný čas / 5, bez sviatkov) bez
dovolenky a PN. Ak v štvrťroku nie je uzavretá mzda, použije sa
pravdepodobný zárobok: hodinová sadzba alebo mesačná mzda / (týždenný
čas × 52 / 12). Iný priemer (napr. pri odmenách za dlhšie obdobie)
zadáte ručne.

**Dočasná pracovná neschopnosť** — zadáte prvý a posledný deň PN; ak trvá
ďalej, posledný deň necháte prázdny. Ak PN začala v minulom mesiaci,
zadajte jej skutočný prvý deň. Náhradu príjmu platí zamestnávateľ za
kalendárne dni: 1. až 3. deň 25 % a 4. až 14. deň 55 % denného
vymeriavacieho základu (zákon č. 462/2003 Z. z.); od 15. dňa vypláca
nemocenské Sociálna poisťovňa. Náhrada sa zaokrúhľuje na centy nahor.
Patrí iba nemocensky poistenému zamestnancovi — nie dohodárovi
s nepravidelným príjmom ani pri DoBPŠ.

Denný vymeriavací základ je úhrn vymeriavacích základov na nemocenské
poistenie z uzavretých miezd predchádzajúceho kalendárneho roka delený
počtom jeho dní bez dní PN, zaokrúhlený na štyri desatinné miesta nadol,
najviac do maximálneho DVZ (2 × priemerná mzda spred dvoch rokov × 12 /
365). Ak pracovný pomer vznikol neskôr, rozhodujúce obdobie je od jeho
začiatku do konca mesiaca pred PN; pri poistení kratšom ako 90 dní sa DVZ
určí zo mzdy podľa zmluvy v mesiaci vzniku PN. Ak Fiškus nemá mzdy za
celé rozhodujúce obdobie (napr. ste ho začali používať v priebehu roka),
upozorní na chýbajúce mesiace — DVZ potom zadajte ručne.

Pri mesačnej mzde Fiškus zníži základnú mzdu pomerne za hodiny dovolenky
a pracovné dni PN; ak základnú mzdu zadáte ručne, nekráti ju. Výpočet
priemeru, DVZ aj krátenia vidíte v poznámkach na výplatnej páske.

## Dovolenky

Menu **Mzdy → Dovolenky** ukazuje za zvolený rok pri každom zamestnancovi
v pracovnom pomere nárok, prenos z minulého roka, čerpanie a zostatok
v dňoch (pri päťdňovom pracovnom týždni). Dohodárom dovolenka nepatrí.

- **Výmera** je 4 týždne (20 dní); 5 týždňov, ak zamestnanec do konca roka
  dovŕši 33 rokov (z rodného čísla) alebo sa trvalo stará o dieťa (prepínač
  pri zamestnancovi). Vyššiu výmeru podľa zmluvy alebo kolektívnej
  zmluvy zadáte pri zamestnancovi.
- **Nárok** za celý rok je celá výmera. Ak pracovný pomer v roku netrval
  celý rok, patrí 1/12 za každý celý kalendárny mesiac; pri menej ako
  60 pracovných dňoch 1/12 za každých 21 dní. Zákon zaokrúhľovanie
  neurčuje — Fiškus zaokrúhľuje na pol dňa nahor.
- **Čerpanie** sa berie z hodín dovolenky vo mzdách (aj v neuzavretom
  mesiaci), prepočítaných na dni podľa týždenného úväzku.
- **Prenos** je zostatok z minulého roka podľa evidencie vo Fiškuse. Ak
  ste Fiškus začali používať v priebehu roka, zadajte prenos ručne.

**Krátenie dovolenky** (§ 109 Zákonníka práce) je právo zamestnávateľa,
nie povinnosť, preto ho Fiškus počíta, až keď ho v detaile zamestnanca
zapnete:

- **za zameškané pracovné dni** (PN, rodičovská dovolenka a iné dôvody
  z § 109 ods. 1): za prvých 100 dní 1/12 ročnej výmery, za každých
  ďalších 21 dní ďalšia 1/12. Fiškus ponúkne pracovné dni PN zadané vo
  mzdách roka; iný počet zadáte ručne — napr. ak pripočítate rodičovskú
  dovolenku alebo odpočítate PN pre pracovný úraz, za ktorú sa nekráti.
  Dvanástiny zaokrúhľuje na pol dňa nadol.
- **za neospravedlnene zameškané zmeny**: 1 alebo 2 dni za zmenu, podľa
  vášho rozhodnutia; kratšie časti zmien sa sčítajú.

Ak pracovný pomer trval celý rok, po krátení ostane aspoň týždeň
dovolenky. Krátenie pre výkon trestu a prepočet nároku pri menej ako
60 odpracovaných dňoch pre dlhú neprítomnosť Fiškus nepočíta.

## Ako Fiškus počíta

- **Sociálne poistenie** po fondoch z hrubej mzdy, najviac z maximálneho
  vymeriavacieho základu (2026: 16 764 €; úrazové bez maxima); každý fond
  sa zaokrúhľuje na eurocent nadol.
- **Zdravotné poistenie** 2026: zamestnanec 5 %, firma 11 % (ZŤP 2,5 %
  a 5,5 %); 2025: 4 % a 11 %.
- **Preddavok na daň** zo základu (hrubá mzda + náhrada pri PN − poistné
  zamestnanca) po odpočítaní 1/12 nezdaniteľnej časti (2026: 497,23 €, nad
  2 173,59 € sa znižuje); pásma 19, 25, 30 a 35 % sú 1/12 ročných.
- **Daňový bonus** 100 € na dieťa do 15 rokov a 50 € do 18 rokov, nad
  základom 2 286 € (2026) sa znižuje o 1/10 rozdielu, spolu najviac 29 až
  64 % základu podľa počtu detí. Ak je bonus vyšší ako preddavok, rozdiel
  vyplatí zamestnávateľ.

## Príkaz na úhradu

Pri uzavretom mesiaci tlačidlo **Príkaz na úhradu…** zostaví hromadný
príkaz SEPA (XML), ktorý nahráte v internet bankingu:

| Úhrada | Účet | Symboly |
|---|---|---|
| výplaty | IBAN zamestnanca | správa „Mzda MM/RRRR“ |
| Sociálna poisťovňa | účet pobočky | VS pridelený poisťovňou, ŠS číslo výkazu MM99RRRR, KS 3118 |
| zdravotné poisťovne | účet poisťovne | VS zamestnávateľa v poisťovni |
| daňový úrad | predčíslie 500259 + OÚD / 8180 | VS 1100MMRRRR |

Účty a variabilné symboly poisťovní a osobný účet daňovníka (OÚD) zadáte
raz v **Platobných údajoch** priamo v okne príkazu. Úhrady bez IBAN
zamestnanca alebo bez údajov poisťovne sa nedajú vybrať a okno napíše,
čo doplniť. Zrážky zo mzdy (napr. exekúcie) uhraďte oprávneným osobám
samostatne.
## Zaúčtovanie do hlavnej knihy

V podvojnom účtovníctve sa pod súčtami uzavretého mesiaca zobrazí, či sú
mzdy zaúčtované. Tlačidlo **Zaúčtovať…** ukáže zápis a vytvorí interný
doklad k poslednému dňu mesiaca:

| MD | D | Text |
|---|---|---|
| 521 | 331 | hrubé mzdy |
| 527 | 331 | náhrada príjmu pri PN |
| 524 | 336 | poistné zamestnávateľa |
| 331 | 336 | poistné zamestnancov |
| 331 | 342 | preddavok na daň |
| 342 | 331 | daňový bonus vyplatený zamestnávateľom |
| 331 | 379 | zrážky zo mzdy |

Na účte 331 potom zostane presne suma na výplatu, na 336 poistné
a na 342 preddavok dane. Úhrady z banky ich vyrovnajú. Ak mesiac otvoríte
a mzdy sa zmenia, Fiškus upozorní, že doklad už nezodpovedá; po novom
uzavretí ho zaúčtujete znova a pôvodný doklad sa nahradí (číslo ostane).

## Mesačný výkaz pre Sociálnu poisťovňu

Pri uzavretom mesiaci (od januára 2026) tlačidlo **Výkaz SP** stiahne
riadny alebo opravný mesačný výkaz poistného a príspevkov vo formáte
Sociálnej poisťovne (schéma MVPP v2026). Opravný výkaz nahrádza pôvodne
zaslaný, preto obsahuje všetkých zamestnancov: mesiac otvorte, opravte
mzdy, znova uzavrite a stiahnite opravný výkaz. Súbor nahráte na portáli
Sociálnej poisťovne v eSlužbách pre odvádzateľov poistného. Pred podaním ho môžete
overiť v [testovacom validátore](https://esluzby.socpoist.sk/validator)
Sociálnej poisťovne.

| Údaj | Odkiaľ |
|---|---|
| vymeriavacie základy a poistné po fondoch | z výpočtu miezd, súhrn je súčet zamestnancov |
| typ zamestnanca | pracovný pomer, dohoda s pravidelným alebo nepravidelným príjmom, odvodová výnimka |
| počet dní | kalendárne dni pracovného vzťahu v mesiaci (od 2026 vrátane PN a iných sociálnych udalostí) |
| počet hodín | hodinová mzda: hodiny z miezd; mesačná: pracovné dni × týždenný čas / 5; inak kód 999 |
| deň výplaty, variabilný symbol, kto výkaz zostavil | z **Platobných údajov** v okne príkazu na úhradu |
| rodné číslo | z karty zamestnanca |

Ak niečo chýba, Fiškus výkaz nezostaví a napíše čo. Vylúčené doby
starostlivosti o dieťa a náhradu mzdy z vážnych
prevádzkových dôvodov zatiaľ nevyplní — v týchto prípadoch výkaz doplňte
na portáli.

## Výkazy zdravotných poisťovní

Pri uzavretom mesiaci tlačidlo **Výkazy ZP** ponúkne za každú zdravotnú
poisťovňu, v ktorej sú poistení zamestnanci mesiaca, **výkaz preddavkov**
alebo **opravný výkaz** (nahrádza celý pôvodný). Súbor je mesačný výkaz
preddavkov na zdravotné poistenie v textovom formáte (dávka 514, názov
napr. `N5142611.001`), ktorý nahráte v elektronickej pobočke poisťovne.

| Údaj | Odkiaľ |
|---|---|
| vymeriavací základ, preddavky zamestnanca a zamestnávateľa | z výpočtu miezd; ZŤP so zníženými sadzbami osobitne |
| počet dní | kalendárne dni pracovného vzťahu v mesiaci |
| číslo platiteľa | variabilný symbol poisťovne v **Platobných údajoch** (okno príkazu na úhradu) |
| deň výplaty | z **Platobných údajov** |
| IČO, DIČ, telefón, e-mail, IBAN | z nastavení firmy |

Dni, za ktoré je platiteľom poistného štát (materská, rodičovská
dovolenka), Fiškus neodpočítava — v takom prípade výkaz upravte
v elektronickej pobočke. Rozdielový (aditívny) výkaz nevytvára.

## Ročné zúčtovanie

Menu **Mzdy → Ročné zúčtovanie** vypočíta ročné zúčtovanie preddavkov na
daň (§ 38 zákona o dani z príjmov) zo súčtu uzavretých mesiacov roka.
Zamestnávateľ ho vykoná na písomnú žiadosť zamestnanca do 31. marca
nasledujúceho roka.

Ku každému zamestnancovi doplníte podľa jeho dokladov:

- že písomne požiadal o ročné zúčtovanie,
- príspevky na III. pilier (najviac 180 €),
- nezdaniteľnú časť na manžela/manželku (mesiace a vlastný príjem),
- príjmy, poistné, preddavky a bonus od iných zamestnávateľov z ich
  potvrdení.

Fiškus vyplní riadky tlačiva — príjmy, poistné, základ dane,
nezdaniteľné časti, daň podľa pásiem sadzieb, nárok na daňový bonus
a vyplatený bonus, zrazené preddavky — a výsledok: sumu, ktorú
zamestnávateľ zrazí (nedoplatok) alebo vráti (preplatok). **Tlačiť
doklad** pripraví doklad pre zamestnanca.

V poli **Vyrovnať vo mzde** zvolíte mzdu za január až apríl
nasledujúceho roka. Pri jej výpočte Fiškus vráti preplatok dane alebo
zrazí nedoplatok a doplatí alebo vyberie rozdiel daňového bonusu: zmení
sa čistá mzda, odvod dane daňovému úradu (príkaz na úhradu, kalendár)
aj zaúčtovanie (331/342). Na výplatnej páske je to samostatný riadok.
Preplatok treba vrátiť najneskôr pri zúčtovaní mzdy za apríl. Ak
zamestnanec už nepracuje, vyrovnajte rozdiel ručne.

Zamestnaneckú prémiu a daňový bonus na zaplatené úroky Fiškus nepočíta.

## Potvrdenie o príjmoch

Na tej istej obrazovke **Potvrdenia o príjmoch** vytlačí potvrdenie
o zdaniteľných príjmoch zo závislej činnosti (§ 39 ods. 5 zákona o dani
z príjmov) pre všetkých zamestnancov s príjmom v roku, alebo z detailu
zamestnanca iba preňho. Zamestnávateľ ho vystaví na žiadosť zamestnanca
do 10. februára, ak ročné zúčtovanie urobí iný zamestnávateľ, alebo do
10. marca, ak zamestnanec podáva daňové priznanie.

Fiškus vyplní údaje o zamestnancovi a zamestnávateľovi a z uzavretých
mesiacov roka:

- úhrn príjmov (r. 01) a z toho príjmy z dohôd (r. 01a),
- poistné zamestnanca na sociálne a zdravotné poistenie (r. 02),
- čiastkový základ dane (r. 03) a zrazené preddavky bez bonusu (r. 04),
- nezdaniteľnú časť, na ktorú zamestnávateľ prihliadal (r. 11),
- mesiace, ku ktorým sa sumy viažu (r. 13),
- deti a mesiace, za ktoré zamestnávateľ priznal a vyplatil daňový
  bonus (r. 14).

Príjmy od iných zamestnávateľov zadané pri ročnom zúčtovaní do
potvrdenia nepatria. Oslobodené príjmy (r. 05 až 10) a príspevky na
III. pilier zrazené zo mzdy (r. 12) Fiškus nevedie, potvrdenie ich
nevypĺňa.

## Termíny v kalendári

Keď firma má zamestnancov, kalendár ukáže termíny miezd za každý mesiac:

| Termín | Kedy |
|---|---|
| výplata miezd | deň výplaty v nasledujúcom mesiaci |
| poistné Sociálnej a zdravotným poisťovniam | v deň výplaty (bez určeného dňa výplaty posledným dňom mesiaca) |
| preddavky dane | do 5 dní od výplaty |

Termín, ktorý pripadne na deň pracovného pokoja, sa posunie na najbližší
pracovný deň. Deň výplaty zadáte v **Platobných údajoch** v okne príkazu na
úhradu. Pri uzavretých mzdách kalendár ukáže sumu a termín označí ako
splnený, keď sú všetky jeho úhrady na bankovom výpise.

## Peňažný denník

V jednoduchom účtovníctve sa mzdy zapisujú až pri úhrade. Fiškus spozná
platbu z bankového výpisu podľa účtu príjemcu, sumy a variabilného symbolu
(z uzavretých miezd za predchádzajúce dva mesiace aj aktuálny mesiac)
a rozpíše ju podľa opatrenia MF SR o jednoduchom účtovníctve:

| Úhrada | Stĺpec |
|---|---|
| čistá mzda zamestnancovi | e3 mzdy |
| preddavok dane daňovému úradu | e3 mzdy |
| poistné Sociálnej a zdravotnej poisťovni — časť zamestnanca | e3 mzdy |
| poistné — časť zamestnávateľa | e4 poistné a príspevky |

Výplatu v hotovosti spozná z pokladničného výdavku na meno zamestnanca
a sumu výplaty. Platbu, ktorú nespozná (napr. odvody za viac mesiacov
naraz), rozpíšete ručne.

:::info[Čo zatiaľ chýba]
Výkazy pre Sociálnu poisťovňu a zdravotné poisťovne (XML), mesačný prehľad
a ročné hlásenie pre finančnú správu, ročné zúčtovanie, výpočet náhrady
pri PN a dovolenke z priemerného zárobku. Pribudnú
v ďalších verziách — sumy z výplatnej listiny zatiaľ prepíšete do
formulárov poisťovní a finančnej správy.
:::
