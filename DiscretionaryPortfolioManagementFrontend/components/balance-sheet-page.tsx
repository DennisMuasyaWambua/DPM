'use client'

import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { AlertCircle, Download, LoaderCircle, RefreshCw } from "lucide-react"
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
  toDMY,
  todayISODate,
  toNumber,
  useAccountGroups,
} from "./report-helpers"

type CompareMode = "none" | "last_year" | "custom"

export function BalanceSheetPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const [periodId, setPeriodId] = useState("")
  const [asOfDate, setAsOfDate] = useState(todayISODate())
  const [compareMode, setCompareMode] = useState<CompareMode>("none")
  const [expandSignal, setExpandSignal] = useState<ExpandSignal>(null)
  const [compareDate, setCompareDate] = useState(() => {
    const date = new Date()
    date.setFullYear(date.getFullYear() - 1)
    return date.toISOString().slice(0, 10)
  })

  const periodsQuery = useQuery({
    queryKey: ["accounting-periods", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/accountingperiods", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const periods = unwrapCollection(periodsQuery.data)
  const { groupNameByCode } = useAccountGroups(apiUrl, token)

  const queryPath = periodId
    ? `/api/balancesheet?period_id=${encodeURIComponent(periodId)}`
    : `/api/balancesheet?as_of=${encodeURIComponent(toDMY(asOfDate))}`
  const sheetQuery = useQuery({
    queryKey: ["balance-sheet", apiUrl, token, periodId, asOfDate],
    queryFn: async () => (await apiRequest(apiUrl, queryPath, {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const sheet = sheetQuery.data as Record<string, unknown> | undefined

  const isComparing = compareMode !== "none"
  const effectiveCompareDate = compareMode === "last_year" ? shiftYearBack(asOfDate) : compareDate
  const comparePath = `/api/balancesheet?as_of=${encodeURIComponent(toDMY(effectiveCompareDate))}`
  const compareQuery = useQuery({
    queryKey: ["balance-sheet-compare", apiUrl, token, effectiveCompareDate],
    queryFn: async () => (await apiRequest(apiUrl, comparePath, {}, token)).data,
    enabled: !!token && isComparing,
    retry: false,
  })
  const compareSheet = compareQuery.data as Record<string, unknown> | undefined

  const assets = (sheet?.assets as Record<string, unknown>[] | null | undefined) || []
  const liabilities = (sheet?.liabilities as Record<string, unknown>[] | null | undefined) || []
  const equity = (sheet?.equity as Record<string, unknown>[] | null | undefined) || []
  const balanced = sheet?.balanced !== false

  const totalAssets = toNumber(sheet?.total_assets)
  const totalLiabilities = toNumber(sheet?.total_liabilities)
  const totalEquity = toNumber(sheet?.total_equity)
  const totalLE = toNumber(sheet?.total_liabilities_and_equity)

  const cmpTotalAssets = toNumber(compareSheet?.total_assets)
  const cmpTotalLiabilities = toNumber(compareSheet?.total_liabilities)
  const cmpTotalEquity = toNumber(compareSheet?.total_equity)

  function mergeLines(
    current: Record<string, unknown>[],
    comparison: Record<string, unknown>[]
  ) {
    const byCode = new Map<string, { account_code: string; account_name: string; current: number; comparison: number }>()
    current.forEach((line) => {
      const code = String(line.account_code || "")
      byCode.set(code, { account_code: code, account_name: String(line.account_name || ""), current: toNumber(line.balance), comparison: 0 })
    })
    comparison.forEach((line) => {
      const code = String(line.account_code || "")
      const existing = byCode.get(code)
      if (existing) existing.comparison = toNumber(line.balance)
      else byCode.set(code, { account_code: code, account_name: String(line.account_name || ""), current: 0, comparison: toNumber(line.balance) })
    })
    return Array.from(byCode.values())
  }

  const assetLines = useMemo(
    () => mergeLines(assets, (compareSheet?.assets as Record<string, unknown>[] | null | undefined) || []),
    [assets, compareSheet]
  )
  const liabilityLines = useMemo(
    () => mergeLines(liabilities, (compareSheet?.liabilities as Record<string, unknown>[] | null | undefined) || []),
    [liabilities, compareSheet]
  )
  const equityLines = useMemo(
    () => mergeLines(equity, (compareSheet?.equity as Record<string, unknown>[] | null | undefined) || []),
    [equity, compareSheet]
  )

  const assetGroups = useMemo(() => groupLines(assetLines, groupNameByCode), [assetLines, groupNameByCode])
  const liabilityGroups = useMemo(() => groupLines(liabilityLines, groupNameByCode), [liabilityLines, groupNameByCode])
  const equityGroups = useMemo(() => groupLines(equityLines, groupNameByCode), [equityLines, groupNameByCode])

  const compareLabel = isComparing ? `as of ${formatDMY(effectiveCompareDate)}` : undefined

  function exportCSV() {
    const headers = ["Section", "Account code", "Account name", "Balance"]
    const rows: (string | number)[][] = []
    const push = (section: string, lines: Record<string, unknown>[]) =>
      lines.forEach((line) => rows.push([section, String(line.account_code || ""), String(line.account_name || ""), toNumber(line.balance)]))
    push("Assets", assets)
    push("Liabilities", liabilities)
    push("Equity", equity)
    downloadCSV(`balance-sheet-${displayValue(sheet?.as_of)}.csv`, headers, rows)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">ACCOUNTING</div>
          <h1>Balance sheet</h1>
          <p>SIBK's overall financial position — assets, liabilities and equity aggregated across every portfolio — as of a chosen period end.</p>
        </div>
        <div className="heading-actions">
          <button className="secondary-button" onClick={() => setExpandSignal({ action: "expand", nonce: Date.now() })}>
            Expand all
          </button>
          <button className="secondary-button" onClick={() => setExpandSignal({ action: "collapse", nonce: Date.now() })}>
            Collapse all
          </button>
          <button className="secondary-button" disabled={!sheet} onClick={exportCSV}>
            <Download size={14} />
            Export CSV
          </button>
          <button className="secondary-button" disabled={!token} onClick={() => sheetQuery.refetch()}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
      </div>

      <div className="workflow-card" style={{ marginBottom: 14 }}>
        <div className="panel-title">
          <strong>Reporting date & comparison</strong>
          <span>Choose an accounting period, or pick an exact date, and optionally compare against another date</span>
        </div>
        <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, maxWidth: "none", alignItems: "end" }}>
          <label className="field-label" style={{ minWidth: 220 }}>
            Accounting period
            <select value={periodId} disabled={!token} onChange={(event) => setPeriodId(event.target.value)}>
              <option value="">Custom date (below)</option>
              {periods.map((item, index) => {
                const row = item as Record<string, unknown>
                const id = String(row.id || "")
                return (
                  <option key={id || index} value={id}>
                    {displayValue(row.name)} ({formatDMY(row.end_date)})
                  </option>
                )
              })}
            </select>
          </label>
          <label className="field-label" style={{ minWidth: 180 }}>
            Or an exact date
            <input type="date" value={asOfDate} disabled={!token || !!periodId} onChange={(event) => setAsOfDate(event.target.value)} />
          </label>
          <label className="field-label" style={{ minWidth: 200 }}>
            Compare to
            <select value={compareMode} onChange={(event) => setCompareMode(event.target.value as CompareMode)}>
              <option value="none">No comparison</option>
              <option value="last_year">Same date last year</option>
              <option value="custom">Custom date</option>
            </select>
          </label>
          {compareMode === "custom" && (
            <label className="field-label" style={{ minWidth: 180 }}>
              Comparison date
              <input type="date" value={compareDate} onChange={(event) => setCompareDate(event.target.value)} />
            </label>
          )}
        </div>
      </div>

      {sheetQuery.isLoading ? (
        <div className="detail-loading">
          <LoaderCircle className="spin" size={18} />
          Loading balance sheet…
        </div>
      ) : sheetQuery.error ? (
        <ErrorState message={readError(sheetQuery.error)} onRetry={() => sheetQuery.refetch()} apiUrl={apiUrl} />
      ) : (
        <>
          {!balanced && (
            <div className="warning-strip" style={{ marginBottom: 14 }}>
              <AlertCircle size={17} />
              Assets do not equal liabilities + equity for this statement — check for unposted or out-of-period entries.
            </div>
          )}
          <div className="metrics-grid" style={{ marginBottom: 14 }}>
            <KpiCard
              label="Total assets"
              value={formatAmount(totalAssets)}
              note={`As of ${displayValue(sheet?.as_of)}`}
              trend={isComparing ? trendFor(totalAssets, cmpTotalAssets) : null}
            />
            <KpiCard label="Total liabilities" value={formatAmount(totalLiabilities)} trend={isComparing ? trendFor(totalLiabilities, cmpTotalLiabilities) : null} />
            <KpiCard label="Total equity" value={formatAmount(totalEquity)} trend={isComparing ? trendFor(totalEquity, cmpTotalEquity) : null} />
            <KpiCard label="Liabilities + equity" value={formatAmount(totalLE)} note={balanced ? "Balanced" : "Not balanced"} />
          </div>

          <StatementTable
            title="Assets"
            groups={assetGroups}
            total={totalAssets}
            comparisonTotal={cmpTotalAssets}
            comparisonLabel={compareLabel}
            basisLabel="% of assets"
            basisValue={totalAssets}
            showComparison={isComparing}
            expandSignal={expandSignal}
          />
          <StatementTable
            title="Liabilities"
            groups={liabilityGroups}
            total={totalLiabilities}
            comparisonTotal={cmpTotalLiabilities}
            comparisonLabel={compareLabel}
            basisLabel="% of assets"
            basisValue={totalAssets}
            showComparison={isComparing}
            expandSignal={expandSignal}
          />
          <StatementTable
            title="Equity"
            groups={equityGroups}
            total={totalEquity}
            comparisonTotal={cmpTotalEquity}
            comparisonLabel={compareLabel}
            basisLabel="% of assets"
            basisValue={totalAssets}
            showComparison={isComparing}
            expandSignal={expandSignal}
          />
        </>
      )}
    </section>
  )
}

function trendFor(current: number, comparison: number) {
  const change = current - comparison
  const pct = comparison !== 0 ? (change / Math.abs(comparison)) * 100 : null
  return { positive: change >= 0, text: `${formatAmount(Math.abs(change))} (${pct === null ? "—" : `${pct >= 0 ? "+" : ""}${pct.toFixed(1)}%`}) vs comparison` }
}

function shiftYearBack(iso: string) {
  const date = new Date(iso)
  date.setFullYear(date.getFullYear() - 1)
  return date.toISOString().slice(0, 10)
}

function groupLines(
  lines: { account_code: string; account_name: string; current: number; comparison: number }[],
  groupNameByCode: Record<string, string>
) {
  const byGroup = new Map<string, { account_code: string; account_name: string; current: number; comparison: number }[]>()
  lines.forEach((line) => {
    const groupName = groupNameByCode[line.account_code] || "Other"
    const existing = byGroup.get(groupName)
    if (existing) existing.push(line)
    else byGroup.set(groupName, [line])
  })
  return Array.from(byGroup.entries()).map(([groupName, groupLines]) => ({
    groupName,
    lines: groupLines
      .map((l) => ({ code: l.account_code, name: l.account_name, current: l.current, comparison: l.comparison }))
      .sort((a, b) => a.code.localeCompare(b.code)),
  }))
}
