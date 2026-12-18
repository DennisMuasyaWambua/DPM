'use client'

import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { ArrowRightLeft, Download, LoaderCircle, RefreshCw } from "lucide-react"
import { apiRequest, displayValue, unwrapCollection } from "@/lib/api/client"
import {
  EmptyState,
  ErrorState,
  KpiCard,
  downloadCSV,
  formatAmount,
  formatDMY,
  readError,
  toDMY,
  todayISODate,
  toNumber,
} from "./report-helpers"

type CompareMode = "none" | "previous" | "last_year"

function firstOfMonthISODate() {
  const now = new Date()
  return new Date(now.getFullYear(), now.getMonth(), 1).toISOString().slice(0, 10)
}

function shiftRange(startISO: string, endISO: string, mode: "previous" | "last_year") {
  const start = new Date(startISO)
  const end = new Date(endISO)
  if (mode === "last_year") {
    const s = new Date(start)
    const e = new Date(end)
    s.setFullYear(s.getFullYear() - 1)
    e.setFullYear(e.getFullYear() - 1)
    return { start: s, end: e }
  }
  const durationDays = Math.round((end.getTime() - start.getTime()) / 86400000) + 1
  const newEnd = new Date(start)
  newEnd.setDate(newEnd.getDate() - 1)
  const newStart = new Date(newEnd)
  newStart.setDate(newStart.getDate() - durationDays + 1)
  return { start: newStart, end: newEnd }
}

function fmtRangeLabel(start: Date, end: Date) {
  return `${formatDMY(start.toISOString())} to ${formatDMY(end.toISOString())}`
}

export function CashFlowPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const [periodId, setPeriodId] = useState("")
  const [startDate, setStartDate] = useState(firstOfMonthISODate())
  const [endDate, setEndDate] = useState(todayISODate())
  const [compareMode, setCompareMode] = useState<CompareMode>("none")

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

  const cashFlowQuery = useQuery({
    queryKey: ["cash-flow-statement", apiUrl, token, queryParams],
    queryFn: async () => (await apiRequest(apiUrl, `/api/cashflowstatement?${queryParams}`, {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const payload = cashFlowQuery.data as Record<string, unknown> | undefined
  const statements = (payload?.statements as Record<string, unknown>[] | null | undefined) || []
  const resolvedStart = String(payload?.start_date || startDate)
  const resolvedEnd = String(payload?.end_date || endDate)

  const isComparing = compareMode !== "none" && !periodId
  const comparisonRange = isComparing ? shiftRange(resolvedStart, resolvedEnd, compareMode as "previous" | "last_year") : null
  const comparisonParams = comparisonRange
    ? `start_date=${encodeURIComponent(toDMY(comparisonRange.start.toISOString().slice(0, 10)))}&end_date=${encodeURIComponent(toDMY(comparisonRange.end.toISOString().slice(0, 10)))}`
    : ""
  const comparisonQuery = useQuery({
    queryKey: ["cash-flow-statement-compare", apiUrl, token, comparisonParams],
    queryFn: async () => (await apiRequest(apiUrl, `/api/cashflowstatement?${comparisonParams}`, {}, token)).data,
    enabled: !!token && !!comparisonParams,
    retry: false,
  })
  const comparisonPayload = comparisonQuery.data as Record<string, unknown> | undefined
  const comparisonStatements = (comparisonPayload?.statements as Record<string, unknown>[] | null | undefined) || []
  const comparisonLabel = comparisonRange ? fmtRangeLabel(comparisonRange.start, comparisonRange.end) : undefined

  function exportCSV() {
    const headers = ["Account", "Currency", "Section", "Label", "Amount"]
    const rows: (string | number)[][] = []
    statements.forEach((statement) => {
      const account = String(statement.account_name || "")
      const currency = String(statement.currency || "")
      ;((statement.operating_activities as Record<string, unknown>[]) || []).forEach((line) =>
        rows.push([account, currency, "Operating", String(line.label || ""), toNumber(line.amount)])
      )
      ;((statement.other_activities as Record<string, unknown>[]) || []).forEach((line) =>
        rows.push([account, currency, "Other", String(line.label || ""), toNumber(line.amount)])
      )
    })
    downloadCSV(`cash-flow-${resolvedStart}-to-${resolvedEnd}.csv`, headers, rows)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">ACCOUNTING · FINANCIAL REPORTS</div>
          <h1>Cash flow statement</h1>
          <p>Movements of custody cash, aggregated across every portfolio, for the chosen period. Built only from what the system actually journals to cash.</p>
        </div>
        <div className="heading-actions">
          <button className="secondary-button" disabled={!statements.length} onClick={exportCSV}>
            <Download size={14} />
            Export CSV
          </button>
          <button className="secondary-button" disabled={!token} onClick={() => cashFlowQuery.refetch()}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
      </div>

      <div className="workflow-card" style={{ marginBottom: 14 }}>
        <div className="panel-title">
          <strong>Period &amp; comparison</strong>
          <span>Choose an accounting period, or pick an exact date range</span>
        </div>
        <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, maxWidth: "none", alignItems: "end" }}>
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
          <label className="field-label" style={{ minWidth: 200 }}>
            Compare to
            <select value={compareMode} disabled={!!periodId} onChange={(event) => setCompareMode(event.target.value as CompareMode)}>
              <option value="none">No comparison</option>
              <option value="previous">Previous period (same length)</option>
              <option value="last_year">Same period last year</option>
            </select>
          </label>
        </div>
        {periodId && compareMode !== "none" && <p className="field-hint">Comparison is only available with a custom date range, not an accounting period.</p>}
      </div>

      {cashFlowQuery.isLoading ? (
        <div className="detail-loading">
          <LoaderCircle className="spin" size={18} />
          Loading cash flow statement…
        </div>
      ) : cashFlowQuery.error ? (
        <ErrorState message={readError(cashFlowQuery.error)} onRetry={() => cashFlowQuery.refetch()} apiUrl={apiUrl} />
      ) : statements.length ? (
        statements.map((statement, index) => {
          const comparisonStatement = isComparing
            ? comparisonStatements.find((s) => String(s.account_code || "") === String(statement.account_code || ""))
            : undefined
          return (
            <AccountBlock
              key={String(statement.account_code) || index}
              statement={statement}
              comparisonStatement={comparisonStatement}
              isComparing={isComparing}
              comparisonLabel={comparisonLabel}
            />
          )
        })
      ) : (
        <EmptyState title="No cash movement" description="No cash account postings fall within this period." />
      )}
      {!periodId && (
        <p className="field-hint" style={{ marginTop: -6 }}>
          Showing {resolvedStart} to {resolvedEnd}.
        </p>
      )}
    </section>
  )
}

function AccountBlock({
  statement,
  comparisonStatement,
  isComparing,
  comparisonLabel,
}: {
  statement: Record<string, unknown>
  comparisonStatement?: Record<string, unknown>
  isComparing: boolean
  comparisonLabel?: string
}) {
  const currency = String(statement.currency || "")
  const operating = (statement.operating_activities as Record<string, unknown>[] | null | undefined) || []
  const other = (statement.other_activities as Record<string, unknown>[] | null | undefined) || []
  const cmpOperating = (comparisonStatement?.operating_activities as Record<string, unknown>[] | null | undefined) || []
  const cmpOther = (comparisonStatement?.other_activities as Record<string, unknown>[] | null | undefined) || []

  const opening = toNumber(statement.opening_balance)
  const netChange = toNumber(statement.net_change_in_cash)
  const closing = toNumber(statement.closing_balance)
  const cmpNetChange = toNumber(comparisonStatement?.net_change_in_cash)

  return (
    <div style={{ marginBottom: 20 }}>
      <div className="metrics-grid" style={{ marginBottom: 14 }}>
        <KpiCard label="Opening balance" value={formatAmount(opening)} note={`${displayValue(statement.account_name)} (${currency})`} icon={<ArrowRightLeft size={17} />} />
        <KpiCard
          label="Net change in cash"
          value={formatAmount(netChange)}
          trend={isComparing ? { positive: netChange - cmpNetChange >= 0, text: `${formatAmount(Math.abs(netChange - cmpNetChange))} vs ${comparisonLabel}` } : null}
          icon={<ArrowRightLeft size={17} />}
        />
        <KpiCard label="Closing balance" value={formatAmount(closing)} icon={<ArrowRightLeft size={17} />} />
      </div>
      <MovementTable title="Operating activities" lines={operating} comparisonLines={cmpOperating} total={toNumber(statement.total_operating)} comparisonTotal={toNumber(comparisonStatement?.total_operating)} isComparing={isComparing} comparisonLabel={comparisonLabel} />
      <MovementTable title="Other activities" lines={other} comparisonLines={cmpOther} total={toNumber(statement.total_other)} comparisonTotal={toNumber(comparisonStatement?.total_other)} isComparing={isComparing} comparisonLabel={comparisonLabel} />
      <p className="field-hint">
        Only fixed-deposit profit receipts (operating) and opening-balance cutover imports (other) are journaled to cash in this system — placing or maturing a deposit's principal
        isn't, so no investing activities appear here.
      </p>
    </div>
  )
}

function MovementTable({
  title,
  lines,
  comparisonLines,
  total,
  comparisonTotal,
  isComparing,
  comparisonLabel,
}: {
  title: string
  lines: Record<string, unknown>[]
  comparisonLines: Record<string, unknown>[]
  total: number
  comparisonTotal: number
  isComparing: boolean
  comparisonLabel?: string
}) {
  const merged = useMemo(() => {
    const bySource = new Map<string, { label: string; current: number; comparison: number }>()
    lines.forEach((line) => {
      const source = String(line.source_type || line.label || "")
      bySource.set(source, { label: String(line.label || ""), current: toNumber(line.amount), comparison: 0 })
    })
    comparisonLines.forEach((line) => {
      const source = String(line.source_type || line.label || "")
      const existing = bySource.get(source)
      if (existing) existing.comparison = toNumber(line.amount)
      else bySource.set(source, { label: String(line.label || ""), current: 0, comparison: toNumber(line.amount) })
    })
    return Array.from(bySource.values())
  }, [lines, comparisonLines])

  return (
    <section className="data-panel" style={{ marginBottom: 14 }}>
      <div className="panel-toolbar">
        <div className="panel-title">
          <strong>{title}</strong>
          <span>
            {merged.length} item{merged.length === 1 ? "" : "s"}
            {isComparing ? ` · vs ${comparisonLabel}` : ""}
          </span>
        </div>
      </div>
      {merged.length ? (
        <div className="table-scroll">
          <table>
            {isComparing && (
              <thead>
                <tr>
                  <th />
                  <th style={{ textAlign: "right" }}>Current</th>
                  <th style={{ textAlign: "right" }}>Comparison</th>
                  <th style={{ textAlign: "right" }}>Change</th>
                </tr>
              </thead>
            )}
            <tbody>
              {merged.map((line, index) => {
                const change = line.current - line.comparison
                return (
                  <tr key={line.label || index}>
                    <td>{line.label}</td>
                    <td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(line.current)}</td>
                    {isComparing && <td style={{ textAlign: "right" }}>{formatAmount(line.comparison)}</td>}
                    {isComparing && (
                      <td style={{ textAlign: "right", color: change >= 0 ? "#2d766b" : "#c0392b" }}>
                        {change >= 0 ? "+" : ""}
                        {formatAmount(change)}
                      </td>
                    )}
                  </tr>
                )
              })}
              <tr className="table-totals-row">
                <td>Total {title.toLowerCase()}</td>
                <td style={{ textAlign: "right" }}>{formatAmount(total)}</td>
                {isComparing && <td style={{ textAlign: "right" }}>{formatAmount(comparisonTotal)}</td>}
                {isComparing && (
                  <td style={{ textAlign: "right" }}>
                    {total - comparisonTotal >= 0 ? "+" : ""}
                    {formatAmount(total - comparisonTotal)}
                  </td>
                )}
              </tr>
            </tbody>
          </table>
        </div>
      ) : (
        <EmptyState title={`No ${title.toLowerCase()}`} description={`No ${title.toLowerCase()} fall within this period.`} />
      )}
    </section>
  )
}
