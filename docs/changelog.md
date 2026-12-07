---
title: Prehľad zmien
slug: zmeny
sidebar_position: 90
description: Čo pribudlo v jednotlivých verziách Fiškusa.
tags: [prehľad]
---

# Prehľad zmien

Verzie sú značky v repozitári (`v0.2.0`). Podrobný zoznam funkcií po
etapách je v [pláne vývoja](./ROADMAP.md).

## 0.10.13

- **Daň z príjmov PO: XML priznania.** Za rok 2025 stiahnete priznanie
  právnickej osoby ako XML pre formulár DPPOv25 — hlavička, II. časť,
  tabuľka nedaňových výdavkov, strát a zápočtu minimálnej dane.
- **Mesačný prehľad pre daňový úrad.** Pri uzavretých mzdách stiahnete
  Prehľad o zrazených a odvedených preddavkoch na daň (PREHLADv26) ako
  XML — riadny aj opravný, s rekapituláciou daňového bonusu.
- **Mesačný výkaz SP: vylúčené doby a prevádzkové dôvody.** Karta
  zamestnanca má obdobie rodičovskej dovolenky, mzdy nové pole
  Prevádzkové dôvody (hod.) s náhradou 60 – 100 % priemerného zárobku
  (percento v Sadzbách a pravidlách). Oboje ide do XML výkazu.
- **E-faktúra: vlastná kontrola pravidiel.** Fiškus e-faktúru skontroluje
  podľa hlavných pravidiel EN 16931 a Peppol aj bez poštára — pri
  vytvorení, odoslaní aj pri prijatej (počet nálezov v schránke, znenie
  nad konceptom). Pri dodaní do EÚ pribudol v e-faktúre štát dodania.
- **Call-off stock.** Nová obrazovka Dane → Call-off stock na záznamy
  o tovare v sklade pre vopred známeho odberateľa (§ 8a, § 11a): lehota
  12 mesiacov so stavom a upozornením, nahradenie odberateľa, vrátenie.
  Dodávateľské záznamy plnia II. časť súhrnného výkazu aj jeho XML.
- **Daň z príjmov právnickej osoby.** Nová obrazovka Dane → Daň
  z príjmov PO: výsledok hospodárenia a nedaňové účty z hlavnej knihy,
  vlastné úpravy základu dane, odpočet straty, sadzba 10/21/24 %,
  minimálna daň a jej zápočet, preddavky a daň na úhradu. Mikrodaňovníka
  a výnimky z minimálnej dane si nastavíte.
- **Daň z príjmov PO: zaúčtovanie a prenos.** Tlačidlo Zaúčtovať daň
  vytvorí interný doklad 591/341 k 31. 12. Neodpočítanú stratu
  a minimálnu daň na zápočet prevezmete z výpočtu minulého roka.
- **Závierka: poznámky mikro účtovnej jednotky.** Karta Poznámky má
  osnovu Úč MÚJ 3-01 (čl. I – III) pre závierku mikro účtovnej jednotky;
  doteraz boli poznámky iba pre malú (Úč POD 3-01).
- **Kniha jázd: DPH zo súkromných jázd.** Pri vozidle s plným odpočtom
  DPH zapnete zdanenie súkromných jázd (§ 9 ods. 2): priznanie každé
  obdobie vypočíta daň z nákladov na vozidlo podľa podielu súkromných
  kilometrov (r. 03 – 04, KV D.2).
- **Kniha jázd: oprava.** Úprava existujúceho vozidla sa neuložila
  (chyba „Neplatné JSON dáta“); nové vozidlo sa pridať dalo.
- **Sklad: vedľajšie náklady obstarania.** Pri príjemke zadáte clo,
  dopravu a ďalšie náklady jednou sumou; Fiškus ich rozpočíta na riadky
  podľa hodnoty alebo množstva a zvýši o ne ocenenie zásob.
- **DPH: dovoz s daňou uvedenou v priznaní (§ 84a).** Colné vyhlásenie
  s voľbou Daň uvádzam v priznaní ide do r. 11c – 12e a odpočet do
  r. 23a – 23c; colnému úradu sa platí iba clo. Pre platiteľov so
  statusom schváleného hospodárskeho subjektu.
- **Ročné hlásenie o vyúčtovaní dane.** Na obrazovke Ročné zúčtovanie
  zostavíte hlásenie pre daňový úrad (HLASENIEv23) ako XML — súčty
  mesačných prehľadov, zamestnanci bez ročného zúčtovania aj s ním;
  odvedené preddavky môžete zadať ručne.
- **Daňové priznanie FO typ A.** Kto má za rok len príjmy zo zamestnania,
  stiahne na obrazovke Daň z príjmov aj XML pre formulár DPFOA (2025) —
  s deťmi, manželom/kou, DDS a vrátením preplatku.
- **Žiadosť o vrátenie daňového bonusu.** Keď bonus presiahne preddavky
  a v Platobných údajoch je účet na vrátenie, mesačný prehľad pre daňový
  úrad požiada v III. časti o poukázanie rozdielu.
- **Priznanie PO: riadky vlastných položiek a osoba oprávnená na podanie.**
  Vlastnú úpravu výsledku hospodárenia zaradíte do riadku priznania
  (napr. r. 140, 150, 250, 270) a XML vyplní aj osobu, ktorá priznanie
  podpisuje.

## 0.10.12

- **Dochádzka: QR kód cez kameru tabletu.** V nastavení dochádzky
  vytvoríte zamestnancovi QR kód na vytlačenie; na termináli ho ukáže
  kamere namiesto čipu alebo PIN-u. Kamera funguje iba pri HTTPS.
- **Mzdy: ďalšie pravidlá v nastavení.** V Mzdy → Sadzby a pravidlá…
  si firma zvolí, či sa mzda za hodinu nadčasu počíta z fondu mesiaca
  alebo z priemerného fondu, či sa zvýhodnenia zaokrúhľujú nahor alebo
  matematicky, a vyšší ročný limit plateného voľna na lekára a na
  sprevádzanie (od 7 dní).
- **Mzdy: náhradné voľno za nadčas.** Nové pole Z toho za náhradné
  voľno (hod.): za tieto hodiny nadčasu nepatrí zvýhodnenie. Detail
  zamestnanca sleduje nárok, čerpanie z dochádzky a lehotu. V Mzdy →
  Sadzby a pravidlá… si firma zvolí, či sa mzda za taký nadčas vyplatí
  pri čerpaní voľna alebo hneď, a lehotu čerpania (zákonné 4 mesiace).
- **Dochádzka: ročný limit plateného voľna.** Fiškus sleduje 7 dní
  v roku na lekára a 7 dní na sprevádzanie; čas nad limit označí ako
  voľno bez náhrady mzdy a do miezd ho neprevezme.
- **Mzdy: PN z dochádzky.** Celodenné PN zapísané v dochádzke sa
  prevezmú do miezd ako obdobia PN — víkend ani sviatok PN nepreruší
  a prvý deň sa nájde aj v predchádzajúcom mesiaci. PN upravené vo
  mzdách ostávajú.
- **Mzdy: sadzby zvýhodnení.** V Mzdy → Sadzby a pravidlá… nastavíte pre firmu
  sadzbu za nočnú prácu, sobotu, nedeľu a nadčas (napríklad 50 % a 35 %
  pri rizikových prácach alebo znížené 35 / 45 / 90 % pri pravidelnej
  práci). Zvýhodnenia sa po novom zaokrúhľujú na centy nahor.
- **Mzdy: lekár a prekážky v práci.** Nové pole Lekár, prekážky (hod.):
  náhrada mzdy z priemerného zárobku a krátenie mesačnej mzdy ako pri
  dovolenke, bez vplyvu na čerpanie dovolenky. Lekár a sprevádzanie
  z dochádzky sa prevezmú tlačidlom Z dochádzky.
- **Mzdy: práca nadčas.** Nové pole Nadčas (hod.): Fiškus vypočíta mzdu
  za nadčas (mesačná mzda / fond × hodiny) a zvýhodnenie 25 % priemerného
  zárobku. Čas nad fond z dochádzky sa ponúkne ako hodiny nadčasu.
- **Dochádzka: kontrola rozpisu.** Pri dňoch s naplánovanou zmenou sa
  vypíše meškanie, skorší odchod a zmena, na ktorú zamestnanec neprišiel;
  súčet za mesiac je v prehľade, vo výkaze, na tlači a v exporte.
  Tolerancia meškania sa nastaví v minútach.
- **Dochádzka: zmeny a rozpis.** V nastavení dochádzky sa pomenujú zmeny
  (ranná, poobedná, nočná) a vo výkaze zamestnanca sa priradia dňom —
  jednotlivo alebo naraz na pracovné dni mesiaca. Deň s rozpisom sa riadi
  zmenou namiesto pracovnej doby.
- **Oprava:** zmena, ktorá sa začala posledný deň mesiaca a skončila až
  v nasledujúcom, sa vo výkaze ukazovala ako neukončená.
- **Mzdové zvýhodnenia z dochádzky.** Tlačidlo Z dochádzky vo mzdách
  prevezme okrem hodín aj zvýhodnenia za prácu v noci (40 %), v sobotu
  (50 %), v nedeľu (100 % minimálnej hodinovej mzdy) a vo sviatok (100 %
  priemerného zárobku). Nové pole Mzdové zvýhodnenia má vlastný riadok na
  výplatnej páske.
- **Dovolenka a služobná cesta z dochádzky.** Tlačidlo Z dochádzky prevezme
  aj hodiny dovolenky zapísanej v dochádzke; služobná cesta sa ráta do
  odpracovaných hodín. Na PN a lekára v dochádzke detail mzdy upozorní.
- **Dochádzka: čip alebo karta.** Na termináli sa dá namiesto mena
  a PIN-u priložiť čip ku čítačke pripojenej k tabletu (USB alebo
  Bluetooth čítačka, ktorá píše ako klávesnica); príchod sa zapíše hneď.
- **Dochádzka: neprítomnosť.** Vo výkaze zamestnanca sa zapíše dôvod
  neprítomnosti (lekár, služobná cesta, dovolenka, PN, OČR, voľno,
  neospravedlnená) na celý deň alebo na hodiny; ospravedlnená sa ráta do
  rozdielu oproti fondu.
- **Dochádzka: pracovná doba.** V nastavení dochádzky sa zadá pracovná
  doba od – do a čas prestávky; práca mimo pracovnej doby sa vo výkaze
  počíta zvlášť a automatická prestávka sa ráta od zadaného času.
  Zamestnanec s inou zmenou môže mať vlastnú pracovnú dobu.
- **Dochádzka: noc, víkend a sviatok.** Z odpracovaného času sa zvlášť
  počíta práca v noci (22:00 – 6:00), v sobotu, v nedeľu a vo sviatok —
  v prehľade, vo výkaze, na tlači aj v exporte.
- **Návod.** Nové stránky Predaj → Adresár a Predaj → E-maily (nastavenie
  SMTP, texty správ so zástupnými znakmi, história odoslaných správ).
  Návod k mzdám je rozdelený na stránky: mzdy, dovolenka a PN, úhrady
  a výkazy, ročné zúčtovanie, dochádzka. Dochádzka a dovolenky majú v návode
  snímky obrazovky.
- **Tlač výkazu dochádzky.** Mesačný výkaz zamestnanca na hárku A4
  s príchodmi, odchodmi, prestávkami, súčtom oproti fondu a podpismi —
  pre jedného zamestnanca alebo pre všetkých naraz.
- **Hodiny z dochádzky do miezd.** Tlačidlo Hodiny z dochádzky vo mzdách
  prevezme odpracované hodiny zamestnancom s hodinovou mzdou; zamestnanca
  s nevyriešenou dochádzkou vynechá a vypíše.
- **Dochádzka.** Nová časť Mzdy → Dochádzka: zamestnanci si na tablete
  zapisujú príchod, prestávku a odchod menom a PIN-om (terminál sa otvára
  tajným odkazom, bez prístupu k účtovníctvu). V programe je prehľad, kto
  je v práci, odpracovaný čas oproti fondu, výkaz po dňoch a ručné opravy.
- **Krátenie dovolenky.** V detaile dovolenky zamestnanca sa dá zapnúť
  krátenie podľa § 109 Zákonníka práce: za zameškané pracovné dni (PN
  z miezd alebo ručne zadaný počet) a za neospravedlnené zmeny.
- **Opravný výkaz pre Sociálnu poisťovňu.** Tlačidlo Výkaz SP ponúka
  riadny aj opravný mesačný výkaz; opravný nahrádza pôvodne zaslaný.
- **Výkazy zdravotných poisťovní.** Pri uzavretom mesiaci miezd stiahnete
  mesačný výkaz preddavkov (dávka 514) pre Dôveru, VšZP aj Union —
  nový alebo opravný — a nahráte ho v elektronickej pobočke poisťovne.
- **Dovolenky.** Nová obrazovka Mzdy → Dovolenky: nárok za rok (4 alebo
  5 týždňov podľa veku a starostlivosti o dieťa, pomerná časť pri časti
  roka), prenos nevyčerpanej dovolenky z minulého roka, čerpanie z hodín
  dovolenky vo mzdách a zostatok; s hľadaním a exportom.
- **Dovolenka a PN vo mzdách.** Pri zamestnancovi stačí zadať hodiny
  dovolenky a dni PN: náhradu mzdy vypočíta Fiškus z priemerného zárobku
  predchádzajúceho štvrťroka a náhradu príjmu za 1. – 14. deň PN
  (25 % / 55 %) z denného vymeriavacieho základu z miezd predchádzajúceho
  roka. Mesačná mzda sa za dovolenku a PN pomerne zníži. Priemer aj DVZ
  sa dajú zadať ručne.
- **Potvrdenie o zdaniteľných príjmoch.** Na obrazovke Ročné zúčtovanie
  sa dá vytlačiť potvrdenie podľa § 39 ods. 5 zákona o dani z príjmov
  (vzor POT395v26) pre jedného alebo všetkých zamestnancov: príjmy,
  poistné, preddavky, nezdaniteľná časť, mesiace a deti s daňovým bonusom.
- **Mzdy za rok 2027.** Zákonné hodnoty na rok 2027: minimálna mzda 972 €
  (hodinová 5,586 €), maximálny vymeriavací základ 17 820 €, nezdaniteľná
  časť 6 199,62 € ročne (516,64 € mesačne), pásma dane 19/25/30/35 % od
  45 700,06 €, 62 704,73 € a 77 938,08 €, hranica daňového bonusu 29 160 €.
  Ročné zúčtovanie za rok 2026 sa tak dá vysporiadať v mzdách za január až
  apríl 2027.
- **Ročné zúčtovanie vo mzde.** Preplatok alebo nedoplatok dane a rozdiel
  daňového bonusu sa vyrovná v zvolenej mzde za január až apríl
  nasledujúceho roka — v čistej mzde, odvode dane, zaúčtovaní
  aj na výplatnej páske.
- **Ročné zúčtovanie preddavkov na daň.** Nová obrazovka Mzdy → Ročné
  zúčtovanie: výpočet zo súčtu uzavretých mesiacov roka so žiadosťou
  zamestnanca, manželom/manželkou, III. pilierom a príjmami od iných
  zamestnávateľov; výsledok (preplatok alebo nedoplatok) a doklad na tlač.
- **Mesačný výkaz poistného pre Sociálnu poisťovňu (XML).** Z uzavretého
  mesiaca výkaz vo formáte MVPP v2026 so súhrnom a prílohou za každého
  zamestnanca. Do platobných údajov miezd pribudla osoba, ktorá výkazy
  zostavuje.
- **Oprava: úrazové a garančné poistenie pri odvodovej výnimke.** Pri
  dohode študenta alebo dôchodcu s uplatnenou odpočítateľnou položkou
  200 € sa úrazové a garančné poistenie počítalo zo sumy po odpočítaní;
  zamestnávateľ ich platí z celej odmeny.
- **Prijatá faktúra k príjemke z objednávky.** Príjemku z objednávky
  dodávateľovi možno doplniť o prijatú faktúru; nákup sa potom zaúčtuje
  na obstaranie zásob a uzávierka ju neráta medzi príjemky bez faktúry.
  Oprava: úprava príjemky z objednávky menila väzbu na nesprávnu faktúru
  alebo sa nedala uložiť.
- **Termíny miezd v kalendári.** Výplata, poistné (splatné v deň výplaty)
  a preddavky dane (do 5 dní od výplaty) za každý mesiac, so sumou
  z uzavretých miezd a označením splnenia podľa bankových platieb. Deň
  výplaty sa zadá v platobných údajoch miezd. Opravený nesprávny text
  o splatnosti poistného v okne príkazu na úhradu.
- **Mzdy v peňažnom denníku.** Úhrady výplat, odvodov a preddavkov dane
  z bankového výpisu (a výplaty v hotovosti) Fiškus spozná podľa
  uzavretých miezd a rozpíše na mzdy (e3) a poistné zamestnávateľa (e4).
- **Príkaz na úhradu miezd.** Z uzavretého mesiaca hromadný príkaz SEPA
  s výplatami zamestnancov, poistným Sociálnej poisťovni a zdravotným
  poisťovniam a preddavkami dane daňovému úradu so správnymi symbolmi.
  Platobné údaje poisťovní a osobný účet daňovníka sa zadajú raz.

- **Prísnejšie kontroly uzávierky podvojného účtovníctva.** Rok sa
  neuzavrie bez zaúčtovaných účtovných odpisov, kurzových rozdielov k 31. 12.
  (a kurzu pre každú menu) a s chybou ocenenia skladu (výdaj nad stav).
  Nová kontrola nadväznosti počiatočných stavov na predchádzajúci rok.
- **Opakovaná uzávierka prepočíta prenesené počiatočné stavy.** Po otvorení
  a oprave roka sa počiatočné stavy ďalšieho roka, ktoré preniesla
  uzávierka, prenesú znova; ručne zadané stavy ostanú.
- **Zaúčtovanie miezd do hlavnej knihy.** V podvojnom účtovníctve sa
  uzavretý mesiac miezd zaúčtuje jedným interným dokladom k poslednému dňu
  mesiaca (521, 527 a 524 proti 331, 336, 342 a 379). Na účte 331 zostane
  suma na výplatu. Po otvorení a zmene miezd Fiškus upozorní, že doklad
  treba zaúčtovať znova.
## 0.10.11

- **Filtre zoznamov so zaškrtávaním viacerých volieb.** Pohyby domácnosti
  (účty, druhy, kategórie, mesiace), banka, pokladňa, vydané a prijaté
  faktúry, ponuky, objednávky, dodacie listy, zákazky, pravidelná
  fakturácia, e-maily, sklad, kniha jázd a účtovný denník — nič
  nezaškrtnuté znamená všetko.
- **Upozornenie na zostatok obstarávacích účtov zásob (111, 131)** pri
  súvahe aj v kontrolách uzávierky roka — s počtom príjemok bez pripojenej
  prijatej faktúry. Ukážkové dáta majú k príjemkám tovaru prijaté faktúry,
  takže zásoby v súvahe už nevychádzajú záporné.
- **Poznámky k účtovnej závierke malej účtovnej jednotky (Úč POD 3-01).**
  Nová karta *Poznámky* v hlavnej knihe: text po článkoch, návrh zásad
  oceňovania podľa nastavení programu, prehľad súvahy a výkazu ziskov
  a strát s minulým rokom a tlač do PDF; prázdne časti sa vynechajú.
- **Účtová osnova podľa platnej rámcovej osnovy.** Účet 553 je *Tvorba
  a zúčtovanie opravných položiek k dlhodobému majetku* (doteraz ostatné
  rezervy), 557 *Zúčtovanie oprávky k opravnej položke k nadobudnutému
  majetku*; pribudli 133, 366, 555, 606, 655, 657 a 711. Zrušené účty
  151 – 153, 552, 554 a 558 nová firma nedostane — existujúcim firmám
  ostanú a závierka ich naďalej priradí. Nové účty sa existujúcim firmám
  doplnia samy, názvy ich vlastných účtov sa nemenia.

## 0.10.10

- **Oprava: zmazanie firmy.** Nová firma mohla po zmazaní poslednej
  založenej firmy dostať jej číslo (ID) a s ním zdediť jej audit
  a nastavenia, ktoré zostali (hlavná kniha, uzávierky, podané priznania
  DPH, mzdové mesiace). Číslo zmazanej firmy sa už nepoužije znova
  a zmažú sa všetky jej nastavenia po rokoch; nastavenia inej firmy,
  ktorých rok sa zhoduje s číslom firmy, ostanú.
- **Účtovná závierka malej účtovnej jednotky (Úč POD).** Nad súvahou sa
  pre každý rok zvolí vzor: mikro (Úč MÚJ) alebo malá účtovná jednotka —
  súvaha r. 01 – 145 a výkaz ziskov a strát r. 01 – 61 podľa šablóny
  registra účtovných závierok, s tlačou a exportom.
- **Uzávierkové zápisy v podvojnom účtovníctve:** uzavretie nákladov
  a výnosov na 710, prevod výsledku a uzavretie súvahových účtov na 702
  k 31. 12. a otvorenie cez 701 k 1. 1. — v paneli Uzávierka roka, s tlačou
  a exportom.
- **Oprava: hlavná kniha roka bez dokladov.** Obrazovka Účtovný denník
  a hlavná kniha spadla v roku, ktorý ešte nemá žiadny doklad (napr.
  začiatkom januára).
- **Server: obmedzenie pokusov o prihlásenie** priebežne maže staré
  záznamy, takže pokusy s množstvom rôznych e-mailov nezväčšujú pamäť.
- **Kontrola: obdobia sadzieb DPH bez medzery.** V Legislatíve sa nedá
  uložiť číselník, v ktorom by dátum medzi dvoma obdobiami nemal platné
  sadzby (doteraz by dostal sadzby posledného obdobia).
- **Oprava: predkontácia nákupu zásob.** Prijatá faktúra s príjemkou
  tovaru sa navrhne na 131 (FP-TOVAR), s príjemkou materiálu na 111 (nová
  FP-MATERIAL-SKLAD); doteraz vždy 501, hoci príjemka účtovala 132/131.
- **Čiastočné úhrady prijatých faktúr.** Spárovaná platba nižšia ako
  faktúra sa eviduje ako úhrada (doteraz označila celú faktúru ako
  uhradenú). Kniha záväzkov k dňu, platobný príkaz a kalendár počítajú so
  zostatkom; pri faktúre v cudzej mene sa každá platba odpíše z účtu 321
  pomernou časťou s vlastným kurzovým rozdielom. Pokladničným dokladom sa
  dá uhradiť časť faktúry a dobropis dodávateľa príjmom.
- **Oprava: odpočet daňovej straty v priznaní FO.** Mikrodaňovník je
  podnikateľ s príjmami do 60 000 € (nie do 100 000 € ako pri sadzbe
  15 %); pri príjmoch nad 60 000 € sa strata odpočíta najviac do
  polovice základu. Pribudla voľba *Nie som mikrodaňovník* pre ostatné
  vylučujúce podmienky.
- **Uzávierka roka aj v podvojnom účtovníctve.** V Súvahe a Výsledovke
  pri minulom roku: kontroly, uzamknutie dokladov aj zápisov hlavnej
  knihy, súhrn výnosov, nákladov a výsledku hospodárenia a prenos
  konečných stavov do počiatočných stavov ďalšieho roka.
- **DPH pri aute kúpenom s 50 % odpočtom:** pri predaji do 5 rokov alebo
  prechode na výlučne podnikanie (nové pole Plný odpočet od roku) Fiškus
  v priznaní za posledné obdobie roka dodatočne odpočíta časť DPH z kúpy
  podľa § 85n ods. 10 a prílohy č. 1 zákona o DPH. Plný odpočet od roku
  platí aj pre nákupy — staršie nákupy ostanú s 50 %.
- **Dodatočný kontrolný výkaz.** Pri zázname podania si Fiškus uloží aj
  podaný kontrolný výkaz. Pri dodatočnom priznaní potom vytvorí dodatočný
  KV iba s opravovanými riadkami: pôvodný riadok ako storno (kód opravy 1),
  správny alebo chýbajúci ako nový (kód 2). Doteraz ho bolo treba
  vyplniť ručne v eDane. Pri starších obdobiach sa podaný výkaz dá
  načítať zo súboru XML (riadny, opravný aj dodatočné v poradí podania).
- **Kontrolný výkaz, časť D.1** (tržby z e-kasy): XML obsahuje povinnú
  celkovú sumu obratov (`SumaObratov`, vrátane dane a oslobodených tržieb).
  Doteraz chýbala a portál by takýto výkaz s D.1 odmietol. V náhľade KV je
  nový stĺpec Obrat spolu.
- **Kontrolný výkaz, časť B.3** (pokladničné bloky s odpočtom): XML ju
  teraz obsahuje — súhrnne v B.3.1, od 3 000 € odpočtu po dodávateľoch
  v B.3.2. Netreba ju už dopĺňať ručne v eDane.
- **Majetok: technické zhodnotenie a prerušenie odpisovania.** Na karte
  majetku zapíšete technické zhodnotenie (prístavba, modernizácia) —
  odpisový plán sa prepočíta podľa § 29 a pokynov finančnej správy pre
  rovnomerné aj zrýchlené odpisovanie. Daňové odpisovanie hmotného
  majetku sa dá prerušiť na vybrané roky (§ 22 ods. 9); plán sa predĺži.
- **Majetok: prenájom.** Pri prenajatom majetku zadáte za rok príjem
  z prenájmu, prenajatú časť a mesiace; odpis nad príjem sa odloží na
  obdobie po skončení doby odpisovania.

## 0.10.9

- **Majetok a čistý majetok** (domácnosť): byt, auto či fondy s hodnotou
  zadanou k dátumu; Fiškus spočíta čistý majetok (účty + majetok +
  požičané − dlhy zo záväzkov) a ukáže jeho vývoj za rok.
- **Pravidlá kategórií** (domácnosť): „text obsahuje LIDL → Potraviny“.
  Platia pri zápise pohybu, importe výpisu, Fio aj bločkoch a majú
  prednosť pred odhadom podľa histórie; staršie pohyby sa dajú podľa
  nich preradiť naraz.
- **Hromadná úprava pohybov** (domácnosť): zaškrtnuté pohyby dostanú
  naraz inú kategóriu alebo účet, prípadne sa zmažú. Pohyby, ktoré sa
  zmeniť nedajú (prevod, rozdelený bloček, kategória iného druhu), Fiškus
  vypíše aj s dôvodom.
- **Odsúhlasenie účtu s výpisom** (domácnosť): pri účte zadáte zostatok
  z výpisu k dátumu, Fiškus ho porovná so svojím a rozdiel, ktorý
  nedohľadáte, zapíše ako pohyb „Vyrovnanie podľa výpisu“. V zozname
  účtov je dátum posledného odsúhlasenia; keď sa potom zmenia staršie
  pohyby, zafarbí sa na červeno.

## 0.10.8

- **Telefón mimo domu — výsledky a kto je zapnutý**: telefón ukáže, čo
  počítač spracoval („Spracované v počítači: Lidl −18,40 €“) alebo
  neprijal a prečo, hneď keď príde nová kópia — nie až po jej načítaní.
  Telefón vidí, či je počítač zapnutý, a počítač vidí, či je telefón práve
  otvorený. Keď je telefón otvorený, počítač kontroluje schránku každých
  15 sekúnd, takže bloček je spracovaný do pol minúty.

## 0.10.7

- **Bločky v telefóne mimo domu**: v pruhu telefónu je tlačidlo Bloček.
  Odfotený bloček (QR kód eKasa, v domácnosti aj iba fotka) sa pošle do
  počítača a ten ho spracuje ako bloček z mobilu v sieti — prijatá faktúra
  vo firme, pohyb rozdelený na položky v domácnosti, s fotkou.
- **Platba v internetbankingu** (záväzok domácnosti): údaje na kopírovanie
  sú v poradí ako v príkaze na úhradu — príjemca, adresa, IBAN, suma,
  symboly, správa. Správa pre príjemcu je rovnaká ako v QR kóde PAY by
  square: keď nie je vyplnená, použije sa názov záväzku. V úzkom paneli je
  názov nad hodnotou, aby sa hodnoty nelámali.

## 0.10.6

- **Telefón mimo domu na iPhone z plochy**: Fiškus pridaný na plochu má
  na iPhone vlastné údaje a kópiu z prehliadača nevidel. V prázdnom Fiškuse
  je teraz **Pripojiť k počítaču** — QR kód z obrazovky počítača sa odfotí
  priamo v aplikácii (alebo sa vloží odkaz).

## 0.10.5

- **Fiškus v prehliadači na iPhone** (Safari aj Firefox): stránka sa
  neotvorila s chybou „Response served by service worker has redirections“.
  Service worker si stránku sťahoval cez adresu, ktorú web presmeruje,
  a WebKit takú odpoveď odmietne. Teraz ju sťahuje priamo.
- **Telefón mimo domu**: telefón má kópiu údajov z počítača aj mimo domu
  a dá sa v ňom zapisovať — pohyb a úhrada v domácnosti, kontakt,
  pokladničný doklad, koncept faktúry, prijatá faktúra, ponuka, jazda,
  udalosť. Keď je počítač zapnutý, záznamy si vyzdvihne a pošle telefónu
  čerstvú kópiu. Údaje idú cez schránku zašifrované kľúčom z QR kódu;
  schránka ich nevie prečítať. Pripája sa v Nastaveniach → Telefón mimo domu.
- Fiškus v prehliadači skúšobne zapíše do úložiska súborov a keď zápis
  zlyhá, použije IndexedDB. Pri chybe spustenia ukáže, v ktorom kroku
  zlyhal, s podrobnosťami na skopírovanie.
- Fiškus v prehliadači: obnova zo zálohy už nespadne pri úložisku, ktoré
  zapisuje hneď (chyba „Go program has already exited“).

## 0.10.4

- **Tlačové zostavy** z každého zoznamu (firma aj domácnosť): výber
  a poradie stĺpcov, zoskupenie s medzisúčtami, strana na výšku alebo na
  šírku, výstup do tlače/PDF alebo Excelu. Nastavenie si pamätá každá
  stránka zvlášť; v päte je logo Fiškusa a číslo strany.
- **Domácnosť — záväzky a platby**: meno príjemcu, špecifický symbol
  a správa pre príjemcu; platobné údaje sa dajú jedným klikom kopírovať
  do internet bankingu alebo zaplatiť QR kódom PAY by square. Zoznam
  záväzkov má nastaviteľné stĺpce (aj kategória).
- **Kontakt s viacerými účtami**: pri kontakte v Adresári môže byť viac
  IBAN s účelom (napr. škola — strava, krúžky, školné).
- **Párovanie pohybov z banky so záväzkami** podľa IBAN a sumy splátky;
  súrodencov s rovnakou sumou rozlíši meno alebo správa pre príjemcu.
  Číslo účtu v tvare číslo/kód banky sa prevedie na IBAN a pohyby bez
  kategórie idú do „Iné …“, nie do poslednej kategórie.
- Stránky so zoznamami a prehľadmi využijú celú šírku veľkého monitora.
- **Mobil v sieti**: prehľadný prepínač povolenia so stavom.
- **Fiškus v prehliadači na iPhone**: Safari a ostatné prehliadače na
  iPhone niekedy nedovolia úložisko súborov (chyba „WebKit encountered an
  internal error“). Fiškus si vtedy databázu ukladá do IndexedDB; ak nejde
  ani to (napr. súkromné okno), beží iba v pamäti a upozorní, že sa údaje
  po zatvorení stratia.
- **Kurzy mien vo Fiškuse v prehliadači**: kurzy ECB (všetky meny, aj
  americký dolár) a základná sadzba ECB sa sťahujú samy po spustení a potom
  každých 6 hodín, ako v nainštalovanom programe. Fungujú teda prepočty
  v kalkulačke aj faktúry v cudzej mene.

## 0.10.3

- **Automatická aktualizácia** hľadá vydanie s najvyššou verziou, nie
  posledné zverejnené. Omylom vydaná nižšia značka (v0.1.2 po 0.10.1) ju
  už nezastaví.
- Klik na logo Fiškusa otvorí prehľad práve vybranej firmy alebo domácnosti.
- **Formuláre**: polia majú šírku podľa obsahu (PSČ, dátum, suma úzke,
  názov a adresa širšie) a na širokej obrazovke sa už neťahajú cez celú
  stránku. Mena a spôsob úhrady na faktúre sú v jednom riadku.
- **Domácnosť — Adresár**: kontakty domácnosti (škola, energie, banka…)
  s prepojením na platby a záväzky; pri pohybe aj záväzku sa partner
  vyberá z Adresára.
- **IBAN** v záväzku aj v účte: širšie pole, kontrola správnosti a názov
  banky sa doplní sám.
- Druh záväzku sa vyberá z ponuky (prvá je Pravidelná platba). Oprava:
  upravený záväzok alebo účet sa neuložil („unknown field schedule“).

## 0.10.2

- **Prehľad**: úvodná stránka firmy aj domácnosti so zostatkami, grafom
  príjmov a výdavkov, pohľadávkami, záväzkami a termínmi z kalendára.

## 0.10.1

- **Automatická aktualizácia**: verzia 0.10.0 bola vydaná so značkou
  „V0.10.0“ (veľké V), ktorú staršie verzie nevedeli prečítať, preto sa
  samy neaktualizovali. Z verzie 0.9.0 sa na 0.10.1 aktualizujú samy;
  kto si nainštaloval 0.10.0, stiahne 0.10.1 ešte raz ručne z webu.
- Domácnosť: napojenie na Fio banku aj v Účtoch.

## 0.10.0

- **Súvisiace doklady**: faktúra, ponuka, dodací list, objednávka, zákazka
  a prijatá faktúra sa dajú navzájom prepojiť a pri každom doklade je
  zoznam súvisiacich dokladov s preklikom.
- **Zákazky**: jednoduché CRM so stavmi, zákazníkom, termínom a
  ekonomikou z prepojených dokladov (tržby, náklady, tovar zo skladu,
  marža). Výkaz práce a materiál zo skladu, faktúra z výkazu jedným
  tlačidlom, nástenka podľa stavu a ziskovosť podľa zákazníka.
- **Objednávky dodávateľom**: tlač, odoslanie, príjem na sklad s nákupnou
  cenou a návrh na objednanie podľa minimálnych zásob.
- **Dodacie listy**: výdaj zo skladu pri vystavení, dodací list z ponuky
  a jedna zberná faktúra z viacerých dodacích listov.
- **Čiastková fakturácia ponuky**: záloha alebo časť v percentách či
  sume, posledná faktúra vyfakturuje zvyšok.
- **Záznamy a úlohy** pri kontakte, zákazke a ponuke (poznámka,
  telefonát, e-mail, stretnutie, úloha s termínom); úlohy sú aj
  v kalendári.
- **Druhy zákaziek**: autoservis (vozidlo s EČV, VIN, km, závadou
  a poškodeniami pri príjme), montáž (miesto, montážnici, rozsah prác)
  a servis zariadení (výrobné číslo, záruka, príslušenstvo). Na tlač
  zákazkový list, montážny protokol alebo servisný list s podpismi.
- **Vozidlá zákazníkov**: známe EČV doplní údaje vozidla aj zákazníka,
  história opráv vozidla, STK/EK a ďalší servis v kalendári, prehľad
  vozidiel s blížiacimi sa termínmi.
- **Prijaté objednávky** od zákazníkov s rezerváciou tovaru na sklade
  (voľné množstvo, návrh na objednanie) a dodaním po častiach dodacím
  listom alebo faktúrou.
- **E-mailom** aj dodací list a objednávka dodávateľovi s PDF.
- **Nákupné ceny** na karte produktu: posledná, najnižšia a priemerná
  cena podľa dodávateľa a všetky nákupy.
- Adresár je v menu pod Kalendárom, okno kontaktu sa dá rozšíriť.

## 0.9.0

- **Automatická aktualizácia**: nainštalovaný Fiškus si po spustení sám
  stiahne novú verziu, zavrie sa, nainštaluje ju a znova sa otvorí.
  Funguje od tejto verzie ďalej; na ňu treba ešte raz aktualizovať ručne.
- **Formátovaný text** nad položkami a pod nimi (tučné, kurzíva,
  podčiarknuté, odrážky, číslovanie); text vložený z Wordu či webu sa
  vyčistí. Rovnako vyzerá v PDF aj v tlači.
- **Cenové ponuky**: prenos z tabuľky Excel/CSV s pôvodnými číslami a
  stavmi, zmena čísla vystavenej ponuky a úprava vystavenej ponuky, kým
  nie je vyfakturovaná.
- **Domácnosť**: napojenie na Fio banku a spojenie bločkov s platbami
  kartou do jedného výdavku.
- Fio: zrozumiteľné hlásenie, keď banka token neprijme.
- Web sa po vydaní novej verzie aktualizuje sám.

## 0.7.0

- **Fio banka priamo**: pohyby z účtu vo Fio sa stiahnu tlačidlom cez API
  (token iba na čítanie) a spárujú s faktúrami ako z výpisu.
- **Clo pri dovoze**: rozhodnutie colného úradu ako prijatá faktúra s DPH
  a clom, priradená faktúra za tovar, odpočet DPH pri dovoze a zaúčtovanie.
- **Kurzové rozdiely k 31. 12.** aj pre zostatky pokladníc a bankových účtov
  v cudzej mene (analytické účty, zostatok podľa výpisu).
- **Uzávierky e-kasy** v Pokladni: obrat podľa sadzieb a platby kartou sa
  zapíšu ako PPD na tržbu (DPH, KV D.1) a VPD na peniaze na ceste; pripísanie
  platieb z terminálu v banke sa zaúčtuje 221 / 261.
- **Tlačivá**: pokladničné doklady, dodací list, objednávka, potvrdenie
  o prevzatí, splnomocnenie a vlastné tlačivá. Bez firmy sa vyplnia a
  vytlačia, vo firme sa ukladajú, robia sa z nich vzory a pokladničný doklad
  sa zapíše do pokladne ako účtovný doklad.
- **Kalkulačky** aj bez založenej firmy: DPH, úrok z omeškania, úver
  s RPMN a splátkovým kalendárom, sporenie, čistá mzda a kurzy ECB.
- **Kniha jázd zo záznamu GPS**: trasa z mobilu alebo GPS jednotky (GPX,
  CSV) sa rozdelí na jazdy podľa zastávok, s pomenovanými miestami,
  nadväzujúcim tachometrom a kontrolou už zapísaných jázd.
- **Kurzové rozdiely pri čiastočných úhradách** faktúr v cudzej mene.
- **E-faktúra**: vyúčtovanie zálohy.
- **Domácnosť**: plán platieb po mesiacoch, pokuty a pripomienky; detail
  bločku s položkami a údajmi z eKasy.
- **Vyskúšať na ukážkovej firme**, aj vo verzii v prehliadači.
- **Fiškus bez licencií**: žiadny predaj ani limit počtu firiem.
- Návod a web so snímkami obrazovky na fiskus.online a docs.fiskus.online.

## 0.6.0

- **Domácnosť**: účet Hotovosť hneď po založení, bločky v telefóne aj bez
  účtu.

## 0.5.0

- **Mobil**: výber firmy alebo domácnosti pri bločkoch, diagnostika
  pripojenia v sieti a brána firewall.
- **Bločky**: spoľahlivejšie čítanie QR kódu.

## 0.4.0

- **Účtovné odpisy** v podvojnom účtovníctve: účet majetku, doba
  odpisovania v mesiacoch, účtovný odpisový plán s rozdielom k daňovým
  odpisom a zaúčtovanie za rok jedným interným dokladom.

- **Mzdy**: zamestnanci a dohodári, výpočet mzdy, odvodov po fondoch,
  zdravotného poistenia, preddavku na daň a daňového bonusu za roky 2025
  a 2026, výplatná listina so súčtami na úhradu a výplatné pásky.
- **Fiškus v prehliadači**: bez inštalácie, údaje iba v úložisku prehliadača
  na vašom počítači. Funkcie nainštalovaného programu ponúknu stiahnutie;
  záloha a obnova súborom `.fbk` v oboch smeroch.
- **Uzávierka roka** v jednoduchom účtovníctve: kontroly, uzamknutie roka,
  prenos stavov účtov do ďalšieho roka, otvorenie s dôvodom, tlač závierky.
- **Daň z príjmov typ B — rodina a straty**: deti a daňový bonus, manžel/ka,
  straty z minulých rokov, bonus od zamestnávateľa a počet príloh priamo
  vo Fiškuse aj v XML pre eDane.
- **Domácnosť**: domáce účtovníctvo v samostatnej domácnosti — účty
  so zostatkami, výdavky a príjmy podľa kategórií, prevody, mesačný
  rozpočet, import výpisu a prenos výberov zo živnosti.
- **Záväzky domácnosti**: pôžičky, dlhy, exekúcie, pravidelné platby
  a požičané peniaze so splátkovým kalendárom, splátky v kalendári
  a pripomenutie e-mailom.
- **Bločky v domácnosti**: z QR kódu eKasa alebo z fotky (Claude API),
  každá položka v svojej kategórii, fotka pri pohybe.
- Opravy: spárovanie mobilu ponúkne správnu adresu počítača v miestnej
  sieti; zmazanie firmy už neskončí internou chybou servera.

## 0.2 a 0.3

- **Karta produktu**: EAN, kategória, značka, dodávateľ, nákupná cena,
  hmotnosť, technické parametre, popis a až 10 obrázkov; stav po skladoch
  a všetky pohyby na jednom mieste.
- **E-shopy**: WooCommerce, Shopify, Shoptet, PrestaShop, Magento a Drupal
  Commerce — objednávky do faktúr a riadenie obchodu z Fiškusu.
- **Úvodné nastavenie** novej firmy, prenos dokladov z iného programu iba raz,
  zmazanie firmy so zálohou.
- **Mobil**: bločky eKasa odfotením QR kódu, spárovanie telefónu s desktopom
  v miestnej sieti.
- Nastavenia e-mailu oddelené do vlastnej sekcie.

## 0.1

Prvé verejné vydanie: fakturácia, DPH a kontrolný výkaz, banka a pokladňa,
peňažný denník, podvojné účtovníctvo, sklad, majetok, kniha jázd, prenos
dát z POHODY, Money S3, KROS a MRP, zálohy a inštalačky pre Windows, macOS
a Linux.
