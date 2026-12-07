---
title: Ročné zúčtovanie
sidebar_position: 3
description: Ročné zúčtovanie preddavkov na daň, potvrdenie o zdaniteľných príjmoch zamestnanca a ročné hlásenie o vyúčtovaní dane.
tags: [mzdy, ročné zúčtovanie, daň]
---

# Ročné zúčtovanie

## Ročné zúčtovanie preddavkov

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

## Hlásenie o vyúčtovaní dane

Zamestnávateľ podáva do konca apríla nasledujúceho roka ročné hlásenie
o vyúčtovaní dane a o úhrne príjmov zo závislej činnosti (tlačivo
HLASENIEv23). Na obrazovke **Mzdy → Ročné zúčtovanie** ho otvorí
tlačidlo **Hlásenie pre DÚ**.

| Časť hlásenia | Odkiaľ |
|---|---|
| I. Vyúčtovanie dane, III. Rekapitulácia bonusu | súčet [mesačných prehľadov](uhrady-vykazy.md#mesacny-prehlad-pre-danovy-urad) uzavretých miezd roka |
| IV. Zamestnanci bez ročného zúčtovania | príjmy, poistné, preddavky, mesiace a vyplatený daňový bonus s deťmi — ako v potvrdení o príjmoch |
| V. Zamestnanci s ročným zúčtovaním | riadky ročného zúčtovania: príjmy od všetkých zamestnávateľov, nezdaniteľné časti, bonus, nedoplatok alebo preplatok |

Do V. časti ide zamestnanec, ktorý má pri ročnom zúčtovaní označenú
žiadosť; dátum vykonania sa prenesie do hlavičky (pri viacerých
dátumoch posledný). Ostatní zamestnanci s príjmom v roku sú v IV. časti.

**Odvedené preddavky (r. 9).** Fiškus predpokladá, že ste daňovému úradu
odviedli presne to, čo vyšlo v mesačných prehľadoch. Ak ste odviedli inú
sumu, zadajte ju do poľa *Odvedené preddavky za rok* — hlásenie potom
vykáže preplatok (r. 10) alebo nedoplatok (r. 11). Prázdne pole znamená
sumu podľa prehľadov.

**XML pre eDane** stiahne súbor `hlasenie-RRRR.xml`, ktorý načítate vo
formulári HLASENIEv23 na portáli finančnej správy; formulár hlásenie
skontroluje. **Opravné hlásenie** nahrádza už podané. Pred stiahnutím
musia byť uzavreté mzdy za všetky mesiace so zamestnancami, vyplnené
rodné čísla zamestnancov a osoba, ktorá hlásenie zostavila
(*Platobné údaje* v okne [príkazu na úhradu](uhrady-vykazy.md#prikaz-na-uhradu)).

Fiškus nevedie daňový bonus na zaplatené úroky (§ 33a), príspevok na
rekreáciu, zamestnaneckú prémiu ani plnenia oslobodené podľa § 5 ods. 7
písm. q); tieto polia, žiadosť o vrátenie preplatku a dodatočné
hlásenie doplníte priamo vo formulári na portáli.
