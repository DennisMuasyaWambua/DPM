"use client"

import { useEffect, useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
  Activity, ArrowDownLeft, ArrowUpRight, Bell, Building2, CalendarDays, Check, ChevronDown,
  ChevronLeft, ChevronRight, CircleDollarSign, Clock3, Download, FileSpreadsheet, Filter,
  Landmark, LayoutDashboard, LogOut, Menu, MoreHorizontal, Plus, RefreshCw, Search, Settings,
  ShieldCheck, SlidersHorizontal, TrendingUp, Users, Wallet, X, BriefcaseBusiness, BookOpen,
  Layers3, ReceiptText, ChartNoAxesCombined, ArrowRight, LoaderCircle, AlertCircle, CheckCircle2,
  Scale, ClipboardList, LineChart, ArrowRightLeft,
} from "lucide-react"
import { apiRequest, ApiError, DEFAULT_API_BASE_URL, displayValue, getField, normalizeBaseUrl, unwrapCollection } from "@/lib/api/client"

type Module = { id: string; label: string; group: string; icon: typeof Users; list?: string; singular?: string; creates?: string; detail?: string; template?: boolean; upload?: boolean }
const modules: Module[] = [
  { id: "dashboard", label: "Overview", group: "Overview", icon: LayoutDashboard },
  { id: "clients", label: "Clients", group: "Relationship management", icon: Users, list: "/api/getclients", singular: "client", creates: "/api/createclient", detail: "/api/getclient/{id}" },
  { id: "portfolios", label: "Portfolios", group: "Relationship management", icon: BriefcaseBusiness, list: "/api/getportfolios", singular: "portfolio", creates: "/api/createportfolio", detail: "/api/getportfolio/{id}" },
  { id: "fixed-deposits", label: "Fixed deposits", group: "Investment management", icon: Landmark, list: "/api/getfixeddeposits", singular: "fixed deposit", creates: "/api/createfixeddeposit", detail: "/api/getfixeddeposit/{id}" },
  { id: "accruals", label: "Accruals", group: "Investment management", icon: TrendingUp, list: "/api/accruals", singular: "accrual" },
  { id: "payouts", label: "Payouts", group: "Investment management", icon: ArrowUpRight },
  { id: "profit-receipts", label: "Profit receipts", group: "Investment management", icon: ArrowDownLeft },
  { id: "chart-of-accounts", label: "Chart of accounts", group: "Accounting", icon: BookOpen, list: "/api/getchartofaccounts", singular: "account", creates: "/api/createchartofaccount" },
  { id: "journals", label: "Journal entries", group: "Accounting", icon: ReceiptText, list: "/api/journalentries", singular: "journal entry", detail: "/api/journalentries/{id}" },
  { id: "journal-lines", label: "Journal lines", group: "Accounting", icon: Layers3, list: "/api/journallines", singular: "journal line" },
  { id: "funds-split", label: "Client & SIBK funds", group: "Accounting", icon: Scale },
  { id: "balance-sheet", label: "Balance sheet", group: "Accounting", icon: ClipboardList },
  { id: "profit-and-loss", label: "Profit & loss", group: "Accounting", icon: LineChart },
  { id: "cash-flow", label: "Cash flow statement", group: "Accounting", icon: ArrowRightLeft },
  { id: "opening-balances", label: "Opening balances", group: "Accounting", icon: FileSpreadsheet, template: true, upload: true },
  { id: "payables", label: "Payables", group: "Administration", icon: CircleDollarSign },
  { id: "banks", label: "Banks", group: "Administration", icon: Building2, list: "/api/getbanks", singular: "bank", creates: "/api/createbank" },
  { id: "settings", label: "Settings", group: "Administration", icon: Settings },
]

const moduleMeta: Record<string, { description: string; columns: string[]; payload?: Record<string, unknown> }> = {
  clients: { description: "Manage client relationships and contact records.", columns: ["name", "email", "phone", "address", "client_type", "status", "client_id"], payload: { name: "", email: "", phone: "", address: "", client_type: "Corporate" } },
  portfolios: { description: "Review segregated client mandates and investment settings.", columns: ["portfolio_code", "name", "client.name", "custodian_bank.name", "base_currency", "client_share_percentage", "sibk_share_percentage", "status"], payload: { client_id: "", custodian_bank_id: "", portfolio_code: "", name: "", base_currency: "KES", inception_date: "", valuation_frequency: "DAILY", accounting_basis: "IFRS", client_share_percentage: "90", sibk_share_percentage: "10" } },
  "fixed-deposits": { description: "Monitor principal, terms and maturity instructions across deposits.", columns: ["deposit_number", "bank.name", "portfolio.portfolio_code", "currency", "principal_amount", "profit_rate", "profit_basis", "client_share_percentage", "sibk_share_percentage", "placement_date", "maturity_date", "status"], payload: { portfolio_id: "", bank_id: "", deposit_number: "", bank_reference: "", currency: "KES", principal_amount: "", profit_rate: "", profit_basis: "ACT_365", profit_method: "SIMPLE", placement_date: "", maturity_date: "", auto_renewal: false, maturity_instruction: "PAY_TO_CASH", client_share_percentage: "90", sibk_share_percentage: "10" } },
  accruals: { description: "Accrued investment profit is distinct from profit received.", columns: ["fixed_deposit.deposit_number", "fixed_deposit.principal_amount", "fixed_deposit.placement_date", "fixed_deposit.profit_basis", "fixed_deposit.portfolio.portfolio_code", "period_start", "period_end", "accrued_profit", "cumulative_profit", "custody_fee", "fixed_deposit.currency", "status", "received"] },
  "chart-of-accounts": { description: "Accounting classification used by portfolio operations.", columns: ["account_code", "account_name", "description", "account_type", "level", "statement", "normal_balance", "currency"], payload: { account_code: "", account_name: "", description: "", account_type: "ASSET", level: "Account", statement: "BS", normal_balance: "Dr", currency: "KES" } },
  journals: { description: "Read-only accounting journal history from the backend.", columns: ["entry_number", "entry_date", "description", "source_type", "status", "total_debit", "total_credit"] },
  "journal-lines": { description: "Transaction-level debit and credit detail.", columns: ["account.account_code", "account.account_name", "debit", "credit", "currency", "description", "created_at"] },
  banks: { description: "Maintain custodial bank reference information.", columns: ["bank_code", "name", "branch_name", "swift_code", "country_code", "custody_fee_basis", "custody_fee_rate_pct", "email", "phone"], payload: { bank_code: "", name: "", branch_name: "", swift_code: "", country_code: "KE", address: "", email: "", phone: "", custody_fee_basis: "PRINCIPAL", custody_fee_rate_pct: "", custody_fee_excise_duty_pct: "", custody_fee_vat_pct: "" } },
}

const operationFor: Record<string, { path: string; method: string; body?: Record<string, unknown>; label: string; bulk?: boolean }[]> = {
  "fixed-deposits": [
    { path: "/api/fixeddeposits/{id}/accrue", method: "POST", body: { accrual_date: "" }, label: "Run accrual" },
    { path: "/api/fixeddeposits/{id}/payout", method: "POST", label: "Run payout" },
    { path: "/api/fixeddeposits/{id}/profit/receive", method: "POST", body: { received_date: "" }, label: "Receive profit" },
  ],
  accruals: [
    { path: "/api/accruals/run", method: "POST", body: { accrual_date: "" }, label: "Run all accruals", bulk: true },
    { path: "/api/payouts/run", method: "POST", label: "Run all payouts", bulk: true },
  ],
  payouts: [
    { path: "/api/payouts/run", method: "POST", label: "Run all payouts", bulk: true },
  ],
}

function readError(error: unknown) { return error instanceof Error ? error.message : "Something went wrong." }
function getId(record: unknown) {
  if (!record || typeof record !== "object") return ""
  const row = record as Record<string, unknown>
  return String(row.id ?? row.client_id ?? row.portfolio_id ?? row.fixed_deposit_id ?? row.journal_entry_id ?? "")
}
function titleCase(value: string) { return value.replaceAll("-", " ").replace(/\b\w/g, (letter) => letter.toUpperCase()) }
const AMOUNT_COLUMNS = /principal_amount|accrued_profit|cumulative_profit|outstanding|^debit$|^credit$|total_debit|total_credit|\bamount$|total_profit_received|client_share$|sibk_share$/i
function formatAmount(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—"
  const num = typeof value === "number" ? value : parseFloat(String(value))
  if (Number.isNaN(num)) return displayValue(value)
  return num.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
const DATE_COLUMNS = /date|_at$|^period_start$|^period_end$/i
function formatDateDisplay(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—"
  const str = String(value)
  const match = str.match(/^(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2}))?/)
  let year: number, month: number, day: number, hour: number, minute: number
  if (match) {
    year = Number(match[1]); month = Number(match[2]); day = Number(match[3])
    hour = match[4] ? Number(match[4]) : 0; minute = match[5] ? Number(match[5]) : 0
  } else {
    const date = new Date(str)
    if (Number.isNaN(date.getTime())) return displayValue(value)
    year = date.getFullYear(); month = date.getMonth() + 1; day = date.getDate()
    hour = date.getHours(); minute = date.getMinutes()
  }
  const yy = String(year).slice(-2)
  const ampm = hour >= 12 ? "PM" : "AM"
  let hour12 = hour % 12
  if (hour12 === 0) hour12 = 12
  return `${String(day).padStart(2, "0")}-${String(month).padStart(2, "0")}-${yy} ${String(hour12).padStart(2, "0")}:${String(minute).padStart(2, "0")} ${ampm}`
}
function sumAmountByCurrency(rows: unknown[], amountKey: string, currencyPaths: string[]): string {
  const totals = new Map<string, number>()
  for (const row of rows) {
    if (typeof row !== "object" || row === null) continue
    const item = row as Record<string, unknown>
    const amount = item[amountKey]
    if (amount === undefined || amount === null) continue
    const num = typeof amount === "number" ? amount : parseFloat(String(amount))
    if (Number.isNaN(num)) continue
    const currencyValue = currencyPaths.map((path) => getField(item, path)).find((value) => value !== undefined && value !== null && value !== "")
    const currency = displayValue(currencyValue ?? "")
    totals.set(currency, (totals.get(currency) || 0) + num)
  }
  if (totals.size === 0) return "Unavailable"
  return Array.from(totals.entries()).map(([currency, total]) => `${currency} ${formatAmount(total)}`).join(" · ")
}

const SESSION_STORAGE_KEY = "dpms_session"
function readPersistedSession(): { token: string | null; userName: string } {
  if (typeof window === "undefined") return { token: null, userName: "Operations user" }
  try {
    const raw = window.localStorage.getItem(SESSION_STORAGE_KEY)
    if (!raw) return { token: null, userName: "Operations user" }
    const parsed = JSON.parse(raw) as { token?: string; userName?: string }
    return { token: parsed.token || null, userName: parsed.userName || "Operations user" }
  } catch {
    return { token: null, userName: "Operations user" }
  }
}
function writePersistedSession(token: string, userName: string) {
  if (typeof window === "undefined") return
  window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify({ token, userName }))
}
function clearPersistedSession() {
  if (typeof window === "undefined") return
  window.localStorage.removeItem(SESSION_STORAGE_KEY)
}

export function DpmsApp() {
  const queryClient = useQueryClient()
  const [active, setActive] = useState("dashboard")
  const [apiUrl, setApiUrl] = useState(DEFAULT_API_BASE_URL)
  const [token, setToken] = useState<string | null>(null)
  const [userName, setUserName] = useState("Operations user")
  const [authMode, setAuthMode] = useState<"login" | "signup" | null>("login")
  const [previewMode, setPreviewMode] = useState(false)
  const [authEmail, setAuthEmail] = useState("")
  const [authPassword, setAuthPassword] = useState("")
  const [signupName, setSignupName] = useState("")
  const [authError, setAuthError] = useState("")
  const [authNotice, setAuthNotice] = useState("")
  const [search, setSearch] = useState("")
  const [dialog, setDialog] = useState<"create" | "operation" | "detail" | "edit" | null>(null)
  const [selectedOperation, setSelectedOperation] = useState<{ path: string; method: string; body?: Record<string, unknown>; label: string; bulk?: boolean } | null>(null)
  const [selectedId, setSelectedId] = useState("")
  const [detailOverride, setDetailOverride] = useState<{ path: string; sourcePath?: string } | null>(null)
  const [editingRecord, setEditingRecord] = useState<Record<string, unknown> | null>(null)
  const [editingKind, setEditingKind] = useState<"clients" | "portfolios" | "banks" | null>(null)
  const [jsonPayload, setJsonPayload] = useState("{}")
  const [formError, setFormError] = useState("")
  const [operationOutput, setOperationOutput] = useState<unknown>(null)
  const [activeGroups, setActiveGroups] = useState<Record<string, boolean>>({ "Overview": true, "Relationship management": true, "Investment management": true, "Accounting": true, "Administration": true })
  const [mobileNav, setMobileNav] = useState(false)
  const [portfolioDetailId, setPortfolioDetailId] = useState("")

  useEffect(() => {
    const session = readPersistedSession()
    if (session.token) {
      setToken(session.token)
      setUserName(session.userName)
      setAuthMode(null)
    }
  }, [])

  const current = modules.find((item) => item.id === active) || modules[0]
  const meta = moduleMeta[active]
  const listPath = current.list
  const dataQuery = useQuery({
    queryKey: ["api-list", apiUrl, listPath, token],
    queryFn: async () => (await apiRequest(apiUrl, listPath!, {}, token)).data,
    enabled: !!token && !!listPath && active !== "settings" && active !== "accruals",
    retry: false,
  })
  const rows = useMemo(() => unwrapCollection(dataQuery.data), [dataQuery.data])
  const filteredRows = useMemo(() => {
    const term = search.toLowerCase().trim()
    if (!term) return rows
    return rows.filter((item) => JSON.stringify(item).toLowerCase().includes(term))
  }, [rows, search])

  const dashboardQueries = useQuery({
    queryKey: ["dashboard-lists", apiUrl, token],
    queryFn: async () => {
      const endpoints = ["/api/getclients", "/api/getportfolios", "/api/getfixeddeposits", "/api/accruals", "/api/journalentries"]
      const results = await Promise.allSettled(endpoints.map((path) => apiRequest(apiUrl, path, {}, token)))
      return results.map((result) => result.status === "fulfilled" ? unwrapCollection(result.value.data) : null)
    },
    enabled: !!token && active === "dashboard",
    retry: false,
  })
  const dashRows = dashboardQueries.data || []

  useEffect(() => {
    const expired = [dataQuery.error, dashboardQueries.error].some((error) => error instanceof ApiError && error.status === 401)
    if (expired && token) logout()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dataQuery.error, dashboardQueries.error])

  const mutation = useMutation({
    mutationFn: async ({ path, method, body, multipart }: { path: string; method: string; body?: unknown; multipart?: boolean }) => {
      const options: RequestInit = { method }
      if (multipart && body instanceof FormData) options.body = body
      else if (body !== undefined) options.body = JSON.stringify(body)
      return (await apiRequest(apiUrl, path, options, token)).data
    },
    onSuccess: (result) => {
      setOperationOutput(result ?? { message: "The backend accepted the request." })
      setFormError("")
      setDialog(null)
      queryClient.invalidateQueries({ queryKey: ["api-list"] })
      queryClient.invalidateQueries({ queryKey: ["dashboard-lists"] })
      queryClient.invalidateQueries({ queryKey: ["portfolio-detail-page"] })
    },
    onError: (error) => setFormError(readError(error)),
  })
  const authMutation = useMutation({
    mutationFn: async () => {
      const signup = authMode === "signup"
      const body = signup ? { name: signupName, email: authEmail, password: authPassword } : { email: authEmail, password: authPassword }
      return (await apiRequest<Record<string, unknown>>(apiUrl, signup ? "/signup" : "/login", { method: "POST", body: JSON.stringify(body) })).data
    },
    onSuccess: (data) => {
      const record = data && typeof data === "object" ? data : {}
      const bearer = (record as Record<string, unknown>).token
      if (typeof bearer !== "string" || !bearer) {
        if (authMode === "signup") {
          setAuthError("")
          setAuthNotice("Account created. Enter your email and password to sign in.")
          setAuthEmail("")
          setAuthPassword("")
          setSignupName("")
          setAuthMode("login")
        } else {
          setAuthError("Login response did not include a bearer token.")
        }
        return
      }
      setAuthNotice("")
      const resolvedName = String((record as Record<string, unknown>).name || signupName || authEmail.split("@")[0])
      setToken(bearer)
      setUserName(resolvedName)
      writePersistedSession(bearer, resolvedName)
      setAuthError("")
      setAuthPassword("")
      setAuthMode(null)
    },
    onError: (error) => setAuthError(readError(error)),
  })

  function openCreate() {
    if (!token) return
    setJsonPayload(JSON.stringify(meta?.payload || {}, null, 2))
    setFormError("")
    setDialog("create")
  }
  function openOperation(operation: typeof selectedOperation) {
    if (!operation || !token) return
    setSelectedOperation(operation)
    setJsonPayload(JSON.stringify(operation.body || {}, null, 2))
    setFormError("")
    setDialog("operation")
  }
  function navigate(id: string) { setActive(id); setSearch(""); setMobileNav(false); setOperationOutput(null) }
  function openJournalPosting(journalEntryId: string) {
    if (!journalEntryId || !token) return
    setDetailOverride({ path: `/api/journalentries/${encodeURIComponent(journalEntryId)}`, sourcePath: `/api/journalentries/${encodeURIComponent(journalEntryId)}/source` })
    setDialog("detail")
  }
  function openPortfolioDetail(id: string) { setPortfolioDetailId(id); setActive("portfolio-detail"); setMobileNav(false) }
  function openEdit(kind: "clients" | "portfolios" | "banks", id: string, record: Record<string, unknown>) {
    if (!token) return
    setEditingKind(kind)
    setSelectedId(id)
    setEditingRecord(record)
    setFormError("")
    setDialog("edit")
  }
  function submitEditBody(path: string, body: Record<string, unknown>) {
    if (!token) return
    setFormError("")
    mutation.mutate({ path, method: "PUT", body })
  }
  function submitOperationBody(path: string, body: Record<string, unknown>) {
    if (!token) return
    setFormError("")
    mutation.mutate({ path, method: "POST", body })
  }
  function logout() { setToken(null); setPreviewMode(false); setAuthMode("login"); setOperationOutput(null); clearPersistedSession(); queryClient.clear() }
  function enterPreview() { queryClient.clear(); setToken(null); setUserName("Preview guest"); setPreviewMode(true); setAuthMode(null); navigate("dashboard") }
  function exitPreview() { queryClient.clear(); setPreviewMode(false); setAuthMode("login"); setActive("dashboard"); setSearch(""); setOperationOutput(null) }
  function submitPayload(path: string, method = "POST") {
    if (!token) return
    setFormError("")
    try {
      const body = jsonPayload.trim() ? JSON.parse(jsonPayload) : undefined
      mutation.mutate({ path, method, body })
    } catch {
      setFormError("Check the JSON syntax and try again.")
    }
  }
  function submitCreateBody(body: Record<string, unknown>) {
    if (!token) return
    setFormError("")
    mutation.mutate({ path: current.creates || "", method: "POST", body })
  }
  if (authMode) return <AuthScreen authMode={authMode} setAuthMode={(mode) => { setAuthError(""); setAuthNotice(""); setAuthMode(mode) }} authEmail={authEmail} setAuthEmail={setAuthEmail} authPassword={authPassword} setAuthPassword={setAuthPassword} signupName={signupName} setSignupName={setSignupName} error={authError} notice={authNotice} pending={authMutation.isPending} onPreview={enterPreview} onSubmit={() => { setAuthError(""); setAuthNotice(""); if (!authEmail || !authPassword || (authMode === "signup" && !signupName)) { setAuthError("Complete all required fields."); return } authMutation.mutate() }} />

  return (
    <div className="app-frame">
      <aside className={`sidebar ${mobileNav ? "sidebar-open" : ""}`}>
        <div className="brand-lockup"><img src="/salaam-logo.png" alt="Salaam Investment Bank" className="brand-logo" /><button className="mobile-close" onClick={() => setMobileNav(false)} aria-label="Close navigation"><X size={18} /></button></div>
        <div className="workspace-switch"><div className="workspace-symbol">S</div><div className="workspace-copy"><strong>Operations desk</strong><span>Kenya · Institutional</span></div><ChevronDown size={15} /></div>
        <nav className="side-nav" aria-label="Main navigation">
          {Array.from(new Set(modules.map((item) => item.group))).map((group) => (
            <div className="nav-group" key={group}><button className="nav-group-title" onClick={() => setActiveGroups((value) => ({ ...value, [group]: !value[group] }))}>{group}<ChevronDown className={activeGroups[group] ? "" : "chevron-closed"} size={14} /></button>
              {activeGroups[group] && modules.filter((item) => item.group === group).map((item) => { const Icon = item.icon; return <button key={item.id} className={`nav-item ${active === item.id ? "nav-item-active" : ""}`} onClick={() => navigate(item.id)}><Icon size={17} strokeWidth={1.8} /><span>{item.label}</span>{item.id === "accruals" && <span className="nav-dot" />}</button> })}
            </div>
          ))}
        </nav>
        <div className="sidebar-bottom"><div className="security-note"><ShieldCheck size={17} /><div><b>{previewMode ? "Interface preview" : "Secure workspace"}</b><span>{previewMode ? "No sign-in or API needed" : "Session protected"}</span></div></div><button className="nav-item" onClick={() => navigate("settings")}><Settings size={17} /><span>Settings</span></button></div>
      </aside>
      {mobileNav && <button className="mobile-scrim" onClick={() => setMobileNav(false)} aria-label="Close navigation overlay" />}
      <main className="main-shell">
        <header className="topbar"><div className="topbar-left"><button className="mobile-menu" onClick={() => setMobileNav(true)} aria-label="Open navigation"><Menu size={20} /></button><div className="breadcrumb"><span>Workspace</span><ChevronRight size={14} /><strong>{active === "dashboard" ? "Overview" : active === "portfolio-detail" ? "Portfolio details" : current.label}</strong></div></div><div className="topbar-actions"><label className="global-search"><Search size={16} /><input aria-label="Search the current view" placeholder="Search records..." value={search} onChange={(event) => setSearch(event.target.value)} /><kbd>/</kbd></label><button className="icon-button notification-button" aria-label="Notifications"><Bell size={18} /><i /></button><div className="top-divider" /><div className="user-menu"><div className="user-avatar">{userName.slice(0, 1).toUpperCase()}</div><div className="user-copy"><strong>{userName}</strong><span>{previewMode ? "Read-only preview" : "Investment operations"}</span></div><button onClick={previewMode ? exitPreview : logout} className="logout-button" title={previewMode ? "Exit preview" : "Sign out"} aria-label={previewMode ? "Exit preview" : "Sign out"}><LogOut size={17} /></button></div></div></header>
        <div className="page-content">
          {previewMode && <div className="notice-banner preview-mode-banner" role="status"><div className="notice-icon"><ShieldCheck size={18} /></div><div><strong>Read-only screen preview</strong><span>No API URL or sign-in is needed to navigate. Live records and actions require an authenticated backend connection.</span></div><button onClick={exitPreview}>Exit preview <ArrowRight size={15} /></button></div>}
          {active === "dashboard" ? <Dashboard apiConnected={!!token} previewMode={previewMode} queries={dashRows} loading={dashboardQueries.isLoading} error={dashboardQueries.error} onNavigate={navigate} onRefresh={() => { if (token) void dashboardQueries.refetch() }} onOperation={(operation) => openOperation(operation)} /> : active === "settings" ? previewMode ? <PreviewSettings /> : <SettingsPanel apiUrl={apiUrl} setApiUrl={setApiUrl} defaultUrl={DEFAULT_API_BASE_URL} authenticated={!!token} onLogout={logout} /> : active === "opening-balances" ? <OpeningBalancesPage apiUrl={apiUrl} token={token} /> : active === "payouts" || active === "profit-receipts" ? <OperationsPage active={active} apiUrl={apiUrl} token={token} onOperation={openOperation} output={operationOutput} /> : active === "accruals" ? <AccrualsPage apiUrl={apiUrl} token={token} search={search} onOperation={openOperation} output={operationOutput} onOpenPosting={openJournalPosting} /> : active === "payables" ? <PayablesPage apiUrl={apiUrl} token={token} /> :active === "funds-split" ? <FundsSplitPage apiUrl={apiUrl} token={token} search={search} onOpenPosting={openJournalPosting} /> : active === "balance-sheet" ? <BalanceSheetPage apiUrl={apiUrl} token={token} /> : active === "profit-and-loss" ? <ProfitAndLossPage apiUrl={apiUrl} token={token} /> : active === "cash-flow" ? <CashFlowPage apiUrl={apiUrl} token={token} /> : active === "portfolio-detail" ? <PortfolioDetailPage apiUrl={apiUrl} token={token} portfolioId={portfolioDetailId} onBack={() => navigate("portfolios")} onEdit={(record) => openEdit("portfolios", portfolioDetailId, record)} onOpenPosting={openJournalPosting} /> : <section><PageHeader title={current.label} description={meta?.description || `Review ${current.label.toLowerCase()} returned by the connected backend.`} actions={<>{current.creates && <button className="primary-button" onClick={openCreate}><Plus size={16} />New {current.singular}</button>}{operationFor[active]?.map((operation) => <button key={operation.label} className="secondary-button" onClick={() => openOperation(operation)}>{operation.label}</button>)}</>} />
            {operationOutput !== null && <OutputNotice data={operationOutput} />}
            {active === "journal-lines" && filteredRows.length > 0 && <JournalLinesTotals rows={filteredRows} />}
            <section className="data-panel"><div className="panel-toolbar"><div className="panel-title"><strong>{current.label} register</strong><span>{dataQuery.isLoading ? "Loading records" : `${filteredRows.length} records`}</span></div><div className="table-actions"><button className="secondary-button compact" disabled={!token} onClick={() => { if (token) void dataQuery.refetch() }}><RefreshCw size={15} />Refresh</button><button className="secondary-button compact" onClick={() => setSearch("")}><Filter size={15} />Clear filters</button><button className="icon-button subtle"><MoreHorizontal size={18} /></button></div></div>
              {dataQuery.isLoading ? <TableSkeleton /> : dataQuery.error ? <ErrorState message={readError(dataQuery.error)} onRetry={() => dataQuery.refetch()} apiUrl={apiUrl} /> : filteredRows.length ? <DataTable rows={filteredRows} columns={meta?.columns || Object.keys((filteredRows[0] as Record<string, unknown>) || {}).slice(0, 8)} onSelect={(id) => { if (!id) return; if (active === "portfolios") { openPortfolioDetail(id); return } if (active === "clients" || active === "banks") { const record = filteredRows.find((item) => getId(item) === id) as Record<string, unknown> | undefined; if (record) { openEdit(active, id, record); return } } if (active === "journal-lines") { const record = filteredRows.find((item) => getId(item) === id) as Record<string, unknown> | undefined; const journalEntryId = record?.journal_entry_id ? String(record.journal_entry_id) : ""; if (journalEntryId) openJournalPosting(journalEntryId); return } if (current.detail) { setDetailOverride(null); setSelectedId(id); setDialog("detail") } }} footerRow={active === "journal-lines" ? journalLinesFooterRow(filteredRows) : undefined} /> : <EmptyState title={`No ${current.label.toLowerCase()} returned`} description={dataQuery.data ? "The API returned no records matching this view." : "Connect to the backend to load current records. No sample financial data is displayed."} action={current.creates && token ? <button className="secondary-button" onClick={openCreate}><Plus size={15} />Create {current.singular}</button> : undefined} />}
              {filteredRows.length > 0 && <div className="table-footer"><span>Showing {filteredRows.length} of {rows.length} records</span><div><button disabled aria-label="Previous page"><ChevronLeft size={16} /></button><span className="page-current">1</span><button disabled aria-label="Next page"><ChevronRight size={16} /></button></div></div>}
            </section>
          </section>}
        </div>
      </main>
      {dialog && <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) setDialog(null) }}><section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="modal-title"><div className="modal-header"><div><span className="eyebrow">{dialog === "operation" ? "Investment workflow" : dialog === "detail" ? "Record details" : dialog === "edit" ? "Edit record" : "Register"}</span><h2 id="modal-title">{dialog === "create" ? `Create ${current.singular}` : dialog === "detail" ? (detailOverride ? "Journal entry posting" : `${current.singular} details`) : dialog === "edit" ? `Edit ${editingKind === "clients" ? "client" : editingKind === "banks" ? "bank" : "portfolio"}` : selectedOperation?.label}</h2></div><button className="icon-button" onClick={() => setDialog(null)} aria-label="Close dialog"><X size={18} /></button></div>
          {dialog === "detail" ? <DetailPanel apiUrl={apiUrl} token={token} path={detailOverride?.path ?? current.detail!.replace("{id}", encodeURIComponent(selectedId))} sourcePath={detailOverride?.sourcePath ?? (active === "journals" ? `/api/journalentries/${encodeURIComponent(selectedId)}/source` : undefined)} />
            : dialog === "create" && active === "clients" ? <ClientCreateForm pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={submitCreateBody} />
            : dialog === "create" && active === "portfolios" ? <PortfolioCreateForm apiUrl={apiUrl} token={token} pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={submitCreateBody} />
            : dialog === "create" && active === "banks" ? <BankCreateForm pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={submitCreateBody} />
            : dialog === "edit" && editingKind === "clients" ? <ClientEditForm record={editingRecord!} pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={(body) => submitEditBody(`/api/updateclient/${encodeURIComponent(selectedId)}`, body)} />
            : dialog === "edit" && editingKind === "banks" ? <BankEditForm record={editingRecord!} pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={(body) => submitEditBody(`/api/updatebank/${encodeURIComponent(selectedId)}`, body)} />
            : dialog === "edit" && editingKind === "portfolios" ? <PortfolioEditForm apiUrl={apiUrl} token={token} record={editingRecord!} pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={(body) => submitEditBody(`/api/updateportfolio/${encodeURIComponent(selectedId)}`, body)} />
            : dialog === "operation" && selectedOperation?.label === "Run accrual" ? <RunAccrualForm apiUrl={apiUrl} token={token} pending={mutation.isPending} error={formError} onCancel={() => setDialog(null)} onSubmit={submitOperationBody} />
            : <><p className="modal-description">{dialog === "operation" ? selectedOperation?.bulk ? "This affects multiple investments. Review the request carefully before continuing." : "Confirm the operation details before submitting to the backend." : `Submit this request to ${apiUrl}. Only fields accepted by the backend should be included.`}</p>{selectedOperation?.bulk && <div className="warning-strip"><AlertCircle size={17} />Bulk operation. This may process multiple investments.</div>}<label className="field-label">Request body <span className="optional-label">JSON</span><textarea className="json-editor" spellCheck={false} value={jsonPayload} onChange={(event) => setJsonPayload(event.target.value)} /></label>{dialog === "operation" && <label className="field-label">{selectedOperation?.path.includes("{id}") ? "Fixed deposit ID" : "Operation date"}<input value={selectedOperation?.path.includes("{id}") ? selectedId : undefined} onChange={(event) => setSelectedId(event.target.value)} placeholder={selectedOperation?.path.includes("{id}") ? "Enter fixed deposit ID" : "DD-MM-YYYY"} /></label>}{formError && <ErrorNotice message={formError} />}<div className="modal-footer"><button className="secondary-button" onClick={() => setDialog(null)}>Cancel</button><button className="primary-button" disabled={mutation.isPending} onClick={() => { if (dialog === "create") submitPayload(current.creates || ""); else { const operation = selectedOperation!; const path = operation.path.includes("{id}") ? operation.path.replace("{id}", encodeURIComponent(selectedId)) : operation.path; if (path.includes("{id}")) { setFormError("Enter an identifier before submitting."); return } if (operation.body && !operation.path.includes("{id}") && jsonPayload === JSON.stringify(operation.body, null, 2) && operation.body.accrual_date === "") { setFormError("Enter the operation date before submitting."); return } submitPayload(path, operation.method) } }}>{mutation.isPending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{mutation.isPending ? "Processing" : dialog === "create" ? "Submit registration" : "Confirm operation"}</button></div></>}
        </section></div>}
    </div>
  )
}

function AuthScreen(props: { authMode: "login" | "signup"; setAuthMode: (mode: "login" | "signup") => void; authEmail: string; setAuthEmail: (value: string) => void; authPassword: string; setAuthPassword: (value: string) => void; signupName: string; setSignupName: (value: string) => void; error: string; notice: string; pending: boolean; onPreview: () => void; onSubmit: () => void }) {
  return <main className="auth-screen"><div className="auth-brand"><img src="/salaam-logo.png" alt="Salaam Investment Bank" className="brand-logo" /></div><div className="auth-layout"><section className="auth-intro"><div className="eyebrow">PORTFOLIO OPERATIONS PLATFORM</div><h1>Clarity in every<br />investment decision.</h1><p>A dedicated workspace for investment operations, portfolio accounting and client stewardship.</p><div className="auth-proof"><div><ShieldCheck size={17} />Institutional-grade operations</div><div><Activity size={17} />Live data from your API</div></div></section><form className="auth-card" onSubmit={(event) => { event.preventDefault(); props.onSubmit() }}><div className="auth-card-heading"><span className="eyebrow">SECURE ACCESS</span><h2>{props.authMode === "login" ? "Welcome back" : "Create your account"}</h2><p>{props.authMode === "login" ? "Sign in to your operations workspace." : "Register with the connected service."}</p></div>{props.authMode === "signup" && <label className="field-label">Full name<input autoComplete="name" value={props.signupName} onChange={(event) => props.setSignupName(event.target.value)} placeholder="Jane Doe" /></label>}<label className="field-label">Work email<input type="email" autoComplete="email" value={props.authEmail} onChange={(event) => props.setAuthEmail(event.target.value)} placeholder="name@company.com" required /></label><label className="field-label">Password<input type="password" autoComplete={props.authMode === "login" ? "current-password" : "new-password"} value={props.authPassword} onChange={(event) => props.setAuthPassword(event.target.value)} placeholder="Enter password" required /></label>{props.notice && <div className="notice-banner" role="status"><div className="notice-icon"><CheckCircle2 size={18} /></div><div><strong>{props.notice}</strong></div></div>}{props.error && <ErrorNotice message={props.error} />}<button className="primary-button auth-submit" type="submit" disabled={props.pending}>{props.pending ? <LoaderCircle className="spin" size={16} /> : <ArrowRight size={16} />}{props.pending ? "Please wait" : props.authMode === "login" ? "Sign in" : "Create account"}</button><div className="auth-switch">{props.authMode === "login" ? "New to the platform?" : "Already registered?"}<button type="button" onClick={() => props.setAuthMode(props.authMode === "login" ? "signup" : "login")}>{props.authMode === "login" ? "Create account" : "Sign in"}</button></div><button className="secondary-button auth-preview-button" type="button" onClick={props.onPreview}>Browse screens in preview</button><p className="auth-preview-copy">No API URL or sign-in needed to explore the read-only interface.</p></form></div><footer className="auth-footer">© 2026 Salaam Investment Management <span>·</span> Authorized users only</footer></main>
}

function Dashboard({ apiConnected, previewMode, queries, loading, error, onNavigate, onRefresh, onOperation }: { apiConnected: boolean; previewMode: boolean; queries: (unknown[] | null)[]; loading: boolean; error: Error | null; onNavigate: (id: string) => void; onRefresh: () => void; onOperation: (operation: typeof operationFor.accruals[number]) => void }) {
  const [clients, portfolios, deposits, accruals, journals] = queries
  const depositRows = deposits || []
  const accrualRows = accruals || []
  const portfolioRows = portfolios || []
  const totalPrincipal = sumAmountByCurrency(depositRows, "principal_amount", ["currency"])
  const totalAccrued = sumAmountByCurrency(accrualRows, "accrued_profit", ["fixed_deposit.currency", "currency"])
  const metrics = [
    { label: "Total clients", value: clients ? String(clients.length) : "Unavailable", icon: Users, note: clients ? "From client register" : "API data unavailable" },
    { label: "Active portfolios", value: portfolios ? String(portfolios.length) : "Unavailable", icon: BriefcaseBusiness, note: portfolios ? "From portfolio register" : "API data unavailable" },
    { label: "Fixed deposit principal", value: totalPrincipal, icon: Wallet, note: depositRows.length ? "Sum of every fixed deposit's principal" : "No deposit amount available" },
    { label: "Accrued profit", value: totalAccrued, icon: TrendingUp, note: accrualRows.length ? "Sum of every accrual recorded" : "No accrual amount available" },
  ]
  return <section><div className="dashboard-heading"><div><div className="eyebrow">MONDAY, DECEMBER 14, 2026</div><h1>Good morning.</h1><p>Here is your investment operations overview.</p></div><div className="heading-actions"><span className={`connection-pill ${apiConnected ? "is-connected" : ""}`}><i />{apiConnected ? "API connected" : previewMode ? "Preview mode" : "Sign in to connect API"}</span><button className="secondary-button" disabled={!apiConnected} onClick={onRefresh}><RefreshCw size={15} />Refresh data</button></div></div>
    {!apiConnected && !previewMode && <div className="notice-banner"><div className="notice-icon"><AlertCircle size={18} /></div><div><strong>Connect to your backend to load live data</strong><span>Use your configured API URL and sign in. The dashboard never substitutes sample financial figures.</span></div><button onClick={() => onNavigate("settings")}>API settings <ArrowRight size={15} /></button></div>}
    {error && <ErrorNotice message={`Some dashboard sources could not be loaded: ${readError(error)}`} />}
    <div className="metrics-grid">{metrics.map((metric) => { const Icon = metric.icon; return <article className="metric-card" key={metric.label}><div className="metric-top"><span>{metric.label}</span><div className="metric-icon"><Icon size={17} /></div></div><strong className={metric.value === "Unavailable" ? "metric-unavailable" : ""}>{loading ? "Loading…" : metric.value}</strong><span className="metric-note">{metric.note}</span></article> })}</div>
    <div className="dashboard-grid"><section className="data-panel wide-panel"><div className="panel-toolbar"><div className="panel-title"><strong>Fixed deposit maturity</strong><span>Upcoming maturities from API records</span></div><button className="text-link" onClick={() => onNavigate("fixed-deposits")}>View deposits <ArrowRight size={15} /></button></div>{depositRows.length ? <MaturityList rows={depositRows} /> : <EmptyState title="Maturity schedule unavailable" description={previewMode ? "Live maturity data appears after connecting a backend and signing in." : loading ? "Loading fixed deposit records." : "The backend did not return fixed deposits for this view."} />}</section><section className="data-panel activity-panel"><div className="panel-toolbar"><div className="panel-title"><strong>Operations</strong><span>Available workflows</span></div><Activity size={17} /></div><div className="quick-actions"><button onClick={() => onNavigate("clients")}><span><Users size={17} /></span><div><b>Client register</b><small>Review client records</small></div><ChevronRight size={16} /></button><button onClick={() => onNavigate("fixed-deposits")}><span><Landmark size={17} /></span><div><b>Fixed deposits</b><small>Track placements and maturity</small></div><ChevronRight size={16} /></button><button disabled={previewMode} onClick={() => onOperation(operationFor.accruals[0])}><span><TrendingUp size={17} /></span><div><b>Run accruals</b><small>Process all eligible deposits</small></div><ChevronRight size={16} /></button><button onClick={() => onNavigate("journals")}><span><ReceiptText size={17} /></span><div><b>Journal entries</b><small>Review accounting activity</small></div><ChevronRight size={16} /></button></div></section></div>
    <div className="dashboard-grid lower-grid"><section className="data-panel"><div className="panel-toolbar"><div className="panel-title"><strong>Profit accruals</strong><span>Accrued profit is not the same as received profit</span></div><button className="text-link" onClick={() => onNavigate("accruals")}>View history <ArrowRight size={15} /></button></div>{accrualRows.length ? <DataTable rows={accrualRows.slice(0, 5)} columns={moduleMeta.accruals.columns.slice(0, 5)} compact /> : <EmptyState title="No accrual history available" description="Accrual totals are shown only when returned by the backend." />}</section><section className="data-panel"><div className="panel-toolbar"><div className="panel-title"><strong>Accounting activity</strong><span>Recent journal entries</span></div><button className="text-link" onClick={() => onNavigate("journals")}>View journals <ArrowRight size={15} /></button></div>{journals?.length ? <DataTable rows={journals.slice(0, 5)} columns={moduleMeta.journals.columns.slice(0, 4)} compact /> : <EmptyState title="Journal activity unavailable" description="No journal entries were returned by the API." />}</section></div>
  </section>
}

function PageHeader({ title, description, actions }: { title: string; description: string; actions?: React.ReactNode }) { return <div className="page-heading"><div><div className="eyebrow">INVESTMENT OPERATIONS</div><h1>{title}</h1><p>{description}</p></div><div className="heading-actions">{actions}</div></div> }
function journalLinesFooterRow(rows: unknown[]): Record<string, React.ReactNode> {
  const totalDebit = rows.reduce((sum: number, item) => sum + toNumber(getField(item, "debit")), 0)
  const totalCredit = rows.reduce((sum: number, item) => sum + toNumber(getField(item, "credit")), 0)
  return { "account.account_name": "Total", debit: totalDebit.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }), credit: totalCredit.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }) }
}
function JournalLinesTotals({ rows }: { rows: unknown[] }) {
  const totalDebit = rows.reduce((sum: number, item) => sum + toNumber(getField(item, "debit")), 0)
  const totalCredit = rows.reduce((sum: number, item) => sum + toNumber(getField(item, "credit")), 0)
  const balanced = Math.abs(totalDebit - totalCredit) < 0.01
  const currency = String(getField(rows[0], "currency") || "")
  return <div className="notice-banner" style={{ marginBottom: 14, background: balanced ? undefined : "#fbefef", borderColor: balanced ? undefined : "#f1d8d8" }}>
    <div className="notice-icon" style={!balanced ? { background: "#f6dede", color: "#a34848" } : undefined}>{balanced ? <CheckCircle2 size={18} /> : <AlertCircle size={18} />}</div>
    <div><strong>{balanced ? "Debits and credits balance" : "Debits and credits do not match"}</strong><span>Total debit {formatMoney(totalDebit, currency)} · Total credit {formatMoney(totalCredit, currency)}</span></div>
  </div>
}
function DataTable({ rows, columns, onSelect, compact = false, renderActions, footerRow }: { rows: unknown[]; columns: string[]; onSelect?: (id: string) => void; compact?: boolean; renderActions?: (row: unknown) => React.ReactNode; footerRow?: Record<string, React.ReactNode> }) {
  return <div className={`table-scroll ${compact ? "table-compact" : ""}`}><table><thead><tr>{columns.map((column) => <th key={column}>{titleCase(column.split(".").pop() || column)}</th>)}{onSelect && <th aria-label="Actions" />}{renderActions && <th aria-label="Actions" />}</tr></thead><tbody>{rows.map((item, index) => { const id = getId(item); return <tr key={id || index} onClick={() => onSelect?.(id)} className={onSelect ? "clickable-row" : ""}>{columns.map((column) => { const value = getField(item, column); const isAmount = AMOUNT_COLUMNS.test(column); const isDate = DATE_COLUMNS.test(column); return <td key={column}>{column.toLowerCase().includes("status") ? <span className={`status-chip ${String(value || "").toLowerCase() === "active" ? "status-active" : ""}`}>{displayValue(value)}</span> : isAmount ? <span title={formatAmount(value)}>{formatAmount(value)}</span> : isDate ? <span title={formatDateDisplay(value)}>{formatDateDisplay(value)}</span> : <span title={displayValue(value)}>{displayValue(value)}</span>}</td> })}{onSelect && <td><button className="row-action" onClick={(event) => { event.stopPropagation(); onSelect(id) }} aria-label="View details"><ArrowRight size={15} /></button></td>}{renderActions && <td onClick={(event) => event.stopPropagation()}>{renderActions(item)}</td>}</tr> })}</tbody>{footerRow && <tfoot><tr className="table-totals-row">{columns.map((column) => <td key={column}>{footerRow[column] ?? ""}</td>)}{onSelect && <td />}{renderActions && <td />}</tr></tfoot>}</table></div>
}
function MaturityList({ rows }: { rows: unknown[] }) {
  const sorted = [...rows].sort((left, right) => String((left as Record<string, unknown>)?.maturity_date || "").localeCompare(String((right as Record<string, unknown>)?.maturity_date || ""))).slice(0, 5)
  return <div className="maturity-list">{sorted.map((item, index) => { const row = item as Record<string, unknown>; return <div className="maturity-row" key={getId(item) || index}><div className="maturity-symbol"><CalendarDays size={17} /></div><div className="maturity-info"><strong>{displayValue(row.deposit_number || "Fixed deposit")}</strong><span>{displayValue(getField(row, "bank.name") || "Bank unavailable")} · {displayValue(getField(row, "portfolio.portfolio_code") || "Portfolio unavailable")}</span></div><div className="maturity-date"><b>{formatDateDisplay(row.maturity_date)}</b><span>{displayValue(row.currency)} {formatAmount(row.principal_amount)}</span></div><span className="status-chip">{displayValue(row.status || "Status unavailable")}</span></div> })}</div>
}
function PreviewSettings() { return <section><PageHeader title="Settings" description="Settings aren’t needed for interface preview." /><div className="settings-card"><div className="settings-card-head"><div className="settings-card-icon"><ShieldCheck size={18} /></div><div><h2>Read-only preview</h2><p>You can browse all screens without configuring an API URL or signing in.</p></div></div><div className="settings-info"><AlertCircle size={16} /><span>Live records and backend actions become available after connecting an API and signing in. Preview mode uses no sample financial data.</span></div></div></section> }
function SettingsPanel({ apiUrl, setApiUrl, defaultUrl, authenticated, onLogout }: { apiUrl: string; setApiUrl: (value: string) => void; defaultUrl: string; authenticated: boolean; onLogout: () => void }) {
  const [draft, setDraft] = useState(apiUrl)
  const [saved, setSaved] = useState(false)
  const [clearLoading, setClearLoading] = useState(false)
  const [clearError, setClearError] = useState("")

  async function clearAccountingData() {
    if (!window.confirm("This will permanently delete all journal entries, journal lines, accruals, and fixed deposit transactions. This cannot be undone. Continue?")) return
    setClearLoading(true)
    setClearError("")
    try {
      const response = await fetch(`${normalizeBaseUrl(apiUrl)}/admin/clear-accounting`, {
        method: "POST",
        headers: { Authorization: `Bearer ${localStorage.getItem(SESSION_STORAGE_KEY) ? JSON.parse(localStorage.getItem(SESSION_STORAGE_KEY) as string).token : ""}` }
      })
      if (!response.ok) throw new Error(`Failed to clear data (${response.status})`)
      setSaved(true)
    } catch (error) {
      setClearError(readError(error))
    } finally {
      setClearLoading(false)
    }
  }

  return <section><PageHeader title="Settings" description="Configure the service connection for this workspace." /><div className="settings-grid"><section className="settings-card"><div className="settings-card-head"><div className="settings-card-icon"><Settings size={18} /></div><div><h2>Backend connection</h2><p>Choose which REST API this frontend should use.</p></div></div><label className="field-label">API base URL<input value={draft} onChange={(event) => { setDraft(event.target.value); setSaved(false) }} placeholder="https://api.yourdomain.com" /><span className="field-hint">Current default from <code>NEXT_PUBLIC_API_BASE_URL</code>: {defaultUrl}</span></label><div className="api-presets"><button className="preset-option" onClick={() => { setDraft("http://localhost:8000"); setSaved(false) }}><span className={draft === "http://localhost:8000" ? "radio-dot selected" : "radio-dot"} /><span><b>Local development</b><small>http://localhost:8000</small></span></button><button className="preset-option" onClick={() => { setDraft(""); setSaved(false) }}><span className={draft === "" ? "radio-dot selected" : "radio-dot"} /><span><b>Hosted backend</b><small>Enter your production API URL</small></span></button></div><div className="settings-actions"><button className="primary-button" onClick={() => { setApiUrl(normalizeBaseUrl(draft) || defaultUrl); setSaved(true) }}><Check size={16} />Apply API URL</button>{saved && <span className="saved-indicator"><CheckCircle2 size={15} />Connection updated for this session</span>}</div></section><section className="settings-card"><div className="settings-card-head"><div className="settings-card-icon"><ShieldCheck size={18} /></div><div><h2>Authentication</h2><p>Bearer token session for the current browser tab.</p></div></div><div className="setting-row"><div><b>Session status</b><span>{authenticated ? "Authenticated with backend" : "Not signed in"}</span></div><span className={`status-chip ${authenticated ? "status-active" : ""}`}>{authenticated ? "Active" : "Signed out"}</span></div><div className="setting-row"><div><b>Token storage</b><span>In-memory only; cleared when you sign out or reload.</span></div><ShieldCheck size={17} /></div>{authenticated && <button className="secondary-button" onClick={onLogout}><LogOut size={15} />Sign out</button>}<div className="settings-info"><AlertCircle size={16} /><span>Use an HTTPS URL for hosted environments. API requests attach the bearer token and never log credentials.</span></div></section><section className="settings-card"><div className="settings-card-head"><div className="settings-card-icon"><AlertCircle size={18} /></div><div><h2>Maintenance</h2><p>Administrative cleanup operations.</p></div></div><button className="secondary-button" disabled={!authenticated || clearLoading} onClick={clearAccountingData}>{clearLoading ? <LoaderCircle className="spin" size={16} /> : <X size={15} />}Clear accounting data</button>{clearError && <ErrorNotice message={clearError} />}<div className="settings-info"><AlertCircle size={16} /><span>Permanently removes all journal entries, accruals, and fixed deposit transactions. Use with caution.</span></div></section></div></section>
}
function OperationsPage({ active, apiUrl, token, onOperation, output }: { active: string; apiUrl: string; token: string | null; onOperation: (operation: typeof operationFor.accruals[number]) => void; output: unknown }) {
  const options = operationFor[active] || []
  const [depositId, setDepositId] = useState("")
  const [date, setDate] = useState("")
  const depositsQuery = useQuery({ queryKey: ["fixed-deposits-for-operation", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getfixeddeposits", {}, token)).data, enabled: !!token, retry: false })
  const deposits = unwrapCollection(depositsQuery.data)
  const isReceipt = active === "profit-receipts"
  const isPayouts = active === "payouts"
  return <section><PageHeader title={isReceipt ? "Profit receipts" : isPayouts ? "Payouts" : "Accruals"} description={isReceipt ? "Record profit received from a fixed deposit. This is separate from accrual and payout operations." : isPayouts ? "Process payouts for a selected deposit or run the supported bulk operation." : "Review accrued profit and run individual or bulk accrual operations."} />{output !== null && <OutputNotice data={output} />}<div className="operations-grid"><section className="workflow-card"><div className="panel-title"><strong>{isReceipt ? "Receive profit" : isPayouts ? "Run payout" : "Run accrual"}</strong><span>Submit an operation to the connected backend</span></div><label className="field-label">Fixed deposit<select value={depositId} disabled={!token} onChange={(event) => setDepositId(event.target.value)}><option value="">Select fixed deposit</option>{deposits.map((item, index) => <option key={getId(item) || index} value={getId(item)}>{displayValue((item as Record<string, unknown>).deposit_number || (item as Record<string, unknown>).name || getId(item) || `Record ${index + 1}`)}</option>)}</select></label><label className="field-label">{isReceipt ? "Received date" : "Operation date"}<input type="date" value={date} disabled={!token} onChange={(event) => setDate(event.target.value)} /></label>{depositsQuery.error && <ErrorNotice message={readError(depositsQuery.error)} />}<div className="operation-confirm"><ShieldCheck size={16} /><span>The operation is confirmed before it is sent. Results are displayed from the actual API response.</span></div><button className="primary-button" disabled={!token || !depositId || (!isPayouts && !date)} onClick={() => { const operation = isReceipt ? { path: `/api/fixeddeposits/${encodeURIComponent(depositId)}/profit/receive`, method: "POST", body: { received_date: date.split("-").reverse().join("-") }, label: "Receive profit" } : isPayouts ? { path: `/api/fixeddeposits/${encodeURIComponent(depositId)}/payout`, method: "POST", label: "Run payout" } : { path: `/api/fixeddeposits/${encodeURIComponent(depositId)}/accrue`, method: "POST", body: { accrual_date: date.split("-").reverse().join("-") }, label: "Run accrual" }; onOperation(operation) }}>{isReceipt ? <ArrowDownLeft size={16} /> : <Check size={16} />}{isReceipt ? "Review receipt" : isPayouts ? "Review payout" : "Review accrual"}</button>{options.filter((operation) => operation.bulk).map((operation) => <button className="secondary-button" key={operation.label} disabled={!token} onClick={() => onOperation(operation)}>{operation.label}</button>)}</section><section className="workflow-card"><div className="panel-title"><strong>Operation controls</strong><span>Only documented routes are enabled</span></div><div className="control-list"><div><span className="control-icon"><Clock3 size={17} /></span><div><b>Accrual history</b><small>List all accrual records returned by the API</small></div><ArrowRight size={15} /></div><div><span className="control-icon"><CircleDollarSign size={17} /></span><div><b>Profit received</b><small>Not calculated from accruals or payouts</small></div><ArrowRight size={15} /></div><div><span className="control-icon"><ShieldCheck size={17} /></span><div><b>Confirmation required</b><small>Bulk operations always require review</small></div><ArrowRight size={15} /></div></div><p className="disclaimer">No outstanding balance is shown unless it can be derived reliably from the backend response.</p></section></div></section>
}
const DEPOSIT_ACCRUAL_COLUMNS = ["accrual_date", "period_start", "period_end", "day_count", "accrued_profit", "custody_fee", "cumulative_profit", "status", "received"]
function withReceivedFlag(rows: unknown[]) {
  return rows.map((item) => {
    const row = (item && typeof item === "object" ? item : {}) as Record<string, unknown>
    const received = String(row.status || "").toUpperCase() === "POSTED" ? "Yes" : "No"
    return { ...row, received }
  })
}
function AccrualsPage({ apiUrl, token, search, onOperation, output, onOpenPosting }: { apiUrl: string; token: string | null; search: string; onOperation: (operation: typeof operationFor.accruals[number]) => void; output: unknown; onOpenPosting: (journalEntryId: string) => void }) {
  const queryClient = useQueryClient()
  const [scope, setScope] = useState<"all" | "deposit">("all")
  const [depositId, setDepositId] = useState("")
  const [receivingDepositId, setReceivingDepositId] = useState<string | null>(null)
  const [receiveDate, setReceiveDate] = useState(todayISODate())
  const [scheduleDepositId, setScheduleDepositId] = useState<string | null>(null)
  const [scheduleDepositLabel, setScheduleDepositLabel] = useState("")
  const [selectedMonthIds, setSelectedMonthIds] = useState<Set<string>>(new Set())
  const [receiveMonthDate, setReceiveMonthDate] = useState(todayISODate())
  const [receiveBreakdown, setReceiveBreakdown] = useState<Record<string, unknown> | null>(null)
  const [receiveMonthlyBreakdown, setReceiveMonthlyBreakdown] = useState<Record<string, unknown> | null>(null)
  const [startDate, setStartDate] = useState("")
  const [endDate, setEndDate] = useState("")
  const periodParams = [startDate ? `start_date=${encodeURIComponent(toDMY(startDate))}` : "", endDate ? `end_date=${encodeURIComponent(toDMY(endDate))}` : ""].filter(Boolean).join("&")
  const depositsQuery = useQuery({ queryKey: ["fixed-deposits-for-accruals", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getfixeddeposits", {}, token)).data, enabled: !!token, retry: false })
  const deposits = unwrapCollection(depositsQuery.data)
  const accrualsQuery = useQuery({
    queryKey: ["accruals-page", apiUrl, token, scope, depositId, periodParams],
    queryFn: async () => (await apiRequest(apiUrl, `${scope === "deposit" ? `/api/fixeddeposits/${encodeURIComponent(depositId)}/accruals` : "/api/accruals"}?${periodParams}`, {}, token)).data,
    enabled: !!token && (scope === "all" || !!depositId),
    retry: false,
  })
  const rawRows = unwrapCollection(accrualsQuery.data)
  const rows = useMemo(() => withReceivedFlag(rawRows), [rawRows])
  const filteredRows = useMemo(() => {
    const term = search.toLowerCase().trim()
    if (!term) return rows
    return rows.filter((item) => JSON.stringify(item).toLowerCase().includes(term))
  }, [rows, search])
  const columns = scope === "deposit" ? DEPOSIT_ACCRUAL_COLUMNS : moduleMeta.accruals.columns

  const scheduleQuery = useQuery({
    queryKey: ["accrual-schedule", apiUrl, token, scheduleDepositId],
    queryFn: async () => (await apiRequest(apiUrl, `/api/fixeddeposits/${encodeURIComponent(scheduleDepositId || "")}/schedule`, {}, token)).data,
    enabled: !!token && !!scheduleDepositId,
    retry: false,
  })
  const scheduleRows = useMemo(() => {
    const payload = scheduleQuery.data as Record<string, unknown> | undefined
    const months = (payload?.schedule as Record<string, unknown>[] | null | undefined) || []
    return months.map((month) => ({ ...month, id: String(month.period) }))
  }, [scheduleQuery.data])

  const receiveMutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, `/api/fixeddeposits/${encodeURIComponent(receivingDepositId || "")}/profit/receive`, { method: "POST", body: JSON.stringify({ received_date: toDMY(receiveDate) }) }, token)).data,
    onSuccess: (data) => {
      setReceiveBreakdown((data as Record<string, unknown>)?.breakdown as Record<string, unknown> || null)
      queryClient.invalidateQueries({ queryKey: ["accruals-page"] })
    },
  })

  const receiveMonthlyMutation = useMutation({
    mutationFn: async () => {
      const accrualIds = Array.from(selectedMonthIds)
      return (await apiRequest(apiUrl, `/api/fixeddeposits/${encodeURIComponent(scheduleDepositId || "")}/profit/receive-monthly`, { method: "POST", body: JSON.stringify({ accrual_ids: accrualIds, received_date: toDMY(receiveMonthDate) }) }, token)).data
    },
    onSuccess: (data) => {
      setSelectedMonthIds(new Set())
      setReceiveMonthlyBreakdown((data as Record<string, unknown>)?.breakdown as Record<string, unknown> || null)
      queryClient.invalidateQueries({ queryKey: ["accrual-schedule", apiUrl, token, scheduleDepositId] })
      queryClient.invalidateQueries({ queryKey: ["accruals-page"] })
    },
  })

  function renderReceiveAction(item: unknown) {
    const status = String(getField(item, "status") || "").toUpperCase()
    const rowDepositId = scope === "deposit" ? depositId : String(getField(item, "fixed_deposit_id") || "")
    if (status === "POSTED" || !rowDepositId) return null
    return <button className="secondary-button compact" onClick={() => { setReceivingDepositId(rowDepositId); setReceiveDate(todayISODate()); setReceiveBreakdown(null) }}><ArrowDownLeft size={13} />Receive</button>
  }
  function handleSelectAccrual(id: string) {
    const record = filteredRows.find((item) => getId(item) === id) as Record<string, unknown> | undefined
    if (!record) return
    const rowDepositId = scope === "deposit" ? depositId : String(getField(record, "fixed_deposit_id") || "")
    if (!rowDepositId) return
    const depositRecord = scope === "deposit"
      ? deposits.find((item) => getId(item) === depositId) as Record<string, unknown> | undefined
      : (getField(record, "fixed_deposit") as Record<string, unknown> | undefined)
    setScheduleDepositLabel(String(depositRecord?.deposit_number || rowDepositId))
    setScheduleDepositId(rowDepositId)
    setReceiveMonthlyBreakdown(null)
  }
  function handleSelectScheduleRow(id: string) {
    const record = scheduleRows.find((item) => getId(item) === id) as Record<string, unknown> | undefined
    const journalEntryId = record?.journal_entry_id ? String(record.journal_entry_id) : ""
    if (journalEntryId) onOpenPosting(journalEntryId)
  }

  return <section><PageHeader title="Accruals" description="Review accrued investment profit, either across all deposits or for a single one. Accrued profit is distinct from profit received. Accruals are calculated and posted on a monthly basis." actions={<>{operationFor.accruals.map((operation) => <button key={operation.label} className="secondary-button" disabled={!token} onClick={() => onOperation(operation)}>{operation.label}</button>)}</>} />
    {output !== null && <OutputNotice data={output} />}
    <div className="workflow-card" style={{ marginBottom: 14 }}>
      <div className="panel-title"><strong>Scope</strong><span>Choose which accrual history to view</span></div>
      <div className="api-presets">
        <button className="preset-option" onClick={() => setScope("all")}><span className={scope === "all" ? "radio-dot selected" : "radio-dot"} /><span><b>All accruals</b><small>Across every fixed deposit</small></span></button>
        <button className="preset-option" onClick={() => setScope("deposit")}><span className={scope === "deposit" ? "radio-dot selected" : "radio-dot"} /><span><b>This deposit</b><small>Accrual history for one fixed deposit</small></span></button>
      </div>
      {scope === "deposit" && <label className="field-label" style={{ marginTop: 12 }}>Fixed deposit<select value={depositId} disabled={!token} onChange={(event) => setDepositId(event.target.value)}><option value="">Select fixed deposit</option>{deposits.map((item, index) => <option key={getId(item) || index} value={getId(item)}>{displayValue((item as Record<string, unknown>).deposit_number || getId(item) || `Record ${index + 1}`)}</option>)}</select></label>}
    </div>
    <div className="workflow-card" style={{ marginBottom: 14 }}>
      <div className="panel-title"><strong>Period</strong><span>Showing all accrual history by default — narrow it down with a start and/or end date</span></div>
      <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, maxWidth: "none" }}>
        <label className="field-label" style={{ minWidth: 160 }}>Start date<input type="date" value={startDate} disabled={!token} onChange={(event) => setStartDate(event.target.value)} /></label>
        <label className="field-label" style={{ minWidth: 160 }}>End date<input type="date" value={endDate} disabled={!token} onChange={(event) => setEndDate(event.target.value)} /></label>
      </div>
    </div>
    <section className="data-panel">
      <div className="panel-toolbar"><div className="panel-title"><strong>Accrual register</strong><span>{accrualsQuery.isLoading ? "Loading records" : `${filteredRows.length} of ${rows.length} records`}{(startDate || endDate) ? ` · ${startDate || "the beginning"} to ${endDate || "now"}` : " · all history"}</span></div><button className="secondary-button compact" disabled={!token} onClick={() => { if (token) void accrualsQuery.refetch() }}><RefreshCw size={15} />Refresh</button></div>
      {scope === "deposit" && !depositId ? <EmptyState title="Select a fixed deposit" description="Choose a fixed deposit above to view its accrual history." /> : accrualsQuery.isLoading ? <TableSkeleton /> : accrualsQuery.error ? <ErrorState message={readError(accrualsQuery.error)} onRetry={() => accrualsQuery.refetch()} apiUrl={apiUrl} /> : filteredRows.length ? <DataTable rows={filteredRows} columns={columns} onSelect={handleSelectAccrual} renderActions={renderReceiveAction} /> : <EmptyState title="No accruals returned" description={rows.length ? "No accruals match your search or period." : "The API returned no accrual records matching this view."} />}
    </section>
    {receivingDepositId && <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget && !receiveMutation.isPending) { setReceivingDepositId(null); setReceiveBreakdown(null) } }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="receive-modal-title">
        <div className="modal-header"><div><span className="eyebrow">Investment workflow</span><h2 id="receive-modal-title">Receive profit</h2></div><button className="icon-button" onClick={() => { setReceivingDepositId(null); setReceiveBreakdown(null) }} aria-label="Close dialog"><X size={18} /></button></div>
        {receiveBreakdown ? <>
          <p className="modal-description">Profit receipt recorded. Here's how it splits for the whole deposit's unpaid history received just now:</p>
          <div className="metrics-grid">
            <article className="metric-card"><div className="metric-top"><span>Gross received</span></div><strong>{formatAmount(receiveBreakdown.gross_amount)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>Client share</span></div><strong>{formatAmount(receiveBreakdown.client_share)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>SIBK share</span></div><strong>{formatAmount(receiveBreakdown.sibk_share)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>Custody fee (billed, same months)</span></div><strong>{formatAmount(receiveBreakdown.custody_fee)}</strong></article>
          </div>
          <div className="modal-footer"><button className="primary-button" onClick={() => { setReceivingDepositId(null); setReceiveBreakdown(null) }}><Check size={16} />Done</button></div>
        </> : <>
          <p className="modal-description">Record that accrued profit for this deposit was received, and on what date.</p>
          <label className="field-label">Received date<input type="date" value={receiveDate} onChange={(event) => setReceiveDate(event.target.value)} /></label>
          {receiveMutation.error && <ErrorNotice message={readError(receiveMutation.error)} />}
          <div className="modal-footer"><button className="secondary-button" onClick={() => setReceivingDepositId(null)} disabled={receiveMutation.isPending}>Cancel</button><button className="primary-button" disabled={receiveMutation.isPending} onClick={() => receiveMutation.mutate()}>{receiveMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}{receiveMutation.isPending ? "Processing" : "Confirm receipt"}</button></div>
        </>}
      </section>
    </div>}
    {scheduleDepositId && <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) setScheduleDepositId(null) }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="schedule-modal-title">
        <div className="modal-header"><div><span className="eyebrow">Accrual schedule</span><h2 id="schedule-modal-title">Monthly accrual schedule — {scheduleDepositLabel}</h2></div><button className="icon-button" onClick={() => setScheduleDepositId(null)} aria-label="Close dialog"><X size={18} /></button></div>
        <p className="modal-description">Select months to receive profit for, or click a posted row to see the posting behind it.</p>
        {receiveMonthlyBreakdown && <div className="output-notice" style={{ marginBottom: 12 }}>
          <div><CheckCircle2 size={18} /><strong>Profit receipt recorded for the selected month(s)</strong></div>
          <div className="metrics-grid" style={{ marginTop: 8 }}>
            <article className="metric-card"><div className="metric-top"><span>Gross received</span></div><strong>{formatAmount(receiveMonthlyBreakdown.gross_amount)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>Client share</span></div><strong>{formatAmount(receiveMonthlyBreakdown.client_share)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>SIBK share</span></div><strong>{formatAmount(receiveMonthlyBreakdown.sibk_share)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>Custody fee (billed, same months)</span></div><strong>{formatAmount(receiveMonthlyBreakdown.custody_fee)}</strong></article>
          </div>
        </div>}
        {scheduleQuery.isLoading ? <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading accrual schedule…</div>
          : scheduleQuery.error ? <ErrorNotice message={readError(scheduleQuery.error)} />
          : scheduleRows.length ? <>
            <div style={{ maxHeight: "300px", overflowY: "auto" }}>
              <table style={{ width: "100%", borderCollapse: "collapse" }}>
                <thead><tr style={{ borderBottom: "1px solid #ccc", textAlign: "left" }}><th style={{ padding: "8px" }}>Select</th><th style={{ padding: "8px" }}>Month</th><th style={{ padding: "8px" }}>Accrued profit</th><th style={{ padding: "8px" }}>Custody fee</th><th style={{ padding: "8px" }}>Status</th></tr></thead>
                <tbody>
                  {scheduleRows.map((month: any) => {
                    const isUnpaid = !Boolean(getField(month, "posted"))
                    const monthId = String(month.id || "")
                    const isSelected = selectedMonthIds.has(monthId)
                    const custodyFee = Number(getField(month, "custody_fee_total") || 0)
                    return (
                      <tr key={monthId} style={{ borderBottom: "1px solid #eee", cursor: isUnpaid ? "pointer" : "default", backgroundColor: isSelected ? "#f0f8ff" : "transparent" }} onClick={() => { if (isUnpaid) setSelectedMonthIds(prev => { const next = new Set(prev); if (next.has(monthId)) next.delete(monthId); else next.add(monthId); return next }) }}>
                        <td style={{ padding: "8px", textAlign: "center" }}><input type="checkbox" checked={isSelected} disabled={!isUnpaid} onChange={() => {}} /></td>
                        <td style={{ padding: "8px" }}>{String(getField(month, "label") || monthId)}</td>
                        <td style={{ padding: "8px" }}>{formatAmount(Number(getField(month, "accrued_profit") || 0))}</td>
                        <td style={{ padding: "8px" }}>{custodyFee > 0 ? formatAmount(custodyFee) : "—"}</td>
                        <td style={{ padding: "8px" }}>{Boolean(getField(month, "posted")) ? "✓ Received" : "○ Pending"}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
            {selectedMonthIds.size > 0 && <>
              <label className="field-label" style={{ marginTop: "12px" }}>Receive date<input type="date" value={receiveMonthDate} onChange={(event) => setReceiveMonthDate(event.target.value)} /></label>
              {receiveMonthlyMutation.error && <ErrorNotice message={readError(receiveMonthlyMutation.error)} />}
            </>}
            <div className="modal-footer"><button className="secondary-button" onClick={() => setScheduleDepositId(null)}>Close</button><button className="primary-button" disabled={selectedMonthIds.size === 0 || receiveMonthlyMutation.isPending} onClick={() => receiveMonthlyMutation.mutate()}>{receiveMonthlyMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}{receiveMonthlyMutation.isPending ? "Processing" : `Receive ${selectedMonthIds.size} month(s)`}</button></div>
          </> : <EmptyState title="No accrual schedule" description="This deposit has no term to schedule (check its placement and maturity dates)." />}
      </section>
    </div>}
  </section>
}
function OpeningBalancesPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const [portfolioId, setPortfolioId] = useState("")
  const [file, setFile] = useState<File | null>(null)
  const [linesFile, setLinesFile] = useState<File | null>(null)
  const [depositsError, setDepositsError] = useState("")
  const [linesError, setLinesError] = useState("")
  const [uploadOutput, setUploadOutput] = useState<unknown>(null)
  const [linesUploadOutput, setLinesUploadOutput] = useState<unknown>(null)

  const portfolioPickerQuery = useQuery({ queryKey: ["portfolios-for-picker", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getportfolios", {}, token)).data, enabled: !!token, retry: false })
  const portfolioOptions = useMemo(() => unwrapCollection(portfolioPickerQuery.data), [portfolioPickerQuery.data])

  async function downloadTemplateFrom(path: string, fallbackName: string) {
    if (!token) return
    try {
      const response = await fetch(`${normalizeBaseUrl(apiUrl)}${path}`, { headers: token ? { Authorization: `Bearer ${token}` } : {} })
      if (!response.ok) throw new Error(`Template request failed (${response.status}).`)
      const blob = await response.blob()
      const disposition = response.headers.get("content-disposition") || ""
      const filename = disposition.match(/filename\*?=(?:UTF-8''|\")?([^;\"]+)/i)?.[1] || fallbackName
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement("a")
      anchor.href = url
      anchor.download = decodeURIComponent(filename.replaceAll('"', ""))
      anchor.click()
      URL.revokeObjectURL(url)
    } catch (error) { setDepositsError(readError(error)) }
  }
  function downloadTemplate() { void downloadTemplateFrom("/api/openingbalances/template", "opening-balances-template") }
  function downloadLinesTemplate() { void downloadTemplateFrom("/api/openingbalancelines/template", "opening-balance-lines-template") }

  const previewMutation = useMutation({
    mutationFn: async () => {
      const body = new FormData()
      body.append("file", file!)
      return (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/openingbalances/preview`, { method: "POST", body }, token)).data
    },
    onError: (error) => setDepositsError(readError(error)),
    onSuccess: () => setDepositsError(""),
  })
  const uploadMutation = useMutation({
    mutationFn: async () => {
      const body = new FormData()
      body.append("file", file!)
      return (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/openingbalances`, { method: "POST", body }, token)).data
    },
    onSuccess: (result) => { setUploadOutput(result); setDepositsError("") },
    onError: (error) => setDepositsError(readError(error)),
  })
  const previewLinesMutation = useMutation({
    mutationFn: async () => {
      const body = new FormData()
      body.append("file", linesFile!)
      return (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/openingbalancelines/preview`, { method: "POST", body }, token)).data
    },
    onError: (error) => setLinesError(readError(error)),
    onSuccess: () => setLinesError(""),
  })
  const uploadLinesMutation = useMutation({
    mutationFn: async () => {
      const body = new FormData()
      body.append("file", linesFile!)
      return (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/openingbalancelines`, { method: "POST", body }, token)).data
    },
    onSuccess: (result) => { setLinesUploadOutput(result); setLinesError("") },
    onError: (error) => setLinesError(readError(error)),
  })

  const preview = previewMutation.data as Record<string, unknown> | undefined
  const previewRows = (preview?.rows as Record<string, unknown>[] | null | undefined) || []
  const linesPreview = previewLinesMutation.data as Record<string, unknown> | undefined
  const linesPreviewRows = (linesPreview?.rows as Record<string, unknown>[] | null | undefined) || []

  return <section>
    <PageHeader title="Opening balances" description="Import existing investment records using the backend-provided template." />
    <div className="workflow-card">
      <div className="panel-title"><strong>Fixed deposit placements</strong><span>Bulk-create historical fixed deposit placements for a portfolio from an uploaded template</span></div>
      <div className="workflow-steps"><span className="step-active">1 <b>Select portfolio</b></span><span>2 <b>Download template</b></span><span>3 <b>Preview &amp; upload</b></span></div>
      <div className="workflow-form">
        <label className="field-label">Portfolio<select value={portfolioId} disabled={!token} onChange={(event) => { setPortfolioId(event.target.value); previewMutation.reset() }}><option value="">Select portfolio</option>{portfolioOptions.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.portfolio_code)} — {displayValue(row.name)}</option> })}</select>{portfolioPickerQuery.error && <span className="field-hint">Could not load portfolios: {readError(portfolioPickerQuery.error)}</span>}</label>
        <button className="secondary-button" disabled={!token} onClick={downloadTemplate}><Download size={16} />Download template</button>
        <label className="file-drop"><FileSpreadsheet size={22} /><strong>{file ? file.name : "Choose completed template"}</strong><span>{file ? `${(file.size / 1024).toFixed(1)} KB` : "Excel or CSV file provided by your backend"}</span><input type="file" accept=".xlsx,.csv" disabled={!token} onChange={(event) => { setFile(event.target.files?.[0] || null); previewMutation.reset(); setUploadOutput(null) }} /></label>
        <div className="table-actions">
          <button className="secondary-button" disabled={!token || !portfolioId || !file || previewMutation.isPending} onClick={() => previewMutation.mutate()}>{previewMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <Search size={16} />}Preview</button>
          <button className="primary-button" disabled={!token || !portfolioId || !file || uploadMutation.isPending} onClick={() => uploadMutation.mutate()}>{uploadMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowRight size={16} />}Confirm upload</button>
        </div>
      </div>
      {depositsError && <ErrorNotice message={depositsError} />}
      {preview && <OpeningBalancesPreviewTable preview={preview} rows={previewRows} />}
      {uploadOutput !== null && <OutputNotice data={uploadOutput} />}
    </div>
    <div className="workflow-card" style={{ marginTop: 16 }}>
      <div className="panel-title"><strong>Opening balance lines (cutover)</strong><span>Post a portfolio's opening trial balance — profit already earned on holdings (not yet received) and its custody cash balance — as a single balanced journal entry</span></div>
      <div className="workflow-form">
        <button className="secondary-button" disabled={!token} onClick={downloadLinesTemplate}><Download size={16} />Download lines template</button>
        <label className="file-drop"><FileSpreadsheet size={22} /><strong>{linesFile ? linesFile.name : "Choose completed lines file"}</strong><span>{linesFile ? `${(linesFile.size / 1024).toFixed(1)} KB` : "CSV or XLSX: account_code, holding_id, currency, debit, credit, description"}</span><input type="file" accept=".xlsx,.csv" disabled={!token} onChange={(event) => { setLinesFile(event.target.files?.[0] || null); previewLinesMutation.reset(); setLinesUploadOutput(null) }} /></label>
        <div className="table-actions">
          <button className="secondary-button" disabled={!token || !portfolioId || !linesFile || previewLinesMutation.isPending} onClick={() => previewLinesMutation.mutate()}>{previewLinesMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <Search size={16} />}Preview</button>
          <button className="primary-button" disabled={!token || !portfolioId || !linesFile || uploadLinesMutation.isPending} onClick={() => uploadLinesMutation.mutate()}>{uploadLinesMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowRight size={16} />}Post opening balance lines</button>
        </div>
      </div>
      {linesError && <ErrorNotice message={linesError} />}
      {linesPreview && <OpeningBalanceLinesPreviewTable preview={linesPreview} rows={linesPreviewRows} />}
      {linesUploadOutput !== null && <OutputNotice data={linesUploadOutput} />}
    </div>
  </section>
}
function OpeningBalancesPreviewTable({ preview, rows }: { preview: Record<string, unknown>; rows: Record<string, unknown>[] }) {
  const headers = (preview.headers as string[] | undefined) || []
  return <div className="data-panel" style={{ marginTop: 14 }}>
    <div className="panel-toolbar"><div className="panel-title"><strong>Preview</strong><span>{String(preview.valid_count ?? 0)} valid · {String(preview.invalid_count ?? 0)} invalid{Number(preview.skipped_count) > 0 ? ` · ${preview.skipped_count} skipped (example row)` : ""}</span></div></div>
    {Number(preview.invalid_count) > 0 && <div className="warning-strip" style={{ margin: "0 16px 12px" }}><AlertCircle size={17} />Rows with errors will be skipped if you upload now — fix them in the file and preview again.</div>}
    {rows.length ? <div className="table-scroll"><table><thead><tr><th>Row</th>{headers.map((header) => <th key={header}>{header}</th>)}<th>Result</th></tr></thead><tbody>
      {rows.map((row, index) => {
        const cells = (row.cells as string[] | undefined) || []
        const valid = row.valid === true
        return <tr key={index} style={!valid ? { background: "#fdf1f1" } : undefined}>
          <td>{String(row.row_number)}</td>
          {headers.map((header, col) => <td key={header}>{cells[col] ?? ""}</td>)}
          <td>{valid ? <span style={{ color: "#2d766b" }}>Expected profit {formatAmount(row.expected_profit)} · matures to {formatAmount(row.expected_maturity_amount)}</span> : <span style={{ color: "#c0392b" }}>{String(row.error)}</span>}</td>
        </tr>
      })}
    </tbody></table></div> : <EmptyState title="No rows found" description="No data rows were found in the uploaded file." />}
  </div>
}
function OpeningBalanceLinesPreviewTable({ preview, rows }: { preview: Record<string, unknown>; rows: Record<string, unknown>[] }) {
  const headers = (preview.headers as string[] | undefined) || []
  const balances = preview.balances === true
  return <div className="data-panel" style={{ marginTop: 14 }}>
    <div className="panel-toolbar"><div className="panel-title"><strong>Preview</strong><span>{String(preview.valid_count ?? 0)} valid · {String(preview.invalid_count ?? 0)} invalid · total debit {formatAmount(preview.total_debit)} · total credit {formatAmount(preview.total_credit)}</span></div></div>
    {!balances && <div className="warning-strip" style={{ margin: "0 16px 12px" }}><AlertCircle size={17} />{Number(preview.invalid_count) > 0 ? "Fix the invalid rows below before uploading." : "Debits and credits don't balance — this file will be rejected on upload."}</div>}
    {rows.length ? <div className="table-scroll"><table><thead><tr><th>Row</th>{headers.map((header) => <th key={header}>{titleCase(header)}</th>)}<th>Result</th></tr></thead><tbody>
      {rows.map((row, index) => {
        const cells = (row.cells as string[] | undefined) || []
        const valid = row.valid === true
        return <tr key={index} style={!valid ? { background: "#fdf1f1" } : undefined}>
          <td>{String(row.row_number)}</td>
          {headers.map((header, col) => <td key={header}>{cells[col] ?? ""}</td>)}
          <td>{valid ? <span style={{ color: "#2d766b" }}>{String(row.account_name)}</span> : <span style={{ color: "#c0392b" }}>{String(row.error)}</span>}</td>
        </tr>
      })}
    </tbody></table></div> : <EmptyState title="No rows found" description="No data rows were found in the uploaded file." />}
  </div>
}
function PayablesPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const queryClient = useQueryClient()
  const [portfolioId, setPortfolioId] = useState("")
  const [selectedFeeIds, setSelectedFeeIds] = useState<Set<string>>(new Set())
  const [settlementDate, setSettlementDate] = useState(todayISODate())

  const portfoliosQuery = useQuery({ queryKey: ["portfolios-for-payables", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getportfolios", {}, token)).data, enabled: !!token, retry: false })
  const portfolioOptions = unwrapCollection(portfoliosQuery.data)

  const payablesQuery = useQuery({
    queryKey: ["portfolio-payables", apiUrl, token, portfolioId],
    queryFn: async () => (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/payables`, {}, token)).data,
    enabled: !!token && !!portfolioId,
    retry: false,
  })
  const payables = (payablesQuery.data as Record<string, unknown> | undefined)?.payables as Record<string, unknown> | undefined
  const outstandingFees = ((payables?.custody_fees as Record<string, unknown>[] | null | undefined) || [])
  const sibkOutstanding = ((payables?.sibk_share as Record<string, unknown>[] | null | undefined) || [])
  const clientOutstanding = ((payables?.client_share as Record<string, unknown>[] | null | undefined) || [])

  const allPayablesQuery = useQuery({
    queryKey: ["all-payables", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/payables", {}, token)).data,
    enabled: !!token && !portfolioId,
    retry: false,
  })
  const allPayablesRows = ((allPayablesQuery.data as Record<string, unknown> | undefined)?.portfolios as Record<string, unknown>[] | null | undefined) || []

  function invalidatePayables() {
    queryClient.invalidateQueries({ queryKey: ["portfolio-payables", apiUrl, token, portfolioId] })
    queryClient.invalidateQueries({ queryKey: ["all-payables", apiUrl, token] })
  }

  const payCustodyFeesMutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/custody-fees/pay`, { method: "POST", body: JSON.stringify({ fee_ids: Array.from(selectedFeeIds), payment_date: toDMY(settlementDate) }) }, token)).data,
    onSuccess: () => { setSelectedFeeIds(new Set()); invalidatePayables() },
  })
  const claimSIBKMutation = useMutation({
    mutationFn: async (currency: string) => (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/sibk-share/claim`, { method: "POST", body: JSON.stringify({ currency, date: toDMY(settlementDate) }) }, token)).data,
    onSuccess: invalidatePayables,
  })
  const payoutClientMutation = useMutation({
    mutationFn: async (currency: string) => (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/client-share/payout`, { method: "POST", body: JSON.stringify({ currency, date: toDMY(settlementDate) }) }, token)).data,
    onSuccess: invalidatePayables,
  })

  return <section><PageHeader title="Payables" description="Pay the custodian, claim SIBK's management-fee share, or pay out the client's undistributed profit." />
    <div className="workflow-card" style={{ marginBottom: 14 }}>
      <label className="field-label">Portfolio<select value={portfolioId} onChange={(event) => setPortfolioId(event.target.value)} disabled={!token || portfoliosQuery.isLoading}>
        <option value="">All portfolios</option>
        {portfolioOptions.map((item) => { const id = getId(item); const code = String(getField(item, "portfolio_code") || ""); const name = String(getField(item, "name") || ""); return <option key={id} value={id}>{code ? `${code} — ${name}` : name || id}</option> })}
      </select></label>
      <p className="modal-description" style={{ marginTop: 6 }}>Showing all portfolios by default. Select one to settle its outstanding payables.</p>
    </div>
    {!portfolioId && <section className="data-panel" style={{ marginBottom: 14 }}>
      <div className="panel-toolbar"><div className="panel-title"><strong>Outstanding payables — all portfolios</strong><span>{allPayablesQuery.isLoading ? "Loading" : "Select a portfolio above to pay, claim, or distribute any of these"}</span></div><button className="secondary-button compact" disabled={!token} onClick={() => { if (token) void allPayablesQuery.refetch() }}><RefreshCw size={15} />Refresh</button></div>
      {allPayablesQuery.isLoading ? <TableSkeleton /> : allPayablesQuery.error ? <ErrorState message={readError(allPayablesQuery.error)} onRetry={() => allPayablesQuery.refetch()} apiUrl={apiUrl} /> : allPayablesRows.length ? <div className="table-scroll"><table><thead><tr><th>Portfolio</th><th>Client</th><th>Custody fees</th><th>SIBK share</th><th>Client share</th></tr></thead><tbody>
        {allPayablesRows.map((row) => {
          const payablesRow = row.payables as Record<string, unknown> | undefined
          const custody = ((payablesRow?.custody_fees as Record<string, unknown>[] | null | undefined) || [])
          const sibk = ((payablesRow?.sibk_share as Record<string, unknown>[] | null | undefined) || [])
          const clientShare = ((payablesRow?.client_share as Record<string, unknown>[] | null | undefined) || [])
          const sumBy = (rows: Record<string, unknown>[], key: string) => { const byCurrency = new Map<string, number>(); rows.forEach((r) => { const c = String(r.currency || ""); byCurrency.set(c, (byCurrency.get(c) || 0) + (parseFloat(String(r[key] ?? 0)) || 0)) }); return Array.from(byCurrency.entries()).map(([c, v]) => `${c} ${formatAmount(v)}`).join(" · ") || "—" }
          return <tr key={String(row.portfolio_id)} style={{ cursor: "pointer" }} onClick={() => setPortfolioId(String(row.portfolio_id))}>
            <td>{displayValue(row.portfolio_code)} — {displayValue(row.portfolio_name)}</td>
            <td>{displayValue(row.client_name)}</td>
            <td>{sumBy(custody, "total_fee")}</td>
            <td>{sumBy(sibk, "balance")}</td>
            <td>{sumBy(clientShare, "balance")}</td>
          </tr>
        })}
      </tbody></table></div> : <EmptyState title="Nothing outstanding" description="No portfolio currently has an unpaid custody fee, SIBK share, or client share." />}
    </section>}
    {portfolioId && <section className="data-panel" style={{ marginBottom: 14 }}>
      <div className="panel-toolbar"><div className="panel-title"><strong>Outstanding payables</strong><span>{payablesQuery.isLoading ? "Loading" : "Pay the custodian, claim SIBK's share, or pay out the client's share"}</span></div><button className="secondary-button compact" disabled={!token} onClick={() => { if (token) void payablesQuery.refetch() }}><RefreshCw size={15} />Refresh</button></div>
      {payablesQuery.isLoading ? <TableSkeleton /> : payablesQuery.error ? <ErrorState message={readError(payablesQuery.error)} onRetry={() => payablesQuery.refetch()} apiUrl={apiUrl} /> : <>
        <label className="field-label" style={{ maxWidth: 220 }}>Settlement date<input type="date" value={settlementDate} onChange={(event) => setSettlementDate(event.target.value)} /></label>

        <div className="panel-title" style={{ marginTop: 14 }}><strong>Custody fees owed to the bank</strong></div>
        {outstandingFees.length ? <>
          <div className="table-scroll"><table><thead><tr><th aria-label="Select" /><th>Deposit</th><th>Bank</th><th>Period</th><th>Currency</th><th>Fee</th></tr></thead><tbody>
            {outstandingFees.map((fee) => {
              const id = String(fee.id || "")
              const checked = selectedFeeIds.has(id)
              return <tr key={id}>
                <td><input type="checkbox" checked={checked} onChange={() => setSelectedFeeIds((prev) => { const next = new Set(prev); if (next.has(id)) next.delete(id); else next.add(id); return next })} /></td>
                <td>{displayValue(fee.deposit_number)}</td>
                <td>{displayValue(fee.bank_name)}</td>
                <td>{formatDateDisplay(fee.period_start)} – {formatDateDisplay(fee.period_end)}</td>
                <td>{displayValue(fee.currency)}</td>
                <td>{formatAmount(fee.total_fee)}</td>
              </tr>
            })}
          </tbody></table></div>
          {payCustodyFeesMutation.error && <ErrorNotice message={readError(payCustodyFeesMutation.error)} />}
          <button className="primary-button" style={{ marginTop: 10 }} disabled={selectedFeeIds.size === 0 || payCustodyFeesMutation.isPending} onClick={() => payCustodyFeesMutation.mutate()}>{payCustodyFeesMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}{payCustodyFeesMutation.isPending ? "Processing" : `Pay ${selectedFeeIds.size} selected fee(s)`}</button>
        </> : <EmptyState title="No outstanding custody fees" description="Every billed custody fee for this portfolio has already been paid." />}

        <div className="panel-title" style={{ marginTop: 20 }}><strong>Claim SIBK's management-fee share</strong></div>
        {sibkOutstanding.length ? <div className="metrics-grid">{sibkOutstanding.map((row) => <article className="metric-card" key={String(row.currency)}>
          <div className="metric-top"><span>{displayValue(row.currency)} outstanding</span></div>
          <strong>{formatAmount(row.balance)}</strong>
          <button className="secondary-button compact" style={{ marginTop: 8 }} disabled={claimSIBKMutation.isPending} onClick={() => claimSIBKMutation.mutate(String(row.currency))}>{claimSIBKMutation.isPending ? <LoaderCircle className="spin" size={13} /> : <ArrowDownLeft size={13} />}Claim</button>
        </article>)}</div> : <EmptyState title="Nothing to claim" description="SIBK has no outstanding management-fee share for this portfolio." />}
        {claimSIBKMutation.error && <ErrorNotice message={readError(claimSIBKMutation.error)} />}

        <div className="panel-title" style={{ marginTop: 20 }}><strong>Pay out the client's share</strong></div>
        {clientOutstanding.length ? <div className="metrics-grid">{clientOutstanding.map((row) => <article className="metric-card" key={String(row.currency)}>
          <div className="metric-top"><span>{displayValue(row.currency)} outstanding</span></div>
          <strong>{formatAmount(row.balance)}</strong>
          <button className="secondary-button compact" style={{ marginTop: 8 }} disabled={payoutClientMutation.isPending} onClick={() => payoutClientMutation.mutate(String(row.currency))}>{payoutClientMutation.isPending ? <LoaderCircle className="spin" size={13} /> : <ArrowDownLeft size={13} />}Pay out</button>
        </article>)}</div> : <EmptyState title="Nothing to pay out" description="The client has no undistributed profit share for this portfolio." />}
        {payoutClientMutation.error && <ErrorNotice message={readError(payoutClientMutation.error)} />}
      </>}
    </section>}
  </section>
}
function ClientCreateForm({ pending, error, onCancel, onSubmit }: { pending: boolean; error: string; onCancel: () => void; onSubmit: (body: Record<string, unknown>) => void }) {
  const [form, setForm] = useState({ name: "", email: "", phone: "", address: "", client_type: "Individual" })
  const [localError, setLocalError] = useState("")
  function submit() {
    if (!form.name || !form.email) { setLocalError("Name and email are required."); return }
    setLocalError("")
    onSubmit({ name: form.name, email: form.email, phone: form.phone, address: form.address, client_type: form.client_type })
  }
  return <>
    <p className="modal-description">Register a new client. Fields marked required must be completed before submitting.</p>
    <label className="field-label">Name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="e.g. Acme Holdings" /></label>
    <label className="field-label">Email<input type="email" value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} placeholder="name@example.com" /></label>
    <label className="field-label">Phone<input value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} placeholder="+254700000000" /></label>
    <label className="field-label">Address<input value={form.address} onChange={(event) => setForm({ ...form, address: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Client type<select value={form.client_type} onChange={(event) => setForm({ ...form, client_type: event.target.value })}><option value="Individual">Individual</option><option value="Corporate">Corporate</option></select></label>
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Submitting" : "Create client"}</button></div>
  </>
}
function PortfolioCreateForm({ apiUrl, token, pending, error, onCancel, onSubmit }: { apiUrl: string; token: string | null; pending: boolean; error: string; onCancel: () => void; onSubmit: (body: Record<string, unknown>) => void }) {
  const [form, setForm] = useState({ client_id: "", custodian_bank_id: "", portfolio_code: "", name: "", base_currency: "KES", inception_date: "", valuation_frequency: "DAILY", accounting_basis: "IFRS", client_share_percentage: "90", sibk_share_percentage: "10" })
  const [localError, setLocalError] = useState("")
  const clientsQuery = useQuery({ queryKey: ["clients-for-portfolio-form", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getclients", {}, token)).data, enabled: !!token, retry: false })
  const banksQuery = useQuery({ queryKey: ["banks-for-portfolio-form", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getbanks", {}, token)).data, enabled: !!token, retry: false })
  const clients = unwrapCollection(clientsQuery.data)
  const banks = unwrapCollection(banksQuery.data)

  function submit() {
    if (!form.client_id || !form.custodian_bank_id || !form.portfolio_code || !form.name || !form.inception_date) { setLocalError("Client, custodian bank, portfolio code, name, and inception date are required."); return }
    const clientShare = Number(form.client_share_percentage)
    const sibkShare = Number(form.sibk_share_percentage)
    if (Number.isNaN(clientShare) || Number.isNaN(sibkShare) || clientShare + sibkShare !== 100) { setLocalError("Client share and SIBK share must be numbers that sum to 100."); return }
    setLocalError("")
    onSubmit({ client_id: form.client_id, custodian_bank_id: form.custodian_bank_id, portfolio_code: form.portfolio_code, name: form.name, base_currency: form.base_currency, inception_date: form.inception_date, valuation_frequency: form.valuation_frequency, accounting_basis: form.accounting_basis, client_share_percentage: form.client_share_percentage, sibk_share_percentage: form.sibk_share_percentage })
  }
  return <>
    <p className="modal-description">Create a portfolio under a client. Fields marked required must be completed before submitting.</p>
    <label className="field-label">Client<select value={form.client_id} onChange={(event) => setForm({ ...form, client_id: event.target.value })}><option value="">Select client</option>{clients.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.client_id || ""); return <option key={id || index} value={id}>{displayValue(row.name) || id}</option> })}</select></label>
    <label className="field-label">Custodian bank<select value={form.custodian_bank_id} onChange={(event) => setForm({ ...form, custodian_bank_id: event.target.value })}><option value="">Select bank</option>{banks.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.name) || id}</option> })}</select></label>
    <label className="field-label">Portfolio code<input value={form.portfolio_code} onChange={(event) => setForm({ ...form, portfolio_code: event.target.value })} placeholder="e.g. PORT-0001" /></label>
    <label className="field-label">Name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="e.g. Acme Discretionary Portfolio" /></label>
    <label className="field-label">Base currency<input value={form.base_currency} onChange={(event) => setForm({ ...form, base_currency: event.target.value })} placeholder="KES" /></label>
    <label className="field-label">Inception date<input type="date" value={form.inception_date} onChange={(event) => setForm({ ...form, inception_date: event.target.value })} /></label>
    <label className="field-label">Valuation frequency<select value={form.valuation_frequency} onChange={(event) => setForm({ ...form, valuation_frequency: event.target.value })}><option value="DAILY">Daily</option><option value="WEEKLY">Weekly</option><option value="MONTHLY">Monthly</option></select></label>
    <label className="field-label">Accounting basis<input value={form.accounting_basis} onChange={(event) => setForm({ ...form, accounting_basis: event.target.value })} placeholder="IFRS" /></label>
    <label className="field-label">Client share (%)<input value={form.client_share_percentage} onChange={(event) => setForm({ ...form, client_share_percentage: event.target.value })} placeholder="90" /></label>
    <label className="field-label">SIBK share (%)<input value={form.sibk_share_percentage} onChange={(event) => setForm({ ...form, sibk_share_percentage: event.target.value })} placeholder="10" /></label>
    {(clientsQuery.error || banksQuery.error) && <ErrorNotice message="Could not load clients or banks for the dropdowns." />}
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Submitting" : "Create portfolio"}</button></div>
  </>
}
function BankCreateForm({ pending, error, onCancel, onSubmit }: { pending: boolean; error: string; onCancel: () => void; onSubmit: (body: Record<string, unknown>) => void }) {
  const [form, setForm] = useState({ bank_code: "", name: "", branch_name: "", swift_code: "", country_code: "KE", address: "", email: "", phone: "", custody_fee_basis: "PRINCIPAL", custody_fee_rate_pct: "", custody_fee_excise_duty_pct: "", custody_fee_vat_pct: "" })
  const [localError, setLocalError] = useState("")
  function submit() {
    if (!form.bank_code || !form.name) { setLocalError("Bank code and name are required."); return }
    setLocalError("")
    onSubmit({ bank_code: form.bank_code, name: form.name, branch_name: form.branch_name, swift_code: form.swift_code, country_code: form.country_code, address: form.address, email: form.email, phone: form.phone, custody_fee_basis: form.custody_fee_basis, custody_fee_rate_pct: form.custody_fee_rate_pct, custody_fee_excise_duty_pct: form.custody_fee_excise_duty_pct, custody_fee_vat_pct: form.custody_fee_vat_pct })
  }
  return <>
    <p className="modal-description">Register a new custodial bank. Fields marked required must be completed before submitting.</p>
    <label className="field-label">Bank code<input value={form.bank_code} onChange={(event) => setForm({ ...form, bank_code: event.target.value })} placeholder="e.g. KCB001" /></label>
    <label className="field-label">Name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="e.g. Kenya Commercial Bank" /></label>
    <label className="field-label">Branch name<input value={form.branch_name} onChange={(event) => setForm({ ...form, branch_name: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Swift code<input value={form.swift_code} onChange={(event) => setForm({ ...form, swift_code: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Country code<input value={form.country_code} onChange={(event) => setForm({ ...form, country_code: event.target.value })} placeholder="KE" /></label>
    <label className="field-label">Address<input value={form.address} onChange={(event) => setForm({ ...form, address: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Email<input type="email" value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Phone<input value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} placeholder="Optional" /></label>
    <CustodyFeeFormulaFields form={form} setForm={setForm} />
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Submitting" : "Create bank"}</button></div>
  </>
}
// CustodyFeeFormulaFields lets the user key in a custodian bank's own
// custody fee billing formula: which basis it's struck on (a twelfth of an
// annual rate on the principal, or a straight percentage of the month's own
// profit), the rate itself, and any excise duty / VAT gross-up on top of
// it. Absa: PRINCIPAL, 0.1, 20, 16. BOA: PROFIT, 1, 0, 0.
function CustodyFeeFormulaFields<T extends { custody_fee_basis: string; custody_fee_rate_pct: string; custody_fee_excise_duty_pct: string; custody_fee_vat_pct: string }>({ form, setForm }: { form: T; setForm: (next: T) => void }) {
  return <div className="form-section">
    <p className="field-label" style={{ marginBottom: 4 }}>Custody fee billing formula</p>
    <p className="modal-description" style={{ marginTop: 0 }}>How this bank charges custody fees. Leave the rate at 0 for a bank with no custody fee.</p>
    <label className="field-label">Basis<select value={form.custody_fee_basis} onChange={(event) => setForm({ ...form, custody_fee_basis: event.target.value })}>
      <option value="PRINCIPAL">Principal — rate% ÷ 12, every month held (e.g. Absa)</option>
      <option value="PROFIT">Profit — rate% of that month's own profit (e.g. BOA)</option>
    </select></label>
    <label className="field-label">Rate %<input type="text" value={form.custody_fee_rate_pct} onChange={(event) => setForm({ ...form, custody_fee_rate_pct: event.target.value })} placeholder="e.g. 0.1 (Absa) or 1 (BOA)" /></label>
    <label className="field-label">Excise duty % (on the base fee)<input type="text" value={form.custody_fee_excise_duty_pct} onChange={(event) => setForm({ ...form, custody_fee_excise_duty_pct: event.target.value })} placeholder="e.g. 20 — leave blank for none" /></label>
    <label className="field-label">VAT % (on fee + excise duty)<input type="text" value={form.custody_fee_vat_pct} onChange={(event) => setForm({ ...form, custody_fee_vat_pct: event.target.value })} placeholder="e.g. 16 — leave blank for none" /></label>
  </div>
}
function str(value: unknown): string { return value === null || value === undefined ? "" : String(value) }
function ClientEditForm({ record, pending, error, onCancel, onSubmit }: { record: Record<string, unknown>; pending: boolean; error: string; onCancel: () => void; onSubmit: (body: Record<string, unknown>) => void }) {
  const [form, setForm] = useState({ name: str(record.name), email: str(record.email), phone: str(record.phone), address: str(record.address), client_type: str(record.client_type) || "Individual", trading_name: str(record.trading_name), registration_number: str(record.registration_number), tax_pin: str(record.tax_pin), country: str(record.country), status: str(record.status) })
  const [localError, setLocalError] = useState("")
  function submit() {
    if (!form.name || !form.email) { setLocalError("Name and email are required."); return }
    setLocalError("")
    onSubmit({ ...form })
  }
  return <>
    <p className="modal-description">Update this client's details.</p>
    <label className="field-label">Name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} /></label>
    <label className="field-label">Email<input type="email" value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} /></label>
    <label className="field-label">Phone<input value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} /></label>
    <label className="field-label">Address<input value={form.address} onChange={(event) => setForm({ ...form, address: event.target.value })} /></label>
    <label className="field-label">Client type<select value={form.client_type} onChange={(event) => setForm({ ...form, client_type: event.target.value })}><option value="Individual">Individual</option><option value="Corporate">Corporate</option></select></label>
    <label className="field-label">Trading name<input value={form.trading_name} onChange={(event) => setForm({ ...form, trading_name: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Registration number<input value={form.registration_number} onChange={(event) => setForm({ ...form, registration_number: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Tax PIN<input value={form.tax_pin} onChange={(event) => setForm({ ...form, tax_pin: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Country<input value={form.country} onChange={(event) => setForm({ ...form, country: event.target.value })} placeholder="Optional" /></label>
    <label className="field-label">Status<input value={form.status} onChange={(event) => setForm({ ...form, status: event.target.value })} placeholder="e.g. Active" /></label>
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Saving" : "Save changes"}</button></div>
  </>
}
function BankEditForm({ record, pending, error, onCancel, onSubmit }: { record: Record<string, unknown>; pending: boolean; error: string; onCancel: () => void; onSubmit: (body: Record<string, unknown>) => void }) {
  const [form, setForm] = useState({ name: str(record.name), branch_name: str(record.branch_name), swift_code: str(record.swift_code), country_code: str(record.country_code), address: str(record.address), email: str(record.email), phone: str(record.phone), status: str(record.status), custody_fee_basis: str(record.custody_fee_basis) || "PRINCIPAL", custody_fee_rate_pct: str(record.custody_fee_rate_pct), custody_fee_excise_duty_pct: str(record.custody_fee_excise_duty_pct), custody_fee_vat_pct: str(record.custody_fee_vat_pct) })
  const [localError, setLocalError] = useState("")
  function submit() {
    if (!form.name) { setLocalError("Name is required."); return }
    setLocalError("")
    onSubmit({ ...form })
  }
  return <>
    <p className="modal-description">Update this bank's reference details. The bank code cannot be changed.</p>
    <label className="field-label">Bank code<input value={str(record.bank_code)} disabled /></label>
    <label className="field-label">Name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} /></label>
    <label className="field-label">Branch name<input value={form.branch_name} onChange={(event) => setForm({ ...form, branch_name: event.target.value })} /></label>
    <label className="field-label">Swift code<input value={form.swift_code} onChange={(event) => setForm({ ...form, swift_code: event.target.value })} /></label>
    <label className="field-label">Country code<input value={form.country_code} onChange={(event) => setForm({ ...form, country_code: event.target.value })} /></label>
    <label className="field-label">Address<input value={form.address} onChange={(event) => setForm({ ...form, address: event.target.value })} /></label>
    <label className="field-label">Email<input type="email" value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} /></label>
    <label className="field-label">Phone<input value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} /></label>
    <label className="field-label">Status<select value={form.status} onChange={(event) => setForm({ ...form, status: event.target.value })}><option value="ACTIVE">Active</option><option value="INACTIVE">Inactive</option></select></label>
    <CustodyFeeFormulaFields form={form} setForm={setForm} />
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Saving" : "Save changes"}</button></div>
  </>
}
function PortfolioEditForm({ apiUrl, token, record, pending, error, onCancel, onSubmit }: { apiUrl: string; token: string | null; record: Record<string, unknown>; pending: boolean; error: string; onCancel: () => void; onSubmit: (body: Record<string, unknown>) => void }) {
  const [form, setForm] = useState({ name: str(record.name), custodian_bank_id: str(record.custodian_bank_id), base_currency: str(record.base_currency), valuation_frequency: str(record.valuation_frequency) || "DAILY", accounting_basis: str(record.accounting_basis), status: str(record.status), client_share_percentage: str(record.client_share_percentage), sibk_share_percentage: str(record.sibk_share_percentage) })
  const [localError, setLocalError] = useState("")
  const banksQuery = useQuery({ queryKey: ["banks-for-portfolio-edit", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getbanks", {}, token)).data, enabled: !!token, retry: false })
  const banks = unwrapCollection(banksQuery.data)

  function submit() {
    if (!form.name || !form.custodian_bank_id) { setLocalError("Name and custodian bank are required."); return }
    const clientShare = Number(form.client_share_percentage)
    const sibkShare = Number(form.sibk_share_percentage)
    if (Number.isNaN(clientShare) || Number.isNaN(sibkShare) || clientShare + sibkShare !== 100) { setLocalError("Client share and SIBK share must be numbers that sum to 100."); return }
    setLocalError("")
    onSubmit({ ...form })
  }
  return <>
    <p className="modal-description">Update this portfolio's details, including its client/SIBK profit split.</p>
    <label className="field-label">Name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} /></label>
    <label className="field-label">Custodian bank<select value={form.custodian_bank_id} onChange={(event) => setForm({ ...form, custodian_bank_id: event.target.value })}><option value="">Select bank</option>{banks.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.name) || id}</option> })}</select></label>
    <label className="field-label">Base currency<input value={form.base_currency} onChange={(event) => setForm({ ...form, base_currency: event.target.value })} /></label>
    <label className="field-label">Valuation frequency<select value={form.valuation_frequency} onChange={(event) => setForm({ ...form, valuation_frequency: event.target.value })}><option value="DAILY">Daily</option><option value="WEEKLY">Weekly</option><option value="MONTHLY">Monthly</option></select></label>
    <label className="field-label">Accounting basis<input value={form.accounting_basis} onChange={(event) => setForm({ ...form, accounting_basis: event.target.value })} /></label>
    <label className="field-label">Status<input value={form.status} onChange={(event) => setForm({ ...form, status: event.target.value })} placeholder="e.g. ACTIVE" /></label>
    <div className="warning-strip" style={{ background: "#f5f8f7", borderColor: "#dce8e4", color: "#2d5f54" }}>
      <SlidersHorizontal size={17} />
      <div style={{ display: "flex", flexDirection: "column", gap: 10, width: "100%" }}>
        <strong style={{ fontSize: 10 }}>Client / SIBK profit split</strong>
        <label className="field-label">Client share (%)<input value={form.client_share_percentage} onChange={(event) => setForm({ ...form, client_share_percentage: event.target.value })} placeholder="90" /></label>
        <label className="field-label">SIBK share (%)<input value={form.sibk_share_percentage} onChange={(event) => setForm({ ...form, sibk_share_percentage: event.target.value })} placeholder="10" /></label>
      </div>
    </div>
    {banksQuery.error && <ErrorNotice message="Could not load banks for the dropdown." />}
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Saving" : "Save changes"}</button></div>
  </>
}
function todayISODate() { return new Date().toISOString().slice(0, 10) }
function toDMY(iso: string) { return iso.split("-").reverse().join("-") }
function RunAccrualForm({ apiUrl, token, pending, error, onCancel, onSubmit }: { apiUrl: string; token: string | null; pending: boolean; error: string; onCancel: () => void; onSubmit: (path: string, body: Record<string, unknown>) => void }) {
  const [depositId, setDepositId] = useState("")
  const [mode, setMode] = useState<"single" | "range">("single")
  const [date, setDate] = useState(todayISODate())
  const [startDate, setStartDate] = useState("")
  const [endDate, setEndDate] = useState("")
  const [localError, setLocalError] = useState("")
  const depositsQuery = useQuery({ queryKey: ["fixed-deposits-for-accrual-form", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getfixeddeposits", {}, token)).data, enabled: !!token, retry: false })
  const deposits = unwrapCollection(depositsQuery.data)

  function submit() {
    if (!depositId) { setLocalError("Select a fixed deposit."); return }
    if (mode === "single") {
      if (!date) { setLocalError("Pick a date."); return }
      setLocalError("")
      onSubmit(`/api/fixeddeposits/${encodeURIComponent(depositId)}/accrue`, { accrual_date: toDMY(date) })
    } else {
      if (!startDate || !endDate) { setLocalError("Pick a start and end date."); return }
      setLocalError("")
      onSubmit(`/api/fixeddeposits/${encodeURIComponent(depositId)}/accrue`, { start_date: toDMY(startDate), end_date: toDMY(endDate) })
    }
  }
  return <>
    <p className="modal-description">Run profit accrual for a fixed deposit — a single day (defaults to today) or backfill a date range.</p>
    <label className="field-label">Fixed deposit<select value={depositId} disabled={!token} onChange={(event) => setDepositId(event.target.value)}><option value="">Select fixed deposit</option>{deposits.map((item, index) => <option key={getId(item) || index} value={getId(item)}>{displayValue((item as Record<string, unknown>).deposit_number || getId(item) || `Record ${index + 1}`)}</option>)}</select></label>
    <div className="api-presets">
      <button className="preset-option" onClick={() => setMode("single")}><span className={mode === "single" ? "radio-dot selected" : "radio-dot"} /><span><b>Single day</b><small>Defaults to today</small></span></button>
      <button className="preset-option" onClick={() => setMode("range")}><span className={mode === "range" ? "radio-dot selected" : "radio-dot"} /><span><b>Date range</b><small>Backfill from start date to end date</small></span></button>
    </div>
    {mode === "single"
      ? <label className="field-label">Accrual date<input type="date" value={date} onChange={(event) => setDate(event.target.value)} /></label>
      : <><label className="field-label">Start date<input type="date" value={startDate} onChange={(event) => setStartDate(event.target.value)} /></label><label className="field-label">End date<input type="date" value={endDate} onChange={(event) => setEndDate(event.target.value)} /></label></>}
    {depositsQuery.error && <ErrorNotice message="Could not load fixed deposits for the dropdown." />}
    {(localError || error) && <ErrorNotice message={localError || error} />}
    <div className="modal-footer"><button className="secondary-button" onClick={onCancel}>Cancel</button><button className="primary-button" disabled={pending} onClick={submit}>{pending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{pending ? "Processing" : "Run accrual"}</button></div>
  </>
}
const CASH_ACCOUNT_CODES = ["1110", "1120", "1130", "1140"]
const accruedIncomeAccountCode = "1310"
function toNumber(value: unknown): number {
  const n = Number(value)
  return Number.isFinite(n) ? n : 0
}
function formatMoney(amount: number, currency: string) {
  return `${currency || ""} ${amount.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`.trim()
}
function PortfolioDetailPage({ apiUrl, token, portfolioId, onBack, onEdit, onOpenPosting }: { apiUrl: string; token: string | null; portfolioId: string; onBack: () => void; onEdit: (record: Record<string, unknown>) => void; onOpenPosting: (journalEntryId: string) => void }) {
  const queryClient = useQueryClient()
  const [drillDown, setDrillDown] = useState<"cash" | "profit" | null>(null)
  const portfolioQuery = useQuery({ queryKey: ["portfolio-detail-page", apiUrl, token, portfolioId], queryFn: async () => (await apiRequest(apiUrl, `/api/getportfolio/${encodeURIComponent(portfolioId)}`, {}, token)).data, enabled: !!token && !!portfolioId, retry: false })
  const depositsQuery = useQuery({ queryKey: ["fixed-deposits-for-portfolio-detail", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getfixeddeposits", {}, token)).data, enabled: !!token, retry: false })
  const journalsQuery = useQuery({ queryKey: ["journal-entries-for-portfolio-detail", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/journalentries", {}, token)).data, enabled: !!token, retry: false })
  const activateMutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, `/api/updateportfolio/${encodeURIComponent(portfolioId)}`, { method: "PUT", body: JSON.stringify({ status: "ACTIVE" }) }, token)).data,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["portfolio-detail-page", apiUrl, token, portfolioId] })
      queryClient.invalidateQueries({ queryKey: ["api-list"] })
    },
  })

  if (portfolioQuery.isLoading || depositsQuery.isLoading || journalsQuery.isLoading) {
    return <section><button className="secondary-button" onClick={onBack} style={{ marginBottom: 14 }}><ChevronLeft size={15} />Back to portfolios</button><TableSkeleton /></section>
  }
  const loadError = portfolioQuery.error || depositsQuery.error || journalsQuery.error
  if (loadError) {
    return <section><button className="secondary-button" onClick={onBack} style={{ marginBottom: 14 }}><ChevronLeft size={15} />Back to portfolios</button><ErrorState message={readError(loadError)} onRetry={() => { portfolioQuery.refetch(); depositsQuery.refetch(); journalsQuery.refetch() }} apiUrl={apiUrl} /></section>
  }

  const portfolio = (portfolioQuery.data as Record<string, unknown> | undefined)?.portfolio as Record<string, unknown> | undefined
  if (!portfolio) {
    return <section><button className="secondary-button" onClick={onBack} style={{ marginBottom: 14 }}><ChevronLeft size={15} />Back to portfolios</button><EmptyState title="Portfolio not found" description="The backend did not return this portfolio." /></section>
  }

  const baseCurrency = String(portfolio.base_currency || "")
  const allDeposits = unwrapCollection(depositsQuery.data)
  const portfolioDeposits = allDeposits.filter((item) => String(getField(item, "portfolio_id") || "") === portfolioId)
  const activeDeposits = portfolioDeposits.filter((item) => String(getField(item, "status") || "").toUpperCase() !== "CANCELLED")
  const sameCurrencyDeposits = activeDeposits.filter((item) => String(getField(item, "currency") || "") === baseCurrency)
  const otherCurrencyDeposits = activeDeposits.filter((item) => String(getField(item, "currency") || "") !== baseCurrency)
  const principalTotal = sameCurrencyDeposits.reduce((sum: number, item) => sum + toNumber(getField(item, "principal_amount")), 0)

  const allEntries = unwrapCollection(journalsQuery.data)
  const portfolioEntries = allEntries.filter((item) => String(getField(item, "portfolio_id") || "") === portfolioId)
  let cashBalance = 0
  let profitEarned = 0
  let otherCurrencyCash = false
  const cashMovements: Record<string, unknown>[] = []
  const profitMovements: Record<string, unknown>[] = []
  for (const entry of portfolioEntries) {
    const lines = (getField(entry, "lines") as unknown[]) || []
    for (const line of lines) {
      const code = String(getField(line, "account.account_code") || "")
      const lineCurrency = String(getField(line, "currency") || "")
      if (lineCurrency && lineCurrency !== baseCurrency) { if (CASH_ACCOUNT_CODES.includes(code)) otherCurrencyCash = true; continue }
      const net = toNumber(getField(line, "debit")) - toNumber(getField(line, "credit"))
      const movementRow = {
        id: String(getField(line, "id") || `${getField(entry, "id")}-${code}`),
        journal_entry_id: String(getField(entry, "id") || ""),
        entry_number: getField(entry, "entry_number"),
        entry_date: getField(entry, "entry_date"),
        description: getField(line, "description") || getField(entry, "description"),
        source_type: getField(entry, "source_type"),
        account_code: code,
        account_name: getField(line, "account.account_name"),
        debit: getField(line, "debit"),
        credit: getField(line, "credit"),
        amount: net,
      }
      if (CASH_ACCOUNT_CODES.includes(code)) { cashBalance += net; cashMovements.push(movementRow) }
      else if (code === accruedIncomeAccountCode) { profitEarned += net; profitMovements.push(movementRow) }
    }
  }
  const totalAUM = principalTotal + cashBalance

  const client = getField(portfolio, "client") as Record<string, unknown> | undefined
  const custodianBank = getField(portfolio, "custodian_bank") as Record<string, unknown> | undefined

  const metrics = [
    { label: "Total AUM", value: formatMoney(totalAUM, baseCurrency), icon: Wallet, note: "Fixed deposit principal + custody cash, in the portfolio's base currency" },
    { label: "Custodian bank", value: displayValue(custodianBank?.name), icon: Building2, note: displayValue(custodianBank?.branch_name) },
    { label: "Cash balance", value: formatMoney(cashBalance, baseCurrency), icon: CircleDollarSign, note: "Derived from recorded custody cash movements", drillDown: "cash" as const },
    { label: "Profit earned", value: formatMoney(profitEarned, baseCurrency), icon: TrendingUp, note: "Accrued on holdings, not yet received", drillDown: "profit" as const },
  ]

  const isActive = String(portfolio.status || "").toUpperCase() === "ACTIVE"

  return <section>
    <button className="secondary-button" onClick={onBack} style={{ marginBottom: 14 }}><ChevronLeft size={15} />Back to portfolios</button>
    <div className="page-heading">
      <div><div className="eyebrow">PORTFOLIO</div><h1>{displayValue(portfolio.name)}</h1><p>{displayValue(portfolio.portfolio_code)} · {displayValue(client?.name)} · <span className={`status-chip ${isActive ? "status-active" : ""}`}>{displayValue(portfolio.status)}</span></p></div>
      <div className="heading-actions">
        <button className="secondary-button" onClick={() => onEdit(portfolio)}><SlidersHorizontal size={15} />Edit portfolio</button>
        {!isActive && <button className="primary-button" disabled={activateMutation.isPending} onClick={() => activateMutation.mutate()}>{activateMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <Check size={16} />}{activateMutation.isPending ? "Activating" : "Activate portfolio"}</button>}
      </div>
    </div>
    {activateMutation.error && <ErrorNotice message={readError(activateMutation.error)} />}
    {activateMutation.isSuccess && !isActive && <div className="output-notice"><div><CheckCircle2 size={18} /><strong>Activation submitted</strong></div></div>}
    {(otherCurrencyDeposits.length > 0 || otherCurrencyCash) && <div className="warning-strip" style={{ marginBottom: 14 }}><AlertCircle size={17} />Some holdings or cash movements for this portfolio are in a different currency than {baseCurrency || "its base currency"} and are excluded from the totals above.</div>}
    <div className="metrics-grid">{metrics.map((metric) => {
      const Icon = metric.icon
      const body = <><div className="metric-top"><span>{metric.label}</span><div className="metric-icon"><Icon size={17} /></div></div><strong>{metric.value}</strong><span className="metric-note">{metric.note}{metric.drillDown ? " · click for breakdown" : ""}</span></>
      return metric.drillDown
        ? <button className="metric-card metric-card-clickable" key={metric.label} onClick={() => setDrillDown(metric.drillDown!)}>{body}</button>
        : <article className="metric-card" key={metric.label}>{body}</article>
    })}</div>
    <section className="data-panel">
      <div className="panel-toolbar"><div className="panel-title"><strong>Fixed deposits</strong><span>{portfolioDeposits.length} records for this portfolio</span></div></div>
      {portfolioDeposits.length ? <DataTable rows={portfolioDeposits} columns={moduleMeta["fixed-deposits"].columns} /> : <EmptyState title="No fixed deposits" description="This portfolio has no fixed deposit placements yet." />}
    </section>
    {drillDown && <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) setDrillDown(null) }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="portfolio-drilldown-title">
        <div className="modal-header"><div><span className="eyebrow">Posting drill-down</span><h2 id="portfolio-drilldown-title">{drillDown === "cash" ? "Cash balance" : "Profit earned"} — {baseCurrency}</h2></div><button className="icon-button" onClick={() => setDrillDown(null)} aria-label="Close dialog"><X size={18} /></button></div>
        <p className="modal-description">Every journal line contributing to this total. Click a row to see the full posting.</p>
        {(drillDown === "cash" ? cashMovements : profitMovements).length
          ? <DataTable rows={drillDown === "cash" ? cashMovements : profitMovements} columns={["entry_number", "entry_date", "description", "source_type", "account_code", "account_name", "debit", "credit"]} onSelect={(id) => { const rows = drillDown === "cash" ? cashMovements : profitMovements; const record = rows.find((item) => String(item.id) === id); const journalEntryId = record?.journal_entry_id ? String(record.journal_entry_id) : ""; if (journalEntryId) onOpenPosting(journalEntryId) }} />
          : <EmptyState title="No contributing postings" description="No journal lines match this breakdown." />}
      </section>
    </div>}
  </section>
}
function FundsSplitPage({ apiUrl, token, search, onOpenPosting }: { apiUrl: string; token: string | null; search: string; onOpenPosting: (journalEntryId: string) => void }) {
  const fundsQuery = useQuery({ queryKey: ["funds-client-sibk-split", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/funds/client-sibk-split", {}, token)).data, enabled: !!token, retry: false })
  const [drillDown, setDrillDown] = useState<{ currency: string; side: "client" | "sibk"; portfolioId?: string; portfolioCode?: string } | null>(null)
  const payload = fundsQuery.data as Record<string, unknown> | undefined
  const rawFunds = (payload?.funds as Record<string, unknown>[] | null | undefined) || []
  const currencyTotals = (payload?.totals_by_currency as Record<string, unknown>[] | null | undefined) || []
  const transactions = (payload?.transactions as Record<string, unknown>[] | null | undefined) || []
  const rows = useMemo(() => rawFunds.map((row) => {
    const total = parseFloat(String(row.total_profit_received ?? 0)) || 0
    const sibk = parseFloat(String(row.sibk_share ?? 0)) || 0
    const client = parseFloat(String(row.client_share ?? 0)) || 0
    return { ...row, client_share_pct: total > 0 ? `${((client / total) * 100).toFixed(1)}%` : "—", sibk_share_pct: total > 0 ? `${((sibk / total) * 100).toFixed(1)}%` : "—" }
  }), [rawFunds])
  const filteredRows = useMemo(() => {
    const term = search.toLowerCase().trim()
    if (!term) return rows
    return rows.filter((item) => JSON.stringify(item).toLowerCase().includes(term))
  }, [rows, search])
  const columns = ["client_name", "portfolio_code", "currency", "total_profit_received", "client_share", "client_share_pct", "sibk_share", "sibk_share_pct"]
  const drillDownRows = useMemo(() => {
    if (!drillDown) return []
    return transactions
      .filter((tx) => String(tx.currency) === drillDown.currency && (!drillDown.portfolioId || String(tx.portfolio_id) === drillDown.portfolioId))
      .map((tx) => ({ ...tx, id: tx.transaction_id }))
  }, [transactions, drillDown])

  return <section>
    <PageHeader title="Client & SIBK funds" description="How profit received to date splits between the client and SIBK (the manager). Click a total to see the transactions that led to it." />
    {currencyTotals.map((total, index) => {
      const currency = String(total.currency || "")
      return <div className="metrics-grid metrics-grid-pair" key={currency || index} style={{ marginBottom: 14 }}>
        <button className="metric-card metric-card-clickable" onClick={() => setDrillDown({ currency, side: "client" })}>
          <div className="metric-top"><span>Client gets ({currency})</span><div className="metric-icon"><Users size={17} /></div></div>
          <strong>{formatAmount(total.client_share)}</strong>
          <span className="metric-note">of {formatAmount(total.total_profit_received)} profit received · click for breakdown</span>
        </button>
        <button className="metric-card metric-card-clickable" onClick={() => setDrillDown({ currency, side: "sibk" })}>
          <div className="metric-top"><span>SIBK gets ({currency})</span><div className="metric-icon"><Scale size={17} /></div></div>
          <strong>{formatAmount(total.sibk_share)}</strong>
          <span className="metric-note">of {formatAmount(total.total_profit_received)} profit received · click for breakdown</span>
        </button>
      </div>
    })}
    <section className="data-panel">
      <div className="panel-toolbar"><div className="panel-title"><strong>Portfolio breakdown</strong><span>{fundsQuery.isLoading ? "Loading records" : `${filteredRows.length} records`}</span></div><button className="secondary-button compact" disabled={!token} onClick={() => { if (token) void fundsQuery.refetch() }}><RefreshCw size={15} />Refresh</button></div>
      {fundsQuery.isLoading ? <TableSkeleton /> : fundsQuery.error ? <ErrorState message={readError(fundsQuery.error)} onRetry={() => fundsQuery.refetch()} apiUrl={apiUrl} /> : filteredRows.length ? <DataTable rows={filteredRows} columns={columns} onSelect={(id) => {
        const record = filteredRows.find((item) => getId(item) === id) as Record<string, unknown> | undefined
        if (record) setDrillDown({ currency: String(record.currency), side: "client", portfolioId: String(record.portfolio_id), portfolioCode: String(record.portfolio_code) })
      }} /> : <EmptyState title="No profit received yet" description="Once a payout or profit receipt is recorded, its client/SIBK split will appear here." />}
    </section>
    {drillDown && <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) setDrillDown(null) }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="funds-drilldown-title">
        <div className="modal-header"><div><span className="eyebrow">Posting drill-down</span><h2 id="funds-drilldown-title">{drillDown.side === "client" ? "Client" : "SIBK"} share — {drillDown.currency}{drillDown.portfolioCode ? ` · ${drillDown.portfolioCode}` : ""}</h2></div><button className="icon-button" onClick={() => setDrillDown(null)} aria-label="Close dialog"><X size={18} /></button></div>
        <p className="modal-description">Every profit receipt contributing to this total. Click a row's journal entry to see the actual posting.</p>
        {drillDownRows.length ? <DataTable rows={drillDownRows} columns={["client_name", "portfolio_code", "deposit_number", "transaction_ref", "transaction_date", "amount", "client_share", "sibk_share"]} onSelect={(id) => { const record = drillDownRows.find((item) => String((item as Record<string, unknown>).transaction_id) === id) as Record<string, unknown> | undefined; const journalEntryId = record?.journal_entry_id ? String(record.journal_entry_id) : ""; if (journalEntryId) onOpenPosting(journalEntryId) }} /> : <EmptyState title="No contributing transactions" description="No profit receipts match this breakdown." />}
      </section>
    </div>}
  </section>
}
function BalanceSheetPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const [periodId, setPeriodId] = useState("")
  const [asOfDate, setAsOfDate] = useState(todayISODate())

  const periodsQuery = useQuery({ queryKey: ["accounting-periods", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/accountingperiods", {}, token)).data, enabled: !!token, retry: false })
  const periods = unwrapCollection(periodsQuery.data)

  const queryPath = periodId ? `/api/balancesheet?period_id=${encodeURIComponent(periodId)}` : `/api/balancesheet?as_of=${encodeURIComponent(toDMY(asOfDate))}`
  const sheetQuery = useQuery({ queryKey: ["balance-sheet", apiUrl, token, periodId, asOfDate], queryFn: async () => (await apiRequest(apiUrl, queryPath, {}, token)).data, enabled: !!token, retry: false })
  const sheet = sheetQuery.data as Record<string, unknown> | undefined

  const assets = (sheet?.assets as Record<string, unknown>[] | null | undefined) || []
  const liabilities = (sheet?.liabilities as Record<string, unknown>[] | null | undefined) || []
  const equity = (sheet?.equity as Record<string, unknown>[] | null | undefined) || []
  const balanced = sheet?.balanced !== false

  return <section>
    <PageHeader title="Balance sheet" description="SIBK's overall financial position — assets, liabilities and equity aggregated across every portfolio — as of a chosen period end." />
    <div className="workflow-card" style={{ marginBottom: 14 }}>
      <div className="panel-title"><strong>As of</strong><span>Choose an accounting period, or pick an exact date</span></div>
      <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, maxWidth: "none" }}>
        <label className="field-label" style={{ minWidth: 220 }}>Accounting period<select value={periodId} disabled={!token} onChange={(event) => setPeriodId(event.target.value)}><option value="">Custom date (below)</option>{periods.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.name)} ({formatDateDisplay(row.end_date)})</option> })}</select></label>
        <label className="field-label" style={{ minWidth: 180 }}>Or an exact date<input type="date" value={asOfDate} disabled={!token || !!periodId} onChange={(event) => setAsOfDate(event.target.value)} /></label>
      </div>
    </div>
    {sheetQuery.isLoading ? <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading balance sheet…</div>
      : sheetQuery.error ? <ErrorState message={readError(sheetQuery.error)} onRetry={() => sheetQuery.refetch()} apiUrl={apiUrl} />
      : <>
        {!balanced && <div className="warning-strip" style={{ marginBottom: 14 }}><AlertCircle size={17} />Assets do not equal liabilities + equity for this statement — check for unposted or out-of-period entries.</div>}
        <div className="metrics-grid" style={{ marginBottom: 14 }}>
          <article className="metric-card"><div className="metric-top"><span>Total assets</span><div className="metric-icon"><ClipboardList size={17} /></div></div><strong>{formatAmount(sheet?.total_assets)}</strong><span className="metric-note">As of {displayValue(sheet?.as_of)}</span></article>
          <article className="metric-card"><div className="metric-top"><span>Total liabilities</span><div className="metric-icon"><ClipboardList size={17} /></div></div><strong>{formatAmount(sheet?.total_liabilities)}</strong></article>
          <article className="metric-card"><div className="metric-top"><span>Total equity</span><div className="metric-icon"><ClipboardList size={17} /></div></div><strong>{formatAmount(sheet?.total_equity)}</strong></article>
          <article className="metric-card"><div className="metric-top"><span>Liabilities + equity</span><div className="metric-icon"><ClipboardList size={17} /></div></div><strong>{formatAmount(sheet?.total_liabilities_and_equity)}</strong></article>
        </div>
        <BalanceSheetSection title="Assets" lines={assets} total={sheet?.total_assets} />
        <BalanceSheetSection title="Liabilities" lines={liabilities} total={sheet?.total_liabilities} />
        <BalanceSheetSection title="Equity" lines={equity} total={sheet?.total_equity} />
      </>}
  </section>
}
function BalanceSheetSection({ title, lines, total }: { title: string; lines: Record<string, unknown>[]; total: unknown }) {
  return <section className="data-panel" style={{ marginBottom: 14 }}>
    <div className="panel-toolbar"><div className="panel-title"><strong>{title}</strong><span>{lines.length} account{lines.length === 1 ? "" : "s"}</span></div></div>
    {lines.length ? <div className="table-scroll"><table><tbody>
      {lines.map((line, index) => <tr key={String(line.account_code) || index}><td style={{ color: "#89959d", fontSize: 10, width: 70 }}>{displayValue(line.account_code)}</td><td>{displayValue(line.account_name)}</td><td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(line.balance)}</td></tr>)}
      <tr className="table-totals-row"><td /><td>Total {title.toLowerCase()}</td><td style={{ textAlign: "right" }}>{formatAmount(total)}</td></tr>
    </tbody></table></div> : <EmptyState title={`No ${title.toLowerCase()}`} description={`No ${title.toLowerCase()} accounts have a non-zero balance as of this date.`} />}
  </section>
}
function firstOfMonthISODate() { const now = new Date(); return new Date(now.getFullYear(), now.getMonth(), 1).toISOString().slice(0, 10) }
function usePeriodRangePicker(apiUrl: string, token: string | null) {
  const [periodId, setPeriodId] = useState("")
  const [startDate, setStartDate] = useState(firstOfMonthISODate())
  const [endDate, setEndDate] = useState(todayISODate())
  const periodsQuery = useQuery({ queryKey: ["accounting-periods", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/accountingperiods", {}, token)).data, enabled: !!token, retry: false })
  const periods = unwrapCollection(periodsQuery.data)
  const queryParams = periodId ? `period_id=${encodeURIComponent(periodId)}` : `start_date=${encodeURIComponent(toDMY(startDate))}&end_date=${encodeURIComponent(toDMY(endDate))}`
  const picker = <div className="workflow-card" style={{ marginBottom: 14 }}>
    <div className="panel-title"><strong>Period</strong><span>Choose an accounting period, or pick an exact date range</span></div>
    <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, maxWidth: "none" }}>
      <label className="field-label" style={{ minWidth: 220 }}>Accounting period<select value={periodId} disabled={!token} onChange={(event) => setPeriodId(event.target.value)}><option value="">Custom range (below)</option>{periods.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.name)} ({formatDateDisplay(row.start_date)} – {formatDateDisplay(row.end_date)})</option> })}</select></label>
      <label className="field-label" style={{ minWidth: 160 }}>Start date<input type="date" value={startDate} disabled={!token || !!periodId} onChange={(event) => setStartDate(event.target.value)} /></label>
      <label className="field-label" style={{ minWidth: 160 }}>End date<input type="date" value={endDate} disabled={!token || !!periodId} onChange={(event) => setEndDate(event.target.value)} /></label>
    </div>
  </div>
  return { picker, queryParams, periodId, startDate, endDate }
}
type PnlGranularity = "monthly" | "quarterly" | "annual" | "custom"
type PnlCompareMode = "none" | "previous" | "last_year"
function quarterOfMonth(month: number) { return Math.floor(month / 3) + 1 }
function pad2(value: number) { return String(value).padStart(2, "0") }
function toDMYFromDate(date: Date) { return `${pad2(date.getDate())}-${pad2(date.getMonth() + 1)}-${date.getFullYear()}` }
function granularityRange(granularity: "monthly" | "quarterly" | "annual", year: number, unit: number): { start: Date; end: Date; label: string } {
  if (granularity === "monthly") {
    const start = new Date(year, unit, 1)
    const end = new Date(year, unit + 1, 0)
    return { start, end, label: start.toLocaleString("en-US", { month: "long", year: "numeric" }) }
  }
  if (granularity === "quarterly") {
    const start = new Date(year, (unit - 1) * 3, 1)
    const end = new Date(year, unit * 3, 0)
    return { start, end, label: `Q${unit} ${year}` }
  }
  return { start: new Date(year, 0, 1), end: new Date(year, 11, 31), label: String(year) }
}
function shiftGranularityUnit(granularity: "monthly" | "quarterly" | "annual", year: number, unit: number, delta: number): { year: number; unit: number } {
  if (granularity === "monthly") {
    let m = unit + delta, y = year
    while (m < 0) { m += 12; y -= 1 }
    while (m > 11) { m -= 12; y += 1 }
    return { year: y, unit: m }
  }
  if (granularity === "quarterly") {
    let q = unit + delta, y = year
    while (q < 1) { q += 4; y -= 1 }
    while (q > 4) { q -= 4; y += 1 }
    return { year: y, unit: q }
  }
  return { year: year + delta, unit }
}
function ProfitAndLossPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const now = new Date()
  const [granularity, setGranularity] = useState<PnlGranularity>("monthly")
  const [year, setYear] = useState(now.getFullYear())
  const [unit, setUnit] = useState(now.getMonth())
  const [compareMode, setCompareMode] = useState<PnlCompareMode>("none")
  const customPicker = usePeriodRangePicker(apiUrl, token)

  function changeGranularity(next: PnlGranularity) {
    setGranularity(next)
    setYear(now.getFullYear())
    if (next === "monthly") setUnit(now.getMonth())
    else if (next === "quarterly") setUnit(quarterOfMonth(now.getMonth()))
    else setUnit(0)
  }

  const current = granularity === "custom" ? null : granularityRange(granularity, year, unit)
  const currentParams = granularity === "custom" || !current
    ? customPicker.queryParams
    : `start_date=${encodeURIComponent(toDMYFromDate(current.start))}&end_date=${encodeURIComponent(toDMYFromDate(current.end))}`

  const isComparing = granularity !== "custom" && compareMode !== "none"
  const comparisonUnit = !isComparing ? null
    : compareMode === "previous" ? shiftGranularityUnit(granularity as "monthly" | "quarterly" | "annual", year, unit, -1)
    : { year: year - 1, unit }
  const comparisonRange = comparisonUnit && granularity !== "custom" ? granularityRange(granularity, comparisonUnit.year, comparisonUnit.unit) : null
  const comparisonParams = comparisonRange ? `start_date=${encodeURIComponent(toDMYFromDate(comparisonRange.start))}&end_date=${encodeURIComponent(toDMYFromDate(comparisonRange.end))}` : ""

  const pnlQuery = useQuery({ queryKey: ["profit-and-loss", apiUrl, token, currentParams], queryFn: async () => (await apiRequest(apiUrl, `/api/profitandloss?${currentParams}`, {}, token)).data, enabled: !!token, retry: false })
  const comparisonQuery = useQuery({ queryKey: ["profit-and-loss-comparison", apiUrl, token, comparisonParams], queryFn: async () => (await apiRequest(apiUrl, `/api/profitandloss?${comparisonParams}`, {}, token)).data, enabled: !!token && !!comparisonParams, retry: false })

  const payload = pnlQuery.data as Record<string, unknown> | undefined
  const statements = (payload?.statements as Record<string, unknown>[] | null | undefined) || []
  const comparisonPayload = comparisonQuery.data as Record<string, unknown> | undefined
  const comparisonStatements = (comparisonPayload?.statements as Record<string, unknown>[] | null | undefined) || []

  const currencies = useMemo(() => {
    const set = new Set<string>()
    statements.forEach((s) => set.add(String(s.currency || "")))
    if (isComparing) comparisonStatements.forEach((s) => set.add(String(s.currency || "")))
    return Array.from(set)
  }, [statements, comparisonStatements, isComparing])

  const unitNoun = granularity === "monthly" ? "month" : granularity === "quarterly" ? "quarter" : "year"

  return <section>
    <PageHeader title="Profit & loss" description="Income and expenses aggregated across every portfolio for the chosen period, and the net income they produce." />
    <div className="workflow-card" style={{ marginBottom: 14 }}>
      <div className="panel-title"><strong>Period</strong><span>Choose how to view this statement</span></div>
      <div className="api-presets" style={{ marginBottom: granularity === "custom" ? 0 : 12 }}>
        {(["monthly", "quarterly", "annual", "custom"] as PnlGranularity[]).map((g) => <button key={g} className="preset-option" onClick={() => changeGranularity(g)}><span className={granularity === g ? "radio-dot selected" : "radio-dot"} /><span><b>{titleCase(g)}</b></span></button>)}
      </div>
      {granularity === "custom" ? customPicker.picker : (
        <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, alignItems: "center", maxWidth: "none" }}>
          <button className="secondary-button compact" aria-label={`Previous ${unitNoun}`} onClick={() => { const shifted = shiftGranularityUnit(granularity, year, unit, -1); setYear(shifted.year); setUnit(shifted.unit) }}><ChevronLeft size={15} /></button>
          <strong style={{ minWidth: 150, textAlign: "center" }}>{current?.label}</strong>
          <button className="secondary-button compact" aria-label={`Next ${unitNoun}`} onClick={() => { const shifted = shiftGranularityUnit(granularity, year, unit, 1); setYear(shifted.year); setUnit(shifted.unit) }}><ChevronRight size={15} /></button>
          <label className="field-label" style={{ minWidth: 240, marginLeft: "auto" }}>Compare to<select value={compareMode} onChange={(event) => setCompareMode(event.target.value as PnlCompareMode)}>
            <option value="none">No comparison</option>
            <option value="previous">Previous {unitNoun}</option>
            <option value="last_year">Same {unitNoun} last year</option>
          </select></label>
        </div>
      )}
    </div>
    {pnlQuery.isLoading ? <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading profit & loss…</div>
      : pnlQuery.error ? <ErrorState message={readError(pnlQuery.error)} onRetry={() => pnlQuery.refetch()} apiUrl={apiUrl} />
      : currencies.length ? currencies.map((currency) => {
        const statement = statements.find((s) => String(s.currency || "") === currency)
        const comparisonStatement = isComparing ? comparisonStatements.find((s) => String(s.currency || "") === currency) : undefined
        return <ProfitAndLossCurrencyBlock key={currency} currency={currency} statement={statement} comparisonStatement={comparisonStatement} isComparing={isComparing} comparisonLabel={comparisonRange?.label} comparisonLoading={comparisonQuery.isLoading} />
      }) : <EmptyState title="No income or expense activity" description="No income or expense postings fall within this period." />}
    {granularity === "custom" && !customPicker.periodId && <p className="field-hint" style={{ marginTop: -6 }}>Showing {customPicker.startDate} to {customPicker.endDate}.</p>}
  </section>
}
function ProfitAndLossCurrencyBlock({ currency, statement, comparisonStatement, isComparing, comparisonLabel, comparisonLoading }: { currency: string; statement?: Record<string, unknown>; comparisonStatement?: Record<string, unknown>; isComparing: boolean; comparisonLabel?: string; comparisonLoading: boolean }) {
  const curIncome = (statement?.income as Record<string, unknown>[] | null | undefined) || []
  const curExpenses = (statement?.expenses as Record<string, unknown>[] | null | undefined) || []

  if (!isComparing) {
    const income = curIncome.map((line) => ({ ...line, balance: line.amount }))
    const expenses = curExpenses.map((line) => ({ ...line, balance: line.amount }))
    return <div style={{ marginBottom: 20 }}>
      <div className="metrics-grid" style={{ marginBottom: 14 }}>
        <article className="metric-card"><div className="metric-top"><span>Total income ({currency})</span><div className="metric-icon"><LineChart size={17} /></div></div><strong>{formatAmount(statement?.total_income)}</strong></article>
        <article className="metric-card"><div className="metric-top"><span>Total expenses ({currency})</span><div className="metric-icon"><LineChart size={17} /></div></div><strong>{formatAmount(statement?.total_expenses)}</strong></article>
        <article className="metric-card"><div className="metric-top"><span>Net income ({currency})</span><div className="metric-icon"><LineChart size={17} /></div></div><strong>{formatAmount(statement?.net_income)}</strong></article>
      </div>
      <BalanceSheetSection title="Income" lines={income} total={statement?.total_income} />
      <BalanceSheetSection title="Expenses" lines={expenses} total={statement?.total_expenses} />
    </div>
  }

  const cmpIncome = (comparisonStatement?.income as Record<string, unknown>[] | null | undefined) || []
  const cmpExpenses = (comparisonStatement?.expenses as Record<string, unknown>[] | null | undefined) || []

  return <div style={{ marginBottom: 20 }}>
    <div className="metrics-grid" style={{ marginBottom: 14 }}>
      <ComparisonMetricCard label={`Total income (${currency})`} current={statement?.total_income} comparison={comparisonStatement?.total_income} />
      <ComparisonMetricCard label={`Total expenses (${currency})`} current={statement?.total_expenses} comparison={comparisonStatement?.total_expenses} />
      <ComparisonMetricCard label={`Net income (${currency})`} current={statement?.net_income} comparison={comparisonStatement?.net_income} />
    </div>
    <ProfitAndLossComparisonSection title="Income" currentLines={curIncome} comparisonLines={cmpIncome} currentTotal={statement?.total_income} comparisonTotal={comparisonStatement?.total_income} comparisonLabel={comparisonLabel} comparisonLoading={comparisonLoading} />
    <ProfitAndLossComparisonSection title="Expenses" currentLines={curExpenses} comparisonLines={cmpExpenses} currentTotal={statement?.total_expenses} comparisonTotal={comparisonStatement?.total_expenses} comparisonLabel={comparisonLabel} comparisonLoading={comparisonLoading} />
  </div>
}
function ComparisonMetricCard({ label, current, comparison }: { label: string; current: unknown; comparison: unknown }) {
  const curNum = toNumber(current)
  const cmpNum = toNumber(comparison)
  const change = curNum - cmpNum
  const pct = cmpNum !== 0 ? (change / Math.abs(cmpNum)) * 100 : null
  const positive = change >= 0
  return <article className="metric-card">
    <div className="metric-top"><span>{label}</span><div className="metric-icon"><LineChart size={17} /></div></div>
    <strong>{formatAmount(current)}</strong>
    <span className="metric-note" style={{ color: positive ? "#2d766b" : "#c0392b" }}>{positive ? "▲" : "▼"} {formatAmount(Math.abs(change))} ({pct === null ? "—" : `${pct >= 0 ? "+" : ""}${pct.toFixed(1)}%`}) vs {formatAmount(comparison)}</span>
  </article>
}
function ProfitAndLossComparisonSection({ title, currentLines, comparisonLines, currentTotal, comparisonTotal, comparisonLabel, comparisonLoading }: { title: string; currentLines: Record<string, unknown>[]; comparisonLines: Record<string, unknown>[]; currentTotal: unknown; comparisonTotal: unknown; comparisonLabel?: string; comparisonLoading: boolean }) {
  const byCode = new Map<string, { code: string; name: string; current: number; comparison: number }>()
  currentLines.forEach((line) => { const code = String(line.account_code || ""); byCode.set(code, { code, name: String(line.account_name || ""), current: toNumber(line.amount), comparison: 0 }) })
  comparisonLines.forEach((line) => {
    const code = String(line.account_code || "")
    const existing = byCode.get(code)
    if (existing) existing.comparison = toNumber(line.amount)
    else byCode.set(code, { code, name: String(line.account_name || ""), current: 0, comparison: toNumber(line.amount) })
  })
  const rows = Array.from(byCode.values()).sort((a, b) => a.code.localeCompare(b.code))
  const totalCurrent = toNumber(currentTotal)
  const totalComparison = toNumber(comparisonTotal)
  const totalChange = totalCurrent - totalComparison
  const totalPct = totalComparison !== 0 ? (totalChange / Math.abs(totalComparison)) * 100 : null

  return <section className="data-panel" style={{ marginBottom: 14 }}>
    <div className="panel-toolbar"><div className="panel-title"><strong>{title}</strong><span>{rows.length} account{rows.length === 1 ? "" : "s"}{comparisonLabel ? ` · vs ${comparisonLabel}` : ""}</span></div></div>
    {rows.length ? <div className="table-scroll"><table>
      <thead><tr><th /><th>Account</th><th style={{ textAlign: "right" }}>Current</th><th style={{ textAlign: "right" }}>{comparisonLoading ? "Loading…" : comparisonLabel || "Comparison"}</th><th style={{ textAlign: "right" }}>Change</th><th style={{ textAlign: "right" }}>Change %</th></tr></thead>
      <tbody>
        {rows.map((row) => {
          const change = row.current - row.comparison
          const pct = row.comparison !== 0 ? (change / Math.abs(row.comparison)) * 100 : null
          const positive = change >= 0
          return <tr key={row.code}>
            <td style={{ color: "#89959d", fontSize: 10, width: 70 }}>{row.code}</td>
            <td>{row.name}</td>
            <td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(row.current)}</td>
            <td style={{ textAlign: "right" }}>{formatAmount(row.comparison)}</td>
            <td style={{ textAlign: "right", color: positive ? "#2d766b" : "#c0392b" }}>{positive ? "+" : ""}{formatAmount(change)}</td>
            <td style={{ textAlign: "right", color: positive ? "#2d766b" : "#c0392b" }}>{pct === null ? "—" : `${pct >= 0 ? "+" : ""}${pct.toFixed(1)}%`}</td>
          </tr>
        })}
        <tr className="table-totals-row">
          <td /><td>Total {title.toLowerCase()}</td>
          <td style={{ textAlign: "right" }}>{formatAmount(totalCurrent)}</td>
          <td style={{ textAlign: "right" }}>{formatAmount(totalComparison)}</td>
          <td style={{ textAlign: "right" }}>{totalChange >= 0 ? "+" : ""}{formatAmount(totalChange)}</td>
          <td style={{ textAlign: "right" }}>{totalPct === null ? "—" : `${totalPct >= 0 ? "+" : ""}${totalPct.toFixed(1)}%`}</td>
        </tr>
      </tbody>
    </table></div> : <EmptyState title={`No ${title.toLowerCase()}`} description={`No ${title.toLowerCase()} fall within either period.`} />}
  </section>
}
function CashFlowPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const { picker, queryParams, periodId, startDate, endDate } = usePeriodRangePicker(apiUrl, token)
  const cashFlowQuery = useQuery({ queryKey: ["cash-flow-statement", apiUrl, token, queryParams], queryFn: async () => (await apiRequest(apiUrl, `/api/cashflowstatement?${queryParams}`, {}, token)).data, enabled: !!token, retry: false })
  const payload = cashFlowQuery.data as Record<string, unknown> | undefined
  const statements = (payload?.statements as Record<string, unknown>[] | null | undefined) || []

  return <section>
    <PageHeader title="Cash flow statement" description="Movements of custody cash, aggregated across every portfolio, for the chosen period. Built only from what the system actually journals to cash — see the note below each statement." />
    {picker}
    {cashFlowQuery.isLoading ? <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading cash flow statement…</div>
      : cashFlowQuery.error ? <ErrorState message={readError(cashFlowQuery.error)} onRetry={() => cashFlowQuery.refetch()} apiUrl={apiUrl} />
      : statements.length ? statements.map((statement, index) => {
        const currency = String(statement.currency || "")
        const operating = (statement.operating_activities as Record<string, unknown>[] | null | undefined) || []
        const other = (statement.other_activities as Record<string, unknown>[] | null | undefined) || []
        return <div key={String(statement.account_code) || index} style={{ marginBottom: 20 }}>
          <div className="metrics-grid" style={{ marginBottom: 14 }}>
            <article className="metric-card"><div className="metric-top"><span>Opening balance</span><div className="metric-icon"><ArrowRightLeft size={17} /></div></div><strong>{formatAmount(statement.opening_balance)}</strong><span className="metric-note">{displayValue(statement.account_name)} ({currency})</span></article>
            <article className="metric-card"><div className="metric-top"><span>Net change in cash</span><div className="metric-icon"><ArrowRightLeft size={17} /></div></div><strong>{formatAmount(statement.net_change_in_cash)}</strong></article>
            <article className="metric-card"><div className="metric-top"><span>Closing balance</span><div className="metric-icon"><ArrowRightLeft size={17} /></div></div><strong>{formatAmount(statement.closing_balance)}</strong></article>
          </div>
          <CashFlowSection title="Operating activities" lines={operating} total={statement.total_operating} />
          <CashFlowSection title="Other activities" lines={other} total={statement.total_other} />
          <p className="field-hint">Only fixed-deposit profit receipts (operating) and opening-balance cutover imports (other) are journaled to cash in this system — placing or maturing a deposit's principal isn't, so no investing activities appear here.</p>
        </div>
      }) : <EmptyState title="No cash movement" description="No cash account postings fall within this period." />}
    {!periodId && <p className="field-hint" style={{ marginTop: -6 }}>Showing {startDate} to {endDate}.</p>}
  </section>
}
function CashFlowSection({ title, lines, total }: { title: string; lines: Record<string, unknown>[]; total: unknown }) {
  return <section className="data-panel" style={{ marginBottom: 14 }}>
    <div className="panel-toolbar"><div className="panel-title"><strong>{title}</strong><span>{lines.length} item{lines.length === 1 ? "" : "s"}</span></div></div>
    {lines.length ? <div className="table-scroll"><table><tbody>
      {lines.map((line, index) => <tr key={String(line.source_type) || index}><td>{displayValue(line.label)}</td><td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(line.amount)}</td></tr>)}
      <tr className="table-totals-row"><td>Total {title.toLowerCase()}</td><td style={{ textAlign: "right" }}>{formatAmount(total)}</td></tr>
    </tbody></table></div> : <EmptyState title={`No ${title.toLowerCase()}`} description={`No ${title.toLowerCase()} fall within this period.`} />}
  </section>
}
function DetailPanel({ apiUrl, token, path, sourcePath }: { apiUrl: string; token: string | null; path: string; sourcePath?: string }) {
  const detailQuery = useQuery({ queryKey: ["record-detail", apiUrl, path, token], queryFn: async () => (await apiRequest(apiUrl, path, {}, token)).data, enabled: !!token, retry: false })
  const sourceQuery = useQuery({ queryKey: ["record-source", apiUrl, sourcePath, token], queryFn: async () => (await apiRequest(apiUrl, sourcePath!, {}, token)).data, enabled: !!token && !!sourcePath, retry: false })
  if (detailQuery.isLoading) return <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading details from backend…</div>
  if (detailQuery.error) return <ErrorNotice message={readError(detailQuery.error)} />
  return <>
    {sourcePath && <JournalEntrySource query={sourceQuery} />}
    <pre className="response-json">{JSON.stringify(detailQuery.data, null, 2)}</pre>
  </>
}
function JournalEntrySource({ query }: { query: ReturnType<typeof useQuery<unknown>> }) {
  if (query.isLoading) return <div className="detail-loading"><LoaderCircle className="spin" size={16} />Loading the posting behind this entry…</div>
  if (query.error) return <ErrorNotice message={readError(query.error)} />
  const payload = query.data as Record<string, unknown> | undefined
  const sourceType = String(payload?.source_type ?? "")
  const source = payload?.source as Record<string, unknown> | null | undefined
  if (!source) return <div className="notice-banner" role="status"><div className="notice-icon"><AlertCircle size={16} /></div><div><strong>No posting source available</strong><span>{String(payload?.message || "This entry has no linked source record.")}</span></div></div>
  const fd = source.fixed_deposit as Record<string, unknown> | undefined
  const clearedAccruals = (payload?.cleared_accruals as Record<string, unknown>[] | null | undefined) || []
  const rows: [string, unknown][] =
    sourceType === "ACCRUAL" ? [
      ["Fixed deposit", fd?.deposit_number], ["Period", `${displayValue(source.period_start)} → ${displayValue(source.period_end)}`],
      ["Opening principal", formatAmount(source.opening_principal)], ["Annual rate", displayValue(source.annual_rate)],
      ["Day count", displayValue(source.day_count)], ["Day count basis", displayValue(source.day_count_basis)],
      ["Accrued profit", formatAmount(source.accrued_profit)], ["Cumulative profit", formatAmount(source.cumulative_profit)],
      ["Status", displayValue(source.status)],
    ] : sourceType === "FIXED_DEPOSIT" ? [
      ["Fixed deposit", fd?.deposit_number], ["Transaction ref", displayValue(source.transaction_ref)],
      ["Transaction type", displayValue(source.transaction_type)], ["Value date", displayValue(source.value_date)],
      ["Amount", formatAmount(source.amount)], ["SIBK share %", displayValue(fd?.sibk_share_percentage)],
      ["Status", displayValue(source.status)],
    ] : sourceType === "OPENING_BALANCE" ? [
      ["Portfolio", (source.portfolio as Record<string, unknown> | undefined)?.portfolio_code],
      ["File", displayValue(source.file_name)], ["Rows", displayValue(source.row_count)], ["Succeeded", displayValue(source.success_count)],
    ] : []
  return <div className="workflow-card" style={{ marginBottom: 14 }}>
    <div className="panel-title"><strong>Posting source</strong><span>{titleCase(sourceType.toLowerCase())} behind this journal entry's figures</span></div>
    <dl className="detail-fact-list">{rows.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{displayValue(value)}</dd></div>)}</dl>
    {sourceType === "FIXED_DEPOSIT" && clearedAccruals.length > 0 && <>
      <div className="panel-title" style={{ marginTop: 4 }}><strong>Accruals cleared by this payout</strong><span>{clearedAccruals.length} accrual row{clearedAccruals.length === 1 ? "" : "s"} swept into this transaction</span></div>
      <DataTable rows={clearedAccruals} columns={["period_start", "period_end", "day_count", "accrued_profit", "status"]} />
    </>}
  </div>
}
function OutputNotice({ data }: { data: unknown }) { return <div className="output-notice"><div><CheckCircle2 size={18} /><strong>Backend response</strong></div><pre>{typeof data === "string" ? data : JSON.stringify(data, null, 2)}</pre></div> }
function EmptyState({ title, description, action }: { title: string; description: string; action?: React.ReactNode }) { return <div className="empty-state"><div className="empty-icon"><ChartNoAxesCombined size={20} /></div><strong>{title}</strong><p>{description}</p>{action}</div> }
function ErrorNotice({ message }: { message: string }) { return <div className="error-notice"><AlertCircle size={16} /><span>{message}</span></div> }
function ErrorState({ message, onRetry, apiUrl }: { message: string; onRetry: () => void; apiUrl: string }) { const apiError = message.includes("Could not reach") || message.includes("Failed to fetch"); return <div className="error-state"><div className="error-state-icon"><AlertCircle size={20} /></div><strong>{apiError ? "Backend connection failed" : "Could not load records"}</strong><p>{message}</p><span>API URL: <code>{apiUrl}</code></span><button className="secondary-button" onClick={onRetry}><RefreshCw size={15} />Try again</button></div> }
function TableSkeleton() { return <div className="table-skeleton" aria-label="Loading records"><div className="skeleton-row skeleton-head" /><div className="skeleton-row" /><div className="skeleton-row" /><div className="skeleton-row" /></div> }
