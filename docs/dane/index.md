---
title: Dane
sidebar_position: 7
description: Priznanie k DPH, kontrolný výkaz a súhrnný výkaz ako XML pre eDane; kalendár termínov.
tags: [dph, dane]
---

# Dane

Priznanie aj výkazy sa **počítajú z dokladov** za zvolené obdobie (mesiac
alebo štvrťrok). Každý riadok sa dá rozkliknúť až na doklady, z ktorých
vznikol — na hodine to je najlepší spôsob, ako ukázať, odkiaľ sa čísla
v tlačive berú.

![Priznanie k DPH po riadkoch — každý riadok sa dá rozkliknúť na doklady](../obrazky/dph.webp)
*Priznanie k DPH po riadkoch — každý riadok sa dá rozkliknúť na doklady*


| Tlačivo | Verzia | Výstup |
|---|---|---|
| Priznanie k DPH | DPHv25 | XML pre eDane, náhľad po riadkoch |
| Kontrolný výkaz | KVDPHv25 | XML, časti A.1, A.2, B.1–B.3, C.1, C.2, D.1, D.2; riadny, opravný aj dodatočný |
| Súhrnný výkaz | SVDPHv20 | XML, kódy 0, 1, 2 a II. časť (call-off stock) |

Opravné a dodatočné priznanie: dátum zistenia, rozdiel oproti poslednej
známej povinnosti (r. 36), záznam o podaní.

### Dodatočný kontrolný výkaz

Po podaní v eDane kliknite na **Zaznamenať podanie**. Fiškus si zapamätá
výsledok priznania aj celý kontrolný výkaz, ako bol podaný.

Keď neskôr opravíte doklady za podané obdobie (chýbajúca faktúra, zlá
suma, faktúra, ktorá tam nepatrí), zvoľte druh **Dodatočné**. Kontrolný
výkaz potom ukáže iba opravované riadky:

- **storno** (kód opravy 1) — pôvodný riadok, ktorý sa ruší,
- **nový** (kód opravy 2) — správny alebo chýbajúci riadok.

Zmenená faktúra je teda dvakrát: pôvodná ako storno a správna ako nová.
Súhrnné riadky B.3.1, D.1 a D.2 sa opravujú rovnako. XML pre eDane má druh
„dodatočný“. Po podaní dodatočného výkazu znova kliknite na **Zaznamenať
podanie** — ďalší dodatočný výkaz sa porovná už s ním.

Ak ste podanie vo Fiškuse nezaznamenali (alebo ste ho zaznamenali vo
verzii pred 0.10.10), kliknite pri druhu Dodatočné na **Načítať podaný KV
(XML)** a vyberte súbor podaného výkazu — ten, ktorý ste podávali, alebo
stiahnutý z eDane. Najprv riadny (alebo opravný), potom prípadné dodatočné
v poradí, v akom ste ich podali. Fiškus skontroluje IČ DPH a obdobie
a porovná s novším z oboch: so záznamom podania alebo s načítaným súborom.

![Kontrolný výkaz — časti A.1, A.2, B.1 až B.3](../obrazky/kontrolny-vykaz.webp)
*Kontrolný výkaz — časti A.1, A.2, B.1 až B.3*

![Súhrnný výkaz — dodania do iných štátov EÚ](../obrazky/suhrnny-vykaz.webp)
*Súhrnný výkaz — dodania do iných štátov EÚ*

### Call-off stock

Režim call-off stock je tovar, ktorý prepravíte do skladu v inom členskom
štáte pre vopred známeho odberateľa a ten si ho do 12 mesiacov prevezme
(§ 8a zákona o DPH). Pri odoslaní nič nefakturujete; dodanie do EÚ nastane,
až keď si odberateľ tovar zo skladu vezme. Záznamy, ktoré zákon vyžaduje
(§ 70), vediete na obrazovke **Dane → Call-off stock**.

Pri zásielke zapíšete odberateľa a jeho IČ DPH, deň odoslania a skončenia
prepravy, tovar, množstvo, hodnotu a sklad. Neskôr doplníte, čo sa stalo:

| Udalosť | Čo zapíšete | Súhrnný výkaz, II. časť |
| --- | --- | --- |
| Odoslanie tovaru | nová zásielka | štát a IČ DPH odberateľa, v období odoslania |
| Odberateľa nahradil iný | dátum, názov a IČ DPH nového (ten istý štát) | IČ DPH nového aj pôvodného odberateľa |
| Tovar sa vrátil | dátum vrátenia | IČ DPH odberateľa a „x“ v stĺpci Vrátenie tovaru |
| Odberateľ tovar prevzal | dátum prevzatia | nič — vystavíte faktúru do EÚ, tá ide do I. časti a r. 13 priznania |

Riadky II. časti sa do súhrnného výkazu a jeho XML dostanú samy, hodnota
sa v nich neuvádza. Zoznam ukazuje pri každej zásielke lehotu a stav.
60 dní pred koncom lehoty záznam upozorní; po lehote ide o premiestnenie
vlastného tovaru (§ 8 ods. 4) a treba sa registrovať pre DPH v štáte
skladu.

Ak ste odberateľ a tovar dodávateľa z EÚ je v sklade na Slovensku
(§ 11a), zvoľte pri zásielke **Som odberateľ**. Záznam slúži ako evidencia
a stráži lehotu; do súhrnného výkazu nejde. Nadobudnutie z EÚ zapíšete
prijatou faktúrou v deň, keď tovar prevezmete.

:::note[Obmedzenia]
Jedna zásielka má jedného nahradeného odberateľa a jeden dátum prevzatia —
čiastočné odbery si poznačte v poznámke a zásielku uzavrite pri poslednom.
Opravu už podaného riadku (stĺpec Oprava) Fiškus nevypĺňa.
:::


Priznanie k dani z príjmov fyzickej osoby (typ B) je opísané v časti
[Jednoduché účtovníctvo](../uctovnictvo/jednoduche.md); mzdové výkazy
a ročné zúčtovanie v časti [Mzdy](../mzdy/index.md).

:::warning[Podanie je na vás]
Fiškus pripraví XML, ktoré nahráte na portál finančnej správy. Priamo
nepodáva — podanie vyžaduje vaše prihlásenie na portáli.
:::

## Kalendár termínov

Lehoty pre DPH, kontrolný a súhrnný výkaz, daň z príjmov a daň z motorových
vozidiel — posunuté na pracovný deň. K tomu splatnosti faktúr, pravidelné
faktúry, vlastné opakované termíny (odvody, STK, poistky) a úlohy zo
[zákaziek, ponúk a adresára](../predaj/zakazky.md#zaznamy-a-ulohy), pri autoservise aj STK/EK
a servis [vozidiel zákazníkov](../predaj/zakazky.md#vozidla). Kalendár sa dá
odoberať do mobilu (iCalendar) alebo prepojiť s Google Kalendárom a
Outlookom.

![Kalendár: daňové lehoty, splatnosti a vlastné termíny](../obrazky/kalendar.webp)
*Kalendár: daňové lehoty, splatnosti a vlastné termíny*


V **Nastaveniach → E-mail** zadáte adresu pre **upozornenia na lehoty** a
koľko dní vopred (1 až 14). Fiškus potom pošle e-mail o každom blížiacom sa
daňovom termíne, vlastnom termíne a splatnej prijatej faktúre — raz za termín,
nie skôr ako o 7:00.
