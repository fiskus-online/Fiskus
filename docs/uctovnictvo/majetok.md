---
title: Majetok a kniha jázd
slug: majetok
sidebar_position: 3
description: Register dlhodobého majetku s daňovými odpismi a kniha jázd s vyúčtovaním a DPH pri vozidlách.
tags: [účtovníctvo, majetok, vozidlá]
---

# Majetok a kniha jázd

## Register majetku

Daňové odpisy podľa § 22 – 29 zákona o dani z príjmov:

![Register majetku s daňovými odpismi](../obrazky/majetok.webp)
*Register majetku s daňovými odpismi*

![Karta majetku s odpisovým plánom](../obrazky/majetok-karta.webp)
*Karta majetku s odpisovým plánom*


| Voľba | Možnosti |
|---|---|
| odpisová skupina | 0 – 6 |
| metóda | rovnomerná, zrýchlená |
| rok zaradenia | pomerná časť odpisu |
| podiel na podnikaní | percento |
| vyradenie | predaj, likvidácia — zostatková cena do výdavkov |

Odpisový plán sa ukáže na celé obdobie. Odpisy roka prenesiete jedným
tlačidlom do uzávierky (stĺpec e6) a zostatkové ceny do výkazu o majetku.

### Technické zhodnotenie

Prístavbu, modernizáciu alebo rekonštrukciu (nad 1 700 € za rok pri
hmotnom, nad 2 400 € pri nehmotnom majetku) zapíšete na karte majetku:
dátum dokončenia, suma a čo sa robilo. Fiškus podľa § 29 a pokynov
finančnej správy:

- **v roku zaradenia** pripočíta zhodnotenie k vstupnej cene od začiatku —
  aj pomerná časť prvého roka sa počíta zo zvýšenej ceny;
- **neskôr pri rovnomernom odpisovaní** počíta ročný odpis od roku
  zhodnotenia ako zvýšená vstupná cena / doba odpisovania; odpisuje sa,
  kým sa celá cena neodpíše (doba sa predĺži);
- **neskôr pri zrýchlenom odpisovaní** zvýši zostatkovú cenu o zhodnotenie
  a neuplatnenú časť prvého roka a ďalej počíta koeficientom pre zvýšenú
  zostatkovú cenu (6 v 2. skupine, 8 v 3. skupine).

V registri je stĺpec VC s technickým zhodnotením. V podvojnom účtovníctve
sa účtovne zhodnotenie odpisuje počas zvyšku účtovnej doby odpisovania
a pri vyradení sa oprávky zúčtujú proti zvýšenej cene.

### Prerušenie odpisovania

Pri hmotnom majetku môžete daňové odpisovanie na celé roky prerušiť
(§ 22 ods. 9) — vyberte roky v poli **Prerušené odpisovanie**. V tých
rokoch sa odpis neuplatní a potom sa pokračuje, akoby prerušené nebolo;
doba odpisovania sa predĺži. Ak prerušíte už rok zaradenia, prvým rokom
odpisovania je až ďalší rok a uplatní sa v ňom celý ročný odpis.
Pri paušálnych výdavkoch sa odpisovanie neprerušuje.

### Prenájom majetku

Ak hmotný majetok prenajímate, do výdavkov ide odpis najviac do výšky
príjmov z prenájmu (§ 19 ods. 3 písm. a). Na karte majetku pridajte
**rok prenájmu**: príjem z prenájmu za rok (časovo rozlíšený), prenajatú
časť majetku v % (napr. polovica budovy) a počet mesiacov prenájmu.

Fiškus z ročného odpisu vyčlení časť na prenajatú časť a mesiace. Ak je
vyššia ako príjem, rozdiel sa v tom roku neuplatní a uplatní sa po
skončení doby odpisovania, ročne najviac vstupná cena / doba. Ostatná
časť odpisu (vlastné používanie) ide do výdavkov celá.

Mikrodaňovník majetok v skupinách 0 – 4 (okrem osobného auta so
vstupnou cenou od 48 000 €) takto neobmedzuje — vtedy prenájom
nezadávajte.

## Účtovné odpisy (podvojné účtovníctvo)

V podvojnom účtovníctve má každá položka majetku aj **účet** (predvolene
013 softvér, 021 stavby, 022 samostatné hnuteľné veci) a **dobu účtovného
odpisovania v mesiacoch** podľa vášho odpisového plánu. Účtovné odpisy sú
rovnomerné mesačné — od mesiaca po zaradení, naposledy za mesiac pred
vyradením. Bez zadanej doby sú rovnaké ako daňové (bez krátenia podielom
na podnikaní).

![Účet majetku a doba účtovného odpisovania v podvojnom účtovníctve](../obrazky/majetok-odpisy.webp)
*Účet majetku a doba účtovného odpisovania v podvojnom účtovníctve*


V **Účtovnej knihe → Účtovné odpisy** sa za rok zaúčtuje jeden interný
doklad k 31. 12.:

| Operácia | MD | D |
|---|---|---|
| Odpis | 551 | 08x (07x) |
| Zostatková cena predaného majetku | 541 | 08x |
| Zostatková cena pri likvidácii, škode, vklade | 551 | 08x |
| Vyradenie v obstarávacej cene | 08x | 02x (01x) |

Opakované zaúčtovanie doklad nahradí. Rozdiel medzi účtovnými a daňovými
odpismi Fiškus ukáže pri položke aj v súčte — kladný sa v daňovom
priznaní pripočíta k výsledku hospodárenia, záporný sa odpočíta.

## Kniha jázd

Vozidlá (v obchodnom majetku, prenajaté, súkromné), jazdy so stavom
tachometra, účelom a vodičom, tankovanie z bločkov a prijatých faktúr.
Ročné vyúčtovanie: spotreba podľa knihy jázd s limitom z technického
preukazu, alebo paušál 80 % / 50 %; cestovné náhrady za súkromné auto.

![Kniha jázd — služobné a súkromné jazdy, tankovanie, výdavky na vozidlo](../obrazky/kniha-jazd.webp)
*Kniha jázd — služobné a súkromné jazdy, tankovanie, výdavky na vozidlo*

### Jazdy zo záznamu GPS

Jazdy netreba prepisovať ručne. Trasu z mobilu (napr. aplikácia na
záznam trás) alebo z GPS jednotky v aute uložte ako **GPX** alebo **CSV**
so stĺpcami čas, zemepisná šírka a dĺžka a v knihe jázd kliknite na
**Z GPS**.

- Fiškus rozdelí trasu na jazdy podľa zastávok dlhších ako 10 minút
  (aj pri výpadku záznamu) a navrhne dátum, čas odchodu a príchodu,
  odkiaľ, kam a kilometre. Presuny kratšie ako 300 m a skoky GPS vynechá.
- Miesto bez názvu sa ukáže ako súradnice — kliknite naň a pomenujte ho
  (sídlo, sklad, stavba). Pomenované miesta platia pre všetky ďalšie
  záznamy v okruhu 300 m.
- Stav tachometra nadväzuje na poslednú jazdu v knihe. Keď kilometre
  opravíte podľa tachometra, ďalšie jazdy sa posunú.
- Jazda, ktorá už v knihe je (rovnaký deň a čas odchodu), je označená
  „už v knihe“ a predvolene sa nezapíše — ten istý súbor tak môžete
  načítať opakovane.
- Doplňte účel služobných jázd a kliknite na **Zapísať jazdy**. Ak niečo
  chýba, nezapíše sa nič a chybná jazda sa vyznačí.

![Jazdy zo záznamu GPS — návrh jázd s miestami, kilometrami a stavom tachometra](../obrazky/kniha-jazd-gps.webp)
*Jazdy zo záznamu GPS — návrh jázd s miestami, kilometrami a stavom tachometra*


!!! note "DPH pri vozidlách od roku 2026"
    Pri osobnom aute (M1, L1e, L3e) sa z nákupov odpočíta 50 % DPH. Plný
    odpočet je pri výlučnom podnikateľskom použití (VIN, kniha jázd, dátum
    oznámenia). Vozidlo na prijatej faktúre nastaví odpočet samo.

### Úprava odpočtu pri aute kúpenom s 50 % DPH

Ak je vozidlo prepojené s položkou v registri majetku, Fiškus sleduje
5 kalendárnych rokov od zaradenia (obdobie na úpravu odpočítanej dane)
a podľa § 85n ods. 10 a prílohy č. 1 zákona o DPH dodatočne odpočíta
časť DPH z kúpy:

- **Predaj do 5 rokov** — v registri majetku vyraďte auto ako *predaj*.
  V priznaní za posledné obdobie roka predaja (december alebo IV.
  štvrťrok) sa v r. 19 dodatočne odpočíta DPH z kúpy × 0,5 × počet
  zostávajúcich rokov vrátane roka predaja / 5. Napríklad DPH z kúpy
  9 200 €, kúpa 2026, predaj 2028 → 9 200 × 0,5 × 3 / 5 = 2 760 €.
- **Prechod na výlučne podnikanie** — po oznámení daňovému úradu (do
  31. 12.) zaškrtnite pri vozidle plný odpočet a zadajte **Plný odpočet
  od roku** (rok po oznámení). Od toho roka sa z nákupov odpočíta celá
  DPH a v poslednom období každého roka až do konca obdobia sa dodatočne
  odpočíta 1/10 DPH z kúpy.

DPH z kúpy sa berie z prijatej faktúry položky majetku; ak faktúru
nemáte, zadajte ju pri vozidle (DPH z obstarania vozidla). Úprava je
v priznaní vypísaná pod tabuľkou.

### Súkromné jazdy vozidlom s plným odpočtom DPH

Ak ste si z vozidla a z nákladov naň odpočítali **celú** DPH (dodávka
N1, auto kúpené pred rokom 2026, auto s výnimkou z 50 %) a jazdíte ním aj
súkromne, odpočet sa neupravuje — súkromné použitie sa zdaňuje ako
dodanie služby (§ 9 ods. 2 zákona o DPH), a to v každom zdaňovacom
období, v ktorom ste vozidlo súkromne použili. Základom dane sú náklady
na službu (§ 22 ods. 5).

Pri vozidle zaškrtnite **Zdaňovať súkromné jazdy v priznaní k DPH**.
Voľba sa ponúka pri vozidle v obchodnom majetku alebo prenajatom, ktoré
má knihu jázd (nie paušál). Fiškus potom v každom priznaní vypočíta:

**základ dane = (náklady na prevádzku + časť obstarávacej ceny) ×
súkromné km / všetky km v období**

| Zložka | Odkiaľ |
|---|---|
| Náklady na prevádzku | prijaté faktúry a pokladničné bloky priradené k vozidlu alebo použité pri tankovaní v knihe jázd, z ktorých ste odpočítali celú DPH (PHM, servis, pneumatiky, nájom) — základ bez DPH |
| Časť obstarávacej ceny | vstupná cena z registra majetku × 1/60 za každý mesiac obdobia, počas 5 rokov od zaradenia; iba ak bola DPH z kúpy odpočítaná celá. DPH z kúpy sa berie z prijatej faktúry položky majetku alebo z poľa **DPH z obstarania vozidla**; ak nie je známa, obstarávacia cena sa neráta a priznanie na to upozorní |
| Kilometre | služobné a súkromné jazdy z knihy jázd v období |

Daň je základ × základná sadzba (23 %). V priznaní je v r. 03 – 04
a v kontrolnom výkaze súhrnne v časti D.2 (plnenie bez faktúry). Pod
tabuľkou priznania je výpočet rozpísaný.

Príklad: dodávka za 24 000 € zaradená vo februári 2026, v októbri PHM
200 € bez DPH, najazdených 800 km služobne a 200 km súkromne.
(200 + 24 000 / 60) × 200 / 1 000 = 120 € základ, daň 27,60 €.

Čo do základu nepatrí: náklady bez DPH (poistenie, daň z motorových
vozidiel), nákupy bez odpočtu a nákupy s odpočtom obmedzeným na 50 % —
pri nich sa súkromné použitie nezdaňuje vôbec.

Zákon presne neurčuje, ako do nákladov zahrnúť kúpu vozidla. Fiškus ju
rozkladá na 60 mesiacov (obdobie úpravy odpočítanej dane pri hnuteľnom
majetku). Ak ste daň z kúpy neodpočítali, vozidlo je prenajaté, alebo
s účtovníkom postupujete inak, zvoľte **Rátať aj obstarávaciu cenu: nie**
— zdania sa iba náklady na prevádzku.

Ak zdanenie zapnuté nemáte a vozidlo má v období súkromné jazdy aj
náklady s plne odpočítanou DPH, priznanie na to upozorní. Druhá možnosť
je odpočítať si z nákupov iba pomernú časť dane (odpočet v % na prijatej
faktúre) — vtedy sa súkromné použitie nezdaňuje.
