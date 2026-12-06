---
title: Skladové doklady
slug: doklady
sidebar_position: 2
description: Príjemka, výdajka, presun medzi skladmi a inventúrny rozdiel.
tags: [sklad, doklady]
---

# Skladové doklady

![Skladové doklady: príjemky, výdajky, prevodky, inventúrne rozdiely](../obrazky/sklad-doklady.webp)
*Skladové doklady: príjemky, výdajky, prevodky, inventúrne rozdiely*


| Doklad | Množstvo | Cena |
|---|---|---|
| Príjemka | pribudne | zadáte obstarávaciu cenu za jednotku |
| Výdajka | ubudne | vypočíta Fiškus podľa spôsobu ocenenia |
| Presun | ubudne v jednom sklade, pribudne v druhom | ocenenie sa prenesie |
| Inventúrny rozdiel | + prebytok / − manko | prebytok s cenou, manko ocenené ako výdaj |

Doklady sú v Sklade na záložke **Doklady**, s hľadaním, filtrom druhu
a exportom (riadok exportu = riadok dokladu).

!!! warning "Výdaj nad stav"
    Výdajka, ktorá by poslala zásobu do mínusu, sa ukáže ako problém pri
    ocenení. Zásoba v mínuse nemá cenu, ktorou by sa dala oceniť.

Výdajku vytvorenú z faktúry neupravujete priamo — zmení sa spolu s faktúrou.

## Vedľajšie náklady obstarania (clo, doprava)

Do obstarávacej ceny zásob patrí okrem ceny od dodávateľa aj to, čo ste
zaplatili, aby sa tovar dostal na sklad: clo, doprava, poistenie,
provízia (§ 25 zákona o účtovníctve). Pri príjemke ich zadáte do poľa
**Vedľajšie náklady obstarania (€)** — jednou sumou v eurách bez DPH.

Fiškus sumu rozpočíta na riadky príjemky a o podiel zvýši hodnotu každého
riadku. Kľúč vyberiete v poli **Rozpočítať**:

| Kľúč | Kedy sa hodí |
|---|---|
| **podľa hodnoty riadku** (predvolené) | clo a poistenie — rastú s cenou tovaru |
| **podľa množstva** | doprava kusového tovaru podobnej veľkosti |

Príklad: relé 10 ks po 10 € (100 €) a kábel 100 m po 3 € (300 €), clo
a doprava spolu 60 €. Podľa hodnoty pripadne na relé 15 € a na kábel
45 € — relé je na sklade za 11,50 € za kus, kábel za 3,45 € za meter.
Podľa množstva by to bolo 5,45 € a 54,55 €.

- Podiely sa zaokrúhľujú na centy; cent, ktorý po zaokrúhlení ostane,
  dostane riadok s najväčším podielom, takže súčet vždy sedí.
- Ak majú všetky riadky nulovú cenu (vzorky), rozpočíta sa podľa množstva.
- V uloženej príjemke je pod riadkom napísané **+ 15,00 € vedľajšie
  náklady = 115,00 €**; v exporte je stĺpec **Vedľajšie náklady**.
- **Cena za MJ** ostáva cena od dodávateľa — podľa nej sa vedie história
  nákupných cien. Ocenenie skladu (priemer alebo FIFO) počíta s hodnotou
  riadku vrátane vedľajších nákladov.
- Vedľajšie náklady sa zadávajú iba pri príjemke od dodávateľa, nie pri
  vrátení od odberateľa.

Ak náklady poznáte až neskôr (faktúra dopravcu príde po príjme), príjemku
otvorte a sumu doplňte; výdajky po nej sa prepočítajú.

!!! note "Podvojné účtovníctvo"
    Príjemka sa účtuje 132 / 131 v hodnote vrátane vedľajších nákladov.
    Aby účet 131 vyšiel na nulu, zaúčtujte na 131 aj doklady, z ktorých
    náklady pochádzajú: clo predkontáciou **FP-CLO-SKLAD** (pri dani
    uvedenej v priznaní **FP-CLO-SAMO-SKLAD**) a faktúru dopravcu
    predkontáciou **FP-TOVAR**. Fiškus nekontroluje, či sa suma
    v príjemke zhoduje s týmito dokladmi.

