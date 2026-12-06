import { createRouter, createWebHistory } from 'vue-router'
import InvoiceList from './views/InvoiceList.vue'
import InvoiceEdit from './views/InvoiceEdit.vue'
import OAuthConsent from './views/OAuthConsent.vue'
import Assets from './views/Assets.vue'
import Logbook from './views/Logbook.vue'
import LogbookPrint from './views/LogbookPrint.vue'
import JournalBook from './views/JournalBook.vue'
import OpenItems from './views/OpenItems.vue'
import Statements from './views/Statements.vue'
import Placeholder from './views/Placeholder.vue'
import Contacts from './views/Contacts.vue'
import Settings from './views/Settings.vue'
import SettingsHub from './views/SettingsHub.vue'
import InvoicePrint from './views/InvoicePrint.vue'
import PurchaseList from './views/PurchaseList.vue'
import PurchaseEdit from './views/PurchaseEdit.vue'
import Mobile from './views/Mobile.vue'
import Pairing from './views/Pairing.vue'
import SyncJoin from './views/SyncJoin.vue'
import Users from './views/Users.vue'
import AuditLog from './views/AuditLog.vue'
import Companies from './views/Companies.vue'
import VatReturn from './views/VatReturn.vue'
import TaxReturn from './views/TaxReturn.vue'
import CorpTax from './views/CorpTax.vue'
import CallOff from './views/CallOff.vue'
import Bank from './views/Bank.vue'
import AiAccess from './views/AiAccess.vue'
import Cash from './views/Cash.vue'
import Backups from './views/Backups.vue'
import BrowserBackups from './views/BrowserBackups.vue'
import { inBrowser } from './lib/install.js'
import CashPrint from './views/CashPrint.vue'
import QuoteList from './views/QuoteList.vue'
import Jobs from './views/Jobs.vue'
import Dashboard from './views/Dashboard.vue'
import JobEdit from './views/JobEdit.vue'
import JobPrint from './views/JobPrint.vue'
import PurchaseOrders from './views/PurchaseOrders.vue'
import Deliveries from './views/Deliveries.vue'
import DeliveryEdit from './views/DeliveryEdit.vue'
import DeliveryPrint from './views/DeliveryPrint.vue'
import SalesOrders from './views/SalesOrders.vue'
import SalesOrderEdit from './views/SalesOrderEdit.vue'
import PurchaseOrderEdit from './views/PurchaseOrderEdit.vue'
import PurchaseOrderPrint from './views/PurchaseOrderPrint.vue'
import RecurringList from './views/RecurringList.vue'
import PublicQuote from './views/PublicQuote.vue'
import Reminders from './views/Reminders.vue'
import Emails from './views/Emails.vue'
import Rates from './views/Rates.vue'
import ReminderPrint from './views/ReminderPrint.vue'
import Legal from './views/Legal.vue'
import Catalog from './views/Catalog.vue'
import ItemCard from './views/ItemCard.vue'
import ChartOfAccounts from './views/ChartOfAccounts.vue'
import LedgerBook from './views/LedgerBook.vue'
import { settingsSections } from './lib/settingsNav.js'
import DataTransfer from './views/DataTransfer.vue'
import StockView from './views/StockView.vue'
import Calendar from './views/Calendar.vue'
import Calculators from './views/Calculators.vue'
import Forms from './views/Forms.vue'
import HouseholdOverview from './views/HouseholdOverview.vue'
import HouseholdEntries from './views/HouseholdEntries.vue'
import HouseholdAccounts from './views/HouseholdAccounts.vue'
import HouseholdBudget from './views/HouseholdBudget.vue'
import HouseholdRules from './views/HouseholdRules.vue'
import HouseholdAssets from './views/HouseholdAssets.vue'
import HouseholdObligations from './views/HouseholdObligations.vue'
import Employees from './views/Employees.vue'
import Payroll from './views/Payroll.vue'
import PayrollPrint from './views/PayrollPrint.vue'
import PayrollSettlement from './views/PayrollSettlement.vue'
import PayrollLeave from './views/PayrollLeave.vue'
import Attendance from './views/Attendance.vue'
import AttendanceTerminal from './views/AttendanceTerminal.vue'
import PayrollSettlementPrint from './views/PayrollSettlementPrint.vue'
import PayrollCertificatePrint from './views/PayrollCertificatePrint.vue'
import AttendancePrint from './views/AttendancePrint.vue'
import LedgerNotesPrint from './views/LedgerNotesPrint.vue'

// Moduly z etapového plánu — zatiaľ prázdne stránky s popisom.
export const modules = [
  {
    // domácnosť (domáce účtovníctvo) — iba pri firme druhu Domácnosť
    group: 'Domácnosť',
    items: [
      { path: '/domacnost', label: 'Prehľad', icon: 'pi-home', ready: true, perm: 'ledger.read', book: 'household' },
      { path: '/domacnost/pohyby', label: 'Pohyby', icon: 'pi-list', ready: true, perm: 'ledger.read', book: 'household' },
      { path: '/domacnost/zavazky', label: 'Záväzky a platby', icon: 'pi-calendar-clock', ready: true, perm: 'ledger.read', book: 'household' },
      { path: '/domacnost/ucty', label: 'Účty', icon: 'pi-wallet', ready: true, perm: 'ledger.read', book: 'household' },
      { path: '/domacnost/majetok', label: 'Majetok', icon: 'pi-building', ready: true, perm: 'ledger.read', book: 'household' },
      { path: '/domacnost/rozpocet', label: 'Kategórie a rozpočet', icon: 'pi-chart-bar', ready: true, perm: 'ledger.read', book: 'household' },
      { path: '/domacnost/pravidla', label: 'Pravidlá kategórií', icon: 'pi-filter', ready: true, perm: 'ledger.read', book: 'household' },
    ],
  },
  {
    group: 'Prehľad',
    items: [
      { path: '/prehlad', label: 'Prehľad', icon: 'pi-th-large', ready: true },
      { path: '/kalendar', label: 'Kalendár', icon: 'pi-calendar', ready: true, home: true },
      { path: '/adresar', label: 'Adresár', icon: 'pi-address-book', ready: true, perm: 'contacts.read', home: true },
    ],
  },
  {
    group: 'Predaj',
    items: [
      { path: '/faktury', label: 'Vydané faktúry', icon: 'pi-file-export', ready: true, perm: 'invoices.read' },
      { path: '/zakazky', label: 'Zákazky', icon: 'pi-folder-open', ready: true, perm: 'invoices.read', biz: true },
      { path: '/prijate-objednavky', label: 'Prijaté objednávky', icon: 'pi-inbox', ready: true, perm: 'invoices.read', biz: true },
      { path: '/dodacie-listy', label: 'Dodacie listy', icon: 'pi-truck', ready: true, perm: 'invoices.read', biz: true },
      { path: '/ponuky', label: 'Cenové ponuky', icon: 'pi-file-edit', ready: true, perm: 'invoices.read' },
      { path: '/pravidelne', label: 'Pravidelná fakturácia', icon: 'pi-replay', ready: true, perm: 'invoices.read' },
      { path: '/upomienky', label: 'Upomienky', icon: 'pi-bell', ready: true, perm: 'invoices.read' },
      { path: '/emaily', label: 'E-maily', icon: 'pi-envelope', ready: true, perm: 'invoices.read' },
      { path: '/cennik', label: 'Cenník', icon: 'pi-tags', ready: true, perm: 'invoices.read' },
    ],
  },
  {
    group: 'Nákup',
    items: [
      { path: '/prijate', label: 'Prijaté faktúry', icon: 'pi-file-import', ready: true, perm: 'purchases.read' },
      { path: '/objednavky', label: 'Objednávky', icon: 'pi-shopping-cart', ready: true, perm: 'purchases.read', biz: true },
    ],
  },
  {
    group: 'Peniaze',
    items: [
      { path: '/banka', label: 'Banka', icon: 'pi-building-columns', ready: true, perm: 'bank.read' },
      { path: '/pokladna', label: 'Pokladňa', icon: 'pi-wallet', ready: true, perm: 'cash.read' },
    ],
  },
  {
    group: 'Dane',
    items: [
      { path: '/dph', vat: true, label: 'Priznanie DPH', icon: 'pi-percentage', ready: true, perm: 'vat.read' },
      { path: '/kontrolny-vykaz', vat: true, label: 'Kontrolný výkaz', icon: 'pi-list-check', ready: true, perm: 'vat.read' },
      { path: '/suhrnny-vykaz', vat: true, label: 'Súhrnný výkaz', icon: 'pi-globe', ready: true, perm: 'vat.read' },
      { path: '/call-off-stock', vat: true, label: 'Call-off stock', icon: 'pi-warehouse', ready: true, perm: 'vat.read' },
      { path: '/dan-z-prijmov', label: 'Daň z príjmov', icon: 'pi-calculator', ready: true, perm: 'ledger.read', book: 'simple' },
      { path: '/dan-z-prijmov-po', label: 'Daň z príjmov PO', icon: 'pi-calculator', ready: true, perm: 'ledger.read', book: 'double' },
    ],
  },
  {
    group: 'Mzdy',
    items: [
      { path: '/mzdy', label: 'Mzdy', icon: 'pi-money-bill', ready: true, perm: 'ledger.read' },
      { path: '/zamestnanci', label: 'Zamestnanci', icon: 'pi-users', ready: true, perm: 'ledger.read' },
      { path: '/dochadzka', label: 'Dochádzka', icon: 'pi-clock', ready: true, perm: 'ledger.read' },
      { path: '/dovolenky', label: 'Dovolenky', icon: 'pi-sun', ready: true, perm: 'ledger.read' },
      { path: '/rocne-zuctovanie', label: 'Ročné zúčtovanie', icon: 'pi-calculator', ready: true, perm: 'ledger.read' },
    ],
  },
  {
    group: 'Účtovníctvo',
    items: [
      { path: '/dennik', label: 'Peňažný denník', icon: 'pi-book', ready: true, perm: 'ledger.read', book: 'simple' },
      { path: '/pohladavky-zavazky', label: 'Pohľadávky a záväzky', icon: 'pi-list', ready: true, perm: 'ledger.read' },
      { path: '/vykazy-ju', label: 'Výkazy (závierka)', icon: 'pi-file', ready: true, perm: 'ledger.read', book: 'simple' },
      { path: '/uctovy-rozvrh', label: 'Účtový rozvrh', icon: 'pi-sitemap', ready: true, perm: 'ledger.read', book: 'double' },
      { path: '/hlavna-kniha', label: 'Denník a hlavná kniha', icon: 'pi-table', ready: true, perm: 'ledger.read', book: 'double' },
      { path: '/majetok', label: 'Majetok', icon: 'pi-briefcase', ready: true, perm: 'ledger.read' },
      { path: '/kniha-jazd', label: 'Kniha jázd', icon: 'pi-car', ready: true, perm: 'ledger.read' },
      { path: '/sklad', label: 'Sklad', icon: 'pi-box', ready: true, perm: 'purchases.read' },
    ],
  },
  {
    group: 'Ostatné',
    items: [
      { path: '/kalkulacky', label: 'Kalkulačky', icon: 'pi-calculator', ready: true, home: true },
      { path: '/tlaciva', label: 'Tlačivá', icon: 'pi-file-edit', ready: true, home: true },
      { path: '/audit', label: 'Audit', icon: 'pi-shield', ready: true, perm: 'audit.read', home: true },
      { path: '/nastavenia', label: 'Nastavenia', icon: 'pi-cog', ready: true, settingsHub: true, home: true },
    ],
  },
]

const placeholderRoutes = modules
  .flatMap((g) => g.items)
  .filter((i) => !i.ready)
  .map((i) => ({
    path: i.path,
    component: Placeholder,
    props: { title: i.label, stage: i.stage },
    meta: { title: i.label, perm: i.perm },
  }))

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/prehlad' },
    { path: '/prehlad', component: Dashboard, meta: { title: 'Prehľad' } },
    { path: '/oauth/povolit', component: OAuthConsent, meta: { title: 'Pripojenie aplikácie', consent: true } },
    { path: '/ponuka/:token', component: PublicQuote, props: true, meta: { title: 'Cenová ponuka', public: true } },
    { path: '/faktury', component: InvoiceList, meta: { title: 'Vydané faktúry', perm: 'invoices.read' } },
    { path: '/faktury/nova', component: InvoiceEdit, meta: { title: 'Nová faktúra', perm: 'invoices.write' } },
    { path: '/faktury/:id(\\d+)', component: InvoiceEdit, props: true, meta: { title: 'Faktúra', perm: 'invoices.read' } },
    { path: '/faktury/:id(\\d+)/tlac', component: InvoicePrint, props: true, meta: { title: 'Faktúra', bare: true, perm: 'invoices.read' } },
    { path: '/ponuky', component: QuoteList, meta: { title: 'Cenové ponuky', perm: 'invoices.read' } },
    { path: '/prijate-objednavky', component: SalesOrders, meta: { title: 'Prijaté objednávky', perm: 'invoices.read' } },
    { path: '/prijate-objednavky/nova', component: SalesOrderEdit, meta: { title: 'Nová objednávka', perm: 'invoices.write' } },
    { path: '/prijate-objednavky/:id(\\d+)', component: SalesOrderEdit, props: true, meta: { title: 'Prijatá objednávka', perm: 'invoices.read' } },
    { path: '/dodacie-listy', component: Deliveries, meta: { title: 'Dodacie listy', perm: 'invoices.read' } },
    { path: '/dodacie-listy/novy', component: DeliveryEdit, meta: { title: 'Nový dodací list', perm: 'invoices.write' } },
    { path: '/dodacie-listy/:id(\\d+)', component: DeliveryEdit, props: true, meta: { title: 'Dodací list', perm: 'invoices.read' } },
    { path: '/dodacie-listy/:id(\\d+)/tlac', component: DeliveryPrint, props: true, meta: { title: 'Dodací list', bare: true, perm: 'invoices.read' } },
    { path: '/zakazky', component: Jobs, meta: { title: 'Zákazky', perm: 'invoices.read' } },
    { path: '/zakazky/nova', component: JobEdit, meta: { title: 'Nová zákazka', perm: 'invoices.write' } },
    { path: '/zakazky/:id(\\d+)', component: JobEdit, props: true, meta: { title: 'Zákazka', perm: 'invoices.read' } },
    { path: '/zakazky/:id(\\d+)/tlac', component: JobPrint, props: true, meta: { title: 'Zákazkový list', bare: true, perm: 'invoices.read' } },
    { path: '/ponuky/nova', component: InvoiceEdit, props: { quote: true }, meta: { title: 'Nová ponuka', perm: 'invoices.write' } },
    { path: '/ponuky/:id(\\d+)', component: InvoiceEdit, props: (r) => ({ id: r.params.id, quote: true }), meta: { title: 'Cenová ponuka', perm: 'invoices.read' } },
    { path: '/ponuky/:id(\\d+)/tlac', component: InvoicePrint, props: (r) => ({ id: r.params.id, quote: true }), meta: { title: 'Cenová ponuka', bare: true, perm: 'invoices.read' } },
    { path: '/prenos', component: DataTransfer, meta: { settings: true, title: 'Prenos dát', perm: 'invoices.write' } },
    { path: '/kalkulacky', component: Calculators, meta: { title: 'Kalkulačky', noCompany: true } },
    { path: '/tlaciva', component: Forms, meta: { title: 'Tlačivá', noCompany: true } },
    { path: '/kalendar', component: Calendar, meta: { title: 'Kalendár' } },
    { path: '/domacnost', component: HouseholdOverview, meta: { title: 'Domácnosť', perm: 'ledger.read' } },
    { path: '/domacnost/pohyby', component: HouseholdEntries, meta: { title: 'Pohyby', perm: 'ledger.read' } },
    { path: '/domacnost/zavazky', component: HouseholdObligations, meta: { title: 'Záväzky a platby', perm: 'ledger.read' } },
    { path: '/domacnost/zavazky/:id(\\d+)', component: HouseholdObligations, props: true, meta: { title: 'Záväzok', perm: 'ledger.read' } },
    { path: '/domacnost/ucty', component: HouseholdAccounts, meta: { title: 'Účty', perm: 'ledger.read' } },
    { path: '/domacnost/majetok', component: HouseholdAssets, meta: { title: 'Majetok', perm: 'ledger.read' } },
    { path: '/domacnost/rozpocet', component: HouseholdBudget, meta: { title: 'Kategórie a rozpočet', perm: 'ledger.read' } },
    { path: '/domacnost/pravidla', component: HouseholdRules, meta: { title: 'Pravidlá kategórií', perm: 'ledger.read' } },
    { path: '/pravidelne', component: RecurringList, meta: { title: 'Pravidelná fakturácia', perm: 'invoices.read' } },
    { path: '/pravidelne/nova', component: InvoiceEdit, props: { recurring: true }, meta: { title: 'Nová pravidelná faktúra', perm: 'invoices.write' } },
    { path: '/pravidelne/:id(\\d+)', component: InvoiceEdit, props: (r) => ({ id: r.params.id, recurring: true }), meta: { title: 'Pravidelná faktúra', perm: 'invoices.read' } },
    { path: '/cennik', component: Catalog, meta: { title: 'Cenník', perm: 'invoices.read' } },
    { path: '/cennik/:id(\\d+)/karta', component: ItemCard, props: true, meta: { title: 'Karta produktu', perm: 'invoices.read' } },
    { path: '/cennik/:id(\\d+|nova)', component: Catalog, props: true, meta: { title: 'Cenník', perm: 'invoices.read' } },
    { path: '/upomienky', component: Reminders, meta: { title: 'Upomienky', perm: 'invoices.read' } },
    { path: '/emaily', component: Emails, meta: { title: 'E-maily', perm: 'invoices.read' } },
    { path: '/upomienky/:id(\\d+)/tlac', component: ReminderPrint, props: true, meta: { title: 'Upomienka', bare: true, perm: 'invoices.read' } },
    { path: '/parovanie', component: Pairing, meta: { title: 'Spárovať telefón', public: true } },
    { path: '/pripojit', component: SyncJoin, meta: { title: 'Pripojiť k počítaču', noCompany: true } },
    { path: '/m', component: Mobile, meta: { title: 'Bločky', perm: 'purchases.read', mobile: true } },
    { path: '/objednavky', component: PurchaseOrders, meta: { title: 'Objednávky', perm: 'purchases.read' } },
    { path: '/objednavky/nova', component: PurchaseOrderEdit, meta: { title: 'Nová objednávka', perm: 'purchases.write' } },
    { path: '/objednavky/:id(\\d+)', component: PurchaseOrderEdit, props: true, meta: { title: 'Objednávka', perm: 'purchases.read' } },
    { path: '/objednavky/:id(\\d+)/tlac', component: PurchaseOrderPrint, props: true, meta: { title: 'Objednávka', bare: true, perm: 'purchases.read' } },
    { path: '/prijate', component: PurchaseList, meta: { title: 'Prijaté faktúry', perm: 'purchases.read' } },
    { path: '/vykazy-ju', component: Statements, meta: { title: 'Výkazy jednoduchého účtovníctva', perm: 'ledger.read' } },
    { path: '/pohladavky-zavazky', component: OpenItems, meta: { title: 'Pohľadávky a záväzky', perm: 'ledger.read' } },
    { path: '/dennik', component: JournalBook, meta: { title: 'Peňažný denník', perm: 'ledger.read' } },
    { path: '/sklad', component: StockView, meta: { title: 'Sklad', perm: 'purchases.read' } },
    { path: '/hlavna-kniha', component: LedgerBook, meta: { title: 'Účtovný denník a hlavná kniha', perm: 'ledger.read' } },
    { path: '/hlavna-kniha/poznamky', component: LedgerNotesPrint, meta: { title: 'Poznámky k účtovnej závierke', bare: true, perm: 'ledger.read' } },
    { path: '/uctovy-rozvrh', component: ChartOfAccounts, meta: { title: 'Účtový rozvrh', perm: 'ledger.read' } },
    { path: '/mzdy', component: Payroll, meta: { title: 'Mzdy', perm: 'ledger.read' } },
    { path: '/mzdy/tlac', component: PayrollPrint, meta: { title: 'Výplatné pásky', bare: true, perm: 'ledger.read' } },
    { path: '/dochadzka', component: Attendance, meta: { title: 'Dochádzka', perm: 'ledger.read' } },
    { path: '/dochadzka/vykaz', component: AttendancePrint, meta: { title: 'Výkaz dochádzky', bare: true, perm: 'ledger.read' } },
    { path: '/terminal/:token', component: AttendanceTerminal, props: true, meta: { title: 'Dochádzka', public: true } },
    { path: '/dovolenky', component: PayrollLeave, meta: { title: 'Dovolenky', perm: 'ledger.read' } },
    { path: '/rocne-zuctovanie', component: PayrollSettlement, meta: { title: 'Ročné zúčtovanie', perm: 'ledger.read' } },
    { path: '/rocne-zuctovanie/tlac', component: PayrollSettlementPrint, meta: { title: 'Ročné zúčtovanie', bare: true, perm: 'ledger.read' } },
    { path: '/rocne-zuctovanie/potvrdenie', component: PayrollCertificatePrint, meta: { title: 'Potvrdenie o príjmoch', bare: true, perm: 'ledger.read' } },
    { path: '/zamestnanci', component: Employees, meta: { title: 'Zamestnanci', perm: 'ledger.read' } },
    { path: '/kniha-jazd', component: Logbook, meta: { title: 'Kniha jázd', perm: 'ledger.read' } },
    { path: '/kniha-jazd/:id(\\d+)/tlac', component: LogbookPrint, props: true, meta: { title: 'Kniha jázd', bare: true, perm: 'ledger.read' } },
    { path: '/majetok', component: Assets, meta: { title: 'Majetok', perm: 'ledger.read' } },
    { path: '/majetok/:id(\\d+|novy)', component: Assets, props: true, meta: { title: 'Majetok', perm: 'ledger.read' } },
    { path: '/prijate/nova', component: PurchaseEdit, meta: { title: 'Nová prijatá faktúra', perm: 'purchases.write' } },
    { path: '/prijate/:id(\\d+)', component: PurchaseEdit, props: true, meta: { title: 'Prijatá faktúra', perm: 'purchases.read' } },
    { path: '/adresar', component: Contacts, meta: { title: 'Adresár', perm: 'contacts.read' } },
    { path: '/adresar/:id(\\d+|novy)', component: Contacts, props: true, meta: { title: 'Adresár', perm: 'contacts.read' } },
    { path: '/nastavenia', component: SettingsHub, meta: { title: 'Nastavenia', noCompany: true } },
    {
      path: `/nastavenia/:section(${settingsSections.join('|')})`,
      component: Settings,
      props: true,
      meta: { title: 'Nastavenia', settings: true, perm: 'settings.write' },
    },
    { path: '/pouzivatelia', component: Users, meta: { settings: true, title: 'Používatelia', perm: 'users.manage' } },
    { path: '/ai', component: AiAccess, meta: { settings: true, title: 'Prístup pre AI', noCompany: true } },
    { path: '/kurzy', component: Rates, meta: { settings: true, title: 'Kurzy mien', perm: 'invoices.read' } },
    { path: '/legislativa', component: Legal, meta: { settings: true, title: 'Legislatíva', superAdmin: true, noCompany: true } },
    { path: '/zalohy', component: inBrowser ? BrowserBackups : Backups, meta: { settings: true, title: 'Zálohy', superAdmin: true, noCompany: true } },
    { path: '/pokladna', component: Cash, meta: { title: 'Pokladňa', perm: 'cash.read' } },
    { path: '/pokladna/:id(\\d+)/tlac', component: CashPrint, props: true, meta: { title: 'Pokladničný doklad', bare: true, perm: 'cash.read' } },
    { path: '/banka', component: Bank, meta: { title: 'Banka', perm: 'bank.read' } },
    { path: '/dph', component: VatReturn, props: { tab: 'dph' }, meta: { title: 'Priznanie k DPH', perm: 'vat.read' } },
    { path: '/kontrolny-vykaz', component: VatReturn, props: { tab: 'kv' }, meta: { title: 'Kontrolný výkaz', perm: 'vat.read' } },
    { path: '/dan-z-prijmov', component: TaxReturn, meta: { title: 'Daň z príjmov FO (typ B)', perm: 'ledger.read' } },
    { path: '/dan-z-prijmov-po', component: CorpTax, meta: { title: 'Daň z príjmov právnickej osoby', perm: 'ledger.read' } },
    { path: '/suhrnny-vykaz', component: VatReturn, props: { tab: 'sv' }, meta: { title: 'Súhrnný výkaz', perm: 'vat.read' } },
    { path: '/call-off-stock', component: CallOff, meta: { title: 'Call-off stock', perm: 'vat.read' } },
    { path: '/firmy', component: Companies, meta: { settings: true, title: 'Firmy a domácnosti', superAdmin: true, noCompany: true } },
    { path: '/audit', component: AuditLog, meta: { title: 'Audit', perm: 'audit.read' } },
    ...placeholderRoutes,
    { path: '/:pathMatch(.*)*', redirect: '/prehlad' },
  ],
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} – Fiškus` : 'Fiškus'
})
