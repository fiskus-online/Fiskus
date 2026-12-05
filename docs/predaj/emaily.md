---
title: E-maily
slug: emaily
sidebar_position: 7
description: Posielanie dokladov e-mailom cez vlastný SMTP, texty správ so zástupnými znakmi, história odoslaných správ a upozornenia.
tags: [predaj, e-mail]
---

# E-maily

Fiškus posiela doklady z vašej vlastnej e-mailovej schránky cez SMTP —
odberateľ dostane správu od vás, s dokladom v PDF v prílohe. E-mailom
pošlete faktúru, cenovú ponuku, upomienku, dodací list a objednávku
dodávateľovi.

## Nastavenie

V **Nastaveniach → E-mail** (alebo **E-maily → Nastavenie e-mailu**)
vyplníte:

| Časť | Údaje |
|---|---|
| Odosielateľ | e-mail a meno odosielateľa (prázdne meno = názov firmy), prípadne iná adresa pre odpovede |
| Server SMTP | server (napr. `smtp.gmail.com`), zabezpečenie, port, používateľ a heslo |

Zabezpečenie je **STARTTLS** (port 587), **SSL/TLS** (port 465) alebo bez
šifrovania (port 25); port sa predvyplní podľa voľby. Údaje nájdete
v nastavení svojej pošty — používateľ je väčšinou celá e-mailová adresa.

Tlačidlo **Uložiť a poslať skúšobnú správu** overí, že sa Fiškus k serveru
prihlási a správa naozaj príde. Uložené heslo sa už nezobrazí; vypĺňate ho
iba pri zmene.

## Texty správ

Predmet a text má každý druh dokladu vlastný: **Faktúry**, **Cenové
ponuky**, **Upomienky**, **Dodacie listy** a **Objednávky**. V texte
použijete zástupné znaky, ktoré Fiškus pri odoslaní nahradí:

| Znak | Nahradí sa |
|---|---|
| `{cislo}` | číslo dokladu |
| `{suma}` | suma s menou |
| `{splatnost}` | splatnosť alebo lehota úhrady |
| `{platba}` | veta s IBAN a variabilným symbolom (faktúra) |
| `{platna_do}` | platnosť ponuky |
| `{prijatie}` | veta s odkazom na prijatie ponuky online |
| `{Doklad}`, `{doklad}` | názov dokladu (Faktúra, Dobropis…) a jeho 4. pád (faktúru…) |
| `{odberatel}`, `{firma}` | odberateľ a vaša firma |
| `{iban}`, `{vs}` | váš IBAN a variabilný symbol |
| `{datum}` | dátum dokladu |
| `{dodanie}` | požadované dodanie (objednávka) |

Pred odoslaním konkrétneho dokladu môžete adresáta, predmet aj text ešte
upraviť.

## História

V časti **E-maily** je zoznam všetkého, čo Fiškus za rok odoslal: kedy,
ktorý doklad, komu a v kópii, predmet, príloha, kto správu poslal a stav.
Správa, ktorú server neprijal, je **Neodoslaná** s dôvodom chyby; prepínač
**Neodoslané** ukáže iba tie. Kliknutím na riadok otvoríte doklad.

Hľadá sa podľa čísla dokladu, adresy a predmetu; zoznam po filtri uložíte
do Excelu alebo CSV. V histórii sú aj skúšobné správy a upozornenia.

## Upozornenia

V nastavení e-mailu sú dve nepovinné adresy:

- **Upozornenia na koncepty** — správa, keď
  [pravidelná fakturácia](ponuky.md#pravidelna-fakturacia) pripraví koncept
  na kontrolu,
- **Upozornenia na lehoty** — DPH a kontrolný výkaz, daň z príjmov, vlastné
  termíny a splatné prijaté faktúry, 1 až 14 dní vopred, raz za termín
  (pozri [kalendár termínov](../dane/index.md#kalendar-terminov)).

:::warning[Heslo ostáva vo Fiškuse]
Heslo k SMTP sa po uložení cez rozhranie ani API nezobrazí a nezapisuje sa
do auditu.
:::
