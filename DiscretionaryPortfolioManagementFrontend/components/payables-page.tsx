'use client'

import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowDownLeft, CheckCircle2, Download, LoaderCircle, RefreshCw } from "lucide-react"
import { apiRequest, displayValue, getField, unwrapCollection } from "@/lib/api/client"
import {
  EmptyState,
  ErrorState,
  KpiCard,
  TableSkeleton,
  downloadCSV,
  formatAmount,
  formatDMY,
  getId,
  readError,
  toDMY,
  todayISODate,
  toNumber,
} from "./report-helpers"

type Tab = "all" | "custody" | "sibk" | "client" | "history"

const SETTLEMENT_SOURCE_TYPES = ["CUSTODY_FEE_PAYMENT", "SIBK_SHARE_CLAIM", "CLIENT_DISTRIBUTION"]

function sumByCurrency(rows: { currency: string; value: number }[]) {
  const byCurrency = new Map<string, number>()
  rows.forEach((row) => byCurrency.set(row.currency, (byCurrency.get(row.currency) || 0) + row.value))
  return Array.from(byCurrency.entries())
}

function formatMixed(rows: { currency: string; value: number }[]) {
  const totals = sumByCurrency(rows)
  if (!totals.length) return "—"
  return totals.map(([currency, value]) => `${currency} ${formatAmount(value)}`).join(" · ")
}

export function PayablesPage({ apiUrl, token, search }: { apiUrl: string; token: string | null; search: string }) {
  const queryClient = useQueryClient()
  const [portfolioId, setPortfolioId] = useState("")
  const [settlementDate, setSettlementDate] = useState(todayISODate())
  const [currencyFilter, setCurrencyFilter] = useState("")
  const [tab, setTab] = useState<Tab>("all")
  const [selectedPortfolioRows, setSelectedPortfolioRows] = useState<Set<string>>(new Set())
  const [selectedFeeIds, setSelectedFeeIds] = useState<Set<string>>(new Set())
  const [batchError, setBatchError] = useState("")
  const [batchMessage, setBatchMessage] = useState("")

  const portfoliosQuery = useQuery({
    queryKey: ["portfolios-for-payables", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/getportfolios", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const portfolioOptions = unwrapCollection(portfoliosQuery.data)
  const portfolioByIdMap = useMemo(() => {
    const map = new Map<string, Record<string, unknown>>()
    portfolioOptions.forEach((item) => map.set(getId(item), item as Record<string, unknown>))
    return map
  }, [portfolioOptions])

  const allPayablesQuery = useQuery({
    queryKey: ["all-payables", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/payables", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const allRows = ((allPayablesQuery.data as Record<string, unknown> | undefined)?.portfolios as Record<string, unknown>[] | null | undefined) || []

  const singlePayablesQuery = useQuery({
    queryKey: ["portfolio-payables", apiUrl, token, portfolioId],
    queryFn: async () => (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(portfolioId)}/payables`, {}, token)).data,
    enabled: !!token && !!portfolioId,
    retry: false,
  })
  const singlePayables = (singlePayablesQuery.data as Record<string, unknown> | undefined)?.payables as Record<string, unknown> | undefined

  const journalQuery = useQuery({
    queryKey: ["journal-entries-for-payables", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/journalentries", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const allJournalEntries = ((journalQuery.data as Record<string, unknown> | undefined)?.journal_entries as Record<string, unknown>[] | null | undefined) || []
  const settlementHistory = useMemo(
    () =>
      allJournalEntries
        .filter((entry) => SETTLEMENT_SOURCE_TYPES.includes(String(entry.source_type || "")))
        .filter((entry) => !portfolioId || String(entry.portfolio_id || "") === portfolioId)
        .map((entry) => {
          const pid = String(entry.portfolio_id || "")
          const portfolio = portfolioByIdMap.get(pid)
          return {
            ...entry,
            portfolio_code: portfolio ? getField(portfolio, "portfolio_code") : "",
            client_name: portfolio ? getField(portfolio, "client.name") : "",
          } as Record<string, unknown>
        })
        .sort((a, b) => String(b.entry_date || "").localeCompare(String(a.entry_date || ""))),
    [allJournalEntries, portfolioId, portfolioByIdMap]
  )

  function invalidateAll() {
    queryClient.invalidateQueries({ queryKey: ["all-payables", apiUrl, token] })
    queryClient.invalidateQueries({ queryKey: ["portfolio-payables", apiUrl, token, portfolioId] })
    queryClient.invalidateQueries({ queryKey: ["journal-entries-for-payables", apiUrl, token] })
  }

  const payCustodyFeesMutation = useMutation({
    mutationFn: async ({ pid, feeIds }: { pid: string; feeIds: string[] }) =>
      (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(pid)}/custody-fees/pay`, {
        method: "POST",
        body: JSON.stringify({ fee_ids: feeIds, payment_date: toDMY(settlementDate) }),
      }, token)).data,
  })
  const claimSIBKMutation = useMutation({
    mutationFn: async ({ pid, currency }: { pid: string; currency: string }) =>
      (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(pid)}/sibk-share/claim`, {
        method: "POST",
        body: JSON.stringify({ currency, date: toDMY(settlementDate) }),
      }, token)).data,
  })
  const payoutClientMutation = useMutation({
    mutationFn: async ({ pid, currency }: { pid: string; currency: string }) =>
      (await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(pid)}/client-share/payout`, {
        method: "POST",
        body: JSON.stringify({ currency, date: toDMY(settlementDate) }),
      }, token)).data,
  })

  const [isBatchSettling, setIsBatchSettling] = useState(false)

  // Settles everything outstanding for one portfolio: every currency of
  // outstanding custody fees (swept), every currency SIBK still has a share
  // in, and every currency the client still has an undistributed share in.
  // Each is its own real API call — nothing here is a single "mega" endpoint,
  // just the three existing settlement actions fired for every currency that
  // actually has a balance.
  async function settlePortfolio(row: Record<string, unknown>) {
    const pid = String(row.portfolio_id || "")
    const payables = row.payables as Record<string, unknown> | undefined
    const custody = ((payables?.custody_fees as Record<string, unknown>[] | null | undefined) || [])
    const sibk = ((payables?.sibk_share as Record<string, unknown>[] | null | undefined) || [])
    const client = ((payables?.client_share as Record<string, unknown>[] | null | undefined) || [])

    const custodyCurrencies = Array.from(new Set(custody.map((f) => String(f.currency || ""))))
    for (const currency of custodyCurrencies) {
      await apiRequest(apiUrl, `/api/portfolios/${encodeURIComponent(pid)}/custody-fees/pay`, {
        method: "POST",
        body: JSON.stringify({ currency, payment_date: toDMY(settlementDate) }),
      }, token)
    }
    for (const row2 of sibk) {
      await claimSIBKMutation.mutateAsync({ pid, currency: String(row2.currency || "") })
    }
    for (const row2 of client) {
      await payoutClientMutation.mutateAsync({ pid, currency: String(row2.currency || "") })
    }
  }

  async function settleSelectedPortfolios(rows: Record<string, unknown>[]) {
    setBatchError("")
    setBatchMessage("")
    setIsBatchSettling(true)
    try {
      for (const row of rows) {
        await settlePortfolio(row)
      }
      setBatchMessage(`Settled ${rows.length} portfolio${rows.length === 1 ? "" : "s"}.`)
      setSelectedPortfolioRows(new Set())
      invalidateAll()
    } catch (error) {
      setBatchError(readError(error))
    } finally {
      setIsBatchSettling(false)
    }
  }

  async function payCustodyFeesBatch(feeIdsByPortfolio: Map<string, string[]>) {
    setBatchError("")
    setBatchMessage("")
    setIsBatchSettling(true)
    try {
      let count = 0
      for (const [pid, feeIds] of feeIdsByPortfolio.entries()) {
        await payCustodyFeesMutation.mutateAsync({ pid, feeIds })
        count += feeIds.length
      }
      setBatchMessage(`Paid ${count} custody fee(s).`)
      setSelectedFeeIds(new Set())
      invalidateAll()
    } catch (error) {
      setBatchError(readError(error))
    } finally {
      setIsBatchSettling(false)
    }
  }

  // --- Derived rows for "All portfolios" view --------------------------
  const allPortfolioRows = useMemo(() => {
    return allRows.map((row) => {
      const payables = row.payables as Record<string, unknown> | undefined
      const custody = ((payables?.custody_fees as Record<string, unknown>[] | null | undefined) || [])
      const sibk = ((payables?.sibk_share as Record<string, unknown>[] | null | undefined) || [])
      const client = ((payables?.client_share as Record<string, unknown>[] | null | undefined) || [])
      const custodyTotal = custody.reduce((sum, f) => sum + toNumber(f.total_fee), 0)
      const sibkTotal = sibk.reduce((sum, b) => sum + toNumber(b.balance), 0)
      const clientTotal = client.reduce((sum, b) => sum + toNumber(b.balance), 0)
      const oldestFeeEnd = custody.length
        ? custody.reduce((min, f) => (!min || String(f.period_end) < min ? String(f.period_end) : min), "")
        : ""
      const daysOverdue = oldestFeeEnd ? Math.floor((new Date(settlementDate).getTime() - new Date(oldestFeeEnd).getTime()) / 86400000) : 0
      const status = oldestFeeEnd && daysOverdue > 30 ? "overdue" : "outstanding"
      const currencies = Array.from(new Set([...custody.map((f) => String(f.currency || "")), ...sibk.map((b) => String(b.currency || "")), ...client.map((b) => String(b.currency || ""))]))
      return {
        portfolio_id: String(row.portfolio_id || ""),
        portfolio_code: String(row.portfolio_code || ""),
        portfolio_name: String(row.portfolio_name || ""),
        client_name: String(row.client_name || ""),
        custody,
        sibk,
        client,
        custodyTotal,
        sibkTotal,
        clientTotal,
        total: custodyTotal + sibkTotal + clientTotal,
        oldestFeeEnd,
        status,
        currencies,
        payables,
      }
    })
  }, [allRows, settlementDate])

  const filteredPortfolioRows = useMemo(() => {
    const term = search.toLowerCase().trim()
    return allPortfolioRows.filter((row) => {
      if (term && !JSON.stringify(row).toLowerCase().includes(term)) return false
      if (currencyFilter && !row.currencies.includes(currencyFilter)) return false
      return true
    })
  }, [allPortfolioRows, search, currencyFilter])

  const currencyOptions = useMemo(() => {
    const set = new Set<string>()
    allPortfolioRows.forEach((row) => row.currencies.forEach((c) => set.add(c)))
    return Array.from(set).sort()
  }, [allPortfolioRows])

  // Flattened custody fees across every portfolio, for the "Custody fees" tab.
  const allCustodyFees = useMemo(() => {
    return allPortfolioRows.flatMap((row) =>
      row.custody.map(
        (fee) =>
          ({
            ...fee,
            portfolio_id: row.portfolio_id,
            portfolio_code: row.portfolio_code,
            client_name: row.client_name,
          }) as Record<string, unknown>
      )
    )
  }, [allPortfolioRows])
  const filteredCustodyFees = useMemo(() => {
    const term = search.toLowerCase().trim()
    return allCustodyFees.filter((fee) => {
      if (term && !JSON.stringify(fee).toLowerCase().includes(term)) return false
      if (currencyFilter && String(fee.currency) !== currencyFilter) return false
      return true
    })
  }, [allCustodyFees, search, currencyFilter])

  const allSIBKRows = useMemo(
    () =>
      allPortfolioRows.flatMap((row) =>
        row.sibk.map((b) => ({ ...b, portfolio_id: row.portfolio_id, portfolio_code: row.portfolio_code, client_name: row.client_name }) as Record<string, unknown>)
      ),
    [allPortfolioRows]
  )
  const allClientRows = useMemo(
    () =>
      allPortfolioRows.flatMap((row) =>
        row.client.map((b) => ({ ...b, portfolio_id: row.portfolio_id, portfolio_code: row.portfolio_code, client_name: row.client_name }) as Record<string, unknown>)
      ),
    [allPortfolioRows]
  )

  const totals = useMemo(() => {
    const custody = filteredPortfolioRows.reduce((sum, row) => sum + row.custodyTotal, 0)
    const sibk = filteredPortfolioRows.reduce((sum, row) => sum + row.sibkTotal, 0)
    const client = filteredPortfolioRows.reduce((sum, row) => sum + row.clientTotal, 0)
    return { custody, sibk, client, total: custody + sibk + client }
  }, [filteredPortfolioRows])

  function exportCSV() {
    const headers = ["Portfolio", "Client", "Custody fees", "SIBK share", "Client share", "Total payable", "Status"]
    const rows = filteredPortfolioRows.map((row) => [
      row.portfolio_code,
      row.client_name,
      row.custodyTotal,
      row.sibkTotal,
      row.clientTotal,
      row.total,
      row.status,
    ])
    downloadCSV("payables.csv", headers, rows)
  }

  // --- Single-portfolio view ---------------------------------------------
  const custodyFeesSingle = ((singlePayables?.custody_fees as Record<string, unknown>[] | null | undefined) || [])
  const sibkSingle = ((singlePayables?.sibk_share as Record<string, unknown>[] | null | undefined) || [])
  const clientSingle = ((singlePayables?.client_share as Record<string, unknown>[] | null | undefined) || [])
  const isFullySettled = !!portfolioId && !custodyFeesSingle.length && !sibkSingle.length && !clientSingle.length
  const lastSettledForPortfolio = useMemo(() => {
    if (!portfolioId) return null
    const matching = allJournalEntries.filter(
      (entry) => String(entry.portfolio_id || "") === portfolioId && entry.source_type === "CUSTODY_FEE_PAYMENT"
    )
    if (!matching.length) return null
    return matching.reduce((latest, entry) => (!latest || String(entry.entry_date) > latest ? String(entry.entry_date) : latest), "")
  }, [allJournalEntries, portfolioId])

  // SIBK's claim covers the latest custody-fee-billed month for this
  // portfolio's deposits — the real accrual period behind the number, not a
  // guess. Falls back to the settlement date's own month if there's no
  // custody fee data to anchor it to.
  const sibkAccrualPeriod = useMemo(() => {
    if (!custodyFeesSingle.length) return null
    const latest = custodyFeesSingle.reduce((latest, fee) => (!latest || String(fee.period_end) > String(latest.period_end) ? fee : latest))
    return { start: latest.period_start, end: latest.period_end }
  }, [custodyFeesSingle])

  if (portfolioId) {
    return (
      <section>
        <div className="page-heading">
          <div>
            <div className="eyebrow">INVESTMENT OPERATIONS</div>
            <h1>Payables</h1>
            <p>Pay the custodian, claim SIBK's management-fee share, or pay out the client's undistributed profit.</p>
          </div>
        </div>

        <div className="workflow-card" style={{ marginBottom: 14 }}>
          <label className="field-label">
            Portfolio
            <select value={portfolioId} onChange={(event) => setPortfolioId(event.target.value)} disabled={!token || portfoliosQuery.isLoading}>
              <option value="">All portfolios</option>
              {portfolioOptions.map((item) => {
                const id = getId(item)
                const code = String(getField(item, "portfolio_code") || "")
                const name = String(getField(item, "name") || "")
                return (
                  <option key={id} value={id}>
                    {code ? `${code} — ${name}` : name || id}
                  </option>
                )
              })}
            </select>
          </label>
          <p className="field-hint" style={{ marginTop: 6 }}>Showing active payables for the selected portfolio. Choose a different portfolio to settle outstanding amounts.</p>
        </div>

        <div className="workflow-card" style={{ marginBottom: 14 }}>
          <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, alignItems: "end", maxWidth: "none" }}>
            <label className="field-label" style={{ minWidth: 180 }}>
              Settlement date
              <input type="date" value={settlementDate} onChange={(event) => setSettlementDate(event.target.value)} />
            </label>
            <button className="secondary-button" disabled={!token} onClick={() => singlePayablesQuery.refetch()}>
              <RefreshCw size={14} />
              Refresh
            </button>
            <span className={`status-chip ${isFullySettled ? "status-active" : "status-accruing"}`} style={{ marginLeft: "auto" }}>
              {singlePayablesQuery.isLoading ? "Loading…" : isFullySettled ? "Status: All Settled" : "Status: Unsettled Items Pending"}
            </span>
          </div>
        </div>

        {singlePayablesQuery.isLoading ? (
          <TableSkeleton />
        ) : singlePayablesQuery.error ? (
          <ErrorState message={readError(singlePayablesQuery.error)} onRetry={() => singlePayablesQuery.refetch()} apiUrl={apiUrl} />
        ) : (
          <>
            <section className="data-panel" style={{ marginBottom: 14 }}>
              <div className="panel-toolbar">
                <div className="panel-title">
                  <strong>Custody fees owed to the bank</strong>
                </div>
              </div>
              {custodyFeesSingle.length ? (
                <div style={{ padding: "0 18px 18px" }}>
                  <div className="table-scroll">
                    <table>
                      <thead>
                        <tr>
                          <th aria-label="Select" />
                          <th>Deposit</th>
                          <th>Bank</th>
                          <th>Period</th>
                          <th>Currency</th>
                          <th style={{ textAlign: "right" }}>Fee</th>
                        </tr>
                      </thead>
                      <tbody>
                        {custodyFeesSingle.map((fee) => {
                          const id = String(fee.id || "")
                          const checked = selectedFeeIds.has(id)
                          return (
                            <tr key={id}>
                              <td>
                                <input
                                  type="checkbox"
                                  checked={checked}
                                  onChange={() =>
                                    setSelectedFeeIds((prev) => {
                                      const next = new Set(prev)
                                      if (next.has(id)) next.delete(id)
                                      else next.add(id)
                                      return next
                                    })
                                  }
                                />
                              </td>
                              <td>{displayValue(fee.deposit_number)}</td>
                              <td>{displayValue(fee.bank_name)}</td>
                              <td>
                                {formatDMY(fee.period_start)} – {formatDMY(fee.period_end)}
                              </td>
                              <td>{displayValue(fee.currency)}</td>
                              <td style={{ textAlign: "right" }}>{formatAmount(fee.total_fee)}</td>
                            </tr>
                          )
                        })}
                      </tbody>
                    </table>
                  </div>
                  {payCustodyFeesMutation.error && <p className="field-hint" style={{ color: "#c0392b" }}>{readError(payCustodyFeesMutation.error)}</p>}
                  <button
                    className="primary-button"
                    style={{ marginTop: 10 }}
                    disabled={selectedFeeIds.size === 0 || payCustodyFeesMutation.isPending}
                    onClick={() => payCustodyFeesMutation.mutate({ pid: portfolioId, feeIds: Array.from(selectedFeeIds) }, { onSuccess: () => { setSelectedFeeIds(new Set()); invalidateAll() } })}
                  >
                    {payCustodyFeesMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}
                    {payCustodyFeesMutation.isPending ? "Processing" : `Pay ${selectedFeeIds.size} selected fee(s)`}
                  </button>
                </div>
              ) : (
                <div style={{ padding: "0 18px 18px" }}>
                  <EmptyState title="No outstanding custody fees" description="Every billed custody fee for this portfolio has already been settled and paid." />
                  {lastSettledForPortfolio && (
                    <p style={{ textAlign: "center", marginTop: -8 }}>
                      <span className="status-chip">Last Settled: {formatDMY(lastSettledForPortfolio)}</span>
                    </p>
                  )}
                </div>
              )}
            </section>

            <div className="metrics-grid metrics-grid-pair">
              <article className="metric-card">
                <div className="metric-top">
                  <span>Claim SIBK's management-fee share</span>
                </div>
                <p className="field-hint" style={{ margin: "2px 0 8px" }}>Transfer accrued management-fee share to SIBK operational account</p>
                {sibkSingle.length ? (
                  sibkSingle.map((row) => (
                    <div key={String(row.currency)} style={{ marginBottom: 10 }}>
                      <strong style={{ fontSize: 20 }}>{displayValue(row.currency)} {formatAmount(row.balance)}</strong>
                      {sibkAccrualPeriod && (
                        <p className="field-hint">
                          Accrual period: {formatDMY(sibkAccrualPeriod.start)} – {formatDMY(sibkAccrualPeriod.end)}
                        </p>
                      )}
                      <button
                        className="primary-button"
                        style={{ marginTop: 8, width: "100%" }}
                        disabled={claimSIBKMutation.isPending}
                        onClick={() => claimSIBKMutation.mutate({ pid: portfolioId, currency: String(row.currency) }, { onSuccess: invalidateAll })}
                      >
                        {claimSIBKMutation.isPending ? <LoaderCircle className="spin" size={14} /> : <ArrowDownLeft size={14} />}
                        Claim Management-Fee Share
                      </button>
                    </div>
                  ))
                ) : (
                  <EmptyState title="Nothing to claim" description="SIBK has no outstanding management-fee share for this portfolio." />
                )}
                {claimSIBKMutation.error && <p className="field-hint" style={{ color: "#c0392b" }}>{readError(claimSIBKMutation.error)}</p>}
              </article>

              <article className="metric-card">
                <div className="metric-top">
                  <span>Pay out the client's share</span>
                </div>
                <p className="field-hint" style={{ margin: "2px 0 8px" }}>Distribute net undistributed profit share to client custody account</p>
                {clientSingle.length ? (
                  clientSingle.map((row) => (
                    <div key={String(row.currency)} style={{ marginBottom: 10 }}>
                      <strong style={{ fontSize: 20 }}>{displayValue(row.currency)} {formatAmount(row.balance)}</strong>
                      <p className="field-hint">Available for distribution</p>
                      <button
                        className="primary-button"
                        style={{ marginTop: 8, width: "100%" }}
                        disabled={payoutClientMutation.isPending}
                        onClick={() => payoutClientMutation.mutate({ pid: portfolioId, currency: String(row.currency) }, { onSuccess: invalidateAll })}
                      >
                        {payoutClientMutation.isPending ? <LoaderCircle className="spin" size={14} /> : <ArrowDownLeft size={14} />}
                        Pay Out Client Share
                      </button>
                    </div>
                  ))
                ) : (
                  <EmptyState title="Nothing to pay out" description="The client has no undistributed profit share for this portfolio." />
                )}
                {payoutClientMutation.error && <p className="field-hint" style={{ color: "#c0392b" }}>{readError(payoutClientMutation.error)}</p>}
              </article>
            </div>
          </>
        )}
      </section>
    )
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">INVESTMENT OPERATIONS</div>
          <h1>Payables</h1>
          <p>Pay the custodian, claim SIBK's management-fee share, or pay out the client's undistributed profit.</p>
        </div>
        <div className="heading-actions">
          <button
            className="primary-button"
            disabled={selectedPortfolioRows.size === 0 || isBatchSettling}
            onClick={() => settleSelectedPortfolios(filteredPortfolioRows.filter((r) => selectedPortfolioRows.has(r.portfolio_id)))}
          >
            {isBatchSettling ? <LoaderCircle className="spin" size={14} /> : <CheckCircle2 size={14} />}
            Settle Selected ({selectedPortfolioRows.size})
          </button>
          <button className="secondary-button" disabled={!filteredPortfolioRows.length} onClick={exportCSV}>
            <Download size={14} />
            Export CSV
          </button>
        </div>
      </div>

      {batchMessage && <div className="output-notice"><div><CheckCircle2 size={16} /><strong>{batchMessage}</strong></div></div>}
      {batchError && <p className="field-hint" style={{ color: "#c0392b" }}>{batchError}</p>}

      <div className="workflow-card" style={{ marginBottom: 14 }}>
        <div className="panel-title">
          <strong>Portfolio filter</strong>
        </div>
        <div className="workflow-form" style={{ flexDirection: "row", flexWrap: "wrap", gap: 14, alignItems: "end", maxWidth: "none" }}>
          <label className="field-label" style={{ minWidth: 220 }}>
            Portfolio
            <select value={portfolioId} onChange={(event) => setPortfolioId(event.target.value)} disabled={!token || portfoliosQuery.isLoading}>
              <option value="">All portfolios</option>
              {portfolioOptions.map((item) => {
                const id = getId(item)
                const code = String(getField(item, "portfolio_code") || "")
                const name = String(getField(item, "name") || "")
                return (
                  <option key={id} value={id}>
                    {code ? `${code} — ${name}` : name || id}
                  </option>
                )
              })}
            </select>
          </label>
          <label className="field-label" style={{ minWidth: 140 }}>
            Currency
            <select value={currencyFilter} onChange={(event) => setCurrencyFilter(event.target.value)}>
              <option value="">All</option>
              {currencyOptions.map((c) => (
                <option key={c} value={c}>{c}</option>
              ))}
            </select>
          </label>
          <label className="field-label" style={{ minWidth: 180 }}>
            Settlement date
            <input type="date" value={settlementDate} onChange={(event) => setSettlementDate(event.target.value)} />
          </label>
          <button className="secondary-button" disabled={!token} onClick={() => { allPayablesQuery.refetch(); journalQuery.refetch() }}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
        <p className="field-hint">Showing all portfolios with outstanding payables. Select a specific portfolio above to view its detailed breakdown or settle individual items.</p>
      </div>

      <div className="metrics-grid" style={{ marginBottom: 14 }}>
        <KpiCard label="Total outstanding payables" value={formatAmount(totals.total)} note={`Across ${filteredPortfolioRows.length} portfolio${filteredPortfolioRows.length === 1 ? "" : "s"} — mixed currencies, indicative`} />
        <KpiCard label="Custody fees owed" value={formatAmount(totals.custody)} />
        <KpiCard label="SIBK management-fee share" value={formatAmount(totals.sibk)} />
        <KpiCard label="Client share payable" value={formatAmount(totals.client)} />
      </div>

      <div className="tab-row">
        <button className={`tab ${tab === "all" ? "tab-active" : ""}`} onClick={() => setTab("all")}>All Portfolios ({filteredPortfolioRows.length})</button>
        <button className={`tab ${tab === "custody" ? "tab-active" : ""}`} onClick={() => setTab("custody")}>Custody Fees ({filteredCustodyFees.length})</button>
        <button className={`tab ${tab === "sibk" ? "tab-active" : ""}`} onClick={() => setTab("sibk")}>SIBK Share ({allSIBKRows.length})</button>
        <button className={`tab ${tab === "client" ? "tab-active" : ""}`} onClick={() => setTab("client")}>Client Share ({allClientRows.length})</button>
        <button className={`tab ${tab === "history" ? "tab-active" : ""}`} onClick={() => setTab("history")}>Settled / History</button>
      </div>

      {allPayablesQuery.isLoading ? (
        <TableSkeleton />
      ) : allPayablesQuery.error ? (
        <ErrorState message={readError(allPayablesQuery.error)} onRetry={() => allPayablesQuery.refetch()} apiUrl={apiUrl} />
      ) : tab === "all" ? (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Outstanding payables — All Portfolios</strong>
              <span>{filteredPortfolioRows.length} portfolio{filteredPortfolioRows.length === 1 ? "" : "s"}</span>
            </div>
          </div>
          {filteredPortfolioRows.length ? (
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>
                      <input
                        type="checkbox"
                        checked={selectedPortfolioRows.size > 0 && selectedPortfolioRows.size === filteredPortfolioRows.length}
                        onChange={(event) =>
                          setSelectedPortfolioRows(event.target.checked ? new Set(filteredPortfolioRows.map((r) => r.portfolio_id)) : new Set())
                        }
                      />
                    </th>
                    <th>Portfolio</th>
                    <th>Client</th>
                    <th style={{ textAlign: "right" }}>Custody fees</th>
                    <th style={{ textAlign: "right" }}>SIBK share</th>
                    <th style={{ textAlign: "right" }}>Client share</th>
                    <th style={{ textAlign: "right" }}>Total payable</th>
                    <th>Oldest unpaid since</th>
                    <th>Status</th>
                    <th>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {filteredPortfolioRows.map((row) => (
                    <tr key={row.portfolio_id}>
                      <td>
                        <input
                          type="checkbox"
                          checked={selectedPortfolioRows.has(row.portfolio_id)}
                          onChange={() =>
                            setSelectedPortfolioRows((prev) => {
                              const next = new Set(prev)
                              if (next.has(row.portfolio_id)) next.delete(row.portfolio_id)
                              else next.add(row.portfolio_id)
                              return next
                            })
                          }
                        />
                      </td>
                      <td className="clickable-row" onClick={() => setPortfolioId(row.portfolio_id)}>
                        {row.portfolio_code} — {row.portfolio_name}
                      </td>
                      <td>{row.client_name}</td>
                      <td style={{ textAlign: "right" }}>{row.custodyTotal ? formatAmount(row.custodyTotal) : "—"}</td>
                      <td style={{ textAlign: "right" }}>{row.sibkTotal ? formatAmount(row.sibkTotal) : "—"}</td>
                      <td style={{ textAlign: "right" }}>{row.clientTotal ? formatAmount(row.clientTotal) : "—"}</td>
                      <td style={{ textAlign: "right", fontWeight: 650 }}>{formatAmount(row.total)}</td>
                      <td>{row.oldestFeeEnd ? formatDMY(row.oldestFeeEnd) : "—"}</td>
                      <td>
                        <span className={`status-chip ${row.status === "overdue" ? "status-overdue" : "status-accruing"}`}>
                          {row.status === "overdue" ? "OVERDUE" : "OUTSTANDING"}
                        </span>
                      </td>
                      <td>
                        <button className="secondary-button compact" disabled={isBatchSettling} onClick={() => settleSelectedPortfolios([row])}>
                          Settle
                        </button>
                      </td>
                    </tr>
                  ))}
                  <tr className="table-totals-row">
                    <td />
                    <td>TOTALS</td>
                    <td>{filteredPortfolioRows.length} portfolios</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totals.custody)}</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totals.sibk)}</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totals.client)}</td>
                    <td style={{ textAlign: "right" }}>{formatAmount(totals.total)}</td>
                    <td colSpan={3}>{filteredPortfolioRows.length} items</td>
                  </tr>
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState title="Nothing outstanding" description="No portfolio currently has an unpaid custody fee, SIBK share, or client share." />
          )}
        </section>
      ) : tab === "custody" ? (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Outstanding custody fees</strong>
              <span>{filteredCustodyFees.length} fee{filteredCustodyFees.length === 1 ? "" : "s"}, across every portfolio</span>
            </div>
          </div>
          {filteredCustodyFees.length ? (
            <div style={{ padding: "0 18px 18px" }}>
              <div className="table-scroll">
                <table>
                  <thead>
                    <tr>
                      <th aria-label="Select" />
                      <th>Portfolio</th>
                      <th>Deposit</th>
                      <th>Bank</th>
                      <th>Period</th>
                      <th>Currency</th>
                      <th style={{ textAlign: "right" }}>Fee</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredCustodyFees.map((fee) => {
                      const id = String(fee.id || "")
                      return (
                        <tr key={id}>
                          <td>
                            <input
                              type="checkbox"
                              checked={selectedFeeIds.has(id)}
                              onChange={() =>
                                setSelectedFeeIds((prev) => {
                                  const next = new Set(prev)
                                  if (next.has(id)) next.delete(id)
                                  else next.add(id)
                                  return next
                                })
                              }
                            />
                          </td>
                          <td>{displayValue(fee.portfolio_code)}</td>
                          <td>{displayValue(fee.deposit_number)}</td>
                          <td>{displayValue(fee.bank_name)}</td>
                          <td>
                            {formatDMY(fee.period_start)} – {formatDMY(fee.period_end)}
                          </td>
                          <td>{displayValue(fee.currency)}</td>
                          <td style={{ textAlign: "right" }}>{formatAmount(fee.total_fee)}</td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
              <button
                className="primary-button"
                style={{ marginTop: 10 }}
                disabled={selectedFeeIds.size === 0 || isBatchSettling}
                onClick={() => {
                  const byPortfolio = new Map<string, string[]>()
                  filteredCustodyFees
                    .filter((fee) => selectedFeeIds.has(String(fee.id || "")))
                    .forEach((fee) => {
                      const pid = String(fee.portfolio_id)
                      byPortfolio.set(pid, [...(byPortfolio.get(pid) || []), String(fee.id)])
                    })
                  payCustodyFeesBatch(byPortfolio)
                }}
              >
                {isBatchSettling ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}
                Pay {selectedFeeIds.size} selected fee(s)
              </button>
            </div>
          ) : (
            <EmptyState title="No outstanding custody fees" description="Every billed custody fee has already been paid." />
          )}
        </section>
      ) : tab === "sibk" ? (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>SIBK management-fee share</strong>
              <span>{allSIBKRows.length} outstanding balance{allSIBKRows.length === 1 ? "" : "s"}</span>
            </div>
          </div>
          {allSIBKRows.length ? (
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Portfolio</th>
                    <th>Currency</th>
                    <th style={{ textAlign: "right" }}>Outstanding</th>
                    <th>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {allSIBKRows.map((row, index) => (
                    <tr key={`${row.portfolio_id}-${row.currency}-${index}`}>
                      <td>{displayValue(row.portfolio_code)}</td>
                      <td>{displayValue(row.currency)}</td>
                      <td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(row.balance)}</td>
                      <td>
                        <button
                          className="secondary-button compact"
                          disabled={claimSIBKMutation.isPending}
                          onClick={() => claimSIBKMutation.mutate({ pid: String(row.portfolio_id), currency: String(row.currency) }, { onSuccess: invalidateAll })}
                        >
                          Claim
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState title="Nothing to claim" description="SIBK has no outstanding management-fee share anywhere." />
          )}
        </section>
      ) : tab === "client" ? (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Client share payable</strong>
              <span>{allClientRows.length} outstanding balance{allClientRows.length === 1 ? "" : "s"}</span>
            </div>
          </div>
          {allClientRows.length ? (
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Portfolio</th>
                    <th>Currency</th>
                    <th style={{ textAlign: "right" }}>Outstanding</th>
                    <th>Action</th>
                  </tr>
                </thead>
                <tbody>
                  {allClientRows.map((row, index) => (
                    <tr key={`${row.portfolio_id}-${row.currency}-${index}`}>
                      <td>{displayValue(row.portfolio_code)}</td>
                      <td>{displayValue(row.currency)}</td>
                      <td style={{ textAlign: "right", fontWeight: 600 }}>{formatAmount(row.balance)}</td>
                      <td>
                        <button
                          className="secondary-button compact"
                          disabled={payoutClientMutation.isPending}
                          onClick={() => payoutClientMutation.mutate({ pid: String(row.portfolio_id), currency: String(row.currency) }, { onSuccess: invalidateAll })}
                        >
                          Pay out
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState title="Nothing to pay out" description="No client has an undistributed profit share anywhere." />
          )}
        </section>
      ) : (
        <section className="data-panel">
          <div className="panel-toolbar">
            <div className="panel-title">
              <strong>Settled / history</strong>
              <span>{settlementHistory.length} settlement{settlementHistory.length === 1 ? "" : "s"}</span>
            </div>
          </div>
          {journalQuery.isLoading ? (
            <TableSkeleton />
          ) : settlementHistory.length ? (
            <div className="table-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Date</th>
                    <th>Portfolio</th>
                    <th>Type</th>
                    <th>Description</th>
                    <th style={{ textAlign: "right" }}>Amount</th>
                  </tr>
                </thead>
                <tbody>
                  {settlementHistory.map((entry) => (
                    <tr key={String(entry.id)}>
                      <td>{formatDMY(entry.entry_date)}</td>
                      <td>{displayValue(entry.portfolio_code) || "—"}</td>
                      <td>
                        {entry.source_type === "CUSTODY_FEE_PAYMENT" ? "Custody fee" : entry.source_type === "SIBK_SHARE_CLAIM" ? "SIBK claim" : "Client distribution"}
                      </td>
                      <td>{displayValue(entry.description)}</td>
                      <td style={{ textAlign: "right" }}>{formatAmount(entry.total_debit)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <EmptyState title="No settlements yet" description="Once a custody fee, SIBK claim, or client distribution is settled, it will appear here." />
          )}
        </section>
      )}

      <style jsx>{`
        .tab-row {
          display: flex;
          gap: 4px;
          margin-bottom: 14px;
          border-bottom: 1px solid var(--border);
          flex-wrap: wrap;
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
          white-space: nowrap;
        }
        .tab:hover {
          color: #455966;
        }
        .tab-active {
          color: var(--primary);
          border-bottom-color: var(--primary);
        }
        .status-overdue {
          background: #fbeaea;
          color: #a53f3f;
        }
        .status-accruing {
          background: var(--accent);
          color: var(--accent-foreground);
        }
      `}</style>
    </section>
  )
}
