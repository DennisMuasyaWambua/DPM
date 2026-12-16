'use client'

import { useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Download, LoaderCircle, RefreshCw, Scale, Users, X } from "lucide-react"
import { apiRequest, displayValue, getField } from "@/lib/api/client"
import {
  EmptyState,
  ErrorState,
  KpiCard,
  downloadCSV,
  formatAmount,
  formatDMY,
  getId,
  parseISODate,
  readError,
  toNumber,
} from "./report-helpers"

type Tab = "overview" | "breakdown" | "history"
type QuickRange = "year" | "12m" | "all"

export function FundsSplitPage({
  apiUrl,
  token,
  search,
  onOpenPosting,
}: {
  apiUrl: string
  token: string | null
  search: string
  onOpenPosting: (journalEntryId: string) => void
}) {
  const [tab, setTab] = useState<Tab>("overview")
  const [quickRange, setQuickRange] = useState<QuickRange>("all")
  const [startDate, setStartDate] = useState("")
  const [endDate, setEndDate] = useState("")
  const [drillDown, setDrillDown] = useState<{ currency: string; side: "client" | "sibk"; portfolioId?: string; portfolioCode?: string } | null>(null)

  const fundsQuery = useQuery({
    queryKey: ["funds-client-sibk-split", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/funds/client-sibk-split", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const payload = fundsQuery.data as Record<string, unknown> | undefined
  const allTransactions = (payload?.transactions as Record<string, unknown>[] | null | undefined) || []

  function applyQuickRange(range: QuickRange) {
    setQuickRange(range)
    const now = new Date()
    if (range === "year") {
      setStartDate(`${now.getFullYear()}-01-01`)
      setEndDate(`${now.getFullYear()}-12-31`)
    } else if (range === "12m") {
      const past = new Date(now)
      past.setMonth(past.getMonth() - 12)
      setStartDate(past.toISOString().slice(0, 10))
      setEndDate(now.toISOString().slice(0, 10))
    } else {
      setStartDate("")
      setEndDate("")
    }
  }

  // The backend's /api/funds/client-sibk-split accepts no date params at
  // all (it's all-time, cumulative since inception). A date filter here is
  // therefore derived entirely client-side from the transaction list, with
  // every total recomputed from the filtered rows rather than the server's
  // pre-aggregated (all-time) totals.
  const transactions = useMemo(() => {
    const startBound = startDate ? new Date(startDate) : null
    const endBound = endDate ? new Date(endDate) : null
    return allTransactions.filter((tx) => {
      const date = parseISODate(tx.transaction_date)
      if (!date) return false
      if (startBound && date < startBound) return false
      if (endBound && date > new Date(endBound.getTime() + 86400000 - 1)) return false
      return true
    })
  }, [allTransactions, startDate, endDate])

  const portfolioRows = useMemo(() => {
    type Row = {
      portfolio_id: string
      portfolio_code: string
      client_name: string
      currency: string
      total_profit_received: number
      client_share: number
      sibk_share: number
      client_share_percentage: number
      sibk_share_percentage: number
      count: number
    }
    const byKey = new Map<string, Row>()
    transactions.forEach((tx) => {
      const key = `${tx.portfolio_id}__${tx.currency}`
      const amount = toNumber(tx.amount)
      const sibk = toNumber(tx.sibk_share)
      const client = toNumber(tx.client_share)
      const existing = byKey.get(key)
      if (existing) {
        existing.total_profit_received += amount
        existing.sibk_share += sibk
        existing.client_share += client
        existing.count += 1
      } else {
        byKey.set(key, {
          portfolio_id: String(tx.portfolio_id || ""),
          portfolio_code: String(tx.portfolio_code || ""),
          client_name: String(tx.client_name || ""),
          currency: String(tx.currency || ""),
          total_profit_received: amount,
          client_share: client,
          sibk_share: sibk,
          client_share_percentage: 0,
          sibk_share_percentage: 0,
          count: 1,
        })
      }
    })
    return Array.from(byKey.values()).map((row) => ({
      ...row,
      client_share_percentage: row.total_profit_received > 0 ? (row.client_share / row.total_profit_received) * 100 : 0,
      sibk_share_percentage: row.total_profit_received > 0 ? (row.sibk_share / row.total_profit_received) * 100 : 0,
    }))
  }, [transactions])

  const currencyTotals = useMemo(() => {
    const byCurrency = new Map<string, { currency: string; total_profit_received: number; client_share: number; sibk_share: number }>()
    portfolioRows.forEach((row) => {
      const existing = byCurrency.get(row.currency)
      if (existing) {
        existing.total_profit_received += row.total_profit_received
        existing.client_share += row.client_share
        existing.sibk_share += row.sibk_share
      } else {
        byCurrency.set(row.currency, { currency: row.currency, total_profit_received: row.total_profit_received, client_share: row.client_share, sibk_share: row.sibk_share })
      }
    })
    return Array.from(byCurrency.values())
  }, [portfolioRows])

  const filteredPortfolioRows = useMemo(() => {
    const term = search.toLowerCase().trim()
    if (!term) return portfolioRows
    return portfolioRows.filter((row) => JSON.stringify(row).toLowerCase().includes(term))
  }, [portfolioRows, search])

  const drillDownRows = useMemo(() => {
    if (!drillDown) return []
    return transactions
      .filter((tx) => String(tx.currency) === drillDown.currency && (!drillDown.portfolioId || String(tx.portfolio_id) === drillDown.portfolioId))
      .map((tx) => ({ ...tx, id: tx.transaction_id }))
  }, [transactions, drillDown])

  const totalPooled = currencyTotals.reduce((sum, c) => sum + c.total_profit_received, 0)
  const totalClient = currencyTotals.reduce((sum, c) => sum + c.client_share, 0)
  const totalSIBK = currencyTotals.reduce((sum, c) => sum + c.sibk_share, 0)

  function exportCSV() {
    const headers = ["Portfolio code", "Client", "Currency", "Total profit received", "Client share %", "Client share", "SIBK share %", "SIBK share"]
    const rows = filteredPortfolioRows.map((row) => [
      row.portfolio_code,
      row.client_name,
      row.currency,
      row.total_profit_received,
      row.client_share_percentage.toFixed(1),
      row.client_share,
      row.sibk_share_percentage.toFixed(1),
      row.sibk_share,
    ])
    downloadCSV("client-sibk-funds.csv", headers, rows)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">ACCOUNTING</div>
          <h1>Client &amp; SIBK funds</h1>
          <p>How profit received splits between the client and SIBK (the manager), per portfolio pool and per currency. Click a total to see the transactions behind it.</p>
        </div>
        <div className="heading-actions">
          <button className="secondary-button" disabled={!filteredPortfolioRows.length} onClick={exportCSV}>
            <Download size={14} />
            Export CSV
          </button>
          <button className="secondary-button" disabled={!token} onClick={() => fundsQuery.refetch()}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
      </div>

      <div className="workflow-card" style={{ marginBottom: 14 }}>
        <div className="panel-title">
          <strong>Date range</strong>
          <span>The API returns all-time totals; narrowing the range here recomputes every figure from the underlying transactions.</span>
        </div>
        <div className="filter-row">
          <label className="field-label">
            Start date
            <input
              type="date"
              value={startDate}
              disabled={!token}
              onChange={(event) => {
                setStartDate(event.target.value)
                setQuickRange("all")
              }}
            />
          </label>
          <label className="field-label">
            End date
            <input
              type="date"
              value={endDate}
              disabled={!token}
              onChange={(event) => {
                setEndDate(event.target.value)
                setQuickRange("all")
              }}
            />
          </label>
          <div className="quick-pills">
            <button className={`pill ${quickRange === "year" ? "pill-active" : ""}`} onClick={() => applyQuickRange("year")}>This year</button>
            <button className={`pill ${quickRange === "12m" ? "pill-active" : ""}`} onClick={() => applyQuickRange("12m")}>Last 12m</button>
            <button className={`pill ${quickRange === "all" ? "pill-active" : ""}`} onClick={() => applyQuickRange("all")}>All time</button>
          </div>
        </div>
      </div>

      {currencyTotals.length > 0 && (
        <div className="metrics-grid" style={{ marginBottom: 14 }}>
          <KpiCard label="Total pooled funds (all currencies)" value={formatAmount(totalPooled)} note="Sum of profit received across currencies — indicative only" icon={<Scale size={17} />} />
          <KpiCard label="Client segregated share" value={formatAmount(totalClient)} note={totalPooled ? `${((totalClient / totalPooled) * 100).toFixed(1)}% of total` : undefined} icon={<Users size={17} />} />
          <KpiCard label="SIBK fund share" value={formatAmount(totalSIBK)} note={totalPooled ? `${((totalSIBK / totalPooled) * 100).toFixed(1)}% of total` : undefined} icon={<Scale size={17} />} />
          <KpiCard label="Profit receipts in range" value={String(transactions.length)} note="Transactions contributing to the figures above" icon={<Users size={17} />} />
        </div>
      )}

      <div className="tab-row">
        <button className={`tab ${tab === "overview" ? "tab-active" : ""}`} onClick={() => setTab("overview")}>Overview</button>
        <button className={`tab ${tab === "breakdown" ? "tab-active" : ""}`} onClick={() => setTab("breakdown")}>Share breakdown</button>
        <button className={`tab ${tab === "history" ? "tab-active" : ""}`} onClick={() => setTab("history")}>History</button>
      </div>

      {fundsQuery.isLoading ? (
        <div className="detail-loading">
          <LoaderCircle className="spin" size={18} />
          Loading funds split…
        </div>
      ) : fundsQuery.error ? (
        <ErrorState message={readError(fundsQuery.error)} onRetry={() => fundsQuery.refetch()} apiUrl={apiUrl} />
      ) : tab === "overview" ? (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Portfolio breakdown</strong>
              <span>{filteredPortfolioRows.length} pool{filteredPortfolioRows.length === 1 ? "" : "s"}</span>
            </div>
          </div>
          {filteredPortfolioRows.length ? (
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Client / pool</th>
                    <th>Currency</th>
                    <th style={{ textAlign: "right" }}>Total profit received</th>
                    <th style={{ textAlign: "right" }}>Client share %</th>
                    <th style={{ textAlign: "right" }}>Client share</th>
                    <th style={{ textAlign: "right" }}>SIBK share %</th>
                    <th style={{ textAlign: "right" }}>SIBK share</th>
                  </tr>
                </thead>
                <tbody>
                  {filteredPortfolioRows.map((row, index) => (
                    <tr
                      key={`${row.portfolio_id}-${row.currency}-${index}`}
                      className="clickable-row"
                      onClick={() => setDrillDown({ currency: row.currency, side: "client", portfolioId: row.portfolio_id, portfolioCode: row.portfolio_code })}
                    >
                      <td>
                        {row.client_name} <span style={{ color: "#89959d" }}>· {row.portfolio_code}</span>
                      </td>
                      <td>{row.currency}</td>
                      <td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(row.total_profit_received)}</td>
                      <td style={{ textAlign: "right" }}>{row.client_share_percentage.toFixed(1)}%</td>
                      <td style={{ textAlign: "right" }}>{formatAmount(row.client_share)}</td>
                      <td style={{ textAlign: "right" }}>{row.sibk_share_percentage.toFixed(1)}%</td>
                      <td style={{ textAlign: "right" }}>{formatAmount(row.sibk_share)}</td>
                    </tr>
                  ))}
                  <tr className="table-totals-row">
                    <td>Total</td>
                    <td>—</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totalPooled)}</td>
                    <td style={{ textAlign: "right" }}>{totalPooled ? `${((totalClient / totalPooled) * 100).toFixed(1)}%` : "—"}</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totalClient)}</td>
                    <td style={{ textAlign: "right" }}>{totalPooled ? `${((totalSIBK / totalPooled) * 100).toFixed(1)}%` : "—"}</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totalSIBK)}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState title="No profit received yet" description="Once a payout or profit receipt is recorded in this range, its client/SIBK split will appear here." />
          )}
        </section>
      ) : tab === "breakdown" ? (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Share breakdown</strong>
              <span>Client vs SIBK split per pool, in range</span>
            </div>
          </div>
          {filteredPortfolioRows.length ? (
            <div style={{ padding: "4px 18px 18px" }}>
              {filteredPortfolioRows.map((row, index) => (
                <div key={`${row.portfolio_id}-${row.currency}-${index}`} className="share-row">
                  <div className="share-row-label">
                    <strong>{row.client_name}</strong>
                    <span>{row.portfolio_code} · {row.currency} · {formatAmount(row.total_profit_received)}</span>
                  </div>
                  <div className="share-bar">
                    <div className="share-bar-client" style={{ width: `${row.client_share_percentage}%` }} title={`Client ${row.client_share_percentage.toFixed(1)}%`} />
                    <div className="share-bar-sibk" style={{ width: `${row.sibk_share_percentage}%` }} title={`SIBK ${row.sibk_share_percentage.toFixed(1)}%`} />
                  </div>
                  <div className="share-row-legend">
                    <span><i className="dot dot-client" />Client {row.client_share_percentage.toFixed(1)}%</span>
                    <span><i className="dot dot-sibk" />SIBK {row.sibk_share_percentage.toFixed(1)}%</span>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <EmptyState title="Nothing to break down" description="No profit receipts fall within this range." />
          )}
        </section>
      ) : (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Transaction history</strong>
              <span>{transactions.length} transaction{transactions.length === 1 ? "" : "s"} in range</span>
            </div>
          </div>
          {transactions.length ? (
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Client</th>
                    <th>Portfolio</th>
                    <th>Deposit</th>
                    <th>Date</th>
                    <th style={{ textAlign: "right" }}>Amount</th>
                    <th style={{ textAlign: "right" }}>Client share</th>
                    <th style={{ textAlign: "right" }}>SIBK share</th>
                  </tr>
                </thead>
                <tbody>
                  {transactions.map((tx, index) => {
                    const journalEntryId = tx.journal_entry_id ? String(tx.journal_entry_id) : ""
                    return (
                      <tr key={String(tx.transaction_id) || index} className={journalEntryId ? "clickable-row" : ""} onClick={() => journalEntryId && onOpenPosting(journalEntryId)}>
                        <td>{displayValue(tx.client_name)}</td>
                        <td>{displayValue(tx.portfolio_code)}</td>
                        <td>{displayValue(tx.deposit_number)}</td>
                        <td>{formatDMY(tx.transaction_date)}</td>
                        <td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(tx.amount)}</td>
                        <td style={{ textAlign: "right" }}>{formatAmount(tx.client_share)}</td>
                        <td style={{ textAlign: "right" }}>{formatAmount(tx.sibk_share)}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState title="No transactions" description="No profit receipts fall within this range." />
          )}
        </section>
      )}

      {drillDown && (
        <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) setDrillDown(null) }}>
          <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="funds-drilldown-title">
            <div className="modal-header">
              <div>
                <span className="eyebrow">Posting drill-down</span>
                <h2 id="funds-drilldown-title">
                  {drillDown.side === "client" ? "Client" : "SIBK"} share — {drillDown.currency}
                  {drillDown.portfolioCode ? ` · ${drillDown.portfolioCode}` : ""}
                </h2>
              </div>
              <button className="icon-button" onClick={() => setDrillDown(null)} aria-label="Close dialog">
                <X size={18} />
              </button>
            </div>
            <p className="modal-description">Every profit receipt contributing to this total, in the selected date range. Click a row to see its journal posting.</p>
            {drillDownRows.length ? (
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th>Client</th>
                      <th>Deposit</th>
                      <th>Date</th>
                      <th style={{ textAlign: "right" }}>Amount</th>
                      <th style={{ textAlign: "right" }}>Client share</th>
                      <th style={{ textAlign: "right" }}>SIBK share</th>
                    </tr>
                  </thead>
                  <tbody>
                    {drillDownRows.map((tx, index) => {
                      const journalEntryId = getField(tx, "journal_entry_id") ? String(getField(tx, "journal_entry_id")) : ""
                      return (
                        <tr key={getId(tx) || index} className={journalEntryId ? "clickable-row" : ""} onClick={() => journalEntryId && onOpenPosting(journalEntryId)}>
                          <td>{displayValue(getField(tx, "client_name"))}</td>
                          <td>{displayValue(getField(tx, "deposit_number"))}</td>
                          <td>{formatDMY(getField(tx, "transaction_date"))}</td>
                          <td style={{ textAlign: "right" }}>{formatAmount(getField(tx, "amount"))}</td>
                          <td style={{ textAlign: "right" }}>{formatAmount(getField(tx, "client_share"))}</td>
                          <td style={{ textAlign: "right" }}>{formatAmount(getField(tx, "sibk_share"))}</td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            ) : (
              <EmptyState title="No contributing transactions" description="No profit receipts match this breakdown." />
            )}
          </section>
        </div>
      )}

      <style jsx>{`
        .filter-row {
          display: flex;
          flex-wrap: wrap;
          gap: 14px;
          align-items: end;
        }
        .quick-pills {
          display: flex;
          gap: 6px;
        }
        .pill {
          border: 1px solid var(--border);
          background: #fff;
          color: #596a75;
          border-radius: 999px;
          padding: 7px 13px;
          font-size: 10px;
          font-weight: 600;
          white-space: nowrap;
          height: fit-content;
        }
        .pill:hover {
          background: #f7f9fa;
        }
        .pill-active {
          background: var(--primary);
          border-color: var(--primary);
          color: #fff;
        }
        .tab-row {
          display: flex;
          gap: 4px;
          margin-bottom: 14px;
          border-bottom: 1px solid var(--border);
        }
        .tab {
          border: none;
          background: transparent;
          padding: 9px 14px;
          font-size: 11px;
          font-weight: 650;
          color: #8c9aa3;
          border-bottom: 2px solid transparent;
          margin-bottom: -1px;
        }
        .tab:hover {
          color: #455966;
        }
        .tab-active {
          color: var(--primary);
          border-bottom-color: var(--primary);
        }
        .share-row {
          padding: 12px 0;
          border-bottom: 1px solid #edf0f2;
        }
        .share-row:last-child {
          border-bottom: none;
        }
        .share-row-label {
          display: flex;
          justify-content: space-between;
          align-items: baseline;
          margin-bottom: 6px;
          font-size: 11px;
        }
        .share-row-label span {
          color: #8c9aa3;
          font-size: 10px;
        }
        .share-bar {
          display: flex;
          height: 10px;
          border-radius: 5px;
          overflow: hidden;
          background: #eef1f3;
        }
        .share-bar-client {
          background: #12344b;
        }
        .share-bar-sibk {
          background: #69b2a3;
        }
        .share-row-legend {
          display: flex;
          gap: 16px;
          margin-top: 6px;
          font-size: 10px;
          color: #596a75;
        }
        .dot {
          display: inline-block;
          width: 7px;
          height: 7px;
          border-radius: 50%;
          margin-right: 5px;
        }
        .dot-client {
          background: #12344b;
        }
        .dot-sibk {
          background: #69b2a3;
        }
      `}</style>
    </section>
  )
}
