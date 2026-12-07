---
title: Podvojné účtovníctvo
slug: podvojne
sidebar_position: 2
description: Účtový rozvrh, predkontácie, automatické účtovanie, hlavná kniha a závierka mikro a malej účtovnej jednotky.
tags: [účtovníctvo, podvojné]
---

# Podvojné účtovníctvo

## Účtový rozvrh a predkontácie

Rámcová účtová osnova pre podnikateľov (syntetické účty, druh, nedaňové
náklady), analytické účty firmy, strediská a zákazky. **Predkontácie** sú
vzory zaúčtovania — ktorý účet ide na MD, ktorý na D a akú časť sumy
(základ, DPH, celok). Fiškus má predvolené vzory pre bežné doklady a stráži, aby každý vzor bol
vyrovnaný (MD = D).

![Účtový rozvrh podľa rámcovej účtovej osnovy](../obrazky/uctovy-rozvrh.webp)
*Účtový rozvrh podľa rámcovej účtovej osnovy*


## Automatické účtovanie

![Účtovný denník — doklady zaúčtované automaticky podľa predkontácií](../obrazky/hlavna-kniha.webp)
*Účtovný denník — doklady zaúčtované automaticky podľa predkontácií*


| Doklad | Napríklad |
|---|---|
| vydaná faktúra | 311 / 602 (služby) alebo 604 (tovar) a 343 |
| prijatá faktúra | 518 (služby), 501 a 343 / 321; zásoby s príjemkou 131 (tovar) alebo 111 (materiál) |
| bankový pohyb | 221 / 311 |
| pokladničný doklad | 211 / … |
| skladový doklad | 132 / 131, 504 / 132 — pozri [ocenenie zásob](../sklad/ocenenie.md) |

Pri prijatej faktúre s druhom výdavku *Zásoby* rozhoduje príjemka, ktorá
je k faktúre pripojená: tovar sa obstaráva na 131, materiál na sklad na 111
(príjemka ich preúčtuje na 132 a 112, takže obstarávacie účty nemajú
zostatok). Bez príjemky ide materiál priamo do spotreby na 501. Ak sú na
príjemkách tovar aj materiál, Fiškus predkontáciu nenavrhne a faktúru
zaúčtujete ručne.

Ak majú obstarávacie účty 111 alebo 131 zostatok (napr. príjemka bez
pripojenej prijatej faktúry — príjemka účtuje 132/131, faktúra bez príjemky
ide na 501), Fiškus na to upozorní pri súvahe aj v kontrolách uzávierky
roka a uvedie počet takých príjemok. Pripojte faktúru k príjemke; tovar,
ku ktorému faktúra ešte neprišla, patrí na konci roka na 326
(nevyfakturované dodávky), faktúra bez príjemky na 139 alebo 119 (na
ceste).

Každý zápis sa dá zmeniť (iná predkontácia, stredisko, zákazka) a pridať sa
dajú ručné zápisy a interné doklady.

## Knihy a závierka

![Hlavná kniha: obraty a konečné stavy](../obrazky/hlavna-kniha-ucty.webp)
*Hlavná kniha: obraty a konečné stavy*

![Súvaha mikro účtovnej jednotky](../obrazky/suvaha.webp)
*Súvaha mikro účtovnej jednotky*

![Výkaz ziskov a strát](../obrazky/vysledovka.webp)
*Výkaz ziskov a strát*


- **Účtovný denník** — zápisy v časovom poradí.
- **Hlavná kniha** — obratová predvaha, obraty a zostatky účtov.
- **Kurzové rozdiely** pri úhrade v cudzej mene (aj pri čiastočných úhradách z eurového účtu) a k 31. 12.
- **Účtovná závierka** — súvaha a výkaz ziskov a strát mikro účtovnej
  jednotky (Úč MÚJ 1-01 a 2-01) alebo malej účtovnej jednotky (Úč POD
  1-01 a 2-01); počiatočné stavy z konečných stavov minulého roka.

**Vzor závierky** zvolíte nad súvahou pre každý rok zvlášť — veľkosť
účtovnej jednotky (§ 2 ods. 5 zákona o účtovníctve) určujete sami.
Predvolená je mikro účtovná jednotka. Riadky malej účtovnej jednotky sú
podľa šablóny registra účtovných závierok (súvaha r. 01 – 145, výkaz
ziskov a strát r. 01 – 61; výsledok v r. 100 súvahy = r. 61 výkazu).
Fiškus nerozlišuje položky voči prepojeným účtovným jednotkám a v rámci
podielovej účasti ani dlhodobé pohľadávky a záväzky — zostatky sú
v riadkoch „ostatné“ a krátkodobé; výsledok minulého roka, o ktorom
ešte nerozhodli (431), je v r. 98 alebo 99. Čistý obrat (r. 01 výkazu)
sú tržby z predaja výrobkov, tovaru a služieb (601, 602, 604, 606, 607).
Prejdite riadky s účtovníkom.

**Poznámky k účtovnej závierke** sú na karte *Poznámky*. Osnova sa riadi
vzorom závierky, ktorý ste zvolili na karte Súvaha:

| Vzor závierky | Poznámky | Osnova |
|---|---|---|
| mikro účtovná jednotka | Úč MÚJ 3-01 | čl. I Všeobecné údaje, čl. II Informácie o prijatých postupoch, čl. III Informácie k súvahe a výkazu ziskov a strát |
| malá účtovná jednotka | Úč POD 3-01 | čl. I – VII (všeobecné údaje, orgány, účtovné zásady, doplnenie súvahy a výkazu, iné aktíva a pasíva, udalosti po závierke, ostatné) |

Text píšete sami po článkoch. Fiškus doplní údaje o firme, právny základ
zostavenia a návrh zásad oceňovania podľa nastavení programu (majetok,
odpisový plán, spôsob oceňovania zásob, cudzia mena — dá sa prepísať).
Malej účtovnej jednotke pripojí aj prehľad hlavných riadkov súvahy
a výkazu ziskov a strát s minulým rokom. Prázdnu časť do poznámok
neuvedie.

Mikro účtovná jednotka má kratšiu osnovu, ale niekoľko vlastných bodov:
zmeny účtovných zásad, dotácie a ich účtovanie, vlastné akcie a podiely,
služby vo verejnom záujme. Väčšina malých firiem ich nechá prázdne —
vyplňte len to, čo sa vás týka. Opis činnosti a dátum schválenia
minuloročnej závierky osnova mikro účtovnej jednotky nemá, preto sa
nezadávajú. Udalosti po 31. 12. a ostatné informácie môžete uviesť
dobrovoľne; vytlačia sa na konci ako *Ďalšie informácie*.

Keď vzor závierky zmeníte, text ostane — obe osnovy používajú tie isté
polia, len ich inak usporiadajú.

*Tlačiť / PDF* pripraví poznámky na tlač s označením „poznámky Úč MÚJ
3-01“ alebo „poznámky Úč POD 3-01“ a IČO. Sumy sa uvádzajú v celých
eurách. Poznámky sa dajú dopĺňať aj po uzavretí roka.

### Uzávierka roka

Na karte **Súvaha** alebo **Výsledovka** pri minulom roku je panel
**Uzávierka roka**. Rok sa dá uzavrieť, keď:

- rok skončil,
- všetky doklady sú zaúčtované,
- hlavná kniha je vyrovnaná (MD = D, počiatočné stavy sedia),
- účtovné odpisy z registra majetku sú zaúčtované a doklad zodpovedá
  registru,
- kurzové rozdiely k 31. 12. sú zaúčtované a pre každú cudziu menu je kurz,
- sklad je ocenený bez chýb (žiadny výdaj nad stav v roku).

Upozorní aj na účty so zostatkom mimo riadkov závierky, na zostatok 111
a 131, na upozornenia prepočtu cudzej meny, na počiatočné stavy, ktoré
nenadväzujú na konečné stavy predchádzajúceho roka, a na neuzavretý
predchádzajúci rok (uzávierku to neblokuje).

Po uzavretí:

- doklady, pohyby peňazí, interné doklady, počiatočné stavy aj
  zaúčtovanie dokladov s dátumom v roku sa uzamknú;
- uloží sa súhrn: výnosy, náklady a výsledok hospodárenia;
- konečné stavy súvahových účtov sa prenesú ako **počiatočné stavy
  ďalšieho roka** (výsledok hospodárenia na 431). Ak ste ich v ďalšom roku
  zadali ručne, ostanú. Stavy prenesené uzávierkou sa pri opakovanom
  uzavretí (po otvorení a oprave roka) prepočítajú.

Rok sa dá znova otvoriť s uvedením dôvodu (zapíše sa do auditu); po
oprave ho znova uzavrite.

**Uzávierkové zápisy** v paneli ukážu uzavretie účtovných kníh podľa
postupov účtovania (účtová trieda 7):

| Zápis | Dátum | Účty |
|---|---|---|
| uzavretie nákladov | 31. 12. | 710 MD / 5xx D |
| uzavretie výnosov | 31. 12. | 6xx MD / 710 D |
| prevod výsledku | 31. 12. | zisk 710 / 702, strata 702 / 710 |
| uzavretie súvahových účtov | 31. 12. | aktíva 702 / účet, pasíva účet / 702 |
| otvorenie | 1. 1. | aktíva účet / 701, pasíva 701 / účet, výsledok na 431 |

Po zápisoch majú všetky účty vrátane 702 a 710 nulový zostatok. Do
obratov roka sa nezapočítavajú — súvaha a výkaz ziskov a strát sú zo
zostatkov pred uzavretím. Kým rok nie je uzavretý, zápisy sú návrh podľa
súčasných zostatkov. Dajú sa vytlačiť a exportovať do Excelu aj CSV.

### Kurzové rozdiely k 31. 12.

V **Súvahe** kliknite na **Kurzové rozdiely k 31. 12.** Fiškus prepočíta
kurzom ECB k 31. 12. všetko, čo je v cudzej mene:

- **neuhradené pohľadávky a záväzky** (311, 321). Prepočítaná suma platí aj
  pri úhrade v ďalšom roku,
- **pokladnice v cudzej mene**. Zostatok v mene je súčet dokladov, suma
  v účtovníctve je súčet dokladov v eurách (kurz ku dňu dokladu). Od
  ďalšieho roka sa začína prepočítanou sumou,
- **bankové účty v cudzej mene**. Pohyby v cudzej mene sa účtujú ručne
  v eurách na analytický účet banky, preto suma v účtovníctve je zostatok
  tohto účtu v hlavnej knihe. Zostatok v mene je súčet pohybov vo Fiškuse.
  Ak sa líši od výpisu (napríklad účet bol založený pred používaním
  Fiškusa), zadajte do riadku **Zostatok podľa výpisu k 31. 12.** sumu
  z výpisu.

Rozdiel je kurzový zisk (663) alebo strata (563) proti účtu pohľadávky,
záväzku, pokladnice alebo banky. Pokladnice a banky sa účtujú na ich
analytické účty z **Účty bánk a pokladníc**. Bankový účet v cudzej mene bez
analytického účtu alebo s nezaúčtovanými pohybmi Fiškus nepreráta a upozorní
na to. **Zaúčtovať** vytvorí interný doklad k 31. 12. Ďalšie zaúčtovanie ho
nahradí, takže po doplnení kurzu alebo pohybov stačí kliknúť znova.

![Kurzové rozdiely k 31. 12. — pohľadávka, záväzok a pokladnica v cudzej mene](../obrazky/kurzove-rozdiely.webp)
*Kurzové rozdiely k 31. 12.: pohľadávka, záväzok a pokladnica v CZK*

## Daň z príjmov právnickej osoby

Obrazovka **Dane → Daň z príjmov PO** vypočíta daň firmy za rok
z hlavnej knihy. Je to podklad k priznaniu — riadky tlačiva vyplníte na
portáli finančnej správy. Výpočet ide v tomto poradí:

1. **Výsledok hospodárenia pred zdanením** — výnosy mínus náklady
   z hlavnej knihy. Účty dane z príjmov (59x) sa nepočítajú.
2. **Úpravy výsledku.** Fiškus sám pripočíta náklady a odpočíta výnosy na
   účtoch, ktoré má účtový rozvrh označené ako nedaňové (napr. 513
   reprezentácia, 543 dary, 545 pokuty). Ostatné položky doplníte ručne:
   neuhradené služby, rozdiel účtovných a daňových odpisov, nadlimitné
   cestovné a podobne. Ak chcete zadať všetko sami, zapnite **Nedaňové
   účty z rozvrhu nepoužiť**.
3. **Odpočet daňovej straty.** Zadáte neodpočítaný zostatok straty
   z každého z posledných piatich rokov. Fiškus odpočíta od najstaršej:
   mikrodaňovník do výšky základu dane, ostatní najviac do polovice.
   Menej odpočítate poľom **Odpočítať najviac**.
4. **Sadzba** podľa zdaniteľných príjmov: 10 % do 100 000 €, 21 % do
   5 000 000 €, nad túto sumu 24 %. Fiškus berie výnosy z účtovníctva;
   ak sa zdaniteľné príjmy líšia (napr. oslobodené príjmy), zadajte ich.
5. **Minimálna daň** podľa príjmov: 340 € do 50 000 €, 960 € do
   250 000 €, 1 920 € do 500 000 €, 3 840 € nad 500 000 € a za rok 2026
   11 520 € nad 5 000 000 €. Platí sa aj pri strate. Rozdiel oproti
   vypočítanej dani Fiškus ukáže ako sumu na zápočet v ďalších troch
   rokoch; zostatky z minulých rokov zadáte a započítajú sa na daň, ktorá
   minimálnu daň prevyšuje.
6. **Zaplatené preddavky** a výsledná **daň na úhradu** alebo
   **preplatok**. Pod výpočtom je aj to, či a aké preddavky sa platia
   v ďalšom roku (daň nad 5 000 € štvrťročne, nad 16 600 € mesačne).

Čo zákon viaže na ďalšie podmienky, rozhodujete vy:

| Nastavenie | Voľby |
| --- | --- |
| Mikrodaňovník | podľa príjmov (do 50 000 €), áno, nie — napríklad pri prepojených osobách |
| Minimálna daň | plná, polovičná (najmenej 20 % zamestnancov so zdravotným postihnutím), neplatí sa (prvý rok novej firmy, likvidácia, konkurz) |

Úpravy sa ukladajú pre firmu a rok. **Tlačiť** vytlačí samotný výpočet.

**Prenos z minulého roka.** Ak máte uložený výpočet za minulý rok a zostala
z neho neodpočítaná strata alebo minimálna daň na zápočet, Fiškus to
ukáže a tlačidlom **Prevziať z roku …** doplní riadky do formulára. Sumy
môžete pred uložením upraviť.

**Zaúčtovať daň** vytvorí interný doklad k 31. 12. so zápisom 591/341 na
sumu dane za rok. Ďalšie zaúčtovanie doklad nahradí. Ak sa výpočet po
zaúčtovaní zmení, obrazovka na rozdiel upozorní. Zaplatené preddavky
a úhradu dane účtujete z banky na účet 341.

**XML pre eDane.** Za rok 2025 stiahnete priznanie tlačidlom **XML pre
eDane** a načítate ho do formulára DPPOv25 na portáli finančnej správy.
Fiškus vyplní:

- hlavičku (DIČ, IČO, názov a sídlo z nastavení firmy, SK NACE a hlavnú
  činnosť z časti **Hlavička priznania**, mikrodaňovníka a voľby
  minimálnej dane),
- II. časť: výsledok hospodárenia (r. 100), nedaňové účty z rozvrhu
  (r. 130), vlastné položky v zvolených riadkoch, základ dane, odpočet
  straty (r. 410), sadzbu, daň, minimálnu daň a jej zápočet, preddavky
  a daň na úhradu alebo preplatok,
- tabuľku A (reprezentácia z účtu 513 v r. 6, ostatné v r. 16), tabuľku D
  (straty po rokoch) a tabuľku K (zápočet minimálnej dane),
- osobu oprávnenú na podanie (štatutár alebo splnomocnená osoba) z časti
  **Osoba oprávnená na podanie** — vyplňte priezvisko, meno a vzťah
  k firme (napr. konateľ), adresa a kontakt sú nepovinné.

**Riadok priznania pri vlastnej položke.** Každej vlastnej položke
vyberte riadok II. časti, kam patrí:

| Zvyšujú výsledok | Znižujú výsledok |
|---|---|
| r. 110 — ceny medzi závislými osobami | r. 210 — príjmy, ktoré nie sú predmetom dane |
| r. 140 — výdavky daňové až po zaplatení, nezaplatené | r. 230 — príjmy oslobodené podľa § 13 |
| r. 150 — účtovné odpisy vyššie ako daňové | r. 240 — príjmy oslobodené podľa § 13a a 13b (príloha sa dopĺňa na portáli) |
| r. 170 — likvidácia, konkurz, predaj podniku | r. 250 — daňové odpisy vyššie ako účtovné |
| r. 180 — ostatné (predvolené) | r. 260 — predaj podielov oslobodený podľa § 13c |
| | r. 270 — výdavky z minulých rokov zaplatené teraz |
| | r. 290 — ostatné (predvolené) |

Riadok 200 je súčet riadkov 110 až 180, riadok 300 súčet riadkov 210 až
290. Na výpočet dane voľba riadku nemá vplyv.

Do tabuliek D a K patrí aj pôvodná výška straty alebo rozdielu — ak sa
líši od zostatku, zadajte ju do poľa **Pôvodná strata** (**Pôvodný
rozdiel**).

:::warning[Na portáli priznanie skontrolujte a doplňte]
Fiškus nevypĺňa právnu formu, tabuľky B, C, E až J (napr. rozpis
odpisov k r. 150 a 250), transakcie závislých osôb, riadky 220 a 280,
podiel zaplatenej dane (2 %) ani žiadosť o vrátenie preplatku. Úľavy zadané v poli Úľavy idú do r. 610; zápočet dane
zaplatenej v zahraničí zapíšte do r. 710.
:::

:::note[Obmedzenia]
Výpočet je pre zdaňovacie obdobie kalendárny rok 2025 a 2026. XML je pre
rok 2025; tlačivo za rok 2026 finančná správa ešte nevydala.
:::

:::tip[Úloha: od faktúry k súvahe]
V ukážkovej firme prepnite druh účtovníctva na podvojné. Nájdite jednu
vydanú faktúru v účtovnom denníku, sledujte jej zápis na účte 311
v hlavnej knihe a potom jej úhradu z banky. Kde sa pohľadávka objaví
v súvahe, ak úhrada príde až v januári?
:::
