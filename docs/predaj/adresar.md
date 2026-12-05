---
title: Adresár
slug: adresar
sidebar_position: 6
description: Odberatelia a dodávatelia — údaje z registra, overenie IČ DPH, kontaktné osoby, ďalšie adresy a účty, vlastná splatnosť, import a export.
tags: [predaj, adresár]
---

# Adresár

V **Adresári** sú odberatelia aj dodávatelia firmy. Kontakt z adresára
vyberáte na faktúre, ponuke, zákazke, objednávke aj prijatej faktúre;
nový kontakt sa dá založiť aj priamo z dokladu.

## Nový kontakt

Stačí zadať **IČO** — tlačidlo **Doplniť z registra** načíta názov a adresu
z registra právnických osôb. Pri novom kontakte bez názvu to Fiškus urobí
sám, len čo je IČO platné.

**IČ DPH** overíte tlačidlom **Overiť vo VIES** (register platiteľov DPH
v EÚ). Pri zahraničnom partnerovi VIES doplní aj názov a adresu.

| Údaj | Na čo slúži |
|---|---|
| Názov, ulica, PSČ, obec, krajina | fakturačná adresa na dokladoch |
| IČO, DIČ, IČ DPH | identifikácia na faktúre; IČ DPH rozhoduje o kontrolnom a súhrnnom výkaze |
| E-mail, telefón | e-mail sa predvyplní pri posielaní dokladu |
| IBAN | účet partnera pre úhrady prijatých faktúr |
| Vlastná splatnosť | počet dní splatnosti faktúr pre tohto odberateľa; prázdne = predvolená splatnosť firmy |
| Poznámka | interná, na dokladoch sa netlačí |

## Osoby, adresy a účty

- **Kontaktné osoby** — meno, funkcia, e-mail a telefón (konateľ,
  účtovníčka, nákup). Osobu označenú hviezdičkou Fiškus predvyplní na
  faktúru.
- **Ďalšie adresy** — dodacia, korešpondenčná, prevádzka alebo iná. Hlavná
  adresa je fakturačná; dodacia adresa s hviezdičkou ide na faktúru.
- **Ďalšie účty** — ak má partner viac účtov, každý s účelom; pri úhrade
  si vyberiete ten správny.

## Zákazky, doklady a úlohy kontaktu

V detaile kontaktu vidíte jeho **zákazky** a **posledné doklady** (ponuky
a faktúry) a tlačidlami **Nová zákazka** a **Nová faktúra** začnete doklad
rovno s týmto odberateľom. Komunikáciu a termíny si vediete v časti
[Záznamy a úlohy](zakazky.md#zaznamy-a-ulohy).

## Hľadanie, import a export

Hľadá sa podľa názvu, IČO, obce a e-mailu — bez diakritiky, viac slov
naraz. Zoznam po hľadaní uložíte do Excelu alebo CSV vrátane kontaktných
osôb, dodacích adries a ďalších účtov.

**Import** načíta vizitky vCard a tabuľky CSV alebo Excel, aj exporty
z Outlooku a Google Kontaktov. Pred importom vidíte náhľad. Kontakt
s rovnakým IČO (bez IČO s rovnakým názvom) sa nevytvorí znova a existujúce
kontakty sa nemenia. Prenos z iných účtovných programov je v časti
[Prenos dát](../zaciname/prenos-dat.md).

Adresár domácnosti je opísaný v časti
[Domácnosť](../domacnost/index.md#adresar).
