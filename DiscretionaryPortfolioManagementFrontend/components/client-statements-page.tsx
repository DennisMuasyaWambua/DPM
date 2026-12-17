'use client'

import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Download, LoaderCircle, Printer, RefreshCw } from "lucide-react"
import { apiRequest, unwrapCollection } from "@/lib/api/client"
import { EmptyState, ErrorState, downloadCSV, formatAmount, readError, toDMY, todayISODate, toNumber } from "./report-helpers"
import { StatementKpi, StatementLogo } from "./statement-kit"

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

export function ClientStatementsPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const [portfolioId, setPortfolioId] = useState("")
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

  const portfoliosQuery = useQuery({
    queryKey: ["portfolios-for-statement", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/getportfolios", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const portfolios = unwrapCollection(portfoliosQuery.data)

  const params = portfolioId
    ? `portfolio_id=${encodeURIComponent(portfolioId)}&start_date=${encodeURIComponent(toDMY(startDate))}&end_date=${encodeURIComponent(toDMY(endDate))}`
    : ""
  const statementQuery = useQuery({
    queryKey: ["client-statement", apiUrl, token, params],
    queryFn: async () => (await apiRequest(apiUrl, `/api/reports/client-statement?${params}`, {}, token)).data,
    enabled: !!token && !!portfolioId,
    retry: false,
  })

  const statement = statementQuery.data as Record<string, unknown> | undefined
  const portfolio = (statement?.portfolio as Record<string, unknown> | undefined) || {}
  const period = (statement?.period as Record<string, unknown> | undefined) || {}
  const deposits = (statement?.deposits as Record<string, unknown>[] | null | undefined) || []

  const currency = String(portfolio.base_currency || "")

  function exportCSV() {
    const headers = ["Deposit number", "Bank", "Currency", "Placement date", "Maturity date", "Principal amount", "Profit rate", "Accrued profit", "Status"]
    const rows = deposits.map((row) => [
      String(row.deposit_number || ""),
      String(row.bank_name || ""),
      String(row.currency || ""),
      String(row.placement_date || ""),
      String(row.maturity_date || ""),
      toNumber(row.principal_amount),
      toNumber(row.profit_rate),
      toNumber(row.accrued_profit),
      String(row.status || ""),
    ])
    downloadCSV(`client-statement-${String(portfolio.portfolio_code || "portfolio")}.csv`, headers, rows)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">REPORTS</div>
          <h1>Client statements</h1>
          <p>Generate and export a client&apos;s investment &amp; accrual statement for a chosen period.</p>
        </div>
        <div className="heading-actions no-print">
          <button className="secondary-button" disabled={!statement || !deposits.length} onClick={exportCSV}>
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
        <select className="filter-select" value={portfolioId} disabled={!token} onChange={(event) => setPortfolioId(event.target.value)}>
          <option value="">Select client / portfolio</option>
          {portfolios.map((item, index) => {
            const row = item as Record<string, unknown>
            const id = String(row.id || "")
            return <option key={id || index} value={id}>{String(row.portfolio_code || "")} — {String(row.name || "")}</option>
          })}
        </select>
        <div className="segmented">
          <button className={quickRange === "year" ? "segmented-option active" : "segmented-option"} onClick={() => applyQuickRange("year")}>Year to date</button>
          <button className={quickRange === "12m" ? "segmented-option active" : "segmented-option"} onClick={() => applyQuickRange("12m")}>Last 12m</button>
          <button className={quickRange === "custom" ? "segmented-option active" : "segmented-option"} onClick={() => setQuickRange("custom")}>Custom</button>
        </div>
        <input type="date" className="filter-select" aria-label="Start date" value={startDate} onChange={(event) => { setStartDate(event.target.value); setQuickRange("custom") }} />
        <span style={{ color: "#99a4aa", fontSize: 10 }}>to</span>
        <input type="date" className="filter-select" aria-label="End date" value={endDate} onChange={(event) => { setEndDate(event.target.value); setQuickRange("custom") }} />
        <button className="icon-button" aria-label="Refresh" disabled={!token || !portfolioId} onClick={() => { if (token) void statementQuery.refetch() }}><RefreshCw size={14} /></button>
      </div>

      {!portfolioId ? (
        <EmptyState title="Select a client to begin" description="Choose a client/portfolio above to generate their investment statement." />
      ) : statementQuery.isLoading ? (
        <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading statement…</div>
      ) : statementQuery.error ? (
        <ErrorState message={readError(statementQuery.error)} onRetry={() => statementQuery.refetch()} apiUrl={apiUrl} />
      ) : statement ? (
        <div className="statement-print-area">
          <div className="statement-letterhead">
            <div>
              <StatementLogo />
              <h1 className="statement-title">Client Investment Statement</h1>
              <h2>Client Investment &amp; Accrual Statement</h2>
              <p>Confidential · Institutional Mandate</p>
            </div>
            <table className="statement-meta">
              <tbody>
                <tr><td>Statement Period</td><td>{humanDate(String(period.start_date || ""))} – {humanDate(String(period.end_date || ""))}</td></tr>
                <tr><td>Statement Date</td><td>{todayHuman()}</td></tr>
                <tr><td>Client Account No</td><td>{String(portfolio.portfolio_code || "")}</td></tr>
                <tr><td>Client Name</td><td>{String(portfolio.client_name || "")}</td></tr>
                <tr><td>Mandate Type</td><td>Segregated Portfolio Mandate</td></tr>
                <tr><td>Currency</td><td>{currency}</td></tr>
              </tbody>
            </table>
          </div>

          <div className="statement-kpi-row">
            <StatementKpi label={`Total assets under management (${currency})`} value={formatAmount(statement.total_principal)} />
            <StatementKpi label="Accrued profit (period)" value={formatAmount(statement.gross_accrued_profit)} />
            <StatementKpi label={`Net cash balance (${currency})`} value={formatAmount(statement.cash_balance)} />
          </div>
          <p className="field-hint" style={{ marginTop: -8, marginBottom: 14 }}>
            Total portfolio value {formatAmount(statement.total_portfolio_value)} · Client share {String(portfolio.client_share_percentage || "")}% · SIBK share {String(portfolio.sibk_share_percentage || "")}%
          </p>

          <h3 className="statement-section-title">Portfolio summary &amp; asset allocation</h3>
          <table className="statement-table">
            <thead><tr><th>Asset class</th><th>Custodian</th><th>Principal amount</th><th>Accrued profit</th><th>Cash balance</th><th>Total value</th></tr></thead>
            <tbody>
              <tr>
                <td>Fixed deposits</td>
                <td>{String(portfolio.custodian_bank || "")}</td>
                <td>{formatAmount(statement.total_principal)}</td>
                <td>{formatAmount(statement.gross_accrued_profit)}</td>
                <td>—</td>
                <td>{formatAmount(toNumber(statement.total_principal) + toNumber(statement.gross_accrued_profit))}</td>
              </tr>
              <tr>
                <td>Custody cash</td>
                <td>{String(portfolio.custodian_bank || "")}</td>
                <td>—</td>
                <td>—</td>
                <td>{formatAmount(statement.cash_balance)}</td>
                <td>{formatAmount(statement.cash_balance)}</td>
              </tr>
              <tr className="statement-total-row">
                <td>Total portfolio</td>
                <td>{String(portfolio.custodian_bank || "")}</td>
                <td>{formatAmount(statement.total_principal)}</td>
                <td>{formatAmount(statement.gross_accrued_profit)}</td>
                <td>{formatAmount(statement.cash_balance)}</td>
                <td>{formatAmount(statement.total_portfolio_value)}</td>
              </tr>
            </tbody>
          </table>

          <h3 className="statement-section-title">Fixed deposits breakdown &amp; accrual schedule</h3>
          {deposits.length ? (
            <table className="statement-table">
              <thead><tr><th>Deposit ID</th><th>Custodian</th><th>Placement</th><th>Maturity</th><th>Principal</th><th>Rate</th><th>Accrued profit (period)</th><th>Status</th></tr></thead>
              <tbody>
                {deposits.map((row, index) => (
                  <tr key={index}>
                    <td>{String(row.deposit_number || "")}</td>
                    <td>{String(row.bank_name || "")}</td>
                    <td>{humanDate(String(row.placement_date || ""))}</td>
                    <td>{humanDate(String(row.maturity_date || ""))}</td>
                    <td>{formatAmount(row.principal_amount)}</td>
                    <td>{(toNumber(row.profit_rate) * 100).toFixed(2)}%</td>
                    <td>{formatAmount(row.accrued_profit)}</td>
                    <td>{String(row.status || "")}</td>
                  </tr>
                ))}
                <tr className="statement-total-row">
                  <td colSpan={4}>Total ({deposits.length} deposits)</td>
                  <td>{formatAmount(statement.total_principal)}</td>
                  <td>—</td>
                  <td>{formatAmount(statement.gross_accrued_profit)}</td>
                  <td>—</td>
                </tr>
              </tbody>
            </table>
          ) : (
            <EmptyState title="No fixed deposits" description="This portfolio has no fixed deposits on record." />
          )}

          <h3 className="statement-section-title">Fees &amp; income distribution summary</h3>
          <table className="statement-table statement-summary-table">
            <tbody>
              <tr><td>Gross accrued investment profit</td><td>{formatAmount(statement.gross_accrued_profit)}</td></tr>
              <tr><td>Less: withholding tax at source</td><td>({formatAmount(statement.wht_amount)})</td></tr>
              <tr><td>Less: custody fees billed</td><td>({formatAmount(statement.custody_fee_total)})</td></tr>
              <tr className="statement-total-row"><td>Net distributable profit</td><td>{formatAmount(statement.net_profit)}</td></tr>
              <tr><td>Client share ({String(portfolio.client_share_percentage || "")}%)</td><td>{formatAmount(statement.client_share)}</td></tr>
              <tr><td>SIBK share ({String(portfolio.sibk_share_percentage || "")}%)</td><td>{formatAmount(statement.sibk_share)}</td></tr>
            </tbody>
          </table>

          <div className="statement-footer">
            <p>Certified by Salaam Investment Bank Operations Desk · Nairobi, Kenya · Institutional Asset Management</p>
            <p>This statement is system-generated from accrual and custody records as at {todayHuman()}. For questions regarding this statement, please contact institutional operations.</p>
          </div>
        </div>
      ) : null}

      <style jsx>{`
        .statement-print-area { background: #fff; border: 1px solid var(--border); border-radius: 8px; padding: 28px; }
        .statement-letterhead { display: flex; justify-content: space-between; gap: 24px; align-items: flex-start; border-bottom: 1px solid #d7dde1; padding-bottom: 16px; margin-bottom: 18px; flex-wrap: wrap; }
        .statement-title { margin: 14px 0 2px; font-size: 22px; font-weight: 800; color: #16284a; letter-spacing: -0.01em; }
        .statement-letterhead h2 { margin: 0 0 3px; font-size: 13px; font-weight: 650; color: #37465a; }
        .statement-letterhead p { margin: 0; color: #8b969d; font-size: 9px; letter-spacing: 0.05em; text-transform: uppercase; }
        .statement-meta { border-collapse: collapse; font-size: 10px; border: 1px solid #e4e9ec; border-radius: 8px; }
        .statement-meta td { padding: 5px 14px; color: #495a66; }
        .statement-meta tr:first-child td { padding-top: 9px; }
        .statement-meta tr:last-child td { padding-bottom: 9px; }
        .statement-meta td:first-child { color: #8b969d; white-space: nowrap; }
        .statement-meta td:last-child { font-weight: 650; color: #16284a; text-align: right; }
        .statement-kpi-row { display: grid; grid-template-columns: repeat(3, 1fr); gap: 14px; margin-bottom: 10px; }
        .statement-kpi { border: 1px solid #e4e9ec; border-top: 3px solid #2f8f7e; border-radius: 8px; padding: 12px 14px; display: flex; flex-direction: column; gap: 6px; }
        .statement-kpi span { font-size: 9px; font-weight: 650; letter-spacing: 0.04em; text-transform: uppercase; color: #8b969d; }
        .statement-kpi strong { font-size: 19px; font-weight: 750; color: #16284a; }
        .statement-section-title { font-size: 12px; font-weight: 750; letter-spacing: 0.03em; text-transform: uppercase; color: #16284a; margin: 22px 0 8px; }
        .statement-table { width: 100%; border-collapse: collapse; font-size: 10.5px; margin-bottom: 4px; }
        .statement-table thead tr { background: #f4f6f7; }
        .statement-table th { text-align: left; padding: 7px 10px; color: #68767f; font-weight: 650; font-size: 10px; border-bottom: 1px solid #e4e9ec; }
        .statement-table td { padding: 7px 10px; border-bottom: 1px solid #f1f3f4; color: #293c49; }
        .statement-total-row td { font-weight: 700; border-top: 1px solid #c7cfd3; background: #f8f9fa; }
        .statement-summary-table td:last-child { text-align: right; font-weight: 650; }
        .statement-footer { margin-top: 22px; border-top: 1px solid #d7dde1; padding-top: 10px; }
        .statement-footer p { margin: 2px 0; color: #8b969d; font-size: 9px; }
        .statement-logo { display: flex; align-items: center; gap: 10px; }
        .statement-wordmark { display: flex; flex-direction: column; line-height: 1.15; }
        .statement-wordmark strong { font-size: 19px; font-weight: 800; color: #16284a; letter-spacing: 0.01em; }
        .statement-wordmark span { font-size: 9px; font-weight: 650; letter-spacing: 0.12em; color: #37465a; }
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
