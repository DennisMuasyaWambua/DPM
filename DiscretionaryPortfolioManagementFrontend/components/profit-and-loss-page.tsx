'use client'

import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { ChevronLeft, ChevronRight, Download, LoaderCircle, RefreshCw } from "lucide-react"
import { apiRequest, displayValue, unwrapCollection } from "@/lib/api/client"
import {
  EmptyState,
  ErrorState,
  ExpandSignal,
  KpiCard,
  StatementTable,
  downloadCSV,
  formatAmount,
  formatDMY,
  readError,
  titleCase,
  toDMY,
  todayISODate,
  toNumber,
  useAccountGroups,
} from "./report-helpers"

type Granularity = "monthly" | "quarterly" | "annual" | "custom"
type CompareMode = "none" | "previous" | "last_year"

function pad2(value: number) {
  return String(value).padStart(2, "0")
}
function toDMYFromDate(date: Date) {
  return `${pad2(date.getDate())}-${pad2(date.getMonth() + 1)}-${date.getFullYear()}`
}
function quarterOfMonth(month: number) {
  return Math.floor(month / 3) + 1
}
function firstOfMonthISODate() {
  const now = new Date()
  return new Date(now.getFullYear(), now.getMonth(), 1).toISOString().slice(0, 10)
}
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
    let m = unit + delta
    let y = year
    while (m < 0) { m += 12; y -= 1 }
    while (m > 11) { m -= 12; y += 1 }
    return { year: y, unit: m }
  }
  if (granularity === "quarterly") {
    let q = unit + delta
    let y = year
    while (q < 1) { q += 4; y -= 1 }
    while (q > 4) { q -= 4; y += 1 }
    return { year: y, unit: q }
  }
  return { year: year + delta, unit }
}

function usePeriodRangePicker(apiUrl: string, token: string | null) {
  const [periodId, setPeriodId] = useState("")
  const [startDate, setStartDate] = useState(firstOfMonthISODate())
  const [endDate, setEndDate] = useState(todayISODate())
  const periodsQuery = useQuery({
    queryKey: ["accounting-periods", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/accountingperiods", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const periods = unwrapCollection(periodsQuery.data)
  const queryParams = periodId
    ? `period_id=${encodeURIComponent(periodId)}`
    : `start_date=${encodeURIComponent(toDMY(startDate))}&end_date=${encodeURIComponent(toDMY(endDate))}`
  const picker = (
    <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, maxWidth: "none" }}>
      <label className="field-label" style={{ minWidth: 220 }}>
        Accounting period
        <select value={periodId} disabled={!token} onChange={(event) => setPeriodId(event.target.value)}>
          <option value="">Custom range (below)</option>
          {periods.map((item, index) => {
            const row = item as Record<string, unknown>
            const id = String(row.id || "")
            return (
              <option key={id || index} value={id}>
                {displayValue(row.name)} ({formatDMY(row.start_date)} – {formatDMY(row.end_date)})
              </option>
            )
          })}
        </select>
      </label>
      <label className="field-label" style={{ minWidth: 160 }}>
        Start date
        <input type="date" value={startDate} disabled={!token || !!periodId} onChange={(event) => setStartDate(event.target.value)} />
      </label>
      <label className="field-label" style={{ minWidth: 160 }}>
        End date
        <input type="date" value={endDate} disabled={!token || !!periodId} onChange={(event) => setEndDate(event.target.value)} />
      </label>
    </div>
  )
  return { picker, queryParams, periodId, startDate, endDate }
}

export function ProfitAndLossPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const now = new Date()
  const [granularity, setGranularity] = useState<Granularity>("monthly")
  const [year, setYear] = useState(now.getFullYear())
  const [unit, setUnit] = useState(now.getMonth())
  const [compareMode, setCompareMode] = useState<CompareMode>("none")
  const customPicker = usePeriodRangePicker(apiUrl, token)
  const { groupNameByCode } = useAccountGroups(apiUrl, token)
  const [expandSignal, setExpandSignal] = useState<ExpandSignal>(null)

  function changeGranularity(next: Granularity) {
    setGranularity(next)
    setYear(now.getFullYear())
    if (next === "monthly") setUnit(now.getMonth())
    else if (next === "quarterly") setUnit(quarterOfMonth(now.getMonth()))
    else setUnit(0)
  }

  const current = granularity === "custom" ? null : granularityRange(granularity, year, unit)
  const currentParams =
    granularity === "custom" || !current
      ? customPicker.queryParams
      : `start_date=${encodeURIComponent(toDMYFromDate(current.start))}&end_date=${encodeURIComponent(toDMYFromDate(current.end))}`

  const isComparing = granularity !== "custom" && compareMode !== "none"
  const comparisonUnit =
    !isComparing
      ? null
      : compareMode === "previous"
      ? shiftGranularityUnit(granularity as "monthly" | "quarterly" | "annual", year, unit, -1)
      : { year: year - 1, unit }
  const comparisonRange = comparisonUnit && granularity !== "custom" ? granularityRange(granularity, comparisonUnit.year, comparisonUnit.unit) : null
  const comparisonParams = comparisonRange
    ? `start_date=${encodeURIComponent(toDMYFromDate(comparisonRange.start))}&end_date=${encodeURIComponent(toDMYFromDate(comparisonRange.end))}`
    : ""

  const pnlQuery = useQuery({
    queryKey: ["profit-and-loss", apiUrl, token, currentParams],
    queryFn: async () => (await apiRequest(apiUrl, `/api/profitandloss?${currentParams}`, {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const comparisonQuery = useQuery({
    queryKey: ["profit-and-loss-comparison", apiUrl, token, comparisonParams],
    queryFn: async () => (await apiRequest(apiUrl, `/api/profitandloss?${comparisonParams}`, {}, token)).data,
    enabled: !!token && !!comparisonParams,
    retry: false,
  })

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
  const comparisonLabel = isComparing ? comparisonRange?.label : undefined

  function exportCSV() {
    const headers = ["Currency", "Section", "Account code", "Account name", "Amount"]
    const rows: (string | number)[][] = []
    statements.forEach((statement) => {
      const currency = String(statement.currency || "")
      ;((statement.income as Record<string, unknown>[]) || []).forEach((line) =>
        rows.push([currency, "Income", String(line.account_code || ""), String(line.account_name || ""), toNumber(line.amount)])
      )
      ;((statement.expenses as Record<string, unknown>[]) || []).forEach((line) =>
        rows.push([currency, "Expenses", String(line.account_code || ""), String(line.account_name || ""), toNumber(line.amount)])
      )
    })
    downloadCSV(`profit-and-loss-${current?.label || "custom"}.csv`, headers, rows)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">ACCOUNTING</div>
          <h1>Profit & loss statement</h1>
          <p>Income and expenses aggregated across every portfolio for the chosen period, and the net income they produce.</p>
        </div>
        <div className="heading-actions">
          <button className="secondary-button" onClick={() => setExpandSignal({ action: "expand", nonce: Date.now() })}>
            Expand all
          </button>
          <button className="secondary-button" onClick={() => setExpandSignal({ action: "collapse", nonce: Date.now() })}>
            Collapse all
          </button>
          <button className="secondary-button" disabled={!statements.length} onClick={exportCSV}>
            <Download size={14} />
            Export CSV
          </button>
          <button className="secondary-button" disabled={!token} onClick={() => pnlQuery.refetch()}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
      </div>

      <div className="workflow-card" style={{ marginBottom: 14 }}>
        <div className="panel-title">
          <strong>Period</strong>
          <span>Choose how to view this statement</span>
        </div>
        <div className="api-presets" style={{ marginBottom: granularity === "custom" ? 0 : 12 }}>
          {(["monthly", "quarterly", "annual", "custom"] as Granularity[]).map((g) => (
            <button key={g} className="preset-option" onClick={() => changeGranularity(g)}>
              <span className={granularity === g ? "radio-dot selected" : "radio-dot"} />
              <span><b>{titleCase(g)}</b></span>
            </button>
          ))}
        </div>
        {granularity === "custom" ? (
          customPicker.picker
        ) : (
          <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, alignItems: "center", maxWidth: "none" }}>
            <button
              className="secondary-button compact"
              aria-label={`Previous ${unitNoun}`}
              onClick={() => {
                const shifted = shiftGranularityUnit(granularity, year, unit, -1)
                setYear(shifted.year)
                setUnit(shifted.unit)
              }}
            >
              <ChevronLeft size={15} />
            </button>
            <strong style={{ minWidth: 150, textAlign: "center" }}>{current?.label}</strong>
            <button
              className="secondary-button compact"
              aria-label={`Next ${unitNoun}`}
              onClick={() => {
                const shifted = shiftGranularityUnit(granularity, year, unit, 1)
                setYear(shifted.year)
                setUnit(shifted.unit)
              }}
            >
              <ChevronRight size={15} />
            </button>
            <label className="field-label" style={{ minWidth: 240, marginLeft: "auto" }}>
              Compare to
              <select value={compareMode} onChange={(event) => setCompareMode(event.target.value as CompareMode)}>
                <option value="none">No comparison</option>
                <option value="previous">Previous {unitNoun}</option>
                <option value="last_year">Same {unitNoun} last year</option>
              </select>
            </label>
          </div>
        )}
      </div>

      {pnlQuery.isLoading ? (
        <div className="detail-loading">
          <LoaderCircle className="spin" size={18} />
          Loading profit &amp; loss…
        </div>
      ) : pnlQuery.error ? (
        <ErrorState message={readError(pnlQuery.error)} onRetry={() => pnlQuery.refetch()} apiUrl={apiUrl} />
      ) : currencies.length ? (
        currencies.map((currency) => {
          const statement = statements.find((s) => String(s.currency || "") === currency)
          const comparisonStatement = isComparing ? comparisonStatements.find((s) => String(s.currency || "") === currency) : undefined
          return (
            <CurrencyBlock
              key={currency}
              currency={currency}
              statement={statement}
              comparisonStatement={comparisonStatement}
              isComparing={isComparing}
              comparisonLabel={comparisonLabel}
              groupNameByCode={groupNameByCode}
              expandSignal={expandSignal}
            />
          )
        })
      ) : (
        <EmptyState title="No income or expense activity" description="No income or expense postings fall within this period." />
      )}
      {granularity === "custom" && !customPicker.periodId && (
        <p className="field-hint" style={{ marginTop: -6 }}>
          Showing {customPicker.startDate} to {customPicker.endDate}.
        </p>
      )}
    </section>
  )
}

function CurrencyBlock({
  currency,
  statement,
  comparisonStatement,
  isComparing,
  comparisonLabel,
  groupNameByCode,
  expandSignal,
}: {
  currency: string
  statement?: Record<string, unknown>
  comparisonStatement?: Record<string, unknown>
  isComparing: boolean
  comparisonLabel?: string
  groupNameByCode: Record<string, string>
  expandSignal: ExpandSignal
}) {
  const curIncome = (statement?.income as Record<string, unknown>[] | null | undefined) || []
  const curExpenses = (statement?.expenses as Record<string, unknown>[] | null | undefined) || []
  const cmpIncome = (comparisonStatement?.income as Record<string, unknown>[] | null | undefined) || []
  const cmpExpenses = (comparisonStatement?.expenses as Record<string, unknown>[] | null | undefined) || []

  const totalIncome = toNumber(statement?.total_income)
  const totalExpenses = toNumber(statement?.total_expenses)
  const netIncome = toNumber(statement?.net_income)
  const cmpTotalIncome = toNumber(comparisonStatement?.total_income)
  const cmpTotalExpenses = toNumber(comparisonStatement?.total_expenses)
  const cmpNetIncome = toNumber(comparisonStatement?.net_income)

  const incomeGroups = useMemo(() => mergeAndGroup(curIncome, cmpIncome, groupNameByCode), [curIncome, cmpIncome, groupNameByCode])
  const expenseGroups = useMemo(() => mergeAndGroup(curExpenses, cmpExpenses, groupNameByCode), [curExpenses, cmpExpenses, groupNameByCode])

  return (
    <div style={{ marginBottom: 20 }}>
      <div className="metrics-grid" style={{ marginBottom: 14 }}>
        <KpiCard label={`Total income (${currency})`} value={formatAmount(totalIncome)} trend={isComparing ? trendFor(totalIncome, cmpTotalIncome) : null} />
        <KpiCard label={`Total expenses (${currency})`} value={formatAmount(totalExpenses)} trend={isComparing ? trendFor(totalExpenses, cmpTotalExpenses, true) : null} />
        <KpiCard label={`Net income (${currency})`} value={formatAmount(netIncome)} trend={isComparing ? trendFor(netIncome, cmpNetIncome) : null} />
      </div>
      <StatementTable
        title="Revenue and income"
        groups={incomeGroups}
        total={totalIncome}
        comparisonTotal={cmpTotalIncome}
        comparisonLabel={comparisonLabel}
        basisLabel="% of revenue"
        basisValue={totalIncome}
        showComparison={isComparing}
        expandSignal={expandSignal}
      />
      <StatementTable
        title="Expenses"
        groups={expenseGroups}
        total={totalExpenses}
        comparisonTotal={cmpTotalExpenses}
        comparisonLabel={comparisonLabel}
        basisLabel="% of revenue"
        basisValue={totalIncome}
        expandSignal={expandSignal}
        showComparison={isComparing}
      />
    </div>
  )
}

function trendFor(current: number, comparison: number, expenseStyle = false) {
  const change = current - comparison
  const pct = comparison !== 0 ? (change / Math.abs(comparison)) * 100 : null
  const positive = expenseStyle ? change <= 0 : change >= 0
  return { positive, text: `${formatAmount(Math.abs(change))} (${pct === null ? "—" : `${pct >= 0 ? "+" : ""}${pct.toFixed(1)}%`}) vs comparison` }
}

function mergeAndGroup(
  current: Record<string, unknown>[],
  comparison: Record<string, unknown>[],
  groupNameByCode: Record<string, string>
) {
  const byCode = new Map<string, { account_code: string; account_name: string; current: number; comparison: number }>()
  current.forEach((line) => {
    const code = String(line.account_code || "")
    byCode.set(code, { account_code: code, account_name: String(line.account_name || ""), current: toNumber(line.amount), comparison: 0 })
  })
  comparison.forEach((line) => {
    const code = String(line.account_code || "")
    const existing = byCode.get(code)
    if (existing) existing.comparison = toNumber(line.amount)
    else byCode.set(code, { account_code: code, account_name: String(line.account_name || ""), current: 0, comparison: toNumber(line.amount) })
  })
  const byGroup = new Map<string, { code: string; name: string; current: number; comparison: number }[]>()
  byCode.forEach((line) => {
    const groupName = groupNameByCode[line.account_code] || "Other"
    const entry = { code: line.account_code, name: line.account_name, current: line.current, comparison: line.comparison }
    const existing = byGroup.get(groupName)
    if (existing) existing.push(entry)
    else byGroup.set(groupName, [entry])
  })
  return Array.from(byGroup.entries()).map(([groupName, lines]) => ({
    groupName,
    lines: lines.sort((a, b) => a.code.localeCompare(b.code)),
  }))
}
