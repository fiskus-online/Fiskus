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

```cards
- title: Dovolenka a PN
  href: ./dovolenka-pn.md
  icon: clock
  text: Náhrada mzdy, náhrada príjmu pri PN, nárok na dovolenku a jej krátenie.
- title: Úhrady, zaúčtovanie a výkazy
  href: ./uhrady-vykazy.md
  icon: file-text
  text: Príkaz na úhradu, hlavná kniha, výkaz pre Sociálnu poisťovňu a zdravotné poisťovne.
- title: Ročné zúčtovanie
  href: ./rocne-zuctovanie.md
  icon: percent
  text: Ročné zúčtovanie preddavkov na daň a potvrdenie o príjmoch.
- title: Dochádzka
  href: ./dochadzka.md
  icon: users
  text: Terminál na tablete, výkaz, neprítomnosti, pracovná doba a hodiny do miezd.
```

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
mesiaca), odmeny, hodiny [dovolenky, dočasnú pracovnú neschopnosť](dovolenka-pn.md), iné
náhrady a zrážky — a uvidíte celú výplatnú pásku.

Ak používate [dochádzku](dochadzka.md), odpracované hodiny zamestnancov
s hodinovou mzdou a zvýhodnenia za prácu v noci, cez víkend a vo sviatok
prevezmete tlačidlom **Z dochádzky** — pozri
[Hodiny a zvýhodnenia do miezd](dochadzka.md#hodiny-a-zvyhodnenia-do-miezd).

### Práca nadčas

Hodiny práce nadčas zadáte do poľa **Nadčas (hod.)**. Za prácu nadčas
patrí zamestnancovi dosiahnutá mzda a mzdové zvýhodnenie najmenej 25 %
priemerného zárobku (§ 121 Zákonníka práce):

| | Mesačná mzda | Hodinová mzda |
|---|---|---|
| **Mzda za nadčas** | mesačná mzda / fond pracovného času mesiaca × hodiny nadčasu | hodiny nadčasu sú súčasťou odpracovaných hodín |
| **Zvýhodnenie** | hodiny × 25 % priemerného zárobku | hodiny × 25 % priemerného zárobku |

Príklad: mzda 1 450 €, fond 168 hodín, nadčas 6,25 hodiny, priemerný
zárobok 8,3654 €/h → mzda za nadčas 53,94 €, zvýhodnenie 13,08 €
(13,0709 € zaokrúhlené na centy nahor).

Zákon neurčuje, ako sa pri mesačnej mzde vypočíta mzda za hodinu nadčasu,
ani ako sa zvýhodnenie zaokrúhli. V **Mzdy → Sadzby a pravidlá… →
Výpočet** si preto zvolíte:

| Pravidlo | Predvolené | Druhá možnosť |
|---|---|---|
| **Mzda za hodinu nadčasu** | mesačná mzda / fond pracovného času daného mesiaca — v kratšom mesiaci je hodina drahšia | mesačná mzda / priemerný fond (týždenný pracovný čas × 52 / 12; pri 40 hodinách 173,33 h) — hodina stojí každý mesiac rovnako |
| **Zaokrúhlenie zvýhodnení** | na centy nahor, v prospech zamestnanca | matematicky |

Príklad vyššie pri priemernom fonde: 1 450 / 173,33 × 6,25 = 52,28 €.
Zaokrúhlenie platí pre zvýhodnenie za nadčas aj za noc, sobotu, nedeľu
a sviatok. Výpočet je vždy rozpísaný v poznámke na páske.

Vyššiu sadzbu — 35 % pri rizikových prácach alebo dohodnutú v zmluve —
nastavíte pre celú firmu v **Mzdy → Sadzby a pravidlá…** (pozri
[Vlastné sadzby zvýhodnení](dochadzka.md#vlastne-sadzby-zvyhodneni)).
Výplatná páska uvádza sadzbu, ktorou sa zvýhodnenie počítalo.

Priemerný zárobok Fiškus berie z predchádzajúceho štvrťroka (rovnako ako
pri dovolenke) alebo z poľa **Priemerný zárobok**, ak ho zadáte ručne.
Obe sumy sú súčasťou hrubej mzdy, majú vlastné riadky na výplatnej páske
a hodiny nadčasu sa rátajú do priemerného zárobku ďalšieho štvrťroka.

Ak má zamestnanec nadčas zahrnutý v mzde (§ 121 ods. 2), hodiny
nezadávajte. Pri dohodách sa pole neponúka —
práca nadčas sa pri nich nevykonáva.

#### Náhradné voľno za nadčas

Ak ste sa so zamestnancom dohodli, že za nadčas bude čerpať náhradné
voľno (§ 121 ods. 3 Zákonníka práce), zadajte tieto hodiny do poľa
**Z toho za náhradné voľno (hod.)** — sú súčasťou hodín v poli Nadčas,
nie navyše. Za každú hodinu nadčasu patrí hodina voľna a zvýhodnenie za
ňu nepatrí.

Zákon neurčuje, kedy sa pri mesačnej mzde vyplatí mzda za nadčas, za
ktorý sa čerpá voľno — je to vec dohody. Vyberiete si v **Mzdy → Sadzby
a pravidlá… → Náhradné voľno za nadčas**:

| Mzda za nadčas | V mesiaci nadčasu | V mesiaci čerpania voľna |
|---|---|---|
| **pri čerpaní voľna** (predvolené) | za tieto hodiny sa nevyplatí nič | mesačná mzda sa nekráti |
| **v mesiaci nadčasu** | mzda za nadčas sa vyplatí za všetky hodiny, zvýhodnenie iba za hodiny bez voľna | čerpané voľno je bez mzdy — zadáte ho do poľa **Čerpané náhradné voľno (hod.)** a mesačná mzda sa pomerne kráti |

V oboch prípadoch dostane zamestnanec každú hodinu zaplatenú raz. Pri
hodinovej mzde na voľbe nezáleží: hodiny nadčasu sú v odpracovaných
a zaplatené, za čas voľna mzda nepatrí.

Príklad (mzda 1 600 €, fond 160 hodín, priemerný zárobok 10 €/h, nadčas
10 hodín, z toho 4 hodiny za náhradné voľno):

- *pri čerpaní voľna* — mzda za nadčas 6 hodín je 60 €, zvýhodnenie
  15 €; štyri hodiny si zamestnanec vyčerpá pri plnej mesačnej mzde,
- *v mesiaci nadčasu* — mzda za nadčas 10 hodín je 100 €, zvýhodnenie
  15 €; keď si štyri hodiny vyčerpá, mzda za ten mesiac je
  1 600 × 156 / 160 = 1 560 €.

Pole **Čerpané náhradné voľno (hod.)** sa zobrazuje iba pri voľbe
„v mesiaci nadčasu“ a pri mesačnej mzde; tlačidlo **Z dochádzky** ho
vyplní z neprítomností Náhradné voľno.

Čerpanie zapisujte v [dochádzke](dochadzka.md#nepritomnost) ako
neprítomnosť **Náhradné voľno**. Detail zamestnanca vo mzdách potom
ukazuje stav: **Náhradné voľno za nadčas: nárok 8,00 h, čerpané 6,00 h,
ostáva 2,00 h — vyčerpať do konca mesiaca január 2027**. Nárok sa berie
z miezd za posledné dva roky, čerpanie z dochádzky; čerpanie sa
odpočítava od najstaršieho nároku.

Voľno treba poskytnúť najneskôr do konca štvrtého kalendárneho mesiaca
po mesiaci nadčasu, ak ste si nedohodli iný termín (§ 121 ods. 4). Inú
dohodnutú lehotu (1 až 36 mesiacov) nastavíte na tom istom mieste
v poli **Lehota čerpania (mesiace)**. Čo ostane po lehote, Fiškus
zvýrazní červeno s textom **po lehote 4 mesiacov, patrí za ne
zvýhodnenie** — zvýhodnenie potom doplaťte v poli **Odmeny a príplatky**
a hodiny za náhradné voľno v mesiaci nadčasu znížte, ak je ešte
otvorený. Samo sa nedopláca.

Pravidlá platia pre celú firmu a pre mesiace, ktoré ešte nie sú
uzavreté; zmena sa zapíše do auditu.

Ak vediete [dochádzku](dochadzka.md), detail zamestnanca s mesačnou mzdou
ukáže čas nad fond pracovného času s odkazom **použiť ako nadčas**. Sám
sa neprenáša: o tom, či ide o prácu nadčas, rozhoduje zamestnávateľ.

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

## Termíny v kalendári

Keď firma má zamestnancov, kalendár ukáže termíny miezd za každý mesiac:

| Termín | Kedy |
|---|---|
| výplata miezd | deň výplaty v nasledujúcom mesiaci |
| poistné Sociálnej a zdravotným poisťovniam | v deň výplaty (bez určeného dňa výplaty posledným dňom mesiaca) |
| preddavky dane | do 5 dní od výplaty |

Termín, ktorý pripadne na deň pracovného pokoja, sa posunie na najbližší
pracovný deň. Deň výplaty zadáte v **Platobných údajoch** v okne
[príkazu na úhradu](uhrady-vykazy.md#prikaz-na-uhradu). Pri uzavretých mzdách kalendár ukáže sumu a termín označí ako
splnený, keď sú všetky jeho úhrady na bankovom výpise.

:::info[Čo zatiaľ chýba]
Mesačný prehľad a ročné hlásenie pre finančnú správu, registračné listy
pre Sociálnu poisťovňu a oznámenia zmien zdravotným poisťovniam. Pribudnú
v ďalších verziách — dovtedy ich podáte na portáloch finančnej správy
a poisťovní so sumami z výplatnej listiny a mzdového listu.
:::
