---
title: Úhrady, zaúčtovanie a výkazy
sidebar_position: 2
description: Príkaz na úhradu miezd a odvodov, zaúčtovanie do hlavnej knihy a peňažného denníka, mesačný výkaz pre Sociálnu poisťovňu a výkazy zdravotných poisťovní.
tags: [mzdy, výkazy, odvody]
---

# Úhrady, zaúčtovanie a výkazy

Po uzavretí mesiaca Fiškus pripraví úhrady, zaúčtovanie a výkazy pre
poisťovne z tých istých súm, ktoré sú na výplatnej listine.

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
| vylúčená doba (starostlivosť o dieťa) | z polí Rodičovská dovolenka od – do na karte zamestnanca: v mesiaci začiatku iba OD, v mesiaci konca iba DO, medzi nimi „trvá“ |
| náhrada mzdy z vážnych prevádzkových dôvodov | suma a obdobie zo vstupov mesiaca (pole Prevádzkové dôvody) |

Ak niečo chýba, Fiškus výkaz nezostaví a napíše čo. Počet dní štrajku
a údaj o trénerovi zapísanom v registri výkaz nevypĺňa — v týchto
prípadoch ho doplňte na portáli.

## Mesačný prehľad pre daňový úrad

Prehľad o zrazených a odvedených preddavkoch na daň z príjmov zo závislej
činnosti (tlačivo PREHLADv26) podáva zamestnávateľ do konca nasledujúceho
mesiaca. Pri uzavretých mzdách ho stiahnete tlačidlom **Prehľad DÚ →
Riadny prehľad** ako XML a načítate do formulára na portáli finančnej
správy. **Opravný prehľad** nahrádza už podaný a uvedie dnešný dátum ako
deň zistenia opravy.

| Riadok | Odkiaľ |
|---|---|
| 0 — zúčtované zdaniteľné príjmy | hrubé mzdy mesiaca (bez náhrady príjmu pri PN) |
| 1 — zrazené preddavky a dátum | preddavky pred daňovým bonusom; dátum je deň výplaty z **Platobných údajov** v nasledujúcom mesiaci |
| 2 — ročné zúčtovanie | zrazené nedoplatky (+) a vrátené preplatky (−) zúčtované v mesiaci |
| 4 | súčet riadkov 1 a 2 |
| 5 — daňový bonus | bonus vyplatený z preddavkov (−), bonus vybratý späť (+) |
| 8 — odvodová povinnosť | riadok 4 + riadok 5 |
| A, B, C | bonus spolu; z preddavkov; z prostriedkov zamestnávateľa |

Daňový bonus sa vypláca z úhrnu preddavkov všetkých zamestnancov. Ak
preddavky nestačia, zvyšok platí zamestnávateľ zo svojho (riadok C) —
po stiahnutí na to Fiškus upozorní.

**Vrátenie bonusu (III. časť).** Ak v **Platobných údajoch** v okne
[príkazu na úhradu](#prikaz-na-uhradu) vyplníte *Účet na vrátenie daňového
bonusu*, prehľad za mesiac s riadkom C požiada daňový úrad o poukázanie
tejto sumy na váš účet. Bez účtu Fiškus III. časť nevypĺňa a o vrátenie
požiadate priamo vo formulári na portáli. O zamestnaneckú prémiu a bonus
na zaplatené úroky Fiškus nežiada.

Fiškus nevypĺňa riadky 1a,
1b, 3, 6 a 7 (príjmy podľa § 5 ods. 4, opravy podľa § 40, zamestnanecká
prémia, bonus na zaplatené úroky).

Zamestnávateľa – fyzickú osobu Fiškus spozná podľa DIČ (začína číslicou 1)
a namiesto obchodného mena uvedie meno a priezvisko. Ak niečo chýba (DIČ,
adresa, deň výplaty, osoba, ktorá prehľad zostavila), prehľad nezostaví
a napíše čo.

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
