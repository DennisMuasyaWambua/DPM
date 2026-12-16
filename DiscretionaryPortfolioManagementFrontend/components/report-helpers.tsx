'use client'

import { Fragment, useEffect, useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { AlertCircle, ChevronDown, ChevronRight } from "lucide-react"
import { apiRequest, displayValue, unwrapCollection } from "@/lib/api/client"

export function getId(record: unknown) {
  if (!record || typeof record !== "object") return ""
  const row = record as Record<string, unknown>
  return String(row.id ?? row.account_code ?? row.portfolio_id ?? row.transaction_id ?? "")
}

export function readError(error: unknown) {
  return error instanceof Error ? error.message : "Something went wrong."
}

export function toNumber(value: unknown): number {
  if (value === null || value === undefined || value === "") return 0
  const num = typeof value === "number" ? value : parseFloat(String(value))
  return Number.isNaN(num) ? 0 : num
}

export function formatAmount(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—"
  const num = typeof value === "number" ? value : parseFloat(String(value))
  if (Number.isNaN(num)) return displayValue(value)
  return num.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

export function parseISODate(value: unknown): Date | null {
  if (value === null || value === undefined || value === "") return null
  const date = new Date(String(value))
  return Number.isNaN(date.getTime()) ? null : date
}

export function formatDMY(value: unknown): string {
  const date = parseISODate(value)
  if (!date) return "—"
  return `${String(date.getDate()).padStart(2, "0")}-${String(date.getMonth() + 1).padStart(2, "0")}-${date.getFullYear()}`
}

export function todayISODate() {
  return new Date().toISOString().slice(0, 10)
}

export function toDMY(iso: string) {
  return iso.split("-").reverse().join("-")
}

export function titleCase(value: string) {
  return value.replaceAll("-", " ").replace(/\b\w/g, (letter) => letter.toUpperCase())
}

export function EmptyState({ title, description }: { title: string; description: string }) {
  return (
    <div className="empty-state">
      <strong>{title}</strong>
      <p>{description}</p>
    </div>
  )
}

export function ErrorState({ message, onRetry, apiUrl }: { message: string; onRetry: () => void; apiUrl: string }) {
  return (
    <div className="error-state">
      <div className="error-state-icon"><AlertCircle size={18} /></div>
      <strong>Error loading data</strong>
      <p>{message}</p>
      <div>
        <button className="secondary-button" onClick={onRetry}>Retry</button>
      </div>
      <span>Connected to: {apiUrl}</span>
    </div>
  )
}

export function TableSkeleton() {
  return <div className="table-skeleton"><div style={{ height: 140, background: "#f3f5f7", borderRadius: 6 }} /></div>
}

export function KpiCard({
  label,
  value,
  note,
  trend,
  icon,
}: {
  label: string
  value: string
  note?: string
  trend?: { positive: boolean; text: string } | null
  icon?: React.ReactNode
}) {
  return (
    <article className="metric-card">
      <div className="metric-top">
        <span>{label}</span>
        {icon && <div className="metric-icon">{icon}</div>}
      </div>
      <strong>{value}</strong>
      {trend ? (
        <span className="metric-note" style={{ color: trend.positive ? "#2d766b" : "#c0392b" }}>
          {trend.positive ? "▲" : "▼"} {trend.text}
        </span>
      ) : note ? (
        <span className="metric-note">{note}</span>
      ) : null}
    </article>
  )
}

export function downloadCSV(filename: string, headers: string[], rows: (string | number)[][]) {
  const escape = (value: string | number) => {
    const str = String(value)
    return /[",\n]/.test(str) ? `"${str.replace(/"/g, '""')}"` : str
  }
  const csv = [headers.map(escape).join(","), ...rows.map((row) => row.map(escape).join(","))].join("\n")
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement("a")
  anchor.href = url
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(url)
}

// --- Chart of accounts grouping --------------------------------------------
// The backend's statement endpoints (balance sheet, P&L) return flat
// {account_code, account_name, balance/amount} lines with no group info.
// The chart of accounts itself DOES carry a real three-tier hierarchy
// (Class -> Group -> Account via parent_account_id), so rather than
// inventing a classification (e.g. "current" vs "non-current") that the
// data model doesn't have, we derive each line's real parent Group from
// the chart of accounts and use that for the nested/expandable look.

type CoaRecord = {
  id: string
  account_code: string
  account_name: string
  level: string
  parent_account_id: string | null
}

export function useAccountGroups(apiUrl: string, token: string | null) {
  const query = useQuery({
    queryKey: ["chart-of-accounts-for-grouping", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/getchartofaccounts", {}, token)).data,
    enabled: !!token,
    retry: false,
    staleTime: 5 * 60 * 1000,
  })

  const groupNameByCode = useMemo(() => {
    const records = unwrapCollection(query.data) as unknown as CoaRecord[]
    const byId = new Map<string, CoaRecord>()
    records.forEach((record) => byId.set(record.id, record))

    const result: Record<string, string> = {}
    records.forEach((record) => {
      let cursor: CoaRecord | undefined = record
      let safety = 0
      while (cursor && safety < 10) {
        if (cursor.level === "Group") {
          result[record.account_code] = cursor.account_name
          return
        }
        cursor = cursor.parent_account_id ? byId.get(cursor.parent_account_id) : undefined
        safety += 1
      }
      result[record.account_code] = "Other"
    })
    return result
  }, [query.data])

  return { groupNameByCode, isLoading: query.isLoading }
}

export type StatementLine = { code: string; name: string; current: number; comparison?: number }
export type StatementGroup = { groupName: string; lines: StatementLine[] }

export function groupStatementLines(
  lines: { account_code?: unknown; account_name?: unknown; current: number; comparison?: number }[],
  groupNameByCode: Record<string, string>
): StatementGroup[] {
  const byGroup = new Map<string, StatementLine[]>()
  lines.forEach((line) => {
    const code = String(line.account_code || "")
    const groupName = groupNameByCode[code] || "Other"
    const entry: StatementLine = { code, name: String(line.account_name || ""), current: line.current, comparison: line.comparison }
    const existing = byGroup.get(groupName)
    if (existing) existing.push(entry)
    else byGroup.set(groupName, [entry])
  })
  return Array.from(byGroup.entries()).map(([groupName, groupLines]) => ({
    groupName,
    lines: groupLines.sort((a, b) => a.code.localeCompare(b.code)),
  }))
}

function sumBy(lines: StatementLine[], key: "current" | "comparison") {
  return lines.reduce((sum, line) => sum + (key === "current" ? line.current : line.comparison || 0), 0)
}

export type ExpandSignal = { action: "expand" | "collapse"; nonce: number } | null

export function StatementTable({
  title,
  groups,
  total,
  comparisonTotal,
  comparisonLabel,
  basisLabel,
  basisValue,
  showComparison,
  expandSignal,
}: {
  title: string
  groups: StatementGroup[]
  total: number
  comparisonTotal?: number
  comparisonLabel?: string
  basisLabel: string
  basisValue: number
  showComparison: boolean
  expandSignal?: ExpandSignal
}) {
  const lineCount = groups.reduce((sum, group) => sum + group.lines.length, 0)
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({})

  useEffect(() => {
    if (!expandSignal) return
    const next: Record<string, boolean> = {}
    groups.forEach((group) => { next[group.groupName] = expandSignal.action === "collapse" })
    setCollapsed(next)
    // Only re-run when the signal itself changes (a new click), not on every groups re-render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [expandSignal])

  function toggleGroup(groupName: string) {
    setCollapsed((prev) => ({ ...prev, [groupName]: !prev[groupName] }))
  }

  function pctOfBasis(value: number) {
    if (!basisValue) return "—"
    return `${((value / basisValue) * 100).toFixed(1)}%`
  }

  function variance(current: number, comparison: number) {
    const change = current - comparison
    const pct = comparison !== 0 ? (change / Math.abs(comparison)) * 100 : null
    return { change, pct }
  }

  return (
    <section className="data-panel" style={{ marginBottom: 14 }}>
      <div className="panel-toolbar">
        <div className="panel-title">
          <strong>{title}</strong>
          <span>
            {lineCount} account{lineCount === 1 ? "" : "s"}
            {comparisonLabel ? ` · vs ${comparisonLabel}` : ""}
          </span>
        </div>
      </div>
      {lineCount ? (
        <div className="table-scroll">
          <table className="report-table">
            <thead>
              <tr>
                <th>Account / line item</th>
                <th className="num-col">Current</th>
                {showComparison && <th className="num-col">{comparisonLabel || "Comparison"}</th>}
                {showComparison && <th className="num-col">Variance ($)</th>}
                {showComparison && <th className="num-col">Variance (%)</th>}
                <th className="num-col">{basisLabel}</th>
              </tr>
            </thead>
            <tbody>
              {groups.map((group) => {
                const groupCurrent = sumBy(group.lines, "current")
                const groupComparison = sumBy(group.lines, "comparison")
                const groupVariance = variance(groupCurrent, groupComparison)
                const isCollapsed = Boolean(collapsed[group.groupName])
                return (
                  <Fragment key={group.groupName}>
                    <tr className="group-row" style={{ cursor: "pointer" }} onClick={() => toggleGroup(group.groupName)}>
                      <td colSpan={showComparison ? 6 : 2}>
                        <span className="group-chevron">{isCollapsed ? <ChevronRight size={13} /> : <ChevronDown size={13} />}</span>
                        {group.groupName}
                      </td>
                    </tr>
                    {!isCollapsed && group.lines.map((line) => {
                      const lineVariance = variance(line.current, line.comparison || 0)
                      return (
                        <tr key={line.code}>
                          <td className="indent">
                            <span className="account-code">{line.code}</span> {line.name}
                          </td>
                          <td className="num-col">{formatAmount(line.current)}</td>
                          {showComparison && <td className="num-col">{formatAmount(line.comparison)}</td>}
                          {showComparison && (
                            <td className={`num-col ${lineVariance.change >= 0 ? "pos" : "neg"}`}>
                              {lineVariance.change >= 0 ? "+" : ""}
                              {formatAmount(lineVariance.change)}
                            </td>
                          )}
                          {showComparison && (
                            <td className={`num-col ${lineVariance.change >= 0 ? "pos" : "neg"}`}>
                              {lineVariance.pct === null ? "—" : `${lineVariance.pct >= 0 ? "+" : ""}${lineVariance.pct.toFixed(1)}%`}
                            </td>
                          )}
                          <td className="num-col">{pctOfBasis(line.current)}</td>
                        </tr>
                      )
                    })}
                    <tr className="subtotal-row">
                      <td>Total {group.groupName}</td>
                      <td className="num-col">{formatAmount(groupCurrent)}</td>
                      {showComparison && <td className="num-col">{formatAmount(groupComparison)}</td>}
                      {showComparison && (
                        <td className={`num-col ${groupVariance.change >= 0 ? "pos" : "neg"}`}>
                          {groupVariance.change >= 0 ? "+" : ""}
                          {formatAmount(groupVariance.change)}
                        </td>
                      )}
                      {showComparison && (
                        <td className={`num-col ${groupVariance.change >= 0 ? "pos" : "neg"}`}>
                          {groupVariance.pct === null ? "—" : `${groupVariance.pct >= 0 ? "+" : ""}${groupVariance.pct.toFixed(1)}%`}
                        </td>
                      )}
                      <td className="num-col">{pctOfBasis(groupCurrent)}</td>
                    </tr>
                  </Fragment>
                )
              })}
              <tr className="total-row">
                <td>Total {title.toLowerCase()}</td>
                <td className="num-col">{formatAmount(total)}</td>
                {showComparison && <td className="num-col">{formatAmount(comparisonTotal)}</td>}
                {showComparison && (
                  <td className={`num-col ${total - (comparisonTotal || 0) >= 0 ? "pos" : "neg"}`}>
                    {total - (comparisonTotal || 0) >= 0 ? "+" : ""}
                    {formatAmount(total - (comparisonTotal || 0))}
                  </td>
                )}
                {showComparison && (
                  <td className={`num-col ${total - (comparisonTotal || 0) >= 0 ? "pos" : "neg"}`}>
                    {comparisonTotal ? `${(((total - comparisonTotal) / Math.abs(comparisonTotal)) * 100).toFixed(1)}%` : "—"}
                  </td>
                )}
                <td className="num-col">100.0%</td>
              </tr>
            </tbody>
          </table>
        </div>
      ) : (
        <EmptyState title={`No ${title.toLowerCase()}`} description={`No ${title.toLowerCase()} fall within this view.`} />
      )}
      <style jsx>{`
        .report-table {
          width: 100%;
          border-collapse: collapse;
          font-size: 11px;
        }
        .report-table th {
          text-align: right;
          padding: 7px 10px;
          border-bottom: 1px solid #dde2e5;
          color: #8c9aa3;
          font-size: 9px;
          text-transform: uppercase;
          letter-spacing: 0.04em;
          font-weight: 700;
          white-space: nowrap;
        }
        .report-table th:first-child {
          text-align: left;
        }
        .report-table td {
          padding: 7px 10px;
          text-align: right;
          color: #334450;
          border-bottom: 1px solid #eef1f2;
          white-space: nowrap;
        }
        .report-table td:first-child {
          text-align: left;
          white-space: normal;
        }
        .num-col {
          text-align: right;
        }
        .account-code {
          color: #9aa6ac;
          font-size: 9px;
          margin-right: 4px;
        }
        .indent {
          padding-left: 22px !important;
        }
        .group-row td {
          background: #f2f4f5;
          font-weight: 700;
          color: #1d2d39;
          font-size: 10px;
          text-transform: uppercase;
          letter-spacing: 0.03em;
        }
        .group-row:hover td {
          background: #ebeef0;
        }
        .group-chevron {
          display: inline-flex;
          vertical-align: middle;
          margin-right: 6px;
          color: #8c9aa3;
        }
        .subtotal-row td {
          font-weight: 650;
          border-top: 1px solid #dde2e5;
          color: #1d2d39;
        }
        .total-row td {
          font-weight: 750;
          border-top: 2px solid #1d2d39;
          background: #eef4f1;
          color: #16352c;
        }
        .pos {
          color: #2d766b;
        }
        .neg {
          color: #c0392b;
        }
      `}</style>
    </section>
  )
}
