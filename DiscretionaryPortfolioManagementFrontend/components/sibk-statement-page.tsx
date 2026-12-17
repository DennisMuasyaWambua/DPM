'use client'

import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Download, LoaderCircle, Printer, RefreshCw } from "lucide-react"
import { apiRequest } from "@/lib/api/client"
import { EmptyState, ErrorState, KpiCard, downloadCSV, formatAmount, readError, toDMY, todayISODate, toNumber } from "./report-helpers"

type QuickRange = "year" | "12m" | "custom"

function firstOfYearISODate() {
  return `${new Date().getFullYear()}-01-01`
}
function todayHuman() {
  return new Date().toLocaleDateString("en-GB", { day: "2-digit", month: "long", year: "numeric" })
}
function humanDate(iso: string) {
  if (!iso) return ""
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return date.toLocaleDateString("en-GB", { day: "2-digit", month: "short", year: "numeric" })
}

export function SibkStatementPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const [quickRange, setQuickRange] = useState<QuickRange>("year")
  const [startDate, setStartDate] = useState(firstOfYearISODate())
  const [endDate, setEndDate] = useState(todayISODate())

  function applyQuickRange(range: QuickRange) {
    setQuickRange(range)
    const now = new Date()
    if (range === "year") {
      setStartDate(firstOfYearISODate())
      setEndDate(todayISODate())
    } else if (range === "12m") {
      const twelveMonthsAgo = new Date(now.getFullYear(), now.getMonth() - 12, now.getDate())
      setStartDate(twelveMonthsAgo.toISOString().slice(0, 10))
      setEndDate(todayISODate())
    }
  }

  const params = `start_date=${encodeURIComponent(toDMY(startDate))}&end_date=${encodeURIComponent(toDMY(endDate))}`
  const statementQuery = useQuery({
    queryKey: ["sibk-statement", apiUrl, token, params],
    queryFn: async () => (await apiRequest(apiUrl, `/api/reports/sibk-statement?${params}`, {}, token)).data,
    enabled: !!token,
    retry: false,
  })

  const statement = statementQuery.data as Record<string, unknown> | undefined
  const period = (statement?.period as Record<string, unknown> | undefined) || {}
  const rows = (statement?.portfolios as Record<string, unknown>[] | null | undefined) || []

  function exportCSV() {
    const headers = ["Portfolio code", "Portfolio name", "Client", "Total principal", "SIBK share %", "SIBK principal", "Gross accrued profit", "SIBK accrued share", "Outstanding SIBK payable", "Status"]
    const data = rows.map((row) => [
      String(row.portfolio_code || ""),
      String(row.portfolio_name || ""),
      String(row.client_name || ""),
      toNumber(row.total_principal),
      toNumber(row.sibk_share_percentage),
      toNumber(row.sibk_principal),
      toNumber(row.gross_accrued_profit),
      toNumber(row.sibk_accrued_share),
      toNumber(row.outstanding_sibk_payable),
      String(row.status || ""),
    ])
    downloadCSV("sibk-share-fee-allocation.csv", headers, data)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">REPORTS</div>
          <h1>SIBK statement</h1>
          <p>SIBK share &amp; fee allocation across every portfolio mandate for a chosen period.</p>
        </div>
        <div className="heading-actions no-print">
          <button className="secondary-button" disabled={!rows.length} onClick={exportCSV}>
            <Download size={14} />
            Export CSV
          </button>
          <button className="primary-button" disabled={!statement} onClick={() => window.print()}>
            <Printer size={14} />
            Download PDF
          </button>
        </div>
      </div>

      <div className="filter-bar no-print" style={{ marginBottom: 14 }}>
        <div className="segmented">
          <button className={quickRange === "year" ? "segmented-option active" : "segmented-option"} onClick={() => applyQuickRange("year")}>Year to date</button>
          <button className={quickRange === "12m" ? "segmented-option active" : "segmented-option"} onClick={() => applyQuickRange("12m")}>Last 12m</button>
          <button className={quickRange === "custom" ? "segmented-option active" : "segmented-option"} onClick={() => setQuickRange("custom")}>Custom</button>
        </div>
        <input type="date" className="filter-select" aria-label="Start date" value={startDate} onChange={(event) => { setStartDate(event.target.value); setQuickRange("custom") }} />
        <span style={{ color: "#99a4aa", fontSize: 10 }}>to</span>
        <input type="date" className="filter-select" aria-label="End date" value={endDate} onChange={(event) => { setEndDate(event.target.value); setQuickRange("custom") }} />
        <button className="icon-button" aria-label="Refresh" disabled={!token} onClick={() => { if (token) void statementQuery.refetch() }}><RefreshCw size={14} /></button>
      </div>

      {statementQuery.isLoading ? (
        <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading statement…</div>
      ) : statementQuery.error ? (
        <ErrorState message={readError(statementQuery.error)} onRetry={() => statementQuery.refetch()} apiUrl={apiUrl} />
      ) : statement ? (
        <div className="statement-print-area">
          <div className="statement-letterhead">
            <div>
              <div className="statement-brand">SALAAM INVESTMENT BANK</div>
              <h2>SIBK Share &amp; Fee Allocation Report</h2>
              <p>Confidential · Institutional Operations Report</p>
            </div>
            <table className="statement-meta">
              <tbody>
                <tr><td>Report Period</td><td>{humanDate(String(period.start_date || ""))} – {humanDate(String(period.end_date || ""))}</td></tr>
                <tr><td>Generation Date</td><td>{todayHuman()}</td></tr>
                <tr><td>Account Category</td><td>Special Interest Bearing Account (SIBK) Pool</td></tr>
              </tbody>
            </table>
          </div>

          <div className="metrics-grid" style={{ marginBottom: 14 }}>
            <KpiCard label="Total SIBK-allocated principal" value={formatAmount(statement.total_sibk_principal)} note={`${rows.length} active mandates`} />
            <KpiCard label="Total accrued SIBK share (period)" value={formatAmount(statement.total_sibk_share)} />
            <KpiCard label="Outstanding SIBK payable" value={formatAmount(statement.total_outstanding_sibk)} note="Not yet claimed from custody" />
          </div>

          <h3 className="statement-section-title">Portfolio SIBK share &amp; fee allocation summary</h3>
          {rows.length ? (
            <table className="statement-table">
              <thead><tr><th>Portfolio code</th><th>Portfolio name</th><th>Total principal</th><th>SIBK share %</th><th>SIBK principal</th><th>Accrued profit (gross)</th><th>SIBK accrued share</th><th>Status</th></tr></thead>
              <tbody>
                {rows.map((row, index) => (
                  <tr key={index}>
                    <td>{String(row.portfolio_code || "")}</td>
                    <td>{String(row.portfolio_name || "")}</td>
                    <td>{formatAmount(row.total_principal)}</td>
                    <td>{toNumber(row.sibk_share_percentage).toFixed(1)}%</td>
                    <td>{formatAmount(row.sibk_principal)}</td>
                    <td>{formatAmount(row.gross_accrued_profit)}</td>
                    <td>{formatAmount(row.sibk_accrued_share)}</td>
                    <td>{String(row.status || "")}</td>
                  </tr>
                ))}
                <tr className="statement-total-row">
                  <td colSpan={2}>Total ({rows.length} mandates)</td>
                  <td>{formatAmount(statement.total_principal)}</td>
                  <td>—</td>
                  <td>{formatAmount(statement.total_sibk_principal)}</td>
                  <td>{formatAmount(statement.total_gross_profit)}</td>
                  <td>{formatAmount(statement.total_sibk_share)}</td>
                  <td>—</td>
                </tr>
              </tbody>
            </table>
          ) : (
            <EmptyState title="No portfolios with fixed deposits" description="No portfolio currently has fixed deposit activity to allocate." />
          )}

          <div className="statement-footer">
            <p>Prepared by: Investment Operations Desk · Salaam Investment Bank · Nairobi, Kenya</p>
            <p>This report has been generated from accrual, custody-fee, and payable records as at {todayHuman()}. Confidential institutional distribution only.</p>
          </div>
        </div>
      ) : null}

      <style jsx>{`
        .statement-print-area { background: #fff; border: 1px solid var(--border); border-radius: 8px; padding: 22px; }
        .statement-letterhead { display: flex; justify-content: space-between; gap: 24px; align-items: flex-start; border-bottom: 2px solid #18685e; padding-bottom: 14px; margin-bottom: 14px; flex-wrap: wrap; }
        .statement-brand { color: #18685e; font-weight: 700; letter-spacing: 0.04em; font-size: 12px; margin-bottom: 6px; }
        .statement-letterhead h2 { margin: 0 0 4px; font-size: 20px; color: #172c3d; }
        .statement-letterhead p { margin: 0; color: #7c8992; font-size: 10px; }
        .statement-meta { border-collapse: collapse; font-size: 10px; }
        .statement-meta td { padding: 2px 10px 2px 0; color: #495a66; }
        .statement-meta td:first-child { color: #8b969d; white-space: nowrap; }
        .statement-meta td:last-child { font-weight: 650; color: #172c3d; }
        .statement-section-title { font-size: 12px; color: #172c3d; margin: 18px 0 8px; }
        .statement-table { width: 100%; border-collapse: collapse; font-size: 10.5px; margin-bottom: 4px; }
        .statement-table th { text-align: left; border-bottom: 1px solid var(--border); padding: 6px 8px; color: #8b969d; font-weight: 650; text-transform: uppercase; font-size: 9px; }
        .statement-table td { padding: 6px 8px; border-bottom: 1px solid #f1f3f4; color: #293c49; }
        .statement-total-row td { font-weight: 700; border-top: 1px solid var(--border); }
        .statement-footer { margin-top: 20px; border-top: 1px solid var(--border); padding-top: 10px; }
        .statement-footer p { margin: 2px 0; color: #8b969d; font-size: 9px; }
        @media print {
          .no-print, .sidebar, .topbar, .breadcrumb { display: none !important; }
          .page-heading { margin-bottom: 10px; }
          .statement-print-area { border: none; padding: 0; }
          .main-shell, .page-content { padding: 0 !important; margin: 0 !important; }
        }
      `}</style>
    </section>
  )
}
