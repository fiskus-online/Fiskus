# Dochádzka

Menu **Mzdy → Dochádzka** je malý dochádzkový systém: zamestnanci si na
tablete pri vchode zapisujú príchod, prestávku a odchod, a vy vidíte, kto
je v práci, koľko kto odpracoval a kde treba dochádzku opraviť. Zákonník
práce (§ 99) ukladá zamestnávateľovi evidovať začiatok a koniec času,
v ktorom zamestnanec pracoval — túto evidenciu Fiškus vedie.

## Terminál na tablete

1. V časti Dochádzka otvorte **Nastavenie** a zapnite **Terminál pre
   tablet**. Fiškus vytvorí tajný odkaz.
2. Každému zamestnancovi nastavte **PIN** (4 až 8 číslic). Fiškus PIN
   neukladá čitateľne; zabudnutý PIN nastavíte nanovo.
3. Odkaz otvorte v prehliadači tabletu a pridajte si ho na plochu.

Na termináli zamestnanec ťukne na svoje meno, vyberie udalosť a potvrdí ju
PIN-om. Terminál ponúka iba to, čo dáva zmysel: kto nie je v práci, zapíše
**Príchod**; kto je v práci, **Prestávku** alebo **Odchod**; kto je na
prestávke, jej **Koniec** alebo **Odchod**. Po zápise terminál ukáže
potvrdenie s časom a vráti sa na zoznam mien. Čas je čas počítača
s Fiškusom, nie tabletu.

![Terminál na tablete — zoznam zamestnancov so stavom](../obrazky/dochadzka-terminal.webp)
*Terminál na tablete — zoznam zamestnancov so stavom*

![Zápis príchodu na termináli s potvrdením PIN-om](../obrazky/dochadzka-terminal-mobil.webp)
*Zápis príchodu na termináli s potvrdením PIN-om*

Terminál sa otvára bez prihlásenia. Kto má odkaz, vidí mená zamestnancov
a či sú v práci — k účtovníctvu, mzdám ani iným údajom sa cez neho
nedostane. Po piatich nesprávnych PIN-och sa zápis zamestnanca na
5 minút zablokuje. Ak sa odkaz dostane, kam nemá, tlačidlom **Vytvoriť
nový odkaz** starý prestane platiť.

### Čip alebo karta namiesto PIN-u

K tabletu môžete pripojiť čítačku čipov alebo kariet (RFID) cez USB alebo
Bluetooth — takú, ktorá sa správa ako klávesnica: načítaný kód „napíše“
a potvrdí Enterom. Rovnako funguje ručná čítačka čiarových a QR kódov.

1. V **Nastavení** dochádzky, časť **Čip, karta alebo QR kód**, kliknite do poľa
   zamestnanca a priložte jeho čip k čítačke. Kód sa vyplní a uloží.
   Fiškus kód neukladá čitateľne; jeden čip môže mať iba jeden
   zamestnanec.
2. Na termináli stačí čip priložiť — netreba ťukať na meno ani písať PIN.
   Kto nie je v práci, má hneď zapísaný **Príchod**. Kto je v práci alebo
   na prestávke, vyberie jedným ťuknutím, čo zapisuje (Prestávka, Koniec
   prestávky, Odchod).

Čip a PIN sa dajú kombinovať: kto čip zabudne, prihlási sa menom
a PIN-om. Zamestnanec, ktorý má iba čip, má pri mene napísané „iba
čipom“. Neznámy čip terminál odmietne; po 20 neznámych čipoch za
5 minút sa prikladanie čipov na 5 minút zablokuje. Stratený čip zrušíte
krížikom pri zamestnancovi.

### QR kód a kamera tabletu

Bez čítačky sa zamestnanec môže preukázať QR kódom, ktorý ukáže kamere
tabletu:

1. V **Nastavení** dochádzky, časť **Čip, karta alebo QR kód**, kliknite
   pri zamestnancovi na **QR kód**. Fiškus vytvorí náhodný kód a ukáže ho
   — **iba raz**. Tlačidlom **Stiahnuť QR kód** ho uložte a vytlačte,
   napríklad na kartičku alebo nálepku na telefón.
2. Na termináli zamestnanec ťukne na **Načítať QR kód** a ukáže kód
   kamere. Ďalej je to rovnaké ako pri čipe: kto nie je v práci, má hneď
   zapísaný **Príchod**, inak vyberie, čo zapisuje.

Kamera sa po načítaní kódu alebo po 30 sekundách sama vypne. Tlačidlo
**Druhá kamera** prepne medzi prednou a zadnou. Obraz z kamery sa
spracuje v tablete a nikam sa neposiela ani neukladá; na server ide iba
prečítaný kód.

Zamestnanec má vždy jeden kód: nový QR kód nahradí doterajší čip alebo QR
kód a naopak. Stratený kód zrušíte krížikom alebo vytvorením nového. Kto
má kód v ruke, zapíše dochádzku za zamestnanca — zaobchádzajte s ním ako
s kľúčom. Platia rovnaké ochrany ako pri čipe (blokovanie po 20
neznámych kódoch).

!!! warning "Kamera funguje iba cez HTTPS"
    Prehliadač pustí stránku ku kamere len pri zabezpečenom spojení.
    Tlačidlo **Načítať QR kód** sa preto zobrazí iba vtedy, keď terminál
    otvárate na adrese `https://…` — teda pri Fiškuse na serveri
    s certifikátom. Nainštalovaný Fiškus v domácej sieti beží na adrese
    `http://…`, tam tlačidlo nie je; použite ručnú čítačku QR kódov
    pripojenú k tabletu (číta ten istý vytlačený kód), čip alebo PIN.

**Nainštalovaný Fiškus (počítač):** tablet sa pripája na počítač v tej
istej sieti. Zapnite **Nastavenia → Mobil v sieti**; odkaz na terminál sa
zmení na adresu počítača v sieti. Tablet netreba párovať, počítač však musí
byť zapnutý a Fiškus spustený. **Fiškus na serveri:** odkaz funguje
odkiaľkoľvek, kde je server dostupný.

## Mesačný prehľad

Zoznam ukazuje pri každom zamestnancovi aktuálny stav (v práci od…,
prestávka od…, mimo práce), počet odpracovaných dní, odpracovaný čas, fond
pracovného času mesiaca (pri mesačnej mzde s týždenným úväzkom) a rozdiel.
Výstražná značka upozorní na dni, ktoré treba skontrolovať. Zoznam sa dá
prehľadávať a exportovať.

![Mesačný prehľad dochádzky](../obrazky/dochadzka.webp)
*Mesačný prehľad dochádzky*

![Výkaz zamestnanca po dňoch — udalosti, prestávky, neprítomnosť a rozpis zmien](../obrazky/dochadzka-vykaz.webp)
*Výkaz zamestnanca po dňoch — udalosti, prestávky, neprítomnosť a rozpis zmien*

Kliknutím na zamestnanca otvoríte **výkaz po dňoch**: udalosti, prestávky
a odpracovaný čas každého dňa mesiaca; aj ten sa dá exportovať.

- Zmena patrí dňu, v ktorom sa začala — nočná zmena z pondelka na utorok
  je pondelková.
- Prestávky sa do odpracovaného času nepočítajú.
- Voľba **Pri zmene nad 6 hodín odpočítať 30 minút prestávky** doplní
  prestávku na odpočinok a jedenie, ak ju zamestnanec nezapísal alebo
  zapísal kratšiu (vo výkaze označená písmenom A).

## Opravy

Zabudnutý odchod, príchod bez terminálu alebo zlý čas opravíte vo výkaze
zamestnanca: tlačidlom **+** pri dni pridáte udalosť, kliknutím na udalosť
ju upravíte alebo zmažete. Ručne zapísané a upravené udalosti sú označené
ceruzkou a každá zmena je v zázname zmien (audit).

Fiškus upozorní na:

- **Chýba odchod** — zmena bez odchodu staršia ako 16 hodín, alebo ďalší
  príchod bez odchodu,
- **Odchod bez príchodu**, **prestávku bez príchodu**,
- **zmenu dlhšiu ako 16 hodín**.

## Noc, sobota, nedeľa a sviatok

Z odpracovaného času Fiškus zvlášť spočíta prácu, za ktorú patrí mzdové
zvýhodnenie:

| Čas | Kedy |
|---|---|
| V noci | medzi 22:00 a 6:00 (§ 98 Zákonníka práce) |
| V sobotu, v nedeľu | podľa kalendárneho dňa |
| Vo sviatok | dni pracovného pokoja z **Nastavenia → Legislatíva** |
| Mimo pracovnej doby | mimo času od – do z nastavenia dochádzky (pozri [Pracovná doba](#pracovna-doba)) |

Ráta sa podľa skutočného času, nie podľa dňa, ktorému zmena patrí: zmena
od soboty 22:00 do nedele 6:00 má 8 hodín v noci, 2 hodiny v sobotu
a 6 hodín v nedeľu. Sviatok v sobotu sa počíta do oboch. Zapísané
prestávky sa nerátajú; automaticky odpočítaná prestávka sa ráta od času
prestávky z nastavenia, inak od polovice zmeny.

Súčty sú v prehľade (stĺpec **Z toho**), vo výkaze
zamestnanca pri dni aj v súčte, na vytlačenom výkaze a v exporte do
Excelu a CSV. Rozdiel oproti fondu ukazuje čas nad fond pracovného času —
či ide o prácu nadčas, rozhoduje zamestnávateľ (nadčas je práca na jeho
príkaz alebo s jeho súhlasom).

Zvýhodnenia za tieto hodiny prevezmete do miezd — pozri
[Hodiny a zvýhodnenia do miezd](#hodiny-a-zvyhodnenia-do-miezd). Čas mimo
pracovnej doby a čas nad fond sa do miezd sám neprenáša: detail mzdy
čas nad fond ponúkne ako hodiny nadčasu — pozri
[Práca nadčas](index.md#praca-nadcas).

## Neprítomnosť

Keď zamestnanec nie je v práci, zapíšete vo výkaze dôvod tlačidlom
**Neprítomnosť**: deň, dôvod, dĺžku a prípadne poznámku.

| Dôvod | Príklad |
|---|---|
| Lekár, Sprevádzanie k lekárovi | vyšetrenie, sprevádzanie dieťaťa |
| Služobná cesta | školenie, montáž mimo firmy |
| Dovolenka, PN, OČR | celé dni neprítomnosti |
| Náhradné voľno, Neplatené voľno | dohodnuté voľno |
| Neospravedlnená neprítomnosť | zmena, na ktorú zamestnanec neprišiel |
| Iná prekážka v práci | svadba, pohreb, sťahovanie |

- **Dĺžka** sa píše ako `2:30` alebo `2,5`. **Celý deň** je denný pracovný
  čas zamestnanca (týždenný čas / 5; pri polovičnom úväzku 4 hodiny, bez
  určeného času 8 hodín).
- V jednom dni môže byť práca aj neprítomnosť (ráno lekár, potom zmena)
  aj viac neprítomností. Kliknutím na značku neprítomnosť upravíte alebo
  zmažete; každá zmena je v zázname zmien (audit).
- **Rozdiel oproti fondu** ráta ospravedlnenú neprítomnosť k odpracovanému
  času — týždeň dovolenky teda nevyrobí mínus. Neospravedlnená
  neprítomnosť sa k nemu neráta.

Súčty podľa dôvodu sú vo výkaze zamestnanca, na vytlačenom výkaze
a v exporte; v prehľade je stĺpec **Neprítomnosť**.

Neprítomnosť v dochádzke je evidencia — mzdu sama nemení. Do miezd sa
z nej dá prevziať dovolenka, lekár, služobná cesta a PN (pozri
[Hodiny a zvýhodnenia do miezd](#hodiny-a-zvyhodnenia-do-miezd)).

### Ročný limit plateného voľna

Pracovné voľno s náhradou mzdy patrí zamestnancovi v pracovnom pomere
najviac **7 dní v kalendárnom roku na lekára** a osobitne **7 dní na
sprevádzanie** rodinného príslušníka (§ 141 Zákonníka práce). Fiškus
čerpanie sčíta z dochádzky od januára:

- deň je denný pracovný čas zamestnanca — pri 40 hodinách týždenne je
  limit 56 hodín, pri polovičnom úväzku 28 hodín,
- v detaile zamestnanca a na tlačenom výkaze je riadok napríklad
  **Lekár v roku 50:00 z 56:00 (7 dní)**,
- čo limit presiahne, je červené s dodatkom **bez náhrady mzdy** a do
  miezd sa neprevezme; detail zamestnanca vo mzdách na to upozorní.

Neprítomnosť nad limit sa dá zapísať — voľno zamestnancovi patrí, len bez
náhrady mzdy. Či mu ju mzda kráti, zadáte vo mzdách inou základnou mzdou.

Limit sa ráta len z toho, čo je v dochádzke: ak ste ju začali viesť
v priebehu roka alebo zamestnanec čerpal voľno u predchádzajúceho
zamestnávateľa, staršie čerpanie doplňte ako neprítomnosť v príslušnom
mesiaci.

Ak máte v kolektívnej zmluve alebo vnútornom predpise viac dní, nastavte
ich v **Mzdy → Sadzby a pravidlá… → Platené voľno v roku** — osobitne pre
lekára a pre sprevádzanie, od 7 do 60 dní. Limit platí pre všetkých
zamestnancov firmy. Vyšší nárok jednotlivca (osamelý rodič dieťaťa do 15
rokov, tehotenské prehliadky bez limitu) Fiškus nepozná — hodiny nad
limit vtedy zadajte vo mzdách do poľa **Lekár, prekážky (hod.)** ručne.

## Pracovná doba

V **Nastavení** dochádzky zadáte **pracovnú dobu** firmy — od, do a čas
prestávky (napr. 07:00, 15:30, 11:30). Čas stačí napísať ako `7`, `730`
alebo `7:30`.

![Nastavenie dochádzky — terminál, pracovná doba, zmeny, PIN-y a čipy](../obrazky/dochadzka-nastavenie.webp)
*Nastavenie dochádzky — terminál, pracovná doba, zmeny, PIN-y a čipy*

- **Práca mimo pracovnej doby** sa potom počíta zvlášť: kto pri dobe
  7:00 – 15:30 pracoval od 6:40 do 16:10, má 1:00 mimo doby. Je to podklad
  na nadčasy; či ide o prácu nadčas, rozhoduje zamestnávateľ.
- **Čas prestávky** určuje, odkiaľ sa ráta automaticky odpočítaná
  prestávka. Ak do zmeny nepadne (alebo nie je zadaný), ráta sa od
  polovice zmeny.
- Pracovná doba cez polnoc sa zadá s neskorším začiatkom, napr.
  22:00 – 6:00.

Pracovná doba platí pre každý deň rovnako; na odpracovaný čas ani na
fond pracovného času nemá vplyv. Prázdne polia ju zrušia.

### Pracovná doba zamestnanca

Kto pracuje inak ako firma — popoludňajšia zmena, kratší úväzok, nočný
strážnik — môže mať **vlastnú pracovnú dobu**. V tom istom nastavení
vyplňte pri jeho mene od, do (a prípadne čas prestávky) a uložte.

- Zamestnanec s vlastnou dobou sa riadi ňou, ostatní pracovnou dobou
  firmy (pri mene je napísaná).
- Ak vyplníte iba čas prestávky, doba ostáva firemná a mení sa len
  prestávka; ak iba dobu, prestávka ostáva firemná.
- Krížik vlastnú dobu zruší.

Na výkaze zamestnanca aj na vytlačenom výkaze je uvedená pracovná doba,
podľa ktorej sa čas mimo doby počítal.

### Zmeny a rozpis po dňoch

Ak sa u vás striedajú zmeny, pracovná doba nie je každý deň rovnaká.
Vtedy si v **Nastavení** dochádzky, časť **Zmeny**, pomenujte zmeny firmy
— napríklad Ranná 06:00 – 14:00, Poobedná 14:00 – 22:00, Nočná
22:00 – 06:00 — každú so začiatkom, koncom a prípadne časom prestávky.

Rozpis sa robí vo výkaze zamestnanca:

- pri každom dni je výber **zmeny**; zmena sa uloží hneď,
- riadok **Rozpis zmien** nad tabuľkou priradí vybranú zmenu naraz na
  všetky pracovné dni mesiaca (pondelok až piatok) — potom stačí
  prepísať dni, kde je to inak,
- **Zrušiť rozpis** odstráni rozpis celého mesiaca.

Deň s rozpisom sa riadi zmenou: čas mimo nej sa ráta ako mimo pracovnej
doby a automatická prestávka sa ráta od času prestávky zmeny (ak ho zmena
nemá, od času prestávky zamestnanca alebo firmy). Deň bez rozpisu sa
riadi pracovnou dobou zamestnanca alebo firmy. Nočná zmena patrí dňu,
v ktorom sa začala — rozpis sa zadáva na tento deň.

Zmenu môžete neskôr upraviť (platí aj pre už naplánované dni) alebo
zmazať — zmazaná zmena z rozpisu vypadne. Názov zmeny je vo výkaze,
v exporte a na vytlačenom výkaze v poznámke dňa.

### Kontrola rozpisu

Pri dňoch s rozpisom Fiškus porovná skutočnú dochádzku so zmenou
a odchýlky vypíše červenou:

| Odchýlka | Kedy |
|---|---|
| **meškanie** | prvý príchod je neskôr ako začiatok zmeny |
| **skorší odchod** | posledný odchod je skôr ako koniec zmeny |
| **neprišiel na zmenu** | deň s rozpisom už uplynul a zamestnanec nemá dochádzku ani zapísanú neprítomnosť |

**Tolerancia meškania** (Nastavenie dochádzky, pod zoznamom zmien) určí,
koľko minút sa ešte nehlási — napríklad pri 5 minútach príchod o 6:05 na
zmenu od 6:00 meškaním nie je, príchod o 6:06 sa nahlási ako meškanie
0:06. Platí rovnako pre skorší odchod, najviac 60 minút. Tolerancia mení
iba upozornenia, nie odpracovaný čas.

Skorší príchod a neskorší odchod odchýlkou nie sú (rátajú sa ako čas
mimo pracovnej doby). Deň so zapísanou neprítomnosťou sa nekontroluje —
kto bol ráno u lekára, nemešká; stačí neprítomnosť zapísať a odchýlka
zmizne. Dnešná a budúce zmeny sa za zmeškané nepovažujú.

Súčet za mesiac („neprišiel 1×, meškanie 2× (0:37)“) je v prehľade, vo
výkaze zamestnanca, na vytlačenom výkaze a v exporte. Odchýlky sú iba
upozornenie: odpracovaný čas ani mzdu nemenia a neprenášajú sa do miezd.
Dni bez rozpisu sa nekontrolujú. Zmena nastavenia prepočíta aj staršie mesiace, pretože výkaz sa
vždy počíta zo zapísaných udalostí.

## Tlač výkazu

Mesačný výkaz dochádzky vytlačíte alebo uložíte do PDF:

![Vytlačený mesačný výkaz dochádzky zamestnanca](../obrazky/dochadzka-tlac.webp)
*Vytlačený mesačný výkaz dochádzky zamestnanca*

- **Tlač výkazov** v hlavičke Dochádzky pripraví výkaz každého zamestnanca,
  ktorý má v mesiaci dochádzku — každý na samostatnom hárku A4,
- **Tlač** vo výkaze zamestnanca vytlačí iba jeho.

Na hárku je firma, zamestnanec a mesiac, pri každom dni príchod, odchod,
prestávky a odpracovaný čas, v poznámke neprítomnosti, upozornenia, ručné
zápisy a poznámky. Dole je odpracovaný čas spolu, fond pracovného
času, rozdiel a miesto na podpis zamestnanca a zamestnávateľa. V okne
tlače zvoľte „Uložiť ako PDF“, ak chcete výkaz archivovať alebo poslať.

## Hodiny a zvýhodnenia do miezd

Z dochádzky sa do výplatnej listiny dajú prevziať:

- **odpracované hodiny** zamestnancov s hodinovou mzdou — vrátane
  služobných ciest, ktoré sa rátajú ako odpracovaný čas,
- **hodiny dovolenky** zapísanej v dochádzke — pri každom zamestnancovi,
- **lekár a sprevádzanie k lekárovi** — v pracovnom pomere, ako prekážky
  v práci s náhradou mzdy,
- **mzdové zvýhodnenia** za prácu v noci, v sobotu, v nedeľu a vo sviatok
  — pri každom zamestnancovi, aj s mesačnou mzdou.

Ako na to:

- V časti **Mzdy** tlačidlo **Z dochádzky** prevezme hodiny, dovolenku aj
  zvýhodnenia naraz všetkým, ktorí majú v mesiaci dochádzku. Tlačidlo je viditeľné,
  len keď je čo prevziať a mesiac nie je uzavretý.
- V detaile zamestnanca je riadok **Z dochádzky … h** s odkazom **použiť
  ako odpracované hodiny**, riadok **Dovolenka v dochádzke … h** s odkazom
  **použiť ako hodiny dovolenky**, riadok **Lekár a sprevádzanie
  v dochádzke … h** s odkazom **použiť ako prekážky v práci** a riadok
  **Zvýhodnenia** s rozpisom
  a odkazom **použiť … €**. Odkazy doplnia polia; uloží sa až tlačidlom Prepočítať.

Zvýhodnenia Fiškus počíta z minimálnej hodinovej mzdy (2026: 5,259 €,
2027: 5,586 €). Bez nastavenia platia zákonné sadzby:

| Práca | Zvýhodnenie za hodinu | 2026 |
|---|---|---|
| v noci (§ 123) | 40 % minimálnej hodinovej mzdy | 2,1036 € |
| v sobotu (§ 122a) | 50 % | 2,6295 € |
| v nedeľu (§ 122b) | 100 % | 5,259 € |
| vo sviatok (§ 122) | 100 % priemerného zárobku zamestnanca; pri dohode minimálna hodinová mzda | — |

Zvýhodnenia sa sčítavajú: hodina v noci zo soboty na nedeľu má nočné aj
víkendové. Každý druh sa za celý mesiac zaokrúhli na centy nahor —
v prospech zamestnanca, aby nedostal menej, než určuje zákon (matematické
zaokrúhlenie si môžete zvoliť v **Mzdy → Sadzby a pravidlá… → Výpočet**).
Suma sa
zapíše do poľa **Mzdové zvýhodnenia**, je súčasťou hrubej mzdy (platia sa
z nej odvody a daň) a na výplatnej páske má vlastný riadok.

#### Vlastné sadzby zvýhodnení

Ak máte v kolektívnej alebo pracovnej zmluve iné sadzby, nastavte ich
v **Mzdy → Sadzby a pravidlá…** (tlačidlo je pri otvorenom mesiaci). Platia pre celú
firmu:

| Sadzba | Zákonná | Najnižšia, ktorú Fiškus prijme | Kedy inú |
|---|---|---|---|
| Nočná práca | 40 % | 35 % | 35 % pri pravidelnej nočnej práci, 50 % pri rizikovej práci |
| Sobota | 50 % | 45 % | 45 % pri pravidelnej práci v sobotu |
| Nedeľa | 100 % | 90 % | 90 % pri pravidelnej práci v nedeľu |
| Nadčas | 25 % priemerného zárobku | 25 % | 35 % pri rizikovej práci |

Znížené sadzby zákon pripúšťa iba tam, kde povaha práce vyžaduje
pravidelnú prácu v noci alebo cez víkend, a treba ich dohodnúť
v kolektívnej zmluve (malý zamestnávateľ do 20 zamestnancov bez odborov
aj v pracovnej zmluve). Či podmienky spĺňate, Fiškus neposudzuje.
Najviac možno zadať 300 %. Prázdne pole alebo tlačidlo **Predvolené**
vráti zákonnú hodnotu. Zvýhodnenie za sviatok sa nenastavuje.

Sadzby platia pre mesiace, ktoré ešte nie sú uzavreté — uzavretý mesiac
sa neprepočíta. Zvýhodnenie za nadčas sa po uložení prepočíta hneď;
zvýhodnenia za noc a víkend sú už prevzatá suma, preto ich prevezmite
znova tlačidlom **Z dochádzky**. Zmena sadzieb sa zapíše do auditu.

Ak za sviatok zamestnanec čerpá náhradné voľno alebo má niektorý
zamestnanec inú sadzbu než ostatní, sumu v poli **Mzdové zvýhodnenia**
prepíšte ručne — platí, kým zvýhodnenia neprevezmete znova.

Dovolenka sa prevezme do poľa **Dovolenka (hod.)**, z ktorého Fiškus
počíta náhradu mzdy z priemerného zárobku a čerpanie v
[evidencii dovoleniek](dovolenka-pn.md). Ak dochádzka dovolenku nemá,
hodiny zadané vo mzdách ostávajú. Rovnako ostávajú odpracované hodiny
zadané vo mzdách, keď zamestnanec v dochádzke nemá žiadnu zmenu ani
služobnú cestu.

**Lekár a sprevádzanie k lekárovi** sa prevezmú do poľa **Lekár,
prekážky (hod.)** — patrí za ne náhrada mzdy z priemerného zárobku (pozri
[Lekár a prekážky v práci](dovolenka-pn.md#lekar-a-prekazky-v-praci)). Pri
dohode náhrada mzdy nepatrí, preto sa neprenášajú. Prevezmú sa iba
hodiny v [ročnom limite 7 dní](#rocny-limit-plateneho-volna).

#### PN z dochádzky

Z celodenných PN v dochádzke Fiškus zloží obdobia PN a prevezme ich do
časti **Dočasná pracovná neschopnosť** vo mzdách:

- Dni PN, medzi ktorými je iba víkend alebo sviatok, sú jedna PN —
  piatok a pondelok dajú PN od piatka do pondelka.
- Prvý deň sa hľadá aj v predchádzajúcich mesiacoch, lebo od neho sa
  rátajú dni náhrady príjmu (1. – 3. deň 25 %, 4. – 14. deň 55 %).
- Posledný deň je posledný deň PN zapísaný v dochádzke, aj keď je až
  v nasledujúcom mesiaci.

Detail zamestnanca ukáže riadok **PN v dochádzke: 5. 10. 2026 –
9. 10. 2026** s odkazom **použiť ako PN**; tlačidlo **Z dochádzky** urobí
to isté pre všetkých naraz.

!!! warning "Skontrolujte posledný deň"
    Náhrada príjmu patrí za kalendárne dni vrátane víkendu a sviatku.
    Ak ste v dochádzke zapísali PN iba na pracovné dni a podľa potvrdenia
    lekára trvala napríklad do nedele, posledný deň vo mzdách opravte.
    Opravená PN ostane aj pri ďalšom prevzatí — Fiškus pridáva len PN,
    ktoré vo mzdách ešte nie sú, a zadané nemení ani nemaže.

PN sa neprevezme zamestnancovi, ktorý nie je nemocensky poistený (DoBPŠ,
dohoda s nepravidelným príjmom) — náhrada príjmu mu nepatrí. PN zapísanú
iba na časť dňa Fiškus neprenáša; detail na ňu upozorní („V dochádzke je
aj PN … h“) a zadáte ju ručne.

OČR, náhradné, neplatené voľno a neospravedlnená
neprítomnosť mzdu vo Fiškuse nemenia; ak sa má mzda krátiť, zadajte inú
základnú mzdu.

Preberá sa odpracovaný čas po odpočítaní prestávok, zaokrúhlený na
stotiny hodiny (9 h 45 min = 9,75 h). Zamestnanca, ktorý má v dochádzke
upozornenie (chýba odchod, zmena nad 16 hodín) alebo mu zmena ešte trvá,
Fiškus vynechá a vypíše ho — najprv opravte výkaz, potom prevezmite
znova. Prevzatie môžete opakovať, hodiny a zvýhodnenia sa vždy prepíšu
aktuálnym stavom dochádzky; ostatné polia sa nemenia.

Pri mesačnej mzde sa odpracované hodiny z dochádzky do miezd neprenášajú
— mzda sa nekráti podľa dochádzky.
