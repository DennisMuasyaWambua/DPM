'use client'

import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { AlertCircle, ArrowDownLeft, ChevronDown, ChevronRight, LoaderCircle, RefreshCw, X } from "lucide-react"
import { apiRequest, displayValue, getField, unwrapCollection } from "@/lib/api/client"

function getId(record: unknown) {
  if (!record || typeof record !== "object") return ""
  const row = record as Record<string, unknown>
  return String(row.id ?? row.client_id ?? row.portfolio_id ?? row.fixed_deposit_id ?? row.journal_entry_id ?? "")
}

function readError(error: unknown) {
  return error instanceof Error ? error.message : "Something went wrong."
}

function formatAmount(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—"
  const num = typeof value === "number" ? value : parseFloat(String(value))
  if (Number.isNaN(num)) return displayValue(value)
  return num.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function toNumber(value: unknown): number {
  if (value === null || value === undefined || value === "") return 0
  const num = typeof value === "number" ? value : parseFloat(String(value))
  return Number.isNaN(num) ? 0 : num
}

function parseISODate(value: unknown): Date | null {
  if (value === null || value === undefined || value === "") return null
  const date = new Date(String(value))
  return Number.isNaN(date.getTime()) ? null : date
}

function formatMonthShort(value: unknown): string {
  const date = parseISODate(value)
  if (!date) return "—"
  return date.toLocaleDateString(undefined, { month: "short", year: "numeric" })
}

function formatDMY(value: unknown): string {
  const date = parseISODate(value)
  if (!date) return "—"
  return `${String(date.getDate()).padStart(2, "0")}-${String(date.getMonth() + 1).padStart(2, "0")}-${date.getFullYear()}`
}

function todayISODate() {
  return new Date().toISOString().slice(0, 10)
}

function toDMY(iso: string) {
  return iso.split("-").reverse().join("-")
}

function monthsBetween(start: Date, end: Date) {
  return Math.max(0, Math.round((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24 * 30.4375)))
}

function OutputNotice({ data }: { data: unknown }) {
  const message = typeof data === "string" ? data : JSON.stringify(data, null, 2)
  return (
    <div className="output-notice">
      <div>
        <AlertCircle size={16} />
        <strong>Operation output</strong>
      </div>
      <pre>{message}</pre>
    </div>
  )
}

function ErrorNotice({ message }: { message: string }) {
  return (
    <div className="error-notice">
      <AlertCircle size={16} />
      <span>{message}</span>
    </div>
  )
}

function ErrorState({ message, onRetry, apiUrl }: { message: string; onRetry: () => void; apiUrl: string }) {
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

function EmptyState({ title, description }: { title: string; description: string }) {
  return (
    <div className="empty-state">
      <strong>{title}</strong>
      <p>{description}</p>
    </div>
  )
}

function TableSkeleton() {
  return <div className="table-skeleton"><div style={{ height: 140, background: "#f3f5f7", borderRadius: 6 }} /></div>
}

type QuickRange = "year" | "12m" | "custom"

export function AccrualsPage({
  apiUrl,
  token,
  search,
  onOperation,
  output,
  onOpenPosting,
}: {
  apiUrl: string
  token: string | null
  search: string
  onOperation: (operation: { path: string; method: string; body?: Record<string, unknown>; label: string; bulk?: boolean } | null) => void
  output: unknown
  onOpenPosting: (journalEntryId: string) => void
}) {
  const queryClient = useQueryClient()
  const [expandedDeposit, setExpandedDeposit] = useState<string | null>(null)
  const [receivingDepositId, setReceivingDepositId] = useState<string | null>(null)
  const [receiveDate, setReceiveDate] = useState(todayISODate())
  const [receiveBreakdown, setReceiveBreakdown] = useState<Record<string, unknown> | null>(null)
  const [startDate, setStartDate] = useState("")
  const [endDate, setEndDate] = useState("")
  const [quickRange, setQuickRange] = useState<QuickRange>("custom")
  const [custodianFilter, setCustodianFilter] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [currencyFilter, setCurrencyFilter] = useState("")
  const [portfolioFilter, setPortfolioFilter] = useState("")
  const [selectedMonthIds, setSelectedMonthIds] = useState<Set<string>>(new Set())
  const [receiveMonthDate, setReceiveMonthDate] = useState(todayISODate())
  const [receiveMonthlyBreakdown, setReceiveMonthlyBreakdown] = useState<Record<string, unknown> | null>(null)

  const depositsQuery = useQuery({
    queryKey: ["fixed-deposits-for-accruals", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/getfixeddeposits", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const deposits = unwrapCollection(depositsQuery.data)

  const periodParams = [
    startDate ? `start_date=${encodeURIComponent(toDMY(startDate))}` : "",
    endDate ? `end_date=${encodeURIComponent(toDMY(endDate))}` : "",
  ]
    .filter(Boolean)
    .join("&")

  const accrualsQuery = useQuery({
    queryKey: ["all-accruals", apiUrl, token, periodParams],
    queryFn: async () => (await apiRequest(apiUrl, `/api/accruals?${periodParams}`, {}, token)).data,
    enabled: !!token,
    retry: false,
  })

  const rawAccruals = unwrapCollection(accrualsQuery.data)

  const scheduleQuery = useQuery({
    queryKey: ["expanded-schedule", apiUrl, token, expandedDeposit],
    queryFn: async () =>
      expandedDeposit
        ? (await apiRequest(apiUrl, `/api/fixeddeposits/${encodeURIComponent(expandedDeposit)}/schedule`, {}, token)).data
        : null,
    enabled: !!token && !!expandedDeposit,
    retry: false,
  })

  const scheduleRows = useMemo(() => {
    const payload = scheduleQuery.data as Record<string, unknown> | undefined
    const months = (payload?.schedule as Record<string, unknown>[] | null | undefined) || []
    return months.map((month) => ({ ...month, id: String(month.period) }))
  }, [scheduleQuery.data])

  const receiveMutation = useMutation({
    mutationFn: async () =>
      (await apiRequest(apiUrl, `/api/fixeddeposits/${encodeURIComponent(receivingDepositId || "")}/profit/receive`, {
        method: "POST",
        body: JSON.stringify({ received_date: toDMY(receiveDate) }),
      }, token)).data,
    onSuccess: (data) => {
      setReceiveBreakdown((data as Record<string, unknown>)?.breakdown as Record<string, unknown> || null)
      queryClient.invalidateQueries({ queryKey: ["all-accruals"] })
      queryClient.invalidateQueries({ queryKey: ["expanded-schedule"] })
    },
  })

  const receiveMonthlyMutation = useMutation({
    mutationFn: async () => {
      const accrualIds = Array.from(selectedMonthIds)
      return (await apiRequest(apiUrl, `/api/fixeddeposits/${encodeURIComponent(expandedDeposit || "")}/profit/receive-monthly`, {
        method: "POST",
        body: JSON.stringify({ accrual_ids: accrualIds, received_date: toDMY(receiveMonthDate) }),
      }, token)).data
    },
    onSuccess: (data) => {
      setSelectedMonthIds(new Set())
      setReceiveMonthlyBreakdown((data as Record<string, unknown>)?.breakdown as Record<string, unknown> || null)
      queryClient.invalidateQueries({ queryKey: ["expanded-schedule"] })
      queryClient.invalidateQueries({ queryKey: ["all-accruals"] })
    },
  })

  function toggleExpanded(depositId: string) {
    setExpandedDeposit((current) => (current === depositId ? null : depositId))
    setSelectedMonthIds(new Set())
    setReceiveMonthlyBreakdown(null)
  }

  function toggleMonth(monthId: string) {
    setSelectedMonthIds((prev) => {
      const next = new Set(prev)
      if (next.has(monthId)) next.delete(monthId)
      else next.add(monthId)
      return next
    })
  }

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
    }
  }

  const depositsSummary = useMemo(() => {
    const summary: Record<
      string,
      { deposit: Record<string, unknown>; totalAccrued: number; accrualCount: number; hasUnreceived: boolean }
    > = {}

    deposits.forEach((deposit) => {
      const depositId = getId(deposit)
      if (!depositId) return
      summary[depositId] = {
        deposit: deposit as Record<string, unknown>,
        totalAccrued: 0,
        accrualCount: 0,
        hasUnreceived: false,
      }
    })

    rawAccruals.forEach((accrual) => {
      const depositId = String(getField(accrual, "fixed_deposit_id") || "")
      if (!summary[depositId]) return
      const status = String(getField(accrual, "status") || "").toUpperCase()
      summary[depositId].totalAccrued = Math.max(
        summary[depositId].totalAccrued,
        toNumber(getField(accrual, "cumulative_profit"))
      )
      summary[depositId].accrualCount += 1
      if (status !== "POSTED") summary[depositId].hasUnreceived = true
    })

    return Object.values(summary).sort((a, b) =>
      String(getField(b.deposit, "deposit_number") || "").localeCompare(
        String(getField(a.deposit, "deposit_number") || "")
      )
    )
  }, [deposits, rawAccruals])

  const custodianOptions = useMemo(() => {
    const set = new Set<string>()
    deposits.forEach((deposit) => {
      const name = String(getField(deposit, "bank.name") || "").trim()
      if (name) set.add(name)
    })
    return Array.from(set).sort()
  }, [deposits])

  const currencyOptions = useMemo(() => {
    const set = new Set<string>()
    deposits.forEach((deposit) => {
      const currency = String(getField(deposit, "currency") || "").trim()
      if (currency) set.add(currency)
    })
    return Array.from(set).sort()
  }, [deposits])

  const portfolioOptions = useMemo(() => {
    const byId = new Map<string, string>()
    deposits.forEach((deposit) => {
      const id = String(getField(deposit, "portfolio_id") || "")
      if (!id) return
      const code = String(getField(deposit, "portfolio.portfolio_code") || "") || id
      byId.set(id, code)
    })
    return Array.from(byId.entries()).sort((a, b) => a[1].localeCompare(b[1]))
  }, [deposits])

  const filteredSummary = useMemo(() => {
    const term = search.toLowerCase().trim()
    return depositsSummary.filter((item) => {
      if (term && !JSON.stringify(item).toLowerCase().includes(term)) return false
      if (custodianFilter && String(getField(item.deposit, "bank.name") || "") !== custodianFilter) return false
      if (currencyFilter && String(getField(item.deposit, "currency") || "") !== currencyFilter) return false
      if (portfolioFilter && String(getField(item.deposit, "portfolio_id") || "") !== portfolioFilter) return false
      if (statusFilter === "active" && !item.hasUnreceived) return false
      if (statusFilter === "received" && item.hasUnreceived) return false
      return true
    })
  }, [depositsSummary, search, custodianFilter, currencyFilter, portfolioFilter, statusFilter])

  const accrualStatusById = useMemo(() => {
    const map: Record<string, string> = {}
    rawAccruals.forEach((accrual) => {
      const id = getId(accrual)
      if (id) map[id] = String(getField(accrual, "status") || "").toUpperCase()
    })
    return map
  }, [rawAccruals])

  const periodLabel = startDate || endDate ? `${startDate ? formatDMY(startDate) : "the beginning"} to ${endDate ? formatDMY(endDate) : "now"}` : "all history"

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">INVESTMENT OPERATIONS</div>
          <h1>Accruals</h1>
          <p>Review accrued investment profit by deposit. Click a deposit to see its monthly accrual schedule. Accrued profit is distinct from profit received.</p>
        </div>
        <div className="heading-actions">
          <button
            className="primary-button"
            disabled={!token}
            onClick={() =>
              onOperation({
                path: "/api/accruals/run",
                method: "POST",
                body: { accrual_date: "" },
                label: "Run all accruals",
                bulk: true,
              })
            }
          >
            <RefreshCw size={14} />
            Run all accruals
          </button>
          <button
            className="secondary-button"
            disabled={!token}
            onClick={() => {
              if (token) void accrualsQuery.refetch()
            }}
          >
            <RefreshCw size={14} />
            Refresh data
          </button>
        </div>
      </div>

      {output !== null && <OutputNotice data={output} />}

      <div className="filter-bar" style={{ marginBottom: 14 }}>
        <div className="segmented">
          <button className={quickRange === "year" ? "segmented-option active" : "segmented-option"} onClick={() => applyQuickRange("year")}>This year</button>
          <button className={quickRange === "12m" ? "segmented-option active" : "segmented-option"} onClick={() => applyQuickRange("12m")}>Last 12m</button>
          <button
            className={quickRange === "custom" && !startDate && !endDate ? "segmented-option active" : "segmented-option"}
            onClick={() => {
              setQuickRange("custom")
              setStartDate("")
              setEndDate("")
            }}
          >
            All history
          </button>
        </div>
        <input
          type="date"
          className="filter-select"
          value={startDate}
          disabled={!token}
          onChange={(event) => {
            setStartDate(event.target.value)
            setQuickRange("custom")
          }}
        />
        <span style={{ color: "#99a4aa", fontSize: 10 }}>to</span>
        <input
          type="date"
          className="filter-select"
          value={endDate}
          disabled={!token}
          onChange={(event) => {
            setEndDate(event.target.value)
            setQuickRange("custom")
          }}
        />
        <select className="filter-select" value={portfolioFilter} onChange={(event) => setPortfolioFilter(event.target.value)}>
          <option value="">All portfolios</option>
          {portfolioOptions.map(([id, code]) => (
            <option key={id} value={id}>{code}</option>
          ))}
        </select>
        <select className="filter-select" value={custodianFilter} onChange={(event) => setCustodianFilter(event.target.value)}>
          <option value="">All custodians</option>
          {custodianOptions.map((name) => (
            <option key={name} value={name}>{name}</option>
          ))}
        </select>
        <select className="filter-select" value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)}>
          <option value="">All statuses</option>
          <option value="active">Active · accruing</option>
          <option value="received">Fully received</option>
        </select>
        <select className="filter-select" value={currencyFilter} onChange={(event) => setCurrencyFilter(event.target.value)}>
          <option value="">All currencies</option>
          {currencyOptions.map((currency) => (
            <option key={currency} value={currency}>{currency}</option>
          ))}
        </select>
        <button
          className="icon-button"
          aria-label="Refresh"
          disabled={!token}
          onClick={() => {
            if (token) void accrualsQuery.refetch()
          }}
        >
          <RefreshCw size={14} />
        </button>
      </div>

      <section className="data-panel">
        <div className="panel-toolbar">
          <div className="panel-title">
            <strong>Deposits</strong>
            <span>
              {accrualsQuery.isLoading ? "Loading records" : `${filteredSummary.length} of ${depositsSummary.length} deposits`} · {periodLabel}
            </span>
          </div>
        </div>

        {accrualsQuery.isLoading ? (
          <TableSkeleton />
        ) : accrualsQuery.error ? (
          <ErrorState message={readError(accrualsQuery.error)} onRetry={() => accrualsQuery.refetch()} apiUrl={apiUrl} />
        ) : filteredSummary.length ? (
          <div className="deposits-list">
            {filteredSummary.map((item) => {
              const depositId = getId(item.deposit)
              const isExpanded = expandedDeposit === depositId
              const placement = parseISODate(getField(item.deposit, "placement_date"))
              const maturity = parseISODate(getField(item.deposit, "maturity_date"))
              const termMonths = placement && maturity ? monthsBetween(placement, maturity) : null
              const durationRange = placement && maturity ? `${formatMonthShort(placement)} - ${formatMonthShort(maturity)}` : "—"

              return (
                <div key={depositId}>
                  <div className="deposit-row" onClick={() => toggleExpanded(depositId)}>
                    <span className="expand-icon">
                      {isExpanded ? <ChevronDown size={18} /> : <ChevronRight size={18} />}
                    </span>
                    <div className="deposit-info">
                      <strong>{displayValue(getField(item.deposit, "deposit_number") || depositId)}</strong>
                      <span>
                        {displayValue(getField(item.deposit, "bank.name") || "Bank unavailable")} · {displayValue(getField(item.deposit, "portfolio.portfolio_code") || "Portfolio unavailable")}
                      </span>
                    </div>
                    <div className="deposit-metric">
                      <span className="metric-label">Principal</span>
                      <strong>{formatAmount(getField(item.deposit, "principal_amount"))} {displayValue(getField(item.deposit, "currency"))}</strong>
                    </div>
                    <div className="deposit-metric">
                      <span className="metric-label">Total accrued</span>
                      <strong>{formatAmount(item.totalAccrued)} {displayValue(getField(item.deposit, "currency"))}</strong>
                    </div>
                    <div className="deposit-metric">
                      <span className="metric-label">Duration / months</span>
                      <strong>{termMonths !== null ? `${termMonths} months` : "—"}</strong>
                      <span className="metric-sub">{durationRange}</span>
                    </div>
                    <div className="deposit-metric deposit-metric-status">
                      <span className="metric-label">Status</span>
                      <span className={`status-chip ${item.hasUnreceived ? "status-accruing" : item.accrualCount ? "status-active" : ""}`}>
                        {item.hasUnreceived ? "Active · accruing" : item.accrualCount ? "Fully received" : "No accruals yet"}
                      </span>
                    </div>
                    <div className="deposit-action" onClick={(event) => event.stopPropagation()}>
                      {item.hasUnreceived && (
                        <button
                          className="secondary-button compact"
                          onClick={() => {
                            setReceivingDepositId(depositId)
                            setReceiveDate(todayISODate())
                            setReceiveBreakdown(null)
                          }}
                        >
                          <ArrowDownLeft size={13} />
                          Receive
                        </button>
                      )}
                    </div>
                  </div>

                  {isExpanded && (
                    <div className="deposit-schedule" onClick={(event) => event.stopPropagation()}>
                      {receiveMonthlyBreakdown && (
                        <div className="output-notice" style={{ marginBottom: 12 }}>
                          <div>
                            <strong>Profit receipt recorded for the selected month(s)</strong>
                          </div>
                          <div className="metrics-grid" style={{ marginTop: 8, marginBottom: 0 }}>
                            <article className="metric-card">
                              <div className="metric-top"><span>Gross received</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.gross_amount)}</strong>
                            </article>
                            <article className="metric-card">
                              <div className="metric-top"><span>WHT withheld at source</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.wht_amount)}</strong>
                            </article>
                            <article className="metric-card">
                              <div className="metric-top"><span>Net received into custody</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.net_amount)}</strong>
                            </article>
                            <article className="metric-card">
                              <div className="metric-top"><span>Custody fee</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.custody_fee)}</strong>
                            </article>
                            <article className="metric-card">
                              <div className="metric-top"><span>Net profit (split between client and SIBK)</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.net_profit)}</strong>
                            </article>
                            <article className="metric-card">
                              <div className="metric-top"><span>Client share</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.client_share)}</strong>
                            </article>
                            <article className="metric-card">
                              <div className="metric-top"><span>SIBK share</span></div>
                              <strong>{formatAmount(receiveMonthlyBreakdown.sibk_share)}</strong>
                            </article>
                          </div>
                        </div>
                      )}
                      {scheduleQuery.isLoading ? (
                        <div style={{ padding: "16px", textAlign: "center" }}>
                          <LoaderCircle className="spin" size={18} style={{ display: "inline-block" }} />
                          <span style={{ marginLeft: "8px" }}>Loading monthly schedule…</span>
                        </div>
                      ) : scheduleQuery.error ? (
                        <ErrorNotice message={readError(scheduleQuery.error)} />
                      ) : scheduleRows.length ? (
                        <>
                          <div className="schedule-table-scroll">
                            <table className="schedule-table">
                              <thead>
                                <tr>
                                  <th className="check-col" />
                                  <th>Month</th>
                                  <th>Accrual period</th>
                                  <th className="num-col">Days</th>
                                  <th className="num-col">Monthly accrued</th>
                                  <th className="num-col">Cumulative accrued</th>
                                  <th className="num-col">WHT</th>
                                  <th className="num-col">Custody fee</th>
                                  <th className="num-col">Net accrued</th>
                                  <th>Status</th>
                                </tr>
                              </thead>
                              <tbody>
                                {scheduleRows.map((row, idx) => {
                                  const hasLedgerRow = Boolean(getField(row, "posted"))
                                  const accrualIdRaw = getField(row, "accrual_id")
                                  const accrualId = accrualIdRaw ? String(accrualIdRaw) : ""
                                  const journalEntryIdRaw = getField(row, "journal_entry_id")
                                  const journalEntryId = journalEntryIdRaw ? String(journalEntryIdRaw) : ""
                                  const status = accrualId ? accrualStatusById[accrualId] || "" : ""
                                  const isReceived = status === "POSTED"
                                  const isSelectable = hasLedgerRow && status === "CALCULATED"
                                  const isSelected = selectedMonthIds.has(accrualId)
                                  const statusLabel = isReceived ? "RECEIVED" : hasLedgerRow ? "POSTED" : "PROJECTED"
                                  const statusClass = isReceived ? "status-active" : hasLedgerRow ? "status-accruing" : ""
                                  const rowClickable = Boolean(journalEntryId)
                                  const accruedProfit = toNumber(getField(row, "accrued_profit"))
                                  const whtAmount = toNumber(getField(row, "wht_amount"))
                                  const custodyFee = toNumber(getField(row, "custody_fee_total"))
                                  const netAccrued = accruedProfit - whtAmount - custodyFee
                                  return (
                                    <tr
                                      key={getId(row) || idx}
                                      className={isSelected ? "row-selected" : isReceived ? "row-received" : ""}
                                      style={{ cursor: isSelectable || rowClickable ? "pointer" : "default" }}
                                      onClick={() => {
                                        if (isSelectable) toggleMonth(accrualId)
                                        else if (rowClickable) onOpenPosting(journalEntryId)
                                      }}
                                    >
                                      <td className="check-col" onClick={(event) => event.stopPropagation()}>
                                        <input
                                          type="checkbox"
                                          checked={isSelected}
                                          disabled={!isSelectable}
                                          onChange={() => toggleMonth(accrualId)}
                                        />
                                      </td>
                                      <td>{displayValue(getField(row, "label"))}</td>
                                      <td>
                                        {formatDMY(getField(row, "period_start"))} to {formatDMY(getField(row, "period_end"))}
                                      </td>
                                      <td className="num-col">{displayValue(getField(row, "day_count"))}</td>
                                      <td className="num-col">{formatAmount(accruedProfit)}</td>
                                      <td className="num-col">{formatAmount(getField(row, "cumulative_profit"))}</td>
                                      <td className="num-col">{formatAmount(whtAmount)}</td>
                                      <td className="num-col">{formatAmount(custodyFee)}</td>
                                      <td className="num-col">{formatAmount(netAccrued)}</td>
                                      <td>
                                        <span className={`status-chip ${statusClass}`}>{statusLabel}</span>
                                      </td>
                                    </tr>
                                  )
                                })}
                              </tbody>
                              <tfoot>
                                <tr className="totals-row">
                                  <td />
                                  <td>Total</td>
                                  <td>—</td>
                                  <td className="num-col">
                                    {scheduleRows.reduce((sum, row) => sum + toNumber(getField(row, "day_count")), 0)}
                                  </td>
                                  <td className="num-col">
                                    {formatAmount(scheduleRows.reduce((sum, row) => sum + toNumber(getField(row, "accrued_profit")), 0))}
                                  </td>
                                  <td className="num-col">
                                    Cumulative {formatAmount(Math.max(...scheduleRows.map((row) => toNumber(getField(row, "cumulative_profit"))), 0))}
                                  </td>
                                  <td className="num-col">
                                    {formatAmount(scheduleRows.reduce((sum, row) => sum + toNumber(getField(row, "wht_amount")), 0))}
                                  </td>
                                  <td className="num-col">
                                    {formatAmount(scheduleRows.reduce((sum, row) => sum + toNumber(getField(row, "custody_fee_total")), 0))}
                                  </td>
                                  <td className="num-col">
                                    {formatAmount(
                                      scheduleRows.reduce(
                                        (sum, row) =>
                                          sum +
                                          (toNumber(getField(row, "accrued_profit")) -
                                            toNumber(getField(row, "wht_amount")) -
                                            toNumber(getField(row, "custody_fee_total"))),
                                        0
                                      )
                                    )}
                                  </td>
                                  <td>{scheduleRows.every((row) => getField(row, "posted")) ? "Complete" : "In progress"}</td>
                                </tr>
                              </tfoot>
                            </table>
                          </div>
                          {selectedMonthIds.size > 0 && (
                            <div className="receive-monthly-bar">
                              <label className="field-label" style={{ minWidth: 160 }}>
                                Receive date
                                <input type="date" value={receiveMonthDate} onChange={(event) => setReceiveMonthDate(event.target.value)} />
                              </label>
                              <button
                                className="primary-button"
                                disabled={receiveMonthlyMutation.isPending}
                                onClick={() => receiveMonthlyMutation.mutate()}
                              >
                                {receiveMonthlyMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}
                                {receiveMonthlyMutation.isPending ? "Processing" : `Receive ${selectedMonthIds.size} month(s)`}
                              </button>
                              {receiveMonthlyMutation.error && <ErrorNotice message={readError(receiveMonthlyMutation.error)} />}
                            </div>
                          )}
                        </>
                      ) : (
                        <EmptyState title="No monthly schedule" description="This deposit has no accrual records yet." />
                      )}
                    </div>
                  )}
                </div>
              )
            })}
          </div>
        ) : (
          <EmptyState
            title="No deposits returned"
            description={depositsSummary.length ? "No deposits match your search or filters." : "The API returned no deposit records matching this view."}
          />
        )}
      </section>

      {receivingDepositId && (
        <div
          className="modal-backdrop"
          role="presentation"
          onMouseDown={(event) => {
            if (event.target === event.currentTarget && !receiveMutation.isPending) {
              setReceivingDepositId(null)
              setReceiveBreakdown(null)
            }
          }}
        >
          <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="receive-modal-title">
            <div className="modal-header">
              <div>
                <span className="eyebrow">Investment workflow</span>
                <h2 id="receive-modal-title">Receive profit</h2>
              </div>
              <button
                className="icon-button"
                onClick={() => {
                  setReceivingDepositId(null)
                  setReceiveBreakdown(null)
                }}
                aria-label="Close dialog"
              >
                <X size={18} />
              </button>
            </div>
            {receiveBreakdown ? (
              <>
                <p className="modal-description">
                  Profit receipt recorded. Here's how it splits for the whole deposit's unpaid history received just now:
                </p>
                <div className="metrics-grid">
                  <article className="metric-card">
                    <div className="metric-top"><span>Gross received</span></div>
                    <strong>{formatAmount(receiveBreakdown.gross_amount)}</strong>
                  </article>
                  <article className="metric-card">
                    <div className="metric-top"><span>WHT withheld at source</span></div>
                    <strong>{formatAmount(receiveBreakdown.wht_amount)}</strong>
                  </article>
                  <article className="metric-card">
                    <div className="metric-top"><span>Net received into custody</span></div>
                    <strong>{formatAmount(receiveBreakdown.net_amount)}</strong>
                  </article>
                  <article className="metric-card">
                    <div className="metric-top"><span>Custody fee (billed, same months)</span></div>
                    <strong>{formatAmount(receiveBreakdown.custody_fee)}</strong>
                  </article>
                  <article className="metric-card">
                    <div className="metric-top"><span>Net profit (split between client and SIBK)</span></div>
                    <strong>{formatAmount(receiveBreakdown.net_profit)}</strong>
                  </article>
                  <article className="metric-card">
                    <div className="metric-top"><span>Client share</span></div>
                    <strong>{formatAmount(receiveBreakdown.client_share)}</strong>
                  </article>
                  <article className="metric-card">
                    <div className="metric-top"><span>SIBK share</span></div>
                    <strong>{formatAmount(receiveBreakdown.sibk_share)}</strong>
                  </article>
                </div>
                <div className="modal-footer">
                  <button
                    className="primary-button"
                    onClick={() => {
                      setReceivingDepositId(null)
                      setReceiveBreakdown(null)
                    }}
                  >
                    Done
                  </button>
                </div>
              </>
            ) : (
              <>
                <p className="modal-description">Record that accrued profit for this deposit was received, and on what date.</p>
                <label className="field-label">
                  Received date
                  <input type="date" value={receiveDate} onChange={(event) => setReceiveDate(event.target.value)} />
                </label>
                {receiveMutation.error && <ErrorNotice message={readError(receiveMutation.error)} />}
                <div className="modal-footer">
                  <button className="secondary-button" onClick={() => setReceivingDepositId(null)} disabled={receiveMutation.isPending}>
                    Cancel
                  </button>
                  <button className="primary-button" disabled={receiveMutation.isPending} onClick={() => receiveMutation.mutate()}>
                    {receiveMutation.isPending ? <LoaderCircle className="spin" size={16} /> : <ArrowDownLeft size={16} />}
                    {receiveMutation.isPending ? "Processing" : "Confirm receipt"}
                  </button>
                </div>
              </>
            )}
          </section>
        </div>
      )}

      <style jsx>{`
        .deposits-list > div {
          border-bottom: 1px solid #edf0f2;
        }

        .deposits-list > div:last-child {
          border-bottom: none;
        }

        .deposit-row {
          display: grid;
          grid-template-columns: 22px minmax(160px, 1.6fr) repeat(3, minmax(100px, 1fr)) 150px auto;
          align-items: center;
          gap: 18px;
          padding: 14px 18px;
          cursor: pointer;
          transition: background-color 0.12s ease;
        }

        .deposit-row:hover {
          background-color: #fafbfc;
        }

        .expand-icon {
          display: flex;
          align-items: center;
          color: #8c9aa3;
        }

        .deposit-info {
          display: flex;
          flex-direction: column;
          gap: 2px;
          min-width: 0;
        }

        .deposit-info strong {
          font-size: 12px;
          color: #1d2d39;
        }

        .deposit-info span {
          font-size: 10px;
          color: #8c9aa3;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }

        .deposit-metric {
          display: flex;
          flex-direction: column;
          gap: 2px;
        }

        .deposit-metric strong {
          font-size: 11px;
          color: #1d2d39;
          font-weight: 650;
        }

        .metric-label {
          font-size: 8px;
          color: #9aa6ac;
          text-transform: uppercase;
          font-weight: 700;
          letter-spacing: 0.06em;
        }

        .metric-sub {
          font-size: 9px;
          color: #9aa6ac;
        }

        .deposit-metric-status {
          align-items: flex-start;
        }

        .deposit-action {
          display: flex;
          justify-content: flex-end;
        }

        .status-accruing {
          background: var(--accent);
          color: var(--accent-foreground);
        }

        .deposit-schedule {
          background-color: #f9fafb;
          border-top: 1px solid #edf0f2;
          padding: 14px 18px 16px;
        }

        .schedule-table-scroll {
          overflow-x: auto;
        }

        .schedule-table {
          width: 100%;
          border-collapse: collapse;
          font-size: 10.5px;
        }

        .schedule-table th {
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

        .schedule-table th:nth-child(2),
        .schedule-table th:nth-child(3) {
          text-align: left;
        }

        .schedule-table td {
          padding: 8px 10px;
          text-align: right;
          color: #334450;
          white-space: nowrap;
          border-bottom: 1px solid #eef1f2;
        }

        .schedule-table td:nth-child(2),
        .schedule-table td:nth-child(3) {
          text-align: left;
        }

        .schedule-table .check-col {
          width: 28px;
          text-align: center;
        }

        .schedule-table tbody tr:hover td {
          background: #f3f6f7;
        }

        .row-selected td {
          background: #eef4ff !important;
        }

        .row-received td {
          background: #f3faf7;
        }

        .totals-row td {
          border-top: 2px solid #dde2e5;
          border-bottom: none;
          font-weight: 700;
          color: #1d2d39;
          background: #f2f4f5;
        }

        .receive-monthly-bar {
          display: flex;
          align-items: flex-end;
          gap: 12px;
          margin-top: 12px;
          flex-wrap: wrap;
        }

        @media (max-width: 920px) {
          .deposit-row {
            grid-template-columns: 1fr;
            gap: 6px;
          }
        }
      `}</style>
    </section>
  )
}
